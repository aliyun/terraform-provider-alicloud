package sls

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudLogtailConfig() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudLogtailConfigCreate,
		Read:   resourceAlicloudLogtailConfigRead,
		Update: resourceAlicloudLogtailConfiglUpdate,
		Delete: resourceAlicloudLogtailConfigDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{

			"name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},

			"input_type": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"file", "plugin"}, false),
			},
			"log_sample": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"last_modify_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"project": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"logstore": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"output_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"LogService"}, false),
			},
			"input_detail": {
				Type:     schema.TypeString,
				Required: true,
				StateFunc: func(v interface{}) string {
					yaml, _ := validators.NormalizeJsonString(v)
					return yaml
				},
				ValidateFunc: validation.StringIsJSON,
			},
		},
	}
}

func resourceAlicloudLogtailConfigCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var inputConfigInputDetail = make(map[string]interface{})
	data := d.Get("input_detail").(string)
	if jsonErr := json.Unmarshal([]byte(data), &inputConfigInputDetail); jsonErr != nil {
		return errs.WrapError(jsonErr)
	}
	var requestInfo *sls.Client
	logconfig := &sls.LogConfig{
		Name:       d.Get("name").(string),
		LogSample:  d.Get("log_sample").(string),
		InputType:  d.Get("input_type").(string),
		OutputType: d.Get("output_type").(string),
		OutputDetail: sls.OutputDetail{
			ProjectName:  d.Get("project").(string),
			LogStoreName: d.Get("logstore").(string),
		},
	}
	raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		requestInfo = slsClient
		sls.AddNecessaryInputConfigField(inputConfigInputDetail)
		covertInput, covertErr := assertInputDetailType(inputConfigInputDetail, logconfig)
		if covertErr != nil {
			return nil, errs.WrapError(covertErr)
		}
		logconfig.InputDetail = covertInput
		return nil, slsClient.CreateConfig(d.Get("project").(string), logconfig)
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_logtail_config", "CreateConfig", errs.AliyunLogGoSdkERROR)
	}
	if logs.DebugOn() {
		logs.AddDebug("CreateConfig", raw, requestInfo, map[string]interface{}{
			"project": d.Get("project").(string),
			"config":  logconfig,
		})
	}
	d.SetId(fmt.Sprintf("%s%s%s%s%s", d.Get("project").(string), COLON_SEPARATED, d.Get("logstore").(string), COLON_SEPARATED, d.Get("name").(string)))
	return resourceAlicloudLogtailConfigSave(d, meta)
}

func getConfig(d *schema.ResourceData, meta interface{}) (*sls.LogConfig, error) {
	client := meta.(*connectivity.AliyunClient)
	logService := Service{client}
	config, err := logService.DescribeLogtailConfig(d.Id())
	return config, err
}

// isLogtailConfigUnconvertable checks whether the error returned by the legacy GetConfig
// API means the server-side config is a pipeline config that cannot be converted to a
// logtail config. The code list is shared with DescribeLogtailConfig's retry
// short-circuit so both spots stay in sync.
func isLogtailConfigUnconvertable(err error) bool {
	return errs.IsExpectedErrors(err, errs.LogtailConfigUnconvertableCodes)
}

// unconvertablePipelineConfigError returns an explicit error instead of writing a
// placeholder input_detail into the state: pipeline configs can only be managed by
// the dedicated alicloud_sls_logtail_pipeline_config resource.
func unconvertablePipelineConfigError(split []string) error {
	project, name := split[0], ""
	if len(split) > 2 {
		name = split[2]
	}
	return errs.WrapErrorf(errs.Error("the config is an unconvertable pipeline config which cannot be managed by alicloud_logtail_config, please use 'alicloud_sls_logtail_pipeline_config' (available since v1.273.0) to import and manage it with id \"%s:%s\"", project, name), errs.DefaultErrorMsg, "alicloud_logtail_config", "GetConfig", errs.AliyunLogGoSdkERROR)
}

func resourceAlicloudLogtailConfigSave(d *schema.ResourceData, meta interface{}) error {
	split := strings.Split(d.Id(), COLON_SEPARATED)
	config, err := getConfig(d, meta)
	if err != nil {
		if isLogtailConfigUnconvertable(err) {
			return unconvertablePipelineConfigError(split)
		}
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		d.Set("last_modify_time", "")
		return errs.WrapError(err)
	}

	// Save the input_detail in tf to state, instead of saving the server-side config's input_detail.
	lastModifyTimeNew := strconv.Itoa(int(config.LastModifyTime))
	d.Set("last_modify_time", lastModifyTimeNew)
	d.Set("project", split[0])
	d.Set("name", config.Name)
	d.Set("logstore", split[1])
	d.Set("input_type", config.InputType)
	d.Set("log_sample", config.LogSample)
	d.Set("output_type", config.OutputType)
	return nil
}

// The return value of this function will be saved to the state during import and refresh, and used for diff during plan and apply.
func resourceAlicloudLogtailConfigRead(d *schema.ResourceData, meta interface{}) error {
	split := strings.Split(d.Id(), COLON_SEPARATED)
	config, err := getConfig(d, meta)
	if err != nil {
		if isLogtailConfigUnconvertable(err) {
			return unconvertablePipelineConfigError(split)
		}
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		d.Set("last_modify_time", "")
		return errs.WrapError(err)
	}

	// Determine if there is "last_modify_time" in the state, if yes, then retrieve it; otherwise, leave it empty.
	var lastModifyTimeOld string
	if val, ok := d.GetOk("last_modify_time"); ok {
		lastModifyTimeOld = val.(string)
	}
	// Because the server will return redundant parameters, we filter here
	inputDetail := d.Get("input_detail").(string)
	var oMap map[string]interface{}
	json.Unmarshal([]byte(inputDetail), &oMap)
	nMap := config.InputDetail.(map[string]interface{})
	// The "[Warning!]" placeholder check is not dead code: it is reachable when a
	// config that was unconvertable when an older provider version imported it (and
	// stored the placeholder in input_detail) has been converted back to a normal
	// logtail config on the server. A config that is still unconvertable already
	// failed with the explicit pipeline-config error above. The guard is needed
	// because unmarshalling the non-JSON placeholder leaves oMap nil, which would
	// otherwise filter out every server-side parameter below.
	if inputDetail != "" && !strings.HasPrefix(inputDetail, "[Warning!]") {
		for nk := range nMap {
			if _, ok := oMap[nk]; !ok {
				delete(nMap, nk)
			}
		}
	}
	nMapJson, err := json.Marshal(nMap)
	if err != nil {
		d.Set("last_modify_time", "")
		return errs.WrapError(err)
	}
	lastModifyTimeNew := strconv.Itoa(int(config.LastModifyTime))
	if len(lastModifyTimeOld) == 0 {
		// When Terraform is upgraded from a lower version or when executing terraform import, if lastModifyTimeOld is empty, set input_detail to the server-side config's input_detail.
		d.Set("input_detail", string(nMapJson))
	} else if lastModifyTimeNew != lastModifyTimeOld {
		// If the last_modify_time in state is different from that on the server, it means that the server configuration has been changed. The input_detail of input needs to be set as the input_detail of the server configuration.
		d.Set("input_detail", string(nMapJson))
	} else {
		// If the last_modify_time in state is the same as that on the server, it means that there is no change in the server configuration. The input_detail and state remain consistent.
		d.Set("input_detail", inputDetail)
	}
	d.Set("last_modify_time", lastModifyTimeNew)
	d.Set("project", split[0])
	d.Set("name", config.Name)
	d.Set("logstore", split[1])
	d.Set("input_type", config.InputType)
	d.Set("log_sample", config.LogSample)
	d.Set("output_type", config.OutputType)
	return nil
}

func resourceAlicloudLogtailConfiglUpdate(d *schema.ResourceData, meta interface{}) error {
	parts, err := helper.ParseResourceId(d.Id(), 3)
	if err != nil {
		return errs.WrapError(err)
	}

	update := false
	if d.HasChange("log_sample") {
		update = true
	}
	if d.HasChange("input_detail") {
		update = true
	}
	if d.HasChange("input_type") {
		update = true
	}
	if update {
		logconfig := &sls.LogConfig{
			InputType: d.Get("input_type").(string),
		}
		inputConfigInputDetail := make(map[string]interface{})
		data := d.Get("input_detail").(string)
		conver_err := json.Unmarshal([]byte(data), &inputConfigInputDetail)
		if conver_err != nil {
			old, _ := d.GetChange("input_detail")
			d.Set("input_detail", old)
			return errs.WrapError(conver_err)
		}
		sls.AddNecessaryInputConfigField(inputConfigInputDetail)
		covertInput, covertErr := assertInputDetailType(inputConfigInputDetail, logconfig)
		if covertErr != nil {
			old, _ := d.GetChange("input_detail")
			d.Set("input_detail", old)
			return errs.WrapError(covertErr)
		}
		logconfig.InputDetail = covertInput

		client := meta.(*connectivity.AliyunClient)
		var requestInfo *sls.Client
		params := &sls.LogConfig{
			Name:        parts[2],
			LogSample:   d.Get("log_sample").(string),
			InputType:   d.Get("input_type").(string),
			OutputType:  d.Get("output_type").(string),
			InputDetail: logconfig.InputDetail,
			OutputDetail: sls.OutputDetail{
				ProjectName:  d.Get("project").(string),
				LogStoreName: d.Get("logstore").(string),
			},
		}
		raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			requestInfo = slsClient
			return nil, slsClient.UpdateConfig(parts[0], params)
		})
		if err != nil {
			old, _ := d.GetChange("input_detail")
			d.Set("input_detail", old)
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "UpdateConfig", errs.AliyunLogGoSdkERROR)
		}
		if logs.DebugOn() {
			logs.AddDebug("UpdateConfig", raw, requestInfo, map[string]interface{}{
				"project": parts[0],
				"config":  params,
			})
		}
	}
	return resourceAlicloudLogtailConfigSave(d, meta)
}

func resourceAlicloudLogtailConfigDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	logService := Service{client}
	parts, err := helper.ParseResourceId(d.Id(), 3)
	if err != nil {
		return errs.WrapError(err)
	}
	var requestInfo *sls.Client
	err = retry.Retry(3*time.Minute, func() *retry.RetryError {
		raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			requestInfo = slsClient
			return nil, slsClient.DeleteConfig(parts[0], parts[2])
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{errs.LogClientTimeout}) {
				time.Sleep(5 * time.Second)
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		if logs.DebugOn() {
			logs.AddDebug("DeleteConfig", raw, requestInfo, map[string]string{
				"project": parts[0],
				"config":  parts[2],
			})
		}
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ProjectNotExist", "LogStoreNotExist", "ConfigNotExist"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteConfig", errs.AliyunLogGoSdkERROR)
	}
	return errs.WrapError(logService.WaitForLogtailConfig(d.Id(), Deleted, DefaultTimeout))
}

// This function is used to assert and convert the type to sls.LogConfig
func assertInputDetailType(inputConfigInputDetail map[string]interface{}, logconfig *sls.LogConfig) (sls.InputDetailInterface, error) {
	if inputConfigInputDetail["logType"] == "json_log" {
		JSONConfigInputDetail, ok := sls.ConvertToJSONConfigInputDetail(inputConfigInputDetail)
		if ok != true {
			return nil, errs.WrapError(errs.Error("covert to JSONConfigInputDetail false "))
		}
		logconfig.InputDetail = JSONConfigInputDetail
	}
	if inputConfigInputDetail["logType"] == "apsara_log" {
		ApsaraLogConfigInputDetail, ok := sls.ConvertToApsaraLogConfigInputDetail(inputConfigInputDetail)
		if ok != true {
			return nil, errs.WrapError(errs.Error("covert to JSONConfigInputDetail false "))
		}
		logconfig.InputDetail = ApsaraLogConfigInputDetail
	}

	if inputConfigInputDetail["logType"] == "common_reg_log" {
		RegexConfigInputDetail, ok := sls.ConvertToRegexConfigInputDetail(inputConfigInputDetail)
		if ok != true {
			return nil, errs.WrapError(errs.Error("covert to JSONConfigInputDetail false "))
		}
		logconfig.InputDetail = RegexConfigInputDetail
	}
	if inputConfigInputDetail["logType"] == "delimiter_log" {
		DelimiterConfigInputDetail, ok := sls.ConvertToDelimiterConfigInputDetail(inputConfigInputDetail)
		if ok != true {
			return nil, errs.WrapError(errs.Error("covert to JSONConfigInputDetail false "))
		}
		logconfig.InputDetail = DelimiterConfigInputDetail
	}
	if logconfig.InputType == "plugin" {
		PluginLogConfigInputDetail, ok := sls.ConvertToPluginLogConfigInputDetail(inputConfigInputDetail)
		if ok != true {
			return nil, errs.WrapError(errs.Error("covert to JSONConfigInputDetail false "))
		}
		logconfig.InputDetail = PluginLogConfigInputDetail
	}
	return logconfig.InputDetail, nil
}
