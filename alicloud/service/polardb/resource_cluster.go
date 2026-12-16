package polardb

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/polardb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// resourceClusterDefaultModifyType is the schema default of `modify_type`.
// The API never returns this local update policy, so Import and Read seed the
// default instead of leaving it empty and planning a spurious update.
const resourceClusterDefaultModifyType = "Upgrade"

func ResourceCluster() *schema.Resource {
	return &schema.Resource{
		Create: resourceClusterCreate,
		Read:   resourceClusterRead,
		Update: resourceClusterUpdate,
		Delete: resourceClusterDelete,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				// `modify_type` only rides Create/Update requests; seed the
				// default so the post-import plan stays clean even before
				// the first Read refresh.
				if err := d.Set("modify_type", resourceClusterDefaultModifyType); err != nil {
					return nil, err
				}
				return []*schema.ResourceData{d}, nil
			},
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(50 * time.Minute),
			Update: schema.DefaultTimeout(50 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"db_type": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"db_version": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"db_minor_version": {
				// Creation only accepts the MySQL 8.0 minor versions documented
				// by CreateDBCluster (8.0.1/8.0.2); the CustomizeDiff validates
				// that input at plan time. The schema itself must stay open to
				// the values DescribeDBClusterVersion reports back, which use
				// the engine's own versioning (e.g. "v2.0.16.15.22.1#20261123");
				// a schema-level StringInSlice rejected those read-back values
				// and broke refresh and import round-trips.
				Type:             schema.TypeString,
				ForceNew:         true,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: polarDBClusterDbMinorVersionDiffSuppress,
			},
			"db_node_class": {
				Type:         schema.TypeString,
				Optional:     true,
				ExactlyOneOf: []string{"db_node_class", "cn_node_class"},
			},
			"cn_node_class": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				RequiredWith: []string{"dn_node_class"},
				ExactlyOneOf: []string{"db_node_class", "cn_node_class"},
			},
			"cn_node_num": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validators.IntAtLeast(1),
				ConflictsWith: []string{"db_node_class"},
			},
			"cn_node_ids": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"dn_node_class": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"db_node_class"},
				RequiredWith:  []string{"cn_node_class"},
			},
			"dn_node_num": {
				Type:          schema.TypeInt,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validators.IntAtLeast(2),
				ConflictsWith: []string{"db_node_class"},
			},
			"dn_node_ids": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"modify_type": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{resourceClusterDefaultModifyType, "Downgrade"}, false),
				Optional:     true,
				Default:      resourceClusterDefaultModifyType,
			},
			"db_node_count": {
				Type:          schema.TypeInt,
				Optional:      true,
				ValidateFunc:  validators.IntBetween(1, 16),
				Computed:      true,
				ConflictsWith: []string{"cn_node_num", "dn_node_num"},
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"standby_az": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: polardbStandbyAzDiffSuppressFunc,
			},
			"pay_type": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{string(PostPaid), string(PrePaid)}, false),
				Optional:     true,
				Default:      PostPaid,
			},
			"renewal_status": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  RenewNotRenewal,
				ValidateFunc: validators.StringInSlice([]string{
					string(RenewAutoRenewal),
					string(RenewNormal),
					string(RenewNotRenewal)}, false),
				DiffSuppressFunc: polardbPostPaidDiffSuppressFunc,
			},
			"auto_renew_period": {
				Type:             schema.TypeInt,
				Optional:         true,
				Default:          1,
				ValidateFunc:     validators.IntInSlice([]int{1, 2, 3, 6, 12, 24, 36}),
				DiffSuppressFunc: polardbPostPaidAndRenewDiffSuppressFunc,
			},
			"period": {
				Type:             schema.TypeInt,
				ValidateFunc:     validators.IntInSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36}),
				Optional:         true,
				DiffSuppressFunc: polardbPostPaidDiffSuppressFunc,
			},
			"db_cluster_ip_array": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"db_cluster_ip_array_name": {
							Type:     schema.TypeString,
							Optional: true,
							Default:  "default",
						},
						"security_ips": {
							Type:     schema.TypeSet,
							Elem:     &schema.Schema{Type: schema.TypeString},
							Optional: true,
						},
						"modify_mode": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"Cover", "Append", "Delete"}, false),
						},
					},
				},
			},
			"security_ips": {
				Type:     schema.TypeSet,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
				Optional: true,
			},
			"connection_string": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"port": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"maintain_time": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validateMaintainTimeRange,
			},
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringLenBetween(2, 256),
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"collector_status": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Enable", "Disabled"}, false),
				Optional:     true,
				Computed:     true,
			},
			"parameters": {
				Type: schema.TypeSet,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"value": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
				Set:      parameterToHash,
				Optional: true,
				Computed: true,
			},
			"tde_status": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Enabled", "Disabled"}, false),
				Optional:     true,
				Default:      "Disabled",
			},
			"encrypt_new_tables": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"ON", "OFF"}, false),
				Optional:     true,
				Computed:     true,
			},
			"encryption_key": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: polardbTDEAndEnabledDiffSuppressFunc,
			},
			"role_arn": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: polardbTDEAndEnabledDiffSuppressFunc,
				Computed:         true,
			},
			"tde_region": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_automatic_rotation": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"automatic_rotation": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"rotation_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"security_group_ids": {
				Type:     schema.TypeSet,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
				Optional: true,
			},
			"deletion_lock": {
				Type:         schema.TypeInt,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
				Optional:     true,
			},
			"backup_retention_policy_on_cluster_deletion": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"ALL", "LATEST", "NONE"}, false),
			},
			"imci_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"ON", "OFF"}, false),
			},
			"sub_category": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Exclusive", "General"}, false),
				Optional:     true,
				Computed:     true,
			},
			"creation_category": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Normal", "Basic", "ArchiveNormal", "NormalMultimaster", "SENormal"}, false),
			},
			"creation_option": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Normal", "CloneFromPolarDB", "CloneFromRDS", "MigrationFromRDS", "CreateGdnStandby", "RecoverFromRecyclebin", "UpgradeFromPolarDB"}, false),
				Optional:     true,
				Computed:     true,
			},
			"source_resource_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"gdn_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"clone_data_point": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"storage_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"PSL5", "PSL4", "ESSDPL0", "ESSDPL1", "ESSDPL2", "ESSDPL3", "ESSDAUTOPL"}, false),
				Computed:     true,
			},
			"provisioned_iops": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: polardbStorageTypeDiffSuppressFunc,
			},
			"storage_pay_type": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{string(PostPaid), string(PrePaid)}, false),
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
			},
			"storage_space": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(20, 100000),
				Computed:     true,
			},
			"hot_standby_cluster": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"ON", "OFF", "EQUAL"}, false),
				Computed:     true,
			},
			"strict_consistency": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"ON", "OFF"}, false),
				Computed:     true,
				ForceNew:     true,
			},
			"serverless_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"AgileServerless", "SteadyServerless"}, false),
			},
			"serverless_steady_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"ON", "OFF"}, false),
			},
			"scale_min": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(0, 31),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
			},
			"scale_max": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(0, 32),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
			},
			"scale_ro_num_min": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(0, 15),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
			},
			"scale_ro_num_max": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(0, 15),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
			},
			"allow_shut_down": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validators.StringInSlice([]string{"true", "false"}, false),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
			},
			"seconds_until_auto_pause": {
				Type:             schema.TypeInt,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validators.IntBetween(300, 86400),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
			},
			"scale_ap_ro_num_min": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(0, 7),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
				Computed:         true,
			},
			"scale_ap_ro_num_max": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(0, 7),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
				Computed:         true,
			},
			"serverless_rule_mode": {
				Type:             schema.TypeString,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"normal", "flexible"}, false),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
				Computed:         true,
			},
			"serverless_rule_cpu_shrink_threshold": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(10, 100),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
				Computed:         true,
			},
			"serverless_rule_cpu_enlarge_threshold": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(40, 100),
				DiffSuppressFunc: polardbServrelessTypeDiffSuppressFunc,
				Computed:         true,
			},
			"tags": tags.TagsSchema(),
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"upgrade_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"PROXY", "DB", "ALL"}, false),
			},
			"from_time_service": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"true", "false"}, false),
			},
			"planned_start_time": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"planned_end_time": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"proxy_type": {
				Type:             schema.TypeString,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"EXCLUSIVE", "GENERAL"}, false),
				DiffSuppressFunc: polardbProxyTypeDiffSuppressFunc,
			},
			"proxy_class": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validators.StringInSlice([]string{"polar.maxscale.g2.medium.c", "polar.maxscale.g2.large.c",
					"polar.maxscale.g2.xlarge.c", "polar.maxscale.g2.2xlarge.c", "polar.maxscale.g2.3xlarge.c",
					"polar.maxscale.g2.4xlarge.c", "polar.maxscale.g2.8xlarge.c"}, false),
				DiffSuppressFunc: polardbProxyClassDiffSuppressFunc,
			},
			"loose_polar_log_bin": {
				Type:             schema.TypeString,
				Computed:         true,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"ON", "OFF"}, false),
				DiffSuppressFunc: polardbDiffSuppressFunc,
			},
			"db_node_num": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(1, 16),
				DiffSuppressFunc: polardbProxyTypeDiffSuppressFunc,
			},
			"parameter_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"lower_case_table_names": {
				Type:             schema.TypeInt,
				Optional:         true,
				Computed:         true,
				ForceNew:         true,
				ValidateFunc:     validators.IntInSlice([]int{0, 1}),
				DiffSuppressFunc: polardbDiffSuppressFunc,
			},
			"default_time_zone": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validators.StringInSlice([]string{"-12:00", "-11:00", "-10:00", "-9:00", "-8:00", "-7:00",
					"-6:00", "-5:00", "-4:00", "-3:00", "-2:00", "-1:00",
					"+0:00", "+1:00", "+2:00", "+3:00", "+4:00", "+5:00",
					"+6:00", "+7:00", "+8:00", "+9:00", "+10:00", "+11:00",
					"+12:00", "+13:00", "SYSTEM"}, false),
				DiffSuppressFunc: polardbDiffSuppressFunc,
			},
			"loose_xengine": {
				Type:             schema.TypeString,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"ON", "OFF"}, false),
				DiffSuppressFunc: polardbXengineDiffSuppressFunc,
				Computed:         true,
			},
			"loose_xengine_use_memory_pct": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(10, 90),
				Computed:     true,
			},
			"hot_replica_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"ON", "OFF"}, false),
				RequiredWith: []string{"db_node_id"},
			},
			"db_node_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"target_db_revision_version_code": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: polardbAndCreationDiffSuppressFunc,
			},
			"target_minor_version": {
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Description: "The target minor version of the cluster. Used during creation.",
			},
			"db_revision_version_list": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"release_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"revision_version_code": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"revision_version_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"release_note": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"compress_storage": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validators.StringInSlice([]string{"ON", "OFF"}, false),
				DiffSuppressFunc: polardbCompressStorageDiffSuppressFunc,
			},
			"global_security_group_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"enable_dynamodb": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
		},

		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, v interface{}) error {
			if diff.HasChange("hot_standby_cluster") {
				old, new := diff.GetChange("hot_standby_cluster")
				oldVal, newVal := old.(string), new.(string)
				// ModifyDBClusterArch only supports switching the storage hot standby
				// from off to on for MySQL clusters: "equal" is retired, clusters with
				// the hot standby already on cannot switch via this API, and non-MySQL
				// clusters are out of its scope. Every other transition keeps the
				// historical replacement behavior instead of an unsupported in-place call.
				if oldVal != "" && !(oldVal == "OFF" && newVal == "ON" && diff.Get("db_type").(string) == "MySQL") {
					if err := diff.ForceNew("hot_standby_cluster"); err != nil {
						return err
					}
				}
			}
			// db_minor_version has no schema ValidateFunc so read-back kernel
			// versions stay acceptable in state; creation input is rejected here at
			// plan time instead, before a ForceNew replacement destroys the cluster
			// and the Create-side backstop can no longer recover it.
			if diff.HasChange("db_minor_version") {
				_, newVal := diff.GetChange("db_minor_version")
				if newStr := newVal.(string); newStr != "" {
					if err := validatePolarDBClusterDbMinorVersionInput(newStr); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}

func resourceClusterCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	polarDBService := Service{client}
	request, err := buildPolarDBCreateRequest(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}
	var response map[string]interface{}
	action := "CreateDBCluster"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("polardb", "2017-08-01", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_polardb_cluster", action, errs.AlibabaCloudSdkGoERROR)
	}
	d.SetId(fmt.Sprint(response["DBClusterId"]))

	// wait cluster status change from Creating to running
	stateConf := helper.BuildStateConf([]string{"Creating", "WarmCreating"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	if v, ok := d.GetOk("db_type"); ok && v.(string) == "MySQL" {
		categoryConf := helper.BuildStateConf([]string{}, []string{"Normal", "Basic", "ArchiveNormal", "NormalMultimaster", "SENormal"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, polarDBService.PolarDBClusterCategoryRefreshFunc(d.Id(), []string{}))
		if _, err := categoryConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	allConfig := make(map[string]string)
	if v, ok := d.GetOk("loose_polar_log_bin"); ok {
		allConfig["loose_polar_log_bin"] = fmt.Sprint(v)
	}
	if v, ok := d.GetOk("default_time_zone"); ok {
		allConfig["default_time_zone"] = fmt.Sprint(v)
	}
	if v, ok := d.GetOk("lower_case_table_names"); ok {
		allConfig["lower_case_table_names"] = fmt.Sprint(v)
	}
	// wait instance parameter expect after modifying
	if len(allConfig) > 0 {
		if err := polarDBService.WaitForPolarDBParameter(d.Id(), DefaultLongTimeout, allConfig); err != nil {
			return errs.WrapError(err)
		}
	}

	if v, ok := d.GetOk("global_security_group_list"); ok {
		ids := convert.ExpandStringList(v.(*schema.Set).List())
		if len(ids) > 0 {
			action := "ModifyGlobalSecurityIPGroupRelation"
			request := map[string]interface{}{
				"RegionId":              client.RegionId,
				"DBClusterId":           d.Id(),
				"GlobalSecurityGroupId": strings.Join(ids, helper.CommaSeparated),
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err := retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
				response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.ProviderERROR)
			}
		}
	}

	return resourceClusterUpdate(d, meta)
}

// hotStandbyArchWaitDelay is the lead time the in-place hot standby upgrade
// waits before its first StandbyTransing -> Running status check. It is a
// package variable so unit tests can shorten it.
var hotStandbyArchWaitDelay = 4 * time.Minute

func resourceClusterUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	polarDBService := Service{client}
	d.Partial(true)

	if !d.IsNewResource() && (d.HasChange("default_time_zone") || d.HasChange("lower_case_table_names") || d.HasChange("loose_polar_log_bin") || d.HasChange("loose_xengine") || d.HasChange("loose_xengine_use_memory_pct")) {
		if err := polarDBService.CreateClusterParamsModifyParameters(d); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("parameters") {
		if err := polarDBService.ModifyParameters(d); err != nil {
			return errs.WrapError(err)
		}
		// wait cluster status back to Running before continuing with other operations,
		// since applying parameters may restart the cluster
		stateConf := helper.BuildStateConf(polarDBParameterModificationPendingStates(), []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if err := polarDBService.setClusterTags(d); err != nil {
		return errs.WrapError(err)
	}

	var err error
	payType := d.Get("pay_type").(string)
	if !d.IsNewResource() && d.HasChange("pay_type") {
		action := "TransformDBClusterPayType"
		requestPayType := convertPolarDBPayTypeUpdateRequest(payType)
		request := map[string]interface{}{
			"RegionId":    client.RegionId,
			"DBClusterId": d.Id(),
			"PayType":     requestPayType,
		}
		if payType == string(PrePaid) {
			period := d.Get("period").(int)
			request["UsedTime"] = strconv.Itoa(period)
			request["Period"] = Month
			if period > 9 {
				request["UsedTime"] = strconv.Itoa(period / 12)
				request["Period"] = Year
			}
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		//wait asynchronously cluster payType
		if err := polarDBService.WaitForPolarDBPayType(d.Id(), requestPayType, DefaultTimeout); err != nil {
			return errs.WrapError(err)
		}
	}

	if (d.Get("pay_type").(string) == string(PrePaid)) &&
		(d.HasChange("renewal_status") || d.HasChange("auto_renew_period")) {
		status := d.Get("renewal_status").(string)
		request := polardb.CreateModifyAutoRenewAttributeRequest()
		request.DBClusterIds = d.Id()
		request.RenewalStatus = status
		if status == string(RenewAutoRenewal) {
			period := d.Get("auto_renew_period").(int)
			request.Duration = strconv.Itoa(period)
			request.PeriodUnit = string(Month)
			if period > 9 {
				request.Duration = strconv.Itoa(period / 12)
				request.PeriodUnit = string(Year)
			}
		}
		//wait asynchronously cluster payType
		if err := polarDBService.WaitForPolarDBPayType(d.Id(), "Prepaid", DefaultLongTimeout); err != nil {
			return errs.WrapError(err)
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			raw, err := client.WithPolarDBClient(func(polardbClient *polardb.Client) (interface{}, error) {
				return polardbClient.ModifyAutoRenewAttribute(request)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"-999", "-1002"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("maintain_time") {
		request := polardb.CreateModifyDBClusterMaintainTimeRequest()
		request.RegionId = client.RegionId
		request.DBClusterId = d.Id()
		request.MaintainTime = d.Get("maintain_time").(string)

		raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
			return polarDBClient.ModifyDBClusterMaintainTime(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if !d.IsNewResource() && d.HasChanges("target_db_revision_version_code") {
		versionInfo, err := polarDBService.DescribeDBClusterVersion(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		var isLatestVersion = versionInfo["IsLatestVersion"].(string)
		action := "UpgradeDBClusterVersion"
		request := map[string]interface{}{
			"DBClusterId": d.Id(),
		}
		if v, ok := d.GetOk("upgrade_type"); ok {
			request["UpgradeType"] = v
		}
		if v, ok := d.GetOk("from_time_service"); ok {
			fromTimeService, _ := strconv.ParseBool(v.(string))
			request["FromTimeService"] = fromTimeService
		}
		if v, ok := d.GetOk("planned_start_time"); ok {
			request["PlannedStartTime"] = v
		}
		if v, ok := d.GetOk("planned_end_time"); ok {
			request["PlannedEndTime"] = v
		}
		if v, ok := d.GetOk("target_db_revision_version_code"); ok && isLatestVersion == "false" {
			request["TargetDBRevisionVersionCode"] = v
		}
		wait := helper.IncrementalWait(3*time.Minute, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"TaskExists"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		fromTimeService := d.Get("from_time_service")
		TargetDBRevisionVersionCode := d.Get("target_db_revision_version_code")
		if strings.EqualFold(fromTimeService.(string), "true") || TargetDBRevisionVersionCode != "" {
			// maxscale upgrade is relatively slow, wait cluster maxscale proxy status from  MinorVersionUpgrading to running
			proxyStatusConf := helper.BuildStateConf([]string{"MinorVersionUpgrading"}, []string{"Running"},
				d.Timeout(schema.TimeoutUpdate), 5*time.Minute, polarDBService.PolarDBClusterProxyStateRefreshFunc(d.Id(), []string{""}))
			if _, err := proxyStatusConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
			// wait cluster status change from ConfigSwitching to running
			stateConf := helper.BuildStateConf([]string{"MinorVersionUpgrading"}, []string{"Running"},
				d.Timeout(schema.TimeoutUpdate), 5*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

	}

	if d.HasChange("db_cluster_ip_array") {

		if err := polarDBService.ModifyDBClusterAccessWhitelist(d); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("security_ips") {
		ipList := convert.ExpandStringList(d.Get("security_ips").(*schema.Set).List())

		ipstr := strings.Join(ipList[:], helper.CommaSeparated)
		// default disable connect from outside
		if ipstr == "" {
			ipstr = LOCAL_HOST_IP
		}

		if err := polarDBService.ModifyDBSecurityIps(d.Id(), ipstr); err != nil {
			return errs.WrapError(err)
		}
	}

	if v, ok := d.GetOk("creation_category"); !ok || v.(string) != "Basic" {
		if d.HasChange("db_node_count") {
			cluster, err := polarDBService.DescribePolarDBCluster(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}
			currentDbNodeCount := len(cluster.DBNodes.DBNode)
			expectDbNodeCount := d.Get("db_node_count").(int)
			if expectDbNodeCount > currentDbNodeCount {
				//create node
				expandDbNodes := &[]polardb.CreateDBNodesDBNode{
					{
						TargetClass: cluster.DBNodeClass,
					},
				}
				request := polardb.CreateCreateDBNodesRequest()
				request.RegionId = client.RegionId
				request.DBClusterId = d.Id()
				request.DBNode = expandDbNodes
				if v, ok := d.GetOk("imci_switch"); ok && v.(string) != "" {
					request.ImciSwitch = v.(string)
				}

				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
						return polarDBClient.CreateDBNodes(request)
					})
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
					return nil
				})

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
				}
				// wait cluster status change from DBNodeCreating to running
				stateConf := helper.BuildStateConf([]string{"DBNodeCreating"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{"Deleting"}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			} else if expectDbNodeCount < currentDbNodeCount {
				//delete node
				deleteDbNodeId := ""
				for _, dbNode := range cluster.DBNodes.DBNode {
					if dbNode.DBNodeRole == "Reader" {
						deleteDbNodeId = dbNode.DBNodeId
					}
				}
				request := polardb.CreateDeleteDBNodesRequest()
				request.RegionId = client.RegionId
				request.DBClusterId = d.Id()
				request.DBNodeId = &[]string{
					deleteDbNodeId,
				}

				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
						return polarDBClient.DeleteDBNodes(request)
					})
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
					return nil
				})

				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
				}

				stateConf := helper.BuildStateConf([]string{"DBNodeDeleting"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{"Deleting"}))
				if _, err = stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
		}
	}

	if d.HasChange("collector_status") {
		request := polardb.CreateModifyDBClusterAuditLogCollectorRequest()
		request.RegionId = client.RegionId
		request.DBClusterId = d.Id()
		request.CollectorStatus = d.Get("collector_status").(string)

		raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
			return polarDBClient.ModifyDBClusterAuditLogCollector(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if d.HasChanges("tde_status", "encrypt_new_tables", "encryption_key", "role_arn", "enable_automatic_rotation") {
		if v, ok := d.GetOk("tde_status"); ok && v.(string) != "Disabled" {
			action := "ModifyDBClusterTDE"
			request := map[string]interface{}{
				"DBClusterId": d.Id(),
				"TDEStatus":   convertPolarDBTdeStatusUpdateRequest(v.(string)),
			}
			if s, ok := d.GetOk("encrypt_new_tables"); ok && s.(string) != "" && d.HasChange("encrypt_new_tables") {
				request["EncryptNewTables"] = s.(string)
			}
			if v, ok := d.GetOk("encryption_key"); ok && v.(string) != "" {
				request["EncryptionKey"] = v.(string)
			}
			if v, ok := d.GetOk("role_arn"); ok && v.(string) != "" {
				request["RoleArn"] = v.(string)
			}
			if v, ok := d.GetOkExists("enable_automatic_rotation"); ok {
				request["EnableAutomaticRotation"] = v
			}
			//retry: also retry OperationDenied.DBClusterStatus while a freshly created cluster (e.g. Oracle) settles into Running.
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationDenied.DBClusterStatus"}) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				if !errs.IsExpectedErrors(err, []string{"InvalidTDEStatus.AlreadyEnabled"}) {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
			}

			stateConf := helper.BuildStateConf([]string{}, []string{"Enabled"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, polarDBService.PolarDBClusterTDEStateRefreshFunc(d.Id(), []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	if d.HasChange("security_group_ids") {
		securityGroupsList := convert.ExpandStringList(d.Get("security_group_ids").(*schema.Set).List())
		securityGroupsStr := strings.Join(securityGroupsList[:], helper.CommaSeparated)

		request := polardb.CreateModifyDBClusterAccessWhitelistRequest()
		request.RegionId = client.RegionId
		request.DBClusterId = d.Id()
		request.WhiteListType = "SecurityGroup"
		request.SecurityGroupIds = securityGroupsStr
		raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
			return polarDBClient.ModifyDBClusterAccessWhitelist(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if d.HasChange("deletion_lock") {
		// The cluster protection lock only applies to PostPaid clusters; a PrePaid cluster
		// skips the lock modification itself, while the remaining in-place updates (such as
		// hot_standby_cluster) and the final Read still run instead of ending the update.
		if v, ok := d.GetOk("pay_type"); !ok || v.(string) != string(PrePaid) {
			action := "ModifyDBClusterDeletion"
			protection := d.Get("deletion_lock").(int)
			request := map[string]interface{}{
				"DBClusterId": d.Id(),
				"Protection":  protection == 1,
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InvalidDBCluster.NotFound"}) {
					return nil
				}
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.ProviderERROR)
			}
		}
	}

	if d.HasChange("serverless_steady_switch") {
		// Enable steady state
		if d.HasChanges("scale_min", "scale_max", "scale_ro_num_min", "scale_ro_num_max", "scale_ap_ro_num_min", "scale_ap_ro_num_max") {
			action := "EnableDBClusterServerless"
			request := map[string]interface{}{
				"DBClusterId": d.Id(),
			}
			scaleMin := d.Get("scale_min")
			if scaleMin != nil {
				request["ScaleMin"] = scaleMin
			}
			scaleMax := d.Get("scale_max")
			if scaleMax != nil {
				request["ScaleMax"] = scaleMax
			}
			scaleRoNumMin := d.Get("scale_ro_num_min")
			if scaleRoNumMin != nil {
				request["ScaleRoNumMin"] = scaleRoNumMin
			}
			scaleRoNumMax := d.Get("scale_ro_num_max")
			if scaleRoNumMax != nil {
				request["ScaleRoNumMax"] = scaleRoNumMax
			}
			clusterAttribute, err := polarDBService.DescribePolarDBClusterAttribute(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}
			imciParamterSwitch := false
			for _, nodes := range clusterAttribute.DBNodes {
				if nodes.ImciSwitch == "ON" {
					imciParamterSwitch = true
				}
			}
			if imciParamterSwitch {
				ScaleApRoNumMin := d.Get("scale_ap_ro_num_min")
				if ScaleApRoNumMin != nil {
					scaleApRoNumMin := ScaleApRoNumMin.(int)
					request["ScaleApRoNumMin"] = strconv.Itoa(scaleApRoNumMin)
				}
				ScaleApRoNumMax := d.Get("scale_ap_ro_num_max")
				if ScaleApRoNumMax != nil {
					scaleApRoNumMax := ScaleApRoNumMax.(int)
					request["ScaleApRoNumMax"] = strconv.Itoa(scaleApRoNumMax)
				}
			}

			//retry
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"TaskExists", "OperationDenied.DBClusterStatus"}) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			// wait cluster status change from ConfigSwitching to running
			stateConf := helper.BuildStateConf([]string{"ConfigSwitching", "Maintaining"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 8*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
		// Turn off steady state
		if u, ok := d.GetOk("serverless_steady_switch"); ok {
			switchValue := u.(string)
			cluster, err := polarDBService.DescribePolarDBCluster(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}

			if switchValue == "OFF" && "SteadyServerless" == cluster.ServerlessType {
				action := "DisableDBClusterServerless"
				request := map[string]interface{}{
					"DBClusterId": d.Id(),
				}
				//retry
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
					if err != nil {
						if helper.NeedRetry(err) {
							wait()
							return retry.RetryableError(err)
						}
						return retry.NonRetryableError(err)
					}
					logs.AddDebug(action, response, request)
					return nil
				})
				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
				// wait cluster status change from ConfigSwitching to running
				stateConf := helper.BuildStateConf([]string{"ConfigSwitching", "Maintaining"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 8*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
		}
	}

	if d.HasChange("compress_storage") {
		action := "ModifyDBCluster"
		compressStorage := d.Get("compress_storage").(string)
		request := map[string]interface{}{
			"DBClusterId":     d.Id(),
			"CompressStorage": compressStorage,
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidDBCluster.NotFound"}) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.ProviderERROR)
		}
		// wait cluster status change from StorageExpanding to running
		stateConf := helper.BuildStateConf([]string{"ConfigSwitching"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 4*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChanges("scale_min", "scale_max", "allow_shut_down", "scale_ro_num_min", "scale_ro_num_max", "seconds_until_auto_pause", "scale_ap_ro_num_min", "scale_ap_ro_num_max", "serverless_rule_mode", "serverless_rule_cpu_shrink_threshold", "serverless_rule_cpu_enlarge_threshold") {
		action := "ModifyDBClusterServerlessConf"
		request := map[string]interface{}{
			"DBClusterId": d.Id(),
		}
		scaleMin := d.Get("scale_min")
		if scaleMin != nil {
			request["ScaleMin"] = scaleMin
		}
		scaleMax := d.Get("scale_max")
		if scaleMax != nil {
			request["ScaleMax"] = scaleMax
		}
		scaleRoNumMin := d.Get("scale_ro_num_min")
		if scaleRoNumMin != nil {
			request["ScaleRoNumMin"] = scaleRoNumMin
		}
		scaleRoNumMax := d.Get("scale_ro_num_max")
		if scaleRoNumMax != nil {
			request["ScaleRoNumMax"] = scaleRoNumMax
		}
		if v, ok := d.GetOk("allow_shut_down"); ok && v.(string) != "" {
			request["AllowShutDown"] = v.(string)
		}
		if v, ok := d.GetOk("seconds_until_auto_pause"); ok {
			secondsUntilAutoPause := v.(int)
			request["SecondsUntilAutoPause"] = strconv.Itoa(secondsUntilAutoPause)
		}
		clusterAttribute, err := polarDBService.DescribePolarDBClusterAttribute(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		imciParamterSwitch := false
		for _, nodes := range clusterAttribute.DBNodes {
			if nodes.ImciSwitch == "ON" {
				imciParamterSwitch = true
			}
		}
		if imciParamterSwitch {
			if v, ok := d.GetOk("scale_ap_ro_num_min"); ok {
				scaleApRoNumMin := v.(int)
				request["ScaleApRoNumMin"] = strconv.Itoa(scaleApRoNumMin)
			}
			if v, ok := d.GetOk("scale_ap_ro_num_max"); ok {
				scaleApRoNumMax := v.(int)
				request["ScaleApRoNumMax"] = strconv.Itoa(scaleApRoNumMax)
			}
		}
		if v, ok := d.GetOk("serverless_rule_mode"); ok && v.(string) != "" {
			request["ServerlessRuleMode"] = v.(string)
		}

		if v, ok := d.GetOk("serverless_rule_cpu_shrink_threshold"); ok {
			serverlessRuleCpuShrinkThreshold := v.(int)
			request["ServerlessRuleCpuShrinkThreshold"] = strconv.Itoa(serverlessRuleCpuShrinkThreshold)
		}
		if v, ok := d.GetOk("serverless_rule_cpu_enlarge_threshold"); ok {
			serverlessRuleCpuEnlargeThreshold := v.(int)
			request["ServerlessRuleCpuEnlargeThreshold"] = strconv.Itoa(serverlessRuleCpuEnlargeThreshold)
		}
		//retry
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		// wait cluster status change from ConfigSwitching to running
		stateConf := helper.BuildStateConf([]string{"ConfigSwitching", "Stopped", "STARTING"}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 2*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	// Gate DynamoDB enable/disable on an explicit enable_dynamodb change (or a
	// new resource that actually requests DynamoDB). Previously the gate also
	// fired for any new resource via d.IsNewResource(), which drove a Disable
	// call on PostgreSQL clusters that never enabled DynamoDB and surfaced as a
	// misleading ParamTypeException. Only enter this block when the user truly
	// intends a DynamoDB state transition; real Enable/Disable API errors then
	// propagate unchanged instead of being masked.
	enableDynamoDB := d.Get("enable_dynamodb").(bool)
	shouldUpdateDynamoDB := d.HasChange("enable_dynamodb")
	if d.IsNewResource() {
		shouldUpdateDynamoDB = enableDynamoDB
	}
	if shouldUpdateDynamoDB {
		if v, ok := d.GetOk("db_type"); ok && v.(string) == "PostgreSQL" {
			var action string
			if v, ok := d.GetOk("enable_dynamodb"); ok && v.(bool) == true {
				action = "EnableDBClusterDynamoDB"
			} else {
				action = "DisableDBClusterDynamoDB"
			}
			request := map[string]interface{}{"DBClusterId": d.Id()}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"OperationDenied.DBClusterStatus"}) || helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					logs.AddDebug(action, response, request)
					return retry.NonRetryableError(err)
				}
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			// wait cluster status change from ConfigSwitching to running
			stateConf := helper.BuildStateConf([]string{"ConfigSwitching", "NetAddressCreating", "NetAddressDeleting"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 4*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	if d.IsNewResource() {
		d.Partial(false)
		return resourceClusterRead(d, meta)
	}

	if v, ok := d.GetOk("creation_category"); !ok || v.(string) != "Basic" {
		if d.HasChange("db_node_class") && d.Get("db_node_class").(string) != "" {
			request := polardb.CreateModifyDBNodeClassRequest()
			request.RegionId = client.RegionId
			request.DBClusterId = d.Id()
			request.ModifyType = d.Get("modify_type").(string)
			request.DBNodeTargetClass = d.Get("db_node_class").(string)
			if v, ok := d.GetOk("sub_category"); ok && v.(string) != "" {
				request.SubCategory = convertPolarDBSubCategoryUpdateRequest(v.(string))
			}
			//wait asynchronously cluster nodes num the same
			if err := polarDBService.WaitForPolarDBNodeClass(d.Id(), DefaultLongTimeout); err != nil {
				return errs.WrapError(err)
			}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
					return polarDBClient.ModifyDBNodeClass(request)
				})
				logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
				if err != nil {
					if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InternalError"}) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			// wait cluster status change from Creating to running
			stateConf := helper.BuildStateConf([]string{"ClassChanging", "ClassChanged"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{"Deleting"}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	if d.HasChanges("cn_node_class", "dn_node_class", "cn_node_num", "dn_node_num") {
		if err := reconcilePolarDBDistributedNodes(d, client, &polarDBService); err != nil {
			return err
		}
	}

	if d.HasChange("description") {
		request := polardb.CreateModifyDBClusterDescriptionRequest()
		request.RegionId = client.RegionId
		request.DBClusterId = d.Id()
		request.DBClusterDescription = d.Get("description").(string)

		raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
			return polarDBClient.ModifyDBClusterDescription(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	}

	if d.HasChange("storage_type") {
		action := "ModifyDBClusterStoragePerformance"
		storageType := d.Get("storage_type").(string)
		modifyType := d.Get("modify_type").(string)
		request := map[string]interface{}{
			"DBClusterId": d.Id(),
			"StorageType": storageType,
			"ModifyType":  modifyType,
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		// wait cluster status change from ClassChanging/ConfigSwitching to running
		stateConf := helper.BuildStateConf([]string{"ClassChanging", "ConfigSwitching"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 4*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("provisioned_iops") {
		action := "ModifyDBClusterStoragePerformance"
		storageType := d.Get("storage_type").(string)
		request := map[string]interface{}{
			"DBClusterId": d.Id(),
			"StorageType": storageType,
		}
		if v, ok := d.GetOk("provisioned_iops"); ok && v.(string) != "" {
			request["ProvisionedIops"] = v
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		// wait cluster status change from ClassChanging/ConfigSwitching to running
		stateConf := helper.BuildStateConf([]string{"ClassChanging", "ConfigSwitching"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 4*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("storage_space") {
		action := "ModifyDBClusterStorageSpace"
		storageSpace := d.Get("storage_space").(int)
		request := map[string]interface{}{
			"DBClusterId":  d.Id(),
			"StorageSpace": storageSpace,
		}
		if v, ok := d.GetOk("planned_start_time"); ok && v.(string) != "" {
			request["PlannedStartTime"] = v
		}
		if v, ok := d.GetOk("planned_end_time"); ok && v.(string) != "" {
			request["PlannedEndTime"] = v
		}
		if v, ok := d.GetOk("sub_category"); ok && v.(string) != "" {
			request["SubCategory"] = convertPolarDBSubCategoryUpdateRequest(v.(string))
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidDBCluster.NotFound"}) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.ProviderERROR)
		}
		// wait cluster status change from StorageExpanding to running
		stateConf := helper.BuildStateConf([]string{"StorageExpanding"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 4*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("hot_replica_mode") {
		dbNodeIdIndex := ""
		if v, ok := d.GetOk("db_node_id"); ok && v.(string) != "" {
			if len(v.(string)) > 2 {
				dbNodeIdIndex = v.(string)
			} else {
				clusterAttribute, err := polarDBService.DescribePolarDBClusterAttribute(d.Id())
				if err != nil {
					return errs.WrapError(err)
				}
				index, indexErr := convert.FormatInt(v)
				if indexErr != nil {
					return indexErr
				}
				if len(clusterAttribute.DBNodes) <= index {
					return errs.WrapError(errs.Error("The specified db_node_id exceeded DBNodes range."))
				}
				dbNodeIdIndex = clusterAttribute.DBNodes[index].DBNodeId
			}
		}
		if v, ok := d.GetOk("db_type"); ok && v.(string) == "MySQL" {
			action := "ModifyDBNodeHotReplicaMode"
			hotReplicaMode := d.Get("hot_replica_mode").(string)
			request := map[string]interface{}{
				"DBClusterId":    d.Id(),
				"HotReplicaMode": hotReplicaMode,
				"DBNodeId":       dbNodeIdIndex,
			}
			//retry
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			//wait tde status 'Running'
			stateConf := helper.BuildStateConf([]string{"RoleSwitching"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	// Set once the arch upgrade below has already applied the standby_az change.
	standbyAzConsumedByArchUpgrade := false

	if d.HasChange("hot_standby_cluster") {
		action := "ModifyDBClusterArch"
		oldMode, newMode := d.GetChange("hot_standby_cluster")
		// The API contract only supports enabling the storage hot standby (off -> on):
		// "equal" is retired and clusters with the hot standby already on cannot
		// switch via this API. CustomizeDiff forces replacement for every other
		// transition, so a different pair here is a bug and must fail loudly.
		if oldMode.(string) != "OFF" || newMode.(string) != "ON" {
			return fmt.Errorf("ModifyDBClusterArch only supports switching hot_standby_cluster from OFF to ON (got %q -> %q); other transitions must recreate the cluster", oldMode.(string), newMode.(string))
		}
		// The same contract limits the call to MySQL (DeployUnit=Advanced) clusters.
		// Verify the live attributes first so unsupported combinations fail with the
		// real limitation instead of a server-side rejection. DeployUnit is not part
		// of the public response schema, so only a concrete contradicting value rejects.
		attribute, attrErr := polarDBService.DescribeDBClusterAttribute(d.Id())
		if attrErr != nil {
			return attrErr
		}
		if dbType, _ := attribute["DBType"].(string); dbType != "MySQL" {
			return fmt.Errorf("ModifyDBClusterArch only supports MySQL clusters, but cluster %s DBType is %q; change hot_standby_cluster by recreating the cluster", d.Id(), dbType)
		}
		if deployUnit, _ := attribute["DeployUnit"].(string); deployUnit != "" && deployUnit != "Advanced" {
			return fmt.Errorf("ModifyDBClusterArch only supports DeployUnit=Advanced clusters, but cluster %s DeployUnit is %q; change hot_standby_cluster by recreating the cluster", d.Id(), deployUnit)
		}
		if liveMode, _ := attribute["HotStandbyCluster"].(string); liveMode == "StandbyClusterON" || liveMode == "equal" {
			return fmt.Errorf("cluster %s already has the storage hot standby enabled (HotStandbyCluster=%q) and cannot switch via ModifyDBClusterArch; refresh the state to re-read the current mode", d.Id(), liveMode)
		}
		request := map[string]interface{}{
			"DBClusterId":       d.Id(),
			"HotStandbyCluster": "on",
		}
		// on allows the API default standby AZ (auto); a concrete zone is forwarded as-is.
		if standbyAz := d.Get("standby_az").(string); standbyAz != "" && standbyAz != "auto" {
			request["StandbyAZ"] = standbyAz
		}
		// The arch call establishes the standby zone placement (the StandbyAZ
		// parameter above), so it consumes the whole standby_az change. Repeating
		// the change via ModifyDBClusterPrimaryZone would only trigger the same
		// zone migration again and surface InvalidZoneId.Same.
		standbyAzConsumedByArchUpgrade = true

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		// wait cluster status change from StandbyTransing to running
		stateConf := helper.BuildStateConf([]string{"StandbyTransing"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), hotStandbyArchWaitDelay, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("standby_az") && !standbyAzConsumedByArchUpgrade {
		action := "ModifyDBClusterPrimaryZone"
		standbyAz := d.Get("standby_az").(string)
		request := map[string]interface{}{
			"DBClusterId": d.Id(),
			"ZoneId":      standbyAz,
			"ZoneType":    "Standby",
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		// wait cluster status change from ClassChanging/ConfigSwitching to running
		stateConf := helper.BuildStateConf([]string{"StandbyTransing"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 4*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("resource_group_id") {
		action := "ModifyDBClusterResourceGroup"
		newResourceGroup := d.Get("resource_group_id").(string)
		request := map[string]interface{}{
			"DBClusterId":        d.Id(),
			"NewResourceGroupId": newResourceGroup,
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("global_security_group_list") {
		action := "ModifyGlobalSecurityIPGroupRelation"
		globalSecurityGroupIds := convert.ExpandStringList(d.Get("global_security_group_list").(*schema.Set).List())
		globalSecurityGroupIdStr := strings.Join(globalSecurityGroupIds[:], helper.CommaSeparated)
		request := map[string]interface{}{
			"RegionId":              client.RegionId,
			"DBClusterId":           d.Id(),
			"GlobalSecurityGroupId": globalSecurityGroupIdStr,
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidDBCluster.NotFound"}) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.ProviderERROR)
		}
	}

	d.Partial(false)
	return resourceClusterRead(d, meta)
}

func polarDBParameterModificationPendingStates() []string {
	return []string{"ConfigSwitching", "Maintaining", "Rebooting"}
}

func resourceClusterRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	polarDBService := Service{client}

	clusterAttribute, err := polarDBService.DescribePolarDBClusterAttribute(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	cluster, err := polarDBService.DescribePolarDBCluster(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	whiteList, err := polarDBService.DescribeDBClusterAccessWhitelist(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	defaultSecurityIps := make([]string, 0)
	dbClusterIPArrays := make([]map[string]interface{}, 0)
	inDBClusterIPArrays := make([]map[string]interface{}, 0)
	if v, ok := d.GetOk("db_cluster_ip_array"); ok {
		for _, e := range v.(*schema.Set).List() {
			inDBClusterIPArrays = append(inDBClusterIPArrays, e.(map[string]interface{}))
		}
	}
	for _, white := range whiteList.Items.DBClusterIPArray {
		if white.DBClusterIPArrayAttribute == "hidden" {
			continue
		}
		// Judge whether input parameters are passed into modify_mode, if there is a modify_mode parameter is based on
		// db_cluster_ip_array_name、security_ips determines whether the whitelist is the same and assigns a local modify_mode
		modifyMode := ""
		for _, temp := range inDBClusterIPArrays {
			if temp["db_cluster_ip_array_name"] == nil || temp["security_ips"] == nil {
				continue
			}
			if temp["db_cluster_ip_array_name"] == white.DBClusterIPArrayName &&
				arrValueEqual(convertPolarDBIpsSetListToString(temp["security_ips"].(*schema.Set)), convertPolarDBIpsSetToString(white.SecurityIps)) {
				if temp["modify_mode"] != nil {
					modifyMode = temp["modify_mode"].(string)
				}
			}
		}
		clusterIdItem := map[string]interface{}{
			"db_cluster_ip_array_name": white.DBClusterIPArrayName,
			"security_ips":             convertPolarDBIpsSetToString(white.SecurityIps),
		}
		if modifyMode != "" {
			clusterIdItem["modify_mode"] = modifyMode
		}
		dbClusterIPArrays = append(dbClusterIPArrays, clusterIdItem)
		if white.DBClusterIPArrayName == "default" {
			defaultSecurityIps = convertPolarDBIpsSetToString(white.SecurityIps)
		}
	}
	d.Set("db_cluster_ip_array", dbClusterIPArrays)
	d.Set("security_ips", defaultSecurityIps)
	//describe endpoints
	var connectionString, port string
	endpoints, err := polarDBService.DescribePolarDBInstanceNetInfo(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	for _, endpoint := range endpoints {
		if endpoint.EndpointType == "Cluster" {
			for _, item := range endpoint.AddressItems {
				if item.NetType == "Private" {
					connectionString = item.ConnectionString
					port = item.Port
					break
				}
			}
		}
	}
	if connectionString == "" {
		// Compatible with the new logic of cloud products, if there is a cluster address, return the connection_string and port of the cluster address, and if not, return the primary address
		for _, endpoint := range endpoints {
			if endpoint.EndpointType == "Primary" {
				for _, item := range endpoint.AddressItems {
					if item.NetType == "Private" {
						connectionString = item.ConnectionString
						port = item.Port
						break
					}
				}
			}
		}
	}
	d.Set("connection_string", connectionString)
	d.Set("port", port)

	d.Set("vswitch_id", clusterAttribute.VSwitchId)
	d.Set("pay_type", getChargeType(clusterAttribute.PayType))
	// `modify_type` only rides Create/Update requests and is never returned by
	// the API; seed the default so states created or imported before it was
	// tracked keep a clean plan too.
	if d.Get("modify_type").(string) == "" {
		d.Set("modify_type", resourceClusterDefaultModifyType)
	}
	d.Set("description", clusterAttribute.DBClusterDescription)
	d.Set("db_type", clusterAttribute.DBType)
	d.Set("db_version", clusterAttribute.DBVersion)
	d.Set("maintain_time", clusterAttribute.MaintainTime)
	// Only compare the main availability zone, and randomly allocate backup availability zones in the background
	if len(clusterAttribute.DBNodes) > 0 {
		d.Set("zone_id", clusterAttribute.DBNodes[0].ZoneId)
	}
	// db_node_count normal nodes, excluding backend generated sensitive nodes
	dbNodeCount := len(clusterAttribute.DBNodes)
	if clusterAttribute.ServerlessType == "SteadyServerless" {
		for _, nodes := range clusterAttribute.DBNodes {
			if nodes.ServerlessType != "SteadyServerless" {
				dbNodeCount--
			}
		}
	}
	// `db_node_count` is only written for non-distributed clusters below: for
	// distributed topologies it would collide with `cn_node_num`/`dn_node_num`
	// (ConflictsWith) in the config generated on import.
	d.Set("resource_group_id", clusterAttribute.ResourceGroupId)
	d.Set("deletion_lock", clusterAttribute.DeletionLock)
	d.Set("creation_category", clusterAttribute.Category)
	d.Set("vpc_id", clusterAttribute.VPCId)
	d.Set("status", clusterAttribute.DBClusterStatus)
	d.Set("create_time", clusterAttribute.CreationTime)

	tags, err := polarDBService.DescribeTags(d.Id(), "cluster")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", polarDBService.tagsToMap(tags))

	if clusterAttribute.PayType == string(Prepaid) {
		clusterAutoRenew, err := polarDBService.DescribePolarDBAutoRenewAttribute(d.Id())
		if err != nil {
			if errs.NotFoundError(err) {
				d.SetId("")
				return nil
			}
			return errs.WrapError(err)
		}
		renewPeriod := 1
		if clusterAutoRenew != nil {
			renewPeriod = clusterAutoRenew.Duration
		}
		if clusterAutoRenew != nil && clusterAutoRenew.PeriodUnit == string(Year) {
			renewPeriod = renewPeriod * 12
		}
		d.Set("auto_renew_period", renewPeriod)
		//period, err := helper.ComputePeriodByUnit(clusterAttribute.CreationTime, clusterAttribute.ExpireTime, d.Get("period").(int), "Month")
		//if err != nil {
		//	return errs.WrapError(err)
		//}
		//d.Set("period", period)
		d.Set("renewal_status", clusterAutoRenew.RenewalStatus)
	}

	if err = polarDBService.RefreshParameters(d); err != nil {
		return errs.WrapError(err)
	}

	clusterCollectStatus, err := polarDBService.DescribeDBAuditLogCollectorStatus(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("collector_status", clusterCollectStatus)

	clusterTDEStatus, err := polarDBService.DescribeDBClusterTDE(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tde_status", clusterTDEStatus["TDEStatus"])
	d.Set("encrypt_new_tables", clusterTDEStatus["EncryptNewTables"])
	d.Set("encryption_key", clusterTDEStatus["EncryptionKey"])
	d.Set("tde_region", clusterTDEStatus["TDERegion"])
	d.Set("automatic_rotation", clusterTDEStatus["AutomaticRotation"])
	d.Set("rotation_interval", clusterTDEStatus["RotationInterval"])
	tdeRegion := ""
	if v, ok := clusterTDEStatus["TDERegion"]; ok {
		tdeRegion = fmt.Sprint(v)
	}
	// Check if the current TDE is enabled, and then call the interface if it is enabled
	if "Disabled" != clusterTDEStatus["TDEStatus"].(string) {
		roleArnObj, err := polarDBService.CheckKMSAuthorized(d.Id(), tdeRegion)
		if err != nil {
			return errs.WrapError(err)
		}
		d.Set("role_arn", roleArnObj["RoleArn"])
	}
	securityGroups, err := polarDBService.DescribeDBSecurityGroups(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("security_group_ids", securityGroups)
	clusterInfo, err := polarDBService.DescribeDBClusterAttribute(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	_, hasCnNodeClass := d.GetOk("cn_node_class")
	_, hasDnNodeClass := d.GetOk("dn_node_class")
	isDistributed := hasCnNodeClass || hasDnNodeClass
	// On import, cn_node_class/dn_node_class are absent from state, so detect
	// distributed clusters from the API response instead
	if !isDistributed {
		if v, ok := clusterInfo["CnNodeCount"]; ok && v != nil {
			cnNodeCountVal, cnNodeCountErr := convert.FormatInt(v)
			if cnNodeCountErr != nil {
				return cnNodeCountErr
			}
			if cnNodeCountVal > 0 {
				isDistributed = true
			}
		}
		if !isDistributed {
			if v, ok := clusterInfo["DnNodeCount"]; ok && v != nil {
				dnNodeCountVal, dnNodeCountErr := convert.FormatInt(v)
				if dnNodeCountErr != nil {
					return dnNodeCountErr
				}
				if dnNodeCountVal > 0 {
					isDistributed = true
				}
			}
		}
	}
	if isDistributed {
		if dbNodes, ok := clusterInfo["DBNodes"].([]interface{}); ok && len(dbNodes) > 0 {
			cnNodeIds := make([]string, 0)
			dnNodeIds := make([]string, 0)
			cnSubGroups := map[string]struct{}{}
			dnSubGroups := map[string]struct{}{}
			cnNodeClass := ""
			dnNodeClass := ""
			topologyValid := true
			for _, node := range dbNodes {
				nodeMap, ok := node.(map[string]interface{})
				if !ok {
					topologyValid = false
					break
				}
				nodeType, err := classifyPolarDBDistributedNode(nodeMap)
				if err != nil {
					topologyValid = false
					break
				}
				nodeClass, _ := nodeMap["DBNodeClass"].(string)
				nodeId, _ := nodeMap["DBNodeId"].(string)
				subGroupName, _ := nodeMap["SubGroupName"].(string)
				if subGroupName == "" {
					topologyValid = false
					break
				}
				if nodeType == "cn" {
					cnSubGroups[subGroupName] = struct{}{}
					if cnNodeClass == "" && nodeClass != "" {
						cnNodeClass = nodeClass
					}
					if nodeId != "" {
						cnNodeIds = append(cnNodeIds, nodeId)
					}
				} else {
					dnSubGroups[subGroupName] = struct{}{}
					if dnNodeClass == "" && nodeClass != "" {
						dnNodeClass = nodeClass
					}
					if nodeId != "" {
						dnNodeIds = append(dnNodeIds, nodeId)
					}
				}
			}
			if _, cnCountOk := clusterInfo["CnNodeCount"]; cnCountOk {
				if _, dnCountOk := clusterInfo["DnNodeCount"]; dnCountOk && validatePolarDBDistributedNodeCounts(clusterInfo, len(cnSubGroups), len(dnSubGroups)) != nil {
					topologyValid = false
				}
			}
			// These distributed response fields are newer than the published
			// OpenAPI model. An incomplete response must not break refresh;
			// retain the existing state and retry flattening on the next Read.
			if topologyValid {
				if cnNodeClass != "" {
					d.Set("cn_node_class", cnNodeClass)
				}
				if dnNodeClass != "" {
					d.Set("dn_node_class", dnNodeClass)
				}
				d.Set("cn_node_ids", cnNodeIds)
				d.Set("dn_node_ids", dnNodeIds)
			}
		}
		if v, ok := clusterInfo["CnNodeCount"]; ok && v != nil {
			cn_node_numVal, err := convert.FormatInt(v)
			if err != nil {
				return err
			}
			d.Set("cn_node_num", cn_node_numVal)
		}
		if v, ok := clusterInfo["DnNodeCount"]; ok && v != nil {
			dn_node_numVal, err := convert.FormatInt(v)
			if err != nil {
				return err
			}
			d.Set("dn_node_num", dn_node_numVal)
		}
	} else {
		// Only set db_node_class for non-distributed clusters
		d.Set("db_node_class", cluster.DBNodeClass)
		d.Set("db_node_count", dbNodeCount)
		// cn_node_ids/dn_node_ids are distributed-only; seed empty sets so they
		// are known (not "(known after apply)") in the plan after import, keeping
		// the import round-trip verification clean.
		d.Set("cn_node_ids", []interface{}{})
		d.Set("dn_node_ids", []interface{}{})
	}
	if clusterInfo["StorageType"] != nil {
		d.Set("storage_type", convertPolarDBStorageTypeDescribeRequest(clusterInfo["StorageType"].(string)))
	}
	if clusterInfo["ProvisionedIops"] != nil {
		d.Set("provisioned_iops", clusterInfo["ProvisionedIops"].(json.Number).String())
	}
	if clusterInfo["StorageSpace"] != nil {
		resultStorageSpace, _ := clusterInfo["StorageSpace"].(json.Number).Int64()
		var storageSpace = resultStorageSpace / 1024 / 1024 / 1024
		d.Set("storage_space", storageSpace)
	}
	if clusterInfo["StoragePayType"] != nil {
		d.Set("storage_pay_type", getChargeType(clusterInfo["StoragePayType"].(string)))
	}
	if clusterInfo["DynamoDB"] != nil {
		d.Set("enable_dynamodb", convertPolarDBEnableDynamoDBReadResponse(clusterInfo["DynamoDB"].(string)))
	}
	if clusterInfo["ServerlessType"] != nil {
		d.Set("serverless_type", clusterInfo["ServerlessType"].(string))
		serverlessInfo, err := polarDBService.DescribeDBClusterServerlessConfig(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		scale_minVal, err := convert.FormatInt(serverlessInfo["ScaleMin"])
		if err != nil {
			return err
		}
		d.Set("scale_min", scale_minVal)
		scale_maxVal, err := convert.FormatInt(serverlessInfo["ScaleMax"])
		if err != nil {
			return err
		}
		d.Set("scale_max", scale_maxVal)
		scale_ro_num_minVal, err := convert.FormatInt(serverlessInfo["ScaleRoNumMin"])
		if err != nil {
			return err
		}
		d.Set("scale_ro_num_min", scale_ro_num_minVal)
		scale_ro_num_maxVal, err := convert.FormatInt(serverlessInfo["ScaleRoNumMax"])
		if err != nil {
			return err
		}
		d.Set("scale_ro_num_max", scale_ro_num_maxVal)
		d.Set("allow_shut_down", serverlessInfo["AllowShutDown"])
		seconds_until_auto_pauseVal, err := convert.FormatInt(serverlessInfo["SecondsUntilAutoPause"])
		if err != nil {
			return err
		}
		d.Set("seconds_until_auto_pause", seconds_until_auto_pauseVal)
		scale_ap_ro_num_minVal, err := convert.FormatInt(serverlessInfo["ScaleApRoNumMin"])
		if err != nil {
			return err
		}
		d.Set("scale_ap_ro_num_min", scale_ap_ro_num_minVal)
		scale_ap_ro_num_maxVal, err := convert.FormatInt(serverlessInfo["ScaleApRoNumMax"])
		if err != nil {
			return err
		}
		d.Set("scale_ap_ro_num_max", scale_ap_ro_num_maxVal)
		d.Set("serverless_rule_mode", serverlessInfo["ServerlessRuleMode"])
		serverless_rule_cpu_shrink_thresholdVal, err := convert.FormatInt(serverlessInfo["ServerlessRuleCpuShrinkThreshold"])
		if err != nil {
			return err
		}
		d.Set("serverless_rule_cpu_shrink_threshold", serverless_rule_cpu_shrink_thresholdVal)
		serverless_rule_cpu_enlarge_thresholdVal, err := convert.FormatInt(serverlessInfo["ServerlessRuleCpuEnlargeThreshold"])
		if err != nil {
			return err
		}
		d.Set("serverless_rule_cpu_enlarge_threshold", serverless_rule_cpu_enlarge_thresholdVal)
		serverlessSwitch := ""
		if v, ok := serverlessInfo["Switch"]; ok {
			serverlessSwitch = fmt.Sprint(v)
			d.Set("serverless_steady_switch", convertPolarDBServerlessSteadySwitchReadResponse(serverlessSwitch))
		}
	}
	if v, ok := d.GetOk("db_node_id"); ok && v.(string) != "" {
		dbNodeIdIndex := v.(string)
		if len(dbNodeIdIndex) > 2 {
			for _, nodes := range clusterAttribute.DBNodes {
				if nodes.DBNodeId == dbNodeIdIndex {
					d.Set("db_node_id", nodes.DBNodeId)
					d.Set("hot_replica_mode", nodes.HotReplicaMode)
				}
			}
		} else {
			d.Set("db_node_id", dbNodeIdIndex)
			dbNodeIdIndexValue, err := convert.FormatInt(dbNodeIdIndex)
			if err != nil {
				return err
			}
			d.Set("hot_replica_mode", clusterAttribute.DBNodes[dbNodeIdIndexValue].HotReplicaMode)
		}
	}
	creationCategory, categoryOk := d.GetOk("creation_category")
	DBRevisionVersionList := make([]map[string]interface{}, 0)
	if dbType, ok := d.GetOk("db_type"); ok && dbType.(string) == "MySQL" && (creationCategory == "Normal" || creationCategory == "NormalMultimaster" || !categoryOk) {
		availableVersion, err := polarDBService.DescribeDBClusterAvailableVersion(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		for _, versionList := range availableVersion.DBRevisionVersionList {
			versionListItem := map[string]interface{}{
				"release_type":          versionList.ReleaseType,
				"revision_version_name": versionList.RevisionVersionName,
				"revision_version_code": versionList.RevisionVersionCode,
				"release_note":          versionList.ReleaseNote,
			}
			DBRevisionVersionList = append(DBRevisionVersionList, versionListItem)
		}
	}
	d.Set("db_revision_version_list", DBRevisionVersionList)
	d.Set("target_db_revision_version_code", d.Get("target_db_revision_version_code"))
	d.Set("compress_storage", clusterAttribute.CompressStorageMode)
	d.Set("hot_standby_cluster", convertPolarDBHotStandbyClusterStatusReadResponse(clusterAttribute.HotStandbyCluster))
	d.Set("strict_consistency", clusterAttribute.StrictConsistency)

	standbyAz, err := polarDBService.DescribeDBClusterStandbyAz(d, DefaultTimeoutMedium)
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("standby_az", standbyAz)

	versionInfo, err := polarDBService.DescribeDBClusterVersion(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("db_minor_version", versionInfo["DBMinorVersion"])

	globalSecurityGroupIds, err := polarDBService.DescribePolarDBGlobalSecurityGroupIds(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("global_security_group_list", globalSecurityGroupIds)

	return nil
}

func resourceClusterDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	polarDBService := Service{client}

	cluster, err := polarDBService.DescribePolarDBClusterAttribute(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}

	// Pre paid cluster can not be release.
	if PayType(cluster.PayType) == Prepaid {
		return errs.WrapError(errs.Error("At present, 'Prepaid' instance cannot be deleted and must wait it to be expired and release it automatically."))
	}

	request := polardb.CreateDeleteDBClusterRequest()
	request.RegionId = client.RegionId
	request.DBClusterId = d.Id()
	if v, ok := d.GetOk("backup_retention_policy_on_cluster_deletion"); ok && v.(string) != "" {
		request.BackupRetentionPolicyOnClusterDeletion = v.(string)
	}
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		raw, err := client.WithPolarDBClient(func(polarDBClient *polardb.Client) (interface{}, error) {
			return polarDBClient.DeleteDBCluster(request)
		})

		if err != nil && !errs.NotFoundError(err) {
			if errs.IsExpectedErrors(err, []string{"OperationDenied.DBClusterStatus", "OperationDenied.PolarDBClusterStatus", "OperationDenied.ReadPolarDBClusterStatus"}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{"Creating", "Running", "Deleting"}, []string{}, d.Timeout(schema.TimeoutDelete), 1*time.Minute, polarDBService.PolarDBClusterStateRefreshFunc(d.Id(), []string{}))
	if _, err = stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

// polarDBClusterDbMinorVersionInputs lists the db_minor_version values the
// CreateDBCluster contract accepts; the parameter only takes effect for MySQL
// 8.0 clusters. Creation input is validated against this list in the
// resource's CustomizeDiff (plan time) instead of a schema ValidateFunc,
// which would also reject the engine-versioned values DescribeDBClusterVersion
// reports back into state.
var polarDBClusterDbMinorVersionInputs = []string{"8.0.1", "8.0.2"}

func validatePolarDBClusterDbMinorVersionInput(value string) error {
	for _, accepted := range polarDBClusterDbMinorVersionInputs {
		if value == accepted {
			return nil
		}
	}
	return fmt.Errorf("expected db_minor_version to be one of %v, got %s", polarDBClusterDbMinorVersionInputs, value)
}

// polarDBClusterDbMinorVersionDiffSuppress keeps a read-back kernel version in
// state from planning a replacement: the creation-input space (8.0.1/8.0.2)
// cannot express it, so recreating the cluster would never converge, and
// revision upgrades are owned by target_db_revision_version_code.
//
// Suppression is decided by the creation-input space instead of a read-back
// format regexp, which the service may extend without notice: only a state
// value outside that space counts as read-back, and only an empty or valid
// creation input in config is suppressed against it. Invalid config values
// stay visible so the CustomizeDiff validation fails the plan, and changes
// between two creation inputs keep producing a ForceNew diff as long as the
// state still holds a creation input.
//
// An empty old value is the initial creation, not a service read-back: the
// attribute is Optional+Computed and the SDK diffs the zero value against the
// configured input on create, so suppressing there would drop DBMinorVersion
// from the plan and the CreateDBCluster request.
func polarDBClusterDbMinorVersionDiffSuppress(_, old, new string, _ *schema.ResourceData) bool {
	if old == "" {
		return false
	}
	if new != "" && validatePolarDBClusterDbMinorVersionInput(new) != nil {
		return false
	}
	return validatePolarDBClusterDbMinorVersionInput(old) != nil
}

func buildPolarDBCreateRequest(d *schema.ResourceData, meta interface{}) (map[string]interface{}, error) {
	client := meta.(*connectivity.AliyunClient)
	vpcService := VpcService{client}

	request := map[string]interface{}{
		"RegionId":             client.RegionId,
		"DBType":               helper.Trim(d.Get("db_type").(string)),
		"DBVersion":            helper.Trim(d.Get("db_version").(string)),
		"DBClusterDescription": d.Get("description").(string),
		"ClientToken":          helper.BuildClientToken("CreateDBCluster"),
		"CreationCategory":     d.Get("creation_category").(string),
		"CloneDataPoint":       d.Get("clone_data_point").(string),
	}

	if v, ok := d.GetOk("db_node_class"); ok && v.(string) != "" {
		request["DBNodeClass"] = v.(string)
	}
	if v, ok := d.GetOk("cn_node_class"); ok && v.(string) != "" {
		request["CnNodeClass"] = v.(string)
	}
	if v, ok := d.GetOk("dn_node_class"); ok && v.(string) != "" {
		request["DnNodeClass"] = v.(string)
	}
	if v, ok := d.GetOk("cn_node_num"); ok {
		request["CnNodeNum"] = v.(int)
	}
	if v, ok := d.GetOk("dn_node_num"); ok {
		request["DnNodeNum"] = v.(int)
	}

	v, exist := d.GetOk("creation_option")
	db, ok := d.GetOk("db_type")
	dbv, dbvok := d.GetOk("db_version")

	if exist && v.(string) == "CloneFromPolarDB" {
		request["SourceResourceId"] = d.Get("source_resource_id").(string)
		request["CreationOption"] = d.Get("creation_option").(string)
	}

	if exist && v.(string) == "CloneFromRDS" {
		request["CloneDataPoint"] = "LATEST"
	}

	if exist && v.(string) == "CreateGdnStandby" {
		if ok && db.(string) == "MySQL" {
			if dbvok && dbv.(string) == "8.0" {
				request["CreationOption"] = d.Get("creation_option").(string)
				request["GDNId"] = d.Get("gdn_id").(string)
			}
		}
	}

	if exist && v.(string) == "CloneFromRDS" {
		if ok && db.(string) == "MySQL" {
			request["CreationOption"] = d.Get("creation_option").(string)
			request["SourceResourceId"] = d.Get("source_resource_id").(string)
		}
	}

	if exist && v.(string) == "MigrationFromRDS" {
		request["CreationOption"] = d.Get("creation_option").(string)
		request["SourceResourceId"] = d.Get("source_resource_id").(string)
	}

	if exist && v.(string) == "RecoverFromRecyclebin" {
		request["CreationOption"] = d.Get("creation_option").(string)
		request["SourceResourceId"] = d.Get("source_resource_id").(string)
	}

	if exist && v.(string) == "UpgradeFromPolarDB" {
		request["CreationOption"] = d.Get("creation_option").(string)
		request["SourceResourceId"] = d.Get("source_resource_id").(string)
	}

	if v, ok := d.GetOk("storage_type"); ok && v.(string) != "" {
		request["StorageType"] = d.Get("storage_type").(string)
	}
	if v, ok := d.GetOk("db_minor_version"); ok && v.(string) != "" {
		// Creation input follows the CreateDBCluster contract; plan-time
		// validation lives in CustomizeDiff. This is only a backstop: skip the
		// parameter for values outside the creation-input space (an engine
		// read-back carried in state when another ForceNew attribute drives the
		// replacement) instead of failing Create after the old cluster is
		// already destroyed, and let the service pick its default.
		if validatePolarDBClusterDbMinorVersionInput(v.(string)) == nil {
			request["DBMinorVersion"] = v.(string)
		}
	}
	if v, ok := d.GetOk("target_minor_version"); ok && v.(string) != "" {
		request["TargetMinorVersion"] = v.(string)
	}
	if v, ok := d.GetOk("provisioned_iops"); ok && v.(string) != "" {
		request["ProvisionedIops"], _ = strconv.ParseInt(v.(string), 10, 64)
	}
	if v, ok := d.GetOk("storage_space"); ok && v.(int) != 0 {
		request["StorageSpace"] = d.Get("storage_space").(int)
	}
	if v, ok := d.GetOk("storage_pay_type"); ok && v.(string) != "" {
		if v.(string) == string(PrePaid) {
			request["StoragePayType"] = string(Prepaid)
		}
		if v.(string) == string(PostPaid) {
			request["StoragePayType"] = string(Postpaid)
		}
	}

	if v, ok := d.GetOk("hot_standby_cluster"); ok && v.(string) != "" {
		request["HotStandbyCluster"] = d.Get("hot_standby_cluster").(string)
	}

	if v, ok := d.GetOk("creation_category"); ok && v.(string) != "" {
		if v.(string) == "SENormal" {
			if w, ok := d.GetOk("hot_standby_cluster"); ok && w.(string) != "" {
				if w.(string) == "ON" {
					// 标准版：STANDBY=开启；OFF=关闭；集群版：ON=开启；OFF=关闭；
					request["HotStandbyCluster"] = "STANDBY"
				}
			}

		}
	}

	if v, ok := d.GetOk("strict_consistency"); ok && v.(string) != "" {
		request["StrictConsistency"] = d.Get("strict_consistency").(string)
	}

	if v, ok := d.GetOk("resource_group_id"); ok && v.(string) != "" {
		request["ResourceGroupId"] = v.(string)
	}

	if zone, ok := d.GetOk("zone_id"); ok && helper.Trim(zone.(string)) != "" {
		request["ZoneId"] = helper.Trim(zone.(string))
	}

	if standbyAz, ok := d.GetOk("standby_az"); ok && helper.Trim(standbyAz.(string)) != "" {
		request["StandbyAZ"] = helper.Trim(standbyAz.(string))
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		request["VPCId"] = v.(string)
	}

	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v.(string)
	}

	if request["VSwitchId"] != nil {
		request["ClusterNetworkType"] = strings.ToUpper(string(Vpc))
		if request["ZoneId"] == nil || request["VPCId"] == nil {
			// check vswitchId in zone
			vsw, err := vpcService.DescribeVSwitch(request["VSwitchId"].(string))
			if err != nil {
				return nil, errs.WrapError(err)
			}

			if v, ok := request["ZoneId"].(string); !ok || v == "" {
				request["ZoneId"] = vsw.ZoneId
			} else if request["ZoneId"] != vsw.ZoneId {
				return nil, errs.WrapError(errs.Error("The specified vswitch %s isn't in the zone %s.", vsw.VSwitchId, request["ZoneId"]))
			}

			if v, ok := request["VPCId"].(string); !ok || v == "" {
				request["VPCId"] = vsw.VpcId
			}
		}
	}

	payType := helper.Trim(d.Get("pay_type").(string))
	request["PayType"] = string(Postpaid)
	if payType == string(PrePaid) {
		request["PayType"] = string(Prepaid)
	}
	if PayType(request["PayType"].(string)) == Prepaid {
		period := d.Get("period").(int)
		request["UsedTime"] = strconv.Itoa(period)
		request["Period"] = string(Month)
		if period > 9 {
			request["UsedTime"] = strconv.Itoa(period / 12)
			request["Period"] = string(Year)
		}
		if d.Get("renewal_status").(string) != string(RenewNotRenewal) {
			request["AutoRenew"] = requests.Boolean(strconv.FormatBool(true))
		} else {
			request["AutoRenew"] = requests.Boolean(strconv.FormatBool(false))
		}
	}

	request["TDEStatus"] = requests.NewBoolean(convertPolarDBTdeStatusCreateRequest(d.Get("tde_status").(string)))

	if v, ok := d.GetOk("serverless_type"); ok && v.(string) == "AgileServerless" {
		request["ServerlessType"] = d.Get("serverless_type").(string)

		if v, ok := d.GetOk("scale_min"); ok {
			scaleMin := v.(int)
			request["ScaleMin"] = strconv.Itoa(scaleMin)
		}
		if v, ok := d.GetOk("scale_max"); ok {
			scaleMax := v.(int)
			request["ScaleMax"] = strconv.Itoa(scaleMax)
		}
		if v, ok := d.GetOk("allow_shut_down"); ok && v.(string) != "" {
			request["AllowShutDown"] = d.Get("allow_shut_down").(string)
		}
		scaleRoNumMin := d.Get("scale_ro_num_min")
		if scaleRoNumMin != nil {
			request["ScaleRoNumMin"] = scaleRoNumMin
		}
		scaleRoNumMax := d.Get("scale_ro_num_max")
		if scaleRoNumMax != nil {
			request["ScaleRoNumMax"] = scaleRoNumMax
		}

	}

	if v, ok := d.GetOk("proxy_type"); ok {
		request["ProxyType"] = v.(string)
	}

	if v, ok := d.GetOk("proxy_class"); ok {
		request["ProxyClass"] = v.(string)
	}

	if v, ok := d.GetOk("loose_polar_log_bin"); ok {
		request["LoosePolarLogBin"] = v.(string)
	}

	if v, ok := d.GetOk("db_node_num"); ok {
		request["DBNodeNum"] = v.(int)
	}

	if v, ok := d.GetOk("parameter_group_id"); ok {
		request["ParameterGroupId"] = v.(string)
	}
	if v, ok := d.GetOkExists("lower_case_table_names"); ok {
		request["LowerCaseTableNames"] = v.(int)
	}

	if v, ok := d.GetOk("default_time_zone"); ok {
		request["DefaultTimeZone"] = v.(string)
	}

	if v, ok := d.GetOk("security_ips"); ok {
		ipList := convert.ExpandStringList(v.(*schema.Set).List())
		ipstr := strings.Join(ipList[:], helper.CommaSeparated)
		request["SecurityIPList"] = ipstr
	}

	if v, ok := d.GetOk("loose_xengine"); ok {
		request["LooseXEngine"] = v.(string)
		if l, ok := d.GetOk("loose_xengine_use_memory_pct"); ok && v.(string) == "ON" {
			looseXEngineUseMemoryPct := l.(int)
			request["LooseXEngineUseMemoryPct"] = strconv.Itoa(looseXEngineUseMemoryPct)
		}
	}

	return request, nil
}

func convertPolarDBTdeStatusCreateRequest(source string) bool {
	switch source {
	case "Enabled":
		return true
	}
	return false
}

func convertPolarDBTdeStatusUpdateRequest(source string) string {
	switch source {
	case "Enabled":
		return "Enable"
	}
	return "Disable"
}

func convertPolarDBPayTypeUpdateRequest(source string) string {
	switch source {
	case "PrePaid":
		return "Prepaid"
	}
	return "Postpaid"
}
func convertPolarDBSubCategoryUpdateRequest(source string) string {
	switch source {
	case "Exclusive":
		return "normal_exclusive"
	}
	return "normal_general"
}
func convertPolarDBStorageTypeDescribeRequest(source string) string {
	switch source {
	case "HighPerformance":
		return "PSL5"
	case "Standard":
		return "PSL4"
	case "essdpl0":
		return "ESSDPL0"
	case "essdpl1":
		return "ESSDPL1"
	case "essdpl2":
		return "ESSDPL2"
	case "essdpl3":
		return "ESSDPL3"
	case "essdautopl":
		return "ESSDAUTOPL"
	}
	return source
}

func convertPolarDBServerlessSteadySwitchReadResponse(source string) string {
	switch source {
	case "1":
		return "ON"
	}
	return "OFF"
}

func IsContain(items []string, item string) bool {
	for _, eachItem := range items {
		if eachItem == item {
			return true
		}
	}
	return false
}

func validateMaintainTimeRange(v interface{}, k string) (ws []string, errors []error) {
	value := v.(string)
	re := regexp.MustCompile(`^([01][0-9]|2[0-3]):00Z-([01][0-9]|2[0-3]):00Z$`)
	if !re.MatchString(value) {
		errors = append(errors, fmt.Errorf("The maintain_time must be on the hour. Example: 16:00Z-17:00Z"))
	} else {
		start, _ := strconv.Atoi(re.FindStringSubmatch(value)[1])
		end, _ := strconv.Atoi(re.FindStringSubmatch(value)[2])
		if end-start != 1 {
			errors = append(errors, fmt.Errorf(
				"The maintain_time interval must be 1 hour."))
		}
	}
	return
}

func convertPolarDBHotStandbyClusterStatusReadResponse(source string) string {
	switch source {
	case "StandbyClusterON":
		return "ON"
	case "equal":
		return "EQUAL"
	}
	return "OFF"
}

func convertPolarDBEnableDynamoDBReadResponse(source string) bool {
	switch source {
	case "ON":
		return true
	case "OFF":
		return false
	}
	return false
}

func classifyPolarDBDistributedNode(node map[string]interface{}) (string, error) {
	for _, key := range []string{"SubGroupType", "DBNodeType"} {
		value, ok := node[key]
		if !ok || value == nil {
			continue
		}
		switch strings.ToLower(fmt.Sprint(value)) {
		case "cn", "compute", "coordinator":
			return "cn", nil
		case "dn", "data", "storage":
			return "dn", nil
		}
	}
	// In legacy distributed responses IsPrimaryCN is present on every CN
	// (true for the primary and false for other CNs) and absent on DNs. Check
	// it before DBNodeRole because that field commonly contains Writer/Reader,
	// which describes replication role rather than CN/DN topology.
	if _, ok := node["IsPrimaryCN"]; ok {
		return "cn", nil
	}
	if value, ok := node["DBNodeRole"]; ok && value != nil && fmt.Sprint(value) != "" {
		switch strings.ToLower(fmt.Sprint(value)) {
		case "cn", "compute", "coordinator":
			return "cn", nil
		case "dn", "data", "storage":
			return "dn", nil
		default:
			return "", fmt.Errorf("unable to determine distributed node type for DBNodeId %q from DBNodeRole %q", fmt.Sprint(node["DBNodeId"]), fmt.Sprint(value))
		}
	}
	// Older DescribeDBClusterAttribute responses do not expose DBNodeType or
	// DBNodeRole. In that response shape, a node without IsPrimaryCN is a DN.
	nodeId, hasNodeId := node["DBNodeId"]
	nodeClass, hasNodeClass := node["DBNodeClass"]
	if hasNodeId && nodeId != nil && fmt.Sprint(nodeId) != "" && hasNodeClass && nodeClass != nil && fmt.Sprint(nodeClass) != "" {
		return "dn", nil
	}
	return "", fmt.Errorf("unable to determine distributed node type for DBNodeId %q: SubGroupType, DBNodeType, or DBNodeRole is required", fmt.Sprint(node["DBNodeId"]))
}

func validatePolarDBDistributedNodeCounts(clusterInfo map[string]interface{}, cnSubGroupCount, dnSubGroupCount int) error {
	expectedCnCount, expectedCnCountErr := convert.FormatInt(clusterInfo["CnNodeCount"])
	if expectedCnCountErr != nil {
		return expectedCnCountErr
	}
	expectedDnCount, expectedDnCountErr := convert.FormatInt(clusterInfo["DnNodeCount"])
	if expectedDnCountErr != nil {
		return expectedDnCountErr
	}
	if expectedCnCount != cnSubGroupCount || expectedDnCount != dnSubGroupCount {
		return fmt.Errorf("distributed node classification mismatch: API reports %d logical CN and %d logical DN nodes, classified %d CN and %d DN subgroups", expectedCnCount, expectedDnCount, cnSubGroupCount, dnSubGroupCount)
	}
	return nil
}

func countPolarDBDistributedSubGroups(nodes []map[string]interface{}) (int, error) {
	subGroups := map[string]struct{}{}
	for _, node := range nodes {
		rawSubGroupName, ok := node["SubGroupName"]
		if !ok || rawSubGroupName == nil || fmt.Sprint(rawSubGroupName) == "" {
			return 0, fmt.Errorf("SubGroupName is missing for DBNodeId %q", fmt.Sprint(node["DBNodeId"]))
		}
		subGroups[fmt.Sprint(rawSubGroupName)] = struct{}{}
	}
	return len(subGroups), nil
}

func reconcilePolarDBDistributedNodes(d *schema.ResourceData, client *connectivity.AliyunClient, service *Service) error {
	clusterInfo, err := service.DescribeDBClusterAttribute(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	countKeys := map[string]string{"cn": "CnNodeCount", "dn": "DnNodeCount"}
	needsTopology := d.HasChanges("cn_node_class", "dn_node_class")
	for _, nodeType := range []string{"cn", "dn"} {
		if !d.HasChange(nodeType + "_node_num") {
			continue
		}
		countKey := countKeys[nodeType]
		if _, ok := clusterInfo[countKey]; !ok {
			return errs.WrapError(fmt.Errorf("%s is missing from distributed cluster %s response", countKey, d.Id()))
		}
		nodeCount, err := convert.FormatInt(clusterInfo[countKey])
		if err != nil {
			return err
		}
		if d.Get(nodeType+"_node_num").(int) < nodeCount {
			needsTopology = true
		}
	}

	nodesByType := map[string][]map[string]interface{}{"cn": {}, "dn": {}}
	classesByType := map[string]string{}
	if needsTopology {
		nodesByType, classesByType, err = collectPolarDBDistributedNodes(clusterInfo, d.Id())
		if err != nil {
			return errs.WrapError(fmt.Errorf("cannot safely update distributed cluster topology: %s", err))
		}
		cnSubGroupCount, err := countPolarDBDistributedSubGroups(nodesByType["cn"])
		if err != nil {
			return errs.WrapError(err)
		}
		dnSubGroupCount, err := countPolarDBDistributedSubGroups(nodesByType["dn"])
		if err != nil {
			return errs.WrapError(err)
		}
		if err := validatePolarDBDistributedNodeCounts(clusterInfo, cnSubGroupCount, dnSubGroupCount); err != nil {
			return errs.WrapError(err)
		}
	}

	classChanged := false
	for _, nodeType := range []string{"cn", "dn"} {
		classKey := nodeType + "_node_class"
		targetClass := d.Get(classKey).(string)
		if d.HasChange(classKey) && targetClass != "" && targetClass != classesByType[nodeType] {
			if err := modifyPolarDBDistributedNodeClass(d, client, service, targetClass, nodesByType[nodeType]); err != nil {
				return err
			}
			classChanged = true
		}
	}

	// A class change and a resize may be requested in one apply. Refresh the
	// topology after the first phase so resize decisions never use stale state.
	if classChanged {
		clusterInfo, err = service.DescribeDBClusterAttribute(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		nodesByType, _, err = collectPolarDBDistributedNodes(clusterInfo, d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
	}

	for _, nodeType := range []string{"cn", "dn"} {
		countKey := nodeType + "_node_num"
		if !d.HasChange(countKey) {
			continue
		}
		targetCount := d.Get(countKey).(int)
		currentCount, currentCountErr := convert.FormatInt(clusterInfo[countKeys[nodeType]])
		if currentCountErr != nil {
			return currentCountErr
		}
		if targetCount == currentCount {
			continue
		}
		if err := resizePolarDBDistributedNodes(d, client, service, nodeType, targetCount-currentCount, nodesByType[nodeType]); err != nil {
			return err
		}
	}
	return nil
}

func collectPolarDBDistributedNodes(clusterInfo map[string]interface{}, clusterId string) (map[string][]map[string]interface{}, map[string]string, error) {
	dbNodes, ok := clusterInfo["DBNodes"].([]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("DBNodes is missing from distributed cluster %s", clusterId)
	}
	nodesByType := map[string][]map[string]interface{}{"cn": {}, "dn": {}}
	classesByType := map[string]string{}
	for _, item := range dbNodes {
		node, ok := item.(map[string]interface{})
		if !ok {
			return nil, nil, fmt.Errorf("invalid DBNodes item for distributed cluster %s", clusterId)
		}
		nodeType, err := classifyPolarDBDistributedNode(node)
		if err != nil {
			return nil, nil, err
		}
		nodesByType[nodeType] = append(nodesByType[nodeType], node)
		if classesByType[nodeType] == "" {
			classesByType[nodeType] = fmt.Sprint(node["DBNodeClass"])
		}
	}
	return nodesByType, classesByType, nil
}

func modifyPolarDBDistributedNodeClass(d *schema.ResourceData, client *connectivity.AliyunClient, service *Service, targetClass string, nodes []map[string]interface{}) error {
	action := "ModifyDBNodesClass"
	targetNodes := make([]map[string]interface{}, 0, len(nodes))
	seenSubGroups := map[string]struct{}{}
	for _, node := range nodes {
		rawSubGroupName, ok := node["SubGroupName"]
		if !ok || rawSubGroupName == nil || fmt.Sprint(rawSubGroupName) == "" {
			return errs.WrapError(fmt.Errorf("SubGroupName is missing while modifying distributed cluster %s node class", d.Id()))
		}
		subGroupName := fmt.Sprint(rawSubGroupName)
		if _, ok := seenSubGroups[subGroupName]; ok {
			continue
		}
		seenSubGroups[subGroupName] = struct{}{}
		targetNodes = append(targetNodes, map[string]interface{}{
			"DBNodeId":    subGroupName,
			"TargetClass": targetClass,
		})
	}
	request := map[string]interface{}{
		"RegionId":    client.RegionId,
		"DBClusterId": d.Id(),
		"DBNode":      targetNodes,
		"ModifyType":  d.Get("modify_type").(string),
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err := retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
		response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"InternalError", "OperationDenied.OrderProcessing"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{"ClassChanging", "ClassChanged"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, service.PolarDBClusterStateRefreshFunc(d.Id(), []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func resizePolarDBDistributedNodes(d *schema.ResourceData, client *connectivity.AliyunClient, service *Service, nodeType string, delta int, nodes []map[string]interface{}) error {
	dbNodeType := convertPolarDBNodeTypeToDBNodeType(nodeType)
	pendingState := "DBNodeCreating"
	if delta > 0 {
		request := polardb.CreateCreateDBNodesRequest()
		request.RegionId = client.RegionId
		request.DBClusterId = d.Id()
		request.DBNodeType = dbNodeType
		targetClass := d.Get(nodeType + "_node_class").(string)
		newNodes := make([]polardb.CreateDBNodesDBNode, delta)
		for i := range newNodes {
			newNodes[i].TargetClass = targetClass
		}
		request.DBNode = &newNodes
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			raw, err := client.WithPolarDBClient(func(polardbClient *polardb.Client) (interface{}, error) {
				return polardbClient.CreateDBNodes(request)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
	} else {
		deleteCount := -delta
		deleteSubGroupNames := selectPolarDBDistributedSubGroupsForDeletion(nodes, nodeType, d.Id(), deleteCount)
		if len(deleteSubGroupNames) != deleteCount {
			return errs.WrapError(fmt.Errorf("cannot select %d removable %s nodes from distributed cluster %s", deleteCount, strings.ToUpper(nodeType), d.Id()))
		}
		request := polardb.CreateDeleteDBNodesRequest()
		request.RegionId = client.RegionId
		request.DBClusterId = d.Id()
		request.DBNodeType = dbNodeType
		request.DBNodeId = &deleteSubGroupNames
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			raw, err := client.WithPolarDBClient(func(polardbClient *polardb.Client) (interface{}, error) {
				return polardbClient.DeleteDBNodes(request)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		pendingState = "DBNodeDeleting"
	}
	stateConf := helper.BuildStateConf([]string{pendingState}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, service.PolarDBClusterStateRefreshFunc(d.Id(), []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func selectPolarDBDistributedSubGroupsForDeletion(nodes []map[string]interface{}, _ string, clusterId string, count int) []string {
	type candidate struct {
		name         string
		creationTime string
	}
	candidates := map[string]candidate{}
	for _, node := range nodes {
		subGroupName, _ := node["SubGroupName"].(string)
		// The cluster-ID subgroup is the primary logical node for both CN and DN.
		if subGroupName == "" || subGroupName == clusterId {
			continue
		}
		creationTime := fmt.Sprint(node["CreationTime"])
		if existing, ok := candidates[subGroupName]; !ok || creationTime > existing.creationTime {
			candidates[subGroupName] = candidate{name: subGroupName, creationTime: creationTime}
		}
	}
	ordered := make([]candidate, 0, len(candidates))
	for _, item := range candidates {
		ordered = append(ordered, item)
	}
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].creationTime == ordered[j].creationTime {
			return ordered[i].name > ordered[j].name
		}
		return ordered[i].creationTime > ordered[j].creationTime
	})
	if count > len(ordered) {
		count = len(ordered)
	}
	result := make([]string, 0, count)
	for _, item := range ordered[:count] {
		result = append(result, item.name)
	}
	return result
}

func convertPolarDBNodeTypeToDBNodeType(source string) string {
	switch source {
	case "cn":
		return "Compute"
	case "dn":
		return "Data"
	}
	return source
}
