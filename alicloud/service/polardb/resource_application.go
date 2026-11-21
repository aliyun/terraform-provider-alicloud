package polardb

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceApplication() *schema.Resource {
	return &schema.Resource{
		Create: resourceApplicationCreate,
		Read:   resourceApplicationRead,
		Update: resourceApplicationUpdate,
		Delete: resourceApplicationDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(50 * time.Minute),
			Update: schema.DefaultTimeout(50 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},

		Schema: map[string]*schema.Schema{
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringLenBetween(2, 256),
			},
			"application_type": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"architecture": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"db_cluster_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"components": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"component_type": {
							Type:     schema.TypeString,
							ForceNew: true,
							Optional: true,
						},
						"component_class": {
							Type:     schema.TypeString,
							ForceNew: true,
							Optional: true,
						},
						"component_replica": {
							Type:     schema.TypeInt,
							ForceNew: true,
							Optional: true,
						},
					},
				},
			},
			"pay_type": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{string(PostPaid), string(PrePaid)}, false),
				ForceNew:     true,
				Optional:     true,
				Default:      PostPaid,
			},
			"auto_renew": {
				Type:     schema.TypeBool,
				ForceNew: true,
				Optional: true,
			},
			"period": {
				Type:             schema.TypeInt,
				ValidateFunc:     validators.IntInSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36}),
				Optional:         true,
				ForceNew:         true,
				DiffSuppressFunc: polardbPostPaidDiffSuppressFunc,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"model_from": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"ai_db_cluster_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"model_api_key": {
				Type:      schema.TypeString,
				ForceNew:  true,
				Optional:  true,
				Sensitive: true,
			},
			"model_base_url": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"model_api": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"model_name": {
				Type:     schema.TypeString,
				ForceNew: true,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"upgrade_version": {
				Type:     schema.TypeBool,
				Computed: true,
				Optional: true,
			},
			"parameters": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"parameter_name": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"parameter_value": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
					},
				},
			},
			"component_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"security_ip_list": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"security_ip_array_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"modify_mode": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func resourceApplicationCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	polarDBService := Service{client}
	request, err := buildApplicationCreateRequest(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}
	var response map[string]interface{}
	action := "CreateApplication"

	// Execute CreateApplication only once, no retry
	response, err = client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
	if err != nil {
		logs.AddDebug(action, response, request)
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_polardb_application", action, errs.AlibabaCloudSdkGoERROR)
	}
	d.SetId(fmt.Sprint(response["ApplicationId"]))
	// wait application status change from Creating to running
	stateConf := helper.BuildStateConf([]string{"Creating"}, []string{"Activated"}, d.Timeout(schema.TimeoutCreate), 10*time.Second, polarDBService.PolarDBApplicationStateRefreshFunc(d.Id(), []string{"Deleting"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, IdMsg, d.Id())
	}

	return resourceApplicationRead(d, meta)
}

func resourceApplicationUpdate(d *schema.ResourceData, meta interface{}) error {
	d.Partial(true)
	client := meta.(*connectivity.AliyunClient)
	polarDBService := Service{client}
	if d.HasChange("upgrade_version") && d.Get("upgrade_version").(bool) {
		action := "UpgradeApplicationVersion"
		request := map[string]interface{}{
			"ApplicationId": d.Id(),
		}
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					return retry.RetryableError(err)
				}
				logs.AddDebug(action, response, request)
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		stateConf := helper.BuildStateConf([]string{"MinorVersionUpgrading"}, []string{"Activated"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, polarDBService.PolarDBApplicationStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, IdMsg, d.Id())
		}
	}
	if d.HasChanges("parameters") {
		action := "ModifyApplicationParameter"
		request := map[string]interface{}{
			"ApplicationId": d.Id(),
		}
		if v, ok := d.GetOk("parameters"); ok {
			parameters := make([]map[string]interface{}, 0)
			params := v.([]interface{})
			for _, param := range params {

				paramMap := make(map[string]interface{})
				item := param.(map[string]interface{})

				if v, ok := item["parameter_name"].(string); ok {
					paramMap["ParameterName"] = v
				}
				if v, ok := item["parameter_value"].(string); ok {
					paramMap["ParameterValue"] = v
				}

				parameters = append(parameters, paramMap)
			}
			jsonData, err := json.Marshal(parameters)
			if err != nil {
				return errs.WrapError(err)
			}
			request["Parameters"] = string(jsonData)
		}

		response, err := client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
		if err != nil {
			// The Parameters payload carries the application parameter values
			// in clear text; mask them before the request section prints.
			logs.AddDebug(action, response, maskPolarDBApplicationParametersForDebug(request))
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_polardb_application", action, errs.AlibabaCloudSdkGoERROR)
		}
		// wait application status change from ClassChanging to running
		stateConf := helper.BuildStateConf([]string{"ClassChanging", "Restarting"}, []string{"Activated"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, polarDBService.PolarDBApplicationStateRefreshFunc(d.Id(), []string{""}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, IdMsg, d.Id())
		}
	}

	if d.HasChanges("security_ip_list", "security_ip_array_name", "modify_mode", "component_id") {
		action := "ModifyApplicationWhitelist"
		modifyRequest := map[string]interface{}{
			"ApplicationId": d.Id(),
		}
		if _, ok := d.GetOk("modify_mode"); ok {
			modifyRequest["ModifyMode"] = d.Get("modify_mode").(string)
		}
		if _, ok := d.GetOk("security_ip_array_name"); ok {
			modifyRequest["SecurityIPArrayName"] = d.Get("security_ip_array_name").(string)
		}
		if _, ok := d.GetOk("security_ip_list"); ok {
			ipList := ""
			ids := d.Get("security_ip_list").([]interface{})
			for _, id := range ids {
				ipList += id.(string)
				ipList += ","
			}
			modifyRequest["SecurityIPList"] = strings.TrimRight(ipList, ",")
		}
		if _, ok := d.GetOk("component_id"); ok {
			modifyRequest["ComponentId"] = d.Get("component_id").(string)
		}

		response, err := client.RpcPost("polardb", "2017-08-01", action, nil, modifyRequest, false)

		if err != nil {
			logs.AddDebug(action, response, modifyRequest)
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	d.Partial(false)
	return resourceApplicationRead(d, meta)
}

func resourceApplicationRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	polarDBService := Service{client}
	applicationAttribute, err := polarDBService.DescribePolarDBApplicationAttribute(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	if v, ok := applicationAttribute["RegionId"].(string); ok {
		d.Set("region_id", v)
	}
	if v, ok := applicationAttribute["ZoneId"].(string); ok {
		d.Set("zone_id", v)
	}
	if v, ok := applicationAttribute["VSwitchId"].(string); ok {
		d.Set("vswitch_id", v)
	}
	if v, ok := applicationAttribute["PayType"].(string); ok {
		d.Set("pay_type", getChargeType(v))
	}
	if v, ok := applicationAttribute["VPCId"].(string); ok {
		d.Set("vpc_id", v)
	}
	if v, ok := applicationAttribute["Description"].(string); ok {
		d.Set("description", v)
	}
	if v, ok := applicationAttribute["ApplicationType"].(string); ok {
		d.Set("application_type", v)
	}
	components, _ := applicationAttribute["Components"].([]interface{})
	componentsList := make([]map[string]interface{}, 0, len(components))
	for i, _ := range components {
		componentsMap := components[i].(map[string]interface{})
		component := make(map[string]interface{})
		if v, ok := componentsMap["ComponentType"]; ok {
			componentType := v.(string)
			component["component_type"] = convertComponentTypeReadResponse(componentType)
		}
		if v, ok := componentsMap["ComponentClass"]; ok {
			component["component_class"] = v.(string)
		}
		if v, ok := componentsMap["ComponentReplica"]; ok {
			if num, ok := v.(json.Number); ok {
				if replica, err := num.Int64(); err == nil {
					component["component_replica"] = int(replica)
				}
			} else if replica, ok := v.(int); ok {
				component["component_replica"] = replica
			}
		}
		componentsList = append(componentsList, component)
	}
	d.Set("components", componentsList)
	if v, ok := applicationAttribute["Status"].(string); ok {
		d.Set("status", v)
	}
	if v, ok := applicationAttribute["DBClusterId"].(string); ok {
		d.Set("db_cluster_id", v)
	}
	return nil
}

func resourceApplicationDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	polarDBService := Service{client}

	app, err := polarDBService.DescribePolarDBApplicationAttribute(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}
	// Pre paid application can not be release.
	payType, _ := app["PayType"].(string)
	if PayType(payType) == Prepaid {
		return errs.WrapError(errs.Error("At present, 'Prepaid' instance cannot be deleted and must wait it to be expired and release it automatically."))
	}
	_, err = polarDBService.DeletePolarDBApplication(d.Id())
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteApplication", errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{"Deleting"}, []string{}, d.Timeout(schema.TimeoutDelete), 10*time.Second, polarDBService.PolarDBApplicationStateRefreshFunc(d.Id(), []string{}))
	if _, err = stateConf.WaitForState(); err != nil {
		if strings.HasPrefix(err.Error(), "couldn't find resource") {
			d.SetId("")
			return nil
		}
		return errs.WrapErrorf(err, IdMsg, d.Id())
	}
	d.SetId("")
	return nil
}

func buildApplicationCreateRequest(d *schema.ResourceData, meta interface{}) (map[string]interface{}, error) {
	client := meta.(*connectivity.AliyunClient)
	vpcService := VpcService{client}

	request := map[string]interface{}{
		"RegionId":        Trim(d.Get("region_id").(string)),
		"Description":     Trim(d.Get("description").(string)),
		"ApplicationType": Trim(d.Get("application_type").(string)),
		"Architecture":    Trim(d.Get("architecture").(string)),
		"ClientToken":     helper.BuildClientToken("CreateApplication"),
	}

	if v, ok := d.GetOk("db_cluster_id"); ok && v.(string) != "" {
		request["DBClusterId"] = v.(string)
	}

	if v, ok := d.GetOk("resource_group_id"); ok && v.(string) != "" {
		request["ResourceGroupId"] = v.(string)
	}

	if zone, ok := d.GetOk("zone_id"); ok && Trim(zone.(string)) != "" {
		request["ZoneId"] = Trim(zone.(string))
	}

	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v.(string)
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		request["VpcId"] = v.(string)
	}

	if request["VSwitchId"] != nil {
		if request["ZoneId"] == nil {
			// check vswitchId in zone
			vsw, err := vpcService.DescribeVSwitch(request["VSwitchId"].(string))
			if err != nil {
				return nil, errs.WrapError(err)
			}
			request["ZoneId"] = vsw.ZoneId
		}
	}

	if v, ok := d.GetOk("components"); ok {
		components := make([]map[string]interface{}, 0)
		comps := v.([]interface{})
		for _, comp := range comps {
			item := comp.(map[string]interface{})
			component := map[string]interface{}{}
			if v, ok := item["component_type"].(string); ok {
				component["ComponentType"] = v
			}
			if v, ok := item["component_class"].(string); ok {
				component["ComponentClass"] = v
			}
			if v, ok := item["component_replica"].(int); ok {
				component["ComponentReplica"] = v
			}
			components = append(components, component)
		}
		jsonData, err := json.Marshal(components)
		if err != nil {
			return nil, errs.WrapError(err)
		}
		request["Components"] = string(jsonData)
	}

	payType := Trim(d.Get("pay_type").(string))
	request["PayType"] = string(Postpaid)
	if payType == string(PrePaid) {
		request["PayType"] = string(Prepaid)
	}
	if PayType(request["PayType"].(string)) == Prepaid {
		period := d.Get("period").(int)
		if period <= 0 {
			return nil, errs.WrapError(fmt.Errorf("'period' must be greater than 0 when 'pay_type' is 'PrePaid'"))
		}
		request["UsedTime"] = strconv.Itoa(period)
		request["Period"] = string(Month)
		if period > 9 {
			request["UsedTime"] = strconv.Itoa(period / 12)
			request["Period"] = string(Year)
		}
		request["AutoRenew"] = d.Get("auto_renew").(bool)
	}

	if _, ok := d.GetOk("security_ip_list"); ok {
		ipList := ""
		ids := d.Get("security_ip_list").([]interface{})
		for _, id := range ids {
			ipList += id.(string)
			ipList += ","
		}
		request["SecurityIPList"] = strings.TrimRight(ipList, ",")
	}

	if v, ok := d.GetOk("model_from"); ok {
		request["ModelFrom"] = v.(string)
	}

	if v, ok := d.GetOk("ai_db_cluster_id"); ok {
		request["AIDBClusterId"] = v.(string)
	}

	if v, ok := d.GetOk("model_api_key"); ok {
		request["ModelApiKey"] = v.(string)
	}

	if v, ok := d.GetOk("model_base_url"); ok {
		request["ModelBaseUrl"] = v.(string)
	}

	if v, ok := d.GetOk("model_api"); ok {
		request["ModelApi"] = v.(string)
	}

	if v, ok := d.GetOk("model_name"); ok {
		request["ModelName"] = v.(string)
	}

	return request, nil
}

func convertComponentTypeReadResponse(source string) string {
	switch source {
	case "polarclaw":
		return "polarclaw_comp"
	}
	return source
}

// maskPolarDBApplicationParametersForDebug returns a copy of the
// ModifyApplicationParameter request with every entry's ParameterValue
// masked, so logs.AddDebug never logs the parameter values in clear text.
// The schema marks parameter_value Sensitive for every entry, and values
// can carry instance credentials (the private network parameter family
// embeds account passwords); the bare ParameterValue key inside the
// Parameters JSON cannot be classified by the shared sensitive-key
// matcher, so the whole value slot is masked at this call site.
func maskPolarDBApplicationParametersForDebug(request map[string]interface{}) map[string]interface{} {
	if request == nil {
		return request
	}
	raw, ok := request["Parameters"].(string)
	if !ok {
		return request
	}
	var parameters []interface{}
	if err := json.Unmarshal([]byte(raw), &parameters); err != nil {
		// An unparseable payload is still a value carrier: mask it whole
		// rather than print it.
		masked := make(map[string]interface{}, len(request))
		for k, v := range request {
			masked[k] = v
		}
		masked["Parameters"] = "***"
		return masked
	}
	maskedParameters, err := json.Marshal(maskPolarDBParameterValue(parameters))
	if err != nil {
		masked := make(map[string]interface{}, len(request))
		for k, v := range request {
			masked[k] = v
		}
		masked["Parameters"] = "***"
		return masked
	}
	masked := make(map[string]interface{}, len(request))
	for k, v := range request {
		masked[k] = v
	}
	masked["Parameters"] = string(maskedParameters)
	return masked
}

// maskPolarDBParameterValue masks ParameterValue at every depth of the
// decoded Parameters payload.
func maskPolarDBParameterValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		masked := make(map[string]interface{}, len(typed))
		for k, v := range typed {
			if k == "ParameterValue" {
				masked[k] = "***"
				continue
			}
			masked[k] = maskPolarDBParameterValue(v)
		}
		return masked
	case []interface{}:
		masked := make([]interface{}, len(typed))
		for i, v := range typed {
			masked[i] = maskPolarDBParameterValue(v)
		}
		return masked
	default:
		return value
	}
}
