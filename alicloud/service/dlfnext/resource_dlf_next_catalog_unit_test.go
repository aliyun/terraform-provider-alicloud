package dlfnext

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func catalogBusinessNotFoundErr() error {
	return &tea.SDKError{
		StatusCode: tea.Int(401),
		Code:       tea.String("404"),
		Message:    tea.String("the specified catalog does not exist"),
	}
}

func catalogNonAbsenceErrors() map[string]error {
	return map[string]error{
		"payload 404 in authorization error": &tea.SDKError{
			StatusCode: tea.Int(403),
			Code:       tea.String("APINotAuthorize"),
			Message:    tea.String("forbidden"),
			Data:       tea.String("previous response 404"),
		},
		"NotFound text in authorization error": &tea.SDKError{
			StatusCode: tea.Int(403),
			Code:       tea.String("APINotAuthorize"),
			Message:    tea.String("NotFound: access denied"),
		},
	}
}

func catalogAlreadyExistsErr() error {
	return &tea.SDKError{
		StatusCode: tea.Int(409),
		Code:       tea.String("CatalogAlreadyExists"),
		Message:    tea.String("the catalog already exists"),
	}
}

func catalogValidationErr() error {
	return &tea.SDKError{
		StatusCode: tea.Int(400),
		Code:       tea.String("InvalidParameter"),
		Message:    tea.String("the request parameter is invalid"),
	}
}

func catalogThrottlingErr() error {
	return &tea.SDKError{
		StatusCode: tea.Int(503),
		Code:       tea.String("ServiceUnavailable"),
		Message:    tea.String("ServiceUnavailable: Request timed out"),
	}
}

func catalogThrottling400Err() error {
	return &tea.SDKError{
		StatusCode: tea.Int(400),
		Code:       tea.String("Throttling.User"),
		Message:    tea.String("the request was throttled"),
	}
}

func TestUnitDlfNextCatalogCreateRecovery(t *testing.T) {
	if err := decideCatalogCreateRecovery(true, false, true, catalogGetFound); err == nil {
		t.Fatal("AlreadyExists must return an error")
	}
	if err := decideCatalogCreateRecovery(false, true, false, catalogGetFound); err == nil {
		t.Fatal("validation/permission error must return an error")
	}
	if err := decideCatalogCreateRecovery(false, false, true, catalogGetFound); err == nil {
		t.Fatal("ambiguous error with a found catalog must return an actionable error")
	}
	// The recovery message states the no-replay policy mid-sentence, so match
	// it case-insensitively instead of pinning the capitalization.
	if err := decideCatalogCreateRecovery(false, false, true, catalogGetAbsent); err == nil || !strings.Contains(strings.ToLower(err.Error()), "no automatic replay") {
		t.Fatalf("retryable error with an uncertain result must not replay CreateCatalog, err=%v", err)
	}
	if err := decideCatalogCreateRecovery(false, false, false, catalogGetAbsent); err == nil {
		t.Fatal("non-retryable error with absent catalog must return an error")
	}
	if err := decideCatalogCreateRecovery(false, false, true, catalogGetOtherError); err == nil {
		t.Fatal("post-error Get error must return an error")
	}
}

func TestUnitDlfNextCatalogsStableID(t *testing.T) {
	id1 := catalogsID([]string{"alpha", "bravo", "charlie"})
	id2 := catalogsID([]string{"charlie", "alpha", "bravo"})
	if id1 != id2 || id1 == "" {
		t.Fatalf("expected stable non-empty id, got %q and %q", id1, id2)
	}
	if catalogsID([]string{"a", "b"}) == catalogsID([]string{"a", "c"}) {
		t.Fatalf("expected different sets to yield different ids")
	}
}

func TestUnitDlfNextCatalogsStableOrder(t *testing.T) {
	order1 := []catalogItem{{Name: "charlie"}, {Name: "alpha"}, {Name: "bravo"}}
	sorted := sortCatalogItems(order1)
	want := []string{"alpha", "bravo", "charlie"}
	for i, w := range want {
		if sorted[i].Name != w {
			t.Fatalf("sorted[%d] = %q, want %q", i, sorted[i].Name, w)
		}
	}
	if order1[0].Name != "charlie" {
		t.Fatalf("sortCatalogItems must not mutate its input")
	}
}

func TestUnitDlfNextCatalogErrorClassifiersNilSafe(t *testing.T) {
	if isCatalogAlreadyExistsError(catalogValidationErr()) {
		t.Fatalf("validation error must not be classified as already-exists")
	}
	if !isCatalogExplicitClientError(catalogValidationErr()) {
		t.Fatalf("validation error (HTTP 400) must be classified as explicit client error")
	}
	if !isCatalogAlreadyExistsError(catalogAlreadyExistsErr()) {
		t.Fatalf("already-exists error must be classified as already-exists")
	}

	allNilErr := &tea.SDKError{}
	if errs.IsExpectedErrors(allNilErr, []string{"AnyCode"}) {
		t.Fatalf("all-nil SDKError must not match any expected code")
	}
	if isCatalogAlreadyExistsError(allNilErr) || isCatalogExplicitClientError(allNilErr) {
		t.Fatalf("all-nil SDKError must not match a classifier")
	}
	if catalogRetryableError(allNilErr) {
		t.Fatalf("all-nil SDKError must not be classified as retryable")
	}

	nilDataErr := &tea.SDKError{Code: tea.String("SomeOtherCode"), Data: nil, Message: tea.String("msg"), StatusCode: tea.Int(500)}
	if errs.IsExpectedErrors(nilDataErr, []string{"NotFound"}) {
		t.Fatalf("non-matching code with nil Data must not match")
	}

	for _, code := range []int{400, 401, 403} {
		err := &tea.SDKError{Code: tea.String("SomeCode"), Data: nil, Message: tea.String("msg"), StatusCode: tea.Int(code)}
		if !isCatalogExplicitClientError(err) {
			t.Fatalf("HTTP %d must be classified as explicit client error", code)
		}
	}
	if isCatalogExplicitClientError(catalogThrottlingErr()) {
		t.Fatalf("HTTP 503 must not be classified as explicit client error")
	}
	if !IsCatalogNotFoundError(catalogBusinessNotFoundErr()) {
		t.Fatalf("DLF business code 404 must be classified as catalog absence")
	}
	for name, err := range catalogNonAbsenceErrors() {
		if IsCatalogNotFoundError(err) {
			t.Fatalf("%s must not be classified as catalog absence", name)
		}
	}
}

func TestUnitDlfNextCatalogMessageClassifiers(t *testing.T) {
	// The DLF error table is not published, so the classifiers fall back to the
	// exact phrases observed in the responses; generic wording must not match.
	for _, phrase := range []string{
		"catalog test is being created, please retry later",
		"OperationDenied: catalog is being created",
	} {
		if !isCatalogBeingCreatedError(fmt.Errorf("%s", phrase)) {
			t.Fatalf("drop-while-creating phrase %q must be retryable", phrase)
		}
	}
	if isCatalogBeingCreatedError(fmt.Errorf("catalog is not ready")) {
		t.Fatalf("unrelated message must not match the creating classifier")
	}
	for _, phrase := range []string{"Catalog foo already exists", "catalog ALREADY EXISTS"} {
		if !isCatalogAlreadyExistsError(fmt.Errorf("%s", phrase)) {
			t.Fatalf("already-exists phrase %q must be classified as already-exists", phrase)
		}
	}
	if IsCatalogBackendCapacityError(fmt.Errorf("exceed the maximum number of requests")) {
		t.Fatalf("generic throttling wording must not match the capacity classifier")
	}
	for _, phrase := range []string{"too many catalogs in this account", "catalogs being cleaned up, retry in approximately 48 hours"} {
		if !IsCatalogBackendCapacityError(fmt.Errorf("%s", phrase)) {
			t.Fatalf("capacity phrase %q must match the capacity classifier", phrase)
		}
	}
}

func TestUnitDlfNextCatalogExplicitClientThrottling400(t *testing.T) {
	throttling400 := catalogThrottling400Err()
	if !catalogRetryableError(throttling400) {
		t.Fatalf("expected the throttling 400 error to be classified as retryable")
	}
	if isCatalogExplicitClientError(throttling400) {
		t.Fatalf("throttling 400 must not be classified as an explicit client error")
	}
}

func TestUnitDlfNextCatalogTimeoutPolicy(t *testing.T) {
	if got := remainingUntil(time.Now().Add(-1 * time.Second)); got != 0 {
		t.Fatalf("remainingUntil of a passed deadline must be 0, got %v", got)
	}
	if got := remainingUntil(time.Now().Add(2 * time.Second)); got <= 0 || got > 2*time.Second {
		t.Fatalf("remainingUntil of a 2s-future deadline must be in (0, 2s], got %v", got)
	}
}

func catalogCreateWireClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build credential: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatalf("build client: %v", err)
	}
	endpoints.Store("dlfnext", endpoint)
	return client
}

func TestUnitDlfNextCatalogReadRetryEntryBudgetGuards(t *testing.T) {
	tests := []struct {
		name      string
		cancelled bool
		call      func(context.Context, *Service) error
	}{
		{
			name: "describe expired budget",
			call: func(ctx context.Context, service *Service) error {
				_, err := service.DescribeCatalogWithRetryTimeout(ctx, "test-catalog", 0)
				return err
			},
		},
		{
			name:      "describe cancelled context",
			cancelled: true,
			call: func(ctx context.Context, service *Service) error {
				_, err := service.DescribeCatalogWithRetryTimeout(ctx, "test-catalog", time.Minute)
				return err
			},
		},
		{
			name: "list expired budget",
			call: func(ctx context.Context, service *Service) error {
				_, _, err := service.ListCatalogsWithTimeout(ctx, "", "", 10, 0)
				return err
			},
		},
		{
			name:      "list cancelled context",
			cancelled: true,
			call: func(ctx context.Context, service *Service) error {
				_, _, err := service.ListCatalogsWithTimeout(ctx, "", "", 10, time.Minute)
				return err
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := catalogCreateWireClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{})
			})
			ctx := context.Background()
			want := context.DeadlineExceeded
			if tc.cancelled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
				want = context.Canceled
			}
			err := tc.call(ctx, NewService(client))
			if !errors.Is(err, want) || calls != 0 {
				t.Fatalf("expired/cancelled read must not call the API: calls=%d err=%v want=%v", calls, err, want)
			}
		})
	}
}

func TestUnitDlfNextCatalogBackoffZeroBudget(t *testing.T) {
	backoff := newCatalogBackoff(time.Hour, time.Hour)
	start := time.Now()
	err := backoff.Wait(context.Background(), 0)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("zero budget must return DeadlineExceeded, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("zero-budget wait took %v", elapsed)
	}
}

func TestUnitDlfNextCatalogWaitForRunningTerminalStates(t *testing.T) {
	for _, status := range []string{"INITIALIZE_FAILED", "TERMINATED", "DELETING", "DELETE_FAILED", "DELETED", "STORAGE_RESTRICTED"} {
		t.Run(status, func(t *testing.T) {
			calls := 0
			client := catalogCreateWireClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": status})
			})
			err := NewService(client).WaitForCatalogRunning(context.Background(), "test-catalog", time.Now().Add(time.Second))
			want := fmt.Sprintf(errs.FailedToReachTargetStatus, status)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("terminal status must return a target-status error, err=%v want=%q", err, want)
			}
			if !isCatalogCreateFailedError(err) {
				t.Fatalf("terminal status must trigger failed-create cleanup, err=%v", err)
			}
			if calls != 1 {
				t.Fatalf("terminal status must not be polled again, calls=%d", calls)
			}
		})
	}
}

func TestUnitDlfNextCatalogWaitForGoneStatuses(t *testing.T) {
	t.Run("deleted", func(t *testing.T) {
		calls := 0
		client := catalogCreateWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "DELETED"})
		})
		err := NewService(client).WaitForCatalogGone(context.Background(), "test-catalog", time.Now().Add(100*time.Millisecond))
		if err != nil || calls != 1 {
			t.Fatalf("DELETED must finish immediately, calls=%d err=%v", calls, err)
		}
	})

	t.Run("delete failed", func(t *testing.T) {
		calls := 0
		client := catalogCreateWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "DELETE_FAILED"})
		})
		err := NewService(client).WaitForCatalogGone(context.Background(), "test-catalog", time.Now().Add(100*time.Millisecond))
		want := fmt.Sprintf(errs.FailedToReachTargetStatus, "DELETE_FAILED")
		if err == nil || !strings.Contains(err.Error(), want) || calls != 1 {
			t.Fatalf("DELETE_FAILED must fail immediately, calls=%d err=%v", calls, err)
		}
	})

	t.Run("still deleting then absent", func(t *testing.T) {
		calls := 0
		client := catalogCreateWireClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			if calls == 1 {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "DELETING"})
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "CatalogNotFound", "Message": "catalog not found"})
		})
		err := NewService(client).WaitForCatalogGone(context.Background(), "test-catalog", time.Now().Add(3*time.Second))
		if err != nil || calls != 2 {
			t.Fatalf("DELETING must continue until absence, calls=%d err=%v", calls, err)
		}
	})
}

func TestUnitDlfNextCatalogFailedCreateCleanup(t *testing.T) {
	calls := []string{}
	err := runCatalogFailedCreateCleanup(time.Now().Add(time.Minute), func() error {
		calls = append(calls, "drop")
		return nil
	}, func() error {
		calls = append(calls, "wait")
		return nil
	})
	if err != nil || strings.Join(calls, ",") != "drop,wait" {
		t.Fatalf("successful cleanup must drop then wait, calls=%v err=%v", calls, err)
	}

	calls = nil
	err = runCatalogFailedCreateCleanup(time.Now().Add(time.Minute), func() error {
		calls = append(calls, "drop")
		return errs.WrapErrorf(errs.NotFoundErr("DlfNextCatalog", "test-catalog"), errs.NotFoundMsg, nil)
	}, func() error {
		calls = append(calls, "wait")
		return nil
	})
	if err != nil || strings.Join(calls, ",") != "drop" {
		t.Fatalf("NotFound cleanup must finish without waiting, calls=%v err=%v", calls, err)
	}

	calls = nil
	err = runCatalogFailedCreateCleanup(time.Now().Add(time.Minute), func() error {
		calls = append(calls, "drop")
		return catalogBusinessNotFoundErr()
	}, func() error {
		calls = append(calls, "wait")
		return nil
	})
	if err != nil || strings.Join(calls, ",") != "drop" {
		t.Fatalf("business-code absence cleanup must finish without waiting, calls=%v err=%v", calls, err)
	}

	// Cleanup uses an independent deadline so it can run even after the main
	// operation deadline has expired.
	mainDeadline := time.Now().Add(-time.Second)
	cleanupDeadline := time.Now().Add(catalogCleanupTimeout)
	if !cleanupDeadline.After(mainDeadline) {
		t.Fatalf("cleanup deadline must be after the expired main deadline: main=%v cleanup=%v", mainDeadline, cleanupDeadline)
	}
	calls = nil
	err = runCatalogFailedCreateCleanup(cleanupDeadline, func() error {
		calls = append(calls, "drop")
		return nil
	}, func() error {
		calls = append(calls, "wait")
		return nil
	})
	if err != nil || strings.Join(calls, ",") != "drop,wait" {
		t.Fatalf("cleanup must still drop after the main operation deadline, calls=%v err=%v", calls, err)
	}

	operationErr := errors.New("create waiter failed")
	cleanupErr := errors.New("drop failed")
	combined := catalogCreateFailureError(operationErr, cleanupErr)
	if !errors.Is(combined, operationErr) || !strings.Contains(combined.Error(), operationErr.Error()) || !strings.Contains(combined.Error(), cleanupErr.Error()) {
		t.Fatalf("combined error must preserve operation and cleanup causes: %v", combined)
	}
	if catalogCreateFailureError(operationErr, nil) != operationErr {
		t.Fatal("successful cleanup must preserve the original operation error")
	}
}

func TestUnitDlfNextCatalogShareIdStateMapping(t *testing.T) {
	object := map[string]interface{}{"name": "cat", "type": "PAIMON", "shareId": "share-1"}
	model, err := catalogModelFromObject(context.Background(), object, nil, true)
	if err != nil || model.ShareId.ValueString() != "share-1" {
		t.Fatalf("non-empty remote share ID must be preserved: model=%+v err=%v", model, err)
	}
	delete(object, "shareId")
	model, err = catalogModelFromObject(context.Background(), object, nil, true)
	if err != nil || !model.ShareId.IsNull() {
		t.Fatalf("omitted configuration with no remote share ID must read as null: model=%+v err=%v", model, err)
	}
	delete(object, "name")
	if got := catalogIdentity(object, "fallback-name"); got != "fallback-name" {
		t.Fatalf("missing remote name must retain the request identity, got %q", got)
	}
	object["name"] = ""
	if got := catalogIdentity(object, "fallback-name"); got != "fallback-name" {
		t.Fatalf("empty remote name must retain the request identity, got %q", got)
	}
	object["name"] = "remote-name"
	if got := catalogIdentity(object, "fallback-name"); got != "remote-name" {
		t.Fatalf("remote name must take precedence when present, got %q", got)
	}
}

func TestUnitDlfNextCatalogOptionChanges(t *testing.T) {
	u, r := buildOptionChanges(map[string]string{}, map[string]string{"a": "1", "b": "2"})
	if len(u) != 2 || u["a"] != "1" || len(r) != 0 {
		t.Fatalf("add: updates=%v removals=%v", u, r)
	}
	u, r = buildOptionChanges(map[string]string{"a": "1", "b": "2"}, map[string]string{"a": "1"})
	if len(u) != 1 || len(r) != 1 || fmt.Sprint(r[0]) != "b" {
		t.Fatalf("remove: updates=%v removals=%v", u, r)
	}
	u, r = buildOptionChanges(map[string]string{"a": "1", "b": "2"}, map[string]string{})
	if len(u) != 0 || len(r) != 2 {
		t.Fatalf("clear: updates=%v removals=%v", u, r)
	}
	u, r = buildOptionChanges(nil, nil)
	if len(u) != 0 || len(r) != 0 {
		t.Fatalf("nil/nil: updates=%v removals=%v", u, r)
	}
}

func TestUnitDlfNextCatalogOptionChangesTwoState(t *testing.T) {
	oldManaged := map[string]string{"comment": "v1", "description": "d", "dlf.discovery-query-results-retained-days": "7"}
	_, rOmit := buildOptionChanges(oldManaged, nil)
	_, rEmpty := buildOptionChanges(oldManaged, map[string]string{})
	if len(rOmit) != len(oldManaged) || len(rEmpty) != len(oldManaged) {
		t.Fatalf("two-state clear: omit=%d empty=%d want %d", len(rOmit), len(rEmpty), len(oldManaged))
	}
	setOmit, setEmpty := map[string]bool{}, map[string]bool{}
	for _, k := range rOmit {
		setOmit[fmt.Sprint(k)] = true
	}
	for _, k := range rEmpty {
		setEmpty[fmt.Sprint(k)] = true
	}
	for k := range oldManaged {
		if !setOmit[k] || !setEmpty[k] {
			t.Fatalf("key %q must be removed by both omit and {}", k)
		}
	}
}

func TestUnitDlfNextCatalogManagedOptionsReconcile(t *testing.T) {
	managed := map[string]string{"comment": "v1", "description": "d", "description2": "x", "nullable": ""}
	api := map[string]interface{}{"comment": "v2", "description": "d", "dlf.trashed-file-retained-days": 7, "nullable": nil}
	got := reconcileManagedOptions(managed, api)
	if got["comment"] != "v2" || got["description"] != "d" || got["nullable"] != "" {
		t.Fatalf("unexpected reconcile: %v", got)
	}
	if _, ok := got["description2"]; ok {
		t.Fatalf("managed key absent from API must be dropped")
	}
	if _, ok := got["dlf.trashed-file-retained-days"]; ok {
		t.Fatalf("unmanaged key must not be promoted")
	}
}

func TestUnitDlfNextCatalogRemoteOptionsMirror(t *testing.T) {
	api := map[string]interface{}{"comment": "v1", "dlf.trashed-file-retained-days": 7, "enable.openapi": false, "nullable": nil}
	got := reconcileRemoteOptions(api)
	if got["comment"] != "v1" || got["dlf.trashed-file-retained-days"] != "7" || got["enable.openapi"] != "false" || got["nullable"] != "" {
		t.Fatalf("unexpected mirror: %v", got)
	}
}

func TestUnitDlfNextCatalogTimestampString(t *testing.T) {
	cases := []struct {
		in   interface{}
		want string
	}{
		{float64(1744970111419), "1744970111419"},
		{int64(1744970111419), "1744970111419"},
		{"1744970111419", "1744970111419"},
		{nil, ""},
	}
	for _, c := range cases {
		if got := catalogTimestampString(c.in); got != c.want {
			t.Fatalf("catalogTimestampString(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestUnitDlfNextCatalogCreateBody(t *testing.T) {
	ctx := context.Background()
	options, _ := types.MapValueFrom(ctx, types.StringType, map[string]string{"comment": "c1"})
	plan := catalogResourceModel{
		Name:     types.StringValue("cat"),
		Type:     types.StringValue("PAIMON"),
		Options:  options,
		IsShared: types.BoolValue(false),
		ShareId:  types.StringValue("share-1"),
	}
	body, err := buildCatalogCreateBody(ctx, plan)
	if err != nil {
		t.Fatalf("buildCatalogCreateBody: %v", err)
	}
	if v, ok := body["isShared"]; !ok || v != false {
		t.Fatalf("explicit is_shared=false must be sent as false, body=%v", body)
	}
	if body["shareId"] != "share-1" {
		t.Fatalf("shareId missing: %v", body)
	}

	omitted := catalogResourceModel{
		Name:     types.StringValue("cat"),
		Type:     types.StringValue("PAIMON"),
		IsShared: types.BoolNull(),
		ShareId:  types.StringNull(),
	}
	body, err = buildCatalogCreateBody(ctx, omitted)
	if err != nil {
		t.Fatalf("buildCatalogCreateBody: %v", err)
	}
	if _, ok := body["isShared"]; ok {
		t.Fatalf("omitted is_shared must not be sent, body=%v", body)
	}
	if _, ok := body["shareId"]; ok {
		t.Fatalf("empty share_id must not be sent, body=%v", body)
	}

	// An omitted type falls back to PAIMON.
	noType := catalogResourceModel{Name: types.StringValue("cat"), Type: types.StringNull(), IsShared: types.BoolNull()}
	body, err = buildCatalogCreateBody(ctx, noType)
	if err != nil {
		t.Fatalf("buildCatalogCreateBody: %v", err)
	}
	if body["type"] != "PAIMON" {
		t.Fatalf("omitted type must default to PAIMON, body=%v", body)
	}
}

func TestUnitDlfNextCatalogsNameRegexValidation(t *testing.T) {
	v := catalogNameRegexValidator{}
	validateResp := &validator.StringResponse{}
	v.ValidateString(context.Background(), validator.StringRequest{ConfigValue: types.StringValue("[")}, validateResp)
	if !validateResp.Diagnostics.HasError() {
		t.Fatal("invalid name_regex must be rejected by the schema validator")
	}

	d := &catalogsDataSource{}
	schemaResp := fwdatasource.SchemaResponse{}
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatal("catalogs schema must describe an object")
	}
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, map[string]tftypes.Value{
		"id":                   tftypes.NewValue(tftypes.String, nil),
		"catalog_name_pattern": tftypes.NewValue(tftypes.String, nil),
		"name_regex":           tftypes.NewValue(tftypes.String, "["),
		"ids":                  tftypes.NewValue(objectType.AttributeTypes["ids"], nil),
		"names":                tftypes.NewValue(objectType.AttributeTypes["names"], nil),
		"output_file":          tftypes.NewValue(tftypes.String, nil),
		"catalogs":             tftypes.NewValue(objectType.AttributeTypes["catalogs"], nil),
	})}
	resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	d.Read(context.Background(), fwdatasource.ReadRequest{Config: config}, resp)
	if !resp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(resp.Diagnostics), "Invalid name_regex") {
		t.Fatalf("Read must reject invalid regex before constructing a cloud client: %s", resp.Diagnostics)
	}
}

func TestUnitDlfNextCatalogFilterDiscrimination(t *testing.T) {
	objects := []interface{}{
		map[string]interface{}{"name": "target", "type": "PAIMON", "createdAt": float64(1744970111419), "options": map[string]interface{}{"nullable": nil}},
		map[string]interface{}{"name": "other", "type": "PAIMON"},
		map[string]interface{}{"type": "PAIMON"},
	}
	names, items := filterCatalogs(objects, map[string]bool{"target": true}, nil)
	if len(names) != 1 || names[0] != "target" || len(items) != 1 {
		t.Fatalf("ids filter must return only the target, got %v", names)
	}
	if items[0].Id != "target" || items[0].CreatedAt != "1744970111419" {
		t.Fatalf("unexpected item projection: %+v", items[0])
	}
	if got := items[0].Options["nullable"]; got != "" {
		t.Fatalf("nil option must map to an empty string, got %q", got)
	}
	names, _ = filterCatalogs(objects, map[string]bool{"missing": true}, nil)
	if len(names) != 0 {
		t.Fatalf("absent ids target must return no objects, got %v", names)
	}
}

func TestUnitDlfNextCatalogPagination(t *testing.T) {
	ctx := context.Background()
	pages := map[string]struct {
		objects []interface{}
		next    string
	}{
		"":   {objects: []interface{}{map[string]interface{}{"name": "a"}}, next: "t1"},
		"t1": {objects: []interface{}{map[string]interface{}{"name": "b"}}, next: ""},
	}
	calls := 0
	objects, err := listAllCatalogs(ctx, func(pattern, token string, max int) ([]interface{}, string, error) {
		calls++
		page := pages[token]
		return page.objects, page.next, nil
	}, "pattern")
	if err != nil {
		t.Fatalf("listAllCatalogs: %v", err)
	}
	if calls != 2 || len(objects) != 2 {
		t.Fatalf("expected 2 pages and 2 objects, got calls=%d objects=%d", calls, len(objects))
	}
}

func TestUnitDlfNextCatalogOutputFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalogs.json")
	if err := writeCatalogOutput(path, []catalogItem{{Name: "a", Id: "a"}}); err != nil {
		t.Fatalf("writeCatalogOutput: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading output file: %v", err)
	}
	if len(data) == 0 || string(data) == "[]" {
		t.Fatalf("output file must contain the matched catalog, got %q", string(data))
	}
}

func TestUnitDlfNextCatalogBackoffCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	backoff := newCatalogBackoff(time.Hour, time.Hour)
	if err := backoff.Wait(ctx, time.Hour); err == nil {
		t.Fatalf("expected a cancelled context to stop the wait")
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("cancelled wait took %v, expected immediate return", elapsed)
	}
}

func TestUnitDlfNextCatalogPathEscaping(t *testing.T) {
	if got := catalogAction("plain-catalog"); got != "/dlf/v1/catalogs/plain-catalog" {
		t.Fatalf("unexpected action for a plain name: %q", got)
	}
	if got := catalogAction("a b/c"); got != "/dlf/v1/catalogs/a%20b%2Fc" {
		t.Fatalf("reserved characters must be escaped as one path segment, got %q", got)
	}
}

func TestUnitDlfNextCatalogOptionEffectsValidation(t *testing.T) {
	updates := map[string]interface{}{"comment": "c2"}
	removals := []interface{}{"obsolete"}
	if err := catalogOptionEffectsError(map[string]string{"comment": "c2"}, updates, removals); err != nil {
		t.Fatalf("converged options must pass validation: %v", err)
	}
	err := catalogOptionEffectsError(map[string]string{"comment": "old", "obsolete": "7"}, updates, removals)
	if err == nil || !strings.Contains(err.Error(), "removal") || !strings.Contains(err.Error(), "update") {
		t.Fatalf("retained removal and mismatched update must both be reported: %v", err)
	}
}
