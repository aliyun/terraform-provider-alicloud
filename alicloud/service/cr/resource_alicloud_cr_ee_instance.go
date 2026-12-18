// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cr

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"

	"github.com/PaesslerAG/jsonpath"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudCrInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudCrInstanceCreate,
		Read:   resourceAliCloudCrInstanceRead,
		Update: resourceAliCloudCrInstanceUpdate,
		Delete: resourceAliCloudCrInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(6 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"custom_oss_bucket": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"default_oss_bucket": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"true", "false"}, false),
			},
			"end_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"image_scanner": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"ACR", "SAS", "DISABLE"}, false),
			},
			"instance_endpoints": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"acl_enable": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"acl_entries": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"entry": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"domains": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"domain": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"endpoint_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"enable": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"linked_vpcs": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"vpc_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"instance_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"instance_type": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validators.StringInSlice([]string{"Basic", "Standard", "Advanced", "Economy"}, false),
			},
			"namespace_quota": {
				Type:     schema.TypeInt,
				Optional: true,
				ValidateFunc: func(val interface{}, key string) (warns []string, errs []error) {
					v := val.(int)
					if v < 0 || v > 100000 {
						errs = append(errs, fmt.Errorf("%q must be between 0 and 100000 inclusive, and multiple of 5, got: %d", key, v))
					}

					if !validators.SkipResourceSchemaValidation() && (v > 0 && v%5 != 0) {
						errs = append(errs, fmt.Errorf("%q must be multiple of 5, got: %d", key, v))
					}
					return
				},
			},
			"kms_encrypted_password": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: kmsDiffSuppressFunc,
			},
			"kms_encryption_context": {
				Type:     schema.TypeMap,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("kms_encrypted_password").(string) == ""
				},
				Elem: schema.TypeString,
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"payment_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Subscription", "PayAsYouGo"}, false),
			},
			"period": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"renew_period": {
				Type:     schema.TypeInt,
				Optional: true,
				// renew_period is Optional+Computed: when the config omits it,
				// helper/schema's diffString drops the removal (removed &&
				// Computed returns no diff), so the period observed by Read from
				// QueryAvailableInstances (RenewalDuration) is preserved and an
				// unmanaged renewal on an existing Subscription instance plans no
				// change. Optional-only previously planned renew_period 12→0 while
				// renewal_status kept AutoRenewal, and the update failed at the
				// required-period guard below on two successive runs — a change in
				// failure mode versus the baseline replacement plan (the MR
				// 31041171 P1). An explicit switch to AutoRenewal is still validated
				// by the guard: with no observed period in state it fails locally
				// naming renew_period, and with one it stages that period.
				// The DiffSuppressFunc below only guards the explicitly configured
				// case: renew_period drives auto-renewal only; for ManualRenewal the
				// API retains a dormant RenewalDuration from the last AutoRenewal
				// setting, so suppress drift between that dormant value and the
				// configured renew_period (the in-place renewal switch must not
				// produce a spurious non-empty plan).
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
						return false
					}
					return true
				},
			},
			"renewal_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"AutoRenewal", "ManualRenewal"}, false),
			},
			"repo_quota": {
				Type:     schema.TypeInt,
				Optional: true,
				ValidateFunc: func(val interface{}, key string) (warns []string, errs []error) {
					v := val.(int)
					if v < 0 || v > 1000000 {
						errs = append(errs, fmt.Errorf("%q must be between 0 and 1000000 inclusive, multiple of 1000: %d", key, v))
					}
					if !validators.SkipResourceSchemaValidation() && (v > 0 && v%1000 != 0) {
						errs = append(errs, fmt.Errorf("%q must be multiple of 1000, got: %d", key, v))
					}
					return
				},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"vpc_quota": {
				Type:     schema.TypeInt,
				Optional: true,
				ValidateFunc: func(val interface{}, key string) (warns []string, errs []error) {
					v := val.(int)
					if v < 0 || v > 100 {
						errs = append(errs, fmt.Errorf("%q must be between 0 and 100 inclusive, got: %d", key, v))
					}
					return
				},
			},
			"created_time": {
				Type:       schema.TypeString,
				Computed:   true,
				Deprecated: "Field 'created_time' has been deprecated since provider version 1.235.0. New field 'create_time' instead.",
			},
		},
	}
}

func resourceAliCloudCrInstanceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*tfclient.AliyunClient)

	action := "CreateInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["ClientToken"] = helper.BuildClientToken(action)

	parameterMapList := make([]map[string]interface{}, 0)
	if v, ok := d.GetOk("vpc_quota"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "vpc_num",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("custom_oss_bucket"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "InstanceStorageName",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("default_oss_bucket"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "DefaultOssBucket",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("instance_name"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "InstanceName",
			"Value": v,
		})
	}
	parameterMapList = append(parameterMapList, map[string]interface{}{
		"Code":  "Region",
		"Value": client.RegionId,
	})
	if v, ok := d.GetOk("repo_quota"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "RepoQuota",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("namespace_quota"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "NamespaceQuota",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("instance_type"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "InstanceType",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("image_scanner"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "image_scanner",
			"Value": v,
		})
	}
	request["Parameter"] = parameterMapList

	request["SubscriptionType"] = d.Get("payment_type")
	if v, ok := d.GetOk("renewal_status"); ok {
		request["RenewalStatus"] = v
	}
	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}
	if v, ok := d.GetOkExists("renew_period"); ok {
		request["RenewPeriod"] = v
	}
	var endpoint string
	request["ProductCode"] = "acr"
	request["ProductType"] = "acr_ee_public_cn"
	if client.IsInternationalAccount() {
		request["ProductType"] = "acr_ee_public_intl"
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductCode"] = "acr"
				request["ProductType"] = "acr_ee_public_intl"
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cr_ee_instance", action, errs.AlibabaCloudSdkGoERROR)
	}
	if fmt.Sprint(response["Code"]) != "Success" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}

	id, _ := jsonpath.Get("$.Data.InstanceId", response)
	d.SetId(fmt.Sprint(id))

	crServiceV2 := CrServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"RUNNING"}, d.Timeout(schema.TimeoutCreate), 60*time.Second, crServiceV2.CrInstanceStateRefreshFunc(d.Id(), "InstanceStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudCrInstanceUpdate(d, meta)
}

func resourceAliCloudCrInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	crServiceV2 := CrServiceV2{client}

	objectRaw, err := crServiceV2.DescribeCrInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cr_ee_instance DescribeCrInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("instance_name", objectRaw["InstanceName"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	if objectRaw["InstanceSpecification"] != nil {
		d.Set("instance_type", strings.TrimPrefix(objectRaw["InstanceSpecification"].(string), "Enterprise_"))
	}
	d.Set("status", objectRaw["InstanceStatus"])
	d.Set("tags", tags.TagsToMap(objectRaw["Tags"]))

	objectRaw, err = crServiceV2.DescribeInstanceQueryAvailableInstances(d)
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("end_time", objectRaw["EndTime"])
	d.Set("payment_type", objectRaw["SubscriptionType"])
	d.Set("region_id", objectRaw["Region"])
	d.Set("renewal_status", objectRaw["RenewStatus"])
	d.Set("renew_period", objectRaw["RenewalDuration"])

	objectRaw, err = crServiceV2.DescribeInstanceListInstanceEndpoint(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	endpointsRaw, _ := jsonpath.Get("$.Endpoints", objectRaw)

	instanceEndpointsMaps := make([]map[string]interface{}, 0)
	if endpointsRaw != nil {
		for _, endpointsChildRaw := range convert.ConvertToInterfaceArray(endpointsRaw) {
			instanceEndpointsMap := make(map[string]interface{})
			endpointsChildRaw := endpointsChildRaw.(map[string]interface{})
			instanceEndpointsMap["enable"] = endpointsChildRaw["Enable"]
			instanceEndpointsMap["endpoint_type"] = endpointsChildRaw["EndpointType"]
			instanceEndpointsMap["status"] = endpointsChildRaw["Status"]
			instanceEndpointsMap["acl_enable"] = endpointsChildRaw["AclEnable"]

			linkedVpcsRaw := endpointsChildRaw["LinkedVpcs"]
			linkedVpcsMaps := make([]map[string]interface{}, 0)
			if linkedVpcsRaw != nil {
				for _, linkedVpcsChildRaw := range convert.ConvertToInterfaceArray(linkedVpcsRaw) {
					linkedVpcsMap := make(map[string]interface{})
					linkedVpcsChildRaw := linkedVpcsChildRaw.(map[string]interface{})
					linkedVpcsMap["vpc_id"] = linkedVpcsChildRaw["VpcId"]

					linkedVpcsMaps = append(linkedVpcsMaps, linkedVpcsMap)
				}
			}
			instanceEndpointsMap["linked_vpcs"] = linkedVpcsMaps

			aclEntriesRaw := endpointsChildRaw["AclEntries"]
			aclEntriesMaps := make([]map[string]interface{}, 0)
			if aclEntriesRaw != nil {
				for _, aclEntriesChildRaw := range convert.ConvertToInterfaceArray(aclEntriesRaw) {
					aclEntriesMap := make(map[string]interface{})
					aclEntriesChildRaw := aclEntriesChildRaw.(map[string]interface{})
					aclEntriesMap["entry"] = aclEntriesChildRaw["Entry"]

					aclEntriesMaps = append(aclEntriesMaps, aclEntriesMap)
				}
			}
			instanceEndpointsMap["acl_entries"] = aclEntriesMaps

			domainsRaw := endpointsChildRaw["Domains"]
			domainsMaps := make([]map[string]interface{}, 0)
			if domainsRaw != nil {
				for _, domainsChildRaw := range convert.ConvertToInterfaceArray(domainsRaw) {
					domainsMap := make(map[string]interface{})
					domainsChildRaw := domainsChildRaw.(map[string]interface{})
					domainsMap["domain"] = domainsChildRaw["Domain"]
					domainsMap["type"] = domainsChildRaw["Type"]

					domainsMaps = append(domainsMaps, domainsMap)
				}
			}
			instanceEndpointsMap["domains"] = domainsMaps
			instanceEndpointsMaps = append(instanceEndpointsMaps, instanceEndpointsMap)
		}
	}
	if err := d.Set("instance_endpoints", instanceEndpointsMaps); err != nil {
		return err
	}

	d.Set("created_time", d.Get("create_time"))
	return nil
}

func resourceAliCloudCrInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	action := "ChangeResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()
	request["ResourceRegionId"] = client.RegionId
	if _, ok := d.GetOk("resource_group_id"); ok && d.HasChange("resource_group_id") {
		update = true
	}
	request["ResourceGroupId"] = d.Get("resource_group_id")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("cr", "2018-12-01", action, query, request, true)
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
		crServiceV2 := CrServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("resource_group_id"))}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, crServiceV2.CrInstanceStateRefreshFunc(d.Id(), "ResourceGroupId", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ResetLoginPassword"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChanges("password", "kms_encrypted_password") {
		update = true
	}
	request["Password"] = d.Get("password")
	if update && request["Password"] == "" {
		kmsPassword, ok := d.Get("kms_encrypted_password").(string)
		if ok {
			decryptResp, err := decryptKmsPassword(meta.(*tfclient.AliyunClient), kmsPassword, d.Get("kms_encryption_context").(map[string]interface{}))
			if err != nil {
				return errs.WrapError(err)
			}
			request["Password"] = decryptResp
		}
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("cr", "2018-12-01", action, query, request, true)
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

	// Renewal attributes (renewal_status / renew_period) are updated in place via
	// the BssOpenApi SetRenewal action instead of forcing a Subscription instance
	// refund-and-recreate. payment_type remains ForceNew by design.
	//
	// When renewal settings are configured explicitly, CreateInstance already
	// carries them (RenewalStatus / RenewPeriod), and a new resource's prior
	// state is empty, so during the create-time Update pass
	// d.HasChange("renewal_status") fires spuriously and would send a second
	// billing request; callers who can buy the instance but lack
	// bss:ModifyPrepaidInstanceAutoRenew would fail the apply after a successful
	// purchase. Guard the whole renewal block with !d.IsNewResource() and let the
	// remaining post-create initialization run as usual; in-place renewal changes
	// take effect on subsequent updates.
	if !d.IsNewResource() {
		update = false
		action = "SetRenewal"
		request = make(map[string]interface{})
		query = make(map[string]interface{})
		request["InstanceIDs"] = d.Id()
		request["ProductCode"] = "acr"
		request["ProductType"] = "acr_ee_public_cn"
		if client.IsInternationalAccount() {
			request["ProductType"] = "acr_ee_public_intl"
		}
		request["SubscriptionType"] = d.Get("payment_type")
		// SetRenewal requires RenewalStatus; only stage the renewal request when a
		// status is known (config or read-back state), so a create-time Update with
		// renewal_status omitted but renew_period set does not call SetRenewal with
		// an empty required parameter.
		renewalStatus := d.Get("renewal_status").(string)
		if renewalStatus != "" {
			if d.HasChange("renewal_status") {
				update = true
			}
			request["RenewalStatus"] = renewalStatus
			// CR EE instances are monthly subscriptions (the schema exposes no
			// period-unit attribute), so the renewal period unit is "M" (Month).
			// SetRenewal requires RenewalPeriodUnit when RenewalStatus is AutoRenewal;
			// it is optional for ManualRenewal, so it is only set for AutoRenewal.
			renewalPeriodStaged := false
			if renewalStatus == "AutoRenewal" {
				request["RenewalPeriodUnit"] = "M"
				// RenewalPeriod is meaningful only for AutoRenewal; for ManualRenewal
				// the API ignores it and retains a dormant RenewalDuration, so it is
				// only staged for AutoRenewal. GetOk (which excludes the zero value)
				// plus an explicit > 0 check is used instead of the deprecated
				// GetOkExists, so an explicitly configured renew_period = 0 is never
				// sent as RenewalPeriod = 0.
				if v, ok := d.GetOk("renew_period"); ok && v.(int) > 0 {
					request["RenewalPeriod"] = v
					renewalPeriodStaged = true
				}
			}
			if d.HasChange("renew_period") {
				update = true
			}
			// SetRenewal rejects AutoRenewal without a positive RenewalPeriod. When
			// the renewal request is about to be sent, fail locally with a message
			// naming the missing attribute instead of sending the incomplete
			// request and waiting for the server to reject it.
			if update && renewalStatus == "AutoRenewal" && !renewalPeriodStaged {
				return errs.WrapError(fmt.Errorf("attribute '%s' is required when '%s' is %v ", "renew_period", "renewal_status", renewalStatus))
			}
		}
		var endpoint string
		if update {
			// SetRenewal only flips renewal billing attributes on an instance
			// that already exists, so it is an idempotent write: run it under
			// the shared DefaultWritePolicy with SDK auto-retry disabled, so
			// RetryWithPolicy is the single owner of retry decisions.
			//
			// Site correction: a Subscription instance bought while the
			// account was misjudged as domestic may be billed under the
			// international product code. The first NotApplicable on a
			// non-international account switches ProductType to
			// acr_ee_public_intl and the international BssOpenApi endpoint
			// exactly once and retries; after the correction (or on a properly
			// detected international account) NotApplicable is terminal, so
			// the update fails fast instead of hammering the endpoint without
			// backoff until the whole Update timeout elapses.
			siteCorrected := false
			response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate),
				helper.DefaultWritePolicy().WithExtraRetryable(func(err error) bool {
					if siteCorrected || client.IsInternationalAccount() || !errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
						return false
					}
					siteCorrected = true
					request["ProductType"] = "acr_ee_public_intl"
					endpoint = config.BssOpenAPIEndpointInternational
					return true
				}),
				func() (map[string]interface{}, error) {
					return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, false, endpoint)
				})
			logs.AddDebug(action, response, request)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
	}

	if d.HasChange("tags") {
		crServiceV2 := CrServiceV2{client}
		if err := crServiceV2.SetResourceTags(d, "Instance"); err != nil {
			return errs.WrapError(err)
		}
	}

	d.Partial(false)
	return resourceAliCloudCrInstanceRead(d, meta)
}

func resourceAliCloudCrInstanceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*tfclient.AliyunClient)
	action := "RefundInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["InstanceId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)

	request["ImmediatelyRelease"] = "1"
	var endpoint string
	request["ProductCode"] = "acr"
	request["ProductType"] = "acr_ee_public_cn"
	if client.IsInternationalAccount() {
		request["ProductType"] = "acr_ee_public_intl"
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductCode"] = "acr"
				request["ProductType"] = "acr_ee_public_intl"
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotExists"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	crServiceV2 := CrServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"INSTANCE_NOT_EXIST"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, crServiceV2.DescribeAsyncCrInstanceStateRefreshFunc(d, response, "$.Code", []string{}))
	if jobDetail, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id(), jobDetail)
	}

	return nil
}
