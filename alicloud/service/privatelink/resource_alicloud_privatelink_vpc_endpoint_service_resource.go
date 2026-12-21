// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package privatelink

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceVpcEndpointServiceResource() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudPrivateLinkVpcEndpointServiceResourceCreate,
		Read:   resourceAliCloudPrivateLinkVpcEndpointServiceResourceRead,
		Update: resourceAliCloudPrivateLinkVpcEndpointServiceResourceUpdate,
		Delete: resourceAliCloudPrivateLinkVpcEndpointServiceResourceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"auto_allocated_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"ip": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"related_deprecated_endpoint_count": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"related_endpoint_count": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"resource_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"resource_support_ipv6": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"resource_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"slb", "alb", "nlb", "gwlb"}, false),
			},
			"service_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudPrivateLinkVpcEndpointServiceResourceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	startedAt := time.Now()
	createTimeout := d.Timeout(schema.TimeoutCreate)

	action := "AttachResourceToVpcEndpointService"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["ResourceId"] = d.Get("resource_id")
	request["ServiceId"] = d.Get("service_id")
	request["ZoneId"] = d.Get("zone_id")
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	request["ResourceType"] = d.Get("resource_type")
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"EndpointServiceOperationDenied", "ConcurrentCallNotSupported"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_resource", action, errs.AlibabaCloudSdkGoERROR)
	}

	if d.Get("resource_type") == "slb" {
		d.SetId(fmt.Sprintf("%v:%v", request["ServiceId"], request["ResourceId"]))
	} else {
		d.SetId(fmt.Sprintf("%v:%v:%v", request["ServiceId"], request["ResourceId"], request["ZoneId"]))
	}

	privateLinkServiceV2 := PrivateLinkServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("resource_id"))}, d.Timeout(schema.TimeoutCreate), 5*time.Second, privateLinkServiceV2.PrivateLinkVpcEndpointServiceResourceStateRefreshFunc(d.Id(), "ResourceId", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// AttachResourceToVpcEndpointService has no auto-allocation parameter, so a
	// configured value is applied right after the resource shows up. Reuse the
	// remaining create budget instead of stacking another full timeout on top
	// of the attach and wait budgets.
	if privateLinkVpcEndpointServiceResourceAutoAllocatedConfigured(d) {
		remaining := createTimeout - time.Since(startedAt)
		if remaining <= 0 {
			return errs.WrapErrorf(fmt.Errorf("create timeout reached before applying auto_allocated_enabled for %s", d.Id()), errs.DefaultErrorMsg, d.Id(), "UpdateVpcEndpointServiceResourceAttribute", errs.AlibabaCloudSdkGoERROR)
		}
		if err := updatePrivateLinkVpcEndpointServiceResourceAutoAllocated(client, d, remaining); err != nil {
			return err
		}
	}

	return resourceAliCloudPrivateLinkVpcEndpointServiceResourceRead(d, meta)
}

func resourceAliCloudPrivateLinkVpcEndpointServiceResourceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	privateLinkServiceV2 := PrivateLinkServiceV2{client}

	objectRaw, err := privateLinkServiceV2.DescribePrivateLinkVpcEndpointServiceResource(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_privatelink_vpc_endpoint_service_resource DescribePrivateLinkVpcEndpointServiceResource Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	if objectRaw["RegionId"] != nil {
		d.Set("region_id", objectRaw["RegionId"])
	}
	if objectRaw["ResourceType"] != nil {
		d.Set("resource_type", objectRaw["ResourceType"])
	}
	if objectRaw["ResourceId"] != nil {
		d.Set("resource_id", objectRaw["ResourceId"])
	}
	if objectRaw["ZoneId"] != nil {
		d.Set("zone_id", objectRaw["ZoneId"])
	}
	if objectRaw["VpcId"] != nil {
		d.Set("vpc_id", objectRaw["VpcId"])
	}
	if objectRaw["VSwitchId"] != nil {
		d.Set("vswitch_id", objectRaw["VSwitchId"])
	}
	if objectRaw["Ip"] != nil {
		d.Set("ip", objectRaw["Ip"])
	}
	if objectRaw["AutoAllocatedEnabled"] != nil {
		d.Set("auto_allocated_enabled", objectRaw["AutoAllocatedEnabled"])
	}
	if objectRaw["ResourceSupportIPv6"] != nil {
		d.Set("resource_support_ipv6", objectRaw["ResourceSupportIPv6"])
	}
	if objectRaw["RelatedEndpointCount"] != nil {
		d.Set("related_endpoint_count", objectRaw["RelatedEndpointCount"])
	}
	if objectRaw["RelatedDeprecatedEndpointCount"] != nil {
		d.Set("related_deprecated_endpoint_count", objectRaw["RelatedDeprecatedEndpointCount"])
	}

	parts := strings.Split(d.Id(), ":")
	d.Set("service_id", parts[0])

	return nil
}

func resourceAliCloudPrivateLinkVpcEndpointServiceResourceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	if d.HasChange("auto_allocated_enabled") {
		if err := updatePrivateLinkVpcEndpointServiceResourceAutoAllocated(client, d, d.Timeout(schema.TimeoutUpdate)); err != nil {
			return err
		}
	}

	return resourceAliCloudPrivateLinkVpcEndpointServiceResourceRead(d, meta)
}

func privateLinkVpcEndpointServiceResourceAutoAllocatedConfigured(d *schema.ResourceData) bool {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || rawConfig.IsNull() {
		return false
	}
	// A value that is still unknown at plan time is still configured; the
	// apply-time value is the one sent.
	return !rawConfig.GetAttr("auto_allocated_enabled").IsNull()
}

func updatePrivateLinkVpcEndpointServiceResourceAutoAllocated(apiClient *client.AliyunClient, d *schema.ResourceData, timeout time.Duration) error {
	parts := strings.Split(d.Id(), ":")
	// A malformed import ID reaches Update, so keep the guard rather than
	// indexing below it.
	if len(parts) < 2 || len(parts) > 3 {
		return errs.WrapError(fmt.Errorf("invalid Resource Id %s. Expected parts' length %d or %d, got %d", d.Id(), 2, 3, len(parts)))
	}
	action := "UpdateVpcEndpointServiceResourceAttribute"
	request := map[string]interface{}{
		"RegionId":             apiClient.RegionId,
		"ServiceId":            parts[0],
		"ResourceId":           parts[1],
		"AutoAllocatedEnabled": d.Get("auto_allocated_enabled"),
		"DryRun":               d.Get("dry_run"),
		"ClientToken":          helper.BuildClientToken(action),
	}
	if len(parts) == 3 {
		request["ZoneId"] = parts[2]
	}

	policy := helper.DefaultWritePolicy().WithExtraCodes("EndpointServiceOperationDenied", "ConcurrentCallNotSupported", "SystemBusy")
	response, err := helper.RetryWithPolicy(context.Background(), timeout, policy, func() (map[string]interface{}, error) {
		return apiClient.RpcPost("Privatelink", "2020-04-15", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

func resourceAliCloudPrivateLinkVpcEndpointServiceResourceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	action := "DetachResourceFromVpcEndpointService"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["ResourceId"] = parts[1]
	request["ServiceId"] = parts[0]
	if len(parts) == 3 {
		request["ZoneId"] = parts[2]
	}
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	request["ResourceType"] = d.Get("resource_type")
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Privatelink", "2020-04-15", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"EndpointServiceConnectionDependence", "ConcurrentCallNotSupported"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	privateLinkServiceV2 := PrivateLinkServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, privateLinkServiceV2.PrivateLinkVpcEndpointServiceResourceStateRefreshFunc(d.Id(), "ResourceId", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
