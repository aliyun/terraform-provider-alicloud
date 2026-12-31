package gpdb

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceDbInstanceCreate,
		Read:   resourceDbInstanceRead,
		Update: resourceDbInstanceUpdate,
		Delete: resourceDbInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(60 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, v interface{}) error {
			backupId := diff.Get("backup_id").(string)
			srcDbInstanceName := diff.Get("src_db_instance_name").(string)
			if (backupId == "") != (srcDbInstanceName == "") {
				return fmt.Errorf("`backup_id` and `src_db_instance_name` must be set together (both set or both empty); the GPDB CreateDBInstance API requires BackupId and SrcDbInstanceName to be null or not null at the same time")
			}
			if diff.Id() != "" && diff.HasChange("payment_type") {
				_, newPaymentType := diff.GetChange("payment_type")
				if fmt.Sprint(newPaymentType) == "Subscription" {
					if diff.Get("period").(string) == "" || diff.Get("used_time").(string) == "" {
						return fmt.Errorf("`period` and `used_time` must be set when `payment_type` is modified to `Subscription`; the GPDB ModifyDBInstancePayType API requires Period and UsedTime for converting an instance to the prepaid billing method")
					}
				}
			}
			return nil
		},
		Schema: map[string]*schema.Schema{
			"engine": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"engine_version": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"minor_version": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"effective_time": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Immediate", "MaintainTime"}, false),
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"db_instance_mode": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"db_instance_class": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"db_instance_category": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Basic", "HighAvailability"}, false),
			},
			"instance_spec": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"storage_size": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"resource_management_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"resourceGroup", "resourceQueue"}, false),
			},
			"instance_network_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"VPC"}, false),
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"zone_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ConflictsWith: []string{"availability_zone"},
			},
			"instance_group_count": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"payment_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'Subscription' instance. When set to true, the instance is converted to 'PayAsYouGo' before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a Subscription instance.",
			},
			"period": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Month", "Year"}, false),
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"master_cu": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{2, 4, 8, 16, 32}),
			},
			"seg_node_num": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(2, 512),
			},
			"seg_storage_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"seg_disk_performance_level": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"pl0", "pl1", "pl2"}, false),
			},
			"create_sample_data": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"ssl_enabled": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"sql_collector_status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Enabled", "Disabled"}, false),
			},
			"encryption_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"CloudDisk"}, false),
			},
			"encryption_key": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"vector_configuration_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"enabled", "disabled"}, false),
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
			"serverless_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Manual", "Auto"}, false),
			},
			"serverless_resource": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"cache_storage_size": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"prod_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"data_share_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"opened", "closed"}, false),
			},
			"used_time": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"ip_whitelist": {
				Type:          schema.TypeList,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"security_ip_list"},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ip_group_attribute": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						// On SDK v1 an Optional+Computed nested name is filled from the old
						// element at the same index, so a group that drops its name would
						// inherit the previous group's name and the update would target the
						// wrong array. A Default resolves the anonymous form position-
						// independently at diff time.
						"ip_group_name": {
							Type:     schema.TypeString,
							Optional: true,
							Default:  "default",
						},
						"security_ip_list": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
								if old != "" && new != "" && old != new {
									oldParts := strings.Split(old, ",")
									sort.Strings(oldParts)
									newParts := strings.Split(new, ",")
									sort.Strings(newParts)
									return reflect.DeepEqual(newParts, oldParts)
								}
								return false
							},
						},
					},
				},
			},
			"parameters": {
				Type:     schema.TypeSet,
				Set:      parameterToHash,
				Optional: true,
				Computed: true,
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
						"default_value": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"is_changeable_config": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"force_restart_instance": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"optional_range": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"parameter_description": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"security_ip_list": {
				Type:          schema.TypeSet,
				Elem:          &schema.Schema{Type: schema.TypeString},
				Optional:      true,
				ConflictsWith: []string{"ip_whitelist"},
				Deprecated:    "Field 'security_ip_list' has been deprecated from version 1.187.0. Use 'ip_whitelist' instead.",
			},
			"instance_charge_type": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ValidateFunc:  validators.StringInSlice([]string{"Prepaid", "Postpaid"}, false),
				ConflictsWith: []string{"payment_type"},
				Deprecated:    "Field `instance_charge_type` has been deprecated from version 1.187.0. Use `payment_type` instead.",
			},
			"availability_zone": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ConflictsWith: []string{"zone_id"},
				Deprecated:    "Field 'availability_zone' has been deprecated from version 1.187.0. Use 'zone_id' instead.",
			},
			"master_node_num": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{1, 2}),
				Deprecated:   "Field `master_node_num` has been deprecated from provider version 1.213.0.",
			},
			"private_ip_address": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field `private_ip_address` has been deprecated from provider version 1.213.0.",
			},
			"connection_string": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"port": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"backup_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"src_db_instance_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Running", "Stopped"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					// The status returned by the API uses a different vocabulary than
					// the configurable status: a paused instance is exposed as STOPPED
					// (or STOPPING while being paused) and a running instance is
					// exposed as Running (or STARTING while being resumed).
					if new == "Stopped" && (old == "STOPPED" || old == "STOPPING") {
						return true
					}
					if new == "Running" && (old == "Running" || old == "STARTING") {
						return true
					}
					return false
				},
			},
		},
	}
}

func resourceDbInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	gpdbService := NewService(client)
	var response map[string]interface{}
	action := "CreateDBInstance"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken("CreateDBInstance")
	request["Engine"] = d.Get("engine")
	request["EngineVersion"] = d.Get("engine_version")
	request["VSwitchId"] = d.Get("vswitch_id")
	request["DBInstanceMode"] = d.Get("db_instance_mode")
	request["SecurityIPList"] = LOCAL_HOST_IP

	if v, ok := d.GetOk("db_instance_class"); ok {
		request["DBInstanceClass"] = v
	}

	if v, ok := d.GetOk("db_instance_category"); ok {
		request["DBInstanceCategory"] = v
	}

	if v, ok := d.GetOk("instance_spec"); ok {
		request["InstanceSpec"] = v
	}

	if v, ok := d.GetOk("storage_size"); ok {
		request["StorageSize"] = v
	}

	if v, ok := d.GetOk("instance_network_type"); ok {
		request["InstanceNetworkType"] = v
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		request["VPCId"] = v
	}

	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	} else if v, ok := d.GetOk("availability_zone"); ok {
		request["ZoneId"] = v
	}

	if v, ok := d.GetOk("instance_group_count"); ok {
		request["DBInstanceGroupCount"] = v
	}

	if v, ok := d.GetOk("payment_type"); ok {
		request["PayType"] = convertDbInstancePaymentTypeRequest(v.(string))
	} else if v, ok := d.GetOk("instance_charge_type"); ok {
		request["PayType"] = v
	}

	if v, ok := d.GetOk("period"); ok {
		request["Period"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("master_cu"); ok {
		request["MasterCU"] = v
	}

	if v, ok := d.GetOk("seg_node_num"); ok {
		request["SegNodeNum"] = v
	}

	if v, ok := d.GetOk("seg_storage_type"); ok {
		request["SegStorageType"] = v
	}

	if v, ok := d.GetOk("seg_disk_performance_level"); ok {
		request["SegDiskPerformanceLevel"] = v
	}

	if v, ok := d.GetOkExists("create_sample_data"); ok {
		request["CreateSampleData"] = v
	}

	if v, ok := d.GetOk("encryption_type"); ok {
		request["EncryptionType"] = v
	}

	if v, ok := d.GetOk("encryption_key"); ok {
		request["EncryptionKey"] = v
	}

	if v, ok := d.GetOk("backup_id"); ok {
		request["BackupId"] = v
	}

	if v, ok := d.GetOk("src_db_instance_name"); ok {
		request["SrcDbInstanceName"] = v
	}

	if v, ok := d.GetOk("vector_configuration_status"); ok {
		request["VectorConfigurationStatus"] = v
	}

	if v, ok := d.GetOk("serverless_mode"); ok {
		request["ServerlessMode"] = v
	}

	if v, ok := d.GetOk("serverless_resource"); ok {
		request["ServerlessResource"] = v
	}

	if v, ok := d.GetOk("cache_storage_size"); ok {
		request["CacheStorageSize"] = strconv.Itoa(v.(int))
	}

	if v, ok := d.GetOk("prod_type"); ok {
		request["ProdType"] = v
	}

	if v, ok := d.GetOk("used_time"); ok {
		request["UsedTime"] = v
	}

	if v, ok := d.GetOk("description"); ok {
		request["DBInstanceDescription"] = v
	}

	if request["VpcId"] == nil && request["VSwitchId"] != nil {
		vsw, err := describeVSwitchWithTeadsl(client, request["VSwitchId"].(string))
		if err != nil {
			return errs.WrapError(err)
		}
		if v, ok := request["VPCId"].(string); !ok || v == "" {
			request["VPCId"] = vsw["VpcId"]
		}
	}

	if v, ok := d.GetOk("security_ip_list"); ok {
		if len(v.(*schema.Set).List()) > 0 {
			request["SecurityIpList"] = strings.Join(convert.ExpandStringList(v.(*schema.Set).List())[:], helper.CommaSeparated)
		}
	}

	if v, ok := d.GetOk("master_node_num"); ok {
		request["MasterNodeNum"] = v
	}

	if v, ok := d.GetOk("private_ip_address"); ok {
		request["PrivateIpAddress"] = v
	}

	if v, ok := d.GetOkExists("ssl_enabled"); ok {
		request["EnableSSL"] = convertDbInstanceSSLEnabledRequest(v)
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_gpdb_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["DBInstanceId"]))

	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	if v, ok := d.GetOkExists("ssl_enabled"); ok {
		sslEnabledStateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(v)}, d.Timeout(schema.TimeoutCreate), 5*time.Second, gpdbService.DBInstanceSSLStateRefreshFunc(d, []string{}))
		if _, err := sslEnabledStateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	// A new instance is always created in the running state, so pause it
	// afterwards when status is set to Stopped.
	if v, ok := d.GetOk("status"); ok && fmt.Sprint(v) == "Stopped" {
		if err := gpdbDbInstancePauseOrResume(client, gpdbService, d.Id(), "Stopped", d.Timeout(schema.TimeoutCreate)); err != nil {
			return err
		}
	}

	return resourceDbInstanceUpdate(d, meta)
}

func resourceDbInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	gpdbService := NewService(client)
	object, err := gpdbService.DescribeDbInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_gpdb_db_instance gpdbService.DescribeGpdbDbInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("engine", object["Engine"])
	d.Set("engine_version", object["EngineVersion"])
	if v, ok := object["MinorVersion"]; ok && fmt.Sprint(v) != "" {
		d.Set("minor_version", v)
	}
	d.Set("vswitch_id", object["VSwitchId"])
	d.Set("db_instance_mode", object["DBInstanceMode"])
	d.Set("db_instance_category", object["DBInstanceCategory"])
	// instance_spec is Computed: for ServerlessPro the API returns a server-side
	// placeholder (e.g. "1C8G") that is not user-configurable; sizing is driven
	// by serverless_resource and cache_storage_size. Reading it back unconditionally
	// keeps state in sync with the API without producing a spurious diff.
	d.Set("instance_spec", object["InstanceSpec"])
	d.Set("instance_network_type", object["InstanceNetworkType"])
	d.Set("vpc_id", object["VpcId"])
	d.Set("zone_id", object["ZoneId"])
	d.Set("availability_zone", object["ZoneId"])
	d.Set("payment_type", convertDbInstancePaymentTypeResponse(object["PayType"]))
	d.Set("instance_charge_type", object["PayType"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	master_cuVal, err := convert.FormatInt(object["MasterCU"])
	if err != nil {
		return err
	}
	d.Set("master_cu", master_cuVal)
	seg_node_numVal, err := convert.FormatInt(object["SegNodeNum"])
	if err != nil {
		return err
	}
	d.Set("seg_node_num", seg_node_numVal)
	d.Set("seg_storage_type", object["StorageType"])
	d.Set("seg_disk_performance_level", convertDbInstanceSegDiskPerformanceLevelResponse(object["SegDiskPerformanceLevel"]))
	d.Set("encryption_type", object["EncryptionType"])
	d.Set("encryption_key", object["EncryptionKey"])
	d.Set("vector_configuration_status", object["VectorConfigurationStatus"])
	d.Set("maintain_start_time", object["MaintainStartTime"])
	d.Set("maintain_end_time", object["MaintainEndTime"])
	d.Set("serverless_mode", object["ServerlessMode"])
	if v, ok := object["ServerlessResource"]; ok && v != nil && fmt.Sprint(v) != "" && fmt.Sprint(v) != "0" {
		serverless_resourceVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("serverless_resource", serverless_resourceVal)
	}
	if v, ok := object["CacheStorageSize"]; ok && v != nil && fmt.Sprint(v) != "" && fmt.Sprint(v) != "0" {
		cache_storage_sizeVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("cache_storage_size", cache_storage_sizeVal)
	}
	d.Set("prod_type", object["ProdType"])
	d.Set("description", object["DBInstanceDescription"])
	d.Set("connection_string", object["ConnectionString"])
	d.Set("port", object["Port"])
	master_node_numVal, err := convert.FormatInt(object["MasterNodeNum"])
	if err != nil {
		return err
	}
	d.Set("master_node_num", master_node_numVal)
	d.Set("status", object["DBInstanceStatus"])

	if v, ok := object["SegmentCounts"]; ok && fmt.Sprint(v) != "0" {
		node_numVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("node_num", node_numVal)
	}

	if v, ok := object["StorageSize"]; ok && fmt.Sprint(v) != "0" {
		storage_sizeVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("storage_size", storage_sizeVal)
	}

	if v, ok := object["Tags"].(map[string]interface{}); ok {
		d.Set("tags", tags.TagsToMap(v["Tag"]))
	}

	describeDBInstanceIPArrayListObject, err := gpdbService.DescribeDBInstanceIPArrayList(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if iPWhitelistMap, ok := describeDBInstanceIPArrayListObject["Items"].(map[string]interface{}); ok && iPWhitelistMap != nil {
		if dBInstanceIPArrayList, ok := iPWhitelistMap["DBInstanceIPArray"]; ok && dBInstanceIPArrayList != nil {
			iPWhitelistMaps := make([]map[string]interface{}, 0)
			for _, dBInstanceIPArrayListItem := range dBInstanceIPArrayList.([]interface{}) {
				if dBInstanceIPArrayListItemMap, ok := dBInstanceIPArrayListItem.(map[string]interface{}); ok {
					if dBInstanceIPArrayListItem.(map[string]interface{})["DBInstanceIPArrayAttribute"] == "hidden" {
						continue
					}
					dBInstanceIPArrayListMap := map[string]interface{}{}
					dBInstanceIPArrayListMap["ip_group_attribute"] = dBInstanceIPArrayListItemMap["DBInstanceIPArrayAttribute"]
					dBInstanceIPArrayListMap["ip_group_name"] = dBInstanceIPArrayListItemMap["DBInstanceIPArrayName"]
					dBInstanceIPArrayListMap["security_ip_list"] = dBInstanceIPArrayListItemMap["SecurityIPList"]
					iPWhitelistMaps = append(iPWhitelistMaps, dBInstanceIPArrayListMap)
				}
			}
			// The GPDB whitelist APIs address groups by name but do not list them
			// in the configured order, so the raw API order would make a pure
			// reorder produce a permanent plan diff. Normalize the remote groups
			// to the order of the pending configuration (apply-time read) or the
			// prior state (refresh-time read); the value is still the pre-Set
			// ResourceData value here.
			iPWhitelistMaps = normalizeIPWhitelistOrder(d.Get("ip_whitelist"), iPWhitelistMaps)
			d.Set("ip_whitelist", iPWhitelistMaps)
		}
	}

	describeDBInstanceSSLObject, err := gpdbService.DescribeDBInstanceSSL(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	if v, ok := describeDBInstanceSSLObject["SSLEnabled"]; ok && strconv.FormatBool(v.(bool)) != "" {
		d.Set("ssl_enabled", convertDbInstanceSSLEnabledResponse(v))
	}

	resourceManagementModeObject, err := gpdbService.DescribeDBResourceManagementMode(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	if v, ok := resourceManagementModeObject["ResourceManagementMode"]; ok {
		d.Set("resource_management_mode", v)
	}

	dataShareStatusObject, err := gpdbService.DescribeDbInstanceDataShareStatus(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	if dataShareStatus, ok := dataShareStatusObject["DataShareStatus"]; ok {
		d.Set("data_share_status", dataShareStatus)
	}

	// DescribeParameters returns the full server-side parameter set, while the
	// user typically declares only a subset of parameters in the configuration.
	// Writing the full set back into state makes a config that declares a subset
	// produce a permanent non-empty plan. Only refresh the parameters the user
	// has actually declared, so state stays aligned with the configuration.
	if documented, ok := d.GetOk("parameters"); ok {
		parameterObject, err := gpdbService.DescribeParameters(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		if parameterList, ok := parameterObject["Parameters"].([]interface{}); ok && parameterList != nil {
			apiParameters := make(map[string]map[string]interface{})
			for _, parameterListItem := range parameterList {
				if parameterListValueItemMap, ok := parameterListItem.(map[string]interface{}); ok {
					name := fmt.Sprint(parameterListValueItemMap["ParameterName"])
					apiParameters[name] = map[string]interface{}{
						"name":                   parameterListValueItemMap["ParameterName"],
						"value":                  parameterListValueItemMap["CurrentValue"],
						"default_value":          parameterListValueItemMap["ParameterValue"],
						"is_changeable_config":   parameterListValueItemMap["IsChangeableConfig"],
						"force_restart_instance": parameterListValueItemMap["ForceRestartInstance"],
						"optional_range":         parameterListValueItemMap["OptionalRange"],
						"parameter_description":  parameterListValueItemMap["ParameterDescription"],
					}
				}
			}
			parameterListMaps := make([]map[string]interface{}, 0)
			for _, parameter := range documented.(*schema.Set).List() {
				name := fmt.Sprint(parameter.(map[string]interface{})["name"])
				if apiParameter, ok := apiParameters[name]; ok {
					parameterListMaps = append(parameterListMaps, apiParameter)
				}
			}
			d.Set("parameters", parameterListMaps)
		}
	}

	return nil
}

func resourceDbInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	gpdbService := NewService(client)
	var err error
	var response map[string]interface{}
	request := make(map[string]interface{})
	d.Partial(true)

	// When effective_time is MaintainTime, the upgrade task is scheduled into the
	// maintenance window and the instance keeps reporting the previous values until
	// the task runs, so the value-convergence waits in the upgrade blocks below
	// would time out and must be skipped.
	deferUpgrade := d.Get("effective_time").(string) == "MaintainTime"

	if d.HasChange("tags") {
		if err := gpdbService.SetResourceTags(d, "ALIYUN::GPDB::INSTANCE"); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("payment_type") {
		_, newPaymentType := d.GetChange("payment_type")
		request = map[string]interface{}{
			"RegionId":     client.RegionId,
			"DBInstanceId": d.Id(),
			"PayType":      convertDbInstancePaymentTypeRequest(newPaymentType.(string)),
		}
		if newPaymentType.(string) == "Subscription" {
			period := ""
			if v, ok := d.GetOk("period"); ok {
				period = v.(string)
			}
			usedTime := ""
			if v, ok := d.GetOk("used_time"); ok {
				usedTime = v.(string)
			}
			if period == "" {
				return fmt.Errorf("`period` must be set when `payment_type` is modified to `Subscription`; the GPDB ModifyDBInstancePayType API requires Period (valid values: `Month`, `Year`) for converting an instance to the prepaid billing method")
			}
			if usedTime == "" {
				return fmt.Errorf("`used_time` must be set when `payment_type` is modified to `Subscription`; the GPDB ModifyDBInstancePayType API requires UsedTime (1 to 9 when `period` is `Month`, 1 to 3 when `period` is `Year`) for converting an instance to the prepaid billing method")
			}
			usedTimeInt, err := strconv.Atoi(usedTime)
			if err != nil {
				return fmt.Errorf("`used_time` must be an integer string when `payment_type` is modified to `Subscription`, got %q", usedTime)
			}
			if (period == "Month" && (usedTimeInt < 1 || usedTimeInt > 9)) || (period == "Year" && (usedTimeInt < 1 || usedTimeInt > 3)) {
				return fmt.Errorf("`used_time` %q is invalid: when `period` is `Month`, `used_time` must be between 1 and 9, and when `period` is `Year`, `used_time` must be between 1 and 3", usedTime)
			}
			// The ModifyDBInstancePayType API only requires Period and UsedTime when
			// converting an instance to the prepaid billing method; they must not be
			// sent when converting back to PayAsYouGo.
			request["Period"] = period
			request["UsedTime"] = usedTime
		}
		action := "ModifyDBInstancePayType"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		// The billing method conversion is order-driven: DescribeDBInstanceAttribute may keep
		// reporting the previous PayType until the conversion order takes effect, so also wait
		// until the new value is actually applied to avoid Read observing the stale value.
		paymentTypeTarget := fmt.Sprint(convertDbInstancePaymentTypeRequest(newPaymentType.(string)))
		paymentTypeStateConf := helper.BuildStateConf([]string{}, []string{paymentTypeTarget}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, gpdbService.DbInstanceScaleStateRefreshFunc(d.Id(), "PayType", paymentTypeTarget, []string{"Running"}))
		if _, err := paymentTypeStateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update := false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("description") {
		update = true
	}
	if v, ok := d.GetOk("description"); ok {
		request["DBInstanceDescription"] = v
	}
	if update {
		action := "ModifyDBInstanceDescription"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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
	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("maintain_end_time") {
		update = true
	}
	if v, ok := d.GetOk("maintain_end_time"); ok {
		request["EndTime"] = v
	}
	if !d.IsNewResource() && d.HasChange("maintain_start_time") {
		update = true
	}
	if v, ok := d.GetOk("maintain_start_time"); ok {
		request["StartTime"] = v
	}
	if update {
		// The maintenance window is committed before any EffectiveTime-scheduled
		// operation: an upgrade submitted with EffectiveTime = MaintainTime is
		// scheduled into the window as configured at submission time, so a
		// window-update failure must prevent the upgrade from being submitted.
		action := "ModifyDBInstanceMaintainTime"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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
	}

	update = false
	request = map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("minor_version") {
		if v, ok := d.GetOk("minor_version"); ok && v.(string) != "" {
			update = true
			request["MinorVersion"] = v
		}
	}
	if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
		request["EffectiveTime"] = v
	}
	if update {
		action := "UpgradeDBVersion"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Throttling.User"}) || helper.NeedRetry(err) {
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

		// UpgradeDBVersion is asynchronous and returns a task id: the instance keeps
		// reporting its previous status and minor version for a short window before the
		// upgrade takes effect, so wait until the instance is back to a settled status
		// (Running, or IDLE for serverless instances) and reports the target minor version.
		// With EffectiveTime = MaintainTime the upgrade is scheduled into the maintenance
		// window and the minor version stays unchanged until then, so skip the wait.
		if !deferUpgrade {
			minorVersionTarget := fmt.Sprint(request["MinorVersion"])
			minorVersionStateConf := helper.BuildStateConf([]string{}, []string{minorVersionTarget}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, gpdbService.DbInstanceMinorVersionStateRefreshFunc(d.Id(), minorVersionTarget))
			if _, err := minorVersionStateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["NewResourceGroupId"] = v
	}
	if update {
		action := "ModifyDBInstanceResourceGroup"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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
	}

	if d.HasChange("ip_whitelist") {
		request = map[string]interface{}{
			"DBInstanceId": d.Id(),
		}
		o, n := d.GetChange("ip_whitelist")
		newGroupKeys := make(map[string]struct{})
		if n != nil {
			for _, iPWhitelist := range n.([]interface{}) {
				iPWhitelistArg := iPWhitelist.(map[string]interface{})
				ipGroupName := "default"
				if fmt.Sprint(iPWhitelistArg["ip_group_name"]) != "" {
					ipGroupName = fmt.Sprint(iPWhitelistArg["ip_group_name"])
				}
				request["DBInstanceIPArrayAttribute"] = iPWhitelistArg["ip_group_attribute"]
				request["DBInstanceIPArrayName"] = ipGroupName
				request["SecurityIPList"] = iPWhitelistArg["security_ip_list"]
				request["ModifyMode"] = 0
				newGroupKeys[ipGroupName] = struct{}{}

				action := "ModifySecurityIps"
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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
			}
		}
		if o != nil {
			for _, iPWhitelist := range o.([]interface{}) {
				iPWhitelistArg := iPWhitelist.(map[string]interface{})
				ipGroupName := "default"
				if fmt.Sprint(iPWhitelistArg["ip_group_name"]) != "" {
					ipGroupName = fmt.Sprint(iPWhitelistArg["ip_group_name"])
				}
				if _, ok := newGroupKeys[ipGroupName]; ok {
					continue
				}
				// Removed groups are deleted whole: emptying a group's last IP via
				// ModifySecurityIps is rejected with "at least one security IP need".
				action := "DeleteDBInstanceIPArray"
				request = map[string]interface{}{
					"DBInstanceId": d.Id(),
					"IPArrayName":  ipGroupName,
				}
				wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
				err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
					response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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
			}
		}
	}

	if !d.IsNewResource() && d.HasChange("security_ip_list") {
		request = map[string]interface{}{
			"DBInstanceId": d.Id(),
		}
		if v, ok := d.GetOk("security_ip_list"); ok {
			if len(v.(*schema.Set).List()) > 0 {
				request["SecurityIpList"] = strings.Join(convert.ExpandStringList(v.(*schema.Set).List())[:], helper.CommaSeparated)
			}
			action := "ModifySecurityIps"
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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

		}
	}

	update = false
	request = map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("seg_node_num") {
		update = true

		if v, ok := d.GetOkExists("seg_node_num"); ok {
			request["UpgradeType"] = 0
			request["SegNodeNum"] = v
		}
	}
	if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
		request["EffectiveTime"] = v
	}

	if update {
		action := "UpgradeDBInstance"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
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

		if d.HasChange("seg_node_num") {
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("seg_node_num"))}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "SegNodeNum", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		// UpgradeDBInstance scaling is asynchronous and the instance keeps reporting Running
		// for a short window before the resize takes effect, so also wait until the new value
		// is actually applied to avoid Read observing the stale value. With EffectiveTime =
		// MaintainTime the resize is scheduled into the maintenance window and the value stays
		// unchanged until then, so skip the wait.
		if !deferUpgrade {
			segNodeNumTarget := fmt.Sprint(d.Get("seg_node_num"))
			segNodeNumStateConf := helper.BuildStateConf([]string{}, []string{segNodeNumTarget}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceScaleStateRefreshFunc(d.Id(), "SegNodeNum", segNodeNumTarget, []string{"Running"}))
			if _, err := segNodeNumStateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("master_node_num") {
		update = true
		if v, ok := d.GetOk("master_node_num"); ok {
			request["UpgradeType"] = 2
			request["MasterNodeNum"] = v
		}
	}
	if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
		request["EffectiveTime"] = v
	}

	if update {
		action := "UpgradeDBInstance"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		// UpgradeDBInstance scaling is asynchronous and the instance keeps reporting Running
		// for a short window before the resize takes effect, so also wait until the new value
		// is actually applied to avoid Read observing the stale value. With EffectiveTime =
		// MaintainTime the resize is scheduled into the maintenance window and the value stays
		// unchanged until then, so skip the wait.
		if !deferUpgrade {
			masterNodeNumTarget := fmt.Sprint(d.Get("master_node_num"))
			masterNodeNumStateConf := helper.BuildStateConf([]string{}, []string{masterNodeNumTarget}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceScaleStateRefreshFunc(d.Id(), "MasterNodeNum", masterNodeNumTarget, []string{"Running"}))
			if _, err := masterNodeNumStateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("instance_spec") {
		update = true
		if v, ok := d.GetOk("instance_spec"); ok {
			request["UpgradeType"] = 1
			request["InstanceSpec"] = v
		}
	}
	if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
		request["EffectiveTime"] = v
	}
	if update {
		action := "UpgradeDBInstance"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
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
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		// UpgradeDBInstance scaling is asynchronous and the instance keeps reporting Running
		// for a short window before the resize takes effect, so also wait until the new value
		// is actually applied to avoid Read observing the stale value. With EffectiveTime =
		// MaintainTime the resize is scheduled into the maintenance window and the value stays
		// unchanged until then, so skip the wait.
		if !deferUpgrade {
			instanceSpecTarget := fmt.Sprint(d.Get("instance_spec"))
			instanceSpecStateConf := helper.BuildStateConf([]string{}, []string{instanceSpecTarget}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceScaleStateRefreshFunc(d.Id(), "InstanceSpec", instanceSpecTarget, []string{"Running"}))
			if _, err := instanceSpecStateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("storage_size") {
		update = true
		if v, ok := d.GetOk("storage_size"); ok {
			request["UpgradeType"] = 1
			request["StorageSize"] = v
		}
	}
	if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
		request["EffectiveTime"] = v
	}

	if update {
		action := "UpgradeDBInstance"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing", "InternalError"}) || helper.NeedRetry(err) {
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		// UpgradeDBInstance scaling is asynchronous and the instance keeps reporting Running
		// for a short window before the resize takes effect, so also wait until the new value
		// is actually applied to avoid Read observing the stale value. With EffectiveTime =
		// MaintainTime the resize is scheduled into the maintenance window and the value stays
		// unchanged until then, so skip the wait.
		if !deferUpgrade {
			storageSizeTarget := fmt.Sprint(d.Get("storage_size"))
			storageSizeStateConf := helper.BuildStateConf([]string{}, []string{storageSizeTarget}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceScaleStateRefreshFunc(d.Id(), "StorageSize", storageSizeTarget, []string{"Running"}))
			if _, err := storageSizeStateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && (d.HasChange("serverless_resource") || d.HasChange("cache_storage_size")) {
		update = true
		request["UpgradeType"] = 1
		// The API requires the current reserved computing resource to be sent along with
		// any cache storage change, so always include serverless_resource when it is set.
		if v, ok := d.GetOk("serverless_resource"); ok {
			request["ServerlessResource"] = strconv.Itoa(v.(int))
		}
		if v, ok := d.GetOk("cache_storage_size"); ok {
			request["CacheStorageSize"] = strconv.Itoa(v.(int))
		}
	}
	if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
		request["EffectiveTime"] = v
	}

	if update {
		action := "UpgradeDBInstance"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Running", "IDLE"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		// UpgradeDBInstance scaling is asynchronous and the instance keeps reporting Running
		// (or IDLE for ServerlessPro instances) for a short window before the resize takes
		// effect, so also wait until the new values are actually applied to avoid Read
		// observing the stale values. With EffectiveTime = MaintainTime the resize is
		// scheduled into the maintenance window and the values stay unchanged until then,
		// so skip the waits.
		if !deferUpgrade {
			if d.HasChange("serverless_resource") {
				serverlessResourceTarget := fmt.Sprint(d.Get("serverless_resource"))
				serverlessResourceStateConf := helper.BuildStateConf([]string{}, []string{serverlessResourceTarget}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceScaleStateRefreshFunc(d.Id(), "ServerlessResource", serverlessResourceTarget, []string{"Running", "IDLE"}))
				if _, err := serverlessResourceStateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
			if d.HasChange("cache_storage_size") {
				cacheStorageSizeTarget := fmt.Sprint(d.Get("cache_storage_size"))
				cacheStorageSizeStateConf := helper.BuildStateConf([]string{}, []string{cacheStorageSizeTarget}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceScaleStateRefreshFunc(d.Id(), "CacheStorageSize", cacheStorageSizeTarget, []string{"Running", "IDLE"}))
				if _, err := cacheStorageSizeStateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}
			}
		}

	}

	update = false
	modifySegDiskPerformanceLevelReq := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
		"UpgradeType":  3,
	}

	if v, ok := d.GetOk("seg_storage_type"); ok {
		modifySegDiskPerformanceLevelReq["SegStorageType"] = v
	}

	if !d.IsNewResource() && d.HasChange("seg_disk_performance_level") {
		update = true
	}
	if v, ok := d.GetOk("seg_disk_performance_level"); ok {
		modifySegDiskPerformanceLevelReq["SegDiskPerformanceLevel"] = v
	}
	if v, ok := d.GetOk("effective_time"); ok && v.(string) != "" {
		modifySegDiskPerformanceLevelReq["EffectiveTime"] = v
	}

	if update {
		action := "UpgradeDBInstance"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, modifySegDiskPerformanceLevelReq, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifySegDiskPerformanceLevelReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("ssl_enabled") {
		update = true
	}
	if v, ok := d.GetOkExists("ssl_enabled"); ok {
		request["SSLEnabled"] = v
	}

	if update {
		action := "ModifyDBInstanceSSL"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		sslEnabledStateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(request["SSLEnabled"])}, d.Timeout(schema.TimeoutCreate), 5*time.Second, gpdbService.DBInstanceSSLStateRefreshFunc(d, []string{}))
		if _, err := sslEnabledStateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("vector_configuration_status") {
		update = true
	}
	if v, ok := d.GetOk("vector_configuration_status"); ok {
		request["VectorConfigurationStatus"] = v
	}

	if update {
		action := "ModifyVectorConfiguration"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	if v, ok := d.GetOk("sql_collector_status"); ok {
		if d.HasChange("sql_collector_status") {
			update = true
		}
		// The ModifySQLCollectorPolicy API expects Enable/Disabled while the attribute
		// follows the provider-wide Enabled/Disabled convention, as in the RDS provider.
		if v.(string) == "Enabled" {
			request["SQLCollectorStatus"] = "Enable"
		} else {
			request["SQLCollectorStatus"] = v
		}
	}
	if update {
		action := "ModifySQLCollectorPolicy"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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

		// Serverless instances settle in IDLE instead of Running; accept both stable
		// statuses, as in GpdbDbInstanceMinorVersionStateRefreshFunc.
		stateConf := helper.BuildStateConf([]string{}, []string{"Running", "IDLE"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("parameters") {
		action := "ModifyParameters"
		request, err = getModifyParametersRequest(d)
		if err != nil {
			return errs.WrapError(err)
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	modifyMasterSpec := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("master_cu") {
		update = true
	}
	if v, ok := d.GetOk("master_cu"); ok {
		modifyMasterSpec["MasterCU"] = v
	}

	if update {
		action := "ModifyMasterSpec"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, modifyMasterSpec, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationDenied.OrderProcessing"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, modifyMasterSpec)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	request = map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	action := "EnableDBResourceGroup"
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("resource_management_mode"); ok && d.HasChange("resource_management_mode") {
		update = true
		if v == "resourceGroup" {
			action = "EnableDBResourceGroup"
		} else {
			action = "DisableDBResourceGroup"
		}
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Running", "IDLE"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	update = false
	dataShareStatus := ""
	setDataShareInstanceReq := map[string]interface{}{
		"RegionId":     client.RegionId,
		"InstanceList": "[\"" + d.Id() + "\"]",
	}

	if d.HasChange("data_share_status") {
		update = true
	}
	if v, ok := d.GetOk("data_share_status"); ok {
		setDataShareInstanceReq["OperationType"] = convertDbInstanceDataShareStatusRequest(v.(string))
		dataShareStatus = v.(string)
	}

	if update {
		action := "SetDataShareInstance"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, setDataShareInstanceReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, setDataShareInstanceReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, gpdbService.DbInstanceStateRefreshFunc(d.Id(), "DBInstanceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

		dataShareStatusStateConf := helper.BuildStateConf([]string{}, []string{dataShareStatus}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, gpdbService.DbInstanceDataShareStatusStateRefreshFunc(d.Id(), []string{}))
		if _, err := dataShareStatusStateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	if !d.IsNewResource() && d.HasChange("status") {
		_, desiredStatusRaw := d.GetChange("status")
		desiredStatus := desiredStatusRaw.(string)
		if desiredStatus != "" {
			if err := gpdbDbInstancePauseOrResume(client, gpdbService, d.Id(), desiredStatus, d.Timeout(schema.TimeoutUpdate)); err != nil {
				return err
			}
		}
	}

	d.Partial(false)

	return resourceDbInstanceRead(d, meta)
}

// gpdbDbInstancePauseOrResume pauses or resumes an instance according to the
// desired status ("Stopped" or "Running") and waits until the instance status
// converges. The API call is skipped when the instance is already in the
// desired state or is transitioning to it, so the operation is idempotent.
func gpdbDbInstancePauseOrResume(client *tfclient.AliyunClient, gpdbService *Service, id, desiredStatus string, timeout time.Duration) error {
	object, err := gpdbService.DescribeDbInstance(id)
	if err != nil {
		return errs.WrapError(err)
	}
	currentStatus := fmt.Sprint(object["DBInstanceStatus"])
	action := ""
	targetStatus := ""
	if desiredStatus == "Stopped" {
		// PauseInstance only takes effect on a running instance, so skip the
		// call when the instance is already paused or being paused.
		if currentStatus != "STOPPED" && currentStatus != "STOPPING" {
			action = "PauseInstance"
		}
		targetStatus = "STOPPED"
	} else if desiredStatus == "Running" {
		// ResumeInstance only takes effect on a paused instance, so skip the
		// call when the instance is already running or being resumed.
		if currentStatus != "Running" && currentStatus != "STARTING" {
			action = "ResumeInstance"
		}
		targetStatus = "Running"
	} else {
		return nil
	}
	if action != "" {
		request := map[string]interface{}{
			"DBInstanceId": id,
		}
		var response map[string]interface{}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(timeout), func() *retry.RetryError {
			response, err = client.RpcPost("gpdb", "2016-05-03", action, nil, request, true)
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	// Pausing or resuming an instance is asynchronous, so wait until the
	// instance status converges to the target one.
	stateConf := helper.BuildStateConf([]string{}, []string{targetStatus}, timeout, 30*time.Second, gpdbService.DbInstanceStateRefreshFunc(id, "DBInstanceStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, id)
	}
	return nil
}

func resourceDbInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	ctx := context.Background()
	action := "DeleteDBInstance"
	request := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	if v, ok := d.GetOk("payment_type"); ok && v.(string) == "Subscription" {
		if !d.Get("force_delete").(bool) {
			return errs.WrapError(errs.Error("'Subscription' instance cannot be destroyed: please convert it to 'PayAsYouGo' (set payment_type = \"PayAsYouGo\" and re-apply), set 'force_delete' to true to convert it to 'PayAsYouGo' before deletion, or unsubscribe it in the console. To remove it from the state only, run 'terraform state rm'."))
		}
		// Conversion, confirmation, and deletion share a single delete budget; the regular PayAsYouGo path keeps its original timeout semantics.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d.Timeout(schema.TimeoutDelete))
		defer cancel()
		err := transformGpdbInstancePayTypeForDelete(ctx, d, meta)
		if err != nil {
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound"}) {
				// A NotFound error from the conversion API does not prove that the instance itself is gone.
				gpdbService := NewService(client)
				confirmation := helper.BuildStateConf(nil, []string{"exists"}, d.Timeout(schema.TimeoutDelete), 0, func() (interface{}, string, error) {
					if ctx.Err() != nil {
						return nil, "", ctx.Err()
					}
					object, describeErr := gpdbService.DescribeDbInstance(d.Id())
					return object, "exists", describeErr
				})
				_, describeErr := confirmation.WaitForStateContext(ctx)
				if errs.NotFoundError(describeErr) {
					return nil
				}
			}
			if ctx.Err() != nil {
				return errs.WrapErrorf(err, "failed to convert the 'Subscription' instance to 'PayAsYouGo' within the delete budget (%v); the instance may have been converted, please run 'terraform destroy' again", ctx.Err())
			}
			return errs.WrapError(err)
		}
	}
	request["ClientToken"] = helper.BuildClientToken("DeleteDBInstance")
	_, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		response, err := client.RpcPost("gpdb", "2016-05-03", action, nil, request, false)
		if err != nil {
			return nil, err
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound", "OperationDenied.DBInstancePayType"}) {
			return nil
		}
		if ctx.Err() != nil {
			return errs.WrapErrorf(err, "failed to delete the instance within the delete budget after converting it to 'PayAsYouGo' (%v); please run 'terraform destroy' again", ctx.Err())
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// transformGpdbInstancePayTypeForDelete converts a 'Subscription' instance to
// 'PayAsYouGo' so that the subsequent DeleteDBInstance can actually release it.
func transformGpdbInstancePayTypeForDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	gpdbService := NewService(client)
	action := "ModifyDBInstancePayType"
	// The ModifyDBInstancePayType API only requires Period and UsedTime when
	// converting an instance to the prepaid billing method; they must not be
	// sent when converting back to PayAsYouGo.
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"DBInstanceId": d.Id(),
		"PayType":      convertDbInstancePaymentTypeRequest("PayAsYouGo"),
	}
	policy := helper.DefaultWritePolicy().WithExtraCodes("OperationDenied.OrderProcessing")
	_, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), policy, func() (map[string]interface{}, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		response, err := client.RpcPost("gpdb", "2016-05-03", action, nil, request, false)
		if err != nil {
			return nil, err
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutDelete), 30*time.Second, func() (interface{}, string, error) {
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		object, err := gpdbService.DescribeDbInstance(d.Id())
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		return object, fmt.Sprint(object["DBInstanceStatus"]), nil
	})
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	// The billing method conversion is order-driven: DescribeDBInstanceAttribute may keep
	// reporting the previous PayType until the conversion order takes effect, so also wait
	// until the new value is actually applied before deleting the instance.
	paymentTypeStateConf := helper.BuildStateConf([]string{}, []string{"Postpaid"}, d.Timeout(schema.TimeoutDelete), 30*time.Second, func() (interface{}, string, error) {
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		object, err := gpdbService.DescribeDbInstance(d.Id())
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		status := fmt.Sprint(object["DBInstanceStatus"])
		payType := fmt.Sprint(object["PayType"])
		if status == "Running" && payType == "Postpaid" {
			return object, "Postpaid", nil
		}
		return object, fmt.Sprintf("%s/%s", status, payType), nil
	})
	if _, err := paymentTypeStateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func getModifyParametersRequest(d *schema.ResourceData) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"DBInstanceId": d.Id(),
	}
	o, n := d.GetChange("parameters")
	os, ns := o.(*schema.Set), n.(*schema.Set)
	add := ns.Difference(os).List()
	config := make(map[string]string)
	if len(add) > 0 {
		for _, i := range add {
			key := i.(map[string]interface{})["name"].(string)
			value := i.(map[string]interface{})["value"].(string)
			config[key] = value
		}
	}
	configJson, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	request["Parameters"] = string(configJson)
	return request, nil
}

func convertDbInstancePaymentTypeRequest(source interface{}) interface{} {
	switch source {
	case "Subscription":
		return "Prepaid"
	case "PayAsYouGo":
		return "Postpaid"
	}

	return source
}

func convertDbInstancePaymentTypeResponse(source interface{}) interface{} {
	switch source {
	case "Prepaid":
		return "Subscription"
	case "Postpaid":
		return "PayAsYouGo"
	}

	return source
}

func convertDbInstanceSSLEnabledRequest(source interface{}) interface{} {
	switch source {
	case 0:
		return false
	case 1:
		return true
	}

	return source
}

func convertDbInstanceSSLEnabledResponse(source interface{}) interface{} {
	switch source {
	case false:
		return 0
	case true:
		return 1
	}

	return source
}

func convertDbInstanceDataShareStatusRequest(source interface{}) interface{} {
	switch source {
	case "opened":
		return "add"
	case "closed":
		return "remove"
	}

	return source
}

func convertDbInstanceSegDiskPerformanceLevelResponse(source interface{}) interface{} {
	switch source {
	case "PL0":
		return "pl0"
	case "PL1":
		return "pl1"
	case "PL2":
		return "pl2"
	}

	return source
}

// normalizeIPWhitelistOrder reorders the whitelist groups returned by the API
// to match the reference list, which is the pending configuration during
// apply-time reads and the prior state during refresh-time reads. Reference
// members keep their relative order, remote members without a reference
// position are appended, and reference members no longer returned by the API
// are dropped. An empty reference (create, import) keeps the API order.
func normalizeIPWhitelistOrder(reference interface{}, remote []map[string]interface{}) []map[string]interface{} {
	referenceList, ok := reference.([]interface{})
	if !ok || len(referenceList) == 0 {
		return remote
	}
	used := make([]bool, len(remote))
	normalized := make([]map[string]interface{}, 0, len(remote))
	for _, referenceItem := range referenceList {
		referenceMember, ok := referenceItem.(map[string]interface{})
		if !ok {
			continue
		}
		for i, remoteMember := range remote {
			if used[i] || !ipWhitelistMemberMatches(referenceMember, remoteMember) {
				continue
			}
			used[i] = true
			normalized = append(normalized, remoteMember)
			break
		}
	}
	for i, remoteMember := range remote {
		if !used[i] {
			normalized = append(normalized, remoteMember)
		}
	}
	return normalized
}

// ipWhitelistMemberMatches reports whether a remote group corresponds to a
// reference group. Named groups are matched by group name; anonymous groups
// are matched by their IP list, mirroring the attribute's DiffSuppressFunc.
func ipWhitelistMemberMatches(reference, remote map[string]interface{}) bool {
	referenceName := strings.TrimSpace(fmt.Sprint(reference["ip_group_name"]))
	remoteName := strings.TrimSpace(fmt.Sprint(remote["ip_group_name"]))
	if referenceName != "" && remoteName != "" {
		return referenceName == remoteName
	}
	referenceIPList := strings.Split(fmt.Sprint(reference["security_ip_list"]), ",")
	sort.Strings(referenceIPList)
	remoteIPList := strings.Split(fmt.Sprint(remote["security_ip_list"]), ",")
	sort.Strings(remoteIPList)
	return strings.Join(referenceIPList, ",") == strings.Join(remoteIPList, ",")
}

// parameterToHash is a 1:1 local copy of the root alicloud package's
// parameterToHash (defined in resource_alicloud_db_instance.go), migrated
// with the gpdb instance resource per the subpackage convention: shared
// root helpers are mirrored package-private to avoid importing the root
// package. Behavior is identical: hash the "name|value" parameter key.
func parameterToHash(v interface{}) int {
	m := v.(map[string]interface{})
	return helper.Hashcode(m["name"].(string) + "|" + m["value"].(string))
}
