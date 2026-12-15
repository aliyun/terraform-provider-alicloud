// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package ecs

import (
	"fmt"
	"log"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudEcsAutoSnapshotPolicy() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEcsAutoSnapshotPolicyCreate,
		Read:   resourceAliCloudEcsAutoSnapshotPolicyRead,
		Update: resourceAliCloudEcsAutoSnapshotPolicyUpdate,
		Delete: resourceAliCloudEcsAutoSnapshotPolicyDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"association_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"auto_snapshot_policy_name": {
				Type:          schema.TypeString,
				Optional:      true,
				ConflictsWith: []string{"name"},
				Computed:      true,
			},
			"copied_snapshots_retention_days": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"copy_encryption_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"kms_key_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"encrypted": {
							Type:     schema.TypeBool,
							Optional: true,
							//Computed: true,
						},
					},
				},
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_cross_region_copy": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"repeat_weekdays": {
				Type:     schema.TypeList,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				//Computed: true,
			},
			"retention_days": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"target_copy_regions": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"target_tags": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"tag_key": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"tag_value": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"time_points": {
				Type:     schema.TypeList,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"name": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field `name` has been deprecated from provider version 1.236.0. New field `auto_snapshot_policy_name` instead.",
			},
		},
	}
}

func resourceAliCloudEcsAutoSnapshotPolicyCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)

	action := "CreateAutoSnapshotPolicy"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["regionId"] = client.RegionId

	if v, ok := d.GetOk("association_type"); ok {
		request["AssociationType"] = v
	}
	if v, ok := d.GetOk("name"); ok || d.HasChange("name") {
		request["autoSnapshotPolicyName"] = v
	}

	if v, ok := d.GetOk("auto_snapshot_policy_name"); ok {
		request["autoSnapshotPolicyName"] = v
	}
	request["retentionDays"] = d.Get("retention_days")
	if v, ok := d.GetOkExists("enable_cross_region_copy"); ok {
		request["EnableCrossRegionCopy"] = v
	}
	if v, ok := d.GetOkExists("copied_snapshots_retention_days"); ok {
		request["CopiedSnapshotsRetentionDays"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("copy_encryption_configuration"); ok {
		jsonPathResult5, err := jsonpath.Get("$[0].encrypted", v)
		if err == nil && jsonPathResult5 != "" {
			request["CopyEncryptionConfiguration.Encrypted"] = jsonPathResult5
		}
	}
	if v, ok := d.GetOk("copy_encryption_configuration"); ok {
		jsonPathResult6, err := jsonpath.Get("$[0].kms_key_id", v)
		if err == nil && jsonPathResult6 != "" {
			request["CopyEncryptionConfiguration.KMSKeyId"] = jsonPathResult6
		}
	}
	jsonPathResult7, err := jsonpath.Get("$", d.Get("time_points"))
	if err == nil {
		request["timePoints"] = convert.ConvertListToJsonString(jsonPathResult7.([]interface{}))
	}

	jsonPathResult8, err := jsonpath.Get("$", d.Get("repeat_weekdays"))
	if err == nil {
		request["repeatWeekdays"] = convert.ConvertListToJsonString(jsonPathResult8.([]interface{}))
	}

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	if v, ok := d.GetOk("target_copy_regions"); ok {
		jsonPathResult9, err := jsonpath.Get("$", v)
		if err == nil && jsonPathResult9 != "" {
			request["TargetCopyRegions"] = convert.ConvertListToJsonString(jsonPathResult9.(*schema.Set).List())
		}
	}
	if v, ok := d.GetOk("target_tags"); ok {
		targetTagsMapsArray := make([]interface{}, 0)
		for _, dataLoop1 := range convert.ConvertToInterfaceArray(v) {
			dataLoop1Tmp := dataLoop1.(map[string]interface{})
			dataLoop1Map := make(map[string]interface{})
			dataLoop1Map["Key"] = dataLoop1Tmp["tag_key"]
			dataLoop1Map["Value"] = dataLoop1Tmp["tag_value"]
			targetTagsMapsArray = append(targetTagsMapsArray, dataLoop1Map)
		}
		request["TargetTags"] = targetTagsMapsArray
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_auto_snapshot_policy", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["AutoSnapshotPolicyId"]))

	return resourceAliCloudEcsAutoSnapshotPolicyRead(d, meta)
}

func resourceAliCloudEcsAutoSnapshotPolicyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsServiceV2 := ServiceV2{client}

	objectRaw, err := ecsServiceV2.DescribeEcsAutoSnapshotPolicy(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_auto_snapshot_policy DescribeEcsAutoSnapshotPolicy Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["AutoSnapshotPolicyName"] != nil {
		d.Set("auto_snapshot_policy_name", objectRaw["AutoSnapshotPolicyName"])
	}
	if objectRaw["CopiedSnapshotsRetentionDays"] != nil {
		d.Set("copied_snapshots_retention_days", objectRaw["CopiedSnapshotsRetentionDays"])
	}
	if objectRaw["CreationTime"] != nil {
		d.Set("create_time", objectRaw["CreationTime"])
	}
	if objectRaw["EnableCrossRegionCopy"] != nil {
		d.Set("enable_cross_region_copy", objectRaw["EnableCrossRegionCopy"])
	}
	if objectRaw["AssociationType"] != nil {
		d.Set("association_type", objectRaw["AssociationType"])
	}
	if objectRaw["RegionId"] != nil {
		d.Set("region_id", objectRaw["RegionId"])
	}
	if objectRaw["ResourceGroupId"] != nil {
		d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	}
	if objectRaw["RetentionDays"] != nil {
		d.Set("retention_days", objectRaw["RetentionDays"])
	}
	if objectRaw["Status"] != nil {
		d.Set("status", objectRaw["Status"])
	}

	copyEncryptionConfigurationMaps := make([]map[string]interface{}, 0)
	copyEncryptionConfigurationMap := make(map[string]interface{})
	copyEncryptionConfiguration1Raw := make(map[string]interface{})
	if objectRaw["CopyEncryptionConfiguration"] != nil {
		copyEncryptionConfiguration1Raw = objectRaw["CopyEncryptionConfiguration"].(map[string]interface{})
	}
	if len(copyEncryptionConfiguration1Raw) > 0 {
		if copyEncryptionConfiguration1Raw["Encrypted"] != nil {
			copyEncryptionConfigurationMap["encrypted"] = copyEncryptionConfiguration1Raw["Encrypted"]
		}

		if copyEncryptionConfiguration1Raw["KMSKeyId"] != nil {
			copyEncryptionConfigurationMap["kms_key_id"] = copyEncryptionConfiguration1Raw["KMSKeyId"]
		}

		copyEncryptionConfigurationMaps = append(copyEncryptionConfigurationMaps, copyEncryptionConfigurationMap)
	}

	if objectRaw["CopyEncryptionConfiguration"] != nil {
		if err := d.Set("copy_encryption_configuration", copyEncryptionConfigurationMaps); err != nil {
			return err
		}
	}

	tagsMaps, _ := jsonpath.Get("$.Tags.Tag", objectRaw)
	d.Set("tags", tags.TagsToMap(tagsMaps))
	targetTagRaw, _ := jsonpath.Get("$.TargetTags.TargetTag", objectRaw)
	targetTagsMaps := make([]map[string]interface{}, 0)
	if targetTagRaw != nil {
		for _, targetTagChildRaw := range convert.ConvertToInterfaceArray(targetTagRaw) {
			targetTagsMap := make(map[string]interface{})
			targetTagChildRaw := targetTagChildRaw.(map[string]interface{})
			targetTagsMap["tag_key"] = targetTagChildRaw["TagKey"]
			targetTagsMap["tag_value"] = targetTagChildRaw["TagValue"]
			targetTagsMaps = append(targetTagsMaps, targetTagsMap)
		}
	}
	if err := d.Set("target_tags", targetTagsMaps); err != nil {
		return err
	}

	if objectRaw["RepeatWeekdays"] != nil {
		if repeatWeekdays, err := convert.ConvertJsonStringToList(objectRaw["RepeatWeekdays"].(string)); err != nil {
			return errs.WrapError(err)
		} else {
			d.Set("repeat_weekdays", repeatWeekdays)
		}
	}

	if objectRaw["TargetCopyRegions"] != nil {
		if targetCopyRegions, err := convert.ConvertJsonStringToList(objectRaw["TargetCopyRegions"].(string)); err != nil {
			return errs.WrapError(err)
		} else {
			d.Set("target_copy_regions", targetCopyRegions)
		}
	}

	if objectRaw["TimePoints"] != nil {
		if timePoints, err := convert.ConvertJsonStringToList(objectRaw["TimePoints"].(string)); err != nil {
			return errs.WrapError(err)
		} else {
			d.Set("time_points", timePoints)
		}
	}

	d.Set("name", d.Get("auto_snapshot_policy_name"))
	return nil
}

func resourceAliCloudEcsAutoSnapshotPolicyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	action := "ModifyAutoSnapshotPolicyEx"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["autoSnapshotPolicyId"] = d.Id()
	request["regionId"] = client.RegionId
	if d.HasChange("retention_days") {
		update = true
	}
	request["retentionDays"] = d.Get("retention_days")
	if d.HasChange("repeat_weekdays") {
		update = true
	}
	jsonPathResult1, err := jsonpath.Get("$", d.Get("repeat_weekdays"))
	if err == nil {
		request["repeatWeekdays"] = convert.ConvertListToJsonString(jsonPathResult1.([]interface{}))
	}

	if d.HasChange("time_points") {
		update = true
	}
	jsonPathResult2, err := jsonpath.Get("$", d.Get("time_points"))
	if err == nil {
		request["timePoints"] = convert.ConvertListToJsonString(jsonPathResult2.([]interface{}))
	}

	if d.HasChange("copied_snapshots_retention_days") {
		update = true
		request["CopiedSnapshotsRetentionDays"] = d.Get("copied_snapshots_retention_days")
	}

	if d.HasChange("enable_cross_region_copy") {
		update = true
	}
	if v, ok := d.GetOkExists("enable_cross_region_copy"); ok {
		request["EnableCrossRegionCopy"] = v
	}

	if d.HasChange("target_copy_regions") {
		update = true
	}
	if v, ok := d.GetOk("target_copy_regions"); ok {
		jsonPathResult9, err := jsonpath.Get("$", v)
		if err == nil && jsonPathResult9 != "" {
			request["TargetCopyRegions"] = convert.ConvertListToJsonString(jsonPathResult9.(*schema.Set).List())
		}
	}

	if d.HasChange("target_tags") {
		update = true
		v := d.Get("target_tags")
		targetTagsMapsArray := make([]interface{}, 0)
		for _, dataLoop := range convert.ConvertToInterfaceArray(v) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["Key"] = dataLoopTmp["tag_key"]
			dataLoopMap["Value"] = dataLoopTmp["tag_value"]
			targetTagsMapsArray = append(targetTagsMapsArray, dataLoopMap)
		}
		request["TargetTags"] = targetTagsMapsArray
	}

	if d.HasChange("name") {
		update = true
		request["autoSnapshotPolicyName"] = d.Get("name")
	}

	if d.HasChange("auto_snapshot_policy_name") {
		update = true
		request["autoSnapshotPolicyName"] = d.Get("auto_snapshot_policy_name")
	}

	if d.HasChange("copy_encryption_configuration.0.encrypted") {
		update = true
	}
	if v, ok := d.GetOk("copy_encryption_configuration"); ok {
		jsonPathResult5, err := jsonpath.Get("$[0].encrypted", v)
		if err == nil && jsonPathResult5 != "" {
			request["CopyEncryptionConfiguration.Encrypted"] = jsonPathResult5
		}
	}

	if d.HasChange("copy_encryption_configuration.0.kms_key_id") {
		update = true
	}
	if v, ok := d.GetOk("copy_encryption_configuration"); ok {
		jsonPathResult6, err := jsonpath.Get("$[0].kms_key_id", v)
		if err == nil && jsonPathResult6 != "" {
			request["CopyEncryptionConfiguration.KMSKeyId"] = jsonPathResult6
		}
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)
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
	action = "JoinResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ResourceType"] = "snapshotpolicy"
	if _, ok := d.GetOk("resource_group_id"); ok && d.HasChange("resource_group_id") {
		update = true
		request["ResourceGroupId"] = d.Get("resource_group_id")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)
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

	if d.HasChange("tags") {
		ecsServiceV2 := ServiceV2{client}
		if err := ecsServiceV2.SetResourceTags(d, "snapshotpolicy"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return resourceAliCloudEcsAutoSnapshotPolicyRead(d, meta)
}

func resourceAliCloudEcsAutoSnapshotPolicyDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*connectivity.AliyunClient)
	action := "DeleteAutoSnapshotPolicy"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["autoSnapshotPolicyId"] = d.Id()
	request["regionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, query, request, true)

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
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
