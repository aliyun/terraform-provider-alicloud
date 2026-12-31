// Package realtimecompute. This file is generated automatically. Please do not modify it manually, thank you!
package realtimecompute

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// bss (BssOpenApi 2017-12-14) renewal ProductCode/ProductType for the VVP
// (Realtime Compute for Apache Flink) subscription instance.
//
// Domestic values empirically confirmed via bss GetOrderDetail on two ACC VVP
// orders (ProductCode=sc, ProductType=sc_flinkserverless_public_cn,
// CommodityCode=sc_flinkserverless_public_cn, SubscriptionType=Subscription,
// PaymentStatus=Paid) and bss QueryAvailableInstances on a live instance
// (returned RenewStatus=ManualRenewal, RenewalDurationUnit=M).
//
// The intl ProductType follows the domestic _cn → _intl naming convention used
// by other alicloud subscription resources (e.g. elasticsearchpre →
// elasticsearchpre_intl). Confirmed by the Flink product owner 2026-09-03;
// international-site ACC verification is still pending (see PR test plan).
const (
	realtimeComputeVvpBssProductCode     = "sc"
	realtimeComputeVvpBssProductType     = "sc_flinkserverless_public_cn"
	realtimeComputeVvpBssProductTypeIntl = "sc_flinkserverless_public_intl" // confirmed by the Flink product owner 2026-09-03
)

// Initial delays before the prepaid force-delete waits start polling the
// instance; package-level so unit tests can shorten them.
var (
	vvpInstanceConvertDelay = 10 * time.Second
	vvpInstanceDeleteDelay  = 9 * time.Minute
)

const vvpInstanceGoneMarker = "GONE"

func vvpInstanceWaitDelay(remaining, delay time.Duration) time.Duration {
	if remaining <= 0 || remaining <= delay {
		return 0
	}
	return delay
}

func realtimeComputeVvpInstanceUnwrapError(err error) error {
	for {
		complexErr, ok := err.(*errs.ComplexError)
		if !ok || complexErr.Cause == nil {
			return err
		}
		err = complexErr.Cause
	}
}

func realtimeComputeVvpInstanceMessageReferencesOtherInstance(message, instanceId string) bool {
	rest := message
	for {
		open := strings.Index(rest, "[")
		if open < 0 {
			return false
		}
		rest = rest[open+1:]
		end := strings.Index(rest, "]")
		if end < 0 {
			return false
		}
		if ref := strings.TrimSpace(rest[:end]); ref != "" && instanceId != "" && ref != instanceId {
			return true
		}
		rest = rest[end+1:]
	}
}

func realtimeComputeVvpInstanceIsAbsentError(err error, instanceId string) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if errors.As(realtimeComputeVvpInstanceUnwrapError(err), &sdkErr) {
		code := strings.TrimSpace(tea.StringValue(sdkErr.Code))
		if code == "903021" || code == "903073" {
			if realtimeComputeVvpInstanceMessageReferencesOtherInstance(tea.StringValue(sdkErr.Message), instanceId) {
				return false
			}
			return true
		}
	}
	return errs.NotFoundError(err)
}

func realtimeComputeVvpInstanceDeleteStateRefreshFunc(service Service, id, field string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := service.DescribeRealtimeComputeVvpInstance(id)
		if err != nil {
			if realtimeComputeVvpInstanceIsAbsentError(err, id) {
				return map[string]interface{}{field: vvpInstanceGoneMarker}, vvpInstanceGoneMarker, nil
			}
			return nil, "", errs.WrapError(err)
		}
		return object, fmt.Sprint(object[field]), nil
	}
}

func ResourceRealtimeComputeVvpInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudRealtimeComputeVvpInstanceCreate,
		Read:   resourceAliCloudRealtimeComputeVvpInstanceRead,
		Update: resourceAliCloudRealtimeComputeVvpInstanceUpdate,
		Delete: resourceAliCloudRealtimeComputeVvpInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(35 * time.Minute),
			Update: schema.DefaultTimeout(35 * time.Minute),
			Delete: schema.DefaultTimeout(35 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"auto_renew_duration": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntInSlice([]int{1, 2, 3, 6, 12}),
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"duration": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"payment_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'Subscription' instance. When set to true, the instance is converted to 'PayAsYouGo' before deletion, which refunds the remaining actual paid amount and stored-value card balance per the product refund policy (coupons and vouchers are not refunded) and then releases the workspace. The conversion requires a running workspace that has not expired, has no arrears or unpaid conversion orders, is not an ARM (Yitian) architecture workspace, does not have cross-zone high availability enabled, and does not use hybrid billing. Set this explicitly when you need to destroy a Subscription instance.",
			},
			"pricing_cycle": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Month"}, false),
			},
			"renew_status": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"renewal_duration_unit": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"resource_spec": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"cpu": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"memory_gb": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"storage": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"oss": {
							Type:     schema.TypeList,
							Required: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"bucket": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
								},
							},
						},
					},
				},
			},
			"tags": tags.TagsSchema(),
			"vswitch_ids": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vvp_instance_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"default_namespace_resource_spec": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"cpu": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"memory_gb": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"resource_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"zone_id": {
				Type:       schema.TypeString,
				Optional:   true,
				ForceNew:   true,
				Computed:   true,
				Deprecated: "Field `zone_id` has been deprecated from version 2.3.0.",
			},
		},
	}
}

func resourceAliCloudRealtimeComputeVvpInstanceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["Region"] = client.RegionId

	if v, ok := d.GetOkExists("duration"); ok {
		request["Duration"] = v
	}

	request["VpcId"] = d.Get("vpc_id")

	if v := d.Get("storage"); !helper.IsNil(v) {
		storage := make(map[string]interface{})
		oss := make(map[string]interface{})
		nodeNative1, _ := jsonpath.Get("$[0].oss[0].bucket", v)
		if nodeNative1 != "" {
			oss["Bucket"] = nodeNative1
		}
		storage["Oss"] = oss

		storageJson, err := convert.ConvertInterfaceToJsonString(storage)
		if err != nil {
			return errs.WrapError(err)
		}

		request["Storage"] = storageJson
	}
	if v, ok := d.GetOk("zone_id"); ok {
		request["ZoneId"] = v
	}
	if v, ok := d.GetOk("vswitch_ids"); ok {
		nodeNative4, _ := jsonpath.Get("$", v)
		if nodeNative4 != "" {
			vswitchIdsJson, err := convert.ConvertInterfaceToJsonString(nodeNative4)
			if err != nil {
				return errs.WrapError(err)
			}

			request["VSwitchIds"] = vswitchIdsJson
		}
	}
	if v := d.Get("resource_spec"); !helper.IsNil(v) {
		resourceSpec := make(map[string]interface{})
		nodeNative5, _ := jsonpath.Get("$[0].cpu", v)
		if nodeNative5 != "" {
			resourceSpec["Cpu"] = nodeNative5
		}
		nodeNative6, _ := jsonpath.Get("$[0].memory_gb", v)
		if nodeNative6 != "" {
			resourceSpec["MemoryGB"] = nodeNative6
		}

		resourceSpecJson, err := convert.ConvertInterfaceToJsonString(resourceSpec)
		if err != nil {
			return errs.WrapError(err)
		}

		request["ResourceSpec"] = resourceSpecJson
	}
	if v, ok := d.GetOk("vvp_instance_name"); ok {
		request["InstanceName"] = v
	}
	if v, ok := d.GetOk("pricing_cycle"); ok {
		request["PricingCycle"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	request["ZoneId"] = d.Get("zone_id")
	request["InstanceName"] = d.Get("vvp_instance_name")
	if v, ok := d.GetOk("pricing_cycle"); ok {
		request["PricingCycle"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}

	if v := d.Get("default_namespace_resource_spec"); !helper.IsNil(v) {
		defaultNamespaceResourceSpec := make(map[string]interface{})
		nodeNative7, _ := jsonpath.Get("$[0].cpu", v)
		if nodeNative7 != "" {
			defaultNamespaceResourceSpec["Cpu"] = nodeNative7
		}
		nodeNative8, _ := jsonpath.Get("$[0].memory_gb", v)
		if nodeNative8 != "" {
			defaultNamespaceResourceSpec["MemoryGB"] = nodeNative8
		}

		defaultNamespaceResourceSpecJson, err := convert.ConvertInterfaceToJsonString(defaultNamespaceResourceSpec)
		if err != nil {
			return errs.WrapError(err)
		}

		request["DefaultNamespaceResourceSpec"] = defaultNamespaceResourceSpecJson
	}

	request["ChargeType"] = convertRealtimeComputeCreateInstanceRequestChargeTypeRequest(d.Get("payment_type").(string))
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("foasconsole", "2021-10-28", action, query, request, true)

		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"998001", "Invoke ABM failed"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_realtime_compute_vvp_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.OrderInfo.InstanceId", response)
	d.SetId(fmt.Sprint(id))

	realtimeComputeServiceV2 := Service{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"RUNNING"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, realtimeComputeServiceV2.RealtimeComputeVvpInstanceStateRefreshFunc(d.Id(), "ClusterStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	if err := setRealtimeComputeVvpInstanceRenewal(d, meta); err != nil {
		return errs.WrapError(err)
	}

	return resourceAliCloudRealtimeComputeVvpInstanceRead(d, meta)
}

func resourceAliCloudRealtimeComputeVvpInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	realtimeComputeServiceV2 := Service{client}

	objectRaw, err := realtimeComputeServiceV2.DescribeRealtimeComputeVvpInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_realtime_compute_vvp_instance DescribeRealtimeComputeVvpInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["ResourceCreateTime"])
	d.Set("payment_type", convertRealtimeComputeInstancesChargeTypeResponse(objectRaw["ChargeType"]))
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("status", objectRaw["ClusterStatus"])
	d.Set("vpc_id", objectRaw["VpcId"])
	d.Set("vvp_instance_name", objectRaw["InstanceName"])
	d.Set("resource_id", objectRaw["ResourceId"])
	resourceSpecMaps := make([]map[string]interface{}, 0)
	resourceSpecMap := make(map[string]interface{})
	resourceSpec1Raw := make(map[string]interface{})
	if objectRaw["ResourceSpec"] != nil {
		resourceSpec1Raw = objectRaw["ResourceSpec"].(map[string]interface{})
	}
	if len(resourceSpec1Raw) > 0 {
		resourceSpecMap["cpu"] = resourceSpec1Raw["Cpu"]
		resourceSpecMap["memory_gb"] = resourceSpec1Raw["MemoryGB"]
		resourceSpecMaps = append(resourceSpecMaps, resourceSpecMap)
	}
	d.Set("resource_spec", resourceSpecMaps)
	storageMaps := make([]map[string]interface{}, 0)
	storageMap := make(map[string]interface{})
	storage1Raw := make(map[string]interface{})
	if objectRaw["Storage"] != nil {
		storage1Raw = objectRaw["Storage"].(map[string]interface{})
	}
	if len(storage1Raw) > 0 {
		storageMap["oss"] = storage1Raw["Oss"]
		ossMaps := make([]map[string]interface{}, 0)
		ossMap := make(map[string]interface{})
		oss3Raw := make(map[string]interface{})
		if storage1Raw["Oss"] != nil {
			oss3Raw = storage1Raw["Oss"].(map[string]interface{})
		}
		if len(oss3Raw) > 0 {
			ossMap["bucket"] = oss3Raw["Bucket"]
			ossMaps = append(ossMaps, ossMap)
		}
		storageMap["oss"] = ossMaps
		storageMaps = append(storageMaps, storageMap)
	}
	d.Set("storage", storageMaps)
	tagsMaps := objectRaw["Tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))
	vSwitchIds1Raw := make([]interface{}, 0)
	if objectRaw["VSwitchIds"] != nil {
		vSwitchIds1Raw = objectRaw["VSwitchIds"].([]interface{})
	}

	d.Set("vswitch_ids", vSwitchIds1Raw)

	if checkValue := d.Get("payment_type"); checkValue == "Subscription" {
		// The foasconsole DescribeInstances API does not return renewal state, so
		// renewal is read back from bss QueryAvailableInstances. bss uses a
		// different naming from SetRenewal: RenewStatus / RenewalDuration /
		// RenewalDurationUnit (vs. RenewalStatus / RenewalPeriod / RenewalPeriodUnit).
		renewRaw, err := realtimeComputeServiceV2.QueryAvailableInstances(d.Id(), client.RegionId, realtimeComputeVvpBssProductCode, realtimeComputeVvpBssProductType, realtimeComputeVvpBssProductCode, realtimeComputeVvpBssProductTypeIntl)
		if err != nil && !errs.NotFoundError(err) {
			return errs.WrapError(err)
		}
		d.Set("renew_status", renewRaw["RenewStatus"])
		d.Set("auto_renew_duration", renewRaw["RenewalDuration"])
		d.Set("renewal_duration_unit", renewRaw["RenewalDurationUnit"])
	}

	return nil
}

func resourceAliCloudRealtimeComputeVvpInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)
	action := "ModifyInstanceSpec"
	var err error
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["Region"] = client.RegionId

	if d.HasChange("resource_spec") {
		update = true
		if v := d.Get("resource_spec"); !helper.IsNil(v) {
			resourceSpec := make(map[string]interface{})
			nodeNative, _ := jsonpath.Get("$[0].cpu", v)
			if nodeNative != "" {
				resourceSpec["Cpu"] = nodeNative
			}
			nodeNative1, _ := jsonpath.Get("$[0].memory_gb", v)
			if nodeNative1 != "" {
				resourceSpec["MemoryGB"] = nodeNative1
			}

			resourceSpecJson, err := convert.ConvertInterfaceToJsonString(resourceSpec)
			if err != nil {
				return errs.WrapError(err)
			}

			request["ResourceSpec"] = resourceSpecJson
		}
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("foasconsole", "2021-10-28", action, query, request, true)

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
		realtimeComputeServiceV2 := Service{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"RUNNING"}, d.Timeout(schema.TimeoutUpdate), 2*time.Minute, realtimeComputeServiceV2.RealtimeComputeVvpInstanceStateRefreshFunc(d.Id(), "ClusterStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ChangeResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["ResourceId"] = d.Id()
	query["ResourceRegionId"] = client.RegionId
	if _, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
		request["ResourceGroupId"] = d.Get("resource_group_id")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("foasconsole", "2021-10-28", action, query, request, true)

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
		realtimeComputeServiceV2 := Service{client}
		stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("resource_group_id"))}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, realtimeComputeServiceV2.RealtimeComputeVvpInstanceStateRefreshFunc(d.Id(), "ResourceGroupId", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("tags") {
		realtimeComputeServiceV2 := Service{client}
		if err := realtimeComputeServiceV2.SetResourceTags(d, "vvpinstance"); err != nil {
			return errs.WrapError(err)
		}
	}
	if err := setRealtimeComputeVvpInstanceRenewal(d, meta); err != nil {
		return errs.WrapError(err)
	}
	d.Partial(false)
	return resourceAliCloudRealtimeComputeVvpInstanceRead(d, meta)
}

func resourceAliCloudRealtimeComputeVvpInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	realtimeComputeServiceV2 := Service{client}
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutDelete))
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if v, ok := d.GetOk("payment_type"); ok && v == "Subscription" {
		if !d.Get("force_delete").(bool) {
			return errs.WrapError(errs.Error("'Subscription' instance cannot be destroyed: set 'force_delete' to true to convert it to 'PayAsYouGo' before deletion, unsubscribe it in the console, or change 'payment_type' to 'PayAsYouGo' and re-apply (with 'payment_type' ForceNew this replaces the workspace, so the existing Subscription workspace must be released first, e.g. unsubscribed in the console). To remove it from the state only, run 'terraform state rm'."))
		}
		if err := convertVvpInstanceForDelete(opCtx, d, client, realtimeComputeServiceV2, deadline); err != nil {
			return errs.WrapError(err)
		}
	}

	action := "DeleteInstance"
	request := map[string]interface{}{
		"InstanceId": d.Id(),
		"Region":     client.RegionId,
	}

	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if opCtx.Err() != nil {
			return nil, opCtx.Err()
		}
		return client.RpcPost("foasconsole", "2021-10-28", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if realtimeComputeVvpInstanceIsAbsentError(err, d.Id()) {
			return nil
		}
		if opCtx.Err() != nil {
			return errs.WrapErrorf(err, "failed to delete the instance %s within the delete budget; please run 'terraform destroy' again", d.Id())
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	remaining := time.Until(deadline)
	stateConf := helper.BuildStateConf([]string{}, []string{vvpInstanceGoneMarker}, remaining, vvpInstanceWaitDelay(remaining, vvpInstanceDeleteDelay), realtimeComputeVvpInstanceDeleteStateRefreshFunc(realtimeComputeServiceV2, d.Id(), "InstanceId"))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, "the instance %s was not released within the delete budget; check the instance status and run 'terraform destroy' again", d.Id())
	}
	return nil
}

// convertVvpInstanceForDelete converts a 'Subscription' instance to
// 'PayAsYouGo' through ConvertPrepayInstance so the following DeleteInstance
// can actually release it. ConvertPrepayInstance creates a conversion order and
// exposes no idempotency token, so only pre-execution throttling is retried; an
// uncertain outcome (an error or Success=false) is settled by reading the
// charge type back instead of converting again.
func convertVvpInstanceForDelete(opCtx context.Context, d *schema.ResourceData, client *client.AliyunClient, realtimeComputeServiceV2 Service, deadline time.Time) error {
	action := "ConvertPrepayInstance"
	request := map[string]interface{}{
		"Region":     client.RegionId,
		"InstanceId": d.Id(),
	}

	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if opCtx.Err() != nil {
			return nil, opCtx.Err()
		}
		return client.RpcPost("foasconsole", "2021-10-28", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil || fmt.Sprint(response["Success"]) == "false" {
		if opCtx.Err() != nil {
			return errs.WrapErrorf(err, "failed to convert the instance %s to 'PayAsYouGo' within the delete budget; the instance may have been converted, please run 'terraform destroy' again", d.Id())
		}
		if err == nil {
			err = errs.Error("%s returned Success=false for instance %s", action, d.Id())
		}
		// A NotFound (or any uncertain) conversion outcome does not prove that
		// the instance itself is gone or that the conversion did not take
		// effect, so confirm both sides by reading the instance back.
		object, describeErr := realtimeComputeServiceV2.DescribeRealtimeComputeVvpInstance(d.Id())
		if describeErr != nil {
			if realtimeComputeVvpInstanceIsAbsentError(describeErr, d.Id()) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		if fmt.Sprint(object["ChargeType"]) != "POST" {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	remaining := time.Until(deadline)
	stateConf := helper.BuildStateConf([]string{}, []string{"POST", vvpInstanceGoneMarker}, remaining, vvpInstanceWaitDelay(remaining, vvpInstanceConvertDelay), realtimeComputeVvpInstanceDeleteStateRefreshFunc(realtimeComputeServiceV2, d.Id(), "ChargeType"))
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		return errs.WrapErrorf(err, "failed to wait for the instance %s to be converted to 'PayAsYouGo' within the delete budget; please run 'terraform destroy' again", d.Id())
	}
	return nil
}

// setRealtimeComputeVvpInstanceRenewal applies bss SetRenewal for a VVP
// subscription instance. It is a no-op when payment_type is not Subscription
// and when no renewal argument is configured (create) or changed (update).
func setRealtimeComputeVvpInstanceRenewal(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	if v, ok := d.GetOk("payment_type"); !ok || v.(string) != "Subscription" {
		return nil
	}
	needUpdate := false
	if d.IsNewResource() {
		if _, ok := d.GetOk("renew_status"); ok {
			needUpdate = true
		}
		if v, ok := d.GetOk("auto_renew_duration"); ok && v.(int) > 0 {
			needUpdate = true
		}
		if _, ok := d.GetOk("renewal_duration_unit"); ok {
			needUpdate = true
		}
	} else if d.HasChange("renew_status") || d.HasChange("auto_renew_duration") || d.HasChange("renewal_duration_unit") {
		needUpdate = true
	}
	if !needUpdate {
		return nil
	}
	action := "SetRenewal"
	request := make(map[string]interface{})
	request["InstanceIDs"] = d.Id()
	request["ProductCode"] = realtimeComputeVvpBssProductCode
	request["ProductType"] = realtimeComputeVvpBssProductType
	if client.IsInternationalAccount() {
		request["ProductType"] = realtimeComputeVvpBssProductTypeIntl
	}
	if v, ok := d.GetOk("auto_renew_duration"); ok && v.(int) > 0 {
		request["RenewalPeriod"] = v
	}
	if v, ok := d.GetOk("renewal_duration_unit"); ok {
		request["RenewalPeriodUnit"] = v
	}
	if v, ok := d.GetOk("renew_status"); ok {
		request["RenewalStatus"] = v
	}
	var response map[string]interface{}
	var endpoint string
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
		var err error
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductType"] = realtimeComputeVvpBssProductTypeIntl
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
	return nil
}

func convertRealtimeComputeInstancesChargeTypeResponse(source interface{}) interface{} {
	switch source {
	case "POST":
		return "PayAsYouGo"
	case "PRE":
		return "Subscription"
	}
	return source
}
func convertRealtimeComputeCreateInstanceRequestChargeTypeRequest(source interface{}) interface{} {
	switch source {
	case "PayAsYouGo":
		return "POST"
	case "Subscription":
		return "PRE"
	}
	return source
}
