package live

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
)

// White-box tests for the private helpers of alicloud_live_private_line.
// livePrivateLineSelectBinding, livePrivateLineIsSLRRetryable and
// livePrivateLineEscapeIdPart are unexported, and the public ACC file can only
// observe real service responses, so it cannot construct missing BindingStatus,
// missing identity echoes or ambiguous lists. This is the single internal test
// file for the resource implementation.

func livePrivateLineUnitItem(domain, app, stream, accelerationType, bindingStatus, accelerationArea, videoCenter, instanceId string) map[string]interface{} {
	item := map[string]interface{}{
		"DomainName":       domain,
		"AppName":          app,
		"StreamName":       stream,
		"AccelerationType": accelerationType,
		"BindingStatus":    bindingStatus,
		"AccelerationArea": accelerationArea,
		"VideoCenter":      videoCenter,
		"InstanceId":       instanceId,
		"Status":           "active",
		"IP":               "1.2.3.4",
		"Uid":              "1234567890",
	}
	return item
}

func livePrivateLineUnitTimeouts(create, deleteTimeout string) timeouts.Value {
	return timeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{
		"create": types.StringType,
		"delete": types.StringType,
	}, map[string]attr.Value{
		"create": types.StringValue(create),
		"delete": types.StringValue(deleteTimeout),
	})}
}

func TestUnitLivePrivateLineSelectBinding(t *testing.T) {
	parts := []string{"example.com", "app", "stream", "play"}
	otherParts := []string{"example.com", "app", "stream-other", "play"}
	matching := livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match")
	other := livePrivateLineUnitItem("example.com", "app", "stream-other", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-other")

	missingStream := livePrivateLineUnitItem("example.com", "app", "stream-other", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-missing-stream")
	delete(missingStream, "StreamName")

	missingBinding := livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-no-binding")
	delete(missingBinding, "BindingStatus")

	missingArea := livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-no-area")
	delete(missingArea, "AccelerationArea")

	cases := []struct {
		name         string
		items        []interface{}
		parts        []string
		area         string
		center       string
		wantInstance string
		wantNotFound bool
		wantErr      string
	}{
		{
			name:         "exact identity and scope match",
			items:        []interface{}{matching},
			parts:        parts,
			area:         "cn-shanghai",
			center:       "cn-shenzhen",
			wantInstance: "ga-match",
		},
		{
			name:         "other identity only is missing target",
			items:        []interface{}{other},
			parts:        parts,
			area:         "cn-shanghai",
			center:       "cn-shenzhen",
			wantNotFound: true,
		},
		{
			name:         "A and B selects B",
			items:        []interface{}{matching, other},
			parts:        otherParts,
			area:         "cn-shanghai",
			center:       "cn-shenzhen",
			wantInstance: "ga-other",
		},
		{
			name:         "missing C with survivor A",
			items:        []interface{}{matching},
			parts:        []string{"example.com", "app", "stream-missing", "play"},
			area:         "cn-shanghai",
			center:       "cn-shenzhen",
			wantNotFound: true,
		},
		{
			name:         "wrong acceleration area is missing target",
			items:        []interface{}{matching},
			parts:        parts,
			area:         "cn-hangzhou",
			center:       "cn-shenzhen",
			wantNotFound: true,
		},
		{
			name:         "wrong video center is missing target",
			items:        []interface{}{matching},
			parts:        parts,
			area:         "cn-shanghai",
			center:       "cn-beijing",
			wantNotFound: true,
		},
		{
			name:         "unbound item is not a managed binding",
			items:        []interface{}{livePrivateLineUnitItem("example.com", "app", "stream", "play", "no", "cn-shanghai", "cn-shenzhen", "ga-match")},
			parts:        parts,
			area:         "cn-shanghai",
			center:       "cn-shenzhen",
			wantNotFound: true,
		},
		{
			name:    "missing BindingStatus is contract drift",
			items:   []interface{}{missingBinding},
			parts:   parts,
			area:    "cn-shanghai",
			center:  "cn-shenzhen",
			wantErr: "BindingStatus",
		},
		{
			name:    "missing identity field is contract drift",
			items:   []interface{}{missingStream},
			parts:   parts,
			area:    "cn-shanghai",
			center:  "cn-shenzhen",
			wantErr: "identity fields",
		},
		{
			name:    "missing configured scope echo is contract drift",
			items:   []interface{}{missingArea},
			parts:   parts,
			area:    "cn-shanghai",
			center:  "cn-shenzhen",
			wantErr: "configured scope",
		},
		{
			name:    "two exact matches are ambiguous",
			items:   []interface{}{matching, livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-second")},
			parts:   parts,
			area:    "cn-shanghai",
			center:  "cn-shenzhen",
			wantErr: "ambiguous",
		},
		{
			name:         "import selects the single binding by identity",
			items:        []interface{}{matching},
			parts:        parts,
			wantInstance: "ga-match",
		},
		{
			name:    "import rejects several identity matches",
			items:   []interface{}{matching, livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-second")},
			parts:   parts,
			wantErr: "ambiguous",
		},
		{
			name:    "non-map item is rejected",
			items:   []interface{}{"unexpected"},
			parts:   parts,
			wantErr: "item type",
		},
		{
			name:         "empty list is missing target",
			items:        []interface{}{},
			parts:        parts,
			wantNotFound: true,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			object, err := livePrivateLineSelectBinding(tt.items, tt.parts, tt.area, tt.center)
			switch {
			case tt.wantErr != "":
				if err == nil {
					t.Fatalf("expected an error containing %q, got object %v", tt.wantErr, object)
				}
				assert.Contains(t, err.Error(), tt.wantErr)
				assert.False(t, errs.IsProviderNotFound(err), "contract drift must not be reported as NotFound")
			case tt.wantNotFound:
				if err == nil {
					t.Fatalf("expected NotFound, got object %v", object)
				}
				assert.True(t, errs.IsProviderNotFound(err), "expected a provider NotFound, got %v", err)
			default:
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				assert.Equal(t, tt.wantInstance, fmt.Sprint(object["InstanceId"]))
			}
		})
	}
}

func TestUnitLivePrivateLineSLRRetryPredicate(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"code and message", &tea.SDKError{Code: tea.String("TryAgain"), Message: tea.String("Create SLR first and please try again.")}, true},
		{"code only", &tea.SDKError{Code: tea.String("TryAgain"), Message: tea.String("other terminal failure")}, false},
		{"message only", &tea.SDKError{Code: tea.String("InternalError"), Message: tea.String("Create SLR first")}, false},
		{"wrapped code and message", errs.WrapErrorf(&tea.SDKError{Code: tea.String("TryAgain"), Message: tea.String("Create SLR first and please try again.")}, errs.DefaultErrorMsg, "id", livePrivateLineActionCreate, errs.AlibabaCloudSdkGoERROR), true},
		{"wrapped code only", errs.WrapErrorf(&tea.SDKError{Code: tea.String("TryAgain"), Message: tea.String("different message")}, errs.DefaultErrorMsg, "id", livePrivateLineActionCreate, errs.AlibabaCloudSdkGoERROR), false},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, livePrivateLineIsSLRRetryable(tt.err))
		})
	}
}

func TestUnitLivePrivateLineSLRRetrySequences(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	slr := func() error {
		return &tea.SDKError{Code: tea.String("TryAgain"), Message: tea.String("Create SLR first and please try again.")}
	}
	throttling := func() error {
		return &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("request was throttled")}
	}
	terminal := &tea.SDKError{Code: tea.String("InvalidParam"), Message: tea.String("terminal rejection")}
	cases := []struct {
		name      string
		steps     []error
		wantCalls int
		wantErr   bool
	}{
		{name: "three exact SLR outcomes are bounded", steps: []error{slr(), slr(), slr()}, wantCalls: 3, wantErr: true},
		{name: "throttling does not consume SLR allowance", steps: []error{throttling(), throttling(), slr(), nil}, wantCalls: 4},
		{name: "terminal error is not replayed", steps: []error{terminal}, wantCalls: 1, wantErr: true},
		{name: "success after SLR recovery", steps: []error{slr(), nil}, wantCalls: 2},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
			service := NewService(client)
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				assert.Equal(t, livePrivateLineActionCreate, action)
				if calls >= len(tt.steps) {
					return nil, fmt.Errorf("unexpected extra Create call %d", calls+1)
				}
				err := tt.steps[calls]
				calls++
				if err != nil {
					return nil, err
				}
				return map[string]interface{}{"RequestId": "created"}, nil
			})
			defer patches.Reset()
			response, err := service.CreateLivePrivateLine(context.Background(), map[string]interface{}{}, 2*time.Minute)
			assert.Equal(t, tt.wantCalls, calls)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, "created", response["RequestId"])
			}
		})
	}
}

func TestUnitLivePrivateLineCreateRejectionClassification(t *testing.T) {
	cases := []struct {
		code   string
		reject bool
	}{
		{"ConfigAlreadyExists", true},
		{"HasNoPermission", true},
		{"PostPayNotOpen", true},
		{"InvalidParam", true},
		{"NoSpecialConfiguration", true},
		{"HasNoPermisionToCreateSLR", true},
		{"TryAgain", true},
		{"InternalError", false},
		{"Unknown", false},
	}
	for _, tt := range cases {
		t.Run(tt.code, func(t *testing.T) {
			assert.Equal(t, tt.reject, livePrivateLineIsCreateRejection(tt.code))
		})
	}

	err := errs.WrapErrorf(&tea.SDKError{Code: tea.String("ConfigAlreadyExists"), Message: tea.String("Config has already exist.")}, errs.DefaultErrorMsg, "id", livePrivateLineActionCreate, errs.AlibabaCloudSdkGoERROR)
	code, ok := livePrivateLineErrorCode(err)
	assert.True(t, ok)
	assert.Equal(t, "ConfigAlreadyExists", code)
}

func TestUnitLivePrivateLineAdoptionRequiresReplace(t *testing.T) {
	cases := []struct {
		name  string
		state types.String
		want  bool
	}{
		{"first value after import", types.StringNull(), false},
		{"later change", types.StringValue("no"), true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			resp := &stringplanmodifier.RequiresReplaceIfFuncResponse{}
			livePrivateLineAdoptionRequiresReplace(context.Background(), planmodifier.StringRequest{StateValue: tt.state}, resp)
			assert.Equal(t, tt.want, resp.RequiresReplace)
		})
	}
}

func TestUnitLivePrivateLineCompositeIdEscapesSyntaxChars(t *testing.T) {
	cases := []struct {
		name  string
		parts []string
	}{
		{"colon", []string{"exa:mple.com", "app:name", "stream:name", "play"}},
		{"backslash", []string{`d\o`, `a\b`, `s\`, "play"}},
		{"colon and backslash", []string{`d\:x`, `a:\b`, `s\:`, "publish"}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			id := strings.Join([]string{
				livePrivateLineEscapeIdPart(tt.parts[0]),
				livePrivateLineEscapeIdPart(tt.parts[1]),
				livePrivateLineEscapeIdPart(tt.parts[2]),
				tt.parts[3],
			}, ":")
			got, err := livePrivateLineParseId(id)
			assert.NoError(t, err)
			assert.Equal(t, tt.parts, got)
		})
	}

	// The parser keeps an empty part and a wrong part count is rejected; the
	// ImportState guard rejects the empty part before any request is built.
	parts, err := helper.ParseResourceIdWithEscaped("a::c:play", 4)
	assert.NoError(t, err)
	assert.Equal(t, []string{"a", "", "c", "play"}, parts)
	if _, err := helper.ParseResourceIdWithEscaped("a:b:c", 4); err == nil {
		t.Fatal("expected a wrong part count to fail")
	}
}

func TestUnitLivePrivateLineRejectsUnmatchedTerminalEscape(t *testing.T) {
	malformed := `example.com:app:stream:play\`
	if _, err := livePrivateLineParseId(malformed); err == nil {
		t.Fatal("expected an unmatched terminal escape to be rejected")
	} else {
		assert.Contains(t, err.Error(), "unmatched trailing escape")
	}

	resp := &resource.ImportStateResponse{}
	(&livePrivateLineResource{}).ImportState(context.Background(), resource.ImportStateRequest{ID: malformed}, resp)
	assert.True(t, resp.Diagnostics.HasError(), "ImportState must reject a malformed terminal escape before persisting the ID")

	object := livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match")
	if _, err := livePrivateLineState(object, malformed, livePrivateLineResourceModel{}); err == nil {
		t.Fatal("state mapping must reject a malformed terminal escape")
	}

	valid := `example.com:app:stream\\:play`
	parts, err := livePrivateLineParseId(valid)
	assert.NoError(t, err)
	assert.Equal(t, []string{"example.com", "app", `stream\`, "play"}, parts)
}

func TestUnitLivePrivateLineStateRestoresEscapedIdentity(t *testing.T) {
	id := strings.Join([]string{
		livePrivateLineEscapeIdPart("exa:mple.com"),
		livePrivateLineEscapeIdPart(`a\b`),
		livePrivateLineEscapeIdPart("stream:name"),
		"play",
	}, ":")
	object := livePrivateLineUnitItem("exa:mple.com", `a\b`, "stream:name", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match")
	prior := livePrivateLineResourceModel{
		Reuse:        types.StringValue("no"),
		MaxBandwidth: types.StringValue("200"),
	}
	model, err := livePrivateLineState(object, id, prior)
	assert.NoError(t, err)
	assert.Equal(t, "exa:mple.com", model.DomainName.ValueString())
	assert.Equal(t, `a\b`, model.AppName.ValueString())
	assert.Equal(t, "stream:name", model.StreamName.ValueString())
	assert.Equal(t, "play", model.AccelerationType.ValueString())
	assert.Equal(t, "ga-match", model.InstanceId.ValueString())
	assert.Equal(t, "yes", model.BindingStatus.ValueString())
	assert.Equal(t, "no", model.Reuse.ValueString())
	assert.Equal(t, "200", model.MaxBandwidth.ValueString())
}

func TestUnitLivePrivateLineTimeouts(t *testing.T) {
	schemaResp := &resource.SchemaResponse{}
	(&livePrivateLineResource{}).Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	_, ok := schemaResp.Schema.Blocks["timeouts"]
	assert.True(t, ok, "the resource must expose the official timeouts block")

	configured := livePrivateLineUnitTimeouts("20m", "6m")
	model := livePrivateLineResourceModel{Timeouts: configured}
	createTimeout, diagnostics := model.Timeouts.Create(context.Background(), livePrivateLineCreateTimeout)
	assert.False(t, diagnostics.HasError())
	assert.Equal(t, 20*time.Minute, createTimeout)
	deleteTimeout, diagnostics := model.Timeouts.Delete(context.Background(), livePrivateLineDeleteTimeout)
	assert.False(t, diagnostics.HasError())
	assert.Equal(t, 6*time.Minute, deleteTimeout)

	unset := timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"delete": types.StringType,
	})}
	model.Timeouts = unset
	createTimeout, diagnostics = model.Timeouts.Create(context.Background(), livePrivateLineCreateTimeout)
	assert.False(t, diagnostics.HasError())
	assert.Equal(t, livePrivateLineCreateTimeout, createTimeout)
	deleteTimeout, diagnostics = model.Timeouts.Delete(context.Background(), livePrivateLineDeleteTimeout)
	assert.False(t, diagnostics.HasError())
	assert.Equal(t, livePrivateLineDeleteTimeout, deleteTimeout)

	model.Timeouts = livePrivateLineUnitTimeouts("invalid", "6m")
	_, diagnostics = model.Timeouts.Create(context.Background(), livePrivateLineCreateTimeout)
	assert.True(t, diagnostics.HasError(), "the official accessor must reject a malformed duration")

	object := livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match")
	state, err := livePrivateLineState(object, "example.com:app:stream:play", livePrivateLineResourceModel{Timeouts: configured})
	assert.NoError(t, err)
	assert.Equal(t, configured, state.Timeouts, "API state reconstruction must retain the configured timeouts")
}

func TestUnitLivePrivateLineRPCUsesLifecycleContext(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
	service := NewService(client)

	var createCtx, describeCtx, deleteCtx context.Context
	contextFreeCalls := 0
	withContextCalls := 0

	patchesWithContext := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		withContextCalls++
		switch action {
		case livePrivateLineActionCreate:
			createCtx = ctx
			return map[string]interface{}{"RequestId": "create"}, nil
		case livePrivateLineActionDescribe:
			describeCtx = ctx
			return map[string]interface{}{
				"LivePrivateLineAvailGAs": map[string]interface{}{
					"LivePrivateLineAvailGA": []interface{}{
						livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match"),
					},
				},
			}, nil
		case livePrivateLineActionDelete:
			deleteCtx = ctx
			return map[string]interface{}{"RequestId": "delete"}, nil
		default:
			return nil, fmt.Errorf("unexpected action %s", action)
		}
	})
	defer patchesWithContext.Reset()

	patchesContextFree := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPost", func(_ *tfclient.AliyunClient, _, _, _ string, _, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
		contextFreeCalls++
		return nil, fmt.Errorf("the context-free RpcPost must not be used")
	})
	defer patchesContextFree.Reset()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	request := map[string]interface{}{
		"DomainName":       "example.com",
		"AppName":          "app",
		"StreamName":       "stream",
		"VideoCenter":      "cn-shenzhen",
		"AccelerationType": "play",
		"AccelerationArea": "cn-shanghai",
		"Reuse":            "no",
		"MaxBandwidth":     "200",
	}
	if _, err := service.CreateLivePrivateLine(ctx, request, time.Minute); err != nil {
		t.Fatalf("create: %v", err)
	}
	id := "example.com:app:stream:play"
	if _, err := service.DescribeLivePrivateLineWithFilters(ctx, id, "cn-shanghai", "cn-shenzhen"); err != nil {
		t.Fatalf("describe: %v", err)
	}
	if err := service.DeleteLivePrivateLine(ctx, id, time.Minute); err != nil {
		t.Fatalf("delete: %v", err)
	}

	assert.True(t, createCtx == ctx, "create must pass the lifecycle context to the transport")
	assert.True(t, describeCtx == ctx, "describe must pass the lifecycle context to the transport")
	assert.True(t, deleteCtx == ctx, "delete must pass the lifecycle context to the transport")
	assert.Zero(t, contextFreeCalls, "the context-free RpcPost must not be called")
	assert.Equal(t, 3, withContextCalls)

	malformedId := `example.com:app:stream:play\`
	_, describeErr := service.DescribeLivePrivateLineWithFilters(ctx, malformedId, "cn-shanghai", "cn-shenzhen")
	if assert.Error(t, describeErr) {
		assert.Contains(t, describeErr.Error(), "unmatched trailing escape")
	}
	deleteErr := service.DeleteLivePrivateLine(ctx, malformedId, time.Minute)
	if assert.Error(t, deleteErr) {
		assert.Contains(t, deleteErr.Error(), "unmatched trailing escape")
	}
	assert.Equal(t, 3, withContextCalls, "malformed IDs must be rejected before any transport call")

	// A cancelled lifecycle context must abort before any transport call.
	cancelled, cancelCancelled := context.WithCancel(context.Background())
	cancelCancelled()
	before := withContextCalls
	_, err := service.CreateLivePrivateLine(cancelled, map[string]interface{}{}, time.Minute)
	assert.True(t, errors.Is(err, context.Canceled), "expected context.Canceled, got %v", err)
	assert.Equal(t, before, withContextCalls, "transport must not be called with a cancelled context")
}

func TestUnitLivePrivateLineStateWaitUsesLifecycleDeadline(t *testing.T) {
	for _, target := range []string{LivePrivateLineActive, "deleted"} {
		t.Run(target, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
			service := NewService(client)
			calls := 0
			var transportContexts []context.Context
			patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				assert.Equal(t, livePrivateLineActionDescribe, action)
				calls++
				transportContexts = append(transportContexts, ctx)
				if target == LivePrivateLineActive && calls > 1 {
					return map[string]interface{}{
						"LivePrivateLineAvailGAs": map[string]interface{}{
							"LivePrivateLineAvailGA": []interface{}{
								livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match"),
							},
						},
					}, nil
				}
				return map[string]interface{}{
					"LivePrivateLineAvailGAs": map[string]interface{}{
						"LivePrivateLineAvailGA": []interface{}{},
					},
				}, nil
			})
			defer patches.Reset()

			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			parentDeadline, ok := ctx.Deadline()
			assert.True(t, ok)
			id := "example.com:app:stream:play"
			if target == LivePrivateLineActive {
				object, err := service.WaitForLivePrivateLineActive(ctx, id, "cn-shanghai", "cn-shenzhen", time.Hour)
				if err != nil {
					t.Fatalf("active wait: %v", err)
				}
				assert.Equal(t, "ga-match", object["InstanceId"])
				assert.Equal(t, 2, calls, "NotFound must remain pending until active")
			} else {
				_, err := service.WaitForLivePrivateLineDeleted(ctx, id, "cn-shanghai", "cn-shenzhen", time.Hour)
				assert.NoError(t, err)
				assert.Equal(t, 1, calls, "exact NotFound must satisfy the deleted target")
			}
			for _, transportCtx := range transportContexts {
				assert.True(t, transportCtx == ctx, "every refresh must retain the lifecycle context")
				deadline, ok := transportCtx.Deadline()
				assert.True(t, ok)
				assert.True(t, deadline.Equal(parentDeadline), "a refresh must not create another full timeout budget")
			}
		})
	}
}

func TestUnitLivePrivateLineDescribeBoundsRetryOverride(t *testing.T) {
	for _, testCase := range []struct {
		name          string
		retryOverride time.Duration
	}{
		{name: "default"},
		{name: "negative", retryOverride: -time.Second},
		{name: "oversized", retryOverride: time.Hour},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
			if testCase.retryOverride != 0 {
				retryPatches := gomonkey.ApplyMethod(reflect.TypeOf(client), "GetRetryTimeout", func(_ *tfclient.AliyunClient, _ time.Duration) time.Duration {
					return testCase.retryOverride
				})
				defer retryPatches.Reset()
			}
			service := NewService(client)
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				assert.Equal(t, livePrivateLineActionDescribe, action)
				calls++
				return nil, &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("read throttled until its retry budget expires")}
			})
			defer patches.Reset()

			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			defer cancel()
			_, err := service.describeLivePrivateLine(ctx, "example.com:app:stream:play", "cn-shanghai", "cn-shenzhen", 50*time.Millisecond)
			assert.Error(t, err)
			assert.NoError(t, ctx.Err(), "the read retry budget must expire before the parent safety deadline")
			assert.GreaterOrEqual(t, calls, 1)
		})
	}
}

func TestUnitLivePrivateLineStateWaitChecksImmediately(t *testing.T) {
	for _, target := range []string{LivePrivateLineActive, "deleted"} {
		t.Run(target, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
			service := NewService(client)
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				assert.Equal(t, livePrivateLineActionDescribe, action)
				calls++
				items := []interface{}{}
				if target == LivePrivateLineActive {
					items = append(items, livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match"))
				}
				return map[string]interface{}{
					"LivePrivateLineAvailGAs": map[string]interface{}{
						"LivePrivateLineAvailGA": items,
					},
				}, nil
			})
			defer patches.Reset()

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			id := "example.com:app:stream:play"
			if target == LivePrivateLineActive {
				object, err := service.WaitForLivePrivateLineActive(ctx, id, "cn-shanghai", "cn-shenzhen", 2*time.Second)
				if err != nil {
					t.Fatalf("active wait: %v", err)
				}
				assert.Equal(t, "ga-match", object["InstanceId"])
			} else {
				_, err := service.WaitForLivePrivateLineDeleted(ctx, id, "cn-shanghai", "cn-shenzhen", 2*time.Second)
				assert.NoError(t, err)
			}
			assert.Equal(t, 1, calls, "a terminal state must be observed before the first poll interval")
			assert.NoError(t, ctx.Err())
		})
	}
}

func TestUnitLivePrivateLineActiveWaitSustainedNotFound(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
	service := NewService(client)
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		assert.Equal(t, livePrivateLineActionDescribe, action)
		calls++
		items := []interface{}{}
		if calls > 21 {
			items = append(items, livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match"))
		}
		return map[string]interface{}{
			"LivePrivateLineAvailGAs": map[string]interface{}{
				"LivePrivateLineAvailGA": items,
			},
		}, nil
	})
	defer patches.Reset()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	object, err := service.waitForLivePrivateLineActive(ctx, "example.com:app:stream:play", "cn-shanghai", "cn-shenzhen", time.Second, time.Millisecond)
	assert.NoError(t, err)
	assert.Equal(t, 22, calls, "more than the SDK's default 20 NotFound checks must remain pending until active")
	assert.Equal(t, "ga-match", object["InstanceId"])
}

func TestUnitLivePrivateLineResourceSharesOperationDeadlines(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
	r := &livePrivateLineResource{}
	configureResp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, configureResp)
	assert.False(t, configureResp.Diagnostics.HasError())
	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	assert.False(t, schemaResp.Diagnostics.HasError())
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range map[string]string{
		"domain_name":       "example.com",
		"app_name":          "app",
		"stream_name":       "stream",
		"video_center":      "cn-shenzhen",
		"acceleration_type": "play",
		"acceleration_area": "cn-shanghai",
		"reuse":             "no",
		"max_bandwidth":     "200",
	} {
		values[name] = tftypes.NewValue(tftypes.String, value)
	}
	for _, name := range []string{"id", "instance_id", "binding_status", "status", "ip", "uid"} {
		values[name] = tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue)
	}
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	assert.True(t, ok)
	values["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, "6s"),
		"delete": tftypes.NewValue(tftypes.String, "6s"),
	})
	plan := tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}

	type transportCall struct {
		action    string
		deadline  time.Time
		remaining time.Duration
	}
	var calls []transportCall
	deleting := false
	patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, ctx context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		deadline, ok := ctx.Deadline()
		calls = append(calls, transportCall{action: action, deadline: deadline, remaining: time.Until(deadline)})
		if !ok || time.Until(deadline) <= 0 {
			return nil, fmt.Errorf("%s received a missing or expired operation deadline", action)
		}
		switch action {
		case livePrivateLineActionCreate:
			time.Sleep(100 * time.Millisecond)
			return map[string]interface{}{"RequestId": "created"}, nil
		case livePrivateLineActionDelete:
			time.Sleep(100 * time.Millisecond)
			deleting = true
			return map[string]interface{}{"RequestId": "deleted"}, nil
		case livePrivateLineActionDescribe:
			items := []interface{}{}
			if !deleting {
				items = append(items, livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match"))
			}
			return map[string]interface{}{
				"LivePrivateLineAvailGAs": map[string]interface{}{
					"LivePrivateLineAvailGA": items,
				},
			}, nil
		default:
			return nil, fmt.Errorf("unexpected action %s", action)
		}
	})
	defer patches.Reset()

	createResp := &resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(context.Background(), resource.CreateRequest{Plan: plan}, createResp)
	assert.False(t, createResp.Diagnostics.HasError(), "create diagnostics: %v", createResp.Diagnostics)
	deleteResp := &resource.DeleteResponse{}
	r.Delete(context.Background(), resource.DeleteRequest{State: createResp.State}, deleteResp)
	assert.False(t, deleteResp.Diagnostics.HasError(), "delete diagnostics: %v", deleteResp.Diagnostics)
	if assert.Len(t, calls, 4) {
		assert.Equal(t, livePrivateLineActionCreate, calls[0].action)
		assert.Equal(t, livePrivateLineActionDescribe, calls[1].action)
		assert.Equal(t, livePrivateLineActionDelete, calls[2].action)
		assert.Equal(t, livePrivateLineActionDescribe, calls[3].action)
		assert.True(t, calls[0].deadline.Equal(calls[1].deadline), "Create wait must share the write's deadline")
		assert.True(t, calls[2].deadline.Equal(calls[3].deadline), "Delete wait must share the write's deadline")
		for _, call := range calls {
			assert.Greater(t, call.remaining, time.Duration(0))
			assert.LessOrEqual(t, call.remaining, 6*time.Second, "the configured operation timeout must be used")
		}
	}
}

func TestUnitLivePrivateLineWaitToleratesInnerContextDeadline(t *testing.T) {
	for _, target := range []string{LivePrivateLineActive, "deleted"} {
		t.Run(target, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
			service := NewService(client)
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				assert.Equal(t, livePrivateLineActionDescribe, action)
				calls++
				if calls == 1 {
					return nil, context.DeadlineExceeded
				}
				items := []interface{}{}
				if target == LivePrivateLineActive {
					items = append(items, livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match"))
				}
				return map[string]interface{}{
					"LivePrivateLineAvailGAs": map[string]interface{}{
						"LivePrivateLineAvailGA": items,
					},
				}, nil
			})
			defer patches.Reset()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			id := "example.com:app:stream:play"
			if target == LivePrivateLineActive {
				object, err := service.waitForLivePrivateLineActive(ctx, id, "cn-shanghai", "cn-shenzhen", 10*time.Second, time.Millisecond)
				assert.NoError(t, err)
				assert.Equal(t, "ga-match", object["InstanceId"])
			} else {
				_, err := service.WaitForLivePrivateLineDeleted(ctx, id, "cn-shanghai", "cn-shenzhen", 10*time.Second)
				assert.NoError(t, err)
			}
			assert.Equal(t, 2, calls, "an inner retry deadline must remain pending while the lifecycle context is active")
			assert.NoError(t, ctx.Err())
		})
	}
}

func TestUnitLivePrivateLineWaitToleratesRealRetryBackoffDeadline(t *testing.T) {
	for _, target := range []string{LivePrivateLineActive, "deleted"} {
		t.Run(target, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
			service := NewService(client)
			retryPatches := gomonkey.ApplyMethod(reflect.TypeOf(client), "GetRetryTimeout", func(_ *tfclient.AliyunClient, _ time.Duration) time.Duration {
				return 25 * time.Millisecond
			})
			defer retryPatches.Reset()
			jitterPatches := gomonkey.ApplyFunc(rand.Float64, func() float64 { return 1 })
			defer jitterPatches.Reset()
			calls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				assert.Equal(t, livePrivateLineActionDescribe, action)
				calls++
				if calls == 1 {
					return nil, &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("throttled through the inner backoff deadline")}
				}
				items := []interface{}{}
				if target == LivePrivateLineActive {
					items = append(items, livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match"))
				}
				return map[string]interface{}{
					"LivePrivateLineAvailGAs": map[string]interface{}{
						"LivePrivateLineAvailGA": items,
					},
				}, nil
			})
			defer patches.Reset()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			id := "example.com:app:stream:play"
			if target == LivePrivateLineActive {
				object, err := service.waitForLivePrivateLineActive(ctx, id, "cn-shanghai", "cn-shenzhen", 5*time.Second, time.Millisecond)
				assert.NoError(t, err)
				assert.Equal(t, "ga-match", object["InstanceId"])
			} else {
				_, err := service.WaitForLivePrivateLineDeleted(ctx, id, "cn-shanghai", "cn-shenzhen", 5*time.Second)
				assert.NoError(t, err)
			}
			assert.Equal(t, 2, calls, "the real retry backoff deadline must remain pending until a later poll reaches the target")
			assert.NoError(t, ctx.Err(), "the inner retry deadline must expire before the lifecycle parent")
		})
	}
}

func livePrivateLineUnitEntryPlan(t *testing.T, client *tfclient.AliyunClient, createTimeout, deleteTimeout string) (*livePrivateLineResource, resource.SchemaResponse, tfsdk.Plan) {
	t.Helper()
	r := &livePrivateLineResource{}
	configureResp := &resource.ConfigureResponse{}
	r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: client}, configureResp)
	assert.False(t, configureResp.Diagnostics.HasError())
	schemaResp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, schemaResp)
	assert.False(t, schemaResp.Diagnostics.HasError())
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range map[string]string{
		"domain_name": "example.com", "app_name": "app", "stream_name": "stream",
		"video_center": "cn-shenzhen", "acceleration_type": "play", "acceleration_area": "cn-shanghai",
		"reuse": "no", "max_bandwidth": "200",
	} {
		values[name] = tftypes.NewValue(tftypes.String, value)
	}
	for _, name := range []string{"id", "instance_id", "binding_status", "status", "ip", "uid"} {
		values[name] = tftypes.NewValue(objectType.AttributeTypes[name], tftypes.UnknownValue)
	}
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	assert.True(t, ok)
	values["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, createTimeout),
		"delete": tftypes.NewValue(tftypes.String, deleteTimeout),
	})
	return r, *schemaResp, tfsdk.Plan{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}
}

func livePrivateLineUnitEntryState(t *testing.T, schemaResp resource.SchemaResponse, plan tfsdk.Plan) tfsdk.State {
	t.Helper()
	var planModel livePrivateLineResourceModel
	diags := plan.Get(context.Background(), &planModel)
	assert.False(t, diags.HasError())
	object := livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match")
	model, err := livePrivateLineState(object, "example.com:app:stream:play", planModel)
	assert.NoError(t, err)
	state := tfsdk.State{Schema: schemaResp.Schema}
	diags = state.Set(context.Background(), model)
	assert.False(t, diags.HasError())
	return state
}

func livePrivateLineUnitUpdatedPlan(t *testing.T, state tfsdk.State, createTimeout, deleteTimeout string) tfsdk.Plan {
	t.Helper()
	values := make(map[string]tftypes.Value)
	if err := state.Raw.As(&values); err != nil {
		t.Fatalf("reading prior state values: %v", err)
	}
	objectType, ok := state.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("state type is %T, want tftypes.Object", state.Schema.Type().TerraformType(context.Background()))
	}
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	assert.True(t, ok)
	values["timeouts"] = tftypes.NewValue(timeoutsType, map[string]tftypes.Value{
		"create": tftypes.NewValue(tftypes.String, createTimeout),
		"delete": tftypes.NewValue(tftypes.String, deleteTimeout),
	})
	return tfsdk.Plan{Schema: state.Schema, Raw: tftypes.NewValue(objectType, values)}
}

func TestUnitLivePrivateLineTimeoutsOnlyUpdate(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
	r, schemaResp, plan := livePrivateLineUnitEntryPlan(t, client, "6s", "6s")
	state := livePrivateLineUnitEntryState(t, schemaResp, plan)
	updatedPlan := livePrivateLineUnitUpdatedPlan(t, state, "7s", "8s")
	notFound := false
	describeCalls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		assert.Equal(t, livePrivateLineActionDescribe, action)
		describeCalls++
		items := []interface{}{}
		if !notFound {
			items = append(items, livePrivateLineUnitItem("example.com", "app", "stream", "play", "yes", "cn-shanghai", "cn-shenzhen", "ga-match"))
		}
		return map[string]interface{}{
			"LivePrivateLineAvailGAs": map[string]interface{}{"LivePrivateLineAvailGA": items},
		}, nil
	})
	defer patches.Reset()
	updateResp := &resource.UpdateResponse{State: state}
	r.Update(context.Background(), resource.UpdateRequest{State: state, Plan: updatedPlan}, updateResp)
	assert.False(t, updateResp.Diagnostics.HasError(), "timeouts-only update diagnostics: %v", updateResp.Diagnostics)
	var updated livePrivateLineResourceModel
	assert.False(t, updateResp.State.Get(context.Background(), &updated).HasError())
	assert.Equal(t, "example.com:app:stream:play", updated.Id.ValueString())
	assert.Equal(t, "example.com", updated.DomainName.ValueString())
	assert.Equal(t, "app", updated.AppName.ValueString())
	assert.Equal(t, "stream", updated.StreamName.ValueString())
	assert.Equal(t, "no", updated.Reuse.ValueString())
	assert.Equal(t, "200", updated.MaxBandwidth.ValueString())
	assert.Equal(t, "ga-match", updated.InstanceId.ValueString())
	assert.Equal(t, "yes", updated.BindingStatus.ValueString())
	assert.Equal(t, "active", updated.Status.ValueString())
	createTimeout, diags := updated.Timeouts.Create(context.Background(), livePrivateLineCreateTimeout)
	assert.False(t, diags.HasError())
	assert.Equal(t, 7*time.Second, createTimeout)
	deleteTimeout, diags := updated.Timeouts.Delete(context.Background(), livePrivateLineDeleteTimeout)
	assert.False(t, diags.HasError())
	assert.Equal(t, 8*time.Second, deleteTimeout)

	notFound = true
	errorResp := &resource.UpdateResponse{State: updateResp.State}
	r.Update(context.Background(), resource.UpdateRequest{State: updateResp.State, Plan: updatedPlan}, errorResp)
	assert.True(t, errorResp.Diagnostics.HasError(), "Update must preserve the existing remote NotFound diagnostic")
	assert.Greater(t, describeCalls, 1, "the NotFound case must reach Describe rather than failing on an invalid plan")
	assert.Contains(t, fmt.Sprint(errorResp.Diagnostics), livePrivateLineActionDescribe)
}

func TestUnitLivePrivateLineDeleteReturnsAfterConfirmedNotFound(t *testing.T) {
	client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
	r, schemaResp, plan := livePrivateLineUnitEntryPlan(t, client, "6s", "1s")
	state := livePrivateLineUnitEntryState(t, schemaResp, plan)
	calls := 0
	patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
		calls++
		switch action {
		case livePrivateLineActionDelete:
			time.Sleep(100 * time.Millisecond)
			return nil, &tea.SDKError{Code: tea.String("InvalidParam"), Message: tea.String("terminal delete error")}
		case livePrivateLineActionDescribe:
			return map[string]interface{}{
				"LivePrivateLineAvailGAs": map[string]interface{}{"LivePrivateLineAvailGA": []interface{}{}},
			}, nil
		default:
			return nil, fmt.Errorf("unexpected action %s", action)
		}
	})
	defer patches.Reset()
	resp := &resource.DeleteResponse{}
	r.Delete(context.Background(), resource.DeleteRequest{State: state}, resp)
	assert.False(t, resp.Diagnostics.HasError(), "confirmed NotFound must succeed without another delayed wait: %v", resp.Diagnostics)
	assert.Equal(t, 2, calls, "Delete must issue only the failed write and one confirming Describe")
}

func TestUnitLivePrivateLineDeletePreservesConfirmationBudget(t *testing.T) {
	for _, testCase := range []struct {
		name                  string
		negativeRetryOverride bool
	}{
		{name: "default retry budget"},
		{name: "negative retry override", negativeRetryOverride: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			client := &tfclient.AliyunClient{RegionId: "cn-shanghai"}
			if testCase.negativeRetryOverride {
				retryPatches := gomonkey.ApplyMethod(reflect.TypeOf(client), "GetRetryTimeout", func(_ *tfclient.AliyunClient, _ time.Duration) time.Duration {
					return -time.Second
				})
				defer retryPatches.Reset()
			}
			r, schemaResp, plan := livePrivateLineUnitEntryPlan(t, client, "6s", "2s")
			state := livePrivateLineUnitEntryState(t, schemaResp, plan)
			deleteCalls := 0
			describeCalls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(client), "RpcPostWithContext", func(_ *tfclient.AliyunClient, _ context.Context, _, _, action string, _, _ map[string]interface{}) (map[string]interface{}, error) {
				switch action {
				case livePrivateLineActionDelete:
					deleteCalls++
					return nil, &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("write throttled until its stage budget expires")}
				case livePrivateLineActionDescribe:
					describeCalls++
					return map[string]interface{}{
						"LivePrivateLineAvailGAs": map[string]interface{}{"LivePrivateLineAvailGA": []interface{}{}},
					}, nil
				default:
					return nil, fmt.Errorf("unexpected action %s", action)
				}
			})
			defer patches.Reset()
			resp := &resource.DeleteResponse{}
			r.Delete(context.Background(), resource.DeleteRequest{State: state}, resp)
			assert.False(t, resp.Diagnostics.HasError(), "write-stage exhaustion must leave a live parent for the confirmation read: %v", resp.Diagnostics)
			assert.GreaterOrEqual(t, deleteCalls, 1, "the write stage must be bounded by its assigned budget")
			assert.Equal(t, 1, describeCalls, "the fallback Describe must run after write-stage exhaustion")
		})
	}
}
