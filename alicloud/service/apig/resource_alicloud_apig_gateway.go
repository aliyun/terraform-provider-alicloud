// Package apig. This file is generated automatically. Please do not modify it manually, thank you!
package apig

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// gatewayLogConfigFeatureName controls access log delivery; log-request-response only controls body capture.
const gatewayLogConfigFeatureName = "log-config"

func ResourceGateway() *schema.Resource {
	return &schema.Resource{
		Create: resourceGatewayCreate,
		Read:   resourceGatewayRead,
		Update: resourceGatewayUpdate,
		Delete: resourceGatewayDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		// BssOpenApi only holds renewal settings for prepaid instances, and both Read and
		// Update stop at a charge type check, so a renewal configuration on any other
		// payment type would otherwise be accepted and never applied.
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
			// A payment type that is not resolved yet is re-checked by the create and
			// update guards once apply knows it; the zero value this diff reports for an
			// unknown attribute must not reject a plan on its own.
			rawConfig := diff.GetRawConfig()
			paymentTypeUnknown := false
			if rawConfig.IsKnown() && !rawConfig.IsNull() && rawConfig.Type().IsObjectType() &&
				rawConfig.Type().HasAttribute("payment_type") {
				paymentTypeUnknown = !rawConfig.GetAttr("payment_type").IsKnown()
			}
			if !paymentTypeUnknown {
				if err := checkGatewayRenewalPaymentType(diff.Get("payment_type").(string), gatewayRenewalAttributesInConfig(rawConfig)); err != nil {
					return err
				}
			}
			// The companion requirement depends only on the renewal values, so it is
			// checked even when the payment type is still unknown. Unknown renewal values
			// are left to the create and update guards, which run on the apply values.
			if err := checkGatewayRenewalCompanionInRawConfig(rawConfig); err != nil {
				return err
			}
			if err := checkGatewayRenewalPeriodStatusInRawConfig(diff); err != nil {
				return err
			}
			return checkGatewayNetworkAccessPlan(diff)
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(11 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_from": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"environments": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"environment_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"alias": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"expire_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"gateway_edition": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"gateway_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"gateway_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"load_balancers": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"ipv4_addresses": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"address_ip_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"gateway_default": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"address": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"mode": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"ports": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"port": {
										Type:     schema.TypeInt,
										Computed: true,
									},
									"protocol": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"load_balancer_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"ipv6_addresses": {
							Type:     schema.TypeList,
							Computed: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
						},
						"address_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"log_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"sls": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Omitted log fields keep their remote values: enable is Computed and
									// project_name suppresses only omission diffs, not explicit empty strings.
									"enable": {
										Type:     schema.TypeBool,
										Optional: true,
										Computed: true,
									},
									"project_name": {
										Type:             schema.TypeString,
										Optional:         true,
										DiffSuppressFunc: suppressGatewayLogConfigProjectOmission,
									},
								},
							},
						},
					},
				},
			},
			"network_access_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"Internet", "Intranet", "InternetAndIntranet"}, false),
						},
						"endpoint_security_group_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"payment_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"renew_period": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				RequiredWith: []string{"renewal_status"},
				ValidateFunc: validators.IntInSlice([]int{1, 2, 3, 6, 12}),
			},
			"renewal_period_unit": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				RequiredWith: []string{"renewal_status"},
				ValidateFunc: validators.StringInSlice([]string{"M", "Y"}, false),
			},
			"renewal_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"AutoRenewal", "ManualRenewal", "NotRenewal"}, false),
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"security_group": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"security_group_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"spec": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"target_version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"update_time": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"vswitch": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"vswitch_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vpc": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"vpc_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"zone_config": {
				Type:     schema.TypeList,
				Required: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"select_option": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validators.StringInSlice([]string{"Auto", "Manual"}, false),
						},
					},
				},
			},
			"zones": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"zone_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"vswitch_id": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

// gatewayRenewalAttributesInConfig reports the renewal attributes the
// configuration itself sets. Values inherited from state are deliberately
// excluded: the attributes are Optional+Computed, so every read of a Subscription
// gateway populates them, and a plan that only changes payment_type must not be
// rejected because of a value the configuration never asked for.
func gatewayRenewalAttributesInConfig(rawConfig cty.Value) []string {
	configured := make([]string, 0, 3)
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() {
		return configured
	}
	for _, name := range []string{"renew_period", "renewal_period_unit", "renewal_status"} {
		if !rawConfig.Type().HasAttribute(name) {
			continue
		}
		value := rawConfig.GetAttr(name)
		if !value.IsNull() && value.IsKnown() {
			configured = append(configured, name)
		}
	}
	return configured
}

// checkGatewayRenewalPaymentType rejects the renewal attributes for every
// payment type that BssOpenApi does not expose renewal settings for. Without it a
// non-Subscription configuration is accepted while Read never refreshes the
// attributes and Update never calls SetRenewal, so the apply silently changes
// nothing in the cloud.
func checkGatewayRenewalPaymentType(paymentType string, configured []string) error {
	if len(configured) == 0 || paymentType == "Subscription" {
		return nil
	}
	return fmt.Errorf("%s can only be set when payment_type is Subscription, but payment_type is %q", strings.Join(configured, ", "), paymentType)
}

// checkGatewayRenewalCompanion rejects an AutoRenewal setting without the
// renewal period pair. BssOpenApi requires both half of the pair once the status
// is AutoRenewal, and a write that violates it fails after the gateway exists, so
// every path that can send the setting validates it first.
func checkGatewayRenewalCompanion(renewalStatus string, hasPeriod, hasPeriodUnit bool) error {
	if renewalStatus != "AutoRenewal" {
		return nil
	}
	if !hasPeriod {
		return fmt.Errorf("attribute 'renew_period' is required when 'renewal_status' is AutoRenewal")
	}
	if !hasPeriodUnit {
		return fmt.Errorf("attribute 'renewal_period_unit' is required when 'renewal_status' is AutoRenewal")
	}
	return nil
}

// checkGatewayRenewalCompanionInRawConfig runs the companion check on the plan
// values. A value the plan does not know yet is deferred to the apply guards in the
// same way the payment type guard handles an unknown value.
func checkGatewayRenewalCompanionInRawConfig(rawConfig cty.Value) error {
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() {
		return nil
	}
	if !rawConfig.Type().HasAttribute("renewal_status") ||
		!rawConfig.Type().HasAttribute("renew_period") ||
		!rawConfig.Type().HasAttribute("renewal_period_unit") {
		return nil
	}
	status := rawConfig.GetAttr("renewal_status")
	period := rawConfig.GetAttr("renew_period")
	periodUnit := rawConfig.GetAttr("renewal_period_unit")
	if !status.IsKnown() || !period.IsKnown() || !periodUnit.IsKnown() {
		return nil
	}
	statusValue := ""
	if !status.IsNull() {
		statusValue = status.AsString()
	}
	return checkGatewayRenewalCompanion(statusValue, !period.IsNull(), !periodUnit.IsNull())
}

// checkGatewayRenewalCompanionInResourceData runs the companion check on the
// values apply is about to write.
func checkGatewayRenewalCompanionInResourceData(d *schema.ResourceData) error {
	rawStatus, ok := d.GetOk("renewal_status")
	if !ok {
		return nil
	}
	_, hasPeriod := d.GetOk("renew_period")
	_, hasPeriodUnit := d.GetOk("renewal_period_unit")
	return checkGatewayRenewalCompanion(rawStatus.(string), hasPeriod, hasPeriodUnit)
}

// checkGatewayRenewalPeriodStatus rejects a renewal period that the
// configuration still carries while the status is ManualRenewal or NotRenewal.
// BssOpenApi answers SetRenewal successfully but does not keep the period
// meaningful once the status left AutoRenewal: depending on the account the
// duration is either retained read-only or cleared on the status switch. In
// both cases the write would silently do nothing for the period, and once the
// read reports no duration the state period is zeroed, so a configuration that
// carries the period can no longer plan at all. The caller therefore passes
// whether the period is present in the configuration (plan/create) or newly
// written compared to state (apply backstop), not merely whether it changed.
func checkGatewayRenewalPeriodStatus(renewalStatus string, periodCarried, periodUnitCarried bool) error {
	if renewalStatus == "AutoRenewal" || (!periodCarried && !periodUnitCarried) {
		return nil
	}
	return fmt.Errorf("renew_period and renewal_period_unit can only be set or changed when renewal_status is AutoRenewal, but renewal_status is %q", renewalStatus)
}

// checkGatewayRenewalPeriodStatusInRawConfig checks the period rule on the
// configuration rather than the diff against state. A period that is carried
// unchanged through a status switch is rejected as well: after BssOpenApi stops
// reporting the duration the read zeroes the state period, and the carried
// configuration value would otherwise fail every later plan. A status or period
// the plan does not know yet, or a configuration that does not set the status,
// is left to the apply guard.
func checkGatewayRenewalPeriodStatusInRawConfig(diff *schema.ResourceDiff) error {
	rawConfig := diff.GetRawConfig()
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() ||
		!rawConfig.Type().HasAttribute("renewal_status") {
		return nil
	}
	status := rawConfig.GetAttr("renewal_status")
	if !status.IsKnown() || status.IsNull() {
		return nil
	}
	configured := gatewayRenewalAttributesInConfig(rawConfig)
	return checkGatewayRenewalPeriodStatus(status.AsString(),
		helper.InArray("renew_period", configured), helper.InArray("renewal_period_unit", configured))
}

// gatewayRenewalAttributesAtCreate reports the resolved renewal configuration.
// A new resource has no prior state, so every value present in ResourceData is
// user configuration rather than a renewal value inherited from an earlier Read.
func gatewayRenewalAttributesAtCreate(d *schema.ResourceData) []string {
	configured := make([]string, 0, 3)
	for _, name := range []string{"renew_period", "renewal_period_unit", "renewal_status"} {
		if _, ok := d.GetOk(name); ok {
			configured = append(configured, name)
		}
	}
	return configured
}

func resourceGatewayCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	// Apply resolves values that were unknown during plan, so CustomizeDiff can let
	// a renewal configuration through that still has to be rejected. Rejecting here
	// keeps the create API untouched, otherwise the failed apply would leave a
	// gateway behind that Terraform never records in state.
	configuredRenewal := gatewayRenewalAttributesAtCreate(d)
	if err := checkGatewayRenewalPaymentType(d.Get("payment_type").(string), configuredRenewal); err != nil {
		return errs.WrapError(err)
	}
	if err := checkGatewayRenewalCompanionInResourceData(d); err != nil {
		return errs.WrapError(err)
	}
	if err := checkGatewayRenewalPeriodStatus(d.Get("renewal_status").(string),
		helper.InArray("renew_period", configuredRenewal), helper.InArray("renewal_period_unit", configuredRenewal)); err != nil {
		return errs.WrapError(err)
	}

	action := fmt.Sprintf("/v1/gateways")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	if v, ok := d.GetOk("vpc"); ok {
		vpcVpcIdJsonPath, err := jsonpath.Get("$[0].vpc_id", v)
		if err == nil && vpcVpcIdJsonPath != "" {
			request["vpcId"] = vpcVpcIdJsonPath
		}
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["resourceGroupId"] = v
	}
	request["chargeType"] = convertApigGatewaychargeTypeRequest(d.Get("payment_type").(string))
	zoneConfig := make(map[string]interface{})

	if v := d.Get("zones"); !helper.IsNil(v) {
		if v, ok := d.GetOk("zones"); ok {
			localData, err := jsonpath.Get("$", v)
			if err != nil {
				localData = make([]interface{}, 0)
			}
			localMaps := make([]interface{}, 0)
			for _, dataLoop := range convert.ConvertToInterfaceArray(localData) {
				dataLoopTmp := make(map[string]interface{})
				if dataLoop != nil {
					dataLoopTmp = dataLoop.(map[string]interface{})
				}
				dataLoopMap := make(map[string]interface{})
				dataLoopMap["zoneId"] = dataLoopTmp["zone_id"]
				dataLoopMap["vSwitchId"] = dataLoopTmp["vswitch_id"]
				localMaps = append(localMaps, dataLoopMap)
			}
			zoneConfig["zones"] = localMaps
		}

	}

	if v, ok := d.GetOk("zone_config"); ok {
		selectOption1, _ := jsonpath.Get("$[0].select_option", v)
		if selectOption1 != nil && selectOption1 != "" {
			zoneConfig["selectOption"] = selectOption1
		}
	}

	if v, ok := d.GetOk("vswitch"); ok {
		vSwitchId3, _ := jsonpath.Get("$[0].vswitch_id", v)
		if vSwitchId3 != nil && vSwitchId3 != "" {
			zoneConfig["vSwitchId"] = vSwitchId3
		}
	}

	request["zoneConfig"] = zoneConfig

	if v, ok := d.GetOk("gateway_edition"); ok {
		request["gatewayEdition"] = v
	}
	if v, ok := d.GetOk("gateway_name"); ok {
		request["name"] = v
	}
	logConfig := make(map[string]interface{})

	if v := d.Get("log_config"); !helper.IsNil(v) {
		sls := make(map[string]interface{})
		enable, _ := jsonpath.Get("$[0].sls[0].enable", v)
		projectName, _ := jsonpath.Get("$[0].sls[0].project_name", v)
		if name, _ := projectName.(string); name != "" {
			// Bind the custom project after creation, without enabling the default project first.
			sls["enable"] = false
		} else if enable != nil && enable != "" {
			sls["enable"] = enable
		}

		if len(sls) > 0 {
			logConfig["sls"] = sls
		}

		request["logConfig"] = logConfig
	}

	if v, ok := d.GetOk("spec"); ok {
		request["spec"] = v
	}
	if v, ok := d.GetOk("gateway_type"); ok {
		request["gatewayType"] = v
	}
	networkAccessConfig := make(map[string]interface{})

	if v := d.Get("network_access_config"); !helper.IsNil(v) {
		type1, _ := jsonpath.Get("$[0].type", v)
		if type1 != nil && type1 != "" {
			networkAccessConfig["type"] = type1
		}
		endpointSecurityGroupId, _ := jsonpath.Get("$[0].endpoint_security_group_id", v)
		if endpointSecurityGroupId != nil && endpointSecurityGroupId != "" {
			networkAccessConfig["endpointSecurityGroupId"] = endpointSecurityGroupId
		}

		request["networkAccessConfig"] = networkAccessConfig
	}

	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("APIG", "2024-03-27", action, query, nil, body, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_apig_gateway", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.data.gatewayId", response)
	d.SetId(fmt.Sprint(id))

	apigServiceV2 := NewService(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"Running"}, d.Timeout(schema.TimeoutCreate), 30*time.Second, apigServiceV2.ApigGatewayStateRefreshFunc(d.Id(), "status", []string{"CreateFailed"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceGatewayUpdate(d, meta)
}

func resourceGatewayRead(d *schema.ResourceData, meta interface{}) error {
	return resourceGatewayReadWithDeadline(d, meta, time.Time{})
}

func resourceGatewayReadWithDeadline(d *schema.ResourceData, meta interface{}, deadline time.Time) error {
	client := meta.(*client.AliyunClient)
	apigServiceV2 := NewService(client)

	var objectRaw map[string]interface{}
	var err error
	if deadline.IsZero() {
		objectRaw, err = apigServiceV2.DescribeApigGateway(d.Id())
	} else {
		objectRaw, err = apigServiceV2.DescribeApigGatewayWithDeadline(d.Id(), deadline)
	}
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_apig_gateway DescribeApigGateway Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_from", objectRaw["createFrom"])
	d.Set("create_time", objectRaw["createTimestamp"])
	d.Set("expire_time", objectRaw["expireTimestamp"])
	d.Set("gateway_edition", objectRaw["gatewayEdition"])
	d.Set("gateway_name", objectRaw["name"])
	d.Set("gateway_type", objectRaw["gatewayType"])
	d.Set("payment_type", convertApigGatewaydatachargeTypeResponse(objectRaw["chargeType"]))
	d.Set("resource_group_id", objectRaw["resourceGroupId"])
	d.Set("spec", objectRaw["spec"])
	d.Set("status", objectRaw["status"])
	d.Set("target_version", objectRaw["targetVersion"])
	d.Set("update_time", objectRaw["updateTimestamp"])
	d.Set("version", objectRaw["version"])

	environmentsRaw := objectRaw["environments"]
	environmentsMaps := make([]map[string]interface{}, 0)
	if environmentsRaw != nil {
		for _, environmentsChildRaw := range convert.ConvertToInterfaceArray(environmentsRaw) {
			environmentsMap := make(map[string]interface{})
			environmentsChildRaw := environmentsChildRaw.(map[string]interface{})
			environmentsMap["alias"] = environmentsChildRaw["alias"]
			environmentsMap["environment_id"] = environmentsChildRaw["environmentId"]
			environmentsMap["name"] = environmentsChildRaw["name"]

			environmentsMaps = append(environmentsMaps, environmentsMap)
		}
	}
	if err := d.Set("environments", environmentsMaps); err != nil {
		return err
	}
	loadBalancersRaw := objectRaw["loadBalancers"]
	loadBalancersMaps := make([]map[string]interface{}, 0)
	if loadBalancersRaw != nil {
		for _, loadBalancersChildRaw := range convert.ConvertToInterfaceArray(loadBalancersRaw) {
			loadBalancersMap := make(map[string]interface{})
			loadBalancersChildRaw := loadBalancersChildRaw.(map[string]interface{})
			loadBalancersMap["address"] = loadBalancersChildRaw["address"]
			loadBalancersMap["address_ip_version"] = loadBalancersChildRaw["addressIpVersion"]
			loadBalancersMap["address_type"] = loadBalancersChildRaw["addressType"]
			loadBalancersMap["gateway_default"] = loadBalancersChildRaw["gatewayDefault"]
			loadBalancersMap["load_balancer_id"] = loadBalancersChildRaw["loadBalancerId"]
			loadBalancersMap["mode"] = loadBalancersChildRaw["mode"]
			loadBalancersMap["status"] = loadBalancersChildRaw["status"]
			loadBalancersMap["type"] = loadBalancersChildRaw["type"]

			ipv4AddressesRaw := make([]interface{}, 0)
			if loadBalancersChildRaw["ipv4Addresses"] != nil {
				ipv4AddressesRaw = convert.ConvertToInterfaceArray(loadBalancersChildRaw["ipv4Addresses"])
			}

			loadBalancersMap["ipv4_addresses"] = ipv4AddressesRaw
			ipv6AddressesRaw := make([]interface{}, 0)
			if loadBalancersChildRaw["ipv6Addresses"] != nil {
				ipv6AddressesRaw = convert.ConvertToInterfaceArray(loadBalancersChildRaw["ipv6Addresses"])
			}

			loadBalancersMap["ipv6_addresses"] = ipv6AddressesRaw
			portsRaw := loadBalancersChildRaw["ports"]
			portsMaps := make([]map[string]interface{}, 0)
			if portsRaw != nil {
				for _, portsChildRaw := range convert.ConvertToInterfaceArray(portsRaw) {
					portsMap := make(map[string]interface{})
					portsChildRaw := portsChildRaw.(map[string]interface{})
					portsMap["port"] = portsChildRaw["port"]
					portsMap["protocol"] = portsChildRaw["protocol"]

					portsMaps = append(portsMaps, portsMap)
				}
			}
			loadBalancersMap["ports"] = portsMaps
			loadBalancersMaps = append(loadBalancersMaps, loadBalancersMap)
		}
	}
	if err := d.Set("load_balancers", loadBalancersMaps); err != nil {
		return err
	}
	securityGroupMaps := make([]map[string]interface{}, 0)
	securityGroupMap := make(map[string]interface{})
	securityGroupRaw := make(map[string]interface{})
	if objectRaw["securityGroup"] != nil {
		securityGroupRaw = objectRaw["securityGroup"].(map[string]interface{})
	}
	if len(securityGroupRaw) > 0 {
		securityGroupMap["name"] = securityGroupRaw["name"]
		securityGroupMap["security_group_id"] = securityGroupRaw["securityGroupId"]

		securityGroupMaps = append(securityGroupMaps, securityGroupMap)
	}
	if err := d.Set("security_group", securityGroupMaps); err != nil {
		return err
	}
	tagsMaps := objectRaw["tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))
	vSwitchMaps := make([]map[string]interface{}, 0)
	vSwitchMap := make(map[string]interface{})
	vSwitchRaw := make(map[string]interface{})
	if objectRaw["vSwitch"] != nil {
		vSwitchRaw = objectRaw["vSwitch"].(map[string]interface{})
	}
	if len(vSwitchRaw) > 0 {
		vSwitchMap["name"] = vSwitchRaw["name"]
		vSwitchMap["vswitch_id"] = vSwitchRaw["vSwitchId"]

		vSwitchMaps = append(vSwitchMaps, vSwitchMap)
	}
	if err := d.Set("vswitch", vSwitchMaps); err != nil {
		return err
	}
	vpcMaps := make([]map[string]interface{}, 0)
	vpcMap := make(map[string]interface{})
	vpcRaw := make(map[string]interface{})
	if objectRaw["vpc"] != nil {
		vpcRaw = objectRaw["vpc"].(map[string]interface{})
	}
	if len(vpcRaw) > 0 {
		vpcMap["name"] = vpcRaw["name"]
		vpcMap["vpc_id"] = vpcRaw["vpcId"]

		vpcMaps = append(vpcMaps, vpcMap)
	}
	if err := d.Set("vpc", vpcMaps); err != nil {
		return err
	}
	if err := setGatewayNetworkAccessConfig(d, objectRaw); err != nil {
		return err
	}
	zonesRaw := objectRaw["zones"]
	zonesMaps := make([]map[string]interface{}, 0)
	if zonesRaw != nil {
		for _, zonesChildRaw := range convert.ConvertToInterfaceArray(zonesRaw) {
			zonesMap := make(map[string]interface{})
			zonesChildRaw := zonesChildRaw.(map[string]interface{})
			zonesMap["name"] = zonesChildRaw["name"]
			zonesMap["zone_id"] = zonesChildRaw["zoneId"]

			vSwitchRawObj, _ := jsonpath.Get("$.vSwitch", zonesChildRaw)
			vSwitchRaw := make(map[string]interface{})
			if vSwitchRawObj != nil {
				vSwitchRaw = vSwitchRawObj.(map[string]interface{})
			}
			zonesMap["vswitch_id"] = vSwitchRaw["vSwitchId"]

			zonesMaps = append(zonesMaps, zonesMap)
		}
	}
	if err := d.Set("zones", zonesMaps); err != nil {
		return err
	}

	// The renewal backfill runs before the log_config handling because that path
	// can return early for gateways without a log configuration, and those early
	// returns would otherwise leave the BssOpenApi renewal view unrefreshed.
	if d.Get("payment_type").(string) == "Subscription" {
		var renewalRaw map[string]interface{}
		var queryErr error
		if deadline.IsZero() {
			renewalRaw, queryErr = apigServiceV2.DescribeGatewayQueryAvailableInstances(d)
		} else {
			// The renewal lookup is bounded to a share of the remaining read
			// budget: it retries a completed-but-empty walk until its own budget
			// is exhausted, so without a bound it would monopolize the shared
			// deadline and starve the feature query that follows, reporting a
			// successful update as a failed apply. The feature query keeps the
			// reserved slice, and the lookup itself is capped like the
			// standalone refresh so a long final read cannot hang on an absent
			// billing record.
			renewalRaw, queryErr = apigServiceV2.DescribeGatewayQueryAvailableInstancesByIDWithDeadline(d.Id(), time.Now().Add(gatewayReadRenewalLookupBudget(time.Until(deadline))))
		}
		if err := setGatewayRenewalState(d, renewalRaw, queryErr); err != nil {
			return err
		}
	}

	var state gatewayLogConfigState
	var featureErr error
	if deadline.IsZero() {
		state, featureErr = apigServiceV2.readGatewayLogConfig(d.Id())
	} else {
		state, featureErr = apigServiceV2.readGatewayLogConfigWithDeadline(d.Id(), deadline)
	}
	if featureErr != nil {
		if present, _, _ := gatewayLogConfigCurrentState(d); !present && errs.NotFoundError(featureErr) {
			// Keep refreshing unmanaged gateways when the auxiliary feature API reports absence.
			log.Printf("[WARN] Resource alicloud_apig_gateway DescribeApigGatewayFeature Failed!!! %s", featureErr)
			return nil
		}
		return errs.WrapError(featureErr)
	}
	projectName := state.projectName
	if state.useDefaultProject {
		projectName = ""
	}
	logConfigMaps := make([]map[string]interface{}, 0)
	if projectName != "" || state.enabled {
		slsMaps := []map[string]interface{}{
			{
				"enable":       state.enabled,
				"project_name": projectName,
			},
		}
		logConfigMaps = append(logConfigMaps, map[string]interface{}{"sls": slsMaps})
	} else if present, currentProjectName, currentEnabled := gatewayLogConfigCurrentState(d); present && currentProjectName == "" && !currentEnabled {
		// Preserve an empty or disabled block, but drop stale enabled settings to expose drift.
		return nil
	}
	if err := d.Set("log_config", logConfigMaps); err != nil {
		return err
	}

	return nil
}

// setGatewayRenewalState writes the BssOpenApi renewal view into state. It must
// return before touching any renewal attribute when the query failed, otherwise a
// transient BssOpenApi failure would erase an already known renewal configuration.
// A budget exhausted while the billing record of the gateway is not visible
// (ErrGatewayRenewalInstanceAbsent) is an attribute-level absence: the renewal
// values already in state stay untouched and the read continues. Every other
// lookup failure — including the view-level failures the service classifies as
// ErrGatewayRenewalViewUnavailable — fails the Read instead of degrading: a
// billing view that cannot be queried says nothing about the renewal settings,
// so a refresh that reports success behind unrefreshed renewal state hides the
// failure from the caller.
// Renewal period and unit only carry a value while auto renewal is on:
// QueryAvailableInstances documents RenewalDuration as the auto-renewal cycle and
// still reports it for a ManualRenewal instance that keeps one, so once BSS
// reports no duration for a ManualRenewal or NotRenewal instance the period is
// cleared from state (0/"") instead of being silently retained.
func setGatewayRenewalState(d *schema.ResourceData, renewalRaw map[string]interface{}, queryErr error) error {
	if queryErr != nil {
		if errors.Is(queryErr, ErrGatewayRenewalInstanceAbsent) {
			return nil
		}
		// A view-level failure — the caller may not see the billing view, or the
		// endpoint never answered — says nothing about the record, so the stored
		// renewal values stay untouched, but the Read reports the failure instead
		// of continuing behind unrefreshed renewal state: nothing is written back
		// either way, so a permission failure can never fabricate a refreshed
		// value.
		return errs.WrapError(queryErr)
	}
	if fmt.Sprint(renewalRaw["RenewStatus"]) != "AutoRenewal" && !gatewayRenewalDurationReported(renewalRaw) {
		if err := d.Set("renew_period", 0); err != nil {
			return errs.WrapError(err)
		}
		if err := d.Set("renewal_period_unit", ""); err != nil {
			return errs.WrapError(err)
		}
		if err := d.Set("renewal_status", renewalRaw["RenewStatus"]); err != nil {
			return errs.WrapError(err)
		}
		return nil
	}
	if err := d.Set("renew_period", renewalRaw["RenewalDuration"]); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("renewal_period_unit", renewalRaw["RenewalDurationUnit"]); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("renewal_status", renewalRaw["RenewStatus"]); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

// gatewayRenewalDurationReported reports whether the BssOpenApi view carries a
// meaningful renewal duration. A missing key, 0 or an empty string is BSS
// reporting "no duration while auto renewal is off", not a value to write back.
func gatewayRenewalDurationReported(renewalRaw map[string]interface{}) bool {
	raw, ok := renewalRaw["RenewalDuration"]
	if !ok || raw == nil {
		return false
	}
	switch value := raw.(type) {
	case float64:
		return value != 0
	case int:
		return value != 0
	case int64:
		return value != 0
	case json.Number:
		parsed, err := value.Int64()
		return err == nil && parsed != 0
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(value))
		return err == nil && parsed != 0
	}
	return false
}

func gatewayLogConfigCurrentState(d *schema.ResourceData) (bool, string, bool) {
	current, ok := d.Get("log_config").([]interface{})
	if !ok || len(current) == 0 {
		return false, "", false
	}
	first, _ := current[0].(map[string]interface{})
	sls, _ := first["sls"].([]interface{})
	if len(sls) == 0 {
		return true, "", false
	}
	slsMap, _ := sls[0].(map[string]interface{})
	projectName, _ := slsMap["project_name"].(string)
	enabled, _ := slsMap["enable"].(bool)
	return true, projectName, enabled
}

type gatewayLogConfigState struct {
	present              bool
	hasEnable            bool
	enabled              bool
	projectName          string
	useDefaultProject    bool
	hasUseDefaultProject bool
}

func gatewayLogConfigFeatureState(featureRaw map[string]interface{}) (gatewayLogConfigState, error) {
	state := gatewayLogConfigState{present: featureRaw != nil}
	if raw, found := featureRaw["enable"]; found {
		if state.enabled, state.hasEnable = raw.(bool); !state.hasEnable {
			return gatewayLogConfigState{}, fmt.Errorf("gateway feature enable is not a bool")
		}
	}
	if raw, found := featureRaw["projectName"]; found {
		var ok bool
		if state.projectName, ok = raw.(string); !ok {
			return gatewayLogConfigState{}, fmt.Errorf("gateway feature projectName is not a string")
		}
	}
	if raw, found := featureRaw["useDefaultProject"]; found {
		if state.useDefaultProject, state.hasUseDefaultProject = raw.(bool); !state.hasUseDefaultProject {
			return gatewayLogConfigState{}, fmt.Errorf("gateway feature useDefaultProject is not a bool")
		}
	}
	return state, nil
}

func (s *Service) readGatewayLogConfig(gatewayID string) (gatewayLogConfigState, error) {
	featureRaw, err := s.DescribeApigGatewayFeature(gatewayID, gatewayLogConfigFeatureName)
	return gatewayLogConfigFromFeature(gatewayID, featureRaw, err)
}

// readGatewayLogConfigWithDeadline reads the log-config feature within the
// caller's remaining budget instead of a private 1-minute window, so the final
// read of an update cannot outlive the read budget the update reserved for it
// (re-test rule: the feature query keeps the reserved
// slice, so a slow answer fails the bounded read instead of restarting behind
// its own timeout).
func (s *Service) readGatewayLogConfigWithDeadline(gatewayID string, deadline time.Time) (gatewayLogConfigState, error) {
	featureRaw, err := s.DescribeApigGatewayFeatureWithDeadline(gatewayID, gatewayLogConfigFeatureName, deadline)
	return gatewayLogConfigFromFeature(gatewayID, featureRaw, err)
}

func gatewayLogConfigFromFeature(gatewayID string, featureRaw map[string]interface{}, err error) (gatewayLogConfigState, error) {
	if err != nil {
		return gatewayLogConfigState{}, err
	}
	state, err := gatewayLogConfigFeatureState(featureRaw)
	if err != nil {
		return state, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayID, gatewayLogConfigFeatureName, featureRaw)
	}
	return state, nil
}

func gatewayLogConfigConverged(state gatewayLogConfigState, enable bool, projectName string) bool {
	if !state.present || !state.hasEnable || state.enabled != enable {
		return false
	}
	if !enable {
		return state.projectName == projectName
	}
	if projectName != "" {
		return state.projectName == projectName && !state.useDefaultProject
	}
	return state.useDefaultProject || (!state.hasUseDefaultProject && state.projectName == "")
}

func suppressGatewayLogConfigProjectOmission(key, old, new string, d *schema.ResourceData) bool {
	return gatewayLogConfigProjectOmitted(d)
}

func gatewayLogConfigProjectOmitted(d *schema.ResourceData) bool {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() {
		return false
	}
	logConfig := raw.GetAttr("log_config")
	if !logConfig.IsKnown() || logConfig.IsNull() || logConfig.LengthInt() == 0 {
		return false
	}
	sls := logConfig.Index(cty.NumberIntVal(0)).GetAttr("sls")
	if !sls.IsKnown() || sls.IsNull() || sls.LengthInt() == 0 {
		return false
	}
	projectName := sls.Index(cty.NumberIntVal(0)).GetAttr("project_name")
	return projectName.IsKnown() && projectName.IsNull()
}

// gatewayUpdateFinalReadReserve returns the slice of the update budget reserved
// for the final read. Every write phase of an update (name, move-group,
// log_config, renewal, tags) shares writeDeadline, the deadline that remains
// after this reserve, while the final read runs with the full updateDeadline,
// so it always keeps the reserve plus whatever the writes did not spend. A
// convergence wait can therefore never consume the whole budget and leave the
// state-refreshing read with nothing, and the read's own queries (gateway
// describe, BssOpenApi renewal view, gateway feature) all get a real window.
// The reserve is capped at half of the timeout so a small timeout still leaves
// the majority of the budget for the writes.
func gatewayUpdateFinalReadReserve(updateTimeout time.Duration) time.Duration {
	reserve := 1 * time.Minute
	if reserve > updateTimeout/2 {
		reserve = updateTimeout / 2
	}
	return reserve
}

// gatewayReadFeatureQueryReserve returns the slice of a deadline-bounded read
// that is kept for the queries that follow the BssOpenApi renewal lookup. The
// renewal lookup retries a completed-but-empty walk until its own budget is
// gone, so it could otherwise consume the whole read deadline and leave the
// gateway feature query with nothing. The reserve is capped at half of the
// remaining budget so a nearly exhausted read still gives the renewal lookup
// the majority of what is left.
func gatewayReadFeatureQueryReserve(remaining time.Duration) time.Duration {
	reserve := 30 * time.Second
	if reserve > remaining/2 {
		reserve = remaining / 2
	}
	if reserve < 0 {
		reserve = 0
	}
	return reserve
}

// gatewayReadRenewalLookupBudget returns the budget the BssOpenApi renewal
// lookup may spend inside a deadline-bounded read. It is the remaining budget
// without the feature-query reserve, capped at the same one-minute window the
// standalone refresh uses, so an absent billing record cannot hold the final
// read of an update open for the whole update timeout either.
func gatewayReadRenewalLookupBudget(remaining time.Duration) time.Duration {
	budget := remaining - gatewayReadFeatureQueryReserve(remaining)
	if budget > gatewayRenewalLookupCap {
		budget = gatewayRenewalLookupCap
	}
	if budget < 0 {
		budget = 0
	}
	return budget
}

// gatewayRenewalLookupCap mirrors the one-minute standalone refresh budget of
// DescribeGatewayQueryAvailableInstances for the deadline-bounded read path.
const gatewayRenewalLookupCap = 1 * time.Minute

// updateGatewayLogConfig applies the log-config feature changes within the
// writeDeadline the caller reserved from the update budget. The phase must
// stop when the shared write budget is spent instead of restarting a private
// full-timeout window: a private window can overrun the budget that the later
// renewal and tag writes, and the reserved final read, still have to run on.
func updateGatewayLogConfig(d *schema.ResourceData, service *Service, writeDeadline time.Time) error {
	deadline := writeDeadline
	gatewayID := d.Id()
	remainingTimeout := func() (time.Duration, error) {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return 0, fmt.Errorf("timed out updating gateway %s feature %s", gatewayID, gatewayLogConfigFeatureName)
		}
		return remaining, nil
	}
	put := func(enable bool, projectName string) error {
		if _, err := remainingTimeout(); err != nil {
			return err
		}
		value := map[string]interface{}{"enable": enable}
		if projectName != "" {
			value["projectName"] = projectName
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return err
		}
		return service.UpdateApigGatewayFeatureWithDeadline(gatewayID, gatewayLogConfigFeatureName, string(encoded), deadline)
	}
	waitFor := func(target string, converged func(gatewayLogConfigState) bool) error {
		remaining, err := remainingTimeout()
		if err != nil {
			return err
		}
		stateConf := helper.BuildStateConf([]string{"pending"}, []string{target}, remaining, 0, func() (interface{}, string, error) {
			state, err := service.readGatewayLogConfigWithDeadline(gatewayID, deadline)
			if err != nil {
				return nil, "", err
			}
			if converged(state) {
				return state, target, nil
			}
			return state, "pending", nil
		})
		if _, err := stateConf.WaitForState(); err != nil {
			return fmt.Errorf("waiting for gateway %s feature %s: %w", gatewayID, gatewayLogConfigFeatureName, err)
		}
		return nil
	}

	_, projectName, enable := gatewayLogConfigCurrentState(d)
	current, err := service.readGatewayLogConfigWithDeadline(gatewayID, deadline)
	if err != nil {
		return err
	}
	if projectName == "" && !current.useDefaultProject && current.projectName != "" && gatewayLogConfigProjectOmitted(d) {
		projectName = current.projectName
	}
	if gatewayLogConfigConverged(current, enable, projectName) {
		return nil
	}

	// An enabled gateway must stop delivery before it can bind to another project.
	rebind := enable && current.enabled && ((projectName != "" && (current.projectName != projectName || current.useDefaultProject)) ||
		(projectName == "" && !current.useDefaultProject && current.projectName != ""))
	if rebind {
		if err := put(false, ""); err != nil {
			return err
		}
		if err := waitFor("disabled", func(state gatewayLogConfigState) bool { return state.present && state.hasEnable && !state.enabled }); err != nil {
			return err
		}
	}
	if err := put(enable, projectName); err != nil {
		if rebind {
			return fmt.Errorf("gateway %s access log delivery was disabled, but enabling it with target projectName=%q failed; apply again to restore delivery: %w", gatewayID, projectName, err)
		}
		return err
	}
	return waitFor(fmt.Sprintf("enable=%t, projectName=%q", enable, projectName), func(state gatewayLogConfigState) bool {
		return gatewayLogConfigConverged(state, enable, projectName)
	})
}

// setGatewayNetworkAccessConfig writes the effective network access into state.
// A multi-tenant gateway returns networkAccessConfig only when it has a private
// entry, so an omitted field is its public Internet entry without a security
// group; gateways of other editions omit the field even with a configured entry
// and keep their configured block. While a network access operation is running
// or has failed the effective access type decides the reported type; the target
// security group is still unconfirmed, so an effective private entry reports the
// security group actually bound to the private endpoint instead of the target.
func setGatewayNetworkAccessConfig(d *schema.ResourceData, objectRaw map[string]interface{}) error {
	operation := gatewayNetworkAccessOperation(objectRaw)
	networkAccessConfigRaw := gatewayNetworkAccessPersistedConfig(objectRaw)
	operationPending := operation != nil && gatewayNetworkAccessString(operation, "status") != "Succeeded"

	networkType := ""
	if operationPending {
		networkType = gatewayNetworkAccessString(operation, "effectiveNetworkAccessType")
	}
	if networkType == "" {
		networkType = gatewayNetworkAccessString(networkAccessConfigRaw, "type")
	}
	if networkType == "" {
		// Other editions omit networkAccessConfig even when the entry was
		// configured, so only a multi-tenant gateway reports the public entry
		// through the omitted field; the configured block stays untouched there.
		if !gatewayNetworkAccessEditionReported(objectRaw) {
			return nil
		}
		networkType = "Internet"
	}
	securityGroupId := ""
	if gatewayNetworkAccessPrivateEntry(networkType) {
		if operationPending {
			securityGroupId = gatewayNetworkAccessPrivateLinkSecurityGroup(objectRaw)
		} else {
			securityGroupId = gatewayNetworkAccessString(networkAccessConfigRaw, "endpointSecurityGroupId")
		}
	}
	networkAccessConfigMap := map[string]interface{}{"type": networkType}
	if securityGroupId != "" {
		networkAccessConfigMap["endpoint_security_group_id"] = securityGroupId
	}
	return d.Set("network_access_config", []map[string]interface{}{networkAccessConfigMap})
}

func gatewayNetworkAccessPrivateLinkSecurityGroup(object map[string]interface{}) string {
	privateLink, _ := gatewayNetworkAccessData(object)["privateLink"].(map[string]interface{})
	return gatewayNetworkAccessString(privateLink, "endpointSecurityGroupId")
}

func gatewayNetworkAccessRawConfig(rawConfig cty.Value) (securityGroupConfigured bool, securityGroup string, networkTypeConfigured bool, networkType string, known bool) {
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() ||
		!rawConfig.Type().HasAttribute("network_access_config") {
		return false, "", false, "", false
	}
	list := rawConfig.GetAttr("network_access_config")
	if !list.IsKnown() {
		return false, "", false, "", false
	}
	if list.IsNull() || list.LengthInt() == 0 {
		return false, "", false, "", true
	}
	block := list.Index(cty.NumberIntVal(0))
	if !block.IsKnown() || block.IsNull() || !block.Type().IsObjectType() {
		return false, "", false, "", false
	}
	if block.Type().HasAttribute("type") {
		if value := block.GetAttr("type"); value.IsKnown() && !value.IsNull() {
			networkTypeConfigured = true
			networkType = value.AsString()
		}
	}
	if block.Type().HasAttribute("endpoint_security_group_id") {
		if value := block.GetAttr("endpoint_security_group_id"); value.IsKnown() && !value.IsNull() {
			securityGroupConfigured = true
			securityGroup = value.AsString()
		}
	}
	return securityGroupConfigured, securityGroup, networkTypeConfigured, networkType, true
}

func validateGatewayNetworkAccessValues(securityGroup, networkType string) error {
	if securityGroup == "" {
		if gatewayNetworkAccessPrivateEntry(networkType) {
			return fmt.Errorf("network_access_config.endpoint_security_group_id cannot be set to an empty string for network access type %q", networkType)
		}
		return nil
	}
	if networkType == "Internet" {
		return fmt.Errorf("network_access_config.endpoint_security_group_id cannot be set when network_access_config.type is Internet")
	}
	if networkType == "" {
		return fmt.Errorf("network_access_config.endpoint_security_group_id is set to %q but network_access_config.type cannot be resolved", securityGroup)
	}
	return nil
}

func gatewayNetworkAccessRawTypeUnknown(rawConfig cty.Value) bool {
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() ||
		!rawConfig.Type().HasAttribute("network_access_config") {
		return false
	}
	list := rawConfig.GetAttr("network_access_config")
	if !list.IsKnown() || list.IsNull() || list.LengthInt() == 0 {
		return false
	}
	block := list.Index(cty.NumberIntVal(0))
	if !block.IsKnown() || block.IsNull() || !block.Type().IsObjectType() || !block.Type().HasAttribute("type") {
		return false
	}
	value := block.GetAttr("type")
	return !value.IsNull() && !value.IsKnown()
}

func gatewayNetworkAccessRawBlockValues(raw cty.Value) (string, string, bool) {
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() ||
		!raw.Type().HasAttribute("network_access_config") {
		return "", "", false
	}
	list := raw.GetAttr("network_access_config")
	if !list.IsKnown() || list.IsNull() || list.LengthInt() == 0 {
		return "", "", false
	}
	block := list.Index(cty.NumberIntVal(0))
	if !block.IsKnown() || block.IsNull() || !block.Type().IsObjectType() {
		return "", "", false
	}
	networkType, securityGroupId := "", ""
	if block.Type().HasAttribute("type") {
		if value := block.GetAttr("type"); value.IsKnown() && !value.IsNull() {
			networkType = value.AsString()
		}
	}
	if block.Type().HasAttribute("endpoint_security_group_id") {
		if value := block.GetAttr("endpoint_security_group_id"); value.IsKnown() && !value.IsNull() {
			securityGroupId = value.AsString()
		}
	}
	return networkType, securityGroupId, true
}

func gatewayNetworkAccessPlanChanged(diff *schema.ResourceDiff) bool {
	stateType, stateSecurityGroupId, stateKnown := gatewayNetworkAccessRawBlockValues(diff.GetRawState())
	planType, planSecurityGroupId, planKnown := gatewayNetworkAccessRawBlockValues(diff.GetRawPlan())
	if stateKnown && planKnown {
		return stateType != planType || stateSecurityGroupId != planSecurityGroupId
	}
	return diff.HasChange("network_access_config")
}

func checkGatewayNetworkAccessPlan(diff *schema.ResourceDiff) error {
	rawConfig := diff.GetRawConfig()
	if gatewayNetworkAccessRawTypeUnknown(rawConfig) {
		return nil
	}
	securityGroupConfigured, securityGroup, networkTypeConfigured, networkType, known := gatewayNetworkAccessRawConfig(rawConfig)
	if !known || !securityGroupConfigured {
		return nil
	}
	if !gatewayNetworkAccessPlanChanged(diff) {
		return nil
	}
	if !networkTypeConfigured {
		if entries, ok := diff.Get("network_access_config").([]interface{}); ok && len(entries) > 0 {
			if entry, ok := entries[0].(map[string]interface{}); ok {
				networkType, _ = entry["type"].(string)
			}
		}
	}
	return validateGatewayNetworkAccessValues(securityGroup, networkType)
}

func validateGatewayNetworkAccessUpdate(d *schema.ResourceData) error {
	securityGroupConfigured, securityGroup, _, _, known := gatewayNetworkAccessRawConfig(d.GetRawConfig())
	if !known || !securityGroupConfigured {
		return nil
	}
	networkType, _ := gatewayNetworkAccessTargets(d)
	return validateGatewayNetworkAccessValues(securityGroup, networkType)
}

func restoreGatewayNetworkAccessConfig(d *schema.ResourceData) {
	oldValue, _ := d.GetChange("network_access_config")
	oldEntries, _ := oldValue.([]interface{})
	restored := make([]map[string]interface{}, 0, len(oldEntries))
	for _, raw := range oldEntries {
		entry, _ := raw.(map[string]interface{})
		if entry == nil {
			continue
		}
		restored = append(restored, map[string]interface{}{
			"type":                       gatewayNetworkAccessString(entry, "type"),
			"endpoint_security_group_id": gatewayNetworkAccessString(entry, "endpoint_security_group_id"),
		})
	}
	_ = d.Set("network_access_config", restored)
}

func gatewayNetworkAccessTypeRequest(source string) string {
	switch source {
	case "Internet":
		return "pubnet"
	case "Intranet":
		return "privatenet"
	case "InternetAndIntranet":
		return "private&pubnet"
	}
	return source
}

func gatewayNetworkAccessTargets(d *schema.ResourceData) (string, string) {
	var networkType, endpointSecurityGroupId string
	if v := d.Get("network_access_config"); !helper.IsNil(v) {
		if rawType, _ := jsonpath.Get("$[0].type", v); rawType != nil {
			networkType = fmt.Sprint(rawType)
		}
		if rawSecurityGroupId, _ := jsonpath.Get("$[0].endpoint_security_group_id", v); rawSecurityGroupId != nil {
			endpointSecurityGroupId = fmt.Sprint(rawSecurityGroupId)
		}
	}
	return networkType, endpointSecurityGroupId
}

func gatewayNetworkAccessData(raw map[string]interface{}) map[string]interface{} {
	if raw == nil {
		return nil
	}
	if data, ok := raw["data"].(map[string]interface{}); ok {
		return data
	}
	return raw
}

func gatewayNetworkAccessOperation(raw map[string]interface{}) map[string]interface{} {
	data := gatewayNetworkAccessData(raw)
	if data == nil {
		return nil
	}
	operation, _ := data["networkAccessOperation"].(map[string]interface{})
	return operation
}

func gatewayNetworkAccessPersistedConfig(raw map[string]interface{}) map[string]interface{} {
	data := gatewayNetworkAccessData(raw)
	if data == nil {
		return nil
	}
	config, _ := data["networkAccessConfig"].(map[string]interface{})
	return config
}

func gatewayNetworkAccessString(raw map[string]interface{}, key string) string {
	value, _ := raw[key].(string)
	return value
}

func gatewayNetworkAccessBool(raw map[string]interface{}, key string) bool {
	value, _ := raw[key].(bool)
	return value
}

func gatewayNetworkAccessPrivateEntry(networkType string) bool {
	return networkType == "Intranet" || networkType == "InternetAndIntranet"
}

func gatewayNetworkAccessEditionReported(object map[string]interface{}) bool {
	return gatewayNetworkAccessString(gatewayNetworkAccessData(object), "gatewayEdition") == "MultiTenantServerless"
}

func gatewayNetworkAccessPersistedType(raw map[string]interface{}) string {
	return gatewayNetworkAccessString(gatewayNetworkAccessPersistedConfig(raw), "type")
}

func gatewayNetworkAccessEffectiveType(raw map[string]interface{}) string {
	if operation := gatewayNetworkAccessOperation(raw); operation != nil && gatewayNetworkAccessString(operation, "status") != "Succeeded" {
		if effective := gatewayNetworkAccessString(operation, "effectiveNetworkAccessType"); effective != "" {
			return effective
		}
	}
	return gatewayNetworkAccessPersistedType(raw)
}

func gatewayNetworkAccessOperationId(raw map[string]interface{}) string {
	return gatewayNetworkAccessString(gatewayNetworkAccessOperation(raw), "operationId")
}

func gatewayNetworkAccessOperationMatches(operation map[string]interface{}, targetType, expectedSecurityGroupId string) bool {
	if operation == nil {
		return false
	}
	if gatewayNetworkAccessString(operation, "targetNetworkAccessType") != targetType {
		return false
	}
	return gatewayNetworkAccessString(operation, "endpointSecurityGroupId") == expectedSecurityGroupId
}

func gatewayNetworkAccessOperationError(operation map[string]interface{}) error {
	return fmt.Errorf("network access update failed: operationId=%s lastErrorCode=%s lastErrorMessage=%s retryable=%t",
		gatewayNetworkAccessString(operation, "operationId"),
		gatewayNetworkAccessString(operation, "lastErrorCode"),
		gatewayNetworkAccessString(operation, "lastErrorMessage"),
		gatewayNetworkAccessBool(operation, "retryable"))
}

func gatewayNetworkAccessOperationFailure(raw map[string]interface{}, activeOperationId string) error {
	operation := gatewayNetworkAccessOperation(raw)
	if operation == nil {
		return nil
	}
	if activeOperationId != "" && gatewayNetworkAccessString(operation, "operationId") != activeOperationId {
		return nil
	}
	if gatewayNetworkAccessString(operation, "status") != "Failed" {
		return nil
	}
	return gatewayNetworkAccessOperationError(operation)
}

func gatewayNetworkAccessFailureForTarget(raw map[string]interface{}, activeOperationId, targetType, expectedSecurityGroupId string) error {
	operation := gatewayNetworkAccessOperation(raw)
	if operation == nil {
		return nil
	}
	if activeOperationId != "" {
		if gatewayNetworkAccessString(operation, "operationId") != activeOperationId {
			return nil
		}
	} else if !gatewayNetworkAccessOperationMatches(operation, targetType, expectedSecurityGroupId) {
		return nil
	}
	if gatewayNetworkAccessString(operation, "status") != "Failed" {
		return nil
	}
	return gatewayNetworkAccessOperationError(operation)
}

func gatewayNetworkAccessConverged(raw map[string]interface{}, targetType, expectedSecurityGroupId, activeOperationId string) bool {
	data := gatewayNetworkAccessData(raw)
	if data == nil {
		return false
	}
	if operation, ok := data["networkAccessOperation"].(map[string]interface{}); ok && len(operation) > 0 {
		if activeOperationId != "" {
			if gatewayNetworkAccessString(operation, "operationId") != activeOperationId {
				return false
			}
		} else if !gatewayNetworkAccessOperationMatches(operation, targetType, expectedSecurityGroupId) {
			return false
		}
		if gatewayNetworkAccessString(operation, "status") != "Succeeded" {
			return false
		}
		if effective := gatewayNetworkAccessString(operation, "effectiveNetworkAccessType"); effective != "" && effective != targetType {
			return false
		}
		if expectedSecurityGroupId != "" && gatewayNetworkAccessPrivateEntry(targetType) {
			if gatewayNetworkAccessString(operation, "endpointSecurityGroupId") != expectedSecurityGroupId {
				return false
			}
		}
		return true
	}
	if activeOperationId != "" || gatewayNetworkAccessEditionReported(data) {
		return false
	}
	networkAccessConfigRaw := gatewayNetworkAccessPersistedConfig(data)
	if gatewayNetworkAccessString(networkAccessConfigRaw, "type") != targetType {
		return false
	}
	if expectedSecurityGroupId != "" && gatewayNetworkAccessPrivateEntry(targetType) {
		return gatewayNetworkAccessString(networkAccessConfigRaw, "endpointSecurityGroupId") == expectedSecurityGroupId
	}
	return true
}

func gatewayNetworkAccessUpdateTarget(d *schema.ResourceData, before map[string]interface{}) (string, string, string, error) {
	gatewayID := d.Id()
	targetType, targetSecurityGroupId := gatewayNetworkAccessTargets(d)
	if targetType == "" {
		if targetSecurityGroupId != "" {
			return "", "", "", fmt.Errorf("gateway %s: endpoint_security_group_id is set to %q but network_access_config.type cannot be resolved", gatewayID, targetSecurityGroupId)
		}
		return "", "", "", nil
	}
	previousType := gatewayNetworkAccessEffectiveType(before)
	previousSecurityGroupId := gatewayNetworkAccessString(gatewayNetworkAccessPersistedConfig(before), "endpointSecurityGroupId")
	if previousType == "" || previousSecurityGroupId == "" {
		oldNetworkAccessConfig, _ := d.GetChange("network_access_config")
		if oldNetworkAccessConfig != nil {
			if previousType == "" {
				if oldType, _ := jsonpath.Get("$[0].type", oldNetworkAccessConfig); oldType != nil {
					previousType = fmt.Sprint(oldType)
				}
			}
			if previousSecurityGroupId == "" {
				if oldSecurityGroupId, _ := jsonpath.Get("$[0].endpoint_security_group_id", oldNetworkAccessConfig); oldSecurityGroupId != nil {
					previousSecurityGroupId = fmt.Sprint(oldSecurityGroupId)
				}
			}
		}
	}
	if previousType == "" {
		previousType = "Internet"
	}
	if !gatewayNetworkAccessPrivateEntry(targetType) {
		return targetType, "", "", nil
	}
	if !gatewayNetworkAccessPrivateEntry(previousType) {
		return targetType, targetSecurityGroupId, targetSecurityGroupId, nil
	}
	if targetSecurityGroupId != "" && targetSecurityGroupId != previousSecurityGroupId {
		return "", "", "", fmt.Errorf("gateway %s: endpoint_security_group_id only takes effect when adding a private entry; it cannot be changed from %q to %q for the existing %s entry. Set type to Internet first and then add the private entry with the new security group", gatewayID, previousSecurityGroupId, targetSecurityGroupId, targetType)
	}
	expectedSecurityGroupId := targetSecurityGroupId
	if expectedSecurityGroupId == "" {
		expectedSecurityGroupId = previousSecurityGroupId
	}
	return targetType, "", expectedSecurityGroupId, nil
}

func checkGatewayNetworkAccessChange(d *schema.ResourceData, client *client.AliyunClient, writeDeadline time.Time) (map[string]interface{}, error) {
	var before map[string]interface{}
	if targetType, _ := gatewayNetworkAccessTargets(d); targetType != "" {
		var err error
		before, err = NewService(client).DescribeApigGatewayWithDeadline(d.Id(), writeDeadline)
		if err != nil {
			return nil, errs.WrapError(err)
		}
	}
	if _, _, _, err := gatewayNetworkAccessUpdateTarget(d, before); err != nil {
		return nil, err
	}
	return before, nil
}

// updateGatewayNetworkAccess applies a network_access_config change through
// UpdateNetworkAccess. A successful response only means the change was accepted
// (or the original operation was returned), while the multi-tenant operation
// summary in GetGateway carries the progress; the wait therefore polls the
// gateway until that operation reports Succeeded with the requested target and
// fails on the terminal Failed status. An operation that already matches the
// requested target decides the next step before the new-change capability is
// checked: Processing keeps waiting, a retryable Failed operation is retried
// with its original operation id, and a non-retryable Failed operation returns
// the original service error. The security group is sent and awaited only when
// the change adds a private entry; other directions do not change it.
func updateGatewayNetworkAccess(d *schema.ResourceData, client *client.AliyunClient, service *Service, writeDeadline time.Time, before map[string]interface{}) error {
	gatewayID := d.Id()
	if targetType, _ := gatewayNetworkAccessTargets(d); targetType != "" && before == nil {
		var err error
		before, err = service.DescribeApigGatewayWithDeadline(gatewayID, writeDeadline)
		if err != nil {
			return errs.WrapError(err)
		}
	}
	targetType, requestSecurityGroupId, expectedSecurityGroupId, err := gatewayNetworkAccessUpdateTarget(d, before)
	if err != nil {
		return errs.WrapError(err)
	}
	if targetType == "" {
		return nil
	}
	if gatewayNetworkAccessConverged(before, targetType, expectedSecurityGroupId, "") {
		return nil
	}

	expectedOperationId := ""
	activeOperationId := ""
	resumeExistingOperation := false
	if operation := gatewayNetworkAccessOperation(before); operation != nil && gatewayNetworkAccessOperationMatches(operation, targetType, expectedSecurityGroupId) {
		switch gatewayNetworkAccessString(operation, "status") {
		case "Processing":
			expectedOperationId = gatewayNetworkAccessString(operation, "operationId")
			activeOperationId = expectedOperationId
			resumeExistingOperation = true
		case "Failed":
			if !gatewayNetworkAccessBool(operation, "retryable") {
				return fmt.Errorf("gateway %s: %w", gatewayID, gatewayNetworkAccessOperationError(operation))
			}
			expectedOperationId = gatewayNetworkAccessString(operation, "operationId")
		}
	}

	ctx, cancel := context.WithDeadline(context.Background(), writeDeadline)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return errs.WrapError(err)
	}
	if !resumeExistingOperation {
		if expectedOperationId == "" && !gatewayNetworkAccessBool(before, "networkAccessMutationEnabled") {
			return fmt.Errorf("gateway %s does not allow a new network access change: networkAccessMutationEnabled is absent or false", gatewayID)
		}
		action := fmt.Sprintf("/v1/gateways/%s/network-type", gatewayID)
		query := make(map[string]*string)
		query["networkAccessType"] = helper.StringPointer(gatewayNetworkAccessTypeRequest(targetType))
		querySecurityGroupId := requestSecurityGroupId
		if expectedOperationId != "" && querySecurityGroupId == "" {
			querySecurityGroupId = expectedSecurityGroupId
		}
		if querySecurityGroupId != "" {
			query["endpointSecurityGroupId"] = helper.StringPointer(querySecurityGroupId)
		}
		if expectedOperationId != "" {
			query["expectedOperationId"] = helper.StringPointer(expectedOperationId)
		}
		policy := helper.DefaultWritePolicy()
		response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(time.Until(writeDeadline)), policy, func() (map[string]interface{}, error) {
			return client.RoaPost("APIG", "2024-03-27", action, query, nil, map[string]interface{}{}, false)
		})
		logs.AddDebug(action, response, map[string]interface{}{
			"gatewayId":               gatewayID,
			"networkAccessType":       gatewayNetworkAccessTypeRequest(targetType),
			"endpointSecurityGroupId": querySecurityGroupId,
			"expectedOperationId":     expectedOperationId,
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayID, action, errs.AlibabaCloudSdkGoERROR)
		}
		responseOperationId := gatewayNetworkAccessOperationId(response)
		if failure := gatewayNetworkAccessOperationFailure(response, responseOperationId); failure != nil {
			return fmt.Errorf("gateway %s: %w", gatewayID, failure)
		}
		if gatewayNetworkAccessOperation(response) != nil && gatewayNetworkAccessConverged(response, targetType, expectedSecurityGroupId, responseOperationId) {
			return nil
		}
		if responseOperationId != "" {
			activeOperationId = responseOperationId
		}
	}

	unobservableReads := 0
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"converged"}, time.Until(writeDeadline), 5*time.Second, func() (interface{}, string, error) {
		object, err := service.DescribeApigGatewayWithDeadline(gatewayID, writeDeadline)
		if err != nil {
			return nil, "", errs.WrapError(err)
		}
		if failure := gatewayNetworkAccessFailureForTarget(object, activeOperationId, targetType, expectedSecurityGroupId); failure != nil {
			return nil, "", failure
		}
		if gatewayNetworkAccessConverged(object, targetType, expectedSecurityGroupId, activeOperationId) {
			return object, "converged", nil
		}
		if gatewayNetworkAccessOperation(object) == nil && gatewayNetworkAccessString(gatewayNetworkAccessPersistedConfig(object), "type") == "" {
			// The accepted change may not be visible on the first read yet; only
			// report an unconfirmed change after repeated reads cannot observe it.
			unobservableReads++
			if unobservableReads >= 3 {
				return nil, "", fmt.Errorf("gateway %s reports neither networkAccessOperation nor networkAccessConfig; the network access change cannot be confirmed", gatewayID)
			}
			return object, "pending", nil
		}
		return object, "pending", nil
	})
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("waiting for the network access of gateway %s to converge to %s: %w", gatewayID, targetType, err)
	}
	return nil
}

func resourceGatewayUpdate(d *schema.ResourceData, meta interface{}) (retErr error) {
	// SDKv2 keeps the planned values in the returned state even when Update
	// fails, and a gateway that does not report its network access config keeps
	// whatever state it has on the next Read. Restoring the previous network
	// access configuration on an unapplied change keeps a failed or rejected
	// update from leaving a planned value in state that would plan empty next.
	restoreNetworkAccess := !d.IsNewResource() && d.HasChange("network_access_config")
	networkAccessApplied := !restoreNetworkAccess
	defer func() {
		if retErr != nil && !networkAccessApplied {
			restoreGatewayNetworkAccessConfig(d)
		}
	}()
	updateTimeout := d.Timeout(schema.TimeoutUpdate)
	updateDeadline := time.Now().Add(updateTimeout)
	writeDeadline := updateDeadline.Add(-gatewayUpdateFinalReadReserve(updateTimeout))
	updateCtx, cancel := context.WithDeadline(context.Background(), writeDeadline)
	defer cancel()
	// Repeating the plan-time check keeps the rejection ahead of every write API even
	// when apply does not re-run CustomizeDiff. HasChange matches what the apply is
	// about to write, so a renewal value that only exists in state is not rejected.
	renewalChanged := make([]string, 0, 3)
	for _, name := range []string{"renew_period", "renewal_period_unit", "renewal_status"} {
		if d.HasChange(name) {
			renewalChanged = append(renewalChanged, name)
		}
	}
	if err := checkGatewayRenewalPaymentType(d.Get("payment_type").(string), renewalChanged); err != nil {
		return errs.WrapError(err)
	}
	if len(renewalChanged) > 0 {
		if err := checkGatewayRenewalCompanionInResourceData(d); err != nil {
			return errs.WrapError(err)
		}
		// The period-status rule is re-checked here, ahead of the first write API of
		// this update: resourceGatewayUpdate writes gateway_name, resource_group_id
		// and log_config before setGatewayRenewalWithCalls runs, so a period
		// configuration defect must be rejected before any of those writes land
		// instead of leaving unrelated remote changes behind a failed apply. setGatewayRenewalWithCalls keeps the same check as defense
		// in depth. HasChange matches what the apply is about to write, so a period
		// that only exists in state is not rejected.
		renewalStatus, _ := d.Get("renewal_status").(string)
		if err := checkGatewayRenewalPeriodStatus(renewalStatus, d.HasChange("renew_period"), d.HasChange("renewal_period_unit")); err != nil {
			return errs.WrapError(err)
		}
	}
	client := meta.(*client.AliyunClient)
	gatewayId := d.Id()
	var networkAccessBefore map[string]interface{}
	if restoreNetworkAccess {
		if err := validateGatewayNetworkAccessUpdate(d); err != nil {
			return errs.WrapError(err)
		}
		var err error
		networkAccessBefore, err = checkGatewayNetworkAccessChange(d, client, writeDeadline)
		if err != nil {
			return errs.WrapError(err)
		}
	}
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	var err error
	action := fmt.Sprintf("/v1/gateways/%s/name", gatewayId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if d.HasChange("gateway_name") {
		update = true
	}
	if v, ok := d.GetOk("gateway_name"); ok {
		query["name"] = helper.StringPointer(v.(string))
	}

	body = request
	if update {
		response, err = apigRetryCall(updateCtx, writeDeadline, func() (map[string]interface{}, error) {
			return client.RoaPut("APIG", "2024-03-27", action, query, nil, body, true) // retry-guard:ignore master's update loop re-threaded onto the shared write deadline; retry composition pinned by unit tests
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}
	update = false
	action = fmt.Sprintf("/move-resource-group")
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})
	query["ResourceId"] = helper.StringPointer(d.Id())
	query["RegionId"] = helper.StringPointer(client.RegionId)
	if d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		query["ResourceGroupId"] = helper.StringPointer(v.(string))
	}

	query["Service"] = helper.StringPointer("APIG")
	body = request
	if update {
		response, err = apigRetryCall(updateCtx, writeDeadline, func() (map[string]interface{}, error) {
			return client.RoaPost("APIG", "2024-03-27", action, query, nil, body, true) // retry-guard:ignore master's update loop re-threaded onto the shared write deadline; retry composition pinned by unit tests
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		apigServiceV2 := NewService(client)
		expectedResourceGroupId := d.Get("resource_group_id").(string)
		stateConf := helper.BuildStateConf([]string{}, []string{expectedResourceGroupId}, time.Until(writeDeadline), 5*time.Second, apigServiceV2.ApigGatewayStateRefreshFuncWithApi(d.Id(), "resourceGroupId", []string{}, func(id string) (map[string]interface{}, error) {
			return apigServiceV2.DescribeApigGatewayWithDeadline(id, writeDeadline)
		}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("log_config") {
		if err := updateGatewayLogConfig(d, NewService(client), writeDeadline); err != nil {
			return errs.WrapError(err)
		}
	}

	// The create tail also calls this function to persist computed attributes;
	// CreateGateway already sent the configured network access, so only a
	// change on an existing gateway goes through UpdateNetworkAccess.
	if !d.IsNewResource() && d.HasChange("network_access_config") {
		if err := updateGatewayNetworkAccess(d, client, NewService(client), writeDeadline, networkAccessBefore); err != nil {
			return errs.WrapError(err)
		}
		networkAccessApplied = true
	}

	// The renewal write and the tag write share writeDeadline with the other
	// write phases: they must stop before the final-read reserve so the read
	// that persists the applied result is never left without a budget.
	if err := setGatewayRenewal(d, client, writeDeadline); err != nil {
		return err
	}

	if d.HasChange("tags") {
		apigServiceV2 := NewService(client)
		if err := apigServiceV2.SetResourceTags(d, "gateway", writeDeadline); err != nil {
			return errs.WrapError(err)
		}
	}
	// The final read runs with the full updateDeadline: the reserve below, plus
	// whatever the writes did not spend, is the read's own budget, and its
	// sub-queries (gateway describe, BssOpenApi renewal view, gateway feature)
	// all honour that deadline.
	return resourceGatewayReadWithDeadline(d, meta, updateDeadline)
}

// setGatewayRenewal applies the renewal attributes through the BssOpenApi
// SetRenewal operation. The gateway charge type is read first because the renewal
// settings only exist for prepaid instances: a change against any other charge type
// is reported instead of being dropped, which would leave the configuration applied
// without effect. The create tail — this function runs from the create flow right
// after the gateway exists — keeps replaying terminal SetRenewal refusals for a
// short window, because the billing record of a just-created gateway becomes
// visible to BssOpenApi with a delay; a plain update passes no such window, so its
// terminal refusals fail the write with the business error preserved.
func setGatewayRenewal(d *schema.ResourceData, client *client.AliyunClient, updateDeadline time.Time) error {
	terminalRetryUntil := time.Time{}
	if d.IsNewResource() {
		terminalRetryUntil = time.Now().Add(gatewayRenewalCreateTailWindow)
	}
	return setGatewayRenewalWithPost(d, client, updateDeadline, terminalRetryUntil, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		return client.RpcPostWithContextAndEndpoint(ctx, "BssOpenApi", "2017-12-14", "SetRenewal", nil, request, endpoint)
	})
}

// setGatewayRenewalWithPost carries the SetRenewal flow. The request call is
// passed in so the renewal unit tests can drive the retry policy of this path
// without reaching the real endpoint. terminalRetryUntil bounds the create-tail
// replay of terminal SetRenewal refusals; a zero time disables it.
func setGatewayRenewalWithPost(d *schema.ResourceData, client *client.AliyunClient, updateDeadline time.Time, terminalRetryUntil time.Time, post func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error)) error {
	return setGatewayRenewalWithCalls(d, client, updateDeadline, terminalRetryUntil, post, func(service *Service, id string) (map[string]interface{}, error) {
		return service.DescribeGatewayQueryAvailableInstancesByIDWithDeadline(id, updateDeadline)
	})
}

// setGatewayRenewalWithCalls also carries the lookup used to confirm the write,
// so the renewal unit tests can drive the whole flow end to end without reaching
// BssOpenApi.
func setGatewayRenewalWithCalls(d *schema.ResourceData, client *client.AliyunClient, updateDeadline time.Time, terminalRetryUntil time.Time, post func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error), query func(service *Service, id string) (map[string]interface{}, error)) error {
	update := d.HasChange("renewal_status") || d.HasChange("renew_period") || d.HasChange("renewal_period_unit")
	if !update {
		return nil
	}
	apigServiceV2 := NewService(client)
	objectRaw, err := apigServiceV2.DescribeApigGatewayWithDeadline(d.Id(), updateDeadline)
	if err != nil {
		return errs.WrapError(err)
	}
	chargeType := fmt.Sprint(convertApigGatewaydatachargeTypeResponse(objectRaw["chargeType"]))
	enableSetRenewal := chargeType == "Subscription"
	if update && !enableSetRenewal {
		return errs.WrapError(fmt.Errorf("renewal_status, renew_period and renewal_period_unit can only be managed for Subscription gateways, but gateway %s reports payment type %q", d.Id(), chargeType))
	}

	action := "SetRenewal"
	request := make(map[string]interface{})
	request["InstanceIDs"] = d.Id()
	if v, ok := d.GetOk("renewal_status"); ok {
		request["RenewalStatus"] = v.(string)
	}
	if v, ok := d.GetOk("renew_period"); ok {
		request["RenewalPeriod"] = strconv.Itoa(v.(int))
	}
	if v, ok := d.GetOk("renewal_period_unit"); ok {
		request["RenewalPeriodUnit"] = v.(string)
	}
	// Renewal period and unit only take effect for AutoRenewal, so require them
	// explicitly instead of sending a status change that cannot be applied.
	if update {
		if err := checkGatewayRenewalCompanionInResourceData(d); err != nil {
			return errs.WrapError(err)
		}
		// An unresolved (empty) status is rejected here as well, matching the
		// create guard: BssOpenApi requires RenewalStatus on SetRenewal whenever
		// a period changes, so sending the request would only fail with
		// MissingParameter after the earlier writes of this update are done.
		renewalStatus, _ := d.Get("renewal_status").(string)
		if err := checkGatewayRenewalPeriodStatus(renewalStatus, d.HasChange("renew_period"), d.HasChange("renewal_period_unit")); err != nil {
			return errs.WrapError(err)
		}
	}

	var response map[string]interface{}
	request["ProductCode"] = "apigateway"
	request["SubscriptionType"] = "Subscription"
	if time.Until(updateDeadline) <= 0 {
		return errs.WrapError(context.DeadlineExceeded)
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), updateDeadline)
	defer cancel()
	// lastSetRenewalErr records the business error of the latest SetRenewal
	// attempt. When the create-tail window runs to the operation deadline, the
	// retry machinery reports the exhausted budget as a bare context deadline
	// error and the business refusal that actually stopped the write would be
	// lost; surfacing the last business error keeps the diagnosis in the
	// provider error. helper.RetryWithPolicy runs the
	// attempt closure in its own goroutine and abandons it at the budget
	// deadline, so an abandoned attempt may still be writing the shared
	// variable after the retry call returns; the write is guarded by a mutex
	// the same way the lookup's instance-absent flag is.
	var lastSetRenewalErr error
	var setRenewalErrMutex sync.Mutex
	setLastSetRenewalErr := func(v error) {
		setRenewalErrMutex.Lock()
		defer setRenewalErrMutex.Unlock()
		lastSetRenewalErr = v
	}
	readLastSetRenewalErr := func() error {
		setRenewalErrMutex.Lock()
		defer setRenewalErrMutex.Unlock()
		return lastSetRenewalErr
	}
	response, err = gatewayRenewalBssRetry(ctx, time.Until(updateDeadline), client.IsInternationalAccount(), gatewayRenewalWritePolicy(terminalRetryUntil), func(ctx context.Context, endpoint string) (map[string]interface{}, error) {
		response, postErr := post(ctx, endpoint, request)
		setLastSetRenewalErr(postErr)
		return response, postErr
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if lastErr := readLastSetRenewalErr(); errors.Is(err, context.DeadlineExceeded) && lastErr != nil && !errors.Is(lastErr, context.DeadlineExceeded) {
			err = lastErr
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	// BssOpenApi may keep returning the previous renewal settings for a while
	// after a successful SetRenewal, so wait until the requested values are
	// visible instead of persisting a stale state.
	expected := map[string]interface{}{}
	if v, ok := request["RenewalStatus"]; ok {
		expected["RenewalStatus"] = v
	}
	if v, ok := request["RenewalPeriod"]; ok {
		expected["RenewalPeriod"] = v
	}
	if v, ok := request["RenewalPeriodUnit"]; ok {
		expected["RenewalPeriodUnit"] = v
	}
	convergeErr := waitForGatewayRenewalConvergence(d.Id(), expected, time.Until(updateDeadline), wait, func() (map[string]interface{}, error) {
		return query(apigServiceV2, d.Id())
	})
	if convergeErr != nil {
		return errs.WrapError(convergeErr)
	}
	return nil
}

func resourceGatewayDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	enableDelete := false
	if v, ok := d.GetOkExists("payment_type"); ok {
		if helper.InArray(fmt.Sprint(v), []string{"PayAsYouGo"}) {
			enableDelete = true
		}
	}
	if enableDelete {
		gatewayId := d.Id()
		action := fmt.Sprintf("/v1/gateways/%s", gatewayId)
		var request map[string]interface{}
		var response map[string]interface{}
		query := make(map[string]*string)
		var err error
		request = make(map[string]interface{})

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
			response, err = client.RoaDelete("APIG", "2024-03-27", action, query, nil, nil, true)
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
			if errs.IsExpectedErrors(err, []string{"NotFound.GatewayNotFound", "Conflict.GatewayIsDeleted"}) || errs.NotFoundError(err) {
				return nil
			}
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		apigServiceV2 := NewService(client)
		stateConf := helper.BuildStateConf([]string{}, []string{""}, d.Timeout(schema.TimeoutDelete), 30*time.Second, apigServiceV2.ApigGatewayStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}
	return nil
}

func convertApigGatewaydatachargeTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "POSTPAY":
		return "PayAsYouGo"
	case "PREPAY":
		return "Subscription"
	}
	return source
}

func convertApigGatewaychargeTypeRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "Subscription":
		return "PREPAY"
	case "PayAsYouGo":
		return "POSTPAY"
	}
	return source
}
