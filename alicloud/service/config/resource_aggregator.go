// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package config

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAggregator() *schema.Resource {
	tagsSchema := tags.TagsSchemaWithElements()
	tagsSchema.ValidateFunc = validateAggregatorTags
	return &schema.Resource{
		Create: ResourceAggregatorCreate,
		Read:   ResourceAggregatorRead,
		Update: ResourceAggregatorUpdate,
		Delete: ResourceAggregatorDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"aggregator_accounts": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"account_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"account_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"ResourceDirectory"}, false),
						},
						"account_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"aggregator_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"aggregator_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"create_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Required: true,
			},
			"folder_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tagsSchema,
		},
	}
}

func ResourceAggregatorCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateAggregator"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("aggregator_accounts"); ok {
		aggregatorAccountsMapsArray := make([]interface{}, 0)
		for _, dataLoop := range convert.ConvertToInterfaceArray(v) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["AccountName"] = dataLoopTmp["account_name"]
			dataLoopMap["AccountId"] = dataLoopTmp["account_id"]
			dataLoopMap["AccountType"] = dataLoopTmp["account_type"]
			aggregatorAccountsMapsArray = append(aggregatorAccountsMapsArray, dataLoopMap)
		}
		aggregatorAccountsMapsJson, err := json.Marshal(aggregatorAccountsMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["AggregatorAccounts"] = string(aggregatorAccountsMapsJson)
	}

	if v, ok := d.GetOk("folder_id"); ok {
		request["FolderId"] = v
	}
	if v, ok := d.GetOk("aggregator_type"); ok {
		request["AggregatorType"] = v
	}
	request["Description"] = d.Get("description")
	request["AggregatorName"] = d.Get("aggregator_name")
	if v, ok := d.GetOk("tags"); ok {
		tagMapsArray := tags.ConvertTags(v.(map[string]interface{}))
		tagMapsJson, jsonErr := json.Marshal(tagMapsArray)
		if jsonErr != nil {
			return errs.WrapError(jsonErr)
		}
		request["Tag"] = string(tagMapsJson)
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Config", "2020-09-07", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_config_aggregator", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["AggregatorId"]))

	configServiceV2 := NewConfigServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"1"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, configServiceV2.DescribeAsyncConfigAggregatorStateRefreshFunc(d, response, "$.Aggregator.AggregatorStatus", []string{}))
	if jobDetail, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id(), jobDetail)
	}

	return ResourceAggregatorRead(d, meta)
}

func ResourceAggregatorRead(d *schema.ResourceData, meta interface{}) error {
	configServiceV2 := NewConfigServiceV2(meta.(*client.AliyunClient))
	return resourceAggregatorRead(d, configServiceV2.DescribeConfigAggregator)
}

func resourceAggregatorRead(d *schema.ResourceData, describe func(id string) (map[string]interface{}, error)) error {
	objectRaw, err := describe(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_config_aggregator DescribeConfigAggregator Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("aggregator_name", objectRaw["AggregatorName"])
	d.Set("aggregator_type", objectRaw["AggregatorType"])

	createTime, err := strconv.ParseInt(objectRaw["AggregatorCreateTimestamp"].(json.Number).String(), 10, 64)
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("create_time", createTime)

	d.Set("description", objectRaw["Description"])
	d.Set("folder_id", objectRaw["FolderId"])
	d.Set("status", convertConfigAggregatorAggregatorAggregatorStatusResponse(objectRaw["AggregatorStatus"]))

	aggregatorAccountsRaw := objectRaw["AggregatorAccounts"]
	aggregatorAccountsMaps := make([]map[string]interface{}, 0)
	if aggregatorAccountsRaw != nil {
		for _, aggregatorAccountsChildRaw := range convert.ConvertToInterfaceArray(aggregatorAccountsRaw) {
			aggregatorAccountsMap := make(map[string]interface{})
			aggregatorAccountsChildRaw := aggregatorAccountsChildRaw.(map[string]interface{})
			aggregatorAccountsMap["account_id"] = aggregatorAccountsChildRaw["AccountId"]
			aggregatorAccountsMap["account_name"] = aggregatorAccountsChildRaw["AccountName"]
			aggregatorAccountsMap["account_type"] = aggregatorAccountsChildRaw["AccountType"]

			aggregatorAccountsMaps = append(aggregatorAccountsMaps, aggregatorAccountsMap)
		}
	}
	if err := d.Set("aggregator_accounts", aggregatorAccountsMaps); err != nil {
		return err
	}
	configuredTags, _ := d.Get("tags").(map[string]interface{})
	if err := d.Set("tags", aggregatorTagsToMap(objectRaw["Tags"], configuredTags)); err != nil {
		return err
	}

	return nil
}

func ResourceAggregatorUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	deadline, _ := opCtx.Deadline()
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	action := "UpdateAggregator"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["AggregatorId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if d.HasChange("aggregator_accounts") {
		update = true
	}
	if v, ok := d.GetOk("aggregator_accounts"); ok && d.Get("aggregator_type") == "CUSTOM" {
		aggregatorAccountsMapsArray := make([]interface{}, 0)
		for _, dataLoop := range convert.ConvertToInterfaceArray(v) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["AccountName"] = dataLoopTmp["account_name"]
			dataLoopMap["AccountId"] = dataLoopTmp["account_id"]
			dataLoopMap["AccountType"] = dataLoopTmp["account_type"]
			aggregatorAccountsMapsArray = append(aggregatorAccountsMapsArray, dataLoopMap)
		}
		aggregatorAccountsMapsJson, err := json.Marshal(aggregatorAccountsMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["AggregatorAccounts"] = string(aggregatorAccountsMapsJson)
	}

	if d.HasChange("folder_id") {
		update = true
	}
	if v, ok := d.GetOk("folder_id"); ok {
		request["FolderId"] = v
	}

	if d.HasChange("description") {
		update = true
	}
	request["Description"] = d.Get("description")
	if d.HasChange("aggregator_name") {
		update = true
	}
	request["AggregatorName"] = d.Get("aggregator_name")
	if update {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errs.WrapErrorf(context.DeadlineExceeded, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(remaining), helper.DefaultWritePolicy().WithExtraCodes("AggregatorAlreadyPending"), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(opCtx, "Config", "2020-09-07", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if err := setAggregatorTags(d, client, opCtx, deadline); err != nil {
		return err
	}

	configServiceV2 := NewConfigServiceV2(client)
	return resourceAggregatorRead(d, func(id string) (map[string]interface{}, error) {
		return configServiceV2.DescribeConfigAggregatorWithContext(opCtx, id)
	})
}

func ResourceAggregatorDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteAggregators"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["AggregatorIds"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Config", "2020-09-07", action, query, request, true)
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
		if errs.IsExpectedErrors(err, []string{"Invalid.AggregatorIds.Empty", "AccountNotExisted"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// setAggregatorTags synchronizes the resource tags through the Config tag
// service. UpdateAggregator declares its own Tag parameter but the parameter is
// deprecated and has no effect, so tag changes are applied via
// TagResources/UntagResources against ResourceType "ACS::Config::Aggregator".
func setAggregatorTags(d *schema.ResourceData, client *client.AliyunClient, opCtx context.Context, deadline time.Time) error {
	if !d.HasChange("tags") {
		return nil
	}
	o, n := d.GetChange("tags")
	oldTags := o.(map[string]interface{})
	newTags := n.(map[string]interface{})

	removedTagKeys := make([]string, 0)
	for key := range oldTags {
		if _, ok := newTags[key]; !ok {
			removedTagKeys = append(removedTagKeys, key)
		}
	}
	if len(removedTagKeys) > 0 {
		action := "UntagResources"
		request := make(map[string]interface{})
		query := make(map[string]interface{})
		request["RegionId"] = client.RegionId
		request["ResourceType"] = "ACS::Config::Aggregator"
		request["ResourceId.1"] = d.Id()
		for i, key := range removedTagKeys {
			request[fmt.Sprintf("TagKey.%d", i+1)] = key
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errs.WrapErrorf(context.DeadlineExceeded, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(remaining), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(opCtx, "Config", "2020-09-07", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if len(newTags) > 0 {
		action := "TagResources"
		request := make(map[string]interface{})
		query := make(map[string]interface{})
		request["RegionId"] = client.RegionId
		request["ResourceType"] = "ACS::Config::Aggregator"
		request["ResourceId.1"] = d.Id()
		tagMapsJson, jsonErr := json.Marshal(tags.ConvertTags(newTags))
		if jsonErr != nil {
			return errs.WrapError(jsonErr)
		}
		request["Tag"] = string(tagMapsJson)
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errs.WrapErrorf(context.DeadlineExceeded, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(remaining), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(opCtx, "Config", "2020-09-07", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return nil
}

// aggregatorTagsToMap keeps every API-legal user tag declared in the current
// configuration in state, including sae.do.not.delete punctuation variants
// that the shared TagsToMap helper filters out. Reserved keys not declared by
// the user stay filtered, so importing or reading a service-managed SAE tag
// cannot create a drift that a later Update would delete through UntagResources.
func aggregatorTagsToMap(raw interface{}, configuredTags map[string]interface{}) map[string]interface{} {
	result := tags.TagsToMap(raw)
	for _, item := range convert.ConvertToInterfaceArray(raw) {
		tag, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := tag["TagKey"].(string)
		if key == "" {
			continue
		}
		if _, exists := result[key]; exists {
			continue
		}
		if _, configured := configuredTags[key]; !configured {
			continue
		}
		if value, exists := tag["TagValue"]; exists {
			result[key] = value
		}
	}
	return result
}

func validateAggregatorTags(v interface{}, _ string) ([]string, []error) {
	tagMap, ok := v.(map[string]interface{})
	if !ok {
		return nil, []error{fmt.Errorf("expected tags to be a map, got %T", v)}
	}
	errs := make([]error, 0)
	if len(tagMap) > 20 {
		errs = append(errs, fmt.Errorf("tags supports up to 20 tags, got %d", len(tagMap)))
	}
	for key, rawValue := range tagMap {
		if strings.HasPrefix(key, "aliyun") || strings.HasPrefix(key, "acs:") {
			errs = append(errs, fmt.Errorf("tag key %q cannot start with \"aliyun\" or \"acs:\"", key))
		}
		if strings.Contains(key, "http://") || strings.Contains(key, "https://") {
			errs = append(errs, fmt.Errorf("tag key %q cannot contain \"http://\" or \"https://\"", key))
		}
		if key == "" {
			errs = append(errs, fmt.Errorf("tag key cannot be empty"))
			continue
		}
		if utf8.RuneCountInString(key) > 128 {
			errs = append(errs, fmt.Errorf("tag key %q must be 128 characters or fewer", key))
		}
		value, ok := rawValue.(string)
		if !ok {
			continue
		}
		if strings.HasPrefix(value, "aliyun") || strings.HasPrefix(value, "acs:") {
			errs = append(errs, fmt.Errorf("tag value for key %q cannot start with \"aliyun\" or \"acs:\"", key))
		}
		if strings.Contains(value, "http://") || strings.Contains(value, "https://") {
			errs = append(errs, fmt.Errorf("tag value for key %q cannot contain \"http://\" or \"https://\"", key))
		}
		if utf8.RuneCountInString(value) > 128 {
			errs = append(errs, fmt.Errorf("tag value for key %q must be 128 characters or fewer", key))
		}
	}
	return nil, errs
}

func convertConfigAggregatorAggregatorAggregatorStatusResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "0":
		return "Creating"
	case "1":
		return "Normal"
	case "2":
		return "Deleting"
	}
	return source
}

func convertConfigAggregatorStatusResponse(source interface{}) interface{} {
	switch source {
	case 0:
		return "Creating"
	case 2:
		return "Deleting"
	case 1:
		return "Normal"
	}
	return ""
}
