package alb

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	util "github.com/alibabacloud-go/tea-utils/service"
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

func ResourceLoadBalancer() *schema.Resource {
	loadBalancer := &schema.Resource{
		Create:        resourceLoadBalancerCreate,
		Read:          resourceLoadBalancerRead,
		Update:        resourceLoadBalancerUpdate,
		Delete:        resourceLoadBalancerDelete,
		CustomizeDiff: resourceLoadBalancerCustomizeDiff,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			// lintignore: S018
			"access_log_config": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"log_store": {
							Optional: true,
							Type:     schema.TypeString,
							Computed: true,
						},
						"log_project": {
							Optional: true,
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"address_allocated_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"Fixed", "Dynamic"}, false),
			},
			"address_ip_version": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"address_type": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validators.StringInSlice([]string{"Internet", "Intranet"}, false),
			},
			// Computed reflects a bandwidth package attached independently through
			// alicloud_alb_load_balancer_common_bandwidth_package_attachment. Removing
			// this argument keeps the existing binding; destroy the attachment resource
			// to detach the bandwidth package.
			"bandwidth_package_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"deletion_protection_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"enabled_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"dns_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"ipv6_address_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"load_balancer_billing_config": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"pay_type": {
							Type:         schema.TypeString,
							Required:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo"}, false),
						},
					},
				},
			},
			"load_balancer_edition": {
				Type:     schema.TypeString,
				Required: true,
			},
			"load_balancer_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"modification_protection_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"reason": {
							Type:             schema.TypeString,
							Optional:         true,
							DiffSuppressFunc: modificationProtectionConfigDiffSuppressFunc,
						},
					},
				},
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
			// Request-only modifier for UpdateLoadBalancerZones and
			// UpdateLoadBalancerAddressTypeConfig; the query API does not return it.
			"retain_resource_type": {
				Type:     schema.TypeSet,
				Optional: true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validators.StringInSlice([]string{"eip"}, false),
				},
			},
			// Computed reflects the security groups bound to the instance, including
			// bindings created independently through
			// alicloud_alb_load_balancer_security_group_attachment. Changing this
			// argument forces a new ALB instance, except that a non-empty
			// configuration that is a strict subset of the current state is
			// rejected at plan time; removing it keeps the current bindings. To
			// bind or detach security groups without replacing the instance, use
			// the attachment resource instead of this argument.
			"security_group_ids": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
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
			"zone_mappings": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"intranet_address": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"zone_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"address": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"vswitch_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"allocation_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"eip_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"load_balancer_addresses": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"ipv6_local_addresses": {
										Type:     schema.TypeList,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"intranet_address": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"intranet_address_hc_status": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"address": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"ipv4_local_addresses": {
										Type:     schema.TypeList,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"allocation_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"ipv6_address_hc_status": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"eip_type": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"ipv6_address": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"ipv6_address": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"deletion_protection_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
		},
	}
	zoneMappingsSchema := loadBalancer.Schema["zone_mappings"]
	zoneMappingsSchema.Set = loadBalancerZoneMappingsHash()
	return loadBalancer
}

// The Optional+Computed subfields (eip_type, allocation_id, intranet_address)
// are intentionally excluded from the set hash to avoid R3.10 drift between
// omitted configuration and response-backfilled state. CustomizeDiff compares
// the effective fingerprint so explicit changes to those subfields still reach
// Update.
func loadBalancerZoneMappingsHash() schema.SchemaSetFunc {
	return func(v interface{}) int {
		zoneMapping, ok := v.(map[string]interface{})
		if !ok {
			return schema.HashString(v)
		}
		return schema.HashString(loadBalancerMappingString(zoneMapping["zone_id"]) + "\x00" + loadBalancerMappingString(zoneMapping["vswitch_id"]))
	}
}

func loadBalancerMappingString(value interface{}) string {
	if value == nil {
		return ""
	}
	if v, ok := value.(string); ok {
		return v
	}
	return fmt.Sprint(value)
}

// The ALB API treats an omitted zone EipType as the documented default "Common".
// Normalizing that default in the marker keeps an Intranet ALB (whose response
// omits EipType) in sync with an explicit eip_type = "Common" configuration
// without inventing values in Read.
func loadBalancerZoneMappingsMarker(zoneMappings []map[string]interface{}) string {
	entries := make([]string, 0, len(zoneMappings))
	for _, zoneMapping := range zoneMappings {
		eipType := loadBalancerMappingString(zoneMapping["eip_type"])
		if eipType == "Common" {
			eipType = ""
		}
		entries = append(entries, strings.Join([]string{
			loadBalancerMappingString(zoneMapping["zone_id"]),
			loadBalancerMappingString(zoneMapping["vswitch_id"]),
			eipType,
			loadBalancerMappingString(zoneMapping["allocation_id"]),
			loadBalancerMappingString(zoneMapping["intranet_address"]),
		}, "\x00"))
	}
	sort.Strings(entries)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(entries, "\x01"))))
}

func loadBalancerZoneMappingsFromSet(set *schema.Set) []map[string]interface{} {
	zoneMappings := make([]map[string]interface{}, 0)
	if set == nil {
		return zoneMappings
	}
	for _, item := range set.List() {
		if zoneMapping, ok := item.(map[string]interface{}); ok {
			zoneMappings = append(zoneMappings, zoneMapping)
		}
	}
	return zoneMappings
}

// loadBalancerZoneMappingsFromValue extracts a wholly known zone_mappings
// collection from a raw resource value. The bool result reports whether the
// collection was available and fully known.
func loadBalancerZoneMappingsFromValue(raw cty.Value, priorState *schema.Set) ([]map[string]interface{}, bool, error) {
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute("zone_mappings") {
		return nil, false, nil
	}
	rawZones := raw.GetAttr("zone_mappings")
	if !rawZones.IsKnown() || rawZones.IsNull() || !rawZones.CanIterateElements() {
		return nil, false, nil
	}
	zoneMappings, unknown, err := loadBalancerZoneMappingsFromRawConfig(raw, priorState)
	if err != nil || unknown {
		return nil, false, err
	}
	return zoneMappings, true, nil
}

// security_group_ids is Optional+Computed+ForceNew. When the prior state holds
// bindings that the configuration does not declare (for example security groups
// attached independently through
// alicloud_alb_load_balancer_security_group_attachment), planning a smaller
// configured set would silently schedule a destructive replacement. Stop the
// plan with an explicit message instead.
func loadBalancerSecurityGroupIdsCustomizeDiff(d *schema.ResourceDiff) error {
	if d.Id() == "" {
		return nil
	}
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("security_group_ids") {
		return nil
	}
	configuredRaw := rawConfig.GetAttr("security_group_ids")
	if configuredRaw.IsNull() || !configuredRaw.IsWhollyKnown() {
		return nil
	}
	configured := make(map[string]bool)
	for it := configuredRaw.ElementIterator(); it.Next(); {
		value, _ := it.Element()
		if value.Type() == cty.String && !value.IsNull() {
			configured[value.AsString()] = true
		}
	}
	if len(configured) == 0 {
		return nil
	}
	oldValue, _ := d.GetChange("security_group_ids")
	oldSet, ok := oldValue.(*schema.Set)
	if !ok || oldSet == nil {
		return nil
	}
	current := make(map[string]bool, oldSet.Len())
	for _, item := range oldSet.List() {
		if id, ok := item.(string); ok && id != "" {
			current[id] = true
		}
	}
	extra := make([]string, 0)
	for id := range current {
		if !configured[id] {
			extra = append(extra, id)
		}
	}
	if len(extra) == 0 {
		return nil
	}
	for id := range configured {
		if !current[id] {
			return nil
		}
	}
	sort.Strings(extra)
	return fmt.Errorf("security_group_ids controls the complete security group set when configured: the current state contains security groups not declared in the configuration (%s), such as bindings added by alicloud_alb_load_balancer_security_group_attachment; include all bound security groups in security_group_ids, manage security groups with alicloud_alb_load_balancer_security_group_attachment instead of this argument, or set security_group_ids = [] to replace the instance without inline security groups", strings.Join(extra, ", "))
}

func resourceLoadBalancerCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if err := loadBalancerSecurityGroupIdsCustomizeDiff(d); err != nil {
		return err
	}
	rawConfig := d.GetRawConfig()
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("zone_mappings") {
		return nil
	}
	rawZones := rawConfig.GetAttr("zone_mappings")
	if rawZones.IsNull() || (rawZones.IsWhollyKnown() && rawZones.LengthInt() == 0) {
		if d.Id() == "" {
			return fmt.Errorf("zone_mappings is required")
		}
		// zone_mappings is Optional+Computed; existing or imported resources
		// keep their state values when the block is omitted from configuration.
		// Terraform represents an omitted nested block as a known empty set
		// rather than null, so both shapes take this path.
		return nil
	}
	if d.Id() == "" {
		return nil
	}
	oldValue, _ := d.GetChange("zone_mappings")
	var priorState *schema.Set
	if set, ok := oldValue.(*schema.Set); ok {
		priorState = set
	}
	priorZoneMappings := loadBalancerZoneMappingsFromSet(priorState)
	// The proposed new state already incorporates lifecycle.ignore_changes. If
	// it matches the prior state, the plan excluded any zone change and we must
	// not force one back into the diff.
	if plannedZoneMappings, planned, err := loadBalancerZoneMappingsFromValue(d.GetRawPlan(), priorState); err != nil {
		return err
	} else if planned && loadBalancerZoneMappingsMarker(plannedZoneMappings) == loadBalancerZoneMappingsMarker(priorZoneMappings) {
		return nil
	}
	desiredZoneMappings, unknown, err := loadBalancerZoneMappingsFromRawConfig(rawConfig, priorState)
	if err != nil {
		return err
	}
	if unknown {
		return d.SetNewComputed("zone_mappings")
	}
	if loadBalancerZoneMappingsMarker(desiredZoneMappings) != loadBalancerZoneMappingsMarker(priorZoneMappings) {
		return d.SetNewComputed("zone_mappings")
	}
	return nil
}

func loadBalancerZoneMappingsUpdate(rawPlan cty.Value, rawConfig cty.Value, priorState *schema.Set) ([]map[string]interface{}, bool, error) {
	priorZoneMappings := loadBalancerZoneMappingsFromSet(priorState)
	// The planned state reflects the change Terraform actually accepted. When
	// lifecycle.ignore_changes excluded zone_mappings, planned equals prior and
	// no UpdateLoadBalancerZones request may be sent.
	if plannedZoneMappings, planned, err := loadBalancerZoneMappingsFromValue(rawPlan, priorState); err != nil {
		return nil, false, err
	} else if planned {
		if loadBalancerZoneMappingsMarker(plannedZoneMappings) == loadBalancerZoneMappingsMarker(priorZoneMappings) {
			return nil, false, nil
		}
		return plannedZoneMappings, true, nil
	}
	// Planned zone_mappings is unknown when CustomizeDiff forces the set into
	// the plan for an accepted change; use the configured values then.
	if rawConfig == cty.NilVal || rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("zone_mappings") {
		return nil, false, nil
	}
	rawZones := rawConfig.GetAttr("zone_mappings")
	if rawZones.IsNull() || (rawZones.IsWhollyKnown() && rawZones.LengthInt() == 0) {
		return nil, false, nil
	}
	desiredZoneMappings, unknown, err := loadBalancerZoneMappingsFromRawConfig(rawConfig, priorState)
	if err != nil {
		return nil, false, err
	}
	if unknown {
		return nil, false, fmt.Errorf("zone_mappings configuration is not known during update")
	}
	return desiredZoneMappings, loadBalancerZoneMappingsMarker(desiredZoneMappings) != loadBalancerZoneMappingsMarker(priorZoneMappings), nil
}

func loadBalancerZoneMappingsFromRawConfig(rawConfig cty.Value, priorState *schema.Set) ([]map[string]interface{}, bool, error) {
	if rawConfig.IsNull() || !rawConfig.IsKnown() || !rawConfig.Type().IsObjectType() || !rawConfig.Type().HasAttribute("zone_mappings") {
		return nil, false, nil
	}
	rawZones := rawConfig.GetAttr("zone_mappings")
	if !rawZones.IsKnown() {
		return nil, true, nil
	}
	if rawZones.IsNull() || !rawZones.CanIterateElements() {
		return nil, false, nil
	}
	priorByZone := make(map[string]map[string]interface{})
	if priorState != nil {
		for _, item := range priorState.List() {
			priorMapping, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			zoneID := loadBalancerMappingString(priorMapping["zone_id"])
			if zoneID != "" {
				priorByZone[zoneID] = priorMapping
			}
		}
	}
	desired := make([]map[string]interface{}, 0)
	for it := rawZones.ElementIterator(); it.Next(); {
		_, element := it.Element()
		if !element.IsKnown() {
			return nil, true, nil
		}
		if element.IsNull() {
			continue
		}
		if !element.Type().IsObjectType() {
			return nil, false, fmt.Errorf("unexpected zone_mappings configuration type %s", element.Type().FriendlyName())
		}
		zoneIDValue := element.GetAttr("zone_id")
		vSwitchIDValue := element.GetAttr("vswitch_id")
		if !zoneIDValue.IsKnown() || !vSwitchIDValue.IsKnown() {
			return nil, true, nil
		}
		if zoneIDValue.IsNull() || vSwitchIDValue.IsNull() || zoneIDValue.Type() != cty.String || vSwitchIDValue.Type() != cty.String {
			return nil, false, fmt.Errorf("zone_mappings elements require string zone_id and vswitch_id")
		}
		zoneID := zoneIDValue.AsString()
		vSwitchID := vSwitchIDValue.AsString()
		mapping := map[string]interface{}{
			"zone_id":    zoneID,
			"vswitch_id": vSwitchID,
		}
		priorMapping := priorByZone[zoneID]
		if priorMapping != nil && loadBalancerMappingString(priorMapping["vswitch_id"]) != vSwitchID {
			// A new vSwitch inside the same zone is a different element; omitted
			// optional fields must not inherit the old vSwitch's addresses.
			priorMapping = nil
		}
		for _, field := range []string{"eip_type", "allocation_id", "intranet_address"} {
			value := element.GetAttr(field)
			if !value.IsKnown() {
				return nil, true, nil
			}
			if value.IsNull() {
				if priorMapping != nil {
					mapping[field] = loadBalancerMappingString(priorMapping[field])
				} else {
					mapping[field] = ""
				}
				continue
			}
			if value.Type() != cty.String {
				return nil, false, fmt.Errorf("zone_mappings.%s must be a string", field)
			}
			mapping[field] = value.AsString()
		}
		desired = append(desired, mapping)
	}
	return desired, false, nil
}

func resourceLoadBalancerCreate(d *schema.ResourceData, meta interface{}) error {
	// Tainted destroy/create skips CustomizeDiff, so creation must enforce the
	// zone_mappings requirement before any request is built. Collect all local
	// input failures before touching the client so callers get every field error.
	var validationErrs []string
	zoneMappings, _ := d.Get("zone_mappings").(*schema.Set)
	if zoneMappings == nil || zoneMappings.Len() == 0 {
		validationErrs = append(validationErrs, "zone_mappings is required")
	}

	// bandwidth_package_id is Optional+Computed, so the planned value can carry a
	// bandwidth package attached independently. Only send it inline when the user
	// configured it.
	rawBandwidthPackageId, diags := d.GetRawConfigAt(cty.GetAttrPath("bandwidth_package_id"))
	if diags.HasError() {
		validationErrs = append(validationErrs, fmt.Sprintf("error retrieving bandwidth_package_id from configuration: %s", diags[0].Summary))
	} else if !rawBandwidthPackageId.IsKnown() {
		validationErrs = append(validationErrs, "bandwidth_package_id is still unknown at apply time and cannot be attached inline; remove the unresolved reference or attach the package with alicloud_alb_load_balancer_common_bandwidth_package_attachment after creation")
	}

	// security_group_ids is Optional+Computed, so the planned value can carry
	// security groups read back from the instance. Only send it inline when
	// the user configured it.
	rawSecurityGroupIds, diags := d.GetRawConfigAt(cty.GetAttrPath("security_group_ids"))
	if diags.HasError() {
		validationErrs = append(validationErrs, fmt.Sprintf("error retrieving security_group_ids from configuration: %s", diags[0].Summary))
	} else if !rawSecurityGroupIds.IsWhollyKnown() {
		validationErrs = append(validationErrs, "security_group_ids is still unknown at apply time and cannot be attached inline; remove the unresolved reference or bind the security group with alicloud_alb_load_balancer_security_group_attachment after creation")
	}
	if len(validationErrs) > 0 {
		return errs.WrapError(fmt.Errorf("%s", strings.Join(validationErrs, "; ")))
	}

	client := meta.(*client.AliyunClient)

	action := "CreateLoadBalancer"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["ClientToken"] = helper.BuildClientToken(action)

	if v, ok := d.GetOkExists("deletion_protection_enabled"); ok {
		request["DeletionProtectionEnabled"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request["Tags"] = tagsMap
	}

	zoneMappingsMapsArray := make([]interface{}, 0)
	for _, dataLoop1 := range zoneMappings.List() {
		dataLoop1Tmp := dataLoop1.(map[string]interface{})
		dataLoop1Map := make(map[string]interface{})
		dataLoop1Map["ZoneId"] = dataLoop1Tmp["zone_id"]
		dataLoop1Map["AllocationId"] = dataLoop1Tmp["allocation_id"]
		dataLoop1Map["EipType"] = dataLoop1Tmp["eip_type"]
		dataLoop1Map["VSwitchId"] = dataLoop1Tmp["vswitch_id"]
		dataLoop1Map["IntranetAddress"] = dataLoop1Tmp["intranet_address"]
		zoneMappingsMapsArray = append(zoneMappingsMapsArray, dataLoop1Map)
	}
	request["ZoneMappings"] = zoneMappingsMapsArray

	request["AddressType"] = d.Get("address_type")
	if v, ok := d.GetOk("load_balancer_name"); ok {
		request["LoadBalancerName"] = v
	}
	if v, ok := d.GetOk("address_ip_version"); ok {
		request["AddressIpVersion"] = v
	}
	request["LoadBalancerEdition"] = d.Get("load_balancer_edition")
	objectDataLocalMap := make(map[string]interface{})

	if v := d.Get("modification_protection_config"); !helper.IsNil(v) {
		status1, _ := jsonpath.Get("$[0].status", v)
		if status1 != nil && status1 != "" {
			objectDataLocalMap["Status"] = status1
		}
		reason1, _ := jsonpath.Get("$[0].reason", v)
		if reason1 != nil && reason1 != "" {
			objectDataLocalMap["Reason"] = reason1
		}

		request["ModificationProtectionConfig"] = objectDataLocalMap
	}

	objectDataLocalMap1 := make(map[string]interface{})

	if !rawBandwidthPackageId.IsNull() {
		if v := rawBandwidthPackageId.AsString(); v != "" {
			objectDataLocalMap1["BandwidthPackageId"] = v
		}
	}

	if v, ok := d.GetOk("load_balancer_billing_config"); ok {
		payType1, _ := jsonpath.Get("$[0].pay_type", v)
		if payType1 != nil && payType1 != "" {
			objectDataLocalMap1["PayType"] = convertAlbLoadBalancerBillingConfigPayTypeRequest(payType1)
		}
	}

	request["LoadBalancerBillingConfig"] = objectDataLocalMap1

	if v, ok := d.GetOk("address_allocated_mode"); ok {
		request["AddressAllocatedMode"] = v
	}
	request["VpcId"] = d.Get("vpc_id")
	if !rawSecurityGroupIds.IsNull() {
		if v, ok := d.GetOk("security_group_ids"); ok {
			securityGroupIdsMapsArray := make([]interface{}, 0)
			for _, securityGroupId := range v.(*schema.Set).List() {
				securityGroupIdsMapsArray = append(securityGroupIdsMapsArray, map[string]interface{}{
					"SecurityGroupId": securityGroupId,
				})
			}
			if len(securityGroupIdsMapsArray) > 0 {
				request["SecurityGroupIds"] = securityGroupIdsMapsArray
			}
		}
	}
	if v, ok := d.GetOk("deletion_protection_config"); ok {
		jsonPathResult7, err := jsonpath.Get("$[0].enabled", v)
		if err == nil && jsonPathResult7 != "" {
			request["DeletionProtectionEnabled"] = jsonPathResult7
		}
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"SystemBusy", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_alb_load_balancer", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["LoadBalancerId"]))

	albServiceV2 := AlbServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{"CreateFailed"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceLoadBalancerUpdate(d, meta)
}

func resourceLoadBalancerRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	albServiceV2 := AlbServiceV2{client}

	objectRaw, err := albServiceV2.DescribeAlbLoadBalancer(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_alb_load_balancer DescribeAlbLoadBalancer Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("address_allocated_mode", objectRaw["AddressAllocatedMode"])
	d.Set("address_ip_version", convertAlbLoadBalancerAddressIpVersionResponse(objectRaw["AddressIpVersion"]))
	d.Set("address_type", objectRaw["AddressType"])
	d.Set("bandwidth_package_id", objectRaw["BandwidthPackageId"])
	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("dns_name", objectRaw["DNSName"])
	d.Set("ipv6_address_type", objectRaw["Ipv6AddressType"])
	d.Set("load_balancer_edition", objectRaw["LoadBalancerEdition"])
	d.Set("load_balancer_name", objectRaw["LoadBalancerName"])
	d.Set("region_id", convertAlbLoadBalancerRegionIdResponse(objectRaw["RegionId"]))
	d.Set("resource_group_id", objectRaw["ResourceGroupId"])
	d.Set("status", objectRaw["LoadBalancerStatus"])
	d.Set("vpc_id", objectRaw["VpcId"])

	accessLogConfigMaps := make([]map[string]interface{}, 0)
	accessLogConfigMap := make(map[string]interface{})
	accessLogConfigRaw := make(map[string]interface{})
	if objectRaw["AccessLogConfig"] != nil {
		accessLogConfigRaw = objectRaw["AccessLogConfig"].(map[string]interface{})
	}
	if len(accessLogConfigRaw) > 0 {
		accessLogConfigMap["log_project"] = accessLogConfigRaw["LogProject"]
		accessLogConfigMap["log_store"] = accessLogConfigRaw["LogStore"]

		accessLogConfigMaps = append(accessLogConfigMaps, accessLogConfigMap)
	}
	if err := d.Set("access_log_config", accessLogConfigMaps); err != nil {
		return err
	}
	deletionProtectionConfigMaps := make([]map[string]interface{}, 0)
	deletionProtectionConfigMap := make(map[string]interface{})
	deletionProtectionConfigRaw := make(map[string]interface{})
	if objectRaw["DeletionProtectionConfig"] != nil {
		deletionProtectionConfigRaw = objectRaw["DeletionProtectionConfig"].(map[string]interface{})
	}
	if len(deletionProtectionConfigRaw) > 0 {
		d.Set("deletion_protection_enabled", deletionProtectionConfigRaw["Enabled"])
		deletionProtectionConfigMap["enabled"] = deletionProtectionConfigRaw["Enabled"]
		deletionProtectionConfigMap["enabled_time"] = deletionProtectionConfigRaw["EnabledTime"]

		deletionProtectionConfigMaps = append(deletionProtectionConfigMaps, deletionProtectionConfigMap)
	}
	if err := d.Set("deletion_protection_config", deletionProtectionConfigMaps); err != nil {
		return err
	}
	loadBalancerBillingConfigMaps := make([]map[string]interface{}, 0)
	loadBalancerBillingConfigMap := make(map[string]interface{})
	loadBalancerBillingConfigRaw := make(map[string]interface{})
	if objectRaw["LoadBalancerBillingConfig"] != nil {
		loadBalancerBillingConfigRaw = objectRaw["LoadBalancerBillingConfig"].(map[string]interface{})
	}
	if len(loadBalancerBillingConfigRaw) > 0 {
		loadBalancerBillingConfigMap["pay_type"] = convertAlbLoadBalancerLoadBalancerBillingConfigPayTypeResponse(loadBalancerBillingConfigRaw["PayType"])

		loadBalancerBillingConfigMaps = append(loadBalancerBillingConfigMaps, loadBalancerBillingConfigMap)
	}
	if err := d.Set("load_balancer_billing_config", loadBalancerBillingConfigMaps); err != nil {
		return err
	}
	modificationProtectionConfigMaps := make([]map[string]interface{}, 0)
	modificationProtectionConfigMap := make(map[string]interface{})
	modificationProtectionConfigRaw := make(map[string]interface{})
	if objectRaw["ModificationProtectionConfig"] != nil {
		modificationProtectionConfigRaw = objectRaw["ModificationProtectionConfig"].(map[string]interface{})
	}
	if len(modificationProtectionConfigRaw) > 0 {
		modificationProtectionConfigMap["reason"] = modificationProtectionConfigRaw["Reason"]
		modificationProtectionConfigMap["status"] = modificationProtectionConfigRaw["Status"]

		modificationProtectionConfigMaps = append(modificationProtectionConfigMaps, modificationProtectionConfigMap)
	}
	if err := d.Set("modification_protection_config", modificationProtectionConfigMaps); err != nil {
		return err
	}
	tagsMaps := objectRaw["Tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))
	zoneMappingsRaw := objectRaw["ZoneMappings"]
	zoneMappingsMaps := make([]map[string]interface{}, 0)
	if zoneMappingsRaw != nil {
		for _, zoneMappingsChildRaw := range zoneMappingsRaw.([]interface{}) {
			zoneMappingsChildRaw := zoneMappingsChildRaw.(map[string]interface{})
			zoneMappingsMaps = append(zoneMappingsMaps, loadBalancerZoneMappingFromRaw(zoneMappingsChildRaw))
		}
	}
	if err := d.Set("zone_mappings", zoneMappingsMaps); err != nil {
		return err
	}
	securityGroupIds := make([]interface{}, 0)
	if securityGroupIdsRaw, ok := objectRaw["SecurityGroupIds"]; ok && securityGroupIdsRaw != nil {
		ids, ok := securityGroupIdsRaw.([]interface{})
		if !ok {
			return errs.WrapErrorf(fmt.Errorf("unexpected SecurityGroupIds type %T in GetLoadBalancerAttribute response", securityGroupIdsRaw), errs.IdMsg, d.Id())
		}
		securityGroupIds = ids
	}
	if err := d.Set("security_group_ids", securityGroupIds); err != nil {
		return err
	}

	return nil
}

func loadBalancerZoneMappingFromRaw(zoneMappingsChildRaw map[string]interface{}) map[string]interface{} {
	zoneMappingsMap := make(map[string]interface{})
	zoneMappingsMap["vswitch_id"] = zoneMappingsChildRaw["VSwitchId"]
	zoneMappingsMap["zone_id"] = zoneMappingsChildRaw["ZoneId"]

	loadBalancerAddressesChildRawArrayObj, _ := jsonpath.Get("$.LoadBalancerAddresses[*]", zoneMappingsChildRaw)
	loadBalancerAddressesChildRawArray := make([]interface{}, 0)
	if loadBalancerAddressesChildRawArrayObj != nil {
		loadBalancerAddressesChildRawArray = loadBalancerAddressesChildRawArrayObj.([]interface{})
	}
	loadBalancerAddressesChildRaw := make(map[string]interface{})
	if len(loadBalancerAddressesChildRawArray) > 0 {
		loadBalancerAddressesChildRaw = loadBalancerAddressesChildRawArray[0].(map[string]interface{})
	}

	// The GetLoadBalancerAttribute response exposes EipType only on each
	// LoadBalancerAddresses element; the zone-level parent value comes from
	// the first address in the response.
	parentEipType, _ := loadBalancerAddressesChildRaw["EipType"].(string)
	zoneMappingsMap["address"] = loadBalancerAddressesChildRaw["Address"]
	zoneMappingsMap["allocation_id"] = loadBalancerAddressesChildRaw["AllocationId"]
	zoneMappingsMap["eip_type"] = parentEipType
	zoneMappingsMap["intranet_address"] = loadBalancerAddressesChildRaw["IntranetAddress"]
	zoneMappingsMap["ipv6_address"] = loadBalancerAddressesChildRaw["Ipv6Address"]

	loadBalancerAddressesRaw := zoneMappingsChildRaw["LoadBalancerAddresses"]
	loadBalancerAddressesMaps := make([]map[string]interface{}, 0)
	if loadBalancerAddressesRaw != nil {
		for _, loadBalancerAddressesChildRaw := range loadBalancerAddressesRaw.([]interface{}) {
			loadBalancerAddressesMap := make(map[string]interface{})
			loadBalancerAddressesChildRaw := loadBalancerAddressesChildRaw.(map[string]interface{})
			// Each address keeps its own response EipType; zone-level EipType
			// must not overwrite per-address values.
			addressEipType, _ := loadBalancerAddressesChildRaw["EipType"].(string)
			loadBalancerAddressesMap["address"] = loadBalancerAddressesChildRaw["Address"]
			loadBalancerAddressesMap["allocation_id"] = loadBalancerAddressesChildRaw["AllocationId"]
			loadBalancerAddressesMap["eip_type"] = addressEipType
			loadBalancerAddressesMap["intranet_address"] = loadBalancerAddressesChildRaw["IntranetAddress"]
			loadBalancerAddressesMap["intranet_address_hc_status"] = loadBalancerAddressesChildRaw["IntranetAddressHcStatus"]
			loadBalancerAddressesMap["ipv6_address"] = loadBalancerAddressesChildRaw["Ipv6Address"]
			loadBalancerAddressesMap["ipv6_address_hc_status"] = loadBalancerAddressesChildRaw["Ipv6AddressHcStatus"]

			ipv4LocalAddressesRaw := make([]interface{}, 0)
			if loadBalancerAddressesChildRaw["Ipv4LocalAddresses"] != nil {
				ipv4LocalAddressesRaw = loadBalancerAddressesChildRaw["Ipv4LocalAddresses"].([]interface{})
			}

			loadBalancerAddressesMap["ipv4_local_addresses"] = ipv4LocalAddressesRaw
			ipv6LocalAddressesRaw := make([]interface{}, 0)
			if loadBalancerAddressesChildRaw["Ipv6LocalAddresses"] != nil {
				ipv6LocalAddressesRaw = loadBalancerAddressesChildRaw["Ipv6LocalAddresses"].([]interface{})
			}

			loadBalancerAddressesMap["ipv6_local_addresses"] = ipv6LocalAddressesRaw
			loadBalancerAddressesMaps = append(loadBalancerAddressesMaps, loadBalancerAddressesMap)
		}
	}
	zoneMappingsMap["load_balancer_addresses"] = loadBalancerAddressesMaps
	return zoneMappingsMap
}

func resourceLoadBalancerUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false
	d.Partial(true)

	if !d.IsNewResource() && d.HasChanges("deletion_protection_config.0.enabled", "deletion_protection_enabled") {
		albServiceV2 := AlbServiceV2{client}
		object, err := albServiceV2.DescribeAlbLoadBalancer(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		target := d.Get("deletion_protection_config.0.enabled").(bool)
		if d.HasChange("deletion_protection_enabled") {
			target = d.Get("deletion_protection_enabled").(bool)
		}

		currentValue, err := jsonpath.Get("$.DeletionProtectionConfig.Enabled", object)
		if currentValue != nil && currentValue.(bool) != target {
			if target == false {
				action := "DisableDeletionProtection"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["ResourceId"] = d.Id()

				request["ClientToken"] = helper.BuildClientToken(action)

				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"SystemBusy", "IncorrectStatus.LoadBalancer", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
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
				albServiceV2 := AlbServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == true {
				action := "EnableDeletionProtection"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["ResourceId"] = d.Id()

				request["ClientToken"] = helper.BuildClientToken(action)

				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"SystemBusy", "IncorrectStatus.LoadBalancer", "IdempotenceProcessing", "undefined"}) || helper.NeedRetry(err) {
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
				albServiceV2 := AlbServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}
	if d.HasChange("ipv6_address_type") {
		albServiceV2 := AlbServiceV2{client}
		object, err := albServiceV2.DescribeAlbLoadBalancer(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		target := d.Get("ipv6_address_type").(string)
		if object["Ipv6AddressType"].(string) != target {
			if target == "Internet" {
				action := "EnableLoadBalancerIpv6Internet"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["LoadBalancerId"] = d.Id()

				request["ClientToken"] = helper.BuildClientToken(action)
				if v, ok := d.GetOkExists("dry_run"); ok {
					request["DryRun"] = v
				}

				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"IncorrectStatus.LoadBalancer"}) || helper.NeedRetry(err) {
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
				albServiceV2 := AlbServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Internet"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "Ipv6AddressType", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == "Intranet" {
				action := "DisableLoadBalancerIpv6Internet"
				request = make(map[string]interface{})
				query = make(map[string]interface{})
				request["LoadBalancerId"] = d.Id()

				request["ClientToken"] = helper.BuildClientToken(action)
				if v, ok := d.GetOkExists("dry_run"); ok {
					request["DryRun"] = v
				}

				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"IncorrectStatus.LoadBalancer"}) || helper.NeedRetry(err) {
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
				albServiceV2 := AlbServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"Intranet"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "Ipv6AddressType", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	var err error
	action := "UpdateLoadBalancerAttribute"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["LoadBalancerId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("modification_protection_config") {
		update = true
		objectDataLocalMap := make(map[string]interface{})

		if v := d.Get("modification_protection_config"); v != nil {
			status1, _ := jsonpath.Get("$[0].status", v)
			if status1 != nil && (d.HasChange("modification_protection_config.0.status") || status1 != "") {
				objectDataLocalMap["Status"] = status1
			}
			reason1, _ := jsonpath.Get("$[0].reason", v)
			if reason1 != nil && (d.HasChange("modification_protection_config.0.reason") || reason1 != "") {
				objectDataLocalMap["Reason"] = reason1
			}

			request["ModificationProtectionConfig"] = objectDataLocalMap
		}
	}

	if v, ok := d.GetOk("dry_run"); ok {
		request["DryRun"] = v
	}
	if !d.IsNewResource() && d.HasChange("load_balancer_name") {
		update = true
		request["LoadBalancerName"] = d.Get("load_balancer_name")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"SystemBusy", "IncorrectStatus.LoadBalancer", "ResourceNotFound.LoadBalancer", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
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
		albServiceV2 := AlbServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "UpdateLoadBalancerEdition"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["LoadBalancerId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if v, ok := d.GetOk("dry_run"); ok {
		request["DryRun"] = v
	}
	if !d.IsNewResource() && d.HasChange("load_balancer_edition") {
		update = true
	}
	request["LoadBalancerEdition"] = d.Get("load_balancer_edition")

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"SystemBusy", "IncorrectStatus.LoadBalancer", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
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
		albServiceV2 := AlbServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("load_balancer_edition"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerEdition", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "MoveResourceGroup"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["ResourceId"] = d.Id()

	if _, ok := d.GetOk("resource_group_id"); ok && !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	request["NewResourceGroupId"] = d.Get("resource_group_id")
	request["ResourceType"] = "loadbalancer"

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"IncorrectStatus.LoadBalancer", "undefined"}) || helper.NeedRetry(err) {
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
		albServiceV2 := AlbServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "UpdateLoadBalancerZones"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["LoadBalancerId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() {
		oldValue, _ := d.GetChange("zone_mappings")
		var priorState *schema.Set
		if set, ok := oldValue.(*schema.Set); ok {
			priorState = set
		}
		desiredZoneMappings, zoneMappingsChanged, zoneMappingsErr := loadBalancerZoneMappingsUpdate(d.GetRawPlan(), d.GetRawConfig(), priorState)
		if zoneMappingsErr != nil {
			return zoneMappingsErr
		}
		if zoneMappingsChanged {
			update = true
			zoneMappingsMapsArray := make([]interface{}, 0, len(desiredZoneMappings))
			for _, dataLoopTmp := range desiredZoneMappings {
				dataLoopMap := make(map[string]interface{})
				dataLoopMap["ZoneId"] = dataLoopTmp["zone_id"]
				dataLoopMap["IntranetAddress"] = dataLoopTmp["intranet_address"]
				dataLoopMap["AllocationId"] = dataLoopTmp["allocation_id"]
				dataLoopMap["EipType"] = dataLoopTmp["eip_type"]
				dataLoopMap["VSwitchId"] = dataLoopTmp["vswitch_id"]
				zoneMappingsMapsArray = append(zoneMappingsMapsArray, dataLoopMap)
			}
			request["ZoneMappings"] = zoneMappingsMapsArray
		}
	}

	if update {
		if v, ok := d.GetOk("retain_resource_type"); ok {
			request["RetainResourceType"] = convert.ExpandStringList(v.(*schema.Set).List())
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"IncorrectStatus.LoadBalancer"}) || helper.NeedRetry(err) {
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
		albServiceV2 := AlbServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	action = "UpdateLoadBalancerAddressTypeConfig"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["LoadBalancerId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)
	if !d.IsNewResource() && d.HasChange("address_type") {
		update = true
	}
	request["AddressType"] = d.Get("address_type")

	if update {
		if v, ok := d.GetOk("retain_resource_type"); ok {
			request["RetainResourceType"] = convert.ExpandStringList(v.(*schema.Set).List())
		}
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"IncorrectStatus.LoadBalancer"}) || helper.NeedRetry(err) {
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
		albServiceV2 := AlbServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("tags") {
		albServiceV2 := AlbServiceV2{client}
		if err := albServiceV2.SetResourceTags(d, "loadbalancer"); err != nil {
			return errs.WrapError(err)
		}
	}
	if d.HasChange("access_log_config") {
		oldAccessLogConfig, newAccessLogConfig := d.GetChange("access_log_config")
		removed := oldAccessLogConfig.(*schema.Set)
		added := newAccessLogConfig.(*schema.Set)

		if removed.Len() > 0 {
			request := map[string]interface{}{
				"ClientToken":    helper.BuildClientToken("DisableLoadBalancerAccessLog"),
				"LoadBalancerId": d.Id(),
			}

			if v, ok := d.GetOkExists("dry_run"); ok {
				request["DryRun"] = v
			}

			action := "DisableLoadBalancerAccessLog"

			runtime := util.RuntimeOptions{}
			runtime.SetAutoretry(true)
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"OperationDenied.AccessLogEnabled", "SystemBusy", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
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

			albServiceV2 := AlbServiceV2{client}
			stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		if added.Len() > 0 {
			request := map[string]interface{}{
				"ClientToken":    helper.BuildClientToken("EnableLoadBalancerAccessLog"),
				"LoadBalancerId": d.Id(),
			}

			if v, ok := d.GetOk("access_log_config"); ok {
				for _, accessLogConfigList := range v.(*schema.Set).List() {
					accessLogConfigArg := accessLogConfigList.(map[string]interface{})

					request["LogProject"] = accessLogConfigArg["log_project"]
					request["LogStore"] = accessLogConfigArg["log_store"]
				}
			}

			if v, ok := d.GetOkExists("dry_run"); ok {
				request["DryRun"] = v
			}

			action := "EnableLoadBalancerAccessLog"

			runtime := util.RuntimeOptions{}
			runtime.SetAutoretry(true)
			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
				response, err = client.RpcPost("Alb", "2020-06-16", action, nil, request, true)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"OperationDenied.AccessLogEnabled", "SystemBusy", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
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

			albServiceV2 := AlbServiceV2{client}
			stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, albServiceV2.AlbLoadBalancerStateRefreshFunc(d.Id(), "LoadBalancerStatus", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

	}

	d.Partial(false)
	return resourceLoadBalancerRead(d, meta)
}

func resourceLoadBalancerDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteLoadBalancer"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["LoadBalancerId"] = d.Id()

	request["ClientToken"] = helper.BuildClientToken(action)

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Alb", "2020-06-16", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"SystemBusy", "ResourceNotFound.LoadBalancer", "IdempotenceProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.LoadBalancer"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	albServiceV2 := AlbServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"[Succeeded]"}, d.Timeout(schema.TimeoutDelete), 5*time.Second, albServiceV2.DescribeAsyncAlbLoadBalancerStateRefreshFunc(d, response, "$.Jobs[*].Status", []string{}))
	if jobDetail, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id(), jobDetail)
	}

	return nil
}

func convertAlbLoadBalancerPaymentTypeResponse(source interface{}) interface{} {
	switch source {
	case "PostPay":
		return "PayAsYouGo"
	}
	return source
}

func convertAlbLoadBalancerBillingConfigPayTypeRequest(source interface{}) interface{} {
	switch source {
	case "PayAsYouGo":
		return "PostPay"
	}

	return source
}

func modificationProtectionConfigDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	if v, ok := d.GetOk("modification_protection_config"); ok {
		val := v.([]interface{})
		if len(val) > 2 {
			// modification_protection_config 为 Object 类型
			return true
		}
		for _, modificationProtectionConfigs := range val {
			modificationProtectionConfigArg := modificationProtectionConfigs.(map[string]interface{})
			return fmt.Sprint(modificationProtectionConfigArg["status"]) != "ConsoleProtection"
		}
	}
	return true
}

func convertAlbLoadBalancerAddressIpVersionResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "Ipv4":
		return "IPv4"
	}
	return source
}
func convertAlbLoadBalancerLoadBalancerBillingConfigPayTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "PostPay":
		return "PayAsYouGo"
	}
	return source
}
func convertAlbLoadBalancerRegionIdResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "cn-hangzhou-onebox-nebula":
		return "cn-hangzhou"
	}
	return source
}
func convertAlbLoadBalancerLoadBalancerBillingConfigPayTypeRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "PayAsYouGo":
		return "PostPay"
	}
	return source
}
