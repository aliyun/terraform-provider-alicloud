package bailian

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestUnit prefix makes the quick CI changed-unit-test selector pick these up
// from this changed _test.go file.
func TestUnitBailianRedactApiKeyFlatShape(t *testing.T) {
	object := map[string]interface{}{
		"apiKeyId":    "ak-123",
		"apiKeyValue": "sk-plaintext",
		"status":      "enabled",
	}
	redacted := bailianRedactApiKey(object)
	if _, ok := redacted["apiKeyValue"]; ok {
		t.Fatalf("expected apiKeyValue to be redacted, got %v", redacted)
	}
	if redacted["apiKeyId"] != "ak-123" || redacted["status"] != "enabled" {
		t.Fatalf("expected other fields preserved, got %v", redacted)
	}
}

func TestUnitBailianRedactApiKeyWrappedShape(t *testing.T) {
	object := map[string]interface{}{
		"apiKey": map[string]interface{}{
			"apiKeyId":    "ak-123",
			"apiKeyValue": "sk-plaintext",
		},
	}
	redacted := bailianRedactApiKey(object)
	nested, ok := redacted["apiKey"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected nested apiKey object preserved, got %v", redacted)
	}
	if _, ok := nested["apiKeyValue"]; ok {
		t.Fatalf("expected nested apiKeyValue to be redacted, got %v", nested)
	}
	if nested["apiKeyId"] != "ak-123" {
		t.Fatalf("expected nested apiKeyId preserved, got %v", nested)
	}
	// The caller keeps the plaintext: the original response must stay intact.
	if object["apiKey"].(map[string]interface{})["apiKeyValue"] != "sk-plaintext" {
		t.Fatalf("expected original response untouched, got %v", object)
	}
}

func TestUnitBailianRedactApiKeyEmpty(t *testing.T) {
	if got := bailianRedactApiKey(nil); !reflect.DeepEqual(got, map[string]interface{}{}) {
		t.Fatalf("expected empty map for nil input, got %v", got)
	}
}

// TestUnitBailianUpdateNeedsTempEnable* lock the F-03 fix decision: an update
// that keeps the key disabled while mutating it (description, auth, or
// rotation) needs the temporary enable, because the service rejects
// UpdateApiKey/ResetApiKey on a disabled key. All cases go through
// bailianEffectiveAuth first, like Update does. Unset attributes use proper
// null/unknown values — the Terraform runtime never hands the provider a zero
// struct, and zero-value types.List does not compare equal to itself.
func TestUnitBailianUpdateNeedsTempEnableDescriptionChange(t *testing.T) {
	state := bailianApiKeyResourceModel{
		Description:      types.StringValue("old"),
		AuthType:         types.StringNull(),
		AccessIps:        types.ListNull(types.StringType),
		AccessibleModels: types.ListNull(types.StringType),
		AllowAllModels:   types.BoolValue(false),
		Disabled:         types.BoolValue(true),
		ForceReset:       types.BoolValue(false),
	}
	plan := state
	plan.Description = types.StringValue("new")
	eff := bailianEffectiveAuth(plan, state)
	if !bailianUpdateNeedsTempEnable(eff, state) {
		t.Fatal("expected temp enable for a description change on a disabled key")
	}
	if !bailianUpdateNeedsApiKeyUpdate(eff, state) {
		t.Fatal("expected UpdateApiKey for a description change")
	}
}

func TestUnitBailianUpdateNeedsTempEnableAuthChange(t *testing.T) {
	state := bailianApiKeyResourceModel{
		Description:      types.StringValue("same"),
		AuthType:         types.StringNull(),
		AccessIps:        types.ListNull(types.StringType),
		AccessibleModels: types.ListNull(types.StringType),
		AllowAllModels:   types.BoolValue(false),
		Disabled:         types.BoolValue(true),
		ForceReset:       types.BoolValue(false),
	}
	plan := state
	plan.AllowAllModels = types.BoolValue(true)
	eff := bailianEffectiveAuth(plan, state)
	if !bailianUpdateNeedsTempEnable(eff, state) {
		t.Fatal("expected temp enable for an auth change on a disabled key")
	}
}

func TestUnitBailianUpdateNeedsTempEnableRotation(t *testing.T) {
	state := bailianApiKeyResourceModel{
		Description:      types.StringValue("same"),
		AuthType:         types.StringNull(),
		AccessIps:        types.ListNull(types.StringType),
		AccessibleModels: types.ListNull(types.StringType),
		AllowAllModels:   types.BoolValue(false),
		Disabled:         types.BoolValue(true),
		ForceReset:       types.BoolValue(false),
	}
	plan := state
	plan.ForceReset = types.BoolValue(true)
	eff := bailianEffectiveAuth(plan, state)
	if !bailianUpdateNeedsTempEnable(eff, state) {
		t.Fatal("expected temp enable for a rotation on a disabled key")
	}
	if !bailianUpdateNeedsReset(eff, state) {
		t.Fatal("expected ResetApiKey for a false→true force_reset change")
	}
}

func TestUnitBailianUpdateNeedsTempEnableNoMutation(t *testing.T) {
	state := bailianApiKeyResourceModel{
		Description:      types.StringValue("same"),
		AuthType:         types.StringNull(),
		AccessIps:        types.ListNull(types.StringType),
		AccessibleModels: types.ListNull(types.StringType),
		AllowAllModels:   types.BoolValue(false),
		Disabled:         types.BoolValue(true),
		ForceReset:       types.BoolValue(true),
	}
	eff := bailianEffectiveAuth(state, state) // plan == state
	if bailianUpdateNeedsTempEnable(eff, state) {
		t.Fatal("expected no temp enable without a mutation")
	}
	if bailianUpdateNeedsApiKeyUpdate(eff, state) {
		t.Fatal("expected no UpdateApiKey without a mutation")
	}
	// force_reset kept true does not rotate again.
	if bailianUpdateNeedsReset(eff, state) {
		t.Fatal("expected no rotation when force_reset stays true")
	}
}

func TestUnitBailianUpdateNeedsTempEnableReenable(t *testing.T) {
	state := bailianApiKeyResourceModel{
		Description:      types.StringValue("old"),
		AuthType:         types.StringNull(),
		AccessIps:        types.ListNull(types.StringType),
		AccessibleModels: types.ListNull(types.StringType),
		AllowAllModels:   types.BoolValue(false),
		Disabled:         types.BoolValue(true),
		ForceReset:       types.BoolValue(false),
	}
	plan := state
	plan.Disabled = types.BoolValue(false)
	plan.Description = types.StringValue("new")
	eff := bailianEffectiveAuth(plan, state)
	if bailianUpdateNeedsTempEnable(eff, state) {
		t.Fatal("expected no temp enable for the re-enable migration (step 1 enables the key)")
	}
}

func TestUnitBailianUpdateNeedsTempEnableEnabledKey(t *testing.T) {
	state := bailianApiKeyResourceModel{
		Description:      types.StringValue("old"),
		AuthType:         types.StringNull(),
		AccessIps:        types.ListNull(types.StringType),
		AccessibleModels: types.ListNull(types.StringType),
		AllowAllModels:   types.BoolValue(false),
		Disabled:         types.BoolValue(false),
		ForceReset:       types.BoolValue(false),
	}
	plan := state
	plan.Description = types.StringValue("new")
	eff := bailianEffectiveAuth(plan, state)
	if bailianUpdateNeedsTempEnable(eff, state) {
		t.Fatal("expected no temp enable for a mutation on an enabled key")
	}
}

func TestUnitBailianUpdateNeedsTempEnableAuthUnsetMerged(t *testing.T) {
	state := bailianApiKeyResourceModel{
		Description:      types.StringValue("old"),
		AuthType:         types.StringValue("Custom"),
		AccessIps:        types.ListNull(types.StringType),
		AccessibleModels: types.ListNull(types.StringType),
		AllowAllModels:   types.BoolValue(false),
		Disabled:         types.BoolValue(true),
		ForceReset:       types.BoolValue(false),
	}
	// Omitted auth attributes arrive as unknown or null — both merge from
	// state in bailianEffectiveAuth, so the effective auth compares equal to
	// state and only the description changed. Null stands in for unknown on
	// the collection/bool fields: the merge branch is shared, and these null
	// constructors are the ones already used across the repo.
	plan := bailianApiKeyResourceModel{
		Description:      types.StringValue("new"),
		AuthType:         types.StringUnknown(),
		AccessIps:        types.ListNull(types.StringType),
		AccessibleModels: types.ListNull(types.StringType),
		AllowAllModels:   types.BoolNull(),
		Disabled:         types.BoolValue(true),
		ForceReset:       types.BoolNull(),
	}
	eff := bailianEffectiveAuth(plan, state)
	if !bailianUpdateNeedsTempEnable(eff, state) {
		t.Fatal("expected temp enable for a description change with unknown auth merged from state")
	}
	if bailianAuthChanged(eff, state) {
		t.Fatal("expected merged auth to compare equal to state")
	}
}

// TestUnitBailianApiKeyCreateFallbackNormalizesUnknowns guards the F-01 fix
// for the api_key create: the identity (id + api_key_value captured at create
// + known plan fields) is persisted right after CreateApiKey succeeds, so a
// GetApiKey read-back or initial DisableApiKey failure errors the apply but
// keeps the key managed instead of orphaning it. The framework rejects an
// unknown in a persisted state, so every field the plan cannot supply must be
// an explicit null (the zero value of types.String can be unknown).
func TestUnitBailianApiKeyCreateFallbackNormalizesUnknowns(t *testing.T) {
	plan := bailianApiKeyResourceModel{
		WorkspaceId:      types.StringUnknown(), // omitted Optional+Computed plans unknown
		Description:      types.StringValue("key for ci"),
		AuthType:         types.StringValue("Custom"),
		AccessIps:        types.ListValueMust(types.StringType, []attr.Value{types.StringValue("10.0.0.0/8")}),
		AccessibleModels: types.ListUnknown(types.StringType),
		AllowAllModels:   types.BoolUnknown(),
		ForceReset:       types.BoolNull(), // plain Optional omitted
	}
	state := bailianApiKeyCreateFallback(plan, "2965964", types.StringValue("sk-plaintext"))
	if state.Id.ValueString() != "2965964" {
		t.Fatalf("expected id 2965964, got %q", state.Id.ValueString())
	}
	if state.ApiKeyValue.ValueString() != "sk-plaintext" {
		t.Fatalf("expected the create-time plaintext to pass through, got %q", state.ApiKeyValue.ValueString())
	}
	if state.WorkspaceId.IsUnknown() || !state.WorkspaceId.IsNull() {
		t.Fatalf("the omitted workspace_id placeholder must normalize to null, got %+v", state.WorkspaceId)
	}
	if state.Description.ValueString() != "key for ci" {
		t.Fatalf("expected the known description to pass through, got %q", state.Description.ValueString())
	}
	if state.AuthType.ValueString() != "Custom" {
		t.Fatalf("expected the known auth_type to pass through, got %q", state.AuthType.ValueString())
	}
	if state.AccessIps.IsUnknown() || state.AccessIps.IsNull() {
		t.Fatalf("expected the known access_ips list to pass through, got %+v", state.AccessIps)
	}
	if state.AccessibleModels.IsUnknown() || !state.AccessibleModels.IsNull() {
		t.Fatalf("the omitted accessible_models placeholder must normalize to null, got %+v", state.AccessibleModels)
	}
	if state.AllowAllModels.IsUnknown() || !state.AllowAllModels.IsNull() {
		t.Fatalf("the omitted allow_all_models placeholder must normalize to null, got %+v", state.AllowAllModels)
	}
	if state.Disabled.IsUnknown() || state.Disabled.ValueBool() {
		t.Fatalf("a freshly created key is enabled: disabled must be an explicit false, got %+v", state.Disabled)
	}
	if state.ForceReset.ValueBool() {
		t.Fatal("an omitted force_reset must normalize to false")
	}
	for name, field := range map[string]types.String{
		"created_by":     state.CreatedBy,
		"workspace_name": state.WorkspaceName,
	} {
		if field.IsUnknown() {
			t.Fatalf("%s must not persist as unknown", name)
		}
		if !field.IsNull() {
			t.Fatalf("%s must be an explicit null, got %q", name, field.ValueString())
		}
	}
	if state.GmtCreate.IsUnknown() || !state.GmtCreate.IsNull() {
		t.Fatalf("gmt_create must be an explicit null, got %+v", state.GmtCreate)
	}
}

// TestUnitBailianApiKeyCreateFallbackNullKeyValue guards the create response
// carrying no apiKeyValue: the sensitive attribute persists as null rather
// than an unknown placeholder, and a plan-level unknown passthrough is also
// normalized.
func TestUnitBailianApiKeyCreateFallbackNullKeyValue(t *testing.T) {
	plan := bailianApiKeyResourceModel{}
	state := bailianApiKeyCreateFallback(plan, "123", types.StringNull())
	if state.ApiKeyValue.IsUnknown() || !state.ApiKeyValue.IsNull() {
		t.Fatalf("a null create-time plaintext must persist as null, got %+v", state.ApiKeyValue)
	}
	if state.ForceReset.ValueBool() {
		t.Fatal("an omitted force_reset must normalize to false")
	}
}

// TestUnitBailianApiKeyRotationPersisted* guard the R3-02 fix: ResetApiKey
// returns the rotated plaintext as a local value while invalidating the old
// plaintext server-side, and GetApiKey only ever returns a masked value. The
// state written immediately after a successful rotation must carry the new
// plaintext and the planned force_reset, so a failure in a later step of the
// update (UpdateApiKey, the disable, or the GetApiKey refresh) leaves partial
// state holding the only valid plaintext instead of the invalidated old one —
// and the retry must not rotate the key again.
func TestUnitBailianApiKeyRotationPersistedNewPlaintextAndTrigger(t *testing.T) {
	state := bailianApiKeyResourceModel{
		Id:          types.StringValue("2965964"),
		ApiKeyValue: types.StringValue("sk-old-invalidated"),
		ForceReset:  types.BoolValue(false),
		Description: types.StringValue("key for ci"),
	}
	got := bailianApiKeyRotationPersisted(state, types.StringValue("sk-rotated"), types.BoolValue(true))
	if got.ApiKeyValue.ValueString() != "sk-rotated" {
		t.Fatalf("expected the rotated plaintext to persist, got %q", got.ApiKeyValue.ValueString())
	}
	if !got.ForceReset.ValueBool() {
		t.Fatal("expected the planned force_reset true to persist with the rotation")
	}
	// The rest of the prior state passes through unchanged.
	if got.Id.ValueString() != "2965964" || got.Description.ValueString() != "key for ci" {
		t.Fatalf("expected the prior state fields to pass through, got %+v", got)
	}
}

func TestUnitBailianApiKeyRotationPersistedRetryDoesNotRotateAgain(t *testing.T) {
	// The defect scenario: the rotation succeeded, a later step failed, and
	// the partial state kept the new plaintext. The retried plan still carries
	// force_reset = true (bailianEffectiveAuth keeps the planned value over the
	// persisted one), so the persisted force_reset = true must suppress a
	// second rotation — only a false→true change is a trigger.
	state := bailianApiKeyResourceModel{
		Id:          types.StringValue("2965964"),
		ApiKeyValue: types.StringValue("sk-old-invalidated"),
		ForceReset:  types.BoolValue(false),
	}
	persisted := bailianApiKeyRotationPersisted(state, types.StringValue("sk-rotated"), types.BoolValue(true))
	eff := bailianEffectiveAuth(persisted, persisted)
	eff.ForceReset = types.BoolValue(true) // the retried plan value
	if bailianUpdateNeedsReset(eff, persisted) {
		t.Fatal("a retry after the partial-state write must not rotate the key again")
	}
	// The plaintext the retry would keep is the rotated one, not the
	// invalidated old value.
	if persisted.ApiKeyValue.ValueString() != "sk-rotated" {
		t.Fatalf("expected the partial state to hold the rotated plaintext, got %q", persisted.ApiKeyValue.ValueString())
	}
}
