package amqpopen

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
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

func ResourceAmqpInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudAmqpInstanceCreate,
		Read:   resourceAliCloudAmqpInstanceRead,
		Update: resourceAliCloudAmqpInstanceUpdate,
		Delete: resourceAliCloudAmqpInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"auth_model": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"ram", "openSource"}, false),
			},
			"auto_renew": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"edition": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"encrypted_instance": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"instance_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"instance_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"professional", "enterprise", "vip", "serverless"}, false),
			},
			"listener_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"tcp_and_ssl", "ssl_only"}, false),
			},
			"kms_key_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"max_connections": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"max_eip_tps": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOkExists("support_eip"); ok && v.(bool) {
						return false
					}
					return true
				},
			},
			"max_tps": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"modify_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Upgrade", "Downgrade"}, false),
			},
			"payment_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Subscription", "PayAsYouGo"}, false),
			},
			"period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1, 2, 3, 6, 12, 24}),
			},
			"period_cycle": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"Month", "Year"}, false),
			},
			"provisioned_capacity": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"queue_capacity": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"renewal_duration": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{0, 1, 2, 3, 6, 12}),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "Subscription" {
						if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
							return false
						}
					}
					return true
				},
			},
			"renewal_duration_unit": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Month", "Year"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "Subscription" {
						if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
							return false
						}
					}
					return true
				},
			},
			"renewal_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"AutoRenewal", "ManualRenewal", "NotRenewal"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("payment_type"); ok && v.(string) == "Subscription" {
						return false
					}
					return true
				},
			},
			"security_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"serverless_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"onDemand", "provisioned"}, false),
			},
			"serverless_switch": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"storage_size": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("instance_type"); ok && v.(string) == "vip" {
						return false
					}
					return true
				},
			},
			"support_eip": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"support_tracing": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"tags": tags.TagsSchema(),
			"tracing_storage_time": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntInSlice([]int{-1, 0, 3, 7, 15}),
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"vswitch_ids": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func resourceAliCloudAmqpInstanceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*tfclient.AliyunClient)

	action := "CreateInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	request["PaymentType"] = d.Get("payment_type")
	if v, ok := d.GetOk("period_cycle"); ok {
		request["PeriodCycle"] = v
	}
	if v, ok := d.GetOk("security_group_id"); ok {
		request["SecurityGroupId"] = v
	}
	if v, ok := d.GetOk("max_eip_tps"); ok {
		request["MaxEipTps"] = v
	}
	if v, ok := d.GetOk("serverless_charge_type"); ok {
		request["ServerlessChargeType"] = v
	}
	if v, ok := d.GetOk("edition"); ok {
		request["Edition"] = v
	}
	if err := addAmqpInstanceEncryptionCreateRequest(d, request); err != nil {
		return err
	}
	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}
	if v, ok := d.GetOk("auth_model"); ok {
		request["AuthModel"] = v
	}
	if v, ok := d.GetOk("renewal_status"); ok {
		request["RenewStatus"] = v
	}
	if v, ok := d.GetOk("storage_size"); ok {
		request["StorageSize"] = v
	}
	if v, ok := d.GetOkExists("auto_renew"); ok {
		request["AutoRenew"] = v
	}
	if v, ok := d.GetOk("max_tps"); ok {
		request["MaxPrivateTps"] = v
	}
	if v, ok := d.GetOkExists("tracing_storage_time"); ok {
		request["TracingStorageTime"] = v
	}
	if v, ok := d.GetOk("renewal_duration_unit"); ok {
		request["RenewalDurationUnit"] = v
	}
	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}
	if v, ok := d.GetOkExists("renewal_duration"); ok {
		request["AutoRenewPeriod"] = v
	}
	if v, ok := d.GetOkExists("support_tracing"); ok {
		request["SupportTracing"] = v
	}
	if v, ok := d.GetOkExists("support_eip"); ok {
		request["SupportEip"] = v
	}
	if v, ok := d.GetOkExists("serverless_switch"); ok {
		request["ServerlessSwitch"] = v
	}
	if err := addAmqpInstanceTagsCreateRequest(d, request); err != nil {
		return err
	}
	if v, ok := d.GetOk("vswitch_ids"); ok {
		vswitchIdsMapsArray := convert.ConvertListToJsonString(convert.ConvertToInterfaceArray(v))
		request["VswitchIds"] = vswitchIdsMapsArray
	}

	if v, ok := d.GetOk("listener_mode"); ok {
		request["ListenerMode"] = v
	}
	if v, ok := d.GetOk("queue_capacity"); ok {
		request["QueueCapacity"] = v
	}
	if v, ok := d.GetOk("vpc_id"); ok {
		request["VpcId"] = v
	}
	if v, ok := d.GetOkExists("provisioned_capacity"); ok {
		request["ProvisionedCapacity"] = v
	}
	if v, ok := d.GetOkExists("period"); ok {
		request["Period"] = v
	}
	if v, ok := d.GetOkExists("max_connections"); ok {
		request["MaxConnections"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("amqp-open", "2019-12-12", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_amqp_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["Data"]))

	amqpServiceV2 := NewAmqpServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"SERVING"}, d.Timeout(schema.TimeoutCreate), 4*time.Minute, amqpServiceV2.AmqpInstanceStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudAmqpInstanceRead(d, meta)
}

func resourceAliCloudAmqpInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	amqpServiceV2 := NewAmqpServiceV2(client)

	objectRaw, err := amqpServiceV2.DescribeAmqpInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_amqp_instance DescribeAmqpInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["OrderCreateTime"])
	d.Set("edition", objectRaw["Edition"])
	d.Set("encrypted_instance", objectRaw["EncryptedInstance"])
	d.Set("instance_name", objectRaw["InstanceName"])
	d.Set("instance_type", convertAmqpInstanceDataInstanceTypeResponse(objectRaw["InstanceType"]))
	d.Set("listener_mode", objectRaw["ListenerMode"])
	d.Set("kms_key_id", objectRaw["KmsKeyId"])
	d.Set("max_connections", objectRaw["MaxConnections"])
	d.Set("max_eip_tps", objectRaw["MaxEipTps"])
	d.Set("max_tps", objectRaw["MaxTps"])
	d.Set("provisioned_capacity", objectRaw["ProvisionedCapacity"])
	d.Set("queue_capacity", objectRaw["MaxQueue"])
	d.Set("security_group_id", objectRaw["SecurityGroupId"])
	d.Set("serverless_switch", objectRaw["ServerlessSwitch"])
	d.Set("status", objectRaw["Status"])
	d.Set("storage_size", objectRaw["StorageSize"])
	d.Set("support_eip", objectRaw["SupportEIP"])
	d.Set("support_tracing", objectRaw["SupportTracing"])
	d.Set("tracing_storage_time", objectRaw["TracingStorageTime"])
	d.Set("vpc_id", objectRaw["VpcId"])

	vswitchIdsRaw := make([]interface{}, 0)
	if objectRaw["VswitchIds"] != nil {
		vswitchIdsRaw = convert.ConvertToInterfaceArray(objectRaw["VswitchIds"])
	}

	d.Set("vswitch_ids", vswitchIdsRaw)

	tagsObject, err := amqpServiceV2.DescribeInstanceListTagResources(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(tagsObject["TagResources"]))

	if convertAmqpInstanceDataInstanceTypeResponse(objectRaw["InstanceType"]) == "SERVERLESS" {
		d.Set("payment_type", "PayAsYouGo")
		return nil
	}

	objectRaw, err = amqpServiceV2.DescribeInstanceQueryAvailableInstances(d.Id())
	if err != nil && !errs.NotFoundError(err) {
		return errs.WrapError(err)
	}

	if v, ok := objectRaw["CreateTime"].(string); ok {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			d.Set("create_time", fmt.Sprint(t.UnixMilli()))
		}
	}
	d.Set("payment_type", objectRaw["SubscriptionType"])
	d.Set("renewal_duration", objectRaw["RenewalDuration"])
	d.Set("renewal_duration_unit", convertAmqpInstanceDataInstanceListRenewalDurationUnitResponse(objectRaw["RenewalDurationUnit"]))
	d.Set("renewal_status", objectRaw["RenewStatus"])

	return nil
}

func resourceAliCloudAmqpInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	action := "SetRenewal"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceIDs"] = d.Id()

	request["ProductCode"] = "ons"
	if d.HasChange("payment_type") {
		update = true
	}
	request["SubscriptionType"] = d.Get("payment_type")
	if d.HasChange("renewal_duration_unit") {
		update = true
	}
	if v, ok := d.GetOk("renewal_duration_unit"); ok {
		request["RenewalPeriodUnit"] = convertAmqpInstanceRenewalPeriodUnitRequest(fmt.Sprint(v))
	}

	if d.HasChange("renewal_status") {
		update = true
	}
	if v, ok := d.GetOk("renewal_status"); ok {
		request["RenewalStatus"] = v
	}

	if d.HasChange("renewal_duration") {
		update = true

		if v, ok := d.GetOkExists("renewal_duration"); ok {
			request["RenewalPeriod"] = v
		}
	}

	var endpoint string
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
					request["ProductType"] = "ons_onsproxy_public_intl"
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
	action = "UpdateInstanceName"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if d.HasChange("instance_name") {
		update = true
	}
	if v, ok := d.GetOk("instance_name"); ok {
		request["InstanceName"] = v
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("amqp-open", "2019-12-12", action, query, request, true)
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
	action = "UpdateInstance"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if d.HasChange("max_tps") {
		update = true
	}
	if v, ok := d.GetOk("max_tps"); ok && fmt.Sprint(v) != "-1" && !strings.Contains(strings.ToLower(fmt.Sprint(v)), "serverless") {
		request["MaxPrivateTps"] = v
	}

	if d.HasChange("tracing_storage_time") {
		update = true
	}
	if v, ok := d.GetOkExists("tracing_storage_time"); ok && fmt.Sprint(v) != "-1" {
		request["TracingStorageTime"] = v
	}

	if v, ok := d.GetOk("modify_type"); ok {
		request["ModifyType"] = convertAmqpInstanceModifyTypeRequest(v.(string))
	}

	if d.HasChange("support_tracing") {
		update = true
	}
	if v, ok := d.GetOk("support_tracing"); ok {
		request["SupportTracing"] = v
	}

	if d.HasChange("support_eip") {
		update = true
	}
	if v, ok := d.GetOkExists("support_eip"); ok {
		request["SupportEip"] = v
	}

	if d.HasChange("max_eip_tps") {
		update = true
	}
	if v, ok := d.GetOk("max_eip_tps"); ok && fmt.Sprint(v) != "-1" && d.Get("support_eip").(bool) {
		request["MaxEipTps"] = v
	}

	if d.HasChange("serverless_charge_type") {
		update = true
	}
	if v, ok := d.GetOk("serverless_charge_type"); ok {
		request["ServerlessChargeType"] = v
	}

	if d.HasChange("edition") {
		update = true
	}
	if v, ok := d.GetOk("edition"); ok {
		request["Edition"] = v
	}

	if d.HasChange("queue_capacity") {
		update = true
	}
	if v, ok := d.GetOk("queue_capacity"); ok && fmt.Sprint(v) != "-1" && !strings.Contains(strings.ToLower(fmt.Sprint(v)), "serverless") {
		request["QueueCapacity"] = v
	}

	if d.HasChange("instance_type") {
		update = true
	}
	if v, ok := d.GetOk("instance_type"); ok && !strings.Contains(strings.ToLower(fmt.Sprint(v)), "serverless") {
		request["InstanceType"] = v
	}

	if d.HasChange("provisioned_capacity") {
		update = true
	}
	if v, ok := d.GetOkExists("provisioned_capacity"); ok {
		request["ProvisionedCapacity"] = v
	}

	if d.HasChange("storage_size") {
		update = true
	}
	if v, ok := d.GetOk("storage_size"); ok && fmt.Sprint(v) != "-1" {
		request["StorageSize"] = v
	}

	if d.HasChange("max_connections") {
		update = true
	}
	if v, ok := d.GetOk("max_connections"); ok && fmt.Sprint(v) != "-1" && !strings.Contains(strings.ToLower(fmt.Sprint(v)), "serverless") {
		request["MaxConnections"] = v
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("amqp-open", "2019-12-12", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"instanceUpgradeOrDownGradeTopicMigrating", "InstanceUpgradeOrDownGradeTopicMigrating"}) || helper.NeedRetry(err) {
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
		amqpServiceV2 := NewAmqpServiceV2(client)
		stateConf := helper.BuildStateConf([]string{}, []string{"SERVING"}, d.Timeout(schema.TimeoutUpdate), 4*time.Minute, amqpServiceV2.AmqpInstanceStateRefreshFunc(d.Id(), "Status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	update = false
	action = "UpdateInstanceServerlessSwitch"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if d.HasChange("serverless_switch") {
		update = true
	}
	if v, ok := d.GetOkExists("serverless_switch"); ok {
		request["ServerlessSwitch"] = v
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("amqp-open", "2019-12-12", action, query, request, true)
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
		amqpServiceV2 := NewAmqpServiceV2(client)
		if err := amqpServiceV2.SetResourceTags(d, "instance"); err != nil {
			return errs.WrapError(err)
		}
	}

	d.Partial(false)
	return resourceAliCloudAmqpInstanceRead(d, meta)
}

func resourceAliCloudAmqpInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)

	// Subscription (prepaid) instances are refunded through the BssOpenApi
	// RefundInstance API; PayAsYouGo and Serverless (postpaid) instances are
	// released through the amqp-open DeleteInstance API. Read normalizes
	// Serverless to PayAsYouGo, so both postpaid forms share the
	// DeleteInstance path. Branching by payment_type keeps terraform destroy
	// from silently returning nil and leaving a billable instance behind.
	if d.Get("payment_type").(string) == "Subscription" {
		return refundAmqpInstance(d, client)
	}

	// PayAsYouGo / Serverless: release via amqp-open DeleteInstance.
	action := "DeleteInstance"
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("amqp-open", "2019-12-12", action, query, request, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			// An already-absent instance is treated as a successful delete so
			// that terraform destroy is idempotent. DeleteInstance returns
			// InstanceNotExist (verified via OpenAPI metadata) when the
			// instance is gone; the adjacent codes cover related not-found
			// variants returned by the gateway.
			if errs.IsExpectedErrors(err, []string{"InstanceNotExist", "InstanceIdNotExist", "ResourceNotFound"}) {
				return nil
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	amqpServiceV2 := NewAmqpServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 3*time.Minute, amqpServiceV2.AmqpInstanceStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

// refundAmqpInstance refunds a Subscription (prepaid) instance through the
// BssOpenApi RefundInstance API and waits for it to disappear. It is
// idempotent: an already-absent or already-refunded instance succeeds, so a
// repeated terraform destroy does not error out.
func refundAmqpInstance(d *schema.ResourceData, client *tfclient.AliyunClient) error {
	action := "RefundInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	var endpoint string
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	query["InstanceId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	request["ImmediatelyRelease"] = "1"
	request["ProductCode"] = "ons"
	request["ProductType"] = "ons_onsproxy_pre"
	if client.IsInternationalAccount() {
		request["ProductType"] = "ons_onsproxy_public_intl"
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, true, endpoint)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			// An already-absent or already-refunded instance is treated as a
			// successful delete so terraform destroy is idempotent.
			if errs.IsExpectedErrors(err, []string{"ResourceNotExists", "ExistRefundingOrderError"}) {
				return nil
			}
			if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductType"] = "ons_onsproxy_public_intl"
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

	amqpServiceV2 := NewAmqpServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 3*time.Minute, amqpServiceV2.AmqpInstanceStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func convertAmqpInstanceSupportEipRequest(source interface{}) interface{} {
	switch source {
	case false:
		return "eip_false"
	case true:
		return "eip_true"
	}
	return ""
}
func convertAmqpInstanceInstanceTypeResponse(source interface{}) interface{} {
	switch source {
	case "PROFESSIONAL":
		return "professional"
	case "ENTERPRISE":
		return "enterprise"
	case "VIP":
		return "vip"
	}
	return source
}

func convertAmqpInstanceDataInstanceTypeResponse(source interface{}) interface{} {
	switch source {
	case "PROFESSIONAL":
		return "professional"
	case "VIP":
		return "vip"
	case "ENTERPRISE":
		return "enterprise"
	case "SERVERLESS":
		return "serverless"
	}
	return source
}
func convertAmqpInstanceDataInstanceListRenewalDurationUnitResponse(source interface{}) interface{} {
	switch source {
	case "M":
		return "Month"
	case "Y":
		return "Year"
	}
	return source
}
func convertAmqpInstanceRenewalPeriodUnitRequest(source interface{}) interface{} {
	switch source {
	case "Month":
		return "M"
	case "Year":
		return "Y"
	}
	return source
}
func convertAmqpInstanceModifyTypeRequest(source interface{}) interface{} {
	switch source {
	case "Downgrade":
		return "DOWNGRADE"
	case "Upgrade":
		return "UPGRADE"
	}
	return source
}

func addAmqpInstanceEncryptionCreateRequest(d *schema.ResourceData, request map[string]interface{}) error {
	encryptedRaw, encryptedConfigured := d.GetOkExists("encrypted_instance")
	kmsKeyIdRaw, kmsKeyConfigured := d.GetOk("kms_key_id")
	encrypted, _ := encryptedRaw.(bool)
	kmsKeyId := strings.TrimSpace(fmt.Sprint(kmsKeyIdRaw))

	if kmsKeyConfigured && kmsKeyId == "" {
		return fmt.Errorf("kms_key_id must be configured when encrypted_instance is true")
	}
	if kmsKeyConfigured && !encrypted {
		return fmt.Errorf("encrypted_instance must be true when kms_key_id is configured")
	}
	if encrypted && !kmsKeyConfigured {
		return fmt.Errorf("kms_key_id must be configured when encrypted_instance is true")
	}

	if encryptedConfigured {
		request["EncryptedInstance"] = encrypted
	}
	if kmsKeyConfigured {
		request["KmsKeyId"] = kmsKeyId
	}
	return nil
}

// addAmqpInstanceTagsCreateRequest serializes the resource tags into a single
// JSON string parameter expected by the amqp-open CreateInstance API
// (style:json). The expanded Tags.N.Key/Tags.N.Value encoding produced by
// tags.ConvertTags is correct for style:repeatList APIs, but the amqp-open
// CreateInstance API declares Tags with style:json; sending the expanded form
// makes the API accept the request while silently dropping every tag.
func addAmqpInstanceTagsCreateRequest(d *schema.ResourceData, request map[string]interface{}) error {
	if v, ok := d.GetOk("tags"); ok {
		tagsMapsArray := tags.ConvertTags(v.(map[string]interface{}))
		tagsMapsJson, err := json.Marshal(tagsMapsArray)
		if err != nil {
			return errs.WrapError(err)
		}
		request["Tags"] = string(tagsMapsJson)
	}
	return nil
}
