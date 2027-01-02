package apigateway

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cloudapi"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceApi() *schema.Resource {
	return &schema.Resource{
		Create: ResourceApiCreate,
		Read:   ResourceApiRead,
		Update: ResourceApiUpdate,
		Delete: ResourceApiDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: customizeDiffApiResource,

		Schema: map[string]*schema.Schema{
			"group_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},

			"name": {
				Type:     schema.TypeString,
				Required: true,
			},

			"description": {
				Type:     schema.TypeString,
				Required: true,
			},

			"auth_type": {
				Type:     schema.TypeString,
				Required: true,
			},

			"app_code_auth_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				// The API contract also accepts DEFAULT (follow the group
				// setting) and DescribeApi reports it for APIs created without
				// an explicit AppCodeAuthType, so the value round-trips through
				// generated configs (e.g. import plans).
				ValidateFunc: validation.StringInSlice([]string{"DEFAULT", "DISABLE", "HEADER", "HEADER_QUERY"}, false),
			},

			"request_config": {
				Type:     schema.TypeList,
				Required: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"protocol": {
							Type:     schema.TypeString,
							Required: true,
						},
						"method": {
							Type:     schema.TypeString,
							Required: true,
						},
						"path": {
							Type:     schema.TypeString,
							Required: true,
						},
						"mode": {
							Type:     schema.TypeString,
							Required: true,
						},
						"body_format": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"post_body_description": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"body_model": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},

			"service_type": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"MOCK", "HTTP-VPC", "FunctionCompute", "HTTP"}, false),
			},

			"http_service_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"address": {
							Type:     schema.TypeString,
							Required: true,
						},
						"path": {
							Type:     schema.TypeString,
							Required: true,
						},
						"method": {
							Type:     schema.TypeString,
							Required: true,
						},
						"timeout": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"aone_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"content_type_category": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"content_type_value": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},

			"http_vpc_service_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"path": {
							Type:     schema.TypeString,
							Required: true,
						},
						"method": {
							Type:     schema.TypeString,
							Required: true,
						},
						"timeout": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"aone_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"vpc_scheme": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"vpc_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"content_type_category": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"content_type_value": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},

			"fc_service_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"arn_role": {
							Type:     schema.TypeString,
							Required: true,
						},
						"region": {
							Type:     schema.TypeString,
							Required: true,
						},
						"timeout": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"function_version": {
							Type:     schema.TypeString,
							Optional: true,
							Default:  "2.0",
						},
						"function_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validators.StringInSlice([]string{"FCEvent", "HttpTrigger"}, false),
						},
						"function_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"service_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"function_base_url": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"method": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"only_business_path": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"qualifier": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"content_type_value": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"content_type_category": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validation.StringInSlice([]string{"DEFAULT", "CUSTOM", "CLIENT"}, false),
						},
					},
				},
			},

			"mock_service_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"result": {
							Type:     schema.TypeString,
							Required: true,
						},
						"aone_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},

			"request_parameters": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
						},
						"required": {
							Type:     schema.TypeString,
							Required: true,
						},
						"in": {
							Type:     schema.TypeString,
							Required: true,
						},
						"in_service": {
							Type:     schema.TypeString,
							Required: true,
						},
						"name_service": {
							Type:     schema.TypeString,
							Required: true,
						},
						"description": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"default_value": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"demo_value": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"enum_value": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"min_value": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"max_value": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"max_length": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},

			"constant_parameters": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"in": {
							Type:     schema.TypeString,
							Required: true,
						},
						"value": {
							Type:     schema.TypeString,
							Required: true,
						},
						"description": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},

			"system_parameters": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"name_service": {
							Type:     schema.TypeString,
							Required: true,
						},
						"in": {
							Type:     schema.TypeString,
							Required: true,
						},
						"demo_value": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"description": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},

			"stage_names": {
				Type: schema.TypeSet,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				Optional: true,
			},

			"api_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"force_nonce_check": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"backend_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"backend_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},

			"visibility": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"PUBLIC", "PRIVATE"}, false),
			},

			"allow_signature_method": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"HmacSHA256", "HmacSHA1,HmacSHA256"}, false),
			},

			"result_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"JSON", "TEXT", "BINARY", "XML", "HTML"}, false),
			},

			// Optional without Computed: a Computed string keeps the old value
			// when the config sets it to "", which makes clearing the remote
			// sample impossible to express in a plan. Undeclared in the
			// configuration, the attribute stops managing the remote sample
			// instead of clearing it.
			"result_sample": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: apiGatewaySampleDiffSuppress,
			},

			// Same clearing semantics as result_sample above.
			"fail_result_sample": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: apiGatewaySampleDiffSuppress,
			},

			"result_body_model": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"web_socket_api_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"COMMON", "REGISTER", "UNREGISTER", "NOTIFY"}, false),
			},

			"disable_internet": {
				Type:     schema.TypeBool,
				Optional: true,
			},

			"open_id_connect_config": {
				Type:     schema.TypeList,
				Optional: true,
				// Computed keeps the last applied settings in the state when
				// the configuration omits the block, so omitting it is not a
				// removal; APPOPENID updates resend the state block because
				// the gateway requires OpenIdConnectConfig. Without Computed,
				// an imported or refreshed API would show a permanent
				// difference for a configuration that never declares the
				// block. Switching auth_type away from APPOPENID clears the
				// settings on the gateway.
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"open_id_api_type": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"id_token_param_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"public_key_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"public_key": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},

			"error_code_samples": {
				Type:             schema.TypeSet,
				Optional:         true,
				DiffSuppressFunc: apiGatewayErrorCodeSamplesDiffSuppress,
				Set: func(v interface{}) int {
					m := v.(map[string]interface{})
					// Assert safely: the Read-side converter only writes keys it
					// finds in the response, so code/message may be missing.
					code, _ := m["code"].(string)
					message, _ := m["message"].(string)
					// Length-prefix the identity fields so the encoding is
					// injective: plain "-" concatenation makes ("A-B", "C")
					// and ("A", "B-C") collide, silently dropping one sample
					// from the set. Entries with identical code+message still
					// dedupe, which matches how the API identifies a sample.
					return schema.HashString(fmt.Sprintf("%d:%d:%s%s", len(code), len(message), code, message))
				},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"code": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"message": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"model": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},

			"backend_name": {
				Type:     schema.TypeString,
				Computed: true,
			},

			"deployed_infos": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"stage_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"effective_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"deployed_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},

			"service_parameters": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"service_parameter_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"location": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"parameter_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},

			"service_parameters_map": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"request_parameter_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_parameter_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},

			"result_descriptions": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"result_description_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"mandatory": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"has_child": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"key": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"pid": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func ResourceApiCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	request, err := buildAliyunApiArgs(d, meta)
	request.RegionId = client.RegionId
	if err != nil {
		return errs.WrapError(err)
	}

	raw, err := client.WithCloudApiClient(func(cloudApiClient *cloudapi.Client) (interface{}, error) {
		return cloudApiClient.CreateApi(request)
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_apigateway_api", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	response, _ := raw.(*cloudapi.CreateApiResponse)

	d.SetId(fmt.Sprintf("%s%s%s", request.GroupId, COLON_SEPARATED, response.ApiId))

	if l, ok := d.GetOk("stage_names"); ok {
		err = updateApiStages(d, l.(*schema.Set), meta)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	return ResourceApiRead(d, meta)
}

func ResourceApiRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudApiService := CloudApiService{client}
	apiGatewayServiceV2 := ApiGatewayServiceV2{client}
	objectRaw, err := apiGatewayServiceV2.DescribeApiGatewayApi(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_api_gateway_api DescribeApiGatewayApi Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	stageNames, err := getStageNameList(d, cloudApiService)
	if err != nil {
		if !errs.NotFoundError(err) {
			return errs.WrapError(err)
		}
	}
	if err := d.Set("stage_names", stageNames); err != nil {
		return errs.WrapError(err)
	}

	d.Set("api_id", objectRaw["ApiId"])
	d.Set("group_id", objectRaw["GroupId"])
	d.Set("name", objectRaw["ApiName"])
	d.Set("description", objectRaw["Description"])
	d.Set("auth_type", objectRaw["AuthType"])
	d.Set("app_code_auth_type", objectRaw["AppCodeAuthType"])
	d.Set("force_nonce_check", objectRaw["ForceNonceCheck"])
	d.Set("visibility", objectRaw["Visibility"])
	d.Set("allow_signature_method", objectRaw["AllowSignatureMethod"])
	d.Set("result_type", objectRaw["ResultType"])
	d.Set("result_sample", objectRaw["ResultSample"])
	d.Set("fail_result_sample", objectRaw["FailResultSample"])
	d.Set("result_body_model", objectRaw["ResultBodyModel"])
	d.Set("web_socket_api_type", objectRaw["WebSocketApiType"])
	if v, ok := objectRaw["DisableInternet"].(bool); ok {
		d.Set("disable_internet", v)
	}

	if err := d.Set("open_id_connect_config", convertApiGatewayApiOpenIdConnectConfigResponse(objectRaw["OpenIdConnectConfig"])); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("error_code_samples", convertApiGatewayApiErrorCodeSamplesResponse(objectRaw["ErrorCodeSamples"])); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("deployed_infos", convertApiGatewayApiDeployedInfosResponse(objectRaw["DeployedInfos"])); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("service_parameters", convertApiGatewayApiServiceParametersResponse(objectRaw["ServiceParameters"])); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("service_parameters_map", convertApiGatewayApiServiceParametersMapResponse(objectRaw["ServiceParametersMap"])); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("result_descriptions", convertApiGatewayApiResultDescriptionsResponse(objectRaw["ResultDescriptions"])); err != nil {
		return errs.WrapError(err)
	}

	v := convertApiGatewayApiRequestConfigResponse(objectRaw["RequestConfig"])
	// Verified gateway behavior: DescribeApi ignores the postBodyDescription sent
	// by CreateApi/ModifyApi and always returns it as an empty string, so keep
	// the configured value in the state instead of reporting a difference.
	if v["post_body_description"] == nil || v["post_body_description"] == "" {
		if existing, ok := d.Get("request_config").([]interface{}); ok && len(existing) > 0 {
			if cfg, ok := existing[0].(map[string]interface{}); ok {
				if s, ok := cfg["post_body_description"].(string); ok && s != "" {
					v["post_body_description"] = s
				}
			}
		}
	}
	if err := d.Set("request_config", []map[string]interface{}{v}); err != nil {
		return errs.WrapError(err)
	}

	serviceConfig, ok := objectRaw["ServiceConfig"].(map[string]interface{})
	if !ok {
		return errs.WrapError(errs.Error("ApiGateway resource Api service_config is not valid."))
	}
	if mock, ok := serviceConfig["Mock"]; ok && mock == "TRUE" {
		d.Set("service_type", "MOCK")
		v := convertApiGatewayApiServiceConfigMockServiceConfigResponse(serviceConfig)
		if err := d.Set("mock_service_config", []map[string]interface{}{v}); err != nil {
			return errs.WrapError(err)
		}
	} else if vpcEnable, ok := serviceConfig["ServiceVpcEnable"]; ok && vpcEnable == "TRUE" {
		d.Set("service_type", "HTTP-VPC")
		v := convertApiGatewayApiServiceConfigVpcServiceConfigResponse(serviceConfig)
		if err := d.Set("http_vpc_service_config", []map[string]interface{}{v}); err != nil {
			return errs.WrapError(err)
		}
	} else if serviceProtocol, ok := serviceConfig["ServiceProtocol"]; ok && serviceProtocol == "FunctionCompute" {
		d.Set("service_type", "FunctionCompute")
		v := convertApiGatewayApiServiceConfigFcServiceConfigResponse(serviceConfig)
		if err := d.Set("fc_service_config", []map[string]interface{}{v}); err != nil {
			return errs.WrapError(err)
		}
	} else {
		d.Set("service_type", "HTTP")
		v := convertApiGatewayApiServiceConfigHttpServiceConfigResponse(serviceConfig)
		if err := d.Set("http_service_config", []map[string]interface{}{v}); err != nil {
			return errs.WrapError(err)
		}
	}

	d.Set("request_parameters", convertApiGatewayApiRequestParamsResponse(objectRaw))

	d.Set("constant_parameters", convertApiGatewayApiConstantParamsResponse(objectRaw["ConstantParameters"]))

	d.Set("system_parameters", convertApiGatewayApiSystemParamsResponse(objectRaw["SystemParameters"]))

	// The gateway stops returning BackendConfig once the backend is unbound.
	// With the binding enabled, zero backend_id to expose the drift. With the
	// binding disabled, keep the declared id in the state so a configuration
	// that disables the binding converges instead of re-planning the zeroed
	// id forever; the id is never sent while the binding is disabled, so the
	// retained value stays inert.
	backendId, backendName := "", ""
	if backendConfig, ok := objectRaw["BackendConfig"].(map[string]interface{}); ok {
		if v, ok := backendConfig["BackendId"].(string); ok {
			backendId = v
		}
		if v, ok := backendConfig["BackendName"].(string); ok {
			backendName = v
		}
	}
	if backendId == "" && !d.Get("backend_enabled").(bool) {
		if existing := d.Get("backend_id").(string); existing != "" {
			backendId = existing
		}
	}
	d.Set("backend_id", backendId)
	d.Set("backend_name", backendName)
	if v, ok := objectRaw["BackendEnable"]; ok {
		d.Set("backend_enabled", v)
	}

	if disableInternet, ok := objectRaw["DisableInternet"]; ok {
		d.Set("disable_internet", disableInternet)
	}

	return nil
}

func ResourceApiUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	request := cloudapi.CreateModifyApiRequest()
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	request.ApiId = parts[1]
	request.GroupId = parts[0]
	update := false

	// A value that is unknown during planning skips the CustomizeDiff check and
	// is resolved only at apply, which does not rerun CustomizeDiff. Repeat the
	// first-write-wins guard on the resolved configuration before any write.
	oldSystemParameters, _ := d.GetChange("system_parameters")
	if err := validateApiGatewaySystemParameterFields(d.GetRawConfig(), oldSystemParameters); err != nil {
		return errs.WrapError(err)
	}
	if err := validateApiGatewayOpenIdConnectConfigData(d); err != nil {
		return errs.WrapError(err)
	}

	d.Partial(true)

	if d.HasChanges("name", "description", "auth_type", "app_code_auth_type", "visibility", "allow_signature_method", "result_type", "result_sample", "fail_result_sample", "web_socket_api_type", "disable_internet", "open_id_connect_config", "error_code_samples") {
		update = true
	}
	request.ApiName = d.Get("name").(string)
	request.Description = d.Get("description").(string)
	request.AuthType = d.Get("auth_type").(string)

	if d.HasChange("app_code_auth_type") || d.Get("auth_type").(string) == "APP" {
		if v, exist := d.GetOk("app_code_auth_type"); exist {
			request.AppCodeAuthType = v.(string)
		}
	}

	if d.HasChange("force_nonce_check") {
		update = true
	}
	if v, exist := d.GetOk("force_nonce_check"); exist {
		request.ForceNonceCheck = requests.Boolean(strconv.FormatBool(v.(bool)))
	}

	var paramErr error
	var paramConfig string
	if d.HasChange("request_config") {
		update = true
	}
	paramConfig, paramErr = requestConfigToJsonStr(d.Get("request_config").([]interface{}))
	if paramErr != nil {
		return paramErr
	}
	request.RequestConfig = paramConfig

	if d.HasChanges("service_type", "http_service_config", "http_vpc_service_config", "mock_service_config", "fc_service_config", "backend_id", "backend_enabled") {
		update = true
	}
	serviceConfig, err := serviceConfigToJsonStr(d)
	if err != nil {
		return errs.WrapError(err)
	}
	request.ServiceConfig = serviceConfig

	if d.HasChanges("request_parameters", "constant_parameters", "system_parameters") {
		update = true
	}
	if apiGatewaySystemParametersRemoved(d) {
		if err := d.Set("system_parameters", []interface{}{}); err != nil {
			return errs.WrapError(err)
		}
		update = true
	}
	rps, sps, spm, err := setParameters(d)
	if err != nil {
		return errs.WrapError(err)
	}
	request.RequestParameters = string(rps)
	request.ServiceParameters = string(sps)
	request.ServiceParametersMap = string(spm)

	if update {
		request.ResultType = stringOrDefault(d, "result_type", ResultType)
		request.Visibility = stringOrDefault(d, "visibility", Visibility)
		request.AllowSignatureMethod = stringOrDefault(d, "allow_signature_method", AllowSignatureMethod)
		request.WebSocketApiType = stringOrDefault(d, "web_socket_api_type", WebSocketApiType)
		// Send these fields unconditionally: d.GetOk would silently skip empty
		// values, so removing them from the configuration could never clear the
		// remote settings and the resource would keep drifting.
		request.ResultSample = d.Get("result_sample").(string)
		if request.ResultSample == "" {
			request.QueryParams["ResultSample"] = ""
		}
		request.FailResultSample = d.Get("fail_result_sample").(string)
		if request.FailResultSample == "" {
			// The SDK drops empty request fields in addParam, so the cleared
			// sample would never reach ModifyApi and the remote value would
			// keep drifting. Route the explicit clear through the query
			// string, which the SDK transmits and signs verbatim (same
			// channel as BackendEnable below).
			request.QueryParams["FailResultSample"] = ""
		}
		if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("disable_internet"), cty.Bool); err != nil {
			return err
		} else if !v.IsNull() && v.IsKnown() {
			request.DisableInternet = requests.Boolean(strconv.FormatBool(v.True()))
		}
		openIdConnectConfig, err := openIdConnectConfigToJsonStr(d.Get("open_id_connect_config").([]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		// The gateway rejects an empty OpenID Connect configuration with
		// InvalidOpenIdApiType and rejects an APPOPENID ModifyApi without
		// OpenIdConnectConfig (MissingOpenIdConnectConfig), so an omitted
		// block keeps its state value and is resent for APPOPENID APIs.
		if openIdConnectConfig != "" {
			if declared, known := apiGatewayOpenIdConnectConfigRawDeclared(d); declared || !known || d.Get("auth_type").(string) == "APPOPENID" {
				request.OpenIdConnectConfig = openIdConnectConfig
			}
		}
		errorCodeSamples, err := errorCodeSamplesToJsonStr(d.Get("error_code_samples").(*schema.Set))
		if err != nil {
			return errs.WrapError(err)
		}
		if errorCodeSamples == "" {
			// Likewise, an empty set must be sent as an explicit empty array.
			errorCodeSamples = "[]"
		}
		request.ErrorCodeSamples = errorCodeSamples

		backendEnabled := d.Get("backend_enabled").(bool)
		request.QueryParams["BackendEnable"] = strconv.FormatBool(backendEnabled)
		if backendEnabled {
			if v, ok := d.GetOk("backend_id"); ok && v.(string) != "" {
				request.QueryParams["BackendId"] = v.(string)
			}
		}

		raw, err := client.WithCloudApiClient(func(cloudApiClient *cloudapi.Client) (interface{}, error) {
			return cloudApiClient.ModifyApi(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	}

	if update || d.HasChange("stage_names") {
		stageNames := d.Get("stage_names").(*schema.Set)
		err = updateApiStages(d, stageNames, meta)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	d.Partial(false)

	return ResourceApiRead(d, meta)
}

func ResourceApiDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudApiService := CloudApiService{client}
	request := cloudapi.CreateDeleteApiRequest()
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	request.ApiId = parts[1]
	request.GroupId = parts[0]

	if v, ok := d.GetOk("stage_names"); ok {
		for _, sn := range v.(*schema.Set).List() {
			stageName := sn.(string)
			err = retry.Retry(5*time.Minute, func() *retry.RetryError {
				err := cloudApiService.AbolishApi(d.Id(), stageName)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"ConcurrencyLockTimeout"}) {
						time.Sleep(3 * time.Second)
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			if err != nil {
				return errs.WrapError(err)
			}
			_, err = cloudApiService.DescribeDeployedApi(d.Id(), stageName)
			if err != nil {
				if !errs.NotFoundError(err) {
					return errs.WrapError(err)
				}
			}
		}
	}

	raw, err := client.WithCloudApiClient(func(cloudApiClient *cloudapi.Client) (interface{}, error) {
		return cloudApiClient.DeleteApi(request)
	})

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"NotFoundApi"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
	return errs.WrapError(cloudApiService.WaitForApiGatewayApi(d.Id(), Deleted, DefaultTimeout))
}

func buildAliyunApiArgs(d *schema.ResourceData, meta interface{}) (*cloudapi.CreateApiRequest, error) {

	request := cloudapi.CreateCreateApiRequest()
	if err := validateApiGatewayOpenIdConnectConfigData(d); err != nil {
		return request, errs.WrapError(err)
	}
	request.GroupId = d.Get("group_id").(string)
	request.Description = d.Get("description").(string)
	request.ApiName = d.Get("name").(string)
	request.AuthType = d.Get("auth_type").(string)
	if v, exist := d.GetOk("app_code_auth_type"); exist {
		request.AppCodeAuthType = v.(string)
	}
	if v, exist := d.GetOk("force_nonce_check"); exist {
		request.ForceNonceCheck = requests.Boolean(strconv.FormatBool(v.(bool)))
	}
	requestConfig, err := requestConfigToJsonStr(d.Get("request_config").([]interface{}))
	if err != nil {
		return request, errs.WrapError(err)
	}
	request.RequestConfig = requestConfig

	serviceConfig, err := serviceConfigToJsonStr(d)
	if err != nil {
		return request, errs.WrapError(err)
	}
	request.ServiceConfig = serviceConfig

	rps, sps, spm, err := setParameters(d)
	if err != nil {
		return request, errs.WrapError(err)
	}

	request.RequestParameters = string(rps)
	request.ServiceParameters = string(sps)
	request.ServiceParametersMap = string(spm)

	request.ResultType = stringOrDefault(d, "result_type", ResultType)
	request.Visibility = stringOrDefault(d, "visibility", Visibility)
	request.AllowSignatureMethod = stringOrDefault(d, "allow_signature_method", AllowSignatureMethod)
	request.WebSocketApiType = stringOrDefault(d, "web_socket_api_type", WebSocketApiType)
	if v, ok := d.GetOk("result_sample"); ok {
		request.ResultSample = v.(string)
	}
	if v, ok := d.GetOk("fail_result_sample"); ok {
		request.FailResultSample = v.(string)
	}
	if v, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("disable_internet"), cty.Bool); err != nil {
		return request, errs.WrapError(err)
	} else if !v.IsNull() && v.IsKnown() {
		request.DisableInternet = requests.Boolean(strconv.FormatBool(v.True()))
	}
	if v, ok := d.GetOk("open_id_connect_config"); ok {
		openIdConnectConfig, err := openIdConnectConfigToJsonStr(v.([]interface{}))
		if err != nil {
			return request, errs.WrapError(err)
		}
		if openIdConnectConfig != "" {
			request.OpenIdConnectConfig = openIdConnectConfig
		}
	}
	if v, ok := d.GetOk("error_code_samples"); ok {
		errorCodeSamples, err := errorCodeSamplesToJsonStr(v.(*schema.Set))
		if err != nil {
			return request, errs.WrapError(err)
		}
		request.ErrorCodeSamples = errorCodeSamples
	}

	backendEnabled := d.Get("backend_enabled").(bool)
	request.QueryParams["BackendEnable"] = strconv.FormatBool(backendEnabled)
	if backendEnabled {
		if v, ok := d.GetOk("backend_id"); ok && v.(string) != "" {
			request.QueryParams["BackendId"] = v.(string)
		}
	}

	return request, errs.WrapError(err)
}

func requestConfigToJsonStr(l []interface{}) (string, error) {
	config := l[0].(map[string]interface{})

	var requestConfig ApiGatewayRequestConfig
	requestConfig.Protocol = config["protocol"].(string)
	requestConfig.Path = config["path"].(string)
	requestConfig.Method = config["method"].(string)
	requestConfig.Mode = config["mode"].(string)

	if v, ok := config["body_format"]; ok {
		requestConfig.BodyFormat = v.(string)
	}
	if v, ok := config["post_body_description"]; ok {
		requestConfig.PostBodyDescription = v.(string)
	}
	if v, ok := config["body_model"]; ok {
		requestConfig.BodyModel = v.(string)
	}
	configStr, err := json.Marshal(requestConfig)

	return string(configStr), errs.WrapError(err)
}

func stringOrDefault(d *schema.ResourceData, key, defaultValue string) string {
	if v, ok := d.GetOk(key); ok && v.(string) != "" {
		return v.(string)
	}
	return defaultValue
}

// apiGatewaySampleDiffSuppress distinguishes an attribute the configuration
// leaves undeclared from one explicitly set to "": only the latter is a
// request to clear the remote sample. k is the root attribute name.
func apiGatewaySampleDiffSuppress(k, old, new string, d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return false
	}
	attr := rawConfig.GetAttr(k)
	return attr.IsNull()
}

// apiGatewayErrorCodeSamplesDiffSuppress suppresses the whole set subtree when
// the configuration leaves error_code_samples unmanaged, keeping the remote
// samples instead of clearing them: an absent block (null) and a known-empty
// collection both mean "keep the remote samples", while an unknown set keeps
// its diff so the resolved samples reach the request.
func apiGatewayErrorCodeSamplesDiffSuppress(k, old, new string, d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return false
	}
	attr := rawConfig.GetAttr("error_code_samples")
	if attr.IsNull() {
		return true
	}
	// A set with a pending element is unknown, not unmanaged: suppressing it
	// would drop the configured sample before the value resolves at apply.
	if !attr.IsKnown() {
		return false
	}
	return attr.Type().IsSetType() && len(attr.AsValueSet().Values()) == 0
}

func customizeDiffApiResource(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if err := normalizeApiGatewaySystemParameters(d); err != nil {
		return err
	}
	if err := normalizeApiGatewayOpenIdConnectConfig(d); err != nil {
		return err
	}
	return validateApiGatewayOpenIdConnectConfig(d)
}

func apiGatewaySystemParameterIdentity(name, nameService, in string) string {
	return fmt.Sprintf("%d:%d:%d:%s|%s|%s", len(name), len(nameService), len(in), name, nameService, in)
}

func apiGatewaySystemParametersRemoved(d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return false
	}
	rawSet := rawConfig.GetAttr("system_parameters")
	if !rawSet.IsKnown() {
		return false
	}
	if !rawSet.IsNull() && rawSet.LengthInt() > 0 {
		return false
	}
	oldRaw, _ := d.GetChange("system_parameters")
	return len(apiGatewaySystemParameterElements(oldRaw)) > 0
}

func apiGatewaySystemParameterElements(raw interface{}) map[string]map[string]interface{} {
	elements := map[string]map[string]interface{}{}
	switch v := raw.(type) {
	case *schema.Set:
		return apiGatewaySystemParameterElements(v.List())
	case []interface{}:
		for _, item := range v {
			elem, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			name, _ := elem["name"].(string)
			nameService, _ := elem["name_service"].(string)
			in, _ := elem["in"].(string)
			elements[apiGatewaySystemParameterIdentity(name, nameService, in)] = elem
		}
	}
	return elements
}

func apiGatewaySystemParameterFieldError(name, field, oldValue string) error {
	if field == "demo_value" {
		return fmt.Errorf("system_parameters %q: demo_value is write-once in API Gateway: the first stored non-empty value %q is kept and later changes are ignored by ModifyApi; set demo_value to %q or remove it from the configuration to keep the stored value", name, oldValue, oldValue)
	}
	return fmt.Errorf("system_parameters %q: API Gateway assigns the built-in description %q to predefined system parameters and replaces custom values; set description to %q or remove it from the configuration to keep the stored value", name, oldValue, oldValue)
}

func validateApiGatewaySystemParameterFields(rawConfig cty.Value, oldRaw interface{}) error {
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	rawSet := rawConfig.GetAttr("system_parameters")
	if rawSet.IsNull() || !rawSet.IsKnown() {
		return nil
	}
	oldElements := apiGatewaySystemParameterElements(oldRaw)
	for _, elem := range rawSet.AsValueSlice() {
		if elem.IsNull() || !elem.IsKnown() {
			continue
		}
		nameVal := elem.GetAttr("name")
		nameServiceVal := elem.GetAttr("name_service")
		inVal := elem.GetAttr("in")
		if nameVal.IsNull() || nameServiceVal.IsNull() || inVal.IsNull() || !nameVal.IsKnown() || !nameServiceVal.IsKnown() || !inVal.IsKnown() {
			continue
		}
		name := nameVal.AsString()
		old := oldElements[apiGatewaySystemParameterIdentity(name, nameServiceVal.AsString(), inVal.AsString())]
		for _, field := range []string{"demo_value", "description"} {
			value := elem.GetAttr(field)
			if value.IsNull() || !value.IsKnown() {
				continue
			}
			if oldValue, ok := old[field].(string); ok && oldValue != "" && oldValue != value.AsString() {
				return apiGatewaySystemParameterFieldError(name, field, oldValue)
			}
		}
	}
	return nil
}

func normalizeApiGatewaySystemParameters(d *schema.ResourceDiff) error {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	rawSet := rawConfig.GetAttr("system_parameters")
	if !rawSet.IsKnown() {
		// The set hash depends on every element attribute, so an element with
		// an unknown value makes the whole set unknown. Mark it computed so
		// the resolved apply values (including stored defaults for omitted
		// fields) stay consistent with the plan.
		return d.SetNewComputed("system_parameters")
	}
	oldRaw, _ := d.GetChange("system_parameters")
	oldElements := apiGatewaySystemParameterElements(oldRaw)
	if !rawSet.IsWhollyKnown() {
		if err := validateApiGatewaySystemParameterFields(rawConfig, oldRaw); err != nil {
			return err
		}
		// An element carrying an unknown value makes the set hash unknown, and
		// emitted omitted fields would otherwise plan as empty while apply reads
		// the stored defaults. Mark the whole set computed for this plan.
		return d.SetNewComputed("system_parameters")
	}
	if rawSet.IsNull() || rawSet.LengthInt() == 0 {
		if len(oldElements) == 0 {
			return nil
		}
		return d.SetNew("system_parameters", []interface{}{})
	}
	planned := make([]interface{}, 0, rawSet.LengthInt())
	for _, elem := range rawSet.AsValueSlice() {
		if elem.IsNull() {
			continue
		}
		nameVal := elem.GetAttr("name")
		nameServiceVal := elem.GetAttr("name_service")
		inVal := elem.GetAttr("in")
		if nameVal.IsNull() || nameServiceVal.IsNull() || inVal.IsNull() {
			return nil
		}
		name := nameVal.AsString()
		nameService := nameServiceVal.AsString()
		in := inVal.AsString()
		old := oldElements[apiGatewaySystemParameterIdentity(name, nameService, in)]
		plannedElem := map[string]interface{}{
			"name":         name,
			"name_service": nameService,
			"in":           in,
		}
		for _, field := range []string{"demo_value", "description"} {
			value := elem.GetAttr(field)
			if value.IsNull() {
				if oldValue, ok := old[field].(string); ok {
					plannedElem[field] = oldValue
				} else {
					plannedElem[field] = ""
				}
				continue
			}
			newValue := value.AsString()
			if oldValue, ok := old[field].(string); ok && oldValue != "" && oldValue != newValue {
				return apiGatewaySystemParameterFieldError(name, field, oldValue)
			}
			plannedElem[field] = newValue
		}
		planned = append(planned, plannedElem)
	}
	return d.SetNew("system_parameters", planned)
}

func apiGatewayOpenIdConnectConfigDeclared(rawConfig cty.Value) (declared bool, known bool) {
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return false, false
	}
	block := rawConfig.GetAttr("open_id_connect_config")
	if block.IsNull() {
		return false, true
	}
	if !block.IsKnown() {
		return false, false
	}
	if block.LengthInt() == 0 {
		return false, true
	}
	elem := block.AsValueSlice()[0]
	if elem.IsNull() {
		return false, true
	}
	if !elem.IsKnown() {
		return false, false
	}
	for _, name := range []string{"open_id_api_type", "id_token_param_name", "public_key_id", "public_key"} {
		value := elem.GetAttr(name)
		if value.IsNull() {
			continue
		}
		if !value.IsKnown() {
			return true, true
		}
		if value.AsString() != "" {
			return true, true
		}
	}
	return false, true
}

func normalizeApiGatewayOpenIdConnectConfig(d *schema.ResourceDiff) error {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return nil
	}
	declared, known := apiGatewayOpenIdConnectConfigDeclared(rawConfig)
	if !known || declared {
		return nil
	}
	authType := rawConfig.GetAttr("auth_type")
	oldRaw, _ := d.GetChange("open_id_connect_config")
	oldList, ok := oldRaw.([]interface{})
	if !ok || len(oldList) == 0 || oldList[0] == nil {
		return nil
	}
	if !authType.IsKnown() {
		return d.SetNewComputed("open_id_connect_config")
	}
	effectiveAuthType := ""
	if !authType.IsNull() {
		effectiveAuthType = authType.AsString()
	} else {
		effectiveAuthType = d.Get("auth_type").(string)
	}
	if effectiveAuthType == "APPOPENID" {
		return d.SetNew("open_id_connect_config", oldList)
	}
	return d.SetNew("open_id_connect_config", []interface{}{})
}

func validateApiGatewayOpenIdConnectConfig(d *schema.ResourceDiff) error {
	rawConfig := d.GetRawConfig()
	declared, known := apiGatewayOpenIdConnectConfigDeclared(rawConfig)
	if !known || !declared {
		return nil
	}
	authType := rawConfig.GetAttr("auth_type")
	if authType.IsNull() || !authType.IsKnown() {
		return nil
	}
	if authType.AsString() != "APPOPENID" {
		return fmt.Errorf("open_id_connect_config can only be declared when auth_type is APPOPENID, got %q", authType.AsString())
	}
	return nil
}

func apiGatewayOpenIdConnectConfigRawDeclared(d *schema.ResourceData) (declared bool, known bool) {
	return apiGatewayOpenIdConnectConfigDeclared(d.GetRawConfig())
}

// validateApiGatewayOpenIdConnectConfigData repeats the APPOPENID guard on the
// resolved apply-time configuration; values unknown during planning skip the
// CustomizeDiff check and are not revalidated there.
func validateApiGatewayOpenIdConnectConfigData(d *schema.ResourceData) error {
	rawConfig := d.GetRawConfig()
	declared, known := apiGatewayOpenIdConnectConfigDeclared(rawConfig)
	if !known || !declared {
		return nil
	}
	authType := rawConfig.GetAttr("auth_type")
	if authType.IsNull() || !authType.IsKnown() {
		return nil
	}
	if authType.AsString() != "APPOPENID" {
		return fmt.Errorf("open_id_connect_config can only be declared when auth_type is APPOPENID, got %q", authType.AsString())
	}
	return nil
}

func openIdConnectConfigToJsonStr(l []interface{}) (string, error) {
	if len(l) == 0 || l[0] == nil {
		return "", nil
	}
	config := l[0].(map[string]interface{})
	var openIdConnectConfig ApiGatewayOpenIdConnectConfig
	openIdConnectConfig.OpenIdApiType = config["open_id_api_type"].(string)
	openIdConnectConfig.IdTokenParamName = config["id_token_param_name"].(string)
	openIdConnectConfig.PublicKeyId = config["public_key_id"].(string)
	openIdConnectConfig.PublicKey = config["public_key"].(string)
	if openIdConnectConfig.OpenIdApiType == "" && openIdConnectConfig.IdTokenParamName == "" &&
		openIdConnectConfig.PublicKeyId == "" && openIdConnectConfig.PublicKey == "" {
		// An all-empty block is treated as undeclared: the gateway rejects
		// an OpenIdApiType-less payload with InvalidOpenIdApiType.
		return "", nil
	}
	configStr, err := json.Marshal(openIdConnectConfig)

	return string(configStr), errs.WrapError(err)
}

func errorCodeSamplesToJsonStr(s *schema.Set) (string, error) {
	if s == nil || s.Len() == 0 {
		return "", nil
	}
	errorCodeSamples := make([]ApiGatewayErrorCodeSample, 0)
	for _, element := range s.List() {
		sample := element.(map[string]interface{})
		code, _ := sample["code"].(string)
		message, _ := sample["message"].(string)
		// Echo the read-only description and model back on update, so the
		// samples payload stays idempotent instead of dropping them.
		description, _ := sample["description"].(string)
		model, _ := sample["model"].(string)
		errorCodeSamples = append(errorCodeSamples, ApiGatewayErrorCodeSample{
			Code:        code,
			Message:     message,
			Description: description,
			Model:       model,
		})
	}
	configStr, err := json.Marshal(errorCodeSamples)

	return string(configStr), errs.WrapError(err)
}

func getHttpServiceConfig(d *schema.ResourceData) ([]byte, error) {
	var serviceConfig ApiGatewayServiceConfig
	var l []interface{}

	v, ok := d.GetOk("http_service_config")
	if !ok {
		return []byte{}, fmt.Errorf("Creating apigatway api error: http_service_config is null")
	}
	l = v.([]interface{})

	config := l[0].(map[string]interface{})
	serviceConfig.Protocol = "HTTP"
	serviceConfig.Address = config["address"].(string)
	serviceConfig.Path = config["path"].(string)
	serviceConfig.Method = config["method"].(string)
	serviceConfig.Timeout = config["timeout"].(int)
	serviceConfig.MockEnable = "FALSE"
	serviceConfig.VpcEnable = "FALSE"
	serviceConfig.ContentTypeCategory = "CLIENT"
	if v, ok := config["aone_name"]; ok {
		serviceConfig.AoneName = v.(string)
	}
	if v, ok := config["content_type_category"]; ok {
		serviceConfig.ContentTypeCategory = v.(string)
	}
	if v, ok := config["content_type_value"]; ok {
		serviceConfig.ContentTypeValue = v.(string)
	}
	configStr, err := json.Marshal(serviceConfig)

	return configStr, errs.WrapError(err)
}

func getHttpVpcServiceConfig(d *schema.ResourceData) ([]byte, error) {
	var serviceConfig ApiGatewayServiceConfig
	var l []interface{}

	v, ok := d.GetOk("http_vpc_service_config")
	if !ok {
		return []byte{}, errs.WrapError(errs.Error("Creating apigatway api error: http_vpc_service_config is null"))
	}
	l = v.([]interface{})

	config := l[0].(map[string]interface{})
	serviceConfig.Protocol = "HTTP"
	serviceConfig.VpcConfig.Name = config["name"].(string)
	serviceConfig.Path = config["path"].(string)
	serviceConfig.Method = config["method"].(string)
	serviceConfig.Timeout = config["timeout"].(int)
	serviceConfig.VpcEnable = "TRUE"
	serviceConfig.MockEnable = "FALSE"
	serviceConfig.ContentTypeCategory = "CLIENT"
	if v, ok := config["aone_name"]; ok {
		serviceConfig.AoneName = v.(string)
	}
	if v, ok := config["vpc_scheme"]; ok {
		serviceConfig.VpcConfig.VpcScheme = v.(string)
	}
	if v, ok := config["content_type_category"]; ok {
		serviceConfig.ContentTypeCategory = v.(string)
	}
	if v, ok := config["content_type_value"]; ok {
		serviceConfig.ContentTypeValue = v.(string)
	}
	configStr, err := json.Marshal(serviceConfig)

	return configStr, errs.WrapError(err)
}

func getFcServiceConfig(d *schema.ResourceData) ([]byte, error) {
	var serviceConfig ApiGatewayServiceConfig
	var l []interface{}

	v, ok := d.GetOk("fc_service_config")
	if !ok {
		return []byte{}, errs.WrapError(errs.Error("Creating apigatway api error: fc_service_config is null"))
	}
	l = v.([]interface{})

	config := l[0].(map[string]interface{})
	serviceConfig.Protocol = "FunctionCompute"
	serviceConfig.FcConfig.FunctionVersion = config["function_version"].(string)
	serviceConfig.FcConfig.FunctionType = config["function_type"].(string)
	serviceConfig.FcConfig.FunctionBaseUrl = config["function_base_url"].(string)
	serviceConfig.FcConfig.Path = config["path"].(string)
	serviceConfig.FcConfig.Method = config["method"].(string)
	serviceConfig.FcConfig.OnlyBusinessPath = config["only_business_path"].(bool)
	serviceConfig.FcConfig.Qualifier = config["qualifier"].(string)
	serviceConfig.FcConfig.Region = config["region"].(string)
	serviceConfig.FcConfig.FunctionName = config["function_name"].(string)
	serviceConfig.FcConfig.ServiceName = config["service_name"].(string)
	serviceConfig.FcConfig.Arn = config["arn_role"].(string)
	serviceConfig.Timeout = config["timeout"].(int)
	serviceConfig.VpcEnable = "FALSE"
	serviceConfig.MockEnable = "FALSE"
	serviceConfig.ContentTypeCategory = "CLIENT"

	serviceConfig.FcConfig.ContentTypeCategory = config["content_type_category"].(string)
	contentTypeValue := config["content_type_value"].(string)
	if !strings.EqualFold(serviceConfig.FcConfig.ContentTypeCategory, "CLIENT") {
		serviceConfig.FcConfig.ContentTypeValue = contentTypeValue
	}

	if v, ok := config["aone_name"]; ok {
		serviceConfig.AoneName = v.(string)
	}
	configStr, err := json.Marshal(serviceConfig)

	return configStr, errs.WrapError(err)
}

func getMockServiceConfig(d *schema.ResourceData) ([]byte, error) {
	var serviceConfig ApiGatewayServiceConfig
	var l []interface{}

	v, ok := d.GetOk("mock_service_config")
	if !ok {
		return []byte{}, errs.WrapError(errs.Error("Creating apigatway api error: mock_service_config is null"))
	}
	l = v.([]interface{})

	config := l[0].(map[string]interface{})
	serviceConfig.Protocol = "HTTP"
	serviceConfig.Method = "GET"
	serviceConfig.MockResult = config["result"].(string)
	serviceConfig.MockEnable = "TRUE"
	serviceConfig.VpcEnable = "FALSE"
	serviceConfig.Timeout = ApigatewayDefaultTimeout
	serviceConfig.Address = ApigatewayDefaultAddress
	if v, ok := config["aone_name"]; ok {
		serviceConfig.AoneName = v.(string)
	}
	configStr, err := json.Marshal(serviceConfig)

	return configStr, errs.WrapError(err)
}

func serviceConfigToJsonStr(d *schema.ResourceData) (string, error) {
	var err error
	var configStr []byte

	serviceType := d.Get("service_type").(string)

	switch serviceType {
	case "HTTP":
		configStr, err = getHttpServiceConfig(d)
		break
	case "HTTP-VPC":
		configStr, err = getHttpVpcServiceConfig(d)
		break
	case "FunctionCompute":
		configStr, err = getFcServiceConfig(d)
		break
	case "MOCK":
		configStr, err = getMockServiceConfig(d)
		break
	}
	if err != nil {
		return "", errs.WrapError(err)
	}
	return string(configStr), nil
}

func setParameters(d *schema.ResourceData) (rps []byte, sps []byte, spm []byte, err error) {
	requestParameters := make([]ApiGatewayRequestParam, 0)
	serviceParameters := make([]ApiGatewayServiceParam, 0)
	serviceParamMaps := make([]ApiGatewayParameterMap, 0)

	requestParameters, serviceParameters, serviceParamMaps = setRequestParameters(d, requestParameters, serviceParameters, serviceParamMaps)
	requestParameters, serviceParameters, serviceParamMaps = setConstantParameters(d, requestParameters, serviceParameters, serviceParamMaps)
	requestParameters, serviceParameters, serviceParamMaps = setSystemParameters(d, requestParameters, serviceParameters, serviceParamMaps)

	rps, err = json.Marshal(requestParameters)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	sps, err = json.Marshal(serviceParameters)
	if err != nil {
		err = errs.WrapError(err)
		return
	}
	spm, err = json.Marshal(serviceParamMaps)
	if err != nil {
		err = errs.WrapError(err)
		return
	}

	return rps, sps, spm, errs.WrapError(err)
}

func setSystemParameters(d *schema.ResourceData, requestParameters []ApiGatewayRequestParam, serviceParameters []ApiGatewayServiceParam, serviceParamMaps []ApiGatewayParameterMap) ([]ApiGatewayRequestParam, []ApiGatewayServiceParam, []ApiGatewayParameterMap) {
	if l, ok := d.GetOk("system_parameters"); ok {

		for _, element := range l.(*schema.Set).List() {
			var requestParam ApiGatewayRequestParam
			var serviceParam ApiGatewayServiceParam
			var serviceParamMap ApiGatewayParameterMap

			request := element.(map[string]interface{})
			nameRequest := request["name"].(string)
			nameService := request["name_service"].(string)
			in := request["in"].(string)

			requestParam.Name = nameRequest
			requestParam.ApiParameterName = nameRequest
			requestParam.In = in
			requestParam.Required = "REQUIRED"
			requestParam.Type = "String"
			if demoValue, ok := request["demo_value"]; ok {
				requestParam.DemoValue = demoValue.(string)
			}
			if description, ok := request["description"]; ok {
				requestParam.Description = description.(string)
			}
			requestParameters = append(requestParameters, requestParam)

			serviceParam.Type = "String"
			serviceParam.In = in
			serviceParam.Name = nameService
			serviceParam.Catalog = CatalogSystem
			serviceParam.DemoValue = requestParam.DemoValue
			serviceParam.Description = requestParam.Description
			serviceParameters = append(serviceParameters, serviceParam)

			serviceParamMap.RequestParamName = nameRequest
			serviceParamMap.ServiceParamName = nameService
			serviceParamMaps = append(serviceParamMaps, serviceParamMap)
		}
	}

	return requestParameters, serviceParameters, serviceParamMaps
}

func setConstantParameters(d *schema.ResourceData, requestParameters []ApiGatewayRequestParam, serviceParameters []ApiGatewayServiceParam, serviceParamMaps []ApiGatewayParameterMap) ([]ApiGatewayRequestParam, []ApiGatewayServiceParam, []ApiGatewayParameterMap) {
	if l, ok := d.GetOk("constant_parameters"); ok {

		for _, element := range l.(*schema.Set).List() {
			var requestParam ApiGatewayRequestParam
			var serviceParam ApiGatewayServiceParam
			var serviceParamMap ApiGatewayParameterMap

			request := element.(map[string]interface{})
			name := request["name"].(string)
			in := request["in"].(string)
			value := request["value"].(string)

			requestParam.Name = name
			requestParam.Required = "REQUIRED"
			requestParam.ApiParameterName = name
			requestParam.In = in
			requestParam.Type = "String"
			if description, ok := request["description"]; ok {
				requestParam.Description = description.(string)
			}
			requestParam.DefualtValue = value
			requestParameters = append(requestParameters, requestParam)

			serviceParam.In = in
			serviceParam.Name = name
			serviceParam.Catalog = CatalogConstant
			serviceParameters = append(serviceParameters, serviceParam)

			serviceParamMap.RequestParamName = name
			serviceParamMap.ServiceParamName = name
			serviceParamMaps = append(serviceParamMaps, serviceParamMap)
		}
	}

	return requestParameters, serviceParameters, serviceParamMaps
}

// requestParamBoundaries returns, per request parameter identity, whether each
// numeric boundary (min_value, max_value, max_length) is explicitly present
// in the raw configuration. The legacy SDK cannot distinguish an Optional
// TypeInt attribute left unset from one set to 0 — both read as the zero
// value — so only the null-ness in the raw configuration tells them apart.
// Set elements are keyed by name and location: parameters with the same name
// in different locations are distinct API parameters and must not share
// boundary presence. The set hash is not stable between the configuration
// and the state, so full-element matching is not possible.
func requestParamBoundaries(d *schema.ResourceData) map[string][3]bool {
	boundaries := map[string][3]bool{}
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() || !rawConfig.IsKnown() {
		return boundaries
	}
	set := rawConfig.GetAttr("request_parameters")
	if set.IsNull() || !set.IsKnown() {
		return boundaries
	}
	for it := set.ElementIterator(); it.Next(); {
		_, elem := it.Element()
		if elem.IsNull() || !elem.IsKnown() {
			continue
		}
		name := elem.GetAttr("name")
		if name.IsNull() || !name.IsKnown() {
			continue
		}
		in := elem.GetAttr("in")
		if in.IsNull() || !in.IsKnown() {
			continue
		}
		var present [3]bool
		for i, attr := range []string{"min_value", "max_value", "max_length"} {
			v := elem.GetAttr(attr)
			present[i] = !v.IsNull()
		}
		boundaries[name.AsString()+"\x00"+in.AsString()] = present
	}
	return boundaries
}

func setRequestParameters(d *schema.ResourceData, requestParameters []ApiGatewayRequestParam, serviceParameters []ApiGatewayServiceParam, serviceParamMaps []ApiGatewayParameterMap) ([]ApiGatewayRequestParam, []ApiGatewayServiceParam, []ApiGatewayParameterMap) {
	if l, ok := d.GetOk("request_parameters"); ok {
		boundaries := requestParamBoundaries(d)

		for _, element := range l.(*schema.Set).List() {
			var requestParam ApiGatewayRequestParam
			var serviceParam ApiGatewayServiceParam
			var serviceParamMap ApiGatewayParameterMap

			request := element.(map[string]interface{})
			nameRequest := request["name"].(string)
			paramType := request["type"].(string)
			required := request["required"].(string)
			in := request["in"].(string)

			inService := request["in_service"].(string)
			nameService := request["name_service"].(string)

			if description, ok := request["description"]; ok {
				requestParam.Description = description.(string)
			}
			if defaultValue, ok := request["default_value"]; ok {
				requestParam.DefualtValue = defaultValue.(string)
			}
			if demoValue, ok := request["demo_value"]; ok {
				requestParam.DemoValue = demoValue.(string)
			}
			if enumValue, ok := request["enum_value"]; ok {
				requestParam.EnumValue = enumValue.(string)
			}
			// Send a boundary only when the raw configuration sets it
			// explicitly. The state collapses an unset boundary and a
			// configured 0 into the same zero value, so keying off the
			// state would persist an unintended 0 on the API; 0 itself is
			// a valid bound and must reach the wire.
			if present, ok := boundaries[nameRequest+"\x00"+in]; ok {
				if present[0] {
					v := int64(request["min_value"].(int))
					requestParam.MinValue = &v
				}
				if present[1] {
					v := int64(request["max_value"].(int))
					requestParam.MaxValue = &v
				}
				if present[2] {
					v := int64(request["max_length"].(int))
					requestParam.MaxLength = &v
				}
			}

			requestParam.Name = nameRequest
			requestParam.Required = required
			requestParam.ApiParameterName = nameRequest
			requestParam.In = in
			requestParam.Type = paramType

			requestParameters = append(requestParameters, requestParam)

			serviceParam.Type = paramType
			serviceParam.In = inService
			serviceParam.Name = nameService
			serviceParam.Catalog = CatalogRequest
			serviceParameters = append(serviceParameters, serviceParam)

			serviceParamMap.RequestParamName = nameRequest
			serviceParamMap.ServiceParamName = nameService
			serviceParamMaps = append(serviceParamMaps, serviceParamMap)
		}
	}

	return requestParameters, serviceParameters, serviceParamMaps
}

func getStageNameList(d *schema.ResourceData, cloudApiService CloudApiService) ([]string, error) {
	var stageNames []string
	var checkList []string
	if v, ok := d.GetOk("stage_names"); ok {
		for _, sn := range v.(*schema.Set).List() {
			checkList = append(checkList, sn.(string))
		}
	} else {
		// Fallback for ImportState: no config available, check system stages
		checkList = ApiGatewayStageNames
	}
	for _, stageName := range checkList {
		_, err := cloudApiService.DescribeDeployedApi(d.Id(), stageName)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return nil, errs.WrapError(err)
		}
		stageNames = append(stageNames, stageName)
	}
	return stageNames, nil
}

func updateApiStages(d *schema.ResourceData, stageNames *schema.Set, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	cloudApiService := CloudApiService{client}

	// Deploy to all stages in the user's stage_names list
	for _, stageName := range stageNames.List() {
		err := cloudApiService.DeployedApi(d.Id(), stageName.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		_, err = cloudApiService.DescribeDeployedApi(d.Id(), stageName.(string))
		if err != nil {
			return errs.WrapError(err)
		}
	}

	// Abolish from old stages that are no longer in the new list
	o, _ := d.GetChange("stage_names")
	if oldSet, ok := o.(*schema.Set); ok {
		for _, stageName := range oldSet.Difference(stageNames).List() {
			err := cloudApiService.AbolishApi(d.Id(), stageName.(string))
			if err != nil {
				return errs.WrapError(err)
			}
		}
	}
	return nil
}

func convertApiGatewayApiRequestConfigResponse(source interface{}) map[string]interface{} {
	requestConfig := map[string]interface{}{}
	if source == nil {
		return requestConfig
	}
	requestConfigMap, ok := source.(map[string]interface{})
	if !ok {
		return requestConfig
	}

	requestConfig["protocol"] = requestConfigMap["RequestProtocol"]
	requestConfig["method"] = requestConfigMap["RequestHttpMethod"]
	requestConfig["path"] = requestConfigMap["RequestPath"]
	requestConfig["mode"] = requestConfigMap["RequestMode"]

	if bodyFormat, ok := requestConfigMap["BodyFormat"]; ok && bodyFormat != "" {
		requestConfig["body_format"] = bodyFormat
	}
	if postBodyDescription, ok := requestConfigMap["PostBodyDescription"]; ok && postBodyDescription != "" {
		requestConfig["post_body_description"] = postBodyDescription
	}
	// BodyModel is a TypeString attribute; guard against a non-string
	// payload so an unexpected object does not fail the whole Read.
	if bodyModel, ok := requestConfigMap["BodyModel"].(string); ok && bodyModel != "" {
		requestConfig["body_model"] = bodyModel
	}

	return requestConfig
}

func convertApiGatewayApiServiceConfigMockServiceConfigResponse(serviceConfig map[string]interface{}) map[string]interface{} {
	mockServiceConfig := map[string]interface{}{}
	if serviceConfig == nil {
		return mockServiceConfig
	}
	mockServiceConfig["result"] = serviceConfig["MockResult"]
	mockServiceConfig["aone_name"] = serviceConfig["AoneAppName"]

	return mockServiceConfig
}

func convertApiGatewayApiServiceConfigVpcServiceConfigResponse(serviceConfig map[string]interface{}) map[string]interface{} {
	vpcServiceConfig := map[string]interface{}{}
	if serviceConfig == nil {
		return vpcServiceConfig
	}

	vpcServiceConfig["path"] = serviceConfig["ServicePath"]
	vpcServiceConfig["method"] = serviceConfig["ServiceHttpMethod"]
	vpcServiceConfig["timeout"] = serviceConfig["ServiceTimeout"]
	vpcServiceConfig["aone_name"] = serviceConfig["AoneAppName"]
	vpcServiceConfig["content_type_category"] = serviceConfig["ContentTypeCatagory"]
	vpcServiceConfig["content_type_value"] = serviceConfig["ContentTypeValue"]

	if vpcConfig, ok := serviceConfig["VpcConfig"].(map[string]interface{}); ok {
		vpcServiceConfig["name"] = vpcConfig["Name"]
		vpcServiceConfig["vpc_scheme"] = vpcConfig["VpcScheme"]
		if vpcId, ok := vpcConfig["VpcId"].(string); ok && vpcId != "" {
			vpcServiceConfig["vpc_id"] = vpcId
		}
	}

	return vpcServiceConfig
}

func convertApiGatewayApiServiceConfigFcServiceConfigResponse(serviceConfig map[string]interface{}) map[string]interface{} {
	fcServiceConfig := map[string]interface{}{}
	if serviceConfig == nil {
		return fcServiceConfig
	}

	fcServiceConfig["timeout"] = serviceConfig["ServiceTimeout"]

	if fcConfig, ok := serviceConfig["FunctionComputeConfig"].(map[string]interface{}); ok {
		fcServiceConfig["region"] = fcConfig["RegionId"]
		fcServiceConfig["function_version"] = fcConfig["FcVersion"]
		fcServiceConfig["function_type"] = fcConfig["FcType"]
		fcServiceConfig["function_base_url"] = fcConfig["FcBaseUrl"]
		fcServiceConfig["path"] = fcConfig["Path"]
		fcServiceConfig["method"] = fcConfig["Method"]
		fcServiceConfig["only_business_path"] = fcConfig["OnlyBusinessPath"]
		fcServiceConfig["qualifier"] = fcConfig["Qualifier"]
		fcServiceConfig["function_name"] = fcConfig["FunctionName"]
		fcServiceConfig["service_name"] = fcConfig["ServiceName"]
		fcServiceConfig["arn_role"] = fcConfig["RoleArn"]
		fcServiceConfig["content_type_value"] = fcConfig["ContentTypeValue"]
		fcServiceConfig["content_type_category"] = fcConfig["ContentTypeCatagory"]
	}

	return fcServiceConfig
}

func convertApiGatewayApiServiceConfigHttpServiceConfigResponse(serviceConfig map[string]interface{}) map[string]interface{} {
	httpServiceConfig := map[string]interface{}{}
	if serviceConfig == nil {
		return httpServiceConfig
	}

	httpServiceConfig["address"] = serviceConfig["ServiceAddress"]
	httpServiceConfig["path"] = serviceConfig["ServicePath"]
	httpServiceConfig["method"] = serviceConfig["ServiceHttpMethod"]
	httpServiceConfig["timeout"] = serviceConfig["ServiceTimeout"]
	httpServiceConfig["aone_name"] = serviceConfig["AoneAppName"]
	httpServiceConfig["content_type_category"] = serviceConfig["ContentTypeCatagory"]
	httpServiceConfig["content_type_value"] = serviceConfig["ContentTypeValue"]

	return httpServiceConfig
}

func convertApiGatewayApiRequestParamsResponse(objectRaw map[string]interface{}) []map[string]interface{} {
	var requestParams []map[string]interface{}
	if objectRaw == nil {
		return requestParams
	}
	serviceParametersMap, ok := objectRaw["ServiceParametersMap"].(map[string]interface{})
	if !ok {
		return requestParams
	}
	serviceParameterMap, ok := serviceParametersMap["ServiceParameterMap"].([]interface{})
	if !ok {
		return requestParams
	}
	serviceParameters, _ := objectRaw["ServiceParameters"].(map[string]interface{})
	serviceParameterList, _ := serviceParameters["ServiceParameter"].([]interface{})
	requestParameters, _ := objectRaw["RequestParameters"].(map[string]interface{})
	requestParameterList, _ := requestParameters["RequestParameter"].([]interface{})

	for _, mapParam := range serviceParameterMap {
		param := map[string]interface{}{}
		paramMap, ok := mapParam.(map[string]interface{})
		if !ok {
			continue
		}
		requestName := paramMap["RequestParameterName"]
		serviceName := paramMap["ServiceParameterName"]

		var serviceCandidates []map[string]interface{}
		for _, serviceParam := range serviceParameterList {
			serviceParamMap, ok := serviceParam.(map[string]interface{})
			if !ok || serviceParamMap["ServiceParameterName"] != serviceName {
				continue
			}
			serviceCandidates = append(serviceCandidates, serviceParamMap)
		}
		var requestCandidates []map[string]interface{}
		for _, requestParam := range requestParameterList {
			requestParamMap, ok := requestParam.(map[string]interface{})
			if !ok || requestParamMap["ApiParameterName"] != requestName {
				continue
			}
			requestCandidates = append(requestCandidates, requestParamMap)
		}

		// Parameters sharing a name but living in different locations are
		// distinct API parameters, so pair the request and service sides by
		// name + location first and only fall back to a sole candidate.
		var matchedService, matchedRequest map[string]interface{}
		for _, serviceParamMap := range serviceCandidates {
			for _, requestParamMap := range requestCandidates {
				if apiGatewayParameterLocation(serviceParamMap) == apiGatewayParameterLocation(requestParamMap) {
					matchedService = serviceParamMap
					matchedRequest = requestParamMap
					break
				}
			}
			if matchedRequest != nil {
				break
			}
		}
		if matchedService == nil && len(serviceCandidates) == 1 {
			matchedService = serviceCandidates[0]
		}
		if matchedRequest == nil && len(requestCandidates) == 1 {
			matchedRequest = requestCandidates[0]
		}

		if matchedService != nil {
			param["name_service"] = serviceName
			param["in_service"] = apiGatewayParameterLocation(matchedService)
		} else if serviceName != nil {
			param["name_service"] = serviceName
		}
		if matchedRequest != nil {
			param["name"] = requestName
			param["type"] = matchedRequest["ParameterType"]
			param["required"] = matchedRequest["Required"]
			param["in"] = matchedRequest["Location"]

			if description, ok := matchedRequest["Description"]; ok && description != "" {
				param["description"] = description
			}
			if defaultValue, ok := matchedRequest["DefaultValue"]; ok && defaultValue != "" {
				param["default_value"] = defaultValue
			}
			if demoValue, ok := matchedRequest["DemoValue"]; ok && demoValue != "" {
				param["demo_value"] = demoValue
			}
			if enumValue, ok := matchedRequest["EnumValue"]; ok && enumValue != "" {
				param["enum_value"] = enumValue
			}
			// Write the value whenever the response carries the key,
			// including 0: the write side only sends explicitly
			// configured boundaries, so an echoed 0 means the boundary
			// was really set to 0 and must round-trip in the state.
			// Dropping 0 here would turn a configured bound of 0 into
			// a permanent difference after refresh.
			if v, ok := matchedRequest["MinValue"]; ok {
				param["min_value"] = jsonNumberToInt(v)
			}
			if v, ok := matchedRequest["MaxValue"]; ok {
				param["max_value"] = jsonNumberToInt(v)
			}
			if v, ok := matchedRequest["MaxLength"]; ok {
				param["max_length"] = jsonNumberToInt(v)
			}
		}
		requestParams = append(requestParams, param)
	}

	return requestParams
}

func apiGatewayParameterLocation(m map[string]interface{}) string {
	s, _ := m["Location"].(string)
	return strings.ToUpper(s)
}

func convertApiGatewayApiConstantParamsResponse(source interface{}) []map[string]interface{} {
	var constantParams []map[string]interface{}
	if source == nil {
		return constantParams
	}
	constantParametersMap, ok := source.(map[string]interface{})
	if !ok {
		return constantParams
	}
	constantParameter, ok := constantParametersMap["ConstantParameter"].([]interface{})
	if !ok {
		return constantParams
	}
	for _, constantParam := range constantParameter {
		param := map[string]interface{}{}
		constantParamMap, ok := constantParam.(map[string]interface{})
		if !ok {
			continue
		}
		param["name"] = constantParamMap["ServiceParameterName"]
		param["in"] = constantParamMap["Location"]
		param["value"] = constantParamMap["ConstantValue"]
		if description, ok := constantParamMap["Description"]; ok && description != "" {
			param["description"] = description
		}
		constantParams = append(constantParams, param)
	}

	return constantParams
}

func convertApiGatewayApiSystemParamsResponse(source interface{}) []map[string]interface{} {
	var systemParams []map[string]interface{}
	if source == nil {
		return systemParams
	}
	systemParametersMap, ok := source.(map[string]interface{})
	if !ok {
		return systemParams
	}
	systemParameter, ok := systemParametersMap["SystemParameter"].([]interface{})
	if !ok {
		return systemParams
	}
	for _, systemParam := range systemParameter {
		param := map[string]interface{}{}
		systemParamMap, ok := systemParam.(map[string]interface{})
		if !ok {
			continue
		}
		param["name"] = systemParamMap["ParameterName"]
		param["in"] = systemParamMap["Location"]
		param["name_service"] = systemParamMap["ServiceParameterName"]
		// Echo demo_value and description so an undeclared field keeps the
		// stored remote value and a first-set configuration converges; the
		// gateway keeps the first stored demo_value and self-fills predefined
		// parameters.
		if demoValue, ok := systemParamMap["DemoValue"]; ok && demoValue != "" {
			param["demo_value"] = demoValue
		}
		if description, ok := systemParamMap["Description"]; ok && description != "" {
			param["description"] = description
		}
		systemParams = append(systemParams, param)
	}

	return systemParams
}

func jsonNumberToInt(v interface{}) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	}
	return 0
}

// jsonValueToString coerces a decoded JSON value to its string form; the API
// gateway returns the Id/Pid fields of a result description as numbers.
func jsonValueToString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	}
	return ""
}

func rpcObjectList(source interface{}, key string) []interface{} {
	m, ok := source.(map[string]interface{})
	if !ok {
		return nil
	}
	list, ok := m[key].([]interface{})
	if !ok {
		return nil
	}
	return list
}

func convertApiGatewayApiOpenIdConnectConfigResponse(source interface{}) []map[string]interface{} {
	config, ok := source.(map[string]interface{})
	if !ok {
		return nil
	}
	result := map[string]interface{}{}
	if v, ok := config["OpenIdApiType"].(string); ok && v != "" {
		result["open_id_api_type"] = v
	}
	if v, ok := config["IdTokenParamName"].(string); ok && v != "" {
		result["id_token_param_name"] = v
	}
	if v, ok := config["PublicKeyId"].(string); ok && v != "" {
		result["public_key_id"] = v
	}
	if v, ok := config["PublicKey"].(string); ok && v != "" {
		result["public_key"] = v
	}
	if len(result) == 0 {
		return nil
	}
	return []map[string]interface{}{result}
}

func convertApiGatewayApiErrorCodeSamplesResponse(source interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	for _, item := range rpcObjectList(source, "ErrorCodeSample") {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		sample := map[string]interface{}{}
		if v, ok := m["Code"].(string); ok {
			sample["code"] = v
		}
		if v, ok := m["Message"].(string); ok {
			sample["message"] = v
		}
		if v, ok := m["Description"].(string); ok {
			sample["description"] = v
		}
		if v, ok := m["Model"].(string); ok {
			sample["model"] = v
		}
		result = append(result, sample)
	}
	return result
}

func convertApiGatewayApiDeployedInfosResponse(source interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	for _, item := range rpcObjectList(source, "DeployedInfo") {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		info := map[string]interface{}{}
		if v, ok := m["StageName"].(string); ok {
			info["stage_name"] = v
		}
		if v, ok := m["EffectiveVersion"].(string); ok {
			info["effective_version"] = v
		}
		if v, ok := m["DeployedStatus"].(string); ok {
			info["deployed_status"] = v
		}
		result = append(result, info)
	}
	return result
}

func convertApiGatewayApiServiceParametersResponse(source interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	for _, item := range rpcObjectList(source, "ServiceParameter") {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		param := map[string]interface{}{}
		if v, ok := m["ServiceParameterName"].(string); ok {
			param["service_parameter_name"] = v
		}
		if v, ok := m["Location"].(string); ok {
			param["location"] = v
		}
		if v, ok := m["ParameterType"].(string); ok {
			param["parameter_type"] = v
		}
		result = append(result, param)
	}
	return result
}

func convertApiGatewayApiServiceParametersMapResponse(source interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	for _, item := range rpcObjectList(source, "ServiceParameterMap") {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		param := map[string]interface{}{}
		if v, ok := m["RequestParameterName"].(string); ok {
			param["request_parameter_name"] = v
		}
		if v, ok := m["ServiceParameterName"].(string); ok {
			param["service_parameter_name"] = v
		}
		result = append(result, param)
	}
	return result
}

func convertApiGatewayApiResultDescriptionsResponse(source interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	for _, item := range rpcObjectList(source, "ResultDescription") {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		description := map[string]interface{}{}
		if v, ok := m["Id"]; ok {
			if s := jsonValueToString(v); s != "" {
				description["result_description_id"] = s
			}
		}
		if v, ok := m["Name"].(string); ok {
			description["name"] = v
		}
		if v, ok := m["Type"].(string); ok {
			description["type"] = v
		}
		if v, ok := m["Description"].(string); ok {
			description["description"] = v
		}
		if v, ok := m["Mandatory"].(bool); ok {
			description["mandatory"] = v
		}
		if v, ok := m["HasChild"].(bool); ok {
			description["has_child"] = v
		}
		if v, ok := m["Key"].(string); ok {
			description["key"] = v
		}
		if v, ok := m["Pid"]; ok {
			if s := jsonValueToString(v); s != "" {
				description["pid"] = s
			}
		}
		result = append(result, description)
	}
	return result
}
