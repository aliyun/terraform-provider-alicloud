package ebs

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/stretchr/testify/assert"
)

// Resource-level white-box tests for the two Codex P1 defects of QA round 2:
// P1-1, a generic HTTP 404 being mistaken for the DiskPool being gone, and
// P1-2, Update's final read writing a remote auto-expanded capacity into state
// when it exceeds the planned capacity_gb. The public ACC file can only
// observe real service responses, so neither the misjudged 404 nor the
// inconsistent-after-apply window can be driven there deterministically.

// diskPoolUnitTestProviderNotFound builds the not-found error DescribeDiskPool
// synthesizes from the API's not-found codes.
func diskPoolUnitTestProviderNotFound() error {
	return errs.WrapErrorf(errs.NotFoundErr("DiskPool", "dp-unit-test"), errs.NotFoundMsg, nil)
}

// diskPoolUnitTestGeneric404 builds the error DescribeDiskPool returns for a
// non-not-found failure whose HTTP status happens to be 404 — a gateway or
// permission failure, not the resource being gone.
func diskPoolUnitTestGeneric404() error {
	return errs.WrapErrorf(
		&tea.SDKError{
			Code:       tea.String("InternalError"),
			Message:    tea.String("the gateway failed the request"),
			StatusCode: tea.Int(404),
		},
		errs.DefaultErrorMsg, "dp-unit-test", "GetDiskPool", errs.AlibabaCloudSdkGoERROR,
	)
}

// TestUnitDiskPoolGeneric404Classification pins the P1-1 root cause: the broad
// NotFoundError helper matches any HTTP 404 — including this gateway failure
// the API does not report through its not-found codes — while the narrow
// IsProviderNotFound predicate the fix switches to only matches the provider's
// own synthesized not-found error.
func TestUnitDiskPoolGeneric404Classification(t *testing.T) {
	generic := diskPoolUnitTestGeneric404()
	assert.False(t, errs.IsProviderNotFound(generic), "a non-resource-level HTTP 404 must not classify as provider not-found")
	// The broad helper that caused the defect still matches it, proving the
	// classification gap the narrower predicate closes.
	assert.True(t, errs.NotFoundError(generic))

	provider := diskPoolUnitTestProviderNotFound()
	assert.True(t, errs.IsProviderNotFound(provider))
	assert.True(t, errs.NotFoundError(provider))
}

// TestUnitDiskPoolRefreshFuncsReportGeneric404AsError covers P1-1 at the
// waiter level: every refresh func must surface a non-resource-level HTTP 404
// as an error instead of reporting the DiskPool as absent, so Read's state
// machine and the create/update/delete waits never misjudge a live DiskPool as
// gone (or a delete that never happened as complete).
func TestUnitDiskPoolRefreshFuncsReportGeneric404AsError(t *testing.T) {
	ctx := context.Background()
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return nil, diskPoolUnitTestGeneric404()
		})
	defer patches.Reset()

	service := &EbsService{}
	refreshers := map[string]retry.StateRefreshFunc{
		"DiskPoolStateRefreshFunc":       service.DiskPoolStateRefreshFunc(ctx, "dp-unit-test", "cn-hangzhou", diskPoolWaiterFailStatuses()),
		"DiskPoolDeleteStateRefreshFunc": service.DiskPoolDeleteStateRefreshFunc(ctx, "dp-unit-test", "cn-hangzhou"),
		"DiskPoolUpdateStateRefreshFunc": service.DiskPoolUpdateStateRefreshFunc(ctx, "dp-unit-test", "cn-hangzhou", 11264, false, diskPoolWaiterFailStatuses()),
	}
	for name, refresh := range refreshers {
		object, status, err := refresh()
		assert.Error(t, err, "%s must not mistake a non-resource-level HTTP 404 for absence", name)
		assert.Nil(t, object, name)
		assert.Empty(t, status, name)
	}
}

// TestUnitDiskPoolRefreshFuncsTreatProviderNotFoundAsAbsence covers P1-1's
// retained half: the provider's own not-found error — synthesized by
// DescribeDiskPool from the API's not-found codes — still means absence, so
// the state and update refresh funcs report an empty status and the delete
// refresh func reports its deleted sentinel.
func TestUnitDiskPoolRefreshFuncsTreatProviderNotFoundAsAbsence(t *testing.T) {
	ctx := context.Background()
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return nil, diskPoolUnitTestProviderNotFound()
		})
	defer patches.Reset()

	service := &EbsService{}

	object, status, err := service.DiskPoolStateRefreshFunc(ctx, "dp-unit-test", "cn-hangzhou", diskPoolWaiterFailStatuses())()
	assert.NoError(t, err)
	assert.Nil(t, object)
	assert.Empty(t, status)

	object, status, err = service.DiskPoolUpdateStateRefreshFunc(ctx, "dp-unit-test", "cn-hangzhou", 11264, false, diskPoolWaiterFailStatuses())()
	assert.NoError(t, err)
	assert.Nil(t, object)
	assert.Empty(t, status)

	object, status, err = service.DiskPoolDeleteStateRefreshFunc(ctx, "dp-unit-test", "cn-hangzhou")()
	assert.NoError(t, err)
	assert.NotNil(t, object)
	assert.Equal(t, diskPoolDeletedWaiterStatus, status)
}

// TestUnitDiskPoolDeleteWaiterFailsOnGeneric404 drives the defect through a
// full delete wait: with the broad classification a non-resource-level HTTP
// 404 settled the waiter on the deleted sentinel — reporting a delete that
// never happened — while the narrow predicate fails the wait with the error.
func TestUnitDiskPoolDeleteWaiterFailsOnGeneric404(t *testing.T) {
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return nil, diskPoolUnitTestGeneric404()
		})
	defer patches.Reset()

	service := &EbsService{}
	refresh := service.DiskPoolDeleteStateRefreshFunc(context.Background(), "dp-unit-test", "cn-hangzhou")
	stateConf := &retry.StateChangeConf{
		Pending:    []string{},
		Target:     []string{diskPoolDeletedWaiterStatus},
		Refresh:    refresh,
		Timeout:    2 * time.Second,
		Delay:      0,
		MinTimeout: 10 * time.Millisecond,
	}
	_, err := stateConf.WaitForStateContext(context.Background())
	assert.Error(t, err)
}

// diskPoolUnitTestResource builds the resource with an injected client meta —
// the way the provider's Configure would — so Read and Update can run against
// gomonkey-mocked RPCs without credentials or endpoints.
func diskPoolUnitTestResource(t *testing.T, ctx context.Context) *diskPoolResource {
	t.Helper()
	r := &diskPoolResource{}
	configureResp := &fwresource.ConfigureResponse{}
	r.ResourceBase.Configure(ctx, fwresource.ConfigureRequest{ProviderData: &tfclient.AliyunClient{RegionId: "cn-hangzhou"}}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource meta: %v", configureResp.Diagnostics)
	}
	return r
}

// diskPoolUnitTestSchema builds the resource schema and its Terraform object
// type for the request harnesses below.
func diskPoolUnitTestSchema(t *testing.T, ctx context.Context, r *diskPoolResource) (schema.Schema, tftypes.Object) {
	t.Helper()
	schemaResp := fwresource.SchemaResponse{}
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}

// diskPoolUnitTestTimeoutsValue builds a timeouts object value with every
// attribute null except the given overrides.
func diskPoolUnitTestTimeoutsValue(t *testing.T, objType tftypes.Object, overrides map[string]string) tftypes.Value {
	t.Helper()
	timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts type is %T, want tftypes.Object", objType.AttributeTypes["timeouts"])
	}
	attributes := map[string]tftypes.Value{}
	for name := range timeoutsType.AttributeTypes {
		attributes[name] = tftypes.NewValue(tftypes.String, nil)
	}
	for name, value := range overrides {
		if _, ok := timeoutsType.AttributeTypes[name]; !ok {
			t.Fatalf("timeouts block has no %q attribute", name)
		}
		attributes[name] = tftypes.NewValue(tftypes.String, value)
	}
	return tftypes.NewValue(timeoutsType, attributes)
}

// diskPoolUnitTestModelValue builds one resource object value for the request
// harnesses: a fully known Running DiskPool with the given capacity, where a
// nil timeouts override keeps the whole block null.
func diskPoolUnitTestModelValue(t *testing.T, objType tftypes.Object, capacityGb int64, timeoutsOverrides map[string]string) tftypes.Value {
	t.Helper()
	timeoutsValue := tftypes.NewValue(objType.AttributeTypes["timeouts"], nil)
	if timeoutsOverrides != nil {
		timeoutsValue = diskPoolUnitTestTimeoutsValue(t, objType, timeoutsOverrides)
	}
	return tftypes.NewValue(objType, map[string]tftypes.Value{
		"id":                            tftypes.NewValue(tftypes.String, "dp-unit-test"),
		"disk_pool_id":                  tftypes.NewValue(tftypes.String, "dp-unit-test"),
		"region_id":                     tftypes.NewValue(tftypes.String, "cn-hangzhou"),
		"zone_id":                       tftypes.NewValue(tftypes.String, "cn-hangzhou-f"),
		"capacity_gb":                   tftypes.NewValue(tftypes.Number, int(capacityGb)),
		"type":                          tftypes.NewValue(tftypes.String, "Standard"),
		"disk_pool_name":                tftypes.NewValue(tftypes.String, nil),
		"enable_auto_expand":            tftypes.NewValue(tftypes.Bool, nil),
		"expand_target_threshold":       tftypes.NewValue(tftypes.Number, nil),
		"expand_trigger_free_threshold": tftypes.NewValue(tftypes.Number, nil),
		"status":                        tftypes.NewValue(tftypes.String, diskPoolStatusRunning),
		"timeouts":                      timeoutsValue,
	})
}

// diskPoolUnitTestDiagnosticsText renders every diagnostic's summary and
// detail, where the resource code puts its error and warning text.
func diskPoolUnitTestDiagnosticsText(d diag.Diagnostics) string {
	texts := make([]string, 0, 2*len(d))
	for _, diagnostic := range d {
		texts = append(texts, diagnostic.Summary(), diagnostic.Detail())
	}
	return strings.Join(texts, "\n")
}

// TestUnitDiskPoolReadDoesNotRemoveStateOnGeneric404 covers P1-1 at the
// resource level: a GetDiskPool failure whose HTTP status happens to be 404
// must surface as a Read error while the state keeps the DiskPool, instead of
// removing it from state and orphaning a cloud resource that still exists.
func TestUnitDiskPoolReadDoesNotRemoveStateOnGeneric404(t *testing.T) {
	ctx := context.Background()
	r := diskPoolUnitTestResource(t, ctx)
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return nil, diskPoolUnitTestGeneric404()
		})
	defer patches.Reset()

	resourceSchema, objType := diskPoolUnitTestSchema(t, ctx, r)
	stateValue := diskPoolUnitTestModelValue(t, objType, 10240, nil)
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(ctx, req, resp)

	assert.True(t, resp.Diagnostics.HasError(), "a non-resource-level HTTP 404 must fail the read")
	assert.Contains(t, diskPoolUnitTestDiagnosticsText(resp.Diagnostics), "Reading "+diskPoolTypeName)
	assert.False(t, resp.State.Raw.IsNull(), "a non-resource-level HTTP 404 must not remove the DiskPool from state")
}

// TestUnitDiskPoolReadRemovesStateOnProviderNotFound covers the retained half
// of P1-1: the provider's own not-found error still removes the resource from
// state, so a genuinely deleted DiskPool disappears from management.
func TestUnitDiskPoolReadRemovesStateOnProviderNotFound(t *testing.T) {
	ctx := context.Background()
	r := diskPoolUnitTestResource(t, ctx)
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
		func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
			return nil, diskPoolUnitTestProviderNotFound()
		})
	defer patches.Reset()

	resourceSchema, objType := diskPoolUnitTestSchema(t, ctx, r)
	stateValue := diskPoolUnitTestModelValue(t, objType, 10240, nil)
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Read(ctx, req, resp)

	assert.False(t, resp.Diagnostics.HasError())
	assert.True(t, resp.State.Raw.IsNull(), "the provider's not-found error must remove the deleted DiskPool from state")
}

// TestUnitDiskPoolUpdateKeepsPlannedCapacityWhenRemoteExceeds covers the P1-2
// scenarios: capacity_gb is Required and the final read reflects the remote
// actual value, so when automatic expansion pushes the remote capacity past
// the planned value the state must keep the planned value — with a warning
// explaining the drift — instead of failing the apply with "Provider produced
// inconsistent result after apply". Both the capacity-update path and the
// timeouts-only path (no UpdateDiskPool call) are driven, plus the equal case
// where the remote value is written without a warning. During a shrink the
// waiter must first get past a stale read of the larger capacity.
func TestUnitDiskPoolUpdateKeepsPlannedCapacityWhenRemoteExceeds(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name               string
		stateCapacityGb    int64
		remoteBeforeUpdate int64
		planCapacityGb     int64
		timeoutsOnly       bool
		staleFirstPoll     bool
		finalCapacityGb    int64
		wantUpdateCalls    int
		wantWarning        bool
	}{
		{
			name:            "auto-expansion pushed the remote capacity past the requested target",
			stateCapacityGb: 10240,
			planCapacityGb:  11264,
			finalCapacityGb: 12288,
			wantUpdateCalls: 1,
			wantWarning:     true,
		},
		{
			name:            "the remote capacity matches the plan",
			stateCapacityGb: 10240,
			planCapacityGb:  11264,
			finalCapacityGb: 11264,
			wantUpdateCalls: 1,
			wantWarning:     false,
		},
		{
			name:            "shrink waits for the old capacity to drop to the target",
			stateCapacityGb: 11264,
			planCapacityGb:  10240,
			staleFirstPoll:  true,
			finalCapacityGb: 10240,
			wantUpdateCalls: 1,
			wantWarning:     false,
		},
		{
			name:               "raising plan above stale state but below auto-expanded remote capacity waits as a shrink",
			stateCapacityGb:    10240,
			remoteBeforeUpdate: 20480,
			planCapacityGb:     15360,
			staleFirstPoll:     true,
			finalCapacityGb:    15360,
			wantUpdateCalls:    1,
			wantWarning:        false,
		},
		{
			name:            "a timeouts-only update reads a remote capacity grown past the configured value",
			stateCapacityGb: 10240,
			planCapacityGb:  10240,
			timeoutsOnly:    true,
			finalCapacityGb: 12288,
			wantUpdateCalls: 0,
			wantWarning:     true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := diskPoolUnitTestResource(t, ctx)
			resourceSchema, objType := diskPoolUnitTestSchema(t, ctx, r)

			planTimeouts := map[string]string(nil)
			if tc.timeoutsOnly {
				// The timeouts-only change that still triggers Update without
				// requesting a capacity change.
				planTimeouts = map[string]string{"update": "20m"}
			}
			stateValue := diskPoolUnitTestModelValue(t, objType, tc.stateCapacityGb, nil)
			planValue := diskPoolUnitTestModelValue(t, objType, tc.planCapacityGb, planTimeouts)

			var actions []string
			var updateBodies []map[string]interface{}
			preUpdateCapacity := tc.remoteBeforeUpdate
			if preUpdateCapacity == 0 {
				preUpdateCapacity = tc.stateCapacityGb
			}
			updated := false
			stale := tc.staleFirstPoll
			diskPoolResponse := func(capacityGb int64) map[string]interface{} {
				return map[string]interface{}{"DiskPool": map[string]interface{}{
					"DiskPoolId": "dp-unit-test",
					"RegionId":   "cn-hangzhou",
					"ZoneId":     "cn-hangzhou-f",
					"CapacityGb": capacityGb,
					"Type":       "Standard",
					"Status":     diskPoolStatusRunning,
				}}
			}
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPostWithContext",
				func(_ *tfclient.AliyunClient, _ context.Context, apiProductCode string, apiVersion string, apiName string, query map[string]interface{}, body map[string]interface{}) (map[string]interface{}, error) {
					actions = append(actions, apiName)
					switch apiName {
					case "UpdateDiskPool":
						updated = true
						updateBodies = append(updateBodies, body)
						return map[string]interface{}{"DiskPoolId": "dp-unit-test"}, nil
					case "GetDiskPool":
						if !updated {
							if tc.timeoutsOnly {
								return diskPoolResponse(tc.finalCapacityGb), nil
							}
							return diskPoolResponse(preUpdateCapacity), nil
						}
						if stale {
							stale = false
							return diskPoolResponse(preUpdateCapacity), nil
						}
						return diskPoolResponse(tc.finalCapacityGb), nil
					default:
						return nil, fmt.Errorf("unexpected action %q", apiName)
					}
				})
			defer patches.Reset()

			req := fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			// Exercise the real waiter without sleeping through its polling delays.
			synctest.Test(t, func(t *testing.T) {
				r.Update(ctx, req, resp)
			})

			assert.False(t, resp.Diagnostics.HasError(), "the update must succeed: %s", diskPoolUnitTestDiagnosticsText(resp.Diagnostics))
			if tc.wantWarning {
				assert.Contains(t, diskPoolUnitTestDiagnosticsText(resp.Diagnostics), "exceeds the configured capacity_gb")
			} else {
				assert.Empty(t, resp.Diagnostics, "an equal remote capacity must not warn")
			}
			if tc.staleFirstPoll {
				// Pre-update direction read, UpdateDiskPool, stale poll, settled poll, final read.
				assert.Equal(t, []string{"GetDiskPool", "UpdateDiskPool", "GetDiskPool", "GetDiskPool", "GetDiskPool"}, actions)
			}

			// The UpdateDiskPool request fires only for a real capacity
			// change and carries the planned capacity.
			if assert.Len(t, updateBodies, tc.wantUpdateCalls) && tc.wantUpdateCalls > 0 {
				assert.Equal(t, tc.planCapacityGb, updateBodies[0]["CapacityGb"])
				assert.Equal(t, "capacity", updateBodies[0]["ModifyType"])
			}

			// The state must hold exactly the planned capacity — the
			// consistency the framework's post-apply check demands — never the
			// larger remote value.
			var model diskPoolResourceModel
			if diags := resp.State.Get(ctx, &model); diags.HasError() {
				t.Fatalf("reading the state after the update: %v", diags)
			}
			assert.Equal(t, tc.planCapacityGb, model.CapacityGb.ValueInt64())
			assert.Equal(t, "dp-unit-test", model.Id.ValueString())
		})
	}
}

// TestUnitDiskPoolUpdateFailsWhenPreUpdateDescribeFails checks that when
// the pre-update DescribeDiskPool read fails or omits CapacityGb,
// Update must return an error and keep prior state instead of silently falling
// back to expansion semantics and converging on a stale larger capacity.
func TestUnitDiskPoolUpdateFailsWhenPreUpdateDescribeFails(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name         string
		describeResp map[string]interface{}
		describeErr  error
		wantErrText  string
	}{
		{
			name:        "pre-update DescribeDiskPool returns an error",
			describeErr: diskPoolUnitTestGeneric404(),
			wantErrText: "reading current DiskPool before update",
		},
		{
			name: "pre-update DescribeDiskPool omits CapacityGb",
			describeResp: map[string]interface{}{
				"DiskPoolId": "dp-unit-test",
				"Status":     diskPoolStatusRunning,
			},
			wantErrText: "missing $.DiskPool.CapacityGb",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := diskPoolUnitTestResource(t, ctx)
			resourceSchema, objType := diskPoolUnitTestSchema(t, ctx, r)

			stateValue := diskPoolUnitTestModelValue(t, objType, 10240, nil)
			planValue := diskPoolUnitTestModelValue(t, objType, 15360, nil)

			updateCalled := false
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&EbsService{}), "DescribeDiskPool",
				func(_ *EbsService, _ context.Context, id, regionId string) (map[string]interface{}, error) {
					return tc.describeResp, tc.describeErr
				})
			defer patches.Reset()
			patches.ApplyMethod(reflect.TypeOf(&EbsService{}), "UpdateDiskPool",
				func(_ *EbsService, _ context.Context, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
					updateCalled = true
					return map[string]interface{}{"DiskPoolId": "dp-unit-test"}, nil
				})

			req := fwresource.UpdateRequest{
				Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
				State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
			}
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			r.Update(ctx, req, resp)

			assert.True(t, resp.Diagnostics.HasError())
			assert.Contains(t, diskPoolUnitTestDiagnosticsText(resp.Diagnostics), tc.wantErrText)
			assert.False(t, updateCalled, "UpdateDiskPool must not be called when resize direction cannot be determined")

			var model diskPoolResourceModel
			if diags := resp.State.Get(ctx, &model); diags.HasError() {
				t.Fatalf("reading the state after failed update: %v", diags)
			}
			assert.Equal(t, int64(10240), model.CapacityGb.ValueInt64())
		})
	}
}
