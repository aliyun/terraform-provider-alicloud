package sls

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	ctyjson "github.com/hashicorp/go-cty/cty/json"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudSlsLogtailConfig() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudSlsLogtailConfigCreate,
		Read:   resourceAliCloudSlsLogtailConfigRead,
		Update: resourceAliCloudSlsLogtailConfigUpdate,
		Delete: resourceAliCloudSlsLogtailConfigDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ForceNew:         true,
				DiffSuppressFunc: logtailConfigTimestampDiffSuppress,
			},
			"input_detail": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(_, old, new string, _ *schema.ResourceData) bool {
					var a, b ctyjson.SimpleJSONValue
					if json.Unmarshal([]byte(old), &a) != nil || json.Unmarshal([]byte(new), &b) != nil {
						return false
					}
					return a.RawEquals(b.Value)
				},
			},
			"input_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"plugin", "file"}, false),
			},
			"last_modify_time": {
				Type:             schema.TypeInt,
				Optional:         true,
				Computed:         true,
				ForceNew:         true,
				DiffSuppressFunc: logtailConfigTimestampDiffSuppress,
			},
			"log_sample": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"logtail_config_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"output_detail": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"logstore_name": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"telemetry_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"endpoint": {
							Type:             schema.TypeString,
							Optional:         true,
							Computed:         true,
							ForceNew:         true,
							DiffSuppressFunc: logtailConfigOutputEndpointDiffSuppress,
						},
						"region": {
							Type:             schema.TypeString,
							Optional:         true,
							Computed:         true,
							ForceNew:         true,
							DiffSuppressFunc: logtailConfigOutputRegionDiffSuppress,
						},
					},
				},
			},
			"output_type": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"project_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func decodeSLSLogtailInputDetail(value string) (map[string]json.RawMessage, error) {
	var detail map[string]json.RawMessage
	if err := json.Unmarshal([]byte(value), &detail); err != nil {
		return nil, fmt.Errorf("input_detail must be a JSON object: %w", err)
	}
	if detail == nil {
		return nil, fmt.Errorf("input_detail must be a JSON object")
	}
	return detail, nil
}

func logSLSLogtailConfigAction(action, project, config string) {
	logs.AddDebug(action, fmt.Sprintf("project=%q config=%q", project, config))
}

func resourceAliCloudSlsLogtailConfigCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "/configs"
	var request map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	hostMap := make(map[string]*string)
	var err error
	request = make(map[string]interface{})
	hostMap["project"] = helper.StringPointer(d.Get("project_name").(string))
	if v, ok := d.GetOk("logtail_config_name"); ok {
		request["configName"] = v
	}

	if v, ok := d.GetOk("log_sample"); ok {
		request["logSample"] = v
	}
	request["inputType"] = d.Get("input_type")
	if inputDetail, ok := d.GetOk("input_detail"); ok {
		detail, err := decodeSLSLogtailInputDetail(inputDetail.(string))
		if err != nil {
			return err
		}
		request["inputDetail"] = detail
	}
	request["outputType"] = d.Get("output_type")
	if v, ok := d.GetOk("create_time"); ok {
		request["createTime"] = v
	}
	objectDataLocalMap := make(map[string]interface{})

	if v := d.Get("output_detail"); v != nil {
		endpoint1, _ := jsonpath.Get("$[0].endpoint", v)
		if endpoint1 != nil && endpoint1 != "" {
			objectDataLocalMap["endpoint"] = endpoint1
		}
		region1, _ := jsonpath.Get("$[0].region", v)
		if region1 != nil && region1 != "" {
			objectDataLocalMap["region"] = region1
		}
		logstoreName1, _ := jsonpath.Get("$[0].logstore_name", v)
		if logstoreName1 != nil && logstoreName1 != "" {
			objectDataLocalMap["logstoreName"] = logstoreName1
		}
		telemetryType1, _ := jsonpath.Get("$[0].telemetry_type", v)
		if telemetryType1 != nil && telemetryType1 != "" {
			objectDataLocalMap["telemetryType"] = telemetryType1
		}

		request["outputDetail"] = objectDataLocalMap
	}

	if v, ok := d.GetOkExists("last_modify_time"); ok {
		request["lastModifyTime"] = v
	}
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		_, err = client.Do("Sls", helper.RoaParam("POST", "2020-12-30", "CreateConfig", action), query, body, nil, hostMap, false)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logSLSLogtailConfigAction("CreateConfig", *hostMap["project"], d.Get("logtail_config_name").(string))

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_sls_logtail_config", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", *hostMap["project"], request["configName"]))

	return resourceAliCloudSlsLogtailConfigRead(d, meta)
}

func resourceAliCloudSlsLogtailConfigRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slsServiceV2 := Service{client}

	objectRaw, err := slsServiceV2.DescribeSlsLogtailConfig(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_sls_logtail_config DescribeSlsLogtailConfig Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["createTime"])
	if detail := objectRaw["inputDetail"]; detail != nil {
		raw, err := json.Marshal(detail)
		if err != nil {
			return errs.WrapError(err)
		}
		if err := d.Set("input_detail", string(raw)); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Set("input_type", objectRaw["inputType"])
	d.Set("last_modify_time", objectRaw["lastModifyTime"])
	d.Set("log_sample", objectRaw["logSample"])
	d.Set("output_type", objectRaw["outputType"])
	d.Set("logtail_config_name", objectRaw["configName"])

	outputDetailMaps := make([]map[string]interface{}, 0)
	outputDetailMap := make(map[string]interface{})
	outputDetailRaw, _ := objectRaw["outputDetail"].(map[string]interface{})
	if len(outputDetailRaw) > 0 {
		outputDetailMap["endpoint"] = outputDetailRaw["endpoint"]
		outputDetailMap["logstore_name"] = outputDetailRaw["logstoreName"]
		outputDetailMap["region"] = outputDetailRaw["region"]
		outputDetailMap["telemetry_type"] = outputDetailRaw["telemetryType"]

		outputDetailMaps = append(outputDetailMaps, outputDetailMap)
	}
	if err := d.Set("output_detail", outputDetailMaps); err != nil {
		return err
	}

	parts := strings.Split(d.Id(), ":")
	d.Set("project_name", parts[0])

	return nil
}

func resourceAliCloudSlsLogtailConfigUpdate(d *schema.ResourceData, meta interface{}) error {
	if !d.HasChanges("input_detail", "log_sample") {
		return resourceAliCloudSlsLogtailConfigRead(d, meta)
	}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	client := meta.(*client.AliyunClient)
	service := Service{client}
	current, err := service.DescribeSlsLogtailConfig(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	body := map[string]interface{}{"configName": parts[1]}
	for _, key := range []string{"inputType", "inputDetail", "outputType", "outputDetail", "logSample"} {
		if value := current[key]; value != nil {
			body[key] = value
		}
	}
	if d.HasChange("input_detail") {
		detail, err := decodeSLSLogtailInputDetail(d.Get("input_detail").(string))
		if err != nil {
			return err
		}
		body["inputDetail"] = detail
	}
	if d.HasChange("log_sample") {
		body["logSample"] = d.Get("log_sample")
	}

	hostMap := map[string]*string{"project": helper.StringPointer(parts[0])}
	action := "/configs/" + parts[1]
	_, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.Do("Sls", helper.RoaParam("PUT", "2020-12-30", "UpdateConfig", action), nil, body, nil, hostMap, false)
	})
	logSLSLogtailConfigAction("UpdateConfig", parts[0], parts[1])
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "UpdateConfig", errs.AlibabaCloudSdkGoERROR)
	}
	return resourceAliCloudSlsLogtailConfigRead(d, meta)
}

func resourceAliCloudSlsLogtailConfigDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	configName := parts[1]
	action := fmt.Sprintf("/configs/%s", configName)
	query := make(map[string]*string)
	hostMap := make(map[string]*string)
	var err error
	hostMap["project"] = helper.StringPointer(parts[0])

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		_, err = client.Do("Sls", helper.RoaParam("DELETE", "2020-12-30", "DeleteConfig", action), query, nil, nil, hostMap, false)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logSLSLogtailConfigAction("DeleteConfig", parts[0], configName)

	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// SLS owns creation and modification timestamps and overwrites configured values.
func logtailConfigTimestampDiffSuppress(_, old, new string, d *schema.ResourceData) bool {
	return old != new && d != nil && d.Id() != ""
}

// SLS may normalize generic output endpoints and regions to an availability-zone-qualified form.
func logtailConfigOutputEndpointDiffSuppress(_, old, new string, _ *schema.ResourceData) bool {
	oldEndpoint, oldWithZone := splitLogtailConfigEndpoint(old)
	newEndpoint, newWithZone := splitLogtailConfigEndpoint(new)
	return old == new || oldWithZone && !newWithZone && oldEndpoint == newEndpoint
}

func logtailConfigOutputRegionDiffSuppress(_, old, new string, _ *schema.ResourceData) bool {
	oldRegion, oldWithZone := splitLogtailConfigRegion(old)
	newRegion, newWithZone := splitLogtailConfigRegion(new)
	return old == new || oldWithZone && !newWithZone && oldRegion == newRegion
}

func splitLogtailConfigEndpoint(endpoint string) (string, bool) {
	dot := strings.Index(endpoint, ".")
	if dot < 0 {
		return endpoint, false
	}
	suffix := endpoint[dot+1:]
	if suffix != "log.aliyuncs.com" && suffix != "log.alibabacloud.com" {
		return endpoint, false
	}
	host, withZone := stripLogtailConfigZone(endpoint[:dot])
	return host + endpoint[dot:], withZone
}

func splitLogtailConfigRegion(region string) (string, bool) {
	return stripLogtailConfigZone(region)
}

func stripLogtailConfigZone(value string) (string, bool) {
	parts := strings.Split(value, "-")
	if len(parts) < 3 {
		return value, false
	}
	zoneIndex := len(parts) - 1
	if len(parts[zoneIndex]) != 1 || parts[zoneIndex][0] < 'a' || parts[zoneIndex][0] > 'z' {
		zoneIndex--
	}
	if zoneIndex < 2 || len(parts[zoneIndex]) != 1 || parts[zoneIndex][0] < 'a' || parts[zoneIndex][0] > 'z' {
		return value, false
	}
	stripped := make([]string, 0, len(parts)-1)
	stripped = append(stripped, parts[:zoneIndex]...)
	stripped = append(stripped, parts[zoneIndex+1:]...)
	return strings.Join(stripped, "-"), true
}
