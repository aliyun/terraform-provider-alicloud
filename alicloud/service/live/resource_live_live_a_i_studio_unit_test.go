package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
)

func TestUnitAliCloudLiveLiveAIStudioCreateOutcomeUnknown(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "transport failure without a code is unknown",
			err:      errors.New("dial tcp: i/o timeout"),
			expected: true,
		},
		{
			name:     "sdk error without a status code is unknown",
			err:      &tea.SDKError{Code: tea.String("InvalidParameter.Malformed")},
			expected: true,
		},
		{
			name:     "5xx sdk error is unknown",
			err:      &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(503)},
			expected: true,
		},
		{
			name:     "4xx sdk error with an empty code is a rejection",
			err:      &tea.SDKError{StatusCode: tea.Int(400)},
			expected: false,
		},
		{
			name:     "404 sdk error with an empty code is a rejection",
			err:      &tea.SDKError{StatusCode: tea.Int(404)},
			expected: false,
		},
		{
			name:     "documented create timeout is unknown",
			err:      &tea.SDKError{Code: tea.String("CreateLiveAIStudio.Timeout"), StatusCode: tea.Int(408)},
			expected: true,
		},
		{
			name:     "coded validation error is not unknown",
			err:      &tea.SDKError{Code: tea.String("InvalidParameter.Malformed"), StatusCode: tea.Int(400)},
			expected: false,
		},
		{
			name:     "unactivated product is not unknown",
			err:      &tea.SDKError{Code: tea.String("LiveServiceNotFound"), StatusCode: tea.Int(400)},
			expected: false,
		},
		{
			name:     "request that was never sent is not unknown",
			err:      fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, context.DeadlineExceeded),
			expected: false,
		},
		{
			name:     "explicit service rejection with an unreadable body is not unknown",
			err:      fmt.Errorf("%w: status 400", tfclient.ErrRpcRejectedResponse),
			expected: false,
		},
		{
			name:     "unreadable 5xx response is unknown",
			err:      &tfclient.UnreadableResponseError{StatusCode: 502, Cause: tfclient.ErrUnreadableResponse},
			expected: true,
		},
		{
			name:     "unreadable HTTP 408 response is unknown",
			err:      &tfclient.UnreadableResponseError{StatusCode: 408, Cause: tfclient.ErrUnreadableResponse},
			expected: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, liveAIStudioCreateOutcomeUnknown(tt.err))
		})
	}
}

func liveAIStudioTestTimeouts(create, read, update, deleteTimeout string) timeouts.Value {
	return timeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}, map[string]attr.Value{
		"create": types.StringValue(create),
		"read":   types.StringValue(read),
		"update": types.StringValue(update),
		"delete": types.StringValue(deleteTimeout),
	})}
}

func liveAIStudioTestTimeoutObject(object types.Object) timeouts.Value {
	return timeouts.Value{Object: object}
}

func liveAIStudioTestNullTimeouts() timeouts.Value {
	return liveAIStudioTestTimeoutObject(types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}))
}

func TestUnitAliCloudLiveLiveAIStudioTimeouts(t *testing.T) {
	ctx := context.Background()
	r := &liveAIStudioResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	_, ok := schemaResp.Schema.Blocks["timeouts"]
	assert.True(t, ok, "the resource must expose the official operation timeouts block")

	configured := liveAIStudioTestTimeouts("6m", "7m", "8m", "9m")
	model := liveAIStudioResourceModel{Timeouts: configured}
	createTimeout, diags := model.Timeouts.Create(ctx, liveAIStudioTimeout)
	assert.False(t, diags.HasError())
	assert.Equal(t, 6*time.Minute, createTimeout)
	readTimeout, diags := model.Timeouts.Read(ctx, liveAIStudioTimeout)
	assert.False(t, diags.HasError())
	assert.Equal(t, 7*time.Minute, readTimeout)
	updateTimeout, diags := model.Timeouts.Update(ctx, liveAIStudioTimeout)
	assert.False(t, diags.HasError())
	assert.Equal(t, 8*time.Minute, updateTimeout)
	deleteTimeout, diags := model.Timeouts.Delete(ctx, liveAIStudioTimeout)
	assert.False(t, diags.HasError())
	assert.Equal(t, 9*time.Minute, deleteTimeout)

	attrTypes := map[string]attr.Type{"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType}
	for name, value := range map[string]timeouts.Value{
		"zero":    {},
		"null":    liveAIStudioTestTimeoutObject(types.ObjectNull(attrTypes)),
		"unknown": liveAIStudioTestTimeoutObject(types.ObjectUnknown(attrTypes)),
	} {
		t.Run(name+" values use the defaults", func(t *testing.T) {
			model.Timeouts = value
			for operation, accessor := range map[string]func(context.Context, time.Duration) (time.Duration, diag.Diagnostics){
				"create": model.Timeouts.Create,
				"read":   model.Timeouts.Read,
				"update": model.Timeouts.Update,
				"delete": model.Timeouts.Delete,
			} {
				got, diags := accessor(ctx, liveAIStudioTimeout)
				assert.False(t, diags.HasError(), operation)
				assert.Equal(t, liveAIStudioTimeout, got, operation)
			}
		})
	}

	model.Timeouts = liveAIStudioTestTimeouts("invalid", "7m", "8m", "9m")
	_, diags = model.Timeouts.Create(ctx, liveAIStudioTimeout)
	assert.True(t, diags.HasError(), "the official accessor must reject a malformed duration")

	prior := &liveAIStudioResourceModel{
		Id:            types.StringValue("studio-1"),
		StudioName:    types.StringValue("name"),
		MattingType:   types.StringValue("complex"),
		MattingLayout: liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
		MediaLayout:   types.ListNull(liveAIStudioLayoutObjectType),
		RuleIds:       types.ListNull(types.StringType),
		Timeouts:      configured,
	}
	object := liveAIStudioStubItem("studio-1", "name", "rule-a")
	state, stateDiags := liveAIStudioStateFromObject(ctx, "studio-1", object, prior)
	assert.False(t, stateDiags.HasError(), "unexpected diagnostics: %v", stateDiags)
	assert.Equal(t, configured, state.Timeouts, "API state reconstruction and Import refresh must retain configured timeouts")
}

func TestUnitAliCloudLiveLiveAIStudioExactErrorCodes(t *testing.T) {
	exact := &tea.SDKError{Code: tea.String("InvalidConfiguration.NotFound"), StatusCode: tea.Int(404)}
	assert.True(t, liveAIStudioNotFound(exact))
	assert.True(t, liveAIStudioNotFound(errs.WrapError(exact)), "ComplexError wrapping must preserve the exact structured code")
	assert.True(t, liveAIStudioNotFound(fmt.Errorf("wrapped: %w", exact)))
	assert.True(t, liveAIStudioNotFound(fmt.Errorf("outer: %w", errs.WrapError(exact))), "mixed fmt and ComplexError wrapping must preserve the exact code")
	assert.False(t, liveAIStudioNotFound(nil))
	for name, err := range map[string]error{
		"prefix code is not not-found":         &tea.SDKError{Code: tea.String("InvalidConfiguration"), StatusCode: tea.Int(400)},
		"data substring is not not-found":      &tea.SDKError{Code: tea.String("PermissionDenied"), Data: tea.String("InvalidConfiguration.NotFound"), StatusCode: tea.Int(403)},
		"permission denied is not not-found":   &tea.SDKError{Code: tea.String("PermissionDenied"), StatusCode: tea.Int(403)},
		"unactivated product is not not-found": &tea.SDKError{Code: tea.String("LiveServiceNotFound"), StatusCode: tea.Int(400)},
	} {
		t.Run(name, func(t *testing.T) { assert.False(t, liveAIStudioNotFound(err)) })
	}
	assert.True(t, liveAIStudioHasErrorCode(&tea.SDKError{Code: tea.String("IncorrectStudioStatus.Inuse")}, "IncorrectStudioStatus.Inuse"))
	assert.False(t, liveAIStudioHasErrorCode(&tea.SDKError{Code: tea.String("IncorrectStudioStatus")}, "IncorrectStudioStatus.Inuse"))
	assert.False(t, liveAIStudioHasErrorCode(&tea.SDKError{Code: tea.String("PermissionDenied"), Data: tea.String("IncorrectStudioStatus.Inuse")}, "IncorrectStudioStatus.Inuse"))
	assert.True(t, liveAIStudioCreateOutcomeUnknown(&tea.SDKError{Code: tea.String("CreateLiveAIStudio.Timeout"), StatusCode: tea.Int(408)}))
}

func TestUnitAliCloudLiveLiveAIStudioOptionalInt(t *testing.T) {
	tests := []struct {
		name     string
		raw      interface{}
		expected types.Int64
		wantErr  bool
	}{
		{name: "string value maps to the integer", raw: "1920", expected: types.Int64Value(1920)},
		{name: "number value maps to the integer", raw: float64(720), expected: types.Int64Value(720)},
		{name: "absent value clears to null", raw: nil, expected: types.Int64Null()},
		{name: "empty string clears to null", raw: "", expected: types.Int64Null()},
		{name: "non-numeric string is an error", raw: "wide", wantErr: true},
		{name: "unexpected type is an error", raw: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := liveAIStudioOptionalInt(tt.raw)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestUnitAliCloudLiveLiveAIStudioTemplateIdByName(t *testing.T) {
	items := func(pairs ...string) []map[string]interface{} {
		result := make([]map[string]interface{}, 0, len(pairs)/2)
		for i := 0; i+1 < len(pairs); i += 2 {
			result = append(result, map[string]interface{}{"TemplateName": pairs[i], "TemplateId": pairs[i+1]})
		}
		return result
	}
	t.Run("single match returns the id", func(t *testing.T) {
		id, err := liveAIStudioTemplateIdByName(items("studio1", "id-1", "studio2", "id-2"), "studio2")
		assert.NoError(t, err)
		assert.Equal(t, "id-2", id)
	})
	t.Run("no match returns empty", func(t *testing.T) {
		id, err := liveAIStudioTemplateIdByName(items("studio1", "id-1"), "studio2")
		assert.NoError(t, err)
		assert.Empty(t, id)
	})
	t.Run("repeated identical id is accepted", func(t *testing.T) {
		id, err := liveAIStudioTemplateIdByName(items("studio1", "id-1", "studio1", "id-1"), "studio1")
		assert.NoError(t, err)
		assert.Equal(t, "id-1", id)
	})
	t.Run("different ids for one name are an error", func(t *testing.T) {
		_, err := liveAIStudioTemplateIdByName(items("studio1", "id-1", "studio1", "id-2"), "studio1")
		assert.Error(t, err)
	})
	t.Run("missing id is ignored", func(t *testing.T) {
		_, err := liveAIStudioTemplateIdByName([]map[string]interface{}{{"TemplateName": "studio1"}}, "studio1")
		assert.NoError(t, err)
	})
}

func TestUnitAliCloudLiveLiveAIStudioImportPlanConvergence(t *testing.T) {
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	(&liveAIStudioResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	assert.False(t, schemaResp.Diagnostics.HasError())

	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"id": tftypes.String}}
	existingState := tfsdk.State{Raw: tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id": tftypes.NewValue(tftypes.String, "studio-1"),
	})}
	createState := tfsdk.State{Raw: tftypes.NewValue(objectType, nil)}

	applyString := func(name string, req planmodifier.StringRequest) types.String {
		attribute, ok := schemaResp.Schema.Attributes[name].(schema.StringAttribute)
		assert.Truef(t, ok, "attribute %s is not a string attribute", name)
		resp := &planmodifier.StringResponse{PlanValue: req.PlanValue}
		for _, modifier := range attribute.PlanModifiers {
			modifier.PlanModifyString(ctx, req, resp)
			req.PlanValue = resp.PlanValue
		}
		return resp.PlanValue
	}
	applyInt64 := func(name string, req planmodifier.Int64Request) types.Int64 {
		attribute, ok := schemaResp.Schema.Attributes[name].(schema.Int64Attribute)
		assert.Truef(t, ok, "attribute %s is not an int64 attribute", name)
		resp := &planmodifier.Int64Response{PlanValue: req.PlanValue}
		for _, modifier := range attribute.PlanModifiers {
			modifier.PlanModifyInt64(ctx, req, resp)
			req.PlanValue = resp.PlanValue
		}
		return resp.PlanValue
	}
	applyList := func(name string, req planmodifier.ListRequest) types.List {
		attribute, ok := schemaResp.Schema.Attributes[name].(schema.ListAttribute)
		assert.Truef(t, ok, "attribute %s is not a list attribute", name)
		resp := &planmodifier.ListResponse{PlanValue: req.PlanValue}
		for _, modifier := range attribute.PlanModifiers {
			modifier.PlanModifyList(ctx, req, resp)
			req.PlanValue = resp.PlanValue
		}
		return resp.PlanValue
	}

	t.Run("unconfigured optional computed string keeps the prior value", func(t *testing.T) {
		got := applyString("description", planmodifier.StringRequest{
			State: existingState, StateValue: types.StringValue("keep"), ConfigValue: types.StringNull(), PlanValue: types.StringUnknown(),
		})
		assert.Equal(t, types.StringValue("keep"), got)
	})
	t.Run("unconfigured optional computed string keeps a null prior on import", func(t *testing.T) {
		got := applyString("description", planmodifier.StringRequest{
			State: existingState, StateValue: types.StringNull(), ConfigValue: types.StringNull(), PlanValue: types.StringUnknown(),
		})
		assert.True(t, got.IsNull())
	})
	t.Run("layout list keeps a null prior on import", func(t *testing.T) {
		attribute, ok := schemaResp.Schema.Attributes["media_layout"].(schema.ListAttribute)
		assert.True(t, ok)
		elementType := attribute.ElementType
		got := applyList("media_layout", planmodifier.ListRequest{
			State: existingState, StateValue: types.ListNull(elementType), ConfigValue: types.ListNull(elementType), PlanValue: types.ListUnknown(elementType),
		})
		assert.True(t, got.IsNull())
	})
	t.Run("optional computed layout keeps the prior value", func(t *testing.T) {
		attribute, ok := schemaResp.Schema.Attributes["media_layout"].(schema.ListAttribute)
		assert.True(t, ok)
		prior := liveAIStudioTestLayoutList(0.3, 0.3, 0.5)
		got := applyList("media_layout", planmodifier.ListRequest{
			State: existingState, StateValue: prior, ConfigValue: types.ListNull(attribute.ElementType), PlanValue: types.ListUnknown(attribute.ElementType),
		})
		assert.Equal(t, prior, got)
	})
	t.Run("configured value is not overwritten", func(t *testing.T) {
		got := applyString("description", planmodifier.StringRequest{
			State: existingState, StateValue: types.StringValue("keep"), ConfigValue: types.StringValue("user"), PlanValue: types.StringValue("user"),
		})
		assert.Equal(t, types.StringValue("user"), got)
	})
	t.Run("create keeps the unknown planned value", func(t *testing.T) {
		got := applyString("description", planmodifier.StringRequest{
			State: createState, StateValue: types.StringNull(), ConfigValue: types.StringNull(), PlanValue: types.StringUnknown(),
		})
		assert.True(t, got.IsUnknown())
	})
	t.Run("optional computed int keeps the prior value", func(t *testing.T) {
		got := applyInt64("width", planmodifier.Int64Request{
			State: existingState, StateValue: types.Int64Value(1920), ConfigValue: types.Int64Null(), PlanValue: types.Int64Unknown(),
		})
		assert.Equal(t, types.Int64Value(1920), got)
	})
	t.Run("computed list uses the conditional keep-prior modifier", func(t *testing.T) {
		attribute, ok := schemaResp.Schema.Attributes["rule_ids"].(schema.ListAttribute)
		assert.True(t, ok)
		if assert.Len(t, attribute.PlanModifiers, 1) {
			assert.IsType(t, liveAIStudioRuleIdsPlanModifier{}, attribute.PlanModifiers[0])
		}
	})
}

func TestUnitAliCloudLiveLiveAIStudioDerivedURLPlanModifier(t *testing.T) {
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	(&liveAIStudioResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	assert.False(t, schemaResp.Diagnostics.HasError())

	tests := []struct {
		name       string
		attribute  string
		dependents []string
	}{
		{name: "background url depends on type and resource id", attribute: "background_resource_url", dependents: []string{"background_type", "background_resource_id"}},
		{name: "media url depends on type and resource id", attribute: "media_resource_url", dependents: []string{"media_type", "media_resource_id"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attribute, ok := schemaResp.Schema.Attributes[tt.attribute].(schema.StringAttribute)
			assert.True(t, ok)
			assert.Len(t, attribute.PlanModifiers, 1)
			modifier, ok := attribute.PlanModifiers[0].(liveAIStudioDerivedURLPlanModifier)
			assert.True(t, ok)
			assert.Equal(t, tt.dependents, modifier.dependentAttributes)
		})
	}

	decisionTests := []struct {
		name      string
		config    types.String
		state     types.String
		unchanged bool
	}{
		{name: "null configuration keeps the prior value", config: types.StringNull(), state: types.StringValue("old"), unchanged: true},
		{name: "equal configuration keeps the prior value", config: types.StringValue("same"), state: types.StringValue("same"), unchanged: true},
		{name: "different configuration is a change", config: types.StringValue("new"), state: types.StringValue("old"), unchanged: false},
		{name: "adding a value is a change", config: types.StringValue("new"), state: types.StringNull(), unchanged: false},
		{name: "unknown configuration is a change", config: types.StringUnknown(), state: types.StringValue("old"), unchanged: false},
	}
	for _, tt := range decisionTests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.unchanged, liveAIStudioAttributeUnchanged(tt.config, tt.state))
		})
	}
}

func liveAIStudioTestObject(t *testing.T, ctx context.Context, schemaResp *resource.SchemaResponse, overrides map[string]tftypes.Value) tftypes.Value {
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !assert.True(t, ok, "schema type is not a tftypes object") {
		return tftypes.NewValue(tftypes.Object{}, nil)
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}

func TestUnitAliCloudLiveLiveAIStudioDerivedURLBehavior(t *testing.T) {
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	(&liveAIStudioResource{}).Schema(ctx, resource.SchemaRequest{}, schemaResp)
	assert.False(t, schemaResp.Diagnostics.HasError())

	stringValue := func(value string) tftypes.Value { return tftypes.NewValue(tftypes.String, value) }

	tests := []struct {
		name      string
		attribute string
		url       string
		state     map[string]tftypes.Value
		config    map[string]tftypes.Value
		wantKeep  bool
	}{
		{
			name: "import keeps the prior URL", attribute: "background_resource_url", url: "http://old",
			state:  map[string]tftypes.Value{"background_resource_url": stringValue("http://old")},
			config: nil, wantKeep: true,
		},
		{
			name: "unchanged material keeps the prior URL", attribute: "media_resource_url", url: "http://old",
			state:    map[string]tftypes.Value{"media_resource_url": stringValue("http://old"), "media_type": stringValue("VOD"), "media_resource_id": stringValue("vid-1")},
			config:   map[string]tftypes.Value{"media_type": stringValue("VOD"), "media_resource_id": stringValue("vid-1")},
			wantKeep: true,
		},
		{
			name: "changed material leaves the URL unknown", attribute: "background_resource_url", url: "http://old",
			state:    map[string]tftypes.Value{"background_resource_url": stringValue("http://old"), "background_resource_id": stringValue("vid-1")},
			config:   map[string]tftypes.Value{"background_resource_id": stringValue("vid-2")},
			wantKeep: false,
		},
		{
			name: "changed type leaves the URL unknown", attribute: "media_resource_url", url: "http://old",
			state:    map[string]tftypes.Value{"media_resource_url": stringValue("http://old"), "media_type": stringValue("VOD")},
			config:   map[string]tftypes.Value{"media_type": stringValue("PIC")},
			wantKeep: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attribute, ok := schemaResp.Schema.Attributes[tt.attribute].(schema.StringAttribute)
			assert.True(t, ok)
			if !assert.Len(t, attribute.PlanModifiers, 1) {
				return
			}
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: liveAIStudioTestObject(t, ctx, schemaResp, tt.state)}
			config := tfsdk.Config{Schema: schemaResp.Schema, Raw: liveAIStudioTestObject(t, ctx, schemaResp, tt.config)}
			req := planmodifier.StringRequest{
				Config: config, State: state, ConfigValue: types.StringNull(), StateValue: types.StringValue(tt.url), PlanValue: types.StringUnknown(),
			}
			resp := &planmodifier.StringResponse{PlanValue: types.StringUnknown()}
			attribute.PlanModifiers[0].PlanModifyString(ctx, req, resp)
			if tt.wantKeep {
				assert.Equal(t, types.StringValue(tt.url), resp.PlanValue)
			} else {
				assert.True(t, resp.PlanValue.IsUnknown())
			}
		})
	}

	t.Run("create leaves the URL unknown", func(t *testing.T) {
		attribute, ok := schemaResp.Schema.Attributes["background_resource_url"].(schema.StringAttribute)
		assert.True(t, ok)
		if !assert.Len(t, attribute.PlanModifiers, 1) {
			return
		}
		objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
		assert.True(t, ok)
		state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}
		config := tfsdk.Config{Schema: schemaResp.Schema, Raw: liveAIStudioTestObject(t, ctx, schemaResp, nil)}
		req := planmodifier.StringRequest{
			Config: config, State: state, ConfigValue: types.StringNull(), StateValue: types.StringNull(), PlanValue: types.StringUnknown(),
		}
		resp := &planmodifier.StringResponse{PlanValue: types.StringUnknown()}
		attribute.PlanModifiers[0].PlanModifyString(ctx, req, resp)
		assert.True(t, resp.PlanValue.IsUnknown())
	})
}

func liveAIStudioTestLayoutList(x, y, h float64) types.List {
	return types.ListValueMust(liveAIStudioLayoutObjectType, []attr.Value{
		types.ObjectValueMust(liveAIStudioLayoutAttrTypes, map[string]attr.Value{
			"position_x":        types.Float64Value(x),
			"position_y":        types.Float64Value(y),
			"height_normalized": types.Float64Value(h),
		}),
	})
}

func TestUnitAliCloudLiveLiveAIStudioLayoutMapping(t *testing.T) {
	prior := liveAIStudioTestLayoutList(0.1, 0.1, 0.9)
	nullList := types.ListNull(liveAIStudioLayoutObjectType)

	t.Run("lower-case quoted API text is parsed", func(t *testing.T) {
		got, found, err := liveAIStudioLayoutListFromRaw(`{"positionY":"0.3","positionX":"0.3","heightNormalized":"0.5"}`, nullList)
		assert.NoError(t, err)
		assert.True(t, found)
		assert.Equal(t, liveAIStudioTestLayoutList(0.3, 0.3, 0.5), got)
	})
	t.Run("double encoded API text is parsed", func(t *testing.T) {
		got, found, err := liveAIStudioLayoutListFromRaw(`"{\"positionX\":0.2,\"positionY\":0.2,\"heightNormalized\":0.6}"`, nullList)
		assert.NoError(t, err)
		assert.True(t, found)
		assert.Equal(t, liveAIStudioTestLayoutList(0.2, 0.2, 0.6), got)
	})
	t.Run("decoded object is parsed", func(t *testing.T) {
		got, found, err := liveAIStudioLayoutListFromRaw(map[string]interface{}{"PositionX": float64(0.4), "PositionY": 0.4, "HeightNormalized": 0.7}, nullList)
		assert.NoError(t, err)
		assert.True(t, found)
		assert.Equal(t, liveAIStudioTestLayoutList(0.4, 0.4, 0.7), got)
	})
	t.Run("absent layout keeps the prior value", func(t *testing.T) {
		got, found, err := liveAIStudioLayoutListFromRaw(nil, prior)
		assert.NoError(t, err)
		assert.False(t, found)
		assert.Equal(t, prior, got)
	})
	t.Run("empty string layout clears the prior value", func(t *testing.T) {
		got, found, err := liveAIStudioLayoutListFromRaw("", prior)
		assert.NoError(t, err)
		assert.False(t, found)
		assert.True(t, got.IsNull())
	})
	t.Run("absent layout with null prior stays null", func(t *testing.T) {
		got, found, err := liveAIStudioLayoutListFromRaw(nil, nullList)
		assert.NoError(t, err)
		assert.False(t, found)
		assert.True(t, got.IsNull())
	})
	t.Run("empty layout object returned by the API clears the prior value", func(t *testing.T) {
		got, found, err := liveAIStudioLayoutListFromRaw(`{}`, prior)
		assert.NoError(t, err)
		assert.False(t, found)
		assert.True(t, got.IsNull())
	})
	t.Run("empty layout object with null prior stays null", func(t *testing.T) {
		got, found, err := liveAIStudioLayoutListFromRaw(`{}`, nullList)
		assert.NoError(t, err)
		assert.False(t, found)
		assert.True(t, got.IsNull())
	})
	t.Run("missing member is an error", func(t *testing.T) {
		_, _, err := liveAIStudioLayoutListFromRaw(`{"positionX":0.3,"positionY":0.3}`, nullList)
		assert.Error(t, err)
	})
	t.Run("unexpected value type is an error", func(t *testing.T) {
		_, _, err := liveAIStudioLayoutListFromRaw(true, nullList)
		assert.Error(t, err)
	})
	t.Run("triple encoded text is an error", func(t *testing.T) {
		once := `"{\"positionX\":0.2}"`
		twice, err := json.Marshal(once)
		assert.NoError(t, err)
		_, _, err = liveAIStudioLayoutListFromRaw(string(twice), nullList)
		assert.ErrorContains(t, err, "still a string after two decodes")
	})
	t.Run("request JSON uses the API member names", func(t *testing.T) {
		encoded, err := liveAIStudioLayoutToJSON(liveAIStudioTestLayoutList(0.3, 0.3, 0.5))
		assert.NoError(t, err)
		assert.Equal(t, `{"PositionX":0.3,"PositionY":0.3,"HeightNormalized":0.5}`, encoded)
	})
	t.Run("null and empty lists have no request payload", func(t *testing.T) {
		encoded, err := liveAIStudioLayoutToJSON(nullList)
		assert.NoError(t, err)
		assert.Equal(t, "", encoded)
		encoded, err = liveAIStudioLayoutToJSON(types.ListValueMust(liveAIStudioLayoutObjectType, []attr.Value{}))
		assert.NoError(t, err)
		assert.Equal(t, "", encoded)
	})
}

func TestUnitAliCloudLiveLiveAIStudioLayoutValidator(t *testing.T) {
	validate := func(value types.List) diag.Diagnostics {
		resp := &validator.ListResponse{}
		liveAIStudioLayoutListValidator{}.ValidateList(context.Background(), validator.ListRequest{
			Path:        path.Root("matting_layout"),
			ConfigValue: value,
		}, resp)
		return resp.Diagnostics
	}

	t.Run("valid layout passes", func(t *testing.T) {
		assert.False(t, validate(liveAIStudioTestLayoutList(0.3, 0.3, 0.5)).HasError())
	})
	t.Run("unknown element is deferred", func(t *testing.T) {
		value := types.ListValueMust(liveAIStudioLayoutObjectType, []attr.Value{
			types.ObjectUnknown(liveAIStudioLayoutAttrTypes),
		})
		assert.False(t, validate(value).HasError())
	})
	t.Run("null element is rejected", func(t *testing.T) {
		value := types.ListValueMust(liveAIStudioLayoutObjectType, []attr.Value{
			types.ObjectNull(liveAIStudioLayoutAttrTypes),
		})
		assert.True(t, validate(value).HasError())
	})
	t.Run("out of range member is rejected", func(t *testing.T) {
		assert.True(t, validate(liveAIStudioTestLayoutList(1.5, 0.3, 0.5)).HasError())
	})
	t.Run("missing member is rejected", func(t *testing.T) {
		value := types.ListValueMust(liveAIStudioLayoutObjectType, []attr.Value{
			types.ObjectValueMust(liveAIStudioLayoutAttrTypes, map[string]attr.Value{
				"position_x":        types.Float64Value(0.3),
				"position_y":        types.Float64Null(),
				"height_normalized": types.Float64Value(0.5),
			}),
		})
		assert.True(t, validate(value).HasError())
	})
	t.Run("unknown member is deferred", func(t *testing.T) {
		value := types.ListValueMust(liveAIStudioLayoutObjectType, []attr.Value{
			types.ObjectValueMust(liveAIStudioLayoutAttrTypes, map[string]attr.Value{
				"position_x":        types.Float64Unknown(),
				"position_y":        types.Float64Value(0.3),
				"height_normalized": types.Float64Value(0.5),
			}),
		})
		assert.False(t, validate(value).HasError())
	})
}

func TestUnitAliCloudLiveLiveAIStudioLayoutStateMapping(t *testing.T) {
	ctx := context.Background()
	prior := liveAIStudioResourceModel{
		Id:                    types.StringValue("studio-1"),
		StudioName:            types.StringValue("name"),
		Description:           types.StringNull(),
		Width:                 types.Int64Null(),
		Height:                types.Int64Null(),
		BackgroundType:        types.StringNull(),
		BackgroundResourceId:  types.StringNull(),
		BackgroundResourceUrl: types.StringNull(),
		MediaType:             types.StringNull(),
		MediaResourceId:       types.StringNull(),
		MediaResourceUrl:      types.StringNull(),
		MediaLayout:           types.ListNull(liveAIStudioLayoutObjectType),
		MattingType:           types.StringValue("complex"),
		MattingLayout:         liveAIStudioTestLayoutList(0.1, 0.1, 0.1),
		RuleIds:               types.ListNull(types.StringType),
		Timeouts:              liveAIStudioTestNullTimeouts(),
	}
	object := map[string]interface{}{
		"TemplateName":  "name",
		"MattingType":   "complex",
		"MattingLayout": `"{\"positionX\":\"0.3\",\"positionY\":\"0.3\",\"heightNormalized\":\"0.5\"}"`,
		"MediaLayout":   `{"positionX":"0.2","positionY":"0.2","heightNormalized":"0.6"}`,
	}
	state, diags := liveAIStudioStateFromObject(ctx, "studio-1", object, &prior)
	assert.False(t, diags.HasError())
	assert.Equal(t, liveAIStudioTestLayoutList(0.3, 0.3, 0.5), state.MattingLayout)
	assert.Equal(t, liveAIStudioTestLayoutList(0.2, 0.2, 0.6), state.MediaLayout)

	encoded, err := liveAIStudioLayoutToJSON(state.MediaLayout)
	assert.NoError(t, err)
	assert.Equal(t, `{"PositionX":0.2,"PositionY":0.2,"HeightNormalized":0.6}`, encoded)

	t.Run("empty API media layout object keeps the null prior", func(t *testing.T) {
		emptyMedia := map[string]interface{}{
			"TemplateName":  "name",
			"MattingType":   "complex",
			"MattingLayout": `{"positionX":"0.3","positionY":"0.3","heightNormalized":"0.5"}`,
			"MediaLayout":   `{}`,
		}
		mapped, diags := liveAIStudioStateFromObject(ctx, "studio-1", emptyMedia, &prior)
		assert.False(t, diags.HasError())
		assert.True(t, mapped.MediaLayout.IsNull())
	})
	t.Run("omitted media layout field keeps the null prior", func(t *testing.T) {
		withoutMedia := map[string]interface{}{
			"TemplateName":  "name",
			"MattingType":   "complex",
			"MattingLayout": `{"positionX":"0.3","positionY":"0.3","heightNormalized":"0.5"}`,
		}
		mapped, diags := liveAIStudioStateFromObject(ctx, "studio-1", withoutMedia, &prior)
		assert.False(t, diags.HasError())
		assert.True(t, mapped.MediaLayout.IsNull())
	})
	t.Run("empty API media layout object clears a non-null prior layout", func(t *testing.T) {
		priorWithMedia := prior
		priorWithMedia.MediaLayout = liveAIStudioTestLayoutList(0.2, 0.4, 0.6)
		emptyMedia := map[string]interface{}{
			"TemplateName":  "name",
			"MattingType":   "complex",
			"MattingLayout": `{"positionX":"0.3","positionY":"0.3","heightNormalized":"0.5"}`,
			"MediaLayout":   `{}`,
		}
		mapped, diags := liveAIStudioStateFromObject(ctx, "studio-1", emptyMedia, &priorWithMedia)
		assert.False(t, diags.HasError())
		assert.True(t, mapped.MediaLayout.IsNull())
	})
	t.Run("omitted media layout field keeps a non-null prior layout", func(t *testing.T) {
		priorWithMedia := prior
		priorWithMedia.MediaLayout = liveAIStudioTestLayoutList(0.2, 0.4, 0.6)
		withoutMedia := map[string]interface{}{
			"TemplateName":  "name",
			"MattingType":   "complex",
			"MattingLayout": `{"positionX":"0.3","positionY":"0.3","heightNormalized":"0.5"}`,
		}
		mapped, diags := liveAIStudioStateFromObject(ctx, "studio-1", withoutMedia, &priorWithMedia)
		assert.False(t, diags.HasError())
		assert.Equal(t, priorWithMedia.MediaLayout, mapped.MediaLayout)
	})
	t.Run("non-empty API media layout replaces a prior layout", func(t *testing.T) {
		priorWithMedia := prior
		priorWithMedia.MediaLayout = liveAIStudioTestLayoutList(0.2, 0.4, 0.6)
		changedMedia := map[string]interface{}{
			"TemplateName":  "name",
			"MattingType":   "complex",
			"MattingLayout": `{"positionX":"0.3","positionY":"0.3","heightNormalized":"0.5"}`,
			"MediaLayout":   `{"positionX":"0.1","positionY":"0.1","heightNormalized":"0.3"}`,
		}
		mapped, diags := liveAIStudioStateFromObject(ctx, "studio-1", changedMedia, &priorWithMedia)
		assert.False(t, diags.HasError())
		assert.Equal(t, liveAIStudioTestLayoutList(0.1, 0.1, 0.3), mapped.MediaLayout)
	})
	t.Run("missing MattingLayout is an error even with a prior layout", func(t *testing.T) {
		missingMatting := map[string]interface{}{
			"TemplateName": "name",
			"MattingType":  "complex",
		}
		_, diags := liveAIStudioStateFromObject(ctx, "studio-1", missingMatting, &prior)
		assert.True(t, diags.HasError())
	})
}

func TestUnitAliCloudLiveLiveAIStudioRequestFromPlan(t *testing.T) {
	ctx := context.Background()
	r := &liveAIStudioResource{}
	configureResp := &resource.ConfigureResponse{}
	r.Configure(ctx, resource.ConfigureRequest{ProviderData: &tfclient.AliyunClient{RegionId: "cn-shanghai"}}, configureResp)
	assert.False(t, configureResp.Diagnostics.HasError())

	plan := liveAIStudioResourceModel{
		StudioName:      types.StringValue("name"),
		MattingType:     types.StringValue("complex"),
		MattingLayout:   liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
		MediaType:       types.StringValue("VOD"),
		MediaResourceId: types.StringValue("vid-1"),
		MediaLayout:     liveAIStudioTestLayoutList(0.2, 0.4, 0.6),
		Timeouts:        liveAIStudioTestNullTimeouts(),
	}
	request, err := r.requestFromPlan(plan)
	assert.NoError(t, err)
	assert.Equal(t, "cn-shanghai", request["RegionId"])
	assert.Equal(t, "VOD", request["MediaType"])
	assert.Equal(t, "vid-1", request["MediaResourceId"])
	assert.Equal(t, `{"PositionX":0.3,"PositionY":0.3,"HeightNormalized":0.5}`, request["MattingLayout"])
	assert.Equal(t, `{"PositionX":0.2,"PositionY":0.4,"HeightNormalized":0.6}`, request["MediaLayout"])

	plan.MediaType = types.StringNull()
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "media_layout is not usable without media_type")

	plan.MediaType = types.StringUnknown()
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "media_layout is not usable without media_type")

	plan.MediaType = types.StringValue("VOD")
	plan.MediaLayout = types.ListNull(liveAIStudioLayoutObjectType)
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "media_type is not usable without media_layout")

	plan.MediaLayout = liveAIStudioTestLayoutList(0.2, 0.4, 0.6)
	plan.MediaResourceId = types.StringNull()
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "media_type is not usable without media_resource_id")

	plan.MediaResourceUrl = types.StringValue("https://example.com/material.mp4")
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "media_type is not usable without media_resource_id")
	plan.MediaResourceUrl = types.StringNull()

	plan.MediaType = types.StringNull()
	plan.MediaLayout = types.ListNull(liveAIStudioLayoutObjectType)
	plan.MediaResourceId = types.StringNull()
	request, err = r.requestFromPlan(plan)
	assert.NoError(t, err)
	_, hasMediaLayout := request["MediaLayout"]
	assert.False(t, hasMediaLayout)
	_, hasMediaType := request["MediaType"]
	assert.False(t, hasMediaType)

	plan.BackgroundType = types.StringValue("VOD")
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "background_type is not usable without background_resource_id")

	plan.BackgroundResourceId = types.StringValue("vid-bg")
	request, err = r.requestFromPlan(plan)
	assert.NoError(t, err)
	assert.Equal(t, "VOD", request["BackgroundType"])
	assert.Equal(t, "vid-bg", request["BackgroundResourceId"])

	plan.BackgroundType = types.StringNull()
	plan.BackgroundResourceId = types.StringNull()

	plan.Width = types.Int64Value(1280)
	plan.Height = types.Int64Value(720)
	request, err = r.requestFromPlan(plan)
	assert.NoError(t, err)
	assert.Equal(t, int64(1280), request["Width"])
	assert.Equal(t, int64(720), request["Height"])

	plan.Width = types.Int64Value(640)
	plan.Height = types.Int64Value(1080)
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "unsupported width and height combination")

	plan.Width = types.Int64Value(640)
	plan.Height = types.Int64Null()
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "width and height must be specified together")

	plan.Width = types.Int64Null()
	plan.Height = types.Int64Value(720)
	_, err = r.requestFromPlan(plan)
	assert.ErrorContains(t, err, "width and height must be specified together")
}

func TestUnitAliCloudLiveLiveAIStudioModifyPlanValidation(t *testing.T) {
	ctx := context.Background()
	r := &liveAIStudioResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	modifier, ok := interface{}(r).(resource.ResourceWithModifyPlan)
	if !ok {
		t.Fatal("the resource does not implement ModifyPlan")
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("the schema is not an object type")
	}
	model := func(mediaType types.String, mediaLayout types.List) liveAIStudioResourceModel {
		return liveAIStudioResourceModel{
			Id:                    types.StringNull(),
			StudioName:            types.StringValue("name"),
			Description:           types.StringNull(),
			Width:                 types.Int64Null(),
			Height:                types.Int64Null(),
			BackgroundType:        types.StringNull(),
			BackgroundResourceId:  types.StringNull(),
			BackgroundResourceUrl: types.StringNull(),
			MediaType:             mediaType,
			MediaResourceId:       types.StringValue("vid-1"),
			MediaResourceUrl:      types.StringNull(),
			MediaLayout:           mediaLayout,
			MattingType:           types.StringValue("complex"),
			MattingLayout:         liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
			RuleIds:               types.ListNull(types.StringType),
			Timeouts:              liveAIStudioTestNullTimeouts(),
		}
	}
	encode := func(t *testing.T, value liveAIStudioResourceModel) tftypes.Value {
		t.Helper()
		plan := tfsdk.Plan{Schema: schemaResp.Schema}
		if diags := plan.Set(ctx, value); diags.HasError() {
			t.Fatalf("building the configuration: %v", diags)
		}
		return plan.Raw
	}
	validate := func(t *testing.T, config liveAIStudioResourceModel, stateModel liveAIStudioResourceModel, hasState bool) diag.Diagnostics {
		t.Helper()
		configRaw := encode(t, config)
		state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}
		if hasState {
			state = tfsdk.State{Schema: schemaResp.Schema, Raw: encode(t, stateModel)}
		}
		plan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: configRaw}
		resp := &resource.ModifyPlanResponse{Plan: plan}
		modifier.ModifyPlan(ctx, resource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
			State:  state,
			Plan:   plan,
		}, resp)
		return resp.Diagnostics
	}
	layout := liveAIStudioTestLayoutList(0.2, 0.4, 0.6)
	nullLayout := types.ListNull(liveAIStudioLayoutObjectType)
	nullState := model(types.StringNull(), nullLayout)

	t.Run("create rejects media_layout without media_type", func(t *testing.T) {
		diags := validate(t, model(types.StringNull(), layout), nullState, false)
		if !diags.HasError() {
			t.Fatal("expected a plan error when media_layout is set without media_type")
		}
		assert.Equal(t, "Missing media_type for media_layout", diags.Errors()[0].Summary())
	})
	t.Run("create rejects media_type without media_layout", func(t *testing.T) {
		diags := validate(t, model(types.StringValue("VOD"), nullLayout), nullState, false)
		if !diags.HasError() {
			t.Fatal("expected a plan error when media_type is set without media_layout")
		}
		assert.Equal(t, "Missing media_layout for media_type", diags.Errors()[0].Summary())
	})
	t.Run("create rejects media_type without media_resource_id", func(t *testing.T) {
		config := model(types.StringValue("VOD"), layout)
		config.MediaResourceId = types.StringNull()
		diags := validate(t, config, nullState, false)
		if !diags.HasError() {
			t.Fatal("expected a plan error when media_type is set without media_resource_id")
		}
		assert.Equal(t, "Missing media_resource_id for media_type", diags.Errors()[0].Summary())
	})
	t.Run("create accepts media_layout with media_type", func(t *testing.T) {
		diags := validate(t, model(types.StringValue("VOD"), layout), nullState, false)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("create accepts unknown media_type", func(t *testing.T) {
		diags := validate(t, model(types.StringUnknown(), layout), nullState, false)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("create accepts unset media_layout", func(t *testing.T) {
		diags := validate(t, model(types.StringNull(), nullLayout), nullState, false)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("update keeps a prior media_type and layout", func(t *testing.T) {
		prior := model(types.StringValue("VOD"), layout)
		diags := validate(t, model(types.StringNull(), layout), prior, true)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("update rejects when the prior state has no media_type", func(t *testing.T) {
		diags := validate(t, model(types.StringNull(), layout), nullState, true)
		assert.True(t, diags.HasError())
	})
	t.Run("update rejects when the prior state media_type is empty", func(t *testing.T) {
		diags := validate(t, model(types.StringNull(), layout), model(types.StringValue(""), nullLayout), true)
		assert.True(t, diags.HasError())
	})
	t.Run("update rejects retained media_type when prior media_layout is empty", func(t *testing.T) {
		prior := model(types.StringValue("VOD"), nullLayout)
		config := model(types.StringNull(), nullLayout)
		config.MediaResourceId = types.StringNull()
		diags := validate(t, config, prior, true)
		if !diags.HasError() {
			t.Fatal("expected a plan error when prior media_type has no media_layout")
		}
		assert.Equal(t, "Missing media_layout for media_type", diags.Errors()[0].Summary())
	})
	t.Run("update accepts keeping prior media fields when removed from config", func(t *testing.T) {
		prior := model(types.StringValue("VOD"), layout)
		config := model(types.StringNull(), nullLayout)
		config.MediaResourceId = types.StringNull()
		diags := validate(t, config, prior, true)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("update accepts retained media_type when prior has a material URL", func(t *testing.T) {
		prior := model(types.StringValue("VOD"), layout)
		prior.MediaResourceId = types.StringNull()
		prior.MediaResourceUrl = types.StringValue("https://example.com/material.mp4")
		config := model(types.StringNull(), nullLayout)
		config.MediaResourceId = types.StringNull()
		diags := validate(t, config, prior, true)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("update rejects a media_type change on a URL-only template without a resource id", func(t *testing.T) {
		prior := model(types.StringValue("VOD"), layout)
		prior.MediaResourceId = types.StringNull()
		prior.MediaResourceUrl = types.StringValue("https://example.com/material.mp4")
		config := model(types.StringValue("LIVE"), nullLayout)
		config.MediaResourceId = types.StringNull()
		diags := validate(t, config, prior, true)
		if !diags.HasError() {
			t.Fatal("expected a plan error when a URL-only template changes media_type without a resource id")
		}
		assert.Equal(t, "Missing media_resource_id for media_type", diags.Errors()[0].Summary())
	})
	t.Run("update rejects other changes on a URL-only template without a resource id", func(t *testing.T) {
		prior := model(types.StringValue("VOD"), layout)
		prior.MediaResourceId = types.StringNull()
		prior.MediaResourceUrl = types.StringValue("https://example.com/material.mp4")
		prior.Description = types.StringValue("before")
		config := model(types.StringNull(), nullLayout)
		config.MediaResourceId = types.StringNull()
		config.Description = types.StringValue("after")
		diags := validate(t, config, prior, true)
		if !diags.HasError() {
			t.Fatal("expected a plan error when updating a URL-only template without a resource id")
		}
		assert.Equal(t, "Missing media_resource_id for media_type", diags.Errors()[0].Summary())
	})

	// background dependency validation
	withBackground := func(backgroundType types.String, resourceID types.String, resourceURL types.String) liveAIStudioResourceModel {
		m := model(types.StringNull(), nullLayout)
		m.BackgroundType = backgroundType
		m.BackgroundResourceId = resourceID
		m.BackgroundResourceUrl = resourceURL
		return m
	}
	emptyBackground := withBackground(types.StringNull(), types.StringNull(), types.StringNull())

	t.Run("create rejects background_type without background_resource_id", func(t *testing.T) {
		diags := validate(t, withBackground(types.StringValue("VOD"), types.StringNull(), types.StringNull()), emptyBackground, false)
		if !diags.HasError() {
			t.Fatal("expected a plan error when background_type is set without background_resource_id")
		}
		assert.Equal(t, "Missing background_resource_id for background_type", diags.Errors()[0].Summary())
	})
	t.Run("create accepts background_type with background_resource_id", func(t *testing.T) {
		diags := validate(t, withBackground(types.StringValue("VOD"), types.StringValue("vid-bg"), types.StringNull()), emptyBackground, false)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("create accepts unknown background_type", func(t *testing.T) {
		diags := validate(t, withBackground(types.StringUnknown(), types.StringNull(), types.StringNull()), emptyBackground, false)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("update accepts a no-op plan for a URL-only background template", func(t *testing.T) {
		prior := withBackground(types.StringValue("PIC"), types.StringNull(), types.StringValue("https://example.com/background.png"))
		diags := validate(t, withBackground(types.StringNull(), types.StringNull(), types.StringNull()), prior, true)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("update rejects other changes on a URL-only background template without a resource id", func(t *testing.T) {
		prior := withBackground(types.StringValue("PIC"), types.StringNull(), types.StringValue("https://example.com/background.png"))
		prior.Description = types.StringValue("before")
		config := withBackground(types.StringValue("PIC"), types.StringNull(), types.StringNull())
		config.Description = types.StringValue("after")
		diags := validate(t, config, prior, true)
		if !diags.HasError() {
			t.Fatal("expected a plan error when updating a URL-only background template without a resource id")
		}
		assert.Equal(t, "Missing background_resource_id for background_type", diags.Errors()[0].Summary())
	})
	t.Run("update rejects a background_type change on a URL-only template without a resource id", func(t *testing.T) {
		prior := withBackground(types.StringValue("PIC"), types.StringNull(), types.StringValue("https://example.com/background.png"))
		config := withBackground(types.StringValue("VOD"), types.StringNull(), types.StringNull())
		diags := validate(t, config, prior, true)
		if !diags.HasError() {
			t.Fatal("expected a plan error when a URL-only template changes background_type without a resource id")
		}
		assert.Equal(t, "Missing background_resource_id for background_type", diags.Errors()[0].Summary())
	})
	t.Run("update accepts keeping prior background fields when removed from config", func(t *testing.T) {
		prior := withBackground(types.StringValue("VOD"), types.StringValue("vid-bg"), types.StringNull())
		diags := validate(t, withBackground(types.StringNull(), types.StringNull(), types.StringNull()), prior, true)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})

	// width/height pair validation
	withSize := func(width, height types.Int64) liveAIStudioResourceModel {
		m := model(types.StringNull(), nullLayout)
		m.Width = width
		m.Height = height
		return m
	}
	zeroState := withSize(types.Int64Null(), types.Int64Null())

	t.Run("create accepts unset width and height", func(t *testing.T) {
		diags := validate(t, withSize(types.Int64Null(), types.Int64Null()), zeroState, false)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("create accepts supported width and height pair", func(t *testing.T) {
		diags := validate(t, withSize(types.Int64Value(1280), types.Int64Value(720)), zeroState, false)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
	t.Run("create rejects unsupported width and height pair", func(t *testing.T) {
		diags := validate(t, withSize(types.Int64Value(640), types.Int64Value(1080)), zeroState, false)
		if !diags.HasError() {
			t.Fatal("expected a plan error for an unsupported width/height pair")
		}
		assert.Equal(t, "Unsupported width and height combination", diags.Errors()[0].Summary())
	})
	t.Run("create rejects width without height", func(t *testing.T) {
		diags := validate(t, withSize(types.Int64Value(1280), types.Int64Null()), zeroState, false)
		if !diags.HasError() {
			t.Fatal("expected a plan error for width without height")
		}
		assert.Equal(t, "Missing height for width", diags.Errors()[0].Summary())
	})
	t.Run("create rejects height without width", func(t *testing.T) {
		diags := validate(t, withSize(types.Int64Null(), types.Int64Value(720)), zeroState, false)
		if !diags.HasError() {
			t.Fatal("expected a plan error for height without width")
		}
		assert.Equal(t, "Missing width for height", diags.Errors()[0].Summary())
	})
	t.Run("update rejects single-side change that forms an unsupported pair", func(t *testing.T) {
		prior := withSize(types.Int64Value(1920), types.Int64Value(1080))
		config := withSize(types.Int64Value(640), types.Int64Null())
		diags := validate(t, config, prior, true)
		if !diags.HasError() {
			t.Fatal("expected a plan error for a single-side width change")
		}
		assert.Equal(t, "Unsupported width and height combination", diags.Errors()[0].Summary())
	})
	t.Run("update keeps a supported prior pair when width and height are removed", func(t *testing.T) {
		prior := withSize(types.Int64Value(1920), types.Int64Value(1080))
		config := withSize(types.Int64Null(), types.Int64Null())
		diags := validate(t, config, prior, true)
		assert.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)
	})
}

type liveAIStudioStubCall struct {
	action string
	form   map[string]string
}

// liveAIStudioStubServer serves the Live AI Studio RPC actions over a local
// HTTP endpoint so the real transport, retry policy and state mapping run
// without the cloud.
type liveAIStudioStubError struct {
	status int
	code   string
	data   string
}

type liveAIStudioStubServer struct {
	mu                  sync.Mutex
	templates           []map[string]interface{}
	honorFilters        bool
	notFoundOnMiss      bool
	notFoundActions     map[string]bool
	timeoutActions      map[string]bool
	emptyTimeoutActions map[string]bool
	codedErrors         map[string]liveAIStudioStubError
	delay               time.Duration
	calls               []liveAIStudioStubCall
}

func (s *liveAIStudioStubServer) setTemplates(items []map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.templates = items
}

func (s *liveAIStudioStubServer) setDelay(delay time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.delay = delay
}

func (s *liveAIStudioStubServer) callsFor(action string) []liveAIStudioStubCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]liveAIStudioStubCall, 0, len(s.calls))
	for _, call := range s.calls {
		if call.action == action {
			result = append(result, call)
		}
	}
	return result
}

func (s *liveAIStudioStubServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	form := make(map[string]string, len(r.Form))
	for key, values := range r.Form {
		if len(values) > 0 {
			form[key] = values[0]
		}
	}
	action := form["Action"]

	s.mu.Lock()
	s.calls = append(s.calls, liveAIStudioStubCall{action: action, form: form})
	templates := s.templates
	honorFilters := s.honorFilters
	notFoundOnMiss := s.notFoundOnMiss
	notFoundAction := s.notFoundActions != nil && s.notFoundActions[action]
	timeout := s.timeoutActions != nil && s.timeoutActions[action]
	emptyTimeout := s.emptyTimeoutActions != nil && s.emptyTimeoutActions[action]
	codedError, hasCodedError := s.codedErrors[action]
	delay := s.delay
	s.mu.Unlock()

	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-r.Context().Done():
			return
		}
	}

	if emptyTimeout {
		w.WriteHeader(http.StatusRequestTimeout)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if timeout {
		w.WriteHeader(http.StatusRequestTimeout)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":      action + ".Timeout",
			"Message":   "the request timed out",
			"RequestId": "test-request-id-1",
		})
		return
	}
	if notFoundAction {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Code":      "InvalidConfiguration.NotFound",
			"Message":   "configuration not found",
			"RequestId": "test-request-id-2",
		})
		return
	}
	if hasCodedError {
		status := codedError.status
		if status == 0 {
			status = http.StatusBadRequest
		}
		w.WriteHeader(status)
		payload := map[string]interface{}{
			"Code":      codedError.code,
			"Message":   "coded test failure",
			"RequestId": "test-request-id-coded",
		}
		if codedError.data != "" {
			payload["Data"] = codedError.data
		}
		_ = json.NewEncoder(w).Encode(payload)
		return
	}

	switch action {
	case "DescribeLiveAIStudio":
		items := make([]map[string]interface{}, 0, len(templates))
		items = append(items, templates...)
		if honorFilters {
			filtered := make([]map[string]interface{}, 0, len(items))
			studioID := form["StudioId"]
			studioName := form["StudioName"]
			for _, item := range items {
				if studioID != "" && fmt.Sprint(item["TemplateId"]) != studioID {
					continue
				}
				if studioName != "" && fmt.Sprint(item["TemplateName"]) != studioName {
					continue
				}
				filtered = append(filtered, item)
			}
			items = filtered
			if len(items) == 0 && notFoundOnMiss && (studioID != "" || studioName != "") {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Code":      "InvalidConfiguration.NotFound",
					"Message":   "configuration not found",
					"RequestId": "test-request-id-2",
				})
				return
			}
		}
		page, _ := strconv.Atoi(form["PageNumber"])
		if page < 1 {
			page = 1
		}
		pageSize, _ := strconv.Atoi(form["PageSize"])
		if pageSize < 1 {
			pageSize = 10
		}
		start := (page - 1) * pageSize
		if start > len(items) {
			start = len(items)
		}
		end := start + pageSize
		if end > len(items) {
			end = len(items)
		}
		pageItems := make([]interface{}, 0, end-start)
		for _, item := range items[start:end] {
			pageItems = append(pageItems, item)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId":     "test-request-id-3",
			"Total":         len(items),
			"PageNumber":    page,
			"PageSize":      pageSize,
			"StudioConfigs": map[string]interface{}{"SubtitleConfig": pageItems},
		})
	default:
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "test-request-id-4"})
	}
}

func liveAIStudioStubItem(id, name string, ruleIds ...string) map[string]interface{} {
	rules := make([]interface{}, 0, len(ruleIds))
	for _, rule := range ruleIds {
		rules = append(rules, rule)
	}
	return map[string]interface{}{
		"TemplateId":    id,
		"TemplateName":  name,
		"MattingType":   "complex",
		"MattingLayout": `{"positionX":0.3,"positionY":0.3,"heightNormalized":0.5}`,
		"MediaLayout":   `{}`,
		"RuleIds":       map[string]interface{}{"ruleId": rules},
	}
}

func liveAIStudioStubClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatalf("building the credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("live", strings.TrimPrefix(server.URL, "http://"))
	clientConfig := config.Config{
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-shanghai",
		AccountType:          "test",
		Protocol:             "http",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
	}
	client, err := tfclient.NewClient(&clientConfig)
	if err != nil {
		t.Fatalf("building the client: %s", err)
	}
	return client
}

func liveAIStudioTestResourceWithClient(t *testing.T, client *tfclient.AliyunClient) *liveAIStudioResource {
	t.Helper()
	r := &liveAIStudioResource{}
	resp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func liveAIStudioFastPolicy(policy helper.RetryPolicy) helper.RetryPolicy {
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = 2 * time.Millisecond
	return policy
}

func TestUnitAliCloudLiveLiveAIStudioReadIdentity(t *testing.T) {
	ctx := context.Background()
	stub := &liveAIStudioStubServer{
		honorFilters: true,
		templates: []map[string]interface{}{
			liveAIStudioStubItem("studio-a", "name-a", "rule-a"),
			liveAIStudioStubItem("studio-b", "name-b", "rule-b"),
		},
	}
	server := httptest.NewServer(stub)
	defer server.Close()
	r := liveAIStudioTestResourceWithClient(t, liveAIStudioStubClient(t, server))

	t.Run("querying B while A and B exist returns B with the exact id", func(t *testing.T) {
		got, err := r.readLiveAIStudio(ctx, "studio-b")
		assert.NoError(t, err)
		if assert.NotNil(t, got) {
			assert.Equal(t, "studio-b", got["TemplateId"])
			assert.Equal(t, "name-b", got["TemplateName"])
		}
		calls := stub.callsFor("DescribeLiveAIStudio")
		if assert.NotEmpty(t, calls) {
			last := calls[len(calls)-1].form
			assert.Equal(t, "studio-b", last["StudioId"])
			assert.Equal(t, "50", last["PageSize"])
		}
	})

	t.Run("querying a missing template returns nil while A still exists", func(t *testing.T) {
		got, err := r.readLiveAIStudio(ctx, "studio-c")
		assert.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("a NotFound response maps to absent without affecting other templates", func(t *testing.T) {
		stub.mu.Lock()
		stub.notFoundOnMiss = true
		stub.mu.Unlock()
		missing, err := r.readLiveAIStudio(ctx, "studio-c")
		assert.NoError(t, err)
		assert.Nil(t, missing)
		stillThere, err := r.readLiveAIStudio(ctx, "studio-a")
		assert.NoError(t, err)
		if assert.NotNil(t, stillThere) {
			assert.Equal(t, "studio-a", stillThere["TemplateId"])
		}
		stub.mu.Lock()
		stub.notFoundOnMiss = false
		stub.mu.Unlock()
	})

	t.Run("deleting B leaves A visible and B absent", func(t *testing.T) {
		stub.setTemplates([]map[string]interface{}{liveAIStudioStubItem("studio-a", "name-a", "rule-a")})
		deleted, err := r.readLiveAIStudio(ctx, "studio-b")
		assert.NoError(t, err)
		assert.Nil(t, deleted)
		remaining, err := r.readLiveAIStudio(ctx, "studio-a")
		assert.NoError(t, err)
		if assert.NotNil(t, remaining) {
			assert.Equal(t, "studio-a", remaining["TemplateId"])
		}
	})
}

func TestUnitAliCloudLiveLiveAIStudioReadIdentityAcrossPages(t *testing.T) {
	ctx := context.Background()
	templates := make([]map[string]interface{}, 0, 120)
	for i := 0; i < 120; i++ {
		templates = append(templates, liveAIStudioStubItem(
			fmt.Sprintf("studio-%03d", i),
			fmt.Sprintf("name-%03d", i),
			fmt.Sprintf("rule-%03d", i),
		))
	}
	stub := &liveAIStudioStubServer{honorFilters: false, templates: templates}
	server := httptest.NewServer(stub)
	defer server.Close()
	r := liveAIStudioTestResourceWithClient(t, liveAIStudioStubClient(t, server))

	t.Run("a target on a later page is matched by TemplateId", func(t *testing.T) {
		got, err := r.readLiveAIStudio(ctx, "studio-110")
		assert.NoError(t, err)
		if assert.NotNil(t, got) {
			assert.Equal(t, "studio-110", got["TemplateId"])
			assert.Equal(t, "name-110", got["TemplateName"])
		}
		calls := stub.callsFor("DescribeLiveAIStudio")
		if assert.Len(t, calls, 3) {
			for index, call := range calls {
				assert.Equal(t, "studio-110", call.form["StudioId"], "every page must keep the exact StudioId filter")
				assert.Equal(t, "50", call.form["PageSize"])
				assert.Equal(t, strconv.Itoa(index+1), call.form["PageNumber"])
			}
		}
	})

	t.Run("a target missing from every page returns nil even when other templates exist", func(t *testing.T) {
		before := len(stub.callsFor("DescribeLiveAIStudio"))
		got, err := r.readLiveAIStudio(ctx, "studio-missing")
		assert.NoError(t, err)
		assert.Nil(t, got)
		calls := stub.callsFor("DescribeLiveAIStudio")
		assert.Equal(t, before+3, len(calls))
	})
}

func TestUnitAliCloudLiveLiveAIStudioUpdatePersistsDescribeRuleIds(t *testing.T) {
	ctx := context.Background()
	stub := &liveAIStudioStubServer{
		honorFilters: true,
		templates: []map[string]interface{}{
			liveAIStudioStubItem("studio-1", "name", "rule-B"),
		},
	}
	server := httptest.NewServer(stub)
	defer server.Close()
	r := liveAIStudioTestResourceWithClient(t, liveAIStudioStubClient(t, server))

	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("the schema is not an object type")
	}

	prior := liveAIStudioResourceModel{
		Id:                    types.StringValue("studio-1"),
		StudioName:            types.StringValue("name"),
		Description:           types.StringValue("before"),
		Width:                 types.Int64Value(1280),
		Height:                types.Int64Value(720),
		BackgroundType:        types.StringNull(),
		BackgroundResourceId:  types.StringNull(),
		BackgroundResourceUrl: types.StringNull(),
		MediaType:             types.StringNull(),
		MediaResourceId:       types.StringNull(),
		MediaResourceUrl:      types.StringNull(),
		MediaLayout:           types.ListNull(liveAIStudioLayoutObjectType),
		MattingType:           types.StringValue("complex"),
		MattingLayout:         liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
		RuleIds:               types.ListValueMust(types.StringType, []attr.Value{types.StringValue("rule-A")}),
		Timeouts:              liveAIStudioTestNullTimeouts(),
	}
	planned := prior
	planned.Description = types.StringValue("after")
	planned.RuleIds = types.ListUnknown(types.StringType)

	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(ctx, prior); diags.HasError() {
		t.Fatalf("building the prior state: %v", diags)
	}
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, planned); diags.HasError() {
		t.Fatalf("building the update plan: %v", diags)
	}
	resp := resource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("update returned diagnostics: %v", resp.Diagnostics)
	}

	var got liveAIStudioResourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading the updated state: %v", diags)
	}
	rules := make([]string, 0, len(got.RuleIds.Elements()))
	for _, element := range got.RuleIds.Elements() {
		value, ok := element.(types.String)
		if !ok {
			t.Fatalf("unexpected rule_ids element type %T", element)
		}
		rules = append(rules, value.ValueString())
	}
	assert.Equal(t, []string{"rule-B"}, rules, "Update must persist the post-update Describe rule_ids instead of the stale prior value")
	assert.Equal(t, "after", got.Description.ValueString())

	modifyCalls := stub.callsFor("ModifyLiveAIStudio")
	if assert.Len(t, modifyCalls, 1) {
		assert.Equal(t, "name", modifyCalls[0].form["StudioName"])
	}
}

func TestUnitAliCloudLiveLiveAIStudioActionTimeoutsUseBoundedInfraBudget(t *testing.T) {
	ctx := context.Background()
	stub := &liveAIStudioStubServer{
		timeoutActions: map[string]bool{
			"DescribeLiveAIStudio": true,
			"ModifyLiveAIStudio":   true,
			"DeleteLiveAIStudio":   true,
		},
	}
	server := httptest.NewServer(stub)
	defer server.Close()
	client := liveAIStudioStubClient(t, server)

	testCases := []struct {
		name         string
		action       string
		policy       helper.RetryPolicy
		wantAttempts int
	}{
		{name: "describe timeout uses the bounded read budget", action: "DescribeLiveAIStudio", policy: helper.DefaultReadPolicy().WithActionTimeoutRetries(), wantAttempts: 4},
		{name: "modify timeout uses the bounded write budget", action: "ModifyLiveAIStudio", policy: helper.DefaultWritePolicy().WithActionTimeoutRetries(), wantAttempts: 4},
		{name: "delete timeout uses the bounded write budget", action: "DeleteLiveAIStudio", policy: helper.DefaultWritePolicy().WithActionTimeoutRetries(), wantAttempts: 4},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := liveAIStudioRpcPost(ctx, client, tc.action, map[string]interface{}{"RegionId": "cn-shanghai"}, liveAIStudioFastPolicy(tc.policy))
			assert.Error(t, err)
			var sdkErr *tea.SDKError
			if assert.ErrorAs(t, err, &sdkErr) {
				assert.Equal(t, tc.action+".Timeout", tea.StringValue(sdkErr.Code))
				assert.Equal(t, 408, tea.IntValue(sdkErr.StatusCode))
			}
			assert.Equal(t, tc.wantAttempts, len(stub.callsFor(tc.action)))
		})
	}
}

func TestUnitAliCloudLiveLiveAIStudioUndecodableActionTimeouts(t *testing.T) {
	ctx := context.Background()
	stub := &liveAIStudioStubServer{
		emptyTimeoutActions: map[string]bool{
			"DescribeLiveAIStudio": true,
			"ModifyLiveAIStudio":   true,
			"DeleteLiveAIStudio":   true,
			"CreateLiveAIStudio":   true,
		},
	}
	server := httptest.NewServer(stub)
	defer server.Close()
	client := liveAIStudioStubClient(t, server)

	t.Run("opt-in policy retries undecodable 408 responses", func(t *testing.T) {
		testCases := []struct {
			name         string
			action       string
			policy       helper.RetryPolicy
			wantAttempts int
		}{
			{name: "describe", action: "DescribeLiveAIStudio", policy: helper.DefaultReadPolicy().WithActionTimeoutRetries(), wantAttempts: 4},
			{name: "modify", action: "ModifyLiveAIStudio", policy: helper.DefaultWritePolicy().WithActionTimeoutRetries(), wantAttempts: 4},
			{name: "delete", action: "DeleteLiveAIStudio", policy: helper.DefaultWritePolicy().WithActionTimeoutRetries(), wantAttempts: 4},
		}
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := liveAIStudioRpcPost(ctx, client, tc.action, map[string]interface{}{"RegionId": "cn-shanghai"}, liveAIStudioFastPolicy(tc.policy))
				assert.Error(t, err)
				var unreadable *tfclient.UnreadableResponseError
				if assert.ErrorAs(t, err, &unreadable) {
					assert.Equal(t, 408, unreadable.StatusCode)
				}
				assert.Equal(t, tc.wantAttempts, len(stub.callsFor(tc.action)))
			})
		}
	})

	t.Run("default write policy does not retry undecodable 408 responses", func(t *testing.T) {
		before := len(stub.callsFor("ModifyLiveAIStudio"))
		_, err := liveAIStudioRpcPost(ctx, client, "ModifyLiveAIStudio", map[string]interface{}{"RegionId": "cn-shanghai"}, liveAIStudioFastPolicy(helper.DefaultWritePolicy()))
		assert.Error(t, err)
		assert.Equal(t, before+1, len(stub.callsFor("ModifyLiveAIStudio")))
	})

	t.Run("create reports an unknown outcome for undecodable 408 responses", func(t *testing.T) {
		r := liveAIStudioTestResourceWithClient(t, client)
		schemaResp := &resource.SchemaResponse{}
		r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
		if schemaResp.Diagnostics.HasError() {
			t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
		}
		objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
		if !ok {
			t.Fatal("the schema is not an object type")
		}
		planned := liveAIStudioResourceModel{
			Id:                    types.StringNull(),
			StudioName:            types.StringValue("name"),
			Description:           types.StringNull(),
			Width:                 types.Int64Null(),
			Height:                types.Int64Null(),
			BackgroundType:        types.StringNull(),
			BackgroundResourceId:  types.StringNull(),
			BackgroundResourceUrl: types.StringNull(),
			MediaType:             types.StringNull(),
			MediaResourceId:       types.StringNull(),
			MediaResourceUrl:      types.StringNull(),
			MediaLayout:           types.ListNull(liveAIStudioLayoutObjectType),
			MattingType:           types.StringValue("complex"),
			MattingLayout:         liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
			RuleIds:               types.ListNull(types.StringType),
			Timeouts:              liveAIStudioTestNullTimeouts(),
		}
		plan := tfsdk.Plan{Schema: schemaResp.Schema}
		if diags := plan.Set(ctx, planned); diags.HasError() {
			t.Fatalf("building the create plan: %v", diags)
		}
		before := len(stub.callsFor("CreateLiveAIStudio"))
		resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Create(ctx, resource.CreateRequest{Plan: plan, Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("expected an error diagnostic for an undecodable 408 create")
		}
		detail := resp.Diagnostics.Errors()[0].Detail()
		assert.Contains(t, detail, "the create result is unknown")
		assert.Contains(t, detail, "DescribeLiveAIStudio")
		assert.Contains(t, detail, "import")
		assert.Equal(t, before+1, len(stub.callsFor("CreateLiveAIStudio")), "the non-idempotent create must not be retried")
	})
}

func TestUnitAliCloudLiveLiveAIStudioReadClearsAbsentDimensions(t *testing.T) {
	ctx := context.Background()
	prior := &liveAIStudioResourceModel{
		Id:            types.StringValue("studio-1"),
		StudioName:    types.StringValue("name"),
		Description:   types.StringNull(),
		Width:         types.Int64Value(1280),
		Height:        types.Int64Value(720),
		MattingType:   types.StringValue("complex"),
		MattingLayout: liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
		MediaLayout:   types.ListNull(liveAIStudioLayoutObjectType),
		RuleIds:       types.ListNull(types.StringType),
		Timeouts:      liveAIStudioTestNullTimeouts(),
	}

	t.Run("omitted dimensions clear the prior values", func(t *testing.T) {
		object := liveAIStudioStubItem("studio-1", "name", "rule-a")
		state, diags := liveAIStudioStateFromObject(ctx, "studio-1", object, prior)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.True(t, state.Width.IsNull(), "an omitted Width must clear the prior value")
		assert.True(t, state.Height.IsNull(), "an omitted Height must clear the prior value")
	})

	t.Run("empty string dimensions clear the prior values", func(t *testing.T) {
		object := liveAIStudioStubItem("studio-1", "name", "rule-a")
		object["Width"] = ""
		object["Height"] = ""
		state, diags := liveAIStudioStateFromObject(ctx, "studio-1", object, prior)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.True(t, state.Width.IsNull(), "an empty Width must clear the prior value")
		assert.True(t, state.Height.IsNull(), "an empty Height must clear the prior value")
	})

	t.Run("reported dimensions replace the prior values", func(t *testing.T) {
		object := liveAIStudioStubItem("studio-1", "name", "rule-a")
		object["Width"] = "1920"
		object["Height"] = "1080"
		state, diags := liveAIStudioStateFromObject(ctx, "studio-1", object, prior)
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		assert.Equal(t, types.Int64Value(1920), state.Width)
		assert.Equal(t, types.Int64Value(1080), state.Height)
	})
}

func TestUnitAliCloudLiveLiveAIStudioRpcPostHonorsOperationDeadline(t *testing.T) {
	ctx := context.Background()
	stub := &liveAIStudioStubServer{}
	server := httptest.NewServer(stub)
	defer server.Close()
	client := liveAIStudioStubClient(t, server)
	request := map[string]interface{}{"RegionId": "cn-shanghai"}

	t.Run("an expired deadline sends no request", func(t *testing.T) {
		expired, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
		defer cancel()
		_, err := liveAIStudioRpcPost(expired, client, "DescribeLiveAIStudio", request, liveAIStudioFastPolicy(helper.DefaultReadPolicy()))
		assert.True(t, errors.Is(err, tfclient.ErrRpcRequestNotSent))
		assert.Empty(t, stub.callsFor("DescribeLiveAIStudio"))
	})

	t.Run("an in-flight attempt stops at the single operation deadline", func(t *testing.T) {
		stub.setDelay(2 * time.Second)
		defer stub.setDelay(0)
		opCtx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, err := liveAIStudioRpcPost(opCtx, client, "DescribeLiveAIStudio", request, liveAIStudioFastPolicy(helper.DefaultReadPolicy()))
		elapsed := time.Since(start)
		assert.Error(t, err)
		assert.Less(t, elapsed, 1500*time.Millisecond)
		assert.Equal(t, 1, len(stub.callsFor("DescribeLiveAIStudio")))
	})
}

func TestUnitAliCloudLiveLiveAIStudioCRUDRequiresExactNotFound(t *testing.T) {
	ctx := context.Background()
	buildState := func(t *testing.T, r *liveAIStudioResource) (tfsdk.State, tfsdk.Plan, resource.SchemaResponse) {
		t.Helper()
		schemaResp := &resource.SchemaResponse{}
		r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
		if schemaResp.Diagnostics.HasError() {
			t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
		}
		prior := liveAIStudioResourceModel{
			Id:                    types.StringValue("studio-missing"),
			StudioName:            types.StringValue("name"),
			Description:           types.StringNull(),
			Width:                 types.Int64Null(),
			Height:                types.Int64Null(),
			BackgroundType:        types.StringNull(),
			BackgroundResourceId:  types.StringNull(),
			BackgroundResourceUrl: types.StringNull(),
			MediaType:             types.StringNull(),
			MediaResourceId:       types.StringNull(),
			MediaResourceUrl:      types.StringNull(),
			MediaLayout:           types.ListNull(liveAIStudioLayoutObjectType),
			MattingType:           types.StringValue("complex"),
			MattingLayout:         liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
			RuleIds:               types.ListNull(types.StringType),
			Timeouts:              liveAIStudioTestNullTimeouts(),
		}
		state := tfsdk.State{Schema: schemaResp.Schema}
		if diags := state.Set(ctx, prior); diags.HasError() {
			t.Fatalf("building the prior state: %v", diags)
		}
		planned := prior
		planned.Description = types.StringValue("changed")
		plan := tfsdk.Plan{Schema: schemaResp.Schema}
		if diags := plan.Set(ctx, planned); diags.HasError() {
			t.Fatalf("building the update plan: %v", diags)
		}
		return state, plan, *schemaResp
	}

	t.Run("read removes state only for the exact NotFound code", func(t *testing.T) {
		stub := &liveAIStudioStubServer{notFoundActions: map[string]bool{"DescribeLiveAIStudio": true}}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAIStudioTestResourceWithClient(t, liveAIStudioStubClient(t, server))
		state, _, _ := buildState(t, r)
		resp := resource.ReadResponse{State: state}
		r.Read(ctx, resource.ReadRequest{State: state}, &resp)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		assert.True(t, resp.State.Raw.IsNull())
	})

	for _, tc := range []struct {
		name string
		code string
		data string
	}{
		{name: "prefix business code", code: "InvalidConfiguration"},
		{name: "data substring only", code: "PermissionDenied", data: "InvalidConfiguration.NotFound"},
		{name: "permission denied", code: "PermissionDenied"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			coded := liveAIStudioStubError{status: http.StatusBadRequest, code: tc.code, data: tc.data}
			stub := &liveAIStudioStubServer{codedErrors: map[string]liveAIStudioStubError{
				"DescribeLiveAIStudio": coded,
				"ModifyLiveAIStudio":   coded,
				"DeleteLiveAIStudio":   coded,
			}}
			server := httptest.NewServer(stub)
			defer server.Close()
			r := liveAIStudioTestResourceWithClient(t, liveAIStudioStubClient(t, server))
			state, plan, schemaResp := buildState(t, r)

			readResp := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &readResp)
			assert.True(t, readResp.Diagnostics.HasError(), "Read must propagate a non-NotFound error")
			assert.False(t, readResp.State.Raw.IsNull(), "Read must not remove live state for an approximate code")

			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			if !ok {
				t.Fatal("the schema is not an object type")
			}
			updateResp := resource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
			r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &updateResp)
			if assert.True(t, updateResp.Diagnostics.HasError(), "Update must propagate a non-NotFound error") {
				assert.Contains(t, updateResp.Diagnostics.Errors()[0].Summary(), "calling ModifyLiveAIStudio")
				assert.NotContains(t, updateResp.Diagnostics.Errors()[0].Summary(), "no longer exists")
			}

			deleteResp := resource.DeleteResponse{}
			r.Delete(ctx, resource.DeleteRequest{State: state}, &deleteResp)
			assert.True(t, deleteResp.Diagnostics.HasError(), "Delete must not report success for an approximate code")
			assert.Len(t, stub.callsFor("DescribeLiveAIStudio"), 1)
			assert.Len(t, stub.callsFor("ModifyLiveAIStudio"), 1)
			assert.Len(t, stub.callsFor("DeleteLiveAIStudio"), 1)
		})
	}
}

func TestUnitAliCloudLiveLiveAIStudioUpdateAndDeleteNotFoundBranches(t *testing.T) {
	ctx := context.Background()
	stub := &liveAIStudioStubServer{
		notFoundActions: map[string]bool{
			"ModifyLiveAIStudio": true,
			"DeleteLiveAIStudio": true,
		},
	}
	server := httptest.NewServer(stub)
	defer server.Close()
	r := liveAIStudioTestResourceWithClient(t, liveAIStudioStubClient(t, server))

	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("the schema is not an object type")
	}
	prior := liveAIStudioResourceModel{
		Id:                    types.StringValue("studio-missing"),
		StudioName:            types.StringValue("name"),
		Description:           types.StringNull(),
		Width:                 types.Int64Null(),
		Height:                types.Int64Null(),
		BackgroundType:        types.StringNull(),
		BackgroundResourceId:  types.StringNull(),
		BackgroundResourceUrl: types.StringNull(),
		MediaType:             types.StringNull(),
		MediaResourceId:       types.StringNull(),
		MediaResourceUrl:      types.StringNull(),
		MediaLayout:           types.ListNull(liveAIStudioLayoutObjectType),
		MattingType:           types.StringValue("complex"),
		MattingLayout:         liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
		RuleIds:               types.ListNull(types.StringType),
		Timeouts:              liveAIStudioTestNullTimeouts(),
	}
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(ctx, prior); diags.HasError() {
		t.Fatalf("building the prior state: %v", diags)
	}

	t.Run("update removes a template that disappeared", func(t *testing.T) {
		planned := prior
		planned.Description = types.StringValue("changed")
		plan := tfsdk.Plan{Schema: schemaResp.Schema}
		if diags := plan.Set(ctx, planned); diags.HasError() {
			t.Fatalf("building the update plan: %v", diags)
		}
		resp := resource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
		r.Update(ctx, resource.UpdateRequest{Plan: plan, State: state}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("a vanished template must return an actionable error on update instead of a silent empty state")
		}
		errors := resp.Diagnostics.Errors()
		if assert.NotEmpty(t, errors) {
			assert.Contains(t, errors[0].Summary(), "no longer exists")
			assert.Contains(t, errors[0].Detail(), "Refresh or re-plan")
			assert.Contains(t, errors[0].Detail(), "InvalidConfiguration.NotFound")
		}
	})

	t.Run("delete tolerates a template that disappeared", func(t *testing.T) {
		resp := resource.DeleteResponse{}
		r.Delete(ctx, resource.DeleteRequest{State: state}, &resp)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
		assert.Len(t, stub.callsFor("DeleteLiveAIStudio"), 1)
	})
}

func TestUnitAliCloudLiveLiveAIStudioReadIdentityPaginationLimit(t *testing.T) {
	ctx := context.Background()
	buildTemplates := func(count int) []map[string]interface{} {
		templates := make([]map[string]interface{}, 0, count)
		for i := 0; i < count; i++ {
			templates = append(templates, liveAIStudioStubItem(
				fmt.Sprintf("studio-%05d", i),
				fmt.Sprintf("name-%05d", i),
				fmt.Sprintf("rule-%05d", i),
			))
		}
		return templates
	}

	t.Run("a full final page without completion is an error instead of absent", func(t *testing.T) {
		stub := &liveAIStudioStubServer{honorFilters: false, templates: buildTemplates(5001)}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAIStudioTestResourceWithClient(t, liveAIStudioStubClient(t, server))

		got, err := r.readLiveAIStudio(ctx, "studio-missing")
		assert.Nil(t, got)
		assert.ErrorContains(t, err, "pagination limit")
		assert.Len(t, stub.callsFor("DescribeLiveAIStudio"), liveAIStudioMaxPages)
	})

	t.Run("the last complete page is not truncated when Total confirms completion", func(t *testing.T) {
		stub := &liveAIStudioStubServer{honorFilters: false, templates: buildTemplates(5000)}
		server := httptest.NewServer(stub)
		defer server.Close()
		r := liveAIStudioTestResourceWithClient(t, liveAIStudioStubClient(t, server))

		got, err := r.readLiveAIStudio(ctx, "studio-04999")
		assert.NoError(t, err)
		if assert.NotNil(t, got) {
			assert.Equal(t, "studio-04999", got["TemplateId"])
		}
		missing, err := r.readLiveAIStudio(ctx, "studio-missing")
		assert.NoError(t, err)
		assert.Nil(t, missing)
	})
}

func TestUnitAliCloudLiveLiveAIStudioRuleIdsPlanModifier(t *testing.T) {
	ctx := context.Background()
	r := &liveAIStudioResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("the schema is not an object type")
	}
	attribute, ok := schemaResp.Schema.Attributes["rule_ids"].(schema.ListAttribute)
	if !ok || len(attribute.PlanModifiers) != 1 {
		t.Fatal("the rule_ids attribute does not carry the expected plan modifier")
	}

	emptyRules := types.ListValueMust(types.StringType, []attr.Value{})
	makeModel := func(description types.String, ruleIDs types.List) liveAIStudioResourceModel {
		return liveAIStudioResourceModel{
			Id:                    types.StringValue("studio-1"),
			StudioName:            types.StringValue("name"),
			Description:           description,
			Width:                 types.Int64Null(),
			Height:                types.Int64Null(),
			BackgroundType:        types.StringNull(),
			BackgroundResourceId:  types.StringNull(),
			BackgroundResourceUrl: types.StringNull(),
			MediaType:             types.StringNull(),
			MediaResourceId:       types.StringNull(),
			MediaResourceUrl:      types.StringNull(),
			MediaLayout:           types.ListNull(liveAIStudioLayoutObjectType),
			MattingType:           types.StringValue("complex"),
			MattingLayout:         liveAIStudioTestLayoutList(0.3, 0.3, 0.5),
			RuleIds:               ruleIDs,
			Timeouts:              liveAIStudioTestNullTimeouts(),
		}
	}
	configModel := makeModel(types.StringNull(), types.ListNull(types.StringType))
	configModel.Id = types.StringNull()

	build := func(t *testing.T, configValue liveAIStudioResourceModel, stateValue liveAIStudioResourceModel, hasState bool) (tfsdk.Config, tfsdk.State) {
		t.Helper()
		configPlan := tfsdk.Plan{Schema: schemaResp.Schema}
		if diags := configPlan.Set(ctx, configValue); diags.HasError() {
			t.Fatalf("building the configuration: %v", diags)
		}
		config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configPlan.Raw}
		state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}
		if hasState {
			if diags := state.Set(ctx, stateValue); diags.HasError() {
				t.Fatalf("building the prior state: %v", diags)
			}
		}
		return config, state
	}
	applyRuleIds := func(t *testing.T, config tfsdk.Config, state tfsdk.State) types.List {
		t.Helper()
		req := planmodifier.ListRequest{
			Path:        path.Root("rule_ids"),
			Config:      config,
			State:       state,
			ConfigValue: types.ListNull(types.StringType),
			StateValue:  types.ListValueMust(types.StringType, []attr.Value{}),
			PlanValue:   types.ListUnknown(types.StringType),
		}
		resp := &planmodifier.ListResponse{PlanValue: req.PlanValue}
		for _, modifier := range attribute.PlanModifiers {
			modifier.PlanModifyList(ctx, req, resp)
			req.PlanValue = resp.PlanValue
		}
		return resp.PlanValue
	}

	t.Run("unchanged configuration restores the prior rule_ids", func(t *testing.T) {
		prior := makeModel(types.StringNull(), emptyRules)
		config, state := build(t, configModel, prior, true)
		got := applyRuleIds(t, config, state)
		assert.False(t, got.IsUnknown())
		assert.Equal(t, emptyRules, got)
	})

	t.Run("a changed configuration keeps rule_ids unknown", func(t *testing.T) {
		changedConfig := configModel
		changedConfig.Description = types.StringValue("changed")
		prior := makeModel(types.StringNull(), emptyRules)
		config, state := build(t, changedConfig, prior, true)
		got := applyRuleIds(t, config, state)
		assert.True(t, got.IsUnknown())
	})

	t.Run("a changed width keeps rule_ids unknown", func(t *testing.T) {
		changedConfig := configModel
		changedConfig.Width = types.Int64Value(1920)
		prior := makeModel(types.StringNull(), emptyRules)
		config, state := build(t, changedConfig, prior, true)
		got := applyRuleIds(t, config, state)
		assert.True(t, got.IsUnknown())
	})

	t.Run("a create plan keeps rule_ids unknown", func(t *testing.T) {
		prior := makeModel(types.StringNull(), emptyRules)
		config, state := build(t, configModel, prior, false)
		got := applyRuleIds(t, config, state)
		assert.True(t, got.IsUnknown())
	})

	t.Run("high-precision HCL layout numbers still match the prior state", func(t *testing.T) {
		parseNumber := func(text string) *big.Float {
			value, _, err := big.ParseFloat(text, 10, 512, big.ToNearestEven)
			if err != nil {
				t.Fatalf("parsing %s: %s", text, err)
			}
			return value
		}
		rawObjectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
		if !ok {
			t.Fatal("the schema is not an object type")
		}
		layoutType, ok := rawObjectType.AttributeTypes["matting_layout"].(tftypes.List)
		if !ok {
			t.Fatal("matting_layout is not a list type")
		}
		layoutObjectType, ok := layoutType.ElementType.(tftypes.Object)
		if !ok {
			t.Fatal("matting_layout element is not an object type")
		}
		highPrecisionLayout := tftypes.NewValue(layoutType, []tftypes.Value{
			tftypes.NewValue(layoutObjectType, map[string]tftypes.Value{
				"position_x":        tftypes.NewValue(tftypes.Number, parseNumber("0.3")),
				"position_y":        tftypes.NewValue(tftypes.Number, parseNumber("0.3")),
				"height_normalized": tftypes.NewValue(tftypes.Number, parseNumber("0.5")),
			}),
		})
		configRaw := liveAIStudioTestObject(t, ctx, schemaResp, map[string]tftypes.Value{
			"studio_name":    tftypes.NewValue(tftypes.String, "name"),
			"matting_type":   tftypes.NewValue(tftypes.String, "complex"),
			"matting_layout": highPrecisionLayout,
		})
		config := tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw}
		prior := makeModel(types.StringNull(), emptyRules)
		state := tfsdk.State{Schema: schemaResp.Schema}
		if diags := state.Set(ctx, prior); diags.HasError() {
			t.Fatalf("building the prior state: %v", diags)
		}
		got := applyRuleIds(t, config, state)
		assert.False(t, got.IsUnknown(), "HCL high-precision layout numbers must match the float64 prior state")
		assert.Equal(t, emptyRules, got)
	})
}
