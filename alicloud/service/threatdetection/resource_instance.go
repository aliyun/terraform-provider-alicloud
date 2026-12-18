package threatdetection

import (
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudThreatDetectionInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudThreatDetectionInstanceCreate,
		Read:   resourceAliCloudThreatDetectionInstanceRead,
		Update: resourceAliCloudThreatDetectionInstanceUpdate,
		Delete: resourceAliCloudThreatDetectionInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"buy_number": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"container_image_scan": {
				Type:         schema.TypeString,
				Optional:     true,
				Deprecated:   "Field 'container_image_scan' has been deprecated from provider version 1.212.0. Container Image security scan. Interval type, value interval:[0,200000].> The step size is 20, that is, only multiples of 20 can be filled in.",
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Container Image security scan. Interval type, value interval:[0,200000].> The step size is 20, that is, only multiples of 20 can be filled in."),
			},
			"container_image_scan_new": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Container Image security scan. Interval type, value interval:[0,200000].> The step size is 20, that is, only multiples of 20 can be filled in."),
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"honeypot": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Number of cloud honeypot licenses. Interval type, value interval:[20,500].> This module can only be purchased when honeypot_switch = 1, starting with 20."),
			},
			"honeypot_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"1", "2"}, false),
			},
			"modify_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Upgrade", "Downgrade"}, false),
			},
			"payment_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"period": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"post_paid_flag": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"post_paid_host_auto_bind": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"post_paid_host_auto_bind_version": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"post_pay_module_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				Deprecated:   "Field `post_pay_module_switch` has been deprecated from provider version 1.269.0. New field `post_pay_module_switch_obj` instead.",
				ValidateFunc: validation.StringIsJSON,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					equal, _ := helper.CompareJsonTemplateAreEquivalent(old, new)
					return equal
				},
			},
			"post_pay_module_switch_obj": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"ctdr_storage": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"basic_service": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"agentless": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"rasp": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"serverless": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"sdk": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"vul": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"post_host": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"cspm": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"anti_ransomware": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"ctdr": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"web_lock": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"ai_digital": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"image_scan": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"cspm_instance": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"rasp_count": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringLenBetween(1, 100000000),
			},
			"renew_period": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
						return false
					}
					return true
				},
			},
			"renewal_period_unit": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"M", "Y"}, false),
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
			"sas_anti_ransomware": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Anti-ransomware capacity. Unit: GB. Interval type, value interval:[0,9999999999].> The step size is 10, that is, only multiples of 10 can be filled in."),
			},
			"sas_cspm": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Cloud platform configuration check scan times, interval type, value range:[15000,9999999999].> You must have sas_cspm_switch = 1 to purchase this module. The step size is 55000, that is, only multiples of 55000 can be filled in."),
			},
			"sas_cspm_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"0", "1"}, false),
			},
			"sas_sc": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"sas_sdk": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Number of malicious file detections. Unit: 10,000 times. Interval type, value interval:[10,9999999999].> This module can only be purchased when sas_sdk_switch = 1. The step size is 10, that is, only multiples of 10 can be filled in."),
			},
			"sas_sdk_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"0", "1"}, false),
			},
			"sas_sls_storage": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Log analysis storage capacity. Unit: GB. Interval type, value interval:[0,600000].> The step size is 10, that is, only multiples of 10 can be filled in."),
			},
			"sas_webguard_boolean": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"0", "1"}, false),
			},
			"sas_webguard_order_num": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Tamper-proof authorization number. Value:-0: No1: Yes."),
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"subscription_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Subscription", "PayAsYouGo"}, false),
			},
			"threat_analysis": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^[0-9]*$"), "Threat Analysis log storage capacity. Interval type, value interval:[0,9999999999].> This module can only be purchased when Threat_analysis_switch = 1. The step size is 10, that is, only multiples of 10 can be filled in."),
			},
			"threat_analysis_flow": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^\\d+$"), "Threat analysis and response log access traffic. After ThreatAnalysisSwitch1 is selected, it must be selected. Interval type, value interval:[0,9999999999].> Step size is 1."),
			},
			"threat_analysis_sls_storage": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringMatch(regexp.MustCompile("^\\d+$"), "Threat analysis and response log storage capacity. Interval type, value interval:[100,9999999999].> The step size is 100, that is, only multiples of 100 can be filled in."),
			},
			"threat_analysis_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"0", "1"}, false),
			},
			"threat_analysis_switch1": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"0", "1"}, false),
			},
			"v_core": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"version_code": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"level2", "level8", "level7", "level3", "level10"}, false),
			},
			"vul_count": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"vul_switch": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"0", "1"}, false),
			},
		},
	}
}

func resourceAliCloudThreatDetectionInstanceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["ClientToken"] = helper.BuildClientToken(action)

	parameterMapList := make([]map[string]interface{}, 0)
	if v, ok := d.GetOk("vul_count"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Vul_count",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_cspm_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_cspm_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_webguard_order_num"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_webguard_order_num",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_sls_storage"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_sls_storage",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_sdk"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_SDK",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("container_image_scan_new"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Container_Image_Scan_new",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("post_paid_flag"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "PostPaidFlag",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("container_image_scan"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Container_Image_Scan",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("honeypot_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "honeypot_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("honeypot"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "honeypot",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_sdk_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_SDK_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis_switch1"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis_switch_1",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_anti_ransomware"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_anti_ransomware",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis_flow"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis_flow",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("v_core"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "vCore",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("rasp_count"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "rasp_count",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("vul_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Vul_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_sc"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_sc",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("version_code"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "VersionCode",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis_sls_storage"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis_sls_storage",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_webguard_boolean"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_webguard_boolean",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("buy_number"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "BuyNumber",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_cspm"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_cspm",
			"Value": v,
		})
	}
	request["Parameter"] = parameterMapList

	request["SubscriptionType"] = d.Get("payment_type")
	if v, ok := d.GetOk("renewal_status"); ok {
		request["RenewalStatus"] = v
	}
	if v, ok := d.GetOkExists("renew_period"); ok {
		request["RenewPeriod"] = v
	}
	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}
	var endpoint string
	request["ProductCode"] = "sas"
	request["ProductType"] = "sas"
	if client.IsInternationalAccount() {
		request["ProductType"] = ""
	}
	if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
		request["ProductCode"] = "sas"
		request["ProductType"] = "sas_postpaid_public_cn"
		if client.IsInternationalAccount() {
			request["ProductType"] = "sas_postpaid_public_intl"
		}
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
				request["ProductCode"] = "sas"
				request["ProductType"] = ""
				if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
					request["ProductCode"] = "sas"
					request["ProductType"] = "sas_postpaid_public_intl"
				}
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_threat_detection_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.Data.InstanceId", response)
	d.SetId(fmt.Sprint(id))

	return resourceAliCloudThreatDetectionInstanceUpdate(d, meta)
}

func resourceAliCloudThreatDetectionInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	threatDetectionServiceV2 := ServiceV2{client}

	objectRaw, err := threatDetectionServiceV2.DescribeThreatDetectionInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_threat_detection_instance DescribeThreatDetectionInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	instanceComponentValueRawObj, _ := jsonpath.Get("$.InstanceComponentValue", objectRaw)
	instanceComponentValueRaw := make(map[string]interface{})
	if instanceComponentValueRawObj != nil {
		instanceComponentValueRaw = instanceComponentValueRawObj.(map[string]interface{})
	}
	d.Set("buy_number", instanceComponentValueRaw["BuyNumber"])
	d.Set("container_image_scan", instanceComponentValueRaw["ContainerImageScan"])
	d.Set("container_image_scan_new", instanceComponentValueRaw["ContainerImageScanNew"])
	d.Set("honeypot", instanceComponentValueRaw["Honeypot"])
	d.Set("honeypot_switch", instanceComponentValueRaw["HoneypotSwitch"])
	d.Set("post_paid_host_auto_bind", instanceComponentValueRaw["PostPaidHostAutoBind"])
	d.Set("post_paid_host_auto_bind_version", instanceComponentValueRaw["PostPaidHostAutoBindVersion"])
	d.Set("rasp_count", instanceComponentValueRaw["RaspCount"])
	d.Set("sas_anti_ransomware", instanceComponentValueRaw["SasAntiRansomware"])
	d.Set("sas_cspm", instanceComponentValueRaw["SasCspm"])
	d.Set("sas_cspm_switch", instanceComponentValueRaw["SasCspmSwitch"])
	if instanceComponentValueRaw["SasSc"] != nil && instanceComponentValueRaw["SasSc"] != "" {
		d.Set("sas_sc", convert.ConvertStringToBool(instanceComponentValueRaw["SasSc"].(string)))
	}
	d.Set("sas_sdk", instanceComponentValueRaw["SasSdk"])
	d.Set("sas_sdk_switch", instanceComponentValueRaw["SasSdkSwitch"])
	d.Set("sas_sls_storage", instanceComponentValueRaw["SasSlsStorage"])
	d.Set("sas_webguard_boolean", instanceComponentValueRaw["SasWebguardBoolean"])
	d.Set("sas_webguard_order_num", instanceComponentValueRaw["SasWebguardOrderNum"])
	d.Set("threat_analysis", instanceComponentValueRaw["ThreatAnalysis"])
	d.Set("threat_analysis_flow", instanceComponentValueRaw["ThreatAnalysisFlow"])
	d.Set("threat_analysis_sls_storage", instanceComponentValueRaw["ThreatAnalysisSlsStorage"])
	d.Set("threat_analysis_switch", instanceComponentValueRaw["ThreatAnalysisSwitch"])
	d.Set("threat_analysis_switch1", instanceComponentValueRaw["ThreatAnalysisSwitch1"])
	d.Set("v_core", instanceComponentValueRaw["VCore"])
	d.Set("version_code", instanceComponentValueRaw["VersionCode"])
	d.Set("vul_count", instanceComponentValueRaw["VulCount"])
	d.Set("vul_switch", instanceComponentValueRaw["VulSwitch"])

	postPayModuleSwitchObjMaps := make([]map[string]interface{}, 0)
	postPayModuleSwitchObjMap := make(map[string]interface{})
	postPayModuleSwitchObjRawObj, _ := jsonpath.Get("$.InstanceComponentValue.PostPayModuleSwitchObj", objectRaw)
	postPayModuleSwitchObjRaw := make(map[string]interface{})
	if postPayModuleSwitchObjRawObj != nil {
		postPayModuleSwitchObjRaw = postPayModuleSwitchObjRawObj.(map[string]interface{})
	}
	if len(postPayModuleSwitchObjRaw) > 0 {
		postPayModuleSwitchObjMap["agentless"] = postPayModuleSwitchObjRaw["Agentless"]
		postPayModuleSwitchObjMap["anti_ransomware"] = postPayModuleSwitchObjRaw["AntiRansomware"]
		postPayModuleSwitchObjMap["basic_service"] = postPayModuleSwitchObjRaw["BasicService"]
		postPayModuleSwitchObjMap["cspm"] = postPayModuleSwitchObjRaw["Cspm"]
		postPayModuleSwitchObjMap["ctdr"] = postPayModuleSwitchObjRaw["Ctdr"]
		postPayModuleSwitchObjMap["ctdr_storage"] = postPayModuleSwitchObjRaw["CtdrStorage"]
		postPayModuleSwitchObjMap["post_host"] = postPayModuleSwitchObjRaw["PostHost"]
		postPayModuleSwitchObjMap["rasp"] = postPayModuleSwitchObjRaw["Rasp"]
		postPayModuleSwitchObjMap["sdk"] = postPayModuleSwitchObjRaw["Sdk"]
		postPayModuleSwitchObjMap["serverless"] = postPayModuleSwitchObjRaw["Serverless"]
		postPayModuleSwitchObjMap["vul"] = postPayModuleSwitchObjRaw["Vul"]
		postPayModuleSwitchObjMap["web_lock"] = postPayModuleSwitchObjRaw["WebLock"]
		postPayModuleSwitchObjMap["ai_digital"] = postPayModuleSwitchObjRaw["AiDigital"]
		postPayModuleSwitchObjMap["image_scan"] = postPayModuleSwitchObjRaw["ImageScan"]
		postPayModuleSwitchObjMap["cspm_instance"] = postPayModuleSwitchObjRaw["CspmInstance"]

		postPayModuleSwitchObjMaps = append(postPayModuleSwitchObjMaps, postPayModuleSwitchObjMap)
	}
	if err := d.Set("post_pay_module_switch_obj", postPayModuleSwitchObjMaps); err != nil {
		return err
	}

	objectRaw, err = threatDetectionServiceV2.DescribeInstanceQueryAvailableInstances(d)
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("payment_type", objectRaw["SubscriptionType"])
	if v, ok := objectRaw["RenewalDuration"]; ok {
		renew_periodVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		if renew_periodVal != 0 {
			d.Set("renew_period", renew_periodVal)
		}
	}
	d.Set("renewal_period_unit", objectRaw["RenewalDurationUnit"])
	d.Set("renewal_status", objectRaw["RenewStatus"])
	d.Set("status", objectRaw["Status"])

	return nil
}

func resourceAliCloudThreatDetectionInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	action := "ModifyInstance"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChanges("vul_count", "sas_cspm_switch", "sas_webguard_order_num", "sas_sls_storage", "sas_sdk", "container_image_scan_new", "container_image_scan", "honeypot_switch", "threat_analysis_switch", "honeypot", "threat_analysis", "sas_sdk_switch", "threat_analysis_switch1", "sas_anti_ransomware", "threat_analysis_flow", "v_core", "rasp_count", "vul_switch", "sas_sc", "version_code", "threat_analysis_sls_storage", "sas_webguard_boolean", "buy_number", "sas_cspm") {
		update = true
	}
	parameterMapList := make([]map[string]interface{}, 0)
	if v, ok := d.GetOk("vul_count"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Vul_count",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_cspm_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_cspm_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_webguard_order_num"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_webguard_order_num",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_sls_storage"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_sls_storage",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_sdk"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_SDK",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("container_image_scan_new"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Container_Image_Scan_new",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("container_image_scan"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Container_Image_Scan",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("honeypot_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "honeypot_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("honeypot"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "honeypot",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_sdk_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_SDK_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis_switch1"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis_switch_1",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_anti_ransomware"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_anti_ransomware",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis_flow"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis_flow",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("v_core"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "vCore",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("rasp_count"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "rasp_count",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("vul_switch"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Vul_switch",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_sc"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_sc",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("version_code"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "VersionCode",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("threat_analysis_sls_storage"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Threat_analysis_sls_storage",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_webguard_boolean"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_webguard_boolean",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("buy_number"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "BuyNumber",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("sas_cspm"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "sas_cspm",
			"Value": v,
		})
	}
	request["Parameter"] = parameterMapList

	if !d.IsNewResource() && d.HasChange("payment_type") {
		update = true
	}
	request["SubscriptionType"] = d.Get("payment_type")
	request["ModifyType"] = d.Get("modify_type")
	var endpoint string
	request["ProductCode"] = "sas"
	request["ProductType"] = "sas"
	if client.IsInternationalAccount() {
		request["ProductType"] = ""
	}
	if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
		request["ProductCode"] = "sas"
		request["ProductType"] = "sas_postpaid_public_cn"
		if client.IsInternationalAccount() {
			request["ProductType"] = "sas_postpaid_public_intl"
		}
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					request["ProductCode"] = "sas"
					request["ProductType"] = ""
					if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
						request["ProductCode"] = "sas"
						request["ProductType"] = "sas_postpaid_public_intl"
					}
					endpoint = config.BssOpenAPIEndpointInternational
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
	action = "SetRenewal"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceIDs"] = d.Id()

	if v, ok := d.GetOk("subscription_type"); ok {
		request["SubscriptionType"] = v
	}
	if !d.IsNewResource() && d.HasChange("renewal_status") {
		update = true
	}
	request["RenewalStatus"] = d.Get("renewal_status")
	if d.HasChange("renewal_period_unit") {
		update = true
	}
	if v, ok := d.GetOk("renewal_period_unit"); ok {
		request["RenewalPeriodUnit"] = v
	}

	if !d.IsNewResource() && d.HasChange("renew_period") {
		update = true
	}
	if v, ok := d.GetOk("renew_period"); ok {
		request["RenewalPeriod"] = v
	}

	request["ProductCode"] = "sas"
	request["ProductType"] = "sas"
	if client.IsInternationalAccount() {
		request["ProductType"] = ""
	}
	if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
		request["ProductCode"] = "sas"
		request["ProductType"] = "sas_postpaid_public_cn"
		if client.IsInternationalAccount() {
			request["ProductType"] = "sas_postpaid_public_intl"
		}
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					request["ProductCode"] = "sas"
					request["ProductType"] = ""
					if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
						request["ProductCode"] = "sas"
						request["ProductType"] = "sas_postpaid_public_intl"
					}
					endpoint = config.BssOpenAPIEndpointInternational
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
	enableModifyPostPayModuleSwitch1 := false
	if d.Get("payment_type").(string) == "PayAsYouGo" {
		enableModifyPostPayModuleSwitch1 = true
	}
	action = "ModifyPostPayModuleSwitch"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PostPayInstanceId"] = d.Id()

	if d.HasChange("post_pay_module_switch_obj") {
		update = true
		postPayModuleSwitchObj := make(map[string]interface{})

		if v := d.Get("post_pay_module_switch_obj"); v != nil {
			vul1, _ := jsonpath.Get("$[0].vul", v)
			if vul1 != nil && vul1 != "" {
				postPayModuleSwitchObj["Vul"] = vul1
			}
			agentless1, _ := jsonpath.Get("$[0].agentless", v)
			if agentless1 != nil && agentless1 != "" {
				postPayModuleSwitchObj["Agentless"] = agentless1
			}
			webLock1, _ := jsonpath.Get("$[0].web_lock", v)
			if webLock1 != nil && webLock1 != "" {
				postPayModuleSwitchObj["WebLock"] = webLock1
			}
			serverless1, _ := jsonpath.Get("$[0].serverless", v)
			if serverless1 != nil && serverless1 != "" {
				postPayModuleSwitchObj["Serverless"] = serverless1
			}
			basicService1, _ := jsonpath.Get("$[0].basic_service", v)
			if basicService1 != nil && basicService1 != "" {
				postPayModuleSwitchObj["BasicService"] = basicService1
			}
			cspm1, _ := jsonpath.Get("$[0].cspm", v)
			if cspm1 != nil && cspm1 != "" {
				postPayModuleSwitchObj["Cspm"] = cspm1
			}
			antiRansomware1, _ := jsonpath.Get("$[0].anti_ransomware", v)
			if antiRansomware1 != nil && antiRansomware1 != "" {
				postPayModuleSwitchObj["AntiRansomware"] = antiRansomware1
			}
			ctdrStorage1, _ := jsonpath.Get("$[0].ctdr_storage", v)
			if ctdrStorage1 != nil && ctdrStorage1 != "" {
				postPayModuleSwitchObj["CtdrStorage"] = ctdrStorage1
			}
			rasp1, _ := jsonpath.Get("$[0].rasp", v)
			if rasp1 != nil && rasp1 != "" {
				postPayModuleSwitchObj["Rasp"] = rasp1
			}
			ctdr1, _ := jsonpath.Get("$[0].ctdr", v)
			if ctdr1 != nil && ctdr1 != "" {
				postPayModuleSwitchObj["Ctdr"] = ctdr1
			}
			postHost1, _ := jsonpath.Get("$[0].post_host", v)
			if postHost1 != nil && postHost1 != "" {
				postPayModuleSwitchObj["PostHost"] = postHost1
			}
			sdk1, _ := jsonpath.Get("$[0].sdk", v)
			if sdk1 != nil && sdk1 != "" {
				postPayModuleSwitchObj["Sdk"] = sdk1
			}
			aiDigital1, _ := jsonpath.Get("$[0].ai_digital", v)
			if aiDigital1 != nil && aiDigital1 != "" {
				postPayModuleSwitchObj["AiDigital"] = aiDigital1
			}
			imageScan1, _ := jsonpath.Get("$[0].image_scan", v)
			if imageScan1 != nil && imageScan1 != "" {
				postPayModuleSwitchObj["ImageScan"] = imageScan1
			}
			cspmInstance1, _ := jsonpath.Get("$[0].cspm_instance", v)
			if cspmInstance1 != nil && cspmInstance1 != "" {
				postPayModuleSwitchObj["CspmInstance"] = cspmInstance1
			}

			postPayModuleSwitchObjJson, err := json.Marshal(postPayModuleSwitchObj)
			if err != nil {
				return errs.WrapError(err)
			}
			request["PostPayModuleSwitchObj"] = string(postPayModuleSwitchObjJson)
		}
	}

	if d.HasChange("post_pay_module_switch") {
		update = true

		if v, ok := d.GetOk("post_pay_module_switch"); ok {
			request["PostPayModuleSwitch"] = v
		}
	}
	if d.HasChanges("post_paid_host_auto_bind", "post_paid_host_auto_bind_version") {
		update = true

		if v, ok := d.GetOkExists("post_paid_host_auto_bind"); ok {
			request["PostPaidHostAutoBind"] = v
		}

		if v, ok := d.GetOkExists("post_paid_host_auto_bind_version"); ok {
			request["PostPaidHostAutoBindVersion"] = v
		}

		if v, ok := d.GetOk("post_pay_module_switch"); ok {
			request["PostPayModuleSwitch"] = v
		} else if v := d.Get("post_pay_module_switch_obj"); v != nil {
			postPayModuleSwitchObj := make(map[string]interface{})

			vul1, _ := jsonpath.Get("$[0].vul", v)
			if vul1 != nil && vul1 != "" {
				postPayModuleSwitchObj["Vul"] = vul1
			}
			agentless1, _ := jsonpath.Get("$[0].agentless", v)
			if agentless1 != nil && agentless1 != "" {
				postPayModuleSwitchObj["Agentless"] = agentless1
			}
			webLock1, _ := jsonpath.Get("$[0].web_lock", v)
			if webLock1 != nil && webLock1 != "" {
				postPayModuleSwitchObj["WebLock"] = webLock1
			}
			serverless1, _ := jsonpath.Get("$[0].serverless", v)
			if serverless1 != nil && serverless1 != "" {
				postPayModuleSwitchObj["Serverless"] = serverless1
			}
			basicService1, _ := jsonpath.Get("$[0].basic_service", v)
			if basicService1 != nil && basicService1 != "" {
				postPayModuleSwitchObj["BasicService"] = basicService1
			}
			cspm1, _ := jsonpath.Get("$[0].cspm", v)
			if cspm1 != nil && cspm1 != "" {
				postPayModuleSwitchObj["Cspm"] = cspm1
			}
			antiRansomware1, _ := jsonpath.Get("$[0].anti_ransomware", v)
			if antiRansomware1 != nil && antiRansomware1 != "" {
				postPayModuleSwitchObj["AntiRansomware"] = antiRansomware1
			}
			ctdrStorage1, _ := jsonpath.Get("$[0].ctdr_storage", v)
			if ctdrStorage1 != nil && ctdrStorage1 != "" {
				postPayModuleSwitchObj["CtdrStorage"] = ctdrStorage1
			}
			rasp1, _ := jsonpath.Get("$[0].rasp", v)
			if rasp1 != nil && rasp1 != "" {
				postPayModuleSwitchObj["Rasp"] = rasp1
			}
			ctdr1, _ := jsonpath.Get("$[0].ctdr", v)
			if ctdr1 != nil && ctdr1 != "" {
				postPayModuleSwitchObj["Ctdr"] = ctdr1
			}
			postHost1, _ := jsonpath.Get("$[0].post_host", v)
			if postHost1 != nil && postHost1 != "" {
				postPayModuleSwitchObj["PostHost"] = postHost1
			}
			sdk1, _ := jsonpath.Get("$[0].sdk", v)
			if sdk1 != nil && sdk1 != "" {
				postPayModuleSwitchObj["Sdk"] = sdk1
			}
			aiDigital1, _ := jsonpath.Get("$[0].ai_digital", v)
			if aiDigital1 != nil && aiDigital1 != "" {
				postPayModuleSwitchObj["AiDigital"] = aiDigital1
			}
			imageScan1, _ := jsonpath.Get("$[0].image_scan", v)
			if imageScan1 != nil && imageScan1 != "" {
				postPayModuleSwitchObj["ImageScan"] = imageScan1
			}
			cspmInstance1, _ := jsonpath.Get("$[0].cspm_instance", v)
			if cspmInstance1 != nil && cspmInstance1 != "" {
				postPayModuleSwitchObj["CspmInstance"] = cspmInstance1
			}

			postPayModuleSwitchObjJson, err := json.Marshal(postPayModuleSwitchObj)
			if err != nil {
				return errs.WrapError(err)
			}

			request["PostPayModuleSwitchObj"] = string(postPayModuleSwitchObjJson)
		}
	}

	if update && enableModifyPostPayModuleSwitch1 {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Sas", "2018-12-03", action, query, request, true)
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

	d.Partial(false)

	return resourceAliCloudThreatDetectionInstanceRead(d, meta)
}

func resourceAliCloudThreatDetectionInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[WARN] Cannot destroy resource AliCloud Resource Instance. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}
