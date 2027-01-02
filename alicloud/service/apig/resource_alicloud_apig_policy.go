// Package apig. This file is generated automatically. Please do not modify it manually, thank you!
package apig

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourcePolicy() *schema.Resource {
	return &schema.Resource{
		Create: resourcePolicyCreate,
		Read:   resourcePolicyRead,
		Update: resourcePolicyUpdate,
		Delete: resourcePolicyDelete,
		Importer: &schema.ResourceImporter{
			State: resourcePolicyImportState,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		// Standalone mode carries the conditional-required rule of the v2 CRUD
		// family: the CreatePolicy and UpdatePolicy bodies always require name,
		// so a standalone configuration without a name — creating one or
		// removing the name from an existing one — is rejected at plan time
		// instead of letting apply send a request the service answers with
		// 400. Attach mode requires the name for the four security classes
		// whose CreateAndAttachPolicy body declares name required, and keeps
		// the v1 optional contract for every other class.
		//
		// The attach pair rule stays with RequiredWith: the schema validator
		// only inspects declared keys, so an omitted computed field does not
		// trigger it, while a configuration that declares one field without
		// the other is rejected at plan time. A list whose elements reference
		// resources the same apply creates is unknown at plan time and reads as
		// an empty list, so the pair and mode discrimination stays with the
		// schema's RequiredWith for known-value mismatches and with the
		// authoritative create-time guards once the values resolve.
		//
		// The name rule reads the raw configuration, not the merged diff:
		// the diff of a computed attribute falls back to the prior state, and
		// an imported or standalone policy carries backfilled attachment
		// values there even though the configuration declares none. A
		// policy_name, attach_resource_type or policy_class_name that waits on
		// the same apply is unknown and defers to the create and update
		// guards; the four security classes require policy_name in both the
		// standalone and the create-and-attach mode, so a known-empty name is
		// rejected as soon as policy_class_name is known.
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, v interface{}) error {
			return policyPlanValidation(diff.GetRawConfig())
		},
		Schema: map[string]*schema.Schema{
			"attach_resource_ids": {
				Type:             schema.TypeList,
				Optional:         true,
				Computed:         true,
				ForceNew:         true,
				Elem:             &schema.Schema{Type: schema.TypeString},
				RequiredWith:     []string{"attach_resource_type"},
				DiffSuppressFunc: policyAttachResourceIdsDiffSuppress,
			},
			"attach_resource_type": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ForceNew:         true,
				RequiredWith:     []string{"attach_resource_ids"},
				DiffSuppressFunc: policyAttachResourceTypeDiffSuppress,
			},
			// attach_declared_* record which scope fields the configuration
			// declared on the last create or update: the raw configuration is
			// only attached to the Read that runs inside an apply, so these
			// bookkeeping attributes carry the declaration into the plain plan
			// refreshes that have no configuration. The backfill treats only a
			// declared scope as binding; a value the state merely backfilled
			// follows a live mount that moved instead of pinning the stale
			// scope and forcing a replacement on every plan.
			"attach_declared_environment_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"attach_declared_gateway_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"attach_declared_resource_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			// attach_managed records the attachment ownership of this resource:
			// "managed" after a create or update wrote the policy through the
			// v1 create-and-attach family, "standalone" after a v2 create,
			// "imported" after an import. A state written before the marker
			// existed leaves it empty and is classified once from the recorded
			// attach pair, which the earlier provider filled from the
			// configuration alone. Only a managed policy may be deleted through
			// the joint DetachAndDeletePolicy, and only while its live mounts
			// stay inside the owned scope recorded below: the backfilled
			// attachment fields follow the remote state and never widen it.
			"attach_managed": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"attach_owned_environment_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"attach_owned_gateway_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"attach_owned_resource_ids": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"attach_owned_resource_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"environment_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"gateway_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"policy_class_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"policy_class_name": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"policy_config": {
				Type:             schema.TypeString,
				Required:         true,
				DiffSuppressFunc: policyConfigDiffSuppress,
			},
			"policy_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

// policyAttachMode reports whether the configuration declares the
// create-and-attach mode: a non-empty attach_resource_type and a non-empty
// attach_resource_ids must both be present. Omitting both creates a
// standalone policy through the v2 CreatePolicy API and leaves the mounts to
// alicloud_apig_policy_attachment; setting both keeps the original
// CreateAndAttachPolicy behavior.
func policyAttachMode(attachResourceType string, attachResourceIds []interface{}) bool {
	return attachResourceType != "" && len(attachResourceIds) > 0
}

// policyValidateAttachConfig rejects configurations that set only one of
// attach_resource_type and attach_resource_ids: the v1 create-and-attach APIs
// need both, and the v2 standalone APIs accept neither. The schema declares
// the same constraint structurally through RequiredWith, which only inspects
// declared keys and therefore still works with the computed attributes; this
// create-time guard stays authoritative for the resolved values, for example an
// explicitly empty attach_resource_ids list whose declaration is valid but
// whose value cannot reach the v1 API.
func policyValidateAttachConfig(attachResourceType string, attachResourceIds []interface{}) error {
	if (attachResourceType != "") != (len(attachResourceIds) > 0) {
		return policyAttachPairError()
	}
	return nil
}

// policyAttachPairError is the pair rule message of the create-time value
// guard; the schema enforces the declared pair through RequiredWith.
func policyAttachPairError() error {
	return fmt.Errorf("'attach_resource_type' and 'attach_resource_ids' must be set together: set both to create the policy and attach it in one step, or omit both to create a standalone policy whose mounts are managed by alicloud_apig_policy_attachment")
}

// policyRawConfig holds the attach declarations and the policy name read from
// the raw configuration. A field is declared when the configuration sets it,
// even while its value is unknown; an omitted field is null. typeKnown and
// idsKnown mark values whose emptiness is decidable, typeEmpty and idsEmpty
// mark explicitly declared empty values. available is false when no raw
// configuration is readable.
type policyRawConfig struct {
	available          bool
	typeDeclared       bool
	idsDeclared        bool
	typeKnown          bool
	idsKnown           bool
	typeEmpty          bool
	idsEmpty           bool
	attachResourceType string
	ids                []string
	nameKnown          bool
	name               string
	classKnown         bool
	className          string
}

func readPolicyRawConfig(raw cty.Value) policyRawConfig {
	if raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() {
		return policyRawConfig{}
	}
	cfg := policyRawConfig{available: true}
	if attachType := raw.GetAttr("attach_resource_type"); !attachType.IsNull() {
		cfg.typeDeclared = true
		if attachType.IsKnown() && attachType.Type().Equals(cty.String) {
			cfg.typeKnown = true
			cfg.typeEmpty = attachType.AsString() == ""
			cfg.attachResourceType = attachType.AsString()
		}
	}
	if attachIds := raw.GetAttr("attach_resource_ids"); !attachIds.IsNull() {
		cfg.idsDeclared = true
		if attachIds.IsKnown() && (attachIds.Type().IsListType() || attachIds.Type().IsTupleType()) {
			cfg.idsKnown = true
			cfg.idsEmpty = attachIds.LengthInt() == 0
			if !cfg.idsEmpty {
				ids := make([]string, 0, attachIds.LengthInt())
				allKnown := true
				for it := attachIds.ElementIterator(); it.Next(); {
					_, element := it.Element()
					if !element.IsKnown() || !element.Type().Equals(cty.String) {
						allKnown = false
						break
					}
					ids = append(ids, element.AsString())
				}
				if allKnown {
					cfg.ids = ids
				}
			}
		}
	}
	if raw.Type().HasAttribute("policy_class_name") {
		policyClass := raw.GetAttr("policy_class_name")
		if policyClass.IsNull() {
			cfg.classKnown = true
		} else if policyClass.IsKnown() && policyClass.Type().Equals(cty.String) {
			cfg.classKnown = true
			cfg.className = policyClass.AsString()
		}
	}
	name := raw.GetAttr("policy_name")
	if name.IsNull() {
		cfg.nameKnown = true
		return cfg
	}
	if !name.IsKnown() || !name.Type().Equals(cty.String) {
		return cfg
	}
	cfg.nameKnown = true
	cfg.name = name.AsString()
	return cfg
}

// attachDeclared reports the create-and-attach mode: both attach fields are
// declared and neither is a known empty value.
func (cfg policyRawConfig) attachDeclared() bool {
	return cfg.typeDeclared && cfg.idsDeclared && !cfg.typeEmpty && !cfg.idsEmpty
}

// attachPairMismatch reports the configurations whose known values set only
// one side of the attach pair, such as a type with an explicitly empty id
// list. The schema's RequiredWith only inspects declared keys, so this
// value-level mismatch is rejected at plan time.
func (cfg policyRawConfig) attachPairMismatch() bool {
	typeNonEmpty := cfg.typeKnown && !cfg.typeEmpty
	idsNonEmpty := cfg.idsKnown && !cfg.idsEmpty
	if typeNonEmpty && cfg.idsKnown && cfg.idsEmpty {
		return true
	}
	if cfg.typeKnown && cfg.typeEmpty && idsNonEmpty {
		return true
	}
	return false
}

// policyPlanValidation is the CustomizeDiff of the resource: it rejects a
// known one-sided attach pair value and applies the policy_name rule from the
// raw configuration, so an imported or standalone policy carrying backfilled
// attachment state never reads as a declared attach mode. A value the same
// apply resolves stays unknown here and defers to the create and update guards.
func policyPlanValidation(raw cty.Value) error {
	cfg := readPolicyRawConfig(raw)
	if !cfg.available {
		return nil
	}
	if cfg.attachPairMismatch() {
		return policyAttachPairError()
	}
	ids := make([]interface{}, 0, len(cfg.ids))
	for _, id := range cfg.ids {
		ids = append(ids, id)
	}
	return policyValidatePolicyNamePlan(
		cfg.nameKnown, !cfg.typeDeclared || cfg.typeKnown, cfg.classKnown,
		cfg.attachResourceType, ids,
		cfg.className, cfg.name,
	)
}

// policyConfiguredAttachMode reports the CRUD family the configuration
// declares on create and update. The state cannot decide it: Read backfills
// the attach fields from the policy attachments, so a standalone policy whose
// mounts are managed by alicloud_apig_policy_attachment carries the same
// values as a create-and-attach policy. When no raw configuration is readable
// the schema values are the fallback.
func policyConfiguredAttachMode(d *schema.ResourceData, raw cty.Value) bool {
	cfg := readPolicyRawConfig(raw)
	if !cfg.available {
		return policyAttachMode(d.Get("attach_resource_type").(string), convert.ConvertToInterfaceArray(d.Get("attach_resource_ids")))
	}
	return cfg.attachDeclared()
}

const (
	policyAttachOwnershipManaged    = "managed"
	policyAttachOwnershipStandalone = "standalone"
	policyAttachOwnershipImported   = "imported"
)

// policyOwnedScope is the attachment scope this resource wrote through the v1
// create-and-attach family. The delete checks the live mounts against this
// record instead of the backfilled attachment fields, which follow the remote
// state.
type policyOwnedScope struct {
	attachResourceType string
	resourceIds        []string
	gatewayId          string
	environmentId      string
}

// policyResourceAttachScope projects the attachment fields recorded in the
// state that describe the scope this resource created: the declared pair on a
// legacy state, whose earlier provider filled these fields from the
// configuration alone.
func policyResourceAttachScope(d *schema.ResourceData) policyOwnedScope {
	scope := policyOwnedScope{
		attachResourceType: d.Get("attach_resource_type").(string),
		gatewayId:          d.Get("gateway_id").(string),
		environmentId:      d.Get("environment_id").(string),
	}
	for _, v := range convert.ConvertToInterfaceArray(d.Get("attach_resource_ids")) {
		if id := fmt.Sprint(v); id != "" {
			scope.resourceIds = append(scope.resourceIds, id)
		}
	}
	return scope
}

// policyRecordedOwnedScope reads the ownership record back from the state.
func policyRecordedOwnedScope(d *schema.ResourceData) policyOwnedScope {
	scope := policyOwnedScope{
		attachResourceType: d.Get("attach_owned_resource_type").(string),
		gatewayId:          d.Get("attach_owned_gateway_id").(string),
		environmentId:      d.Get("attach_owned_environment_id").(string),
	}
	for _, v := range convert.ConvertToInterfaceArray(d.Get("attach_owned_resource_ids")) {
		if id := fmt.Sprint(v); id != "" {
			scope.resourceIds = append(scope.resourceIds, id)
		}
	}
	return scope
}

// policyRecordOwnedScope writes the ownership marker and, for a managed
// policy, the owned scope. The scope is recorded from a successful v1 write
// alone; a refresh or backfill never calls this with a remote scope.
func policyRecordOwnedScope(d *schema.ResourceData, marker string, scope policyOwnedScope) error {
	if err := d.Set("attach_managed", marker); err != nil {
		return err
	}
	if marker != policyAttachOwnershipManaged {
		if err := d.Set("attach_owned_resource_ids", []interface{}{}); err != nil {
			return err
		}
		if err := d.Set("attach_owned_resource_type", ""); err != nil {
			return err
		}
		if err := d.Set("attach_owned_gateway_id", ""); err != nil {
			return err
		}
		return d.Set("attach_owned_environment_id", "")
	}
	ids := make([]interface{}, 0, len(scope.resourceIds))
	for _, id := range scope.resourceIds {
		if id != "" {
			ids = append(ids, id)
		}
	}
	if err := d.Set("attach_owned_resource_ids", ids); err != nil {
		return err
	}
	if err := d.Set("attach_owned_resource_type", scope.attachResourceType); err != nil {
		return err
	}
	if err := d.Set("attach_owned_gateway_id", scope.gatewayId); err != nil {
		return err
	}
	return d.Set("attach_owned_environment_id", scope.environmentId)
}

// policyConfirmCreatedOwnedScope records a server-assigned gateway or
// environment id backfilled right after a successful create-and-attach write
// when the request omitted it. It runs inside Create alone and never alters
// resourceIds, attachResourceType, or any already recorded non-empty field.
func policyConfirmCreatedOwnedScope(d *schema.ResourceData) error {
	if d.Get("attach_managed").(string) != policyAttachOwnershipManaged {
		return nil
	}
	scope := policyRecordedOwnedScope(d)
	updated := false
	if scope.environmentId == "" {
		if env := d.Get("environment_id").(string); env != "" {
			scope.environmentId = env
			updated = true
		}
	}
	if scope.gatewayId == "" {
		if gw := d.Get("gateway_id").(string); gw != "" {
			scope.gatewayId = gw
			updated = true
		}
	}
	if !updated {
		return nil
	}
	return policyRecordOwnedScope(d, policyAttachOwnershipManaged, scope)
}

// policyMigrateAttachmentOwnership classifies a state written before the
// ownership marker existed: the earlier provider never backfilled the
// attachment fields, so a recorded pair is the declaration the resource
// created. The marker is written once and never derived from a later refresh.
func policyMigrateAttachmentOwnership(d *schema.ResourceData) error {
	if d.Get("attach_managed").(string) != "" {
		return nil
	}
	scope := policyResourceAttachScope(d)
	if scope.attachResourceType != "" || len(scope.resourceIds) > 0 {
		return policyRecordOwnedScope(d, policyAttachOwnershipManaged, scope)
	}
	return policyRecordOwnedScope(d, policyAttachOwnershipStandalone, policyOwnedScope{})
}

// policyRecordDeclaredScope records the mount scope fields the configuration
// declares, read from the raw configuration that only an apply carries: the
// Read at the end of a create or an update runs with the write's diff
// attached, while a plain plan refresh has no configuration and keeps the
// record of the last apply. The backfill uses the record to tell a declared
// scope field, whose live value still forces the replacement, from a value the
// state merely backfilled.
func policyRecordDeclaredScope(d *schema.ResourceData) {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() {
		return
	}
	declared := func(attribute string) (string, bool) {
		if !raw.Type().HasAttribute(attribute) {
			return "", false
		}
		value := raw.GetAttr(attribute)
		if !value.IsKnown() || !value.Type().Equals(cty.String) {
			return "", false
		}
		if value.IsNull() {
			return "", true
		}
		return value.AsString(), true
	}
	if value, ok := declared("attach_resource_type"); ok {
		_ = d.Set("attach_declared_resource_type", value)
	}
	if value, ok := declared("gateway_id"); ok {
		_ = d.Set("attach_declared_gateway_id", value)
	}
	if value, ok := declared("environment_id"); ok {
		_ = d.Set("attach_declared_environment_id", value)
	}
}

// owns reports whether every live attachment stays inside the owned scope: its
// resource ids are all owned, and its type and gateway match the recorded
// non-empty values. An unrecorded environment accepts only an empty or "*"
// entry, because Gateway/GatewayDomain mounts legitimately omit environment_id.
func (s policyOwnedScope) owns(attachments []interface{}) bool {
	if len(s.resourceIds) == 0 || s.attachResourceType == "" || s.gatewayId == "" {
		return false
	}
	owned := make(map[string]struct{}, len(s.resourceIds))
	for _, id := range s.resourceIds {
		if id != "" {
			owned[id] = struct{}{}
		}
	}
	if len(owned) == 0 {
		return false
	}
	for _, raw := range attachments {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			return false
		}
		ids := policyAttachmentEntryResourceIds(entry)
		if len(ids) == 0 {
			return false
		}
		for _, id := range ids {
			if id == "" {
				return false
			}
			if _, ok := owned[id]; !ok {
				return false
			}
		}
		entryType, _ := entry["attachResourceType"].(string)
		if entryType != s.attachResourceType {
			return false
		}
		entryGateway, _ := entry["gatewayId"].(string)
		if entryGateway != s.gatewayId {
			return false
		}
		entryEnvironment, _ := entry["environmentId"].(string)
		if s.environmentId == "" {
			if entryEnvironment != "" && entryEnvironment != "*" {
				return false
			}
		} else if entryEnvironment != s.environmentId && entryEnvironment != "*" {
			return false
		}
	}
	return true
}

// policyDeleteOwnsAttachment decides whether this resource owns the policy's
// mounts and returns the owned scope. The recorded marker is authoritative for
// every state this provider version wrote, so a refreshed or backfilled
// attachment field never widens ownership. A legacy state without the marker
// is classified from the configuration's declared pair — or, when no
// configuration is readable (a destroy without refresh), from the recorded
// attach pair the earlier provider filled from the configuration.
func policyDeleteOwnsAttachment(d *schema.ResourceData, cfg policyRawConfig) (bool, policyOwnedScope) {
	switch d.Get("attach_managed").(string) {
	case policyAttachOwnershipManaged:
		return true, policyRecordedOwnedScope(d)
	case policyAttachOwnershipStandalone, policyAttachOwnershipImported:
		return false, policyOwnedScope{}
	}
	if cfg.available {
		switch {
		case cfg.attachDeclared():
			scope := policyResourceAttachScope(d)
			if len(cfg.ids) > 0 {
				scope.resourceIds = cfg.ids
			}
			return true, scope
		case cfg.typeDeclared || cfg.idsDeclared:
			return false, policyOwnedScope{}
		}
	}
	scope := policyResourceAttachScope(d)
	if scope.attachResourceType != "" || len(scope.resourceIds) > 0 {
		return true, scope
	}
	return false, policyOwnedScope{}
}

// policyDeleteAttachMode decides whether the delete may use the v1
// DetachAndDeletePolicy API, which detaches every attachment of the policy.
// The joint detach is limited to a policy this resource wrote through the v1
// family and only while every live attachment stays inside the owned scope;
// otherwise the delete fails explicitly instead of detaching foreign mounts.
func policyDeleteAttachMode(d *schema.ResourceData, apigService *Service, raw cty.Value) (bool, error) {
	cfg := readPolicyRawConfig(raw)
	owned, scope := policyDeleteOwnsAttachment(d, cfg)
	if !owned {
		return false, nil
	}
	attachments, attachmentState, err := apigService.DescribeApigPolicyAttachments(d.Id())
	if err != nil {
		return false, fmt.Errorf("the attachments of policy %s could not be verified through ListPolicies before deleting it, refusing to detach them blindly: %s", d.Id(), err)
	}
	switch attachmentState {
	case apigPolicyAttachmentsRead:
		if len(attachments) == 0 {
			return false, nil
		}
		if !scope.owns(attachments) {
			return false, fmt.Errorf("policy %s has attachments that do not belong to this resource (owned attach_resource_type %q and attach_resource_ids %v); refusing to delete it through DetachAndDeletePolicy, which would detach them: remove the other attachments first", d.Id(), scope.attachResourceType, scope.resourceIds)
		}
		return true, nil
	case apigPolicyAttachmentsNone:
		return false, nil
	default:
		return false, fmt.Errorf("the attachment state of policy %s could not be verified through ListPolicies, refusing to delete it through DetachAndDeletePolicy; retry once the attachment listing is readable", d.Id())
	}
}

// policyValidatePolicyName rejects an empty policy_name wherever the contract
// requires one: every standalone configuration (the v2 CreatePolicy and
// UpdatePolicy bodies always require name), and create-and-attach
// configurations whose policy_class_name is IpAccessControl, JWTAuth, OIDCAuth
// or ExternalZAuth (the v1 CreateAndAttachPolicy body requires name for those
// four classes). Other classes keep the v1 contract that leaves the name
// optional. The plan-time check (policyValidatePolicyNamePlan) rejects the same
// shapes once their values are known; this guard stays authoritative for
// values that resolve after the plan and for requests that reach apply without
// a plan validation, in the same layered style as policyValidateAttachConfig.
func policyValidatePolicyName(attachMode bool, policyClassName, policyName string) error {
	if policyName != "" {
		return nil
	}
	if !attachMode {
		return fmt.Errorf("'policy_name' is required when 'attach_resource_type' and 'attach_resource_ids' are omitted (standalone mode): the APIG CreatePolicy and UpdatePolicy APIs require name; set the attach fields to create and attach the policy in one step, or provide 'policy_name'")
	}
	if policyNameRequiredClasses[policyClassName] {
		return fmt.Errorf("'policy_name' is required for policy_class_name %q in the create-and-attach mode: the APIG CreateAndAttachPolicy API requires name when className is IpAccessControl, JWTAuth, OIDCAuth or ExternalZAuth; provide 'policy_name'", policyClassName)
	}
	return nil
}

var policyNameRequiredClasses = map[string]bool{
	"IpAccessControl": true,
	"JWTAuth":         true,
	"OIDCAuth":        true,
	"ExternalZAuth":   true,
}

// policyValidatePolicyNamePlan is the plan-time half of the policy_name rule.
// diff.Get reads a plan-time unknown as its zero value, so the check stays
// silent while policy_name is unresolved and the create and update guards
// decide once it resolves. A known-empty policy_name with a known security
// class is rejected right away, whichever mode and attach fields the plan
// resolves to, because the four security classes require the name in both the
// standalone and the create-and-attach contract and the attach fields may
// still be unknown when they reference resources the same apply creates. For
// other classes the check waits for attach_resource_type and, in the attach
// mode, policy_class_name to resolve: the standalone rule does not depend on
// the class, a known attach pair whose class is not one of the four security
// classes keeps the v1 contract that leaves the name optional, and a partial
// attach pair stays with the pair validation instead of the name rule.
func policyValidatePolicyNamePlan(policyNameKnown, attachTypeKnown, policyClassKnown bool, attachResourceType string, attachResourceIds []interface{}, policyClassName, policyName string) error {
	if !policyNameKnown {
		return nil
	}
	if policyName == "" && policyClassKnown && policyNameRequiredClasses[policyClassName] {
		if attachTypeKnown && attachResourceType == "" && len(attachResourceIds) == 0 {
			return policyValidatePolicyName(false, policyClassName, policyName)
		}
		return policyValidatePolicyName(true, policyClassName, policyName)
	}
	if !attachTypeKnown {
		return nil
	}
	attachMode := policyAttachMode(attachResourceType, attachResourceIds)
	if (attachResourceType != "" || len(attachResourceIds) > 0) && !attachMode {
		return nil
	}
	if !attachMode {
		return policyValidatePolicyName(false, policyClassName, policyName)
	}
	if !policyClassKnown {
		return nil
	}
	return policyValidatePolicyName(true, policyClassName, policyName)
}

// policyConfigDiffSuppress compares policy_config by JSON structure so key
// order and whitespace differences from the service read-back do not produce a
// diff while real content changes still do. Empty and non-JSON values never
// suppress a real change.
func policyConfigDiffSuppress(k, oldValue, newValue string, d *schema.ResourceData) bool {
	if oldValue == newValue {
		return true
	}
	if oldValue == "" || newValue == "" {
		return false
	}
	equal, err := helper.CompareJsonTemplateAreEquivalent(oldValue, newValue)
	if err != nil {
		return false
	}
	return equal
}

func resourcePolicyCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	attachResourceType := d.Get("attach_resource_type").(string)
	attachResourceIds := convert.ConvertToInterfaceArray(d.Get("attach_resource_ids"))
	if err := policyValidateAttachConfig(attachResourceType, attachResourceIds); err != nil {
		return err
	}
	attachMode := policyConfiguredAttachMode(d, d.GetRawConfig())
	if err := policyValidatePolicyName(attachMode, d.Get("policy_class_name").(string), d.Get("policy_name").(string)); err != nil {
		return err
	}

	// A standalone policy is created through the v2 CreatePolicy API; a policy
	// created and attached in one step keeps the original v1
	// CreateAndAttachPolicy call. The v2 API body carries only the policy
	// itself (name, className, config), so the attach and scoping fields are
	// added in attach mode alone.
	action := "/v1/policies"
	if !attachMode {
		action = "/v2/policies"
	}
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	if attachMode {
		if v, ok := d.GetOk("environment_id"); ok {
			request["environmentId"] = v
		}
		request["attachResourceType"] = attachResourceType
		if v, ok := d.GetOk("gateway_id"); ok {
			request["gatewayId"] = v
		}
	}
	if v, ok := d.GetOk("policy_name"); ok {
		request["name"] = v
	}
	if attachMode {
		request["attachResourceIds"] = attachResourceIds
	}

	request["className"] = d.Get("policy_class_name")
	request["config"] = d.Get("policy_config")
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("APIG", "2024-03-27", action, query, nil, body, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Conflict.DomainIsProcessing"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_apig_policy", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.data.policyId", response)
	d.SetId(fmt.Sprint(id))

	if attachMode {
		if err := policyRecordOwnedScope(d, policyAttachOwnershipManaged, policyResourceAttachScope(d)); err != nil {
			return err
		}
	} else if err := policyRecordOwnedScope(d, policyAttachOwnershipStandalone, policyOwnedScope{}); err != nil {
		return err
	}

	if err := resourcePolicyReadAfterWrite(d, meta); err != nil {
		return err
	}
	if attachMode {
		if err := policyConfirmCreatedOwnedScope(d); err != nil {
			return err
		}
	}
	return nil
}

type policyReadMode int

const (
	policyReadRefresh policyReadMode = iota
	policyReadAfterWrite
	policyReadImport
)

func resourcePolicyRead(d *schema.ResourceData, meta interface{}) error {
	return resourcePolicyReadInternal(d, meta, policyReadRefresh)
}

func resourcePolicyReadAfterWrite(d *schema.ResourceData, meta interface{}) error {
	return resourcePolicyReadInternal(d, meta, policyReadAfterWrite)
}

// resourcePolicyImportState verifies the policy and its attachment state as
// part of the import. The returned state already carries the backfilled
// attachment fields, and an unverifiable lookup fails the import instead of
// writing a partial state whose ForceNew attributes would force the
// replacement this resource fixes.
func resourcePolicyImportState(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	id := d.Id()
	if err := resourcePolicyReadInternal(d, meta, policyReadImport); err != nil {
		return nil, err
	}
	if d.Id() == "" {
		return nil, fmt.Errorf("the APIG policy %s does not exist", id)
	}
	// An import never grants the joint detach-and-delete right: only a
	// create-and-attach declaration or a previous managed attachment does.
	if err := policyRecordOwnedScope(d, policyAttachOwnershipImported, policyOwnedScope{}); err != nil {
		return nil, err
	}
	return []*schema.ResourceData{d}, nil
}

func resourcePolicyReadInternal(d *schema.ResourceData, meta interface{}, mode policyReadMode) error {
	client := meta.(*client.AliyunClient)
	apigServiceV2 := NewService(client)

	objectRaw, err := apigServiceV2.DescribeApigPolicy(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_apig_policy DescribeApigPolicy Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("policy_class_id", objectRaw["classId"])
	d.Set("policy_class_name", objectRaw["className"])
	d.Set("policy_config", objectRaw["config"])
	d.Set("policy_name", objectRaw["name"])

	// A state written before the ownership marker existed is classified from
	// its recorded configuration pair before the backfill below can change
	// the attachment fields.
	if mode != policyReadImport {
		if err := policyMigrateAttachmentOwnership(d); err != nil {
			return err
		}
	}
	policyRecordDeclaredScope(d)

	// GetPolicy does not return the attachment fields, so they are backfilled
	// from ListPolicies(withAttachments); otherwise an imported state misses
	// them and the next plan forces a replacement of these ForceNew
	// attributes. The scan is always unfiltered: a gateway filter would hide
	// the other mounts of a policy that carries attachments across scopes.
	attachments, attachmentState, err := apigServiceV2.DescribeApigPolicyAttachments(d.Id())
	if err != nil {
		if mode == policyReadImport {
			return errs.WrapError(err)
		}
		if mode == policyReadAfterWrite || apigPolicyAttachmentLookupPermissionDenied(err) {
			// The create/update tail keeps the state the write just recorded,
			// and a plain refresh keeps the current attachment state when the
			// caller may not list policies at all: neither an apply that
			// already succeeded nor a permission the resource does not need
			// for its own fields may fail the read. Any other lookup failure
			// propagates instead of hiding an unsuccessful refresh.
			log.Printf("[WARN] Resource alicloud_apig_policy DescribeApigPolicyAttachments Failed!!! Policy: %s, error: %s", d.Id(), err)
			return nil
		}
		return errs.WrapError(err)
	}
	switch attachmentState {
	case apigPolicyAttachmentsUnknown:
		// GetPolicy just confirmed the policy exists, but the ListPolicies
		// lookups support no conclusion about its attachments; keep the
		// current values instead of acting on unverified absence (clearing
		// would force a spurious replacement of an attached policy). The
		// import fails instead: a silently partial import would leave the
		// ForceNew fields empty and force a replacement on the next plan —
		// the original defect this resource fixes. The failed import writes
		// no state, so the user can retry it once the lookups are conclusive
		// again.
		if mode == policyReadImport {
			return fmt.Errorf("the attachment state of the policy %s could not be verified through ListPolicies, please retry the import later", d.Id())
		}
		log.Printf("[DEBUG] Resource alicloud_apig_policy DescribeApigPolicyAttachments unresolved!!! Policy: %s", d.Id())
		return nil
	case apigPolicyAttachmentsNone:
		// The withAttachments enumeration completed without the policy while
		// the plain list still returns it, so the policy exists without
		// attachments (for example after an out-of-band detach: withAttachments
		// does not list such policies). Converge a state that records mounts to
		// the remote so the drift surfaces as the ForceNew replacement
		// re-attaching requires; the tail read right after a write keeps the
		// values that write just recorded. gateway_id and environment_id are
		// left untouched: a standalone configuration may declare them without
		// the attach pair, and clearing them would replace the very policy whose
		// last mount was removed.
		stateIds := convert.ConvertToInterfaceArray(d.Get("attach_resource_ids"))
		if mode == policyReadAfterWrite && (d.Get("attach_resource_type").(string) != "" || len(stateIds) > 0) {
			return nil
		}
		d.Set("attach_resource_ids", []interface{}{})
		d.Set("attach_resource_type", "")
		return nil
	}
	applyPolicyAttachmentBackfill(d, attachments)
	return nil
}

// policyAttachmentScope is the (type, gateway, environment) triple an
// attachment entry reports. The environment may be the literal "*" reported
// for environment-independent mounts.
type policyAttachmentScope struct {
	attachResourceType string
	gatewayId          string
	environmentId      string
}

// policyAttachmentScopeGroups groups the attachment entries by their scope,
// keeping the order the API reported the scopes in. An entry's resource ids
// stay with its own scope, so a scope's scalars are never combined with
// another scope's ids.
func policyAttachmentScopeGroups(attachments []interface{}) ([]policyAttachmentScope, map[policyAttachmentScope][]string) {
	order := make([]policyAttachmentScope, 0)
	idsByScope := make(map[policyAttachmentScope][]string)
	seen := make(map[policyAttachmentScope]map[string]struct{})
	for _, raw := range attachments {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		scope := policyAttachmentScope{}
		scope.attachResourceType, _ = entry["attachResourceType"].(string)
		scope.gatewayId, _ = entry["gatewayId"].(string)
		scope.environmentId, _ = entry["environmentId"].(string)
		ids, known := seen[scope]
		if !known {
			ids = make(map[string]struct{})
			seen[scope] = ids
			order = append(order, scope)
		}
		for _, id := range policyAttachmentEntryResourceIds(entry) {
			if id == "" {
				continue
			}
			if _, duplicate := ids[id]; duplicate {
				continue
			}
			ids[id] = struct{}{}
			idsByScope[scope] = append(idsByScope[scope], id)
		}
	}
	return order, idsByScope
}

// policyAttachmentScopeMatches reports whether a remote scope satisfies the
// declared scope fields. Only a declared field narrows the match; an
// environment-independent entry ("*") still covers a declared environment, so
// the declared value is kept (N10).
func policyAttachmentScopeMatches(scope policyAttachmentScope, declaredType, declaredGateway, declaredEnvironment string) bool {
	if declaredType != "" && scope.attachResourceType != declaredType {
		return false
	}
	if declaredGateway != "" && scope.gatewayId != declaredGateway {
		return false
	}
	if declaredEnvironment != "" && scope.environmentId != declaredEnvironment && scope.environmentId != "*" {
		return false
	}
	return true
}

// applyPolicyAttachmentBackfill backfills the attachment fields from the live
// attachments while keeping every scalar tied to the scope whose ids it
// carries.
//
// The scope fields the configuration declares (recorded by
// policyRecordDeclaredScope) are binding: while a live scope matches them the
// state takes that scope's ids, and mounts managed by
// alicloud_apig_policy_attachment on another scope never enlarge the declared
// ids nor overwrite the declared scalars. A scope field the state only
// backfilled is not binding, so it follows a live mount that moved to another
// environment or gateway and consecutive refreshes converge instead of
// pinning the replaced scope. Once no live scope matches the declared fields,
// the recorded pair clears so the drift surfaces as the replacement
// re-attaching requires.
//
// A state without a recorded attachment (import, or a standalone policy whose
// mounts are managed by alicloud_apig_policy_attachment) is filled when the
// attachments share one scope. Attachments spanning several scopes cannot be
// represented by the single-scoped fields, so the attachment fields stay
// empty instead of fabricating a range from one scope's scalars and another
// scope's ids.
func applyPolicyAttachmentBackfill(d *schema.ResourceData, attachments []interface{}) {
	scopes, idsByScope := policyAttachmentScopeGroups(attachments)
	if len(scopes) == 0 {
		return
	}
	declaredType := d.Get("attach_declared_resource_type").(string)
	declaredGateway := d.Get("attach_declared_gateway_id").(string)
	declaredEnvironment := d.Get("attach_declared_environment_id").(string)
	recordedType := d.Get("attach_resource_type").(string)
	recordedIds := convert.ConvertToInterfaceArray(d.Get("attach_resource_ids"))
	adopt := func(scope policyAttachmentScope, remoteIds []string) {
		d.Set("attach_resource_type", scope.attachResourceType)
		if scope.gatewayId != "" {
			d.Set("gateway_id", scope.gatewayId)
		}
		if scope.environmentId != "" && scope.environmentId != "*" {
			d.Set("environment_id", scope.environmentId)
		}
		if len(recordedIds) == 0 || !attachResourceIdsSubsetOf(recordedIds, remoteIds) {
			d.Set("attach_resource_ids", remoteIds)
		}
	}
	if recordedType != "" || len(recordedIds) > 0 {
		matched := make([]policyAttachmentScope, 0, len(scopes))
		for _, scope := range scopes {
			if policyAttachmentScopeMatches(scope, declaredType, declaredGateway, declaredEnvironment) {
				matched = append(matched, scope)
			}
		}
		// An under-specified recorded scope (for example without a declared
		// environment) matches several remote scopes; the recorded ids then
		// attribute the attachment to the scope that carries them, so a mount
		// of another scope is never merged into the state.
		if len(matched) > 1 && len(recordedIds) > 0 {
			recorded := make(map[string]struct{}, len(recordedIds))
			for _, v := range recordedIds {
				recorded[fmt.Sprint(v)] = struct{}{}
			}
			attributed := make([]policyAttachmentScope, 0, len(matched))
			for _, scope := range matched {
				for _, id := range idsByScope[scope] {
					if _, ok := recorded[id]; ok {
						attributed = append(attributed, scope)
						break
					}
				}
			}
			matched = attributed
		}
		// Only a single remote scope describes the recorded attachment; a
		// scope that still matches several scopes cannot be merged without
		// mixing one scope's scalars with another's ids.
		if len(matched) == 1 {
			scope := matched[0]
			adopt(scope, idsByScope[scope])
			return
		}
		// No live scope matches the declared one any more: the recorded pair
		// no longer describes a live mount, so it clears while the recorded
		// gateway_id and environment_id — the declared domain — stay. The
		// drift then surfaces as the replacement re-attaching requires, and a
		// mount of another scope is never combined with the declared scalars.
		d.Set("attach_resource_type", "")
		d.Set("attach_resource_ids", []interface{}{})
		return
	}

	if len(scopes) == 1 {
		scope := scopes[0]
		if !policyAttachmentScopeMatches(scope, declaredType, declaredGateway, declaredEnvironment) {
			// The only remote mount lives in a scope other than the declared
			// scalars; combining its ids with those scalars would describe a
			// range that exists on neither side.
			d.Set("attach_resource_type", "")
			d.Set("attach_resource_ids", []interface{}{})
			return
		}
		adopt(scope, idsByScope[scope])
		return
	}
	d.Set("attach_resource_type", "")
	d.Set("attach_resource_ids", []interface{}{})
}

// policyAttachResourceIdsDiffSuppress keeps the member order of the resource
// ids out of the diff: the API does not guarantee the order in which the ids
// of a policy come back, so an imported state whose ids are ordered
// differently from the configuration must not replace the policy. The
// declared ids are read from the raw configuration, so an unknown declared
// list keeps its computed diff instead of being compared against the prior
// state; an explicitly declared empty list carries the standalone meaning
// (the attribute is computed there), so the backfilled ids are not a change.
func policyAttachResourceIdsDiffSuppress(k, old, new string, d *schema.ResourceData) bool {
	baseKey := k
	if index := strings.LastIndexByte(k, '.'); index >= 0 {
		baseKey = k[:index]
	}
	if baseKey != "attach_resource_ids" {
		return false
	}
	if d == nil {
		// The bounded-suppressor unit net calls this function with a nil
		// ResourceData and the comma-separated serialization of each side;
		// without the configuration only order can be told apart.
		return policyAttachResourceIdsSameSet(policyAttachResourceIdsSplit(old), policyAttachResourceIdsSplit(new))
	}
	cfg := readPolicyRawConfig(d.GetRawConfig())
	if !cfg.available || !cfg.idsDeclared || !cfg.idsKnown {
		return false
	}
	if cfg.idsEmpty {
		return true
	}
	stateValue, _ := d.GetChange("attach_resource_ids")
	return policyAttachResourceIdsSameSet(stateValue, cfg.ids)
}

// policyAttachResourceIdsSplit parses the comma-separated serialization of one
// side of the id list when no ResourceData carries it.
func policyAttachResourceIdsSplit(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, ",")
}

// policyAttachResourceTypeDiffSuppress treats an explicitly declared empty
// type like an omitted one: the pair is standalone then, and the type is
// computed, so a backfilled type is not a change.
func policyAttachResourceTypeDiffSuppress(k, old, new string, d *schema.ResourceData) bool {
	if k != "attach_resource_type" {
		return false
	}
	cfg := readPolicyRawConfig(d.GetRawConfig())
	return cfg.available && cfg.typeDeclared && cfg.typeKnown && cfg.typeEmpty
}

// policyAttachResourceIdsSameSet compares the state ids with the declared ids
// as multisets, so their order never plans a replacement.
func policyAttachResourceIdsSameSet(stateValue interface{}, declared []string) bool {
	stateIds := convert.ConvertToInterfaceArray(stateValue)
	declaredIds := make([]interface{}, 0, len(declared))
	for _, id := range declared {
		declaredIds = append(declaredIds, id)
	}
	return policyAttachResourceIdsEqualIgnoringOrder(stateIds, declaredIds)
}

// policyAttachResourceIdsEqualIgnoringOrder compares two id lists as
// multisets: the same ids in any order are equal.
func policyAttachResourceIdsEqualIgnoringOrder(oldIds, newIds []interface{}) bool {
	if len(oldIds) != len(newIds) {
		return false
	}
	counts := make(map[string]int, len(oldIds))
	for _, v := range oldIds {
		counts[fmt.Sprint(v)]++
	}
	for _, v := range newIds {
		key := fmt.Sprint(v)
		counts[key]--
		if counts[key] < 0 {
			return false
		}
	}
	return true
}

// attachResourceIdsSubsetOf reports whether every recorded id remains among
// the remote ones.
func attachResourceIdsSubsetOf(stateIds interface{}, remoteIds []string) bool {
	remote := make(map[string]struct{}, len(remoteIds))
	for _, id := range remoteIds {
		remote[id] = struct{}{}
	}
	for _, v := range convert.ConvertToInterfaceArray(stateIds) {
		if _, ok := remote[fmt.Sprint(v)]; !ok {
			return false
		}
	}
	return true
}

func resourcePolicyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	var err error
	policyId := d.Id()
	// Both attach fields are ForceNew, so an update keeps the API family the
	// configuration declares: attach mode updates through the v1
	// UpdateAndAttachPolicy API, standalone mode through the v2 UpdatePolicy
	// API, whose body carries only the policy itself (name, config). The
	// family comes from the configuration, not the state: Read backfills the
	// attach fields of a standalone policy from the mounts that
	// alicloud_apig_policy_attachment manages, and those values must not route
	// an update through the v1 API.
	raw := d.GetRawConfig()
	attachMode := policyConfiguredAttachMode(d, raw)
	if err := policyValidatePolicyName(attachMode, d.Get("policy_class_name").(string), d.Get("policy_name").(string)); err != nil {
		return err
	}
	action := fmt.Sprintf("/v1/policies/%s", policyId)
	if !attachMode {
		action = fmt.Sprintf("/v2/policies/%s", policyId)
	}
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if attachMode {
		if v, ok := d.GetOk("environment_id"); ok {
			request["environmentId"] = v
		}
		request["attachResourceType"] = d.Get("attach_resource_type")
	}
	if d.HasChange("policy_name") {
		update = true
	}
	if v, ok := d.GetOk("policy_name"); ok || d.HasChange("policy_name") {
		request["name"] = v
	}
	if attachMode {
		if v, ok := d.GetOk("attach_resource_ids"); ok {
			attachResourceIdsMapsArray := convert.ConvertToInterfaceArray(v)

			request["attachResourceIds"] = attachResourceIdsMapsArray
		}

		if v, ok := d.GetOk("gateway_id"); ok {
			request["gatewayId"] = v
		}
	}
	if d.HasChange("policy_config") {
		update = true
	}
	request["config"] = d.Get("policy_config")
	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPut("APIG", "2024-03-27", action, query, nil, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Conflict.DomainIsProcessing"}) || helper.NeedRetry(err) {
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
		// Ownership is recorded only after the v1 write succeeded, so a failed
		// or skipped update never grants the joint detach right. The flag is
		// sticky: a policy this resource wrote through v1 keeps it even when
		// the attach pair later leaves the configuration.
		if attachMode {
			if err := policyRecordOwnedScope(d, policyAttachOwnershipManaged, policyResourceAttachScope(d)); err != nil {
				return err
			}
		}
	}

	return resourcePolicyReadAfterWrite(d, meta)
}

func resourcePolicyDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	policyId := d.Id()
	apigService := NewService(client)
	// A policy deleted out of band is already gone: converge the destroy
	// instead of waiting for an attachment listing that can no longer resolve it.
	// Any other lookup failure falls through to the ownership and attachment checks.
	if _, err := apigService.DescribeApigPolicy(policyId); err != nil && errs.NotFoundError(err) {
		return nil
	}
	// The state cannot decide the delete family: Read backfills the attach
	// fields, so the backfilled state of a standalone or imported policy looks
	// like a create-and-attach declaration. The v1 DetachAndDeletePolicy API
	// detaches every mount of the policy, so it is used only for a policy this
	// resource manages in the create-and-attach mode; every other delete goes
	// through the v2 DeletePolicy API, which never detaches mounts managed
	// elsewhere.
	attachMode, err := policyDeleteAttachMode(d, apigService, d.GetRawConfig())
	if err != nil {
		return err
	}
	action := fmt.Sprintf("/v1/policies/%s", policyId)
	if !attachMode {
		action = fmt.Sprintf("/v2/policies/%s", policyId)
	}
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	request = make(map[string]interface{})

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaDelete("APIG", "2024-03-27", action, query, nil, nil, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Conflict.DomainIsProcessing"}) || helper.NeedRetry(err) {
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

	return nil
}
