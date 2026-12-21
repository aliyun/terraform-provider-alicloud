package ga

import (
	"fmt"
	"log"
	"strings"
	"time"

	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAliCloudGaBandwidthPackageAttachment() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudGaBandwidthPackageAttachmentCreate,
		Read:   resourceAliCloudGaBandwidthPackageAttachmentRead,
		Update: resourceAliCloudGaBandwidthPackageAttachmentUpdate,
		Delete: resourceAliCloudGaBandwidthPackageAttachmentDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"accelerator_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"bandwidth_package_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"accelerators": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func validateGaBandwidthPackageAttachmentId(field, value string) error {
	if value == "" || value == "<nil>" || strings.TrimSpace(value) == "" {
		return fmt.Errorf("alicloud_ga_bandwidth_package_attachment: %s must not be empty", field)
	}
	if strings.TrimSpace(value) != value {
		return fmt.Errorf("alicloud_ga_bandwidth_package_attachment: %s must not contain leading or trailing whitespace: %q", field, value)
	}
	if strings.Contains(value, ":") {
		return fmt.Errorf("alicloud_ga_bandwidth_package_attachment: invalid resource id: %s %q", field, value)
	}
	return nil
}

func resourceAliCloudGaBandwidthPackageAttachmentCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	gaService := Service{client}
	var response map[string]interface{}
	action := "BandwidthPackageAddAccelerator"
	request := make(map[string]interface{})
	var err error

	request["RegionId"] = client.RegionId
	request["AcceleratorId"] = d.Get("accelerator_id")
	request["BandwidthPackageId"] = d.Get("bandwidth_package_id")

	acceleratorId := fmt.Sprint(request["AcceleratorId"])
	if err := validateGaBandwidthPackageAttachmentId("accelerator_id", acceleratorId); err != nil {
		return err
	}
	bandwidthPackageId := fmt.Sprint(request["BandwidthPackageId"])
	if err := validateGaBandwidthPackageAttachmentId("bandwidth_package_id", bandwidthPackageId); err != nil {
		return err
	}

	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("Ga", "2019-11-20", action, nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"StateError.BandwidthPackage", "StateError.Accelerator", "GreaterThanGa.IpSetBandwidth", "BandwidthIllegal.BandwidthPackage", "NotExist.BasicBandwidthPackage"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ga_bandwidth_package_attachment", action, errs.AlibabaCloudSdkGoERROR)
	}

	// The request parameters are already validated, so the resource identity is
	// known without relying on the optional BandwidthPackageId response echo.
	d.SetId(fmt.Sprintf("%s:%s", acceleratorId, bandwidthPackageId))

	stateConf := helper.BuildStateConf([]string{}, []string{"binded"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, gaService.GaBandwidthPackageAttachmentStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudGaBandwidthPackageAttachmentRead(d, meta)
}

func resourceAliCloudGaBandwidthPackageAttachmentRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	gaService := Service{client}

	if !strings.Contains(d.Id(), ":") {
		d.SetId(fmt.Sprintf("%v:%v", d.Get("accelerator_id"), d.Id()))
	}

	object, err := gaService.DescribeGaBandwidthPackageAttachment(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ga_bandwidth_package_attachment gaService.DescribeGaBandwidthPackageAttachment Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("accelerator_id", parts[0])
	d.Set("bandwidth_package_id", parts[1])
	d.Set("accelerators", []string{parts[0]})
	d.Set("status", object["State"])

	return nil
}

func resourceAliCloudGaBandwidthPackageAttachmentUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	gaService := Service{client}
	var response map[string]interface{}
	update := false

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	request := map[string]interface{}{
		"RegionId":      client.RegionId,
		"AcceleratorId": parts[0],
	}

	if d.HasChange("bandwidth_package_id") {
		update = true
	}
	oldValue, newValue := d.GetChange("bandwidth_package_id")
	oldBandwidthPackageId := oldValue.(string)
	newBandwidthPackageId := newValue.(string)
	request["BandwidthPackageId"] = newBandwidthPackageId
	request["TargetBandwidthPackageId"] = oldBandwidthPackageId

	if update {
		if err := validateGaBandwidthPackageAttachmentId("bandwidth_package_id", newBandwidthPackageId); err != nil {
			return err
		}
		action := "ReplaceBandwidthPackage"
		var err error

		runtime := util.RuntimeOptions{}
		runtime.SetAutoretry(true)
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Ga", "2019-11-20", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"StateError.BandwidthPackage", "StateError.Accelerator", "GreaterThanGa.IpSetBandwidth", "BandwidthIllegal.BandwidthPackage", "NotExist.BasicBandwidthPackage"}) || helper.NeedRetry(err) {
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

		d.SetId(fmt.Sprintf("%v:%v", parts[0], request["BandwidthPackageId"]))

		stateConf := helper.BuildStateConf([]string{}, []string{"binded"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, gaService.GaBandwidthPackageAttachmentStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	return resourceAliCloudGaBandwidthPackageAttachmentRead(d, meta)
}

func resourceAliCloudGaBandwidthPackageAttachmentDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	gaService := Service{client}
	action := "BandwidthPackageRemoveAccelerator"
	var response map[string]interface{}

	var err error

	if !strings.Contains(d.Id(), ":") {
		d.SetId(fmt.Sprintf("%v:%v", d.Get("accelerator_id"), d.Id()))
	}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	request := map[string]interface{}{
		"RegionId":           client.RegionId,
		"AcceleratorId":      parts[0],
		"BandwidthPackageId": parts[1],
	}

	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err = client.RpcPost("Ga", "2019-11-20", action, nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"StateError.BandwidthPackage", "StateError.Accelerator", "BindExist.CrossDomain", "Exist.EndpointGroup", "Exist.IpSet", "BandwidthPackageCannotUnbind.HasCrossRegion", "BandwidthPackageCannotUnbind.IpSet", "BandwidthPackageCannotUnbind.EndpointGroup"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"NotExist.BandwidthPackage", "Exist.EndpointGroup"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, gaService.GaBandwidthPackageAttachmentStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
