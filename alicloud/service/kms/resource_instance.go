package kms

import (
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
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

func resourceAliCloudKmsInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudKmsInstanceCreate,
		Read:   resourceAliCloudKmsInstanceRead,
		Update: resourceAliCloudKmsInstanceUpdate,
		Delete: resourceAliCloudKmsInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(60 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"bind_vpcs": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"vpc_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"vswitch_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"region_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"vpc_owner_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"ca_certificate_chain_pem": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"deletion_protection": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"end_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"force_delete_without_backup": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"true", "false"}, false),
			},
			"instance_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"key_num": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(100, 100000),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "PayAsYouGo" {
						return true
					}
					return false
				},
			},
			"log": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"0", "1"}, false),
			},
			"log_storage": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(0, 500000),
			},
			"payment_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Subscription", "PayAsYouGo"}, false),
			},
			"period": {
				Type:             schema.TypeInt,
				Optional:         true,
				Default:          1,
				ValidateFunc:     validators.IntInSlice([]int{0, 1, 2, 3, 6, 12, 24, 36}),
				DiffSuppressFunc: kmsInstancePeriodDiffSuppressFunc,
			},
			"product_version": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"3", "5"}, false),
			},
			"renew_period": {
				Type:             schema.TypeInt,
				Optional:         true,
				ValidateFunc:     validators.IntBetween(0, 36),
				DiffSuppressFunc: kmsInstanceRenewPeriodDiffSuppressFunc,
			},
			"renew_period_last_applied": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"renew_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"AutoRenewal", "ManualRenewal"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "PayAsYouGo" {
						return true
					}
					return false
				},
			},
			"renewal_period_unit": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"M", "Y"}, false),
			},
			"secret_num": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(0, 100000),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "PayAsYouGo" {
						return true
					}
					return false
				},
			},
			"spec": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1000, 2000, 4000, 200}),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "PayAsYouGo" {
						return true
					}
					return false
				},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vpc_num": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntBetween(0, 10000),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "PayAsYouGo" {
						return true
					}
					return false
				},
			},
			"vswitch_ids": {
				Type:             schema.TypeList,
				Required:         true,
				ForceNew:         true,
				Elem:             &schema.Schema{Type: schema.TypeString},
				DiffSuppressFunc: kmsInstanceIdsOrderDiffSuppressFunc,
			},
			"zone_ids": {
				Type:             schema.TypeList,
				Required:         true,
				ForceNew:         true,
				Elem:             &schema.Schema{Type: schema.TypeString},
				DiffSuppressFunc: kmsInstanceIdsOrderDiffSuppressFunc,
			},
			"vswitch_ids_last_applied": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"zone_ids_last_applied": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func resourceAliCloudKmsInstanceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["ClientToken"] = helper.BuildClientToken(action)

	parameterMapList := make([]map[string]interface{}, 0)
	parameterMapList = append(parameterMapList, map[string]interface{}{
		"Code":  "Region",
		"Value": client.RegionId,
	})
	if v, ok := d.GetOk("vpc_num"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "VpcNum",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("spec"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Spec",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("secret_num"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "SecretNum",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("key_num"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "KeyNum",
			"Value": fmt.Sprint(v),
		})
	}
	if v, ok := d.GetOk("product_version"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "ProductVersion",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("log"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Log",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("log_storage"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "LogStorage",
			"Value": fmt.Sprint(v),
		})
	}
	request["Parameter"] = parameterMapList

	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}
	if v, ok := d.GetOkExists("renew_period"); ok && v.(int) > 0 {
		request["RenewPeriod"] = v
	}
	if v, ok := d.GetOk("renew_status"); ok {
		request["RenewalStatus"] = v
	}
	request["SubscriptionType"] = "Subscription"
	if v, ok := d.GetOk("payment_type"); ok {
		request["SubscriptionType"] = v.(string)
	}
	var endpoint string
	request["ProductCode"] = "kms"
	request["ProductType"] = "kms_ddi_public_cn"
	if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
		request["ProductCode"] = "kms"
		request["ProductType"] = "kms_ppi_public_cn"
	}
	if client.IsInternationalAccount() {
		request["ProductCode"] = "kms"
		request["ProductType"] = "kms_ddi_public_intl"
		if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
			request["ProductCode"] = "kms"
			request["ProductType"] = "kms_ppi_public_intl"
		}
	}
	wait := helper.IncrementalWait(5*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InternalError"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductCode"] = "kms"
				request["ProductType"] = "kms_ddi_public_intl"
				if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
					request["ProductCode"] = "kms"
					request["ProductType"] = "kms_ppi_public_intl"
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_kms_instance", action, errs.AlibabaCloudSdkGoERROR)
	}
	if fmt.Sprint(response["Success"]) == "null" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}
	if fmt.Sprint(response["Success"]) != "true" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}

	id, _ := jsonpath.Get("$.Data.InstanceId", response)
	d.SetId(fmt.Sprint(id))

	kmsService := KmsServiceV2{client}
	stateConfig := helper.BuildStateConf([]string{}, []string{fmt.Sprint(id)}, d.Timeout(schema.TimeoutCreate), 10*time.Second, kmsService.KmsInstanceStateRefreshFunc(d.Id(), "InstanceId", []string{}))
	if _, err := stateConfig.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	action = "ConnectKmsInstance"
	request = make(map[string]interface{})
	request["VpcId"] = d.Get("vpc_id")
	request["KmsInstanceId"] = d.Id()
	request["KMProvider"] = "Aliyun"
	zoneIdsJsonPath, err := jsonpath.Get("$", d.Get("zone_ids"))
	if err == nil {
		request["ZoneIds"] = convert.ConvertListToCommaSeparate(convert.ConvertToInterfaceArray(zoneIdsJsonPath))
	}

	vswitchIdsJsonPath, err := jsonpath.Get("$", d.Get("vswitch_ids"))
	if err == nil {
		request["VSwitchIds"] = convert.ConvertListToCommaSeparate(convert.ConvertToInterfaceArray(vswitchIdsJsonPath))
	}

	wait = helper.IncrementalWait(5*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Forbidden.RamRoleNotFound"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_kms_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(request["KmsInstanceId"]))

	kmsServiceV2 := KmsServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Connected"}, d.Timeout(schema.TimeoutCreate), 5*time.Minute, kmsServiceV2.KmsInstanceStateRefreshFunc(d.Id(), "Status", []string{"Error"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudKmsInstanceUpdate(d, meta)
}

func resourceAliCloudKmsInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	kmsServiceV2 := KmsServiceV2{client}

	objectRaw, err := kmsServiceV2.DescribeKmsInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_kms_instance DescribeKmsInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("ca_certificate_chain_pem", objectRaw["CaCertificateChainPem"])
	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("deletion_protection", objectRaw["DeletionProtection"])
	d.Set("end_date", objectRaw["EndDate"])
	d.Set("instance_name", objectRaw["InstanceName"])
	d.Set("key_num", objectRaw["KeyNum"])
	d.Set("log", objectRaw["Log"])
	d.Set("log_storage", objectRaw["LogStorage"])
	d.Set("payment_type", convertKmsInstanceKmsInstanceChargeTypeResponse(objectRaw["ChargeType"]))
	d.Set("product_version", objectRaw["ProductVersion"])
	secret_numVal, formatErr := convert.FormatInt(objectRaw["SecretNum"])
	if formatErr != nil {
		return formatErr
	}
	d.Set("secret_num", secret_numVal)
	d.Set("spec", objectRaw["Spec"])
	d.Set("status", objectRaw["Status"])
	d.Set("vpc_id", objectRaw["VpcId"])
	d.Set("vpc_num", objectRaw["VpcNum"])

	bindVpcRaw, _ := jsonpath.Get("$.BindVpcs.BindVpc", objectRaw)
	bindVpcsMaps := make([]map[string]interface{}, 0)
	if bindVpcRaw != nil {
		for _, bindVpcChildRaw := range convert.ConvertToInterfaceArray(bindVpcRaw) {
			bindVpcsMap := make(map[string]interface{})
			bindVpcChildRaw := bindVpcChildRaw.(map[string]interface{})
			bindVpcsMap["region_id"] = bindVpcChildRaw["RegionId"]
			bindVpcsMap["vswitch_id"] = bindVpcChildRaw["VSwitchId"]
			bindVpcsMap["vpc_id"] = bindVpcChildRaw["VpcId"]
			if v, ok := bindVpcChildRaw["VpcOwnerId"]; ok {
				bindVpcsMap["vpc_owner_id"] = v
			}

			bindVpcsMaps = append(bindVpcsMaps, bindVpcsMap)
		}
	}
	if err := d.Set("bind_vpcs", bindVpcsMaps); err != nil {
		return err
	}

	vswitchIdsRaw := make([]interface{}, 0)
	if objectRaw["VswitchIds"] != nil {
		vswitchIdsRaw = convert.ConvertToInterfaceArray(objectRaw["VswitchIds"])
	}

	d.Set("vswitch_ids", vswitchIdsRaw)
	zoneIdsRaw := make([]interface{}, 0)
	if objectRaw["ZoneIds"] != nil {
		zoneIdsRaw = convert.ConvertToInterfaceArray(objectRaw["ZoneIds"])
	}

	d.Set("zone_ids", zoneIdsRaw)
	kmsInstanceRecordAppliedIds(d)
	kmsInstanceSeedAppliedIds(d, vswitchIdsRaw, zoneIdsRaw)

	objectRaw, err = kmsServiceV2.DescribeInstanceQueryAvailableInstances(d)
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	d.Set("renew_period", objectRaw["RenewalDuration"])
	d.Set("renew_status", objectRaw["RenewStatus"])
	kmsInstanceRecordAppliedRenewPeriod(d)
	kmsInstanceSeedAppliedRenewPeriod(d)

	objectRaw, err = kmsServiceV2.DescribeInstanceListTagResources(d.Id())
	if err != nil && !errs.NotFoundError(err) && !errs.IsExpectedErrors(err, []string{"Rejected.Uninitialized"}) {
		return errs.WrapError(err)
	}

	tagsMaps, _ := jsonpath.Get("$.TagResources.TagResource", objectRaw)
	d.Set("tags", tags.TagsToMap(tagsMaps))
	return nil
}

func resourceAliCloudKmsInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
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

	parameterMapList := make([]map[string]interface{}, 0)

	if !d.IsNewResource() && d.HasChange("vpc_num") {
		update = true

		if v, ok := d.GetOk("vpc_num"); ok {
			parameterMapList = append(parameterMapList, map[string]interface{}{
				"Code":  "VpcNum",
				"Value": fmt.Sprint(v),
			})
		}
	}

	if !d.IsNewResource() && d.HasChange("spec") {
		update = true

		if v, ok := d.GetOk("spec"); ok {
			parameterMapList = append(parameterMapList, map[string]interface{}{
				"Code":  "Spec",
				"Value": fmt.Sprint(v),
			})
		}
	}

	if !d.IsNewResource() && d.HasChange("secret_num") {
		update = true

		if v, ok := d.GetOk("secret_num"); ok {
			parameterMapList = append(parameterMapList, map[string]interface{}{
				"Code":  "SecretNum",
				"Value": fmt.Sprint(v),
			})
		}
	}

	if !d.IsNewResource() && d.HasChange("key_num") {
		update = true

		if v, ok := d.GetOk("key_num"); ok {
			parameterMapList = append(parameterMapList, map[string]interface{}{
				"Code":  "KeyNum",
				"Value": fmt.Sprint(v),
			})
		}
	}

	if !d.IsNewResource() && d.HasChange("product_version") {
		update = true

		if v, ok := d.GetOk("product_version"); ok {
			parameterMapList = append(parameterMapList, map[string]interface{}{
				"Code":  "ProductVersion",
				"Value": v,
			})
		}
	}

	if !d.IsNewResource() && d.HasChanges("log", "log_storage") {
		update = true
	}

	if v, ok := d.GetOk("log"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "Log",
			"Value": v,
		})
	}
	if v, ok := d.GetOk("log_storage"); ok {
		parameterMapList = append(parameterMapList, map[string]interface{}{
			"Code":  "LogStorage",
			"Value": fmt.Sprint(v),
		})
	}
	request["Parameter"] = parameterMapList

	if !d.IsNewResource() && d.HasChange("payment_type") {
		update = true
	}
	request["SubscriptionType"] = d.Get("payment_type")
	request["ModifyType"] = "Upgrade"
	var endpoint string
	request["ProductCode"] = "kms"
	request["ProductType"] = "kms_ddi_public_cn"
	if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
		request["ProductCode"] = "kms"
		request["ProductType"] = "kms_ppi_public_cn"
	}
	if client.IsInternationalAccount() {
		request["ProductCode"] = "kms"
		request["ProductType"] = "kms_ddi_public_intl"
		if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
			request["ProductCode"] = "kms"
			request["ProductType"] = "kms_ppi_public_intl"
		}
	}
	if update {
		wait := helper.IncrementalWait(5*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InternalError"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					request["ProductCode"] = "kms"
					request["ProductType"] = "kms_ddi_public_intl"
					if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
						request["ProductCode"] = "kms"
						request["ProductType"] = "kms_ppi_public_intl"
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
		kmsServiceV2 := KmsServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"#CHECKSET"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, kmsServiceV2.KmsInstanceStateRefreshFunc(d.Id(), "#KeyNum", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "UpdateKmsInstanceBindVpc"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["KmsInstanceId"] = d.Id()

	if d.HasChange("bind_vpcs") {
		update = true
	}
	if v, ok := d.GetOk("bind_vpcs"); ok || d.HasChange("bind_vpcs") {
		bindVpcsMapsArray := make([]interface{}, 0)
		for _, dataLoop := range convert.ConvertToInterfaceArray(v) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["VpcId"] = dataLoopTmp["vpc_id"]

			if vpcOwnerIdRaw, ok := dataLoopTmp["vpc_owner_id"]; ok && vpcOwnerIdRaw != "" {
				vpcOwnerId1, _ := strconv.ParseInt(vpcOwnerIdRaw.(string), 10, 64)
				dataLoopMap["VpcOwnerId"] = vpcOwnerId1

			}
			dataLoopMap["RegionId"] = dataLoopTmp["region_id"]
			dataLoopMap["VSwitchId"] = dataLoopTmp["vswitch_id"]
			bindVpcsMapsArray = append(bindVpcsMapsArray, dataLoopMap)
		}
		bindVpcsMapsJson, err := json.Marshal(bindVpcsMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		query["BindVpcs"] = string(bindVpcsMapsJson)
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcGet("Kms", "2016-01-20", action, query, request)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Forbidden.KMSInstanceInUpgrade"}) || helper.NeedRetry(err) {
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
	update = false
	action = "UpdateKmsInstance"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["KmsInstanceId"] = d.Id()

	if d.HasChange("instance_name") {
		update = true
		request["InstanceName"] = d.Get("instance_name")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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
	update = false
	action = "SetRenewal"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceIDs"] = d.Id()

	if !d.IsNewResource() && d.HasChange("renew_status") {
		update = true
	}
	request["RenewalStatus"] = d.Get("renew_status")
	if !d.IsNewResource() && d.HasChange("renew_period") {
		update = true
		request["RenewalPeriod"] = d.Get("renew_period")
	}

	if v, ok := d.GetOk("renewal_period_unit"); ok {
		request["RenewalPeriodUnit"] = v
	}
	if !d.IsNewResource() && d.HasChange("payment_type") {
		update = true
		request["SubscriptionType"] = d.Get("payment_type")
	}

	request["ProductCode"] = "kms"
	request["ProductType"] = "kms_ddi_public_cn"
	if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
		request["ProductCode"] = "kms"
		request["ProductType"] = "kms_ppi_public_cn"
	}
	if client.IsInternationalAccount() {
		request["ProductCode"] = "kms"
		request["ProductType"] = "kms_ddi_public_intl"
		if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
			request["ProductCode"] = "kms"
			request["ProductType"] = "kms_ppi_public_intl"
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
					request["ProductCode"] = "kms"
					request["ProductType"] = "kms_ddi_public_intl"
					if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
						request["ProductCode"] = "kms"
						request["ProductType"] = "kms_ppi_public_intl"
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
	action = "SetDeletionProtection"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["KmsInstanceId"] = d.Id()

	if d.HasChange("deletion_protection") {
		update = true

		if v, ok := d.GetOkExists("deletion_protection"); ok {
			request["EnableDeletionProtection"] = v
		}
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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

	if d.HasChange("tags") {
		kmsServiceV2 := KmsServiceV2{client}
		if err := kmsServiceV2.SetResourceTags(d, "instance"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return resourceAliCloudKmsInstanceRead(d, meta)
}

func resourceAliCloudKmsInstanceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	enableDelete := false
	if v, ok := d.GetOkExists("payment_type"); ok {
		if helper.InArray(fmt.Sprint(v), []string{"Subscription"}) {
			enableDelete = true
		}
	}
	if enableDelete {
		action := "RefundInstance"
		var request map[string]interface{}
		var response map[string]interface{}
		query := make(map[string]interface{})
		var err error
		request = make(map[string]interface{})
		request["InstanceId"] = d.Id()

		request["ClientToken"] = helper.BuildClientToken(action)

		request["ImmediatelyRelease"] = "1"
		var endpoint string
		request["ProductCode"] = "kms"
		request["ProductType"] = "kms_ddi_public_cn"
		if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
			request["ProductCode"] = "kms"
			request["ProductType"] = "kms_ppi_public_cn"
		}
		if client.IsInternationalAccount() {
			request["ProductCode"] = "kms"
			request["ProductType"] = "kms_ddi_public_intl"
			if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
				request["ProductCode"] = "kms"
				request["ProductType"] = "kms_ppi_public_intl"
			}
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					request["ProductCode"] = "kms"
					request["ProductType"] = "kms_ddi_public_intl"
					if v, ok := d.GetOk("payment_type"); ok && v == "PayAsYouGo" {
						request["ProductCode"] = "kms"
						request["ProductType"] = "kms_ppi_public_intl"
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
			if errs.IsExpectedErrors(err, []string{"ResourceNotExists"}) || errs.NotFoundError(err) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		kmsServiceV2 := KmsServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 30*time.Second, kmsServiceV2.KmsInstanceStateRefreshFunc(d.Id(), "$.InstanceId", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	enableDelete = false
	if v, ok := d.GetOkExists("payment_type"); ok {
		if helper.InArray(fmt.Sprint(v), []string{"PayAsYouGo"}) {
			enableDelete = true
		}
	}
	if enableDelete {
		action := "ReleaseKmsInstance"
		var request map[string]interface{}
		var response map[string]interface{}
		query := make(map[string]interface{})
		var err error
		request = make(map[string]interface{})
		request["KmsInstanceId"] = d.Id()

		if v, ok := d.GetOk("force_delete_without_backup"); ok {
			request["ForceDeleteWithoutBackup"] = v
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
			response, err = client.RpcPost("Kms", "2016-01-20", action, query, request, true)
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
			if errs.NotFoundError(err) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

	}
	return nil
}

func convertKmsInstanceKmsInstanceChargeTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "PREPAY":
		return "Subscription"
	case "POSTPAY":
		return "PayAsYouGo"
	}
	return source
}

// kmsInstancePeriodDiffSuppressFunc bounds the drift rule for period: the
// subscription duration is only submitted on create, the update request never
// carries it, and the API reports nothing Read could store. An imported state
// therefore holds no period at all, and the schema default showing up against
// the empty state value would surface an in-place change no apply acts on.
// A create diff also reports the empty old value, and suppressing it would
// drop the attribute from the planned instance, so the create request would
// be built without the duration: never suppress a resource that has no ID yet.
func kmsInstancePeriodDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	if d == nil || d.Id() == "" {
		return false
	}
	return kmsInstancePeriodChangeSuppressed(d.Get("payment_type"), old)
}

func kmsInstancePeriodChangeSuppressed(paymentType interface{}, old string) bool {
	if v, ok := paymentType.(string); ok && v == "PayAsYouGo" {
		return true
	}
	// Only an imported state records no period: every applied state carries the
	// configured value. The provider would not act on the difference anyway,
	// so keep it out of the plan.
	return old == ""
}

// kmsInstanceIdsOrderDiffSuppressFunc suppresses cosmetic vswitch_ids and
// zone_ids differences. GetKmsInstance reports the full deployment of the
// instance, primary plus backend-managed standby entries, in arbitrary order,
// and both fields are ForceNew: without suppression an unchanged
// configuration would destroy and recreate a live instance holding keys on
// every plan. Removing or switching a configured entry stays a real
// difference and keeps forcing a replacement; see
// kmsInstanceIdsChangeSuppressed for the exact rule.
func kmsInstanceIdsOrderDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	if d != nil {
		attr := strings.SplitN(k, ".", 2)[0]
		oldValue, newValue := d.GetChange(attr)
		return kmsInstanceIdsChangeSuppressed(oldValue, newValue, d.Get(attr+"_last_applied"))
	}
	// No ResourceData carries the two sides (the bounded-suppressor unit net
	// calls this function with a nil d), so fall back to the comma-separated
	// serialization. Without the recorded configuration only order can be told
	// apart; removals and additions stay real differences.
	return kmsInstanceIdsChangeSuppressed(kmsInstanceSplitMembers(old), kmsInstanceSplitMembers(new), nil)
}

// kmsInstanceSplitMembers parses the comma-separated serialization of one side of a
// vswitch_ids or zone_ids value when no ResourceData carries it.
func kmsInstanceSplitMembers(s string) interface{} {
	if s == "" {
		return []interface{}{}
	}
	return strings.Split(s, ",")
}

// kmsInstanceRenewPeriodDiffSuppressFunc bounds the drift rule for renew_period:
// the order query reports RenewalDuration = 0 while renewal is manual, so a
// configured period would show up as an in-place change on every plan. The
// zero from the backend is not drift only while the configuration still asks
// for the period recorded at the last apply (renew_period_last_applied); an
// explicit change to the period stays a real difference, so SetRenewal still
// submits the new period. The difference also becomes real as soon as
// renew_status is AutoRenewal, the only status that acts on the period.
func kmsInstanceRenewPeriodDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	return kmsInstanceRenewPeriodChangeSuppressed(d.Get("payment_type"), d.Get("renew_status"), d.Get("renew_period_last_applied"), old, new)
}

func kmsInstanceRenewPeriodChangeSuppressed(paymentType, renewStatus, applied interface{}, old, new string) bool {
	if v, ok := paymentType.(string); ok && v == "PayAsYouGo" {
		return true
	}
	if v, ok := renewStatus.(string); ok && v == "ManualRenewal" && old == "0" {
		// The backend reports no period while renewal is manual. That zero only
		// masks the difference while the configuration equals the period
		// recorded at the last apply; a configuration that differs from the
		// record is an explicit change and stays visible.
		return fmt.Sprint(applied) == new
	}
	return false
}

// kmsInstanceIdsChangeSuppressed reports whether a vswitch_ids or zone_ids
// difference is cosmetic. old is what the API reported, new is the current
// configuration and applied is the configuration recorded at the last apply
// (zone_ids_last_applied / vswitch_ids_last_applied):
//
//   - old and new equal as multisets: an order-only change, the API does not
//     report the order the configuration asked for.
//   - new asking for an entry old does not report: a real difference, never
//     suppressed.
//   - applied empty: the state was written by a provider version without the
//     bookkeeping attributes or by terraform import. The extra state entries
//     cannot be told apart from configured entries the user removed, so the
//     difference stays visible and keeps forcing a replacement rather than
//     silently diverging from the configuration. The apply that follows
//     records the configuration, and later plans of an unchanged
//     configuration converge to no change.
//   - otherwise new equals the last applied configuration, so every extra
//     old entry was appended by the backend: suppressed. A new that differs
//     from the last applied configuration removed or switched a configured
//     entry and forces a replacement.
func kmsInstanceIdsChangeSuppressed(old, new, applied interface{}) bool {
	oldList := convert.ConvertToInterfaceArray(old)
	newList := convert.ConvertToInterfaceArray(new)
	if kmsInstanceIdsMultisetEqual(oldList, newList) {
		return true
	}
	if !kmsInstanceIdsMultisetWithin(oldList, newList) {
		return false
	}
	appliedList := convert.ConvertToInterfaceArray(applied)
	if len(appliedList) == 0 {
		return false
	}
	return kmsInstanceIdsMultisetEqual(newList, appliedList)
}

// kmsInstanceIdsMultisetEqual reports whether old and new hold the same
// entries counting duplicates, order aside.
func kmsInstanceIdsMultisetEqual(old, new []interface{}) bool {
	return kmsInstanceIdsMultisetWithin(old, new) && kmsInstanceIdsMultisetWithin(new, old)
}

// kmsInstanceIdsMultisetWithin reports whether every entry of new is present
// in old, counting duplicates and ignoring order.
func kmsInstanceIdsMultisetWithin(old, new []interface{}) bool {
	counter := make(map[string]int, len(old))
	for _, item := range old {
		counter[fmt.Sprint(item)]++
	}
	for _, item := range new {
		key := fmt.Sprint(item)
		counter[key]--
		if counter[key] < 0 {
			return false
		}
	}
	return true
}

// kmsInstanceRecordAppliedIds records the configured zone and vSwitch IDs in
// the zone_ids_last_applied and vswitch_ids_last_applied attributes whenever
// Terraform hands the SDK the raw configuration: the Read calls at the end of
// a create or an update apply, which run with the diff attached. Plain plan
// refreshes run without a configuration and leave the recorded values
// untouched, so they keep describing the last applied configuration.
func kmsInstanceRecordAppliedIds(d *schema.ResourceData) {
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() || !rawConfig.Type().IsObjectType() {
		return
	}
	configType := rawConfig.Type()
	// providerlint requires a literal, constant, or the string map range key as
	// the Set key, so the map is keyed by the bookkeeping attribute itself and
	// ranged with that key in the Set call.
	bookkeeping := map[string]string{
		"zone_ids_last_applied":    "zone_ids",
		"vswitch_ids_last_applied": "vswitch_ids",
	}
	for lastApplied, attr := range bookkeeping {
		if !configType.HasAttribute(attr) {
			continue
		}
		if value := rawConfig.GetAttr(attr); value.IsKnown() && !value.IsNull() && value.LengthInt() > 0 {
			// Read writes the API deployment into the schema attribute above, so
			// d.Get would hand back the API list, not the configuration. Take the
			// entries from the raw configuration itself instead: last-applied
			// must equal the configuration the user applied.
			ids := make([]interface{}, 0, value.LengthInt())
			for it := value.ElementIterator(); it.Next(); {
				_, entry := it.Element()
				if !entry.IsKnown() || entry.IsNull() {
					continue
				}
				ids = append(ids, entry.AsString())
			}
			_ = d.Set(lastApplied, ids)
		}
	}
}

// kmsInstanceSeedAppliedIds initializes the bookkeeping attributes when the
// state carries no record yet and this Read has no configuration to record
// from: a state written by terraform import, or by a provider version without
// the bookkeeping attributes. The backend deployment is the stand-in. The two
// computed attributes stay non-empty, so a plan after an import no longer
// surfaces a spurious "known after apply" change on them; the suppression
// decisions do not change, because the seeded record equals the old state, and
// a configuration that differs from the old state never equals the record (see
// kmsInstanceIdsChangeSuppressed: that branch only suppresses when the
// configuration equals the record). The first apply then overwrites the seed
// with the real configuration.
func kmsInstanceSeedAppliedIds(d *schema.ResourceData, vswitchIdsRaw, zoneIdsRaw []interface{}) {
	seeds := map[string][]interface{}{
		"vswitch_ids_last_applied": vswitchIdsRaw,
		"zone_ids_last_applied":    zoneIdsRaw,
	}
	for attr, seed := range seeds {
		if len(seed) == 0 {
			continue
		}
		if recorded, ok := d.Get(attr).([]interface{}); ok && len(recorded) > 0 {
			continue
		}
		_ = d.Set(attr, seed)
	}
}

// kmsInstanceRecordAppliedRenewPeriod records the configured renew_period in
// the renew_period_last_applied attribute whenever Terraform hands the SDK the
// raw configuration: the Read calls at the end of a create or an update apply,
// which run with the diff attached. Plain plan refreshes run without a
// configuration and leave the recorded value untouched, so it keeps describing
// the last applied configuration. Read has already stored the order query's
// value into renew_period by the time this runs, so the value is taken from
// the raw configuration itself, not from d.Get.
func kmsInstanceRecordAppliedRenewPeriod(d *schema.ResourceData) {
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() || !rawConfig.Type().IsObjectType() {
		return
	}
	if !rawConfig.Type().HasAttribute("renew_period") {
		return
	}
	if value := rawConfig.GetAttr("renew_period"); value.IsKnown() && !value.IsNull() {
		period, _ := value.AsBigFloat().Int64()
		_ = d.Set("renew_period_last_applied", period)
	}
}

// kmsInstanceSeedAppliedRenewPeriod initializes renew_period_last_applied
// when the state carries no record yet and this Read has no configuration to
// record from: a state written by terraform import, or by a provider version
// without the attribute. The value Read just stored from the order query is
// the stand-in, so a plan after an import no longer surfaces a spurious
// "known after apply" change on the computed attribute. The seed equals the
// old value the suppression rule compares against, so the suppression
// decisions do not change: the rule only hides the backend's zero while the
// configuration equals the record, and any diff the rule sees holds a
// configuration that differs from the old state, hence from the seed. The
// first apply then overwrites the seed with the real configuration.
func kmsInstanceSeedAppliedRenewPeriod(d *schema.ResourceData) {
	// The set layer Read writes through outranks the state layer, so a record
	// kmsInstanceRecordAppliedRenewPeriod just wrote — or a record an earlier
	// apply persisted in the state — is never overwritten by the backend value.
	if _, recorded := d.GetOkExists("renew_period_last_applied"); recorded {
		return
	}
	_ = d.Set("renew_period_last_applied", d.Get("renew_period"))
}
