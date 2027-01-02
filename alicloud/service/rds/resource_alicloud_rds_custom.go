// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package rds

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bssopenapi"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudRdsCustom() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudRdsCustomCreate,
		Read:   resourceAliCloudRdsCustomRead,
		Update: resourceAliCloudRdsCustomUpdate,
		Delete: resourceAliCloudRdsCustomDelete,
		Importer: &schema.ResourceImporter{
			StateContext: func(_ context.Context, d *schema.ResourceData, _ interface{}) ([]*schema.ResourceData, error) {
				for field, value := range map[string]interface{}{
					"reboot":               false,
					"reboot_when_finished": true,
					"user_data_in_base64":  false,
				} {
					if err := d.Set(field, value); err != nil {
						return nil, err
					}
				}
				return []*schema.ResourceData{d}, nil
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(7 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"amount": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"auto_pay": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"auto_renew": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"auto_use_coupon": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"create_mode": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"deletion_protection": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"data_disk": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"category": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"performance_level": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"size": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"device": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"encrypted": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"snapshot_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"deployment_set_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"direction": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[\\w.,;/@-]+$"), "Instance configuration type, value range:> This parameter does not need to be uploaded, and the system can automatically determine whether to upgrade or downgrade. If you want to upload, please follow the following logic rules.-**Up** (default): upgrade the instance specification. Please ensure that your account balance is sufficient.-**Down**: Downgrade instance specifications. When the instance type set to InstanceType is lower than the current instance type, set Direction = down."),
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"enable_jumbo_frame": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"force": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"force_stop": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"host_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"image_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"instance_charge_type": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"instance_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"instance_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"internet_charge_type": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"internet_max_bandwidth_out": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"io_optimized": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"key_pair_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"password": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"period": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"period_unit": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"private_ip_address": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"promotion_code": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"reboot": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"reboot_time": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validateRdsCustomRebootTime,
			},
			"reboot_when_finished": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"security_enhancement_strategy": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_group_ids": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"spot_strategy": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"support_case": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"system_disk": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"category": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"performance_level": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"size": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},
			"system_disk_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"user_data": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ForceNew:         true,
				Sensitive:        true,
				DiffSuppressFunc: suppressRdsCustomUserDataDiff,
			},
			"user_data_in_base64": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"create_extra_param": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func resourceAliCloudRdsCustomCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "RunRCInstances"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId

	if v, ok := d.GetOk("period_unit"); ok {
		request["PeriodUnit"] = v
	}
	if v, ok := d.GetOk("data_disk"); ok {
		dataDiskMapsArray := make([]interface{}, 0)
		for _, dataLoop := range convert.ConvertToInterfaceArray(v) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["Size"] = dataLoopTmp["size"]
			dataLoopMap["PerformanceLevel"] = dataLoopTmp["performance_level"]
			dataLoopMap["Category"] = dataLoopTmp["category"]
			if value := fmt.Sprint(dataLoopTmp["device"]); value != "" && value != "<nil>" {
				dataLoopMap["Device"] = value
			}
			if value, ok := dataLoopTmp["encrypted"]; ok && value != nil {
				dataLoopMap["Encrypted"] = fmt.Sprint(value)
			}
			if value := fmt.Sprint(dataLoopTmp["snapshot_id"]); value != "" && value != "<nil>" {
				dataLoopMap["SnapshotId"] = value
			}
			dataDiskMapsArray = append(dataDiskMapsArray, dataLoopMap)
		}
		dataDiskMapsJson, err := json.Marshal(dataDiskMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["DataDisk"] = string(dataDiskMapsJson)
	}

	request["VSwitchId"] = d.Get("vswitch_id")
	if v, ok := d.GetOk("password"); ok {
		request["Password"] = v
	}
	if v, ok := d.GetOk("private_ip_address"); ok {
		request["PrivateIpAddress"] = v
	}
	if v, ok := d.GetOkExists("auto_pay"); ok {
		request["AutoPay"] = v
	}
	if v, ok := d.GetOk("key_pair_name"); ok {
		request["KeyPairName"] = v
	}
	systemDisk := make(map[string]interface{})

	if v := d.Get("system_disk"); !helper.IsNil(v) {
		category3, _ := jsonpath.Get("$[0].category", v)
		if category3 != nil && category3 != "" {
			systemDisk["Category"] = category3
		}
		size3, _ := jsonpath.Get("$[0].size", v)
		if size3 != nil && size3 != "" {
			systemDisk["Size"] = size3
		}
		performanceLevel3, _ := jsonpath.Get("$[0].performance_level", v)
		if performanceLevel3 != nil && performanceLevel3 != "" {
			systemDisk["PerformanceLevel"] = performanceLevel3
		}

		systemDiskJson, err := json.Marshal(systemDisk)
		if err != nil {
			return errs.WrapError(err)
		}
		request["SystemDisk"] = string(systemDiskJson)
	}

	if v, ok := d.GetOk("io_optimized"); ok {
		request["IoOptimized"] = v
	}
	if v, ok := d.GetOk("deployment_set_id"); ok {
		request["DeploymentSetId"] = v
	}
	if v, ok := d.GetOk("security_group_ids"); ok {
		securityGroupIdsMapsArray := convert.ConvertToInterfaceArray(v)

		securityGroupIdsMapsJson, err := json.Marshal(securityGroupIdsMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["SecurityGroupIds"] = string(securityGroupIdsMapsJson)
	}

	request["InstanceType"] = d.Get("instance_type")
	if v, ok := d.GetOk("create_mode"); ok {
		request["CreateMode"] = v
	}
	if v, ok := d.GetOk("support_case"); ok {
		request["SupportCase"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	if v, ok := d.GetOk("internet_charge_type"); ok {
		request["InternetChargeType"] = v
	}
	if v, ok := d.GetOk("spot_strategy"); ok {
		request["SpotStrategy"] = v
	}
	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	if v, ok := d.GetOkExists("auto_renew"); ok {
		request["AutoRenew"] = v
	}
	if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("auto_use_coupon"), cty.Bool); err != nil {
		return err
	} else if !v.IsNull() && v.IsKnown() {
		request["AutoUseCoupon"] = v.True()
	}
	if v, ok := d.GetOk("promotion_code"); ok {
		request["PromotionCode"] = v
	}
	if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("deletion_protection"), cty.Bool); err != nil {
		return err
	} else if !v.IsNull() && v.IsKnown() {
		request["DeletionProtection"] = v.True()
	}
	if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("enable_jumbo_frame"), cty.Bool); err != nil {
		return err
	} else if !v.IsNull() && v.IsKnown() {
		networkOptions, err := json.Marshal(map[string]interface{}{"EnableJumboFrame": v.True()})
		if err != nil {
			return errs.WrapError(err)
		}
		request["NetworkOptions"] = string(networkOptions)
	}
	if v, ok := d.GetOk("user_data"); ok {
		request["UserData"] = v
		request["UserDataInBase64"] = d.Get("user_data_in_base64")
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}
	if v, ok := d.GetOk("image_id"); ok {
		request["ImageId"] = v
	}
	if v, ok := d.GetOk("instance_charge_type"); ok {
		request["InstanceChargeType"] = v
	}
	if v, ok := d.GetOkExists("amount"); ok {
		request["Amount"] = v
	}
	if v, ok := d.GetOk("host_name"); ok {
		request["HostName"] = v
	}
	if v, ok := d.GetOkExists("internet_max_bandwidth_out"); ok {
		request["InternetMaxBandwidthOut"] = v
	}
	if v, ok := d.GetOk("security_enhancement_strategy"); ok {
		request["SecurityEnhancementStrategy"] = v
	}
	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}
	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	}
	if v, ok := d.GetOk("create_extra_param"); ok {
		request["CreateExtraParam"] = v
	}
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.NonIdempotentWritePolicy().WithExtraCodes("InsufficientCapacity"), func() (map[string]interface{}, error) {
		return client.RpcPost("Rds", "2014-08-15", action, query, request, false)
	})
	debugRequest := request
	if _, ok := request["UserData"]; ok {
		debugRequest = maps.Clone(request)
		debugRequest["UserData"] = "***"
	}
	logs.AddDebug(action, response, debugRequest)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_rds_custom", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.InstanceIdSets.InstanceIdSet[0]", response)
	d.SetId(fmt.Sprint(id))

	rdsServiceV2 := RdsServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 40*time.Second, rdsServiceV2.RdsCustomStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudRdsCustomUpdate(d, meta)
}

func resourceAliCloudRdsCustomRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	rdsServiceV2 := RdsServiceV2{client}

	objectRaw, err := rdsServiceV2.DescribeRdsCustom(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_rds_custom DescribeRdsCustom Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("deployment_set_id", objectRaw["DeploymentSetId"])
	d.Set("description", objectRaw["Description"])
	d.Set("instance_name", objectRaw["InstanceName"])
	d.Set("instance_type", rdsCustomInstanceTypeStateValue(d, fmt.Sprint(objectRaw["InstanceType"])))
	d.Set("region_id", objectRaw["RegionId"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("status", objectRaw["Status"])
	d.Set("zone_id", objectRaw["ZoneId"])
	d.Set("deletion_protection", objectRaw["DeletionProtection"])
	d.Set("enable_jumbo_frame", objectRaw["EnableJumboFrame"])

	userData := fmt.Sprint(objectRaw["UserData"])
	if userData == "<nil>" {
		userData = ""
	}
	d.Set("user_data", rdsCustomUserDataStateValue(userData, d.Get("user_data_in_base64").(bool)))

	vpcAttributesRawObj, _ := jsonpath.Get("$.VpcAttributes", objectRaw)
	vpcAttributesRaw := make(map[string]interface{})
	if vpcAttributesRawObj != nil {
		vpcAttributesRaw = vpcAttributesRawObj.(map[string]interface{})
	}
	d.Set("vswitch_id", vpcAttributesRaw["VSwitchId"])

	privateIpAddressRaw, _ := jsonpath.Get("$.VpcAttributes.PrivateIpAddress.IpAddress", objectRaw)
	if arr, ok := privateIpAddressRaw.([]interface{}); ok && len(arr) > 0 {
		d.Set("private_ip_address", arr[0])
	}

	dataDiskRaw, _ := jsonpath.Get("$.DataDisks.DataDisk", objectRaw)
	dataDiskMaps := make([]map[string]interface{}, 0)
	if dataDiskRaw != nil {
		for _, dataDiskChildRaw := range convert.ConvertToInterfaceArray(dataDiskRaw) {
			dataDiskMap := make(map[string]interface{})
			dataDiskChildRaw := dataDiskChildRaw.(map[string]interface{})
			dataDiskMap["category"] = dataDiskChildRaw["Category"]
			dataDiskMap["performance_level"] = dataDiskChildRaw["PerformanceLevel"]
			dataDiskMap["size"] = dataDiskChildRaw["Size"]
			if prior := rdsCustomPriorDataDisk(d, dataDiskChildRaw); prior != nil {
				apiSize, apiErr := strconv.Atoi(rdsCustomDataDiskValue(dataDiskChildRaw, "size"))
				priorSize, priorErr := strconv.Atoi(rdsCustomDataDiskValue(prior, "size"))
				snapshotId := rdsCustomDataDiskValue(prior, "snapshot_id")
				if apiErr == nil && priorErr == nil && apiSize > priorSize && snapshotId != "" && snapshotId != "<nil>" {
					dataDiskMap["size"] = prior["size"]
				}
			}
			dataDiskMap["device"] = dataDiskChildRaw["Device"]
			dataDiskMap["snapshot_id"] = dataDiskChildRaw["SnapshotId"]
			encryptedText := fmt.Sprint(dataDiskChildRaw["Encrypted"])
			encrypted, parseErr := strconv.ParseBool(encryptedText)
			if encryptedText == "" || encryptedText == "<nil>" || parseErr != nil {
				if prior := rdsCustomPriorDataDisk(d, dataDiskChildRaw); prior != nil {
					dataDiskMap["encrypted"] = prior["encrypted"]
				} else {
					dataDiskMap["encrypted"] = false
				}
				if parseErr != nil {
					log.Printf("[WARN] Invalid Encrypted value for RDS Custom %s disk %s; preserved the prior state", d.Id(), dataDiskChildRaw["Device"])
				}
			} else {
				dataDiskMap["encrypted"] = encrypted
			}

			dataDiskMaps = append(dataDiskMaps, dataDiskMap)
		}
	}
	rdsCustomSortDataDisks(d, dataDiskMaps)
	if err := d.Set("data_disk", dataDiskMaps); err != nil {
		return err
	}
	securityGroupIdRaw, _ := jsonpath.Get("$.SecurityGroupIds.SecurityGroupId", objectRaw)
	d.Set("security_group_ids", securityGroupIdRaw)
	systemDiskMaps := make([]map[string]interface{}, 0)
	systemDiskMap := make(map[string]interface{})
	systemDiskRaw := make(map[string]interface{})
	if objectRaw["SystemDisk"] != nil {
		systemDiskRaw = objectRaw["SystemDisk"].(map[string]interface{})
	}
	if len(systemDiskRaw) > 0 {
		systemDiskMap["category"] = systemDiskRaw["SystemDiskCategory"]
		systemDiskMap["size"] = systemDiskRaw["SystemDiskSize"]
		systemDiskMap["performance_level"] = systemDiskRaw["SystemDiskPerformanceLevel"]

		systemDiskMaps = append(systemDiskMaps, systemDiskMap)
	}
	if err := d.Set("system_disk", systemDiskMaps); err != nil {
		return err
	}

	objectRaw, err = rdsServiceV2.DescribeCustomListTagResources(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	tagsMaps, _ := jsonpath.Get("$.TagResources.TagResource", objectRaw)
	d.Set("tags", tags.TagsToMap(tagsMaps))

	objectRaw, err = rdsServiceV2.DescribeCustomDescribeRCDisks(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("system_disk_id", objectRaw["DiskId"])

	return nil
}

func resourceAliCloudRdsCustomUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	if err := validateRdsCustomRebootSchedule(d); err != nil {
		return err
	}

	rdsServiceV2 := RdsServiceV2{client}
	objectRaw, _ := rdsServiceV2.DescribeRdsCustom(d.Id())

	if d.HasChange("status") {
		var err error
		target := d.Get("status").(string)

		currentStatus, err := jsonpath.Get("Status", objectRaw)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, d.Id(), "Status", objectRaw)
		}
		if fmt.Sprint(currentStatus) != target {
			if target == "Running" {
				action := "StartRCInstance"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["InstanceId"] = d.Id()
				request["RegionId"] = client.RegionId

				wait := helper.IncrementalWait(5*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"undefined"}) || helper.NeedRetry(err) {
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
				rdsServiceV2 := RdsServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, rdsServiceV2.RdsCustomStateRefreshFunc(d.Id(), "Status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == "Stopped" {
				action := "StopRCInstance"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["InstanceId"] = d.Id()
				request["RegionId"] = client.RegionId
				if v, ok := d.GetOkExists("force_stop"); ok {
					request["ForceStop"] = v
				}

				wait := helper.IncrementalWait(5*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"undefined"}) || helper.NeedRetry(err) {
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
				rdsServiceV2 := RdsServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Stopped"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, rdsServiceV2.RdsCustomStateRefreshFunc(d.Id(), "Status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	var err error
	action := "ModifyResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DBInstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if _, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	request["ResourceGroupId"] = d.Get("resource_group_id")
	request["ResourceType"] = "Custom"

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)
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
	action = "ModifyRCInstance"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("instance_type") {
		update = true
	}
	request["InstanceType"] = d.Get("instance_type")
	if v, ok := d.GetOkExists("auto_pay"); ok {
		request["AutoPay"] = v
	}
	if v, ok := d.GetOk("direction"); ok {
		request["Direction"] = v
	}
	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("auto_use_coupon"), cty.Bool); err != nil {
		return err
	} else if !v.IsNull() && v.IsKnown() {
		request["AutoUseCoupon"] = v.True()
	}
	if d.HasChange("promotion_code") {
		if v, ok := d.GetOk("promotion_code"); ok {
			request["PromotionCode"] = v
		}
	}
	rebootWhenFinished := d.Get("reboot_when_finished").(bool)
	request["RebootWhenFinished"] = rebootWhenFinished
	if !rebootWhenFinished && fmt.Sprint(d.Get("status")) == "Running" {
		if v, ok := d.GetOk("reboot_time"); ok {
			request["RebootTime"] = v
		}
	}
	if update {
		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy().WithExtraCodes("InvalidOrderTask.NotSupport"), func() (map[string]interface{}, error) {
			return client.RpcPost("Rds", "2014-08-15", action, query, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		if !rdsCustomScheduledInstanceTypeChange(d) {
			rdsServiceV2 := RdsServiceV2{client}
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("instance_type"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, rdsServiceV2.RdsCustomStateRefreshFunc(d.Id(), "InstanceType", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}
	update = false
	action = "ModifyRCInstanceDescription"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["InstanceDescription"] = d.Get("description")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Rds", "2014-08-15", action, query, request, true)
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
	action = "ModifyRCInstanceAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("host_name"); ok {
		request["HostName"] = v
	}
	if !d.IsNewResource() && d.HasChange("security_group_ids") {
		update = true
		if v, ok := d.GetOk("security_group_ids"); ok || d.HasChange("security_group_ids") {
			securityGroupIdsMapsArray := convert.ConvertToInterfaceArray(v)

			securityGroupIdsMapsJson, err := json.Marshal(securityGroupIdsMapsArray)
			if err != nil {
				return errs.WrapError(err)
			}
			request["SecurityGroupIds"] = string(securityGroupIdsMapsJson)
		}
	}

	if !d.IsNewResource() && d.HasChange("instance_name") {
		update = true
		request["InstanceName"] = d.Get("instance_name")
	}

	if v, ok := d.GetOk("password"); ok {
		request["Password"] = v
	}
	if !d.IsNewResource() && d.HasChange("deletion_protection") {
		update = true
		request["DeletionProtection"] = d.Get("deletion_protection")
	}
	if !d.IsNewResource() && d.HasChange("enable_jumbo_frame") {
		update = true
		request["EnableJumboFrame"] = d.Get("enable_jumbo_frame")
	}
	if !d.IsNewResource() && d.HasChange("reboot") {
		update = true
		request["Reboot"] = d.Get("reboot")
	}

	if update {
		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPost("Rds", "2014-08-15", action, query, request, false)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("tags") {
		rdsServiceV2 := RdsServiceV2{client}
		if err := rdsServiceV2.SetResourceTags(d, "Custom"); err != nil {
			return errs.WrapError(err)
		}
	}
	return resourceAliCloudRdsCustomRead(d, meta)
}

func resourceAliCloudRdsCustomDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteRCInstance"
	rdsServiceV2 := RdsServiceV2{client}
	timeout := d.Timeout(schema.TimeoutDelete)
	opCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	currentObject, describeErr := rdsServiceV2.DescribeRdsCustomContext(opCtx, time.Until(deadline), d.Id())
	if describeErr != nil {
		if isRdsCustomNotFoundError(describeErr) {
			return nil
		}
		return errs.WrapError(describeErr)
	}

	protected, _ := strconv.ParseBool(fmt.Sprint(currentObject["DeletionProtection"]))
	if protected {
		modifyAction := "ModifyRCInstanceAttribute"
		modifyRequest := map[string]interface{}{
			"InstanceId":         d.Id(),
			"RegionId":           client.RegionId,
			"DeletionProtection": false,
		}
		response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPost("Rds", "2014-08-15", modifyAction, nil, modifyRequest, false)
		})
		logs.AddDebug(modifyAction, response, modifyRequest)
		if err != nil {
			if isRdsCustomNotFoundError(err) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), modifyAction, errs.AlibabaCloudSdkGoERROR)
		}
		protectionConf := helper.BuildStateConf([]string{}, []string{"false"}, time.Until(deadline), 10*time.Second, rdsServiceV2.RdsCustomDeleteStateRefreshFunc(d.Id(), "DeletionProtection", "false"))
		protectionObject, err := protectionConf.WaitForStateContext(opCtx)
		if err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		if deleted, ok := protectionObject.(map[string]interface{}); ok && deleted[rdsCustomDeleteNotFoundMarker] == true {
			return nil
		}
	}

	switch chargeType := fmt.Sprint(currentObject["InstanceChargeType"]); {
	case strings.EqualFold(chargeType, "PrePaid"):
		if err := refundRdsCustomPrePaidInstance(opCtx, d, client, rdsServiceV2, deadline); err != nil {
			return err
		}
	case strings.EqualFold(chargeType, "PostPaid"):
		deleteAction := action
		deleteAction = "DeleteRCInstances"
		instanceIds, marshalErr := json.Marshal([]string{d.Id()})
		if marshalErr != nil {
			return errs.WrapError(marshalErr)
		}
		deleteRequest := map[string]interface{}{
			"InstanceId": string(instanceIds),
			"RegionId":   client.RegionId,
		}
		force := false
		if v, ok := d.GetOkExists("force"); ok {
			force = v.(bool)
			deleteRequest["Force"] = v
		}
		if !force && strings.EqualFold(fmt.Sprint(currentObject["Status"]), "Running") {
			stopAction := "StopRCInstance"
			stopRequest := map[string]interface{}{
				"InstanceId": d.Id(),
				"RegionId":   client.RegionId,
				"ForceStop":  false,
			}
			stopResponse, stopErr := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("IncorrectInstanceStatus"), func() (map[string]interface{}, error) {
				if err := opCtx.Err(); err != nil {
					return nil, err
				}
				return client.RpcPost("Rds", "2014-08-15", stopAction, nil, stopRequest, false)
			})
			logs.AddDebug(stopAction, stopResponse, stopRequest)
			if stopErr != nil {
				if isRdsCustomNotFoundError(stopErr) {
					return nil
				}
				return errs.WrapErrorf(stopErr, errs.DefaultErrorMsg, d.Id(), stopAction, errs.AlibabaCloudSdkGoERROR)
			}
			stopConf := helper.BuildStateConf([]string{}, []string{"Stopped"}, time.Until(deadline), 10*time.Second, rdsServiceV2.RdsCustomDeleteStateRefreshFunc(d.Id(), "Status", "Stopped"))
			stopObject, err := stopConf.WaitForStateContext(opCtx)
			if err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
			if deleted, ok := stopObject.(map[string]interface{}); ok && deleted[rdsCustomDeleteNotFoundMarker] == true {
				return nil
			}
		}
		response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("IncorrectInstanceStatus"), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return client.RpcPost("Rds", "2014-08-15", deleteAction, nil, deleteRequest, false)
		})
		logs.AddDebug(deleteAction, response, deleteRequest)
		if err != nil && !errs.IsExpectedErrors(err, []string{"InvalidDBInstanceId.NotFound", "InvalidDBInstance.NotFound", "InvalidInstanceId.NotFound"}) && !isRdsCustomNotFoundError(err) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), deleteAction, errs.AlibabaCloudSdkGoERROR)
		}
	default:
		if _, describeErr := rdsServiceV2.DescribeRdsCustomContext(opCtx, time.Until(deadline), d.Id()); describeErr != nil {
			if isRdsCustomNotFoundError(describeErr) {
				return nil
			}
			return errs.WrapError(describeErr)
		}
		return errs.WrapError(fmt.Errorf("unsupported RDS Custom instance charge type %q for instance %s", chargeType, d.Id()))
	}

	stateConf := helper.BuildStateConf([]string{}, []string{""}, time.Until(deadline), 60*time.Second, rdsServiceV2.RdsCustomStateRefreshFunc(d.Id(), "$.InstanceId", []string{}))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func refundRdsCustomPrePaidInstance(ctx context.Context, d *schema.ResourceData, client *client.AliyunClient, rdsServiceV2 RdsServiceV2, deadline time.Time) error {
	productType, subscriptionStatus, err := rdsCustomSubscriptionProductType(ctx, d, client, time.Until(deadline))
	if err != nil {
		if !isRdsCustomNotFoundError(err) {
			return err
		}
		retryTimeout := time.Until(deadline)
		if retryTimeout > 2*time.Minute {
			retryTimeout = 2 * time.Minute
		}
		policy := helper.DefaultReadPolicy().WithExtraRetryable(isRdsCustomNotFoundError)
		subscription, retryErr := helper.RetryWithPolicy(ctx, retryTimeout, policy, func() (map[string]interface{}, error) {
			productType, status, queryErr := rdsCustomSubscriptionProductType(ctx, d, client, time.Until(deadline))
			if queryErr != nil {
				return nil, queryErr
			}
			return map[string]interface{}{"ProductType": productType, "Status": status}, nil
		})
		if retryErr != nil {
			if !isRdsCustomNotFoundError(retryErr) {
				return retryErr
			}
			if _, describeErr := rdsServiceV2.DescribeRdsCustomContext(ctx, time.Until(deadline), d.Id()); describeErr != nil {
				if isRdsCustomNotFoundError(describeErr) {
					return nil
				}
				return errs.WrapError(describeErr)
			}
			return errs.WrapError(fmt.Errorf("RDS Custom instance %s still exists but its BSS billing row is absent after the retry window; RefundInstance was not called", d.Id()))
		}
		productType = fmt.Sprint(subscription["ProductType"])
		subscriptionStatus = fmt.Sprint(subscription["Status"])
	}

	action := "RefundInstance"
	request := map[string]interface{}{
		"InstanceId":         d.Id(),
		"ClientToken":        helper.BuildClientToken(action),
		"ImmediatelyRelease": "1",
		"ProductCode":        "rds",
		"ProductType":        productType,
	}
	endpoint := ""
	siteCorrected := false
	retryPolicy := helper.DefaultWritePolicy().WithExtraCodes("ResourceStatusError", "SystemBusyError")
	retryPolicy.MaxServer5xxRetries = 30
	response, err := helper.RetryWithPolicy(ctx, time.Until(deadline), retryPolicy.WithExtraRetryable(func(err error) bool {
		if errs.IsExpectedErrors(err, []string{"ResourceNotExists"}) && strings.EqualFold(subscriptionStatus, "Creating") {
			return true
		}
		if siteCorrected || client.IsInternationalAccount() || !errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
			return false
		}
		siteCorrected = true
		endpoint = config.BssOpenAPIEndpointInternational
		return true
	}), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, false, endpoint)
	})
	logs.AddDebug(action, response, request)
	if err == nil || errs.IsExpectedErrors(err, []string{"ExistRefundingOrderError"}) {
		return nil
	}
	if errs.IsExpectedErrors(err, []string{"ResourceNotExists"}) {
		if _, describeErr := rdsServiceV2.DescribeRdsCustomContext(ctx, time.Until(deadline), d.Id()); describeErr != nil {
			if isRdsCustomNotFoundError(describeErr) {
				return nil
			}
			return errs.WrapError(describeErr)
		}
		return errs.WrapError(fmt.Errorf("RefundInstance returned ResourceNotExists while RDS Custom instance %s still exists and subscription status is %s", d.Id(), subscriptionStatus))
	}
	return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
}

func rdsCustomSubscriptionProductType(ctx context.Context, d *schema.ResourceData, client *client.AliyunClient, timeout time.Duration) (string, string, error) {
	row, err := bssopenapi.NewBssOpenApiService(client).QueryAvailableInstancesWithoutProductTypeContext(ctx, timeout, d.Id(), "", "rds", "rds")
	if err != nil {
		return "", "", err
	}
	if fmt.Sprint(row["InstanceID"]) != d.Id() || fmt.Sprint(row["ProductCode"]) != "rds" || fmt.Sprint(row["SubscriptionType"]) != "Subscription" {
		return "", "", errs.WrapError(fmt.Errorf("RDS Custom subscription identity mismatch for %s", d.Id()))
	}
	if region := fmt.Sprint(row["Region"]); region != "" && region != "<nil>" && region != client.RegionId {
		return "", "", errs.WrapError(fmt.Errorf("RDS Custom subscription region mismatch for %s", d.Id()))
	}
	productType := fmt.Sprint(row["ProductType"])
	if productType == "" || productType == "<nil>" {
		return "", "", errs.WrapError(fmt.Errorf("RDS Custom subscription product type is empty for %s", d.Id()))
	}
	return productType, fmt.Sprint(row["Status"]), nil
}

func rdsCustomUserDataContent(value string, base64Encoded bool) (string, bool) {
	if !base64Encoded {
		return value, true
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return "", false
	}
	return string(decoded), true
}

func rdsCustomUserDataStateValue(apiBase64 string, userDataInBase64 bool) string {
	if userDataInBase64 {
		return apiBase64
	}
	normalized, ok := rdsCustomUserDataContent(apiBase64, true)
	if !ok {
		return apiBase64
	}
	return normalized
}

func suppressRdsCustomUserDataDiffForModes(old, new string, oldBase64, newBase64 bool) bool {
	oldContent, oldOK := rdsCustomUserDataContent(old, oldBase64)
	newContent, newOK := rdsCustomUserDataContent(new, newBase64)
	return oldOK && newOK && oldContent == newContent
}

func suppressRdsCustomUserDataDiff(_ string, old string, new string, d *schema.ResourceData) bool {
	oldBase64, newBase64 := d.GetChange("user_data_in_base64")
	return suppressRdsCustomUserDataDiffForModes(old, new, oldBase64.(bool), newBase64.(bool))
}

func rdsCustomScheduledInstanceTypeChange(d *schema.ResourceData) bool {
	if d.Get("reboot_when_finished").(bool) {
		return false
	}
	rebootTime, ok := d.GetOk("reboot_time")
	if !ok {
		return false
	}
	parsedRebootTime, err := time.Parse("2006-01-02T15:04Z", rebootTime.(string))
	return err == nil && time.Until(parsedRebootTime) > 0
}

func rdsCustomInstanceTypeStateValue(d *schema.ResourceData, apiInstanceType string) string {
	configuredInstanceType := fmt.Sprint(d.Get("instance_type"))
	if configuredInstanceType != "" && rdsCustomScheduledInstanceTypeChange(d) {
		return configuredInstanceType
	}
	return apiInstanceType
}

func validateRdsCustomRebootSchedule(d *schema.ResourceData) error {
	if d.IsNewResource() || !d.HasChange("instance_type") || d.Get("reboot_when_finished").(bool) || fmt.Sprint(d.Get("status")) != "Running" {
		return nil
	}
	rebootTime, ok := d.GetOk("reboot_time")
	if !ok {
		return errs.WrapError(fmt.Errorf("reboot_time is required when reboot_when_finished is false and the instance is Running"))
	}
	parsedRebootTime, err := time.Parse("2006-01-02T15:04Z", rebootTime.(string))
	if err != nil {
		return errs.WrapError(err)
	}
	remaining := time.Until(parsedRebootTime)
	if remaining <= 0 || remaining > 48*time.Hour {
		return errs.WrapError(fmt.Errorf("reboot_time must be within the next 48 hours"))
	}
	return nil
}

func validateRdsCustomRebootTime(value interface{}, key string) (warnings []string, errors []error) {
	text := value.(string)
	if text == "" {
		return warnings, errors
	}
	if _, err := time.Parse("2006-01-02T15:04Z", text); err != nil {
		errors = append(errors, fmt.Errorf("%s must use UTC format yyyy-MM-ddTHH:mmZ: %v", key, err))
	}
	return warnings, errors
}

func rdsCustomSortDataDisks(d *schema.ResourceData, disks []map[string]interface{}) {
	prior := convert.ConvertToInterfaceArray(d.Get("data_disk"))
	if len(prior) < 2 || len(disks) < 2 {
		return
	}
	sort.SliceStable(disks, func(i, j int) bool {
		iIndex, jIndex := len(prior), len(prior)
		for index, priorRaw := range prior {
			priorDisk := priorRaw.(map[string]interface{})
			if rdsCustomDataDiskMatches(disks[i], priorDisk) {
				iIndex = index
			}
			if rdsCustomDataDiskMatches(disks[j], priorDisk) {
				jIndex = index
			}
		}
		return iIndex < jIndex
	})
}

func rdsCustomPriorDataDisk(d *schema.ResourceData, apiDisk map[string]interface{}) map[string]interface{} {
	for _, priorRaw := range convert.ConvertToInterfaceArray(d.Get("data_disk")) {
		prior := priorRaw.(map[string]interface{})
		if rdsCustomDataDiskMatches(apiDisk, prior) {
			return prior
		}
	}
	return nil
}

func rdsCustomDataDiskMatches(apiDisk, priorDisk map[string]interface{}) bool {
	for _, field := range []string{"device", "snapshot_id", "category", "performance_level"} {
		prior := rdsCustomDataDiskValue(priorDisk, field)
		if prior != "" && prior != "<nil>" && rdsCustomDataDiskValue(apiDisk, field) != prior {
			return false
		}
	}
	priorSize := rdsCustomDataDiskValue(priorDisk, "size")
	if priorSize == "" || priorSize == "<nil>" {
		return true
	}
	apiSize := rdsCustomDataDiskValue(apiDisk, "size")
	if snapshotId := rdsCustomDataDiskValue(priorDisk, "snapshot_id"); snapshotId != "" && snapshotId != "<nil>" {
		priorValue, priorErr := strconv.Atoi(priorSize)
		apiValue, apiErr := strconv.Atoi(apiSize)
		return priorErr == nil && apiErr == nil && apiValue >= priorValue
	}
	return apiSize == priorSize
}

func rdsCustomDataDiskValue(disk map[string]interface{}, field string) string {
	if value, ok := disk[field]; ok {
		return fmt.Sprint(value)
	}
	normalizedField := strings.ToLower(strings.ReplaceAll(field, "_", ""))
	for key, value := range disk {
		if strings.ToLower(strings.ReplaceAll(key, "_", "")) == normalizedField {
			return fmt.Sprint(value)
		}
	}
	return ""
}
