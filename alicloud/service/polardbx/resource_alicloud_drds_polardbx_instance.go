package polardbx

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bssopenapi"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// ResourceDrdsPolardbxInstance returns the alicloud_drds_polardbx_instance
// resource declaration. Exported for register.go and the external unit tests,
// mirroring the other service packages.
func ResourceDrdsPolardbxInstance() *schema.Resource {
	return resourceAliCloudDrdsPolardbxInstance()
}

func resourceAliCloudDrdsPolardbxInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudDrdsPolardbxInstanceCreate,
		Read:   resourceAliCloudDrdsPolardbxInstanceRead,
		Update: resourceAliCloudDrdsPolardbxInstanceUpdate,
		Delete: resourceAliCloudDrdsPolardbxInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: resourceDrdsPolardbxInstanceValidatePrepayBilling,
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(61 * time.Minute),
			Update: schema.DefaultTimeout(61 * time.Minute),
			Delete: schema.DefaultTimeout(61 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"auto_renew": {
				// Computed for the same reason as pay_type: Create persists the
				// remote default (true when the parameter is omitted) and Read
				// backfills the BSS renewal status, so the attribute holds a
				// provider-maintained value. Without Computed, a configuration
				// that omits it would plan a zero value (false) against that
				// state and force a refund-and-replace of the prepaid instance
				// on every plan.
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"cn_class": {
				Type:     schema.TypeString,
				Required: true,
			},
			"cn_node_count": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validators.IntAtLeast(2),
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"delete_dn_ids": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringIsNotEmpty,
				},
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"dn_class": {
				Type:     schema.TypeString,
				Required: true,
			},
			"dn_node_count": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validators.IntAtLeast(2),
			},
			"dn_storage_space": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"engine_version": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"5.7", "8.0"}, false),
			},
			"expire_date": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"is_read_db_instance": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			// pay_type is Optional+Computed without a Default: an unset
			// attribute no longer plans a POSTPAY value against existing
			// (imported) prepaid state — the value is read back from the
			// instance instead, so no ForceNew replacement is triggered.
			// Create still applies the POSTPAY default explicitly.
			"pay_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"POSTPAY", "PREPAY"}, false),
			},
			"period": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Month", "Year"}, false),
			},
			"primary_db_instance_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"primary_zone": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"secondary_zone": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"specified_dn_scale": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"specified_dn_spec_map_json": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"storage_pool_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"storage_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"custom_local_ssd", "cloud_auto"}, false),
			},
			"switch_time": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"switch_time_mode": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"tertiary_zone": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"topology_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"1azone", "3azones"}, false),
			},
			"used_time": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.IntAtLeast(1),
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

// resourceDrdsPolardbxInstanceForceNewAttributes lists every ForceNew
// attribute of the resource. A change on any of them means the plan would
// destroy (refund, for prepaid) and recreate the instance.
var resourceDrdsPolardbxInstanceForceNewAttributes = []string{
	"auto_renew",
	"engine_version",
	"pay_type",
	"period",
	"primary_zone",
	"secondary_zone",
	"storage_type",
	"tertiary_zone",
	"topology_type",
	"used_time",
	"vswitch_id",
	"vpc_id",
}

// resourceDrdsPolardbxInstanceValidatePrepayBilling rejects an invalid
// prepaid billing configuration at plan time. Validating only inside Create
// is too late for an update: apply would first destroy the old instance
// (issuing a refund) and then fail in Create, losing both the instance and
// the money. The check is restricted to plans that would recreate the
// instance, so an imported prepaid instance without billing attributes in
// configuration and without any other change keeps planning no-ops.
// Conversely, a plan whose pay_type is POSTPAY (or defaults to it) must not
// silently drop a configured period/used_time: those prepaid-only parameters
// are rejected so the misconfiguration surfaces at plan time instead of being
// ignored by the postpaid create.
func resourceDrdsPolardbxInstanceValidatePrepayBilling(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	recreate := false
	for _, attr := range resourceDrdsPolardbxInstanceForceNewAttributes {
		if d.HasChange(attr) {
			recreate = true
			break
		}
	}
	if !recreate {
		return nil
	}
	payType := ""
	if d.NewValueKnown("pay_type") {
		payType, _ = d.Get("pay_type").(string)
	}
	if payType == "" {
		// pay_type is Optional+Computed: when the configuration omits it the
		// planned value is unknown until read back, and a replacement falls
		// back to the prior state value at apply time. Validate against that
		// value; if neither is known, Create still validates as a defense.
		if old, _ := d.GetChange("pay_type"); old != nil {
			payType, _ = old.(string)
		}
	}
	// period/used_time may still be unknown at plan time (e.g. driven by a
	// computed value): ResourceDiff.Get then reports the zero value, which
	// would falsely reject a legitimate prepaid plan. Skip the checks for
	// unknown values — Create validates them with the final values at apply
	// time, once they are known.
	periodKnown := d.NewValueKnown("period")
	usedTimeKnown := d.NewValueKnown("used_time")
	period := ""
	if periodKnown {
		period, _ = d.Get("period").(string)
	}
	usedTime := 0
	if usedTimeKnown {
		usedTime, _ = d.Get("used_time").(int)
	}
	if payType != "PREPAY" {
		// period/used_time are prepaid-only billing parameters. When the
		// planned pay_type is POSTPAY (or falls back to it because the
		// configuration omits pay_type and the instance is postpaid), the
		// values would be silently dropped: Create neither validates nor
		// sends them for a postpaid instance. Reject the misconfiguration
		// here so the user learns about it at plan time, before any
		// destroy/refund of a replacement could run.
		if periodKnown && period != "" {
			return fmt.Errorf(`"period" is only valid when "pay_type" is "PREPAY", got "pay_type" %q`, payType)
		}
		if usedTimeKnown && usedTime != 0 {
			return fmt.Errorf(`"used_time" is only valid when "pay_type" is "PREPAY", got "pay_type" %q`, payType)
		}
		return nil
	}
	if periodKnown && period == "" {
		return fmt.Errorf(`"period" must be set when "pay_type" is "PREPAY"`)
	}
	if usedTimeKnown && usedTime == 0 {
		return fmt.Errorf(`"used_time" must be set when "pay_type" is "PREPAY"`)
	}
	if periodKnown && period == "Year" && usedTimeKnown && usedTime > 3 {
		return fmt.Errorf(`"used_time" must be one of {1, 2, 3} when "period" is "Year"`)
	}
	return nil
}

func resourceAliCloudDrdsPolardbxInstanceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateDBInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOk("tertiary_zone"); ok {
		request["TertiaryZone"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	payType, ok := d.GetOk("pay_type")
	if !ok {
		// pay_type is Optional+Computed with no schema Default; create keeps
		// the historical POSTPAY default for an unset attribute.
		payType = "POSTPAY"
	}
	request["PayType"] = payType
	d.Set("pay_type", payType)
	if payType == "PREPAY" {
		// A prepaid (subscription) instance is bought for a fixed duration:
		// Period is the unit (Month/Year) and UsedTime the length of that
		// unit, with Year subscriptions restricted to 1/2/3 by the
		// CreateDBInstance contract.
		period, ok := d.GetOk("period")
		if !ok {
			return fmt.Errorf(`"period" must be set when "pay_type" is "PREPAY"`)
		}
		request["Period"] = period
		usedTime, ok := d.GetOk("used_time")
		if !ok {
			return fmt.Errorf(`"used_time" must be set when "pay_type" is "PREPAY"`)
		}
		if period == "Year" && usedTime.(int) > 3 {
			return fmt.Errorf(`"used_time" must be one of {1, 2, 3} when "period" is "Year"`)
		}
		request["UsedTime"] = usedTime
		autoRenew, ok := d.GetOkExists("auto_renew")
		if !ok {
			// auto_renew is Optional+Computed: on a new resource whose
			// configuration omits it the attribute is plan-time unknown, which
			// reads as "not set" here. CreateDBInstance defaults AutoRenew to
			// true for prepaid instances in that case. Send the remote default
			// explicitly and persist it into state so the local view matches
			// the instance instead of silently diverging.
			autoRenew = true
			d.Set("auto_renew", true)
		}
		request["AutoRenew"] = autoRenew
	} else {
		// Mirror of the plan-phase check: a postpaid create neither validates
		// nor sends period/used_time, so accepting them here would silently
		// drop values the user believes are in effect. Callers that bypass the
		// plan (or replace a postpaid instance with pay_type falling back to
		// the prior POSTPAY value) still get the explicit error instead of a
		// quietly postpaid instance.
		if _, ok := d.GetOk("period"); ok {
			return fmt.Errorf(`"period" is only valid when "pay_type" is "PREPAY", got "pay_type" %q`, payType)
		}
		if _, ok := d.GetOk("used_time"); ok {
			return fmt.Errorf(`"used_time" is only valid when "pay_type" is "PREPAY", got "pay_type" %q`, payType)
		}
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	request["VSwitchId"] = d.Get("vswitch_id")
	request["EngineVersion"] = d.Get("engine_version")
	if request["EngineVersion"] == "" {
		request["EngineVersion"] = "5.7"
	}
	request["NetworkType"] = "vpc"
	request["ZoneId"] = "null"
	request["PrimaryZone"] = d.Get("primary_zone")
	request["CnClass"] = d.Get("cn_class")
	request["TopologyType"] = d.Get("topology_type")
	request["DnClass"] = d.Get("dn_class")
	if v, ok := d.GetOk("secondary_zone"); ok {
		request["SecondaryZone"] = v
	}
	request["CNNodeCount"] = d.Get("cn_node_count")
	request["VPCId"] = d.Get("vpc_id")
	request["DNNodeCount"] = d.Get("dn_node_count")
	if v, ok := d.GetOkExists("is_read_db_instance"); ok {
		request["IsReadDBInstance"] = v
	}
	if v, ok := d.GetOk("primary_db_instance_name"); ok {
		request["PrimaryDBInstanceName"] = v
	}
	if v, ok := d.GetOk("storage_type"); ok {
		request["StorageType"] = v
	}
	if v, ok := d.GetOk("dn_storage_space"); ok {
		request["DnStorageSpace"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("polardbx", "2020-02-02", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_drds_polardbx_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["DBInstanceName"]))

	drdsServiceV2 := DrdsServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 60*time.Second, drdsServiceV2.DrdsPolardbxInstanceStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudDrdsPolardbxInstanceUpdate(d, meta)
}

func resourceAliCloudDrdsPolardbxInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	drdsServiceV2 := DrdsServiceV2{client}

	objectRaw, err := drdsServiceV2.DescribeDrdsPolardbxInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_drds_polardbx_instance DescribeDrdsPolardbxInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("cn_class", objectRaw["CnNodeClassCode"])
	d.Set("cn_node_count", objectRaw["CnNodeCount"])
	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("description", objectRaw["Description"])
	d.Set("dn_class", objectRaw["DnNodeClassCode"])
	d.Set("dn_node_count", objectRaw["DnNodeCount"])
	d.Set("dn_storage_space", objectRaw["DnStorageSpace"])
	d.Set("engine_version", objectRaw["EngineVersion"])
	// Only normalize a PayType the attribute API actually returned into one
	// of the two billing methods. A missing or unmapped value keeps the
	// state's configured value instead of materializing "<nil>" or an
	// unknown enum into a ForceNew diff on the next plan.
	payType, _ := convertDrdsPolardbxInstanceDBInstancePayTypeResponse(objectRaw["PayType"]).(string)
	if payType == "POSTPAY" || payType == "PREPAY" {
		d.Set("pay_type", payType)
	}
	d.Set("expire_date", objectRaw["ExpireDate"])
	d.Set("primary_zone", objectRaw["PrimaryZone"])
	d.Set("region_id", objectRaw["RegionId"])
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("secondary_zone", objectRaw["SecondaryZone"])
	d.Set("status", objectRaw["Status"])
	// DescribeDBInstanceAttribute reports "local_ssd" for local disk
	// instances created without an explicit StorageType, while the schema
	// and the CreateDBInstance contract only accept "custom_local_ssd" and
	// "cloud_auto". Normalize the legacy value so imported state passes the
	// schema validation and does not drift against a configured
	// custom_local_ssd on the next plan.
	storageType, _ := objectRaw["StorageType"].(string)
	if storageType == "local_ssd" {
		storageType = "custom_local_ssd"
	}
	d.Set("storage_type", storageType)
	d.Set("tertiary_zone", objectRaw["TertiaryZone"])
	d.Set("topology_type", objectRaw["TopologyType"])
	d.Set("vswitch_id", objectRaw["VSwitchId"])
	d.Set("vpc_id", objectRaw["VPCId"])

	if payType == "PREPAY" && !d.IsNewResource() {
		// DescribeDBInstanceAttribute does not report the renewal status of
		// a prepaid instance. Backfill auto_renew from the BSS billing view
		// so imported instances (and out-of-band renewal changes) are
		// reflected in state instead of silently planning a replacement.
		// Billing data for a just-created instance can lag in BSS, so new
		// resources skip the query entirely.
		billing, err := queryDrdsPolardbxInstanceBilling(d.Id(), client)
		if err != nil {
			// The backfill is auxiliary to the Describe-based refresh: a
			// missing billing row or a persistently failing BSS query keeps
			// the current auto_renew value (the next refresh retries)
			// instead of failing the whole read of a healthy instance.
			if errs.NotFoundError(err) {
				log.Printf("[DEBUG] Resource alicloud_drds_polardbx_instance billing info not found for instance %s, keep the current auto_renew value", d.Id())
			} else {
				log.Printf("[WARN] Resource alicloud_drds_polardbx_instance billing info unavailable for instance %s, keep the current auto_renew value: %s", d.Id(), err)
			}
		} else if renewStatus, ok := billing["RenewStatus"].(string); ok {
			d.Set("auto_renew", renewStatus == "AutoRenewal")
		}
	}

	return nil
}

// drdsPolardbxInstanceBssBackfillTimeout bounds the retry budget of the
// Read-time BSS billing backfill. It is deliberately short: the backfill only
// maintains auto_renew, and a persistent failure falls back to keeping the
// current value instead of delaying or failing the refresh.
const drdsPolardbxInstanceBssBackfillTimeout = 1 * time.Minute

// queryDrdsPolardbxInstanceBilling reads the BSS billing row used to backfill
// auto_renew. On top of the service-level throttling retries, it retries the
// contract-declared transient business code SystemBusyError within a short
// budget: BSS reports it as an HTTP 200 response carrying Success=false, which
// the generic retry classification does not recognize. InternalError is already
// covered by the DefaultReadPolicy 5xx budget.
func queryDrdsPolardbxInstanceBilling(instanceId string, client *client.AliyunClient) (map[string]interface{}, error) {
	bssService := bssopenapi.NewBssOpenApiService(client)
	return helper.RetryWithPolicy(context.Background(), drdsPolardbxInstanceBssBackfillTimeout,
		helper.DefaultReadPolicy().WithExtraCodes("SystemBusyError"),
		func() (map[string]interface{}, error) {
			// A missing billing row (NotFound) and every other error surface
			// to the caller, which treats them as a soft skip.
			return bssService.QueryAvailableInstancesWithoutProductType(instanceId, client.RegionId, "drds", "drds")
		})
}

func resourceAliCloudDrdsPolardbxInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	var err error
	action := "UpdatePolarDBXInstanceNode"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DBInstanceName"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("cn_node_count") {
		update = true
	}
	request["CNNodeCount"] = d.Get("cn_node_count")
	if !d.IsNewResource() && d.HasChange("dn_node_count") {
		update = true
	}
	request["DNNodeCount"] = d.Get("dn_node_count")
	if !d.IsNewResource() && d.HasChange("dn_node_count") {
		oldCount, newCount := d.GetChange("dn_node_count")
		if oldCount.(int) > newCount.(int) {
			deleteDnIds := d.Get("delete_dn_ids").([]interface{})
			if len(deleteDnIds) > 0 {
				ids, err := normalizeDrdsPolardbxDeleteDnIds(deleteDnIds)
				if err != nil {
					return err
				}
				expected := oldCount.(int) - newCount.(int)
				if len(ids) != expected {
					return fmt.Errorf("delete_dn_ids must contain exactly %d storage node ID(s) when dn_node_count decreases by %d, got %d", expected, expected, len(ids))
				}
				request["DeleteDNIds"] = strings.Join(ids, ",")
				if pool, ok := d.GetOk("storage_pool_name"); ok {
					request["StoragePoolName"] = pool.(string)
				}
			}
		}
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("polardbx", "2020-02-02", action, query, request, true)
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
		drdsServiceV2 := DrdsServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, drdsServiceV2.DrdsPolardbxInstanceStateRefreshFunc(d.Id(), "Status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ModifyDBInstanceClass"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DBInstanceName"] = d.Id()
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("cn_class") {
		update = true
	}
	request["CnClass"] = d.Get("cn_class")
	if !d.IsNewResource() && d.HasChange("dn_class") {
		update = true
	}
	request["DnClass"] = d.Get("dn_class")
	if !d.IsNewResource() && d.HasChange("dn_storage_space") {
		update = true
		request["DnStorageSpace"] = d.Get("dn_storage_space")
	}
	if d.HasChange("specified_dn_scale") {
		if v, ok := d.GetOkExists("specified_dn_scale"); ok {
			request["SpecifiedDNScale"] = v
		}
	}
	if d.HasChange("specified_dn_spec_map_json") {
		if v, ok := d.GetOk("specified_dn_spec_map_json"); ok {
			request["SpecifiedDNSpecMapJson"] = v
		}
	}
	if d.HasChange("switch_time_mode") {
		if v, ok := d.GetOk("switch_time_mode"); ok {
			request["SwitchTimeMode"] = v
		}
	}
	if d.HasChange("switch_time") {
		if v, ok := d.GetOk("switch_time"); ok {
			request["SwitchTime"] = v
		}
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("polardbx", "2020-02-02", action, query, request, true)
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
		drdsServiceV2 := DrdsServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, drdsServiceV2.DrdsPolardbxInstanceStateRefreshFunc(d.Id(), "Status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "ChangeResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()
	request["RegionId"] = client.RegionId
	if _, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	request["NewResourceGroupId"] = d.Get("resource_group_id")
	request["ResourceType"] = "PolarDBXInstance"
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("polardbx", "2020-02-02", action, query, request, true)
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
	action = "ModifyDBInstanceDescription"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["DBInstanceName"] = d.Id()
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("description") {
		update = true
	}
	request["DBInstanceDescription"] = d.Get("description")
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("polardbx", "2020-02-02", action, query, request, true)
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

	d.Partial(false)
	return resourceAliCloudDrdsPolardbxInstanceRead(d, meta)
}

func resourceAliCloudDrdsPolardbxInstanceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	drdsServiceV2 := DrdsServiceV2{client}

	// Read the actual billing identity from the cloud rather than the
	// Terraform state: a PREPAY (subscription) instance must be refunded
	// through the BssOpenApi RefundInstance API, while a postpaid instance
	// keeps using the normal DeleteDBInstance release. Reading PayType and
	// CommodityCode from DescribeDBInstanceAttribute keeps destroy correct
	// even when the state was created before the billing fields existed.
	object, describeErr := drdsServiceV2.DescribeDrdsPolardbxInstance(d.Id())
	if describeErr != nil {
		// An already-released instance has nothing to destroy.
		if errs.NotFoundError(describeErr) {
			return nil
		}
		return errs.WrapError(describeErr)
	}
	payType, _ := convertDrdsPolardbxInstanceDBInstancePayTypeResponse(object["PayType"]).(string)
	if payType == "PREPAY" {
		commodityCode, _ := object["CommodityCode"].(string)
		if commodityCode == "" {
			return fmt.Errorf("cannot confirm PolardbXInstance %s billing identity before refunding: empty CommodityCode", d.Id())
		}
		return deleteDrdsPolardbxPrepaidInstance(d, client, drdsServiceV2, commodityCode)
	}

	// Only an explicit POSTPAY may take the postpaid release path: a missing
	// or unmapped PayType must not silently send a subscription instance to
	// DeleteDBInstance, whose failure mode is far less predictable than the
	// refund it actually owes. Error out and keep the state for a retry.
	if payType != "POSTPAY" {
		return fmt.Errorf("cannot destroy PolardbXInstance %s: unexpected PayType %q from DescribeDBInstanceAttribute", d.Id(), payType)
	}

	action := "DeleteDBInstance"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["DBInstanceName"] = d.Id()
	request["RegionId"] = client.RegionId

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("polardbx", "2020-02-02", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"DBInstance.InOrder"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"DBInstance.NotFound"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 60*time.Second, drdsServiceV2.DescribeAsyncDrdsPolardbxInstanceStateRefreshFunc(d, response, "$.Items", []string{}))
	if jobDetail, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id(), jobDetail)
	}

	return nil
}

// deleteDrdsPolardbxPrepaidInstance destroys a PREPAY (subscription) instance
// by refunding it through the BssOpenApi RefundInstance API with
// ImmediatelyRelease=1, then waiting for the release to be confirmed before
// the Terraform state is cleared. The refund and the release wait share one
// lifecycle budget: the delete deadline is taken once here and each stage
// consumes only the remaining time.
func deleteDrdsPolardbxPrepaidInstance(d *schema.ResourceData, client *client.AliyunClient, drdsServiceV2 DrdsServiceV2, commodityCode string) error {
	deadline := time.Now().Add(d.Timeout(schema.TimeoutDelete))
	if err := refundDrdsPolardbxInstance(d, client, drdsServiceV2, commodityCode, time.Until(deadline)); err != nil {
		// Retain the Terraform state on refund failure: do not clear the
		// ID, so a subsequent destroy can retry the refund.
		return err
	}
	// Confirm the instance is actually released before the state is
	// cleared, so a refund that did not release the instance retains the
	// Terraform state. The refresh treats a DBInstance.NotFound
	// Describe as the "" target of the wait-for-gone loop.
	stateConf := helper.BuildStateConf([]string{}, []string{""}, time.Until(deadline), 10*time.Second, drdsServiceV2.DrdsPolardbxInstanceStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

// refundDrdsPolardbxInstance refunds a PREPAY (subscription) PolarDB-X 2.0
// instance through the BssOpenApi RefundInstance API with
// ImmediatelyRelease=1. The CommodityCode read from
// DescribeDBInstanceAttribute (e.g. drds_polarxpre_public_cn for a domestic
// prepaid instance) is used as the RefundInstance ProductType, while the
// product code is the BSS "drds" product that owns the polardbx commodities,
// mirroring the rocketmq/polardb prepaid delete patterns. It is idempotent:
// a genuinely absent (already released) or already-refunding instance
// succeeds, so a repeated terraform destroy does not error out. Any other
// refund failure returns an error and retains the Terraform state so the
// refund can be retried.
func refundDrdsPolardbxInstance(d *schema.ResourceData, client *client.AliyunClient, drdsServiceV2 DrdsServiceV2, commodityCode string, timeout time.Duration) error {
	action := "RefundInstance"
	var (
		request  map[string]interface{}
		response map[string]interface{}
		endpoint string
	)
	request = make(map[string]interface{})
	request["InstanceId"] = d.Id()
	request["ClientToken"] = helper.BuildClientToken(action)
	request["ImmediatelyRelease"] = "1"
	request["ProductCode"] = "drds"
	request["ProductType"] = commodityCode

	// RefundInstance is a one-shot billing write, so it runs under the
	// DefaultWritePolicy with SDK auto-retry disabled and RetryWithPolicy as
	// the single owner of the retry decisions. The RefundInstance contract
	// declares the transient 400 codes SystemBusyError and
	// ResourceStatusError (e.g. a just-created instance still in Creating
	// fails the refund with a resource status error); they are retried as
	// bounded custom codes within the remaining delete budget instead of
	// failing the destroy. Site correction: a subscription instance bought
	// while the account was misjudged as domestic may be billed on the
	// international BSS site; the first NotApplicable on a non-international
	// account switches to the international BssOpenApi endpoint exactly once
	// and retries, after the correction (or on a properly detected
	// international account) NotApplicable is terminal so the destroy fails
	// fast.
	siteCorrected := false
	var err error
	response, err = helper.RetryWithPolicy(context.Background(), timeout,
		helper.DefaultWritePolicy().WithExtraCodes("SystemBusyError", "ResourceStatusError").
			WithExtraRetryable(func(err error) bool {
				if siteCorrected || client.IsInternationalAccount() || !errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					return false
				}
				siteCorrected = true
				endpoint = config.BssOpenAPIEndpointInternational
				return true
			}),
		func() (map[string]interface{}, error) {
			return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, false, endpoint)
		})
	logs.AddDebug(action, response, request)

	if err != nil {
		// An already-refunding instance is a successful refund: the refund
		// has been accepted and the release wait below observes its effect,
		// keeping a repeated terraform destroy idempotent.
		if errs.IsExpectedErrors(err, []string{"ExistRefundingOrderError"}) {
			return nil
		}
		if errs.IsExpectedErrors(err, []string{"ResourceNotExists"}) {
			// ResourceNotExists is ambiguous: either the instance is genuinely
			// absent (idempotent re-destroy), or RefundInstance is reporting
			// that the ProductCode/ProductType of this request match no
			// billing row of the still-existing instance — a terminal
			// conflict in which the refund was never issued. Disambiguate
			// with the instance API: only a confirmed absence is a success;
			// an instance still present fails fast with the original refund
			// error, retaining the state for resolution instead of masking
			// the failure behind the release-wait timeout.
			if _, describeErr := drdsServiceV2.DescribeDrdsPolardbxInstance(d.Id()); describeErr != nil {
				if errs.NotFoundError(describeErr) {
					return nil
				}
				return errs.WrapErrorf(describeErr, "failed to confirm the absence of PolardbXInstance %s after a ResourceNotExists RefundInstance response", d.Id())
			}
			return errs.WrapErrorf(err, "RefundInstance for PolardbXInstance %s returned ResourceNotExists while the instance still exists: check that ProductCode (drds) and ProductType (%s) match the instance billing record", d.Id(), commodityCode)
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func normalizeDrdsPolardbxDeleteDnIds(values []interface{}) ([]string, error) {
	seen := make(map[string]struct{}, len(values))
	ids := make([]string, 0, len(values))
	for _, value := range values {
		id := strings.TrimSpace(value.(string))
		if id == "" {
			return nil, fmt.Errorf("delete_dn_ids must not contain an empty storage node ID")
		}
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("delete_dn_ids must contain distinct storage node IDs, got duplicate %q", id)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func convertDrdsPolardbxInstanceDBInstancePayTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "Postpaid":
		return "POSTPAY"
	case "Prepaid":
		return "PREPAY"
	}
	return source
}
