package fc

import (
	"encoding/json"
	"log"
	"time"

	"github.com/aliyun/fc-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAlicloudFCCustomDomain() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudFCCustomDomainCreate,
		Read:   resourceAlicloudFCCustomDomainRead,
		Update: resourceAlicloudFCCustomDomainUpdate,
		Delete: resourceAlicloudFCCustomDomainDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		DeprecationMessage: "This resource has been deprecated since v1.272.0 and will be removed in the future. Please use 'alicloud_fcv3_custom_domain' instead.",
		Schema: map[string]*schema.Schema{
			"domain_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"protocol": {
				Type:     schema.TypeString,
				Required: true,
			},
			"route_config": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"path": {
							Type:     schema.TypeString,
							Required: true,
						},
						"service_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"function_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"qualifier": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"methods": {
							Type:     schema.TypeList,
							Optional: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"cert_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"cert_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"private_key": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
						},
						"certificate": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"account_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"api_version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"created_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"last_modified_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAlicloudFCCustomDomainCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	name := d.Get("domain_name").(string)

	request := &fc.CreateCustomDomainInput{
		DomainName: helper.StringPointer(name),
		Protocol:   helper.StringPointer(d.Get("protocol").(string)),
	}

	request.WithRouteConfig(parseRouteConfig(d))

	request.WithCertConfig(parseCertConfig(d))

	var response *fc.CreateCustomDomainOutput
	var requestInfo *fc.Client
	if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
		raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
			requestInfo = fcClient
			return fcClient.CreateCustomDomain(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"AccessDenied"}) {
				return retry.RetryableError(errs.WrapError(err))
			}
			return retry.NonRetryableError(errs.WrapError(err))
		}
		logs.AddDebug("CreateCusomDomain", raw, requestInfo, request)
		response, _ = raw.(*fc.CreateCustomDomainOutput)
		return nil

	}); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_fc_custom_domain", "CreateCustomDomain", errs.FcGoSdk)
	}

	if response == nil {
		return errs.WrapError(errs.Error("Creating function compute custom domain got a empty response"))
	}

	d.SetId(*response.DomainName)

	return resourceAlicloudFCCustomDomainRead(d, meta)
}

func resourceAlicloudFCCustomDomainRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	fcService := Service{client}

	object, err := fcService.DescribeFcCustomDomain(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_fc_custom_domain fcService.DescribeFcCustomDomain Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("domain_name", object.DomainName)
	d.Set("account_id", object.AccountID)
	d.Set("protocol", object.Protocol)
	d.Set("api_version", object.APIVersion)
	d.Set("created_time", object.CreatedTime)
	d.Set("last_modified_time", object.LastModifiedTime)

	var routeConfig []map[string]interface{}
	if object.RouteConfig != nil {
		for _, v := range object.RouteConfig.Routes {
			// path/service_name/function_name are Required sub-attributes of
			// route_config; a route returned without them cannot be faithfully
			// restored into state. Writing "" would violate the Required
			// constraint and leave a persistent plan diff that keeps calling
			// UpdateCustomDomain (formal review F-11). Surface the malformed
			// route instead of writing empty strings. qualifier is Optional and
			// stays nil-safe.
			if v.Path == nil || v.ServiceName == nil || v.FunctionName == nil {
				b, _ := json.Marshal(object)
				return errs.WrapError(errs.Error("Illegal route config: required route field missing in the API response: %s", string(b)))
			}
			routeConfig = append(routeConfig, map[string]interface{}{
				"path":          derefString(v.Path),
				"service_name":  derefString(v.ServiceName),
				"function_name": derefString(v.FunctionName),
				"qualifier":     derefString(v.Qualifier),
				"methods":       v.Methods,
			})
		}
	}
	if err := d.Set("route_config", routeConfig); err != nil {
		return errs.WrapError(err)
	}

	var certConfig []map[string]interface{}
	if object.CertConfig != nil {
		if object.CertConfig.CertName != nil && object.CertConfig.Certificate != nil {
			oldConfig := d.Get("cert_config").([]interface{})
			var privateKey string
			if len(oldConfig) > 0 {
				privateKey = oldConfig[0].(map[string]interface{})["private_key"].(string)
			}
			certConfig = append(certConfig, map[string]interface{}{
				"cert_name":   *object.CertConfig.CertName,
				"certificate": *object.CertConfig.Certificate,
				// The FC service will not return private key crendential for security reason.
				// Read it from the terraform file.
				"private_key": privateKey,
			})
		} else if object.CertConfig.CertName == nil && object.CertConfig.Certificate == nil {
			// Skip the null cert config.
		} else {
			b, _ := json.Marshal(object)
			return errs.WrapError(errs.Error("Illegal cert config: %s", string(b)))
		}
	}
	if err := d.Set("cert_config", certConfig); err != nil {
		return errs.WrapError(err)
	}

	return nil
}

func resourceAlicloudFCCustomDomainUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	domainName := d.Id()
	request := fc.NewUpdateCustomDomainInput(domainName)

	update := false
	if d.HasChange("protocol") {
		update = true
		request.Protocol = helper.StringPointer(d.Get("protocol").(string))
	}

	if d.HasChange("route_config") {
		update = true
		request.WithRouteConfig(parseRouteConfig(d))
	}

	if d.HasChange("cert_config") {
		update = true
		request.WithCertConfig(parseCertConfig(d))
	}

	if update {
		var requestInfo *fc.Client
		raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
			requestInfo = fcClient
			return fcClient.UpdateCustomDomain(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "UpdateCustomDomain", errs.FcGoSdk)
		}
		logs.AddDebug("UpdateCustomDomain", raw, requestInfo, request)
	}

	return resourceAlicloudFCCustomDomainRead(d, meta)
}

func resourceAlicloudFCCustomDomainDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	fcService := Service{client}
	domainName := d.Id()
	request := fc.NewDeleteCustomDomainInput(domainName)
	var requestInfo *fc.Client
	raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
		requestInfo = fcClient
		return fcClient.DeleteCustomDomain(request)
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"DomainNameNotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, domainName, "DeleteCustomDomain", errs.FcGoSdk)
	}
	logs.AddDebug("DeleteCustomDomain", raw, requestInfo, request)
	return errs.WrapError(fcService.WaitForFcCustomDomain(domainName, Deleted, DefaultTimeout))
}

func parseRouteConfig(d *schema.ResourceData) (config *fc.RouteConfig) {
	if v, ok := d.GetOk("route_config"); ok {
		routeList := v.([]interface{})
		var pathConfigList []fc.PathConfig
		for _, route := range routeList {
			m := route.(map[string]interface{})
			pathConfig := fc.NewPathConfig().
				WithPath(m["path"].(string)).
				WithServiceName(m["service_name"].(string)).
				WithFunctionName(m["function_name"].(string)).
				WithQualifier(m["qualifier"].(string)).
				WithMethods(convert.ExpandStringList(m["methods"].([]interface{})))
			pathConfigList = append(pathConfigList, *pathConfig)
		}
		config = fc.NewRouteConfig().WithRoutes(pathConfigList)
	}
	return config
}

func parseCertConfig(d *schema.ResourceData) (config *fc.CertConfig) {
	if v, ok := d.GetOk("cert_config"); ok {
		m := v.([]interface{})[0].(map[string]interface{})
		config = &fc.CertConfig{
			CertName:    helper.StringPointer(m["cert_name"].(string)),
			PrivateKey:  helper.StringPointer(m["private_key"].(string)),
			Certificate: helper.StringPointer(m["certificate"].(string)),
		}
	}
	return config
}
