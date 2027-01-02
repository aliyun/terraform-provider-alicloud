package ddoscoo

import (
	"bytes"
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceDdoscooDomainResource() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudDdosCooDomainResourceCreate,
		Read:   resourceAliCloudDdosCooDomainResourceRead,
		Update: resourceAliCloudDdosCooDomainResourceUpdate,
		Delete: resourceAliCloudDdosCooDomainResourceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"ai_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"watch", "defense"}, false),
			},
			"ai_template": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"level30", "level60", "level90"}, false),
			},
			"black_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"bw_list_enable": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"cc_global_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"close", "open"}, false),
			},
			"cert": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"cert_identifier": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"cert_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"cert_region": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"cname": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"custom_ciphers": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"custom_headers": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"access_mode": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1, 2}),
			},
			"ai_rule_enable": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"area_block": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"area_block_enable": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"cc_enable": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"cname_reuse": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enable": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntInSlice([]int{0, 1}),
						},
						"cname": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"downstream_keepalive": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"http2_enable": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"l7_rs_policy": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"proxy_mode": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validators.StringInSlice([]string{"ip_hash", "rr", "least_time"}, false),
						},
						"attributes": {
							Type:     schema.TypeSet,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"real_server": {
										Type:     schema.TypeString,
										Required: true,
									},
									"weight": {
										Type:         schema.TypeInt,
										Optional:     true,
										Default:      100,
										ValidateFunc: validation.IntBetween(1, 100),
									},
									"connect_timeout": {
										Type:         schema.TypeInt,
										Optional:     true,
										Default:      5,
										ValidateFunc: validation.IntBetween(1, 10),
									},
									"fail_timeout": {
										Type:         schema.TypeInt,
										Optional:     true,
										Default:      10,
										ValidateFunc: validation.IntBetween(1, 3600),
									},
									"max_fails": {
										Type:         schema.TypeInt,
										Optional:     true,
										Default:      3,
										ValidateFunc: validation.IntBetween(1, 10),
									},
									"mode": {
										Type:         schema.TypeString,
										Optional:     true,
										Default:      "active",
										ValidateFunc: validators.StringInSlice([]string{"active", "backup"}, false),
									},
									"read_timeout": {
										Type:         schema.TypeInt,
										Optional:     true,
										Default:      120,
										ValidateFunc: validation.IntBetween(10, 300),
									},
									"send_timeout": {
										Type:         schema.TypeInt,
										Optional:     true,
										Default:      120,
										ValidateFunc: validation.IntBetween(10, 300),
									},
								},
							},
						},
					},
				},
			},
			"precise_access_enable": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"upstream_keepalive": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"keepalive_requests": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"keepalive_timeout": {
							Type:     schema.TypeInt,
							Required: true,
						},
					},
				},
			},
			"upstream_retry": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"web_access_log_enable": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1}),
			},
			"domain": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"https_ext": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if ddosCooDomainResourceConfigSet(d, "http2_enable") {
						old = ddosCooDomainResourceHttpsExtWithoutHttp2(old)
						new = ddosCooDomainResourceHttpsExtWithoutHttp2(new)
					}
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"instance_ids": {
				Type:     schema.TypeSet,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"key": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"ocsp_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"proxy_types": {
				Type:     schema.TypeSet,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"proxy_ports": {
							Type:     schema.TypeSet,
							Required: true,
							Elem:     &schema.Schema{Type: schema.TypeInt},
						},
						"proxy_type": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"real_servers": {
				Type:     schema.TypeSet,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"rs_type": {
				Type:     schema.TypeInt,
				Required: true,
			},
			"ssl13_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"ssl_ciphers": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"default", "all", "strong", "improved"}, false),
			},
			"ssl_protocols": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"tls1.0", "tls1.1", "tls1.2"}, false),
			},
			"tls13_custom_ciphers": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"white_list": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func resourceAliCloudDdosCooDomainResourceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateDomainResource"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	if v, ok := d.GetOk("domain"); ok {
		request["Domain"] = v
	}

	if v, ok := d.GetOk("instance_ids"); ok {
		instanceIdsMapsArray := convert.ConvertToInterfaceArray(v)

		request["InstanceIds"] = instanceIdsMapsArray
	}

	if v, ok := d.GetOk("proxy_types"); ok {
		proxyTypesMapsArray := make([]interface{}, 0)
		for _, dataLoop1 := range convert.ConvertToInterfaceArray(v) {
			dataLoop1Tmp := dataLoop1.(map[string]interface{})
			dataLoop1Map := make(map[string]interface{})
			dataLoop1Map["ProxyPorts"] = convert.ConvertToInterfaceArray(dataLoop1Tmp["proxy_ports"])
			dataLoop1Map["ProxyType"] = dataLoop1Tmp["proxy_type"]
			proxyTypesMapsArray = append(proxyTypesMapsArray, dataLoop1Map)
		}
		request["ProxyTypes"] = proxyTypesMapsArray
	}

	request["RsType"] = d.Get("rs_type")
	if v, ok := d.GetOk("real_servers"); ok {
		realServersMapsArray := convert.ConvertToInterfaceArray(v)

		request["RealServers"] = realServersMapsArray
	}

	if v, ok := d.GetOk("https_ext"); ok {
		request["HttpsExt"] = v
	}
	createCtx, cancelCreate := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutCreate))
	defer cancelCreate()
	response, err = helper.RetryWithPolicy(createCtx, 0, ddosCooDomainResourceWritePolicy(action), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(createCtx, "ddoscoo", "2020-01-01", action, query, request)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ddoscoo_domain_resource", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(request["Domain"]))

	return resourceAliCloudDdosCooDomainResourceUpdate(d, meta)
}

func resourceAliCloudDdosCooDomainResourceRead(d *schema.ResourceData, meta interface{}) error {
	return resourceAliCloudDdosCooDomainResourceReadWithContext(context.Background(), d, meta)
}

func resourceAliCloudDdosCooDomainResourceReadWithContext(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ddosCooServiceV2 := NewService(client)

	objectRaw, err := ddosCooServiceV2.DescribeDdosCooDomainResourceWithContext(ctx, d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ddoscoo_domain_resource DescribeDdosCooDomainResource Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("cname", objectRaw["Cname"])
	d.Set("https_ext", objectRaw["HttpsExt"])
	ocsp_enabledVal, formatErr := convert.FormatBool(convertDdosCooDomainResourceWebRulesOcspEnabledResponse(objectRaw["OcspEnabled"]))
	if formatErr != nil {
		return formatErr
	}
	d.Set("ocsp_enabled", ocsp_enabledVal)
	d.Set("rs_type", objectRaw["RsType"])
	d.Set("ssl13_enabled", objectRaw["Ssl13Enabled"])
	d.Set("ssl_ciphers", objectRaw["SslCiphers"])
	d.Set("ssl_protocols", objectRaw["SslProtocols"])
	d.Set("domain", objectRaw["Domain"])

	blackListRaw := make([]interface{}, 0)
	if objectRaw["BlackList"] != nil {
		blackListRaw = convert.ConvertToInterfaceArray(objectRaw["BlackList"])
	}

	d.Set("black_list", blackListRaw)
	customCiphersRaw := make([]interface{}, 0)
	if objectRaw["CustomCiphers"] != nil {
		customCiphersRaw = convert.ConvertToInterfaceArray(objectRaw["CustomCiphers"])
	}

	d.Set("custom_ciphers", customCiphersRaw)
	instanceIdsRaw := make([]interface{}, 0)
	if objectRaw["InstanceIds"] != nil {
		instanceIdsRaw = convert.ConvertToInterfaceArray(objectRaw["InstanceIds"])
	}

	d.Set("instance_ids", instanceIdsRaw)
	proxyTypesRaw := objectRaw["ProxyTypes"]
	proxyTypesMaps := make([]map[string]interface{}, 0)
	if proxyTypesRaw != nil {
		for _, proxyTypesChildRaw := range convert.ConvertToInterfaceArray(proxyTypesRaw) {
			proxyTypesMap := make(map[string]interface{})
			proxyTypesChildRaw := proxyTypesChildRaw.(map[string]interface{})
			proxyTypesMap["proxy_type"] = proxyTypesChildRaw["ProxyType"]

			proxyPortsRaw := make([]interface{}, 0)
			if proxyTypesChildRaw["ProxyPorts"] != nil {
				proxyPortsRaw = convert.ConvertToInterfaceArray(proxyTypesChildRaw["ProxyPorts"])
			}

			proxyTypesMap["proxy_ports"] = proxyPortsRaw
			proxyTypesMaps = append(proxyTypesMaps, proxyTypesMap)
		}
	}
	if err := d.Set("proxy_types", proxyTypesMaps); err != nil {
		return err
	}
	realServersRaw := make([]interface{}, 0)
	if objectRaw["RealServers"] != nil {
		realServersRaw = convert.ConvertToInterfaceArray(objectRaw["RealServers"])
	}

	d.Set("real_servers", realServersRaw)
	whiteListRaw := make([]interface{}, 0)
	if objectRaw["WhiteList"] != nil {
		whiteListRaw = convert.ConvertToInterfaceArray(objectRaw["WhiteList"])
	}

	d.Set("white_list", whiteListRaw)

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeWebRules(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("cert_name", objectRaw["UserCertName"])
	d.Set("domain", objectRaw["Domain"])

	tls13CustomCiphersRaw := make([]interface{}, 0)
	if objectRaw["Tls13CustomCiphers"] != nil {
		tls13CustomCiphersRaw = convert.ConvertToInterfaceArray(objectRaw["Tls13CustomCiphers"])
	}

	d.Set("tls13_custom_ciphers", tls13CustomCiphersRaw)
	if err == nil {
		d.Set("http2_enable", ddosCooBoolToInt01(objectRaw["Http2Enable"]))
	}

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeDomainCcProtectSwitch(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("ai_mode", objectRaw["AiMode"])
	d.Set("ai_template", objectRaw["AiTemplate"])
	d.Set("bw_list_enable", objectRaw["BlackWhiteListEnable"])
	d.Set("cc_global_switch", objectRaw["CcGlobalSwitch"])
	if err == nil {
		d.Set("cc_enable", objectRaw["CcEnable"])
		d.Set("ai_rule_enable", objectRaw["AiRuleEnable"])
		d.Set("area_block_enable", objectRaw["RegionBlockEnable"])
		d.Set("precise_access_enable", objectRaw["PreciseRuleEnable"])
	}

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeHeaders(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("custom_headers", convert.ConvertObjectToJsonString(objectRaw["Headers"]))

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeL7RsPolicy(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	if err == nil {
		d.Set("upstream_retry", objectRaw["UpstreamRetry"])
		if _, ok := objectRaw["ProxyMode"]; ok {
			d.Set("l7_rs_policy", ddosCooDomainResourceL7RsPolicyState(objectRaw))
		}
	}

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeL7UsKeepalive(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	if err == nil {
		if rsKeepalive, ok := objectRaw["RsKeepalive"].(map[string]interface{}); ok {
			d.Set("downstream_keepalive", rsKeepalive["DsKeepaliveTimeout"])
			if _, ok := rsKeepalive["Enabled"]; ok {
				d.Set("upstream_keepalive", ddosCooDomainResourceUpstreamKeepaliveState(objectRaw))
			}
		}
	}

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeCnameReuses(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	if err == nil {
		cnameReuses := make([]map[string]interface{}, 0)
		cnameReuses = append(cnameReuses, map[string]interface{}{
			"enable": objectRaw["Enable"],
			"cname":  objectRaw["Cname"],
		})
		d.Set("cname_reuse", cnameReuses)
	}

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeWebAccessMode(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	if err == nil {
		d.Set("access_mode", objectRaw["AccessMode"])
	}

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeWebAreaBlockConfigs(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	if err == nil {
		areaBlockRaw := make([]interface{}, 0)
		if regionListRaw, ok := objectRaw["RegionList"].([]interface{}); ok {
			for _, regionRaw := range regionListRaw {
				regionMap, ok := regionRaw.(map[string]interface{})
				if !ok {
					continue
				}
				if ddosCooBoolToInt01(regionMap["Block"]) == 1 {
					areaBlockRaw = append(areaBlockRaw, regionMap["Region"])
				}
			}
		}
		d.Set("area_block", areaBlockRaw)
	}

	objectRaw, err = ddosCooServiceV2.DescribeDomainResourceDescribeWebAccessLogDispatchStatus(ctx, d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	if err == nil {
		if v, ok := objectRaw["Enable"]; ok {
			d.Set("web_access_log_enable", ddosCooBoolToInt01(v))
		}
	}

	return nil
}

func resourceAliCloudDdosCooDomainResourceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	opCtx, cancelOp := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancelOp()
	var request map[string]interface{}
	var response map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	action := "ModifyDomainResource"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if !d.IsNewResource() && d.HasChange("instance_ids") {
		update = true
	}
	if v, ok := d.GetOk("instance_ids"); ok || d.HasChange("instance_ids") {
		instanceIdsMapsArray := convert.ConvertToInterfaceArray(v)

		request["InstanceIds"] = instanceIdsMapsArray
	}

	if !d.IsNewResource() && d.HasChange("proxy_types") {
		update = true
	}
	if v, ok := d.GetOk("proxy_types"); ok || d.HasChange("proxy_types") {
		proxyTypesMapsArray := make([]interface{}, 0)
		for _, dataLoop1 := range convert.ConvertToInterfaceArray(v) {
			dataLoop1Tmp := dataLoop1.(map[string]interface{})
			dataLoop1Map := make(map[string]interface{})
			dataLoop1Map["ProxyPorts"] = convert.ConvertToInterfaceArray(dataLoop1Tmp["proxy_ports"])
			dataLoop1Map["ProxyType"] = dataLoop1Tmp["proxy_type"]
			proxyTypesMapsArray = append(proxyTypesMapsArray, dataLoop1Map)
		}
		request["ProxyTypes"] = proxyTypesMapsArray
	}

	if !d.IsNewResource() && d.HasChange("real_servers") {
		update = true
	}
	if v, ok := d.GetOk("real_servers"); ok || d.HasChange("real_servers") {
		realServersMapsArray := convert.ConvertToInterfaceArray(v)

		request["RealServers"] = realServersMapsArray
	}

	if !d.IsNewResource() && d.HasChange("rs_type") {
		update = true
	}
	request["RsType"] = d.Get("rs_type")
	if !d.IsNewResource() && d.HasChange("https_ext") {
		update = true
		request["HttpsExt"] = d.Get("https_ext")
	}

	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyOcspStatus"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()

	if d.HasChange("ocsp_enabled") {
		update = true
	}
	request["Enable"] = convertDdosCooDomainResourceEnableRequest(d.Get("ocsp_enabled").(bool))
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "AssociateWebCert"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.HasChange("cert_region") {
		update = true
		request["CertRegion"] = d.Get("cert_region")
	}

	if d.HasChange("cert_identifier") {
		update = true
		request["CertIdentifier"] = d.Get("cert_identifier")
	}

	if d.HasChange("key") {
		update = true
		request["Key"] = d.Get("key")
	}

	if d.HasChange("cert") {
		update = true
		request["Cert"] = d.Get("cert")
	}

	if d.HasChange("cert_name") {
		update = true
		request["CertName"] = d.Get("cert_name")
	}

	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyHeaders"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("custom_headers") {
		update = true
	}
	request["CustomHeaders"] = d.Get("custom_headers")
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyWebAIProtectMode"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	request["RegionId"] = client.RegionId
	config := make(map[string]interface{})

	if d.HasChange("ai_template") {
		update = true
	}
	if v, ok := d.GetOk("ai_template"); ok {
		config["AiTemplate"] = v
	}

	if d.HasChange("ai_mode") {
		update = true
	}
	if v, ok := d.GetOk("ai_mode"); ok {
		config["AiMode"] = v
	}

	request["Config"] = convert.ConvertObjectToJsonString(config)

	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyWebIpSetSwitch"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()

	ddosCooServiceV2 := NewService(client)

	objectRaw, err := ddosCooServiceV2.DescribeDomainResourceDescribeDomainCcProtectSwitch(opCtx, d.Id())
	if err != nil {
		if opCtx.Err() != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
		return errs.WrapError(err)
	}

	v, ok := d.GetOkExists("bw_list_enable")
	if fmt.Sprint(objectRaw["BlackWhiteListEnable"]) != fmt.Sprint(d.Get("bw_list_enable")) && ok {
		update = true

		config = make(map[string]interface{})
		config["bwlist_enable"] = v
		request["Config"] = convert.ConvertObjectToJsonString(config)
	}

	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ConfigWebIpSet"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("black_list") {
		update = true
	}
	if v, ok := d.GetOk("black_list"); ok || d.HasChange("black_list") {
		blackListMapsArray := convert.ConvertToInterfaceArray(v)

		request["BlackList"] = blackListMapsArray
	}

	if d.HasChange("white_list") {
		update = true
	}
	if v, ok := d.GetOk("white_list"); ok || d.HasChange("white_list") {
		whiteListMapsArray := convert.ConvertToInterfaceArray(v)

		request["WhiteList"] = whiteListMapsArray
	}

	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyWebCCGlobalSwitch"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("cc_global_switch") {
		update = true
	}
	request["CcGlobalSwitch"] = d.Get("cc_global_switch")
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyTlsConfig"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	request["RegionId"] = client.RegionId
	config = make(map[string]interface{})

	if d.HasChange("custom_ciphers") {
		update = true
	}
	if v, ok := d.GetOk("custom_ciphers"); ok {
		config["custom_ciphers"] = convert.ConvertToInterfaceArray(v)
	}

	if d.HasChange("ssl13_enabled") {
		update = true
	}
	if v, ok := d.GetOkExists("ssl13_enabled"); ok {
		config["ssl_13_enabled"] = v
	}

	if d.HasChange("tls13_custom_ciphers") {
		update = true
	}
	if v, ok := d.GetOk("tls13_custom_ciphers"); ok {
		config["tls_13_custom_ciphers"] = convert.ConvertToInterfaceArray(v)
	}

	if d.HasChange("ssl_protocols") {
		update = true
	}
	if v, ok := d.GetOk("ssl_protocols"); ok {
		config["ssl_protocols"] = v
	}

	if d.HasChange("ssl_ciphers") {
		update = true
	}
	if v, ok := d.GetOk("ssl_ciphers"); ok {
		config["ssl_ciphers"] = v
	}

	request["Config"] = convert.ConvertObjectToJsonString(config)

	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}

	update = false
	action = "ConfigL7RsPolicy"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.IsNewResource() {
		if v, ok := d.GetOk("l7_rs_policy"); ok {
			if policy := ddosCooDomainResourceL7RsPolicyRequest(v.([]interface{})); policy != "" {
				update = true
				request["Policy"] = policy
			}
		}
		if ddosCooDomainResourceConfigSet(d, "upstream_retry") {
			update = true
			request["UpstreamRetry"] = d.Get("upstream_retry")
		}
	} else {
		if d.HasChange("l7_rs_policy") {
			if v, ok := d.GetOk("l7_rs_policy"); ok {
				if policy := ddosCooDomainResourceL7RsPolicyRequest(v.([]interface{})); policy != "" {
					update = true
					request["Policy"] = policy
				}
			}
		}
		if d.HasChange("upstream_retry") {
			update = true
			request["UpstreamRetry"] = d.Get("upstream_retry")
		}
	}
	if update {
		if _, ok := request["Policy"]; !ok {
			policy, perr := ddosCooDomainResourceCurrentRsPolicy(opCtx, client, d.Id())
			if perr != nil {
				if opCtx.Err() != nil {
					return ddosCooDomainResourceUpdateError(opCtx, d, action, perr)
				}
				return errs.WrapError(perr)
			}
			request["Policy"] = policy
		}
		if !d.IsNewResource() {
			if _, ok := request["UpstreamRetry"]; !ok {
				request["UpstreamRetry"] = d.Get("upstream_retry")
			}
		}
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ConfigL7UsKeepalive"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.IsNewResource() {
		if v, ok := d.GetOk("upstream_keepalive"); ok {
			if keepalive := ddosCooDomainResourceUpstreamKeepaliveRequest(v.([]interface{})); keepalive != "" {
				update = true
				request["UpstreamKeepalive"] = keepalive
			}
		}
		if ddosCooDomainResourceConfigSet(d, "downstream_keepalive") {
			update = true
			request["DownstreamKeepalive"] = strconv.Itoa(d.Get("downstream_keepalive").(int))
		}
	} else {
		if d.HasChange("upstream_keepalive") {
			if v, ok := d.GetOk("upstream_keepalive"); ok {
				if keepalive := ddosCooDomainResourceUpstreamKeepaliveRequest(v.([]interface{})); keepalive != "" {
					update = true
					request["UpstreamKeepalive"] = keepalive
				}
			}
		}
		if d.HasChange("downstream_keepalive") {
			update = true
			request["DownstreamKeepalive"] = strconv.Itoa(d.Get("downstream_keepalive").(int))
		}
	}
	if update {
		if _, ok := request["UpstreamKeepalive"]; !ok {
			keepalive, kerr := ddosCooDomainResourceCurrentUpstreamKeepalive(opCtx, client, d.Id())
			if kerr != nil {
				if opCtx.Err() != nil {
					return ddosCooDomainResourceUpdateError(opCtx, d, action, kerr)
				}
				return errs.WrapError(kerr)
			}
			request["UpstreamKeepalive"] = keepalive
		}
		if !d.IsNewResource() {
			if _, ok := request["DownstreamKeepalive"]; !ok {
				request["DownstreamKeepalive"] = strconv.Itoa(d.Get("downstream_keepalive").(int))
			}
		}
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyCnameReuse"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.IsNewResource() {
		if v, ok := d.GetOk("cname_reuse"); ok {
			update = true
			cnameReuseList := v.([]interface{})
			if len(cnameReuseList) > 0 && cnameReuseList[0] != nil {
				cnameReuseMap := cnameReuseList[0].(map[string]interface{})
				request["Enable"] = cnameReuseMap["enable"]
				if cname, ok := cnameReuseMap["cname"].(string); ok && cname != "" {
					request["Cname"] = cname
				}
			}
		}
	} else if d.HasChange("cname_reuse") {
		update = true
		request["Enable"] = 0
		if v, ok := d.GetOk("cname_reuse"); ok {
			cnameReuseList := v.([]interface{})
			if len(cnameReuseList) > 0 && cnameReuseList[0] != nil {
				cnameReuseMap := cnameReuseList[0].(map[string]interface{})
				request["Enable"] = cnameReuseMap["enable"]
				if cname, ok := cnameReuseMap["cname"].(string); ok && cname != "" {
					request["Cname"] = cname
				}
			}
		}
	}
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyHttp2Enable"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.IsNewResource() {
		if ddosCooDomainResourceConfigSet(d, "http2_enable") {
			update = true
			request["Enable"] = d.Get("http2_enable")
		}
	} else if d.HasChange("http2_enable") || (d.HasChange("https_ext") && ddosCooDomainResourceConfigSet(d, "http2_enable")) {
		update = true
		request["Enable"] = d.Get("http2_enable")
	}
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.IsNewResource() {
		if ddosCooDomainResourceConfigSet(d, "cc_enable") {
			update = true
			if d.Get("cc_enable").(int) == 1 {
				action = "EnableWebCC"
			} else {
				action = "DisableWebCC"
			}
		}
	} else if d.HasChange("cc_enable") {
		update = true
		if d.Get("cc_enable").(int) == 1 {
			action = "EnableWebCC"
		} else {
			action = "DisableWebCC"
		}
	}
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyWebAIProtectSwitch"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	var aiRuleEnable interface{}
	if d.IsNewResource() {
		if ddosCooDomainResourceConfigSet(d, "ai_rule_enable") {
			update = true
			aiRuleEnable = d.Get("ai_rule_enable")
		}
	} else if d.HasChange("ai_rule_enable") {
		update = true
		aiRuleEnable = d.Get("ai_rule_enable")
	}
	if update {
		config = make(map[string]interface{})
		config["AiRuleEnable"] = aiRuleEnable
		request["Config"] = convert.ConvertObjectToJsonString(config)
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyWebAreaBlock"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.IsNewResource() {
		if v, ok := d.GetOk("area_block"); ok {
			update = true
			request["Regions"] = convert.ConvertToInterfaceArray(v)
		}
	} else if d.HasChange("area_block") {
		update = true
		if v, ok := d.GetOk("area_block"); ok {
			request["Regions"] = convert.ConvertToInterfaceArray(v)
		}
	}
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyWebAreaBlockSwitch"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	var regionBlockEnable interface{}
	if d.IsNewResource() {
		if ddosCooDomainResourceConfigSet(d, "area_block_enable") {
			update = true
			regionBlockEnable = d.Get("area_block_enable")
		}
	} else if d.HasChange("area_block_enable") {
		update = true
		regionBlockEnable = d.Get("area_block_enable")
	}
	if update {
		config = make(map[string]interface{})
		config["RegionblockEnable"] = regionBlockEnable
		request["Config"] = convert.ConvertObjectToJsonString(config)
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyWebPreciseAccessSwitch"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	var preciseRuleEnable interface{}
	if d.IsNewResource() {
		if ddosCooDomainResourceConfigSet(d, "precise_access_enable") {
			update = true
			preciseRuleEnable = d.Get("precise_access_enable")
		}
	} else if d.HasChange("precise_access_enable") {
		update = true
		preciseRuleEnable = d.Get("precise_access_enable")
	}
	if update {
		config = make(map[string]interface{})
		config["PreciseRuleEnable"] = preciseRuleEnable
		request["Config"] = convert.ConvertObjectToJsonString(config)
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	action = "ModifyWebAccessMode"
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.IsNewResource() {
		if ddosCooDomainResourceConfigSet(d, "access_mode") {
			update = true
			request["AccessMode"] = d.Get("access_mode")
		}
	} else if d.HasChange("access_mode") {
		update = true
		request["AccessMode"] = d.Get("access_mode")
	}
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}
	update = false
	request = make(map[string]interface{})
	request["Domain"] = d.Id()
	if d.IsNewResource() {
		if ddosCooDomainResourceConfigSet(d, "web_access_log_enable") {
			update = true
			if d.Get("web_access_log_enable").(int) == 1 {
				action = "EnableWebAccessLogConfig"
			} else {
				action = "DisableWebAccessLogConfig"
			}
		}
	} else if d.HasChange("web_access_log_enable") {
		update = true
		if d.Get("web_access_log_enable").(int) == 1 {
			action = "EnableWebAccessLogConfig"
		} else {
			action = "DisableWebAccessLogConfig"
		}
	}
	if update {
		response, err = ddosCooDomainResourceCallWrite(opCtx, client, action, request)
		logs.AddDebug(action, response, request)
		if err != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, action, err)
		}
	}

	d.Partial(false)
	if readErr := resourceAliCloudDdosCooDomainResourceReadWithContext(opCtx, d, meta); readErr != nil {
		if opCtx.Err() != nil {
			return ddosCooDomainResourceUpdateError(opCtx, d, "Read", readErr)
		}
		return readErr
	}
	return nil
}

func resourceAliCloudDdosCooDomainResourceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteDomainResource"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["Domain"] = d.Id()

	deleteCtx, cancelDelete := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancelDelete()
	response, err = helper.RetryWithPolicy(deleteCtx, 0, ddosCooDomainResourceWritePolicy(action), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(deleteCtx, "ddoscoo", "2020-01-01", action, query, request)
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

func convertDdosCooDomainResourceWebRulesOcspEnabledResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	}
	return source
}

func convertDdosCooDomainResourceEnableRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "true":
		return "1"
	case "false":
		return "0"
	}
	return source
}

func ddosCooDomainResourceConfigSet(d *schema.ResourceData, key string) bool {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() {
		return false
	}
	t := raw.Type()
	if !t.IsObjectType() || !t.HasAttribute(key) {
		return false
	}
	return !raw.GetAttr(key).IsNull()
}

func ddosCooDomainResourceWritePolicy(action string) helper.RetryPolicy {
	switch action {
	case "CreateDomainResource":
		return helper.NonIdempotentWritePolicy().WithExtraCodes("SelbCallFailed", "ServerError", "InvalidInstanceId", "ResourceNotValid")
	case "ModifyDomainResource":
		return helper.DefaultWritePolicy().WithExtraCodes("SelbCallFailed", "ServerError", "InvalidInstanceId", "ResourceNotValid")
	case "AssociateWebCert":
		return helper.DefaultWritePolicy().WithExtraCodes("SelbCallFailed", "ServerError", "SubmitCertToCertCenterFailed")
	default:
		return helper.DefaultWritePolicy().WithExtraCodes("SelbCallFailed", "ServerError")
	}
}

func ddosCooDomainResourceCallWrite(ctx context.Context, cli *client.AliyunClient, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, 0, ddosCooDomainResourceWritePolicy(action), func() (map[string]interface{}, error) {
		return cli.RpcPostWithContext(ctx, "ddoscoo", "2020-01-01", action, nil, request)
	})
}

var ddosCooDomainResourceUpdateSteps = []struct {
	actions []string
	fields  []string
}{
	{[]string{"ModifyDomainResource"}, []string{"instance_ids", "proxy_types", "real_servers", "rs_type", "https_ext"}},
	{[]string{"ModifyOcspStatus"}, []string{"ocsp_enabled"}},
	{[]string{"AssociateWebCert"}, []string{"cert_region", "cert_identifier", "key", "cert", "cert_name"}},
	{[]string{"ModifyHeaders"}, []string{"custom_headers"}},
	{[]string{"ModifyWebAIProtectMode"}, []string{"ai_template", "ai_mode"}},
	{[]string{"ModifyWebIpSetSwitch"}, []string{"bw_list_enable"}},
	{[]string{"ConfigWebIpSet"}, []string{"black_list", "white_list"}},
	{[]string{"ModifyWebCCGlobalSwitch"}, []string{"cc_global_switch"}},
	{[]string{"ModifyTlsConfig"}, []string{"custom_ciphers", "ssl13_enabled", "tls13_custom_ciphers", "ssl_protocols", "ssl_ciphers"}},
	{[]string{"ConfigL7RsPolicy"}, []string{"l7_rs_policy", "upstream_retry"}},
	{[]string{"ConfigL7UsKeepalive"}, []string{"upstream_keepalive", "downstream_keepalive"}},
	{[]string{"ModifyCnameReuse"}, []string{"cname_reuse"}},
	{[]string{"ModifyHttp2Enable"}, []string{"http2_enable"}},
	{[]string{"EnableWebCC", "DisableWebCC"}, []string{"cc_enable"}},
	{[]string{"ModifyWebAIProtectSwitch"}, []string{"ai_rule_enable"}},
	{[]string{"ModifyWebAreaBlock"}, []string{"area_block"}},
	{[]string{"ModifyWebAreaBlockSwitch"}, []string{"area_block_enable"}},
	{[]string{"ModifyWebPreciseAccessSwitch"}, []string{"precise_access_enable"}},
	{[]string{"ModifyWebAccessMode"}, []string{"access_mode"}},
	{[]string{"EnableWebAccessLogConfig", "DisableWebAccessLogConfig"}, []string{"web_access_log_enable"}},
}

func ddosCooDomainResourcePendingUpdateFields(d *schema.ResourceData, action string) []string {
	start := -1
	for i, step := range ddosCooDomainResourceUpdateSteps {
		for _, candidate := range step.actions {
			if candidate == action {
				start = i
				break
			}
		}
		if start >= 0 {
			break
		}
	}
	if start < 0 {
		return nil
	}
	pending := make([]string, 0)
	for _, step := range ddosCooDomainResourceUpdateSteps[start:] {
		for _, field := range step.fields {
			if d.HasChange(field) {
				pending = append(pending, field)
			}
		}
	}
	return pending
}

func ddosCooDomainResourceUpdateError(opCtx context.Context, d *schema.ResourceData, action string, err error) error {
	if opCtx.Err() != nil && (stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled) || strings.Contains(err.Error(), context.DeadlineExceeded.Error())) {
		reason := "update timeout budget exhausted"
		if stderrors.Is(opCtx.Err(), context.Canceled) {
			reason = "update canceled"
		}
		pending := ddosCooDomainResourcePendingUpdateFields(d, action)
		if len(pending) > 0 {
			return errs.WrapErrorf(fmt.Errorf("%s at %s; unapplied fields remain: %s: %w", reason, action, strings.Join(pending, ", "), err), errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		return errs.WrapErrorf(fmt.Errorf("%s at %s: %w", reason, action, err), errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
}

func ddosCooDomainResourceHttpsExtWithoutHttp2(raw string) string {
	object := make(map[string]interface{})
	if err := json.Unmarshal([]byte(raw), &object); err != nil || object == nil {
		return raw
	}
	delete(object, "Http2")
	encoded, err := json.Marshal(object)
	if err != nil {
		return raw
	}
	return string(encoded)
}

func ddosCooDomainResourceL7RsPolicyState(objectRaw map[string]interface{}) []map[string]interface{} {
	proxyMode, _ := ddosCooDomainResourceNormalizeProxyMode(objectRaw["ProxyMode"]).(string)
	policy := map[string]interface{}{
		"proxy_mode": proxyMode,
	}
	attributes := make([]map[string]interface{}, 0)
	if v, ok := objectRaw["Attributes"].([]interface{}); ok {
		for _, attributeRaw := range v {
			attributeMap, ok := attributeRaw.(map[string]interface{})
			if !ok {
				continue
			}
			attributeValue, _ := attributeMap["Attribute"].(map[string]interface{})
			mode, _ := attributeValue["Mode"].(string)
			if mode == "" {
				mode = "active"
			}
			item := map[string]interface{}{
				"real_server":     attributeMap["RealServer"],
				"weight":          ddosCooDomainResourceIntOrDefault(attributeValue["Weight"], 100),
				"connect_timeout": ddosCooDomainResourceIntOrDefault(attributeValue["ConnectTimeout"], 5),
				"fail_timeout":    ddosCooDomainResourceIntOrDefault(attributeValue["FailTimeout"], 10),
				"max_fails":       ddosCooDomainResourceIntOrDefault(attributeValue["MaxFails"], 3),
				"mode":            mode,
				"read_timeout":    ddosCooDomainResourceIntOrDefault(attributeValue["ReadTimeout"], 120),
				"send_timeout":    ddosCooDomainResourceIntOrDefault(attributeValue["SendTimeout"], 120),
			}
			attributes = append(attributes, item)
		}
	}
	policy["attributes"] = attributes
	return []map[string]interface{}{policy}
}

func ddosCooDomainResourceL7RsPolicyRequest(raw []interface{}) string {
	if len(raw) == 0 {
		return ""
	}
	policyRaw, ok := raw[0].(map[string]interface{})
	if !ok {
		return ""
	}
	policy := make(map[string]interface{})
	if mode, ok := policyRaw["proxy_mode"].(string); ok && mode != "" {
		policy["ProxyMode"] = mode
	}
	if len(policy) == 0 {
		return ""
	}
	policy["Attributes"] = ddosCooDomainResourceL7RsPolicyAttributesRequest(policyRaw["attributes"])
	encoded, err := json.Marshal(policy)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func ddosCooDomainResourceL7RsPolicyAttributesRequest(raw interface{}) []interface{} {
	items := make([]interface{}, 0)
	switch v := raw.(type) {
	case *schema.Set:
		items = v.List()
	case []interface{}:
		items = v
	}
	attributes := make([]interface{}, 0)
	for _, itemRaw := range items {
		itemMap, ok := itemRaw.(map[string]interface{})
		if !ok {
			continue
		}
		attribute := make(map[string]interface{})
		if realServer, ok := itemMap["real_server"].(string); ok && realServer != "" {
			attribute["RealServer"] = realServer
		}
		attributeBody := make(map[string]interface{})
		if weight := ddosCooDomainResourceToInt(itemMap["weight"]); weight > 0 {
			attributeBody["Weight"] = weight
		}
		if connectTimeout := ddosCooDomainResourceToInt(itemMap["connect_timeout"]); connectTimeout > 0 {
			attributeBody["ConnectTimeout"] = connectTimeout
		}
		if failTimeout := ddosCooDomainResourceToInt(itemMap["fail_timeout"]); failTimeout > 0 {
			attributeBody["FailTimeout"] = failTimeout
		}
		if maxFails := ddosCooDomainResourceToInt(itemMap["max_fails"]); maxFails > 0 {
			attributeBody["MaxFails"] = maxFails
		}
		if mode, ok := itemMap["mode"].(string); ok && mode != "" {
			attributeBody["Mode"] = mode
		}
		if readTimeout := ddosCooDomainResourceToInt(itemMap["read_timeout"]); readTimeout > 0 {
			attributeBody["ReadTimeout"] = readTimeout
		}
		if sendTimeout := ddosCooDomainResourceToInt(itemMap["send_timeout"]); sendTimeout > 0 {
			attributeBody["SendTimeout"] = sendTimeout
		}
		if len(attributeBody) > 0 {
			attribute["Attribute"] = attributeBody
		}
		if len(attribute) > 0 {
			attributes = append(attributes, attribute)
		}
	}
	sort.SliceStable(attributes, func(i, j int) bool {
		leftKey := ddosCooDomainResourceRsPolicyAttributeSortKey(attributes[i])
		rightKey := ddosCooDomainResourceRsPolicyAttributeSortKey(attributes[j])
		if leftKey != rightKey {
			return leftKey < rightKey
		}
		left, _ := json.Marshal(attributes[i])
		right, _ := json.Marshal(attributes[j])
		return bytes.Compare(left, right) < 0
	})
	return attributes
}

func ddosCooDomainResourceRsPolicyJson(objectRaw map[string]interface{}) string {
	policy := make(map[string]interface{})
	if v, ok := objectRaw["ProxyMode"]; ok {
		policy["ProxyMode"] = ddosCooDomainResourceNormalizeProxyMode(v)
	}
	attributes := make([]interface{}, 0)
	if v, ok := objectRaw["Attributes"].([]interface{}); ok {
		for _, attributeRaw := range v {
			attributeMap, ok := attributeRaw.(map[string]interface{})
			if !ok {
				continue
			}
			attribute := make(map[string]interface{})
			if realServer, ok := attributeMap["RealServer"]; ok {
				attribute["RealServer"] = realServer
			}
			if attributeValue, ok := attributeMap["Attribute"]; ok {
				attribute["Attribute"] = attributeValue
			}
			attributes = append(attributes, attribute)
		}
	}
	sort.SliceStable(attributes, func(i, j int) bool {
		leftKey := ddosCooDomainResourceRsPolicyAttributeSortKey(attributes[i])
		rightKey := ddosCooDomainResourceRsPolicyAttributeSortKey(attributes[j])
		if leftKey != rightKey {
			return leftKey < rightKey
		}
		left, _ := json.Marshal(attributes[i])
		right, _ := json.Marshal(attributes[j])
		return bytes.Compare(left, right) < 0
	})
	policy["Attributes"] = attributes
	return convert.ConvertObjectToJsonString(policy)
}

func ddosCooDomainResourceRsPolicyAttributeSortKey(raw interface{}) string {
	if item, ok := raw.(map[string]interface{}); ok {
		return fmt.Sprint(item["RealServer"])
	}
	return ""
}

func ddosCooDomainResourceNormalizeProxyMode(raw interface{}) interface{} {
	if raw == "weight_ip_hash" {
		return "ip_hash"
	}
	return raw
}

func ddosCooDomainResourceToInt(source interface{}) int {
	switch v := source.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return int(i)
		}
	case string:
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return 0
}

func ddosCooDomainResourceIntOrDefault(source interface{}, fallback int) int {
	if value := ddosCooDomainResourceToInt(source); value != 0 {
		return value
	}
	return fallback
}

func ddosCooDomainResourceCurrentRsPolicy(ctx context.Context, cli *client.AliyunClient, id string) (string, error) {
	ddosCooServiceV2 := NewService(cli)
	objectRaw, err := ddosCooServiceV2.DescribeDomainResourceDescribeL7RsPolicy(ctx, id)
	if err != nil {
		return "", err
	}
	if _, ok := objectRaw["ProxyMode"]; !ok {
		return "", fmt.Errorf("DescribeL7RsPolicy returned no ProxyMode for domain %s", id)
	}
	return ddosCooDomainResourceRsPolicyJson(objectRaw), nil
}

func ddosCooDomainResourceUpstreamKeepaliveJson(objectRaw map[string]interface{}) string {
	keepalive := make(map[string]interface{})
	if rsKeepalive, ok := objectRaw["RsKeepalive"].(map[string]interface{}); ok {
		keepalive["enabled"] = rsKeepalive["Enabled"]
		keepalive["keepalive_requests"] = rsKeepalive["KeepaliveRequests"]
		keepalive["keepalive_timeout"] = rsKeepalive["KeepaliveTimeout"]
	}
	return convert.ConvertObjectToJsonString(keepalive)
}

func ddosCooDomainResourceUpstreamKeepaliveState(objectRaw map[string]interface{}) []map[string]interface{} {
	rsKeepalive, ok := objectRaw["RsKeepalive"].(map[string]interface{})
	if !ok {
		return nil
	}
	return []map[string]interface{}{{
		"enabled":            ddosCooBoolToInt01(rsKeepalive["Enabled"]) == 1,
		"keepalive_requests": ddosCooDomainResourceIntOrDefault(rsKeepalive["KeepaliveRequests"], 0),
		"keepalive_timeout":  ddosCooDomainResourceIntOrDefault(rsKeepalive["KeepaliveTimeout"], 0),
	}}
}

func ddosCooDomainResourceUpstreamKeepaliveRequest(raw []interface{}) string {
	if len(raw) == 0 {
		return ""
	}
	keepaliveRaw, ok := raw[0].(map[string]interface{})
	if !ok {
		return ""
	}
	enabled, _ := keepaliveRaw["enabled"].(bool)
	keepalive := map[string]interface{}{
		"enabled":            enabled,
		"keepalive_requests": ddosCooDomainResourceToInt(keepaliveRaw["keepalive_requests"]),
		"keepalive_timeout":  ddosCooDomainResourceToInt(keepaliveRaw["keepalive_timeout"]),
	}
	encoded, err := json.Marshal(keepalive)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func ddosCooDomainResourceCurrentUpstreamKeepalive(ctx context.Context, cli *client.AliyunClient, id string) (string, error) {
	ddosCooServiceV2 := NewService(cli)
	objectRaw, err := ddosCooServiceV2.DescribeDomainResourceDescribeL7UsKeepalive(ctx, id)
	if err != nil {
		return "", err
	}
	rsKeepalive, ok := objectRaw["RsKeepalive"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("DescribeL7UsKeepalive returned no RsKeepalive for domain %s", id)
	}
	if _, ok := rsKeepalive["Enabled"]; !ok {
		return "", fmt.Errorf("DescribeL7UsKeepalive returned incomplete RsKeepalive for domain %s", id)
	}
	return ddosCooDomainResourceUpstreamKeepaliveJson(objectRaw), nil
}

func ddosCooBoolToInt01(source interface{}) int {
	switch v := source.(type) {
	case bool:
		if v {
			return 1
		}
		return 0
	case string:
		if v == "true" || v == "1" {
			return 1
		}
		return 0
	case float64:
		if v != 0 {
			return 1
		}
		return 0
	case int:
		if v != 0 {
			return 1
		}
		return 0
	}
	return 0
}
