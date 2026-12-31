package rkvstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	r_kvstore "github.com/aliyun/alibaba-cloud-sdk-go/services/r-kvstore"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceAliCloudKvstoreInstance() *schema.Resource {
	return &schema.Resource{
		Create:        ResourceAliCloudKvstoreInstanceCreate,
		Read:          ResourceAliCloudKvstoreInstanceRead,
		Update:        ResourceAliCloudKvstoreInstanceUpdate,
		Delete:        ResourceAliCloudKvstoreInstanceDelete,
		CustomizeDiff: kvstoreInstanceResourceCustomizeDiff,
		Importer: &schema.ResourceImporter{
			State: func(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				// force_upgrade and order_type are operation-intent parameters
				// of ModifyInstanceSpec that no read API returns, so Read cannot
				// backfill them. Seed the schema defaults so imported state
				// matches the state of a resource created with an unmodified
				// config; the values survive the post-import Read refresh.
				// Reuse the schema Defaults instead of repeating the literals
				// so the two stay in sync.
				r := ResourceAliCloudKvstoreInstance()
				if err := d.Set("force_upgrade", r.Schema["force_upgrade"].Default); err != nil {
					return nil, err
				}
				if err := d.Set("order_type", r.Schema["order_type"].Default); err != nil {
					return nil, err
				}
				return []*schema.ResourceData{d}, nil
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(20 * time.Minute),
			Update: schema.DefaultTimeout(40 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{
			warnKvstoreCommunityBackupLog,
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("password"), cty.GetAttrPath("password_wo")),
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("kms_encrypted_password"), cty.GetAttrPath("password_wo")),
		},
		Schema: map[string]*schema.Schema{
			"additional_bandwidth": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"node_id": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringMatch(regexp.MustCompile(`^\S+$`), "must be a data shard name without surrounding whitespace"),
						},
						"bandwidth": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validation.IntAtLeast(0),
						},
					},
				},
			},
			"auto_renew": {
				Type:             schema.TypeBool,
				Optional:         true,
				DiffSuppressFunc: redisPostPaidDiffSuppressFunc,
			},
			"auto_renew_period": {
				Type:             schema.TypeInt,
				Optional:         true,
				Default:          1,
				ValidateFunc:     validators.IntBetween(1, 12),
				DiffSuppressFunc: redisPostPaidAndRenewDiffSuppressFunc,
			},
			"auto_use_coupon": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
				Default:  false,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return !d.IsNewResource()
				},
			},
			"backup_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"backup_period": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"backup_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"bandwidth": {
				Type:             schema.TypeInt,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: kvstoreBandwidthDiffSuppressFunc,
			},
			"bandwidth_burst": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"business_info": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"capacity": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			// lintignore: S006
			"config": {
				Type:          schema.TypeMap,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"parameters"},
				ValidateFunc:  validateRedisConfig,
			},
			"connection_domain": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"coupon_no": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"db_instance_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"instance_name"},
			},
			"instance_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"db_instance_name"},
				Deprecated:    "Field `instance_name` has been deprecated from version 1.101.0. Use `db_instance_name` instead.",
			},
			"dedicated_host_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"enable_backup_log": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"end_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"engine_version": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"2.8", "4.0", "5.0", "6.0", "7.0"}, false),
				Computed:     true,
			},
			"force_upgrade": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"global_instance": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
				Default:  false,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return !d.IsNewResource()
				},
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'PrePaid' instance. When set to true, the instance is converted to 'PostPaid' before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a PrePaid instance.",
			},
			"global_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"instance_class": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"instance_release_protection": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"instance_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Memcache", "Redis"}, false),
				Default:      "Redis",
			},
			"maintain_end_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"maintain_start_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"effective_time": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Immediately", "MaintainTime"}, false),
			},
			"node_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"MASTER_SLAVE", "STAND_ALONE", "double", "single"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return (old == "MASTER_SLAVE" && new == "double") ||
						(old == "double" && new == "MASTER_SLAVE") ||
						(old == "STAND_ALONE" && new == "single") ||
						(old == "single" && new == "STAND_ALONE")
				},
			},
			"order_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"UPGRADE", "DOWNGRADE"}, false),
				Default:      "UPGRADE",
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"password_wo": {
				Type:          schema.TypeString,
				Optional:      true,
				WriteOnly:     true,
				RequiredWith:  []string{"password_wo_version"},
				ConflictsWith: []string{"password", "kms_encrypted_password"},
			},
			"password_wo_version": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntAtLeast(1),
				RequiredWith: []string{"password_wo"},
			},
			"payment_type": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validators.StringInSlice([]string{"PostPaid", "PrePaid"}, false),
				ConflictsWith: []string{"instance_charge_type"},
			},
			"instance_charge_type": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validators.StringInSlice([]string{"PostPaid", "PrePaid"}, false),
				Deprecated:    "Field 'instance_charge_type' has been deprecated from version 1.101.0. Use 'payment_type' instead.",
				ConflictsWith: []string{"payment_type"},
			},
			"period": {
				Type:             schema.TypeString,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"1", "12", "2", "24", "3", "36", "4", "5", "6", "7", "8", "9"}, false),
				DiffSuppressFunc: redisPostPaidDiffSuppressFunc,
			},
			"port": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"private_connection_prefix": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"private_connection_port": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"private_ip": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"qps": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"restore_time": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"ssl_enable": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Disable", "Enable", "Update"}, false),
			},
			"ca_cert_download_url": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ca_cert_common_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ssl_expired_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"secondary_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_group_id": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: redisSecurityGroupIdDiffSuppressFunc,
			},
			"security_ip_group_attribute": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_ip_group_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"security_ips": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				MinItems: 1,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validators.StringLenAtLeast(1),
				},
			},
			"srcdb_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"vpc_auth_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Close", "Open"}, false),
				Default:      "Open",
			},
			"zone_id": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"availability_zone"},
			},
			"availability_zone": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'availability_zone' has been deprecated from version 1.101.0. Use 'zone_id' instead.",
				ConflictsWith: []string{"zone_id"},
			},
			"kms_encrypted_password": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: kmsDiffSuppressFunc,
			},
			"kms_encryption_context": {
				Type:     schema.TypeMap,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("kms_encrypted_password").(string) == ""
				},
				Elem: schema.TypeString,
			},
			"enable_public": {
				Type:       schema.TypeBool,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'enable_public' has been deprecated from version 1.101.0. Please use resource 'alicloud_kvstore_connection' instead.",
			},
			"connection_string_prefix": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field 'connection_string_prefix' has been deprecated from version 1.101.0. Please use resource 'alicloud_kvstore_connection' instead.",
			},
			"connection_string": {
				Type:       schema.TypeString,
				Computed:   true,
				Deprecated: "Field 'connection_string' has been deprecated from version 1.101.0. Please use resource 'alicloud_kvstore_connection' instead.",
			},
			"parameters": {
				Type: schema.TypeSet,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:       schema.TypeString,
							Optional:   true,
							Deprecated: "Field 'parameters' has been deprecated from version 1.101.0. Use 'config' instead.",
						},
						"value": {
							Type:       schema.TypeString,
							Optional:   true,
							Deprecated: "Field 'parameters' has been deprecated from version 1.101.0. Use 'config' instead.",
						},
					},
				},
				Set: func(v interface{}) int {
					return helper.Hashcode(
						v.(map[string]interface{})["name"].(string) + "|" + v.(map[string]interface{})["value"].(string))
				},
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'parameters' has been deprecated from version 1.101.0. Use 'config' instead.",
				ConflictsWith: []string{"config"},
			},
			"tde_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Enabled"}, false),
			},
			"encryption_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"encryption_key": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"role_arn": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"shard_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"read_only_count": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"slave_read_only_count": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"replica_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"slave_replica_count": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"is_auto_upgrade_open": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"global_security_group_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func ResourceAliCloudKvstoreInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	r_kvstoreService := R_kvstoreService{client}
	var response map[string]interface{}
	var err error
	action := "CreateInstance"
	request := make(map[string]interface{})

	request["RegionId"] = client.RegionId
	request["Token"] = helper.BuildClientToken(action)
	request["NetworkType"] = "CLASSIC"

	if v, ok := d.GetOkExists("auto_renew"); ok {
		request["AutoRenew"] = convert.ConvertBoolToString(v.(bool))
	}

	if v, ok := d.GetOk("auto_renew_period"); ok {
		request["AutoRenewPeriod"] = convert.ConvertIntergerToString(v.(int))
	}

	if v, ok := d.GetOkExists("auto_use_coupon"); ok {
		request["AutoUseCoupon"] = convert.ConvertBoolToString(v.(bool))
	}

	if v, ok := d.GetOk("backup_id"); ok {
		request["BackupId"] = v
	}

	if v, ok := d.GetOk("business_info"); ok {
		request["BusinessInfo"] = v
	}

	if v, ok := d.GetOkExists("capacity"); ok {
		request["Capacity"] = v
	}

	if v, ok := d.GetOk("coupon_no"); ok {
		request["CouponNo"] = v
	}

	if v, ok := d.GetOk("db_instance_name"); ok {
		request["InstanceName"] = v
	} else if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}

	if v, ok := d.GetOk("dedicated_host_group_id"); ok {
		request["DedicatedHostGroupId"] = v
	}

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}

	if v, ok := d.GetOk("engine_version"); ok {
		request["EngineVersion"] = v
	}

	if v, ok := d.GetOkExists("global_instance"); ok {
		request["GlobalInstance"] = v
	}

	if v, ok := d.GetOk("global_instance_id"); ok {
		request["GlobalInstanceId"] = v
	}

	if v, ok := d.GetOk("instance_class"); ok {
		request["InstanceClass"] = v
	}

	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}

	if v, ok := d.GetOk("node_type"); ok {
		request["NodeType"] = v
	}

	request["Password"] = d.Get("password")
	if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("password_wo"), cty.String); err != nil {
		return errs.WrapError(err)
	} else if !woValue.IsNull() {
		request["Password"] = woValue.AsString()
	}
	if fmt.Sprint(request["Password"]) == "" {
		if v, ok := d.GetOk("kms_encrypted_password"); ok && fmt.Sprint(v) != "" {
			kmsService := KmsService{client}
			decryptResp, err := kmsService.Decrypt(v.(string), d.Get("kms_encryption_context").(map[string]interface{}))
			if err != nil {
				return errs.WrapError(err)
			}

			request["Password"] = decryptResp
		}
	}

	if v, ok := d.GetOk("payment_type"); ok {
		request["ChargeType"] = v
	} else if v, ok := d.GetOk("instance_charge_type"); ok {
		request["ChargeType"] = v
	}

	if v, ok := d.GetOk("period"); ok {
		request["Period"] = v
	}

	if v, ok := d.GetOk("private_ip"); ok {
		request["PrivateIpAddress"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("restore_time"); ok {
		request["RestoreTime"] = v
	}

	if v, ok := d.GetOk("srcdb_instance_id"); ok {
		request["SrcDBInstanceId"] = v
	}

	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	} else if v, ok := d.GetOk("availability_zone"); ok {
		request["ZoneId"] = v
	}

	if v, ok := d.GetOk("secondary_zone_id"); ok {
		request["SecondaryZoneId"] = v
	}

	if v, ok := d.GetOkExists("shard_count"); ok {
		request["ShardCount"] = v
	}

	if v, ok := d.GetOkExists("read_only_count"); ok {
		request["ReadOnlyCount"] = v
	}

	if v, ok := d.GetOkExists("slave_read_only_count"); ok {
		request["SlaveReadOnlyCount"] = v
	}

	// ReplicaCount and SlaveReplicaCount are independent optional parameters for
	// CreateInstance. Send each one only when the user configured it: reading the
	// raw configuration keeps an explicitly-set zero (both attributes are
	// Optional+Computed, so d.Get alone cannot tell an explicit zero from an
	// unset attribute).
	replicaCountsCreateRequest(request, d, configuredTopLevelKeysFromRawConfig(d))

	vswitchId := helper.Trim(d.Get("vswitch_id").(string))
	if vswitchId != "" {
		vpcService := VpcService{client}
		vsw, err := vpcService.DescribeVSwitch(vswitchId)
		if err != nil {
			return errs.WrapError(err)
		}

		request["NetworkType"] = "VPC"
		request["VpcId"] = vsw.VpcId
		request["VSwitchId"] = vswitchId
		if zoneId, _ := request["ZoneId"].(string); zoneId == "" {
			request["ZoneId"] = vsw.ZoneId
		}
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, true)
		if err != nil {
			if errs.NoCodeRegexRetry(err) || errs.IsExpectedErrors(err, []string{"CanNotAcquireLock", "SocketTimeout.Exception"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_kvstore_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["InstanceId"]))

	stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutCreate), 180*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return ResourceAliCloudKvstoreInstanceUpdate(d, meta)
}

// kvstorePrivateEndpoint resolves the primary private (VPC) endpoint from
// DescribeDBInstanceNetInfo output: DBInstanceNetType 2 and not a slave proxy
// endpoint, the same selector used to read and modify the private connection.
// Cluster instances expose both the proxy master endpoint and a direct
// connection endpoint as VPC entries; prefer the non-direct (proxy master)
// endpoint, since private connection prefix/port updates target it, and fall
// back to the last remaining candidate when no proxy endpoint is present.
func kvstorePrivateEndpoint(netInfoList []interface{}) (connectionString string, port string) {
	var fallbackConnectionString, fallbackPort string
	for _, netInfo := range netInfoList {
		netInfoArg := netInfo.(map[string]interface{})
		if fmt.Sprint(netInfoArg["DBInstanceNetType"]) != "2" {
			continue
		}
		if _, ok := netInfoArg["IsSlaveProxy"]; ok {
			continue
		}
		fallbackConnectionString = fmt.Sprint(netInfoArg["ConnectionString"])
		fallbackPort = fmt.Sprint(netInfoArg["Port"])
		if fmt.Sprint(netInfoArg["DirectConnection"]) == "1" {
			continue
		}
		connectionString = fallbackConnectionString
		port = fallbackPort
	}
	if connectionString == "" {
		connectionString = fallbackConnectionString
		port = fallbackPort
	}
	return
}

// kvstoreInstanceResourceCustomizeDiff chains the backup-log plan deferral and the
// bandwidth plan convergence so a single CustomizeDiff slot keeps both behaviors.
func kvstoreInstanceResourceCustomizeDiff(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
	if err := kvstoreBackupLogDiff(ctx, diff, meta); err != nil {
		return err
	}
	return kvstoreInstanceCustomizeDiff(ctx, diff, meta)
}

// kvstoreInstanceCustomizeDiff marks bandwidth as computed whenever a plan already changes a
// field that affects the total intranet bandwidth while additional_bandwidth is managed.
func kvstoreInstanceCustomizeDiff(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	rawConfig := diff.GetRawConfig()
	additionalConfigured := additionalBandwidthConfiguredFromRawConfig(rawConfig)
	additionalUnknown := additionalBandwidthUnknownFromRawConfig(rawConfig)
	if !additionalConfigured && !additionalUnknown {
		return nil
	}
	if kvstoreBandwidthConfiguredFromRawConfig(rawConfig) {
		return nil
	}
	if !diff.HasChanges(
		"additional_bandwidth",
		"instance_class",
		"shard_count",
		"read_only_count",
		"slave_read_only_count",
		"replica_count",
		"slave_replica_count",
		"zone_id",
		"availability_zone",
		"secondary_zone_id",
		"vswitch_id",
		"engine_version",
	) {
		return nil
	}
	if err := diff.SetNewComputed("bandwidth"); err != nil {
		return fmt.Errorf("marking bandwidth as computed while additional_bandwidth is managed: %w", err)
	}
	return nil
}

// kvstoreShouldApplyBandwidth reports whether Update must send ModifyInstanceBandwidth.
func kvstoreShouldApplyBandwidth(d *schema.ResourceData) bool {
	return d.HasChange("bandwidth") && !additionalBandwidthConfigured(d)
}

// kvstoreBandwidthDiffSuppressFunc keeps bandwidth from planning a permanent diff when it is
// configured together with additional_bandwidth. additional_bandwidth then governs the total
// intranet bandwidth, so the ignored bandwidth must not keep proposing a competing value.
func kvstoreBandwidthDiffSuppressFunc(_ string, _, _ string, d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	return additionalBandwidthConfiguredFromRawConfig(rawConfig) && kvstoreBandwidthConfiguredFromRawConfig(rawConfig)
}

func ResourceAliCloudKvstoreInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	r_kvstoreService := R_kvstoreService{client}
	object, err := r_kvstoreService.DescribeKvstoreInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_kvstore_instance r_kvstoreService.DescribeKvstoreInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("enable_public", false)
	d.Set("connection_string", "")

	netInfoList, err := r_kvstoreService.DescribeKvStoreInstanceNetInfo(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	for _, netInfo := range netInfoList {
		netInfoArg := netInfo.(map[string]interface{})

		if fmt.Sprint(netInfoArg["DBInstanceNetType"]) == "0" {
			d.Set("enable_public", true)
			d.Set("connection_string", netInfoArg["ConnectionString"])
		}
	}
	// Refreshing the live private endpoint into the state keeps a prefix or port
	// that drifted from the configuration (e.g. a rejected
	// ModifyDBInstanceConnectionString) visible in the next plan instead of an
	// invisible "No changes".
	if privateConnectionString, privatePort := kvstorePrivateEndpoint(netInfoList); privateConnectionString != "" {
		d.Set("private_connection_prefix", strings.SplitN(privateConnectionString, ".", 2)[0])
		d.Set("private_connection_port", privatePort)
	}

	if fmt.Sprint(object["InstanceType"]) != string(KVStoreMemcache) {
		intranetAttr, err := r_kvstoreService.DescribeInstanceIntranetAttribute(d.Id())
		if err != nil {
			if errs.NotFoundError(err) {
				log.Printf("[WARN] Keeping the previous bandwidth of %s: %s", d.Id(), err)
			} else {
				return errs.WrapError(err)
			}
		} else if intranetAttr["IntranetBandwidth"] != nil {
			d.Set("bandwidth", intranetAttr["IntranetBandwidth"])
		} else {
			log.Printf("[WARN] DescribeIntranetAttribute of %s reports no IntranetBandwidth, falling back to the value of DescribeInstanceAttribute", d.Id())
			d.Set("bandwidth", object["Bandwidth"])
		}
	} else {
		d.Set("bandwidth", object["Bandwidth"])
	}
	d.Set("capacity", object["Capacity"])

	// additional_bandwidth is not part of DescribeInstanceAttribute, but DescribeRoleZoneInfo
	// reports each data node's current and default bandwidth, so the purchased additional
	// bandwidth is observable instead of being write-only. The feature is Redis-only.
	if fmt.Sprint(object["InstanceType"]) == string(KVStoreRedis) {
		dataNodes, err := r_kvstoreService.DescribeKvstoreDataNodes(d.Id())
		if err != nil {
			// The instance can be removed between the attribute read and this call, and an
			// incomplete page listing must not overwrite the state with a partial value.
			if !errs.NotFoundError(err) && !errors.Is(err, errIncompleteAdditionalBandwidthNodes) {
				return errs.WrapError(err)
			}
			log.Printf("[WARN] Keeping the previous additional_bandwidth of %s: %s", d.Id(), err)
		} else if !refreshAdditionalBandwidthState(d, dataNodes) {
			log.Printf("[WARN] Keeping the previous additional_bandwidth of %s: the DescribeRoleZoneInfo listing has no row for a configured data shard", d.Id())
		}
	}

	// OpenAPI returns every instance config, not only the ones the user configured. Filter on the
	// keys the user actually configured (from the raw configuration) rather than on the previous
	// state: config is Optional+Computed, so d.Get would also return keys that were only read back
	// from the API, and filtering on state freezes the subset seen at the first read, which makes a
	// parameter dropped once reappear as a perpetual in-place diff. When config is not managed in
	// the configuration the full template is kept, so an import read and later refreshes agree.
	configuredConfigKeys := configuredConfigKeysFromRawConfig(d)
	if object["Config"] != "" {
		configMap := make(map[string]string)
		config, err := convert.ConvertJsonStringToMap(fmt.Sprint(object["Config"]))
		if err != nil {
			return errs.WrapError(err)
		}
		for k, v := range config {
			if len(configuredConfigKeys) > 0 {
				if _, ok := configuredConfigKeys[k]; !ok {
					continue
				}
			}
			configMap[k] = fmt.Sprint(v)
		}
		d.Set("config", configMap)
	}

	d.Set("connection_domain", object["ConnectionDomain"])
	d.Set("db_instance_name", object["InstanceName"])
	d.Set("instance_name", object["InstanceName"])
	d.Set("end_time", object["EndTime"])
	d.Set("engine_version", object["EngineVersion"])
	d.Set("instance_class", object["RealInstanceClass"])
	d.Set("instance_release_protection", object["InstanceReleaseProtection"])
	d.Set("instance_type", object["InstanceType"])
	d.Set("maintain_end_time", object["MaintainEndTime"])
	d.Set("maintain_start_time", object["MaintainStartTime"])
	d.Set("node_type", object["NodeType"])
	d.Set("payment_type", object["ChargeType"])
	d.Set("instance_charge_type", object["ChargeType"])
	d.Set("private_ip", object["PrivateIp"])
	d.Set("qps", object["QPS"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("shard_count", object["ShardCount"])
	d.Set("read_only_count", object["ReadOnlyCount"])
	d.Set("slave_read_only_count", object["SlaveReadOnlyCount"])
	d.Set("replica_count", object["ReplicaCount"])
	d.Set("slave_replica_count", object["SlaveReplicaCount"])
	d.Set("status", object["InstanceStatus"])
	if v, ok := object["Tags"].(map[string]interface{}); ok {
		d.Set("tags", tags.TagsToMap(v["Tag"]))
	}
	d.Set("vswitch_id", object["VSwitchId"])
	d.Set("vpc_auth_mode", object["VpcAuthMode"])
	d.Set("zone_id", object["ZoneId"])
	d.Set("availability_zone", object["ZoneId"])
	d.Set("secondary_zone_id", object["SecondaryZoneId"])
	describeBackupPolicyObject, err := r_kvstoreService.DescribeBackupPolicy(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("backup_period", strings.Split(describeBackupPolicyObject.PreferredBackupPeriod, ","))
	d.Set("backup_time", describeBackupPolicyObject.PreferredBackupTime)
	d.Set("enable_backup_log", describeBackupPolicyObject.EnableBackupLog)

	describeSecurityGroupConfigurationObject, err := r_kvstoreService.DescribeSecurityGroupConfiguration(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	sgs := make([]string, 0)
	for _, sg := range describeSecurityGroupConfigurationObject.EcsSecurityGroupRelation {
		sgs = append(sgs, sg.SecurityGroupId)
	}
	d.Set("security_group_id", strings.Join(sgs, ","))

	describeInstanceSSLObject, err := r_kvstoreService.DescribeInstanceSSL(d.Id())
	if err != nil {
		// some engine does not support the ssl
		if !errs.IsExpectedErrors(err, []string{"IncorrectEngineVersion"}) {
			return errs.WrapError(err)
		}
	} else {
		d.Set("ssl_enable", describeInstanceSSLObject.SSLEnabled)
		d.Set("ca_cert_download_url", describeInstanceSSLObject.CertDownloadURL)
		d.Set("ca_cert_common_name", describeInstanceSSLObject.CertCommonName)
		d.Set("ssl_expired_time", describeInstanceSSLObject.SSLExpiredTime)
	}

	var securityIpGroupName string
	if v, ok := d.GetOk("security_ip_group_name"); ok {
		securityIpGroupName = v.(string)
	}

	describeSecurityIpsObject, err := r_kvstoreService.DescribeSecurityIps(d.Id(), securityIpGroupName)
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("security_ip_group_attribute", describeSecurityIpsObject.SecurityIpGroupAttribute)
	d.Set("security_ip_group_name", describeSecurityIpsObject.SecurityIpGroupName)
	d.Set("security_ips", strings.Split(describeSecurityIpsObject.SecurityIpList, ","))

	if fmt.Sprint(object["ChargeType"]) == string(PrePaid) {

		describeInstanceAutoRenewalAttributeObject, err := r_kvstoreService.DescribeInstanceAutoRenewalAttribute(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		autoRenew, err := strconv.ParseBool(describeInstanceAutoRenewalAttributeObject.AutoRenew)
		if err != nil {
			// invalid request response
			return errs.WrapError(err)
		}
		d.Set("auto_renew", autoRenew)
		d.Set("auto_renew_period", describeInstanceAutoRenewalAttributeObject.Duration)
	}
	//refresh parameters
	if err = refreshParameters(d, meta); err != nil {
		return errs.WrapError(err)
	}

	if object["IsSupportTDE"].(bool) {
		rKvstoreService := RKvstoreService{client}

		describeTDEStatusObject, err := rKvstoreService.DescribeInstanceTDEStatus(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		d.Set("tde_status", convertModifyInstanceTDERequest(describeTDEStatusObject["TDEStatus"]))

		encryptionKeyObject, err := rKvstoreService.DescribeEncryptionKey(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		d.Set("encryption_key", encryptionKeyObject["EncryptionKey"])
		d.Set("encryption_name", encryptionKeyObject["EncryptionName"])
		d.Set("role_arn", encryptionKeyObject["RoleArn"])
	}

	engineVersionObject, err := r_kvstoreService.DescribeKvStoreEngineVersion(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("is_auto_upgrade_open", engineVersionObject["IsAutoUpgradeOpen"])

	globalSecurityGroupIds, err := r_kvstoreService.DescribeKvStoreGlobalSecurityGroupIds(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("global_security_group_list", globalSecurityGroupIds)

	return nil
}

func ResourceAliCloudKvstoreInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	r_kvstoreService := R_kvstoreService{client}
	var response map[string]interface{}
	var err error
	d.Partial(true)

	if d.HasChange("tags") {
		if err := r_kvstoreService.SetResourceTags(d, "INSTANCE"); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("config") {
		request := r_kvstore.CreateModifyInstanceConfigRequest()
		request.InstanceId = d.Id()
		respJson, err := convert.ConvertMaptoJsonString(d.Get("config").(map[string]interface{}))
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_kvstore_instance", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		request.Config = respJson
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyInstanceConfig(request)
		})
		logs.AddDebug(request.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 120*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("vpc_auth_mode") && d.Get("vswitch_id") != "" {
		request := r_kvstore.CreateModifyInstanceVpcAuthModeRequest()
		request.InstanceId = d.Id()
		request.VpcAuthMode = d.Get("vpc_auth_mode").(string)
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyInstanceVpcAuthMode(request)
		})
		logs.AddDebug(request.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 120*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if d.HasChange("security_group_id") {
		request := r_kvstore.CreateModifySecurityGroupConfigurationRequest()
		request.DBInstanceId = d.Id()
		request.SecurityGroupId = d.Get("security_group_id").(string)
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifySecurityGroupConfiguration(request)
		})
		logs.AddDebug(request.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 120*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	update := false
	transformInstanceChargeTypeReq := map[string]interface{}{
		"AutoPay":    true,
		"InstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("payment_type") {
		update = true

		if v, ok := d.GetOk("payment_type"); ok {
			transformInstanceChargeTypeReq["ChargeType"] = v
		}
	}

	if !d.IsNewResource() && d.HasChange("instance_charge_type") {
		update = true

		if v, ok := d.GetOk("instance_charge_type"); ok {
			transformInstanceChargeTypeReq["ChargeType"] = v
		}
	}

	if v, ok := d.GetOk("period"); ok {
		transformInstanceChargeTypeReq["Period"] = v
	}

	if v, ok := d.GetOkExists("auto_renew"); ok {
		transformInstanceChargeTypeReq["AutoRenew"] = convert.ConvertBoolToString(v.(bool))
	}

	if v, ok := d.GetOkExists("auto_renew_period"); ok {
		transformInstanceChargeTypeReq["AutoRenewPeriod"] = v
	}

	if update {
		action := "TransformInstanceChargeType"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, transformInstanceChargeTypeReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, transformInstanceChargeTypeReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "InstanceStatus"))
		if _, err := instanceStatusConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "IsOrderCompleted"))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	request := r_kvstore.CreateModifyInstanceAutoRenewalAttributeRequest()
	request.DBInstanceId = d.Id()
	if !d.IsNewResource() && d.HasChange("auto_renew") {
		update = true
	}
	request.AutoRenew = convert.ConvertBoolToString(d.Get("auto_renew").(bool))
	if !d.IsNewResource() && d.HasChange("auto_renew_period") {
		update = true
	}
	request.Duration = convert.ConvertIntergerToString(d.Get("auto_renew_period").(int))

	if update {
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyInstanceAutoRenewalAttribute(request)
		})
		logs.AddDebug(request.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	modifyInstanceMaintainTimeReq := r_kvstore.CreateModifyInstanceMaintainTimeRequest()
	modifyInstanceMaintainTimeReq.InstanceId = d.Id()
	if d.HasChange("maintain_end_time") {
		update = true
	}
	modifyInstanceMaintainTimeReq.MaintainEndTime = d.Get("maintain_end_time").(string)
	if d.HasChange("maintain_start_time") {
		update = true
	}
	modifyInstanceMaintainTimeReq.MaintainStartTime = d.Get("maintain_start_time").(string)
	if update {
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyInstanceMaintainTime(modifyInstanceMaintainTimeReq)
		})
		logs.AddDebug(modifyInstanceMaintainTimeReq.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifyInstanceMaintainTimeReq.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
	}
	if d.HasChange("ssl_enable") {
		request := r_kvstore.CreateModifyInstanceSSLRequest()
		request.InstanceId = d.Id()
		request.SSLEnabled = d.Get("ssl_enable").(string)
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyInstanceSSL(request)
		})
		logs.AddDebug(request.GetActionName(), raw)
		if err != nil && !errs.IsExpectedErrors(err, []string{"SSLDisableStateExistsFault"}) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		request := r_kvstore.CreateModifyResourceGroupRequest()
		request.InstanceId = d.Id()
		request.RegionId = client.RegionId
		request.ResourceGroupId = d.Get("resource_group_id").(string)
		request.ClientToken = helper.BuildClientToken(request.GetActionName())

		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyResourceGroup(request)
		})
		logs.AddDebug(request.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	update = false
	migrateToOtherZoneReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("zone_id") {
		update = true

		if v, ok := d.GetOk("zone_id"); ok {
			migrateToOtherZoneReq["ZoneId"] = v
		}
	}

	if !d.IsNewResource() && d.HasChange("vswitch_id") {
		update = true
	}
	if v, ok := d.GetOk("vswitch_id"); ok {
		migrateToOtherZoneReq["VSwitchId"] = v
	}

	// Trigger MigrateToOtherZone whenever secondary_zone_id changes. Setting it to a
	// non-empty value swaps the secondary zone; clearing it (REMOVEKEY) converts a
	// dual-zone instance to single-zone via MigrateToOtherZone by omitting
	// SecondaryZoneId and zeroing the secondary replica/read-only counts (the former
	// secondary nodes are absorbed into the primary counts to keep
	// ReplicaCount+SlaveReplicaCount and the read-only pair sum-invariant, as required
	// by the API; see the absorb block below).
	if !d.IsNewResource() && d.HasChange("secondary_zone_id") {
		update = true
	}
	if v, ok := d.GetOk("secondary_zone_id"); ok {
		migrateToOtherZoneReq["SecondaryZoneId"] = v
	}

	if v, ok := d.GetOkExists("read_only_count"); ok {
		migrateToOtherZoneReq["ReadOnlyCount"] = v
	}

	if v, ok := d.GetOkExists("slave_read_only_count"); ok {
		migrateToOtherZoneReq["SlaveReadOnlyCount"] = v
	}

	// ReplicaCount and SlaveReplicaCount form a complete parameter group for
	// MigrateToOtherZone: the API requires the total (ReplicaCount +
	// SlaveReplicaCount) to stay the same across migration and rejects a partial
	// group with TotalReplicaCountCannotBeChange. d.GetOk drops integer zero
	// values, so a one-master-one-standby single-AZ instance (SlaveReplicaCount=0)
	// would previously lose SlaveReplicaCount and only send ReplicaCount.
	//
	// Send both values when the user explicitly changed the replica
	// distribution in this update, OR when either count is explicitly declared
	// in the raw config even if unchanged. Both attributes are Optional+
	// Computed, so only the raw config can tell an explicitly declared value
	// from an unset one: a declared distribution must be preserved by the
	// migration or rejected by the API with a clear error, never silently
	// replaced by the server default distribution (which moves one standby node
	// to the secondary zone and would make the remote state diverge from the
	// declared values on the next plan). Only when neither count is configured
	// is the group omitted so the API applies its default distribution.
	// d.Get (not d.GetOk) is used so zero values are included and the group
	// stays complete. The dual->single REMOVEKEY absorb block below overrides
	// these counts for that conversion.
	configuredReplicaKeys := configuredTopLevelKeysFromRawConfig(d)
	_, replicaCountConfigured := configuredReplicaKeys["replica_count"]
	_, slaveReplicaCountConfigured := configuredReplicaKeys["slave_replica_count"]
	if !d.IsNewResource() && (d.HasChange("replica_count") || d.HasChange("slave_replica_count") || replicaCountConfigured || slaveReplicaCountConfigured) {
		migrateToOtherZoneReq["ReplicaCount"] = d.Get("replica_count")
		migrateToOtherZoneReq["SlaveReplicaCount"] = d.Get("slave_replica_count")
	}

	if !d.IsNewResource() && d.HasChange("availability_zone") {
		update = true

		if v, ok := d.GetOk("availability_zone"); ok {
			migrateToOtherZoneReq["ZoneId"] = v
		}
	}

	if v, ok := d.GetOk("effective_time"); ok {
		migrateToOtherZoneReq["EffectiveTime"] = v
	}

	// Ensure ZoneId is present for MigrateToOtherZone even when only
	// secondary_zone_id or replica counts changed and zone_id/availability_zone
	// did not change. Fallback: state zone_id -> availability_zone -> live instance zone.
	if update {
		if _, ok := migrateToOtherZoneReq["ZoneId"]; !ok {
			if v, ok := d.GetOk("zone_id"); ok {
				migrateToOtherZoneReq["ZoneId"] = v
			} else if v, ok := d.GetOk("availability_zone"); ok {
				migrateToOtherZoneReq["ZoneId"] = v
			} else {
				instance, err := r_kvstoreService.DescribeKvstoreInstance(d.Id())
				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DescribeKvstoreInstance", errs.AlibabaCloudSdkGoERROR)
				}
				if v, ok := instance["ZoneId"]; ok {
					migrateToOtherZoneReq["ZoneId"] = v
				}
			}
		}
	}

	// ZoneId is required by MigrateToOtherZone. After the fallback resolution
	// above, fail fast with a clear error instead of sending a request that the
	// API rejects with MissingParameter (as happened in v1.283.0 and earlier).
	if update {
		if zoneID, ok := migrateToOtherZoneReq["ZoneId"]; !ok || fmt.Sprint(zoneID) == "" {
			return errs.WrapError(errs.Error("failed to resolve a non-empty ZoneId for MigrateToOtherZone; set zone_id (or availability_zone) explicitly for instance %s", d.Id()))
		}
	}

	// Determine whether this update clears secondary_zone_id (REMOVEKEY), which
	// converts a dual-zone instance to single-zone. The flag drives both the
	// SecondaryZoneId backfill (skipped on REMOVEKEY) and the replica absorb below.
	isRemoveSecondaryZone := false
	if update && d.HasChange("secondary_zone_id") {
		if v, ok := d.GetOk("secondary_zone_id"); !ok || fmt.Sprint(v) == "" {
			isRemoveSecondaryZone = true
		}
	}

	// Backfill the current instance SecondaryZoneId only when this is NOT a REMOVEKEY.
	// REMOVEKEY intentionally omits SecondaryZoneId to convert dual-zone to single-zone;
	// the absorb block below zeros the secondary replica/read-only counts and preserves
	// the sum. For routine migrations triggered by other fields (zone_id/vswitch_id/
	// availability_zone/replica counts) where secondary_zone_id did not change, keep the
	// current SecondaryZoneId intact so the migration does not accidentally drop it.
	if update && !isRemoveSecondaryZone {
		if _, ok := migrateToOtherZoneReq["SecondaryZoneId"]; !ok {
			instance, err := r_kvstoreService.DescribeKvstoreInstance(d.Id())
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DescribeKvstoreInstance", errs.AlibabaCloudSdkGoERROR)
			}
			if cur, ok := instance["SecondaryZoneId"]; ok && fmt.Sprint(cur) != "" {
				migrateToOtherZoneReq["SecondaryZoneId"] = cur
			}
		}
	}

	// Dual-zone -> single-zone conversion (REMOVEKEY): zero the secondary replica and
	// read-only counts and absorb the former secondary nodes into the primary counts so
	// ReplicaCount+SlaveReplicaCount (and ReadOnlyCount+SlaveReadOnlyCount) stay the
	// same as before migration, as required by MigrateToOtherZone. The instance's live
	// distribution is read here so the totals reflect the actual server-side state; config
	// values for replica_count/slave_replica_count are intentionally overridden because
	// the conversion must preserve the total. Only the node type the instance actually
	// uses is adjusted to avoid sending irrelevant counts to the API.
	if update && isRemoveSecondaryZone {
		instance, err := r_kvstoreService.DescribeKvstoreInstance(d.Id())
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DescribeKvstoreInstance", errs.AlibabaCloudSdkGoERROR)
		}
		curReplica, curReplicaErr := convert.FormatInt(instance["ReplicaCount"])
		if curReplicaErr != nil {
			return curReplicaErr
		}
		curSlaveReplica, curSlaveReplicaErr := convert.FormatInt(instance["SlaveReplicaCount"])
		if curSlaveReplicaErr != nil {
			return curSlaveReplicaErr
		}
		curReadOnly, curReadOnlyErr := convert.FormatInt(instance["ReadOnlyCount"])
		if curReadOnlyErr != nil {
			return curReadOnlyErr
		}
		curSlaveReadOnly, curSlaveReadOnlyErr := convert.FormatInt(instance["SlaveReadOnlyCount"])
		if curSlaveReadOnlyErr != nil {
			return curSlaveReadOnlyErr
		}
		if curReplica > 0 || curSlaveReplica > 0 {
			migrateToOtherZoneReq["SlaveReplicaCount"] = 0
			migrateToOtherZoneReq["ReplicaCount"] = curReplica + curSlaveReplica
		}
		if curReadOnly > 0 || curSlaveReadOnly > 0 {
			migrateToOtherZoneReq["SlaveReadOnlyCount"] = 0
			migrateToOtherZoneReq["ReadOnlyCount"] = curReadOnly + curSlaveReadOnly
		}
	}

	// Track whether MigrateToOtherZone will consume a replica distribution
	// change. When it does, the later ModifyInstanceSpec block must not re-send
	// ReplicaCount/SlaveReplicaCount: re-applying an already-applied change
	// while InstanceClass is unchanged triggers InstanceClassDoesNotChange and
	// fails the apply after a successful migration. The flag excludes the
	// REMOVEKEY (dual->single) conversion: there the absorb block above
	// overrides the user's replica counts with live totals to preserve the
	// sum, so the migration does not actually consume the user's replica
	// change and ModifyInstanceSpec must still apply it. Independent replica
	// count changes (no AZ migration) still go through ModifyInstanceSpec
	// below.
	migrateConsumedReplicaChange := update && !isRemoveSecondaryZone && (d.HasChange("replica_count") || d.HasChange("slave_replica_count"))
	if update {
		action := "MigrateToOtherZone"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, migrateToOtherZoneReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, migrateToOtherZoneReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 300*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	modifyBackupPolicyReq := kvstoreBackupPolicyRequest(d)
	if modifyBackupPolicyReq != nil && d.IsNewResource() {
		// ModifyBackupPolicy requires both schedule fields. The create path
		// reaches here without a Read, so an omitted backup_period/backup_time
		// is still empty; read the instance's effective schedule so this call
		// changes only the flag.
		if modifyBackupPolicyReq.PreferredBackupPeriod == "" || modifyBackupPolicyReq.PreferredBackupTime == "" {
			describeBackupPolicyObject, err := r_kvstoreService.DescribeBackupPolicy(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}
			if modifyBackupPolicyReq.PreferredBackupPeriod == "" {
				modifyBackupPolicyReq.PreferredBackupPeriod = describeBackupPolicyObject.PreferredBackupPeriod
			}
			if modifyBackupPolicyReq.PreferredBackupTime == "" {
				modifyBackupPolicyReq.PreferredBackupTime = describeBackupPolicyObject.PreferredBackupTime
			}
		}
	}
	if modifyBackupPolicyReq != nil {
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyBackupPolicy(modifyBackupPolicyReq)
		})
		logs.AddDebug(modifyBackupPolicyReq.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifyBackupPolicyReq.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		// The state wait above only watches the instance status, which a
		// backup-policy-only change does not touch, so it can return well
		// before DescribeBackupPolicy reflects the new schedule. A post-apply
		// Read then copies the stale (possibly empty) schedule over the
		// configured values. Wait for DescribeBackupPolicy to echo the values
		// this call sent; if the echo never arrives, surface the mismatch
		// instead of silently persisting the stale policy.
		if err := kvstoreWaitForEcho(5*time.Minute, func() error {
			describeBackupPolicyObject, err := r_kvstoreService.DescribeBackupPolicy(d.Id())
			if err != nil {
				return err
			}
			if modifyBackupPolicyReq.PreferredBackupTime != "" && describeBackupPolicyObject.PreferredBackupTime != modifyBackupPolicyReq.PreferredBackupTime {
				return fmt.Errorf("backup time expected %s but got %s: %w", modifyBackupPolicyReq.PreferredBackupTime, describeBackupPolicyObject.PreferredBackupTime, kvstoreEchoPending)
			}
			if modifyBackupPolicyReq.PreferredBackupPeriod != "" && !sameBackupPeriod(modifyBackupPolicyReq.PreferredBackupPeriod, describeBackupPolicyObject.PreferredBackupPeriod) {
				return fmt.Errorf("backup period expected %s but got %s: %w", modifyBackupPolicyReq.PreferredBackupPeriod, describeBackupPolicyObject.PreferredBackupPeriod, kvstoreEchoPending)
			}
			// Only wait for the flag when this request actually sent it, including an explicit 0.
			if sent := modifyBackupPolicyReq.EnableBackupLog; sent.HasValue() && requests.NewInteger(describeBackupPolicyObject.EnableBackupLog) != sent {
				return fmt.Errorf("enable backup log expected %s but got %d: %w", sent, describeBackupPolicyObject.EnableBackupLog, kvstoreEchoPending)
			}
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DescribeBackupPolicy", errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	modifyInstanceAttributeReq := r_kvstore.CreateModifyInstanceAttributeRequest()
	modifyInstanceAttributeReq.InstanceId = d.Id()

	if !d.IsNewResource() && (d.HasChange("db_instance_name") || d.HasChange("instance_name")) {
		update = true
	}
	if v, ok := d.GetOk("db_instance_name"); ok {
		modifyInstanceAttributeReq.InstanceName = v.(string)
	} else if v, ok := d.GetOk("instance_name"); ok {
		modifyInstanceAttributeReq.InstanceName = v.(string)
	}

	if d.HasChange("instance_release_protection") {
		update = true
		modifyInstanceAttributeReq.InstanceReleaseProtection = requests.NewBoolean(d.Get("instance_release_protection").(bool))
	}
	if !d.IsNewResource() && (d.HasChange("password") || d.HasChange("kms_encrypted_password") || d.HasChange("password_wo_version")) {
		update = true
		password := d.Get("password").(string)
		kmsPassword := d.Get("kms_encrypted_password").(string)

		if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("password_wo"), cty.String); err != nil {
			return errs.WrapError(err)
		} else if !woValue.IsNull() {
			password = woValue.AsString()
		}

		if password == "" && kmsPassword == "" {
			return errs.WrapError(errs.Error("One of the 'password' and 'kms_encrypted_password' should be set."))
		}

		if password != "" {
			modifyInstanceAttributeReq.NewPassword = password
		} else {
			kmsService := KmsService{meta.(*tfclient.AliyunClient)}
			decryptResp, err := kmsService.Decrypt(kmsPassword, d.Get("kms_encryption_context").(map[string]interface{}))
			if err != nil {
				return errs.WrapError(err)
			}
			modifyInstanceAttributeReq.NewPassword = decryptResp
		}
	}

	if update {
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyInstanceAttribute(modifyInstanceAttributeReq)
		})
		logs.AddDebug(modifyInstanceAttributeReq.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifyInstanceAttributeReq.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 120*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	if d.HasChanges("private_connection_prefix", "private_connection_port") {
		// R-kvstore rejects a ModifyDBInstanceConnectionString request whose prefix or
		// port equals the current net values with InvalidConnectionStringOrPort.Duplicate,
		// so HasChange alone is not enough to decide whether to call it: create chains
		// into this update before the computed state has been read, which re-sends
		// unchanged private connection settings and fails applies that do not touch the
		// private connection at all. Resolve the live private (VPC) endpoint and only
		// submit the fields that actually differ from it.
		netInfoList, err := r_kvstoreService.DescribeKvStoreInstanceNetInfo(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		currentConnectionString, currentPort := kvstorePrivateEndpoint(netInfoList)
		modifyDBInstanceConnectionStringReq := r_kvstore.CreateModifyDBInstanceConnectionStringRequest()
		modifyDBInstanceConnectionStringReq.DBInstanceId = d.Id()
		modifyDBInstanceConnectionStringReq.IPType = "Private"
		modifyDBInstanceConnectionStringReq.CurrentConnectionString = currentConnectionString
		currentPrefix := strings.SplitN(currentConnectionString, ".", 2)[0]
		if prefix := d.Get("private_connection_prefix").(string); prefix != "" && prefix != currentPrefix {
			update = true
			modifyDBInstanceConnectionStringReq.NewConnectionString = prefix
		}
		if port := d.Get("private_connection_port").(string); port != "" && port != currentPort {
			update = true
			modifyDBInstanceConnectionStringReq.Port = port
		}
		if update && currentConnectionString == "" {
			// CurrentConnectionString is a required argument of
			// ModifyDBInstanceConnectionString; submitting it empty would only be
			// rejected by the server with an unrelated error code.
			return errs.WrapError(fmt.Errorf("no private connection endpoint found for instance %s while private_connection_prefix or private_connection_port is set", d.Id()))
		}
		if update {
			raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
				return r_kvstoreClient.ModifyDBInstanceConnectionString(modifyDBInstanceConnectionStringReq)
			})
			logs.AddDebug(modifyDBInstanceConnectionStringReq.GetActionName(), raw)
			if err != nil {
				if !errs.IsExpectedErrors(err, []string{"InvalidConnectionStringOrPort.Duplicate"}) {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifyDBInstanceConnectionStringReq.GetActionName(), errs.AlibabaCloudSdkGoERROR)
				}
				// Duplicate is only safe to treat as the desired end state when the
				// live private endpoint carries the requested values: the same code
				// is also returned when the target prefix is taken by another
				// instance, in which case the endpoint keeps its old values and a
				// swallowed error would report a successful update that never
				// happened. Duplicate is additionally returned when the request was
				// re-sent after an earlier attempt had already applied the change
				// (e.g. the SDK transport auto-retries a timed-out call), while the
				// describe API echoes the new values asynchronously, so a single
				// immediate read is not enough to tell the two cases apart. Poll
				// the endpoint through the echo wait and only surface the
				// duplicate when it never converges to the requested values.
				echoErr := kvstoreWaitForEcho(5*time.Minute, func() error {
					netInfoList, describeErr := r_kvstoreService.DescribeKvStoreInstanceNetInfo(d.Id())
					if describeErr != nil {
						return describeErr
					}
					liveConnectionString, livePort := kvstorePrivateEndpoint(netInfoList)
					livePrefix := strings.SplitN(liveConnectionString, ".", 2)[0]
					if prefix := d.Get("private_connection_prefix").(string); prefix != "" && prefix != livePrefix {
						return fmt.Errorf("private connection prefix expected %s but got %s: %w", prefix, livePrefix, kvstoreEchoPending)
					}
					if port := d.Get("private_connection_port").(string); port != "" && port != livePort {
						return fmt.Errorf("private connection port expected %s but got %s: %w", port, livePort, kvstoreEchoPending)
					}
					return nil
				})
				if echoErr != nil {
					// The endpoint never converged to the requested values: the
					// duplicate points at a real conflict (target prefix/port
					// taken by another instance). Surface the primary business
					// error.
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifyDBInstanceConnectionStringReq.GetActionName(), errs.AlibabaCloudSdkGoERROR)
				}
			}
			stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}
	update = false
	modifySecurityIpsReq := r_kvstore.CreateModifySecurityIpsRequest()
	modifySecurityIpsReq.InstanceId = d.Id()
	modifySecurityIpsReq.ModifyMode = "Cover"

	if d.HasChange("security_ips") {
		update = true
	}
	modifySecurityIpsReq.SecurityIps = convert.ConvertListToCommaSeparate(d.Get("security_ips").(*schema.Set).List())

	if d.HasChange("security_ip_group_attribute") {
		update = true
	}
	if v, ok := d.GetOk("security_ip_group_attribute"); ok {
		modifySecurityIpsReq.SecurityIpGroupAttribute = v.(string)
	}

	if d.HasChange("security_ip_group_name") {
		update = true
	}
	if v, ok := d.GetOk("security_ip_group_name"); ok {
		modifySecurityIpsReq.SecurityIpGroupName = v.(string)
	}

	if update {
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifySecurityIps(modifySecurityIpsReq)
		})
		logs.AddDebug(modifySecurityIpsReq.GetActionName(), raw)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifySecurityIpsReq.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 1*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	modifyInstanceSpecReq := map[string]interface{}{
		"RegionId":   client.RegionId,
		"AutoPay":    true,
		"InstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("instance_class") {
		update = true
	}
	if v, ok := d.GetOk("instance_class"); ok {
		modifyInstanceSpecReq["InstanceClass"] = v
		// Local-disk (classic architecture) instances require MajorVersion to be
		// carried alongside InstanceClass when changing the spec via
		// ModifyInstanceSpec; cloud-disk architecture (.ce/.ee/tair.*) specs do
		// not require it. MajorVersion must match the instance's engine_version;
		// when the state value is empty it is read from DescribeKvstoreInstance.
		if !IsCloudDiskSpec(fmt.Sprint(v)) {
			majorVersion, err := ResolveMajorVersionForSpecChange(d.Get("engine_version").(string), r_kvstoreService.DescribeKvstoreInstance, d.Id())
			if err != nil {
				return errs.WrapError(err)
			}
			if majorVersion != "" {
				modifyInstanceSpecReq["MajorVersion"] = majorVersion
			}
		}
	}

	// read_only_count and slave_read_only_count may be changed after other attributes changed, like secondary_zone_id
	// and ReadOnlyCount and SlaveReadOnlyCount can not be changed together
	if !d.IsNewResource() && d.HasChange("read_only_count") {
		update = true

		if v, ok := d.GetOkExists("read_only_count"); ok {
			modifyInstanceSpecReq["ReadOnlyCount"] = v
		}
	}

	// Skip re-sending ReplicaCount/SlaveReplicaCount to ModifyInstanceSpec
	// when the preceding MigrateToOtherZone already consumed this replica
	// distribution change. Re-applying it here would carry the unchanged
	// InstanceClass as well and trigger InstanceClassDoesNotChange, failing the
	// apply after a successful migration. Independent replica count changes (no
	// AZ migration) still go through ModifyInstanceSpec below; d.Get (not
	// d.GetOk) is used so an explicitly-set zero value is not dropped, since the
	// two attributes are independent optional parameters here.
	if !migrateConsumedReplicaChange && !d.IsNewResource() && d.HasChange("replica_count") {
		update = true

		modifyInstanceSpecReq["ReplicaCount"] = d.Get("replica_count")
	}

	if !migrateConsumedReplicaChange && !d.IsNewResource() && d.HasChange("slave_replica_count") {
		update = true

		modifyInstanceSpecReq["SlaveReplicaCount"] = d.Get("slave_replica_count")
	}

	if v, ok := d.GetOk("effective_time"); ok {
		modifyInstanceSpecReq["EffectiveTime"] = v
	}

	if v, ok := d.GetOk("business_info"); ok {
		modifyInstanceSpecReq["BusinessInfo"] = v
	}

	if v, ok := d.GetOk("coupon_no"); ok {
		modifyInstanceSpecReq["CouponNo"] = v
	}

	if v, ok := d.GetOkExists("force_upgrade"); ok {
		modifyInstanceSpecReq["ForceUpgrade"] = v
	}

	if v, ok := d.GetOk("order_type"); ok {
		modifyInstanceSpecReq["OrderType"] = v
	}

	if update {
		action := "ModifyInstanceSpec"
		modifyInstanceSpecReq["ClientToken"] = helper.BuildClientToken(action)
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, modifyInstanceSpecReq, false)
			if err != nil {
				// InternalFailure (HTTP 400) is a transient server-side error
				// observed on spec changes; retrying reuses the same
				// ClientToken, so the bounded retry is a same-operation retry.
				if errs.IsExpectedErrors(err, []string{"InternalFailure"}) {
					wait()
					return retry.RetryableError(err)
				}
				if errs.IsExpectedErrors(err, []string{"MissingRedisUsedmemoryUnsupportPerfItem", "Task.Conflict"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyInstanceSpecReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "InstanceStatus"))
		if _, err := instanceStatusConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "IsOrderCompleted"))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		if fmt.Sprint(modifyInstanceSpecReq["EffectiveTime"]) != "MaintainTime" && d.HasChange("instance_class") {
			stateConf := helper.BuildStateConf([]string{}, []string{modifyInstanceSpecReq["InstanceClass"].(string)}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "RealInstanceClass"))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	// read_only_count and slave_read_only_count may be changed after other attributes changed, like secondary_zone_id
	// and ReadOnlyCount and SlaveReadOnlyCount can not be changed together
	if !d.IsNewResource() && d.HasChange("slave_read_only_count") {
		update = true

		if v, ok := d.GetOkExists("slave_read_only_count"); ok {
			modifyInstanceSpecReq["SlaveReadOnlyCount"] = v
		}

		delete(modifyInstanceSpecReq, "ReadOnlyCount")

		action := "ModifyInstanceSpec"
		modifyInstanceSpecReq["ClientToken"] = helper.BuildClientToken(action)

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, modifyInstanceSpecReq, false)
			if err != nil {
				// InternalFailure (HTTP 400) is a transient server-side error
				// observed on spec changes; retrying reuses the same
				// ClientToken, so the bounded retry is a same-operation retry.
				if errs.IsExpectedErrors(err, []string{"InternalFailure"}) {
					wait()
					return retry.RetryableError(err)
				}
				if errs.IsExpectedErrors(err, []string{"MissingRedisUsedmemoryUnsupportPerfItem", "Task.Conflict"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyInstanceSpecReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "InstanceStatus"))
		if _, err := instanceStatusConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "IsOrderCompleted"))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	update = false
	modifyInstanceMajorVersionReq := r_kvstore.CreateModifyInstanceMajorVersionRequest()
	modifyInstanceMajorVersionReq.InstanceId = d.Id()
	if !d.IsNewResource() && d.HasChange("engine_version") {
		update = true
	}

	modifyInstanceMajorVersionReq.MajorVersion = d.Get("engine_version").(string)
	if v, ok := d.GetOk("effective_time"); ok {
		modifyInstanceMajorVersionReq.EffectiveTime = v.(string)
	}
	if update {
		raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
			return r_kvstoreClient.ModifyInstanceMajorVersion(modifyInstanceMajorVersionReq)
		})
		logs.AddDebug(modifyInstanceMajorVersionReq.GetActionName(), raw)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifyInstanceMajorVersionReq.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 300*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if d.HasChange("parameters") {
		request := r_kvstore.CreateModifyInstanceConfigRequest()
		request.InstanceId = d.Id()
		config := make(map[string]interface{})
		documented := d.Get("parameters").(*schema.Set).List()
		if len(documented) > 0 {
			for _, i := range documented {
				key := i.(map[string]interface{})["name"].(string)
				value := i.(map[string]interface{})["value"]
				config[key] = value
			}
			cfg, _ := convert.ConvertMaptoJsonString(config)
			request.Config = cfg

			raw, err := client.WithRKvstoreClient(func(r_kvstoreClient *r_kvstore.Client) (interface{}, error) {
				return r_kvstoreClient.ModifyInstanceConfig(request)
			})
			logs.AddDebug(request.GetActionName(), raw)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 120*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

	}
	if d.HasChange("enable_public") {
		prefix := d.Get("connection_string_prefix").(string)
		port := fmt.Sprintf("%s", d.Get("port"))
		target := d.Get("enable_public").(bool)

		if target {
			request := r_kvstore.CreateAllocateInstancePublicConnectionRequest()
			request.InstanceId = d.Id()
			request.ConnectionStringPrefix = prefix
			request.Port = port

			raw, err := client.WithRKvstoreClient(func(client *r_kvstore.Client) (interface{}, error) {
				return client.AllocateInstancePublicConnection(request)
			})
			logs.AddDebug(request.GetActionName(), raw)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 120*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
		if !target && d.Get("connection_string") != "" {
			request := r_kvstore.CreateReleaseInstancePublicConnectionRequest()
			request.InstanceId = d.Id()
			request.CurrentConnectionString = d.Get("connection_string").(string)

			raw, err := client.WithRKvstoreClient(func(client *r_kvstore.Client) (interface{}, error) {
				return client.ReleaseInstancePublicConnection(request)
			})
			logs.AddDebug(request.GetActionName(), raw)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
			}
			stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 120*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}
	update = false
	modifyInstanceTDERequest := map[string]interface{}{
		"InstanceId": d.Id(),
	}
	if d.HasChange("tde_status") {
		update = true
		if v, ok := d.GetOk("tde_status"); ok {
			modifyInstanceTDERequest["TDEStatus"] = v
		}
	}
	if d.HasChange("encryption_name") {
		update = true
		if v, ok := d.GetOk("encryption_name"); ok {
			modifyInstanceTDERequest["EncryptionName"] = v
		}
	}
	if d.HasChange("encryption_key") {
		update = true
		if v, ok := d.GetOk("encryption_key"); ok {
			modifyInstanceTDERequest["EncryptionKey"] = v
		}
	}
	if d.HasChange("role_arn") {
		update = true
		if v, ok := d.GetOk("role_arn"); ok {
			modifyInstanceTDERequest["RoleArn"] = v
		}
	}
	if update {
		action := "ModifyInstanceTDE"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err := retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, modifyInstanceTDERequest, false)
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && d.HasChange("shard_count") {
		if instanceClass, ok := d.GetOk("instance_class"); ok {
			if !IsCloudDiskSpec(fmt.Sprint(instanceClass)) {
				return errs.WrapErrorf(err, "The instance_class(%s) is not cloud disk specification, if you want to modify the shard_count, you can do this by modifying instance_class.", instanceClass)
			}
		}

		oldEntry, newEntry := d.GetChange("shard_count")
		oldEntryValue := oldEntry.(int)
		newEntryValue := newEntry.(int)
		removed := oldEntryValue - newEntryValue
		added := newEntryValue - oldEntryValue

		if removed > 0 {
			action := "DeleteShardingNode"
			request := make(map[string]interface{})
			request["InstanceId"] = d.Id()
			request["ShardCount"] = removed
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, false)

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

			instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "InstanceStatus"))
			if _, err := instanceStatusConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}

			stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "IsOrderCompleted"))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}

		}

		if added > 0 {
			action := "AddShardingNode"
			request := make(map[string]interface{})
			request["InstanceId"] = d.Id()
			request["ShardCount"] = added
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, true)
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
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

			instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "InstanceStatus"))
			if _, err := instanceStatusConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}

			stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "IsOrderCompleted"))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}

		}

	}

	update = false
	modifyDBInstanceAutoUpgradeReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if d.HasChange("is_auto_upgrade_open") {
		update = true
	}
	if v, ok := d.GetOk("is_auto_upgrade_open"); ok {
		modifyDBInstanceAutoUpgradeReq["Value"] = v
	}

	if update {
		action := "ModifyDBInstanceAutoUpgrade"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, modifyDBInstanceAutoUpgradeReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceAutoUpgradeReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		// ModifyDBInstanceAutoUpgrade applies asynchronously: right after the
		// call returns, DescribeEngineVersion can still report the previous
		// IsAutoUpgradeOpen, and the post-apply Read would then persist that
		// stale flag over the configured value. Wait (bounded) for
		// DescribeEngineVersion to echo the value this call sent, mirroring the
		// backup-policy echo wait above; if the echo never arrives, surface the
		// mismatch instead of silently persisting the stale flag.
		if v, ok := modifyDBInstanceAutoUpgradeReq["Value"]; ok {
			expected := fmt.Sprint(v)
			if err := kvstoreWaitForEcho(5*time.Minute, func() error {
				engineVersionObject, err := r_kvstoreService.DescribeKvStoreEngineVersion(d.Id())
				if err != nil {
					return err
				}
				if got := fmt.Sprint(engineVersionObject["IsAutoUpgradeOpen"]); got != expected {
					return fmt.Errorf("is_auto_upgrade_open expected %s but got %s: %w", expected, got, kvstoreEchoPending)
				}
				return nil
			}); err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DescribeEngineVersion", errs.AlibabaCloudSdkGoERROR)
			}
		}

	}

	update = false
	modifyInstanceBandwidthReq := map[string]interface{}{
		"InstanceId": d.Id(),
	}

	if kvstoreShouldApplyBandwidth(d) {
		update = true

		if v, ok := d.GetOkExists("bandwidth"); ok {
			modifyInstanceBandwidthReq["TargetIntranetBandwidth"] = v
		}
	}

	if update {
		action := "ModifyInstanceBandwidth"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, modifyInstanceBandwidthReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyInstanceBandwidthReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "InstanceStatus"))
		if _, err := instanceStatusConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "IsOrderCompleted"))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	modifyGlobalSecurityIPGroupRelationReq := map[string]interface{}{
		"RegionId":    client.RegionId,
		"DBClusterId": d.Id(),
	}

	if d.HasChange("global_security_group_list") {
		update = true

		modifyGlobalSecurityIPGroupRelationReq["GlobalSecurityGroupId"] = convert.ConvertListToCommaSeparate(d.Get("global_security_group_list").(*schema.Set).List())
	}

	if update {
		action := "ModifyGlobalSecurityIPGroupRelation"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, modifyGlobalSecurityIPGroupRelationReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyGlobalSecurityIPGroupRelationReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChanges("bandwidth_burst", "additional_bandwidth") {
		enableAdditionalBandwidthReq := map[string]interface{}{
			"InstanceId": d.Id(),
			"ChargeType": "PostPaid",
		}
		// GetOkExists is intentional in this update path: a removed bandwidth_burst reads as
		// (false, true), so removal sends BandWidthBurst=false and disables burst. That is the
		// documented removal semantics and is covered by the acceptance test's removal step;
		// the GetRawConfig() alternative would change it to "leave burst as-is".
		if v, ok := d.GetOkExists("bandwidth_burst"); ok {
			enableAdditionalBandwidthReq["BandWidthBurst"] = v
		}

		// additional_bandwidth is Optional+Computed, so d.Get would also return the value read
		// back from DescribeRoleZoneInfo. Only the raw configuration says what the user actually
		// configured; otherwise a value removed from the configuration would be re-applied.
		if targets, err := additionalBandwidthEntriesFromRawConfig(d); err != nil {
			return errs.WrapError(err)
		} else if len(targets) > 0 {
			instance, err := r_kvstoreService.DescribeKvstoreInstance(d.Id())
			if err != nil {
				return errs.WrapError(err)
			}
			architectureType := fmt.Sprint(instance["ArchitectureType"])
			shardCount, _ := strconv.Atoi(fmt.Sprint(instance["ShardCount"]))
			var shardNames []string
			if additionalBandwidthNeedsShardNames(targets) {
				dataNodes, err := r_kvstoreService.DescribeKvstoreDataNodes(d.Id())
				if err != nil {
					return errs.WrapError(err)
				}
				shardNames = additionalBandwidthShardNames(additionalBandwidthNodeExtras(dataNodes))
			}
			nodeIds, bandwidths, err := buildAdditionalBandwidthRequest(architectureType, shardCount, shardNames, targets)
			if err != nil {
				return errs.WrapError(err)
			}
			if nodeIds != "" {
				enableAdditionalBandwidthReq["NodeId"] = nodeIds
			}
			enableAdditionalBandwidthReq["Bandwidth"] = bandwidths
		}

		if len(enableAdditionalBandwidthReq) > 2 {
			action := "EnableAdditionalBandwidth"
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, enableAdditionalBandwidthReq, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"CanNotAcquireLock", "Task.Conflict"}) || helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, enableAdditionalBandwidthReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

			instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "InstanceStatus"))
			if _, err := instanceStatusConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}

			stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "IsOrderCompleted"))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	d.Partial(false)

	return ResourceAliCloudKvstoreInstanceRead(d, meta)
}

func ResourceAliCloudKvstoreInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)

	r_kvstoreService := R_kvstoreService{client}
	instance, err := r_kvstoreService.DescribeKvstoreInstance(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}

	if fmt.Sprint(instance["ChargeType"]) == string(PrePaid) {
		if !d.Get("force_delete").(bool) {
			return errs.WrapError(errs.Error("'PrePaid' instance cannot be destroyed: please convert it to 'PostPaid' (set payment_type = \"PostPaid\" and re-apply), set 'force_delete' to true to convert it to 'PostPaid' before deletion, or unsubscribe it in the console. To remove it from the state only, run 'terraform state rm'."))
		}
		if err := transformKvstoreInstanceChargeTypeForDelete(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}

	var response map[string]interface{}
	action := "DeleteInstance"
	request := map[string]interface{}{
		"InstanceId": d.Id(),
		"RegionId":   client.RegionId,
	}
	if v, ok := d.GetOk("global_instance_id"); ok {
		request["GlobalInstanceId"] = v.(string)
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err = client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, true)
		if err != nil {
			if errs.NoCodeRegexRetry(err) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidInstanceId.NotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 60*time.Second, r_kvstoreService.KvstoreInstanceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

// transformKvstoreInstanceChargeTypeForDelete converts a PrePaid kvstore instance to PostPaid before force deletion.
// It mirrors the TransformInstanceChargeType orchestration used by Update, but forces ChargeType to PostPaid
// so the subsequent DeleteInstance can proceed. The remaining subscription period is settled by the cloud.
func transformKvstoreInstanceChargeTypeForDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	r_kvstoreService := R_kvstoreService{client}
	action := "TransformInstanceChargeType"
	request := map[string]interface{}{
		"InstanceId": d.Id(),
		"RegionId":   client.RegionId,
		"ChargeType": string(PostPaid),
		"AutoPay":    true,
	}
	_, err := helper.RetryWithPolicy(context.Background(), client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		response, err := client.RpcPost("R-kvstore", "2015-01-01", action, nil, request, false)
		if err != nil {
			return nil, err
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	// Wait for the instance to return to Normal after the transform.
	instanceStatusConf := helper.BuildStateConf([]string{}, []string{"Normal"}, d.Timeout(schema.TimeoutDelete), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "InstanceStatus"))
	if _, err := instanceStatusConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// Verify ChargeType has converged to PostPaid before deletion.
	stateConf := helper.BuildStateConf([]string{}, []string{string(PostPaid)}, d.Timeout(schema.TimeoutDelete), 10*time.Second, r_kvstoreService.KvstoreInstanceAttributeRefreshFunc(d.Id(), "ChargeType"))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

func refreshParameters(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	r_kvstoreService := R_kvstoreService{client}

	var param []map[string]interface{}
	_, ok := d.GetOk("parameters")
	if !ok {
		d.Set("parameters", param)
		return nil
	}

	object, err := r_kvstoreService.DescribeKvstoreInstance(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	m := make(map[string]interface{})
	err = json.Unmarshal([]byte(fmt.Sprint(object["Config"])), &m)
	if err != nil {
		return errs.WrapError(err)
	}

	for k, v := range m {
		parameter := map[string]interface{}{
			"name":  k,
			"value": v,
		}
		param = append(param, parameter)
	}
	d.Set("parameters", param)
	return nil
}

func convertModifyInstanceTDERequest(source interface{}) interface{} {
	switch source {
	case "enabled":
		return "Enabled"
	case "disabled":
		return "Disabled"
	}
	return source
}

func IsCloudDiskSpec(instanceClass string) bool {
	if strings.HasSuffix(instanceClass, ".ce") || strings.HasSuffix(instanceClass, ".ee") || strings.HasPrefix(instanceClass, "tair.") {
		return true
	}

	return false
}

// ResolveMajorVersionForSpecChange resolves the MajorVersion value to carry
// alongside InstanceClass when changing the spec of a local-disk (classic
// architecture) instance via ModifyInstanceSpec. The R-kvstore
// ModifyInstanceSpec API requires MajorVersion (valid values: 2.8/4.0/5.0,
// identical to the instance's engine_version) to be sent together with
// InstanceClass for classic instances; cloud-disk architecture specs do not
// require it. This helper prefers the engine_version stored in Terraform
// state; when that value is empty it falls back to DescribeKvstoreInstance,
// whose EngineVersion reflects the instance's current major version.
func ResolveMajorVersionForSpecChange(engineVersion string, describeFunc func(id string) (map[string]interface{}, error), instanceId string) (string, error) {
	if engineVersion != "" {
		return engineVersion, nil
	}
	object, err := describeFunc(instanceId)
	if err != nil {
		return "", err
	}
	version, ok := object["EngineVersion"]
	if !ok || version == nil {
		return "", nil
	}
	return fmt.Sprint(version), nil
}

// Only skip known Redis Community Edition classes. Let the service validate
// other classes, including the AOF prerequisite for supported Tair instances.
func isRedisCommunityClass(class string) bool {
	return strings.HasPrefix(class, "redis.") && strings.HasSuffix(class, ".ce")
}

func kvstoreBackupLogDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	// A class from another resource may only resolve during apply. Defer
	// the flag too, so resolving to a community class cannot invalidate the plan.
	if !d.NewValueKnown("instance_class") {
		return d.SetNewComputed("enable_backup_log")
	}
	if isRedisCommunityClass(d.Get("instance_class").(string)) {
		return d.Clear("enable_backup_log")
	}
	return nil
}

func warnKvstoreCommunityBackupLog(_ context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
	class, err := cty.GetAttrPath("instance_class").Apply(req.RawConfig)
	if err != nil || !class.IsKnown() || class.IsNull() || !isRedisCommunityClass(class.AsString()) {
		return
	}
	path := cty.GetAttrPath("enable_backup_log")
	flag, err := path.Apply(req.RawConfig)
	if err != nil || !flag.RawEquals(cty.NumberIntVal(1)) {
		return
	}
	resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
		Severity:      diag.Warning,
		Summary:       "Redis Community Edition does not support data flashback",
		Detail:        fmt.Sprintf("The provider ignores enable_backup_log = 1 for %s. Data flashback will remain disabled. Remove this argument or use a supported Tair instance with appendonly set to yes.", class.AsString()),
		AttributePath: path,
	})
}

func kvstoreBackupPolicyRequest(d *schema.ResourceData) *r_kvstore.ModifyBackupPolicyRequest {
	// CreateInstance does not accept EnableBackupLog. On create, GetOkExists
	// distinguishes an explicit 0 from an omitted Optional+Computed flag.
	value, configured := d.GetOkExists("enable_backup_log")
	community := isRedisCommunityClass(d.Get("instance_class").(string))
	logChanged := d.HasChange("enable_backup_log")
	if d.IsNewResource() {
		logChanged = configured
	}
	if (community || !logChanged) && !d.HasChange("backup_period") && !d.HasChange("backup_time") {
		return nil
	}
	req := r_kvstore.CreateModifyBackupPolicyRequest()
	req.InstanceId = d.Id()
	req.PreferredBackupPeriod = convert.ConvertListToCommaSeparate(d.Get("backup_period").(*schema.Set).List())
	req.PreferredBackupTime = d.Get("backup_time").(string)
	if !community && configured {
		req.EnableBackupLog = requests.NewInteger(value.(int))
	}
	return req
}

// sameBackupPeriod compares two comma-separated backup period lists as sets.
// backup_period is a TypeSet, so the ModifyBackupPolicy request is built from
// the set's hash order, while the DescribeBackupPolicy echo follows the
// server's canonical order; equality must ignore ordering.
func sameBackupPeriod(request, response string) bool {
	requestList := strings.Split(request, ",")
	responseList := strings.Split(response, ",")
	if len(requestList) != len(responseList) {
		return false
	}
	seen := make(map[string]int, len(requestList))
	for _, day := range requestList {
		seen[day]++
	}
	for _, day := range responseList {
		seen[day]--
		if seen[day] < 0 {
			return false
		}
	}
	return true
}

// kvstoreEchoPending marks a post-modify echo poll where the describe API
// succeeded but has not yet reflected the values the modify call sent. The
// echo wait keeps polling until the echo arrives or the wait budget ends.
var kvstoreEchoPending = errors.New("kvstore echo pending")

// kvstoreWaitForEcho polls probe under helper.Retry until the values a modify
// call sent are echoed back. probe reports a still-outstanding echo by
// wrapping kvstoreEchoPending; any other error it returns is terminal unless
// the standard read policy classifies it as retryable (throttling, transient
// transport, bounded 5xx). On timeout the last error surfaces, so the caller
// sees which value never converged.
func kvstoreWaitForEcho(timeout time.Duration, probe func() error) error {
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, kvstoreEchoPending)
	})
	return helper.Retry(context.Background(), timeout, policy, probe)
}
