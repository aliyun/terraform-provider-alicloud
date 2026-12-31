package sslcertificateservice

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitWarehouseNotFoundErrorClassification(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "plain error", err: stderrors.New("boom"), want: false},
		{name: "typed http 404", err: &tea.SDKError{StatusCode: tea.Int(http.StatusNotFound), Code: tea.String("Other")}, want: true},
		{name: "literal code 404", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("404")}, want: true},
		{name: "product NotFound on 400", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("NotFound")}, want: true},
		{name: "product NotFound.x on 404", err: &tea.SDKError{StatusCode: tea.Int(http.StatusNotFound), Code: tea.String("NotFound.cas-wh-x")}, want: true},
		{name: "permission error mentioning NotFound only in message", err: &tea.SDKError{StatusCode: tea.Int(http.StatusForbidden), Code: tea.String("Forbidden.NoPermission"), Message: tea.String("resource NotFound mentioned")}, want: false},
		{name: "delete protection is not not-found", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("InvalidStatus.DeleteProtection"), Message: tea.String("not allowed")}, want: false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := isWarehouseNotFoundError(tc.err); got != tc.want {
				t.Fatalf("isWarehouseNotFoundError() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitWarehouseIdValidation(t *testing.T) {
	t.Parallel()
	cases := []struct {
		id    string
		valid bool
	}{
		{id: "cas-wh-Q7ID6V", valid: true},
		{id: "cas-wh-uc-gl2bsq", valid: true},
		{id: "", valid: false},
		{id: " cas-wh-Q7ID6V", valid: false},
		{id: "cas-wh-Q7ID6V ", valid: false},
		{id: "cas wh", valid: false},
		{id: `cas-wh-"x"`, valid: false},
		{id: `cas-wh-\x`, valid: false},
		{id: "cas-wh-x\n", valid: false},
	}
	for _, tc := range cases {
		err := validateWarehouseId(tc.id)
		if tc.valid && err != nil {
			t.Fatalf("validateWarehouseId(%q) unexpected error: %v", tc.id, err)
		}
		if !tc.valid && err == nil {
			t.Fatalf("validateWarehouseId(%q) = nil, want error", tc.id)
		}
	}
}

func TestUnitWarehouseListResponseParsing(t *testing.T) {
	t.Parallel()
	if items, err := warehouseListItems(map[string]interface{}{"Data": nil, "TotalCount": 0}); err != nil || len(items) != 0 {
		t.Fatalf("null Data with TotalCount=0 = (%v, %v), want empty result", items, err)
	}
	if items, err := warehouseListItems(map[string]interface{}{"TotalCount": 0}); err != nil || len(items) != 0 {
		t.Fatalf("missing Data with TotalCount=0 = (%v, %v), want empty result", items, err)
	}
	if _, err := warehouseListItems(map[string]interface{}{"Data": nil, "TotalCount": 1}); err == nil {
		t.Fatal("null Data with positive TotalCount must be contract drift")
	}
	if _, err := warehouseListItems(map[string]interface{}{"TotalCount": 1}); err == nil {
		t.Fatal("missing Data with positive TotalCount must be contract drift")
	}
	if _, err := warehouseListItems(map[string]interface{}{"TotalCount": "zero"}); err == nil {
		t.Fatal("missing Data with non-numeric TotalCount must be contract drift")
	}
	if items, err := warehouseListItems(map[string]interface{}{"Data": []interface{}{}}); err != nil || len(items) != 0 {
		t.Fatalf("empty Data array = (%v, %v), want empty result", items, err)
	}
	items, err := warehouseListItems(map[string]interface{}{"Data": []interface{}{
		map[string]interface{}{"WarehouseInstanceId": "a"},
		map[string]interface{}{"WarehouseInstanceId": "b"},
	}})
	if err != nil || len(items) != 2 {
		t.Fatalf("Data array = (%v, %v), want 2 items", items, err)
	}
	if _, err := warehouseListItems(map[string]interface{}{"Data": "not-an-array"}); err == nil {
		t.Fatal("non-array Data must be contract drift")
	}
	if _, err := warehouseListItems(map[string]interface{}{"Data": []interface{}{"not-an-object"}}); err == nil {
		t.Fatal("non-object Data item must be contract drift")
	}

	if next, err := warehouseListNextToken(map[string]interface{}{}); err != nil || next != "" {
		t.Fatalf("missing NextToken = (%q, %v), want empty", next, err)
	}
	if next, err := warehouseListNextToken(map[string]interface{}{"NextToken": "token-2"}); err != nil || next != "token-2" {
		t.Fatalf("NextToken = (%q, %v), want token-2", next, err)
	}
	if _, err := warehouseListNextToken(map[string]interface{}{"NextToken": float64(2)}); err == nil {
		t.Fatal("non-string NextToken must be contract drift")
	}
}

func TestUnitWarehouseStateMapping(t *testing.T) {
	t.Parallel()
	configured := warehouseResourceModel{
		Id:   types.StringValue("cas-wh-Q7ID6V"),
		Name: types.StringValue("configured"),
		Type: types.StringValue("uploadedCertificate"),
		Biz:  types.StringValue("contract"),
	}
	imported := warehouseResourceModel{Id: types.StringValue("cas-wh-Q7ID6V")}

	model, warning, err := warehouseState(map[string]interface{}{
		"WarehouseInstanceId": "cas-wh-Q7ID6V",
		"WarehouseName":       "reported",
		"WarehouseType":       "pcaCertificate",
	}, "cas-wh-Q7ID6V", configured)
	if err != nil || warning != "" {
		t.Fatalf("accepted WarehouseType = (%q, %v), want no warning or error", warning, err)
	}
	if model.Name.ValueString() != "reported" || model.Type.ValueString() != "pcaCertificate" || model.Biz.ValueString() != "contract" {
		t.Fatalf("unexpected mapped model: %+v", model)
	}
	if model.WarehouseInstanceId.ValueString() != "cas-wh-Q7ID6V" || model.Id.ValueString() != "cas-wh-Q7ID6V" {
		t.Fatalf("identity not mapped: %+v", model)
	}

	model, warning, err = warehouseState(map[string]interface{}{
		"WarehouseInstanceId": "cas-wh-Q7ID6V",
		"WarehouseName":       "reported",
		"WarehouseType":       "pcaCaCert",
	}, "cas-wh-Q7ID6V", configured)
	if err != nil {
		t.Fatalf("unmapped type on refresh must keep the configured value, got error: %v", err)
	}
	if warning == "" || model.Type.ValueString() != "uploadedCertificate" {
		t.Fatalf("unmapped type on refresh = (%q, %q), want warning and kept type", warning, model.Type.ValueString())
	}

	if _, _, err := warehouseState(map[string]interface{}{
		"WarehouseInstanceId": "cas-wh-Q7ID6V",
		"WarehouseName":       "reported",
		"WarehouseType":       "pcaCaCert",
	}, "cas-wh-Q7ID6V", imported); err == nil {
		t.Fatal("unmapped WarehouseType on import must fail")
	}

	if _, _, err := warehouseState(map[string]interface{}{
		"WarehouseInstanceId": "cas-wh-Q7ID6V",
		"WarehouseName":       "reported",
		"WarehouseType":       float64(1),
	}, "cas-wh-Q7ID6V", configured); err == nil {
		t.Fatal("non-string WarehouseType must be contract drift")
	}

	if _, _, err := warehouseState(map[string]interface{}{
		"WarehouseInstanceId": "cas-wh-Q7ID6V",
		"WarehouseName":       "reported",
	}, "cas-wh-Q7ID6V", imported); err == nil {
		t.Fatal("missing WarehouseType on import must fail")
	}

	if _, _, err := warehouseState(map[string]interface{}{
		"WarehouseInstanceId": "cas-wh-Q7ID6V",
		"WarehouseType":       "uploadedCertificate",
	}, "cas-wh-Q7ID6V", configured); err == nil {
		t.Fatal("missing WarehouseName must fail")
	}
}

// warehouseUnitClient points the cas transport at an in-process test server so
// the ListWarehouse request and pagination loop can be exercised without cloud
// access.
func warehouseUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse unit-test request: %v", err)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-access-key").
		SetAccessKeySecret("unit-secret-key"))
	if err != nil {
		t.Fatalf("create unit credential: %s", err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("cas", endpoint)
	conf := config.Config{
		RegionId:             "cn-hangzhou",
		AccessKey:            "unit-access-key",
		SecretKey:            "unit-secret-key",
		AccountType:          "Domestic",
		Protocol:             "http",
		Endpoints:            endpoints,
		SkipRegionValidation: true,
		Credential:           credential,
	}
	aliClient, err := client.NewClient(&conf)
	if err != nil {
		t.Fatalf("create unit client: %s", err)
	}
	return aliClient
}

func TestUnitWarehouseDescribePagination(t *testing.T) {
	const targetId = "cas-wh-Q7ID6V"
	var requests int32
	aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if action := r.FormValue("Action"); action != "ListWarehouse" {
			t.Errorf("unexpected action %q", action)
		}
		if filter := r.FormValue("WarehouseInstanceIds"); filter != fmt.Sprintf(`["%s"]`, targetId) {
			t.Errorf("unexpected WarehouseInstanceIds filter %q", filter)
		}
		if size := r.FormValue("MaxResults"); size != fmt.Sprint(warehouseListPageSize) {
			t.Errorf("unexpected MaxResults %q", size)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("NextToken") == "" {
			fmt.Fprint(w, `{"TotalCount":2,"MaxResults":20,"NextToken":"page-2","RequestId":"req-1","Data":[{"WarehouseInstanceId":"cas-wh-other","WarehouseName":"other","WarehouseType":"uploadedCertificate"}]}`)
			return
		}
		if r.FormValue("NextToken") != "page-2" {
			t.Errorf("unexpected NextToken %q", r.FormValue("NextToken"))
		}
		fmt.Fprintf(w, `{"TotalCount":2,"MaxResults":20,"RequestId":"req-2","Data":[{"WarehouseInstanceId":%q,"WarehouseName":"target","WarehouseType":"pcaCertificate"}]}`, targetId)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	service := NewSslCertificatesServiceServiceV2(aliClient)
	object, err := service.DescribeSslCertificatesServiceWarehouseContext(ctx, targetId)
	if err != nil {
		t.Fatalf("DescribeSslCertificatesServiceWarehouseContext() error: %v", err)
	}
	if object["WarehouseName"] != "target" || object["WarehouseType"] != "pcaCertificate" {
		t.Fatalf("unexpected matched item: %#v", object)
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("requests = %d, want 2 pages", got)
	}
}

func TestUnitWarehouseDescribeNotFoundAndLimit(t *testing.T) {
	t.Run("exhausted pages without target", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"TotalCount":1,"MaxResults":20,"RequestId":"req-1","Data":[{"WarehouseInstanceId":"cas-wh-other","WarehouseName":"other","WarehouseType":"uploadedCertificate"}]}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := NewSslCertificatesServiceServiceV2(aliClient).DescribeSslCertificatesServiceWarehouseContext(ctx, "cas-wh-Q7ID6V")
		if err == nil || !errs.IsProviderNotFound(err) {
			t.Fatalf("exhausted walk = %v, want provider not-found", err)
		}
	})

	t.Run("product NotFound code on 400", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"Code":"NotFound","Message":"The resource not found.","RequestId":"req-1"}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := NewSslCertificatesServiceServiceV2(aliClient).DescribeSslCertificatesServiceWarehouseContext(ctx, "cas-wh-Q7ID6V")
		if err == nil || !errs.IsProviderNotFound(err) {
			t.Fatalf("400 NotFound = %v, want provider not-found", err)
		}
	})

	t.Run("permission error is not not-found", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"Code":"Forbidden.NoPermission","Message":"NotFound-shaped prose","RequestId":"req-1"}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := NewSslCertificatesServiceServiceV2(aliClient).DescribeSslCertificatesServiceWarehouseContext(ctx, "cas-wh-Q7ID6V")
		if err == nil || errs.IsProviderNotFound(err) {
			t.Fatalf("permission error = %v, want a non-not-found error", err)
		}
	})

	t.Run("page cap keeps the result incomplete", func(t *testing.T) {
		var requests int32
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&requests, 1)
			fmt.Fprintf(w, `{"TotalCount":1000,"MaxResults":20,"NextToken":"next-%d","RequestId":"req","Data":[{"WarehouseInstanceId":"cas-wh-other","WarehouseName":"other","WarehouseType":"uploadedCertificate"}]}`, atomic.LoadInt32(&requests))
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := NewSslCertificatesServiceServiceV2(aliClient).DescribeSslCertificatesServiceWarehouseContext(ctx, "cas-wh-Q7ID6V")
		if err == nil || errs.IsProviderNotFound(err) || !strings.Contains(err.Error(), "more than 100 pages") {
			t.Fatalf("page cap error = %v, want incomplete-walk error", err)
		}
		if got := atomic.LoadInt32(&requests); got != int32(warehouseListMaxPages) {
			t.Fatalf("requests = %d, want %d", got, warehouseListMaxPages)
		}
	})

	t.Run("missing deadline is rejected", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			t.Error("no request may be sent without an operation deadline")
			w.WriteHeader(http.StatusInternalServerError)
		})
		_, err := NewSslCertificatesServiceServiceV2(aliClient).DescribeSslCertificatesServiceWarehouseContext(context.Background(), "cas-wh-Q7ID6V")
		if err == nil || !strings.Contains(err.Error(), "context deadline") {
			t.Fatalf("missing deadline error = %v, want deadline diagnostic", err)
		}
	})

	t.Run("unreadable item id is drift, not not-found", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"TotalCount":1,"MaxResults":20,"RequestId":"req-1","Data":[{"WarehouseInstanceId":7,"WarehouseName":"bad","WarehouseType":"uploadedCertificate"}]}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, err := NewSslCertificatesServiceServiceV2(aliClient).DescribeSslCertificatesServiceWarehouseContext(ctx, "cas-wh-Q7ID6V")
		if err == nil || errs.IsProviderNotFound(err) || !strings.Contains(err.Error(), "unreadable WarehouseInstanceId") {
			t.Fatalf("unreadable item error = %v, want contract-drift error", err)
		}
	})
}

func TestUnitWarehouseWaitForVisibilityErrors(t *testing.T) {
	previousInterval := warehouseVisibilityPollInterval
	warehouseVisibilityPollInterval = 5 * time.Millisecond
	t.Cleanup(func() { warehouseVisibilityPollInterval = previousInterval })

	t.Run("immediate api error fails fast without a deadline claim", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"Code":"Forbidden.NoPermission","Message":"No permissions.","RequestId":"req-1"}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		start := time.Now()
		_, err := waitForWarehouseVisible(ctx, aliClient, "cas-wh-Q7ID6V", time.Now().Add(10*time.Second))
		if err == nil || errs.IsProviderNotFound(err) {
			t.Fatalf("permission error = %v, want a non-not-found error", err)
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("immediate API error took %s, want a fast failure", elapsed)
		}
		if strings.Contains(strings.ToLower(err.Error()), "create deadline") {
			t.Fatalf("immediate API error must not be reported as a create timeout: %v", err)
		}
	})

	t.Run("deadline bounds the wait", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"TotalCount":0,"MaxResults":20,"RequestId":"req","Data":[]}`)
		})
		deadline := time.Now().Add(300 * time.Millisecond)
		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		start := time.Now()
		_, err := waitForWarehouseVisible(ctx, aliClient, "cas-wh-Q7ID6V", deadline)
		if err == nil {
			t.Fatal("an absent warehouse must fail when the deadline expires")
		}
		lower := strings.ToLower(err.Error())
		if !stderrors.Is(err, context.DeadlineExceeded) &&
			!strings.Contains(lower, "timeout") &&
			!strings.Contains(lower, "deadline") &&
			!strings.Contains(lower, "budget") {
			t.Fatalf("deadline error = %v, want a deadline or timeout error", err)
		}
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Fatalf("deadline wait took %s, want a bounded wait", elapsed)
		}
	})

	t.Run("cancellation stops the wait", func(t *testing.T) {
		var requests int32
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&requests, 1)
			fmt.Fprint(w, `{"TotalCount":0,"MaxResults":20,"RequestId":"req","Data":[]}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		waitDone := make(chan error, 1)
		go func() {
			_, err := waitForWarehouseVisible(ctx, aliClient, "cas-wh-Q7ID6V", time.Now().Add(10*time.Second))
			waitDone <- err
		}()
		time.Sleep(50 * time.Millisecond)
		cancel()
		select {
		case err := <-waitDone:
			if err == nil || (!stderrors.Is(err, context.Canceled) && !strings.Contains(strings.ToLower(err.Error()), "canceled")) {
				t.Fatalf("cancellation error = %v, want context canceled", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("wait did not stop after context cancellation")
		}
		afterCancel := atomic.LoadInt32(&requests)
		// Let an in-flight refresh settle, then require polling to stop.
		time.Sleep(150 * time.Millisecond)
		settled := atomic.LoadInt32(&requests)
		time.Sleep(80 * time.Millisecond)
		if got := atomic.LoadInt32(&requests); got != settled {
			t.Fatalf("requests grew after cancellation: %d -> %d", settled, got)
		}
		if settled > afterCancel+2 {
			t.Fatalf("wait kept polling after cancellation: %d -> %d", afterCancel, settled)
		}
	})
}

func TestUnitWarehouseWaitForVisibility(t *testing.T) {
	const targetId = "cas-wh-Q7ID6V"
	previousInterval := warehouseVisibilityPollInterval
	warehouseVisibilityPollInterval = 5 * time.Millisecond
	t.Cleanup(func() { warehouseVisibilityPollInterval = previousInterval })

	var requests int32
	aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		// Stay absent past StateChangeConf's default NotFoundChecks (20) so the
		// test fails if the wait regresses to a nil pending result.
		if atomic.AddInt32(&requests, 1) <= 25 {
			fmt.Fprint(w, `{"TotalCount":0,"MaxResults":20,"RequestId":"req","Data":[]}`)
			return
		}
		fmt.Fprintf(w, `{"TotalCount":1,"MaxResults":20,"RequestId":"req","Data":[{"WarehouseInstanceId":%q,"WarehouseName":"target","WarehouseType":"uploadedCertificate"}]}`, targetId)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	object, err := waitForWarehouseVisible(ctx, aliClient, targetId, time.Now().Add(30*time.Second))
	if err != nil {
		t.Fatalf("waitForWarehouseVisible() error: %v", err)
	}
	if object["WarehouseName"] != "target" {
		t.Fatalf("unexpected visible object: %#v", object)
	}
	if got := atomic.LoadInt32(&requests); got != 26 {
		t.Fatalf("requests = %d, want 26 visibility polls", got)
	}
}

func TestUnitWarehouseBizEquivalence(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		config      types.String
		state       types.String
		wantReplace bool
	}{
		{name: "empty config against omitted state", config: types.StringValue(""), state: types.StringNull(), wantReplace: false},
		{name: "omitted config against empty state", config: types.StringNull(), state: types.StringValue(""), wantReplace: false},
		{name: "same value", config: types.StringValue("contract"), state: types.StringValue("contract"), wantReplace: false},
		{name: "different values", config: types.StringValue("contract"), state: types.StringValue("trade"), wantReplace: true},
		{name: "set against omitted", config: types.StringValue("contract"), state: types.StringNull(), wantReplace: true},
		{name: "empty against set", config: types.StringValue(""), state: types.StringValue("contract"), wantReplace: true},
	}
	for _, tc := range cases {
		resp := planmodifier.StringResponse{PlanValue: tc.config}
		warehouseBizRequiresReplaceModifier{}.PlanModifyString(context.Background(), planmodifier.StringRequest{
			ConfigValue: tc.config,
			PlanValue:   tc.config,
			StateValue:  tc.state,
			State:       tfsdk.State{Raw: tftypes.NewValue(tftypes.Bool, true)},
			Plan:        tfsdk.Plan{Raw: tftypes.NewValue(tftypes.Bool, true)},
		}, &resp)
		if resp.RequiresReplace != tc.wantReplace {
			t.Fatalf("%s: RequiresReplace = %v, want %v", tc.name, resp.RequiresReplace, tc.wantReplace)
		}
		if !resp.PlanValue.Equal(tc.config) {
			t.Fatalf("%s: plan value changed to %v, want %v", tc.name, resp.PlanValue, tc.config)
		}
	}

	for _, tc := range []struct {
		name   string
		config types.String
		plan   types.String
		state  types.String
		want   bool
	}{
		{name: "unknown config against known state", config: types.StringUnknown(), plan: types.StringUnknown(), state: types.StringValue("contract"), want: true},
		{name: "unknown config against omitted state", config: types.StringUnknown(), plan: types.StringUnknown(), state: types.StringNull(), want: true},
		{name: "destroy plan", config: types.StringNull(), plan: types.StringNull(), state: types.StringValue("contract"), want: false},
	} {
		resp := planmodifier.StringResponse{PlanValue: tc.plan}
		warehouseBizRequiresReplaceModifier{}.PlanModifyString(context.Background(), planmodifier.StringRequest{
			ConfigValue: tc.config,
			PlanValue:   tc.plan,
			StateValue:  tc.state,
			State:       tfsdk.State{Raw: tftypes.NewValue(tftypes.Bool, true)},
			Plan:        tfsdk.Plan{Raw: tftypes.NewValue(tftypes.Bool, true)},
		}, &resp)
		if tc.name == "destroy plan" {
			req := planmodifier.StringRequest{ConfigValue: tc.config, PlanValue: tc.plan, StateValue: tc.state, State: tfsdk.State{Raw: tftypes.NewValue(tftypes.Bool, true)}, Plan: tfsdk.Plan{}}
			resp = planmodifier.StringResponse{PlanValue: tc.plan}
			warehouseBizRequiresReplaceModifier{}.PlanModifyString(context.Background(), req, &resp)
		}
		if resp.RequiresReplace != tc.want {
			t.Fatalf("%s: RequiresReplace = %v, want %v", tc.name, resp.RequiresReplace, tc.want)
		}
	}

	createResp := planmodifier.StringResponse{PlanValue: types.StringValue("contract")}
	warehouseBizRequiresReplaceModifier{}.PlanModifyString(context.Background(), planmodifier.StringRequest{
		ConfigValue: types.StringValue("contract"),
		PlanValue:   types.StringValue("contract"),
		StateValue:  types.StringNull(),
		State:       tfsdk.State{},
		Plan:        tfsdk.Plan{Raw: tftypes.NewValue(tftypes.Bool, true)},
	}, &createResp)
	if createResp.RequiresReplace {
		t.Fatal("creation must not be flagged as a replacement")
	}

	configured := warehouseResourceModel{
		Id:   types.StringValue("cas-wh-Q7ID6V"),
		Name: types.StringValue("configured"),
		Type: types.StringValue("uploadedCertificate"),
		Biz:  types.StringValue(""),
	}
	model, _, err := warehouseState(map[string]interface{}{
		"WarehouseInstanceId": "cas-wh-Q7ID6V",
		"WarehouseName":       "configured",
		"WarehouseType":       "uploadedCertificate",
	}, "cas-wh-Q7ID6V", configured)
	if err != nil {
		t.Fatalf("warehouseState() error: %v", err)
	}
	if model.Biz.IsNull() || model.Biz.ValueString() != "" {
		t.Fatalf("empty biz state = %v, want the configured empty string preserved", model.Biz)
	}
}

func TestUnitWarehouseCreateOutcomeUnknown(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "unreadable response", err: &client.UnreadableResponseError{StatusCode: 200, Cause: fmt.Errorf("%w: bad json", client.ErrUnreadableResponse)}, want: true},
		{name: "deadline during call", err: context.DeadlineExceeded, want: true},
		{name: "server 5xx", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadGateway), Code: tea.String("BadGateway")}, want: true},
		{name: "internal error code", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("InternalError")}, want: true},
		{name: "internal error code without status", err: &tea.SDKError{Code: tea.String("InternalError")}, want: true},
		{name: "internal error code with 5xx status", err: &tea.SDKError{StatusCode: tea.Int(http.StatusInternalServerError), Code: tea.String("InternalError")}, want: true},
		{name: "request not sent", err: fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.Canceled), want: false},
		{name: "rejected response", err: fmt.Errorf("%w: status 400", client.ErrRpcRejectedResponse), want: false},
		{name: "business 4xx refusal", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("InvalidParameter")}, want: false},
		{name: "throttling refusal", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("FlowControlError")}, want: false},
	}
	for _, tc := range cases {
		if got := warehouseCreateOutcomeUnknown(tc.err); got != tc.want {
			t.Fatalf("%s: warehouseCreateOutcomeUnknown() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUnitWarehouseCreatePolicyRetryClassification(t *testing.T) {
	t.Parallel()
	policy := warehouseCreatePolicy()
	if policy.MaxServer5xxRetries != 0 || policy.MaxTransientInfraRetries != 0 {
		t.Fatalf("warehouseCreatePolicy must not replay ambiguous writes: server5xx=%d transientInfra=%d", policy.MaxServer5xxRetries, policy.MaxTransientInfraRetries)
	}
	cases := []struct {
		name string
		err  error
		want helper.RetryErrorClass
	}{
		{name: "internal error code", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("InternalError")}, want: helper.RetryClassServer5xx},
		{name: "business refusal", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("InvalidParameter")}, want: helper.RetryClassNonRetryable},
		{name: "flow control", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("FlowControlError")}, want: helper.RetryClassCustom},
		{name: "too many requests", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("RequestsTooMany")}, want: helper.RetryClassCustom},
		{name: "system upgrading", err: &tea.SDKError{StatusCode: tea.Int(http.StatusBadRequest), Code: tea.String("OperationDenied.SystemUpgrading")}, want: helper.RetryClassCustom},
	}
	for _, tc := range cases {
		if got := helper.ClassifyRetryError(tc.err, policy.ExtraRetryable); got != tc.want {
			t.Fatalf("%s: ClassifyRetryError() = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func warehouseUnitResource(t *testing.T, apiClient *client.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewWarehouseResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", resp.Diagnostics)
	}
	return r
}

func warehouseUnitSchemaAndType(t *testing.T, r fwresource.Resource) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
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

func warehouseUnitValue(objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(objType, values)
}

func warehouseUnitTimeoutsValue(t *testing.T, objType tftypes.Object) tftypes.Value {
	t.Helper()
	attrType, ok := objType.AttributeTypes["timeouts"]
	if !ok {
		t.Fatal("the schema has no timeouts block")
	}
	timeoutsType, ok := attrType.(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts is %T, want tftypes.Object", attrType)
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, inner := range timeoutsType.AttributeTypes {
		values[name] = tftypes.NewValue(inner, nil)
	}
	return tftypes.NewValue(timeoutsType, values)
}

func warehouseUnitStateString(t *testing.T, state tfsdk.State, name string) (string, bool) {
	t.Helper()
	var v types.String
	if diags := state.GetAttribute(context.Background(), path.Root(name), &v); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if v.IsNull() || v.IsUnknown() {
		return "", true
	}
	return v.ValueString(), false
}

func TestUnitWarehouseLookupCandidatesByNameType(t *testing.T) {
	const name = "tfaccwarehouse12345"
	t.Run("lists matching candidates across pages", func(t *testing.T) {
		var requests int32
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&requests, 1)
			if r.FormValue("NextToken") == "" {
				fmt.Fprint(w, `{"TotalCount":2,"MaxResults":20,"NextToken":"page-2","RequestId":"req-1","Data":[{"WarehouseInstanceId":"cas-wh-other","WarehouseName":"other","WarehouseType":"uploadedCertificate"}]}`)
				return
			}
			fmt.Fprintf(w, `{"TotalCount":2,"MaxResults":20,"RequestId":"req-2","Data":[{"WarehouseInstanceId":"cas-wh-existing","WarehouseName":%q,"WarehouseType":"uploadedCertificate"}]}`, name)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		candidates, err := lookupWarehouseCandidatesByNameType(ctx, aliClient, name, "uploadedCertificate")
		if err != nil || len(candidates) != 1 || candidates[0] != "cas-wh-existing" {
			t.Fatalf("lookup = (%v, %v), want [cas-wh-existing]", candidates, err)
		}
		if got := atomic.LoadInt32(&requests); got != 2 {
			t.Fatalf("requests = %d, want 2 pages", got)
		}
	})
	t.Run("lists multiple matching candidates", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"TotalCount":2,"MaxResults":20,"RequestId":"req-1","Data":[{"WarehouseInstanceId":"cas-wh-a","WarehouseName":%q,"WarehouseType":"uploadedCertificate"},{"WarehouseInstanceId":"cas-wh-b","WarehouseName":%q,"WarehouseType":"uploadedCertificate"}]}`, name, name)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		candidates, err := lookupWarehouseCandidatesByNameType(ctx, aliClient, name, "uploadedCertificate")
		if err != nil || len(candidates) != 2 {
			t.Fatalf("lookup = (%v, %v), want 2 candidates", candidates, err)
		}
	})
	t.Run("same name with a different type is excluded", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"TotalCount":1,"MaxResults":20,"RequestId":"req-1","Data":[{"WarehouseInstanceId":"cas-wh-other-type","WarehouseName":%q,"WarehouseType":"personal"}]}`, name)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		candidates, err := lookupWarehouseCandidatesByNameType(ctx, aliClient, name, "uploadedCertificate")
		if err != nil || len(candidates) != 0 {
			t.Fatalf("lookup = (%v, %v), want no candidates", candidates, err)
		}
	})
	t.Run("same name with an unmappable reported type is still listed", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"TotalCount":1,"MaxResults":20,"RequestId":"req-1","Data":[{"WarehouseInstanceId":"cas-wh-unmapped","WarehouseName":%q,"WarehouseType":"pcaCaCert"}]}`, name)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		candidates, err := lookupWarehouseCandidatesByNameType(ctx, aliClient, name, "uploadedCertificate")
		if err != nil || len(candidates) != 1 || candidates[0] != "cas-wh-unmapped" {
			t.Fatalf("lookup = (%v, %v), want [cas-wh-unmapped]", candidates, err)
		}
	})
	t.Run("no match returns no candidates", func(t *testing.T) {
		aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"TotalCount":0,"MaxResults":20,"RequestId":"req-1","Data":[]}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		candidates, err := lookupWarehouseCandidatesByNameType(ctx, aliClient, name, "uploadedCertificate")
		if err != nil || len(candidates) != 0 {
			t.Fatalf("lookup = (%v, %v), want no candidates", candidates, err)
		}
	})
}

// TestUnitWarehouseCreateUncertainDoesNotAdoptExistingWarehouse replays the
// QA-WH-01 counterexample: a sole warehouse with the same name and type already
// exists outside state, and Create neither finishes with a known outcome nor
// returns an identity. Ownership cannot be proven, so the provider must not
// write that ID to state and must point at it only for an intentional import.
func TestUnitWarehouseCreateUncertainDoesNotAdoptExistingWarehouse(t *testing.T) {
	const name = "tfaccwarehouse12345"
	const existingId = "cas-wh-preexisting"
	cases := []struct {
		name   string
		create func(http.ResponseWriter)
	}{
		{
			name: "errored create with unknown outcome",
			create: func(w http.ResponseWriter) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, `{"Code":"InternalError","Message":"server error","RequestId":"req-create"}`)
			},
		},
		{
			name: "success response without a usable warehouse instance id",
			create: func(w http.ResponseWriter) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"RequestId":"req-create"}`)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var listCalls int32
			aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				switch action := r.FormValue("Action"); action {
				case "CreateWarehouse":
					tc.create(w)
				case "ListWarehouse":
					atomic.AddInt32(&listCalls, 1)
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprintf(w, `{"TotalCount":1,"MaxResults":20,"RequestId":"req-list","Data":[{"WarehouseInstanceId":%q,"WarehouseName":%q,"WarehouseType":"uploadedCertificate"}]}`, existingId, name)
				default:
					t.Errorf("unexpected action %q", action)
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := warehouseUnitResource(t, aliClient)
			resourceSchema, objType := warehouseUnitSchemaAndType(t, r)
			planValue := warehouseUnitValue(objType, map[string]tftypes.Value{
				"id":                    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"warehouse_instance_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"name":                  tftypes.NewValue(tftypes.String, name),
				"type":                  tftypes.NewValue(tftypes.String, "uploadedCertificate"),
				"timeouts":              warehouseUnitTimeoutsValue(t, objType),
			})
			req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
			resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

			r.Create(context.Background(), req, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("Create must fail when ownership of the warehouse cannot be proven")
			}
			if got := resp.State.Raw.String(); got != planValue.String() {
				t.Fatalf("Create mutated state after an uncertain outcome: %s, want it untouched", got)
			}
			if strings.Contains(resp.State.Raw.String(), existingId) {
				t.Fatalf("Create recorded the pre-existing warehouse %q in state", existingId)
			}
			detail := resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(detail, "terraform import") || !strings.Contains(detail, existingId) {
				t.Fatalf("diagnostic detail %q must point at the existing warehouse for an intentional import", detail)
			}
			if got := atomic.LoadInt32(&listCalls); got == 0 {
				t.Fatal("expected a ListWarehouse candidate lookup for import guidance")
			}
		})
	}
}

func TestUnitWarehouseCreateInternalErrorNotReplayed(t *testing.T) {
	const name = "tfaccwarehouse12345"
	const existingId = "cas-wh-preexisting"
	var createCalls int32
	aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch action := r.FormValue("Action"); action {
		case "CreateWarehouse":
			atomic.AddInt32(&createCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"Code":"InternalError","Message":"internal error","RequestId":"req-create-400"}`)
		case "ListWarehouse":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"TotalCount":1,"MaxResults":20,"RequestId":"req-list","Data":[{"WarehouseInstanceId":%q,"WarehouseName":%q,"WarehouseType":"uploadedCertificate"}]}`, existingId, name)
		default:
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := warehouseUnitResource(t, aliClient)
	resourceSchema, objType := warehouseUnitSchemaAndType(t, r)
	planValue := warehouseUnitValue(objType, map[string]tftypes.Value{
		"id":                    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"warehouse_instance_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"name":                  tftypes.NewValue(tftypes.String, name),
		"type":                  tftypes.NewValue(tftypes.String, "uploadedCertificate"),
		"timeouts":              warehouseUnitTimeoutsValue(t, objType),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Fatalf("CreateWarehouse calls = %d, want 1", got)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail when the CreateWarehouse outcome is unknown")
	}
	if got := resp.State.Raw.String(); got != planValue.String() {
		t.Fatalf("Create mutated state after an unknown outcome: %s, want it untouched", got)
	}
	if strings.Contains(resp.State.Raw.String(), existingId) {
		t.Fatalf("Create recorded the pre-existing warehouse %q in state", existingId)
	}
	diag := resp.Diagnostics.Errors()[0]
	if !strings.Contains(diag.Summary(), "CreateWarehouse outcome is unknown") {
		t.Fatalf("diagnostic summary %q must report the unknown CreateWarehouse outcome", diag.Summary())
	}
	if !strings.Contains(diag.Detail(), "terraform import") || !strings.Contains(diag.Detail(), existingId) {
		t.Fatalf("diagnostic detail %q must point at the existing warehouse for an intentional import", diag.Detail())
	}
}

func TestUnitWarehouseCreateBusinessRefusalNotRetried(t *testing.T) {
	const name = "tfaccwarehouse12345"
	var createCalls int32
	aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if action := r.FormValue("Action"); action != "CreateWarehouse" {
			t.Errorf("unexpected action %q", action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		atomic.AddInt32(&createCalls, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"Code":"InvalidParameter","Message":"invalid warehouse name","RequestId":"req-create-400"}`)
	})
	r := warehouseUnitResource(t, aliClient)
	resourceSchema, objType := warehouseUnitSchemaAndType(t, r)
	planValue := warehouseUnitValue(objType, map[string]tftypes.Value{
		"id":                    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"warehouse_instance_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"name":                  tftypes.NewValue(tftypes.String, name),
		"type":                  tftypes.NewValue(tftypes.String, "uploadedCertificate"),
		"timeouts":              warehouseUnitTimeoutsValue(t, objType),
	})
	req := fwresource.CreateRequest{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: planValue}}

	r.Create(context.Background(), req, resp)

	if got := atomic.LoadInt32(&createCalls); got != 1 {
		t.Fatalf("CreateWarehouse calls = %d, want 1", got)
	}
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail on a business refusal")
	}
	if got := resp.State.Raw.String(); got != planValue.String() {
		t.Fatalf("Create mutated state after a business refusal: %s, want it untouched", got)
	}
	diag := resp.Diagnostics.Errors()[0]
	if strings.Contains(diag.Summary(), "outcome is unknown") || strings.Contains(diag.Detail(), "outcome is unknown") {
		t.Fatalf("a business refusal must stay a definite failure: %s: %s", diag.Summary(), diag.Detail())
	}
	if !strings.Contains(diag.Summary(), "calling CreateWarehouse") {
		t.Fatalf("diagnostic summary %q must report the failed CreateWarehouse call", diag.Summary())
	}
}

// TestUnitWarehouseReadPreservesStateOnListContractDrift replays the QA-WH-02
// counterexample: a terminal ListWarehouse page with TotalCount=1 and missing or
// JSON-null Data must be contract drift, not a not-found that removes state.
func TestUnitWarehouseReadPreservesStateOnListContractDrift(t *testing.T) {
	const id = "cas-wh-Q7ID6V"
	cases := []struct {
		name string
		body string
	}{
		{name: "missing Data with positive TotalCount", body: `{"TotalCount":1,"MaxResults":20,"RequestId":"req-1"}`},
		{name: "null Data with positive TotalCount", body: `{"TotalCount":1,"MaxResults":20,"RequestId":"req-1","Data":null}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, tc.body)
			})
			r := warehouseUnitResource(t, aliClient)
			resourceSchema, objType := warehouseUnitSchemaAndType(t, r)
			stateValue := warehouseUnitValue(objType, map[string]tftypes.Value{
				"id":                    tftypes.NewValue(tftypes.String, id),
				"warehouse_instance_id": tftypes.NewValue(tftypes.String, id),
				"name":                  tftypes.NewValue(tftypes.String, "tfaccwarehouse12345"),
				"type":                  tftypes.NewValue(tftypes.String, "uploadedCertificate"),
				"timeouts":              warehouseUnitTimeoutsValue(t, objType),
			})
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

			if !resp.Diagnostics.HasError() {
				t.Fatal("a terminal page without Data proof must fail the read")
			}
			readDetail := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
			if strings.Contains(strings.ToLower(readDetail), "not found") {
				t.Fatalf("contract drift must not be reported as not found: %s", readDetail)
			}
			if got, isNull := warehouseUnitStateString(t, resp.State, "id"); isNull || got != id {
				t.Fatalf("state id = (%q, null=%v), want preserved %q", got, isNull, id)
			}
		})
	}
}

// TestUnitWarehouseDeleteProtectionIsTerminal proves that a delete-protected
// warehouse fails fast with reset guidance instead of repeatedly retrying.
func TestUnitWarehouseDeleteProtectionIsTerminal(t *testing.T) {
	const id = "cas-wh-Q7ID6V"
	var calls int32
	aliClient := warehouseUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if action := r.FormValue("Action"); action != "DeleteWarehouse" {
			t.Errorf("unexpected action %q", action)
		}
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"Code":"InvalidStatus.DeleteProtection","Message":"The resource cannot be deleted in the current state. Try again later.","RequestId":"req-del"}`)
	})
	r := warehouseUnitResource(t, aliClient)
	resourceSchema, objType := warehouseUnitSchemaAndType(t, r)
	stateValue := warehouseUnitValue(objType, map[string]tftypes.Value{
		"id":                    tftypes.NewValue(tftypes.String, id),
		"warehouse_instance_id": tftypes.NewValue(tftypes.String, id),
		"name":                  tftypes.NewValue(tftypes.String, "tfaccwarehouse12345"),
		"type":                  tftypes.NewValue(tftypes.String, "ssl"),
		"timeouts":              warehouseUnitTimeoutsValue(t, objType),
	})
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}

	r.Delete(context.Background(), fwresource.DeleteRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}, resp)

	if !resp.Diagnostics.HasError() {
		t.Fatal("DeleteProtection must fail the delete")
	}
	text := resp.Diagnostics.Errors()[0].Summary() + " " + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(text, "InvalidStatus.DeleteProtection") || !strings.Contains(strings.ToLower(text), "reset") {
		t.Fatalf("diagnostic must explain the reset requirement: %s", text)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("DeleteWarehouse calls = %d, want 1 (DeleteProtection is not retried)", got)
	}
}
