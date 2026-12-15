package ecs

import (
	"fmt"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	tftags "github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudReservedInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudReservedInstanceCreate,
		Read:   resourceAliCloudReservedInstanceRead,
		Update: resourceAliCloudReservedInstanceUpdate,
		Delete: resourceAliCloudReservedInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(1 * time.Minute),
			Update: schema.DefaultTimeout(1 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"allocation_status": {
				Computed: true,
				Type:     schema.TypeString,
			},
			"renewal_status": {
				Optional:     true,
				Computed:     true,
				Type:         schema.TypeString,
				ValidateFunc: validation.StringInSlice([]string{string(RenewAutoRenewal), string(RenewNormal)}, false),
			},
			"auto_renew_period": {
				Computed:     true,
				Optional:     true,
				Type:         schema.TypeInt,
				ValidateFunc: validation.IntInSlice([]int{1, 12, 36, 60}),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if d.Get("renewal_status").(string) == string(RenewAutoRenewal) {
						return false
					}
					return true
				},
			},
			"create_time": {
				Computed: true,
				Type:     schema.TypeString,
			},
			"expired_time": {
				Computed: true,
				Type:     schema.TypeString,
			},
			"operation_locks": {
				Computed: true,
				Type:     schema.TypeSet,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"lock_reason": {
							Computed: true,
							Type:     schema.TypeString,
						},
					},
				},
			},
			"reserved_instance_name": {
				Optional:      true,
				Computed:      true,
				Type:          schema.TypeString,
				ConflictsWith: []string{"name"},
			},
			"start_time": {
				Computed: true,
				Type:     schema.TypeString,
			},
			"status": {
				Computed: true,
				Type:     schema.TypeString,
			},
			"tags": tftags.TagsSchema(),
			"instance_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"scope": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"Region", "Zone"}, false),
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"instance_amount": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"platform": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"Windows", "Linux"}, false),
			},
			"period_unit": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"Month", "Year"}, false),
			},
			"period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.IntInSlice([]int{1, 3, 5}),
			},
			"offering_type": {
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"No Upfront", "Partial Upfront", "All Upfront"}, false),
			},
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				Deprecated:    "Field 'name' has been deprecated from provider version 1.194.0. New field 'reserved_instance_name' instead.",
				ConflictsWith: []string{"reserved_instance_name"},
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}
func resourceAliCloudReservedInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}
	request := map[string]interface{}{
		"RegionId": client.RegionId,
	}
	var err error

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("instance_amount"); ok {
		request["InstanceAmount"] = v
	}
	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}
	if v, ok := d.GetOk("offering_type"); ok {
		request["OfferingType"] = v
	}
	if v, ok := d.GetOk("period"); ok {
		request["Period"] = v
	}
	if v, ok := d.GetOk("period_unit"); ok {
		request["PeriodUnit"] = v
	}
	if v, ok := d.GetOk("platform"); ok {
		request["Platform"] = v
	}
	if v, ok := d.GetOk("reserved_instance_name"); ok {
		request["ReservedInstanceName"] = v
	} else if v, ok := d.GetOk("name"); ok {
		request["ReservedInstanceName"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if scope, ok := d.GetOk("scope"); ok {
		request["Scope"] = scope
		if v, ok := d.GetOk("zone_id"); ok {
			if scope == "Zone" && v == "" {
				return errs.WrapError(errs.Error("Required when Scope is Zone."))
			}
			request["ZoneId"] = v
		}
	}
	if v, ok := d.GetOk("tags"); ok {
		count := 1
		for key, value := range v.(map[string]interface{}) {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
	}

	if v, ok := d.GetOk("renewal_status"); ok {
		request["AutoRenew"] = v.(string) == string(RenewAutoRenewal)
	}
	if v, ok := d.GetOkExists("auto_renew_period"); ok {
		request["AutoRenewPeriod"] = v
	}

	request["ClientToken"] = helper.BuildClientToken("PurchaseReservedInstancesOffering")
	var response map[string]interface{}
	action := "PurchaseReservedInstancesOffering"
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		resp, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		response = resp

		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_reserved_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	if v, err := jsonpath.Get("$.ReservedInstanceIdSets.ReservedInstanceId[0]", response); err != nil || v == nil {
		return errs.WrapErrorf(err, errs.IdMsg, "alicloud_ecs_reserved_instance")
	} else {
		d.SetId(fmt.Sprint(v))
	}
	stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, ecsService.EcsReservedInstanceStateRefreshFunc(d, []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return resourceAliCloudReservedInstanceRead(d, meta)
}
func resourceAliCloudReservedInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var err error
	ecsService := Service{client}
	d.Partial(true)
	if d.HasChange("tags") {
		if err := ecsService.SetResourceTags(d, "reservedinstance"); err != nil {
			return errs.WrapError(err)
		}
	}

	update := false
	request := ecs.CreateModifyReservedInstanceAttributeRequest()
	request.ReservedInstanceId = d.Id()
	request.RegionId = client.RegionId
	if d.HasChange("name") {
		update = true
		if v, ok := d.GetOk("name"); ok {
			request.ReservedInstanceName = v.(string)
		}
	}
	if d.HasChange("description") {
		update = true
		if v, ok := d.GetOk("description"); ok {
			request.Description = v.(string)
		}
	}
	if d.HasChange("reserved_instance_name") {
		update = true
		if v, ok := d.GetOk("reserved_instance_name"); ok {
			request.ReservedInstanceName = v.(string)
		}
	}

	if update {
		raw, err := client.EcsSdkRpc(request, ecs.CreateModifyReservedInstanceAttributeResponse())
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	}

	if d.HasChanges("auto_renew_period", "renewal_status") {
		request := map[string]interface{}{
			"ReservedInstanceId": []string{d.Id()},
			"RegionId":           client.RegionId,
		}
		if v, ok := d.GetOk("auto_renew_period"); ok {
			autoRenewPeriod, err := convert.FormatInt(v)
			if err != nil {
				return err
			}
			if autoRenewPeriod == 1 {
				request["Period"] = v
				request["PeriodUnit"] = "Month"
			} else {
				autoRenewPeriodMonths, err := convert.FormatInt(v)
				if err != nil {
					return err
				}
				request["Period"] = autoRenewPeriodMonths / 12
				request["PeriodUnit"] = "Year"
			}
		}
		if v, ok := d.GetOk("renewal_status"); ok {
			request["RenewalStatus"] = v
		}

		action := "ModifyReservedInstanceAutoRenewAttribute"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			resp, err := client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, resp, request)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, ecsService.EcsReservedInstanceStateRefreshFunc(d, []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	d.Partial(false)

	return resourceAliCloudReservedInstanceRead(d, meta)
}
func resourceAliCloudReservedInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}
	reservedInstances, err := ecsService.DescribeReservedInstance(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("instance_type", reservedInstances.InstanceType)
	d.Set("allocation_status", reservedInstances.AllocationStatus)
	d.Set("scope", reservedInstances.Scope)
	d.Set("zone_id", reservedInstances.ZoneId)
	d.Set("instance_amount", reservedInstances.InstanceAmount)
	d.Set("platform", strings.Title(reservedInstances.Platform))
	d.Set("offering_type", reservedInstances.OfferingType)
	d.Set("name", reservedInstances.ReservedInstanceName)
	d.Set("reserved_instance_name", reservedInstances.ReservedInstanceName)
	d.Set("description", reservedInstances.Description)
	d.Set("resource_group_id", reservedInstances.ResourceGroupId)
	d.Set("status", reservedInstances.Status)
	d.Set("create_time", reservedInstances.CreationTime)
	d.Set("expired_time", reservedInstances.ExpiredTime)
	d.Set("start_time", reservedInstances.StartTime)

	operationLocks := make([]map[string]interface{}, 0)
	for _, lock := range reservedInstances.OperationLocks.OperationLock {
		operationLocks = append(operationLocks, map[string]interface{}{
			"lock_reason": lock.LockReason,
		})
	}
	d.Set("operation_locks", operationLocks)
	tags := make(map[string]string)
	for _, t := range reservedInstances.Tags.Tag {
		tags[t.TagKey] = t.TagValue
	}
	d.Set("tags", tags)

	object, err := ecsService.DescribeReservedInstanceAutoRenewAttribute(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("renewal_status", object["RenewalStatus"])

	if v, ok := object["Duration"]; ok {
		renewPeriod, renewPeriodErr := convert.FormatInt(v)
		if renewPeriodErr != nil {
			return renewPeriodErr
		}
		if renewPeriod != 0 {
			if object["PeriodUnit"] == string(Year) {
				renewPeriod = renewPeriod * 12
			}
			d.Set("auto_renew_period", renewPeriod)
		}
	}

	return nil
}
func resourceAliCloudReservedInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	return errs.WrapError(errs.Error("'Subscription' instance cannot be destroyed: a reserved instance cannot be released and remains valid until it expires. To remove it from the state only, run 'terraform state rm'."))
}
