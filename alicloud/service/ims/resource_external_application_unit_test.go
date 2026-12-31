package ims

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func stringScopeSet(names ...string) types.Set {
	elements := make([]attr.Value, 0, len(names))
	for _, name := range names {
		elements = append(elements, types.StringValue(name))
	}
	return types.SetValueMust(types.StringType, elements)
}

func TestUnitExternalApplicationNotExistUsesExactBusinessCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{
			name: "exact business code",
			err:  &tea.SDKError{Code: tea.String(externalApplicationNotExistCode)},
			want: true,
		},
		{
			name: "wrapped exact business code",
			err:  errs.WrapErrorf(&tea.SDKError{Code: tea.String(externalApplicationNotExistCode)}, "wrapped"),
			want: true,
		},
		{
			name: "404 with another business code",
			err:  &tea.SDKError{Code: tea.String("InvalidApi.NotFoundEndpoint"), StatusCode: tea.Int(404)},
			want: false,
		},
		{
			name: "message containing NotFound",
			err:  &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("the app EntityNotExist.ExternalApplication was NotFound")},
			want: false,
		},
		{
			name: "plain error",
			err:  errors.New("404 Not Found"),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isExternalApplicationNotExist(tt.err); got != tt.want {
				t.Fatalf("isExternalApplicationNotExist() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnitExternalApplicationScopesFromObject(t *testing.T) {
	scope := func(name string) map[string]interface{} {
		return map[string]interface{}{"Name": name}
	}
	tests := []struct {
		name    string
		object  map[string]interface{}
		want    []string
		wantErr bool
	}{
		{
			name: "array of scopes",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{
						"PredefinedScope": []interface{}{scope("openid"), scope("aliuid")},
					},
				},
			},
			want: []string{"openid", "aliuid"},
		},
		{
			name: "single scope object",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{
						"PredefinedScope": scope("openid"),
					},
				},
			},
			want: []string{"openid"},
		},
		{
			name: "empty scope array",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{
						"PredefinedScope": []interface{}{},
					},
				},
			},
			want: nil,
		},
		{
			name:    "missing delegated scope",
			object:  map[string]interface{}{"DisplayName": "app"},
			wantErr: true,
		},
		{
			name: "missing predefined scopes",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{},
			},
			wantErr: true,
		},
		{
			name: "missing predefined scope key",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{},
				},
			},
			wantErr: true,
		},
		{
			name: "null predefined scope",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{
						"PredefinedScope": nil,
					},
				},
			},
			wantErr: true,
		},
		{
			name: "array element is not an object",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{
						"PredefinedScope": []interface{}{"openid"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "array element misses name",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{
						"PredefinedScope": []interface{}{map[string]interface{}{"Description": "no name"}},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "single object misses name",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{
						"PredefinedScope": map[string]interface{}{"Description": "no name"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "unexpected predefined scope type",
			object: map[string]interface{}{
				"DelegatedScope": map[string]interface{}{
					"PredefinedScopes": map[string]interface{}{
						"PredefinedScope": "openid",
					},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := externalApplicationScopesFromObject(tt.object)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got set %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			gotNames := make([]string, 0)
			for _, element := range got.Elements() {
				name, ok := element.(types.String)
				if !ok {
					t.Fatalf("unexpected element type %T", element)
				}
				gotNames = append(gotNames, name.ValueString())
			}
			if len(gotNames) != len(tt.want) {
				t.Fatalf("scopes = %v, want %v", gotNames, tt.want)
			}
			for _, want := range tt.want {
				found := false
				for _, name := range gotNames {
					if name == want {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("scopes = %v, missing %q", gotNames, want)
				}
			}
		})
	}
}

func TestUnitExternalApplicationDesiredScopes(t *testing.T) {
	unknownElementSet := types.SetValueMust(types.StringType, []attr.Value{types.StringUnknown()})
	tests := []struct {
		name       string
		planScopes types.Set
		config     types.Set
		want       types.Set
		wantErr    bool
	}{
		{
			// The configured value can still be unknown in the planned state at
			// apply time; the resolved configuration value must drive the write.
			name:       "resolved config preferred over unknown plan",
			planScopes: types.SetUnknown(types.StringType),
			config:     stringScopeSet("openid", "aliuid"),
			want:       stringScopeSet("openid", "aliuid"),
		},
		{
			name:       "resolved config missing openid is rejected",
			planScopes: types.SetUnknown(types.StringType),
			config:     stringScopeSet("aliuid"),
			wantErr:    true,
		},
		{
			name:       "null config keeps planned prior state",
			planScopes: stringScopeSet("openid", "aliuid"),
			config:     types.SetNull(types.StringType),
			want:       stringScopeSet("openid", "aliuid"),
		},
		{
			name:       "null config keeps unknown planned value",
			planScopes: types.SetUnknown(types.StringType),
			config:     types.SetNull(types.StringType),
			want:       types.SetUnknown(types.StringType),
		},
		{
			name:       "unknown configured value is rejected at apply",
			planScopes: types.SetUnknown(types.StringType),
			config:     types.SetUnknown(types.StringType),
			wantErr:    true,
		},
		{
			name:       "unknown element is rejected at apply",
			planScopes: unknownElementSet,
			config:     unknownElementSet,
			wantErr:    true,
		},
		{
			// The mandatory openid rule constrains configured scopes only: a
			// computed value read back from the server without openid is used
			// as-is instead of failing every update.
			name:       "null config keeps read-back scopes without openid",
			planScopes: stringScopeSet("aliuid"),
			config:     types.SetNull(types.StringType),
			want:       stringScopeSet("aliuid"),
		},
		{
			name:       "null config keeps empty read-back set",
			planScopes: stringScopeSet(),
			config:     types.SetNull(types.StringType),
			want:       stringScopeSet(),
		},
		{
			name:       "configured set missing openid is rejected",
			planScopes: stringScopeSet("aliuid"),
			config:     stringScopeSet("aliuid"),
			wantErr:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := externalApplicationDesiredScopes(tt.planScopes, tt.config)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !got.Equal(tt.want) {
				t.Fatalf("desired scopes = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnitExternalApplicationScopesValidator(t *testing.T) {
	unknownElementSet := types.SetValueMust(types.StringType, []attr.Value{types.StringUnknown()})
	tests := []struct {
		name    string
		config  types.Set
		wantErr bool
	}{
		{name: "null config", config: types.SetNull(types.StringType), wantErr: false},
		{name: "unknown config", config: types.SetUnknown(types.StringType), wantErr: false},
		{name: "includes mandatory scope", config: stringScopeSet("openid", "aliuid"), wantErr: false},
		{name: "missing mandatory scope", config: stringScopeSet("aliuid"), wantErr: true},
		{name: "empty configured set", config: stringScopeSet(), wantErr: true},
		{name: "unknown element waits for apply", config: unknownElementSet, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := externalApplicationScopesValidator{}
			req := validator.SetRequest{
				Path:        path.Root("scopes"),
				ConfigValue: tt.config,
			}
			resp := &validator.SetResponse{}
			v.ValidateSet(context.Background(), req, resp)
			if resp.Diagnostics.HasError() != tt.wantErr {
				t.Fatalf("validator diagnostics = %v, wantErr %v", resp.Diagnostics, tt.wantErr)
			}
		})
	}
}

func TestUnitExpandExternalApplicationScopes(t *testing.T) {
	tests := []struct {
		name    string
		scopes  types.Set
		want    []string
		wantErr bool
	}{
		{name: "null", scopes: types.SetNull(types.StringType), want: nil},
		{name: "unknown", scopes: types.SetUnknown(types.StringType), want: nil},
		{name: "sorted", scopes: stringScopeSet("profile", "aliuid"), want: []string{"aliuid", "profile"}},
		{
			name:    "unknown element",
			scopes:  types.SetValueMust(types.StringType, []attr.Value{types.StringUnknown()}),
			wantErr: true,
		},
		{name: "empty element", scopes: stringScopeSet(""), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := expandExternalApplicationScopes(tt.scopes)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("expandExternalApplicationScopes() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnitExternalApplicationScopesEqual(t *testing.T) {
	if !externalApplicationScopesEqual(stringScopeSet("openid", "aliuid"), stringScopeSet("aliuid", "openid")) {
		t.Fatal("expected equal sets regardless of order")
	}
	if externalApplicationScopesEqual(stringScopeSet("openid"), stringScopeSet("openid", "aliuid")) {
		t.Fatal("expected sets of different sizes to differ")
	}
	if externalApplicationScopesEqual(stringScopeSet("openid"), stringScopeSet("profile")) {
		t.Fatal("expected sets with different names to differ")
	}
}

func TestUnitExternalApplicationTimestamp(t *testing.T) {
	tests := []struct {
		name string
		raw  interface{}
		want types.String
	}{
		{name: "nil", raw: nil, want: types.StringNull()},
		{name: "empty string", raw: "", want: types.StringNull()},
		{name: "string", raw: "1603693518000", want: types.StringValue("1603693518000")},
		{name: "float64", raw: float64(1603693518000), want: types.StringValue("1603693518000")},
		{name: "json number", raw: json.Number("1603693518000"), want: types.StringValue("1603693518000")},
		{name: "int64", raw: int64(1603693518000), want: types.StringValue("1603693518000")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := externalApplicationTimestamp(tt.raw); !got.Equal(tt.want) {
				t.Fatalf("externalApplicationTimestamp() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnitExternalApplicationWriteOutcomeUnknown(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{
			name: "business rejection",
			err:  &tea.SDKError{Code: tea.String("InvalidParameter"), StatusCode: tea.Int(400)},
			want: false,
		},
		{
			name: "throttled before execution",
			err:  &tea.SDKError{Code: tea.String("Throttling.User"), StatusCode: tea.Int(429)},
			want: false,
		},
		{
			name: "server 5xx",
			err:  &tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)},
			want: true,
		},
		{name: "deadline exceeded", err: context.DeadlineExceeded, want: true},
		{
			name: "unreadable 2xx response",
			err:  &tfclient.UnreadableResponseError{StatusCode: 200},
			want: true,
		},
		{
			name: "unreadable response without status",
			err:  &tfclient.UnreadableResponseError{StatusCode: 0},
			want: true,
		},
		{
			name: "explicit rpc rejection",
			err:  fmt.Errorf("%w: status 400", tfclient.ErrRpcRejectedResponse),
			want: false,
		},
		{
			name: "request not sent",
			err:  fmt.Errorf("%w: canceled before dispatch", tfclient.ErrRpcRequestNotSent),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := externalApplicationWriteOutcomeUnknown(tt.err); got != tt.want {
				t.Fatalf("externalApplicationWriteOutcomeUnknown() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUnitWrapExternalApplicationWaitError(t *testing.T) {
	absent := fmt.Errorf("%w: not installed", errExternalApplicationAbsent)
	if got := wrapExternalApplicationWaitError(absent, context.DeadlineExceeded); !errors.Is(got, errExternalApplicationAbsent) {
		t.Fatalf("expected the persistent absence to be kept, got %v", got)
	}
	if got := wrapExternalApplicationWaitError(nil, context.DeadlineExceeded); !errors.Is(got, context.DeadlineExceeded) {
		t.Fatalf("expected the deadline without a sentinel observation, got %v", got)
	}
	if got := wrapExternalApplicationWaitError(absent, context.Canceled); !errors.Is(got, context.Canceled) {
		t.Fatalf("expected cancellation to be returned as-is, got %v", got)
	}
	apiErr := errors.New("Forbidden.RAM")
	if got := wrapExternalApplicationWaitError(apiErr, apiErr); got != apiErr {
		t.Fatalf("expected the API error to be returned as-is, got %v", got)
	}
	if got := wrapExternalApplicationWaitError(nil, nil); got != nil {
		t.Fatalf("expected nil wait error, got %v", got)
	}
}

func externalApplicationUnitTimeoutAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}
}

func externalApplicationUnitTimeouts(create, read, update, deleteTimeout string) timeouts.Value {
	value := func(raw string) attr.Value {
		if raw == "" {
			return types.StringNull()
		}
		return types.StringValue(raw)
	}
	return timeouts.Value{Object: types.ObjectValueMust(externalApplicationUnitTimeoutAttrTypes(), map[string]attr.Value{
		"create": value(create),
		"read":   value(read),
		"update": value(update),
		"delete": value(deleteTimeout),
	})}
}

// TestUnitExternalApplicationTimeouts covers the official timeouts block: it
// exists on the schema, unset values fall back to the 5 minute write / 2 minute
// read defaults, configured values are parsed per lifecycle, invalid values
// report a diagnostic with the default, the API state mapping preserves the
// configured block, and the post-write visibility wait is capped by the read
// timeout and the operation deadline.
func TestUnitExternalApplicationTimeouts(t *testing.T) {
	ctx := context.Background()
	r := &externalApplicationResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	if _, ok := schemaResp.Schema.Blocks["timeouts"]; !ok {
		t.Fatal("schema must declare the official timeouts block")
	}

	nullTimeouts := timeouts.Value{Object: types.ObjectNull(externalApplicationUnitTimeoutAttrTypes())}
	if got, diags := nullTimeouts.Create(ctx, externalApplicationWriteTimeout); diags.HasError() || got != externalApplicationWriteTimeout {
		t.Errorf("null create timeout = %s (diags %v), want default %s", got, diags, externalApplicationWriteTimeout)
	}
	if got, diags := nullTimeouts.Read(ctx, externalApplicationReadTimeout); diags.HasError() || got != externalApplicationReadTimeout {
		t.Errorf("null read timeout = %s (diags %v), want default %s", got, diags, externalApplicationReadTimeout)
	}
	if got, diags := nullTimeouts.Update(ctx, externalApplicationWriteTimeout); diags.HasError() || got != externalApplicationWriteTimeout {
		t.Errorf("null update timeout = %s (diags %v), want default %s", got, diags, externalApplicationWriteTimeout)
	}
	if got, diags := nullTimeouts.Delete(ctx, externalApplicationWriteTimeout); diags.HasError() || got != externalApplicationWriteTimeout {
		t.Errorf("null delete timeout = %s (diags %v), want default %s", got, diags, externalApplicationWriteTimeout)
	}

	custom := externalApplicationUnitTimeouts("15m", "5m", "15m", "10m")
	if got, diags := custom.Create(ctx, externalApplicationWriteTimeout); diags.HasError() || got != 15*time.Minute {
		t.Errorf("custom create timeout = %s (diags %v), want 15m", got, diags)
	}
	if got, diags := custom.Read(ctx, externalApplicationReadTimeout); diags.HasError() || got != 5*time.Minute {
		t.Errorf("custom read timeout = %s (diags %v), want 5m", got, diags)
	}
	if got, diags := custom.Update(ctx, externalApplicationWriteTimeout); diags.HasError() || got != 15*time.Minute {
		t.Errorf("custom update timeout = %s (diags %v), want 15m", got, diags)
	}
	if got, diags := custom.Delete(ctx, externalApplicationWriteTimeout); diags.HasError() || got != 10*time.Minute {
		t.Errorf("custom delete timeout = %s (diags %v), want 10m", got, diags)
	}

	invalid := externalApplicationUnitTimeouts("not-a-duration", "", "", "")
	if got, diags := invalid.Create(ctx, externalApplicationWriteTimeout); !diags.HasError() || got != externalApplicationWriteTimeout {
		t.Errorf("invalid create timeout = %s (diags %v), want default with diagnostic", got, diags)
	}

	object := map[string]interface{}{
		"DisplayName": "tf-acc-ims-extapp",
		"DelegatedScope": map[string]interface{}{
			"PredefinedScopes": map[string]interface{}{
				"PredefinedScope": []interface{}{map[string]interface{}{"Name": "openid"}},
			},
		},
	}
	state, err := externalApplicationState("4027467096422532028", object, externalApplicationResourceModel{Timeouts: custom})
	if err != nil {
		t.Fatalf("externalApplicationState returned error: %v", err)
	}
	if !state.Timeouts.Object.Equal(custom.Object) {
		t.Errorf("state mapping must preserve the configured timeouts block, got %v", state.Timeouts)
	}

	if got := externalApplicationVisibilityBudget(time.Now().Add(10*time.Minute), 5*time.Minute); got > 5*time.Minute || got <= 4*time.Minute {
		t.Errorf("visibility budget capped by read timeout = %s, want about 5m", got)
	}
	if got := externalApplicationVisibilityBudget(time.Now().Add(time.Minute), 5*time.Minute); got > time.Minute || got <= 0 {
		t.Errorf("visibility budget capped by operation deadline = %s, want at most 1m", got)
	}
	// A non-positive read timeout is an already-expired read, not an unset
	// value that falls back to the default: it must not extend the wait.
	if got := externalApplicationVisibilityBudget(time.Now().Add(10*time.Minute), 0); got > 0 {
		t.Errorf("explicit zero read timeout must not extend the visibility budget, got %s", got)
	}
	if got := externalApplicationVisibilityBudget(time.Now().Add(10*time.Minute), -time.Second); got > 0 {
		t.Errorf("explicit negative read timeout must not extend the visibility budget, got %s", got)
	}
}

type externalApplicationUnitUnknown struct{}

func externalApplicationUnitValue(t *testing.T, valueType tftypes.Type, raw interface{}) tftypes.Value {
	t.Helper()
	if prepared, ok := raw.(tftypes.Value); ok {
		return prepared
	}
	if _, ok := raw.(externalApplicationUnitUnknown); ok {
		return tftypes.NewValue(valueType, tftypes.UnknownValue)
	}
	if raw == nil {
		return tftypes.NewValue(valueType, nil)
	}
	switch {
	case valueType.Is(tftypes.String):
		return tftypes.NewValue(valueType, raw.(string))
	case valueType.Is(tftypes.Bool):
		return tftypes.NewValue(valueType, raw.(bool))
	case valueType.Is(tftypes.Number):
		switch typed := raw.(type) {
		case int:
			return tftypes.NewValue(valueType, float64(typed))
		case int64:
			return tftypes.NewValue(valueType, float64(typed))
		case float64:
			return tftypes.NewValue(valueType, typed)
		}
	}
	switch typed := valueType.(type) {
	case tftypes.Set:
		items := raw.([]interface{})
		values := make([]tftypes.Value, 0, len(items))
		for _, item := range items {
			values = append(values, externalApplicationUnitValue(t, typed.ElementType, item))
		}
		return tftypes.NewValue(valueType, values)
	case tftypes.List:
		items := raw.([]interface{})
		values := make([]tftypes.Value, 0, len(items))
		for _, item := range items {
			values = append(values, externalApplicationUnitValue(t, typed.ElementType, item))
		}
		return tftypes.NewValue(valueType, values)
	case tftypes.Object:
		attributes := raw.(map[string]interface{})
		values := make(map[string]tftypes.Value, len(typed.AttributeTypes))
		for name, attributeType := range typed.AttributeTypes {
			attributeRaw, present := attributes[name]
			if !present {
				values[name] = tftypes.NewValue(attributeType, nil)
				continue
			}
			values[name] = externalApplicationUnitValue(t, attributeType, attributeRaw)
		}
		return tftypes.NewValue(valueType, values)
	}
	t.Fatalf("unsupported tftypes type %T", valueType)
	return tftypes.Value{}
}

func externalApplicationUnitObject(t *testing.T, objType tftypes.Object, attributes map[string]interface{}) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attributeType := range objType.AttributeTypes {
		raw, present := attributes[name]
		if !present {
			values[name] = tftypes.NewValue(attributeType, nil)
			continue
		}
		values[name] = externalApplicationUnitValue(t, attributeType, raw)
	}
	return tftypes.NewValue(objType, values)
}

func externalApplicationUnitClient(t *testing.T, handler http.Handler) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	clientConfig := &tfconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	apiClient, err := tfclient.NewClient(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("ims", endpoint)
	return apiClient
}

// TestUnitExternalApplicationDisplayNameFollowsOwner proves display_name is not
// pinned to the prior state: the application owner can rename the external
// application through UpdateApplication, so the schema must not carry a
// UseStateForUnknown modifier for display_name (stable fields keep theirs), and
// an Update that reads a different display name from the API must accept the
// new value into state while preserving the configured timeouts block.
func TestUnitExternalApplicationDisplayNameFollowsOwner(t *testing.T) {
	ctx := context.Background()
	const appId = "4027467096422532028"

	r := &externalApplicationResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	displayName, ok := schemaResp.Schema.Attributes["display_name"].(resourceschema.StringAttribute)
	if !ok {
		t.Fatalf("display_name is %T, want schema.StringAttribute", schemaResp.Schema.Attributes["display_name"])
	}
	if !displayName.Computed || len(displayName.PlanModifiers) != 0 {
		t.Fatalf("display_name must be Computed without plan modifiers: Computed=%v modifiers=%v", displayName.Computed, displayName.PlanModifiers)
	}
	for _, name := range []string{"id", "app_principal_name", "tenant_id", "create_date"} {
		attribute, ok := schemaResp.Schema.Attributes[name].(resourceschema.StringAttribute)
		if !ok || len(attribute.PlanModifiers) != 1 {
			t.Fatalf("%s must keep its UseStateForUnknown plan modifier, got %v", name, attribute.PlanModifiers)
		}
		if !strings.Contains(strings.ToLower(fmt.Sprintf("%T", attribute.PlanModifiers[0])), "usestateforunknown") {
			t.Fatalf("%s plan modifier is %T, want UseStateForUnknown", name, attribute.PlanModifiers[0])
		}
	}

	apiClient := externalApplicationUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch action := req.URL.Query().Get("Action"); action {
		case "ProvisionExternalApplication":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "req-provision"})
		case "GetExternalApplication":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "req-get",
				"ExternalApplication": map[string]interface{}{
					"ForeignAppId":     appId,
					"DisplayName":      "renamed-by-owner",
					"AppPrincipalName": "tf-acc-ims-extapp@app.1616080591216318.onaliyun.com",
					"TenantId":         "1344592608275996",
					"CreateDate":       1700000000000,
					"UpdateDate":       1700000900000,
					"DelegatedScope": map[string]interface{}{
						"PredefinedScopes": map[string]interface{}{
							"PredefinedScope": []interface{}{
								map[string]interface{}{"Name": "openid"},
								map[string]interface{}{"Name": "aliuid"},
							},
						},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidAction", "Message": action})
		}
	}))
	var configureResp fwresource.ConfigureResponse
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}

	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	timeoutsAttrs := map[string]interface{}{"create": "15m", "read": "5m", "update": "15m", "delete": "10m"}
	stateRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
		"id":                 appId,
		"app_id":             appId,
		"scopes":             []interface{}{"openid"},
		"display_name":       "display-before-update",
		"app_principal_name": "tf-acc-ims-extapp@app.1616080591216318.onaliyun.com",
		"tenant_id":          "1344592608275996",
		"create_date":        "1700000000000",
		"update_date":        "1700000000000",
		"timeouts":           timeoutsAttrs,
	})
	planRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
		"id":                 appId,
		"app_id":             appId,
		"scopes":             []interface{}{"openid", "aliuid"},
		"display_name":       externalApplicationUnitUnknown{},
		"app_principal_name": "tf-acc-ims-extapp@app.1616080591216318.onaliyun.com",
		"tenant_id":          "1344592608275996",
		"create_date":        "1700000000000",
		"update_date":        externalApplicationUnitUnknown{},
		"timeouts":           timeoutsAttrs,
	})
	configRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
		"app_id":   appId,
		"scopes":   []interface{}{"openid", "aliuid"},
		"timeouts": timeoutsAttrs,
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Update(ctx, fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update returned diagnostics: %v", resp.Diagnostics)
	}
	var got externalApplicationResourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading updated state: %v", diags)
	}
	if got.DisplayName.ValueString() != "renamed-by-owner" {
		t.Fatalf("display_name = %q, want the API value renamed-by-owner", got.DisplayName.ValueString())
	}
	expectedTimeouts := externalApplicationUnitTimeouts("15m", "5m", "15m", "10m")
	if !got.Timeouts.Object.Equal(expectedTimeouts.Object) {
		t.Fatalf("updated state lost the configured timeouts block: %v", got.Timeouts)
	}
	if !externalApplicationScopesEqual(got.Scopes, stringScopeSet("openid", "aliuid")) {
		t.Fatalf("updated scopes = %v, want [aliuid openid]", got.Scopes)
	}
}

// TestUnitExternalApplicationEmptyScopesUpdateAccepted covers the read-back
// path for an empty DelegatedScope: Read accepts an empty PredefinedScope
// array, and a later Update that omits scopes (for example only changing the
// timeouts block) must not be rejected by the mandatory openid rule, which
// only constrains a configured scopes set. The update must not call
// ProvisionExternalApplication because the scope set is unchanged.
func TestUnitExternalApplicationEmptyScopesUpdateAccepted(t *testing.T) {
	ctx := context.Background()
	const appId = "4027467096422532028"

	var (
		mu      sync.Mutex
		actions []string
	)
	apiClient := externalApplicationUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		action := req.URL.Query().Get("Action")
		mu.Lock()
		actions = append(actions, action)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch action {
		case "GetExternalApplication":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "req-get",
				"ExternalApplication": map[string]interface{}{
					"ForeignAppId":     appId,
					"DisplayName":      "display-name",
					"AppPrincipalName": "principal",
					"TenantId":         "tenant",
					"CreateDate":       1700000000000,
					"UpdateDate":       1700000900000,
					"DelegatedScope": map[string]interface{}{
						"PredefinedScopes": map[string]interface{}{
							"PredefinedScope": []interface{}{},
						},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InvalidAction", "Message": action})
		}
	}))

	r := &externalApplicationResource{}
	var configureResp fwresource.ConfigureResponse
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}

	stateRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
		"id":                 appId,
		"app_id":             appId,
		"scopes":             []interface{}{},
		"display_name":       "display-name",
		"app_principal_name": "principal",
		"tenant_id":          "tenant",
		"create_date":        "1700000000000",
		"update_date":        "1700000900000",
		"timeouts":           map[string]interface{}{"create": "5m", "read": "2m", "update": "5m", "delete": "5m"},
	})
	planRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
		"id":                 appId,
		"app_id":             appId,
		"scopes":             []interface{}{},
		"display_name":       externalApplicationUnitUnknown{},
		"app_principal_name": "principal",
		"tenant_id":          "tenant",
		"create_date":        "1700000000000",
		"update_date":        externalApplicationUnitUnknown{},
		"timeouts":           map[string]interface{}{"create": "10m", "read": "5m", "update": "10m", "delete": "10m"},
	})
	// scopes is omitted from the configuration; only the timeouts block changes.
	configRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
		"app_id":   appId,
		"timeouts": map[string]interface{}{"create": "10m", "read": "5m", "update": "10m", "delete": "10m"},
	})
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Update(ctx, fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update with omitted scopes and empty read-back set returned diagnostics: %v", resp.Diagnostics)
	}
	var got externalApplicationResourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading updated state: %v", diags)
	}
	if len(got.Scopes.Elements()) != 0 || got.Scopes.IsNull() || got.Scopes.IsUnknown() {
		t.Fatalf("updated scopes = %v, want a known empty set", got.Scopes)
	}
	expectedTimeouts := externalApplicationUnitTimeouts("10m", "5m", "10m", "10m")
	if !got.Timeouts.Object.Equal(expectedTimeouts.Object) {
		t.Fatalf("updated state lost the configured timeouts block: %v", got.Timeouts)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(actions) != 1 || actions[0] != "GetExternalApplication" {
		t.Fatalf("unexpected API calls for an omitted-scopes timeouts-only update: %v", actions)
	}
}

// TestUnitExternalApplicationWaitAbandonedAttempt exercises the path where the
// in-flight GetExternalApplication outlives the wait budget and helper.Retry
// abandons the callback goroutine. The wait must return the deadline error and
// the abandoned callback's guarded write must not race with the read (run with
// -race to verify).
func TestUnitExternalApplicationWaitAbandonedAttempt(t *testing.T) {
	ctx := context.Background()
	handlerDone := make(chan struct{})
	var once sync.Once
	apiClient := externalApplicationUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "req-slow"})
		once.Do(func() { close(handlerDone) })
	}))
	_, err := waitExternalApplicationVisible(ctx, apiClient, "4027467096422532028", types.SetNull(types.StringType), 80*time.Millisecond)
	if err == nil {
		t.Fatal("expected the wait to fail when the first read never finishes within the budget")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait error = %v, want context deadline exceeded", err)
	}
	select {
	case <-handlerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("slow GetExternalApplication handler did not finish")
	}
	// Allow the abandoned callback goroutine to complete its guarded write
	// before the test ends.
	time.Sleep(200 * time.Millisecond)
}

func externalApplicationUnitHasDeadlineDiagnostic(diags diag.Diagnostics) bool {
	text := strings.ToLower(fmt.Sprintf("%v", diags))
	return strings.Contains(text, "deadline") || strings.Contains(text, "timeout")
}

// TestUnitExternalApplicationNonPositiveBudgetExpired proves a non-positive
// read budget is treated as an already-expired read: the visibility budget is
// not extended, and describeExternalApplication/waitExternalApplicationVisible
// return DeadlineExceeded without issuing any RPC.
func TestUnitExternalApplicationNonPositiveBudgetExpired(t *testing.T) {
	if got := externalApplicationVisibilityBudget(time.Now().Add(10*time.Minute), 0); got > 0 {
		t.Fatalf("explicit zero read timeout must not extend the visibility budget, got %s", got)
	}
	if got := externalApplicationVisibilityBudget(time.Now().Add(10*time.Minute), -time.Second); got > 0 {
		t.Fatalf("explicit negative read timeout must not extend the visibility budget, got %s", got)
	}

	var calls int32
	apiClient := externalApplicationUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "req"})
	}))
	if _, err := describeExternalApplication(context.Background(), apiClient, "4027467096422532028", 0); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("describeExternalApplication with zero budget = %v, want DeadlineExceeded", err)
	}
	if _, err := waitExternalApplicationVisible(context.Background(), apiClient, "4027467096422532028", types.SetNull(types.StringType), -time.Second); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waitExternalApplicationVisible with negative budget = %v, want DeadlineExceeded", err)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("non-positive budget must not issue any RPC, got %d calls", got)
	}
}

// TestUnitExternalApplicationNonPositiveReadTimeout covers the request-level
// read-budget semantics: an explicit read = "0s" or a negative read timeout
// must be treated as already expired in Create and Update, so the post-write
// read-back never waits and never issues another GetExternalApplication call.
func TestUnitExternalApplicationNonPositiveReadTimeout(t *testing.T) {
	ctx := context.Background()
	const appId = "4027467096422532028"

	var (
		mu      sync.Mutex
		actions []string
	)
	apiClient := externalApplicationUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		action := req.URL.Query().Get("Action")
		mu.Lock()
		actions = append(actions, action)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "req-write"})
	}))

	r := &externalApplicationResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	var configureResp fwresource.ConfigureResponse
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}

	timeouts := func(readTimeout string) map[string]interface{} {
		return map[string]interface{}{"create": "15m", "read": readTimeout, "update": "15m", "delete": "15m"}
	}
	t.Run("create with explicit zero read timeout", func(t *testing.T) {
		mu.Lock()
		actions = nil
		mu.Unlock()
		planRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"app_id":   appId,
			"scopes":   []interface{}{"openid"},
			"timeouts": timeouts("0s"),
		})
		configRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"app_id":   appId,
			"scopes":   []interface{}{"openid"},
			"timeouts": timeouts("0s"),
		})
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planRaw}}
		r.Create(ctx, fwresource.CreateRequest{
			Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
			Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("create with read=0s must return the already-expired read diagnostic")
		}
		if !externalApplicationUnitHasDeadlineDiagnostic(resp.Diagnostics) {
			t.Fatalf("expected a deadline diagnostic, got %v", resp.Diagnostics)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(actions) != 1 || actions[0] != "ProvisionExternalApplication" {
			t.Fatalf("expected only ProvisionExternalApplication and no read-back, got %v", actions)
		}
	})

	t.Run("update with explicit negative read timeout", func(t *testing.T) {
		mu.Lock()
		actions = nil
		mu.Unlock()
		stateRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"id":       appId,
			"app_id":   appId,
			"scopes":   []interface{}{"openid"},
			"timeouts": map[string]interface{}{"create": "15m", "read": "2m", "update": "15m", "delete": "15m"},
		})
		planRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"id":       appId,
			"app_id":   appId,
			"scopes":   []interface{}{"openid", "aliuid"},
			"timeouts": timeouts("-1m"),
		})
		configRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"app_id":   appId,
			"scopes":   []interface{}{"openid", "aliuid"},
			"timeouts": timeouts("-1m"),
		})
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
		r.Update(ctx, fwresource.UpdateRequest{
			Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
			State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
			Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("update with read=-1m must return the already-expired read diagnostic")
		}
		if !externalApplicationUnitHasDeadlineDiagnostic(resp.Diagnostics) {
			t.Fatalf("expected a deadline diagnostic, got %v", resp.Diagnostics)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(actions) != 1 || actions[0] != "ProvisionExternalApplication" {
			t.Fatalf("expected only ProvisionExternalApplication and no read-back, got %v", actions)
		}
	})
}

// TestUnitExternalApplicationExplicitTimeoutsEnforced proves each CRUD method
// actually consumes its configured short operation timeout: the mock API takes
// longer than the configured value, so every operation must fail with a
// deadline/cancellation diagnostic instead of succeeding. Restoring the old
// hardcoded defaults would let these calls succeed after the slow response.
func TestUnitExternalApplicationExplicitTimeoutsEnforced(t *testing.T) {
	ctx := context.Background()
	const appId = "4027467096422532028"

	r := &externalApplicationResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}

	var (
		mu           sync.Mutex
		grantedScope []string
	)
	setScopes := func(scopes []string) {
		mu.Lock()
		grantedScope = scopes
		mu.Unlock()
	}
	readScopes := func() []string {
		mu.Lock()
		defer mu.Unlock()
		if len(grantedScope) == 0 {
			return []string{"openid"}
		}
		return append([]string(nil), grantedScope...)
	}
	// The mock API echoes the scopes granted by Provision, so restoring a
	// hardcoded operation default would let the call succeed after the slow
	// response; only the configured short timeout makes each operation fail.
	apiClient := externalApplicationUnitClient(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		action := req.URL.Query().Get("Action")
		if action == "ProvisionExternalApplication" {
			_ = req.ParseForm()
			scopes := req.Form.Get("Scopes")
			if scopes == "" {
				setScopes([]string{"openid"})
			} else {
				setScopes(strings.Split(scopes, ";"))
			}
		}
		time.Sleep(500 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		if action == "GetExternalApplication" {
			scopes := readScopes()
			entries := make([]interface{}, 0, len(scopes))
			for _, name := range scopes {
				entries = append(entries, map[string]interface{}{"Name": name})
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "req-get",
				"ExternalApplication": map[string]interface{}{
					"ForeignAppId":     appId,
					"DisplayName":      "display-name",
					"AppPrincipalName": "principal",
					"TenantId":         "tenant",
					"CreateDate":       1700000000000,
					"UpdateDate":       1700000900000,
					"DelegatedScope": map[string]interface{}{
						"PredefinedScopes": map[string]interface{}{
							"PredefinedScope": entries,
						},
					},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "req-write"})
	}))
	var configureResp fwresource.ConfigureResponse
	r.Configure(ctx, fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}

	t.Run("create uses configured create timeout", func(t *testing.T) {
		timeouts := map[string]interface{}{"create": "40ms", "read": "2m", "update": "5m", "delete": "5m"}
		planRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"app_id":   appId,
			"scopes":   []interface{}{"openid"},
			"timeouts": timeouts,
		})
		configRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"app_id":   appId,
			"scopes":   []interface{}{"openid"},
			"timeouts": timeouts,
		})
		resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: planRaw}}
		r.Create(ctx, fwresource.CreateRequest{
			Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
			Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("create must fail once the configured 40ms create timeout expires before the slow Provision response")
		}
		if !externalApplicationUnitHasDeadlineDiagnostic(resp.Diagnostics) {
			t.Fatalf("expected a deadline/cancellation diagnostic, got %v", resp.Diagnostics)
		}
	})

	t.Run("read uses configured read timeout", func(t *testing.T) {
		stateRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"id":       appId,
			"app_id":   appId,
			"scopes":   []interface{}{"openid"},
			"timeouts": map[string]interface{}{"read": "60ms"},
		})
		resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
		r.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("read must fail once the configured 60ms read timeout expires before the slow Get response")
		}
		if !externalApplicationUnitHasDeadlineDiagnostic(resp.Diagnostics) {
			t.Fatalf("expected a deadline/cancellation diagnostic, got %v", resp.Diagnostics)
		}
	})

	t.Run("update uses configured update timeout", func(t *testing.T) {
		timeouts := map[string]interface{}{"create": "5m", "read": "2m", "update": "80ms", "delete": "5m"}
		stateRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"id":       appId,
			"app_id":   appId,
			"scopes":   []interface{}{"openid"},
			"timeouts": timeouts,
		})
		planRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"id":       appId,
			"app_id":   appId,
			"scopes":   []interface{}{"openid", "aliuid"},
			"timeouts": timeouts,
		})
		configRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"app_id":   appId,
			"scopes":   []interface{}{"openid", "aliuid"},
			"timeouts": timeouts,
		})
		resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
		r.Update(ctx, fwresource.UpdateRequest{
			Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
			State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
			Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configRaw},
		}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("update must fail once the configured 80ms update timeout expires before the slow Provision response")
		}
		if !externalApplicationUnitHasDeadlineDiagnostic(resp.Diagnostics) {
			t.Fatalf("expected a deadline/cancellation diagnostic, got %v", resp.Diagnostics)
		}
	})

	t.Run("delete uses configured delete timeout", func(t *testing.T) {
		stateRaw := externalApplicationUnitObject(t, objType, map[string]interface{}{
			"id":       appId,
			"app_id":   appId,
			"scopes":   []interface{}{"openid"},
			"timeouts": map[string]interface{}{"delete": "100ms"},
		})
		resp := &fwresource.DeleteResponse{}
		r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("delete must fail once the configured 100ms delete timeout expires before the slow Deprovision response")
		}
		if !externalApplicationUnitHasDeadlineDiagnostic(resp.Diagnostics) {
			t.Fatalf("expected a deadline/cancellation diagnostic, got %v", resp.Diagnostics)
		}
	})
}
