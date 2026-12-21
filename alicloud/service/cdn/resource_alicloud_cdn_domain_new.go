// Package cdn. This file is generated automatically. Please do not modify it manually, thank you!
package cdn

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"encoding/json"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sslcertificateservice"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudCdnDomain() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudCdnDomainCreate,
		Read:   resourceAliCloudCdnDomainRead,
		Update: resourceAliCloudCdnDomainUpdate,
		Delete: resourceAliCloudCdnDomainDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(15 * time.Minute),
			Update: schema.DefaultTimeout(15 * time.Minute),
			Delete: schema.DefaultTimeout(15 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"cdn_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"certificate_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"server_certificate": {
							Type:      schema.TypeString,
							Optional:  true,
							Computed:  true,
							Sensitive: true,
						},
						"private_key": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
						"cert_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"cert_region": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"cert_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"cert_name": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"server_certificate_status": {
							Type:         schema.TypeString,
							Optional:     true,
							Default:      "on",
							ValidateFunc: validators.StringInSlice([]string{"on", "off"}, false),
						},
					},
				},
			},
			"check_url": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"cname": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"domain_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"env": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field `env` has been deprecated from provider version 2.8.0. The `Env` parameter was removed from the CDN OpenAPI definition and is accepted without validation by the API; the attribute is retained for backward compatibility.",
			},
			"resource_group_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("rg-\\w+"), "The ID of the resource group."),
			},
			"scope": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"domestic", "overseas", "global"}, false),
			},
			"sources": {
				Type:     schema.TypeSet,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"domain", "ipaddr", "oss", "common"}, false),
						},
						"content": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"priority": {
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      20,
							ValidateFunc: validators.IntBetween(0, 100),
						},
						"port": {
							Type:     schema.TypeInt,
							Optional: true,
							Default:  80,
						},
						"weight": {
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      10,
							ValidateFunc: validators.IntBetween(0, 100),
						},
					},
				},
			},
			"status": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			// Both fields are create-only and intentionally carry no schema
			// Default: a Default would re-enter the plan after import (state
			// never reads them back) and make the post-import plan non-empty.
			// Unset means "no verification"; the dnsCheck fallback lives in
			// create().
			"verify_domain_owner": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"verify_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"dnsCheck", "fileCheck"}, false),
				// verify_type only takes effect together with
				// verify_domain_owner; reject the silent-ignore combination
				// at plan time instead of ignoring the argument.
				RequiredWith: []string{"verify_domain_owner"},
			},
		},
	}
}

func resourceAliCloudCdnDomainCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	if err := validateCdnDomainCasCertificatePrecheck(d, client); err != nil {
		return err
	}

	// Verify root-domain ownership before adding the domain: AddCdnDomain
	// rejects unverified domains (DomainNotRegistration / DomainOwnerVerifyFail).
	// The verification record must be in place before apply: a TXT record
	// (host=verifyKey, value=verifyCode) for dnsCheck, obtained from
	// DescribeDomainVerifyData, or a verification file for fileCheck,
	// obtained from DescribeVerifyContent; both are also shown on the
	// console. DomainOwnerVerifyFail is retried until the create timeout
	// (tunable via the timeouts block) so DNS propagation is waited out;
	// CDN product-level 400 busy codes (ServiceBusy, FlowControlError) are
	// retried too, matching the other write paths in this package.
	if d.Get("verify_domain_owner").(bool) {
		verifyAction := "VerifyDomainOwner"
		verifyType := d.Get("verify_type").(string)
		if verifyType == "" {
			// schema-level default is deliberately absent (import-clean state);
			// apply the documented dnsCheck default here instead.
			verifyType = "dnsCheck"
		}
		verifyRequest := map[string]interface{}{
			"DomainName": d.Get("domain_name"),
			"VerifyType": verifyType,
		}
		verifyResponse, err := helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.DefaultWritePolicy().WithExtraCodes("DomainOwnerVerifyFail", "ServiceBusy", "FlowControlError"), func() (map[string]interface{}, error) {
			return client.RpcPost("Cdn", "2018-05-10", verifyAction, nil, verifyRequest, false)
		})
		logs.AddDebug(verifyAction, verifyResponse, verifyRequest)
		if err != nil {
			// On timeout RetryWithPolicy returns the context error, which
			// hides the real cause — usually DomainOwnerVerifyFail, i.e. the
			// TXT record or verification file is missing or wrong. Surface an
			// actionable message naming the root domain instead.
			if errors.Is(err, context.DeadlineExceeded) {
				return errs.WrapErrorf(fmt.Errorf("%w: the ownership of root domain %q kept failing verification; check that the TXT record or verification file returned by DescribeDomainVerifyData/DescribeVerifyContent is in place for it", err, d.Get("domain_name")), errs.DefaultErrorMsg, "alicloud_cdn_domain_new", verifyAction, errs.AlibabaCloudSdkGoERROR)
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cdn_domain_new", verifyAction, errs.AlibabaCloudSdkGoERROR)
		}
	}

	action := "AddCdnDomain"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("domain_name"); ok {
		request["DomainName"] = v
	}

	request["CdnType"] = d.Get("cdn_type")
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("sources"); ok {
		sourcesMapsArray := make([]interface{}, 0)
		for _, dataLoop := range v.(*schema.Set).List() {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["Weight"] = dataLoopTmp["weight"]
			dataLoopMap["type"] = dataLoopTmp["type"]
			dataLoopMap["content"] = dataLoopTmp["content"]
			dataLoopMap["priority"] = dataLoopTmp["priority"]
			dataLoopMap["port"] = dataLoopTmp["port"]
			sourcesMapsArray = append(sourcesMapsArray, dataLoopMap)
		}
		sourcesMapsJson, err := json.Marshal(sourcesMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["Sources"] = string(sourcesMapsJson)
	}

	if v, ok := d.GetOk("scope"); ok {
		request["Scope"] = v
	}
	if v, ok := d.GetOk("check_url"); ok {
		request["CheckUrl"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Cdn", "2018-05-10", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cdn_domain_new", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(request["DomainName"]))

	cdnServiceV2 := CdnServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"online"}, d.Timeout(schema.TimeoutCreate), 50*time.Second, cdnServiceV2.CdnDomainStateRefreshFunc(d.Id(), "DomainStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudCdnDomainUpdate(d, meta)
}

func resourceAliCloudCdnDomainRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cdnServiceV2 := CdnServiceV2{client}

	objectRaw, err := cdnServiceV2.DescribeCdnDomain(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cdn_domain_new DescribeCdnDomain Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["CdnType"] != nil {
		d.Set("cdn_type", objectRaw["CdnType"])
	}
	if objectRaw["Cname"] != nil {
		d.Set("cname", objectRaw["Cname"])
	}
	if objectRaw["ResourceGroupId"] != nil {
		d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	}
	if objectRaw["Scope"] != nil {
		d.Set("scope", objectRaw["Scope"])
	}
	if objectRaw["DomainStatus"] != nil {
		d.Set("status", objectRaw["DomainStatus"])
	}
	if objectRaw["DomainName"] != nil {
		d.Set("domain_name", objectRaw["DomainName"])
	}

	sourceModel1Raw, _ := jsonpath.Get("$.SourceModels.SourceModel", objectRaw)
	sourcesMaps := make([]map[string]interface{}, 0)
	if sourceModel1Raw != nil {
		for _, sourceModelChild1Raw := range sourceModel1Raw.([]interface{}) {
			sourcesMap := make(map[string]interface{})
			sourceModelChild1Raw := sourceModelChild1Raw.(map[string]interface{})
			sourcesMap["content"] = sourceModelChild1Raw["Content"]
			sourcesMap["port"] = sourceModelChild1Raw["Port"]
			sourceModelChild1RawPriority, err := convert.FormatInt(sourceModelChild1Raw["Priority"])
			if err != nil {
				return err
			}
			sourcesMap["priority"] = sourceModelChild1RawPriority
			sourcesMap["type"] = sourceModelChild1Raw["Type"]
			sourceModelChild1RawWeight, err := convert.FormatInt(sourceModelChild1Raw["Weight"])
			if err != nil {
				return err
			}
			sourcesMap["weight"] = sourceModelChild1RawWeight

			sourcesMaps = append(sourcesMaps, sourcesMap)
		}
	}
	if sourceModel1Raw != nil {
		if err := d.Set("sources", sourcesMaps); err != nil {
			return err
		}
	}

	objectRaw, err = cdnServiceV2.DescribeDomainDescribeDomainCertificateInfo(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	if objectRaw["DomainName"] != nil {
		d.Set("domain_name", objectRaw["DomainName"])
	}

	certificateConfigMaps := make([]map[string]interface{}, 0)
	certificateConfigMap := make(map[string]interface{})

	certificateConfigMap["cert_id"] = objectRaw["CertId"]
	certificateConfigMap["cert_name"] = objectRaw["CertName"]
	certificateConfigMap["cert_region"] = objectRaw["CertRegion"]
	certificateConfigMap["cert_type"] = objectRaw["CertType"]
	certificateConfigMap["server_certificate"] = objectRaw["ServerCertificate"]
	certificateConfigMap["server_certificate_status"] = objectRaw["ServerCertificateStatus"]

	if v, ok := d.GetOk("certificate_config"); ok {
		oldConfig := v.([]interface{})
		if len(oldConfig) > 0 {
			val := oldConfig[0].(map[string]interface{})
			certificateConfigMap["private_key"] = val["private_key"]
		}
	}

	certificateConfigMaps = append(certificateConfigMaps, certificateConfigMap)
	if err := d.Set("certificate_config", certificateConfigMaps); err != nil {
		return err
	}

	objectRaw, err = cdnServiceV2.DescribeDomainListTagResources(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	tagsMaps, _ := jsonpath.Get("$.TagResources.TagResource", objectRaw)
	d.Set("tags", tags.TagsToMap(tagsMaps))

	d.Set("domain_name", d.Id())

	return nil
}

func resourceAliCloudCdnDomainUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	if !d.IsNewResource() {
		if err := validateCdnDomainCasCertificatePrecheck(d, client); err != nil {
			return err
		}
	}
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	if d.HasChange("status") {
		cdnServiceV2 := CdnServiceV2{client}
		object, err := cdnServiceV2.DescribeCdnDomain(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		target := d.Get("status").(string)
		if object["DomainStatus"].(string) != target {
			if target == "offline" {
				action := "StopCdnDomain"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["DomainName"] = d.Id()

				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Cdn", "2018-05-10", action, query, request, true)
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
				cdnServiceV2 := CdnServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"offline"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, cdnServiceV2.CdnDomainStateRefreshFunc(d.Id(), "DomainStatus", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == "online" {
				action := "StartCdnDomain"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["DomainName"] = d.Id()

				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Cdn", "2018-05-10", action, query, request, true)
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
				cdnServiceV2 := CdnServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"online"}, d.Timeout(schema.TimeoutUpdate), 2*time.Minute, cdnServiceV2.CdnDomainStateRefreshFunc(d.Id(), "DomainStatus", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	action := "ModifyCdnDomain"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DomainName"] = d.Id()

	if _, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
		request["ResourceGroupId"] = d.Get("resource_group_id")
	}

	if !d.IsNewResource() && d.HasChange("sources") {
		update = true
	}
	if v, ok := d.GetOk("sources"); ok || d.HasChange("sources") {
		sourcesMapsArray := make([]interface{}, 0)
		for _, dataLoop := range v.(*schema.Set).List() {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["Type"] = dataLoopTmp["type"]
			dataLoopMap["Content"] = dataLoopTmp["content"]
			dataLoopMap["Priority"] = dataLoopTmp["priority"]
			dataLoopMap["Port"] = dataLoopTmp["port"]
			dataLoopMap["Weight"] = dataLoopTmp["weight"]
			sourcesMapsArray = append(sourcesMapsArray, dataLoopMap)
		}
		sourcesMapsJson, err := json.Marshal(sourcesMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["Sources"] = string(sourcesMapsJson)
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Cdn", "2018-05-10", action, query, request, true)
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
		cdnServiceV2 := CdnServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"online"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, cdnServiceV2.CdnDomainStateRefreshFunc(d.Id(), "DomainStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "SetCdnDomainSSLCertificate"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DomainName"] = d.Id()

	if d.HasChange("certificate_config.0.server_certificate_status") {
		update = true
	}
	jsonPathResult, err := jsonpath.Get("$[0].server_certificate_status", d.Get("certificate_config"))
	if err == nil {
		request["SSLProtocol"] = jsonPathResult
	}

	if d.HasChange("certificate_config.0.cert_name") {
		update = true
	}
	jsonPathResult1, err := jsonpath.Get("$[0].cert_name", d.Get("certificate_config"))
	if err == nil && jsonPathResult1 != nil {
		request["CertName"] = jsonPathResult1
	}

	if d.HasChange("certificate_config.0.cert_id") {
		update = true
	}
	jsonPathResult2, err := jsonpath.Get("$[0].cert_id", d.Get("certificate_config"))
	if err == nil && jsonPathResult2 != nil {
		request["CertId"] = jsonPathResult2
	}

	if d.HasChange("certificate_config.0.cert_type") {
		update = true
	}
	jsonPathResult3, err := jsonpath.Get("$[0].cert_type", d.Get("certificate_config"))
	if err == nil && jsonPathResult3 != nil {
		request["CertType"] = jsonPathResult3
	}

	if d.HasChange("certificate_config.0.server_certificate") {
		update = true
	}
	jsonPathResult4, err := jsonpath.Get("$[0].server_certificate", d.Get("certificate_config"))
	if err == nil && jsonPathResult4 != nil {
		request["SSLPub"] = jsonPathResult4
	}

	if d.HasChange("certificate_config.0.private_key") {
		update = true
	}
	jsonPathResult5, err := jsonpath.Get("$[0].private_key", d.Get("certificate_config"))
	if err == nil && jsonPathResult5 != nil {
		request["SSLPri"] = jsonPathResult5
	}

	if d.HasChange("certificate_config.0.cert_region") {
		update = true
	}
	jsonPathResult6, err := jsonpath.Get("$[0].cert_region", d.Get("certificate_config"))
	if err == nil && jsonPathResult6 != nil {
		request["CertRegion"] = jsonPathResult6
	}

	if v, ok := d.GetOk("env"); ok {
		request["Env"] = v
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Cdn", "2018-05-10", action, query, request, true)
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
	action = "ModifyCdnDomainSchdmByProperty"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DomainName"] = d.Id()

	if !d.IsNewResource() && d.HasChange("scope") {
		update = true
	}
	request["Property"] = fmt.Sprintf(`{"coverage":"%s"}`, d.Get("scope"))
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Cdn", "2018-05-10", action, query, request, true)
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

	if !d.IsNewResource() && d.HasChange("tags") {
		cdnServiceV2 := CdnServiceV2{client}
		if err := cdnServiceV2.SetResourceTags(d, "DOMAIN"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return resourceAliCloudCdnDomainRead(d, meta)
}

// isCdnDomainCasCertificateNotFound reports whether a CAS lookup error is a
// definite not-found signal: either the provider's not-found wrapper built from
// ErrorCode NotFound or a typed tea SDK 404. The wrapper keeps the SDK error in
// ComplexError.Cause without Unwrap, so errors.As cannot reach it.
func isCdnDomainCasCertificateNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsProviderNotFound(err) {
		return true
	}
	for e := err; e != nil; {
		ce, ok := e.(*errs.ComplexError)
		if !ok {
			return errs.IsTypedNotFound(e) || errs.IsResponseCodeNotFound(e)
		}
		e = ce.Cause
	}
	return false
}

// validateCdnDomainCasCertificatePrecheck rejects a CAS certificate id that the
// CDN update could not resolve before any cloud write is issued. A CAS NotFound
// answer blocks the update; any other lookup error is only logged: an unknown
// lookup failure must not block the update and SetCdnDomainSSLCertificate
// stays the authoritative check.
func validateCdnDomainCasCertificatePrecheck(d *schema.ResourceData, client *client.AliyunClient) error {
	if !d.HasChange("certificate_config.0.server_certificate_status") &&
		!d.HasChange("certificate_config.0.cert_name") &&
		!d.HasChange("certificate_config.0.cert_id") &&
		!d.HasChange("certificate_config.0.cert_type") &&
		!d.HasChange("certificate_config.0.server_certificate") &&
		!d.HasChange("certificate_config.0.private_key") &&
		!d.HasChange("certificate_config.0.cert_region") {
		return nil
	}
	certIdRaw, err := jsonpath.Get("$[0].cert_id", d.Get("certificate_config"))
	if err != nil || certIdRaw == nil {
		return nil
	}
	certId := strings.TrimSpace(fmt.Sprint(certIdRaw))
	if certId == "" {
		return nil
	}
	certTypeRaw, _ := jsonpath.Get("$[0].cert_type", d.Get("certificate_config"))
	if fmt.Sprint(certTypeRaw) != "cas" {
		return nil
	}
	// Turning HTTPS off does not need the retained certificate to stay resolvable.
	sslProtocolRaw, _ := jsonpath.Get("$[0].server_certificate_status", d.Get("certificate_config"))
	if fmt.Sprint(sslProtocolRaw) != "on" {
		return nil
	}
	certificate, precheckErr := sslcertificateservice.NewSslCertificatesServiceServiceV2(client).DescribeSslCertificatesServiceCertificate(certId)
	if precheckErr != nil && !isCdnDomainCasCertificateNotFound(precheckErr) {
		log.Printf("[WARN] Unable to verify CAS certificate %s before updating CDN domain %s; continuing with SetCdnDomainSSLCertificate: %v", certId, d.Id(), precheckErr)
		return nil
	}
	if precheckErr == nil {
		if certificateId, ok := certificate["Id"]; ok && certificateId != nil && strings.TrimSpace(fmt.Sprint(certificateId)) != "" {
			return nil
		}
	}
	return fmt.Errorf("certificate_config.0.cert_id %q was not found in CAS for the current account and site; the certificate may never have existed, may have been deleted, or may belong to another account or site; confirm that the current account and site own the certificate, or use server_certificate and private_key with cert_type=upload instead", certId)
}

func resourceAliCloudCdnDomainDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteCdnDomain"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["DomainName"] = d.Id()

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Cdn", "2018-05-10", action, query, request, true)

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

	cdnServiceV2 := CdnServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 4*time.Minute, cdnServiceV2.CdnDomainStateRefreshFunc(d.Id(), "DomainStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
