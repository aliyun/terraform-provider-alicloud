package sls

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudSlsLogStore() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudSlsLogStoreCreate,
		Read:   resourceAliCloudSlsLogStoreRead,
		Update: resourceAliCloudSlsLogStoreUpdate,
		Delete: resourceAliCloudSlsLogStoreDelete,
		CustomizeDiff: func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
			if _, configured := d.GetOk("ingest_processor"); configured && d.Get("telemetry_type") == "Metrics" {
				return fmt.Errorf("ingest_processor is not supported with telemetry_type = Metrics; use alicloud_sls_metric_store instead")
			}
			if _, configured := d.GetOk("multimodal_status"); configured && d.Get("telemetry_type") == "Metrics" {
				return fmt.Errorf("multimodal_status is not supported with telemetry_type = Metrics")
			}
			if _, configured := logStoreEnableModify(d.GetRawConfig()); configured && d.Get("telemetry_type") == "Metrics" {
				return fmt.Errorf("enable_modify is not supported with telemetry_type = Metrics")
			}
			if err := validatePlannedStoreShardingPolicy(d); err != nil {
				return err
			}
			if _, configured := d.GetOk("sharding_policy"); configured && d.Get("telemetry_type") == "Metrics" {
				return fmt.Errorf("sharding_policy is not supported with telemetry_type = Metrics; use alicloud_sls_metric_store instead")
			}
			plan := d.GetRawPlan()
			if plan.IsNull() {
				plan = d.GetRawConfig()
			}
			headers, err := logStoreClientIPHeaders(plan)
			if err != nil {
				return err
			}
			if logStoreResourceGroupConfigured(d.GetRawConfig()) && d.Get("telemetry_type") == "Metrics" {
				return fmt.Errorf("resource_group_id is not supported with telemetry_type = Metrics")
			}
			if err := validateLogStoreClientIPHeaders(headers, d.Get("telemetry_type") == "Metrics", !d.NewValueKnown("append_meta") || d.Get("append_meta").(bool)); err != nil {
				return err
			}
			if !d.NewValueKnown("client_ip_headers") {
				return d.SetNewComputed("client_ip_headers_managed")
			}
			managed := headers != nil
			if rawConfig := d.GetRawConfig(); rawConfig.IsNull() || !rawConfig.IsKnown() {
				_, legacyConfigured := d.GetOk("client_ip_headers")
				managed = headers != nil || (plan.IsNull() && legacyConfigured)
			} else if configuredHeaders, err := logStoreClientIPHeaders(rawConfig); err != nil {
				return err
			} else {
				// SDKv2 treats a null list and an empty list as equivalent, so
				// presence is decided from the raw config.
				managed = configuredHeaders != nil
			}
			if managed || d.Get("client_ip_headers_managed").(bool) {
				return d.SetNew("client_ip_headers_managed", managed)
			}
			return nil
		},
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"append_meta": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"auto_split": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"client_ip_headers": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
					DiffSuppressFunc: func(_, old, new string, _ *schema.ResourceData) bool {
						return strings.EqualFold(old, new)
					},
				},
			},
			"client_ip_headers_managed": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"enable_modify": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"enable_web_tracking": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"encrypt_conf": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"encrypt_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"enable": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"user_cmk_info": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"cmk_key_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"region_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"arn": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
					},
				},
			},
			"hot_ttl": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"infrequent_access_ttl": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"logstore_name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"logstore_name", "name"},
				ForceNew:     true,
			},
			"max_split_shard_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(0, 256),
			},
			"metering_mode": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"mode": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if new == "" {
						return true
					}
					return old != "" && new != "" && old == new
				},
			},
			"ingest_processor": storeProcessorSchema(),
			"multimodal_status": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{string(sls.MultimodalEnabled), string(sls.MultimodalDisabled)}, false),
			},
			"project_name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"project_name", "project"},
				ForceNew:     true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"retention_period": {
				Type:     schema.TypeInt,
				Optional: true,
				Default:  30,
			},
			"shard_count": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if old == "" {
						return false
					}
					return true
				},
				Default: 2,
			},
			"telemetry_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"project": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'project' has been deprecated since provider version 1.215.0. New field 'project_name' instead.",
				ForceNew:   true,
			},
			"name": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'name' has been deprecated since provider version 1.215.0. New field 'logstore_name' instead.",
				ForceNew:   true,
			},
			"sharding_policy": storeShardingPolicySchema(),
			"shards": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"begin_key": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"end_key": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func storeProcessorSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 1,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"processor_id": {Type: schema.TypeString, Required: true},
		}},
	}
}

func storeProcessorID(d *schema.ResourceData) (string, bool) {
	blocks := d.Get("ingest_processor").([]interface{})
	if len(blocks) == 0 || blocks[0] == nil {
		return "", false
	}
	return blocks[0].(map[string]interface{})["processor_id"].(string), true
}

func plannedStoreProcessorChange(d *schema.ResourceData) (string, bool) {
	const key = "ingest_processor"
	plan := d.GetRawPlan()
	if plan.IsNull() {
		id, managed := storeProcessorID(d)
		return id, managed && d.HasChange(key)
	}
	blocks, known := logProjectKnownAttribute(plan, key)
	if !known {
		return "", false
	}
	if previous, ok := logProjectKnownAttribute(d.GetRawState(), key); ok && blocks.RawEquals(previous) {
		return "", false
	}
	if blocks.IsNull() || !blocks.IsWhollyKnown() || blocks.LengthInt() == 0 {
		return "", false
	}
	iter := blocks.ElementIterator()
	iter.Next()
	_, block := iter.Element()
	if block.IsNull() {
		return "", false
	}
	id := block.GetAttr("processor_id")
	if id.IsNull() {
		return "", false
	}
	return id.AsString(), true
}

func storeProcessorFromResponse(id string, value interface{}) (string, error) {
	processor, ok := value.(string)
	if value != nil && !ok {
		return "", fmt.Errorf("invalid processorId returned for %s", id)
	}
	return processor, nil
}

func readStoreProcessor(d *schema.ResourceData, value interface{}) error {
	id, err := storeProcessorFromResponse(d.Id(), value)
	if err != nil {
		return err
	}
	return d.Set("ingest_processor", []map[string]interface{}{{"processor_id": id}})
}

func applyStoreProcessor(client *client.AliyunClient, id, collection, getAction, updateAction, desired string, timeout time.Duration) error {
	_, name, _ := strings.Cut(id, ":")
	path := fmt.Sprintf("/%s/%s", collection, name)
	response, err := slsStoreRequest(client, id, "GET", getAction, path, nil, time.Minute, helper.DefaultReadPolicy())
	if err != nil {
		return err
	}
	current, err := storeProcessorFromResponse(id, response["processorId"])
	if err != nil || current == desired {
		return err
	}
	return updateStoreProcessorAndWait(client, id, collection, getAction, updateAction, desired, timeout)
}

func updateStoreProcessorAndWait(client *client.AliyunClient, id, collection, getAction, updateAction, desired string, timeout time.Duration) error {
	if err := updateStoreProcessor(client, id, updateAction, collection, desired, timeout); err != nil {
		return err
	}
	_, name, _ := strings.Cut(id, ":")
	path := fmt.Sprintf("/%s/%s", collection, name)
	pending := errors.New("processor association did not converge")
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool { return errors.Is(err, pending) })
	return helper.Retry(context.Background(), min(timeout, time.Minute), policy, func() error {
		response, err := doSLSStoreRequest(client, id, "GET", getAction, path, nil)
		if err != nil {
			return err
		}
		current, err := storeProcessorFromResponse(id, response["processorId"])
		if err != nil {
			return err
		}
		if current != desired {
			return fmt.Errorf("%s for %s: %w (got processorId %q, want %q)", updateAction, id, pending, current, desired)
		}
		return nil
	})
}

func updateStoreProcessor(client *client.AliyunClient, id, action, collection, processor string, timeout time.Duration) error {
	_, name, _ := strings.Cut(id, ":")
	path := fmt.Sprintf("/%s/%s/processor", collection, name)
	_, err := slsStoreRequest(client, id, "POST", action, path, map[string]interface{}{"processorName": processor}, timeout, helper.NonIdempotentWritePolicy())
	return err
}

func storeShardingPolicySchema() *schema.Schema {
	keys := func() *schema.Schema {
		return &schema.Schema{Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}}
	}
	return &schema.Schema{
		Type: schema.TypeList, Optional: true, MaxItems: 1,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"enabled":          {Type: schema.TypeBool, Required: true},
			"shard_group_keys": keys(),
			"shard_group_count": {
				Type: schema.TypeInt, Optional: true,
				ValidateFunc: func(value interface{}, key string) ([]string, []error) {
					count := value.(int)
					if count < 1 || count&(count-1) != 0 {
						return nil, []error{fmt.Errorf("%s must be a positive power of two", key)}
					}
					return nil, nil
				},
			},
			"shard_hash_keys": keys(),
			"max_hash_count": {
				Type: schema.TypeInt, Optional: true,
				ValidateFunc: func(value interface{}, key string) ([]string, []error) {
					count := value.(int)
					if count != 1 && count != 2 && count != 4 {
						return nil, []error{fmt.Errorf("%s must be 1, 2, or 4", key)}
					}
					return nil, nil
				},
			},
		}},
	}
}

func validatePlannedStoreShardingPolicy(d *schema.ResourceDiff) error {
	const key = "sharding_policy"
	if !d.NewValueKnown(key) {
		return nil
	}
	if policy, ok := logProjectKnownAttribute(d.GetRawPlan(), key); ok && !policy.IsWhollyKnown() {
		return nil
	}
	shardCount := 0
	if d.NewValueKnown("shard_count") {
		shardCount = d.Get("shard_count").(int)
	}
	_, err := expandStoreShardingPolicy(d.Get(key), shardCount)
	return err
}

func expandStoreShardingPolicy(raw interface{}, shardCount int) (map[string]interface{}, error) {
	blocks := raw.([]interface{})
	if len(blocks) == 0 || blocks[0] == nil {
		return nil, nil
	}
	policy := blocks[0].(map[string]interface{})
	enabled := policy["enabled"].(bool)
	groupKeys := policy["shard_group_keys"].([]interface{})
	hashKeys := policy["shard_hash_keys"].([]interface{})
	groupCount := policy["shard_group_count"].(int)
	maxHashCount := policy["max_hash_count"].(int)
	if !enabled {
		if len(groupKeys) > 0 || len(hashKeys) > 0 || groupCount != 0 || maxHashCount != 0 {
			return nil, fmt.Errorf("sharding_policy with enabled = false must not configure hash settings")
		}
		return map[string]interface{}{"enabled": false}, nil
	}
	for _, keys := range [][]interface{}{groupKeys, hashKeys} {
		if len(keys) == 0 {
			return nil, fmt.Errorf("enabled sharding_policy requires shard_group_keys and shard_hash_keys")
		}
		seen := make(map[string]bool, len(keys))
		for _, key := range keys {
			field, ok := key.(string)
			if !ok || strings.TrimSpace(field) == "" || seen[field] {
				return nil, fmt.Errorf("sharding_policy keys must be non-empty and unique within each list")
			}
			seen[field] = true
		}
	}
	if groupCount < 1 || groupCount&(groupCount-1) != 0 {
		return nil, fmt.Errorf("sharding_policy shard_group_count must be a positive power of two")
	}
	if shardCount > 0 && groupCount >= shardCount {
		return nil, fmt.Errorf("sharding_policy shard_group_count must be less than shard_count")
	}
	if maxHashCount != 1 && maxHashCount != 2 && maxHashCount != 4 {
		return nil, fmt.Errorf("sharding_policy max_hash_count must be 1, 2, or 4")
	}
	return map[string]interface{}{
		"enabled":    true,
		"shardGroup": map[string]interface{}{"keys": groupKeys, "groupCount": groupCount},
		"shardHash":  map[string]interface{}{"keys": hashKeys, "maxHashCount": maxHashCount},
	}, nil
}

func readStoreShardingPolicy(d *schema.ResourceData, raw interface{}) error {
	block := map[string]interface{}{"enabled": false}
	if raw != nil {
		policy, ok := raw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid shardingPolicy returned for %s", d.Id())
		}
		if len(policy) > 0 && policy["enabled"] != false {
			group, groupOK := policy["shardGroup"].(map[string]interface{})
			hash, hashOK := policy["shardHash"].(map[string]interface{})
			if !groupOK || !hashOK {
				return fmt.Errorf("incomplete shardingPolicy returned for %s", d.Id())
			}
			block["enabled"] = true
			block["shard_group_keys"] = group["keys"]
			block["shard_group_count"] = group["groupCount"]
			block["shard_hash_keys"] = hash["keys"]
			block["max_hash_count"] = hash["maxHashCount"]
		}
	}
	return d.Set("sharding_policy", []map[string]interface{}{block})
}

func logStoreEnableModify(config cty.Value) (bool, bool) {
	if config.IsNull() || !config.IsKnown() || !config.Type().IsObjectType() || !config.Type().HasAttribute("enable_modify") {
		return false, false
	}
	value := config.GetAttr("enable_modify")
	if value.IsNull() || !value.IsKnown() {
		return false, false
	}
	return value.True(), true
}

func logStoreResourceGroupConfigured(config cty.Value) bool {
	if config.IsNull() || !config.IsKnown() || !config.Type().IsObjectType() || !config.Type().HasAttribute("resource_group_id") {
		return false
	}
	value := config.GetAttr("resource_group_id")
	return !value.IsNull() && value.IsKnown() && value.AsString() != ""
}

func logStoreClientIPHeaders(object cty.Value) ([]string, error) {
	const name = "client_ip_headers"
	if object.IsNull() || !object.IsKnown() || !object.Type().IsObjectType() || !object.Type().HasAttribute(name) {
		return nil, nil
	}
	value := object.GetAttr(name)
	if value.IsNull() || !value.IsWhollyKnown() {
		return nil, nil
	}
	headers := make([]string, 0, value.LengthInt())
	for iter := value.ElementIterator(); iter.Next(); {
		_, item := iter.Element()
		if item.IsNull() || strings.TrimSpace(item.AsString()) == "" {
			return nil, fmt.Errorf("client_ip_headers must contain non-empty header names")
		}
		headers = append(headers, item.AsString())
	}
	return headers, nil
}

func validateLogStoreClientIPHeaders(headers []string, metrics, appendMeta bool) error {
	if headers != nil && metrics {
		return fmt.Errorf("client_ip_headers is not supported with telemetry_type = Metrics")
	}
	if len(headers) > 0 && !appendMeta {
		return fmt.Errorf("client_ip_headers requires append_meta = true")
	}
	return nil
}

func resourceAliCloudSlsLogStoreCreate(d *schema.ResourceData, meta interface{}) error {
	enableModify, configured := logStoreEnableModify(d.GetRawConfig())
	if headers, err := logStoreClientIPHeaders(d.GetRawConfig()); err != nil {
		return err
	} else if err := validateLogStoreClientIPHeaders(headers, d.Get("telemetry_type") == "Metrics", d.Get("append_meta").(bool)); err != nil {
		return err
	}

	policy, err := expandStoreShardingPolicy(d.Get("sharding_policy"), d.Get("shard_count").(int))
	if err != nil {
		return err
	}
	if v, ok := d.GetOk("telemetry_type"); ok && v == "Metrics" {
		if _, managed := storeProcessorID(d); managed {
			return fmt.Errorf("ingest_processor is not supported with telemetry_type = Metrics; use alicloud_sls_metric_store instead")
		}
		if policy != nil {
			return fmt.Errorf("sharding_policy is not supported with telemetry_type = Metrics; use alicloud_sls_metric_store instead")
		}
		if configured {
			return fmt.Errorf("enable_modify is not supported with telemetry_type = Metrics")
		}
		if _, managed := d.GetOk("multimodal_status"); managed {
			return fmt.Errorf("multimodal_status is not supported with telemetry_type = Metrics")
		}
		if logStoreResourceGroupConfigured(d.GetRawConfig()) {
			return fmt.Errorf("resource_group_id is not supported with telemetry_type = Metrics")
		}
		client := meta.(*client.AliyunClient)
		projectName := d.Get("project_name").(string)
		if v, ok := d.GetOkExists("project"); ok {
			projectName = v.(string)
		}
		logstoreName := d.Get("logstore_name").(string)
		if v, ok := d.GetOkExists("name"); ok {
			logstoreName = v.(string)
		}

		metricStore := buildMetricStore(d)
		var requestinfo *sls.Client
		err := retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
			raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				return nil, slsClient.CreateMetricStoreV2(projectName, metricStore)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InternalServerError", errs.LogClientTimeout}) {
					time.Sleep(10 * time.Second)
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug("CreateMetricStoreV2", raw, requestinfo, map[string]interface{}{
				"project":     projectName,
				"metricStore": metricStore,
			})
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_log_store", "CreateMetricStoreV2", errs.AliyunLogGoSdkERROR)
		}
		d.SetId(fmt.Sprintf("%s%s%s", projectName, COLON_SEPARATED, logstoreName))
		return resourceAliCloudSlsLogStoreUpdate(d, meta)
	}

	client := meta.(*client.AliyunClient)

	action := fmt.Sprintf("/logstores")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	hostMap := make(map[string]*string)
	request = make(map[string]interface{})
	request["logstoreName"] = d.Get("logstore_name")
	if policy != nil {
		request["shardingPolicy"] = policy
	}
	hostMap["project"] = helper.StringPointer(d.Get("project_name").(string))
	if v, ok := d.GetOkExists("project"); ok {
		hostMap["project"] = tea.String(v.(string))
	}
	if v, ok := d.GetOkExists("name"); ok {
		request["logstoreName"] = v
	}

	request["shardCount"] = 2
	if v, ok := d.GetOkExists("shard_count"); ok {
		request["shardCount"] = v
	}
	if v, ok := d.GetOk("auto_split"); ok {
		request["autoSplit"] = v
	}
	if v, ok := d.GetOk("append_meta"); ok {
		request["appendMeta"] = v
	}
	if v, ok := d.GetOk("telemetry_type"); ok {
		request["telemetryType"] = v
	}
	if v, ok := d.GetOk("hot_ttl"); ok {
		request["hot_ttl"] = v
	}
	if v, ok := d.GetOk("mode"); ok {
		request["mode"] = v
	}
	objectDataLocalMap := make(map[string]interface{})

	if v := d.Get("encrypt_conf"); !helper.IsNil(v) {
		enable1, _ := jsonpath.Get("$[0].enable", d.Get("encrypt_conf"))
		if enable1 != nil && enable1 != "" {
			objectDataLocalMap["enable"] = enable1
		}
		encryptType, _ := jsonpath.Get("$[0].encrypt_type", d.Get("encrypt_conf"))
		if encryptType != nil && encryptType != "" {
			objectDataLocalMap["encrypt_type"] = encryptType
		}
		user_cmk_info := make(map[string]interface{})
		cmkKeyId, _ := jsonpath.Get("$[0].user_cmk_info[0].cmk_key_id", d.Get("encrypt_conf"))
		if cmkKeyId != nil && cmkKeyId != "" {
			user_cmk_info["cmk_key_id"] = cmkKeyId
		}
		arn1, _ := jsonpath.Get("$[0].user_cmk_info[0].arn", d.Get("encrypt_conf"))
		if arn1 != nil && arn1 != "" {
			user_cmk_info["arn"] = arn1
		}
		regionId, _ := jsonpath.Get("$[0].user_cmk_info[0].region_id", d.Get("encrypt_conf"))
		if regionId != nil && regionId != "" {
			user_cmk_info["region_id"] = regionId
		}

		user_cmk_info_map, _ := jsonpath.Get("$[0].user_cmk_info[0]", v)
		if !helper.IsNil(user_cmk_info_map) {
			objectDataLocalMap["user_cmk_info"] = user_cmk_info
		}

		request["encrypt_conf"] = objectDataLocalMap
	}

	request["ttl"] = 30
	if v, ok := d.GetOk("retention_period"); ok {
		request["ttl"] = v
	}
	if v, ok := d.GetOk("max_split_shard_count"); ok {
		request["maxSplitShard"] = v
	}
	if v, ok := d.GetOk("enable_web_tracking"); ok {
		request["enable_tracking"] = v
	}
	if configured {
		request["enableModify"] = enableModify
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["resourceGroupId"] = v
	}
	if processor, managed := storeProcessorID(d); managed && processor != "" {
		request["processorId"] = processor
	}
	if v, ok := d.GetOk("infrequent_access_ttl"); ok {
		infrequentTTL := v.(int)
		if infrequentTTL != 0 {
			request["infrequentAccessTTL"] = v
		}
	}

	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.Do("Sls", helper.RoaParam("POST", "2020-12-30", "CreateLogStore", action), query, body, nil, hostMap, false)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_log_store", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", *hostMap["project"], request["logstoreName"]))

	return resourceAliCloudSlsLogStoreUpdate(d, meta)
}

func resourceAliCloudSlsLogStoreRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slsServiceV2 := Service{client}

	objectRaw, err := slsServiceV2.DescribeSlsLogStore(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_log_store DescribeSlsLogStore Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["appendMeta"] != nil {
		d.Set("append_meta", objectRaw["appendMeta"])
	}
	if objectRaw["autoSplit"] != nil {
		d.Set("auto_split", objectRaw["autoSplit"])
	}
	if objectRaw["createTime"] != nil {
		d.Set("create_time", objectRaw["createTime"])
	}
	if value := objectRaw["enableModify"]; value != nil {
		if err := d.Set("enable_modify", value); err != nil {
			return errs.WrapError(err)
		}
	}
	if objectRaw["enable_tracking"] != nil {
		d.Set("enable_web_tracking", objectRaw["enable_tracking"])
	}
	if objectRaw["hot_ttl"] != nil {
		d.Set("hot_ttl", objectRaw["hot_ttl"])
	}
	if objectRaw["infrequentAccessTTL"] != nil {
		d.Set("infrequent_access_ttl", objectRaw["infrequentAccessTTL"])
	}
	if objectRaw["maxSplitShard"] != nil {
		d.Set("max_split_shard_count", objectRaw["maxSplitShard"])
	}
	if objectRaw["mode"] != nil {
		d.Set("mode", objectRaw["mode"])
	}
	if objectRaw["ttl"] != nil {
		d.Set("retention_period", objectRaw["ttl"])
	}
	if objectRaw["shardCount"] != nil {
		d.Set("shard_count", objectRaw["shardCount"])
	}
	if objectRaw["telemetryType"] != nil {
		d.Set("telemetry_type", objectRaw["telemetryType"])
	}
	if d.Get("telemetry_type") != "Metrics" {
		if _, managed := storeProcessorID(d); managed {
			if err := readStoreProcessor(d, objectRaw["processorId"]); err != nil {
				return err
			}
		}
		if _, managed := d.GetOk("sharding_policy"); managed {
			if err := readStoreShardingPolicy(d, objectRaw["shardingPolicy"]); err != nil {
				return err
			}
		}
		if d.Get("multimodal_status").(string) != "" {
			status, err := readLogStoreMultimodalStatus(client, d.Id())
			if err != nil {
				return err
			}
			if err := d.Set("multimodal_status", status); err != nil {
				return err
			}
		}
		if value := objectRaw["resourceGroupId"]; value != nil {
			groupID, ok := value.(string)
			if !ok {
				return fmt.Errorf("GetLogStore for %s returned an invalid resourceGroupId", d.Id())
			}
			// 缺失或空值不能用来清除已有的 ForceNew 状态。
			if groupID != "" {
				if err := d.Set("resource_group_id", groupID); err != nil {
					return errs.WrapError(err)
				}
			}
		}
	}
	if objectRaw["logstoreName"] != nil {
		d.Set("logstore_name", objectRaw["logstoreName"])
	}

	encryptConfMaps := make([]map[string]interface{}, 0)
	encryptConfMap := make(map[string]interface{})
	encrypt_conf1Raw := make(map[string]interface{})
	if objectRaw["encrypt_conf"] != nil {
		encrypt_conf1Raw = objectRaw["encrypt_conf"].(map[string]interface{})
	}
	if len(encrypt_conf1Raw) > 0 {
		encryptConfMap["enable"] = encrypt_conf1Raw["enable"]
		encryptConfMap["encrypt_type"] = encrypt_conf1Raw["encrypt_type"]

		userCmkInfoMaps := make([]map[string]interface{}, 0)
		userCmkInfoMap := make(map[string]interface{})
		user_cmk_info1Raw := make(map[string]interface{})
		if encrypt_conf1Raw["user_cmk_info"] != nil {
			user_cmk_info1Raw = encrypt_conf1Raw["user_cmk_info"].(map[string]interface{})
		}
		if len(user_cmk_info1Raw) > 0 {
			userCmkInfoMap["arn"] = user_cmk_info1Raw["arn"]
			userCmkInfoMap["cmk_key_id"] = user_cmk_info1Raw["cmk_key_id"]
			userCmkInfoMap["region_id"] = user_cmk_info1Raw["region_id"]

			userCmkInfoMaps = append(userCmkInfoMaps, userCmkInfoMap)
		}
		encryptConfMap["user_cmk_info"] = userCmkInfoMaps
		encryptConfMaps = append(encryptConfMaps, encryptConfMap)
	}
	if objectRaw["encrypt_conf"] != nil {
		if err := d.Set("encrypt_conf", encryptConfMaps); err != nil {
			return err
		}
	}

	objectRaw, err = slsServiceV2.DescribeGetLogStoreMeteringMode(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	if objectRaw["meteringMode"] != nil {
		d.Set("metering_mode", objectRaw["meteringMode"])
	}

	parts := strings.Split(d.Id(), ":")
	d.Set("project_name", parts[0])
	d.Set("logstore_name", parts[1])

	d.Set("project", d.Get("project_name"))
	d.Set("name", d.Get("logstore_name"))
	logService := Service{client}
	object, err := logService.DescribeLogStore(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return err
	}
	var shards []*sls.Shard
	err = retry.Retry(d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		shards, err = object.ListShards()
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalServerError"}) {
				time.Sleep(10 * time.Second)
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("ListShards", shards)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_log_store", "ListShards", errs.AliyunLogGoSdkERROR)
	}
	var shardList []map[string]interface{}
	for _, s := range shards {
		mapping := map[string]interface{}{
			"id":        s.ShardID,
			"status":    s.Status,
			"begin_key": s.InclusiveBeginKey,
			"end_key":   s.ExclusiveBeginKey,
		}
		shardList = append(shardList, mapping)
	}
	d.Set("shards", shardList)

	if !d.Get("client_ip_headers_managed").(bool) || d.Get("telemetry_type") == "Metrics" {
		if _, tracked := d.GetOk("client_ip_headers"); tracked {
			return d.Set("client_ip_headers", nil)
		}
		return nil
	}
	tracked := d.Get("client_ip_headers").([]interface{})
	result, err := logStoreHeaderConfig(client, parts[0], parts[1], "GET", "GetLogStoreConfig", nil, time.Minute)
	if err != nil {
		return err
	}
	var observed []interface{}
	if raw := result["clientIpHeaders"]; raw != nil {
		var ok bool
		observed, ok = raw.([]interface{})
		if !ok {
			return fmt.Errorf("GetLogStoreConfig for %s returned invalid clientIpHeaders", d.Id())
		}
	}
	headers := make([]string, 0, len(observed))
	for i, value := range observed {
		header, ok := value.(string)
		if !ok {
			return fmt.Errorf("GetLogStoreConfig for %s returned a non-string header", d.Id())
		}
		// Preserve the spelling already in Terraform when SLS only normalizes case.
		if i < len(tracked) && strings.EqualFold(header, tracked[i].(string)) {
			header = tracked[i].(string)
		}
		headers = append(headers, header)
	}
	return d.Set("client_ip_headers", headers)
}

func logStoreHeaderConfig(client *client.AliyunClient, project, logstore, method, action string, headers []string, timeout time.Duration) (map[string]interface{}, error) {
	path := fmt.Sprintf("/logstores/%s/config", logstore)
	id := project + ":" + logstore
	if method == "PUT" {
		return slsStoreRequest(client, id, method, action, path, map[string]interface{}{"clientIpHeaders": headers}, timeout, helper.DefaultWritePolicy())
	}
	return slsStoreRequest(client, id, method, action, path, nil, timeout, helper.DefaultReadPolicy())
}

func logStoreMultimodalPath(id string) string {
	_, name, _ := strings.Cut(id, ":")
	return "/logstores/" + name + "/multimodalconfiguration"
}

func readLogStoreMultimodalStatus(client *client.AliyunClient, id string) (string, error) {
	response, err := slsStoreRequest(client, id, "GET", "GetLogStoreMultimodalConfiguration", logStoreMultimodalPath(id), nil, time.Minute, helper.DefaultReadPolicy())
	if err != nil {
		return "", err
	}
	status, _ := response["status"].(string)
	if status != string(sls.MultimodalEnabled) && status != string(sls.MultimodalDisabled) {
		return "", fmt.Errorf("GetLogStoreMultimodalConfiguration returned an invalid status for %s", id)
	}
	return status, nil
}

func resourceAliCloudSlsLogStoreUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	policy, err := expandStoreShardingPolicy(d.Get("sharding_policy"), d.Get("shard_count").(int))
	if err != nil {
		return err
	}
	processor, changeProcessor := plannedStoreProcessorChange(d)
	multimodalStatus := d.Get("multimodal_status").(string)
	managedMultimodal := multimodalStatus != ""
	if d.Get("telemetry_type") == "Metrics" {
		if managedMultimodal {
			return fmt.Errorf("multimodal_status is not supported with telemetry_type = Metrics")
		}
		if policy != nil {
			return fmt.Errorf("sharding_policy is not supported with telemetry_type = Metrics; use alicloud_sls_metric_store instead")
		}
		if changeProcessor {
			return fmt.Errorf("ingest_processor is not supported with telemetry_type = Metrics; use alicloud_sls_metric_store instead")
		}
	}
	headers, err := logStoreClientIPHeaders(d.GetRawPlan())
	if err != nil {
		return err
	}
	manageHeaders := d.Get("client_ip_headers_managed").(bool)
	if manageHeaders && headers == nil {
		headers = make([]string, 0)
		for _, header := range d.Get("client_ip_headers").([]interface{}) {
			headers = append(headers, header.(string))
		}
	}
	changeHeaders := manageHeaders && (d.IsNewResource() || d.HasChange("client_ip_headers_managed") || d.HasChange("client_ip_headers"))
	if changeHeaders {
		if err := validateLogStoreClientIPHeaders(headers, d.Get("telemetry_type") == "Metrics", d.Get("append_meta").(bool)); err != nil {
			return err
		}
	}
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := !d.IsNewResource() && policy != nil && d.HasChange("sharding_policy")
	d.Partial(true)
	parts := strings.Split(d.Id(), ":")
	logstore := parts[1]
	action := fmt.Sprintf("/logstores/%s", logstore)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})
	hostMap := make(map[string]*string)
	hostMap["project"] = helper.StringPointer(parts[0])

	if !d.IsNewResource() && d.HasChange("auto_split") {
		update = true
	}
	if v, ok := d.GetOk("auto_split"); ok || d.HasChange("auto_split") {
		request["autoSplit"] = v
	}
	if !d.IsNewResource() && d.HasChange("append_meta") {
		update = true
	}
	if v, ok := d.GetOk("append_meta"); ok || d.HasChange("append_meta") {
		request["appendMeta"] = v
	}
	if !d.IsNewResource() && d.HasChange("hot_ttl") {
		update = true
	}
	if v, ok := d.GetOk("hot_ttl"); ok || d.HasChange("hot_ttl") {
		request["hot_ttl"] = v
	}
	if !d.IsNewResource() && d.HasChange("mode") {
		update = true
	}
	if v, ok := d.GetOk("mode"); ok || d.HasChange("mode") {
		request["mode"] = v
	}
	if !d.IsNewResource() && d.HasChange("retention_period") {
		update = true
	}
	request["ttl"] = 30
	if v, ok := d.GetOk("retention_period"); ok {
		request["ttl"] = v
	}
	if !d.IsNewResource() && d.HasChange("max_split_shard_count") {
		update = true
	}
	if v, ok := d.GetOk("max_split_shard_count"); ok || d.HasChange("max_split_shard_count") {
		request["maxSplitShard"] = v
	}
	if !d.IsNewResource() && d.HasChange("enable_web_tracking") {
		update = true
	}
	if v, ok := d.GetOk("enable_web_tracking"); ok || d.HasChange("enable_web_tracking") {
		request["enable_tracking"] = v
	}
	if !d.IsNewResource() && d.HasChange("encrypt_conf") {
		update = true
	}
	objectDataLocalMap := make(map[string]interface{})

	if v := d.Get("encrypt_conf"); !helper.IsNil(v) || d.HasChange("encrypt_conf") {
		enable1, _ := jsonpath.Get("$[0].enable", v)
		if enable1 != nil && (d.HasChange("encrypt_conf.0.enable") || enable1 != "") {
			objectDataLocalMap["enable"] = enable1
		}
		encryptType, _ := jsonpath.Get("$[0].encrypt_type", v)
		if encryptType != nil && (d.HasChange("encrypt_conf.0.encrypt_type") || encryptType != "") {
			objectDataLocalMap["encrypt_type"] = encryptType
		}
		user_cmk_info := make(map[string]interface{})
		cmkKeyId, _ := jsonpath.Get("$[0].user_cmk_info[0].cmk_key_id", v)
		if cmkKeyId != nil && (d.HasChange("encrypt_conf.0.user_cmk_info.0.cmk_key_id") || cmkKeyId != "") {
			user_cmk_info["cmk_key_id"] = cmkKeyId
		}
		arn1, _ := jsonpath.Get("$[0].user_cmk_info[0].arn", v)
		if arn1 != nil && (d.HasChange("encrypt_conf.0.user_cmk_info.0.arn") || arn1 != "") {
			user_cmk_info["arn"] = arn1
		}
		regionId, _ := jsonpath.Get("$[0].user_cmk_info[0].region_id", v)
		if regionId != nil && (d.HasChange("encrypt_conf.0.user_cmk_info.0.region_id") || regionId != "") {
			user_cmk_info["region_id"] = regionId
		}

		user_cmk_info_map, _ := jsonpath.Get("$[0].user_cmk_info[0]", v)
		if !helper.IsNil(user_cmk_info_map) {
			objectDataLocalMap["user_cmk_info"] = user_cmk_info
		}

		request["encrypt_conf"] = objectDataLocalMap
	}

	if !d.IsNewResource() && d.HasChange("infrequent_access_ttl") {
		update = true
	}
	if v, ok := d.GetOk("infrequent_access_ttl"); ok || d.HasChange("infrequent_access_ttl") {
		infrequentTTL := v.(int)
		if infrequentTTL != 0 {
			request["infrequentAccessTTL"] = v
		} else {
			delete(request, "infrequentAccessTTL")
		}
	}

	if v, ok := d.GetOk("telemetry_type"); ok && v == "Metrics" {

		projectName := d.Get("project_name").(string)
		if v, ok := d.GetOkExists("project"); ok {
			projectName = v.(string)
		}

		metricStore := buildMetricStore(d)
		var requestinfo *sls.Client
		err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
			raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				return nil, slsClient.UpdateMetricStoreV2(projectName, metricStore)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InternalServerError", errs.LogClientTimeout}) {
					time.Sleep(10 * time.Second)
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug("UpdateMetricStoreV2", raw, requestinfo, map[string]interface{}{
				"project":     projectName,
				"metricStore": metricStore,
			})
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_log_store", "CreateLogStoreV2", errs.AliyunLogGoSdkERROR)
		}

		update = false
	}
	if update && policy != nil && d.HasChange("sharding_policy") {
		request["shardingPolicy"] = policy
	}
	if update {
		request["logstoreName"] = logstore
		body = request
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.Do("Sls", helper.RoaParam("PUT", "2020-12-30", "UpdateLogStore", action), query, body, nil, hostMap, false)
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
	if !d.IsNewResource() && changeProcessor {
		if err := applyStoreProcessor(client, d.Id(), "logstores", "GetLogStore", "UpdateLogStoreProcessor", processor, d.Timeout(schema.TimeoutUpdate)); err != nil {
			return err
		}
	}
	if managedMultimodal && (d.IsNewResource() || d.HasChange("multimodal_status")) {
		current, err := readLogStoreMultimodalStatus(client, d.Id())
		if err != nil {
			return err
		}
		if current != multimodalStatus {
			body := map[string]interface{}{"status": multimodalStatus}
			if _, err := slsStoreRequest(client, d.Id(), "PUT", "PutLogStoreMultimodalConfiguration", logStoreMultimodalPath(d.Id()), body, d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy()); err != nil {
				return err
			}
		}
	}
	if changeHeaders {
		if _, err := logStoreHeaderConfig(client, parts[0], logstore, "PUT", "PutLogStoreConfig", headers, d.Timeout(schema.TimeoutUpdate)); err != nil {
			return err
		}
	}
	update = false
	parts = strings.Split(d.Id(), ":")
	logstore = parts[1]
	action = fmt.Sprintf("/logstores/%s/meteringmode", logstore)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})
	hostMap = make(map[string]*string)
	hostMap["project"] = helper.StringPointer(parts[0])

	slsServiceV2 := Service{client}
	objectRaw, _ := slsServiceV2.DescribeGetLogStoreMeteringMode(d.Id())
	if d.HasChange("metering_mode") && objectRaw["meteringMode"] != d.Get("metering_mode") {
		update = true
	}
	request["meteringMode"] = d.Get("metering_mode")

	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.Do("Sls", helper.RoaParam("PUT", "2020-12-30", "UpdateLogStoreMeteringMode", action), query, body, nil, hostMap, false)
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

	d.Partial(false)
	return resourceAliCloudSlsLogStoreRead(d, meta)
}

func resourceAliCloudSlsLogStoreDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	logstore := parts[1]
	action := fmt.Sprintf("/logstores/%s", logstore)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	hostMap := make(map[string]*string)
	var err error
	request = make(map[string]interface{})
	hostMap["project"] = helper.StringPointer(parts[0])

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.Do("Sls", helper.RoaParam("DELETE", "2020-12-30", "DeleteLogStore", action), query, nil, nil, hostMap, false)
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

	return nil
}

func buildMetricStore(d *schema.ResourceData) *sls.MetricStore {
	metricStore := &sls.MetricStore{
		Name:          d.Get("logstore_name").(string),
		TTL:           d.Get("retention_period").(int),
		ShardCount:    d.Get("shard_count").(int),
		WebTracking:   d.Get("enable_web_tracking").(bool),
		AutoSplit:     d.Get("auto_split").(bool),
		MaxSplitShard: d.Get("max_split_shard_count").(int),
		AppendMeta:    d.Get("append_meta").(bool),
		Mode:          d.Get("mode").(string),
	}
	if v, ok := d.GetOkExists("name"); ok {
		metricStore.Name = v.(string)
	}
	if hotTTL, ok := d.GetOk("hot_ttl"); ok {
		metricStore.HotTTL = int32(hotTTL.(int))
	}
	if infrequentAccessTTL, ok := d.GetOk("infrequent_access_ttl"); ok {
		ttl := int32(infrequentAccessTTL.(int))
		metricStore.InfrequentAccessTTL = &ttl
	}
	// The /metricstores API speaks camelCase, so the encrypt_conf must be
	// converted to MetricStoreEncryptConf instead of reusing EncryptConf.
	if encrypt := buildMetricStoreEncrypt(d); encrypt != nil {
		metricStore.EncryptConf = encrypt
	}

	return metricStore
}

func buildMetricStoreEncrypt(d *schema.ResourceData) *sls.MetricStoreEncryptConf {
	encrypt := buildEncrypt(d)
	if encrypt == nil {
		return nil
	}
	metricStoreEncrypt := &sls.MetricStoreEncryptConf{
		Enable:      encrypt.Enable,
		EncryptType: encrypt.EncryptType,
	}
	if encrypt.UserCmkInfo != nil {
		metricStoreEncrypt.UserCmkInfo = &sls.MetricStoreEncryptUserCmkConf{
			CmkKeyId: encrypt.UserCmkInfo.CmkKeyId,
			Arn:      encrypt.UserCmkInfo.Arn,
			RegionId: encrypt.UserCmkInfo.RegionId,
		}
	}
	return metricStoreEncrypt
}

func buildEncrypt(d *schema.ResourceData) *sls.EncryptConf {
	var encryptConf *sls.EncryptConf
	if field, ok := d.GetOk("encrypt_conf"); ok {
		encryptConf = new(sls.EncryptConf)
		value := field.([]interface{})[0].(map[string]interface{})
		encryptConf.Enable = value["enable"].(bool)
		encryptConf.EncryptType = value["encrypt_type"].(string)
		cmkInfo := value["user_cmk_info"].([]interface{})
		if len(cmkInfo) > 0 {
			cmk := cmkInfo[0].(map[string]interface{})
			encryptConf.UserCmkInfo = &sls.EncryptUserCmkConf{
				CmkKeyId: cmk["cmk_key_id"].(string),
				Arn:      cmk["arn"].(string),
				RegionId: cmk["region_id"].(string),
			}
		}
	}
	return encryptConf
}
