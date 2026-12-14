package cen

import (
	"fmt"
	"log"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cbn"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudCenBandwidthPackage() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudCenBandwidthPackageCreate,
		Read:   resourceAliCloudCenBandwidthPackageRead,
		Update: resourceAliCloudCenBandwidthPackageUpdate,
		Delete: resourceAliCloudCenBandwidthPackageDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(11 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(11 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"bandwidth": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntAtLeast(1),
			},
			"geographic_region_a_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ValidateFunc:  validation.StringInSlice([]string{"Asia-Pacific", "Australia", "China", "Europe", "Middle-East", "North-America", "South-America"}, false),
				ConflictsWith: []string{"geographic_region_ids"},
			},
			"geographic_region_b_id": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ValidateFunc:  validation.StringInSlice([]string{"Asia-Pacific", "Australia", "China", "Europe", "Middle-East", "North-America", "South-America"}, false),
				ConflictsWith: []string{"geographic_region_ids"},
			},
			"payment_type": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ValidateFunc:  validation.StringInSlice([]string{"PostPaid", "PrePaid"}, false),
				ConflictsWith: []string{"charge_type"},
			},
			"period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntInSlice([]int{1, 2, 3, 6, 12}),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return PayType(d.Get("charge_type").(string)) == PostPaid || PayType(d.Get("payment_type").(string)) == PostPaid
				},
			},
			"auto_renew": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"cen_bandwidth_package_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"name"},
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tags": tags.TagsSchemaWithElements(),
			"expired_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ValidateFunc:  validation.StringLenBetween(2, 128),
				ConflictsWith: []string{"cen_bandwidth_package_name"},
				Deprecated:    "Field `name` has been deprecated from version 1.98.0. Use `cen_bandwidth_package_name` and instead.",
			},
			"charge_type": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ValidateFunc:  validation.StringInSlice([]string{"PostPaid", "PrePaid"}, false),
				ConflictsWith: []string{"payment_type"},
				Deprecated:    "Field `charge_type` has been deprecated from version 1.98.0. Use `payment_type` and instead.",
			},
			"geographic_region_ids": {
				Type:     schema.TypeSet,
				Optional: true,
				ForceNew: true,
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
				MinItems:      1,
				MaxItems:      2,
				ConflictsWith: []string{"geographic_region_a_id", "geographic_region_b_id"},
				Deprecated:    "Field `geographic_region_ids` has been deprecated from version 1.98.0. Use `geographic_region_a_id` and `geographic_region_b_id` instead.",
			},
		},
	}
}

func resourceAliCloudCenBandwidthPackageCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	cbnService := NewCbnService(client)
	var response map[string]interface{}
	action := "CreateCenBandwidthPackage"
	request := make(map[string]interface{})
	var err error

	request["ClientToken"] = helper.BuildClientToken(action)
	request["AutoPay"] = true
	request["Bandwidth"] = d.Get("bandwidth")

	if d.Get("geographic_region_a_id").(string) != "" && d.Get("geographic_region_b_id").(string) != "" {
		request["GeographicRegionAId"] = d.Get("geographic_region_a_id").(string)
		request["GeographicRegionBId"] = d.Get("geographic_region_b_id").(string)
	} else if len(d.Get("geographic_region_ids").(*schema.Set).List()) > 0 {
		geographicRegionId := d.Get("geographic_region_ids").(*schema.Set).List()
		if len(geographicRegionId) == 1 {
			request["GeographicRegionAId"] = geographicRegionId[0].(string)
			request["GeographicRegionBId"] = geographicRegionId[0].(string)
		} else if len(geographicRegionId) == 2 {
			if geographicRegionId[1].(string) == "China" {
				request["GeographicRegionAId"] = geographicRegionId[1].(string)
				request["GeographicRegionBId"] = geographicRegionId[0].(string)
			} else {
				request["GeographicRegionAId"] = geographicRegionId[0].(string)
				request["GeographicRegionBId"] = geographicRegionId[1].(string)
			}
		}
	} else {
		return errs.WrapError(errs.Error(`[ERROR] Field "geographic_region_a_id" and "geographic_region_b_id" must be set!`))
	}

	if v, ok := d.GetOk("payment_type"); ok {
		if v.(string) == "PrePaid" {
			request["BandwidthPackageChargeType"] = convertPaymentTypeRequest(v.(string))
			request["PricingCycle"] = "Month"
		} else {
			request["BandwidthPackageChargeType"] = convertPaymentTypeRequest("PostPaid")
		}
	} else if v, ok := d.GetOk("charge_type"); ok {
		if v.(string) == "PrePaid" {
			request["BandwidthPackageChargeType"] = convertPaymentTypeRequest(v.(string))
			request["PricingCycle"] = "Month"
		} else {
			request["BandwidthPackageChargeType"] = convertPaymentTypeRequest("PostPaid")
		}
	}

	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}

	if v, ok := d.GetOkExists("auto_renew"); ok {
		request["AutoRenew"] = v
	}

	if v, ok := d.GetOk("cen_bandwidth_package_name"); ok {
		request["Name"] = v
	} else if v, ok := d.GetOk("name"); ok {
		request["Name"] = v
	}

	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)

	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Cbn", "2017-09-12", action, nil, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Operation.Blocking"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})

	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cen_bandwidth_package", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["CenBandwidthPackageId"]))

	stateConf := helper.BuildStateConf([]string{}, []string{"Idle"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, cbnService.CenBandwidthPackageStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudCenBandwidthPackageUpdate(d, meta)
}

func resourceAliCloudCenBandwidthPackageRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	cbnService := NewCbnService(client)

	object, err := cbnService.DescribeCenBandwidthPackage(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cen_bandwidth_package DescribeCenCenBandwidthPackage Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("bandwidth", object["Bandwidth"])
	d.Set("geographic_region_a_id", ConvertGeographicRegionAIdResponse(fmt.Sprint(object["GeographicRegionAId"])))
	d.Set("geographic_region_b_id", ConvertGeographicRegionBIdResponse(fmt.Sprint(object["GeographicRegionBId"])))
	d.Set("payment_type", convertPaymentTypeResponse(fmt.Sprint(object["BandwidthPackageChargeType"])))
	d.Set("cen_bandwidth_package_name", object["Name"])
	d.Set("description", object["Description"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("expired_time", object["ExpiredTime"])
	d.Set("status", object["Status"])
	d.Set("name", object["Name"])
	d.Set("charge_type", convertPaymentTypeResponse(fmt.Sprint(object["BandwidthPackageChargeType"])))

	geographicRegionIds := make([]string, 0)
	geographicRegionIds = append(geographicRegionIds, ConvertGeographicRegionAIdResponse(fmt.Sprint(object["GeographicRegionAId"])))
	geographicRegionIds = append(geographicRegionIds, ConvertGeographicRegionBIdResponse(fmt.Sprint(object["GeographicRegionBId"])))
	d.Set("geographic_region_ids", geographicRegionIds)

	listTagResourcesObject, err := cbnService.ListTagResources(d.Id(), "BandwidthPackage")
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("tags", tags.TagsToMap(listTagResourcesObject))

	return nil
}

func resourceAliCloudCenBandwidthPackageUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	cbnService := NewCbnService(client)
	var response map[string]interface{}
	var err error

	d.Partial(true)

	if !d.IsNewResource() && d.HasChange("tags") {
		if err := cbnService.SetResourceTags(d, "BandwidthPackage"); err != nil {
			return errs.WrapError(err)
		}
	}

	update := false
	request := map[string]interface{}{
		"CenBandwidthPackageId": d.Id(),
	}

	if d.HasChange("bandwidth") {
		update = true

		if v, ok := d.GetOkExists("bandwidth"); ok {
			request["Bandwidth"] = v
		}
	}

	if update {
		action := "ModifyCenBandwidthPackageSpec"

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Cbn", "2017-09-12", action, nil, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Operation.Blocking", "InvalidStatus.Resource"}) || helper.NeedRetry(err) {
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

	if d.HasChange("bandwidth") {
		request := cbn.CreateModifyCenBandwidthPackageSpecRequest()
		request.CenBandwidthPackageId = d.Id()
		request.Bandwidth = requests.NewInteger(d.Get("bandwidth").(int))
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			raw, err := client.WithCbnClient(func(cbnClient *cbn.Client) (interface{}, error) {
				return cbnClient.ModifyCenBandwidthPackageSpec(request)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InvalidStatus.Resource", "Operation.Blocking"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
		if err := cenService.WaitForCenBandwidthPackage(d.Id(), Idle, d.Get("bandwidth").(int), DefaultCenTimeout); err != nil {
			return errs.WrapError(err)
		}
	}
	update := false
	request := cbn.CreateModifyCenBandwidthPackageAttributeRequest()
	request.CenBandwidthPackageId = d.Id()
	if d.HasChange("cen_bandwidth_package_name") {
		update = true
		request.Name = d.Get("cen_bandwidth_package_name").(string)
	}
	if d.HasChange("name") {
		update = true
		request.Name = d.Get("name").(string)
	}
	if d.HasChange("description") {
		update = true
		request.Description = d.Get("description").(string)
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			raw, err := client.WithCbnClient(func(cbnClient *cbn.Client) (interface{}, error) {
				return cbnClient.ModifyCenBandwidthPackageAttribute(request)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InvalidStatus.Resource", "Operation.Blocking"}) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(request.GetActionName(), raw)
			return nil
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
		}
	}
	d.Partial(false)
	return resourceAliCloudCenBandwidthPackageRead(d, meta)
}

func resourceAliCloudCenBandwidthPackageDelete(d *schema.ResourceData, meta interface{}) error {
	if d.Get("payment_type").(string) == "PrePaid" {
		log.Printf("[WARN] Cannot destroy resource AliCloud Resource Cen BandwidthPackage. Terraform will remove this resource from the state file, however resources may remain.")
		return nil
	}
	client := meta.(*connectivity.AliyunClient)
	request := cbn.CreateDeleteCenBandwidthPackageRequest()
	request.CenBandwidthPackageId = d.Id()
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err := retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		raw, err := client.WithCbnClient(func(cbnClient *cbn.Client) (interface{}, error) {
			return cbnClient.DeleteCenBandwidthPackage(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidOperation.CenBandwidthLimitsNotZero", "ParameterBwpInstanceId", "Forbidden.Release"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(request.GetActionName(), raw)
		return nil
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ParameterBwpInstanceId"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func convertPaymentTypeRequest(source string) string {
	switch source {
	case "PostPaid":
		return "POSTPAY"
	case "PrePaid":
		return "PREPAY"
	}
	return source
}

func ConvertGeographicRegionAIdResponse(source string) string {
	switch source {
	case "asia-pacific":
		return "Asia-Pacific"
	case "china":
		return "China"
	case "europe":
		return "Europe"
	case "middle-east":
		return "Middle-East"
	case "north-america":
		return "North-America"
	case "australia":
		return "Australia"
	case "south-america":
		return "South-America"
	}
	return source
}

func ConvertGeographicRegionBIdResponse(source string) string {
	switch source {
	case "asia-pacific":
		return "Asia-Pacific"
	case "china":
		return "China"
	case "europe":
		return "Europe"
	case "middle-east":
		return "Middle-East"
	case "north-america":
		return "North-America"
	case "australia":
		return "Australia"
	case "south-america":
		return "South-America"
	}
	return source
}

func convertPaymentTypeResponse(source string) string {
	switch source {
	case "POSTPAY":
		return "PostPaid"
	case "PREPAY":
		return "PrePaid"
	}
	return source
}
