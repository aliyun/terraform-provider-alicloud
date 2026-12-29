// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!

// Hand-maintained differences from the generator output. The generator has not absorbed them yet;
// keep them when this file is regenerated:
//  1. Get, List, status switch, update and delete use RetryWithPolicy with SDK auto-retry disabled;
//     the exact transient 400 InternalError ("please try again later") is promoted to the custom class,
//     which is bounded only by the operation timeout, except that Get caps its custom phase at two
//     attempts. A plain 400 InternalError not matched by the higher-priority non-retryable,
//     throttling or transient-infrastructure checks follows the shared server_5xx budget (2 read
//     retries, 1 write retry). GetSiteDeliveryTask therefore costs 3 attempts for a plain 400
//     InternalError (for example "task not found") and 4 for a persistent transient hint
//     (2 custom attempts plus 2 server_5xx retries). Create neither replays nor claims
//     an uncertain result: the API has no idempotency token and a same-name List entry cannot prove
//     ownership, so the error is preserved with manual inspect/import recovery guidance. Read removes
//     state on confirmed NotFound, or after complete List absence following other Get failures.
//     4xx outside the shared throttling, transient-infrastructure and server_5xx/InternalError
//     retry classes stay non-retryable.
//  2. http_delivery header_param/query_param values are sent as {"<key>":{"StaticValue":"<value>"}}.
//  3. status is restricted to online/offline before any Create request. Create finishes with Read
//     and only an explicit status=offline switches the task; Update switches status only on a real
//     status change instead of a create tail-calling Update.
//  4. Confirmed NotFound makes Read/Delete idempotent, including an absent parent site. Otherwise,
//     existence and destroy are decided by a fully successful, fully paginated ListSiteDeliveryTasks
//     (a malformed page or task identity is an error, never an empty page), because GetSiteDeliveryTask
//     reports an absent task as HTTP 400 InternalError instead of 404.
//  5. Read restores the create-only delivery blocks from SinkConfig and preserves configured
//     values for omitted response fields, masked secrets, the observed HTTP MaxRetry and
//     ExpiredTime zero placeholders, and Kafka UserName/MachanismType empty-string placeholders.
//     Update rejects changes to those blocks because UpdateSiteDeliveryTask has no replacement
//     write parameters for them, and rejects business_type changes because the observed in-place
//     transition does not converge; Kafka broker permutations alone are suppressed as equivalent
//     endpoint sets.
//
// (1) needs generator support for per-operation retry policies and the non-claiming Create error
// path; (2)-(5) are generator template behaviours that still need a generator-side change.
// Regenerating this file before the generator carries them would silently drop them.
package esa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"gopkg.in/yaml.v3"
)

func resourceAliCloudEsaSiteDeliveryTask() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudEsaSiteDeliveryTaskCreate,
		Read:   resourceAliCloudEsaSiteDeliveryTaskRead,
		Update: resourceAliCloudEsaSiteDeliveryTaskUpdate,
		Delete: resourceAliCloudEsaSiteDeliveryTaskDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"business_type": {
				Type:     schema.TypeString,
				Required: true,
			},
			"data_center": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"delivery_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"discard_rate": {
				Type:     schema.TypeFloat,
				Optional: true,
			},
			"field_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"http_delivery": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"compress": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"log_body_suffix": {
							Type:     schema.TypeString,
							Optional: true,
						},
						// lintignore: S006
						"header_param": {
							Type:     schema.TypeMap,
							Optional: true,
						},
						"standard_auth_param": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"private_key": {
										Type:      schema.TypeString,
										Optional:  true,
										Sensitive: true,
									},
									"url_path": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"expired_time": {
										Type:     schema.TypeInt,
										Optional: true,
									},
								},
							},
						},
						"standard_auth_on": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"log_body_prefix": {
							Type:     schema.TypeString,
							Optional: true,
						},
						// lintignore: S006
						"query_param": {
							Type:     schema.TypeMap,
							Optional: true,
						},
						"dest_url": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"max_batch_size": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"max_retry": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"transform_timeout": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"max_batch_mb": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"kafka_delivery": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"compress": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"user_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"machanism_type": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"brokers": {
							DiffSuppressFunc: siteDeliveryTaskKafkaBrokersOrderDiffSuppress,
							Type:             schema.TypeList,
							Optional:         true,
							Elem:             &schema.Schema{Type: schema.TypeString},
						},
						"balancer": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"topic": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"user_auth": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"password": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
					},
				},
			},
			"oss_delivery": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"bucket_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"region": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"prefix_path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"aliuid": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"s3_delivery": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"secret_key": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
						"endpoint": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"vertify_type": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"region": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"bucket_path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"server_side_encryption": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"access_key": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
						"prefix_path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"s3_cmpt": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
			},
			"site_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"sls_delivery": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"sls_project": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"sls_region": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"sls_log_store": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"online", "offline"}, false),
			},
			"task_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudEsaSiteDeliveryTaskCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*tfclient.AliyunClient)

	action := "CreateSiteDeliveryTask"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("site_id"); ok {
		request["SiteId"] = v
	}
	if v, ok := d.GetOk("task_name"); ok {
		request["TaskName"] = v
	}

	httpDelivery := make(map[string]interface{})

	if v := d.Get("http_delivery"); !helper.IsNil(v) {
		transformTimeout1, _ := jsonpath.Get("$[0].transform_timeout", v)
		if transformTimeout1 != nil && transformTimeout1 != "" {
			httpDelivery["TransformTimeout"] = transformTimeout1
		}
		standardAuthParam := make(map[string]interface{})
		privateKey1, _ := jsonpath.Get("$[0].standard_auth_param[0].private_key", d.Get("http_delivery"))
		if privateKey1 != nil && privateKey1 != "" {
			standardAuthParam["PrivateKey"] = privateKey1
		}
		expiredTime1, _ := jsonpath.Get("$[0].standard_auth_param[0].expired_time", d.Get("http_delivery"))
		if expiredTime1 != nil && expiredTime1 != "" {
			standardAuthParam["ExpiredTime"] = expiredTime1
		}
		urlPath1, _ := jsonpath.Get("$[0].standard_auth_param[0].url_path", d.Get("http_delivery"))
		if urlPath1 != nil && urlPath1 != "" {
			standardAuthParam["UrlPath"] = urlPath1
		}

		httpDelivery["StandardAuthParam"] = standardAuthParam
		maxBatchMB1, _ := jsonpath.Get("$[0].max_batch_mb", v)
		if maxBatchMB1 != nil && maxBatchMB1 != "" {
			httpDelivery["MaxBatchMB"] = maxBatchMB1
		}
		logBodyPrefix1, _ := jsonpath.Get("$[0].log_body_prefix", v)
		if logBodyPrefix1 != nil && logBodyPrefix1 != "" {
			httpDelivery["LogBodyPrefix"] = logBodyPrefix1
		}
		destUrl1, _ := jsonpath.Get("$[0].dest_url", v)
		if destUrl1 != nil && destUrl1 != "" {
			httpDelivery["DestUrl"] = destUrl1
		}
		headerParam1, _ := jsonpath.Get("$[0].header_param", v)
		if headerParam1 != nil && headerParam1 != "" {
			httpDelivery["HeaderParam"] = siteDeliveryTaskHttpParamValues(headerParam1)
		}
		compress1, _ := jsonpath.Get("$[0].compress", v)
		if compress1 != nil && compress1 != "" {
			httpDelivery["Compress"] = compress1
		}
		maxRetry1, _ := jsonpath.Get("$[0].max_retry", v)
		if maxRetry1 != nil && maxRetry1 != "" {
			httpDelivery["MaxRetry"] = maxRetry1
		}
		standardAuthOn1, _ := jsonpath.Get("$[0].standard_auth_on", v)
		if standardAuthOn1 != nil && standardAuthOn1 != "" {
			httpDelivery["StandardAuthOn"] = standardAuthOn1
		}
		queryParam1, _ := jsonpath.Get("$[0].query_param", v)
		if queryParam1 != nil && queryParam1 != "" {
			httpDelivery["QueryParam"] = siteDeliveryTaskHttpParamValues(queryParam1)
		}
		maxBatchSize1, _ := jsonpath.Get("$[0].max_batch_size", v)
		if maxBatchSize1 != nil && maxBatchSize1 != "" {
			httpDelivery["MaxBatchSize"] = maxBatchSize1
		}
		logBodySuffix1, _ := jsonpath.Get("$[0].log_body_suffix", v)
		if logBodySuffix1 != nil && logBodySuffix1 != "" {
			httpDelivery["LogBodySuffix"] = logBodySuffix1
		}

		httpDeliveryJson, err := json.Marshal(httpDelivery)
		if err != nil {
			return errs.WrapError(err)
		}
		request["HttpDelivery"] = string(httpDeliveryJson)
	}

	ossDelivery := make(map[string]interface{})

	if v := d.Get("oss_delivery"); !helper.IsNil(v) {
		bucketName1, _ := jsonpath.Get("$[0].bucket_name", v)
		if bucketName1 != nil && bucketName1 != "" {
			ossDelivery["BucketName"] = bucketName1
		}
		region1, _ := jsonpath.Get("$[0].region", v)
		if region1 != nil && region1 != "" {
			ossDelivery["Region"] = region1
		}
		aliuid1, _ := jsonpath.Get("$[0].aliuid", v)
		if aliuid1 != nil && aliuid1 != "" {
			ossDelivery["Aliuid"] = aliuid1
		}
		prefixPath1, _ := jsonpath.Get("$[0].prefix_path", v)
		if prefixPath1 != nil && prefixPath1 != "" {
			ossDelivery["PrefixPath"] = prefixPath1
		}

		ossDeliveryJson, err := json.Marshal(ossDelivery)
		if err != nil {
			return errs.WrapError(err)
		}
		request["OssDelivery"] = string(ossDeliveryJson)
	}

	kafkaDelivery := make(map[string]interface{})

	if v := d.Get("kafka_delivery"); !helper.IsNil(v) {
		compress3, _ := jsonpath.Get("$[0].compress", v)
		if compress3 != nil && compress3 != "" {
			kafkaDelivery["Compress"] = compress3
		}
		machanismType1, _ := jsonpath.Get("$[0].machanism_type", v)
		if machanismType1 != nil && machanismType1 != "" {
			kafkaDelivery["MachanismType"] = machanismType1
		}
		userAuth1, _ := jsonpath.Get("$[0].user_auth", v)
		if userAuth1 != nil && userAuth1 != "" {
			kafkaDelivery["UserAuth"] = userAuth1
		}
		password1, _ := jsonpath.Get("$[0].password", v)
		if password1 != nil && password1 != "" {
			kafkaDelivery["Password"] = password1
		}
		topic1, _ := jsonpath.Get("$[0].topic", v)
		if topic1 != nil && topic1 != "" {
			kafkaDelivery["Topic"] = topic1
		}
		userName1, _ := jsonpath.Get("$[0].user_name", v)
		if userName1 != nil && userName1 != "" {
			kafkaDelivery["UserName"] = userName1
		}
		brokers1, _ := jsonpath.Get("$[0].brokers", v)
		if brokers1 != nil && brokers1 != "" {
			kafkaDelivery["Brokers"] = brokers1
		}
		balancer1, _ := jsonpath.Get("$[0].balancer", v)
		if balancer1 != nil && balancer1 != "" {
			kafkaDelivery["Balancer"] = balancer1
		}

		kafkaDeliveryJson, err := json.Marshal(kafkaDelivery)
		if err != nil {
			return errs.WrapError(err)
		}
		request["KafkaDelivery"] = string(kafkaDeliveryJson)
	}

	request["FieldName"] = d.Get("field_name")
	slsDelivery := make(map[string]interface{})

	if v := d.Get("sls_delivery"); !helper.IsNil(v) {
		sLSProject1, _ := jsonpath.Get("$[0].sls_project", v)
		if sLSProject1 != nil && sLSProject1 != "" {
			slsDelivery["SLSProject"] = sLSProject1
		}
		sLSRegion1, _ := jsonpath.Get("$[0].sls_region", v)
		if sLSRegion1 != nil && sLSRegion1 != "" {
			slsDelivery["SLSRegion"] = sLSRegion1
		}
		sLSLogStore1, _ := jsonpath.Get("$[0].sls_log_store", v)
		if sLSLogStore1 != nil && sLSLogStore1 != "" {
			slsDelivery["SLSLogStore"] = sLSLogStore1
		}

		slsDeliveryJson, err := json.Marshal(slsDelivery)
		if err != nil {
			return errs.WrapError(err)
		}
		request["SlsDelivery"] = string(slsDeliveryJson)
	}

	request["DataCenter"] = d.Get("data_center")
	s3Delivery := make(map[string]interface{})

	if v := d.Get("s3_delivery"); !helper.IsNil(v) {
		prefixPath3, _ := jsonpath.Get("$[0].prefix_path", v)
		if prefixPath3 != nil && prefixPath3 != "" {
			s3Delivery["PrefixPath"] = prefixPath3
		}
		accessKey1, _ := jsonpath.Get("$[0].access_key", v)
		if accessKey1 != nil && accessKey1 != "" {
			s3Delivery["AccessKey"] = accessKey1
		}
		s3Cmpt1, _ := jsonpath.Get("$[0].s3_cmpt", v)
		if s3Cmpt1 != nil && s3Cmpt1 != "" {
			s3Delivery["S3Cmpt"] = s3Cmpt1
		}
		region3, _ := jsonpath.Get("$[0].region", v)
		if region3 != nil && region3 != "" {
			s3Delivery["Region"] = region3
		}
		serverSideEncryption1, _ := jsonpath.Get("$[0].server_side_encryption", v)
		if serverSideEncryption1 != nil && serverSideEncryption1 != "" {
			s3Delivery["ServerSideEncryption"] = serverSideEncryption1
		}
		vertifyType1, _ := jsonpath.Get("$[0].vertify_type", v)
		if vertifyType1 != nil && vertifyType1 != "" {
			s3Delivery["VertifyType"] = vertifyType1
		}
		bucketPath1, _ := jsonpath.Get("$[0].bucket_path", v)
		if bucketPath1 != nil && bucketPath1 != "" {
			s3Delivery["BucketPath"] = bucketPath1
		}
		endpoint1, _ := jsonpath.Get("$[0].endpoint", v)
		if endpoint1 != nil && endpoint1 != "" {
			s3Delivery["Endpoint"] = endpoint1
		}
		secretKey1, _ := jsonpath.Get("$[0].secret_key", v)
		if secretKey1 != nil && secretKey1 != "" {
			s3Delivery["SecretKey"] = secretKey1
		}

		s3DeliveryJson, err := json.Marshal(s3Delivery)
		if err != nil {
			return errs.WrapError(err)
		}
		request["S3Delivery"] = string(s3DeliveryJson)
	}

	request["BusinessType"] = d.Get("business_type")
	if v, ok := d.GetOk("discard_rate"); ok {
		request["DiscardRate"] = v
	}
	request["DeliveryType"] = d.Get("delivery_type")
	remaining := siteDeliveryTaskRemaining(time.Now(), d.Timeout(schema.TimeoutCreate))
	err = siteDeliveryTaskCreateWithApis(remaining(), func() (map[string]interface{}, error) {
		response, err = client.RpcPost("ESA", "2024-09-10", action, query, request, false)
		return response, err
	}, func(response map[string]interface{}) {
		d.SetId(fmt.Sprintf("%v:%v", response["SiteId"], response["TaskName"]))
	})
	logs.AddDebug(action, response)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_esa_site_delivery_task", action, errs.AlibabaCloudSdkGoERROR)
	}

	// CreateSiteDeliveryTask brings a new task up online, so only an explicit offline request needs
	// a status switch here. An online create must not call UpdateSiteDeliveryTaskStatus: the extra
	// call races the just-created task and the service answers 400 InternalError.
	if status, _ := d.Get("status").(string); status == "offline" {
		if err := siteDeliveryTaskUpdateStatus(client, d.Id(), "offline", remaining()); err != nil {
			return err
		}
	}

	return siteDeliveryTaskReadWithBudget(d, meta, remaining)
}

func siteDeliveryTaskRemaining(start time.Time, timeout time.Duration) func() time.Duration {
	return func() time.Duration {
		return timeout - time.Since(start)
	}
}

func siteDeliveryTaskCheckTimeout(timeout time.Duration) error {
	if timeout <= 0 {
		return fmt.Errorf("site delivery task operation timed out")
	}
	return nil
}

// Create is single-attempt because the API has no idempotency token; only success can set the ID.
func siteDeliveryTaskCreateWithApis(timeout time.Duration, create func() (map[string]interface{}, error), setId func(map[string]interface{})) error {
	if err := siteDeliveryTaskCheckTimeout(timeout); err != nil {
		return err
	}
	response, err := create()
	if err != nil {
		class := helper.ClassifyRetryError(err, siteDeliveryTaskTransientInternalError)
		if class != helper.RetryClassNonRetryable {
			return fmt.Errorf("CreateSiteDeliveryTask result is uncertain after a single request; no task was adopted or replayed; inspect ESA for a task created by this request and use terraform import with the confirmed site_id:task_name before retrying: %w", err)
		}
		return err
	}
	setId(response)
	return nil
}

func resourceAliCloudEsaSiteDeliveryTaskRead(d *schema.ResourceData, meta interface{}) error {
	return siteDeliveryTaskReadWithBudget(d, meta, siteDeliveryTaskRemaining(time.Now(), time.Minute))
}

func siteDeliveryTaskReadWithBudget(d *schema.ResourceData, meta interface{}, remaining func() time.Duration) error {
	client := meta.(*tfclient.AliyunClient)
	esaServiceV2 := EsaServiceV2{client}

	objectRaw, err := esaServiceV2.DescribeSiteDeliveryTaskWithTimeout(d.Id(), remaining())
	if err != nil {
		if !d.IsNewResource() && siteDeliveryTaskNotFound(err) {
			log.Printf("[DEBUG] Resource alicloud_esa_site_delivery_task %s or its parent site is NotFound, removing from state", d.Id())
			d.SetId("")
			return nil
		}
		// GetSiteDeliveryTask reports an absent task as HTTP 400 InternalError instead of 404, so other
		// failed Gets do not prove the task is gone. Only NotFound or a fully successful
		// ListSiteDeliveryTasks result proves absence; every other List failure surfaces the error.
		parts := strings.SplitN(d.Id(), ":", 2)
		if d.IsNewResource() || len(parts) != 2 {
			return errs.WrapError(err)
		}
		exists, listErr := esaServiceV2.SiteDeliveryTaskExists(parts[0], parts[1], remaining)
		if siteDeliveryTaskNotFound(listErr) {
			log.Printf("[DEBUG] Resource alicloud_esa_site_delivery_task %s parent site is NotFound, removing from state", d.Id())
			d.SetId("")
			return nil
		}
		if listErr != nil {
			return errs.WrapErrorf(listErr, "failed to confirm whether %s still exists after GetSiteDeliveryTask failed with %v", d.Id(), err)
		}
		if !exists {
			log.Printf("[DEBUG] Resource alicloud_esa_site_delivery_task %s is absent from ListSiteDeliveryTasks, removing from state. GetSiteDeliveryTask reported: %v", d.Id(), err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("business_type", objectRaw["BusinessType"])
	d.Set("data_center", objectRaw["DataCenter"])
	d.Set("delivery_type", objectRaw["DeliveryType"])
	d.Set("discard_rate", objectRaw["DiscardRate"])
	d.Set("field_name", objectRaw["FieldList"])
	d.Set("status", objectRaw["Status"])
	if v, ok := objectRaw["SiteId"]; ok {
		d.Set("site_id", v)
	}

	d.Set("task_name", objectRaw["TaskName"])

	return siteDeliveryTaskReadDelivery(d, objectRaw)
}

func siteDeliveryTaskReadDelivery(d *schema.ResourceData, objectRaw map[string]interface{}) error {
	sink, err := siteDeliveryTaskSinkConfig(objectRaw["SinkConfig"])
	if err != nil {
		return err
	}

	deliveryType := fmt.Sprint(objectRaw["DeliveryType"])
	deliveryName := map[string]string{
		"http":     "http_delivery",
		"kafka":    "kafka_delivery",
		"oss":      "oss_delivery",
		"aws3":     "s3_delivery",
		"aws3cmpt": "s3_delivery",
		"sls":      "sls_delivery",
	}[deliveryType]
	if deliveryName == "" {
		return nil
	}
	if len(sink) == 0 {
		return siteDeliveryTaskSetDelivery(d, deliveryName, nil)
	}

	var delivery map[string]interface{}
	switch deliveryName {
	case "http_delivery":
		delivery = siteDeliveryTaskSinkFields(sink, map[string]string{
			"Compress": "compress", "LogBodySuffix": "log_body_suffix", "StandardAuthOn": "standard_auth_on",
			"LogBodyPrefix": "log_body_prefix", "DestUrl": "dest_url", "MaxBatchSize": "max_batch_size",
			"MaxRetry": "max_retry", "TransformTimeout": "transform_timeout", "MaxBatchMB": "max_batch_mb",
		})
		if headerParam, ok := sink["HeaderParam"]; ok && headerParam != nil {
			delivery["header_param"] = siteDeliveryTaskFlatHttpParams(headerParam)
		}
		if queryParam, ok := sink["QueryParam"]; ok && queryParam != nil {
			delivery["query_param"] = siteDeliveryTaskFlatHttpParams(queryParam)
		}
		standardAuth := siteDeliveryTaskMergeSinkFields(siteDeliveryTaskSinkFields(siteDeliveryTaskObject(sink["StandardAuthParam"]), map[string]string{
			"UrlPath": "url_path", "ExpiredTime": "expired_time",
		}), siteDeliveryTaskExistingMap("$[0].standard_auth_param[0]", d.Get("http_delivery")), map[string]bool{"expired_time": true})
		privateKey, _ := jsonpath.Get("$[0].standard_auth_param[0].private_key", d.Get("http_delivery"))
		siteDeliveryTaskPreserveSecret(standardAuth, "private_key", privateKey)
		if len(standardAuth) > 0 {
			delivery["standard_auth_param"] = []interface{}{standardAuth}
		}
	case "kafka_delivery":
		delivery = siteDeliveryTaskSinkFields(sink, map[string]string{
			"Compress": "compress", "UserName": "user_name", "MachanismType": "machanism_type",
			"Brokers": "brokers", "Balancer": "balancer", "Topic": "topic", "UserAuth": "user_auth",
		})
		password, _ := jsonpath.Get("$[0].password", d.Get("kafka_delivery"))
		siteDeliveryTaskPreserveSecret(delivery, "password", password)
	case "oss_delivery":
		delivery = siteDeliveryTaskSinkFields(sink, map[string]string{
			"BucketName": "bucket_name", "Region": "region", "PrefixPath": "prefix_path", "Aliuid": "aliuid",
		})
	case "s3_delivery":
		delivery = siteDeliveryTaskSinkFields(sink, map[string]string{
			"Endpoint": "endpoint", "VertifyType": "vertify_type", "Region": "region",
			"BucketPath": "bucket_path", "ServerSideEncryption": "server_side_encryption",
			"PrefixPath": "prefix_path", "S3Cmpt": "s3_cmpt",
		})
		secretKey, _ := jsonpath.Get("$[0].secret_key", d.Get("s3_delivery"))
		siteDeliveryTaskPreserveSecret(delivery, "secret_key", secretKey)
		accessKey, _ := jsonpath.Get("$[0].access_key", d.Get("s3_delivery"))
		siteDeliveryTaskPreserveSecret(delivery, "access_key", accessKey)
	case "sls_delivery":
		delivery = siteDeliveryTaskSinkFields(sink, map[string]string{
			"Project": "sls_project", "Region": "sls_region", "Logstore": "sls_log_store",
		})
	}
	zeroPlaceholders := map[string]bool{}
	if deliveryName == "http_delivery" {
		zeroPlaceholders["max_retry"] = true
	}
	existingDelivery := siteDeliveryTaskExistingMap("$[0]", d.Get(deliveryName))
	if deliveryName == "kafka_delivery" {
		for _, key := range []string{"user_name", "machanism_type"} {
			if value, ok := delivery[key].(string); ok && value == "" {
				delete(delivery, key)
			}
		}
	}
	delivery = siteDeliveryTaskMergeSinkFields(delivery, existingDelivery, zeroPlaceholders)
	if err := siteDeliveryTaskSetDelivery(d, deliveryName, []interface{}{delivery}); err != nil {
		return fmt.Errorf("setting %s from SinkConfig: %w", deliveryName, err)
	}
	return nil
}

func siteDeliveryTaskSetDelivery(d *schema.ResourceData, deliveryName string, value interface{}) error {
	switch deliveryName {
	case "http_delivery":
		return d.Set("http_delivery", value)
	case "kafka_delivery":
		return d.Set("kafka_delivery", value)
	case "oss_delivery":
		return d.Set("oss_delivery", value)
	case "s3_delivery":
		return d.Set("s3_delivery", value)
	case "sls_delivery":
		return d.Set("sls_delivery", value)
	default:
		return fmt.Errorf("unsupported delivery state field %q", deliveryName)
	}
}

func siteDeliveryTaskSinkConfig(raw interface{}) (map[string]interface{}, error) {
	if raw == nil || raw == "" {
		return nil, nil
	}
	if value, ok := raw.(map[string]interface{}); ok {
		return value, nil
	}
	if value, ok := raw.(string); ok {
		var decoded map[string]interface{}
		if err := json.Unmarshal([]byte(value), &decoded); err != nil {
			if yamlErr := yaml.Unmarshal([]byte(value), &decoded); yamlErr != nil {
				return nil, fmt.Errorf("decoding SinkConfig: %w", yamlErr)
			}
		}
		return decoded, nil
	}
	return nil, fmt.Errorf("SinkConfig has unexpected type %T", raw)
}

func siteDeliveryTaskObject(raw interface{}) map[string]interface{} {
	value, _ := raw.(map[string]interface{})
	return value
}

func siteDeliveryTaskSinkFields(sink map[string]interface{}, fields map[string]string) map[string]interface{} {
	result := make(map[string]interface{})
	for source, target := range fields {
		if value, ok := sink[source]; ok {
			result[target] = value
		}
	}
	return result
}

func siteDeliveryTaskExistingMap(path string, raw interface{}) map[string]interface{} {
	value, _ := jsonpath.Get(path, raw)
	result, _ := value.(map[string]interface{})
	return result
}

// GetSiteDeliveryTask omits some configured fields. Only the explicitly identified numeric fields
// may also use zero as a placeholder; every other present response value remains authoritative.
func siteDeliveryTaskMergeSinkFields(response, existing map[string]interface{}, zeroPlaceholders map[string]bool) map[string]interface{} {
	result := make(map[string]interface{}, len(response)+len(existing))
	for key, value := range response {
		result[key] = value
	}
	for key, existingValue := range existing {
		responseValue, ok := result[key]
		if !ok || responseValue == nil || zeroPlaceholders[key] && siteDeliveryTaskSinkNumericZero(responseValue) {
			result[key] = existingValue
		}
	}
	return result
}

func siteDeliveryTaskSinkNumericZero(value interface{}) bool {
	switch value := value.(type) {
	case int:
		return value == 0
	case int64:
		return value == 0
	case float64:
		return value == 0
	default:
		return false
	}
}

func siteDeliveryTaskFlatHttpParams(raw interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range siteDeliveryTaskObject(raw) {
		if object, ok := value.(map[string]interface{}); ok {
			if staticValue, exists := object["StaticValue"]; exists {
				result[key] = staticValue
				continue
			}
		}
		result[key] = value
	}
	return result
}

func siteDeliveryTaskPreserveSecret(delivery map[string]interface{}, field string, existing interface{}) {
	if existing != nil && existing != "" {
		delivery[field] = existing
	} else {
		delete(delivery, field)
	}
}

func siteDeliveryTaskKafkaBrokersOrderDiffSuppress(k, old, new string, d *schema.ResourceData) bool {
	baseKey := k
	if index := strings.LastIndexByte(k, '.'); index >= 0 {
		baseKey = k[:index]
	}
	oldValue, newValue := d.GetChange(baseKey)
	return siteDeliveryTaskKafkaBrokersEqualIgnoringOrder(oldValue, newValue)
}

func siteDeliveryTaskKafkaBrokersEqualIgnoringOrder(old, new interface{}) bool {
	oldList, oldOk := old.([]interface{})
	newList, newOk := new.([]interface{})
	if !oldOk || !newOk || len(oldList) != len(newList) {
		return false
	}
	counts := make(map[string]int, len(oldList))
	for _, item := range oldList {
		counts[fmt.Sprint(item)]++
	}
	for _, item := range newList {
		key := fmt.Sprint(item)
		counts[key]--
		if counts[key] < 0 {
			return false
		}
	}
	return true
}

func resourceAliCloudEsaSiteDeliveryTaskUpdate(d *schema.ResourceData, meta interface{}) error {
	for _, field := range []string{"business_type", "http_delivery", "kafka_delivery", "oss_delivery", "s3_delivery", "sls_delivery"} {
		if d.HasChange(field) {
			return fmt.Errorf("%s cannot be changed in place; destroy and recreate the site delivery task with the desired %s", field, field)
		}
	}
	client := meta.(*tfclient.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)
	remaining := siteDeliveryTaskRemaining(time.Now(), d.Timeout(schema.TimeoutUpdate))

	var err error
	parts := strings.SplitN(d.Id(), ":", 2)
	if len(parts) != 2 {
		return errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", d.Id(), 2, len(parts)))
	}
	action := "UpdateSiteDeliveryTask"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["SiteId"] = parts[0]
	request["TaskName"] = parts[1]

	if d.HasChange("discard_rate") {
		update = true
		request["DiscardRate"] = d.Get("discard_rate")
	}

	request["BusinessType"] = d.Get("business_type")
	if d.HasChange("field_name") {
		update = true
	}
	request["FieldName"] = d.Get("field_name")
	if update {
		err = siteDeliveryTaskWriteWithBudget(remaining(), func() error {
			response, err = client.RpcPost("ESA", "2024-09-10", action, query, request, false)
			return err
		})
		logs.AddDebug(action, response)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	if d.HasChange("status") {
		update = true
	}

	if update {
		if err := siteDeliveryTaskUpdateStatus(client, d.Id(), d.Get("status").(string), remaining()); err != nil {
			return err
		}
	}

	d.Partial(false)
	return siteDeliveryTaskReadWithBudget(d, meta, remaining)
}

func resourceAliCloudEsaSiteDeliveryTaskDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*tfclient.AliyunClient)
	esaServiceV2 := EsaServiceV2{client}
	parts := strings.SplitN(d.Id(), ":", 2)
	if len(parts) != 2 {
		return errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", d.Id(), 2, len(parts)))
	}
	siteId, taskName := parts[0], parts[1]
	action := "DeleteSiteDeliveryTask"
	remaining := siteDeliveryTaskRemaining(time.Now(), d.Timeout(schema.TimeoutDelete))
	exists := func(siteId, taskName string) (bool, error) {
		return esaServiceV2.SiteDeliveryTaskExists(siteId, taskName, remaining)
	}

	// DeleteSiteDeliveryTask answers 400 InvalidParameter (or 406) for a task that is already gone.
	// Those non-NotFound Delete errors require a fully successful ListSiteDeliveryTasks to prove absence.
	// A typed NotFound from either List probe is authoritative; Delete's own 404 still uses the post-error List.
	err := siteDeliveryTaskDeleteWithApis(d.Id(), siteId, taskName, exists, func() error {
		request := map[string]interface{}{
			"SiteId":   siteId,
			"TaskName": taskName,
		}
		query := make(map[string]interface{})
		var response map[string]interface{}
		var err error
		err = siteDeliveryTaskWriteWithBudget(remaining(), func() error {
			response, err = client.RpcPost("ESA", "2024-09-10", action, query, request, false)
			return err
		})
		logs.AddDebug(action, response, request)
		return err
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// siteDeliveryTaskDeleteWithApis runs the List-guarded delete sequence with the existence probe
// and the delete call injected, so the decision order stays verifiable without a live client. An
// authoritative NotFound is idempotent success; every other pre-delete List failure fails closed.
func siteDeliveryTaskDeleteWithApis(id, siteId, taskName string, exists func(siteId, taskName string) (bool, error), remove func() error) error {
	existedBefore, listErr := exists(siteId, taskName)
	if siteDeliveryTaskNotFound(listErr) {
		log.Printf("[DEBUG] Resource alicloud_esa_site_delivery_task %s parent site is NotFound, skip delete", id)
		return nil
	}
	if listErr != nil {
		// Fail closed: a failed List proves nothing about the task, so deleting anyway would hide a
		// real List/pagination/permission error behind a successful DeleteSiteDeliveryTask.
		return errs.WrapErrorf(listErr, errs.DefaultErrorMsg, id, "ListSiteDeliveryTasks", errs.AlibabaCloudSdkGoERROR)
	}
	if !existedBefore {
		log.Printf("[DEBUG] Resource alicloud_esa_site_delivery_task %s is absent from ListSiteDeliveryTasks, skip delete", id)
		return nil
	}

	deleteErr := remove()
	if deleteErr == nil {
		return nil
	}

	// Converge on an authoritative NotFound or when the post-error List succeeds and no longer sees
	// the task. Other List errors preserve both failures; a successful List that still contains the
	// task returns only the Delete error.
	existsAfter, afterErr := exists(siteId, taskName)
	if siteDeliveryTaskDeleteConverged(existsAfter, afterErr) {
		log.Printf("[DEBUG] Resource alicloud_esa_site_delivery_task %s is gone from ListSiteDeliveryTasks although DeleteSiteDeliveryTask reported: %v", id, deleteErr)
		return nil
	}
	if afterErr != nil {
		return errors.Join(deleteErr, errs.WrapErrorf(afterErr, errs.DefaultErrorMsg, id, "ListSiteDeliveryTasks", errs.AlibabaCloudSdkGoERROR))
	}
	return deleteErr
}

// siteDeliveryTaskWriteWithBudget rejects an exhausted budget before Retry can invoke the write immediately.
func siteDeliveryTaskWriteWithBudget(timeout time.Duration, write func() error) error {
	if err := siteDeliveryTaskCheckTimeout(timeout); err != nil {
		return err
	}
	policy := helper.DefaultWritePolicy().WithExtraRetryable(siteDeliveryTaskWriteRetryable)
	return helper.Retry(context.Background(), timeout, policy, write)
}

// siteDeliveryTaskWriteRetryable promotes only the service's transient backend failure (400
// InternalError plus the "please try again later" hint) to the custom class on the standard write
// policy. A plain 400 InternalError not matched by the higher-priority non-retryable,
// throttling or transient-infrastructure checks follows the shared server_5xx write budget (1 retry);
// 4xx outside the shared throttling, transient-infrastructure and server_5xx/InternalError retry
// classes remain terminal. Create does not use this predicate because an unknown result cannot
// prove same-name ownership.
func siteDeliveryTaskWriteRetryable(err error) bool {
	return siteDeliveryTaskTransientInternalError(err)
}

// siteDeliveryTaskUpdateStatus switches an existing task between online and offline.
func siteDeliveryTaskUpdateStatus(client *tfclient.AliyunClient, id, method string, timeout time.Duration) error {
	if err := siteDeliveryTaskCheckTimeout(timeout); err != nil {
		return err
	}
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 {
		return errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d, got %d", id, 2, len(parts)))
	}
	action := "UpdateSiteDeliveryTaskStatus"
	request := make(map[string]interface{})
	query := map[string]interface{}{
		"SiteId":   parts[0],
		"TaskName": parts[1],
		"Method":   method,
	}
	policy := helper.DefaultWritePolicy().WithExtraRetryable(siteDeliveryTaskWriteRetryable)
	response, err := helper.RetryWithPolicy(context.Background(), timeout, policy, func() (map[string]interface{}, error) {
		return client.RpcGetNoRetry("ESA", "2024-09-10", action, query, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// siteDeliveryTaskHttpParamValues converts the flat header_param/query_param map into the
// {"<key>":{"StaticValue":"<value>"}} shape CreateSiteDeliveryTask expects.
func siteDeliveryTaskHttpParamValues(params interface{}) map[string]interface{} {
	values := make(map[string]interface{})
	paramMap, ok := params.(map[string]interface{})
	if !ok {
		return values
	}
	for key, value := range paramMap {
		if strValue, ok := value.(string); ok {
			value = map[string]interface{}{"StaticValue": strValue}
		}
		values[key] = value
	}
	return values
}

// siteDeliveryTaskNotFound accepts only a typed 404 through ComplexError wrappers; message-only
// NotFound text is not proof that the task or its parent site is absent.
func siteDeliveryTaskNotFound(err error) bool {
	for err != nil {
		if errs.IsTypedNotFound(err) {
			return true
		}
		complexErr, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = complexErr.Cause
	}
	return false
}

// siteDeliveryTaskDeleteConverged reports whether a failed DeleteSiteDeliveryTask may be treated
// as success. The caller reaches it only after a successful pre-delete List saw the task; absence
// is proven by an authoritative NotFound or a successful post-error List that no longer sees it.
func siteDeliveryTaskDeleteConverged(existsAfter bool, afterErr error) bool {
	if siteDeliveryTaskNotFound(afterErr) {
		return true
	}
	return afterErr == nil && !existsAfter
}
