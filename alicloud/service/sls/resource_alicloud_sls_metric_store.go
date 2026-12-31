package sls

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudSlsMetricStore() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudSlsMetricStoreCreate,
		Read:   resourceAliCloudSlsMetricStoreRead,
		Update: resourceAliCloudSlsMetricStoreUpdate,
		Delete: resourceAliCloudSlsMetricStoreDelete,
		CustomizeDiff: func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
			return validatePlannedStoreShardingPolicy(d)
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
			"project_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"metric_store_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"ttl": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"shard_count": {
				Type:     schema.TypeInt,
				Required: true,
				ForceNew: true,
			},
			"auto_split": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"max_split_shard_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      64,
				ValidateFunc: validators.IntBetween(0, 256),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOkExists("auto_split"); ok && !v.(bool) {
						return true
					}
					return false
				},
			},
			"append_meta": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"hot_ttl": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"infrequent_access_ttl": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntAtLeast(61),
			},
			"ingest_processor": storeProcessorSchema(),
			"sharding_policy":  storeShardingPolicySchema(),
			"mode": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if new == "" {
						return true
					}
					return old != "" && new != "" && old == new
				},
			},
			"encrypt_conf": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enable": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"encrypt_type": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"user_cmk_info": {
							Type:     schema.TypeList,
							Optional: true,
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
									"arn": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"region_id": {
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
			"create_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"last_modify_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
		},
	}
}

func buildSlsMetricStore(d *schema.ResourceData) *sls.MetricStore {
	metricStore := &sls.MetricStore{
		Name:          d.Get("metric_store_name").(string),
		TTL:           d.Get("ttl").(int),
		ShardCount:    d.Get("shard_count").(int),
		AutoSplit:     d.Get("auto_split").(bool),
		MaxSplitShard: d.Get("max_split_shard_count").(int),
		AppendMeta:    d.Get("append_meta").(bool),
		Mode:          d.Get("mode").(string),
	}
	if hotTTL, ok := d.GetOk("hot_ttl"); ok {
		metricStore.HotTTL = int32(hotTTL.(int))
	}
	if infrequentAccessTTL, ok := d.GetOk("infrequent_access_ttl"); ok {
		ttl := int32(infrequentAccessTTL.(int))
		metricStore.InfrequentAccessTTL = &ttl
	}
	if encrypt := buildSlsMetricStoreEncrypt(d); encrypt != nil {
		metricStore.EncryptConf = encrypt
	}
	return metricStore
}

func buildSlsMetricStoreEncrypt(d *schema.ResourceData) *sls.MetricStoreEncryptConf {
	if field, ok := d.GetOk("encrypt_conf"); ok {
		list, ok := field.([]interface{})
		if !ok || len(list) == 0 {
			return nil
		}
		values, ok := list[0].(map[string]interface{})
		if !ok {
			return nil
		}
		encryptConf := &sls.MetricStoreEncryptConf{}
		if v, ok := values["enable"].(bool); ok {
			encryptConf.Enable = v
		}
		if v, ok := values["encrypt_type"].(string); ok && v != "" {
			encryptConf.EncryptType = v
		}
		cmkInfoList, _ := values["user_cmk_info"].([]interface{})
		if len(cmkInfoList) > 0 {
			if cmkInfo, ok := cmkInfoList[0].(map[string]interface{}); ok {
				userCmkInfo := &sls.MetricStoreEncryptUserCmkConf{}
				if v, ok := cmkInfo["cmk_key_id"].(string); ok {
					userCmkInfo.CmkKeyId = v
				}
				if v, ok := cmkInfo["arn"].(string); ok {
					userCmkInfo.Arn = v
				}
				if v, ok := cmkInfo["region_id"].(string); ok {
					userCmkInfo.RegionId = v
				}
				encryptConf.UserCmkInfo = userCmkInfo
			}
		}
		return encryptConf
	}
	return nil
}

func resourceAliCloudSlsMetricStoreCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	projectName := d.Get("project_name").(string)
	metricStoreName := d.Get("metric_store_name").(string)
	metricStore := buildSlsMetricStore(d)
	policy, err := expandStoreShardingPolicy(d.Get("sharding_policy"), d.Get("shard_count").(int))
	if err != nil {
		return err
	}
	id := fmt.Sprintf("%s:%s", projectName, metricStoreName)
	if policy != nil {
		_, err = slsStoreRequest(client, id, "POST", "CreateMetricStore", "/metricstores", metricStoreWithPolicy{metricStore, policy}, d.Timeout(schema.TimeoutCreate), helper.NonIdempotentWritePolicy())
	} else {
		err = createMetricStoreSettings(d, client, projectName, metricStore)
	}
	if err != nil {
		return err
	}

	d.SetId(id)
	if processor, managed := storeProcessorID(d); managed && processor != "" {
		if err := updateStoreProcessorAndWait(client, id, "metricstores", "GetMetricStore", "UpdateMetricStoreProcessor", processor, d.Timeout(schema.TimeoutCreate)); err != nil {
			return err
		}
	}
	return resourceAliCloudSlsMetricStoreRead(d, meta)
}

type metricStoreWithPolicy struct {
	*sls.MetricStore
	ShardingPolicy map[string]interface{} `json:"shardingPolicy"`
}

func createMetricStoreSettings(d *schema.ResourceData, client *client.AliyunClient, projectName string, metricStore *sls.MetricStore) error {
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_sls_metric_store", "CreateMetricStoreV2", errs.AliyunLogGoSdkERROR)
	}
	return nil
}

func resourceAliCloudSlsMetricStoreRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slsServiceV2 := Service{client}

	objectRaw, err := slsServiceV2.DescribeSlsLogStore(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[WARN] Resource alicloud_sls_metric_store %s not found, removing from state", d.Id())
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("metric_store_name", objectRaw["logstoreName"])
	if objectRaw["ttl"] != nil {
		d.Set("ttl", objectRaw["ttl"])
	}
	if objectRaw["shardCount"] != nil {
		d.Set("shard_count", objectRaw["shardCount"])
	}
	if objectRaw["autoSplit"] != nil {
		d.Set("auto_split", objectRaw["autoSplit"])
	}
	if objectRaw["maxSplitShard"] != nil {
		d.Set("max_split_shard_count", objectRaw["maxSplitShard"])
	}
	if objectRaw["appendMeta"] != nil {
		d.Set("append_meta", objectRaw["appendMeta"])
	}
	if objectRaw["hot_ttl"] != nil {
		d.Set("hot_ttl", objectRaw["hot_ttl"])
	}
	if objectRaw["infrequentAccessTTL"] != nil {
		d.Set("infrequent_access_ttl", objectRaw["infrequentAccessTTL"])
	}
	if objectRaw["mode"] != nil {
		d.Set("mode", objectRaw["mode"])
	}
	if objectRaw["createTime"] != nil {
		d.Set("create_time", objectRaw["createTime"])
	}
	if objectRaw["lastModifyTime"] != nil {
		d.Set("last_modify_time", objectRaw["lastModifyTime"])
	}

	encryptConfMaps := make([]map[string]interface{}, 0)
	if encryptConfRaw, ok := objectRaw["encrypt_conf"].(map[string]interface{}); ok && len(encryptConfRaw) > 0 {
		encryptConfMap := map[string]interface{}{
			"enable":       encryptConfRaw["enable"],
			"encrypt_type": encryptConfRaw["encrypt_type"],
		}
		userCmkInfoMaps := make([]map[string]interface{}, 0)
		if userCmkInfoRaw, ok := encryptConfRaw["user_cmk_info"].(map[string]interface{}); ok && len(userCmkInfoRaw) > 0 {
			userCmkInfoMaps = append(userCmkInfoMaps, map[string]interface{}{
				"cmk_key_id": userCmkInfoRaw["cmk_key_id"],
				"arn":        userCmkInfoRaw["arn"],
				"region_id":  userCmkInfoRaw["region_id"],
			})
		}
		encryptConfMap["user_cmk_info"] = userCmkInfoMaps
		encryptConfMaps = append(encryptConfMaps, encryptConfMap)
	}
	if objectRaw["encrypt_conf"] != nil {
		if err := d.Set("encrypt_conf", encryptConfMaps); err != nil {
			return err
		}
	}

	parts := strings.Split(d.Id(), ":")
	d.Set("project_name", parts[0])

	_, managedPolicy := d.GetOk("sharding_policy")
	_, managedProcessor := storeProcessorID(d)
	if managedPolicy || managedProcessor {
		response, err := slsStoreRequest(client, d.Id(), "GET", "GetMetricStore", "/metricstores/"+parts[1], nil, time.Minute, helper.DefaultReadPolicy())
		if err != nil {
			return err
		}
		if managedPolicy {
			if err := readStoreShardingPolicy(d, response["shardingPolicy"]); err != nil {
				return err
			}
		}
		if managedProcessor {
			if err := readStoreProcessor(d, response["processorId"]); err != nil {
				return err
			}
		}
	}
	return nil
}

func resourceAliCloudSlsMetricStoreUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	policy, err := expandStoreShardingPolicy(d.Get("sharding_policy"), d.Get("shard_count").(int))
	if err != nil {
		return err
	}
	if policy != nil && d.HasChange("sharding_policy") {
		path := "/metricstores/" + d.Get("metric_store_name").(string)
		if _, err := slsStoreRequest(client, d.Id(), "PUT", "UpdateMetricStore", path, metricStoreWithPolicy{buildSlsMetricStore(d), policy}, d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy()); err != nil {
			return err
		}
	} else if d.HasChanges("ttl", "auto_split", "max_split_shard_count", "append_meta", "hot_ttl", "infrequent_access_ttl", "encrypt_conf") {
		if err := updateMetricStoreSettings(d, client); err != nil {
			return err
		}
	}
	if processor, changed := plannedStoreProcessorChange(d); changed {
		if err := applyStoreProcessor(client, d.Id(), "metricstores", "GetMetricStore", "UpdateMetricStoreProcessor", processor, d.Timeout(schema.TimeoutUpdate)); err != nil {
			return err
		}
	}
	return resourceAliCloudSlsMetricStoreRead(d, meta)
}

func updateMetricStoreSettings(d *schema.ResourceData, client *client.AliyunClient) error {
	parts := strings.Split(d.Id(), ":")
	projectName := parts[0]

	metricStore := buildSlsMetricStore(d)
	var requestinfo *sls.Client
	err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "UpdateMetricStoreV2", errs.AliyunLogGoSdkERROR)
	}
	return nil
}

func slsStoreRequest(client *client.AliyunClient, id, method, action, path string, body interface{}, timeout time.Duration, policy helper.RetryPolicy) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(context.Background(), timeout, policy, func() (map[string]interface{}, error) {
		return doSLSStoreRequest(client, id, method, action, path, body)
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

func doSLSStoreRequest(client *client.AliyunClient, id, method, action, path string, body interface{}) (map[string]interface{}, error) {
	project, name, ok := strings.Cut(id, ":")
	if !ok || project == "" || name == "" {
		return nil, fmt.Errorf("invalid SLS store ID %q: expected <project>:<store>", id)
	}
	params := helper.RoaParam(method, "2020-12-30", action, path)
	host := map[string]*string{"project": helper.StringPointer(project)}
	return client.Do("Sls", params, nil, body, nil, host, false)
}

func resourceAliCloudSlsMetricStoreDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	projectName := parts[0]
	metricStoreName := parts[1]

	action := fmt.Sprintf("/logstores/%s", metricStoreName)
	var request map[string]interface{}
	request = make(map[string]interface{})
	hostMap := map[string]*string{
		"project": helper.StringPointer(projectName),
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err := retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err := client.Do("Sls", helper.RoaParam("DELETE", "2020-12-30", "DeleteMetricStore", action), make(map[string]*string), nil, nil, hostMap, false)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteMetricStore", errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
