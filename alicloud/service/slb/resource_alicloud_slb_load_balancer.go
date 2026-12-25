package slb

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// slbLoadBalancerMaxTags is the maximum number of tags one CLB instance
// accepts, following the current Slb 2014-05-15 contract where both
// CreateLoadBalancer.Tag and TagResources take at most 20 tags.
const slbLoadBalancerMaxTags = 20

func ResourceLoadBalancer() *schema.Resource {
	return &schema.Resource{
		Create:        resourceLoadBalancerCreate,
		Read:          resourceLoadBalancerRead,
		Update:        resourceLoadBalancerUpdate,
		Delete:        resourceLoadBalancerDelete,
		CustomizeDiff: validateLoadBalancerTagsCount,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(9 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"address": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("address_type"); ok && v.(string) == "internet" {
						return true
					}
					return false
				},
			},
			"address_ip_version": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"ipv4", "ipv6"}, false),
				Default:      "ipv4",
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("address_type"); ok && v.(string) == "intranet" {
						return true
					}
					return false
				},
			},
			"address_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"internet", "intranet"}, false),
			},
			"bandwidth": {
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      1,
				ValidateFunc: validation.IntBetween(1, 5120),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if d.Get("internet_charge_type").(string) == "PayByTraffic" {
						return true
					}
					return false
				},
			},
			"delete_protection": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"off", "on"}, false),
				Default:      "off",
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "Subscription" {
						return true
					}
					return false
				},
			},
			"internet_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"PayByBandwidth", "PayByTraffic"}, true),
				Default:      "PayByTraffic",
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("address_type"); ok && v.(string) == "intranet" {
						return true
					}
					return false
				},
			},
			"load_balancer_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"name"},
			},
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'name' has been deprecated from provider version 1.123.1. New field 'load_balancer_name' instead",
				ConflictsWith: []string{"load_balancer_name"},
			},
			"load_balancer_spec": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validation.StringInSlice([]string{"slb.s1.small", "slb.s2.medium", "slb.s2.small", "slb.s3.large", "slb.s3.medium", "slb.s3.small", "slb.s4.large", "slb.lcu.elastic"}, false),
				ConflictsWith: []string{"specification"},
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("instance_charge_type"); ok && v.(string) == "PayByCLCU" {
						return true
					}
					return false
				},
			},
			"specification": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validation.StringInSlice([]string{"slb.s1.small", "slb.s2.medium", "slb.s2.small", "slb.s3.large", "slb.s3.medium", "slb.s3.small", "slb.s4.large", "slb.lcu.elastic"}, false),
				Deprecated:    "Field 'specification' has been deprecated from provider version 1.123.1. New field 'load_balancer_spec' instead",
				ConflictsWith: []string{"load_balancer_spec"},
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("instance_charge_type"); ok && v.(string) == "PayByCLCU" {
						return true
					}
					return false
				},
			},
			"master_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"modification_protection_reason": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("modification_protection_status"); ok && v.(string) == "NonProtection" {
						return true
					}
					return false
				},
			},
			"modification_protection_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"ConsoleProtection", "NonProtection"}, false),
			},
			"period": {
				Type:             schema.TypeInt,
				Optional:         true,
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
				ValidateFunc:     validation.Any(validation.IntBetween(1, 9), validation.IntInSlice([]int{12, 24, 36})),
			},
			"payment_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'Subscription' instance. When set to true, the instance is converted to 'PayAsYouGo' before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a Subscription instance.",
			},
			"instance_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"PayBySpec", "PayByCLCU"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); !ok || v.(string) == "PayAsYouGo" {
						return false
					}
					return true
				},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"slave_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"active", "inactive", "locked"}, false),
			},
			"tags": tags.TagsSchemaComputed(),
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("address_type"); ok && v.(string) == "internet" {
						return true
					}
					return false
				},
			},
		},
	}
}

// validateLoadBalancerTagsCount rejects configurations with more than
// slbLoadBalancerMaxTags tags during plan, so the provider fails before any
// OpenAPI call instead of relying on a partial backend-side rejection.
// Instances whose state already carries the same over-limit tags keep
// diffing cleanly, so unrelated updates are not locked out. The exemption
// compares the raw state Terraform sent instead of ResourceDiff.HasChange:
// on the SDK's requires-new second CustomizeDiff pass the flatmap state
// readers are reset, so HasChange reports a change even when the tags are
// unchanged. The exemption must not treat an unknown comparison result as
// equal: when the configuration tags carry unknown element values the
// equality is unknown, and go-cty panics when True() is called on an
// unknown bool, so only a known-and-true result exempts the instance.
func validateLoadBalancerTagsCount(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return nil
	}
	tagsAttr := rawConfig.GetAttr("tags")
	if !tagsAttr.IsKnown() || tagsAttr.IsNull() {
		return nil
	}
	if count := tagsAttr.LengthInt(); count > slbLoadBalancerMaxTags {
		if rawState := d.GetRawState(); rawState != cty.NilVal && rawState.IsKnown() && !rawState.IsNull() && rawState.Type().HasAttribute("tags") {
			if stateTags := rawState.GetAttr("tags"); stateTags.IsKnown() && !stateTags.IsNull() {
				if eq := stateTags.Equals(tagsAttr); eq.IsKnown() && eq.True() {
					return nil
				}
			}
		}
		return errs.Error("the tags can have a maximum of %d tags for every load balancer instance, but got %d", slbLoadBalancerMaxTags, count)
	}
	return nil
}

func isLoadBalancerCreateRetryable(err error) bool {
	return errs.IsExpectedErrors(err, []string{
		"OperationFailed.TokenIsProcessing",
		"SystemBusy",
		"SDK.ServerUnreachable",
		"QueryOrderError",
		"CreateOrderTimeout",
		"TradeSyncCreateSubError",
	}) || helper.NeedRetry(err)
}

func resourceLoadBalancerCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)
	var response map[string]interface{}
	action := "CreateLoadBalancer"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("address"); ok {
		request["Address"] = v
	}

	if v, ok := d.GetOk("address_ip_version"); ok {
		request["AddressIPVersion"] = v
	}

	if v, ok := d.GetOk("address_type"); ok {
		request["AddressType"] = v
	}

	if v, ok := d.GetOk("bandwidth"); ok {
		request["Bandwidth"] = v
	}

	if v, ok := d.GetOk("delete_protection"); ok {
		request["DeleteProtection"] = v
	}

	if v, ok := d.GetOk("internet_charge_type"); ok {
		request["InternetChargeType"] = convertSlbLoadBalancerInternetChargeTypeRequest(v.(string))
	}

	if v, ok := d.GetOk("load_balancer_name"); ok {
		request["LoadBalancerName"] = v
	} else if v, ok := d.GetOk("name"); ok {
		request["LoadBalancerName"] = v
	}

	if v, ok := d.GetOk("load_balancer_spec"); ok {
		request["LoadBalancerSpec"] = v
	} else if v, ok := d.GetOk("specification"); ok {
		request["LoadBalancerSpec"] = v
	}

	if v, ok := d.GetOk("master_zone_id"); ok {
		request["MasterZoneId"] = v
	}

	if v, ok := d.GetOk("modification_protection_reason"); ok {
		request["ModificationProtectionReason"] = v
	}

	if v, ok := d.GetOk("modification_protection_status"); ok {
		request["ModificationProtectionStatus"] = v
	}

	if v, ok := d.GetOk("payment_type"); ok {
		request["PayType"] = convertSlbLoadBalancerPaymentTypeRequest(v.(string))
	}
	if v, ok := d.GetOk("instance_charge_type"); ok {
		request["InstanceChargeType"] = v
	}
	if v, ok := request["PayType"]; ok && v.(string) == "PrePay" {
		period := 1
		if v, ok := d.GetOk("period"); ok {
			period = v.(int)
		}
		request["Duration"] = period
		request["PricingCycle"] = "Month"
		if period > 9 {
			request["Duration"] = period / 12
			request["PricingCycle"] = "Year"
		}
		request["AutoPay"] = true
	}
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("slave_zone_id"); ok {
		request["SlaveZoneId"] = v
	}

	// Tags are sent with CreateLoadBalancer so they are applied in the same call.
	// Later tag changes still go through TagResources/UntagResources in Update.
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	// vpc_id is Optional+Computed: on create an unset value is empty, so only an
	// explicit configuration is sent; otherwise VpcId is derived from vswitch_id below.
	if v, ok := d.GetOk("vpc_id"); ok {
		request["VpcId"] = v.(string)
	}

	vswitchId := helper.Trim(d.Get("vswitch_id").(string))
	if vswitchId != "" {
		vsw, err := slbService.DescribeVSwitchWithTeadsl(vswitchId)
		if err != nil {
			return errs.WrapError(err)
		}
		if _, ok := request["VpcId"]; !ok {
			request["VpcId"] = vsw["VpcId"]
		}
		request["VSwitchId"] = vswitchId
	}
	request["ClientToken"] = helper.BuildClientToken("CreateLoadBalancer")
	wait := helper.IncrementalWait(3*time.Second, 10*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Slb", "2014-05-15", action, nil, request, true)
		if err != nil {
			// Keep the legacy code inline for the breaking-change retry-code parser.
			if errs.IsExpectedErrors(err, []string{"OperationFailed.TokenIsProcessing"}) || isLoadBalancerCreateRetryable(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_slb_load_balancer", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["LoadBalancerId"]))
	stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, slbService.SlbLoadBalancerStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceLoadBalancerUpdate(d, meta)
}
func resourceLoadBalancerRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)
	object, err := slbService.DescribeSlbLoadBalancer(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_slb_load_balancer slbService.DescribeSlbLoadBalancer Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("address", object["Address"])
	d.Set("address_ip_version", object["AddressIPVersion"])
	d.Set("address_type", object["AddressType"])
	bandwidthVal, err := convert.FormatInt(object["Bandwidth"])
	if err != nil {
		return err
	}
	d.Set("bandwidth", bandwidthVal)
	d.Set("delete_protection", object["DeleteProtection"])
	d.Set("internet_charge_type", convertSlbLoadBalancerInternetChargeTypeResponse(object["InternetChargeType"]))
	d.Set("load_balancer_name", object["LoadBalancerName"])
	d.Set("name", object["LoadBalancerName"])
	d.Set("load_balancer_spec", object["LoadBalancerSpec"])
	d.Set("specification", object["LoadBalancerSpec"])
	d.Set("master_zone_id", object["MasterZoneId"])
	d.Set("modification_protection_reason", object["ModificationProtectionReason"])
	d.Set("modification_protection_status", object["ModificationProtectionStatus"])
	d.Set("payment_type", convertSlbLoadBalancerPaymentTypeResponse(object["PayType"]))
	d.Set("instance_charge_type", object["InstanceChargeType"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("slave_zone_id", object["SlaveZoneId"])
	d.Set("status", object["LoadBalancerStatus"])
	d.Set("vpc_id", object["VpcId"])
	d.Set("vswitch_id", object["VSwitchId"])

	listTagResourcesObject, err := slbService.ListTagResources(d.Id(), "instance")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(listTagResourcesObject))
	return nil
}
func resourceLoadBalancerUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)
	var response map[string]interface{}
	var err error
	d.Partial(true)

	// Tags configured at creation are already sent with CreateLoadBalancer.
	if d.HasChange("tags") && !d.IsNewResource() {
		if err := slbService.SetResourceTags(d, "instance"); err != nil {
			return errs.WrapError(err)
		}
	}
	if d.HasChange("status") {
		request := map[string]interface{}{
			"LoadBalancerId": d.Id(),
		}
		request["LoadBalancerStatus"] = d.Get("status")
		action := "SetLoadBalancerStatus"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	if !d.IsNewResource() && d.HasChange("delete_protection") {
		request := map[string]interface{}{
			"LoadBalancerId": d.Id(),
		}
		request["DeleteProtection"] = d.Get("delete_protection")
		request["RegionId"] = client.RegionId
		action := "SetLoadBalancerDeleteProtection"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update := false
	request := map[string]interface{}{
		"LoadBalancerId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("load_balancer_name") {
		update = true
		request["LoadBalancerName"] = d.Get("load_balancer_name")
	} else if !d.IsNewResource() && d.HasChange("name") {
		update = true
		request["LoadBalancerName"] = d.Get("name")
	}
	request["RegionId"] = client.RegionId
	if update {
		action := "SetLoadBalancerName"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	modifyLoadBalancerInstanceChargeTypeReq := map[string]interface{}{
		"LoadBalancerId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("instance_charge_type") {
		update = true
		modifyLoadBalancerInstanceChargeTypeReq["InstanceChargeType"] = d.Get("instance_charge_type")
	}
	modifyLoadBalancerInstanceChargeTypeReq["RegionId"] = client.RegionId
	if update {
		action := "ModifyLoadBalancerInstanceChargeType"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, modifyLoadBalancerInstanceChargeTypeReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, modifyLoadBalancerInstanceChargeTypeReq)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	modifyLoadBalancerInstanceSpecReq := map[string]interface{}{
		"LoadBalancerId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("load_balancer_spec") {
		update = true
		modifyLoadBalancerInstanceSpecReq["LoadBalancerSpec"] = d.Get("load_balancer_spec")
	} else if !d.IsNewResource() && d.HasChange("specification") {
		update = true
		modifyLoadBalancerInstanceSpecReq["LoadBalancerSpec"] = d.Get("specification")
	}
	modifyLoadBalancerInstanceSpecReq["RegionId"] = client.RegionId
	if update {
		action := "ModifyLoadBalancerInstanceSpec"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, modifyLoadBalancerInstanceSpecReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, modifyLoadBalancerInstanceSpecReq)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	setLoadBalancerModificationProtectionReq := map[string]interface{}{
		"LoadBalancerId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("modification_protection_status") {
		update = true
	}
	setLoadBalancerModificationProtectionReq["ModificationProtectionStatus"] = d.Get("modification_protection_status")
	setLoadBalancerModificationProtectionReq["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("modification_protection_reason") {
		update = true
		setLoadBalancerModificationProtectionReq["ModificationProtectionReason"] = d.Get("modification_protection_reason")
	}
	if update {
		action := "SetLoadBalancerModificationProtection"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, setLoadBalancerModificationProtectionReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, setLoadBalancerModificationProtectionReq)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	modifyLoadBalancerInternetSpecReq := map[string]interface{}{
		"LoadBalancerId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("bandwidth") {
		update = true
		modifyLoadBalancerInternetSpecReq["Bandwidth"] = d.Get("bandwidth")
	}
	if !d.IsNewResource() && d.HasChange("internet_charge_type") {
		update = true
		modifyLoadBalancerInternetSpecReq["InternetChargeType"] = d.Get("internet_charge_type")
	}
	modifyLoadBalancerInternetSpecReq["RegionId"] = client.RegionId
	if update {
		action := "ModifyLoadBalancerInternetSpec"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, modifyLoadBalancerInternetSpecReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, modifyLoadBalancerInternetSpecReq)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	modifyLoadBalancerPayTypeReq := map[string]interface{}{
		"LoadBalancerId": d.Id(),
	}
	modifyLoadBalancerPayTypeReq["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("payment_type") {
		update = true
		modifyLoadBalancerPayTypeReq["PayType"] = convertSlbLoadBalancerPaymentTypeRequest(d.Get("payment_type").(string))
	}
	if v, ok := modifyLoadBalancerPayTypeReq["PayType"]; ok && v.(string) == "PrePay" {
		period := 1
		if v, ok := d.GetOk("period"); ok {
			period = v.(int)
		}
		modifyLoadBalancerPayTypeReq["Duration"] = period
		modifyLoadBalancerPayTypeReq["PricingCycle"] = "Month"
		if period > 9 {
			modifyLoadBalancerPayTypeReq["Duration"] = period / 12
			modifyLoadBalancerPayTypeReq["PricingCycle"] = "Year"
		}
		modifyLoadBalancerPayTypeReq["AutoPay"] = true
	}
	if update {
		action := "ModifyLoadBalancerPayType"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, modifyLoadBalancerPayTypeReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, response, modifyLoadBalancerPayTypeReq)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	d.Partial(false)
	return resourceLoadBalancerRead(d, meta)
}
func resourceLoadBalancerDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)
	ctx := context.Background()
	if d.Get("payment_type").(string) == "Subscription" || d.Get("instance_charge_type").(string) == "Prepaid" {
		if !d.Get("force_delete").(bool) {
			return errs.WrapError(errs.Error("'Subscription' instance cannot be destroyed: please convert it to 'PayAsYouGo' (set payment_type = \"PayAsYouGo\" and re-apply), set 'force_delete' to true to convert it to 'PayAsYouGo' before deletion, or unsubscribe it in the console. To remove it from the state only, run 'terraform state rm'."))
		}
		// Conversion, confirmation, and deletion share a single delete budget; the regular PayAsYouGo path keeps its original timeout semantics.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d.Timeout(schema.TimeoutDelete))
		defer cancel()
		err := transformSlbLoadBalancerPayTypeForDelete(ctx, d, meta)
		if err != nil {
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"ResourceNotExists"}) {
				// A BSS conversion error does not prove that the SLB is gone; it must be confirmed through the SLB Describe API.
				confirmation := helper.BuildStateConf(nil, []string{"exists"}, d.Timeout(schema.TimeoutDelete), 0, func() (interface{}, string, error) {
					if ctx.Err() != nil {
						return nil, "", ctx.Err()
					}
					object, describeErr := slbService.DescribeSlbLoadBalancer(d.Id())
					return object, "exists", describeErr
				})
				_, describeErr := confirmation.WaitForStateContext(ctx)
				if errs.NotFoundError(describeErr) {
					return nil
				}
			}
			if ctx.Err() != nil {
				return errs.WrapErrorf(err, "failed to convert the 'Subscription' load balancer to 'PayAsYouGo' within the delete budget (%v); the load balancer may have been converted, please run 'terraform destroy' again", ctx.Err())
			}
			return errs.WrapError(err)
		}
	}
	action := "DeleteLoadBalancer"
	request := map[string]interface{}{
		"LoadBalancerId": d.Id(),
	}

	request["RegionId"] = client.RegionId
	_, err := helper.RetryWithPolicy(ctx, d.Timeout(schema.TimeoutDelete), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		response, err := client.RpcPost("Slb", "2014-05-15", action, nil, request, false)
		if err != nil {
			return nil, err
		}
		logs.AddDebug(action, response, request)
		return response, nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidLoadBalancerId.NotFound"}) {
			return nil
		}
		if ctx.Err() != nil {
			return errs.WrapErrorf(err, "failed to delete the load balancer within the delete budget after converting it to 'PayAsYouGo' (%v); please run 'terraform destroy' again", ctx.Err())
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, slbService.SlbLoadBalancerStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

// transformSlbLoadBalancerPayTypeForDelete converts a 'Subscription' load balancer
// to 'PayAsYouGo' so that the subsequent DeleteLoadBalancer can actually release it.
func transformSlbLoadBalancerPayTypeForDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	slbService := NewService(client)
	action := "ConvertChargeType"
	request := map[string]interface{}{
		"InstanceId":       d.Id(),
		"ProductCode":      "slb",
		"ProductType":      "",
		"SubscriptionType": "Subscription",
	}
	var endpoint string
	var switchEndpoint bool
	policy := helper.DefaultWritePolicy().WithExtraRetryable(func(err error) bool {
		return switchEndpoint && !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"})
	})
	_, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), policy, func() (map[string]interface{}, error) {
		switchEndpoint = false
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		response, err := client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, false, endpoint)
		if err != nil {
			if !client.IsInternationalAccount() && endpoint == "" && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				endpoint = config.BssOpenAPIEndpointInternational
				switchEndpoint = true
			}
			return nil, err
		}
		logs.AddDebug(action, response, request)
		if response["Success"] != true {
			return nil, fmt.Errorf("%s failed, response: %v", action, response)
		}
		return response, nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	refreshForDelete := func(field string) retry.StateRefreshFunc {
		return func() (interface{}, string, error) {
			if ctx.Err() != nil {
				return nil, "", ctx.Err()
			}
			object, err := slbService.DescribeSlbLoadBalancer(d.Id())
			if err != nil {
				return nil, "", errs.WrapError(err)
			}
			return object, fmt.Sprint(object[field]), nil
		}
	}
	// inactive is a stable state where traffic forwarding is stopped; whether the pay type has converged is still confirmed by the subsequent PayType wait.
	stateConf := helper.BuildStateConf([]string{}, []string{"active", "inactive"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, refreshForDelete("LoadBalancerStatus"))
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	// The billing method conversion is order-driven: DescribeLoadBalancerAttribute may
	// keep reporting the previous PayType until the conversion order takes effect, so
	// wait until it actually flips to PayOnDemand before deleting the load balancer.
	payTypeConf := helper.BuildStateConf([]string{}, []string{"PayOnDemand"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, refreshForDelete("PayType"))
	if _, err := payTypeConf.WaitForStateContext(ctx); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}
func convertSlbLoadBalancerInternetChargeTypeRequest(source interface{}) interface{} {
	switch source {
	case "PayByBandwidth":
		return "paybybandwidth"
	case "PayByTraffic":
		return "paybytraffic"
	}
	return source
}
func convertSlbLoadBalancerPaymentTypeRequest(source interface{}) interface{} {
	switch source {
	case "PayAsYouGo":
		return "PayOnDemand"
	case "Subscription":
		return "PrePay"
	}
	return source
}
func convertSlbLoadBalancerInstanceChargeTypeRequest(source interface{}) interface{} {
	switch source {
	case "PostPaid":
		return "PayOnDemand"
	case "PrePaid":
		return "PrePay"
	}
	return source
}
func convertSlbLoadBalancerInternetChargeTypeResponse(source interface{}) interface{} {
	switch source {
	case "paybybandwidth":
		return "PayByBandwidth"
	case "paybytraffic":
		return "PayByTraffic"
	}
	return source
}
func convertSlbLoadBalancerPaymentTypeResponse(source interface{}) interface{} {
	switch source {
	case "PayOnDemand":
		return "PayAsYouGo"
	case "PrePay":
		return "Subscription"
	}
	return source
}
func convertSlbLoadBalancerInstanceChargeTypeResponse(source interface{}) interface{} {
	switch source {
	case "PayOnDemand":
		return "PostPaid"
	case "PrePay":
		return "PrePaid"
	}
	return source
}
