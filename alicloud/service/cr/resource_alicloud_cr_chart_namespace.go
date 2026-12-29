package cr

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudCrChartNamespace() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudCrChartNamespaceCreate,
		Read:   resourceAlicloudCrChartNamespaceRead,
		Update: resourceAlicloudCrChartNamespaceUpdate,
		Delete: resourceAlicloudCrChartNamespaceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"auto_create_repo": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"chart_namespace_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				ConflictsWith: []string{"namespace_name"},
				AtLeastOneOf:  []string{"chart_namespace_name", "namespace_name"},
			},
			"default_repo_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"PRIVATE", "PUBLIC"}, false),
			},
			"instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"namespace_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				Deprecated:    "Field `namespace_name` has been deprecated from provider version 2.9.0. Use `chart_namespace_name` instead.",
				ConflictsWith: []string{"chart_namespace_name"},
				AtLeastOneOf:  []string{"chart_namespace_name", "namespace_name"},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAlicloudCrChartNamespaceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateChartNamespace"
	request := make(map[string]interface{})
	var err error
	if v, ok := chartNamespaceAutoCreateRepoRawConfig(d.GetRawConfig()); ok {
		request["AutoCreateRepo"] = v
	}
	if v, ok := d.GetOk("default_repo_type"); ok {
		request["DefaultRepoType"] = v
	}
	request["InstanceId"] = d.Get("instance_id")
	namespaceName := d.Get("chart_namespace_name").(string)
	if namespaceName == "" {
		namespaceName = d.Get("namespace_name").(string)
	}
	request["NamespaceName"] = namespaceName
	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("cr", "2018-12-01", action, nil, request, false)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cr_chart_namespace", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(request["InstanceId"], ":", request["NamespaceName"]))
	return resourceAlicloudCrChartNamespaceRead(d, meta)
}
func resourceAlicloudCrChartNamespaceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	crService := CrService{client}
	object, err := crService.DescribeCrChartNamespace(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cr_chart_namespace crService.DescribeCrChartNamespace Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("instance_id", parts[0])
	d.Set("namespace_name", parts[1])
	d.Set("chart_namespace_name", parts[1])
	d.Set("auto_create_repo", object["AutoCreateRepo"])
	d.Set("default_repo_type", object["DefaultRepoType"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	return nil
}

func chartNamespaceAutoCreateRepoRawConfig(raw cty.Value) (bool, bool) {
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute("auto_create_repo") {
		return false, false
	}
	v := raw.GetAttr("auto_create_repo")
	if v.IsNull() || !v.IsKnown() || v.Type() != cty.Bool {
		return false, false
	}
	return v.True(), true
}

func resourceAlicloudCrChartNamespaceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var err error
	var response map[string]interface{}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	update := false
	request := map[string]interface{}{
		"InstanceId":    parts[0],
		"NamespaceName": parts[1],
	}
	request["RegionId"] = client.RegionId
	if d.HasChange("auto_create_repo") {
		update = true
		if v, ok := chartNamespaceAutoCreateRepoRawConfig(d.GetRawConfig()); ok {
			request["AutoCreateRepo"] = v
		}
	}
	if d.HasChange("default_repo_type") {
		update = true
		if v, ok := d.GetOk("default_repo_type"); ok {
			request["DefaultRepoType"] = v
		}
	}
	if update {
		action := "UpdateChartNamespace"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("cr", "2018-12-01", action, nil, request, false)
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
	return resourceAlicloudCrChartNamespaceRead(d, meta)
}
func resourceAlicloudCrChartNamespaceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	action := "DeleteChartNamespace"
	var response map[string]interface{}
	request := map[string]interface{}{
		"InstanceId":    parts[0],
		"NamespaceName": parts[1],
	}

	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("cr", "2018-12-01", action, nil, request, false)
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
	return nil
}
