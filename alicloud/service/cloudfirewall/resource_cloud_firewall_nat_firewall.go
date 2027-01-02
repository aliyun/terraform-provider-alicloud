package cloudfirewall

import (
	"context"
	"fmt"
	"log"
	"time"

	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	validators "github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	retry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	schema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	cloudFirewallNatFirewallImportedFwZoneSentinel = "__alicloud_imported_fw_vswitch_zone_id__"
	cloudFirewallNatFirewallPendingFwZoneSentinel  = "__alicloud_pending_fw_vswitch_zone_id__"
	cloudFirewallNatFirewallCreateMaxSyncRetries   = 20
)

func isCloudFirewallNatFirewallCreateSyncCode(err error) bool {
	for {
		switch typed := err.(type) {
		case *errs.ComplexError:
			if typed == nil || typed.Cause == nil {
				return false
			}
			err = typed.Cause
		case *tea.SDKError:
			code := tea.StringValue(typed.Code)
			return code == "-360838" || code == "ErrorNatEipNotBind"
		default:
			return false
		}
	}
}

func ResourceCloudFirewallNatFirewall() *schema.Resource {
	return &schema.Resource{
		Create:        resourceNatFirewallCreate,
		Read:          resourceNatFirewallRead,
		Update:        resourceNatFirewallUpdate,
		Delete:        resourceNatFirewallDelete,
		CustomizeDiff: customizeCloudFirewallNatFirewallDiff,
		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
				if err := d.Set("fw_vswitch_zone_id", cloudFirewallNatFirewallImportedFwZoneSentinel); err != nil {
					return nil, err
				}
				return schema.ImportStatePassthroughContext(ctx, d, meta)
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"firewall_switch": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"firewall_service_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"PrimaryStandby", "MultiPrimary"}, false),
			},
			"firewall_service_zones": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 100,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"fw_vswitch_zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"lang": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"nat_gateway_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"nat_route_entry_list": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"nexthop_type": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"route_table_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"nexthop_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"destination_cidr": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
					},
				},
			},
			"proxy_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"region_no": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"normal", "opening", "closed", "open", "close", "configuring", "closing"}, false),
			},
			"strict_mode": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vswitch_auto": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"vswitch_cidr": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func resourceNatFirewallCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateSecurityProxy"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	var endpoint string
	request = make(map[string]interface{})

	if v, ok := d.GetOk("lang"); ok {
		request["Lang"] = v
	}
	request["ProxyName"] = d.Get("proxy_name")
	request["RegionNo"] = d.Get("region_no")
	request["NatGatewayId"] = d.Get("nat_gateway_id")
	request["VpcId"] = d.Get("vpc_id")
	if v, ok := d.GetOk("vswitch_auto"); ok {
		request["VswitchAuto"] = v
	}
	serviceParams := expandCloudFirewallNatFirewallServiceParams(d)
	for key, value := range serviceParams {
		request[key] = value
	}
	if v, ok := d.GetOk("nat_route_entry_list"); ok {
		natRouteEntryListMaps := make([]interface{}, 0)
		for _, dataLoop := range v.([]interface{}) {
			dataLoopTmp := dataLoop.(map[string]interface{})
			dataLoopMap := make(map[string]interface{})
			dataLoopMap["NextHopId"] = dataLoopTmp["nexthop_id"]
			dataLoopMap["DestinationCidr"] = dataLoopTmp["destination_cidr"]
			dataLoopMap["NextHopType"] = dataLoopTmp["nexthop_type"]
			dataLoopMap["RouteTableId"] = dataLoopTmp["route_table_id"]
			natRouteEntryListMaps = append(natRouteEntryListMaps, dataLoopMap)
		}
		request["NatRouteEntryList"] = natRouteEntryListMaps
	}

	if v, ok := d.GetOk("firewall_switch"); ok {
		request["FirewallSwitch"] = v
	}
	if v, ok := d.GetOk("strict_mode"); ok {
		request["StrictMode"] = v
	}
	if v, ok := d.GetOk("vswitch_cidr"); ok {
		request["VswitchCidr"] = v
	}
	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VswitchId"] = v
	}
	// -360838 ("The NAT gateway was not found") and ErrorNatEipNotBind ("NAT gateway does not bind NAT EIP")
	// are pre-acceptance rejections returned while Cloud Firewall syncs a new NAT gateway's entries; only
	// exact codes are retried, bounded to cover the documented 1-2 minute sync window.
	policy := helper.NonIdempotentWritePolicy()
	policy.MaxCustomRetries = cloudFirewallNatFirewallCreateMaxSyncRetries
	policy = policy.WithExtraRetryable(isCloudFirewallNatFirewallCreateSyncCode)
	deadline := time.Now().Add(d.Timeout(schema.TimeoutCreate))
	for attempt := 0; ; attempt++ {
		response, err = helper.RetryWithPolicy(context.Background(), time.Until(deadline), policy, func() (map[string]interface{}, error) {
			response, err = client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", action, query, request, false, endpoint)
			if err == nil {
				logs.AddDebug(action, response, request)
			}
			return response, err
		})
		if err != nil && attempt == 0 && endpoint == "" && errs.IsExpectedErrors(err, []string{"not buy user"}) {
			endpoint = config.CloudFirewallOpenAPIEndpointControlPolicy
			continue
		}
		break
	}

	if err != nil {
		if isCloudFirewallNatFirewallCreateSyncCode(err) {
			return errs.WrapErrorf(err, "Resource %s %s Failed!!! %s (CreateSecurityProxy has no idempotency token; -360838 and ErrorNatEipNotBind are retried at most %d times while Cloud Firewall syncs new NAT gateway entries)", "alicloud_cloud_firewall_nat_firewall", action, errs.AlibabaCloudSdkGoERROR, cloudFirewallNatFirewallCreateMaxSyncRetries)
		}
		if errs.IsExpectedErrors(err, []string{"-360838", "ErrorNatEipNotBind", "-360809", "-360157", "-360839"}) {
			return errs.WrapErrorf(err, "Resource %s %s Failed!!! %s (CreateSecurityProxy has no idempotency token, so legacy business rejection codes are not retried)", "alicloud_cloud_firewall_nat_firewall", action, errs.AlibabaCloudSdkGoERROR)
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cloud_firewall_nat_firewall", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ProxyId"]))

	cloudFirewallServiceV2 := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"closed", "normal"}, d.Timeout(schema.TimeoutCreate), 10*time.Second, cloudFirewallServiceV2.CloudFirewallNatFirewallStateRefreshFunc(d.Id(), "ProxyStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	if zone, _ := resolveCloudFirewallNatFirewallFwZone(d); zone != "" {
		if err := d.Set("fw_vswitch_zone_id", zone); err != nil {
			return err
		}
	}

	return resourceNatFirewallUpdate(d, meta)
}

func resourceNatFirewallRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cloudFirewallServiceV2 := NewService(client)

	objectRaw, err := cloudFirewallServiceV2.DescribeCloudFirewallNatFirewall(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cloud_firewall_nat_firewall DescribeCloudFirewallNatFirewall Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("nat_gateway_id", objectRaw["NatGatewayId"])
	d.Set("proxy_name", objectRaw["ProxyName"])
	d.Set("region_no", objectRaw["RegionId"])
	d.Set("status", objectRaw["ProxyStatus"])
	d.Set("strict_mode", objectRaw["StrictMode"])
	d.Set("vpc_id", objectRaw["VpcId"])
	if v, ok := objectRaw["FirewallServiceMode"]; ok && v != nil {
		d.Set("firewall_service_mode", v)
	}
	if v, ok := objectRaw["FirewallServiceZones"]; ok && v != nil {
		d.Set("firewall_service_zones", v)
	}

	if natRouteEntryList1Raw, ok := objectRaw["NatRouteEntryList"]; ok && natRouteEntryList1Raw != nil {
		natRouteEntryListItems, ok := natRouteEntryList1Raw.([]interface{})
		if !ok {
			return fmt.Errorf("unexpected NatRouteEntryList type %T", natRouteEntryList1Raw)
		}
		natRouteEntryListMaps := make([]map[string]interface{}, 0)
		for _, natRouteEntryListChild1Raw := range natRouteEntryListItems {
			natRouteEntryListMap := make(map[string]interface{})
			natRouteEntryListChild1Raw := natRouteEntryListChild1Raw.(map[string]interface{})
			natRouteEntryListMap["destination_cidr"] = natRouteEntryListChild1Raw["DestinationCidr"]
			natRouteEntryListMap["nexthop_id"] = natRouteEntryListChild1Raw["NextHopId"]
			natRouteEntryListMap["nexthop_type"] = natRouteEntryListChild1Raw["NextHopType"]
			natRouteEntryListMap["route_table_id"] = natRouteEntryListChild1Raw["RouteTableId"]

			natRouteEntryListMaps = append(natRouteEntryListMaps, natRouteEntryListMap)
		}
		d.Set("nat_route_entry_list", natRouteEntryListMaps)
	}

	return nil
}

func resourceNatFirewallUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	action := "SwitchSecurityProxy"
	var err error
	var endpoint string
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	query["ProxyId"] = d.Id()
	if d.HasChange("status") {
		update = true
	}
	if v, ok := d.GetOk("status"); ok {
		request["Switch"] = convertCloudFirewallNatFirewallSwitchRequest(v.(string))
	}
	if v, ok := d.GetOk("lang"); ok {
		request["Lang"] = v
	}
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", action, query, request, false, endpoint)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				} else if errs.IsExpectedErrors(err, []string{"not buy user"}) {
					endpoint = config.CloudFirewallOpenAPIEndpointControlPolicy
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
		cloudFirewallServiceV2 := NewService(client)
		stateConf := helper.BuildStateConf([]string{}, []string{"normal", "closed"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, cloudFirewallServiceV2.CloudFirewallNatFirewallStateRefreshFunc(d.Id(), "ProxyStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	if isCloudFirewallNatFirewallFwZoneMarker(rawStateFwZone(d.GetRawState())) && !rawConfigSetsValue(d.GetRawConfig(), "fw_vswitch_zone_id") {
		if err := d.Set("fw_vswitch_zone_id", ""); err != nil {
			return err
		}
	}

	return resourceNatFirewallRead(d, meta)
}

func rawConfigSetsValue(rawConfig cty.Value, attr string) bool {
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return true
	}
	value := rawConfig.GetAttr(attr)
	return !value.IsKnown() || !value.IsNull()
}

func rawStateFwZone(rawState cty.Value) string {
	if rawState == cty.NilVal || !rawState.IsKnown() || rawState.IsNull() {
		return ""
	}
	value := rawState.GetAttr("fw_vswitch_zone_id")
	if !value.IsKnown() || value.IsNull() {
		return ""
	}
	return value.AsString()
}

func isCloudFirewallNatFirewallFwZoneMarker(zone string) bool {
	return zone == cloudFirewallNatFirewallImportedFwZoneSentinel || zone == cloudFirewallNatFirewallPendingFwZoneSentinel
}

func resourceNatFirewallDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteSecurityProxy"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	var endpoint string
	request = make(map[string]interface{})
	query["ProxyId"] = d.Id()

	if v, ok := d.GetOk("lang"); ok {
		request["Lang"] = v
	}
	runtime := util.RuntimeOptions{}
	runtime.SetAutoretry(true)
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("Cloudfw", "2017-12-07", action, query, request, false, endpoint)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			} else if errs.IsExpectedErrors(err, []string{"not buy user"}) {
				endpoint = config.CloudFirewallOpenAPIEndpointControlPolicy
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

	cloudFirewallServiceV2 := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 5*time.Second, cloudFirewallServiceV2.CloudFirewallNatFirewallStateRefreshFunc(d.Id(), "ProxyStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

func customizeCloudFirewallNatFirewallDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return nil
	}
	fwZoneReplacing, err := customizeCloudFirewallNatFirewallFwZoneDiff(d, rawConfig)
	if err != nil {
		return err
	}
	replacing := fwZoneReplacing
	if d.Id() != "" && !replacing {
		for _, key := range []string{"firewall_service_mode", "nat_gateway_id", "nat_route_entry_list", "proxy_name", "region_no", "strict_mode", "vpc_id"} {
			if d.HasChange(key) {
				replacing = true
				break
			}
		}
	}
	rawMode := rawConfig.GetAttr("firewall_service_mode")
	rawZones := rawConfig.GetAttr("firewall_service_zones")
	zones, _ := d.Get("firewall_service_zones").([]interface{})
	omittedOrEmptyZones := rawZones.IsNull() || (rawZones.IsKnown() && !rawZones.IsNull() && d.NewValueKnown("firewall_service_zones") && len(zones) == 0)
	unknownZones := !rawZones.IsKnown() || (!omittedOrEmptyZones && !d.NewValueKnown("firewall_service_zones"))
	oldRaw, _ := d.GetChange("firewall_service_zones")
	oldZones, _ := oldRaw.([]interface{})
	if oldZones == nil {
		oldZones = []interface{}{}
	}
	zonesReplacing := replacing
	preserveZones := false
	computedZones := false
	switch {
	case omittedOrEmptyZones:
		if !replacing && d.Id() != "" {
			preserveZones = true
		} else {
			computedZones = true
		}
	case unknownZones:
		computedZones = true
		if d.Id() != "" {
			zonesReplacing = true
		}
	case len(zones) == 1:
		satisfied := len(oldZones) > 0 && fmt.Sprint(oldZones[0]) == fmt.Sprint(zones[0])
		if satisfied && !replacing {
			preserveZones = true
		} else {
			computedZones = true
			if !satisfied {
				zonesReplacing = true
			}
		}
	case d.Id() != "" && d.HasChange("firewall_service_zones"):
		zonesReplacing = true
	}
	if preserveZones {
		if err := d.SetNew("firewall_service_zones", oldZones); err != nil {
			return fmt.Errorf("preserve service-assigned standby zone: %w", err)
		}
	} else if computedZones {
		if err := d.SetNewComputed("firewall_service_zones"); err != nil {
			return fmt.Errorf("plan service-assigned firewall_service_zones: %w", err)
		}
	}
	if (replacing || zonesReplacing) && rawMode.IsKnown() && rawMode.IsNull() {
		if err := d.SetNewComputed("firewall_service_mode"); err != nil {
			return fmt.Errorf("plan service-selected firewall_service_mode: %w", err)
		}
	}
	return nil
}

func customizeCloudFirewallNatFirewallFwZoneDiff(d *schema.ResourceDiff, rawConfig cty.Value) (bool, error) {
	configFwZone := rawConfig.GetAttr("fw_vswitch_zone_id")
	stateZone := ""
	if rawState := d.GetRawState(); rawState != cty.NilVal && rawState.IsKnown() && !rawState.IsNull() {
		if stateFwZone := rawState.GetAttr("fw_vswitch_zone_id"); stateFwZone.IsKnown() && !stateFwZone.IsNull() {
			stateZone = stateFwZone.AsString()
		}
	}
	if stateZone == cloudFirewallNatFirewallImportedFwZoneSentinel {
		if !configFwZone.IsKnown() {
			if err := d.SetNewComputed("fw_vswitch_zone_id"); err != nil {
				return false, fmt.Errorf("plan imported fw_vswitch_zone_id: %w", err)
			}
			return false, nil
		}
		if configFwZone.IsNull() {
			if err := d.SetNew("fw_vswitch_zone_id", ""); err != nil {
				return false, fmt.Errorf("clear imported fw_vswitch_zone_id marker: %w", err)
			}
			return false, nil
		}
		if !d.HasChange("fw_vswitch_zone_id") {
			return false, nil
		}
		if err := d.SetNew("fw_vswitch_zone_id", configFwZone.AsString()); err != nil {
			return false, fmt.Errorf("adopt imported fw_vswitch_zone_id: %w", err)
		}
		return false, nil
	}
	if d.Id() == "" {
		return false, nil
	}
	if stateZone == cloudFirewallNatFirewallPendingFwZoneSentinel {
		if !configFwZone.IsKnown() {
			if err := d.SetNewComputed("fw_vswitch_zone_id"); err != nil {
				return false, fmt.Errorf("plan deferred fw_vswitch_zone_id: %w", err)
			}
			return false, nil
		}
		if configFwZone.IsNull() {
			if err := d.SetNew("fw_vswitch_zone_id", ""); err != nil {
				return false, fmt.Errorf("clear deferred fw_vswitch_zone_id marker: %w", err)
			}
			return false, nil
		}
		if !d.HasChange("fw_vswitch_zone_id") {
			return false, nil
		}
		if err := d.ForceNew("fw_vswitch_zone_id"); err != nil {
			return false, fmt.Errorf("replace deferred fw_vswitch_zone_id value: %w", err)
		}
		return true, nil
	}
	if configFwZone.IsKnown() {
		if configFwZone.IsNull() || stateZone == configFwZone.AsString() {
			return false, nil
		}
		if !d.HasChange("fw_vswitch_zone_id") {
			return false, nil
		}
		if err := d.ForceNew("fw_vswitch_zone_id"); err != nil {
			return false, fmt.Errorf("replace managed fw_vswitch_zone_id change: %w", err)
		}
		return true, nil
	}
	if err := d.SetNew("fw_vswitch_zone_id", cloudFirewallNatFirewallPendingFwZoneSentinel); err != nil {
		return false, err
	}
	if err := d.ForceNew("fw_vswitch_zone_id"); err != nil {
		return false, fmt.Errorf("replace unknown fw_vswitch_zone_id: %w", err)
	}
	if err := d.SetNewComputed("fw_vswitch_zone_id"); err != nil {
		return false, err
	}
	return true, nil
}

func convertCloudFirewallNatFirewallSwitchRequest(source interface{}) interface{} {
	switch source {
	case "normal":
		return "open"
	case "closed":
		return "close"
	}
	return source
}

func expandCloudFirewallNatFirewallServiceParams(d *schema.ResourceData) map[string]interface{} {
	request := make(map[string]interface{})
	rawPlan := d.GetRawPlan()
	rawConfig := d.GetRawConfig()
	if mode, send := cloudFirewallNatFirewallServiceModeValue(rawPlan, rawConfig); send {
		request["FirewallServiceMode"] = mode
	}
	if zones := cloudFirewallNatFirewallServiceZonesValue(rawPlan, rawConfig); len(zones) > 0 {
		request["FirewallServiceZones"] = zones
	}
	if zone, send := resolveCloudFirewallNatFirewallFwZone(d); send && zone != "" {
		request["FwVswitchZoneId"] = zone
	}
	return request
}

func cloudFirewallNatFirewallServiceModeValue(rawPlan, rawConfig cty.Value) (string, bool) {
	if rawPlan != cty.NilVal && rawPlan.IsKnown() && !rawPlan.IsNull() {
		plannedMode := rawPlan.GetAttr("firewall_service_mode")
		if plannedMode.IsKnown() {
			if plannedMode.IsNull() {
				return "", false
			}
			return plannedMode.AsString(), true
		}
	}
	if rawConfig != cty.NilVal && rawConfig.IsKnown() && !rawConfig.IsNull() {
		rawMode := rawConfig.GetAttr("firewall_service_mode")
		if rawMode.IsKnown() && !rawMode.IsNull() {
			return rawMode.AsString(), true
		}
	}
	return "", false
}

func cloudFirewallNatFirewallServiceZonesValue(rawPlan, rawConfig cty.Value) []interface{} {
	if rawPlan != cty.NilVal && rawPlan.IsKnown() && !rawPlan.IsNull() {
		plannedZones := rawPlan.GetAttr("firewall_service_zones")
		if plannedZones.IsKnown() {
			if plannedZones.IsNull() {
				return nil
			}
			if zones, complete := cloudFirewallNatFirewallZoneListFromCty(plannedZones); complete {
				return zones
			}
		}
	}
	if rawConfig != cty.NilVal && rawConfig.IsKnown() && !rawConfig.IsNull() {
		rawZones := rawConfig.GetAttr("firewall_service_zones")
		if rawZones.IsKnown() && !rawZones.IsNull() {
			if zones, complete := cloudFirewallNatFirewallZoneListFromCty(rawZones); complete {
				return zones
			}
		}
	}
	return nil
}

func cloudFirewallNatFirewallZoneListFromCty(value cty.Value) ([]interface{}, bool) {
	zones := make([]interface{}, 0, 2)
	iterator := value.ElementIterator()
	for iterator.Next() {
		_, zone := iterator.Element()
		if !zone.IsKnown() || zone.IsNull() {
			return nil, false
		}
		zones = append(zones, zone.AsString())
	}
	return zones, true
}

func resolveCloudFirewallNatFirewallFwZone(d *schema.ResourceData) (zone string, send bool) {
	if rawPlan := d.GetRawPlan(); rawPlan != cty.NilVal && rawPlan.IsKnown() && !rawPlan.IsNull() {
		if planned := rawPlan.GetAttr("fw_vswitch_zone_id"); planned.IsKnown() {
			if planned.IsNull() {
				return "", false
			}
			plannedZone := planned.AsString()
			if plannedZone == "" || isCloudFirewallNatFirewallFwZoneMarker(plannedZone) {
				return plannedZone, false
			}
			return plannedZone, true
		}
	}
	if applied := fmt.Sprint(d.Get("fw_vswitch_zone_id")); applied != "" {
		if isCloudFirewallNatFirewallFwZoneMarker(applied) {
			return applied, false
		}
		return applied, true
	}
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || !rawConfig.IsKnown() || rawConfig.IsNull() {
		return "", false
	}
	rawFwZone := rawConfig.GetAttr("fw_vswitch_zone_id")
	if !rawFwZone.IsKnown() {
		return cloudFirewallNatFirewallPendingFwZoneSentinel, false
	}
	if rawFwZone.IsNull() {
		return "", false
	}
	rawZone := rawFwZone.AsString()
	if rawZone == "" || isCloudFirewallNatFirewallFwZoneMarker(rawZone) {
		return "", false
	}
	return rawZone, true
}
