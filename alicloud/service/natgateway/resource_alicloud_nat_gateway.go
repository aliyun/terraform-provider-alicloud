package natgateway

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAliCloudNatGateway() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudNatGatewayCreate,
		Read:   resourceAliCloudNatGatewayRead,
		Update: resourceAliCloudNatGatewayUpdate,
		Delete: resourceAliCloudNatGatewayDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: resourceAliCloudNatGatewayCustomizeDiff,
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"force": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"forward_table_ids": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"internet_charge_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayByLcu", "PayBySpec"}, false),
			},
			"nat_gateway_name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"name"},
			},
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ConflictsWith: []string{"nat_gateway_name"},
				Deprecated:    "Field `name` has been deprecated from provider version 1.121.0. New field `nat_gateway_name` instead.",
			},
			"nat_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Enhanced", "Normal"}, false),
			},
			"payment_type": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ValidateFunc:  validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
				ConflictsWith: []string{"instance_charge_type"},
			},
			"instance_charge_type": {
				Type:          schema.TypeString,
				Optional:      true,
				ForceNew:      true,
				Computed:      true,
				ValidateFunc:  validators.StringInSlice([]string{"PostPaid", "PrePaid"}, false),
				ConflictsWith: []string{"payment_type"},
				Deprecated:    "Field `instance_charge_type` has been deprecated from provider version 1.121.0. New field `payment_type` instead.",
			},
			"period": {
				Type:             schema.TypeInt,
				Optional:         true,
				DiffSuppressFunc: PostPaidDiffSuppressFunc,
				ValidateFunc: validation.Any(
					validation.IntBetween(1, 9),
					validation.IntInSlice([]int{12, 24, 36})),
			},
			"snat_table_ids": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"specification": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"Large", "Middle", "Small", "XLarge.1"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("internet_charge_type").(string) == "PayByLcu"
				},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					// Only gateways that actually are Normal keep vswitch_id out
					// of the API. Suppressing whenever nat_type is not Enhanced
					// also matched an unset nat_type (Get returns ""), which
					// dropped vswitch_id from a create diff: CreateNatGateway
					// then ran without VSwitchId and failed the enhanced-only
					// validation. Matching Normal exactly keeps the intended
					// suppression for existing Normal gateways while letting a
					// create send the vswitch. An existing gateway whose state
					// nat_type is empty (the server returned no NatType) keeps
					// the suppression too: its vswitch_id cannot be applied, and
					// surfacing a diff for it would only drive an
					// UpdateNatGatewayNatType that sends an empty NatType.
					natType := d.Get("nat_type").(string)
					return natType == "Normal" || (d.Id() != "" && natType == "")
				},
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"deletion_protection": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"network_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"internet", "intranet"}, false),
			},
			"eip_bind_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"MULTI_BINDED", "NAT"}, false),
			},
			"icmp_reply_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"private_link_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
			"access_mode": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"mode_value": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"tunnel_type": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
					},
				},
			},
			"availability_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"CrossAZ", "SingleAZ"}, false),
			},
		},
	}
}

// resourceAliCloudNatGatewayCustomizeDiff validates only what a fresh
// CreateNatGateway can no longer accept: creating (or rebuilding) a gateway
// with nat_type "Normal", and creating one without a vswitch. Updates are
// deliberately left alone — UpdateNatGatewayNatType keeps its original
// behavior — because an existing gateway's state must stay manageable, which
// is also why the schema validator keeps accepting Normal.
//
// Terraform Core plans a replacement in two rounds (node_resource_abstract_
// instance.go, the "plan contains replace, so re-plan against a null prior
// state" branch; a tainted rebuild is planned against a null prior state
// directly). The first round keeps the old id, and nat_type is
// Optional+Computed, so an omitted nat_type inherits the prior state value
// there — an inherited "Normal" is not a request to rebuild a Normal gateway,
// which is why the first round returns early. The re-planned create round
// reaches the validation below with only configured values, so an explicit
// "Normal" is rejected before the old gateway is destroyed, and the legacy
// flatmap path lands on the same create-time validation by replaying the
// replacement diff without state (helper/schema handleRequiresNew). A
// vswitch_id that is not yet known at plan time — a reference to a vswitch
// created in the same apply — is deferred to its apply-time value, not
// rejected: the server still rejects an empty VSwitchId.
func resourceAliCloudNatGatewayCustomizeDiff(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
	if diff.Id() != "" {
		return nil
	}
	if diff.NewValueKnown("nat_type") && diff.Get("nat_type").(string) == "Normal" {
		return fmt.Errorf("`nat_type` cannot be \"Normal\" when creating an alicloud_nat_gateway: normal NAT gateways are no longer sold. Set `nat_type` to \"Enhanced\" instead")
	}
	if diff.NewValueKnown("vswitch_id") && diff.Get("vswitch_id").(string) == "" {
		return fmt.Errorf("`vswitch_id` is required: an alicloud_nat_gateway is created as \"Enhanced\" (explicitly or by leaving `nat_type` unset) and an enhanced NAT gateway must be bound to a vswitch")
	}
	return nil
}

func resourceAliCloudNatGatewayCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	vpcService := VpcService{client}
	var response map[string]interface{}
	action := "CreateNatGateway"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}

	if v, ok := d.GetOk("internet_charge_type"); ok {
		request["InternetChargeType"] = v
	}

	if v, ok := d.GetOk("nat_gateway_name"); ok {
		request["Name"] = v
	} else if v, ok := d.GetOk("name"); ok {
		request["Name"] = v
	}

	// CreateNatGateway only accepts Enhanced: the Normal offering is
	// discontinued, and an omitted NatType makes the server price the request
	// as Normal, which fails with PRICE.PRICING_PLAN_RESULT_NOT_FOUND. Default
	// the request to Enhanced here rather than in the schema: a schema Default
	// would also push Enhanced into the diff of existing Normal gateways and
	// turn their next apply into a real UpdateNatGatewayNatType migration.
	if v, ok := d.GetOk("nat_type"); ok {
		request["NatType"] = v
	} else {
		request["NatType"] = "Enhanced"
	}
	if v, ok := d.GetOk("payment_type"); ok {
		request["InstanceChargeType"] = convertNatGatewayPaymentTypeRequest(v.(string))
	} else if v, ok := d.GetOk("instance_charge_type"); ok {
		request["InstanceChargeType"] = v
	}

	if v, ok := request["InstanceChargeType"]; ok && v.(string) == "PrePaid" {
		period := d.Get("period").(int)
		request["Duration"] = strconv.Itoa(period)
		request["PricingCycle"] = "Month"
		if period > 9 {
			request["Duration"] = strconv.Itoa(period / 12)
			request["PricingCycle"] = string(Year)
		}
		request["AutoPay"] = true
	}
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("specification"); ok {
		request["Spec"] = v
	}

	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v
	}
	if v, ok := d.GetOk("network_type"); ok {
		request["NetworkType"] = v
	}
	request["VpcId"] = d.Get("vpc_id")
	if v, ok := d.GetOk("eip_bind_mode"); ok {
		request["EipBindMode"] = v
	}

	if v, ok := d.GetOkExists("icmp_reply_enabled"); ok {
		request["IcmpReplyEnabled"] = v
	}

	if v, ok := d.GetOkExists("private_link_enabled"); ok {
		request["PrivateLinkEnabled"] = v
	}

	if v, ok := d.GetOk("access_mode"); ok {
		accessModeMap := map[string]interface{}{}
		for _, accessModeList := range v.([]interface{}) {
			accessModeArg := accessModeList.(map[string]interface{})

			if modeValue, ok := accessModeArg["mode_value"]; ok && modeValue.(string) != "" {
				accessModeMap["ModeValue"] = modeValue
			}

			if tunnelType, ok := accessModeArg["tunnel_type"]; ok && tunnelType.(string) != "" {
				accessModeMap["TunnelType"] = tunnelType
			}
		}

		accessModeJson, err := convert.ConvertMaptoJsonString(accessModeMap)
		if err != nil {
			return errs.WrapError(err)
		}

		request["AccessMode"] = accessModeJson
	}

	if v, ok := d.GetOk("availability_mode"); ok {
		request["AvailabilityMode"] = v
	}

	// Non-empty tags are bound by CreateNatGateway itself. A tag with an empty
	// value is rejected by CreateNatGateway, so such tags keep the pre-existing
	// TagResources binding and are applied after the gateway is created.
	var emptyValueTags []map[string]interface{}
	if v, ok := d.GetOk("tags"); ok {
		var createTags []map[string]interface{}
		for key, value := range v.(map[string]interface{}) {
			if value == nil {
				continue
			}
			str, ok := value.(string)
			if !ok {
				continue
			}
			if str == "" {
				emptyValueTags = append(emptyValueTags, map[string]interface{}{"Key": key, "Value": str})
			} else {
				createTags = append(createTags, map[string]interface{}{"Key": key, "Value": str})
			}
		}
		request = tags.ExpandTagsToMap(request, createTags)
	}

	// The ClientToken is built once, before the retry loop, so every attempt
	// of this logical create replays the same token: DefaultWritePolicy also
	// retries transient failures after the request may already have been
	// accepted, and the server-side idempotency dedup only holds when the
	// token stays stable across attempts. autoRetry=false keeps
	// helper.RetryWithPolicy the single retry owner; DefaultWritePolicy covers
	// throttling and transient failures while the extra codes carry the
	// dependency-not-ready errors (VPC/vSwitch/route-table still converging).
	// The codes stay inline so the compatibility checker keeps attributing
	// them to CreateNatGateway. The retry itself runs through
	// retryWithLateResponseGrace so a CreateNatGateway the server accepted
	// but answered just after the budget expired still yields its
	// NatGatewayId instead of an orphaned gateway.
	request["ClientToken"] = helper.BuildClientToken("CreateNatGateway")
	response, err = retryWithLateResponseGrace(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), natGatewayCreateLateResponseGrace, helper.DefaultWritePolicy().WithExtraCodes("TaskConflict", "VswitchStatusError", "IncorrectStatus.VSWITCH", "OperationConflict", "VpcStatusError", "OperationFailed.VSwitchStatusError", "IncorrectStatus.RouteTableStatus"), func() (map[string]interface{}, error) {
		return client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_nat_gateway", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["NatGatewayId"]))

	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, vpcService.NatGatewayStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// CreateNatGateway rejects tags whose value is empty; those tags keep the
	// legacy TagResources binding applied once the gateway is available. A
	// failure returns the error without deleting the gateway or clearing the
	// ID: the gateway stays in the state but is tainted, so the next apply
	// replaces it (destroy and recreate) rather than merely reconciling the
	// tags.
	if len(emptyValueTags) > 0 {
		if err := bindNatGatewayTagsAfterCreate(client, d, emptyValueTags); err != nil {
			return err
		}
	}

	return resourceAliCloudNatGatewayUpdate(d, meta)
}

// natGatewayCreateLateResponseGrace bounds how long the create keeps waiting
// for a CreateNatGateway response that is still in flight when the retry
// budget expires. It matches the window the legacy SDK retry kept for
// in-flight attempts before this create migrated to helper.RetryWithPolicy.
const natGatewayCreateLateResponseGrace = 30 * time.Second

// retryWithLateResponseGrace runs call through helper.RetryWithPolicy while
// tracking the outcome of the latest attempt.
//
// helper.RetryWithPolicy bounds how long it waits for an attempt: when the
// budget expires mid-attempt it abandons the attempt's goroutine and returns
// the context deadline error, dropping a response that may already be on the
// wire. CreateNatGateway is not replay-safe across applies: the server-side
// dedup keys on the ClientToken, which a fresh apply rebuilds, so dropping
// a late response would leave an unmanaged gateway and make the next apply
// create a second one. When the retry fails with a deadline error this
// wrapper therefore waits the grace for the abandoned attempt and consumes
// its late success. A late failure, silence past the grace, or any
// non-deadline error keeps the retry error unchanged.
func retryWithLateResponseGrace(timeout, grace time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	var (
		mu      sync.Mutex
		done    chan struct{}
		outcome struct {
			resp map[string]interface{}
			err  error
		}
	)
	trackedCall := func() (map[string]interface{}, error) {
		// Install a fresh channel per attempt so the grace wait always
		// observes the latest attempt: an attempt whose channel is still
		// open may be in flight, while a closed one already recorded its
		// outcome under the same lock.
		attemptDone := make(chan struct{})
		mu.Lock()
		done = attemptDone
		mu.Unlock()
		resp, err := call()
		mu.Lock()
		outcome.resp, outcome.err = resp, err
		close(attemptDone)
		mu.Unlock()
		return resp, err
	}
	response, err := helper.RetryWithPolicy(context.Background(), timeout, policy, trackedCall)
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		return response, err
	}
	mu.Lock()
	waitDone := done
	mu.Unlock()
	if waitDone == nil {
		return response, err
	}
	select {
	case <-waitDone:
		mu.Lock()
		lateResp, lateErr := outcome.resp, outcome.err
		mu.Unlock()
		if lateErr == nil {
			return lateResp, nil
		}
	case <-time.After(grace):
		// The abandoned attempt stayed silent past the grace; the deadline
		// error stands.
	}
	return response, err
}

// bindNatGatewayTagsAfterCreate applies the empty-valued tags that cannot ride
// on the CreateNatGateway request through a dedicated TagResources call.
// TagResources is idempotent, so DefaultWritePolicy applies with
// autoRetry=false keeping helper.RetryWithPolicy the single retry owner.
func bindNatGatewayTagsAfterCreate(client *tfclient.AliyunClient, d *schema.ResourceData, emptyValueTags []map[string]interface{}) error {
	action := "TagResources"
	request := map[string]interface{}{
		"RegionId":     client.RegionId,
		"ResourceId.1": d.Id(),
		"ResourceType": "NATGATEWAY",
	}
	for i, tag := range emptyValueTags {
		request[fmt.Sprintf("Tag.%d.Key", i+1)] = tag["Key"]
		request[fmt.Sprintf("Tag.%d.Value", i+1)] = tag["Value"]
	}

	response, err := helper.RetryWithPolicy(context.Background(), client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func resourceAliCloudNatGatewayRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	vpcService := VpcService{client}

	object, err := vpcService.DescribeNatGateway(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_nat_gateway vpcService.DescribeNatGateway Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("description", object["Description"])
	if v, ok := object["ForwardTableIds"].(map[string]interface{})["ForwardTableId"].([]interface{}); ok {
		ids := []string{}
		for _, id := range v {
			ids = append(ids, id.(string))
		}
		d.Set("forward_table_ids", strings.Join(ids, ","))
	}
	d.Set("internet_charge_type", object["InternetChargeType"])
	d.Set("nat_gateway_name", object["Name"])
	d.Set("name", object["Name"])
	d.Set("nat_type", object["NatType"])
	d.Set("payment_type", convertNatGatewayPaymentTypeResponse(object["InstanceChargeType"].(string)))
	d.Set("instance_charge_type", object["InstanceChargeType"])
	d.Set("network_type", object["NetworkType"])
	d.Set("eip_bind_mode", object["EipBindMode"])
	d.Set("availability_mode", object["AvailabilityMode"])
	//if object["InstanceChargeType"] == "PrePaid" {
	//	period, err := helper.ComputePeriodByUnit(object["CreationTime"], object["ExpiredTime"], d.Get("period").(int), "Month")
	//	if err != nil {
	//		return errs.WrapError(err)
	//	}
	//	d.Set("period", period)
	//}
	if v, ok := object["SnatTableIds"].(map[string]interface{})["SnatTableId"].([]interface{}); ok {
		ids := []string{}
		for _, id := range v {
			ids = append(ids, id.(string))
		}
		d.Set("snat_table_ids", strings.Join(ids, ","))
	}
	d.Set("specification", object["Spec"])
	d.Set("status", object["Status"])
	d.Set("vswitch_id", object["NatGatewayPrivateInfo"].(map[string]interface{})["VswitchId"])
	d.Set("vpc_id", object["VpcId"])

	listTagResourcesObject, err := vpcService.ListTagResources(d.Id(), "NATGATEWAY")
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("tags", tags.TagsToMap(listTagResourcesObject))
	d.Set("deletion_protection", object["DeletionProtection"])
	d.Set("icmp_reply_enabled", object["IcmpReplyEnabled"])
	d.Set("private_link_enabled", object["PrivateLinkEnabled"])

	if accessMode, ok := object["AccessMode"]; ok {
		accessModeMaps := make([]map[string]interface{}, 0)
		accessModeArg := accessMode.(map[string]interface{})
		accessModeMap := make(map[string]interface{})

		if modeValue, ok := accessModeArg["ModeValue"]; ok {
			accessModeMap["mode_value"] = modeValue
		}

		if tunnelType, ok := accessModeArg["TunnelType"]; ok {
			accessModeMap["tunnel_type"] = tunnelType
		}

		accessModeMaps = append(accessModeMaps, accessModeMap)

		d.Set("access_mode", accessModeMaps)
	}

	return nil
}

func resourceAliCloudNatGatewayUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	vpcServiceV2 := VpcServiceV2{client}
	vpcService := VpcService{client}
	var response map[string]interface{}
	var err error
	d.Partial(true)

	// Initial tags are carried by CreateNatGateway (empty-valued tags are
	// applied right after creation); only later tag changes go through
	// TagResources here.
	if !d.IsNewResource() && d.HasChange("tags") {
		if err := vpcServiceV2.SetResourceTags(d, "NATGATEWAY"); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("deletion_protection") {
		var response map[string]interface{}
		action := "DeletionProtection"
		request := map[string]interface{}{
			"RegionId":         client.RegionId,
			"InstanceId":       d.Id(),
			"ProtectionEnable": d.Get("deletion_protection"),
			"Type":             "NATGW",
		}

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			request["ClientToken"] = helper.BuildClientToken(action)
			response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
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

	update := false
	request := map[string]interface{}{
		"NatGatewayId": d.Id(),
	}
	request["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("description") {
		update = true
		request["Description"] = d.Get("description")
	}
	if !d.IsNewResource() && d.HasChange("nat_gateway_name") {
		update = true
		request["Name"] = d.Get("nat_gateway_name")
	}
	if !d.IsNewResource() && d.HasChange("name") {
		update = true
		request["Name"] = d.Get("name")
	}
	if !d.IsNewResource() && d.HasChange("eip_bind_mode") {
		update = true
		request["EipBindMode"] = d.Get("eip_bind_mode")
	}

	if !d.IsNewResource() && d.HasChange("icmp_reply_enabled") {
		update = true

		if v, ok := d.GetOkExists("icmp_reply_enabled"); ok {
			request["IcmpReplyEnabled"] = v
		}
	}

	if update {
		action := "ModifyNatGatewayAttribute"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"IncorrectStatus.NATGW"}) || helper.NeedRetry(err) {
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, vpcService.NatGatewayStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	if !d.IsNewResource() && d.HasChange("specification") {
		request := map[string]interface{}{
			"NatGatewayId": d.Id(),
		}
		request["RegionId"] = client.RegionId
		request["Spec"] = d.Get("specification")
		action := "ModifyNatGatewaySpec"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"IncorrectStatus.NatGateway"}) || helper.NeedRetry(err) {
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

		stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, vpcService.NatGatewayStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}
	update = false
	updateNatGatewayNatTypeReq := map[string]interface{}{
		"NatGatewayId": d.Id(),
	}
	if !d.IsNewResource() && d.HasChange("nat_type") {
		update = true
	}
	updateNatGatewayNatTypeReq["NatType"] = d.Get("nat_type")
	updateNatGatewayNatTypeReq["RegionId"] = client.RegionId
	if !d.IsNewResource() && d.HasChange("vswitch_id") {
		update = true
	}
	updateNatGatewayNatTypeReq["VSwitchId"] = d.Get("vswitch_id")
	if update {
		if _, ok := d.GetOkExists("dry_run"); ok {
			updateNatGatewayNatTypeReq["DryRun"] = d.Get("dry_run")
		}
		action := "UpdateNatGatewayNatType"
		updateNatGatewayNatTypeReq["ClientToken"] = helper.BuildClientToken("UpdateNatGatewayNatType")
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, updateNatGatewayNatTypeReq, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"OperationFailed.NatGwRouteInMiddleStatus", "TaskConflict", "UnknownError"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, updateNatGatewayNatTypeReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, vpcService.NatGatewayStateRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	d.Partial(false)

	return resourceAliCloudNatGatewayRead(d, meta)
}

func resourceAliCloudNatGatewayDelete(d *schema.ResourceData, meta interface{}) error {
	if d.Get("payment_type").(string) == "Subscription" || d.Get("instance_charge_type").(string) == "Prepaid" {
		return errs.WrapError(errs.Error("'Subscription' instance cannot be destroyed: please unsubscribe it in the console or wait for it to expire. To remove it from the state only, run 'terraform state rm'."))
	}

	client := meta.(*tfclient.AliyunClient)
	vpcService := VpcService{client}
	action := "DeleteNatGateway"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"NatGatewayId": d.Id(),
	}

	if v, ok := d.GetOkExists("force"); ok {
		request["Force"] = v
	}
	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err = client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"DependencyViolation.BandwidthPackages", "DependencyViolation.EIPS", "OperationConflict"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"INSTANCE_NOT_EXISTS", "IncorrectStatus.NatGateway", "InvalidNatGatewayId.NotFound", "InvalidRegionId.NotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, vpcService.NatGatewayStateRefreshFunc(d.Id(), []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

func convertNatGatewayPaymentTypeRequest(source string) string {
	switch source {
	case "PayAsYouGo":
		return "PostPaid"
	case "Subscription":
		return "PrePaid"
	}
	return source
}

func convertNatGatewayPaymentTypeResponse(source string) string {
	switch source {
	case "PostPaid":
		return "PayAsYouGo"
	case "PrePaid":
		return "Subscription"
	}
	return source
}
