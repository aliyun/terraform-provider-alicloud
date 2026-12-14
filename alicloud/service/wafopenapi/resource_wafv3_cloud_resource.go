package wafopenapi

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceWafv3CloudResource() *schema.Resource {
	return &schema.Resource{
		Create: resourceWafv3CloudResourceCreate,
		Read:   resourceWafv3CloudResourceRead,
		Update: resourceWafv3CloudResourceUpdate,
		Delete: resourceWafv3CloudResourceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"cloud_resource_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"resource_manager_resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"owner_user_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"listen": {
				Type:     schema.TypeList,
				Required: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"resource_product": {
							Type:         schema.TypeString,
							Required:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"ecs", "clb4", "clb7", "nlb", "ddos"}, false),
						},
						"domain": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"resource_instance_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"port": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validators.IntBetween(1, 65535),
						},
						"protocol": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"http", "https"}, false),
						},
						"resource_region_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"tls_version": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"tlsv1", "tlsv1.1", "tlsv1.2", "tlsv1.3"}, false),
						},
						"enable_tlsv3": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"cipher_suite": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntInSlice([]int{1, 2, 99}),
						},
						"custom_ciphers": {
							Type:     schema.TypeSet,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"http2_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"certificates": {
							Type:     schema.TypeSet,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"certificate_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"applied_type": {
										Type:         schema.TypeString,
										Optional:     true,
										ValidateFunc: validators.StringInSlice([]string{"default", "extension"}, false),
									},
								},
							},
						},
					},
				},
			},
			"redirect": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"request_headers": {
							Type:     schema.TypeSet,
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
						"xff_header_mode": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntInSlice([]int{0, 1, 2, 3}),
						},
						"xff_headers": {
							Type:     schema.TypeSet,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"read_timeout": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntBetween(1, 3600),
						},
						"write_timeout": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntBetween(1, 3600),
						},
						"keepalive": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"keepalive_requests": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntBetween(60, 1000),
						},
						"keepalive_timeout": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntBetween(10, 3600),
						},
						"xff_proto": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"max_body_size": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validators.IntBetween(2, 10),
						},
					},
				},
			},
			"tags": tags.TagsSchema(),
		},
	}
}

func resourceWafv3CloudResourceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	if err := validateWafv3CloudResourceListen(blockValues(d.Get("listen"))); err != nil {
		return errs.WrapError(err)
	}

	listen, err := expandWafv3CloudResourceListen(blockValues(d.Get("listen")), configuredCloudResourceAttrs(d, "listen"), true)
	if err != nil {
		return errs.WrapError(err)
	}
	listenJSON, err := json.Marshal(listen)
	if err != nil {
		return errs.WrapError(err)
	}

	action := "CreateCloudResource"
	request := map[string]interface{}{
		"InstanceId": d.Get("instance_id"),
		"RegionId":   client.RegionId,
		"Listen":     string(listenJSON),
	}
	if v, ok := d.GetOk("resource_manager_resource_group_id"); ok {
		request["ResourceManagerResourceGroupId"] = v
	}
	if v, ok := d.GetOk("owner_user_id"); ok {
		request["OwnerUserId"] = v
	}
	if redirect, ok := expandWafv3CloudResourceRedirect(blockValues(d.Get("redirect")), configuredCloudResourceAttrs(d, "redirect")); ok {
		redirectJSON, err := json.Marshal(redirect)
		if err != nil {
			return errs.WrapError(err)
		}
		request["Redirect"] = string(redirectJSON)
	}
	if v, ok := d.GetOk("tags"); ok {
		request = tags.ExpandTagsToMap(request, tags.ConvertTags(v.(map[string]interface{})))
	}

	response, err := retryWafv3CloudResource(d.Timeout(schema.TimeoutCreate), func() (map[string]interface{}, error) {
		return client.RpcPost("waf-openapi", "2021-10-01", action, map[string]interface{}{}, request, true)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_wafv3_cloud_resource", action, errs.AlibabaCloudSdkGoERROR)
	}

	cloudResourceId := wafv3CloudResourceString(response["CloudResourceId"])
	if cloudResourceId == "" {
		return errs.WrapError(fmt.Errorf("CreateCloudResource returned an empty CloudResourceId"))
	}
	d.SetId(fmt.Sprintf("%s:%s", d.Get("instance_id"), cloudResourceId))

	service := Wafv3ServiceV2{client}
	stateConf := helper.BuildStateConf([]string{""}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, service.Wafv3CloudResourceStateRefreshFunc(d.Id()))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return resourceWafv3CloudResourceRead(d, meta)
}

func resourceWafv3CloudResourceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	service := Wafv3ServiceV2{client}

	object, err := service.DescribeWafv3CloudResource(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			logs.AddDebug("DescribeCloudResourceList", object, map[string]interface{}{"id": d.Id()})
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	parts, err := helper.ParseResourceIdN(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("instance_id", parts[0])
	d.Set("cloud_resource_id", wafv3CloudResourceString(object["CloudResourceId"]))
	if groupID := wafv3CloudResourceString(object["ResourceManagerResourceGroupId"]); groupID != "" {
		d.Set("resource_manager_resource_group_id", groupID)
	}

	listen := wafv3CloudResourceStateBlock(d, "listen")
	setString(listen, "resource_product", object["ResourceProduct"])
	setString(listen, "domain", object["ResourceDomain"])
	setString(listen, "resource_instance_id", object["ResourceInstanceId"])
	setString(listen, "protocol", object["Protocol"])
	setString(listen, "resource_region_id", object["ResourceRegionId"])
	if port, ok := wafv3CloudResourceInt(object["Port"]); ok && port > 0 {
		listen["port"] = port
	}

	if instanceID := wafv3CloudResourceString(listen["resource_instance_id"]); instanceID != "" {
		detail, detailErr := describeWafv3CloudResourceDetail(client, parts[0], object)
		if detailErr != nil && !errs.NotFoundError(detailErr) {
			return errs.WrapError(detailErr)
		}
		if detail != nil {
			applyWafv3CloudResourceDetail(listen, detail)
			redirect := wafv3CloudResourceStateBlock(d, "redirect")
			if applyWafv3CloudResourceRedirectDetail(redirect, detail) {
				if err := d.Set("redirect", []interface{}{redirect}); err != nil {
					return errs.WrapError(err)
				}
			}
		}
	}
	if err := d.Set("listen", []interface{}{listen}); err != nil {
		return errs.WrapError(err)
	}

	tagRaw, tagErr := service.DescribeDomainListTagResources(d.Id())
	if tagErr != nil && !errs.NotFoundError(tagErr) {
		logs.AddDebug("ListTagResources", tagRaw, map[string]interface{}{"id": d.Id(), "error": tagErr.Error()})
	} else if tagErr == nil {
		tagMap := tags.TagsToMap(tagRaw["TagResources"])
		if len(tagMap) > 0 {
			d.Set("tags", tagMap)
		}
	}
	return nil
}

func resourceWafv3CloudResourceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	parts, err := helper.ParseResourceIdN(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	listenChanged := false
	for _, key := range []string{"protocol", "tls_version", "enable_tlsv3", "cipher_suite", "custom_ciphers", "http2_enabled", "certificates"} {
		if d.HasChange("listen.0." + key) {
			listenChanged = true
			break
		}
	}
	if listenChanged || d.HasChange("redirect") {
		if err := validateWafv3CloudResourceListen(blockValues(d.Get("listen"))); err != nil {
			return errs.WrapError(err)
		}
		listenValues := blockValues(d.Get("listen"))
		protocol, _ := listenValues["protocol"].(string)
		if protocol == "" {
			return errs.WrapError(fmt.Errorf("listen.0.protocol is required when updating listen or redirect"))
		}
		listen, err := expandWafv3CloudResourceListen(listenValues, configuredCloudResourceAttrs(d, "listen"), false)
		if err != nil {
			return errs.WrapError(err)
		}
		listenJSON, err := json.Marshal(listen)
		if err != nil {
			return errs.WrapError(err)
		}
		action := "ModifyCloudResource"
		request := map[string]interface{}{
			"InstanceId":      parts[0],
			"RegionId":        client.RegionId,
			"CloudResourceId": parts[1],
			"Listen":          string(listenJSON),
		}
		if v, ok := d.GetOk("resource_manager_resource_group_id"); ok {
			request["ResourceManagerResourceGroupId"] = v
		}
		if redirect, ok := expandWafv3CloudResourceRedirect(blockValues(d.Get("redirect")), configuredCloudResourceAttrs(d, "redirect")); ok {
			redirectJSON, err := json.Marshal(redirect)
			if err != nil {
				return errs.WrapError(err)
			}
			request["Redirect"] = string(redirectJSON)
		}
		response, err := retryWafv3CloudResource(d.Timeout(schema.TimeoutUpdate), func() (map[string]interface{}, error) {
			return client.RpcPost("waf-openapi", "2021-10-01", action, map[string]interface{}{}, request, true)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	if d.HasChange("tags") {
		service := Wafv3ServiceV2{client}
		if err := service.SetResourceTags(d, "ALIYUN::WAF::DEFENSERESOURCE"); err != nil {
			return errs.WrapError(err)
		}
	}
	return resourceWafv3CloudResourceRead(d, meta)
}

func resourceWafv3CloudResourceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	parts, err := helper.ParseResourceIdN(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	action := "DeleteCloudResource"
	request := map[string]interface{}{
		"InstanceId":      parts[0],
		"RegionId":        client.RegionId,
		"CloudResourceId": parts[1],
	}
	if v, ok := d.GetOk("resource_manager_resource_group_id"); ok {
		request["ResourceManagerResourceGroupId"] = v
	}
	response, err := retryWafv3CloudResource(d.Timeout(schema.TimeoutDelete), func() (map[string]interface{}, error) {
		return client.RpcPost("waf-openapi", "2021-10-01", action, map[string]interface{}{}, request, true)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	service := Wafv3ServiceV2{client}
	stateConf := helper.BuildStateConf([]string{"Available"}, []string{""}, d.Timeout(schema.TimeoutDelete), 5*time.Second, service.Wafv3CloudResourceStateRefreshFunc(d.Id()))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func validateWafv3CloudResourceListen(listen map[string]interface{}) error {
	product, _ := listen["resource_product"].(string)
	switch product {
	case "ddos":
		domain, _ := listen["domain"].(string)
		if domain == "" {
			return fmt.Errorf("listen.0.domain is required when listen.0.resource_product is \"ddos\"")
		}
	case "ecs", "clb4", "clb7", "nlb":
		instanceID, _ := listen["resource_instance_id"].(string)
		if instanceID == "" {
			return fmt.Errorf("listen.0.resource_instance_id is required when listen.0.resource_product is %q", product)
		}
	default:
		return fmt.Errorf("listen.0.resource_product must be one of ecs, clb4, clb7, nlb and ddos")
	}
	return nil
}

func expandWafv3CloudResourceListen(values map[string]interface{}, configured map[string]bool, includeIdentity bool) (map[string]interface{}, error) {
	listen := make(map[string]interface{})
	if includeIdentity {
		putString(listen, "ResourceProduct", values["resource_product"])
		putString(listen, "Domain", values["domain"])
		putString(listen, "ResourceInstanceId", values["resource_instance_id"])
		putString(listen, "ResourceRegionId", values["resource_region_id"])
		if port, ok := wafv3CloudResourceInt(values["port"]); ok && port > 0 {
			listen["Port"] = port
		}
	}
	putString(listen, "Protocol", values["protocol"])
	if configured["tls_version"] {
		putString(listen, "TLSVersion", values["tls_version"])
	}
	if configured["enable_tlsv3"] {
		if value, ok := values["enable_tlsv3"].(bool); ok {
			listen["EnableTLSv3"] = value
		}
	}
	if configured["cipher_suite"] {
		if cipherSuite, ok := wafv3CloudResourceInt(values["cipher_suite"]); ok && cipherSuite > 0 {
			listen["CipherSuite"] = cipherSuite
		}
	}
	if configured["custom_ciphers"] {
		if ciphers := interfaceList(values["custom_ciphers"]); len(ciphers) > 0 {
			listen["CustomCiphers"] = ciphers
		}
	}
	if configured["http2_enabled"] {
		if value, ok := values["http2_enabled"].(bool); ok {
			listen["Http2Enabled"] = value
		}
	}
	if configured["certificates"] {
		certificates := make([]interface{}, 0)
		for _, raw := range interfaceList(values["certificates"]) {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			certificate := make(map[string]interface{})
			putString(certificate, "CertificateId", item["certificate_id"])
			putString(certificate, "AppliedType", item["applied_type"])
			if len(certificate) > 0 {
				certificates = append(certificates, certificate)
			}
		}
		if len(certificates) > 0 {
			listen["Certificates"] = certificates
		}
	}
	if len(listen) == 0 {
		return nil, fmt.Errorf("listen must contain at least one WAF cloud resource attribute")
	}
	return listen, nil
}

func expandWafv3CloudResourceRedirect(values map[string]interface{}, configured map[string]bool) (map[string]interface{}, bool) {
	redirect := make(map[string]interface{})
	if configured["request_headers"] {
		headers := make([]interface{}, 0)
		for _, raw := range interfaceList(values["request_headers"]) {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			header := make(map[string]interface{})
			putString(header, "Key", item["key"])
			putString(header, "Value", item["value"])
			if len(header) > 0 {
				headers = append(headers, header)
			}
		}
		if len(headers) > 0 {
			redirect["RequestHeaders"] = headers
		}
	}
	if configured["xff_header_mode"] {
		if mode, ok := wafv3CloudResourceInt(values["xff_header_mode"]); ok {
			redirect["XffHeaderMode"] = mode
		}
	}
	if configured["xff_headers"] {
		if headers := interfaceList(values["xff_headers"]); len(headers) > 0 {
			redirect["XffHeaders"] = headers
		}
	}
	if configured["read_timeout"] {
		putPositiveInt(redirect, "ReadTimeout", values["read_timeout"])
	}
	if configured["write_timeout"] {
		putPositiveInt(redirect, "WriteTimeout", values["write_timeout"])
	}
	if configured["keepalive"] {
		if value, ok := values["keepalive"].(bool); ok {
			redirect["Keepalive"] = value
		}
	}
	if configured["keepalive_requests"] {
		putPositiveInt(redirect, "KeepaliveRequests", values["keepalive_requests"])
	}
	if configured["keepalive_timeout"] {
		putPositiveInt(redirect, "KeepaliveTimeout", values["keepalive_timeout"])
	}
	if configured["xff_proto"] {
		if value, ok := values["xff_proto"].(bool); ok {
			redirect["XffProto"] = value
		}
	}
	if configured["max_body_size"] {
		putPositiveInt(redirect, "MaxBodySize", values["max_body_size"])
	}
	return redirect, len(redirect) > 0
}

func describeWafv3CloudResourceDetail(client *connectivity.AliyunClient, instanceID string, object map[string]interface{}) (map[string]interface{}, error) {
	resourceInstanceID := wafv3CloudResourceString(object["ResourceInstanceId"])
	if resourceInstanceID == "" {
		return nil, nil
	}
	action := "DescribeCloudResourceAccessPortDetails"
	request := map[string]interface{}{
		"InstanceId":         instanceID,
		"ResourceInstanceId": resourceInstanceID,
		"RegionId":           client.RegionId,
		"PageNumber":         1,
		"PageSize":           50,
	}
	if product := wafv3CloudResourceString(object["ResourceProduct"]); product != "" && product != "ddos" {
		request["ResourceProduct"] = product
	}
	if protocol := wafv3CloudResourceString(object["Protocol"]); protocol != "" {
		request["Protocol"] = protocol
	}
	if port, ok := wafv3CloudResourceInt(object["Port"]); ok && port > 0 {
		request["Port"] = strconv.Itoa(port)
	}

	response, err := retryWafv3CloudResource(1*time.Minute, func() (map[string]interface{}, error) {
		return client.RpcPost("waf-openapi", "2021-10-01", action, map[string]interface{}{}, request, true)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"Waf.Pullin.CloudProductParamEmpty", "Waf.Pullin.CloudResourceInvalid"}) {
			return nil, nil
		}
		return nil, err
	}
	rawDetails, _ := response["AccessPortDetails"].([]interface{})
	cloudResourceID := wafv3CloudResourceString(object["CloudResourceId"])
	for _, raw := range rawDetails {
		detail, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if cloudResourceID == "" || wafv3CloudResourceString(detail["CloudResourceId"]) == cloudResourceID {
			return detail, nil
		}
	}
	return nil, nil
}

func applyWafv3CloudResourceDetail(listen map[string]interface{}, detail map[string]interface{}) {
	setString(listen, "protocol", detail["Protocol"])
	setString(listen, "tls_version", detail["TLSVersion"])
	if port, ok := wafv3CloudResourceInt(detail["Port"]); ok && port > 0 {
		listen["port"] = port
	}
	if value, ok := wafv3CloudResourceBool(detail["EnableTLSv3"]); ok {
		listen["enable_tlsv3"] = value
	}
	if cipherSuite, ok := wafv3CloudResourceInt(detail["CipherSuite"]); ok && cipherSuite > 0 {
		listen["cipher_suite"] = cipherSuite
	}
	if ciphers := interfaceList(detail["CustomCiphers"]); len(ciphers) > 0 {
		listen["custom_ciphers"] = ciphers
	}
	if value, ok := wafv3CloudResourceBool(detail["Http2Enabled"]); ok {
		listen["http2_enabled"] = value
	}
	if certificates := flattenWafv3CloudResourceCertificates(detail["Certificates"]); len(certificates) > 0 {
		listen["certificates"] = certificates
	}
}

func applyWafv3CloudResourceRedirectDetail(redirect map[string]interface{}, detail map[string]interface{}) bool {
	changed := false
	if mode, ok := wafv3CloudResourceInt(detail["XffHeaderMode"]); ok {
		redirect["xff_header_mode"] = mode
		changed = true
	}
	if headers := interfaceList(detail["XffHeaders"]); len(headers) > 0 {
		redirect["xff_headers"] = headers
		changed = true
	}
	if headers := flattenWafv3CloudResourceHeaders(detail["LogHeaders"]); len(headers) > 0 {
		redirect["request_headers"] = headers
		changed = true
	}
	for _, pair := range []struct {
		schemaKey string
		apiKey    string
	}{
		{"read_timeout", "ReadTimeout"},
		{"write_timeout", "WriteTimeout"},
		{"keepalive_requests", "KeepaliveRequests"},
		{"keepalive_timeout", "KeepaliveTimeout"},
		{"max_body_size", "MaxBodySize"},
	} {
		if value, ok := wafv3CloudResourceInt(detail[pair.apiKey]); ok && value > 0 {
			redirect[pair.schemaKey] = value
			changed = true
		}
	}
	if value, ok := wafv3CloudResourceBool(detail["Keepalive"]); ok {
		redirect["keepalive"] = value
		changed = true
	}
	if value, ok := wafv3CloudResourceBool(detail["XffProto"]); ok {
		redirect["xff_proto"] = value
		changed = true
	}
	return changed
}

func flattenWafv3CloudResourceCertificates(raw interface{}) []interface{} {
	certificates := make([]interface{}, 0)
	for _, item := range interfaceList(raw) {
		cert, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		certificates = append(certificates, map[string]interface{}{
			"certificate_id": wafv3CloudResourceString(cert["CertificateId"]),
			"applied_type":   wafv3CloudResourceString(cert["AppliedType"]),
		})
	}
	return certificates
}

func flattenWafv3CloudResourceHeaders(raw interface{}) []interface{} {
	headers := make([]interface{}, 0)
	for _, item := range interfaceList(raw) {
		header, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		headers = append(headers, map[string]interface{}{
			"key":   wafv3CloudResourceString(header["Key"]),
			"value": wafv3CloudResourceString(header["Value"]),
		})
	}
	return headers
}

func configuredCloudResourceAttrs(d *schema.ResourceData, block string) map[string]bool {
	names := []string{}
	switch block {
	case "listen":
		names = []string{"tls_version", "enable_tlsv3", "cipher_suite", "custom_ciphers", "http2_enabled", "certificates"}
	case "redirect":
		names = []string{"request_headers", "xff_header_mode", "xff_headers", "read_timeout", "write_timeout", "keepalive", "keepalive_requests", "keepalive_timeout", "xff_proto", "max_body_size"}
	}
	configured := make(map[string]bool, len(names))
	for _, name := range names {
		raw, diags := d.GetRawConfigAt(cty.Path{
			cty.GetAttrStep{Name: block},
			cty.IndexStep{Key: cty.NumberIntVal(0)},
			cty.GetAttrStep{Name: name},
		})
		configured[name] = !diags.HasError() && raw.IsKnown() && !raw.IsNull()
	}
	return configured
}

func blockValues(raw interface{}) map[string]interface{} {
	blocks, ok := raw.([]interface{})
	if !ok || len(blocks) == 0 || blocks[0] == nil {
		return map[string]interface{}{}
	}
	values, ok := blocks[0].(map[string]interface{})
	if !ok {
		return map[string]interface{}{}
	}
	return values
}

func wafv3CloudResourceStateBlock(d *schema.ResourceData, name string) map[string]interface{} {
	raw, ok := d.GetOk(name)
	if !ok {
		return map[string]interface{}{}
	}
	values := blockValues(raw)
	configured := configuredCloudResourceAttrs(d, name)
	state := make(map[string]interface{}, len(values))
	for key, value := range values {
		if set, ok := value.(*schema.Set); ok {
			if set.Len() == 0 && !configured[key] {
				continue
			}
			if set.Len() == 0 {
				continue
			}
			state[key] = set.List()
			continue
		}
		if !keepCloudResourceStateValue(value) && !configured[key] {
			continue
		}
		if !keepCloudResourceStateValue(value) && !configuredBoolOrZero(value) {
			continue
		}
		state[key] = value
	}
	return state
}

func keepCloudResourceStateValue(value interface{}) bool {
	switch typed := value.(type) {
	case string:
		return typed != ""
	case bool:
		return typed
	case int:
		return typed != 0
	default:
		return value != nil
	}
}

func configuredBoolOrZero(value interface{}) bool {
	switch typed := value.(type) {
	case bool:
		return !typed
	case int:
		return typed == 0
	default:
		return false
	}
}

func retryWafv3CloudResource(timeout time.Duration, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(timeout, func() *retry.RetryError {
		response, err = call()
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Waf.Pullin.ResourceProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	return response, err
}

func interfaceList(raw interface{}) []interface{} {
	switch values := raw.(type) {
	case nil:
		return nil
	case []interface{}:
		return values
	case *schema.Set:
		return values.List()
	case []string:
		result := make([]interface{}, 0, len(values))
		for _, value := range values {
			result = append(result, value)
		}
		return result
	default:
		return nil
	}
}

func putString(dst map[string]interface{}, key string, value interface{}) {
	if text := wafv3CloudResourceString(value); text != "" {
		dst[key] = text
	}
}

func putPositiveInt(dst map[string]interface{}, key string, value interface{}) {
	if number, ok := wafv3CloudResourceInt(value); ok && number > 0 {
		dst[key] = number
	}
}

func setString(dst map[string]interface{}, key string, value interface{}) {
	if text := wafv3CloudResourceString(value); text != "" {
		dst[key] = text
	}
}

func wafv3CloudResourceString(value interface{}) string {
	if value == nil {
		return ""
	}
	text := fmt.Sprint(value)
	if text == "<nil>" {
		return ""
	}
	return text
}

func wafv3CloudResourceInt(value interface{}) (int, bool) {
	switch number := value.(type) {
	case int:
		return number, true
	case int32:
		return int(number), true
	case int64:
		return int(number), true
	case float64:
		return int(number), true
	case json.Number:
		parsed, err := number.Int64()
		if err != nil {
			return 0, false
		}
		return int(parsed), true
	case string:
		parsed, err := strconv.Atoi(number)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func wafv3CloudResourceBool(value interface{}) (bool, bool) {
	switch typed := value.(type) {
	case bool:
		return typed, true
	case string:
		parsed, err := strconv.ParseBool(typed)
		if err != nil {
			return false, false
		}
		return parsed, true
	default:
		return false, false
	}
}
