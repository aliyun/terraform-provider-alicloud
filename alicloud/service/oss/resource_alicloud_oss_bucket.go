package oss

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type ossNonRetryableError struct {
	err error
}

func (e *ossNonRetryableError) Error() string {
	return e.err.Error()
}

func (e *ossNonRetryableError) Unwrap() error {
	return e.err
}

type ossPolicyTerminalError struct {
	message string
}

func (e *ossPolicyTerminalError) Error() string {
	return e.message
}

func ResourceAlicloudOssBucket() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudOssBucketCreate,
		Read:   resourceAlicloudOssBucketRead,
		Update: resourceAlicloudOssBucketUpdate,
		Delete: resourceAlicloudOssBucketDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(ossBucketDefaultCreateTimeout),
			Delete: schema.DefaultTimeout(ossBucketDefaultDeleteTimeout),
		},

		Schema: map[string]*schema.Schema{
			"bucket": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringLenBetween(3, 63),
			},

			"acl": {
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"private", "public-read", "public-read-write"}, false),
				Deprecated:   "Field 'acl' has been deprecated since provider version 1.220.0. New resource 'alicloud_oss_bucket_acl' instead.",
			},

			"cors_rule": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"allowed_headers": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Schema{
								Type:             schema.TypeString,
								DiffSuppressFunc: ossCORSAllowedHeaderDiffSuppress,
							},
						},
						"allowed_methods": {
							Type:     schema.TypeList,
							Required: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"allowed_origins": {
							Type:     schema.TypeList,
							Required: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"expose_headers": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"max_age_seconds": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
				MaxItems: 10,
			},

			"website": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"index_document": {
							Type:     schema.TypeString,
							Required: true,
						},

						"error_document": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
				MaxItems: 1,
			},

			"logging": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"target_bucket": {
							Type:     schema.TypeString,
							Required: true,
						},
						"target_prefix": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
				MaxItems: 1,
			},

			"logging_isenable": {
				Type:       schema.TypeBool,
				Optional:   true,
				Deprecated: "Deprecated from 1.37.0. When `logging` is set, the bucket logging will be able.",
			},

			"referer_config": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"allow_empty": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"referers": {
							Type:     schema.TypeList,
							Required: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
				MaxItems: 1,
			},

			"lifecycle_rule_allow_same_action_overlap": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},

			"lifecycle_rule": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringLenBetween(0, 255),
						},
						"prefix": {
							Type:     schema.TypeString,
							Optional: true,
							Default:  "",
						},
						"enabled": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"expiration": {
							Type:     schema.TypeSet,
							Optional: true,
							Set:      expirationHash,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"date": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validateOssBucketDateTimestamp,
									},
									"created_before_date": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validateOssBucketDateTimestamp,
									},
									"days": {
										Type:     schema.TypeInt,
										Optional: true,
									},
									"expired_object_delete_marker": {
										Type:     schema.TypeBool,
										Optional: true,
									},
								},
							},
						},
						"transitions": {
							Type:     schema.TypeSet,
							Optional: true,
							Set:      transitionsHash,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"created_before_date": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validateOssBucketDateTimestamp,
									},
									"days": {
										Type:     schema.TypeInt,
										Optional: true,
									},
									"storage_class": {
										Type:     schema.TypeString,
										Required: true,
										ValidateFunc: validators.StringInSlice([]string{
											string(oss.StorageStandard),
											string(oss.StorageIA),
											string(oss.StorageArchive),
											string(oss.StorageColdArchive),
											string(oss.StorageDeepColdArchive),
										}, false),
									},
									"is_access_time": {
										Type:     schema.TypeBool,
										Optional: true,
									},
									"return_to_std_when_visit": {
										Type:     schema.TypeBool,
										Optional: true,
									},
								},
							},
						},
						"abort_multipart_upload": {
							Type:     schema.TypeSet,
							Optional: true,
							Set:      abortMultipartUploadHash,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"created_before_date": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validateOssBucketDateTimestamp,
									},
									"days": {
										Type:     schema.TypeInt,
										Optional: true,
									},
								},
							},
						},
						"noncurrent_version_expiration": {
							Type:     schema.TypeSet,
							Optional: true,
							Set:      expirationHash,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"days": {
										Type:     schema.TypeInt,
										Required: true,
									},
								},
							},
						},
						"noncurrent_version_transition": {
							Type:     schema.TypeSet,
							Optional: true,
							Set:      transitionsHash,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"days": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"storage_class": {
										Type:     schema.TypeString,
										Required: true,
										ValidateFunc: validators.StringInSlice([]string{
											string(oss.StorageStandard),
											string(oss.StorageIA),
											string(oss.StorageArchive),
											string(oss.StorageColdArchive),
											string(oss.StorageDeepColdArchive),
										}, false),
									},
									"is_access_time": {
										Type:     schema.TypeBool,
										Optional: true,
									},
									"return_to_std_when_visit": {
										Type:     schema.TypeBool,
										Optional: true,
									},
								},
							},
						},
						"tags": tags.TagsSchema(),
						"filter": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"not": {
										Type:     schema.TypeList,
										Optional: true,
										MaxItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"prefix": {
													Type:     schema.TypeString,
													Optional: true,
												},
												"tag": {
													Type:     schema.TypeList,
													MaxItems: 1,
													Optional: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"key": {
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
											},
										},
									},
									"object_size_greater_than": {
										Type:         schema.TypeInt,
										Optional:     true,
										ValidateFunc: validators.IntAtLeast(1),
									},
									"object_size_less_than": {
										Type:         schema.TypeInt,
										Optional:     true,
										ValidateFunc: validators.IntAtLeast(1),
									},
								},
							},
						},
					},
				},
				MaxItems: 1000,
			},

			"policy": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"creation_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"extranet_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"intranet_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"location": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"owner": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"storage_class": {
				Type:     schema.TypeString,
				Default:  oss.StorageStandard,
				Optional: true,
				ForceNew: true,
				ValidateFunc: validators.StringInSlice([]string{
					string(oss.StorageStandard),
					string(oss.StorageIA),
					string(oss.StorageArchive),
					string(oss.StorageColdArchive),
					string(oss.StorageDeepColdArchive),
				}, false),
			},
			"redundancy_type": {
				Type:     schema.TypeString,
				Default:  oss.RedundancyLRS,
				Optional: true,
				ForceNew: true,
				ValidateFunc: validators.StringInSlice([]string{
					string(oss.RedundancyLRS),
					string(oss.RedundancyZRS),
				}, false),
			},
			"server_side_encryption_rule": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"sse_algorithm": {
							Type:     schema.TypeString,
							Required: true,
							ValidateFunc: validators.StringInSlice([]string{
								helper.ServerSideEncryptionAes256,
								helper.ServerSideEncryptionKMS,
								helper.ServerSideEncryptionSM4,
							}, false),
						},
						"kms_master_key_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"kms_data_encryption": {
							Type:     schema.TypeString,
							Optional: true,
							ValidateFunc: validators.StringInSlice([]string{
								helper.ServerSideEncryptionSM4,
								"",
							}, false),
						},
					},
				},
				MaxItems: 1,
			},

			"tags": tags.TagsSchema(),

			"force_destroy": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},

			"versioning": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:     schema.TypeString,
							Required: true,
							ValidateFunc: validators.StringInSlice([]string{
								"Enabled",
								"Suspended",
							}, false),
						},
					},
				},
				MaxItems: 1,
			},

			"transfer_acceleration": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:     schema.TypeBool,
							Required: true,
						},
					},
				},
				MaxItems: 1,
			},

			"access_monitor": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ValidateFunc: validators.StringInSlice([]string{
								"Enabled",
								"Disabled",
							}, false),
						},
					},
				},
				MaxItems: 1,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Computed: true,
				Optional: true,
			},
		},
	}
}

// ossBucketDefaultCreateTimeout bounds the complete Create operation unless
// the resource timeouts configure a different value.
const ossBucketDefaultCreateTimeout = 3 * time.Minute
const ossBucketDefaultDeleteTimeout = 5 * time.Minute

func getOssBucketInfo(ctx context.Context, client *tfclient.AliyunClient, bucketName string) (oss.GetBucketInfoResult, error) {
	var result oss.GetBucketInfoResult
	if err := ctx.Err(); err != nil {
		return result, err
	}
	raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		bucket, err := ossClient.Bucket(bucketName)
		if err != nil {
			return nil, err
		}
		response, err := bucket.Do(http.MethodGet, "", map[string]interface{}{"bucketInfo": nil}, []oss.Option{oss.WithContext(ctx)}, nil, nil)
		if response != nil {
			defer response.Body.Close()
		}
		if err != nil {
			return nil, err
		}
		var result oss.GetBucketInfoResult
		if err := xml.NewDecoder(response.Body).Decode(&result); err != nil {
			return nil, err
		}
		if result.BucketInfo.SseRule.KMSMasterKeyID == "None" {
			result.BucketInfo.SseRule.KMSMasterKeyID = ""
		}
		if result.BucketInfo.SseRule.SSEAlgorithm == "None" {
			result.BucketInfo.SseRule.SSEAlgorithm = ""
		}
		if result.BucketInfo.SseRule.KMSDataEncryption == "None" {
			result.BucketInfo.SseRule.KMSDataEncryption = ""
		}
		return result, nil
	})
	if err != nil {
		return result, err
	}
	return raw.(oss.GetBucketInfoResult), nil
}

func doOssBucketRequest(ctx context.Context, client *tfclient.AliyunClient, bucketName, method string, params map[string]interface{}, options []oss.Option, body io.Reader, expectedStatus int) (*oss.Response, *oss.Client, error) {
	var requestInfo *oss.Client
	if err := ctx.Err(); err != nil {
		return nil, requestInfo, err
	}
	raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		requestInfo = ossClient
		bucket, err := ossClient.Bucket(bucketName)
		if err != nil {
			return nil, err
		}
		options = append(options, oss.WithContext(ctx))
		return bucket.Do(method, "", params, options, body, nil)
	})
	response, _ := raw.(*oss.Response)
	if response != nil {
		response.Body.Close()
	}
	if err != nil {
		return response, requestInfo, err
	}
	if err := oss.CheckRespCode(response.StatusCode, []int{expectedStatus}); err != nil {
		return response, requestInfo, err
	}
	return response, requestInfo, nil
}

func doOssBucketRequestResult(ctx context.Context, client *tfclient.AliyunClient, bucketName, method string, params map[string]interface{}, options []oss.Option, body io.Reader, expectedStatus int, result interface{}) (*oss.Response, *oss.Client, error) {
	var requestInfo *oss.Client
	if err := ctx.Err(); err != nil {
		return nil, requestInfo, err
	}
	raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		requestInfo = ossClient
		bucket, err := ossClient.Bucket(bucketName)
		if err != nil {
			return nil, err
		}
		options = append(options, oss.WithContext(ctx))
		response, err := bucket.Do(method, "", params, options, body, nil)
		if response != nil {
			defer response.Body.Close()
		}
		if err != nil {
			return nil, err
		}
		if err := oss.CheckRespCode(response.StatusCode, []int{expectedStatus}); err != nil {
			return nil, err
		}
		if result == nil {
			return response, nil
		}
		if text, ok := result.(*string); ok {
			data, err := ioutil.ReadAll(response.Body)
			if err != nil {
				return nil, err
			}
			*text = string(data)
			return response, nil
		}
		if err := xml.NewDecoder(response.Body).Decode(result); err != nil {
			return nil, err
		}
		return response, nil
	})
	response, _ := raw.(*oss.Response)
	return response, requestInfo, err
}

type ossStateRefreshResult struct {
	value interface{}
	state string
}

func waitForOssBucketState(ctx context.Context, client *tfclient.AliyunClient, refresh func() (interface{}, string, error)) error {
	deadline, _ := ctx.Deadline()
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"done"}, time.Until(deadline), 0, func() (interface{}, string, error) {
		result, err := retryOssWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultReadPolicy(), func() (ossStateRefreshResult, error) {
			value, state, err := refresh()
			return ossStateRefreshResult{value: value, state: state}, err
		})
		if err != nil {
			return nil, "", err
		}
		if result.value == nil {
			result.value = struct{}{}
		}
		return result.value, result.state, nil
	})
	_, err := stateConf.WaitForStateContext(ctx)
	if err != nil && ctx.Err() != nil {
		if _, ok := err.(*retry.TimeoutError); ok {
			return ctx.Err()
		}
	}
	return err
}

func resourceAlicloudOssBucketCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	var bucketName string
	if v, ok := d.GetOk("bucket"); ok && v != "" {
		bucketName = v.(string)
	} else {
		bucketName = id.PrefixedUniqueId("tf-oss-bucket-")
		if len(bucketName) > 63 {
			bucketName = bucketName[:63]
		}
	}
	request := map[string]string{"bucketName": bucketName}
	var requestInfo *oss.Client
	var raw *oss.Response
	type Request struct {
		BucketName    string
		AclTypeOption oss.Option
	}

	req := Request{
		BucketName:    bucketName,
		AclTypeOption: oss.ACL(oss.ACLType(d.Get("acl").(string))),
	}
	options := []oss.Option{
		req.AclTypeOption,
	}

	// server_side_encryption_rule
	if encryption_rule, ok := d.Get("server_side_encryption_rule").([]interface{}); ok && encryption_rule != nil && len(encryption_rule) > 0 {
		if sse_rule, ok := encryption_rule[0].(map[string]interface{}); ok {
			if sse_algorithm, ok := sse_rule["sse_algorithm"].(string); ok {
				options = append(options, oss.SetHeader("x-oss-server-side-encryption", sse_algorithm))
			}

			if sse_kms_id, ok := sse_rule["kms_master_key_id"].(string); ok && sse_kms_id != "" {
				options = append(options, oss.SetHeader("x-oss-server-side-encryption-key-id", sse_kms_id))
			}

			if kms_data_encryption, ok := sse_rule["kms_data_encryption"].(string); ok && kms_data_encryption != "" {
				options = append(options, oss.SetHeader("x-oss-server-side-data-encryption", kms_data_encryption))
			}
		}
	}

	//resource_group_id
	if resourceGroupId, ok := d.Get("resource_group_id").(string); ok {
		if len(resourceGroupId) > 0 {
			options = append(options, oss.SetHeader("x-oss-resource-group-id", resourceGroupId))
		}
	}

	// The pre-check, write, and visibility wait share one Create deadline.
	createCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancel()
	createDeadline, _ := createCtx.Deadline()
	bucketExists := false
	_, err := retryOssWithPolicy(createCtx, client.GetRetryTimeout(time.Until(createDeadline)), helper.DefaultReadPolicy(), func() (struct{}, error) {
		_, err := getOssBucketInfo(createCtx, client, request["bucketName"])
		if err == nil {
			bucketExists = true
			return struct{}{}, nil
		}
		if ossNoSuchBucketError(err) {
			return struct{}{}, nil
		}
		return struct{}{}, err
	})
	if bucketExists {
		return errs.WrapError(errs.Error("[ERROR] The specified bucket name: %#v is not available. The bucket namespace is shared by all users of the OSS system. Please select a different name and try again.", request["bucketName"]))
	}
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, request["bucketName"], "GetBucketInfo", errs.AliyunOssGoSdk)
	}

	// PutBucket is not idempotent: repeating it for a name already owned by the
	// account rewrites that bucket's metadata instead of failing. A write whose
	// response is lost therefore has an unknown outcome; it is neither retried nor
	// accepted through a name-only read-back, because either could adopt or
	// overwrite a bucket created by another caller.
	createConfiguration := struct {
		XMLName            xml.Name               `xml:"CreateBucketConfiguration"`
		StorageClass       oss.StorageClassType   `xml:"StorageClass,omitempty"`
		DataRedundancyType oss.DataRedundancyType `xml:"DataRedundancyType,omitempty"`
	}{
		StorageClass:       oss.StorageClassType(d.Get("storage_class").(string)),
		DataRedundancyType: oss.DataRedundancyType(d.Get("redundancy_type").(string)),
	}
	createBody, err := xml.Marshal(createConfiguration)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, req.BucketName, "CreateBucket", errs.AliyunOssGoSdk)
	}
	options = append(options, oss.ContentType(http.DetectContentType(createBody)))
	raw, requestInfo, err = doOssBucketRequest(createCtx, client, req.BucketName, http.MethodPut, map[string]interface{}{}, options, bytes.NewReader(createBody), http.StatusOK)
	if err != nil {
		// OSS reports same-account and cross-account name collisions with the same
		// BucketAlreadyExists code.
		if errs.IsExpectedErrors(err, []string{"BucketAlreadyExists"}) {
			return errs.WrapErrorf(err, "[ERROR] The specified bucket name: %#v is not available. The bucket namespace is shared by all users of the OSS system. Please select a different name and try again.", req.BucketName)
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_oss_bucket", "CreateBucket", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("CreateBucket", raw, requestInfo, req)

	// Keep the created bucket tracked if the subsequent wait or update fails.
	d.SetId(request["bucketName"])

	err = waitForOssBucketState(createCtx, client, func() (interface{}, string, error) {
		_, err := getOssBucketInfo(createCtx, client, request["bucketName"])
		if err == nil {
			return nil, "done", nil
		}
		if ossNoSuchBucketError(err) {
			return nil, "pending", nil
		}
		return nil, "", err
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_oss_bucket", "GetBucketInfo", errs.AliyunOssGoSdk)
	}

	return resourceAlicloudOssBucketUpdateWithContext(createCtx, d, meta)
}

func resourceAlicloudOssBucketRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAlicloudOssBucketReadWithContext(context.Background(), d, meta)
}

func resourceAlicloudOssBucketReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	object, err := getOssBucketInfo(ctx, client, d.Id())
	if err != nil {
		if ossNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketInfo", errs.AliyunOssGoSdk)
	}

	d.Set("bucket", d.Id())

	d.Set("acl", object.BucketInfo.ACL)
	d.Set("creation_date", object.BucketInfo.CreationDate.Format("2006-01-02"))
	d.Set("extranet_endpoint", object.BucketInfo.ExtranetEndpoint)
	d.Set("intranet_endpoint", object.BucketInfo.IntranetEndpoint)
	d.Set("location", object.BucketInfo.Location)
	d.Set("owner", object.BucketInfo.Owner.ID)
	d.Set("storage_class", object.BucketInfo.StorageClass)
	d.Set("redundancy_type", object.BucketInfo.RedundancyType)

	if &object.BucketInfo.SseRule != nil {
		if len(object.BucketInfo.SseRule.SSEAlgorithm) > 0 && object.BucketInfo.SseRule.SSEAlgorithm != "None" {
			rule := make(map[string]interface{})
			rule["sse_algorithm"] = object.BucketInfo.SseRule.SSEAlgorithm
			if object.BucketInfo.SseRule.KMSMasterKeyID != "" {
				rule["kms_master_key_id"] = object.BucketInfo.SseRule.KMSMasterKeyID
			}
			if object.BucketInfo.SseRule.KMSDataEncryption != "" {
				rule["kms_data_encryption"] = object.BucketInfo.SseRule.KMSDataEncryption
			}
			data := make([]map[string]interface{}, 0)
			data = append(data, rule)
			d.Set("server_side_encryption_rule", data)
		} else {
			d.Set("server_side_encryption_rule", make([]map[string]interface{}, 0))
		}
	}

	if object.BucketInfo.Versioning != "" {
		data := map[string]interface{}{
			"status": object.BucketInfo.Versioning,
		}
		versioning := make([]map[string]interface{}, 0)
		versioning = append(versioning, data)
		d.Set("versioning", versioning)
	}

	if object.BucketInfo.AccessMonitor != "" {
		data := map[string]interface{}{
			"status": object.BucketInfo.AccessMonitor,
		}
		accessmonitor := make([]map[string]interface{}, 0)
		accessmonitor = append(accessmonitor, data)
		d.Set("access_monitor", accessmonitor)
	}

	request := map[string]string{"bucketName": d.Id()}
	var requestInfo *oss.Client

	// Read the CORS
	var cors oss.GetBucketCORSResult
	raw, requestInfo, err := doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"cors": nil}, nil, nil, http.StatusOK, &cors)
	if err != nil && !errs.IsExpectedErrors(err, []string{"NoSuchCORSConfiguration"}) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketCORS", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("GetBucketCORS", raw, requestInfo, request)
	rules := make([]map[string]interface{}, 0, len(cors.CORSRules))
	for _, r := range cors.CORSRules {
		rule := make(map[string]interface{})
		rule["allowed_headers"] = r.AllowedHeader
		rule["allowed_methods"] = r.AllowedMethod
		rule["allowed_origins"] = r.AllowedOrigin
		rule["expose_headers"] = r.ExposeHeader
		rule["max_age_seconds"] = r.MaxAgeSeconds

		rules = append(rules, rule)
	}
	if err := d.Set("cors_rule", rules); err != nil {
		return errs.WrapError(err)
	}

	// Read the website configuration
	var ws oss.GetBucketWebsiteResult
	raw, requestInfo, err = doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"website": nil}, nil, nil, http.StatusOK, &ws)
	if err != nil && !errs.IsExpectedErrors(err, []string{"NoSuchWebsiteConfiguration"}) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketWebsite", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("GetBucketWebsite", raw, requestInfo, request)
	websites := make([]map[string]interface{}, 0)
	if err == nil && &ws != nil {
		w := make(map[string]interface{})

		if v := &ws.IndexDocument; v != nil {
			w["index_document"] = v.Suffix
		}

		if v := &ws.ErrorDocument; v != nil {
			w["error_document"] = v.Key
		}
		websites = append(websites, w)
	}
	if err := d.Set("website", websites); err != nil {
		return errs.WrapError(err)
	}

	// Read the logging configuration
	var logging oss.GetBucketLoggingResult
	raw, requestInfo, err = doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"logging": nil}, nil, nil, http.StatusOK, &logging)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketLogging", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("GetBucketLogging", raw, requestInfo, request)

	if &logging != nil {
		enable := logging.LoggingEnabled
		if &enable != nil {
			lgs := make([]map[string]interface{}, 0)
			tb := logging.LoggingEnabled.TargetBucket
			tp := logging.LoggingEnabled.TargetPrefix
			if tb != "" || tp != "" {
				lgs = append(lgs, map[string]interface{}{
					"target_bucket": tb,
					"target_prefix": tp,
				})
			}
			if err := d.Set("logging", lgs); err != nil {
				return errs.WrapError(err)
			}
		}
	}

	// Read the bucket referer
	var referer oss.GetBucketRefererResult
	raw, requestInfo, err = doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"referer": nil}, nil, nil, http.StatusOK, &referer)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketReferer", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("GetBucketReferer", raw, requestInfo, request)
	referers := make([]map[string]interface{}, 0)
	keepExplicitEmpty := false
	if referer.AllowEmptyReferer && len(referer.RefererList) == 0 {
		existing := d.Get("referer_config").([]interface{})
		if len(existing) == 1 {
			block := existing[0].(map[string]interface{})
			allowEmpty, _ := block["allow_empty"].(bool)
			configuredReferers, _ := block["referers"].([]interface{})
			keepExplicitEmpty = allowEmpty && len(configuredReferers) == 0
		}
	}
	// Preserve an explicitly configured empty block, while still clearing a prior
	// non-empty block when the remote configuration returns to the empty default.
	if len(referer.RefererList) > 0 || !referer.AllowEmptyReferer || keepExplicitEmpty {
		referers = append(referers, map[string]interface{}{
			"allow_empty": referer.AllowEmptyReferer,
			"referers":    referer.RefererList,
		})
	}
	if err := d.Set("referer_config", referers); err != nil {
		return errs.WrapError(err)
	}

	// Read the lifecycle rule configuration
	var lifecycle oss.GetBucketLifecycleResult
	raw, requestInfo, err = doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"lifecycle": nil}, nil, nil, http.StatusOK, &lifecycle)
	if err != nil && !ossNotFoundError(err) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketLifecycle", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("GetBucketLifecycle", raw, requestInfo, request)
	lrules := make([]map[string]interface{}, 0)
	for _, lifecycleRule := range lifecycle.Rules {
		rule := make(map[string]interface{})
		rule["id"] = lifecycleRule.ID
		rule["prefix"] = lifecycleRule.Prefix
		if LifecycleRuleStatus(lifecycleRule.Status) == ExpirationStatusEnabled {
			rule["enabled"] = true
		} else {
			rule["enabled"] = false
		}
		// expiration
		if lifecycleRule.Expiration != nil {
			e := make(map[string]interface{})
			if lifecycleRule.Expiration.Date != "" {
				t, err := time.Parse("2006-01-02T15:04:05.000Z", lifecycleRule.Expiration.Date)
				if err != nil {
					return errs.WrapError(err)
				}
				e["date"] = t.Format("2006-01-02")
			}
			if lifecycleRule.Expiration.CreatedBeforeDate != "" {
				t, err := time.Parse("2006-01-02T15:04:05.000Z", lifecycleRule.Expiration.CreatedBeforeDate)
				if err != nil {
					return errs.WrapError(err)
				}
				e["created_before_date"] = t.Format("2006-01-02")
			}
			if lifecycleRule.Expiration.ExpiredObjectDeleteMarker != nil {
				e["expired_object_delete_marker"] = *lifecycleRule.Expiration.ExpiredObjectDeleteMarker
			}
			e["days"] = int(lifecycleRule.Expiration.Days)
			rule["expiration"] = schema.NewSet(expirationHash, []interface{}{e})
		}
		// transitions
		if len(lifecycleRule.Transitions) != 0 {
			var eSli []interface{}
			for _, transition := range lifecycleRule.Transitions {
				e := make(map[string]interface{})
				if transition.CreatedBeforeDate != "" {
					t, err := time.Parse("2006-01-02T15:04:05.000Z", transition.CreatedBeforeDate)
					if err != nil {
						return errs.WrapError(err)
					}
					e["created_before_date"] = t.Format("2006-01-02")
				}
				e["days"] = transition.Days
				e["storage_class"] = string(transition.StorageClass)
				if transition.IsAccessTime != nil {
					e["is_access_time"] = *transition.IsAccessTime
				}
				if transition.ReturnToStdWhenVisit != nil {
					e["return_to_std_when_visit"] = *transition.ReturnToStdWhenVisit
				}
				eSli = append(eSli, e)
			}
			rule["transitions"] = schema.NewSet(transitionsHash, eSli)
		}
		// abort_multipart_upload
		if lifecycleRule.AbortMultipartUpload != nil {
			e := make(map[string]interface{})
			if lifecycleRule.AbortMultipartUpload.CreatedBeforeDate != "" {
				t, err := time.Parse("2006-01-02T15:04:05.000Z", lifecycleRule.AbortMultipartUpload.CreatedBeforeDate)
				if err != nil {
					return errs.WrapError(err)
				}
				e["created_before_date"] = t.Format("2006-01-02")
			}
			valDays := int(lifecycleRule.AbortMultipartUpload.Days)
			if valDays > 0 {
				e["days"] = int(lifecycleRule.AbortMultipartUpload.Days)
			}
			rule["abort_multipart_upload"] = schema.NewSet(abortMultipartUploadHash, []interface{}{e})
		}
		// NoncurrentVersionExpiration
		if lifecycleRule.NonVersionExpiration != nil {
			e := make(map[string]interface{})
			e["days"] = int(lifecycleRule.NonVersionExpiration.NoncurrentDays)
			rule["noncurrent_version_expiration"] = schema.NewSet(expirationHash, []interface{}{e})
		}
		// NoncurrentVersionTransitions
		if len(lifecycleRule.NonVersionTransitions) != 0 {
			var eSli []interface{}
			for _, transition := range lifecycleRule.NonVersionTransitions {
				e := make(map[string]interface{})
				e["days"] = transition.NoncurrentDays
				e["storage_class"] = string(transition.StorageClass)
				if transition.IsAccessTime != nil {
					e["is_access_time"] = *transition.IsAccessTime
				}
				if transition.ReturnToStdWhenVisit != nil {
					e["return_to_std_when_visit"] = *transition.ReturnToStdWhenVisit
				}
				eSli = append(eSli, e)
			}
			rule["noncurrent_version_transition"] = schema.NewSet(transitionsHash, eSli)
		}
		// Tags
		if len(lifecycleRule.Tags) != 0 {
			ruleTagsMap := make(map[string]string)
			for _, t := range lifecycleRule.Tags {
				ruleTagsMap[t.Key] = t.Value
			}
			rule["tags"] = ruleTagsMap
		}

		// Filter
		if lifecycleRule.Filter != nil {
			var filterSli []interface{}
			filterE := make(map[string]interface{})
			//not
			var notSli []interface{}
			for _, not := range lifecycleRule.Filter.Not {
				notE := make(map[string]interface{})
				notE["prefix"] = string(not.Prefix)
				var tagSli []interface{}
				if not.Tag != nil {
					tagE := make(map[string]interface{})
					tagE["key"] = string(not.Tag.Key)
					tagE["value"] = string(not.Tag.Value)
					notE["tag"] = append(tagSli, tagE)
				}
				notSli = append(notSli, notE)
			}
			filterE["not"] = notSli

			// object_size_greater_than
			if lifecycleRule.Filter.ObjectSizeGreaterThan != nil {
				filterE["object_size_greater_than"] = *lifecycleRule.Filter.ObjectSizeGreaterThan
			}

			// object_size_less_than
			if lifecycleRule.Filter.ObjectSizeLessThan != nil {
				filterE["object_size_less_than"] = *lifecycleRule.Filter.ObjectSizeLessThan
			}

			rule["filter"] = append(filterSli, filterE)
		}

		lrules = append(lrules, rule)
	}

	if err := d.Set("lifecycle_rule", lrules); err != nil {
		return errs.WrapError(err)
	}

	// Read Policy
	params := map[string]interface{}{"policy": nil}
	var policyBody string
	raw, requestInfo, err = doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, params, nil, nil, http.StatusOK, &policyBody)

	if err != nil {
		logs.AddDebug("GetPolicyByConn", err, requestInfo, params)
		if !ossNotFoundError(err) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetPolicyByConn", errs.AliyunOssGoSdk)
		}
	} else {
		logs.AddDebug("GetPolicyByConn", raw, requestInfo, params)
	}
	policy := ""
	if err == nil {
		logs.AddDebug("GetPolicyByConnResponseBody", policyBody, requestInfo, params)
		policy = policyBody
	}

	if err := d.Set("policy", policy); err != nil {
		return errs.WrapError(err)
	}

	// Read tags
	var tagging oss.GetBucketTaggingResult
	raw, requestInfo, err = doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"tagging": nil}, nil, nil, http.StatusOK, &tagging)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketTagging", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("GetBucketTagging", raw, requestInfo, request)
	tagsMap := make(map[string]string)
	if len(tagging.Tags) > 0 {
		for _, t := range tagging.Tags {
			tagsMap[t.Key] = t.Value
		}
	}
	if err := d.Set("tags", tagsMap); err != nil {
		return errs.WrapError(err)
	}

	// Read the bucket transfer acceleration status
	var acc oss.TransferAccConfiguration
	raw, requestInfo, err = doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"transferAcceleration": nil}, nil, nil, http.StatusOK, &acc)
	if err != nil && !ossNotFoundError(err) && !errs.IsExpectedErrors(err, []string{"TransferAccelerationDisabled"}) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketTransferAcc", errs.AliyunOssGoSdk)
	}
	accMap := make([]map[string]interface{}, 0)
	if err == nil && &acc != nil {
		data := map[string]interface{}{
			"enabled": acc.Enabled,
		}
		accMap = append(accMap, data)
	}
	if err := d.Set("transfer_acceleration", accMap); err != nil {
		return errs.WrapError(err)
	}

	// Read the bucket resource-group-id
	var resourceGroup oss.GetBucketResourceGroupResult
	raw, requestInfo, err = doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"resourceGroup": nil}, nil, nil, http.StatusOK, &resourceGroup)
	if err != nil && !errs.IsExpectedErrors(err, []string{"NotImplemented"}) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketResourceGroup", errs.AliyunOssGoSdk)
	}
	if err == nil {
		logs.AddDebug("GetBucketResourceGroup", raw, requestInfo, request)
		d.Set("resource_group_id", resourceGroup.ResourceGroupId)
	}

	return nil
}

func resourceAlicloudOssBucketUpdate(d *schema.ResourceData, meta interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	return resourceAlicloudOssBucketUpdateWithContext(ctx, d, meta)
}

func resourceAlicloudOssBucketUpdateWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	if d.HasChange("acl") && !d.IsNewResource() {
		request := map[string]string{"bucketName": d.Id(), "bucketACL": d.Get("acl").(string)}
		var requestInfo *oss.Client
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"acl": nil}, []oss.Option{oss.ACL(oss.ACLType(d.Get("acl").(string)))}, nil, http.StatusOK)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketACL", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("SetBucketACL", raw, requestInfo, request)
	}

	if d.HasChange("cors_rule") {
		if err := resourceAlicloudOssBucketCorsUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("website") {
		if err := resourceAlicloudOssBucketWebsiteUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("logging") {
		if err := resourceAlicloudOssBucketLoggingUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("referer_config") {
		if err := resourceAlicloudOssBucketRefererUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	//set access_monitor status to enable before lifecycle rule
	accessMonitorChange := false
	if d.HasChange("access_monitor") {
		accessMonitorChange = true
		if err := resourceAlicloudOssBucketAccessMonitorUpdate(ctx, client, d, true); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("lifecycle_rule") {
		if err := resourceAlicloudOssBucketLifecycleRuleUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	//set access_monitor status to disable after lifecycle rule
	if accessMonitorChange {
		if err := resourceAlicloudOssBucketAccessMonitorUpdate(ctx, client, d, false); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("policy") {
		if err := resourceAlicloudOssBucketPolicyUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("server_side_encryption_rule") {
		if err := resourceAlicloudOssBucketEncryptionUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("tags") {
		if err := resourceAlicloudOssBucketTaggingUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("versioning") {
		if err := resourceAlicloudOssBucketVersioningUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("transfer_acceleration") {
		if err := resourceAlicloudOssBucketTransferAccUpdate(ctx, client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		resourceGroupId := d.Get("resource_group_id").(string)
		request := map[string]string{"bucketName": d.Id(), "resourceGroupId": resourceGroupId}
		var requestInfo *oss.Client
		body, err := xml.Marshal(oss.PutBucketResourceGroup{ResourceGroupId: resourceGroupId})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "PutBucketResourceGroup", errs.AliyunOssGoSdk)
		}
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"resourceGroup": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "PutBucketResourceGroup", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("PutBucketResourceGroup", raw, requestInfo, request)
	}

	// TODO refresh oss bucket status before read
	return resourceAlicloudOssBucketReadWithContext(ctx, d, meta)
}

func ossCORSAllowedHeaderDiffSuppress(_, old, new string, _ *schema.ResourceData) bool {
	return strings.EqualFold(old, new)
}

func ossCORSRulesEqual(expected, actual []oss.CORSRule) bool {
	if len(expected) != len(actual) {
		return false
	}
	for i := range expected {
		if expected[i].MaxAgeSeconds != actual[i].MaxAgeSeconds ||
			!slices.Equal(expected[i].AllowedOrigin, actual[i].AllowedOrigin) ||
			!slices.Equal(expected[i].AllowedMethod, actual[i].AllowedMethod) ||
			// The OSS service lowercases AllowedHeader values on read-back, so compare
			// them case-insensitively to let the convergence poll settle.
			!slices.EqualFunc(expected[i].AllowedHeader, actual[i].AllowedHeader, strings.EqualFold) ||
			!slices.Equal(expected[i].ExposeHeader, actual[i].ExposeHeader) {
			return false
		}
	}
	return true
}

func resourceAlicloudOssBucketCorsUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	deadline, _ := ctx.Deadline()
	cors := d.Get("cors_rule").([]interface{})
	var requestInfo *oss.Client
	if cors == nil || len(cors) == 0 {
		_, err := retryOssWithPolicy(ctx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (struct{}, error) {
			raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodDelete, map[string]interface{}{"cors": nil}, nil, nil, http.StatusNoContent)
			if err == nil || !ossRetryableServiceError(err) {
				logs.AddDebug("DeleteBucketCORS", raw, requestInfo, map[string]string{"bucketName": d.Id()})
			}
			return struct{}{}, err
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteBucketCORS", errs.AliyunOssGoSdk)
		}
		err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
			var result oss.GetBucketCORSResult
			_, _, err := doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"cors": nil}, nil, nil, http.StatusOK, &result)
			if errs.IsExpectedErrors(err, []string{"NoSuchCORSConfiguration"}) {
				return nil, "done", nil
			}
			if err != nil {
				return nil, "", err
			}
			return nil, "pending", nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketCORS", errs.AliyunOssGoSdk)
		}
		return nil
	}
	// Put CORS
	rules := make([]oss.CORSRule, 0, len(cors))
	for _, c := range cors {
		corsMap := c.(map[string]interface{})
		rule := oss.CORSRule{}
		for k, v := range corsMap {
			log.Printf("[DEBUG] OSS bucket: %s, put CORS: %#v, %#v", d.Id(), k, v)
			if k == "max_age_seconds" {
				rule.MaxAgeSeconds = v.(int)
			} else {
				rMap := make([]string, len(v.([]interface{})))
				for i, vv := range v.([]interface{}) {
					rMap[i] = vv.(string)
				}
				switch k {
				case "allowed_headers":
					rule.AllowedHeader = rMap
				case "allowed_methods":
					rule.AllowedMethod = rMap
				case "allowed_origins":
					rule.AllowedOrigin = rMap
				case "expose_headers":
					rule.ExposeHeader = rMap
				}
			}
		}
		rules = append(rules, rule)
	}

	log.Printf("[DEBUG] Oss bucket: %s, put CORS: %#v", d.Id(), cors)
	body, err := xml.Marshal(oss.CORSXML{CORSRules: rules})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketCORS", errs.AliyunOssGoSdk)
	}
	raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"cors": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketCORS", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("SetBucketCORS", raw, requestInfo, map[string]interface{}{
		"bucketName": d.Id(),
		"corsRules":  rules,
	})
	err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
		var result oss.GetBucketCORSResult
		_, _, err := doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"cors": nil}, nil, nil, http.StatusOK, &result)
		if err != nil && !errs.IsExpectedErrors(err, []string{"NoSuchCORSConfiguration"}) {
			return nil, "", err
		}
		if err == nil && ossCORSRulesEqual(rules, result.CORSRules) {
			return nil, "done", nil
		}
		return nil, "pending", nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketCORS", errs.AliyunOssGoSdk)
	}
	return nil
}
func resourceAlicloudOssBucketWebsiteUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	ws := d.Get("website").([]interface{})
	var requestInfo *oss.Client
	if ws == nil || len(ws) == 0 {
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodDelete, map[string]interface{}{"website": nil}, nil, nil, http.StatusNoContent)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteBucketWebsite", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("DeleteBucketWebsite", raw, requestInfo, map[string]string{"bucketName": d.Id()})
		err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
			var result oss.GetBucketWebsiteResult
			_, _, err := doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"website": nil}, nil, nil, http.StatusOK, &result)
			if errs.IsExpectedErrors(err, []string{"NoSuchWebsiteConfiguration"}) {
				return nil, "done", nil
			}
			if err != nil {
				return nil, "", err
			}
			return nil, "pending", nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketWebsite", errs.AliyunOssGoSdk)
		}
		return nil
	}

	var index_document, error_document string
	w := ws[0].(map[string]interface{})

	if v, ok := w["index_document"]; ok {
		index_document = v.(string)
	}
	if v, ok := w["error_document"]; ok {
		error_document = v.(string)
	}
	websiteConfig := oss.WebsiteXML{}
	websiteConfig.IndexDocument.Suffix = index_document
	websiteConfig.ErrorDocument.Key = error_document
	body, err := xml.Marshal(websiteConfig)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketWebsite", errs.AliyunOssGoSdk)
	}
	raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"website": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketWebsite", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("SetBucketWebsite", raw, requestInfo, map[string]interface{}{
		"bucketName":    d.Id(),
		"indexDocument": index_document,
		"errorDocument": error_document,
	})
	err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
		var result oss.GetBucketWebsiteResult
		_, _, err := doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"website": nil}, nil, nil, http.StatusOK, &result)
		if errs.IsExpectedErrors(err, []string{"NoSuchWebsiteConfiguration"}) {
			return nil, "pending", nil
		}
		if err != nil {
			return nil, "", err
		}
		if result.IndexDocument.Suffix != index_document || result.ErrorDocument.Key != error_document {
			return nil, "pending", nil
		}
		return nil, "done", nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketWebsite", errs.AliyunOssGoSdk)
	}
	return nil
}

func resourceAlicloudOssBucketLoggingUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	logging := d.Get("logging").([]interface{})
	var requestInfo *oss.Client
	if logging == nil || len(logging) == 0 {
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodDelete, map[string]interface{}{"logging": nil}, nil, nil, http.StatusNoContent)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteBucketLogging", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("DeleteBucketLogging", raw, requestInfo, map[string]string{"bucketName": d.Id()})
		return nil
	}

	c := logging[0].(map[string]interface{})
	var target_bucket, target_prefix string
	if v, ok := c["target_bucket"]; ok {
		target_bucket = v.(string)
	}
	if v, ok := c["target_prefix"]; ok {
		target_prefix = v.(string)
	}
	isEnable := target_bucket != "" || target_prefix != ""
	var err error
	var body []byte
	if isEnable {
		loggingConfig := oss.LoggingXML{}
		loggingConfig.LoggingEnabled.TargetBucket = target_bucket
		loggingConfig.LoggingEnabled.TargetPrefix = target_prefix
		body, err = xml.Marshal(loggingConfig)
	} else {
		body, err = xml.Marshal(struct {
			XMLName xml.Name `xml:"BucketLoggingStatus"`
		}{})
	}
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketLogging", errs.AliyunOssGoSdk)
	}
	raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"logging": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketLogging", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("SetBucketLogging", raw, requestInfo, map[string]interface{}{
		"bucketName":   d.Id(),
		"targetBucket": target_bucket,
		"targetPrefix": target_prefix,
		"isEnable":     target_bucket != "",
	})
	return nil
}

func resourceAlicloudOssBucketRefererUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	config := d.Get("referer_config").([]interface{})
	var requestInfo *oss.Client
	if config == nil || len(config) < 1 {
		log.Printf("[DEBUG] OSS set bucket referer as nil")
		body, err := xml.Marshal(oss.RefererXML{AllowEmptyReferer: true, RefererList: []string{""}})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketReferer", errs.AliyunOssGoSdk)
		}
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"referer": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketReferer", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("SetBucketReferer", raw, requestInfo, map[string]interface{}{
			"allowEmptyReferer": true,
			"bucketName":        d.Id(),
		})
		return nil
	}

	c := config[0].(map[string]interface{})

	var allow bool
	var referers []string
	if v, ok := c["allow_empty"]; ok {
		allow = v.(bool)
	}
	if v, ok := c["referers"]; ok {
		for _, referer := range v.([]interface{}) {
			referers = append(referers, referer.(string))
		}
	}
	refererConfig := oss.RefererXML{AllowEmptyReferer: allow, RefererList: referers}
	body, err := xml.Marshal(refererConfig)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketReferer", errs.AliyunOssGoSdk)
	}
	raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"referer": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketReferer", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("SetBucketReferer", raw, requestInfo, map[string]interface{}{
		"bucketName":        d.Id(),
		"referers":          referers,
		"allowEmptyReferer": allow,
	})
	return nil
}

func resourceAlicloudOssBucketLifecycleRuleUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	bucket := d.Id()
	lifecycleRules := d.Get("lifecycle_rule").([]interface{})
	var requestInfo *oss.Client
	if lifecycleRules == nil || len(lifecycleRules) == 0 {
		raw, requestInfo, err := doOssBucketRequest(ctx, client, bucket, http.MethodDelete, map[string]interface{}{"lifecycle": nil}, nil, nil, http.StatusNoContent)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteBucketLifecycle", errs.AliyunOssGoSdk)

		}
		logs.AddDebug("DeleteBucketLifecycle", raw, requestInfo, map[string]interface{}{
			"bucketName": bucket,
		})
		err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
			var result oss.GetBucketLifecycleResult
			_, _, err := doOssBucketRequestResult(ctx, client, bucket, http.MethodGet, map[string]interface{}{"lifecycle": nil}, nil, nil, http.StatusOK, &result)
			if errs.IsExpectedErrors(err, []string{"NoSuchLifecycle"}) || err == nil && len(result.Rules) == 0 {
				return nil, "done", nil
			}
			if err != nil {
				return nil, "", err
			}
			return nil, "pending", nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "GetBucketLifecycle", errs.AliyunOssGoSdk)
		}
		return nil
	}

	rules := make([]oss.LifecycleRule, 0, len(lifecycleRules))

	for i, lifecycleRule := range lifecycleRules {
		r := lifecycleRule.(map[string]interface{})

		rule := oss.LifecycleRule{
			Prefix: r["prefix"].(string),
		}

		// ID
		if val, ok := r["id"].(string); ok && val != "" {
			rule.ID = val
		}

		// Enabled
		if val, ok := r["enabled"].(bool); ok && val {
			rule.Status = string(ExpirationStatusEnabled)
		} else {
			rule.Status = string(ExpirationStatusDisabled)
		}

		// Expiration
		expiration := d.Get(fmt.Sprintf("lifecycle_rule.%d.expiration", i)).(*schema.Set).List()
		if len(expiration) > 0 {
			e := expiration[0].(map[string]interface{})
			i := oss.LifecycleExpiration{}
			valDate, _ := e["date"].(string)
			valCreatedBeforeDate, _ := e["created_before_date"].(string)
			valDays, _ := e["days"].(int)

			if val, ok := e["expired_object_delete_marker"].(bool); ok && val {
				if valDays > 0 || valDate != "" || valCreatedBeforeDate != "" {
					return errs.WrapError(errs.Error("'date/created_before_date/days' conflicts with 'expired_object_delete_marker'. One and only one of them can be specified in one expiration configuration."))
				}
				i.ExpiredObjectDeleteMarker = &val
			} else {
				cnt := 0
				if valDate != "" {
					i.Date = fmt.Sprintf("%sT00:00:00.000Z", valDate)
					cnt++
				}
				if valCreatedBeforeDate != "" {
					i.CreatedBeforeDate = fmt.Sprintf("%sT00:00:00.000Z", valCreatedBeforeDate)
					cnt++
				}
				if valDays > 0 {
					i.Days = valDays
					cnt++
				}

				if cnt != 1 {
					return errs.WrapError(errs.Error("One and only one of 'date', 'created_before_date' and 'days' can be specified in one expiration configuration."))
				}
			}
			rule.Expiration = &i
		}

		// Transitions
		transitions := d.Get(fmt.Sprintf("lifecycle_rule.%d.transitions", i)).(*schema.Set).List()
		if len(transitions) > 0 {
			for _, transition := range transitions {
				i := oss.LifecycleTransition{}

				valCreatedBeforeDate := transition.(map[string]interface{})["created_before_date"].(string)
				valDays := transition.(map[string]interface{})["days"].(int)
				valStorageClass := transition.(map[string]interface{})["storage_class"].(string)

				if (valCreatedBeforeDate != "" && valDays > 0) || (valCreatedBeforeDate == "" && valDays <= 0) || (valStorageClass == "") {
					return errs.WrapError(errs.Error("'CreatedBeforeDate' conflicts with 'Days'. One and only one of them can be specified in one transition configuration. 'storage_class' must be set."))
				}

				if valCreatedBeforeDate != "" {
					i.CreatedBeforeDate = fmt.Sprintf("%sT00:00:00.000Z", valCreatedBeforeDate)
				}
				if valDays > 0 {
					i.Days = valDays
				}

				if valStorageClass != "" {
					i.StorageClass = oss.StorageClassType(valStorageClass)
				}

				if val, ok := transition.(map[string]interface{})["is_access_time"].(bool); ok && val {
					i.IsAccessTime = &val
					if val1, ok := transition.(map[string]interface{})["return_to_std_when_visit"].(bool); ok {
						i.ReturnToStdWhenVisit = &val1
					}
				}

				rule.Transitions = append(rule.Transitions, i)
			}
		}

		// AbortMultipartUpload
		abortMultipartUpload := d.Get(fmt.Sprintf("lifecycle_rule.%d.abort_multipart_upload", i)).(*schema.Set).List()
		if len(abortMultipartUpload) > 0 {
			e := abortMultipartUpload[0].(map[string]interface{})
			i := oss.LifecycleAbortMultipartUpload{}
			valCreatedBeforeDate, _ := e["created_before_date"].(string)
			valDays, _ := e["days"].(int)

			if (valCreatedBeforeDate != "" && valDays > 0) || (valCreatedBeforeDate == "" && valDays <= 0) {
				return errs.WrapError(errs.Error("'CreatedBeforeDate' conflicts with 'days'. One and only one of them can be specified in one abort_multipart_upload configuration."))
			}

			if valCreatedBeforeDate != "" {
				i.CreatedBeforeDate = fmt.Sprintf("%sT00:00:00.000Z", valCreatedBeforeDate)
			}
			if valDays > 0 {
				i.Days = valDays
			}
			rule.AbortMultipartUpload = &i
		}

		// Noncurrent Version Expiration
		noncurrentVersionExpiration := d.Get(fmt.Sprintf("lifecycle_rule.%d.noncurrent_version_expiration", i)).(*schema.Set).List()
		if len(noncurrentVersionExpiration) > 0 {
			e := noncurrentVersionExpiration[0].(map[string]interface{})
			i := oss.LifecycleVersionExpiration{}
			valDays, _ := e["days"].(int)
			i.NoncurrentDays = valDays
			rule.NonVersionExpiration = &i
		}

		// Noncurrent Version Transitions
		noncurrentVersionTransitions := d.Get(fmt.Sprintf("lifecycle_rule.%d.noncurrent_version_transition", i)).(*schema.Set).List()
		if len(noncurrentVersionTransitions) > 0 {
			for _, transition := range noncurrentVersionTransitions {
				i := oss.LifecycleVersionTransition{}

				valDays := transition.(map[string]interface{})["days"].(int)
				valStorageClass := transition.(map[string]interface{})["storage_class"].(string)

				i.NoncurrentDays = valDays
				i.StorageClass = oss.StorageClassType(valStorageClass)

				if val, ok := transition.(map[string]interface{})["is_access_time"].(bool); ok && val {
					i.IsAccessTime = &val
					if val1, ok := transition.(map[string]interface{})["return_to_std_when_visit"].(bool); ok {
						i.ReturnToStdWhenVisit = &val1
					}
				}

				rule.NonVersionTransitions = append(rule.NonVersionTransitions, i)
			}
		}

		// tags
		ruleTagsMap := d.Get(fmt.Sprintf("lifecycle_rule.%d.tags", i)).(map[string]interface{})
		if ruleTagsMap != nil {
			for k, v := range ruleTagsMap {
				rule.Tags = append(rule.Tags, oss.Tag{
					Key:   k,
					Value: v.(string),
				})
			}
		}

		// filter
		ruleFilter := d.Get(fmt.Sprintf("lifecycle_rule.%d.filter", i)).([]interface{})
		if len(ruleFilter) > 0 {
			e := ruleFilter[0].(map[string]interface{})
			filter := oss.LifecycleFilter{}
			filterNotElems, _ := e["not"].([]interface{})
			for _, notElem := range filterNotElems {
				filterNot := oss.LifecycleFilterNot{}
				//prefix
				filterNot.Prefix = notElem.(map[string]interface{})["prefix"].(string)

				//tag
				filterNotTagElems := notElem.(map[string]interface{})["tag"].([]interface{})
				if len(filterNotTagElems) > 0 {
					filterNotTagElem := filterNotTagElems[0].(map[string]interface{})
					tag := oss.Tag{}
					tag.Key = filterNotTagElem["key"].(string)
					tag.Value = filterNotTagElem["value"].(string)
					filterNot.Tag = &tag
				}
				filter.Not = append(filter.Not, filterNot)
			}

			if v, ok := e["object_size_greater_than"].(int); ok && v > 0 {
				greater := int64(v)
				filter.ObjectSizeGreaterThan = &greater
			}

			if v, ok := e["object_size_less_than"].(int); ok && v > 0 {
				less := int64(v)
				filter.ObjectSizeLessThan = &less
			}

			rule.Filter = &filter
		}

		rules = append(rules, rule)
	}

	options := []oss.Option{}
	if d.Get("lifecycle_rule_allow_same_action_overlap").(bool) {
		options = append(options, oss.AllowSameActionOverLap(true))
	}
	body, err := xml.Marshal(oss.LifecycleConfiguration{Rules: rules})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketLifecycle", errs.AliyunOssGoSdk)
	}
	options = append(options, oss.ContentType(http.DetectContentType(body)))
	raw, requestInfo, err := doOssBucketRequest(ctx, client, bucket, http.MethodPut, map[string]interface{}{"lifecycle": nil}, options, bytes.NewReader(body), http.StatusOK)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketLifecycle", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("SetBucketLifecycle", raw, requestInfo, map[string]interface{}{
		"bucketName": bucket,
		"rules":      rules,
	})
	return nil
}

func resourceAlicloudOssBucketPolicyUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	bucket := d.Id()
	policy := d.Get("policy").(string)
	var requestInfo *oss.Client
	if len(policy) == 0 {
		params := map[string]interface{}{}
		params["policy"] = nil
		raw, requestInfo, err := doOssBucketRequest(ctx, client, bucket, http.MethodDelete, params, nil, nil, http.StatusNoContent)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeletePolicyByConn", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("DeletePolicyByConn", raw, requestInfo, params)
		return nil
	}
	params := map[string]interface{}{}
	params["policy"] = nil
	raw, requestInfo, err := doOssBucketRequest(ctx, client, bucket, http.MethodPut, params, nil, strings.NewReader(policy), http.StatusOK)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "PutPolicyByConn", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("PutPolicyByConn", raw, requestInfo, map[string]interface{}{
		"params": params,
		"body":   policy,
	})
	return nil
}

func resourceAlicloudOssBucketEncryptionUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	encryption_rule := d.Get("server_side_encryption_rule").([]interface{})
	var requestInfo *oss.Client
	if encryption_rule == nil || len(encryption_rule) == 0 {
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodDelete, map[string]interface{}{"encryption": nil}, nil, nil, http.StatusNoContent)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteBucketEncryption", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("DeleteBucketEncryption", raw, requestInfo, map[string]string{"bucketName": d.Id()})
		err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
			result, err := getOssBucketInfo(ctx, client, d.Id())
			if err != nil {
				return nil, "", err
			}
			if result.BucketInfo.SseRule.SSEAlgorithm != "" {
				return nil, "pending", nil
			}
			return nil, "done", nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		return nil
	}

	var sseRule oss.ServerEncryptionRule
	c := encryption_rule[0].(map[string]interface{})
	if v, ok := c["sse_algorithm"]; ok {
		sseRule.SSEDefault.SSEAlgorithm = v.(string)
	}

	if v, ok := c["kms_master_key_id"]; ok {
		sseRule.SSEDefault.KMSMasterKeyID = v.(string)
	}

	if v, ok := c["kms_data_encryption"]; ok {
		sseRule.SSEDefault.KMSDataEncryption = v.(string)
	}

	body, err := xml.Marshal(sseRule)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketEncryption", errs.AliyunOssGoSdk)
	}
	raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"encryption": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketEncryption", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("SetBucketEncryption", raw, requestInfo, map[string]interface{}{
		"bucketName":     d.Id(),
		"encryptionRule": sseRule,
	})
	err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
		result, err := getOssBucketInfo(ctx, client, d.Id())
		if err != nil {
			return nil, "", err
		}
		actual := result.BucketInfo.SseRule
		expected := sseRule.SSEDefault
		if actual.SSEAlgorithm != expected.SSEAlgorithm ||
			expected.KMSMasterKeyID != "" && actual.KMSMasterKeyID != expected.KMSMasterKeyID ||
			expected.KMSDataEncryption != "" && actual.KMSDataEncryption != expected.KMSDataEncryption {
			return nil, "pending", nil
		}
		return nil, "done", nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func resourceAlicloudOssBucketTaggingUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	tagsMap := d.Get("tags").(map[string]interface{})
	var requestInfo *oss.Client
	if tagsMap == nil || len(tagsMap) == 0 {
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodDelete, map[string]interface{}{"tagging": nil}, nil, nil, http.StatusNoContent)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteBucketTagging", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("DeleteBucketTagging", raw, requestInfo, map[string]string{"bucketName": d.Id()})
		return nil
	}

	// Put tagging
	var bTagging oss.Tagging
	for k, v := range tagsMap {
		bTagging.Tags = append(bTagging.Tags, oss.Tag{
			Key:   k,
			Value: v.(string),
		})
	}
	body, err := xml.Marshal(bTagging)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketTagging", errs.AliyunOssGoSdk)
	}
	raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"tagging": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketTagging", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("SetBucketTagging", raw, requestInfo, map[string]interface{}{
		"bucketName": d.Id(),
		"tagging":    bTagging,
	})
	return nil
}

func resourceAlicloudOssBucketVersioningUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	versioning := d.Get("versioning").([]interface{})
	if len(versioning) == 1 {
		var status string
		c := versioning[0].(map[string]interface{})
		if v, ok := c["status"]; ok {
			status = v.(string)
		}

		versioningCfg := oss.VersioningConfig{}
		versioningCfg.Status = status
		var requestInfo *oss.Client
		body, err := xml.Marshal(versioningCfg)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketVersioning", errs.AliyunOssGoSdk)
		}
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"versioning": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketVersioning", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("SetBucketVersioning", raw, requestInfo, map[string]interface{}{
			"bucketName":       d.Id(),
			"versioningConfig": versioningCfg,
		})
		err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
			result, err := getOssBucketInfo(ctx, client, d.Id())
			if err != nil {
				return nil, "", err
			}
			if result.BucketInfo.Versioning != status {
				return nil, "pending", nil
			}
			return nil, "done", nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	return nil
}

func resourceAlicloudOssBucketTransferAccUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData) error {
	acc := d.Get("transfer_acceleration").([]interface{})
	if len(acc) == 1 {
		var requestInfo *oss.Client
		var aacCfg oss.TransferAccConfiguration
		c := acc[0].(map[string]interface{})
		if v, ok := c["enabled"]; ok {
			aacCfg.Enabled = v.(bool)
		}

		body, err := xml.Marshal(aacCfg)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketTransferAcc", errs.AliyunOssGoSdk)
		}
		raw, requestInfo, err := doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"transferAcceleration": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "SetBucketTransferAcc", errs.AliyunOssGoSdk)
		}
		logs.AddDebug("SetBucketTransferAcc", raw, requestInfo, map[string]interface{}{
			"bucketName":               d.Id(),
			"TransferAccConfiguration": aacCfg,
		})
	}

	return nil
}

func resourceAlicloudOssBucketAccessMonitorUpdate(ctx context.Context, client *tfclient.AliyunClient, d *schema.ResourceData, flag bool) error {
	am := d.Get("access_monitor").([]interface{})
	if len(am) == 1 {
		var requestInfo *oss.Client
		var amCfg oss.PutBucketAccessMonitor
		c := am[0].(map[string]interface{})
		if v, ok := c["status"]; ok {
			amCfg.Status = v.(string)
		}

		if (flag && amCfg.Status == "Enabled") || (!flag && amCfg.Status == "Disabled") {
			var raw *oss.Response
			body, err := xml.Marshal(amCfg)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "PutBucketAccessMonitor", errs.AliyunOssGoSdk)
			}
			raw, requestInfo, err = doOssBucketRequest(ctx, client, d.Id(), http.MethodPut, map[string]interface{}{"accessmonitor": nil}, []oss.Option{oss.ContentType(http.DetectContentType(body))}, bytes.NewReader(body), http.StatusOK)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "PutBucketAccessMonitor", errs.AliyunOssGoSdk)
			}
			logs.AddDebug("PutBucketAccessMonitor", raw, requestInfo, map[string]interface{}{
				"bucketName":             d.Id(),
				"PutBucketAccessMonitor": amCfg,
			})

			// IsAccessTime lifecycle rules require the requested monitor status to be observable.
			err = waitForOssBucketState(ctx, client, func() (interface{}, string, error) {
				var result oss.GetBucketAccessMonitorResult
				_, _, err := doOssBucketRequestResult(ctx, client, d.Id(), http.MethodGet, map[string]interface{}{"accessmonitor": nil}, nil, nil, http.StatusOK, &result)
				if err != nil {
					return nil, "", err
				}
				if result.Status != amCfg.Status {
					return result, "pending", nil
				}
				return result, "done", nil
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	return nil
}

type ossObjectVersionIdentity struct {
	key       string
	versionId string
}

// verifyDeletedObjectVersions reconciles the requested key/version pairs with
// the successful entries of a DeleteMultipleObjects response. OSS reports
// objects it failed to delete by omitting them from the HTTP 200 response body
// instead of returning an error, so a missing entry must fail the cleanup
// rather than being counted as deleted.
func verifyDeletedObjectVersions(bucketName string, requested []oss.DeleteObject, result oss.DeleteObjectVersionsResult) error {
	deleted := make(map[ossObjectVersionIdentity]struct{}, len(result.DeletedObjectsDetail))
	for _, detail := range result.DeletedObjectsDetail {
		deleted[ossObjectVersionIdentity{key: detail.Key, versionId: detail.VersionId}] = struct{}{}
	}
	missingCount := 0
	missingSample := make([]string, 0)
	for _, object := range requested {
		if _, ok := deleted[ossObjectVersionIdentity{key: object.Key, versionId: object.VersionId}]; ok {
			continue
		}
		missingCount++
		if len(missingSample) < ossObjectVersionMissingSampleSize {
			missingSample = append(missingSample, fmt.Sprintf("%#v (version %#v)", object.Key, object.VersionId))
		}
	}
	if missingCount == 0 {
		return nil
	}
	return errs.Error("The OSS DeleteObjectVersions response for bucket %#v reported %d of %d requested object versions as deleted; undeleted entries include %s", bucketName, len(requested)-missingCount, len(requested), strings.Join(missingSample, ", "))
}

const ossObjectVersionMissingSampleSize = 10

type ossObjectVersionPage struct {
	isTruncated         bool
	nextKeyMarker       string
	nextVersionIdMarker string
}

// forceDestroyOssBucketObjects deletes every object version and delete marker
// of the bucket. ListObjectVersions returns at most one page per request, so
// the cleanup walks the result set through the key and version-id markers until
// the listing is no longer truncated. Each page releases the provider OSS
// client lock before the next page is processed.
func forceDestroyOssBucketObjects(ctx context.Context, client *tfclient.AliyunClient, bucketName string) error {
	var keyMarker, versionIdMarker string
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
			bucket, err := ossClient.Bucket(bucketName)
			if err != nil {
				return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, bucketName, "Bucket", errs.AliyunOssGoSdk)
			}
			listOptions := []oss.Option{oss.WithContext(ctx)}
			if keyMarker != "" {
				listOptions = append(listOptions, oss.KeyMarker(keyMarker))
			}
			if versionIdMarker != "" {
				listOptions = append(listOptions, oss.VersionIdMarker(versionIdMarker))
			}
			versionList, err := bucket.ListObjectVersions(listOptions...)
			if err != nil {
				return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, bucketName, "ListObjectVersions", errs.AliyunOssGoSdk)
			}
			logs.AddDebug("ListObjectVersions", versionList, ossClient, map[string]interface{}{
				"bucketName":      bucketName,
				"keyMarker":       keyMarker,
				"versionIdMarker": versionIdMarker,
			})

			objectsToDelete := make([]oss.DeleteObject, 0, len(versionList.ObjectVersions)+len(versionList.ObjectDeleteMarkers))
			for _, object := range versionList.ObjectDeleteMarkers {
				objectsToDelete = append(objectsToDelete, oss.DeleteObject{Key: object.Key, VersionId: object.VersionId})
			}
			for _, object := range versionList.ObjectVersions {
				objectsToDelete = append(objectsToDelete, oss.DeleteObject{Key: object.Key, VersionId: object.VersionId})
			}
			if len(objectsToDelete) > 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				deletedResult, err := bucket.DeleteObjectVersions(objectsToDelete, oss.WithContext(ctx))
				if err != nil {
					return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, bucketName, "DeleteObjectVersions", errs.AliyunOssGoSdk)
				}
				logs.AddDebug("DeleteObjectVersions", deletedResult, ossClient, map[string]string{"bucketName": bucketName})
				if err := verifyDeletedObjectVersions(bucketName, objectsToDelete, deletedResult); err != nil {
					return nil, err
				}
			}
			return ossObjectVersionPage{
				isTruncated:         versionList.IsTruncated,
				nextKeyMarker:       versionList.NextKeyMarker,
				nextVersionIdMarker: versionList.NextVersionIdMarker,
			}, nil
		})
		if err != nil {
			return err
		}
		page := raw.(ossObjectVersionPage)
		if !page.isTruncated {
			return nil
		}
		if page.nextKeyMarker == "" {
			return errs.Error("The OSS ListObjectVersions response for bucket %#v is truncated without a next key marker.", bucketName)
		}
		if page.nextKeyMarker == keyMarker && page.nextVersionIdMarker == versionIdMarker {
			return errs.Error("The OSS ListObjectVersions pagination for bucket %#v did not advance past key marker %#v.", bucketName, keyMarker)
		}
		keyMarker, versionIdMarker = page.nextKeyMarker, page.nextVersionIdMarker
	}
}

func resourceAlicloudOssBucketDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	deleteCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()
	deleteDeadline, _ := deleteCtx.Deadline()
	deletePolicy := helper.DefaultWritePolicy()
	if d.Get("force_destroy").(bool) {
		deletePolicy = deletePolicy.WithExtraCodes("BucketNotEmpty")
	}
	alreadyAbsent := false
	_, err := retryOssWithPolicy(deleteCtx, client.GetRetryTimeout(time.Until(deleteDeadline)), deletePolicy, func() (struct{}, error) {
		raw, requestInfo, err := doOssBucketRequest(deleteCtx, client, d.Id(), http.MethodDelete, map[string]interface{}{}, nil, nil, http.StatusNoContent)
		if err != nil {
			if ossNoSuchBucketError(err) {
				// The bucket is already gone; the post-delete wait is skipped.
				alreadyAbsent = true
				return struct{}{}, nil
			}
			if errs.IsExpectedErrors(err, []string{"BucketNotEmpty"}) && d.Get("force_destroy").(bool) {
				if er := forceDestroyOssBucketObjects(deleteCtx, client, d.Id()); er != nil {
					// Cleanup failures must not replay the root DeleteBucket request.
					return struct{}{}, ossNonRetryable(er)
				}
			}
			return struct{}{}, err
		}
		logs.AddDebug("DeleteBucket", raw, requestInfo, map[string]string{"bucketName": d.Id()})
		return struct{}{}, nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteBucket", errs.AliyunOssGoSdk)
	}
	if alreadyAbsent {
		return nil
	}
	err = waitForOssBucketState(deleteCtx, client, func() (interface{}, string, error) {
		_, err := getOssBucketInfo(deleteCtx, client, d.Id())
		if err == nil {
			return nil, "pending", nil
		}
		if ossNoSuchBucketError(err) || errs.IsExpectedErrors(err, []string{"AccessDenied"}) {
			return nil, "done", nil
		}
		return nil, "", err
	})
	return errs.WrapError(err)
}

func expirationHash(v interface{}) int {
	var buf bytes.Buffer
	m := v.(map[string]interface{})
	if v, ok := m["date"]; ok {
		buf.WriteString(fmt.Sprintf("%s-", v.(string)))
	}
	if v, ok := m["created_before_date"]; ok {
		buf.WriteString(fmt.Sprintf("%s-", v.(string)))
	}
	if v, ok := m["days"]; ok {
		buf.WriteString(fmt.Sprintf("%d-", v.(int)))
	}
	if v, ok := m["expired_object_delete_marker"]; ok {
		buf.WriteString(fmt.Sprintf("%v-", v.(bool)))
	}
	return helper.Hashcode(buf.String())
}

func transitionsHash(v interface{}) int {
	var buf bytes.Buffer
	m := v.(map[string]interface{})
	if v, ok := m["created_before_date"]; ok {
		buf.WriteString(fmt.Sprintf("%s-", v.(string)))
	}
	if v, ok := m["storage_class"]; ok {
		buf.WriteString(fmt.Sprintf("%s-", v.(string)))
	}
	if v, ok := m["days"]; ok {
		buf.WriteString(fmt.Sprintf("%d-", v.(int)))
	}
	if v, ok := m["is_access_time"]; ok {
		buf.WriteString(fmt.Sprintf("%v-", v.(bool)))
	}
	if v, ok := m["return_to_std_when_visit"]; ok {
		buf.WriteString(fmt.Sprintf("%v-", v.(bool)))
	}
	return helper.Hashcode(buf.String())
}

func abortMultipartUploadHash(v interface{}) int {
	var buf bytes.Buffer
	m := v.(map[string]interface{})
	if v, ok := m["created_before_date"]; ok {
		buf.WriteString(fmt.Sprintf("%s-", v.(string)))
	}
	if v, ok := m["days"]; ok {
		buf.WriteString(fmt.Sprintf("%d-", v.(int)))
	}
	return helper.Hashcode(buf.String())
}
