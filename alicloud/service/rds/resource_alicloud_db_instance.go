package rds

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	tftags "github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	DefaultDBInstanceIpArrayName = "default"
	// DBInstanceIPArrayGroupLimit is the documented maximum number of IP
	// whitelist groups per instance. The undeletable default group always
	// occupies one of them, and the legacy group selected through
	// db_instance_ip_array_name occupies a second one whenever it is distinct
	// from the default group, so the block set holds what remains.
	DBInstanceIPArrayGroupLimit = 200
)

func resourceAliCloudDBInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudDBInstanceCreate,
		Read:   resourceAliCloudDBInstanceRead,
		Update: resourceAliCloudDBInstanceUpdate,
		Delete: resourceAliCloudDBInstanceDelete,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
			if legacySecurityIpsConfiguredEmpty(d.GetRawConfig()) {
				if legacySecurityIpsStateIsLocalhost(d) {
					old, _ := d.GetChange("security_ips")
					if err := d.SetNew("security_ips", old); err != nil {
						return err
					}
				} else if err := d.SetNewComputed("security_ips"); err != nil {
					return err
				}
			}
			if err := validateDBInstanceIpArrays(d); err != nil {
				return err
			}
			return validateDBInstanceIpArraysOwnership(ctx, d, meta)
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(50 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"engine": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"engine_version": {
				Type: schema.TypeString,
				// Remove this limitation and refer to https://www.alibabacloud.com/help/doc-detail/26228.htm each time
				//ValidateFunc: validateAllowedStringValue([]string{"5.5", "5.6", "5.7", "2008r2", "2012", "9.4", "9.3", "10.0"}),
				Required: true,
			},
			"instance_type": {
				Type:     schema.TypeString,
				Required: true,
			},

			"instance_storage": {
				Type:     schema.TypeInt,
				Required: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("storage_auto_scale"); ok && v.(string) == "Enable" && old != "" && new != "" && old != new {
						return true
					}
					if v, ok := d.GetOk("instance_charge_type"); ok && v.(string) == "Serverless" && old != "" && new != "" && old != new {
						return true
					}
					return false
				},
			},

			"instance_charge_type": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{string(Postpaid), string(Prepaid), string(Serverless)}, false),
				Optional:     true,
				Default:      Postpaid,
			},
			"period": {
				Type:             schema.TypeInt,
				ValidateFunc:     validators.IntInSlice([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36}),
				Optional:         true,
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'PrePaid' RDS instance. When set to true, the instance is converted to 'PostPaid' before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a Subscription DB instance.",
			},
			"monitoring_period": {
				Type:         schema.TypeInt,
				ValidateFunc: validators.IntInSlice([]int{5, 10, 60, 300}),
				Optional:     true,
				Computed:     true,
			},
			"auto_renew": {
				Type:             schema.TypeBool,
				Optional:         true,
				Default:          false,
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
			},
			"auto_renew_period": {
				Type:             schema.TypeInt,
				ValidateFunc:     validators.IntBetween(1, 12),
				Optional:         true,
				Default:          1,
				DiffSuppressFunc: PostPaidAndRenewDiffSuppressFunc,
			},
			"force": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Yes", "No"}, false),
			},
			"node_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},

			"db_time_zone": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},

			"vswitch_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					// If it is a new resource, do not suppress.
					if d.Id() == "" {
						return false
					}
					// If it is not a new resource and it is a multi-zone deployment, it needs to be suppressed.
					return len(strings.Split(new, ",")) > 1
				},
			},
			"private_ip_address": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"instance_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(2, 256),
			},

			"connection_string": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"connection_string_prefix": {
				Type:     schema.TypeString,
				Optional: true,
				//ValidateFunc: StringLenBetween(8, 64),
				Computed: true,
			},

			"port": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},

			"security_ips": {
				Type:     schema.TypeSet,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
				Optional: true,
			},
			// Direct group management is limited to ordinary MySQL, PostgreSQL
			// and SQL Server groups. Templates and groups with a nonempty API
			// attribute are protected.
			"db_instance_ip_arrays": {
				Type:          schema.TypeSet,
				Optional:      true,
				ConflictsWith: []string{"template_id_list"},
				MaxItems:      DBInstanceIPArrayGroupLimit - 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringLenBetween(1, 64),
						},
						"security_ips": {
							Type:     schema.TypeSet,
							Optional: true,
							MinItems: 1,
							Elem:     &schema.Schema{Type: schema.TypeString, ValidateFunc: validateDBInstanceIpArraySecurityIpsEntry},
						},
					},
				},
			},
			// db_instance_ip_arrays_managed is the authoritative ownership
			// record for the groups declared in db_instance_ip_arrays. A failed
			// apply can retain the planned db_instance_ip_arrays set while this
			// computed map keeps its prior confirmed value, so Read, removal and
			// rename decisions must use this record instead. It is written only
			// after the API call and a read-back confirm the group.
			"db_instance_ip_arrays_managed": {
				Type:     schema.TypeMap,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"db_instance_ip_array_name": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: securityIpsDiffSuppressFunc,
			},
			"db_instance_ip_array_attribute": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: securityIpsDiffSuppressFunc,
			},
			"db_instance_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"security_ip_type": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: securityIpsDiffSuppressFunc,
			},
			"whitelist_network_type": {
				Type:             schema.TypeString,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"Classic", "VPC", "MIX"}, false),
				DiffSuppressFunc: securityIpsDiffSuppressFunc,
			},
			"modify_mode": {
				Type:             schema.TypeString,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"Cover", "Append", "Delete"}, false),
				DiffSuppressFunc: securityIpsDiffSuppressFunc,
			},
			"security_group_id": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"security_group_ids"},
				Deprecated:    "Attribute `security_group_id` has been deprecated from 1.69.0 and use `security_group_ids` instead.",
			},
			"security_group_ids": {
				Type:     schema.TypeSet,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
				Optional: true,
			},
			"security_ip_mode": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{NormalMode, SafetyMode}, false),
				Optional:     true,
				Default:      NormalMode,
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
			"pg_hba_conf": {
				Type: schema.TypeSet,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:     schema.TypeString,
							Required: true,
						},
						"mask": {
							Type:     schema.TypeString,
							Optional: true,
							// if attribute contains Optional feature, need to add Default: "", otherwise when terraform plan is executed, unmodified items wil detect differences.
							Default: "",
						},
						"database": {
							Type:     schema.TypeString,
							Required: true,
						},
						"priority_id": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"address": {
							Type:     schema.TypeString,
							Required: true,
						},
						"user": {
							Type:     schema.TypeString,
							Required: true,
						},
						"method": {
							Type:     schema.TypeString,
							Required: true,
						},
						"option": {
							Type:     schema.TypeString,
							Optional: true,
							Default:  "",
						},
					},
				},
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("engine").(string) != string(PostgreSQL)
				},
			},
			"force_restart": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"tags": tftags.TagsSchema(),
			"babelfish_config": {
				Type: schema.TypeSet,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"babelfish_enabled": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"migration_mode": {
							Type:         schema.TypeString,
							Required:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"single-db", "multi-db"}, false),
						},
						"master_username": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"master_user_password": {
							Type:      schema.TypeString,
							Required:  true,
							ForceNew:  true,
							Sensitive: true,
						},
					},
				},
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"babelfish_port": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"maintain_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			// Default to Manual
			"auto_upgrade_minor_version": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Auto", "Manual"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("engine").(string) != "MySQL" && d.Get("engine").(string) != "PostgreSQL"
				},
			},
			"db_instance_storage_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"local_ssd", "cloud_ssd", "cloud_essd", "cloud_essd2", "cloud_essd3", "general_essd"}, false),
			},
			"sql_collector_status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Enabled", "Disabled"}, false),
				Computed:     true,
			},
			"sql_collector_config_value": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntInSlice([]int{30, 180, 365, 1095, 1825}),
				Default:      30,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("sql_collector_status"); ok && strings.ToLower(v.(string)) == "enabled" {
						return false
					}
					return true
				},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"ssl_action": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Open", "Close", "Update"}, false),
				Optional:     true,
				Computed:     true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					// currently, only mysql serverless support setting ssl_action
					return d.Get("instance_charge_type").(string) == "Serverless" && d.Get("engine").(string) != "MySQL"
				},
			},
			"ssl_connection_string": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: sslActionDiffSuppressFunc,
			},
			"tde_status": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Enabled", "Disabled"}, false),
				Optional:     true,
				Computed:     true,
			},
			"ssl_status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"encryption_key": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					engine := d.Get("engine").(string)
					encryptionKey := d.Get("encryption_key").(string)
					if engine != "PostgreSQL" && engine != "MySQL" && engine != "SQLServer" {
						return true
					}
					if engine == "PostgreSQL" {
						if encryptionKey == "ServiceKey" && old != "" {
							return true
						}
						if encryptionKey == "disabled" && old == "" {
							return true
						}
					}
					return false
				},
			},
			"tde_encryption_key": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"zone_id_slave_a": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"zone_id_slave_b": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"ca_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"server_cert": {
				Type:      schema.TypeString,
				Optional:  true,
				Computed:  true,
				Sensitive: true,
			},
			"server_key": {
				Type:      schema.TypeString,
				Optional:  true,
				Computed:  true,
				Sensitive: true,
			},
			"client_ca_enabled": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"client_ca_cert": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"client_crl_enabled": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"client_cert_revocation_list": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"acl": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"replication_acl": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},

			"upgrade_db_instance_kernel_version": {
				Type:       schema.TypeBool,
				Optional:   true,
				Deprecated: "Attribute `upgrade_db_instance_kernel_version` has been deprecated from 1.198.0 and use `target_minor_version` instead.",
			},
			"upgrade_time": {
				Type:             schema.TypeString,
				Optional:         true,
				ValidateFunc:     validators.StringInSlice([]string{"Immediate", "MaintainTime", "SpecifyTime"}, false),
				DiffSuppressFunc: kernelSmallVersionDiffSuppressFunc,
			},
			"switch_time": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: kernelSmallVersionDiffSuppressFunc,
			},
			"target_minor_version": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"db_param_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"storage_auto_scale": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"Enable", "Disable"}, false),
				Optional:     true,
			},
			"storage_threshold": {
				Type:             schema.TypeInt,
				ValidateFunc:     validators.IntInSlice([]int{0, 10, 20, 30, 40, 50}),
				DiffSuppressFunc: StorageAutoScaleDiffSuppressFunc,
				Optional:         true,
			},
			"storage_upper_bound": {
				Type:             schema.TypeInt,
				ValidateFunc:     validators.IntAtLeast(0),
				DiffSuppressFunc: StorageAutoScaleDiffSuppressFunc,
				Optional:         true,
			},
			"ha_config": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Auto", "Manual"}, false),
			},
			"manual_ha_time": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("ha_config"); ok && v.(string) == "Manual" {
						return false
					}
					return true
				},
			},
			"released_keep_policy": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"None", "Lastest", "All"}, false),
			},
			"fresh_white_list_readins": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"deletion_protection": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"db_is_ignore_case": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"tcp_connection_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"SHORT", "LONG"}, false),
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"category": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Basic", "HighAvailability", "AlwaysOn", "Finance", "cluster", "serverless_basic", "serverless_standard", "serverless_ha"}, false),
			},
			"effective_time": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Immediate", "MaintainTime"}, false),
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"serverless_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"max_capacity": {
							Type:     schema.TypeFloat,
							Required: true,
						},
						"min_capacity": {
							Type:     schema.TypeFloat,
							Required: true,
						},
						"auto_pause": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"switch_force": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("instance_charge_type"); ok && v.(string) != "Serverless" {
						return true
					}
					return false
				},
			},
			"role_arn": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"direction": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Up", "Down", "TempUpgrade", "Serverless"}, false),
			},
			"pg_bouncer_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("engine").(string) != "PostgreSQL"
				},
			},
			"recovery_model": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("engine").(string) != "SQLServer"
				},
			},
			"bursting_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"optimized_writes": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"optimized", "none"}, false),
			},
			"template_id_list": {
				Type:          schema.TypeList,
				Optional:      true,
				Elem:          &schema.Schema{Type: schema.TypeInt},
				ConflictsWith: []string{"db_instance_ip_arrays"},
			},
			// lintignore: S006
			"templates": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeMap},
			},
			"cold_data_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"collect_stat_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Before", "After"}, false),
			},
			"time_zone": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},

			"collation": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"force_encryption": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					engine := d.Get("engine").(string)
					// ForceEncryption is supported by MySQL, PostgreSQL and SQL Server.
					// Suppress the diff for engines that do not support it.
					return engine != "MySQL" && engine != "PostgreSQL" && engine != "SQLServer"
				},
			},
			"ssl_certificate": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"ssl_password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"tde_certificate": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"tde_private_key": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"tde_password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"tde_db_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func parameterToHash(v interface{}) int {
	m := v.(map[string]interface{})
	return helper.Hashcode(m["name"].(string) + "|" + m["value"].(string))
}

func resourceAliCloudDBInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}
	var err error
	action := "CreateDBInstance"
	request, err := buildDBCreateRequest(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	d.SetId(response["DBInstanceId"].(string))

	// wait instance status change from Creating to running
	stateConf := helper.BuildStateConf([]string{"Creating"}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 3*time.Minute, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudDBInstanceUpdate(d, meta)
}

func resourceAliCloudDBInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}
	d.Partial(true)

	groups, _ := d.Get("db_instance_ip_arrays").(*schema.Set)
	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	if err := validateDBInstanceIpArraysEngine(d.Get("engine").(string), groups, managed); err != nil {
		return errs.WrapError(err)
	}
	if d.HasChange("db_instance_ip_arrays") || d.HasChange("template_id_list") {
		if err := validateDBInstanceIpArraysTemplateCoexistence(groups, managed, d.Get("template_id_list").([]interface{})); err != nil {
			return errs.WrapError(err)
		}
	}

	// One budget is computed once and shared by the whitelist ownership and
	// template prechecks, the group writes and every read-back or wait they
	// perform. A precheck retry must not leave a second full update window.
	var ipArraysDeadline time.Time
	if d.HasChange("db_instance_ip_arrays") || d.HasChange("template_id_list") {
		ipArraysDeadline = time.Now().Add(d.Timeout(schema.TimeoutUpdate))
	}

	// Run the ownership check before any other field is modified. A group that
	// already exists on the instance but is not recorded as managed by this
	// resource is never taken over, so the refusal must happen before the first
	// write of the whole update.
	if d.HasChange("db_instance_ip_arrays") {
		if err := precheckDBInstanceIpArraysOwnership(d, meta, ipArraysDeadline); err != nil {
			return errs.WrapError(err)
		}
	}
	stateConf := helper.BuildStateConf([]string{"DBInstanceClassChanging", "DBInstanceNetTypeChanging", "CONFIG_ENCRYPTING", "SSL_MODIFYING", "TDE_MODIFYING"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
	if d.HasChange("parameters") {
		if err := rdsService.ModifyParameters(d, "parameters"); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("deletion_protection") && (d.Get("instance_charge_type") == string(Postpaid) || d.Get("instance_charge_type") == string(Serverless)) {
		err := rdsService.ModifyDBInstanceDeletionProtection(d, "deletion_protection")
		if err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("tcp_connection_type") {
		err := rdsService.ModifyHADiagnoseConfig(d, "tcp_connection_type")
		if err != nil {
			return errs.WrapError(err)
		}
	}

	if err := rdsService.setInstanceTags(d); err != nil {
		return errs.WrapError(err)
	}
	var err error

	if d.HasChanges("storage_auto_scale", "storage_threshold", "storage_upper_bound") {
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		action := "ModifyDasInstanceConfig"
		request := map[string]interface{}{
			"DBInstanceId": d.Id(),
			"RegionId":     client.RegionId,
			"SourceIp":     client.SourceIp,
		}

		if v, ok := d.GetOk("storage_auto_scale"); ok && v.(string) != "" {
			request["StorageAutoScale"] = v
		}
		if v, ok := d.GetOk("storage_threshold"); ok {
			request["StorageThreshold"] = v.(int)
		}
		if v, ok := d.GetOk("storage_upper_bound"); ok {
			request["StorageUpperBound"] = v.(int)
		}

		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"OperationDenied.DBInstanceStatus"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)

		stateConf = helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		// wait instance status is running after modifying
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	payType := PayType(d.Get("instance_charge_type").(string))
	if !d.IsNewResource() && d.HasChange("instance_charge_type") {
		action := "TransformDBInstancePayType"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"PayType":      payType,
			"SourceIp":     client.SourceIp,
		}
		if payType == Prepaid {
			period := d.Get("period").(int)
			request["UsedTime"] = d.Get("period")
			request["Period"] = Month
			if period > 9 {
				request["UsedTime"] = period / 12
				request["Period"] = Year
			}
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		// wait instance status change from Creating to running
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	if payType == Prepaid && (d.HasChange("auto_renew") || d.HasChange("auto_renew_period")) {
		action := "ModifyInstanceAutoRenewalAttribute"
		request := map[string]interface{}{
			"DBInstanceId": d.Id(),
			"RegionId":     client.RegionId,
			"SourceIp":     client.SourceIp,
		}
		auto_renew := d.Get("auto_renew").(bool)
		if auto_renew {
			request["AutoRenew"] = "True"
		} else {
			request["AutoRenew"] = "False"
		}
		request["Duration"] = strconv.Itoa(d.Get("auto_renew_period").(int))
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("security_group_ids") || d.HasChange("security_group_id") {
		groupIds := d.Get("security_group_id").(string)
		if d.HasChange("security_group_ids") {
			groupIds = strings.Join(convert.ExpandStringList(d.Get("security_group_ids").(*schema.Set).List())[:], helper.CommaSeparated)
		}
		err := rdsService.ModifySecurityGroupConfiguration(d.Id(), groupIds)
		if err != nil {
			return errs.WrapError(err)
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("template_id_list") {
		oldIDs, newIDs := d.GetChange("template_id_list")
		oldIDSet := convertInterfaceListToSet(oldIDs.([]interface{}))
		newIDSet := convertInterfaceListToSet(newIDs.([]interface{}))

		addedIDs := getDifference(newIDSet, oldIDSet)
		removedIDs := getDifference(oldIDSet, newIDSet)
		templateCtx, cancel := context.WithDeadline(context.Background(), ipArraysDeadline)
		defer cancel()
		applyTemplateChanges := func(action string, ids []int) error {
			for _, id := range ids {
				if err := templateCtx.Err(); err != nil {
					return errs.WrapErrorf(fmt.Errorf("update timeout budget is exhausted before %s: %v", action, err), errs.IdMsg, d.Id())
				}
				request := map[string]interface{}{
					"RegionId":   client.RegionId,
					"InsName":    d.Id(),
					"TemplateId": id,
				}
				response, err := client.RpcPostWithContext(templateCtx, "Rds", "2014-08-15", action, nil, request)
				if err != nil {
					return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
				}
				logs.AddDebug(action, response, request)

				budget, ok := remainingLifecycleBudget(ipArraysDeadline)
				if !ok {
					return errs.WrapErrorf(fmt.Errorf("update timeout budget is exhausted after %s", action), errs.IdMsg, d.Id())
				}
				stateConf := helper.BuildStateConf(
					[]string{},
					[]string{"Running"},
					budget,
					5*time.Second,
					rdsService.dbInstanceStateRefreshFuncWithContext(templateCtx, d.Id(), []string{"Deleting"}, ipArraysDeadline),
				)
				if _, err := stateConf.WaitForStateContext(templateCtx); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
			return nil
		}
		if err := applyTemplateChanges("AttachWhitelistTemplateToInstance", addedIDs); err != nil {
			return err
		}
		if err := applyTemplateChanges("DetachWhitelistTemplateToInstance", removedIDs); err != nil {
			return err
		}
	}

	if d.HasChange("monitoring_period") {
		period := d.Get("monitoring_period").(int)
		action := "ModifyDBInstanceMonitor"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"Period":       strconv.Itoa(period),
			"SourceIp":     client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("maintain_time") {
		action := "ModifyDBInstanceMaintainTime"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"MaintainTime": d.Get("maintain_time"),
			"ClientToken":  helper.BuildClientToken(action),
			"SourceIp":     client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if d.HasChange("auto_upgrade_minor_version") {
		action := "ModifyDBInstanceAutoUpgradeMinorVersion"
		request := map[string]interface{}{
			"RegionId":                client.SourceIp,
			"DBInstanceId":            d.Id(),
			"AutoUpgradeMinorVersion": d.Get("auto_upgrade_minor_version"),
			"ClientToken":             helper.BuildClientToken(action),
			"SourceIp":                client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && d.HasChange("engine_version") && d.Get("engine").(string) == string(MySQL) {
		action := "UpgradeDBInstanceEngineVersion"
		request := map[string]interface{}{
			"RegionId":      client.SourceIp,
			"DBInstanceId":  d.Id(),
			"EngineVersion": d.Get("engine_version"),
			"EffectiveTime": d.Get("effective_time"),
			"ClientToken":   helper.BuildClientToken(action),
			"SourceIp":      client.SourceIp,
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && d.HasChange("engine_version") && d.Get("engine").(string) == string(SQLServer) {
		action := "ModifyDBInstanceSpec"
		request := map[string]interface{}{
			"RegionId":                 client.RegionId,
			"DBInstanceId":             d.Id(),
			"PayType":                  d.Get("instance_charge_type"),
			"EngineVersion":            d.Get("engine_version"),
			"DBInstanceClass":          d.Get("instance_type"),
			"AllowMajorVersionUpgrade": true,
			"ClientToken":              helper.BuildClientToken(action),
			"SourceIp":                 client.SourceIp,
		}
		if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
			request["EffectiveTime"] = v
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.Get("engine").(string) == string(PostgreSQL) && !d.IsNewResource() && d.HasChange("engine_version") {
		action := "UpgradeDBInstanceMajorVersionPrecheck"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"SourceIp":     client.SourceIp,
		}
		if v, ok := d.GetOk("engine_version"); ok && v.(string) != "" {
			request["TargetMajorVersion"] = v
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		taskId, formatErr := convert.FormatInt(response["TaskId"])
		if formatErr != nil {
			return formatErr
		}
		stateConf := helper.BuildStateConf([]string{}, []string{"Success"}, d.Timeout(schema.TimeoutUpdate), 3*time.Second, rdsService.RdsUpgradeMajorVersionRefreshFunc(d.Id(), taskId, []string{"Failed"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		stateConf = helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 3*time.Minute, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		action = "UpgradeDBInstanceMajorVersion"
		request = map[string]interface{}{
			"RegionId":       client.RegionId,
			"DBInstanceId":   d.Id(),
			"SwitchOver":     "true",
			"UpgradeMode":    "inPlaceUpgrade",
			"SwitchTimeMode": "Immediate",
			"SourceIp":       client.SourceIp,
		}
		if v, ok := d.GetOk("engine_version"); ok && v.(string) != "" {
			request["TargetMajorVersion"] = v
		}
		if v, ok := d.GetOk("instance_charge_type"); ok && v.(string) != "" {
			request["PayType"] = v
		}
		if v, ok := d.GetOk("collect_stat_mode"); ok && v.(string) != "" {
			request["CollectStatMode"] = v
		}
		if PayType(request["PayType"].(string)) == Prepaid {
			period := d.Get("period").(int)
			request["UsedTime"] = strconv.Itoa(period)
			request["Period"] = Month
			if period > 9 {
				request["UsedTime"] = strconv.Itoa(period / 12)
				request["Period"] = Year
			}
		}
		wait = helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
			if err != nil {
				if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"IncorrectDBInstanceState"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_rds_upgrade_db_instance", action, errs.AlibabaCloudSdkGoERROR)
		}
		stateConf = helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 3*time.Minute, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("security_ip_mode") && d.Get("security_ip_mode").(string) == SafetyMode {
		action := "MigrateSecurityIPMode"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"SourceIp":     client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("sql_collector_status") {
		action := "ModifySQLCollectorPolicy"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"SourceIp":     client.SourceIp,
		}
		if d.Get("sql_collector_status").(string) == "Enabled" {
			request["SQLCollectorStatus"] = "Enable"
		} else {
			request["SQLCollectorStatus"] = d.Get("sql_collector_status")
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		// wait instance status is running after modifying
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 0, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.Get("sql_collector_status").(string) == "Enabled" && d.HasChange("sql_collector_config_value") {
		action := "ModifySQLCollectorRetention"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"ConfigValue":  strconv.Itoa(d.Get("sql_collector_config_value").(int)),
			"SourceIp":     client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 0, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if string(SQLServer) == d.Get("engine").(string) && d.HasChange("tde_db_name") {
		oldVal, newVal := d.GetChange("tde_db_name")
		oldStr := strings.TrimSpace(oldVal.(string))
		newStr := strings.TrimSpace(newVal.(string))

		oldSet := make(map[string]bool)
		if oldStr != "" {
			for _, name := range strings.Split(oldStr, ",") {
				name = strings.TrimSpace(name)
				if name != "" {
					oldSet[name] = true
				}
			}
		}
		newSet := make(map[string]bool)
		if newStr != "" {
			for _, name := range strings.Split(newStr, ",") {
				name = strings.TrimSpace(name)
				if name != "" {
					newSet[name] = true
				}
			}
		}
		var toDisable []string
		for name := range oldSet {
			if !newSet[name] {
				toDisable = append(toDisable, name)
			}
		}
		var toEnable []string
		for name := range newSet {
			if !oldSet[name] {
				toEnable = append(toEnable, name)
			}
		}

		if oldStr == "" && newStr != "" {
			if v, ok := d.GetOk("tde_certificate"); !ok || v.(string) == "" {
				return errs.WrapError(fmt.Errorf("tde_certificate is required when tde_db_name changes from empty to non-empty"))
			}
			if v, ok := d.GetOk("tde_private_key"); !ok || v.(string) == "" {
				return errs.WrapError(fmt.Errorf("tde_private_key is required when tde_db_name changes from empty to non-empty"))
			}
			if v, ok := d.GetOk("tde_password"); !ok || v.(string) == "" {
				return errs.WrapError(fmt.Errorf("tde_password is required when tde_db_name changes from empty to non-empty"))
			}
		}

		for _, dbName := range toDisable {
			action := "ModifyDBInstanceTDE"
			request := map[string]interface{}{
				"RegionId":     client.RegionId,
				"DBInstanceId": d.Id(),
				"TDEStatus":    "Disabled",
				"DBName":       dbName,
				"SourceIp":     client.SourceIp,
			}
			response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			logs.AddDebug(action, response, request)
			stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 0, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		for _, dbName := range toEnable {
			action := "ModifyDBInstanceTDE"
			request := map[string]interface{}{
				"RegionId":     client.RegionId,
				"DBInstanceId": d.Id(),
				"TDEStatus":    "Enabled",
				"DBName":       dbName,
				"SourceIp":     client.SourceIp,
			}
			if v, ok := d.GetOk("tde_certificate"); ok && v.(string) != "" {
				request["Certificate"] = v.(string)
			}
			if v, ok := d.GetOk("tde_private_key"); ok && v.(string) != "" {
				request["PrivateKey"] = v.(string)
			}
			if v, ok := d.GetOk("tde_password"); ok && v.(string) != "" {
				request["PassWord"] = v.(string)
			}
			response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
			logs.AddDebug(action, response, request)
			stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 0, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	if d.HasChanges("tde_status") {
		action := "ModifyDBInstanceTDE"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"TDEStatus":    d.Get("tde_status"),
			"SourceIp":     client.SourceIp,
		}

		if "MySQL" == d.Get("engine").(string) || string(PostgreSQL) == d.Get("engine").(string) {
			if v, ok := d.GetOk("role_arn"); ok && v.(string) != "" {
				request["RoleARN"] = v.(string)
			}
			if v, ok := d.GetOk("tde_encryption_key"); ok && v.(string) != "" {
				request["EncryptionKey"] = v.(string)
				if ro, ok := request["RoleARN"].(string); !ok || ro == "" {
					roleArn, err := findKmsRoleArn(client, v.(string))
					if err != nil {
						return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
					}
					request["RoleARN"] = roleArn
				}
			}
		}

		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)

		// wait instance status is running after modifying
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if d.HasChanges("node_id") {
		action := "SwitchDBInstanceHA"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"NodeId":       d.Get("node_id"),
			"SourceIp":     client.SourceIp,
		}
		if v, ok := d.GetOk("force"); ok && v.(string) != "" {
			request["Force"] = v
		}
		if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
			request["EffectiveTime"] = v
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		// wait instance status is running after modifying
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		nodeId := d.Get("node_id").(string)
		stateConfNodeId := helper.BuildStateConf([]string{}, []string{nodeId}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceNodeIdRefreshFunc(d.Id()))
		if _, err := stateConfNodeId.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if d.HasChanges("ha_config", "manual_ha_time") {
		action := "ModifyHASwitchConfig"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"SourceIp":     client.SourceIp,
		}
		if v, ok := d.GetOk("ha_config"); ok && v.(string) != "" {
			request["HAConfig"] = v
		}
		if v, ok := d.GetOk("manual_ha_time"); ok && v.(string) != "" {
			request["ManualHATime"] = v
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		// wait instance status is running after modifying
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	connectUpdate := false
	connectAction := "ModifyDBInstanceConnectionString"
	connectRequest := map[string]interface{}{
		"DBInstanceId": d.Id(),
		"RegionId":     client.RegionId,
		"SourceIp":     client.SourceIp,
	}

	// port default to 3306 and if setting port to 3306, there will have a change
	if d.HasChanges("port", "connection_string_prefix", "babelfish_port") {
		instance, err := rdsService.DescribeDBInstance(d.Id())
		if err != nil {
			return err
		}
		connectionStringPrefix := strings.Split(instance["ConnectionString"].(string), ".")[0]

		connectRequest["CurrentConnectionString"] = instance["ConnectionString"]
		connectRequest["Port"] = instance["Port"]
		connectRequest["ConnectionStringPrefix"] = connectionStringPrefix
		if v, ok := d.GetOk("port"); ok && v != instance["Port"] {
			connectUpdate = true
			connectRequest["Port"] = v
		}
		if v, ok := d.GetOk("connection_string_prefix"); ok && v != connectionStringPrefix {
			connectUpdate = true
			connectRequest["ConnectionStringPrefix"] = v
		}
		if d.HasChange("babelfish_port") {
			connectUpdate = true
		}
		if v, ok := d.GetOk("babelfish_port"); ok {
			connectRequest["BabelfishPort"] = v
		}
		if connectUpdate {
			var response map[string]interface{}
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Rds", "2014-08-15", connectAction, nil, connectRequest, true)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), connectAction, errs.AlibabaCloudSdkGoERROR)
			}
			logs.AddDebug(connectAction, response, connectRequest)
			// wait instance status is running after modifying
			stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	if d.HasChanges("ssl_action", "ssl_connection_string", "force_encryption") {
		action := "ModifyDBInstanceSSL"
		request := map[string]interface{}{
			"DBInstanceId": d.Id(),
			"RegionId":     client.RegionId,
			"SourceIp":     client.SourceIp,
		}
		sslAction := d.Get("ssl_action").(string)
		if sslAction == "Close" {
			request["SSLEnabled"] = 0
		}
		if sslAction == "Open" {
			request["SSLEnabled"] = 1
		}
		if sslAction == "Update" {
			request["SSLEnabled"] = 2
		}

		if sslAction == "Update" && (d.Get("engine").(string) == "PostgreSQL" || d.Get("engine").(string) == "MySQL") {
			request["SSLEnabled"] = 1
		}

		instance, err := rdsService.DescribeDBInstance(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		if d.Get("engine").(string) == "PostgreSQL" {
			if d.HasChange("ca_type") {
				if v, ok := d.GetOk("ca_type"); ok && v.(string) != "" {
					request["CAType"] = v.(string)
				}
			}
			if d.HasChange("server_cert") {
				if v, ok := d.GetOk("server_cert"); ok && v.(string) != "" {
					request["ServerCert"] = v.(string)
				}
			}
			if d.HasChange("server_key") {
				if v, ok := d.GetOk("server_key"); ok && v.(string) != "" {
					request["ServerKey"] = v.(string)
				}
			}
			if d.HasChange("client_ca_enabled") {
				if v, ok := d.GetOk("client_ca_enabled"); ok {
					request["ClientCAEnabled"] = v.(int)
				}
			}
			if d.HasChange("client_ca_cert") {
				if v, ok := d.GetOk("client_ca_cert"); ok && v.(string) != "" {
					request["ClientCACert"] = v.(string)
				}
			}
			if d.HasChange("client_crl_enabled") {
				if v, ok := d.GetOk("client_crl_enabled"); ok {
					request["ClientCrlEnabled"] = v.(int)
				}
			}
			if d.HasChange("client_cert_revocation_list") {
				if v, ok := d.GetOk("client_cert_revocation_list"); ok && v.(string) != "" {
					request["ClientCertRevocationList"] = v.(string)
				}
			}
			if d.HasChange("acl") {
				if v, ok := d.GetOk("acl"); ok && v.(string) != "" {
					request["ACL"] = v.(string)
				}
			}
			if d.HasChange("replication_acl") {
				if v, ok := d.GetOk("replication_acl"); ok && v.(string) != "" {
					request["ReplicationACL"] = v.(string)
				}
			}
		}

		if d.Get("engine").(string) == "MySQL" {
			if d.HasChange("ca_type") {
				if v, ok := d.GetOk("ca_type"); ok && v.(string) != "" {
					request["CAType"] = v.(string)
				}
			}
			if d.HasChange("server_cert") {
				if v, ok := d.GetOk("server_cert"); ok && v.(string) != "" {
					request["ServerCert"] = v.(string)
				}
			}
			if d.HasChange("server_key") {
				if v, ok := d.GetOk("server_key"); ok && v.(string) != "" {
					request["ServerKey"] = v.(string)
				}
			}
		}

		if engine := d.Get("engine").(string); engine == "MySQL" || engine == "PostgreSQL" || engine == "SQLServer" {
			if v, ok := d.GetOkExists("force_encryption"); ok {
				request["ForceEncryption"] = v.(int)
			}
		}
		if d.Get("engine").(string) == "SQLServer" {
			if d.HasChange("ssl_certificate") {
				if v, ok := d.GetOk("ssl_certificate"); ok && v.(string) != "" {
					request["Certificate"] = v.(string)
				}
			}
			if d.HasChange("ssl_password") {
				if v, ok := d.GetOk("ssl_password"); ok && v.(string) != "" {
					request["PassWord"] = v.(string)
				}
			}
		}

		request["ConnectionString"] = instance["ConnectionString"]
		if d.HasChange("ssl_connection_string") {
			if v, ok := d.GetOk("ssl_connection_string"); ok && v.(string) != "" {
				request["ConnectionString"] = v.(string)
			}
		}

		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		// wait instance status is running after modifying
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("pg_hba_conf") {
		err := rdsService.ModifyPgHbaConfig(d, "pg_hba_conf")
		if err != nil {
			return errs.WrapError(err)
		}
	}

	if d.IsNewResource() {
		if d.HasChange("db_instance_ip_arrays") {
			if err := modifyDBInstanceIpArrays(d, meta, ipArraysDeadline); err != nil {
				return errs.WrapError(err)
			}
		}
		d.Partial(false)
		return resourceAliCloudDBInstanceRead(d, meta)
	}

	if d.HasChange("instance_name") {
		action := "ModifyDBInstanceDescription"
		request := map[string]interface{}{
			"RegionId":              client.RegionId,
			"DBInstanceId":          d.Id(),
			"DBInstanceDescription": d.Get("instance_name"),
			"SourceIp":              client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 0, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	securityIpsConfiguredEmpty := legacySecurityIpsConfiguredEmpty(d.GetRawConfig())
	securityIpsChanged := d.HasChange("security_ips")
	if securityIpsConfiguredEmpty {
		securityIpsChanged = !legacySecurityIpsStateIsLocalhost(d)
	}
	if securityIpsChanged {
		ipList := convert.ExpandStringList(d.Get("security_ips").(*schema.Set).List())
		// On the first nonempty-to-empty transition the value is planned as
		// computed, so resource data still reports the previous addresses here.
		if securityIpsConfiguredEmpty {
			ipList = nil
		}

		ipstr := strings.Join(ipList[:], helper.CommaSeparated)
		// default disable connect from outside
		if ipstr == "" {
			ipstr = LOCAL_HOST_IP
		}
		action := "ModifySecurityIps"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"SecurityIps":  ipstr,
			"SourceIp":     client.SourceIp,
		}
		if v, ok := d.GetOk("db_instance_ip_array_name"); ok && v.(string) != "" {
			request["DBInstanceIPArrayName"] = v
		}
		if v, ok := d.GetOk("db_instance_ip_array_attribute"); ok && v.(string) != "" {
			request["DBInstanceIPArrayAttribute"] = v
		}
		if v, ok := d.GetOk("security_ip_type"); ok && v.(string) != "" {
			request["SecurityIPType"] = v
		}
		if v, ok := d.GetOk("whitelist_network_type"); ok && v.(string) != "" {
			request["WhitelistNetworkType"] = v
		}
		if v, ok := d.GetOk("modify_mode"); ok && v.(string) != "" {
			request["ModifyMode"] = v
		}
		if v, ok := d.GetOk("fresh_white_list_readins"); ok && v.(string) != "" {
			request["FreshWhiteListReadins"] = v
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if isRetryableModifySecurityIpsError(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 1*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		action := "ModifyResourceGroup"
		request := map[string]interface{}{
			"DBInstanceId":    d.Id(),
			"ResourceGroupId": d.Get("resource_group_id"),
			"ClientToken":     helper.BuildClientToken(action),
			"SourceIp":        client.SourceIp,
		}
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, true)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 0, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update := false
	action := "ModifyDBInstanceSpec"
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
		"PayType":      d.Get("instance_charge_type"),
		"SourceIp":     client.SourceIp,
	}
	if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
		request["EffectiveTime"] = v
	}
	if d.HasChange("instance_type") {
		update = true
	}
	if v, ok := d.GetOk("direction"); ok && v.(string) != "" {
		request["Direction"] = v
	}
	request["DBInstanceClass"] = d.Get("instance_type")

	if d.HasChange("instance_storage") {
		update = true
	}
	request["DBInstanceStorage"] = d.Get("instance_storage")

	if d.HasChange("bursting_enabled") {
		update = true
	}
	if v, ok := d.GetOkExists("bursting_enabled"); ok {
		request["BurstingEnabled"] = v
	}

	if d.HasChange("serverless_config") {
		update = true
		if v, ok := d.GetOk("serverless_config"); ok {
			v := v.([]interface{})[0].(map[string]interface{})
			if string(MySQL) == d.Get("engine").(string) || string(PostgreSQL) == d.Get("engine") {
				serverlessConfig, err := json.Marshal(struct {
					MaxCapacity float64 `json:"MaxCapacity"`
					MinCapacity float64 `json:"MinCapacity"`
					AutoPause   bool    `json:"AutoPause"`
					SwitchForce bool    `json:"SwitchForce"`
				}{
					v["max_capacity"].(float64),
					v["min_capacity"].(float64),
					v["auto_pause"].(bool),
					v["switch_force"].(bool),
				})
				if err != nil {
					return errs.WrapError(err)
				}
				request["ServerlessConfiguration"] = string(serverlessConfig)
				if category, ok := d.GetOk("category"); ok {
					request["Category"] = category
				}
				request["Direction"] = "Serverless"
			} else if string(SQLServer) == d.Get("engine") {
				serverlessConfig, err := json.Marshal(struct {
					MaxCapacity float64 `json:"MaxCapacity"`
					MinCapacity float64 `json:"MinCapacity"`
				}{
					v["max_capacity"].(float64),
					v["min_capacity"].(float64),
				})
				if err != nil {
					return errs.WrapError(err)
				}
				request["ServerlessConfiguration"] = string(serverlessConfig)
				if category, ok := d.GetOk("category"); ok {
					request["Category"] = category
				}
				request["Direction"] = "Serverless"
			}
		}
	}
	if d.HasChange("optimized_writes") && d.Get("engine").(string) == "MySQL" {
		update = true
		if optimizedWrites, ok := d.GetOk("optimized_writes"); ok && optimizedWrites.(string) != "" {
			request["OptimizedWrites"] = optimizedWrites.(string)
		}
	}

	if d.HasChange("db_instance_storage_type") {
		update = true
	}
	request["DBInstanceStorageType"] = d.Get("db_instance_storage_type")

	if d.HasChange("cold_data_enabled") {
		if v, ok := d.GetOkExists("cold_data_enabled"); ok {
			request["ColdDataEnabled"] = v
			update = true
		}
	}

	if update {
		// wait instance status is running before modifying
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		err := retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InvalidOrderTask.NotSupport"}) || helper.NeedRetry(err) {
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

		// wait instance status is running after modifying
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		if d.HasChange("optimized_writes") {
			expected := d.Get("optimized_writes").(string)
			stateConf := &retry.StateChangeConf{
				Pending: []string{},
				Target:  []string{expected},
				Refresh: func() (interface{}, string, error) {
					object, err := rdsService.DescribeDBInstance(d.Id())
					if err != nil {
						return nil, "", errs.WrapError(err)
					}
					actual := ""
					if v, ok := object["OptimizedWritesInfo"]; ok && v != nil {
						actual = ConvertMySQLInstanceOptimizedWritesResponse(fmt.Sprint(v))
					}
					return object, actual, nil
				},
				Timeout:    d.Timeout(schema.TimeoutUpdate),
				Delay:      5 * time.Second,
				MinTimeout: 3 * time.Second,
			}
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	vpcService := VpcService{client}
	netUpdate := false
	netAction := "SwitchDBInstanceVpc"
	netRequest := map[string]interface{}{
		"DBInstanceId": d.Id(),
		"RegionId":     client.RegionId,
		"SourceIp":     client.SourceIp,
	}
	if d.HasChanges("vswitch_id") {
		netUpdate = true
	}
	if d.HasChange("private_ip_address") {
		netUpdate = true
	}
	if netUpdate {
		v := d.Get("vswitch_id").(string)
		vsw, err := vpcService.DescribeVSwitch(v)
		if err != nil {
			return errs.WrapError(err)
		}
		netRequest["VPCId"] = vsw.VpcId
		netRequest["VSwitchId"] = v
		if v, ok := d.GetOk("private_ip_address"); ok && v.(string) != "" {
			netRequest["PrivateIpAddress"] = v
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", netAction, nil, netRequest, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), netAction, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(netAction, response, netRequest)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		// wait instance status is running after modifying
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	handleConfigChange := func(configName string, configValue interface{}) error {
		action := "ModifyDBInstanceConfig"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"ConfigName":   configName,
			"ConfigValue":  configValue,
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		return nil
	}
	if "PostgreSQL" == d.Get("engine").(string) {
		if d.HasChange("pg_bouncer_enabled") {
			if err := handleConfigChange("pgbouncer", d.Get("pg_bouncer_enabled")); err != nil {
				return err
			}
		}

		if d.HasChange("encryption_key") {
			if v, ok := d.GetOk("encryption_key"); ok {
				var configValue string
				if v.(string) == "disabled" {
					configValue = "disabled"
				} else {
					configValue = v.(string)
				}
				if err := handleConfigChange("encryptionKey", configValue); err != nil {
					return err
				}
			}
		}

	}

	if "SQLServer" == d.Get("engine").(string) {
		if d.HasChange("recovery_model") {
			if err := handleConfigChange("backup_recovery_model", d.Get("recovery_model")); err != nil {
				return err
			}
		}
	}

	if d.HasChange("time_zone") || d.HasChange("collation") {
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		action := "ModifyCollationTimeZone"
		request := map[string]interface{}{
			"DBInstanceId": d.Id(),
			"RegionId":     client.RegionId,
			"SourceIp":     client.SourceIp,
		}

		if v, ok := d.GetOk("time_zone"); ok && v.(string) != "" {
			request["Timezone"] = v
		}
		if v, ok := d.GetOk("collation"); ok && v.(string) != "" {
			request["Collation"] = v
		}

		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)

		stateConf = helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && (d.HasChange("target_minor_version") || d.HasChange("upgrade_db_instance_kernel_version")) {
		action := "UpgradeDBInstanceKernelVersion"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"SourceIp":     client.SourceIp,
		}
		if v, ok := d.GetOk("upgrade_time"); ok && v.(string) != "" {
			request["UpgradeTime"] = v
		}
		if v, ok := d.GetOk("switch_time"); ok && v.(string) != "" {
			request["SwitchTime"] = v
		}
		if v, ok := d.GetOk("target_minor_version"); ok && v.(string) != "" {
			request["TargetMinorVersion"] = v
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(action, response, request)
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		// wait instance status is running after modifying
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	// db_instance_ip_arrays is written last: the ownership precheck above already
	// ran before any other field was modified, and every other changed field of
	// this update has been applied by the time the groups are written. A failed
	// group write removes new groups and restores confirmed changes and deletions
	// of managed groups before returning the error. Although the planned set can
	// remain in failed state, the computed ownership map retains its prior value,
	// so the retry does not adopt orphans.
	if d.HasChange("db_instance_ip_arrays") {
		if err := modifyDBInstanceIpArrays(d, meta, ipArraysDeadline); err != nil {
			return errs.WrapError(err)
		}
	}

	d.Partial(false)
	return resourceAliCloudDBInstanceRead(d, meta)
}

// parseDBInstanceParamGroupId extracts the parameter group id from a
// DescribeParameters response. The "ParamGroupInfo" object (and its
// "ParamGroupId") is not always present - e.g. right after an instance is
// created, before its parameter group is populated - so both lookups are
// guarded to avoid a nil interface conversion panic in Read.
func parseDBInstanceParamGroupId(response map[string]interface{}) (string, bool) {
	dbParamGroupInfo, ok := response["ParamGroupInfo"].(map[string]interface{})
	if !ok {
		return "", false
	}
	paramGroupId, ok := dbParamGroupInfo["ParamGroupId"].(string)
	return paramGroupId, ok
}

func sqlCollectorRetentionValueValid(value int) bool {
	switch value {
	case 30, 180, 365, 1095, 1825:
		return true
	}
	return false
}

// ParseDBInstanceParamGroupId is the exported wrapper for the unexported
// parseDBInstanceParamGroupId helper, exposed for the external rds_test unit
// test (TestUnitParseDBInstanceParamGroupId). 1:1 delegation, no behavior change.
func ParseDBInstanceParamGroupId(response map[string]interface{}) (string, bool) {
	return parseDBInstanceParamGroupId(response)
}

func resourceAliCloudDBInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}

	instance, err := rdsService.DescribeDBInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	dbInstanceIpArrayName := DefaultDBInstanceIpArrayName
	if v, ok := d.GetOk("db_instance_ip_array_name"); ok {
		dbInstanceIpArrayName = v.(string)
	}

	managedIpArrays := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	apiIpArrays, err := readDBInstanceIpArraysForState(&rdsService, d.Id(), managedIpArrays, d.Timeout(schema.TimeoutRead))
	if err != nil {
		return errs.WrapError(err)
	}
	if err := validateManagedDBInstanceIpArrayAttributes(apiIpArrays, managedIpArrays); err != nil {
		return errs.WrapError(err)
	}

	tags, err := rdsService.describeTags(d)
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", rdsService.tagsToMap(tags))

	monitoringPeriod, err := rdsService.DescribeDbInstanceMonitor(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	sqlCollectorPolicy, err := rdsService.DescribeSQLCollectorPolicy(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	sqlCollectorRetention, err := rdsService.DescribeSQLCollectorRetention(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	netInfoResponse, err := rdsService.DescribeDBInstanceNetInfo(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if "PostgreSQL" == instance["Engine"] {
		DBInstanceEncryptionKey, err := rdsService.DescribeDBInstanceEncryptionKey(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		d.Set("encryption_key", "")
		if DBInstanceEncryptionKey["EncryptionKey"] != "" {
			d.Set("encryption_key", DBInstanceEncryptionKey["EncryptionKey"])
		}
	}

	describeDBInstanceHAConfigObject, err := rdsService.DescribeDBInstanceHAConfig(d.Id())
	hostInstanceInfos := describeDBInstanceHAConfigObject["HostInstanceInfos"].(map[string]interface{})["NodeInfo"].([]interface{})
	var nodeId string
	for _, val := range hostInstanceInfos {
		item := val.(map[string]interface{})
		nodeType := item["NodeType"].(string)
		if nodeType == "Master" {
			nodeId = item["NodeId"].(string)
			break // 停止遍历
		}
	}
	if err != nil {
		return errs.WrapError(err)
	}

	var privateIpAddress string

	for _, item := range netInfoResponse {
		ipType := item.(map[string]interface{})["IPType"]
		if ipType == "Private" {
			privateIpAddress = item.(map[string]interface{})["IPAddress"].(string)
			break
		}
	}
	d.Set("private_ip_address", privateIpAddress)
	d.Set("node_id", nodeId)
	d.Set("storage_auto_scale", d.Get("storage_auto_scale"))
	d.Set("storage_threshold", d.Get("storage_threshold"))
	d.Set("storage_upper_bound", d.Get("storage_upper_bound"))
	d.Set("force_restart", d.Get("force_restart"))

	d.Set("resource_group_id", instance["ResourceGroupId"])
	d.Set("monitoring_period", monitoringPeriod)

	d.Set("security_ips", FlattenSecurityIps(apiIpArrays, dbInstanceIpArrayName))
	// Only the groups recorded as managed by this resource are refreshed, so
	// groups created outside Terraform are neither adopted nor reported as
	// drift, and a planned set left in state by a failed apply is ignored.
	ipArrays := flattenDBInstanceIpArrays(apiIpArrays, dbInstanceIpArrayName)
	trackedIpArrays, record := filterDBInstanceIpArraysByManaged(ipArrays, managedIpArrays)
	d.Set("db_instance_ip_arrays", trackedIpArrays)
	if err := setDBInstanceIpArraysManaged(d, record); err != nil {
		return errs.WrapError(err)
	}
	d.Set("db_instance_ip_array_name", d.Get("db_instance_ip_array_name"))
	d.Set("db_instance_ip_array_attribute", d.Get("db_instance_ip_array_attribute"))
	d.Set("db_instance_type", instance["DBInstanceType"])
	d.Set("security_ip_type", d.Get("security_ip_type"))
	d.Set("whitelist_network_type", d.Get("whitelist_network_type"))
	d.Set("security_ip_mode", instance["SecurityIPMode"])
	d.Set("engine", instance["Engine"])
	d.Set("engine_version", instance["EngineVersion"])
	d.Set("instance_type", instance["DBInstanceClass"])
	d.Set("port", instance["Port"])
	d.Set("instance_storage", instance["DBInstanceStorage"])
	d.Set("db_instance_storage_type", instance["DBInstanceStorageType"])
	d.Set("zone_id", instance["ZoneId"])
	d.Set("status", instance["DBInstanceStatus"])
	d.Set("create_time", instance["CreationTime"])
	d.Set("bursting_enabled", instance["BurstingEnabled"])
	d.Set("pg_bouncer_enabled", instance["PGBouncerEnabled"])
	if v, ok := instance["OptimizedWritesInfo"]; ok && v != nil {
		value := ConvertMySQLInstanceOptimizedWritesResponse(fmt.Sprint(v))
		if value != "" {
			d.Set("optimized_writes", value)
		}
	}
	if val, exists := instance["ColdDataEnabled"]; exists && val != nil {
		d.Set("cold_data_enabled", val)
	}

	// MySQL Serverless instance query PayType return SERVERLESS, need to be consistent with the participant.
	payType := instance["PayType"]
	if instance["PayType"] == "SERVERLESS" {
		payType = "Serverless"
	}

	serverlessConfig := make([]map[string]interface{}, 0)
	slc := instance["ServerlessConfig"].(map[string]interface{})
	if payType == "Serverless" && (string(MySQL) == instance["Engine"] || string(PostgreSQL) == instance["Engine"]) {
		slcMaps := map[string]interface{}{
			"max_capacity": slc["ScaleMax"],
			"min_capacity": slc["ScaleMin"],
			"auto_pause":   slc["AutoPause"],
			"switch_force": slc["SwitchForce"],
		}
		serverlessConfig = append(serverlessConfig, slcMaps)
		d.Set("serverless_config", serverlessConfig)
	} else if payType == "Serverless" && string(SQLServer) == instance["Engine"] {
		slcMaps := map[string]interface{}{
			"max_capacity": slc["ScaleMax"],
			"min_capacity": slc["ScaleMin"],
		}
		serverlessConfig = append(serverlessConfig, slcMaps)
		d.Set("serverless_config", serverlessConfig)
	}
	d.Set("instance_charge_type", payType)
	d.Set("period", d.Get("period"))
	d.Set("vswitch_id", instance["VSwitchId"])
	// some instance class without connection string
	if instance["ConnectionString"] != nil {
		d.Set("connection_string", instance["ConnectionString"])
		d.Set("connection_string_prefix", strings.Split(fmt.Sprint(instance["ConnectionString"]), ".")[0])
		connection, err := rdsService.DescribeDBConnection(d.Id() + ":" + strings.Split(fmt.Sprint(instance["ConnectionString"]), ".")[0])
		if err != nil {
			return errs.WrapError(err)
		}
		if connection["BabelfishPort"] != nil {
			d.Set("babelfish_port", connection["BabelfishPort"])
		}
	}
	d.Set("instance_name", instance["DBInstanceDescription"])
	d.Set("maintain_time", instance["MaintainTime"])
	d.Set("auto_upgrade_minor_version", instance["AutoUpgradeMinorVersion"])
	d.Set("target_minor_version", instance["CurrentKernelVersion"])
	d.Set("deletion_protection", instance["DeletionProtection"])
	d.Set("vpc_id", instance["VpcId"])
	d.Set("category", instance["Category"])
	slaveZones := instance["SlaveZones"].(map[string]interface{})["SlaveZone"].([]interface{})
	if len(slaveZones) == 2 {
		d.Set("zone_id_slave_a", slaveZones[0].(map[string]interface{})["ZoneId"])
		d.Set("zone_id_slave_b", slaveZones[1].(map[string]interface{})["ZoneId"])
	} else if len(slaveZones) == 1 {
		d.Set("zone_id_slave_a", slaveZones[0].(map[string]interface{})["ZoneId"])
	}
	recoveryModel := instance["Extra"].(map[string]interface{})["RecoveryModel"]
	d.Set("recovery_model", recoveryModel)
	if sqlCollectorPolicy["SQLCollectorStatus"] == "Enable" {
		d.Set("sql_collector_status", "Enabled")
	} else {
		d.Set("sql_collector_status", sqlCollectorPolicy["SQLCollectorStatus"])
	}
	configValue, err := strconv.Atoi(sqlCollectorRetention["ConfigValue"].(string))
	if err != nil {
		return errs.WrapError(err)
	}
	if sqlCollectorRetentionValueValid(configValue) {
		d.Set("sql_collector_config_value", configValue)
	}

	if err = rdsService.RefreshParameters(d, "parameters"); err != nil {
		return errs.WrapError(err)
	}
	if instance["Engine"].(string) == string(PostgreSQL) && instance["DBInstanceStorageType"].(string) != "local_ssd" {
		if err = rdsService.RefreshPgHbaConf(d, "pg_hba_conf"); err != nil {
			return errs.WrapError(err)
		}
	}
	if err = rdsService.SetTimeZone(d); err != nil {
		return errs.WrapError(err)
	}
	if v, ok := instance["TimeZone"]; ok && v != nil && v != "" {
		d.Set("time_zone", v)
	}
	if v, ok := instance["Collation"]; ok && v != nil && v != "" {
		d.Set("collation", v)
	}
	if instance["PayType"] == string(Prepaid) {
		action := "DescribeInstanceAutoRenewalAttribute"
		request := map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"SourceIp":     client.SourceIp,
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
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
		items := response["Items"].(map[string]interface{})["Item"].([]interface{})
		if response != nil && len(items) > 0 {
			renew := items[0].(map[string]interface{})
			d.Set("auto_renew", renew["AutoRenew"] == "True")
			// Duration is meaningful only when auto-renewal is enabled. When a Prepaid
			// instance has auto-renewal disabled, DescribeInstanceAutoRenewalAttribute
			// returns Duration=0, which violates the schema ValidateFunc IntBetween(1, 12)
			// and breaks terraform refresh on exported state. Only persist a value the
			// schema itself would accept, so exported/not-applicable instances refresh cleanly.
			if renew["AutoRenew"] == "True" {
				if duration, ok := renew["Duration"]; ok && duration != nil {
					var period int
					switch v := duration.(type) {
					case json.Number:
						if i, err := v.Int64(); err == nil {
							period = int(i)
						}
					case float64:
						period = int(v)
					case int:
						period = v
					}
					if period >= 1 && period <= 12 {
						d.Set("auto_renew_period", period)
					}
				}
			}
		}
		//period, err := computePeriodByUnit(instance["CreationTime"], instance["ExpireTime"], d.Get("period").(int), "Month")
		//if err != nil {
		//	return WrapError(err)
		//}
		//d.Set("period", period)
	}

	groups, err := rdsService.DescribeSecurityGroupConfiguration(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("security_group_ids", groups)
	if len(groups) > 0 {
		d.Set("security_group_id", strings.Join(groups, helper.CommaSeparated))
	}

	sslAction, err := rdsService.DescribeDBInstanceSSL(d.Id())
	if err != nil && !errs.IsExpectedErrors(err, []string{"InvaildEngineInRegion.ValueNotSupported", "InstanceEngineType.NotSupport", "OperationDenied.DBInstanceType"}) {
		return errs.WrapError(err)
	}
	d.Set("ssl_status", sslAction["RequireUpdate"])
	d.Set("ssl_action", convertRdsInstanceSslActionResponse(sslAction["SSLEnabled"], d.Get("ssl_action")))
	d.Set("client_ca_enabled", d.Get("client_ca_enabled"))
	d.Set("client_crl_enabled", d.Get("client_crl_enabled"))
	d.Set("ca_type", sslAction["CAType"])
	d.Set("server_cert", sslAction["ServerCert"])
	d.Set("server_key", sslAction["ServerKey"])
	d.Set("client_ca_cert", sslAction["ClientCACert"])
	d.Set("client_cert_revocation_list", sslAction["ClientCertRevocationList"])
	d.Set("acl", sslAction["ACL"])
	d.Set("replication_acl", sslAction["ReplicationACL"])
	d.Set("ssl_connection_string", sslAction["ConnectionString"])
	if v, ok := sslAction["ForceEncryption"]; ok && v != nil {
		forceEncryptionEnabled, err := strconv.ParseBool(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		if forceEncryptionEnabled {
			d.Set("force_encryption", 1)
		} else {
			d.Set("force_encryption", 0)
		}
	}

	//When the instance schema is docker on ECS, TDE encryption is not supported, so the query is not executed.
	if kindCode, ok := instance["kindCode"]; ok && kindCode != "3" {
		tdeInfo, err := rdsService.DescribeRdsTDEInfo(d.Id())
		if err != nil && !errs.IsExpectedErrors(err, errs.DBInstanceTDEErrors) {
			return errs.WrapError(err)
		}
		d.Set("tde_status", tdeInfo["TDEStatus"])
		if databases, ok := tdeInfo["Databases"]; ok && databases != nil {
			if dbMap, ok := databases.(map[string]interface{}); ok {
				if dbList, ok := dbMap["Database"]; ok && dbList != nil {
					var enabledDbNames []string
					for _, db := range dbList.([]interface{}) {
						dbItem := db.(map[string]interface{})
						if dbItem["TDEStatus"] == "Enabled" {
							if dbName, ok := dbItem["DBName"].(string); ok && dbName != "" {
								enabledDbNames = append(enabledDbNames, dbName)
							}
						}
					}
					d.Set("tde_db_name", strings.Join(enabledDbNames, ","))
				}
			}
		}
	}
	res, err := rdsService.DescribeHASwitchConfig(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("ha_config", res["HAConfig"])
	d.Set("manual_ha_time", res["ManualHATime"])

	res, err = rdsService.DescribeHADiagnoseConfig(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tcp_connection_type", res["TcpConnectionType"])

	response, err := rdsService.DescribeParameters(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if paramGroupId, ok := parseDBInstanceParamGroupId(response); ok {
		d.Set("db_param_group_id", paramGroupId)
	}

	WhitelistTemplate, err := rdsService.DescribeInstanceLinkedWhitelistTemplate(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	if templateIds, ok := WhitelistTemplate["TemplateIds"].([]int); ok {
		d.Set("template_id_list", templateIds)
	}

	if templates, ok := WhitelistTemplate["Templates"].([]interface{}); ok {
		var terraformTemplates []interface{}
		for _, item := range templates {
			if templateMap, ok := item.(map[string]interface{}); ok {
				terraformTemplates = append(terraformTemplates, templateMap)
			}
		}
		d.Set("templates", terraformTemplates)
	} else {
		d.Set("templates", []interface{}{})
	}
	return nil
}

// transformDBInstancePayTypeForDelete converts a Prepaid RDS instance to Postpaid before force deletion.
// It mirrors the TransformDBInstancePayType orchestration used by Update, but forces PayType to Postpaid
// so the subsequent DeleteDBInstance can proceed. The remaining subscription period is settled by the cloud.
func transformDBInstancePayTypeForDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}
	action := "TransformDBInstancePayType"
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
		"PayType":      Postpaid,
		"SourceIp":     client.SourceIp,
	}
	response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	// Wait for instance status to recover to Running after the transform.
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsService.RdsDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	// Verify PayType has converged to Postpaid before deletion.
	if err := retry.Retry(5*time.Minute, func() *retry.RetryError {
		instance, err := rdsService.DescribeDBInstance(d.Id())
		if err != nil {
			return retry.NonRetryableError(err)
		}
		if PayType(instance["PayType"].(string)) == Postpaid {
			return nil
		}
		return retry.RetryableError(errs.Error("Waiting for RDS instance %s PayType to become Postpaid.", d.Id()))
	}); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

func resourceAliCloudDBInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}

	instance, err := rdsService.DescribeDBInstance(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}
	if PayType(instance["PayType"].(string)) == Prepaid {
		force := d.Get("force_delete").(bool)
		if !force {
			return errs.WrapError(errs.Error("'PrePaid' instance cannot be destroyed: please convert it to 'PostPaid' (set instance_charge_type = \"PostPaid\" and re-apply), or set 'force_delete' to true to convert it to 'PostPaid' before deletion. To remove it from the state only, run 'terraform state rm'."))
		}
		if err := transformDBInstancePayTypeForDelete(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}
	action := "DeleteDBInstance"
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
		"SourceIp":     client.SourceIp,
	}
	if v, ok := d.GetOk("released_keep_policy"); ok && v.(string) != "" {
		request["ReleasedKeepPolicy"] = v
	}
	err = retry.Retry(10*time.Minute, func() *retry.RetryError {
		response, err := client.RpcPost("Rds", "2014-08-15", action, nil, request, false)
		if err != nil && !errs.NotFoundError(err) {
			if errs.IsExpectedErrors(err, []string{"OperationDenied.DBInstanceStatus", "OperationDenied.ReadDBInstanceStatus", "IncorrectDBInstanceState", "EngineMigration.ActionDisabled", "InvalideStatus.Format"}) || helper.NeedRetry(err) {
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

	if err := waitForDBInstanceDeleted(&rdsService, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func buildDBCreateRequest(d *schema.ResourceData, meta interface{}) (map[string]interface{}, error) {
	client := meta.(*connectivity.AliyunClient)
	vpcService := VpcService{client}
	request := map[string]interface{}{
		"RegionId":              client.RegionId,
		"EngineVersion":         helper.Trim(d.Get("engine_version").(string)),
		"Engine":                helper.Trim(d.Get("engine").(string)),
		"DBInstanceStorage":     d.Get("instance_storage"),
		"DBInstanceClass":       helper.Trim(d.Get("instance_type").(string)),
		"DBInstanceNetType":     Intranet,
		"DBInstanceDescription": d.Get("instance_name"),
		"SourceIp":              client.SourceIp,
	}
	if v, ok := d.GetOk("db_instance_storage_type"); ok && v.(string) != "" {
		request["DBInstanceStorageType"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok && v.(string) != "" {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("db_param_group_id"); ok && v.(string) != "" {
		request["DBParamGroupId"] = v
	}
	if v, ok := d.GetOk("target_minor_version"); ok && v.(string) != "" {
		request["TargetMinorVersion"] = v
	}
	if v, ok := d.GetOk("port"); ok && v.(string) != "" {
		request["Port"] = v
	}
	if v, ok := d.GetOkExists("bursting_enabled"); ok {
		request["BurstingEnabled"] = v
	}
	if v, ok := d.GetOk("optimized_writes"); ok && v.(string) != "" {
		request["OptimizedWrites"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		count := 1
		for key, value := range v.(map[string]interface{}) {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
	}

	if request["Engine"] == "MySQL" || request["Engine"] == "PostgreSQL" || request["Engine"] == "SQLServer" {
		if v, ok := d.GetOk("role_arn"); ok && v.(string) != "" {
			request["RoleARN"] = v.(string)
		}
		if v, ok := d.GetOk("encryption_key"); ok && v.(string) != "" {
			request["EncryptionKey"] = v.(string)
		}
	}

	if request["Engine"] == "MySQL" {
		if v, ok := d.GetOkExists("cold_data_enabled"); ok {
			request["ColdDataEnabled"] = v
		}
	}

	if zone, ok := d.GetOk("zone_id"); ok && helper.Trim(zone.(string)) != "" {
		request["ZoneId"] = helper.Trim(zone.(string))
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		request["VPCId"] = v
	}

	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v
	}

	request["InstanceNetworkType"] = Classic
	if request["VSwitchId"] != nil {
		request["InstanceNetworkType"] = strings.ToUpper(string(Vpc))
		// check vswitchId in zone
		v := strings.Split(request["VSwitchId"].(string), helper.CommaSeparated)[0]
		if request["ZoneId"] == nil || request["VPCId"] == nil {

			vsw, err := vpcService.DescribeVSwitch(v)
			if err != nil {
				return nil, errs.WrapError(err)
			}

			if v, ok := request["VPCId"].(string); !ok || v == "" {
				request["VPCId"] = vsw.VpcId
			}
			if v, ok := request["ZoneId"].(string); !ok || v == "" {
				request["ZoneId"] = vsw.ZoneId
			}
			//else if strings.Contains(request.ZoneId, MULTI_IZ_SYMBOL) {
			//	zonestr := strings.Split(strings.SplitAfter(request.ZoneId, "(")[1], ")")[0]
			//	if !strings.Contains(zonestr, string([]byte(vsw.ZoneId)[len(vsw.ZoneId)-1])) {
			//		return nil, WrapError(Error("The specified vswitch %s isn't in the multi zone %s.", vsw.VSwitchId, request.ZoneId))
			//	}
			//} else if request.ZoneId != vsw.ZoneId {
			//	return nil, WrapError(Error("The specified vswitch %s isn't in the zone %s.", vsw.VSwitchId, request.ZoneId))
			//}
		}
	}

	request["PayType"] = helper.Trim(d.Get("instance_charge_type").(string))

	// if charge type is postpaid, the commodity code must set to bards
	//args.CommodityCode = rds.Bards
	// At present, API supports two charge options about 'Prepaid'.
	// 'Month': valid period ranges [1-9]; 'Year': valid period range [1-3]
	// This resource only supports to input Month period [1-9, 12, 24, 36] and the values need to be converted before using them.
	if PayType(request["PayType"].(string)) == Prepaid {

		period := d.Get("period").(int)
		request["UsedTime"] = strconv.Itoa(period)
		request["Period"] = Month
		if period > 9 {
			request["UsedTime"] = strconv.Itoa(period / 12)
			request["Period"] = Year
		}
	}

	request["SecurityIPList"] = LOCAL_HOST_IP
	if len(d.Get("security_ips").(*schema.Set).List()) > 0 {
		request["SecurityIPList"] = strings.Join(convert.ExpandStringList(d.Get("security_ips").(*schema.Set).List())[:], helper.CommaSeparated)
	}

	if v, ok := d.GetOk("zone_id_slave_a"); ok {
		request["ZoneIdSlave1"] = v
	}

	if v, ok := d.GetOk("zone_id_slave_b"); ok {
		request["ZoneIdSlave2"] = v
	}

	if v, ok := d.GetOk("db_time_zone"); ok {
		request["DBTimeZone"] = v
	}
	if v, ok := d.GetOkExists("db_is_ignore_case"); ok {
		request["DBIsIgnoreCase"] = v
	}

	if request["Engine"] == string(PostgreSQL) {
		if v, ok := d.GetOk("babelfish_config"); ok {
			v := v.(*schema.Set).List()[0].(map[string]interface{})
			babelfishConfig, err := json.Marshal(struct {
				BabelfishEnabled   string `json:"babelfishEnabled"`
				MigrationMode      string `json:"migrationMode"`
				MasterUsername     string `json:"masterUsername"`
				MasterUserPassword string `json:"masterUserPassword"`
			}{v["babelfish_enabled"].(string),
				v["migration_mode"].(string),
				v["master_username"].(string),
				v["master_user_password"].(string),
			})
			if err != nil {
				return nil, err
			}
			request["BabelfishConfig"] = string(babelfishConfig)
		}
	}

	if v, ok := d.GetOk("category"); ok {
		request["Category"] = v
	}

	if v, ok := d.GetOk("private_ip_address"); ok && v.(string) != "" {
		request["PrivateIpAddress"] = v
	}

	if request["PayType"] == string(Serverless) {
		if v, ok := d.GetOk("serverless_config"); ok {
			v := v.([]interface{})[0].(map[string]interface{})
			if string(MySQL) == request["Engine"] || string(PostgreSQL) == request["Engine"] {
				serverlessConfig, err := json.Marshal(struct {
					MaxCapacity float64 `json:"MaxCapacity"`
					MinCapacity float64 `json:"MinCapacity"`
					AutoPause   bool    `json:"AutoPause"`
					SwitchForce bool    `json:"SwitchForce"`
				}{
					v["max_capacity"].(float64),
					v["min_capacity"].(float64),
					v["auto_pause"].(bool),
					v["switch_force"].(bool),
				})
				if err != nil {
					return nil, errs.WrapError(err)
				}
				request["ServerlessConfig"] = string(serverlessConfig)
			} else if string(SQLServer) == request["Engine"] {
				serverlessConfig, err := json.Marshal(struct {
					MaxCapacity float64 `json:"MaxCapacity"`
					MinCapacity float64 `json:"MinCapacity"`
				}{
					v["max_capacity"].(float64),
					v["min_capacity"].(float64),
				})
				if err != nil {
					return nil, errs.WrapError(err)
				}
				request["ServerlessConfig"] = string(serverlessConfig)
			}
		}
	}

	uuid, err := uuid.GenerateUUID()
	if err != nil {
		uuid = id.UniqueId()
	}
	request["ClientToken"] = fmt.Sprintf("Terraform-Alicloud-%d-%s", time.Now().Unix(), uuid)

	return request, nil
}

func findKmsRoleArn(client *connectivity.AliyunClient, k string) (string, error) {
	action := "DescribeKey"
	var response map[string]interface{}
	var err error
	request := make(map[string]interface{})
	request["KeyId"] = k
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		response, err = client.RpcPost("Kms", "2016-01-20", action, nil, request, true)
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
		return "", errs.WrapErrorf(err, errs.DataDefaultErrorMsg, k, action, errs.AlibabaCloudSdkGoERROR)
	}
	resp, err := jsonpath.Get("$.KeyMetadata.Creator", response)
	if err != nil {
		return "", errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.VersionIds.VersionId", response)
	}
	return strings.Join([]string{"acs:ram::", fmt.Sprint(resp), ":role/aliyunrdsinstanceencryptiondefaultrole"}, ""), nil
}

func convertRdsInstanceSslActionResponse(sslEnable, sslActionRead interface{}) string {
	if fmt.Sprint(sslActionRead) == "Update" {
		return "Update"
	}
	switch fmt.Sprint(sslEnable) {
	case "Yes", "on":
		return "Open"
	case "No", "off":
		return "Close"
	}
	return fmt.Sprint(sslActionRead)
}
func convertInterfaceListToSet(list []interface{}) map[int]struct{} {
	set := make(map[int]struct{})
	for _, v := range list {
		if val, ok := v.(int); ok {
			set[val] = struct{}{}
		}
	}
	return set
}
func getDifference(a, b map[int]struct{}) []int {
	var result []int
	for key := range a {
		if _, exists := b[key]; !exists {
			result = append(result, key)
		}
	}
	return result
}

func ConvertMySQLInstanceOptimizedWritesResponse(source string) string {
	// Non-MySQL or not-applicable instances may return the OptimizedWritesInfo
	// key with a nil value, which fmt.Sprint renders as "<nil>". The schema
	// ValidateFunc StringInSlice([optimized none]) rejects anything else, so any
	// value that is not a recognized API payload must map to "" and be skipped by
	// the caller; persisting it would break terraform refresh on exported state.
	if source == "" || source == "nil" || source == "<nil>" {
		return ""
	}

	switch source {
	case "{\"optimized_writes\":true,\"init_optimized_writes\":true}":
		return "optimized"
	case "{\"optimized_writes\":false,\"init_optimized_writes\":true}":
		return "none"
	case "{\"optimized_writes\":false,\"init_optimized_writes\":false}":
		return ""
	default:
		// Unrecognized payloads must not be persisted to state; returning "" lets
		// the caller skip writing and avoids schema validation failures on refresh.
		return ""
	}
}

func modifyDBInstanceIpArrays(d *schema.ResourceData, meta interface{}, updateDeadline time.Time) error {
	client := meta.(*connectivity.AliyunClient)
	rdsService := RdsService{client}
	return modifyDBInstanceIpArraysWithService(d, &rdsService, updateDeadline)
}

func modifyDBInstanceIpArraysWithService(d *schema.ResourceData, rdsService ipArrayWriteService, updateDeadline time.Time) error {
	remainingUpdateTime := func() (time.Duration, error) {
		remaining := time.Until(updateDeadline)
		if remaining <= 0 {
			return 0, fmt.Errorf("update timeout budget is exhausted while modifying db_instance_ip_arrays")
		}
		return remaining, nil
	}

	legacyGroupName, _ := d.Get("db_instance_ip_array_name").(string)
	if legacyGroupName == "" {
		legacyGroupName = DefaultDBInstanceIpArrayName
	}

	newSet := d.Get("db_instance_ip_arrays").(*schema.Set)
	newGroups := make(map[string]map[string]interface{}, newSet.Len())
	for _, item := range newSet.List() {
		group := item.(map[string]interface{})
		newGroups[group["name"].(string)] = group
	}
	// managedBefore is the only trustworthy ownership record. The block set in
	// failed state can contain planned groups that were never confirmed.
	managedBefore := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))

	timeout, err := remainingUpdateTime()
	if err != nil {
		return errs.WrapError(err)
	}
	apiIpArrays, err := readDBInstanceIpArraysConsistently(func(timeout time.Duration) ([]interface{}, error) {
		return loadDBInstanceIpArraysWithinBudget(rdsService, d.Id(), timeout)
	}, expectedDBInstanceIpArrays(newSet, managedBefore), timeout)
	if err != nil {
		return errs.WrapError(err)
	}
	if dbInstanceIpArraysResponseIncomplete(apiIpArrays, managedBefore) {
		return errs.WrapErrorf(fmt.Errorf("describe did not return every previously managed group in a nonempty response; the response is incomplete and no group is claimed, deleted or written"), errs.DefaultErrorMsg, d.Id(), "DescribeDBInstanceIPArrayList", errs.AlibabaCloudSdkGoERROR)
	}

	// Re-check ownership before the first write. The plan may not have known the
	// instance id, the legacy group name or the group names, and the cloud may
	// have changed since then.
	if err := checkDBInstanceIpArraysOwnership(newSet, managedBefore, apiIpArrays, legacyGroupName); err != nil {
		return errs.WrapError(err)
	}

	names := sortedDBInstanceIpArrayNames(newGroups)
	deleted := make(map[string]string)

	// beforeIps is the pre-apply cloud snapshot, not the potentially stale
	// ownership value. It covers configured groups and groups removed in this
	// apply so every restoration uses the content observed before the first write.
	beforeIps := make(map[string]string, len(managedBefore)+len(names))
	for name := range managedBefore {
		if existing, ok := findDBInstanceIpArray(apiIpArrays, name); ok {
			beforeIps[name], _ = existing["SecurityIPList"].(string)
		}
	}
	for _, name := range names {
		if _, ok := beforeIps[name]; ok {
			continue
		}
		if existing, ok := findDBInstanceIpArray(apiIpArrays, name); ok {
			beforeIps[name], _ = existing["SecurityIPList"].(string)
		}
	}
	confirmed := make(map[string]string, len(managedBefore)+len(names))
	for name, ips := range managedBefore {
		confirmed[name] = ips
		if before, observed := beforeIps[name]; observed {
			confirmed[name] = before
		}
	}

	// Delete only the groups recorded as managed before this update. Groups
	// created outside Terraform are never considered, even when a failed apply
	// left them in the planned set that the SDK copied into state.
	removed := removedDBInstanceIpArrayNames(managedBefore, newGroups)
	for _, name := range removed {
		if isProtectedDBInstanceIpArrayName(name, legacyGroupName) {
			delete(confirmed, name)
			continue
		}
		existing, ok := findDBInstanceIpArray(apiIpArrays, name)
		if !ok {
			delete(confirmed, name)
			continue
		}
		if attribute, _ := existing["DBInstanceIPArrayAttribute"].(string); attribute != "" {
			return errs.WrapError(fmt.Errorf("managed whitelist group %q now has nonempty attribute %q; refusing to modify or delete a protected group", name, attribute))
		}
		currentIps, _ := existing["SecurityIPList"].(string)
		timeout, err := remainingUpdateTime()
		if err != nil {
			return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, errs.WrapError(err))
		}
		confirmedAbsent, deleteErr := rdsService.DeleteDBSecurityIpsGroup(d.Id(), name, currentIps, timeout)
		if confirmedAbsent {
			deleted[name] = currentIps
			delete(confirmed, name)
		}
		if deleteErr != nil {
			cause := errs.WrapErrorf(deleteErr, errs.DefaultErrorMsg, d.Id(), "ModifySecurityIps", errs.AlibabaCloudSdkGoERROR)
			if !confirmedAbsent {
				left, budgetErr := remainingUpdateTime()
				if budgetErr != nil {
					return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, errs.WrapError(fmt.Errorf("%v; the removal outcome for group %q is unknown and must be checked outside Terraform: %v", cause, name, budgetErr)))
				}
				currentArrays, readErr := rdsService.DescribeDBSecurityIpsWithTimeout(d.Id(), left)
				if readErr != nil {
					return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, errs.WrapError(fmt.Errorf("%v; reading group %q after the removal error also failed: %v; check the group outside Terraform", cause, name, readErr)))
				}
				existing, found := findDBInstanceIpArray(currentArrays, name)
				if !found {
					return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, errs.WrapError(fmt.Errorf("%v; the group list response after the removal error does not contain previously managed group %q, so the removal outcome is unknown; check the group outside Terraform", cause, name)))
				}
				if attribute, _ := existing["DBInstanceIPArrayAttribute"].(string); attribute != "" {
					delete(confirmed, name)
					return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, errs.WrapError(fmt.Errorf("%v; group %q acquired nonempty attribute %q during removal; refusing to restore or delete a protected group", cause, name, attribute)))
				}
				observedIps, _ := existing["SecurityIPList"].(string)
				confirmed[name] = observedIps
			}
			return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, cause)
		}
	}

	// Create or overwrite the configured groups. Ownership advances only after
	// the write and a read-back confirm the group. A write error never proves
	// that the cloud was left unchanged: ModifySecurityIps can be accepted and
	// then fail in the Running wait, or its transport outcome can be unknown.
	// Every such error is reconciled against a real read-back, and the record
	// advances only for groups whose desired content is observed.
	for _, name := range names {
		ips := strings.Join(convert.ExpandStringList(newGroups[name]["security_ips"].(*schema.Set).List()), helper.CommaSeparated)
		before, existedBefore := beforeIps[name]
		timeout, err := remainingUpdateTime()
		if err != nil {
			return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, errs.WrapError(err))
		}
		if err := rdsService.ModifyDBSecurityIpsGroup(d.Id(), name, ips, timeout); err != nil {
			cause := errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "ModifySecurityIps", errs.AlibabaCloudSdkGoERROR)
			confirmedIps, written, resolveErr := resolveDBInstanceIpArrayWrite(rdsService, d.Id(), name, ips, before, existedBefore, updateDeadline, cause)
			if written {
				confirmed[name] = confirmedIps
			}
			return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, resolveErr)
		}
		confirmedIps, err := confirmDBInstanceIpArrayWritten(rdsService, d.Id(), name, ips, updateDeadline)
		if err != nil {
			// A failed read-back is an unknown outcome, not proof of a failed
			// write, so resolve it the same way as a write error instead of
			// acting on the planned value.
			writtenIps, written, resolveErr := resolveDBInstanceIpArrayWrite(rdsService, d.Id(), name, ips, before, existedBefore, updateDeadline, err)
			if written {
				confirmed[name] = writtenIps
			}
			return rollbackNewDBInstanceIpArrays(d, rdsService, managedBefore, beforeIps, confirmed, deleted, updateDeadline, resolveErr)
		}
		confirmed[name] = confirmedIps
	}

	if err := setDBInstanceIpArraysManaged(d, confirmed); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

// rollbackNewDBInstanceIpArrays restores the pre-apply cloud snapshot and then
// keeps the real error. It removes groups created by this apply, recreates
// groups deleted earlier in the apply, and restores confirmed changes to
// previously managed groups. The planned set can remain in failed state while
// the computed ownership map keeps its prior value, so confirmed mutations are
// undone without treating a stale ownership address as the cloud's prior value.
func rollbackNewDBInstanceIpArrays(d *schema.ResourceData, rdsService ipArrayWriteService, managedBefore, beforeIps, confirmed, deleted map[string]string, deadline time.Time, cause error) error {
	created := make([]string, 0, len(confirmed))
	for name := range confirmed {
		if _, managed := managedBefore[name]; !managed {
			created = append(created, name)
		}
	}
	sort.Strings(created)

	residual := make([]string, 0, len(created))
	for _, name := range created {
		current, checkErr := readUnprotectedDBInstanceIpArrayForCompensation(rdsService, d.Id(), name, deadline, false)
		if checkErr != nil {
			residual = append(residual, fmt.Sprintf("%s (pre-removal check: %v)", name, checkErr))
			continue
		}
		left := time.Until(deadline)
		if left <= 0 {
			residual = append(residual, name)
			continue
		}
		currentIps, _ := current["SecurityIPList"].(string)
		confirmedAbsent, deleteErr := rdsService.DeleteDBSecurityIpsGroup(d.Id(), name, currentIps, left)
		if !confirmedAbsent {
			residual = append(residual, fmt.Sprintf("%s (removal: %v)", name, deleteErr))
		}
	}

	restore := make(map[string]bool)
	for name := range managedBefore {
		before, observed := beforeIps[name]
		if !observed {
			before = managedBefore[name]
		}
		if after, ok := confirmed[name]; ok && !dbInstanceIpArrayIPSetsEqual(dbInstanceIpArrayIPSet(after), dbInstanceIpArrayIPSet(before)) {
			restore[name] = true
		}
	}
	for name := range deleted {
		restore[name] = true
	}
	names := make([]string, 0, len(restore))
	for name := range restore {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		before, observed := beforeIps[name]
		if !observed {
			before = managedBefore[name]
		}
		if before == "" {
			residual = append(residual, name)
			continue
		}
		_, confirmedDeleted := deleted[name]
		if _, checkErr := readUnprotectedDBInstanceIpArrayForCompensation(rdsService, d.Id(), name, deadline, confirmedDeleted); checkErr != nil {
			residual = append(residual, fmt.Sprintf("%s (pre-restoration check: %v)", name, checkErr))
			continue
		}
		left := time.Until(deadline)
		if left <= 0 {
			residual = append(residual, name)
			continue
		}
		modifyErr := rdsService.ModifyDBSecurityIpsGroup(d.Id(), name, before, left)
		if _, confirmErr := confirmDBInstanceIpArrayWritten(rdsService, d.Id(), name, before, deadline); confirmErr != nil {
			residual = append(residual, fmt.Sprintf("%s (write: %v; read-back: %v)", name, modifyErr, confirmErr))
		}
	}
	if len(residual) > 0 {
		return errs.WrapError(fmt.Errorf("%v; the previous whitelist state could not be restored for groups %s; check them outside Terraform", cause, strings.Join(residual, ", ")))
	}
	return cause
}

// ipArrayWriteService is the cloud surface the whitelist update needs: read the
// groups, write one group and remove one group. It is an interface so the
// write, wait-failure and reconciliation flow can be tested without cloud
// access.
type ipArrayWriteService interface {
	securityIpsGroupReader
	ModifyDBSecurityIpsGroup(instanceId, groupName, ips string, timeout time.Duration) error
	DeleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration) (bool, error)
}

// resolveDBInstanceIpArrayWrite determines what a group write actually left in
// the cloud. ModifySecurityIps can be accepted and then fail in the Running
// wait, and a transport error can hide an accepted request, so the error alone
// never proves that nothing changed. The read-back decides:
//   - desired content observed: the write is confirmed and ownership may
//     advance, while the original error is still returned;
//   - content unchanged or the group absent: nothing is claimed;
//   - anything else: the pre-write content is restored, or a group this write
//     created is removed, so no unowned orphan is left behind;
//   - read-back unavailable: nothing is claimed or deleted and the error says
//     the group must be checked outside Terraform.
func resolveDBInstanceIpArrayWrite(rdsService ipArrayWriteService, instanceId, name, wantIps, beforeIps string, existedBefore bool, deadline time.Time, cause error) (string, bool, error) {
	left := time.Until(deadline)
	if left <= 0 {
		return "", false, errs.WrapError(fmt.Errorf("%v; the update budget is exhausted, so the result of writing group %q is unknown and the group must be checked outside Terraform", cause, name))
	}
	ipArrays, err := readDBInstanceIpArraysConsistently(func(timeout time.Duration) ([]interface{}, error) {
		return rdsService.DescribeDBSecurityIpsWithTimeout(instanceId, timeout)
	}, map[string]string{name: ""}, left)
	if err != nil {
		return "", false, errs.WrapError(fmt.Errorf("%v; reading group %q back to decide whether the write was applied also failed: %v; must be checked outside Terraform before the next apply", cause, name, err))
	}
	existing, found := findDBInstanceIpArray(ipArrays, name)
	if !found && existedBefore {
		return "", false, errs.WrapError(fmt.Errorf("%v; the nonempty group list response does not contain previously managed group %q, so the write result is unknown and the group must be checked outside Terraform", cause, name))
	}
	currentIps := ""
	if found {
		currentIps, _ = existing["SecurityIPList"].(string)
		if dbInstanceIpArrayIPSetsEqual(dbInstanceIpArrayIPSet(currentIps), dbInstanceIpArrayIPSet(wantIps)) {
			return strings.Join(sortedDBInstanceIpArrayIPList(dbInstanceIpArrayIPSet(wantIps)), helper.CommaSeparated), true, cause
		}
		if existedBefore && dbInstanceIpArrayIPSetsEqual(dbInstanceIpArrayIPSet(currentIps), dbInstanceIpArrayIPSet(beforeIps)) {
			return "", false, cause
		}
	}
	if !found && !existedBefore {
		// The rejected write left nothing behind; there is nothing to undo.
		return "", false, cause
	}
	// The write did not take effect or left unexpected content. Restore the
	// pre-write state instead of claiming or keeping an unowned group.
	return "", false, compensateDBInstanceIpArrayWrite(instanceId, rdsService, name, beforeIps, existedBefore, currentIps, deadline, cause)
}

// ipArrayWriteCompensator is the write surface needed to roll back a group
// whose write could not be read back.
type ipArrayWriteCompensator interface {
	securityIpsGroupReader
	ModifyDBSecurityIpsGroup(instanceId, groupName, ips string, timeout time.Duration) error
	DeleteDBSecurityIpsGroup(instanceId, groupName, currentIps string, timeout time.Duration) (bool, error)
}

func readUnprotectedDBInstanceIpArrayForCompensation(reader securityIpsGroupReader, instanceId, name string, deadline time.Time, allowConfirmedAbsence bool) (map[string]interface{}, error) {
	left := time.Until(deadline)
	if left <= 0 {
		return nil, fmt.Errorf("the update budget is exhausted before checking group %q", name)
	}
	ipArrays, err := reader.DescribeDBSecurityIpsWithTimeout(instanceId, left)
	if err != nil {
		return nil, fmt.Errorf("reading group %q before compensation failed: %v", name, err)
	}
	if dbInstanceIpArraysResponseIncomplete(ipArrays, nil) {
		return nil, fmt.Errorf("the group list response is empty, so the protection state of group %q is unknown", name)
	}
	existing, found := findDBInstanceIpArray(ipArrays, name)
	if !found {
		if allowConfirmedAbsence {
			return nil, nil
		}
		return nil, fmt.Errorf("the nonempty group list response does not contain group %q, so its protection state is unknown; refusing to modify or delete it", name)
	}
	if attribute, _ := existing["DBInstanceIPArrayAttribute"].(string); attribute != "" {
		return nil, fmt.Errorf("group %q now has nonempty attribute %q; refusing to modify or delete a protected group", name, attribute)
	}
	return existing, nil
}

// compensateDBInstanceIpArrayWrite rolls back a write that the API accepted but
// that could not be read back, so the group does not become an orphan that is
// neither owned nor deletable. A previously managed group is restored to its
// previous content; a new group is removed. The original error is always kept.
func compensateDBInstanceIpArrayWrite(instanceId string, rdsService ipArrayWriteCompensator, name, beforeIps string, existedBefore bool, writtenIps string, deadline time.Time, cause error) error {
	left := time.Until(deadline)
	if left <= 0 {
		return errs.WrapError(fmt.Errorf("%v; the update budget is exhausted, so group %q may remain and must be checked outside Terraform", cause, name))
	}
	if existedBefore && beforeIps == "" {
		return cause
	}
	current, checkErr := readUnprotectedDBInstanceIpArrayForCompensation(rdsService, instanceId, name, deadline, false)
	if checkErr != nil {
		return errs.WrapError(fmt.Errorf("%v; %v; check the group outside Terraform", cause, checkErr))
	}
	if existedBefore {
		left = time.Until(deadline)
		if left <= 0 {
			return errs.WrapError(fmt.Errorf("%v; the update budget is exhausted, so group %q may remain and must be checked outside Terraform", cause, name))
		}
		modifyErr := rdsService.ModifyDBSecurityIpsGroup(instanceId, name, beforeIps, left)
		_, confirmErr := confirmDBInstanceIpArrayWritten(rdsService, instanceId, name, beforeIps, deadline)
		if confirmErr != nil {
			return errs.WrapError(fmt.Errorf("%v; restoring the previous content of group %q returned write error %v and read-back error %v; check the group outside Terraform", cause, name, modifyErr, confirmErr))
		}
		return cause
	}
	left = time.Until(deadline)
	if left <= 0 {
		return errs.WrapError(fmt.Errorf("%v; the update budget is exhausted, so group %q may remain and must be checked outside Terraform", cause, name))
	}
	currentIps, _ := current["SecurityIPList"].(string)
	confirmedAbsent, deleteErr := rdsService.DeleteDBSecurityIpsGroup(instanceId, name, currentIps, left)
	if confirmedAbsent {
		return cause
	}
	return errs.WrapError(fmt.Errorf("%v; removing group %q whose write could not be read back did not confirm absence (write/read-back error: %v); check the group outside Terraform", cause, name, deleteErr))
}

const dbInstanceIpArraysManagedKeyPrefix = "v1:"

func dbInstanceIpArraysManagedStateKey(name string) string {
	return dbInstanceIpArraysManagedKeyPrefix + base64.RawURLEncoding.EncodeToString([]byte(name))
}

func dbInstanceIpArraysManagedName(key string) (string, bool) {
	if !strings.HasPrefix(key, dbInstanceIpArraysManagedKeyPrefix) {
		return "", false
	}
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(key, dbInstanceIpArraysManagedKeyPrefix))
	if err != nil || len(decoded) == 0 {
		return "", false
	}
	return string(decoded), true
}

func encodeDBInstanceIpArraysManaged(managed map[string]string) map[string]string {
	encoded := make(map[string]string, len(managed))
	for name, ips := range managed {
		if name != "" {
			encoded[dbInstanceIpArraysManagedStateKey(name)] = ips
		}
	}
	return encoded
}

func setDBInstanceIpArraysManaged(d *schema.ResourceData, managed map[string]string) error {
	return d.Set("db_instance_ip_arrays_managed", encodeDBInstanceIpArraysManaged(managed))
}

// dbInstanceIpArraysManaged reads both the flatmap-safe representation and the
// raw-name keys written by the previous provider. If both forms name one group,
// the encoded entry wins deterministically; malformed encoded keys stay invalid
// rather than becoming a different raw group name.
func dbInstanceIpArraysManaged(value interface{}) map[string]string {
	result := make(map[string]string)
	add := func(key, ips string, encodedOnly bool) {
		name, encoded := dbInstanceIpArraysManagedName(key)
		if encodedOnly && !encoded {
			return
		}
		if !encoded {
			if key == "" || strings.HasPrefix(key, dbInstanceIpArraysManagedKeyPrefix) {
				return
			}
			name = key
		}
		if _, exists := result[name]; encodedOnly || !exists {
			result[name] = ips
		}
	}
	switch raw := value.(type) {
	case map[string]interface{}:
		for key, ips := range raw {
			if v, ok := ips.(string); ok {
				add(key, v, true)
			}
		}
		for key, ips := range raw {
			if v, ok := ips.(string); ok {
				add(key, v, false)
			}
		}
	case map[string]string:
		for key, ips := range raw {
			add(key, ips, true)
		}
		for key, ips := range raw {
			add(key, ips, false)
		}
	}
	return result
}

func sortedDBInstanceIpArrayNames(groups map[string]map[string]interface{}) []string {
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// removedDBInstanceIpArrayNames lists the managed groups that the configuration
// no longer declares. The block set in state is deliberately not an input: a
// failed apply can leave a group there that this resource never managed.
func removedDBInstanceIpArrayNames(managed map[string]string, newGroups map[string]map[string]interface{}) []string {
	removed := make([]string, 0, len(managed))
	for name := range managed {
		if newGroups[name] == nil {
			removed = append(removed, name)
		}
	}
	sort.Strings(removed)
	return removed
}

func configuredDBInstanceIpArrayNames(groups *schema.Set) []string {
	names := make([]string, 0, groups.Len())
	for _, item := range groups.List() {
		group, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if name, _ := group["name"].(string); name != "" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func validateManagedDBInstanceIpArrayAttributes(apiIpArrays []interface{}, managed map[string]string) error {
	names := make([]string, 0, len(managed))
	for name := range managed {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		existing, found := findDBInstanceIpArray(apiIpArrays, name)
		if !found {
			continue
		}
		if attribute, _ := existing["DBInstanceIPArrayAttribute"].(string); attribute != "" {
			return fmt.Errorf("managed whitelist group %q now has nonempty attribute %q; refusing to modify, delete or silently release a protected group", name, attribute)
		}
	}
	return nil
}

// checkDBInstanceIpArraysOwnership protects reserved, nonempty-attribute and
// externally managed groups. The legacy name can be unknown during a plan, so
// the apply check repeats the same validation with its concrete value.
func checkDBInstanceIpArraysOwnership(groups *schema.Set, managed map[string]string, apiIpArrays []interface{}, legacyGroupName string) error {
	if err := validateManagedDBInstanceIpArrayAttributes(apiIpArrays, managed); err != nil {
		return err
	}
	for _, name := range configuredDBInstanceIpArrayNames(groups) {
		if isProtectedDBInstanceIpArrayName(name, legacyGroupName) {
			return fmt.Errorf("db_instance_ip_arrays group %q is reserved: manage the default group with security_ips and db_instance_ip_array_name", name)
		}
		existing, found := findDBInstanceIpArray(apiIpArrays, name)
		if !found {
			continue
		}
		if attribute, _ := existing["DBInstanceIPArrayAttribute"].(string); attribute != "" {
			return fmt.Errorf("db_instance_ip_arrays cannot manage group %q: its nonempty attribute %q marks a protected system or template group", name, attribute)
		}
		if _, owned := managedDBInstanceIpArray(managed, name); !owned {
			return fmt.Errorf("db_instance_ip_arrays cannot manage group %q: it already exists on the instance but is not managed by this resource; remove it outside Terraform or use another name", name)
		}
	}
	return nil
}

// precheckDBInstanceIpArraysOwnership runs the apply-time ownership check before
// any other field of the update is modified. It reads the groups with the
// remaining time of the one deadline that also bounds the later writes, so a
// precheck retry cannot hand the writes a fresh full update window.
func precheckDBInstanceIpArraysOwnership(d *schema.ResourceData, meta interface{}, deadline time.Time) error {
	client, ok := meta.(*connectivity.AliyunClient)
	if !ok || client == nil {
		return nil
	}
	rdsService := RdsService{client}
	return precheckDBInstanceIpArraysOwnershipWithReader(&rdsService, d, deadline)
}

type dbInstanceIpArraysApplyReader interface {
	securityIpsGroupReader
	DescribeInstanceLinkedWhitelistTemplateWithTimeout(instanceId string, timeout time.Duration) (map[string]interface{}, error)
}

func precheckDBInstanceIpArraysOwnershipWithReader(reader dbInstanceIpArraysApplyReader, d *schema.ResourceData, deadline time.Time) error {
	groups, ok := d.Get("db_instance_ip_arrays").(*schema.Set)
	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	if !ok || (groups.Len() == 0 && len(managed) == 0) {
		return nil
	}
	legacyGroupName, _ := d.Get("db_instance_ip_array_name").(string)
	if legacyGroupName == "" {
		legacyGroupName = DefaultDBInstanceIpArrayName
	}
	left, ok := remainingLifecycleBudget(deadline)
	if !ok {
		return errs.WrapError(fmt.Errorf("update timeout budget is exhausted before the db_instance_ip_arrays ownership precheck, so no read or write was issued"))
	}
	apiIpArrays, err := readDBInstanceIpArraysConsistently(func(timeout time.Duration) ([]interface{}, error) {
		return reader.DescribeDBSecurityIpsWithTimeout(d.Id(), timeout)
	}, expectedDBInstanceIpArrays(groups, managed), left)
	if err != nil {
		return errs.WrapError(err)
	}
	if dbInstanceIpArraysResponseIncomplete(apiIpArrays, managed) {
		return errs.WrapError(fmt.Errorf("the ownership precheck read is incomplete: it did not return every previously managed group in a nonempty response; the update is refused before any write"))
	}
	if err := checkDBInstanceIpArraysOwnership(groups, managed, apiIpArrays, legacyGroupName); err != nil {
		return errs.WrapError(err)
	}
	left, ok = remainingLifecycleBudget(deadline)
	if !ok {
		return errs.WrapError(fmt.Errorf("update timeout budget is exhausted before the linked whitelist template precheck, so no write was issued"))
	}
	linked, err := reader.DescribeInstanceLinkedWhitelistTemplateWithTimeout(d.Id(), left)
	if err != nil {
		return errs.WrapError(err)
	}
	templates, ok := linked["Templates"].([]interface{})
	if !ok {
		return errs.WrapError(fmt.Errorf("linked whitelist template response has an invalid Templates value; refusing direct group writes"))
	}
	if len(templates) > 0 {
		return errs.WrapError(fmt.Errorf("db_instance_ip_arrays cannot be changed while an external whitelist template is linked to the instance; detach the template before managing direct groups"))
	}
	return nil
}

// describeDBSecurityIpsWithinContext reads the whitelist groups for the
// plan-time check. The plan context is the caller's cancellation signal: a
// cancelled plan issues no read, and a cancelled read stops retrying instead of
// continuing in the background after the caller returned.
func describeDBSecurityIpsWithinContext(ctx context.Context, reader securityIpsGroupContextReader, instanceId string, timeout time.Duration) ([]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, errs.WrapError(fmt.Errorf("the plan was cancelled before reading whitelist groups: %v", err))
	}
	type readResult struct {
		ipArrays []interface{}
		err      error
	}
	done := make(chan readResult, 1)
	go func() {
		ipArrays, err := reader.DescribeDBSecurityIpsWithContext(ctx, instanceId, timeout)
		done <- readResult{ipArrays: ipArrays, err: err}
	}()
	select {
	case <-ctx.Done():
		return nil, errs.WrapError(fmt.Errorf("the plan was cancelled while reading whitelist groups: %v", ctx.Err()))
	case result := <-done:
		return result.ipArrays, result.err
	}
}

// validateDBInstanceIpArraysOwnership is the plan-time half of the ownership
// check. It refuses an unmanaged takeover before the plan is applied.
func validateDBInstanceIpArraysOwnership(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
	if d.Id() == "" || !d.HasChange("db_instance_ip_arrays") {
		return nil
	}
	groups, ok := d.Get("db_instance_ip_arrays").(*schema.Set)
	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	if !ok || (groups.Len() == 0 && len(managed) == 0) {
		return nil
	}
	client, ok := meta.(*connectivity.AliyunClient)
	if !ok || client == nil {
		return nil
	}
	legacyGroupName, _ := d.Get("db_instance_ip_array_name").(string)
	if legacyGroupName == "" {
		legacyGroupName = DefaultDBInstanceIpArrayName
	}
	rdsService := RdsService{client}
	apiIpArrays, err := readDBInstanceIpArraysConsistently(func(timeout time.Duration) ([]interface{}, error) {
		return describeDBSecurityIpsWithinContext(ctx, &rdsService, d.Id(), timeout)
	}, expectedDBInstanceIpArrays(groups, managed), 5*time.Minute)
	if err != nil {
		return errs.WrapError(err)
	}
	if dbInstanceIpArraysResponseIncomplete(apiIpArrays, managed) {
		return errs.WrapError(fmt.Errorf("the plan-time ownership read did not return every previously managed group in a nonempty response; the plan is refused"))
	}
	if err := checkDBInstanceIpArraysOwnership(groups, managed, apiIpArrays, legacyGroupName); err != nil {
		return errs.WrapError(err)
	}
	linked, err := rdsService.DescribeInstanceLinkedWhitelistTemplateWithContext(ctx, d.Id(), 5*time.Minute)
	if err != nil {
		return errs.WrapError(err)
	}
	templates, ok := linked["Templates"].([]interface{})
	if !ok {
		return errs.WrapError(fmt.Errorf("linked whitelist template response has an invalid Templates value; refusing direct group changes"))
	}
	if len(templates) > 0 {
		return errs.WrapError(fmt.Errorf("db_instance_ip_arrays cannot be changed while an external whitelist template is linked to the instance; detach the template before managing direct groups"))
	}
	return nil
}

// dbSecurityIpsConfirmPollInterval bounds how often a write read-back re-reads
// the group list. Tests override it so the poll runs deterministically.
var dbSecurityIpsConfirmPollInterval = 2 * time.Second

// confirmDBInstanceIpArrayWritten reads the group back and returns its recorded
// address list. A write that cannot be observed before the deadline is an
// error: ownership must never advance on the planned value alone.
func confirmDBInstanceIpArrayWritten(reader securityIpsGroupReader, instanceId, name, wantIps string, deadline time.Time) (string, error) {
	want := dbInstanceIpArrayIPSet(wantIps)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return "", errs.WrapErrorf(fmt.Errorf("whitelist group %q was written but could not be read back before the update budget was exhausted", name), errs.DefaultErrorMsg, instanceId, "DescribeDBInstanceIPArrayList", errs.AlibabaCloudSdkGoERROR)
		}
		ipArrays, err := reader.DescribeDBSecurityIpsWithTimeout(instanceId, left)
		if err != nil {
			return "", errs.WrapError(err)
		}
		if existing, ok := findDBInstanceIpArray(ipArrays, name); ok {
			got, _ := existing["SecurityIPList"].(string)
			if dbInstanceIpArrayIPSetsEqual(dbInstanceIpArrayIPSet(got), want) {
				return strings.Join(sortedDBInstanceIpArrayIPList(want), helper.CommaSeparated), nil
			}
		}
		pause := dbSecurityIpsConfirmPollInterval
		if left < pause {
			pause = left
		}
		time.Sleep(pause)
	}
}

func dbInstanceIpArrayIPSet(raw string) map[string]bool {
	set := make(map[string]bool)
	for _, ip := range strings.Split(raw, helper.CommaSeparated) {
		if ip = strings.TrimSpace(ip); ip != "" {
			set[ip] = true
		}
	}
	return set
}

func dbInstanceIpArrayIPSetsEqual(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for ip := range a {
		if !b[ip] {
			return false
		}
	}
	return true
}

func sortedDBInstanceIpArrayIPList(set map[string]bool) []string {
	ips := make([]string, 0, len(set))
	for ip := range set {
		ips = append(ips, ip)
	}
	sort.Strings(ips)
	return ips
}

// securityIpsGroupReader is the minimal read surface the update entry needs.
type securityIpsGroupReader interface {
	DescribeDBSecurityIpsWithTimeout(instanceId string, timeout time.Duration) ([]interface{}, error)
}

// securityIpsGroupContextReader is the read surface the plan-time check needs:
// the read must observe the plan context so a cancelled plan stops retrying
// instead of leaving a read running after the caller returned.
type securityIpsGroupContextReader interface {
	securityIpsGroupReader
	DescribeDBSecurityIpsWithContext(ctx context.Context, instanceId string, timeout time.Duration) ([]interface{}, error)
}

// loadDBInstanceIpArraysWithinBudget reads the current whitelist groups with the
// remaining update budget. An exhausted budget aborts before any Cover or
// Delete call is attempted.
func loadDBInstanceIpArraysWithinBudget(reader securityIpsGroupReader, instanceId string, timeout time.Duration) ([]interface{}, error) {
	if timeout <= 0 {
		return nil, fmt.Errorf("update timeout budget is exhausted before reading whitelist groups")
	}
	return reader.DescribeDBSecurityIpsWithTimeout(instanceId, timeout)
}

// The first explicit empty list must be planned as computed so Terraform keeps
// the LOCAL_HOST_IP read-back. Once state contains that fallback, the same empty
// configuration is equivalent to it and must not produce another diff or write.
func legacySecurityIpsStateIsLocalhost(d interface {
	GetChange(string) (interface{}, interface{})
}) bool {
	old, _ := d.GetChange("security_ips")
	ips, ok := old.(*schema.Set)
	if !ok || ips.Len() != 1 {
		return false
	}
	ip, ok := ips.List()[0].(string)
	return ok && ip == LOCAL_HOST_IP
}

// legacySecurityIpsConfiguredEmpty reports whether the configuration sets the
// legacy security_ips attribute to an explicit empty list. A null value means
// the attribute is unset: it stays computed and keeps the cloud value.
func legacySecurityIpsConfiguredEmpty(raw cty.Value) bool {
	if raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() {
		return false
	}
	if _, ok := raw.Type().AttributeTypes()["security_ips"]; !ok {
		return false
	}
	configured := raw.GetAttr("security_ips")
	if configured.IsNull() || !configured.IsKnown() {
		return false
	}
	configuredType := configured.Type()
	if !configuredType.IsSetType() && !configuredType.IsListType() && !configuredType.IsTupleType() {
		return false
	}
	return configured.LengthInt() == 0
}

// validateDBInstanceIpArraysEngine restricts db_instance_ip_arrays to the
// engines the ModifySecurityIps contract covers for group management and
// this feature targets: MySQL, PostgreSQL and SQL Server. Group behaviour
// is verified by this resource's acceptance tests on MySQL and PostgreSQL;
// SQL Server is accepted on the contract and the source requirement and is
// pending a successful real-cloud acceptance run on that engine. The
// ModifySecurityIps contract also lists MariaDB, but no requirement or
// acceptance coverage exists for MariaDB groups yet, so they stay rejected
// until verified; see the CR decision record for the engine scope.
func validateDBInstanceIpArraysEngine(engine string, groups *schema.Set, managed map[string]string) error {
	if groups.Len() == 0 && len(managed) == 0 {
		return nil
	}
	if engine != string(MySQL) && engine != string(PostgreSQL) && engine != string(SQLServer) {
		return fmt.Errorf("db_instance_ip_arrays supports only MySQL, PostgreSQL and SQL Server; engine %q cannot safely create, modify or remove directly managed whitelist groups", engine)
	}
	return nil
}

func validateDBInstanceIpArraysTemplateCoexistence(groups *schema.Set, managed map[string]string, templateIDs []interface{}) error {
	if len(templateIDs) > 0 && (groups.Len() > 0 || len(managed) > 0) {
		return fmt.Errorf("db_instance_ip_arrays and template_id_list are mutually exclusive; remove all directly managed groups before attaching a whitelist template, or detach every template before managing direct groups")
	}
	return nil
}

// validateDBInstanceIpArrays rejects unsupported combinations, reserved names,
// duplicate group names and group counts beyond what the instance limit leaves
// for the block set, all at plan time, before any API call is made.
func validateDBInstanceIpArrays(d *schema.ResourceDiff) error {
	groups := d.Get("db_instance_ip_arrays").(*schema.Set)
	managed := dbInstanceIpArraysManaged(d.Get("db_instance_ip_arrays_managed"))
	if d.HasChange("db_instance_ip_arrays") {
		if err := validateDBInstanceIpArraysEngine(d.Get("engine").(string), groups, managed); err != nil {
			return err
		}
	}
	if d.HasChange("db_instance_ip_arrays") || d.HasChange("template_id_list") {
		if err := validateDBInstanceIpArraysTemplateCoexistence(groups, managed, d.Get("template_id_list").([]interface{})); err != nil {
			return err
		}
	}
	legacyGroupName, _ := d.Get("db_instance_ip_array_name").(string)
	if legacyGroupName == "" {
		legacyGroupName = DefaultDBInstanceIpArrayName
	}
	groupList := groups.List()
	// The instance keeps its undeletable default group, and the legacy group
	// selected by db_instance_ip_array_name occupies a second slot whenever it
	// is distinct from the default group. Both count against the instance
	// limit, so only what remains is available to the block set.
	reservedGroups := 1
	reservedDetail := "the undeletable default group always uses one of them"
	if !sameDBInstanceIpArrayName(legacyGroupName, DefaultDBInstanceIpArrayName) {
		reservedGroups = 2
		reservedDetail = fmt.Sprintf("the undeletable default group and the group %q selected by db_instance_ip_array_name always use two of them", legacyGroupName)
	}
	if len(groupList)+reservedGroups > DBInstanceIPArrayGroupLimit {
		return fmt.Errorf("db_instance_ip_arrays supports at most %d groups on this instance: an instance supports %d whitelist groups in total and %s", DBInstanceIPArrayGroupLimit-reservedGroups, DBInstanceIPArrayGroupLimit, reservedDetail)
	}
	var seen []string
	for _, item := range groupList {
		group := item.(map[string]interface{})
		name, _ := group["name"].(string)
		if name == "" {
			return fmt.Errorf("db_instance_ip_arrays.name must be non-empty when a whitelist group block is declared")
		}
		if isProtectedDBInstanceIpArrayName(name, legacyGroupName) {
			return fmt.Errorf("db_instance_ip_arrays group %q is reserved: manage the default group with security_ips and db_instance_ip_array_name", name)
		}
		if first, exists := declaredDBInstanceIpArrayName(seen, name); exists {
			return fmt.Errorf("db_instance_ip_arrays contains duplicate group %q: group names are compared case-insensitively and %q names the same group", name, first)
		}
		seen = append(seen, name)
		if len(convert.ExpandStringList(group["security_ips"].(*schema.Set).List())) == 0 {
			return fmt.Errorf("db_instance_ip_arrays group %q requires at least one security_ips entry", name)
		}
	}
	// A case-only rename of a managed group (office -> Office) cannot be
	// applied safely: the service identifies groups by name while comparing
	// the names case-insensitively, so the update would run as a delete and
	// re-create of the same cloud group, and an echoed name with a different
	// case than the configuration would leave the block set with a permanent
	// diff. Reject the rename during the plan and keep the two-step rename
	// (remove and apply, then re-add with the new name) as the supported path.
	if d.Id() != "" {
		managedNames := make([]string, 0, len(managed))
		for name := range managed {
			managedNames = append(managedNames, name)
		}
		sort.Strings(managedNames)
		for _, name := range managedNames {
			if declared, ok := declaredDBInstanceIpArrayName(seen, name); ok && declared != name {
				return fmt.Errorf("db_instance_ip_arrays group %q cannot be renamed to %q: group names are compared case-insensitively, so a case-only rename would delete and re-create the same group; remove the group from the configuration and apply before adding it back with the new name", name, declared)
			}
		}
	}
	return nil
}

// sameDBInstanceIpArrayName reports whether two whitelist group names refer to
// the same group. The ModifySecurityIps contract documents the default group as
// "Default" while its own examples and the console use "default", and how the
// service treats names that differ only in case is not documented, so the
// provider cannot tell such names apart safely: comparing them
// case-insensitively keeps a case variant of a reserved or already managed name
// from silently writing, adopting or deleting the wrong group, and rejects an
// ambiguous declaration instead.
func sameDBInstanceIpArrayName(a, b string) bool {
	return strings.EqualFold(a, b)
}

func declaredDBInstanceIpArrayName(seen []string, name string) (string, bool) {
	for _, declared := range seen {
		if sameDBInstanceIpArrayName(declared, name) {
			return declared, true
		}
	}
	return "", false
}

// managedDBInstanceIpArray looks a whitelist group up in an ownership record
// with the case-insensitive group-name comparison.
func managedDBInstanceIpArray(managed map[string]string, name string) (string, bool) {
	for key, ips := range managed {
		if sameDBInstanceIpArrayName(key, name) {
			return ips, true
		}
	}
	return "", false
}

// validateDBSecurityIpsEntry rejects whitelist entries that the
// ModifySecurityIps contract cannot represent. The SecurityIps value is a
// single comma-separated list, so an empty entry would merge with its
// neighbours, and the contract rejects spaces around the separators.
func validateDBSecurityIpsEntry(i interface{}, k string) (warnings []string, errors []error) {
	v, ok := i.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("expected type of %s to be string", k))
		return warnings, errors
	}
	if v == "" {
		errors = append(errors, fmt.Errorf("%s must not be an empty string: the whitelist is a comma-separated list and an empty entry would corrupt it", k))
		return warnings, errors
	}
	if strings.TrimSpace(v) != v {
		errors = append(errors, fmt.Errorf("%s must not contain leading or trailing whitespace: ModifySecurityIps rejects spaces around the comma separators of the IP list", k))
	}
	return warnings, errors
}

func validateDBInstanceIpArraySecurityIpsEntry(i interface{}, k string) (warnings []string, errors []error) {
	warnings, errors = validateDBSecurityIpsEntry(i, k)
	if len(errors) > 0 {
		return warnings, errors
	}
	if strings.Contains(i.(string), helper.CommaSeparated) {
		errors = append(errors, fmt.Errorf("%s must contain one IP address or CIDR block per element; use separate security_ips elements instead of a comma-separated list", k))
	}
	return warnings, errors
}

// isProtectedDBInstanceIpArrayName reports whether a whitelist group must never
// be deleted or managed through db_instance_ip_arrays. The default group and the
// legacy single group are managed by security_ips; hidden system groups back
// DMS, DTS and DAS and are filtered out before this check is reached. Group
// names are compared case-insensitively; see sameDBInstanceIpArrayName.
func isProtectedDBInstanceIpArrayName(name, legacyGroupName string) bool {
	if sameDBInstanceIpArrayName(name, DefaultDBInstanceIpArrayName) {
		return true
	}
	return sameDBInstanceIpArrayName(name, legacyGroupName)
}

func findDBInstanceIpArray(ipArrays []interface{}, name string) (map[string]interface{}, bool) {
	for _, item := range ipArrays {
		ipArray, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if arrayName, _ := ipArray["DBInstanceIPArrayName"].(string); sameDBInstanceIpArrayName(arrayName, name) {
			return ipArray, true
		}
	}
	return nil, false
}

func flattenDBInstanceIpArrays(ipArrays []interface{}, excludeName string) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(ipArrays))
	for _, item := range ipArrays {
		ipArray, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		name, _ := ipArray["DBInstanceIPArrayName"].(string)
		if name == "" || sameDBInstanceIpArrayName(name, excludeName) {
			continue
		}
		attribute, _ := ipArray["DBInstanceIPArrayAttribute"].(string)
		if attribute != "" {
			continue
		}
		ipList := make([]string, 0)
		if v, ok := ipArray["SecurityIPList"].(string); ok && v != "" {
			ipList = strings.Split(v, helper.CommaSeparated)
		}
		result = append(result, map[string]interface{}{
			"name":         name,
			"security_ips": ipList,
		})
	}
	return result
}

// filterDBInstanceIpArraysByManaged keeps only the groups recorded as managed
// by this resource. The returned record drops groups that no longer exist and
// refreshes the stored addresses from the API, so ownership always reflects a
// confirmed cloud state. Groups created outside Terraform are never adopted.
func filterDBInstanceIpArraysByManaged(ipArrays []map[string]interface{}, managed map[string]string) ([]map[string]interface{}, map[string]string) {
	tracked := make([]map[string]interface{}, 0, len(ipArrays))
	record := make(map[string]string, len(managed))
	for _, group := range ipArrays {
		name, ok := group["name"].(string)
		if !ok || name == "" {
			continue
		}
		if _, owned := managedDBInstanceIpArray(managed, name); !owned {
			continue
		}
		tracked = append(tracked, group)
		ips, _ := group["security_ips"].([]string)
		record[name] = strings.Join(ips, helper.CommaSeparated)
	}
	return tracked, record
}

// dbInstanceIpArraysResponseIncomplete reports whether a response is unsafe for
// an ownership decision. Write paths require every previously managed group;
// normal Read uses a second consistent response before accepting their absence
// as external deletion.
func dbInstanceIpArraysResponseIncomplete(ipArrays []interface{}, managed map[string]string) bool {
	if len(ipArrays) == 0 {
		return true
	}
	for name := range managed {
		if _, found := findDBInstanceIpArray(ipArrays, name); !found {
			return true
		}
	}
	return false
}

func expectedDBInstanceIpArrays(groups *schema.Set, managed map[string]string) map[string]string {
	expected := make(map[string]string, len(managed)+groups.Len())
	for name, ips := range managed {
		expected[name] = ips
	}
	for _, name := range configuredDBInstanceIpArrayNames(groups) {
		expected[name] = ""
	}
	return expected
}

type dbInstanceIpArraysReadFunc func(timeout time.Duration) ([]interface{}, error)

func readDBInstanceIpArraysConsistently(read dbInstanceIpArraysReadFunc, managed map[string]string, timeout time.Duration) ([]interface{}, error) {
	deadline := time.Now().Add(timeout)
	first, err := read(timeout)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	if !dbInstanceIpArraysResponseIncomplete(first, managed) {
		return first, nil
	}
	left := time.Until(deadline)
	if left <= 0 {
		return nil, errs.WrapError(fmt.Errorf("whitelist response is incomplete and no read budget remains"))
	}
	second, err := read(left)
	if err != nil {
		return nil, errs.WrapError(fmt.Errorf("confirming an incomplete whitelist response failed: %v", err))
	}
	if !dbInstanceIpArraysResponseIncomplete(second, managed) {
		return second, nil
	}
	if dbInstanceIpArraysResponseIncomplete(second, nil) {
		return nil, errs.WrapError(fmt.Errorf("whitelist response is empty or incomplete"))
	}
	if !dbInstanceIpArraysResponsesEqual(first, second) {
		return nil, errs.WrapError(fmt.Errorf("two whitelist responses disagree about expected groups"))
	}
	return second, nil
}

func readDBInstanceIpArraysForState(reader securityIpsGroupReader, instanceId string, managed map[string]string, timeout time.Duration) ([]interface{}, error) {
	ipArrays, err := readDBInstanceIpArraysConsistently(func(timeout time.Duration) ([]interface{}, error) {
		return reader.DescribeDBSecurityIpsWithTimeout(instanceId, timeout)
	}, managed, timeout)
	if err != nil {
		return nil, errs.WrapError(fmt.Errorf("%v; preserving the previous state", err))
	}
	return ipArrays, nil
}

func dbInstanceIpArraysResponsesEqual(first, second []interface{}) bool {
	fingerprint := func(ipArrays []interface{}) []string {
		groups := make([]string, 0, len(ipArrays))
		for _, item := range ipArrays {
			group, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			name, _ := group["DBInstanceIPArrayName"].(string)
			ips, _ := group["SecurityIPList"].(string)
			attribute, _ := group["DBInstanceIPArrayAttribute"].(string)
			groups = append(groups, fmt.Sprintf("%q:%q:%q", name, attribute, strings.Join(sortedDBInstanceIpArrayIPList(dbInstanceIpArrayIPSet(ips)), helper.CommaSeparated)))
		}
		sort.Strings(groups)
		return groups
	}
	firstGroups := fingerprint(first)
	secondGroups := fingerprint(second)
	if len(firstGroups) != len(secondGroups) {
		return false
	}
	for i := range firstGroups {
		if firstGroups[i] != secondGroups[i] {
			return false
		}
	}
	return true
}
