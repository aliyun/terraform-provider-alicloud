package mongodb

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/samber/lo"
)

func resourceAliCloudMongoDBInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudMongoDBInstanceCreate,
		Read:   resourceAliCloudMongoDBInstanceRead,
		Update: resourceAliCloudMongoDBInstanceUpdate,
		Delete: resourceAliCloudMongoDBInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(120 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("account_password"), cty.GetAttrPath("account_password_wo")),
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("kms_encrypted_password"), cty.GetAttrPath("account_password_wo")),
		},
		Schema: map[string]*schema.Schema{
			"engine_version": {
				Type:     schema.TypeString,
				Required: true,
			},
			"db_instance_class": {
				Type:     schema.TypeString,
				Required: true,
			},
			"db_instance_storage": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"storage_engine": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"WiredTiger", "RocksDB"}, false),
			},
			"storage_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"cloud_essd1", "cloud_essd2", "cloud_essd3", "cloud_auto", "local_ssd"}, false),
			},
			"provisioned_iops": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"secondary_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"hidden_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"network_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Classic", "VPC"}, false),
			},
			"name": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(2, 256),
			},
			"instance_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PrePaid", "PostPaid"}, false),
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'PrePaid' instance. When set to true, the instance is converted to 'PostPaid' before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a PrePaid instance.",
			},
			"period": {
				Type:             schema.TypeInt,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validators.IntInSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36}),
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
			},
			"security_ip_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"security_ip_groups": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"security_ip_group_attribute": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"security_ip_group_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"security_ip_list": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"account_password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"account_password_wo": {
				Type:          schema.TypeString,
				Optional:      true,
				WriteOnly:     true,
				RequiredWith:  []string{"account_password_wo_version"},
				ConflictsWith: []string{"account_password", "kms_encrypted_password"},
			},
			"account_password_wo_version": {
				Type:         schema.TypeInt,
				Optional:     true,
				RequiredWith: []string{"account_password_wo"},
				ValidateFunc: validation.IntAtLeast(1),
			},
			"kms_encrypted_password": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: kmsDiffSuppressFunc,
			},
			"kms_encryption_context": {
				Type:     schema.TypeMap,
				Optional: true,
				Elem:     schema.TypeString,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("kms_encrypted_password").(string) == ""
				},
			},
			"encrypted": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
			"cloud_disk_encryption_key": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"replication_factor": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{1, 3, 5, 7}),
			},
			"readonly_replicas": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(0, 5),
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"auto_renew": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"auto_renew_duration": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"src_db_instance_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"restore_time": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"backup_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				RequiredWith:  []string{"src_db_instance_id"},
				ConflictsWith: []string{"restore_time"},
			},
			"backup_time": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice(BACKUP_TIME, false),
			},
			"backup_period": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"backup_retention_period": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"backup_retention_policy_on_cluster_deletion": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"enable_backup_log": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"log_backup_retention_period": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"snapshot_backup_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Standard", "Flash"}, false),
			},
			"backup_interval": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"-1", "15", "30", "60", "120", "180", "240", "360", "480", "720"}, false),
			},
			"ssl_action": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Open", "Close", "Update"}, false),
			},
			"force_encryption": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"1", "0"}, false),
			},
			"maintain_start_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"maintain_end_time": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"effective_time": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Immediately", "MaintainTime"}, false),
			},
			"order_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"UPGRADE", "DOWNGRADE"}, false),
			},
			"tde_status": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validators.StringInSlice([]string{"enabled", "disabled"}, false),
				ConflictsWith: []string{"encrypted", "cloud_disk_encryption_key"},
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("engine_version").(string) < "4.0"
				},
			},
			"encryptor_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"encrypted", "cloud_disk_encryption_key"},
			},
			"encryption_key": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"encrypted", "cloud_disk_encryption_key"},
			},
			"role_arn": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"db_instance_release_protection": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"tags": tags.TagsSchema(),
			"global_security_group_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"parameters": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Set:      parameterToHash,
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
			},
			"retention_period": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"replica_set_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ssl_status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"key_ids": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"zone_infos": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ins_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"node_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"role_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"role_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"zone_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"replica_sets": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"vpc_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"vswitch_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"network_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"vpc_cloud_instance_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"replica_set_role": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"connection_domain": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"connection_port": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"role_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func resourceAliCloudMongoDBInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ddsService := NewMongoDBService(client)
	var response map[string]interface{}
	action := "CreateDBInstance"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = string(client.Region)
	request["ClientToken"] = helper.BuildClientToken(action)
	request["Engine"] = "MongoDB"
	request["EngineVersion"] = helper.Trim(d.Get("engine_version").(string))
	request["DBInstanceClass"] = helper.Trim(d.Get("db_instance_class").(string))
	request["DBInstanceStorage"] = d.Get("db_instance_storage")

	if v, ok := d.GetOk("storage_engine"); ok {
		request["StorageEngine"] = v
	}

	if v, ok := d.GetOk("storage_type"); ok {
		request["StorageType"] = v
	}

	if v, ok := d.GetOkExists("provisioned_iops"); ok {
		request["ProvisionedIops"] = v
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		request["VpcId"] = v
	}

	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v
	}

	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	}

	if (request["ZoneId"] == nil || request["VpcId"] == nil) && request["VSwitchId"] != nil {
		// check vswitchId in zone
		vpcService := VpcService{client}
		vsw, err := vpcService.DescribeVSwitchWithTeadsl(request["VSwitchId"].(string))
		if err != nil {
			return errs.WrapError(err)
		}
		if request["ZoneId"] == nil {
			request["ZoneId"] = vsw["ZoneId"]
		} else if strings.Contains(request["ZoneId"].(string), helper.MultiIzSymbol) {
			zoneStr := strings.Split(strings.SplitAfter(request["ZoneId"].(string), "(")[1], ")")[0]
			if !strings.Contains(zoneStr, string([]byte(vsw["ZoneId"].(string))[len(vsw["ZoneId"].(string))-1])) {
				return errs.WrapError(errs.Error("The specified vswitch %s isn't in multi the zone %s", request["VSwitchId"].(string), request["ZoneId"].(string)))
			}
		} else if request["ZoneId"].(string) != vsw["ZoneId"] {
			return errs.WrapError(errs.Error("The specified vswitch %s isn't in the zone %s", request["VSwitchId"].(string), request["ZoneId"].(string)))
		}
		if request["VpcId"] == nil {
			request["VpcId"] = vsw["VpcId"]
		}
	}

	if v, ok := d.GetOk("secondary_zone_id"); ok {
		request["SecondaryZoneId"] = v
	}

	if v, ok := d.GetOk("hidden_zone_id"); ok {
		request["HiddenZoneId"] = v
	}

	if v, ok := d.GetOk("network_type"); ok {
		request["NetworkType"] = v
	}

	if request["NetworkType"] == nil && request["VSwitchId"] != nil {
		request["NetworkType"] = "VPC"
	}

	if v, ok := d.GetOk("name"); ok {
		request["DBInstanceDescription"] = v
	}

	if v, ok := d.GetOk("instance_charge_type"); ok {
		request["ChargeType"] = v
		if period, ok := d.GetOk("period"); ok && v.(string) == "PrePaid" {
			request["Period"] = period
		}
	}

	request["SecurityIPList"] = LOCAL_HOST_IP
	if v, ok := d.GetOk("security_ip_list"); ok {
		request["SecurityIPList"] = strings.Join(convert.ExpandStringList(v.(*schema.Set).List()), helper.CommaSeparated)
	}

	if v, ok := d.GetOk("account_password"); ok {
		request["AccountPassword"] = v
	} else if v, ok := d.GetOk("kms_encrypted_password"); ok {
		kmsService := KmsService{client}
		decryptResp, err := kmsService.Decrypt(v.(string), d.Get("kms_encryption_context").(map[string]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		request["AccountPassword"] = decryptResp
	}

	if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("account_password_wo"), cty.String); err != nil {
		return errs.WrapError(err)
	} else if !woValue.IsNull() {
		request["AccountPassword"] = woValue.AsString()
	}

	if v, ok := d.GetOk("encrypted"); ok {
		request["Encrypted"] = v
	}

	if v, ok := d.GetOk("cloud_disk_encryption_key"); ok {
		request["EncryptionKey"] = v
	}

	if v, ok := d.GetOkExists("replication_factor"); ok {
		request["ReplicationFactor"] = strconv.Itoa(v.(int))
	}

	if v, ok := d.GetOkExists("readonly_replicas"); ok {
		request["ReadonlyReplicas"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOkExists("auto_renew"); ok {
		request["AutoRenew"] = strconv.FormatBool(v.(bool))
	}

	if v, ok := d.GetOk("src_db_instance_id"); ok {
		request["SrcDBInstanceId"] = v
	}

	if v, ok := d.GetOk("restore_time"); ok {
		request["RestoreTime"] = v
	}

	if v, ok := d.GetOk("backup_id"); ok {
		request["BackupId"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("Dds", "2015-12-01", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_mongodb_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["DBInstanceId"]))

	stateConf := helper.BuildStateConf([]string{"Creating"}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 1*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapError(err)
	}

	return resourceAliCloudMongoDBInstanceUpdate(d, meta)
}

func resourceAliCloudMongoDBInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ddsService := NewMongoDBService(client)

	object, err := ddsService.DescribeMongoDBInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("engine_version", object["EngineVersion"])
	d.Set("db_instance_class", object["DBInstanceClass"])
	d.Set("db_instance_storage", object["DBInstanceStorage"])
	d.Set("storage_engine", object["StorageEngine"])
	d.Set("storage_type", convertMongoDBInstanceStorageTypeResponse(fmt.Sprint(object["StorageType"])))
	provisioned_iopsVal, formatErr := convert.FormatInt(object["ProvisionedIops"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("provisioned_iops", provisioned_iopsVal)
	d.Set("vpc_id", object["VPCId"])
	d.Set("vswitch_id", object["VSwitchId"])
	d.Set("zone_id", object["ZoneId"])
	d.Set("secondary_zone_id", object["SecondaryZoneId"])
	d.Set("hidden_zone_id", object["HiddenZoneId"])
	d.Set("network_type", object["NetworkType"])
	d.Set("name", object["DBInstanceDescription"])
	d.Set("instance_charge_type", object["ChargeType"])
	replication_factorVal, formatErr := convert.FormatInt(object["ReplicationFactor"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("replication_factor", replication_factorVal)
	readonly_replicasVal, formatErr := convert.FormatInt(object["ReadonlyReplicas"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("readonly_replicas", readonly_replicasVal)
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("maintain_start_time", object["MaintainStartTime"])
	d.Set("maintain_end_time", object["MaintainEndTime"])
	d.Set("replica_set_name", object["ReplicaSetName"])
	d.Set("db_instance_release_protection", object["DBInstanceReleaseProtection"])

	if fmt.Sprint(object["ChargeType"]) == "PrePaid" {
		period, err := helper.ComputePeriodByUnit(object["CreationTime"], object["ExpireTime"], d.Get("period").(int), "Month")
		if err != nil {
			return errs.WrapError(err)
		}

		d.Set("period", period)

		autoRenewalAttribute, err := ddsService.DescribeMongoDBAutoRenewalAttribute(d.Id(), "replicate")
		if err != nil {
			return errs.WrapError(err)
		}

		auto_renewVal, err := convert.FormatBool(autoRenewalAttribute["AutoRenew"])
		if err != nil {
			return err
		}
		d.Set("auto_renew", auto_renewVal)
		d.Set("auto_renew_duration", autoRenewalAttribute["Duration"])
	}

	groupIp, err := ddsService.DescribeMongoDBSecurityGroupId(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	if len(groupIp) > 0 {
		if groupIpItem, ok := groupIp[0].(map[string]interface{}); ok {
			d.Set("security_group_id", groupIpItem["SecurityGroupId"])
		}
	}

	securityIpGroupsObject, err := ddsService.DescribeSecurityIps(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	securityIpList := make([]string, 0)
	securityIpGroupMaps := make([]map[string]interface{}, 0)
	if securityIpGroupsMap, ok := securityIpGroupsObject["SecurityIpGroups"].(map[string]interface{}); ok && securityIpGroupsMap != nil {
		if securityIpGroup, ok := securityIpGroupsMap["SecurityIpGroup"]; ok && securityIpGroup != nil {
			for _, item := range securityIpGroup.([]interface{}) {
				v, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				if v["SecurityIpGroupAttribute"] == "hidden" {
					continue
				}
				groupName, _ := v["SecurityIpGroupName"].(string)
				if groupName == "default" {
					if ipList, ok := v["SecurityIpList"].(string); ok && ipList != "" {
						for _, ip := range strings.Split(ipList, helper.CommaSeparated) {
							if ip != "" {
								securityIpList = append(securityIpList, ip)
							}
						}
					}
					continue
				}
				groupMap := map[string]interface{}{
					"security_ip_group_attribute": v["SecurityIpGroupAttribute"],
					"security_ip_group_name":      groupName,
					"security_ip_list":            v["SecurityIpList"],
				}
				securityIpGroupMaps = append(securityIpGroupMaps, groupMap)
			}
		}
	}
	d.Set("security_ip_list", securityIpList)
	d.Set("security_ip_groups", securityIpGroupMaps)

	backupPolicy, err := ddsService.DescribeMongoDBBackupPolicy(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("backup_time", backupPolicy["PreferredBackupTime"])

	if backupPeriod, ok := backupPolicy["PreferredBackupPeriod"]; ok && fmt.Sprint(backupPeriod) != "" {
		d.Set("backup_period", strings.Split(backupPeriod.(string), ","))
	}

	backup_retention_periodVal, formatErr := convert.FormatInt(backupPolicy["BackupRetentionPeriod"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("backup_retention_period", backup_retention_periodVal)
	backup_retention_policy_on_cluster_deletionVal, formatErr := convert.FormatInt(backupPolicy["BackupRetentionPolicyOnClusterDeletion"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("backup_retention_policy_on_cluster_deletion", backup_retention_policy_on_cluster_deletionVal)
	enable_backup_logVal, formatErr := convert.FormatInt(backupPolicy["EnableBackupLog"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("enable_backup_log", enable_backup_logVal)
	log_backup_retention_periodVal, formatErr := convert.FormatInt(backupPolicy["LogBackupRetentionPeriod"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("log_backup_retention_period", log_backup_retention_periodVal)
	d.Set("snapshot_backup_type", backupPolicy["SnapshotBackupType"])
	d.Set("backup_interval", backupPolicy["BackupInterval"])
	retention_periodVal, formatErr := convert.FormatInt(backupPolicy["BackupRetentionPeriod"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("retention_period", retention_periodVal)

	// https://next.api.aliyun.com/api/Dds/2015-12-01/DescribeDBInstanceAttribute
	if object["KindCode"] == "0" || object["StorageType"] == "local_ssd" {
		tdeInfo, err := ddsService.DescribeMongoDBTDEInfo(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		d.Set("tde_status", tdeInfo["TDEStatus"])
		d.Set("encryptor_name", tdeInfo["EncryptorName"])
		d.Set("encryption_key", tdeInfo["EncryptionKey"])
		d.Set("role_arn", tdeInfo["RoleARN"])
	} else {
		d.Set("encrypted", object["Encrypted"])
		d.Set("cloud_disk_encryption_key", object["EncryptionKey"])
	}

	sslAction, err := ddsService.DescribeDBInstanceSSL(d.Id())
	if err != nil {
		if !errs.IsExpectedErrors(err, []string{"StorageTypeOrInstanceTypeNotSupported", "SingleNodeNotSupport"}) {
			return errs.WrapError(err)
		}
	} else {
		d.Set("force_encryption", sslAction["ForceEncryption"])
		d.Set("ssl_status", sslAction["SSLStatus"])
	}

	if v, ok := object["Tags"].(map[string]interface{}); ok {
		d.Set("tags", tags.TagsToMap(v["Tag"]))
	}

	globalSecurityGroupIds, err := ddsService.DescribeMongoDBGlobalSecurityGroupIds(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("global_security_group_list", globalSecurityGroupIds)

	if err = ddsService.RefreshParameters(d, "parameters"); err != nil {
		return errs.WrapError(err)
	}

	replicaSetsObjects, err := ddsService.DescribeReplicaSetRole(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	replicaSets := transferToMongoReplicaSets(replicaSetsObjects, false)
	// connection domain -> replica
	allPrivateNetworkAddresses := lo.FilterSliceToMap(replicaSets, func(replica map[string]interface{}) (string, map[string]interface{}, bool) {
		if networkType, ok := replica["network_type"]; ok && networkType.(string) == "VPC" {
			if connectionDomain, ok := replica["connection_domain"]; ok {
				return connectionDomain.(string), replica, true
			}
		}
		return "", replica, false
	})

	if replicaSetsMap, ok := object["ReplicaSets"].(map[string]interface{}); ok && replicaSetsMap != nil {
		if replicaSetsList, ok := replicaSetsMap["ReplicaSet"]; ok && replicaSetsList != nil {
			replicaSetsMaps := make([]map[string]interface{}, 0)
			for _, replicaSets := range replicaSetsList.([]interface{}) {
				replicaSetsArg := replicaSets.(map[string]interface{})
				replicaSetsItemMap := make(map[string]interface{})

				if vpcId, ok := replicaSetsArg["VPCId"]; ok {
					replicaSetsItemMap["vpc_id"] = vpcId
				}

				if vswitchId, ok := replicaSetsArg["VSwitchId"]; ok {
					replicaSetsItemMap["vswitch_id"] = vswitchId
				}

				if networkType, ok := replicaSetsArg["NetworkType"]; ok {
					replicaSetsItemMap["network_type"] = networkType
				}

				if vpcCloudInstanceId, ok := replicaSetsArg["VPCCloudInstanceId"]; ok {
					replicaSetsItemMap["vpc_cloud_instance_id"] = vpcCloudInstanceId
				}

				if replicaSetRole, ok := replicaSetsArg["ReplicaSetRole"]; ok {
					replicaSetsItemMap["replica_set_role"] = replicaSetRole
				}

				if connectionDomain, ok := replicaSetsArg["ConnectionDomain"]; ok {
					replicaSetsItemMap["connection_domain"] = connectionDomain
					if replica, ok := allPrivateNetworkAddresses[connectionDomain.(string)]; ok {
						if roleID, ok := replica["role_id"]; ok {
							replicaSetsItemMap["role_id"] = roleID
						}
					}
				}

				if connectionPort, ok := replicaSetsArg["ConnectionPort"]; ok {
					replicaSetsItemMap["connection_port"] = connectionPort
				}

				replicaSetsMaps = append(replicaSetsMaps, replicaSetsItemMap)
			}

			// make the output attributes more stable.
			sort.Slice(replicaSetsMaps, func(i, j int) bool {
				r1, ok := replicaSetsMaps[i]["role_id"]
				if !ok {
					return false
				}
				r2, ok := replicaSetsMaps[j]["role_id"]
				if !ok {
					return true
				}
				return strings.Compare(r1.(string), r2.(string)) >= 0
			})
			d.Set("replica_sets", replicaSetsMaps)
		}
	}

	keyIds, _ := ddsService.DescribeMongoDBUserEncryptionKeyList(d.Id())
	d.Set("key_ids", keyIds)

	roleZoneInfosList, err := ddsService.DescribeMongoDBRoleZoneInfos(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	roleZoneInfosMaps := make([]map[string]interface{}, 0)
	for _, roleZoneInfos := range roleZoneInfosList {
		roleZoneInfosArg := roleZoneInfos.(map[string]interface{})
		roleZoneInfosMap := map[string]interface{}{}

		if insName, ok := roleZoneInfosArg["InsName"]; ok {
			roleZoneInfosMap["ins_name"] = insName
		}

		if nodeType, ok := roleZoneInfosArg["NodeType"]; ok {
			roleZoneInfosMap["node_type"] = nodeType
		}

		if roleId, ok := roleZoneInfosArg["RoleId"]; ok {
			roleZoneInfosMap["role_id"] = roleId
		}

		if roleType, ok := roleZoneInfosArg["RoleType"]; ok {
			roleZoneInfosMap["role_type"] = roleType
		}

		if zoneId, ok := roleZoneInfosArg["ZoneId"]; ok {
			roleZoneInfosMap["zone_id"] = zoneId
		}

		roleZoneInfosMaps = append(roleZoneInfosMaps, roleZoneInfosMap)
	}

	d.Set("zone_infos", roleZoneInfosMaps)

	return nil
}

func resourceAliCloudMongoDBInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ddsService := NewMongoDBService(client)
	var response map[string]interface{}
	var err error
	d.Partial(true)

	update := false
	upgradeDBInstanceEngineVersionReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("engine_version") {
		update = true
	}
	upgradeDBInstanceEngineVersionReq["EngineVersion"] = d.Get("engine_version").(string)

	if update {
		action := "UpgradeDBInstanceEngineVersion"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, upgradeDBInstanceEngineVersionReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, upgradeDBInstanceEngineVersionReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	modifyDBInstanceSpecReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("db_instance_class") {
		update = true
	}
	modifyDBInstanceSpecReq["DBInstanceClass"] = d.Get("db_instance_class").(string)

	if !d.IsNewResource() && d.HasChange("db_instance_storage") {
		update = true
	}
	modifyDBInstanceSpecReq["DBInstanceStorage"] = strconv.Itoa(d.Get("db_instance_storage").(int))

	if !d.IsNewResource() && d.HasChange("replication_factor") {
		update = true
	}
	if v, ok := d.GetOkExists("replication_factor"); ok {
		modifyDBInstanceSpecReq["ReplicationFactor"] = strconv.Itoa(v.(int))
	}

	if !d.IsNewResource() && d.HasChange("readonly_replicas") {
		update = true
	}
	if v, ok := d.GetOkExists("readonly_replicas"); ok {
		modifyDBInstanceSpecReq["ReadonlyReplicas"] = strconv.Itoa(v.(int))
	}

	if v, ok := d.GetOk("effective_time"); ok {
		modifyDBInstanceSpecReq["EffectiveTime"] = v
	}

	if v, ok := d.GetOk("order_type"); ok {
		modifyDBInstanceSpecReq["OrderType"] = v.(string)
	}

	if update {
		action := "ModifyDBInstanceSpec"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyDBInstanceSpecReq, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Task.Conflict", "OperationDenied.DBInstanceStatus"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceSpecReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{"order_wait_for_produce"}, []string{"all_completed"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, ddsService.RdsMongodbDBInstanceOrderStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}

		stateConf = helper.BuildStateConf([]string{"DBInstanceClassChanging", "DBInstanceNetTypeChanging", "NodeCreating"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	modifyDBInstanceDiskTypeReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("storage_type") {
		update = true
	}
	if v, ok := d.GetOk("storage_type"); ok {
		modifyDBInstanceDiskTypeReq["DbInstanceStorageType"] = v
	}

	if !d.IsNewResource() && d.HasChange("provisioned_iops") {
		update = true

		if v, ok := d.GetOkExists("provisioned_iops"); ok {
			modifyDBInstanceDiskTypeReq["ProvisionedIops"] = v
		}
	}

	if update {
		action := "ModifyDBInstanceDiskType"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyDBInstanceDiskTypeReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceDiskTypeReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	migrateAvailableZoneReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
		"Vswitch":      d.Get("vswitch_id").(string),
		"ZoneId":       d.Get("zone_id").(string),
	}

	if !d.IsNewResource() && d.HasChange("secondary_zone_id") {
		update = true
	}
	if v, ok := d.GetOk("secondary_zone_id"); ok {
		migrateAvailableZoneReq["SecondaryZoneId"] = v
	}

	if !d.IsNewResource() && d.HasChange("hidden_zone_id") {
		update = true
	}
	if v, ok := d.GetOk("hidden_zone_id"); ok {
		migrateAvailableZoneReq["HiddenZoneId"] = v
	}

	if update {
		action := "MigrateAvailableZone"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, migrateAvailableZoneReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, migrateAvailableZoneReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	modifySecurityGroupConfigurationReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if d.HasChange("security_group_id") {
		update = true
	}
	if v, ok := d.GetOk("security_group_id"); ok {
		modifySecurityGroupConfigurationReq["SecurityGroupId"] = v.(string)
	}

	if update {
		action := "ModifySecurityGroupConfiguration"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifySecurityGroupConfigurationReq, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InstanceStatusInvalid", "OperationDenied.DBInstanceStatus"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifySecurityGroupConfigurationReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	update = false
	modifyDBInstanceDescriptionReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("name") {
		update = true
	}
	if v, ok := d.GetOk("name"); ok {
		modifyDBInstanceDescriptionReq["DBInstanceDescription"] = v
	}

	if update {
		action := "ModifyDBInstanceDescription"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyDBInstanceDescriptionReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceDescriptionReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	update = false
	modifyResourceGroupReq := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		modifyResourceGroupReq["ResourceGroupId"] = v
	}

	if update {
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}

		action := "ModifyResourceGroup"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyResourceGroupReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyResourceGroupReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	update = false
	modifyInstanceAutoRenewalAttributeReq := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("auto_renew") {
		update = true
	}
	if v, ok := d.GetOkExists("auto_renew"); ok {
		modifyInstanceAutoRenewalAttributeReq["AutoRenew"] = strconv.FormatBool(v.(bool))
	}

	autoRenewalAttribute, err := ddsService.DescribeMongoDBAutoRenewalAttribute(d.Id(), "replicate")
	if err != nil {
		return errs.WrapError(err)
	}

	v, ok := d.GetOkExists("auto_renew_duration")
	if fmt.Sprint(autoRenewalAttribute["Duration"]) != fmt.Sprint(v) && ok {
		update = true
	}
	autoRenew, formatErr := convert.FormatBool(modifyInstanceAutoRenewalAttributeReq["AutoRenew"])
	if formatErr != nil {
		return formatErr
	}
	if autoRenew {
		modifyInstanceAutoRenewalAttributeReq["Duration"] = fmt.Sprint(v)
	}

	if update {
		action := "ModifyInstanceAutoRenewalAttribute"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyInstanceAutoRenewalAttributeReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceDiskTypeReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && (d.HasChange("instance_charge_type") && d.Get("instance_charge_type").(string) == "PrePaid") {
		action := "TransformToPrePaid"

		transformToPrePaidReq := map[string]interface{}{
			"InstanceId": d.Id(),
		}

		transformToPrePaidReq["AutoPay"] = requests.NewBoolean(true)
		transformToPrePaidReq["Period"] = requests.NewInteger(d.Get("period").(int))

		if v, ok := d.GetOkExists("auto_renew"); ok {
			transformToPrePaidReq["AutoRenew"] = strconv.FormatBool(v.(bool))
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, transformToPrePaidReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, transformToPrePaidReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		// wait instance status is running after modifying
		stateConf := helper.BuildStateConf([]string{"DBInstanceClassChanging", "DBInstanceNetTypeChanging"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 0, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("security_ip_list") {
		ipList := convert.ExpandStringList(d.Get("security_ip_list").(*schema.Set).List())
		ipstr := strings.Join(ipList[:], helper.CommaSeparated)
		// default disable connect from outside
		if ipstr == "" {
			ipstr = LOCAL_HOST_IP
		}

		if err := ddsService.ModifyMongoDBSecurityIps(d, ipstr); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("security_ip_groups") {
		oraw, nraw := d.GetChange("security_ip_groups")
		remove := oraw.(*schema.Set).Difference(nraw.(*schema.Set)).List()
		create := nraw.(*schema.Set).Difference(oraw.(*schema.Set)).List()
		if len(remove) > 0 {
			for _, whiteList := range remove {
				whiteListArg := whiteList.(map[string]interface{})
				if err := ddsService.ModifyMongoDBSecurityIpsGroup(d,
					whiteListArg["security_ip_group_name"].(string),
					whiteListArg["security_ip_group_attribute"].(string),
					whiteListArg["security_ip_list"].(string),
					"Delete"); err != nil {
					return errs.WrapError(err)
				}
			}
		}
		if len(create) > 0 {
			for _, whiteList := range create {
				whiteListArg := whiteList.(map[string]interface{})
				if err := ddsService.ModifyMongoDBSecurityIpsGroup(d,
					whiteListArg["security_ip_group_name"].(string),
					whiteListArg["security_ip_group_attribute"].(string),
					whiteListArg["security_ip_list"].(string),
					"Append"); err != nil {
					return errs.WrapError(err)
				}
			}
		}
	}

	if !d.IsNewResource() && (d.HasChange("account_password") || d.HasChange("kms_encrypted_password") || d.HasChange("account_password_wo_version")) {
		var accountPassword string
		if accountPassword = d.Get("account_password").(string); accountPassword != "" {
		} else if kmsPassword := d.Get("kms_encrypted_password").(string); kmsPassword != "" {
			kmsService := KmsService{meta.(*tfclient.AliyunClient)}
			decryptResp, err := kmsService.Decrypt(kmsPassword, d.Get("kms_encryption_context").(map[string]interface{}))
			if err != nil {
				return errs.WrapError(err)
			}

			accountPassword = decryptResp
		}

		if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("account_password_wo"), cty.String); err != nil {
			return errs.WrapError(err)
		} else if !woValue.IsNull() {
			accountPassword = woValue.AsString()
		}

		err := ddsService.ResetAccountPassword(d, accountPassword, "instance")
		if err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("backup_time") || d.HasChange("backup_period") || d.HasChange("backup_retention_period") || d.HasChange("backup_retention_policy_on_cluster_deletion") || d.HasChange("enable_backup_log") || d.HasChange("log_backup_retention_period") || d.HasChange("snapshot_backup_type") || d.HasChange("backup_interval") {
		if err := ddsService.ModifyMongoDBBackupPolicy(d); err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	modifyDBInstanceSSLReq := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if d.HasChange("ssl_action") {
		update = true
	}
	if v, ok := d.GetOk("ssl_action"); ok {
		modifyDBInstanceSSLReq["SSLAction"] = v
	}

	if d.HasChange("force_encryption") {
		update = true

		if v, ok := d.GetOk("force_encryption"); ok {
			modifyDBInstanceSSLReq["ForceEncryption"] = v
		}
	}

	var previousSSLExpiry string
	if update {
		// SSLStatus stays "Open" across a certificate update, so capture the
		// current expiry to observe the new certificate being issued (F-02).
		// Only read it here, right before the SSL change is sent, so updates
		// that do not touch SSL never call DescribeDBInstanceSSL.
		if v, ok := modifyDBInstanceSSLReq["SSLAction"]; ok && fmt.Sprint(v) == "Update" {
			if object, err := ddsService.DescribeDBInstanceSSL(d.Id()); err == nil {
				// Only a real non-empty string is a usable baseline; a missing
				// field stays "" so the waiter treats it as unknown.
				if expiry, ok := object["SSLExpiredTime"].(string); ok {
					previousSSLExpiry = expiry
				}
			} else if !errs.IsExpectedErrors(err, []string{"StorageTypeOrInstanceTypeNotSupported", "SingleNodeNotSupport"}) {
				return errs.WrapError(err)
			}
		}

		action := "ModifyDBInstanceSSL"

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyDBInstanceSSLReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceSSLReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{"SSLModifying"}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 0, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}

		if sslAction, ok := modifyDBInstanceSSLReq["SSLAction"]; ok {
			if fmt.Sprint(sslAction) == "Update" {
				// The "Open" target is already satisfied before the action,
				// so wait for the expiry to move off the captured value
				// instead of polling for the status.
				sslStateConf := helper.BuildStateConf([]string{}, []string{"Renewed"}, d.Timeout(schema.TimeoutUpdate), 0, ddsService.RdsMongodbSSLExpiryStateRefreshFunc(d.Id(), previousSSLExpiry))
				if _, err := sslStateConf.WaitForState(); err != nil {
					return errs.WrapError(err)
				}
			} else {
				target := []string{"Open"}
				if fmt.Sprint(sslAction) == "Close" {
					target = []string{"Closed"}
				}
				sslStateConf := helper.BuildStateConf([]string{}, target, d.Timeout(schema.TimeoutUpdate), 0, ddsService.RdsMongodbSSLStatusStateRefreshFunc(d.Id()))
				if _, err := sslStateConf.WaitForState(); err != nil {
					return errs.WrapError(err)
				}
			}
		}
	}

	if d.HasChange("maintain_start_time") || d.HasChange("maintain_end_time") {
		action := "ModifyDBInstanceMaintainTime"

		modifyDBInstanceMaintainTimeReq := map[string]interface{}{
			"DBInstanceId": d.Id(),
		}

		if v, ok := d.GetOk("maintain_start_time"); ok {
			modifyDBInstanceMaintainTimeReq["MaintainStartTime"] = v
		}

		if v, ok := d.GetOk("maintain_end_time"); ok {
			modifyDBInstanceMaintainTimeReq["MaintainEndTime"] = v
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyDBInstanceMaintainTimeReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceMaintainTimeReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("tde_status") || d.HasChange("encryptor_name") || d.HasChange("encryption_key") {
		action := "ModifyDBInstanceTDE"

		modifyDBInstanceTDEReq := map[string]interface{}{
			"DBInstanceId": d.Id(),
		}

		if d.HasChange("tde_status") {

			if v, ok := d.GetOk("tde_status"); ok {
				modifyDBInstanceTDEReq["TDEStatus"] = v
			}
		}

		if d.HasChange("encryptor_name") {

			if v, ok := d.GetOk("encryptor_name"); ok {
				modifyDBInstanceTDEReq["EncryptorName"] = v
			}
		}

		if d.HasChange("encryption_key") {

			if v, ok := d.GetOk("encryption_key"); ok {
				modifyDBInstanceTDEReq["EncryptionKey"] = v
			}
		}

		if d.HasChange("role_arn") {

			if v, ok := d.GetOk("role_arn"); ok {
				modifyDBInstanceTDEReq["RoleARN"] = v
			}
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyDBInstanceTDEReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceTDEReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("db_instance_release_protection") {
		action := "ModifyDBInstanceAttribute"

		modifyDBInstanceAttributeReq := map[string]interface{}{
			"DBInstanceId": d.Id(),
		}

		if v, ok := d.GetOkExists("db_instance_release_protection"); ok {
			modifyDBInstanceAttributeReq["DBInstanceReleaseProtection"] = v
		}

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyDBInstanceAttributeReq, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyDBInstanceAttributeReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 1*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}
	}

	update = false
	modifyGlobalSecurityIPGroupRelationReq := map[string]interface{}{
		"RegionId":    client.RegionId,
		"DBClusterId": d.Id(),
	}

	if d.HasChange("global_security_group_list") {
		update = true
	}
	if v, ok := d.GetOk("global_security_group_list"); ok {
		globalSecurityGroupList := v.(*schema.Set).List()

		modifyGlobalSecurityIPGroupRelationReq["GlobalSecurityGroupId"] = convert.ConvertListToCommaSeparate(globalSecurityGroupList)
	}

	if update {
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{"Deleting"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapError(err)
		}

		action := "ModifyGlobalSecurityIPGroupRelation"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Dds", "2015-12-01", action, nil, modifyGlobalSecurityIPGroupRelationReq, true)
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

	if err := ddsService.setInstanceTags(d); err != nil {
		return errs.WrapError(err)
	}

	if d.HasChange("parameters") {
		if err := ddsService.ModifyParameters(d, "parameters"); err != nil {
			return errs.WrapError(err)
		}
	}

	d.Partial(false)

	return resourceAliCloudMongoDBInstanceRead(d, meta)
}

func resourceAliCloudMongoDBInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ctx := context.Background()
	ddsService := NewMongoDBService(client)
	action := "DeleteDBInstance"
	var response map[string]interface{}

	var err error

	object, err := ddsService.DescribeMongoDBInstance(d.Id())
	if err != nil {
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
			return nil
		}
		return errs.WrapError(err)
	}

	if fmt.Sprint(object["ChargeType"]) == "PrePaid" {
		if !d.Get("force_delete").(bool) {
			return errs.WrapError(errs.Error("'PrePaid' instance cannot be destroyed: set 'force_delete' to true to convert it to 'PostPaid' before deletion, or unsubscribe it in the console or wait for it to expire. To remove it from the state only, run 'terraform state rm'."))
		}
		// DeleteDBInstance rejects an instance with release protection enabled, so refuse to
		// perform the irreversible charge type conversion before it.
		if fmt.Sprint(object["DBInstanceReleaseProtection"]) == "true" {
			return errs.WrapError(errs.Error("'PrePaid' instance cannot be converted and destroyed while release protection is enabled: set 'db_instance_release_protection' to false and run 'terraform apply' before destroying it, or unsubscribe it in the console or wait for it to expire. To remove it from the state only, run 'terraform state rm'."))
		}
		// Conversion, confirmation, and deletion share a single delete budget; the regular PostPaid path keeps its original timeout semantics.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d.Timeout(schema.TimeoutDelete))
		defer cancel()
		err = transformMongoDBInstanceChargeTypeForDelete(ctx, d, meta)
		if err != nil {
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
				// A NotFound error from the conversion API does not prove that the instance itself is gone.
				confirmation := helper.BuildStateConf(nil, []string{"exists"}, d.Timeout(schema.TimeoutDelete), 0, func() (interface{}, string, error) {
					if ctx.Err() != nil {
						return nil, "", ctx.Err()
					}
					object, describeErr := ddsService.DescribeMongoDBInstance(d.Id())
					if describeErr != nil {
						return nil, "", describeErr
					}
					return object, "exists", nil
				})
				_, describeErr := confirmation.WaitForStateContext(ctx)
				if errs.NotFoundError(describeErr) || errs.IsExpectedErrors(describeErr, []string{"InvalidDBInstanceId.NotFound"}) {
					return nil
				}
			}
			if ctx.Err() != nil {
				return errs.WrapErrorf(err, "failed to convert the 'PrePaid' instance to 'PostPaid' within the delete budget (%v); the instance may have been converted, please run 'terraform destroy' again", ctx.Err())
			}
			return errs.WrapError(err)
		}
	}

	request := map[string]interface{}{
		"DBInstanceId": d.Id(),
		"ClientToken":  helper.BuildClientToken("DeleteDBInstance"),
	}
	// Keep both the transient infrastructure and the generic 5xx budgets bounded (R5.8):
	// the default write policy retries transient infra errors 3 times and generic 5xx
	// errors once, and message-class "code: 5xx" errors already classify as generic 5xx.
	_, err = helper.RetryWithPolicy(ctx, client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), helper.DefaultWritePolicy().WithExtraCodes("OperationDenied.DBInstanceStatus"), func() (map[string]interface{}, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		response, err = client.RpcPost("Dds", "2015-12-01", action, nil, request, false)
		if err != nil {
			return nil, err
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) || errs.NotFoundError(err) {
			return nil
		}
		if ctx.Err() != nil {
			return errs.WrapErrorf(err, "failed to delete the instance within the delete budget after converting it to 'PostPaid' (%v); please run 'terraform destroy' again", ctx.Err())
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{"Creating", "Deleting"}, []string{}, d.Timeout(schema.TimeoutDelete), 1*time.Minute, ddsService.RdsMongodbDBInstanceStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

// transformMongoDBInstanceChargeTypeForDelete converts a 'PrePaid' instance to
// 'PostPaid' so that the subsequent DeleteDBInstance can actually release it.
func transformMongoDBInstanceChargeTypeForDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ddsService := NewMongoDBService(client)
	action := "TransformInstanceChargeType"
	request := map[string]interface{}{
		"InstanceId": d.Id(),
		"ChargeType": "PostPaid",
	}
	// Retry the transient business codes returned while the instance is still
	// transitioning (e.g. NodeCreating, DBInstanceClassChanging).
	policy := helper.DefaultWritePolicy().WithExtraCodes("InsufficientBalance", "ResourceNotAvailable", "Task.Conflict", "OperationDenied.DBInstanceStatus")
	_, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), policy, func() (map[string]interface{}, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		response, err := client.RpcPost("Dds", "2015-12-01", action, nil, request, false)
		if err != nil {
			return nil, err
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	// The billing method conversion is order-driven: DescribeDBInstanceAttribute may keep
	// reporting the previous ChargeType until the conversion order takes effect, so also wait
	// until the new value is actually applied before deleting the instance.
	stateConf := helper.BuildStateConf([]string{}, []string{"PostPaid"}, d.Timeout(schema.TimeoutDelete), 30*time.Second, func() (interface{}, string, error) {
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		object, err := ddsService.DescribeMongoDBInstance(d.Id())
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		status := fmt.Sprint(object["DBInstanceStatus"])
		chargeType := fmt.Sprint(object["ChargeType"])
		if status == "Running" && chargeType == "PostPaid" {
			return object, "PostPaid", nil
		}
		return object, fmt.Sprintf("%s/%s", status, chargeType), nil
	})
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func convertMongoDBInstanceStorageTypeResponse(source string) string {
	switch source {
	case "cloud_essd":
		return "cloud_essd1"
	}

	return source
}
