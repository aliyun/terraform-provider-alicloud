// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package cloudfirewall

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	convert "github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	validators "github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	retry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceCloudFirewallTlsInspectRule() *schema.Resource {
	return &schema.Resource{
		Create: resourceTlsInspectRuleCreate,
		Read:   resourceTlsInspectRuleRead,
		Update: resourceTlsInspectRuleUpdate,
		Delete: resourceTlsInspectRuleDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"tls_inspect_rule_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"ca_cert_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"tls_inspect_rule_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"cert_verify_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"enable", "disable"}, false),
			},
			"sni_verify_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"disable", "enable", "strict"}, false),
			},
			"handshake_fail_policy": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"securityFirst", "businessFirst"}, false),
			},
			"handshake_fail_bypass_ttl": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"domain_match_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"exclusion", "inclusion"}, false),
			},
			"domains": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"exclude_built_in_domains": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"tls_inspect_rule_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"enabled", "disabled"}, false),
			},
			"tls_inspect_rule_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceTlsInspectRuleCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateTlsInspectRule"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["TlsInspectRuleName"] = d.Get("tls_inspect_rule_name")
	request["CaCertId"] = d.Get("ca_cert_id")
	if v, ok := d.GetOk("tls_inspect_rule_description"); ok {
		request["TlsInspectRuleDescription"] = v
	}
	if v, ok := d.GetOk("cert_verify_mode"); ok {
		request["CertVerifyMode"] = v
	}
	if v, ok := d.GetOk("sni_verify_mode"); ok {
		request["SniVerifyMode"] = v
	}
	if v, ok := d.GetOk("handshake_fail_policy"); ok {
		request["HandshakeFailPolicy"] = v
	}
	if v, ok := d.GetOkExists("handshake_fail_bypass_ttl"); ok {
		request["HandshakeFailBypassTtl"] = v
	}
	if v, ok := d.GetOk("domain_match_mode"); ok {
		request["DomainMatchMode"] = v
	}
	if v, ok := d.GetOk("domains"); ok {
		domainsMapsArray := convert.ConvertToInterfaceArray(v)
		request["Domains"] = domainsMapsArray
	}
	if v, ok := d.GetOkExists("exclude_built_in_domains"); ok {
		request["ExcludeBuiltInDomains"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Cloudfw", "2017-12-07", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cloud_firewall_tls_inspect_rule", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["TlsInspectRuleId"]))

	return resourceTlsInspectRuleUpdate(d, meta)
}

func resourceTlsInspectRuleRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudFirewallServiceV2 := NewService(client)

	objectRaw, err := cloudFirewallServiceV2.DescribeCloudFirewallTlsInspectRule(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cloud_firewall_tls_inspect_rule DescribeCloudFirewallTlsInspectRule Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("tls_inspect_rule_name", objectRaw["TlsInspectRuleName"])
	d.Set("ca_cert_id", objectRaw["CaCertId"])
	d.Set("tls_inspect_rule_description", objectRaw["TlsInspectRuleDescription"])
	d.Set("cert_verify_mode", objectRaw["CertVerifyMode"])
	d.Set("sni_verify_mode", objectRaw["SniVerifyMode"])
	d.Set("handshake_fail_policy", objectRaw["HandshakeFailPolicy"])
	d.Set("handshake_fail_bypass_ttl", objectRaw["HandshakeFailBypassTtl"])
	d.Set("domain_match_mode", objectRaw["DomainMatchMode"])
	d.Set("exclude_built_in_domains", objectRaw["ExcludeBuiltInDomains"])
	d.Set("tls_inspect_rule_status", objectRaw["TlsInspectRuleStatus"])
	d.Set("tls_inspect_rule_id", objectRaw["TlsInspectRuleId"])

	domainsRaw := make([]interface{}, 0)
	if objectRaw["Domains"] != nil {
		domainsRaw = convert.ConvertToInterfaceArray(objectRaw["Domains"])
	}

	d.Set("domains", domainsRaw)

	return nil
}

func resourceTlsInspectRuleUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	action := "UpdateTlsInspectRule"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["TlsInspectRuleId"] = d.Id()

	if !d.IsNewResource() && d.HasChange("tls_inspect_rule_name") {
		update = true
	}
	request["TlsInspectRuleName"] = d.Get("tls_inspect_rule_name")

	if !d.IsNewResource() && d.HasChange("ca_cert_id") {
		update = true
	}
	request["CaCertId"] = d.Get("ca_cert_id")

	if !d.IsNewResource() && d.HasChange("tls_inspect_rule_description") {
		update = true
	}
	if v, ok := d.GetOk("tls_inspect_rule_description"); ok {
		request["TlsInspectRuleDescription"] = v
	}

	if !d.IsNewResource() && d.HasChange("cert_verify_mode") {
		update = true
	}
	if v, ok := d.GetOk("cert_verify_mode"); ok {
		request["CertVerifyMode"] = v
	}

	if !d.IsNewResource() && d.HasChange("sni_verify_mode") {
		update = true
	}
	if v, ok := d.GetOk("sni_verify_mode"); ok {
		request["SniVerifyMode"] = v
	}

	if !d.IsNewResource() && d.HasChange("handshake_fail_policy") {
		update = true
	}
	if v, ok := d.GetOk("handshake_fail_policy"); ok {
		request["HandshakeFailPolicy"] = v
	}

	if !d.IsNewResource() && d.HasChange("handshake_fail_bypass_ttl") {
		update = true
	}
	if v, ok := d.GetOkExists("handshake_fail_bypass_ttl"); ok {
		request["HandshakeFailBypassTtl"] = v
	}

	if !d.IsNewResource() && d.HasChange("domain_match_mode") {
		update = true
	}
	if v, ok := d.GetOk("domain_match_mode"); ok {
		request["DomainMatchMode"] = v
	}

	if !d.IsNewResource() && d.HasChange("domains") {
		update = true
		domainsMapsArray := convert.ConvertToInterfaceArray(d.Get("domains"))
		if len(domainsMapsArray) > 0 {
			request["Domains"] = domainsMapsArray
		} else {
			request["ClearDomains"] = true
		}
	}

	if !d.IsNewResource() && d.HasChange("exclude_built_in_domains") {
		update = true
	}
	if v, ok := d.GetOkExists("exclude_built_in_domains"); ok {
		request["ExcludeBuiltInDomains"] = v
	}

	// TlsInspectRuleStatus can only be modified through UpdateTlsInspectRule, so it is
	// also applied on the create pass (no !d.IsNewResource() guard) to enable the rule.
	if d.HasChange("tls_inspect_rule_status") {
		update = true
	}
	if v, ok := d.GetOk("tls_inspect_rule_status"); ok {
		request["TlsInspectRuleStatus"] = v
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Cloudfw", "2017-12-07", action, query, request, true)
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

	return resourceTlsInspectRuleRead(d, meta)
}

func resourceTlsInspectRuleDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "DeleteTlsInspectRule"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["TlsInspectRuleId"] = d.Id()

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Cloudfw", "2017-12-07", action, query, request, true)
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
