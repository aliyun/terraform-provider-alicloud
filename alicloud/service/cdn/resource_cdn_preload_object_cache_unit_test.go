package cdn

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// preloadRow builds one DescribeRefreshTaskById row for the select tests.
func preloadRow(id, objectPath, objectType string) map[string]interface{} {
	return map[string]interface{}{
		"TaskId":     id,
		"ObjectPath": objectPath,
		"ObjectType": objectType,
		"Status":     "Complete",
	}
}

// TestUnitPreloadObjectCacheSelectRow covers the row selection: the CDN task store can
// hand one TaskId to every preload of the same domain submitted within the same second,
// so the row for this resource is the TaskId+ObjectPath pair restricted to preload rows
// (F-04, discussion 267906131 — refresh tasks share the task store and the id space),
// a live id whose preload rows all miss the submitted path surfaces a distinguishable
// error instead of reading as gone (F-03, discussion 267906124), and an import (no path
// known) must fail on ambiguity instead of taking the first row.
func TestUnitPreloadObjectCacheSelectRow(t *testing.T) {
	shared := "2099010101"
	rows := []interface{}{
		preloadRow(shared, "http://example.com/a.html", "preload"),
		preloadRow(shared, "http://example.com/b.html", "preload"),
		preloadRow("2099010102", "http://example.com/c.html", "preload"),
	}

	t.Run("path pinpoints the row among same-id siblings", func(t *testing.T) {
		row, err := preloadObjectCacheSelectRow(rows, shared, "http://example.com/b.html")
		require.NoError(t, err)
		assert.Equal(t, "http://example.com/b.html", row["ObjectPath"])
	})

	t.Run("scheme-less submission picks its normalized row among siblings", func(t *testing.T) {
		// F-01: the server echoes a scheme-less submission with an http:// prefix, so
		// the submitted value must still pinpoint its own row, not miss every row.
		row, err := preloadObjectCacheSelectRow(rows, shared, "example.com/b.html")
		require.NoError(t, err)
		assert.Equal(t, "http://example.com/b.html", row["ObjectPath"])
	})

	t.Run("scheme-less submission misses other paths the same way", func(t *testing.T) {
		row, err := preloadObjectCacheSelectRow(rows, shared, "example.com/gone.html")
		require.Error(t, err)
		assert.Nil(t, row)
		assert.True(t, errors.Is(err, errPreloadObjectCachePathMismatch), "err = %v", err)
	})

	t.Run("a live id with no path match errors instead of reading as gone", func(t *testing.T) {
		// F-03: rows exist below the id but none carries this resource's path, which
		// is a different situation from an expired id answering nothing — the read
		// must be able to tell them apart.
		row, err := preloadObjectCacheSelectRow(rows, shared, "http://example.com/gone.html")
		require.Error(t, err)
		assert.Nil(t, row)
		assert.True(t, errors.Is(err, errPreloadObjectCachePathMismatch), "err = %v", err)
		assert.Contains(t, err.Error(), shared)
		assert.Contains(t, err.Error(), "http://example.com/gone.html")
	})

	t.Run("the type filter drops same-id refresh siblings", func(t *testing.T) {
		// F-04: refresh tasks share the id space, so a same-second refresh sibling of
		// the shared id must not be adopted by the pair match.
		mixed := []interface{}{
			preloadRow(shared, "http://example.com/a.html", "file"),
			preloadRow(shared, "http://example.com/a.html", "preload"),
		}
		row, err := preloadObjectCacheSelectRow(mixed, shared, "http://example.com/a.html")
		require.NoError(t, err)
		assert.Equal(t, "preload", row["ObjectType"])
	})

	t.Run("a live id whose rows all carry another type reads as gone", func(t *testing.T) {
		otherType := []interface{}{preloadRow(shared, "http://example.com/a.html", "file")}
		row, err := preloadObjectCacheSelectRow(otherType, shared, "http://example.com/a.html")
		require.NoError(t, err)
		assert.Nil(t, row)
	})

	t.Run("import of an ambiguous id errors and lists the paths", func(t *testing.T) {
		row, err := preloadObjectCacheSelectRow(rows, shared, "")
		require.Error(t, err)
		assert.Nil(t, row)
		assert.Contains(t, err.Error(), shared)
		assert.Contains(t, err.Error(), "http://example.com/a.html")
		assert.Contains(t, err.Error(), "http://example.com/b.html")
	})

	t.Run("import of an unambiguous id returns the row", func(t *testing.T) {
		row, err := preloadObjectCacheSelectRow(rows, "2099010102", "")
		require.NoError(t, err)
		assert.Equal(t, "http://example.com/c.html", row["ObjectPath"])
	})

	t.Run("import of a refresh-only id errors naming the type", func(t *testing.T) {
		refresh := []interface{}{preloadRow(shared, "http://example.com/a.html", "file")}
		row, err := preloadObjectCacheSelectRow(refresh, shared, "")
		require.Error(t, err)
		assert.Nil(t, row)
		assert.Contains(t, err.Error(), "not a preload task")
		assert.Contains(t, err.Error(), "file")
	})

	t.Run("import picks the preload row among same-id refresh and preload rows", func(t *testing.T) {
		// F-04, the import side: an id shared by a refresh task and a preload task of
		// the same path must import the preload row, not the first row regardless of
		// type.
		mixed := []interface{}{
			preloadRow(shared, "http://example.com/a.html", "file"),
			preloadRow(shared, "http://example.com/a.html", "preload"),
		}
		row, err := preloadObjectCacheSelectRow(mixed, shared, "")
		require.NoError(t, err)
		assert.Equal(t, "preload", row["ObjectType"])
	})

	t.Run("a scheme-less submission picks its http echo while the https sibling is another task, in both orders", func(t *testing.T) {
		// Formal-review F-01 (discussion 269218130): one TaskId, an http row that echoes
		// the scheme-less submission and an https row that is a different, explicit
		// https submission. Only the http row is this task's row, so the selection
		// returns it regardless of the row order — it must not adopt the https
		// sibling's status and must not fail the identification with an ambiguity
		// error either.
		httpRow := preloadRow(shared, "http://example.com/a.html", "preload")
		httpRow["Status"] = "Failed"
		httpsRow := preloadRow(shared, "https://example.com/a.html", "preload")
		httpsRow["Status"] = "Complete"
		for _, order := range [][]interface{}{
			{httpRow, httpsRow},
			{httpsRow, httpRow},
		} {
			row, err := preloadObjectCacheSelectRow(order, shared, "example.com/a.html")
			require.NoError(t, err)
			assert.Equal(t, "http://example.com/a.html", row["ObjectPath"])
			assert.Equal(t, "Failed", row["Status"])
		}
	})

	t.Run("a scheme-less resubmission of one path errors as a duplicate, not as scheme variants, in both orders", func(t *testing.T) {
		// N1 of the second review: two same-second resubmissions of one scheme-less
		// path both echo the same http-prefixed row, so the multi-candidate error
		// must classify them as duplicate rows of one path, not as "several scheme
		// variants" — a scheme-qualified resubmission would hit the exact pass's
		// same-second error and cannot pin the task, so the error must not send the
		// user down that dead end.
		failed := preloadRow(shared, "http://example.com/a.html", "preload")
		failed["Status"] = "Failed"
		complete := preloadRow(shared, "http://example.com/a.html", "preload")
		complete["Status"] = "Complete"
		for _, order := range [][]interface{}{
			{failed, complete},
			{complete, failed},
		} {
			row, err := preloadObjectCacheSelectRow(order, shared, "example.com/a.html")
			require.Error(t, err)
			assert.Nil(t, row)
			assert.Contains(t, err.Error(), "echoed by more than one row")
			assert.Contains(t, err.Error(), "http://example.com/a.html")
			assert.Contains(t, err.Error(), "same-second resubmission")
			assert.NotContains(t, err.Error(), "several scheme variants")
		}
	})

	t.Run("a scheme-less id with duplicate http rows and an https sibling errors as a duplicate while the https row stays pinnable", func(t *testing.T) {
		// The mixed shape: the id answers the http echo twice (a same-second
		// resubmission of the scheme-less path) plus one https row that is a
		// different, explicit https submission (formal-review F-01) and therefore
		// no echo of the scheme-less one. The duplicate http rows still fail the
		// identification, and the https row stays pinnable through the exact pass.
		httpFailed := preloadRow(shared, "http://example.com/a.html", "preload")
		httpFailed["Status"] = "Failed"
		httpComplete := preloadRow(shared, "http://example.com/a.html", "preload")
		httpComplete["Status"] = "Complete"
		httpsRow := preloadRow(shared, "https://example.com/a.html", "preload")
		httpsRow["Status"] = "Complete"
		mixed := []interface{}{httpFailed, httpComplete, httpsRow}
		row, err := preloadObjectCacheSelectRow(mixed, shared, "example.com/a.html")
		require.Error(t, err)
		assert.Nil(t, row)
		assert.Contains(t, err.Error(), "echoed by more than one row")
		assert.Contains(t, err.Error(), "http://example.com/a.html")
		assert.NotContains(t, err.Error(), "several scheme variants")

		pinned, err := preloadObjectCacheSelectRow(mixed, shared, "https://example.com/a.html")
		require.NoError(t, err)
		assert.Equal(t, "https://example.com/a.html", pinned["ObjectPath"])
		assert.Equal(t, "Complete", pinned["Status"])

		dup, err := preloadObjectCacheSelectRow(mixed, shared, "http://example.com/a.html")
		require.Error(t, err)
		assert.Nil(t, dup)
		assert.Contains(t, err.Error(), "same-second resubmission")
	})

	t.Run("a scheme-carrying submission pins its own row in both orders", func(t *testing.T) {
		// The exact pass runs first (P1-03), so a submission carrying its scheme is
		// matched exactly even while a scheme sibling of the shared id answers the
		// opposite status — the order of the answer cannot flip the outcome.
		httpRow := preloadRow(shared, "http://example.com/a.html", "preload")
		httpRow["Status"] = "Failed"
		httpsRow := preloadRow(shared, "https://example.com/a.html", "preload")
		httpsRow["Status"] = "Complete"
		for _, order := range [][]interface{}{
			{httpRow, httpsRow},
			{httpsRow, httpRow},
		} {
			row, err := preloadObjectCacheSelectRow(order, shared, "http://example.com/a.html")
			require.NoError(t, err)
			assert.Equal(t, "http://example.com/a.html", row["ObjectPath"])
			assert.Equal(t, "Failed", row["Status"])
		}
	})

	t.Run("duplicate rows of one path error the wait instead of adopting a sibling", func(t *testing.T) {
		// The other multi-candidate shape of P1-03: two same-second resubmissions of
		// the same full path answer two rows under one id. A first-hit pick could
		// report the complete sibling's success for the failed one; the wait must
		// fail explicitly instead.
		failed := preloadRow(shared, "http://example.com/a.html", "preload")
		failed["Status"] = "Failed"
		complete := preloadRow(shared, "http://example.com/a.html", "preload")
		complete["Status"] = "Complete"
		for _, order := range [][]interface{}{
			{failed, complete},
			{complete, failed},
		} {
			row, err := preloadObjectCacheSelectRow(order, shared, "http://example.com/a.html")
			require.Error(t, err)
			assert.Nil(t, row)
			assert.Contains(t, err.Error(), "same-second resubmission")
		}
	})

	t.Run("missing id returns no row", func(t *testing.T) {
		row, err := preloadObjectCacheSelectRow(rows, "2099999999", "http://example.com/a.html")
		require.NoError(t, err)
		assert.Nil(t, row)
	})

	t.Run("duplicate rows of one path fail the import instead of adopting one", func(t *testing.T) {
		// Formal-review F-04 (discussion 269331527): adopting the first row let the
		// import pass while every later Read failed the same-second ambiguity, so the
		// ambiguity belongs at the import boundary — the import fails explicitly.
		duplicated := []interface{}{
			preloadRow(shared, "http://example.com/a.html", "preload"),
			preloadRow(shared, "http://example.com/a.html", "preload"),
		}
		row, err := preloadObjectCacheSelectRow(duplicated, shared, "")
		require.Error(t, err)
		assert.Nil(t, row)
		assert.Contains(t, err.Error(), "cannot tell them apart")
	})

	t.Run("a row without a task id errors", func(t *testing.T) {
		broken := []interface{}{map[string]interface{}{"ObjectPath": "http://example.com/a.html"}}
		row, err := preloadObjectCacheSelectRow(broken, shared, "http://example.com/a.html")
		require.Error(t, err)
		assert.Nil(t, row)
	})

	t.Run("a row that is not an object errors", func(t *testing.T) {
		broken := []interface{}{"not an object"}
		row, err := preloadObjectCacheSelectRow(broken, shared, "")
		require.Error(t, err)
		assert.Nil(t, row)
	})
}

// TestUnitPreloadObjectCacheTaskRows covers the F-02 row extraction (discussion
// 267906121, mirrored from the refresh side): DescribeRefreshTaskById has no not-found
// business code in its published error catalog, so "no task with this id" answers an
// envelope without Tasks — that emptiness must read as zero rows, not as an unreadable
// answer, or a gone resource fails every read forever. A present-but-wrong-typed Tasks
// value stays an error.
func TestUnitPreloadObjectCacheTaskRows(t *testing.T) {
	t.Run("a missing Tasks key reads as no rows", func(t *testing.T) {
		rows, err := preloadObjectCacheTaskRows(map[string]interface{}{"RequestId": "abc"})
		require.NoError(t, err)
		assert.Empty(t, rows)
	})

	t.Run("a null Tasks value reads as no rows", func(t *testing.T) {
		rows, err := preloadObjectCacheTaskRows(map[string]interface{}{"Tasks": nil})
		require.NoError(t, err)
		assert.Empty(t, rows)
	})

	t.Run("a Tasks array passes through", func(t *testing.T) {
		rows, err := preloadObjectCacheTaskRows(map[string]interface{}{"Tasks": []interface{}{preloadRow("1", "http://example.com/a.html", "preload")}})
		require.NoError(t, err)
		assert.Len(t, rows, 1)
	})

	t.Run("a wrong-typed Tasks value errors", func(t *testing.T) {
		rows, err := preloadObjectCacheTaskRows(map[string]interface{}{"Tasks": "not an array"})
		require.Error(t, err)
		assert.Nil(t, rows)
	})
}

// TestUnitPreloadObjectCacheObjectPathEchoes covers the F-01 echo normalization helper:
// the server echoes a scheme-less submission with an http:// prefix, and the row
// selection compares modulo that prefix so the create waiter can find its row. A
// different host, path or scheme stays a non-match.
func TestUnitPreloadObjectCacheObjectPathEchoes(t *testing.T) {
	for _, c := range []struct {
		name      string
		submitted string
		echoed    string
		expected  bool
	}{
		{name: "exact echo", submitted: "http://example.com/a.html", echoed: "http://example.com/a.html", expected: true},
		{name: "scheme-less submission echoed with http", submitted: "example.com/a.html", echoed: "http://example.com/a.html", expected: true},
		{name: "https row is not the echo of a scheme-less submission", submitted: "example.com/a.html", echoed: "https://example.com/a.html", expected: false},
		{name: "different path", submitted: "example.com/a.html", echoed: "http://example.com/b.html", expected: false},
		{name: "different host", submitted: "example.com/a.html", echoed: "http://other.example.com/a.html", expected: false},
		{name: "different scheme on a scheme-carrying submission", submitted: "https://example.com/a.html", echoed: "http://example.com/a.html", expected: false},
		{name: "empty echo", submitted: "example.com/a.html", echoed: "", expected: false},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.expected, preloadObjectCacheObjectPathEchoes(c.submitted, c.echoed))
		})
	}
}

// TestUnitPreloadObjectCacheRowIsPreload covers the P1-03 import guard: refresh tasks
// (file, directory, regex) share the task store and the id space with preloads, so only
// a row answering object type preload may be imported into this resource.
func TestUnitPreloadObjectCacheRowIsPreload(t *testing.T) {
	for objectType, expected := range map[string]bool{
		"preload":   true,
		"Preload":   true,
		"file":      false,
		"directory": false,
		"regex":     false,
		"":          false,
	} {
		assert.Equal(t, expected, preloadObjectCacheRowIsPreload(preloadRow("1", "http://example.com/a.html", objectType)), "object type %q", objectType)
	}
	assert.False(t, preloadObjectCacheRowIsPreload(map[string]interface{}{}), "a row without ObjectType")
}

// TestUnitPreloadObjectCacheCreatedTaskId covers the P1-02 backstop: a batch submission
// answers a comma-separated task id list this resource cannot track, so the composite
// form is an error instead of a truncated identity.
func TestUnitPreloadObjectCacheCreatedTaskId(t *testing.T) {
	for _, c := range []struct {
		name     string
		response map[string]interface{}
		expected string
		wantErr  string
	}{
		{name: "single id", response: map[string]interface{}{"PushTaskId": "123"}, expected: "123"},
		{name: "padded single id", response: map[string]interface{}{"PushTaskId": " 123 "}, expected: "123"},
		{name: "composite id", response: map[string]interface{}{"PushTaskId": "123,456"}, wantErr: "composite"},
		{name: "empty id", response: map[string]interface{}{"PushTaskId": " "}, wantErr: "empty"},
		{name: "missing id", response: map[string]interface{}{}, wantErr: "no PushTaskId"},
		{name: "non-string id", response: map[string]interface{}{"PushTaskId": 123}, wantErr: "not a string"},
	} {
		t.Run(c.name, func(t *testing.T) {
			id, err := preloadObjectCacheCreatedTaskId(c.response)
			if c.wantErr != "" {
				require.Error(t, err)
				assert.Empty(t, id)
				assert.Contains(t, err.Error(), c.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, c.expected, id)
			}
		})
	}
}

// TestUnitPreloadObjectCacheAcceptedTaskIdDiagnostic covers the F-06 pattern fixed on the
// refresh side (discussion 267931607): a 2xx whose PushObjectCache answer carries no
// single usable PushTaskId leaves the task id unknown while the submission itself was
// accepted, so the resource fails with reconciliation guidance instead of a bare parse
// error that invites a blind re-apply.
func TestUnitPreloadObjectCacheAcceptedTaskIdDiagnostic(t *testing.T) {
	responses := []map[string]interface{}{
		{"RequestId": "abc"},
		{"PushTaskId": nil},
		{"PushTaskId": 42},
		{"PushTaskId": "   "},
		{"PushTaskId": "2099010101,2099010102"},
	}
	for _, response := range responses {
		_, err := preloadObjectCacheCreatedTaskId(response)
		require.Error(t, err)
		wrapped := preloadObjectCacheAcceptedTaskIdDiagnostic(err)
		assert.Error(t, wrapped)
		assert.True(t, errors.Is(wrapped, err))
		assert.Contains(t, wrapped.Error(), "no single usable PushTaskId")
		assert.Contains(t, wrapped.Error(), "alicloud_cdn_preload_object_caches")
	}
}

// TestUnitPreloadObjectCacheSubmitRetryPolicy covers the submission retry budget: the
// retry-later 400 codes the surface contract declares transient retry within the
// budget (the shared set, plus InternalException and QuotaExceeded.Preload — formal
// review round 2, F-01, discussion 269466799), and a generic 5xx gets exactly the
// one bounded retry of MaxServer5xxRetries=1 (round 2, F-02, discussion 269466804)
// before failing — a non-idempotent write must not retry a 5xx without bound,
// because such a failure may mean the submission already reached the server while
// the answer did not come back. The definitive 404 InvalidDomain.Offline still
// fails on the first attempt: a code-matched custom retry retries without limit, so
// a definitive rejection joining the custom set would spin until the create
// deadline and surface a context error instead of the business code.
func TestUnitPreloadObjectCacheSubmitRetryPolicy(t *testing.T) {
	// The production policy backs off 3s before the first retry; a copy with a fast
	// backoff keeps the test quick without touching the retry budgets.
	fast := preloadObjectCacheSubmitRetryPolicy
	fast.InitialBackoff = time.Millisecond
	fast.BackoffStep = time.Millisecond
	fast.MaxBackoff = 2 * time.Millisecond

	t.Run("a transient 400 answer is retried", func(t *testing.T) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			attempts++
			if attempts < 2 {
				return nil, &tea.SDKError{Code: tea.String("FlowControlError"), Message: tea.String("code: 400, flow control")}
			}
			return map[string]interface{}{"PushTaskId": "2099010101"}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, 2, attempts)
	})

	t.Run("a persistent 500 is retried once and then fails with the answer visible", func(t *testing.T) {
		// Formal review round 2, F-02 (discussion 269466804): the create budget
		// holds one bounded 5xx retry (MaxServer5xxRetries=1) instead of failing
		// on the first answer — two attempts, then the business answer, with the
		// outcome-unknown diagnosis preserved for the caller. The bounded retry
		// rides the RetryClassServer5xx budget, so the 500-class InternalError
		// answer is the one that consumes it.
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			attempts++
			return nil, &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Message: tea.String("code: 500, internal")}
		})
		require.Error(t, err)
		assert.Equal(t, 2, attempts)
		assert.Contains(t, err.Error(), "InternalError")
	})

	t.Run("a gateway 502 answer fails on the first attempt", func(t *testing.T) {
		// The other half of the F-02 boundary: helper.ClassifyRetryError routes
		// 502/503/504 gateway answers to RetryClassTransientInfra, whose budget
		// this non-idempotent submit keeps at zero (see
		// newPreloadObjectCacheSubmitRetryPolicy): a gateway blip leaves the
		// submission's execution state unknown, so it fails fast with the answer
		// visible instead of risking a duplicate preload submission.
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			attempts++
			return nil, &tea.SDKError{StatusCode: tea.Int(502), Code: tea.String("BadGateway"), Message: tea.String("code: 502, bad gateway")}
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
		assert.Contains(t, err.Error(), "BadGateway")
	})

	t.Run("a first 5xx followed by success answers success on the second attempt", func(t *testing.T) {
		// The other half of F-02: the single bounded 5xx retry is enough to
		// absorb a transient 500 and still return the created task id.
		attempts := 0
		response, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			attempts++
			if attempts < 2 {
				return nil, &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Message: tea.String("code: 500, internal")}
			}
			return map[string]interface{}{"PushTaskId": "2099010101"}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, 2, attempts)
		assert.Equal(t, "2099010101", response["PushTaskId"])
	})

	t.Run("the definitive 404 InvalidDomain.Offline fails on the first attempt with its business code", func(t *testing.T) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			attempts++
			return nil, &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("InvalidDomain.Offline"), Message: tea.String("code: 404, the domain is offline")}
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
		assert.Contains(t, err.Error(), "InvalidDomain.Offline")
	})

	t.Run("InternalException and QuotaExceeded.Preload are code-matched retries", func(t *testing.T) {
		// Formal review round 2, F-01 (discussion 269466799): the surface
		// contract's error catalog declares both codes transient with
		// is_transient=true — InternalException as a 400 answer and
		// QuotaExceeded.Preload as a 400 answer — so the submit retries them
		// within its budget like the shared transient set (the first round had
		// excluded them, discussion 267912400; the completed re-review ruled the
		// contract's declaration wins, and the budget-exhaustion semantics those
		// unlimited retries need ride along in
		// preloadObjectCacheSubmitTracked — F-03).
		for _, code := range []string{"InternalException", "QuotaExceeded.Preload"} {
			attempts := 0
			_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
				attempts++
				if attempts < 2 {
					return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String(code), Message: tea.String("code: 400, " + code)}
				}
				return map[string]interface{}{"PushTaskId": "2099010101"}, nil
			})
			require.NoError(t, err, code)
			assert.Equal(t, 2, attempts, code)
		}
	})

	t.Run("PreloadQueueFull and QuotaPerMinuteExceeded.Refresh are retried", func(t *testing.T) {
		// The two retry-later codes the published PushObjectCache catalog documents
		// for the submission itself (F-04 companion: the catalog-backed codes join,
		// the undocumented 500 code stays out).
		for _, code := range []string{"PreloadQueueFull", "QuotaPerMinuteExceeded.Refresh"} {
			attempts := 0
			_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
				attempts++
				if attempts < 2 {
					return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String(code), Message: tea.String("code: 400, " + code)}
				}
				return map[string]interface{}{"PushTaskId": "2099010101"}, nil
			})
			require.NoError(t, err, code)
			assert.Equal(t, 2, attempts, code)
		}
	})
}

// TestUnitPreloadObjectCacheReadRetryPolicy covers the read-side retry budget of the
// task queries (formal-review F-03, discussion 269331507): the reads are idempotent
// and bounded, so the business-coded busy answers — InternalException included, the
// same surface-declared transient the domain-verify data source of this package
// already retries — retry within the read budget instead of failing the read on the
// first hit, while a definitive business rejection still fails on the first attempt.
// The submit policy keeps InternalException out: a code-matched retry is unlimited,
// and on the non-idempotent write the 500 answer falls back to the generic 5xx
// budget (see TestUnitPreloadObjectCacheSubmitRetryPolicy above).
func TestUnitPreloadObjectCacheReadRetryPolicy(t *testing.T) {
	// The production policy backs off before the first retry; a copy with a fast
	// backoff keeps the test quick without touching the retry budgets.
	fast := preloadObjectCacheReadRetryPolicy
	fast.InitialBackoff = time.Millisecond
	fast.BackoffStep = time.Millisecond
	fast.MaxBackoff = 2 * time.Millisecond

	t.Run("a 400 InternalException answer is retried", func(t *testing.T) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			attempts++
			if attempts < 2 {
				return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InternalException"), Message: tea.String("code: 400, internal")}
			}
			return map[string]interface{}{"Tasks": []interface{}{}}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, 2, attempts)
	})

	t.Run("the shared transient codes are retried", func(t *testing.T) {
		for _, code := range preloadObjectCacheTransientRetryCodes {
			attempts := 0
			_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
				attempts++
				if attempts < 2 {
					return nil, &tea.SDKError{Code: tea.String(code), Message: tea.String("code: 400, " + code)}
				}
				return map[string]interface{}{"Tasks": []interface{}{}}, nil
			})
			require.NoError(t, err, code)
			assert.Equal(t, 2, attempts, code)
		}
	})

	t.Run("a definitive business rejection fails on the first attempt", func(t *testing.T) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			attempts++
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidStatus.ValueNotSupported"), Message: tea.String("code: 400, invalid status")}
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
		assert.Contains(t, err.Error(), "InvalidStatus.ValueNotSupported")
	})
}

// TestUnitPreloadObjectCacheSubmitDomainOnlineWait covers the bounded
// InvalidDomain.Offline wait around the PushObjectCache submission
// (formal-review F-06 revision, discussion 267906137): a domain the domain
// config service already reports online still answers offline for the task
// subsystem for minutes (real-cloud ACC 78064), so the submit retries the
// answer inside a bounded wait instead of failing on the first attempt — while
// a genuinely offline domain still fails within minutes, keeping its business
// code instead of a context deadline.
func TestUnitPreloadObjectCacheSubmitDomainOnlineWait(t *testing.T) {
	// Shrink the inter-attempt pause so a multi-attempt wait stays quick.
	originalInterval := preloadObjectCacheDomainOnlineInterval
	preloadObjectCacheDomainOnlineInterval = time.Millisecond
	t.Cleanup(func() {
		preloadObjectCacheDomainOnlineInterval = originalInterval
	})

	offline := &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("InvalidDomain.Offline"), Message: tea.String("code: 404, the domain is offline")}

	t.Run("a domain answering offline is retried until the task subsystem accepts it", func(t *testing.T) {
		attempts := 0
		response, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 30*time.Second, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			attempts++
			if attempts < 3 {
				return nil, offline
			}
			return map[string]interface{}{"PushTaskId": "2099010101"}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, 3, attempts)
		assert.Equal(t, "2099010101", response["PushTaskId"])
	})

	t.Run("the exhausted wait fails with the business code and names what did not happen", func(t *testing.T) {
		// A wait budget far shorter than the production bound exercises the
		// exhaustion path without waiting ten minutes: the pause and budget are
		// clamped, so a small timeout bounds the whole loop.
		attempts := 0
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 30*time.Millisecond, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			attempts++
			return nil, offline
		})
		require.Error(t, err)
		assert.GreaterOrEqual(t, attempts, 1)
		// The business code stays visible instead of a bare context deadline, and
		// the message states no task was created (F-06: the deadline error masking
		// the code was the complaint).
		assert.Contains(t, err.Error(), "InvalidDomain.Offline")
		assert.Contains(t, err.Error(), "no preload task was created")
	})

	t.Run("a definitive 4xx rejection fails without the offline wait", func(t *testing.T) {
		rejection := &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("InvalidObjectPath.Malformed"), Message: tea.String("code: 400, malformed")}
		attempts := 0
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 30*time.Second, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			attempts++
			return nil, rejection
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
		assert.Contains(t, err.Error(), "InvalidObjectPath.Malformed")
	})

	t.Run("a 5xx answer carries the outcome-unknown reconciliation guidance", func(t *testing.T) {
		// Formal-review F-03 (discussion 267912399): a 5xx that exhausts the
		// bounded 5xx retry (formal review round 2, F-02) still fails the submit,
		// and the error must tell the caller the task may exist without its id —
		// pointing at the data source for reconciliation. The stub stands in for
		// the whole policy-retried attempt here, so one call is the final answer
		// the loop sees.
		gateway := &tea.SDKError{StatusCode: tea.Int(502), Code: tea.String("BadGateway"), Message: tea.String("code: 502, bad gateway")}
		attempts := 0
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 30*time.Second, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			attempts++
			return nil, gateway
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
		assert.Contains(t, err.Error(), "BadGateway")
		assert.Contains(t, err.Error(), "the submission outcome is unknown")
		assert.Contains(t, err.Error(), "alicloud_cdn_preload_object_caches")
	})

	t.Run("an undecodable response carries the same outcome-unknown guidance", func(t *testing.T) {
		attempts := 0
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 30*time.Second, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			attempts++
			return nil, fmt.Errorf("reading the PushObjectCache answer: %w: status 200: broken body", client.ErrUnreadableResponse)
		})
		require.Error(t, err)
		assert.Equal(t, 1, attempts)
		assert.Contains(t, err.Error(), "the submission outcome is unknown")
		assert.Contains(t, err.Error(), "alicloud_cdn_preload_object_caches")
	})

	t.Run("a deadline aborting an in-flight attempt carries the outcome-unknown guidance", func(t *testing.T) {
		// The F-05 pattern fixed on the refresh side (discussion 267931606): the
		// request is bound to its retry budget, so an attempt still in flight when
		// the budget runs out aborts with a deadline error — an attempt was
		// dispatched, the request may have reached the server, and a bare context
		// error would leave the caller no reconciliation path.
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 30*time.Second, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			return nil, context.DeadlineExceeded
		})
		require.Error(t, err)
		assert.True(t, errors.Is(err, context.DeadlineExceeded))
		assert.Contains(t, err.Error(), "the submission outcome is unknown")
		assert.Contains(t, err.Error(), "alicloud_cdn_preload_object_caches")
	})

	t.Run("a context cancellation aborting an in-flight attempt carries the same guidance", func(t *testing.T) {
		// The refreshed half of the old cancellation expectation (the F-05 pattern
		// fixed on the refresh side): the context error still surfaces — errors.Is
		// keeps matching — but a cancelled in-flight attempt is outcome-unknown
		// too, so the diagnosis rides along. The caller's context stays live
		// here: the loop guard rejects an already cancelled context before any
		// submit, so the cancellation has to abort the attempt itself, the way
		// a transport aborted mid-request reports it.
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 30*time.Second, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			return nil, context.Canceled
		})
		require.Error(t, err)
		assert.True(t, errors.Is(err, context.Canceled))
		assert.Contains(t, err.Error(), "the submission outcome is unknown")
	})

	t.Run("a spent budget before the first submit answers a bare definitive deadline", func(t *testing.T) {
		// The F-05 pattern's other half: nothing was dispatched when the loop breaks
		// before the first submit, so no task can exist and the bare deadline is
		// definitive — it must NOT claim an outcome-unknown class.
		dispatched := 0
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 0, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			dispatched++
			return nil, nil
		})
		require.Error(t, err)
		assert.Equal(t, 0, dispatched)
		assert.True(t, errors.Is(err, context.DeadlineExceeded))
		assert.NotContains(t, err.Error(), "the submission outcome is unknown")
	})

	t.Run("a create timeout longer than the wait still hands the attempts the whole timeout", func(t *testing.T) {
		// Formal review round 3, F-04, discussion 269561348: the offline wait bounds
		// only the pauses between offline answers, not the submission attempts — a
		// create timeout longer than the wait must reach every attempt in full. The
		// first attempt answers offline once so the loop has the production shape,
		// and the budget the stub sees on both attempts is the caller's whole
		// timeout, not the remaining wait.
		originalWait := preloadObjectCacheDomainOnlineWait
		preloadObjectCacheDomainOnlineWait = 20 * time.Millisecond
		t.Cleanup(func() {
			preloadObjectCacheDomainOnlineWait = originalWait
		})
		budgets := make([]time.Duration, 0, 2)
		response, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 80*time.Millisecond, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			budgets = append(budgets, budget)
			if len(budgets) == 1 {
				return nil, offline
			}
			return map[string]interface{}{"PushTaskId": "2099010102"}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, "2099010102", response["PushTaskId"])
		require.Len(t, budgets, 2)
		assert.Greater(t, budgets[0], 50*time.Millisecond, "the first attempt must see the caller's whole timeout, not the offline wait")
		assert.Greater(t, budgets[1], 45*time.Millisecond, "the second attempt must keep nearly the whole timeout after one offline answer and pause")
	})

	t.Run("an offline wait shorter than the timeout still ends the loop with its own message", func(t *testing.T) {
		// The F-04 companion and regression guard: the wait still bounds the
		// offline pauses — once it runs out with the domain still offline, the
		// error names the bounded wait, not a submission-budget exhaustion the
		// caller never configured that short.
		originalWait := preloadObjectCacheDomainOnlineWait
		preloadObjectCacheDomainOnlineWait = 15 * time.Millisecond
		t.Cleanup(func() {
			preloadObjectCacheDomainOnlineWait = originalWait
		})
		attempts := 0
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 5*time.Second, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			attempts++
			return nil, offline
		})
		require.Error(t, err)
		assert.GreaterOrEqual(t, attempts, 2)
		assert.Contains(t, err.Error(), "InvalidDomain.Offline")
		assert.Contains(t, err.Error(), "still answered offline after the bounded")
		assert.NotContains(t, err.Error(), "the submission budget ran out")
	})

	t.Run("a submission budget shorter than the wait names the budget, not the wait", func(t *testing.T) {
		// The finding's own shape (F-04, discussion 269561348): a create timeout
		// shorter than the wait ends the loop on the caller's budget while the
		// domain still answers offline. The old code answered the bounded-wait
		// message here; the surfaced error must name what actually ran out.
		originalWait := preloadObjectCacheDomainOnlineWait
		preloadObjectCacheDomainOnlineWait = 50 * time.Millisecond
		t.Cleanup(func() {
			preloadObjectCacheDomainOnlineWait = originalWait
		})
		attempts := 0
		_, err := preloadObjectCacheSubmitWithDomainOnlineWait(context.Background(), 25*time.Millisecond, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
			attempts++
			return nil, offline
		})
		require.Error(t, err)
		assert.GreaterOrEqual(t, attempts, 2)
		assert.Contains(t, err.Error(), "InvalidDomain.Offline")
		assert.Contains(t, err.Error(), "the submission budget ran out while the domain still answered offline")
		assert.Contains(t, err.Error(), "no preload task was created")
		assert.NotContains(t, err.Error(), "still answered offline after the bounded")
	})
}

// TestUnitPreloadObjectCacheSubmitTracked covers the budget-exhaustion semantics
// formal review round 2 added as F-03 (discussion 269466811): RetryWithPolicy
// answers a context error from the exits that run out of budget — before a next
// attempt, after abandoning an attempt still in flight, during the backoff wait —
// and none of them carries the business code. When the server kept rejecting the
// submission with a pre-execution code (FlowControlError was the finding's
// reproduction: retried until the budget ended, then misclassified as
// outcome-unknown with import advice for a task that cannot exist), the tracked
// wrapper surfaces that code with an explicit "no preload task was created"
// statement; every other landing keeps the outcome-unknown reading.
func TestUnitPreloadObjectCacheSubmitTracked(t *testing.T) {
	// A fast backoff keeps the retry loop spinning inside the tiny budgets below
	// without touching the retry budgets; a tiny join grace keeps the in-flight
	// subtests quick.
	fast := preloadObjectCacheSubmitRetryPolicy
	fast.InitialBackoff = time.Millisecond
	fast.BackoffStep = time.Millisecond
	fast.MaxBackoff = 2 * time.Millisecond
	originalGrace := preloadObjectCacheSubmitJoinGrace
	preloadObjectCacheSubmitJoinGrace = 10 * time.Millisecond
	t.Cleanup(func() {
		preloadObjectCacheSubmitJoinGrace = originalGrace
	})

	t.Run("a budget exhausted on a persistent pre-execution rejection keeps the business code", func(t *testing.T) {
		// The finding's reproduction: every attempt answers FlowControlError, the
		// unlimited code-matched retry spins until the budget ends, and the wrapper
		// must answer the business code — saying no task was created — instead of
		// the bare deadline the outcome-unknown diagnosis would misclassify.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		_, err := preloadObjectCacheSubmitTracked(ctx, 30*time.Millisecond, fast, func() (map[string]interface{}, error) {
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("FlowControlError"), Message: tea.String("code: 400, flow control")}
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "FlowControlError")
		assert.Contains(t, err.Error(), "no preload task was created")
		assert.False(t, errors.Is(err, context.DeadlineExceeded), "the business answer must not stay wrapped in the deadline")
		assert.False(t, preloadObjectCacheSubmitOutcomeUnknown(err), "a pre-execution rejection is a definitive no-task answer, not an unknown outcome")
		assert.NotContains(t, err.Error(), "the submission outcome is unknown")
	})

	t.Run("a budget exhausted on a persistent QuotaExceeded.Preload answer keeps the business code", func(t *testing.T) {
		// The F-01 companion: the contract-declared transient QuotaExceeded.Preload
		// joins the code-matched set, so its persistent form runs the same
		// budget-exhaustion path and surfaces the quota answer itself.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		_, err := preloadObjectCacheSubmitTracked(ctx, 30*time.Millisecond, fast, func() (map[string]interface{}, error) {
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("QuotaExceeded.Preload"), Message: tea.String("code: 400, quota exceeded")}
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "QuotaExceeded.Preload")
		assert.Contains(t, err.Error(), "no preload task was created")
		assert.False(t, errors.Is(err, context.DeadlineExceeded))
	})

	t.Run("an abandoned in-flight attempt stays outcome-unknown", func(t *testing.T) {
		// The other half of F-03: a deadline that abandoned an in-flight attempt
		// cannot claim no task was created — the request may have reached the
		// server while the answer did not come back. The call lands with the
		// context error right after the budget ends (the join succeeds), and the
		// wrapper keeps the original deadline.
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, err := preloadObjectCacheSubmitTracked(ctx, 20*time.Millisecond, fast, func() (map[string]interface{}, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		})
		require.Error(t, err)
		assert.True(t, errors.Is(err, context.DeadlineExceeded))
		assert.NotContains(t, err.Error(), "no preload task was created")
		assert.True(t, preloadObjectCacheSubmitOutcomeUnknown(err))
	})

	t.Run("an in-flight attempt that never lands within the grace keeps the deadline", func(t *testing.T) {
		// The join itself is bounded: a call that stays silent past the grace
		// leaves the original context error in place rather than waiting for it
		// indefinitely.
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, err := preloadObjectCacheSubmitTracked(ctx, 20*time.Millisecond, fast, func() (map[string]interface{}, error) {
			<-ctx.Done()
			time.Sleep(200 * time.Millisecond)
			return nil, ctx.Err()
		})
		require.Error(t, err)
		assert.True(t, errors.Is(err, context.DeadlineExceeded))
		assert.NotContains(t, err.Error(), "no preload task was created")
	})

	t.Run("a 5xx exhausting its bounded budget passes through unchanged", func(t *testing.T) {
		// F-02's companion: a 5xx that exhausts the single-retry budget is a
		// business-class error RetryWithPolicy returns as-is (no context error),
		// so the wrapper does not rewrite it — the outcome-unknown diagnosis of
		// the caller keeps applying.
		_, err := preloadObjectCacheSubmitTracked(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			return nil, &tea.SDKError{StatusCode: tea.Int(502), Code: tea.String("BadGateway"), Message: tea.String("code: 502, bad gateway")}
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "BadGateway")
		assert.False(t, errors.Is(err, context.DeadlineExceeded))
		assert.NotContains(t, err.Error(), "no preload task was created")
	})

	t.Run("a successful submission passes through unchanged", func(t *testing.T) {
		response, err := preloadObjectCacheSubmitTracked(context.Background(), 2*time.Second, fast, func() (map[string]interface{}, error) {
			return map[string]interface{}{"PushTaskId": "2099010101"}, nil
		})
		require.NoError(t, err)
		assert.Equal(t, "2099010101", response["PushTaskId"])
	})

	t.Run("a stale landing token does not end the join while the straggler is still in flight", func(t *testing.T) {
		// Formal review round 3, F-02, discussion 269561316: the landing signal is
		// coalesced, so a token from an earlier attempt's landing can sit in the
		// buffer when the budget abandons a later attempt still in flight. A join
		// that drained one token and stopped would lose the straggling answer:
		// the tail would judge the submission on the stale attempt's
		// FlowControlError while the dispatched QuotaExceeded.Preload answer —
		// proof the server rejected the submission before execution — was still
		// on its way. The join re-checks whether an attempt is still in flight
		// after every token, so the straggler's answer decides.
		//
		// The straggler needs a grace wider than the outer 10 ms, so this subtest
		// widens it locally: attempt 1 lands FlowControlError immediately (its
		// token buffers), attempt 2 blocks until the context deadline and then
		// sleeps past it, landing QuotaExceeded.Preload well after
		// RetryWithPolicy abandoned it.
		originalGrace := preloadObjectCacheSubmitJoinGrace
		preloadObjectCacheSubmitJoinGrace = 500 * time.Millisecond
		t.Cleanup(func() {
			preloadObjectCacheSubmitJoinGrace = originalGrace
		})
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		attempts := 0
		_, err := preloadObjectCacheSubmitTracked(ctx, 30*time.Millisecond, fast, func() (map[string]interface{}, error) {
			attempts++
			if attempts == 1 {
				return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("FlowControlError"), Message: tea.String("code: 400, flow control")}
			}
			<-ctx.Done()
			time.Sleep(80 * time.Millisecond)
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("QuotaExceeded.Preload"), Message: tea.String("code: 400, quota exceeded")}
		})
		require.Error(t, err)
		assert.Equal(t, 2, attempts)
		// The straggling QuotaExceeded.Preload answer is the definitive
		// pre-execution rejection the tail must surface; the stale FlowControl
		// token's answer must not win.
		assert.Contains(t, err.Error(), "QuotaExceeded.Preload")
		assert.Contains(t, err.Error(), "no preload task was created")
		assert.NotContains(t, err.Error(), "FlowControlError")
		assert.False(t, errors.Is(err, context.DeadlineExceeded), "the straggling business answer must not stay wrapped in the deadline")
	})

	t.Run("an unknown-class landing before a pre-execution rejection keeps the outcome unknown", func(t *testing.T) {
		// Formal review round 3, F-03, discussion 269561330: a 500 lands first —
		// its single bounded retry runs (formal review round 2, F-02) — and then
		// the server keeps answering FlowControlError until the budget ends. The
		// tail used to classify only the last answer, a pre-execution rejection,
		// and rewrote the deadline into "no preload task was created", even though
		// the 500's request may have reached the server while its answer never
		// came back. Any unknown-class landing keeps the whole submission's
		// outcome unknown, so the original deadline and its reconciliation
		// guidance stay.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		attempts := 0
		_, err := preloadObjectCacheSubmitTracked(ctx, 30*time.Millisecond, fast, func() (map[string]interface{}, error) {
			attempts++
			if attempts == 1 {
				return nil, &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("InternalError"), Message: tea.String("code: 500, internal error")}
			}
			return nil, &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("FlowControlError"), Message: tea.String("code: 400, flow control")}
		})
		require.Error(t, err)
		assert.GreaterOrEqual(t, attempts, 2)
		assert.True(t, errors.Is(err, context.DeadlineExceeded))
		assert.NotContains(t, err.Error(), "no preload task was created")
		assert.True(t, preloadObjectCacheSubmitOutcomeUnknown(err), "the earlier 500 keeps the submission's outcome unknown")
	})
}

// TestUnitPreloadObjectCacheTaskRowMaybeGone covers the pending-vs-gone decision
// a nil task row leaves behind (formal review round 2, F-04, discussion 269466819):
// a freshly accepted task's row becomes visible in the task store with a delay
// (the finding's probe first saw its row 13 s after the submit answered the task
// id), so only a creation time provably older than the task history window reads
// as gone; every ambiguous shape errs toward keeping the resource.
func TestUnitPreloadObjectCacheTaskRowMaybeGone(t *testing.T) {
	cases := []struct {
		name  string
		state cdnPreloadObjectCacheResourceModel
		gone  bool
	}{
		{
			name:  "a never-seen tracked plan row is pending, not gone",
			state: cdnPreloadObjectCacheResourceModel{Id: types.StringValue("2099010101"), ObjectPath: types.StringValue("https://example.com/example/file01.file")},
			gone:  false,
		},
		{
			name:  "a seen row with a fresh creation time is pending",
			state: cdnPreloadObjectCacheResourceModel{Id: types.StringValue("2099010101"), Status: types.StringValue("Refreshing"), CreationTime: types.StringValue(time.Now().UTC().Format(time.RFC3339))},
			gone:  false,
		},
		{
			name:  "a row just inside the history window is pending",
			state: cdnPreloadObjectCacheResourceModel{Id: types.StringValue("2099010101"), Status: types.StringValue("Complete"), CreationTime: types.StringValue(time.Now().UTC().Add(-71 * time.Hour).Format(time.RFC3339))},
			gone:  false,
		},
		{
			name:  "a creation time past the history window is gone",
			state: cdnPreloadObjectCacheResourceModel{Id: types.StringValue("2099010101"), Status: types.StringValue("Complete"), CreationTime: types.StringValue(time.Now().UTC().Add(-4 * 24 * time.Hour).Format(time.RFC3339))},
			gone:  true,
		},
		{
			name:  "a status without a creation time cannot prove gone",
			state: cdnPreloadObjectCacheResourceModel{Id: types.StringValue("2099010101"), Status: types.StringValue("Complete")},
			gone:  false,
		},
		{
			name:  "an unparseable creation time cannot prove gone",
			state: cdnPreloadObjectCacheResourceModel{Id: types.StringValue("2099010101"), Status: types.StringValue("Complete"), CreationTime: types.StringValue("not a timestamp")},
			gone:  false,
		},
		{
			name:  "an unknown creation time cannot prove gone",
			state: cdnPreloadObjectCacheResourceModel{Id: types.StringValue("2099010101"), Status: types.StringValue("Complete"), CreationTime: types.StringUnknown()},
			gone:  false,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.gone, preloadObjectCacheTaskRowMaybeGone(testCase.state))
		})
	}

	t.Run("the creation time parser reads the row formats as UTC", func(t *testing.T) {
		parsed, ok := preloadObjectCacheParseCreationTime(types.StringValue("2026-12-16T00:00:00Z"))
		require.True(t, ok)
		assert.Equal(t, 2026, parsed.Year())
		assert.Equal(t, time.December, parsed.Month())
		_, ok = preloadObjectCacheParseCreationTime(types.StringNull())
		assert.False(t, ok)
		_, ok = preloadObjectCacheParseCreationTime(types.StringValue("2026-12-16"))
		assert.False(t, ok)
	})
}

// TestUnitPreloadObjectCacheRowKey covers the identity key of the list walk's
// duplicate guard (formal-review F-08, discussion 267912402, with the type added
// by the F-01 pattern fixed on the refresh side, discussion 267931604): the
// TaskId+ObjectType+ObjectPath triple, so the same row wandering across a page
// boundary mid-walk collapses to one entry while a same-second id shared with
// refresh siblings of the same path stays a distinct row.
func TestUnitPreloadObjectCacheRowKey(t *testing.T) {
	key, err := preloadObjectCacheRowKey(map[string]interface{}{"TaskId": "2099010101", "ObjectPath": "http://example.com/a.html", "ObjectType": "preload"})
	require.NoError(t, err)
	assert.Equal(t, "2099010101\x00Preload\x00http://example.com/a.html", key)

	same, err := preloadObjectCacheRowKey(map[string]interface{}{"TaskId": "2099010101", "ObjectPath": "http://example.com/a.html", "ObjectType": "preload"})
	require.NoError(t, err)
	assert.Equal(t, key, same)

	// The type is canonicalized the way preloadObjectCacheRowIsPreload compares it,
	// so a row answering the API's lowercase form and one answering the
	// capitalized form key identically.
	folded, err := preloadObjectCacheRowKey(map[string]interface{}{"TaskId": "2099010101", "ObjectPath": "http://example.com/a.html", "ObjectType": "Preload"})
	require.NoError(t, err)
	assert.Equal(t, key, folded)

	otherPath, err := preloadObjectCacheRowKey(map[string]interface{}{"TaskId": "2099010101", "ObjectPath": "http://example.com/b.html", "ObjectType": "preload"})
	require.NoError(t, err)
	assert.NotEqual(t, key, otherPath)

	// The F-01 pattern fixed on the refresh side: an id shared with same-second
	// refresh siblings of the same path must key apart from the preload row, so a
	// mixed answer never collapses two tasks into one entry.
	otherType, err := preloadObjectCacheRowKey(map[string]interface{}{"TaskId": "2099010101", "ObjectPath": "http://example.com/a.html", "ObjectType": "file"})
	require.NoError(t, err)
	assert.NotEqual(t, key, otherType)

	// A row without ObjectType or ObjectPath still has a key — only the TaskId is
	// mandatory identity in the list answer.
	noPath, err := preloadObjectCacheRowKey(map[string]interface{}{"TaskId": "2099010102"})
	require.NoError(t, err)
	assert.Equal(t, "2099010102\x00\x00", noPath)

	_, err = preloadObjectCacheRowKey(map[string]interface{}{"ObjectPath": "http://example.com/a.html"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no TaskId")
}

// TestUnitPreloadObjectCacheCollectPageRows covers the page collection of the list
// walk's duplicate guard together with its completion basis (the F-01 pattern fixed
// on the refresh side, discussion 267931604): the guard deduplicates the answer by
// the identity triple, but the raw page length is what the walk compares against
// TotalCount — the server keeps one row per submission, so two identical
// same-second submissions answer TotalCount 2 with two identical rows, and a
// unique-count basis would never reach the count. A cross-page re-observation also
// names the page that first answered it (formal review F-06, discussion 269447764),
// so the walk can re-verify that page before accepting the duplicate as a twin row.
func TestUnitPreloadObjectCacheCollectPageRows(t *testing.T) {
	t.Run("two identical rows deduplicate to one answer entry", func(t *testing.T) {
		row := map[string]interface{}{"TaskId": "2099010101", "ObjectPath": "http://example.com/a.html", "ObjectType": "preload"}
		seen := make(map[string]int)
		fresh, keys, revisits, err := preloadObjectCacheCollectPageRows([]interface{}{row, preloadRow("2099010101", "http://example.com/a.html", "preload")}, seen, 1)
		require.NoError(t, err)
		assert.Len(t, fresh, 1)
		// A within-page duplicate is the server's twin row: one page fetch is one
		// consistent answer, so there is no earlier page to re-verify.
		assert.Empty(t, revisits)
		assert.Len(t, keys, 2)
	})

	t.Run("identical same-second submissions still complete against their TotalCount", func(t *testing.T) {
		// The F-01 live reproduction reduced to the walk's own signals: the page
		// answers the server's two rows, TotalCount answers 2, and the completion
		// predicate — fed the raw page count — completes on the first page.
		pageRows := []interface{}{
			preloadRow("2099010101", "http://example.com/a.html", "preload"),
			preloadRow("2099010101", "http://example.com/a.html", "preload"),
		}
		seen := make(map[string]int)
		fresh, _, _, err := preloadObjectCacheCollectPageRows(pageRows, seen, 1)
		require.NoError(t, err)
		assert.Len(t, fresh, 1)
		assert.True(t, preloadObjectCachePageComplete(2, true, len(pageRows), len(pageRows)))
	})

	t.Run("a wanderer across pages deduplicates while naming the page it came from", func(t *testing.T) {
		// The F-08 side of the trade: a row that reappears on a later page adds no
		// duplicate entry, and the raw count reaching TotalCount ends the walk. The
		// F-06 side: the reappearance names page 1 for the drift re-verification the
		// caller runs — from the collection alone, a twin pair and a drift re-coverage
		// are indistinguishable.
		seen := make(map[string]int)
		first := []interface{}{preloadRow("2099010101", "http://example.com/a.html", "preload")}
		fresh, _, _, err := preloadObjectCacheCollectPageRows(first, seen, 1)
		require.NoError(t, err)
		assert.Len(t, fresh, 1)
		second := []interface{}{
			preloadRow("2099010101", "http://example.com/a.html", "preload"),
			preloadRow("2099010101", "http://example.com/b.html", "preload"),
		}
		fresh, _, revisits, err := preloadObjectCacheCollectPageRows(second, seen, 2)
		require.NoError(t, err)
		assert.Len(t, fresh, 1)
		assert.Equal(t, "http://example.com/b.html", fresh[0].(map[string]interface{})["ObjectPath"])
		assert.Equal(t, []int{1}, revisits)
		assert.True(t, preloadObjectCachePageComplete(2, true, len(first)+len(second), len(second)))
	})

	t.Run("a row that is not an object errors", func(t *testing.T) {
		_, _, _, err := preloadObjectCacheCollectPageRows([]interface{}{"not an object"}, make(map[string]int), 1)
		require.Error(t, err)
	})

	t.Run("a row without a task id errors", func(t *testing.T) {
		_, _, _, err := preloadObjectCacheCollectPageRows([]interface{}{map[string]interface{}{"ObjectPath": "http://example.com/a.html"}}, make(map[string]int), 1)
		require.Error(t, err)
	})
}

// preloadObjectCacheSchemaOf reads the resource schema for the validator tests.
func preloadObjectCacheSchemaOf(t *testing.T) resourceschema.Schema {
	t.Helper()
	r := NewCdnPreloadObjectCacheResource()
	var response resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &response)
	require.False(t, response.Diagnostics.HasError())
	return response.Schema
}

// validatePreloadObjectPath runs the object_path validators on one value, the
// plan-time negative test for the P1-02 fix: the newline-separated batch form of
// PushObjectCache must be rejected before any task is submitted.
func validatePreloadObjectPath(t *testing.T, value types.String) *validator.StringResponse {
	t.Helper()
	attribute, ok := preloadObjectCacheSchemaOf(t).Attributes["object_path"].(resourceschema.StringAttribute)
	require.True(t, ok)
	require.NotEmpty(t, attribute.Validators)
	response := &validator.StringResponse{}
	for _, item := range attribute.Validators {
		item.ValidateString(context.Background(), validator.StringRequest{
			Path:        path.Root("object_path"),
			ConfigValue: value,
		}, response)
	}
	return response
}

// TestUnitPreloadObjectCacheStateKeepsConfiguredObjectPath covers the F-01 companion:
// with a scheme-less submission now succeeding, the state must keep the configured
// object_path instead of the server's scheme-prefixed echo, or every later apply would
// plan a replacement for the same task.
func TestUnitPreloadObjectCacheStateKeepsConfiguredObjectPath(t *testing.T) {
	row := preloadRow("2099010101", "http://example.com/a.html", "preload")

	prior := &cdnPreloadObjectCacheResourceModel{ObjectPath: types.StringValue("example.com/a.html")}
	state := cdnPreloadObjectCacheState(row, prior)
	assert.Equal(t, "example.com/a.html", state.ObjectPath.ValueString())

	// Import: no configured value exists, so the echoed row fills the state.
	empty := cdnPreloadObjectCacheState(row, &cdnPreloadObjectCacheResourceModel{})
	assert.Equal(t, "http://example.com/a.html", empty.ObjectPath.ValueString())
}

// TestUnitPreloadObjectCacheVolatileComputedAttributes pins the F-03 schema shape (the
// pattern fixed on the refresh side, discussion 267931605): the live-row attributes
// status, process and creation_time must not carry UseStateForUnknown, or a timeouts-only
// update carries the stale state value into the plan while Update writes the freshly read
// row and the framework answers "Provider produced inconsistent result after apply". The
// id keeps exactly one UseStateForUnknown: it is stable identity Update re-writes
// unchanged, so carrying it into the update plan is consistent.
func TestUnitPreloadObjectCacheVolatileComputedAttributes(t *testing.T) {
	schema := preloadObjectCacheSchemaOf(t)
	useStateForUnknown := reflect.TypeOf(stringplanmodifier.UseStateForUnknown())
	count := func(modifiers []planmodifier.String) int {
		matches := 0
		for _, modifier := range modifiers {
			if reflect.TypeOf(modifier) == useStateForUnknown {
				matches++
			}
		}
		return matches
	}
	for _, name := range []string{"status", "process", "creation_time"} {
		attribute, ok := schema.Attributes[name].(resourceschema.StringAttribute)
		require.True(t, ok, "%s must stay a StringAttribute", name)
		assert.Equal(t, 0, count(attribute.PlanModifiers), "%s must not keep UseStateForUnknown", name)
	}
	id, ok := schema.Attributes["id"].(resourceschema.StringAttribute)
	require.True(t, ok, "id must stay a StringAttribute")
	assert.Equal(t, 1, count(id.PlanModifiers), "id keeps exactly one UseStateForUnknown")
}

// applyPreloadObjectPathPlanModifiers chains the object_path plan modifiers in
// their declared schema order, the same way the framework runs them, so the
// echo normalization and the replacement decision are exercised together. The
// stand-in raw config/state/plan values only carry the nullness RequiresReplace
// reads from them — a null raw state means resource creation there, so the
// create subtest stands a null raw state in while the typed values carry the
// actual comparison.
func applyPreloadObjectPathPlanModifiers(t *testing.T, config, plan, state types.String) (types.String, bool) {
	t.Helper()
	schema := preloadObjectCacheSchemaOf(t)
	attribute, ok := schema.Attributes["object_path"].(resourceschema.StringAttribute)
	require.True(t, ok)
	require.GreaterOrEqual(t, len(attribute.PlanModifiers), 2, "object_path must keep the echo modifier ahead of RequiresReplace")
	stateRaw := tftypes.NewValue(tftypes.String, "state")
	if state.IsNull() {
		stateRaw = tftypes.NewValue(tftypes.String, nil)
	}
	value := plan
	requiresReplace := false
	for _, m := range attribute.PlanModifiers {
		response := &planmodifier.StringResponse{PlanValue: value}
		m.PlanModifyString(context.Background(), planmodifier.StringRequest{
			Config:      tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(tftypes.String, "config")},
			State:       tfsdk.State{Schema: schema, Raw: stateRaw},
			Plan:        tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(tftypes.String, "plan")},
			ConfigValue: config,
			PlanValue:   value,
			StateValue:  state,
		}, response)
		require.False(t, response.Diagnostics.HasError(), "diagnostics: %v", response.Diagnostics)
		value = response.PlanValue
		requiresReplace = requiresReplace || response.RequiresReplace
	}
	return value, requiresReplace
}

// TestUnitPreloadObjectCacheEchoPlanModifier covers the plan-time normalization of the
// server echo (formal-review F-01, discussion 267917381): a scheme-less submission is
// echoed with an `http://` prefix, an imported scheme-less task therefore carries the
// prefixed path in its state, and the first plan after that import must not replace the
// task when the configuration still uses the scheme-less form — the two forms identify
// the same task row. Any difference beyond the echoed prefix stays an intentional
// change that RequiresReplace keeps replacing.
func TestUnitPreloadObjectCacheEchoPlanModifier(t *testing.T) {
	t.Run("imported echo does not replace the task", func(t *testing.T) {
		value, requiresReplace := applyPreloadObjectPathPlanModifiers(t,
			types.StringValue("example.com/a.html"),
			types.StringValue("example.com/a.html"),
			types.StringValue("http://example.com/a.html"))
		assert.False(t, requiresReplace, "the echoed prefix alone must not plan a replacement")
		assert.Equal(t, "http://example.com/a.html", value.ValueString())
	})

	t.Run("an https state is not the echo of a scheme-less configuration and stays a replacement", func(t *testing.T) {
		// Formal-review F-01 (discussion 269218130): an https-carrying state is a
		// different submission, not the echo of the scheme-less configuration, so
		// the modifier must not normalize it — the replacement the configuration
		// difference plans stays.
		value, requiresReplace := applyPreloadObjectPathPlanModifiers(t,
			types.StringValue("example.com/a.html"),
			types.StringValue("example.com/a.html"),
			types.StringValue("https://example.com/a.html"))
		assert.True(t, requiresReplace, "an https state must not be normalized away")
		assert.Equal(t, "example.com/a.html", value.ValueString())
	})

	t.Run("equal values stay a no-op plan", func(t *testing.T) {
		value, requiresReplace := applyPreloadObjectPathPlanModifiers(t,
			types.StringValue("http://example.com/a.html"),
			types.StringValue("http://example.com/a.html"),
			types.StringValue("http://example.com/a.html"))
		assert.False(t, requiresReplace)
		assert.Equal(t, "http://example.com/a.html", value.ValueString())
	})

	t.Run("intentional path change still replaces", func(t *testing.T) {
		value, requiresReplace := applyPreloadObjectPathPlanModifiers(t,
			types.StringValue("example.com/b.html"),
			types.StringValue("example.com/b.html"),
			types.StringValue("http://example.com/a.html"))
		assert.True(t, requiresReplace, "a different path must keep the replacement")
		assert.Equal(t, "example.com/b.html", value.ValueString())
	})

	t.Run("adding a scheme is an intentional change", func(t *testing.T) {
		value, requiresReplace := applyPreloadObjectPathPlanModifiers(t,
			types.StringValue("http://example.com/a.html"),
			types.StringValue("http://example.com/a.html"),
			types.StringValue("example.com/a.html"))
		assert.True(t, requiresReplace, "the configuration grew a scheme the state never had")
		assert.Equal(t, "http://example.com/a.html", value.ValueString())
	})

	t.Run("create has no state to normalize against", func(t *testing.T) {
		value, requiresReplace := applyPreloadObjectPathPlanModifiers(t,
			types.StringValue("example.com/a.html"),
			types.StringValue("example.com/a.html"),
			types.StringNull())
		assert.False(t, requiresReplace)
		assert.Equal(t, "example.com/a.html", value.ValueString())
	})
}

func TestUnitPreloadObjectCacheObjectPathValidator(t *testing.T) {
	t.Run("one URL passes", func(t *testing.T) {
		response := validatePreloadObjectPath(t, types.StringValue("http://example.com/example/file01.file"))
		assert.False(t, response.Diagnostics.HasError(), "diagnostics: %v", response.Diagnostics)
	})

	for name, value := range map[string]string{
		"newline batch":    fmt.Sprintf("http://example.com/a.html\nhttp://example.com/b.html"),
		"carriage batch":   fmt.Sprintf("http://example.com/a.html\rhttp://example.com/b.html"),
		"newline only":     "http://example.com/a.html\n",
		"trailing newline": "http://example.com/a.html\r\n",
	} {
		t.Run(name+" is rejected at plan time", func(t *testing.T) {
			response := validatePreloadObjectPath(t, types.StringValue(value))
			assert.True(t, response.Diagnostics.HasError(), "the batch form must be rejected")
			assert.Contains(t, response.Diagnostics.Errors()[0].Detail(), "exactly one URL")
		})
	}
}

// TestUnitPreloadObjectCachePageComplete covers the pagination completion predicate
// (the same formal-review F-13 pattern fixed on the refresh side, discussion 267891427):
// a short page no longer ends the walk while a readable TotalCount still claims more
// rows than were collected, or the data source would write the collected prefix as the
// whole answer. Only a count reached — or a short page with no readable count at all —
// completes the walk. A readable count of zero and the absence of a count decide
// differently (P1-01, discussion 267964828): the explicit zero is the empty answer and
// completes at once, while a page that answered no count must not read the carried 0 as
// "everything collected".
func TestUnitPreloadObjectCachePageComplete(t *testing.T) {
	for _, c := range []struct {
		name          string
		totalCount    int
		countReadable bool
		collected     int
		pageRows      int
		expected      bool
	}{
		{name: "count reached", totalCount: 30, countReadable: true, collected: 30, pageRows: 30, expected: true},
		{name: "count overrun", totalCount: 30, countReadable: true, collected: 35, pageRows: 50, expected: true},
		{name: "an explicit zero count completes the empty answer", totalCount: 0, countReadable: true, collected: 0, pageRows: 0, expected: true},
		{name: "short page below a readable count keeps walking", totalCount: 100, countReadable: true, collected: 30, pageRows: 30, expected: false},
		{name: "full page below a readable count keeps walking", totalCount: 100, countReadable: true, collected: 50, pageRows: 50, expected: false},
		{name: "short page without any readable count completes", totalCount: 0, countReadable: false, collected: 30, pageRows: 30, expected: true},
		{name: "full page without any readable count keeps walking", totalCount: 0, countReadable: false, collected: 50, pageRows: 50, expected: false},
		{name: "an empty page without any readable count completes", totalCount: 0, countReadable: false, collected: 0, pageRows: 0, expected: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.expected, preloadObjectCachePageComplete(c.totalCount, c.countReadable, c.collected, c.pageRows))
		})
	}
}

// TestUnitPreloadObjectCacheListTotalCount covers the per-page count read (P1-01,
// discussion 267964828): the walk compares each page's own TotalCount against the
// round's baseline, so the helper must report the page's answer — not a running
// maximum — and must tell a missing count apart from an explicit zero. The numeric
// forms cover the SDK's float64 decoding, the json.Number and string forms, and the
// range check that keeps a malformed count an error instead of a guess.
func TestUnitPreloadObjectCacheListTotalCount(t *testing.T) {
	t.Run("a float64 count answers present", func(t *testing.T) {
		count, present, err := preloadObjectCacheListTotalCount(map[string]interface{}{"TotalCount": float64(129)})
		require.NoError(t, err)
		assert.Equal(t, 129, count)
		assert.True(t, present)
	})

	t.Run("a json.Number count answers present", func(t *testing.T) {
		count, present, err := preloadObjectCacheListTotalCount(map[string]interface{}{"TotalCount": json.Number("129")})
		require.NoError(t, err)
		assert.Equal(t, 129, count)
		assert.True(t, present)
	})

	t.Run("a string count answers present", func(t *testing.T) {
		count, present, err := preloadObjectCacheListTotalCount(map[string]interface{}{"TotalCount": "129"})
		require.NoError(t, err)
		assert.Equal(t, 129, count)
		assert.True(t, present)
	})

	t.Run("an explicit zero answers present with zero", func(t *testing.T) {
		count, present, err := preloadObjectCacheListTotalCount(map[string]interface{}{"TotalCount": float64(0)})
		require.NoError(t, err)
		assert.Equal(t, 0, count)
		assert.True(t, present)
	})

	t.Run("a missing count answers absent, not zero", func(t *testing.T) {
		count, present, err := preloadObjectCacheListTotalCount(map[string]interface{}{"RequestId": "abc"})
		require.NoError(t, err)
		assert.Equal(t, 0, count)
		assert.False(t, present)
	})

	t.Run("a null count answers absent", func(t *testing.T) {
		_, present, err := preloadObjectCacheListTotalCount(map[string]interface{}{"TotalCount": nil})
		require.NoError(t, err)
		assert.False(t, present)
	})

	t.Run("a shrinking count is answered as-is, not held down by the caller's fallback", func(t *testing.T) {
		// P1-01: the old helper kept the highest count seen, so a 120→119 shrink read
		// as 120. The per-page answer is what the walk needs to detect the change.
		count, present, err := preloadObjectCacheListTotalCount(map[string]interface{}{"TotalCount": float64(119)})
		require.NoError(t, err)
		assert.Equal(t, 119, count)
		assert.True(t, present)
	})

	for name, value := range map[string]interface{}{
		"a non-numeric string": "not a number",
		"a fractional count":   1.5,
		"a negative count":     -1.0,
		"an oversized count":   math.MaxFloat64,
		"a typed count":        true,
	} {
		t.Run(name+" errors", func(t *testing.T) {
			_, _, err := preloadObjectCacheListTotalCount(map[string]interface{}{"TotalCount": value})
			require.Error(t, err)
		})
	}
}

// TestUnitPreloadObjectCacheListWalk covers the mid-walk list changes on the
// newest-first, offset-paged DescribeRefreshTasks answer: the formal-review F-08
// residual (discussion 267938758) and P1-01/P1-02 of the MR review (discussions
// 267964828 and 267964851). The walk reads the list in complete rounds — each with
// its own answer, dedup set and count baseline — restarts whenever a page's own
// TotalCount differs from the round's first page (grew or shrank), re-checks page 1's
// boundary before returning (a stable count can hide a head insertion paired with a
// tail removal), and ends with an explicit error when the list never settles. The
// fetchers below simulate an unstable result set using a
// fake DescribeRefreshTasks endpoint whose list and count change between page
// requests.
func TestUnitPreloadObjectCacheListWalk(t *testing.T) {
	// walkTestRow builds one DescribeRefreshTasks row; only the identity triple feeds
	// the walk, the rest mirrors the shape the data source reads.
	walkTestRow := func(id string) map[string]interface{} {
		return map[string]interface{}{
			"TaskId":       id,
			"ObjectType":   "preload",
			"ObjectPath":   "http://example.com/" + id,
			"Status":       "Complete",
			"CreationTime": "2026-12-16T00:00:00Z",
		}
	}
	walkTestIds := func(prefix string, count int) []interface{} {
		rows := make([]interface{}, 0, count)
		for i := 0; i < count; i++ {
			rows = append(rows, walkTestRow(fmt.Sprintf("%s-%03d", prefix, i)))
		}
		return rows
	}
	// walkTestPage answers one page the way the endpoint would: the offset window of
	// the current list plus its raw TotalCount (the SDK decodes counts as float64).
	walkTestPage := func(rows []interface{}, page int) map[string]interface{} {
		start := (page - 1) * preloadObjectCachePageSize
		if start > len(rows) {
			start = len(rows)
		}
		end := start + preloadObjectCachePageSize
		if end > len(rows) {
			end = len(rows)
		}
		return map[string]interface{}{
			"Tasks":      map[string]interface{}{"CDNTask": rows[start:end]},
			"TotalCount": float64(len(rows)),
		}
	}
	// ids asserts the answer carries every task exactly once and returns the id set.
	ids := func(answer []interface{}) map[string]bool {
		unique := make(map[string]bool)
		for _, row := range answer {
			id, err := preloadObjectCacheRowTaskId(row.(map[string]interface{}))
			assert.NoError(t, err)
			assert.False(t, unique[id], "the answer repeats task %s", id)
			unique[id] = true
		}
		return unique
	}

	t.Run("an insertion between pages restarts the walk and recovers the newest tasks", func(t *testing.T) {
		rows := walkTestIds("old", 120)
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			// Ten concurrent submissions land at the head right before page 2 of the
			// first attempt is fetched.
			if page == 2 && calls == 2 {
				rows = append(walkTestIds("new", 10), rows...)
			}
			return walkTestPage(rows, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		// The restart re-covers the head: the ten newest tasks and all 120 old ones.
		assert.Len(t, answer, 130)
		answerIds := ids(answer)
		for i := 0; i < 10; i++ {
			assert.True(t, answerIds[fmt.Sprintf("new-%03d", i)])
		}
	})

	t.Run("a growth plus a departure restarts and returns the settled count exactly", func(t *testing.T) {
		// P1-02's reported page order [1 2 1 2 3]: ten submissions land at the head
		// while one old Refreshing task completes and leaves the server-side filter,
		// so the newest TotalCount is 129. The old walk's cross-round state collected
		// 130 rows (the departed task's row survived the restart); the round-local
		// state must answer exactly the 129 current tasks.
		rows := walkTestIds("old", 120)
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			if page == 2 && calls == 2 {
				// Ten submissions land at the head while the last old task completes
				// and leaves the filter: the newest count answers 129.
				rows = append(walkTestIds("new", 10), rows[:119]...)
			}
			return walkTestPage(rows, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Len(t, answer, 129)
		answerIds := ids(answer)
		for i := 0; i < 10; i++ {
			assert.True(t, answerIds[fmt.Sprintf("new-%03d", i)])
		}
		assert.False(t, answerIds["old-119"], "the departed task must not answer")
	})

	t.Run("a shrinking list restarts and returns the settled answer without the departed task", func(t *testing.T) {
		// P1-01, discussion 267964828: a Refreshing task completes and leaves the
		// server-side filter mid-walk, TotalCount shrinks 120→119, and the old
		// maximum-based count made the shrink unsatisfiable — the walk paged to its
		// 100-page bound (measured calls=100, returned=0, "119 tasks collected
		// (TotalCount 120)"). The per-page count restarts instead, and the second
		// round returns the 119 surviving tasks after a handful of calls.
		rows := walkTestIds("old", 120)
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			if page == 2 && calls == 2 {
				// The last old task completes and leaves the filter between the
				// first round's pages; the list stays at 119 from here on.
				rows = rows[:119]
			}
			return walkTestPage(rows, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Len(t, answer, 119)
		answerIds := ids(answer)
		assert.False(t, answerIds["old-119"], "the completed task must not answer")
		// The bounded restart reads the whole list again in the second round — six
		// calls, nowhere near the old bound of a hundred.
		assert.Less(t, calls, preloadObjectCacheMaxPages)
	})

	t.Run("a restarted round re-reads row state instead of keeping the first round's", func(t *testing.T) {
		// P1-02, discussion 267964851: the old walk kept rows and the dedup set
		// across restarts, so a task whose row was re-read after a restart kept
		// answering with its first-round status — the seen set skipped the fresh row
		// and the stale one stayed in the answer. Every round starts empty now, so
		// the restart picks up the completed status.
		rows := walkTestIds("old", 120)
		rows[0].(map[string]interface{})["Status"] = "Refreshing"
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			if page == 2 && calls == 2 {
				// Ten submissions force a restart, and the first old task completes
				// while the first round is abandoned.
				rows = append(walkTestIds("new", 10), rows...)
				rows[10].(map[string]interface{})["Status"] = "Complete"
			}
			return walkTestPage(rows, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Len(t, answer, 130)
		status := ""
		for _, row := range answer {
			object := row.(map[string]interface{})
			id, err := preloadObjectCacheRowTaskId(object)
			require.NoError(t, err)
			if id == "old-000" {
				status, _ = object["Status"].(string)
			}
		}
		assert.Equal(t, "Complete", status, "the restarted round must answer the fresh row state")
	})

	t.Run("a stable count with a moved boundary restarts and returns the current list", func(t *testing.T) {
		// P1-02, discussion 267964851: one submission lands at the head while one old
		// task leaves the tail, so TotalCount stays 120 while the offset window
		// slides — the completing round is satisfied by re-covered old rows and only
		// the first-page recheck catches the drift. The second round returns the
		// current 120 tasks, including the new head and without the departed tail.
		rows := walkTestIds("old", 120)
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			if page == 2 && calls == 2 {
				rows = append(walkTestIds("new", 1), rows[:119]...)
			}
			return walkTestPage(rows, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Len(t, answer, 120)
		answerIds := ids(answer)
		assert.True(t, answerIds["new-000"], "the newest head task must answer")
		assert.False(t, answerIds["old-119"], "the departed tail task must not answer")
	})

	t.Run("pages running out before the count restarts and ends with an explicit error", func(t *testing.T) {
		// P1-01/P1-02's empty-page drift: the count keeps claiming 120 while the
		// pages deliver only 119 rows — the offset window moved under the read. The
		// old walk paged to its bound collecting nothing; the bounded restart now
		// ends with the changed-list error instead of a silent truncation or a
		// hundred empty fetches.
		rows := walkTestIds("old", 119)
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			// The count claims 120 on every page regardless of the rows delivered.
			response := walkTestPage(rows, page)
			response["TotalCount"] = float64(120)
			return response, nil
		}
		_, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.ErrorContains(t, err, "kept changing")
	})

	t.Run("a list that keeps changing ends the read with an explicit error", func(t *testing.T) {
		rows := walkTestIds("old", 120)
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			// Submissions keep arriving: every fetch grows the head.
			rows = append(walkTestIds("new", 10), rows...)
			return walkTestPage(rows, page), nil
		}
		_, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.ErrorContains(t, err, "kept changing")
	})

	t.Run("a middle insertion with a tail removal restarts instead of answering short", func(t *testing.T) {
		// Formal review F-06, discussion 269447764: one submission lands inside page
		// 1's already-fetched window — not at the head — while the tail task departs,
		// so TotalCount stays 120 and the first row stays put. The first-row recheck
		// could not see this drift: the pages after the insertion re-covered rows the
		// round had already collected, the dedup set dropped them, and the round
		// answered 119 rows as a complete success. The re-coverage on page 2 now
		// names page 1 for a re-read, and the changed page restarts the round into
		// the settled list.
		rows := walkTestIds("old", 120)
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			if page == 2 && calls == 2 {
				// A task lands at position 30 while the tail departs: count and head
				// row stay put, only the window content moves.
				rows = append(append(rows[:30:30], walkTestRow("mid-000")), rows[30:119]...)
			}
			return walkTestPage(rows, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Len(t, answer, 120)
		answerIds := ids(answer)
		assert.True(t, answerIds["mid-000"], "the task inserted mid-page must answer")
		assert.False(t, answerIds["old-119"], "the departed tail task must not answer")
	})

	t.Run("a list that keeps drifting in the middle ends the read with an explicit error", func(t *testing.T) {
		// F-06's error half: a drift that never settles must end with the
		// changed-list error, not a short answer presented as success. Every page-2
		// fetch moves a fresh row into page 1's window and drops the tail, so every
		// round restarts at the same re-verification and the bounded attempts end
		// with the error.
		rows := walkTestIds("old", 120)
		drifts := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			if page == 2 {
				drifts++
				rows = append(append(rows[:30:30], walkTestRow(fmt.Sprintf("drift-%03d", drifts))), rows[30:119]...)
			}
			return walkTestPage(rows, page), nil
		}
		_, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.ErrorContains(t, err, "kept changing")
	})

	t.Run("a twin pair straddling the page boundary completes without a restart", func(t *testing.T) {
		// The cross-page duplicate the drift check keys on is also what a same-second
		// twin pair produces when it straddles a page boundary: the server answers the
		// row on page 1 and again as page 2's first row. The re-read of page 1 answers
		// the same content, so the round accepts the twin and completes — the twin
		// shape must not become a restart loop (F-06, discussion 269447764).
		rows := walkTestIds("old", 50)
		rows = append(rows, walkTestRow("old-049"))
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			return walkTestPage(rows, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Len(t, answer, 50)
		ids(answer)
		// Two pages, one twin re-verification of page 1 and the boundary recheck.
		assert.Equal(t, 4, calls)
	})

	t.Run("server-side duplicate rows complete a stable list without a restart", func(t *testing.T) {
		// The server keeps one row per submission, so a same-second resubmission of
		// the same path answers two identical rows (real-cloud-verified shape: 126
		// raw rows, 124 unique triples). P1-02 keeps this test: the dedup set still
		// collapses the duplicates and the raw count still reaches TotalCount, so
		// the completion signal never keys off the deduplicated length. The twin rows
		// sit on page 3 while the rows they duplicate were first answered on page 1,
		// so the F-06 drift check re-reads page 1 once, finds it unchanged, and the
		// round still completes without a restart.
		rows := walkTestIds("old", 124)
		rows = append(rows, walkTestRow("old-019"), walkTestRow("old-042"))
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			return walkTestPage(rows, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Len(t, answer, 124)
		ids(answer)
		// 126 raw rows over three pages, one re-verification of the page the twins
		// duplicated, plus the first-page boundary recheck, no restart: the constant
		// count never triggers one and the raw collected count still reaches
		// TotalCount.
		assert.Equal(t, 5, calls)
	})

	t.Run("an empty list answers without rows", func(t *testing.T) {
		// The explicit-zero count is the empty answer (P1-01): the round completes
		// on the first page and the boundary recheck confirms it stayed empty.
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			return walkTestPage(nil, page), nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Empty(t, answer)
	})

	t.Run("a page that drifts after its first verification is re-verified by a later duplicate", func(t *testing.T) {
		// Formal review round 3, F-07, discussion 269561377: the old walk
		// memoized a page as verified after one unchanged re-read, so a second
		// duplicate naming the same page skipped the re-check — and a page that
		// drifted between the two duplicates slipped a stale row into a
		// mixed-round answer. Here page 3 and page 4 of the first round each
		// re-observe page 2's head row (a server-side twin answer): the first
		// re-read finds page 2 unchanged, the row set then changes underneath
		// (old-055's path), and the second duplicate's re-read must catch the
		// drift and restart the round into the current rows.
		rows := walkTestIds("old", 170)
		twinInjectedOnThree := false
		mutatedOnFour := false
		calls := 0
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			calls++
			response := walkTestPage(rows, page)
			if page == 3 && !twinInjectedOnThree {
				// The first duplicate: page 3 answers page 2's head row again.
				twinInjectedOnThree = true
				tasks := response["Tasks"].(map[string]interface{})
				window := tasks["CDNTask"].([]interface{})
				tasks["CDNTask"] = append([]interface{}{walkTestRow("old-050")}, window...)
			}
			if page == 4 && !mutatedOnFour {
				// The second duplicate answers the same row again, and the row set
				// itself has changed by now — the walk's second re-read of page 2
				// must see the new content. The changed row replaces the old one
				// as a fresh object: a page the first round already collected must
				// keep answering its stale copy, exactly as the server would keep
				// answering the rows an already-fetched window captured.
				mutatedOnFour = true
				rows[55] = map[string]interface{}{
					"TaskId":       "old-055",
					"ObjectType":   "preload",
					"ObjectPath":   "http://example.com/changed-055",
					"Status":       "Complete",
					"CreationTime": "2026-12-16T00:00:00Z",
				}
				tasks := response["Tasks"].(map[string]interface{})
				window := tasks["CDNTask"].([]interface{})
				tasks["CDNTask"] = append([]interface{}{walkTestRow("old-050")}, window...)
			}
			return response, nil
		}
		answer, err := preloadObjectCacheListWalk(context.Background(), fetch)
		assert.NoError(t, err)
		assert.Len(t, answer, 170)
		// The restarted round must answer the changed row, not the first round's
		// stale copy of it.
		path := ""
		for _, row := range answer {
			object := row.(map[string]interface{})
			id, err := preloadObjectCacheRowTaskId(object)
			require.NoError(t, err)
			if id == "old-055" {
				path, _ = object["ObjectPath"].(string)
			}
		}
		assert.Equal(t, "http://example.com/changed-055", path, "the restarted round must answer the drifted row's current path")
		// The whole exchange stays far below the page bound.
		assert.Less(t, calls, preloadObjectCacheMaxPages)
	})
}

// TestUnitPreloadObjectCacheListWalkTotalBudget covers the walk's own total budget
// (formal review round 4, F-06, discussion 269591725): one data source read must not
// run for the sum of every page's query budget. The first page fetch runs on a context
// bounded by the total, a total that runs out while the caller is still alive fails
// with the explicit budget error, and the caller's earlier deadline clamps the total
// and surfaces as itself.
func TestUnitPreloadObjectCacheListWalkTotalBudget(t *testing.T) {
	t.Run("the walk's budget bounds the page fetch and ends the read with an explicit error", func(t *testing.T) {
		previous := preloadObjectCacheListWalkTotalBudget
		preloadObjectCacheListWalkTotalBudget = 100 * time.Millisecond
		defer func() { preloadObjectCacheListWalkTotalBudget = previous }()

		observed := make(chan time.Time, 1)
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			if page == 1 {
				deadline, ok := ctx.Deadline()
				require.True(t, ok, "the page fetch must run on the walk's budget context, not an unbounded one")
				observed <- deadline
			}
			<-ctx.Done()
			return nil, ctx.Err()
		}
		start := time.Now()
		_, err := preloadObjectCacheListWalk(context.Background(), fetch)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "exceeded its total budget of")
		// The budget context the fetch observed is the walk's own total, visible as a
		// deadline near the start of the read rather than the unbounded page sum.
		select {
		case deadline := <-observed:
			assert.LessOrEqual(t, deadline.Sub(start), preloadObjectCacheListWalkTotalBudget+50*time.Millisecond)
		default:
			t.Fatal("the first page fetch never observed the budget context")
		}
		// The read ends around the total, not after the sum of page budgets.
		assert.Less(t, time.Since(start), preloadObjectCacheQueryTimeout)
	})

	t.Run("the caller's earlier deadline clamps the total and surfaces as itself", func(t *testing.T) {
		callerCtx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		_, err := preloadObjectCacheListWalk(callerCtx, fetch)
		require.Error(t, err)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.NotContains(t, err.Error(), "total budget")
	})
}

// TestUnitPreloadObjectCacheQueryDeadlinePending covers the create-wait rule of formal
// review round 4, F-05 (discussion 269591715): a describe error that carries the 1min
// query budget's deadline stays pending while the caller's context is alive, so the
// create wait keeps polling within the create budget instead of the sub-budget failing
// the wait. The deadline travels wrapped — errs.WrapErrorf wraps without implementing
// Unwrap — so the check walks the ComplexError chain.
func TestUnitPreloadObjectCacheQueryDeadlinePending(t *testing.T) {
	wrapped := errs.WrapErrorf(context.DeadlineExceeded, errs.DefaultErrorMsg, "id", "DescribeRefreshTaskById", errs.AlibabaCloudSdkGoERROR)
	doubleWrapped := errs.WrapErrorf(wrapped, errs.DefaultErrorMsg, "id", "DescribeRefreshTaskById", errs.AlibabaCloudSdkGoERROR)

	t.Run("a query deadline is detected through the wrapped chain", func(t *testing.T) {
		assert.True(t, preloadObjectCacheIsDeadline(context.DeadlineExceeded))
		assert.True(t, preloadObjectCacheIsDeadline(wrapped))
		assert.True(t, preloadObjectCacheIsDeadline(doubleWrapped))
		assert.True(t, preloadObjectCacheIsDeadline(fmt.Errorf("describe: %w", context.DeadlineExceeded)))
		assert.False(t, preloadObjectCacheIsDeadline(context.Canceled))
		assert.False(t, preloadObjectCacheIsDeadline(errs.WrapErrorf(context.Canceled, errs.DefaultErrorMsg, "id", "DescribeRefreshTaskById", errs.AlibabaCloudSdkGoERROR)))
		assert.False(t, preloadObjectCacheIsDeadline(fmt.Errorf("boom")))
		assert.False(t, preloadObjectCacheIsDeadline(nil))
	})

	t.Run("a query deadline stays pending while the caller is alive and propagates once it is done", func(t *testing.T) {
		alive, cancel := context.WithCancel(context.Background())
		defer cancel()
		assert.True(t, preloadObjectCacheQueryDeadlinePending(alive, wrapped))
		assert.False(t, preloadObjectCacheQueryDeadlinePending(alive, context.Canceled))
		assert.False(t, preloadObjectCacheQueryDeadlinePending(alive, fmt.Errorf("boom")))

		done, cancelDone := context.WithTimeout(context.Background(), time.Nanosecond)
		defer cancelDone()
		<-done.Done()
		assert.False(t, preloadObjectCacheQueryDeadlinePending(done, wrapped))
	})
}

// TestUnitPreloadObjectCacheBoundaryShifted covers the boundary recheck. The recheck
// page comes straight from fetchPage and has not been through the walk's row-type
// validation, so a row that is not an object must surface as an error instead of
// panicking the type assertion (formal-review F-02, discussion 269218149). The
// comparison itself now covers the whole first page in order, not just its head row
// (F-06, discussion 269447764): a stable count can still hide a head insertion paired
// with a tail removal, and a row changed behind an unchanged head row must still
// restart the round.
func TestUnitPreloadObjectCacheBoundaryShifted(t *testing.T) {
	t.Run("a malformed recheck row errors instead of panicking", func(t *testing.T) {
		fetch := func(ctx context.Context, page int) (map[string]interface{}, error) {
			return map[string]interface{}{
				"Tasks":      map[string]interface{}{"CDNTask": []interface{}{"not-an-object"}},
				"TotalCount": float64(1),
			}, nil
		}
		shifted, err := preloadObjectCacheBoundaryShifted(context.Background(), fetch, 1, []string{"2099010101\x00preload\x00http://example.com/a.html"}, 1)
		require.Error(t, err)
		assert.False(t, shifted)
		assert.Contains(t, err.Error(), "a task row is not an object")
	})

	t.Run("an identical recheck page means the boundary stayed", func(t *testing.T) {
		rows := []interface{}{
			map[string]interface{}{"TaskId": "2099010101", "ObjectType": "preload", "ObjectPath": "http://example.com/a.html"},
			map[string]interface{}{"TaskId": "2099010102", "ObjectType": "preload", "ObjectPath": "http://example.com/b.html"},
		}
		firstPageKeys, err := preloadObjectCacheRowKeys(rows)
		require.NoError(t, err)
		page := map[string]interface{}{
			"Tasks":      map[string]interface{}{"CDNTask": rows},
			"TotalCount": float64(2),
		}
		fetch := func(ctx context.Context, pageNum int) (map[string]interface{}, error) {
			return page, nil
		}
		shifted, err := preloadObjectCacheBoundaryShifted(context.Background(), fetch, 2, firstPageKeys, 2)
		require.NoError(t, err)
		assert.False(t, shifted, "the same page in the same order means the boundary stayed")
	})

	t.Run("a changed row behind an unchanged head row still shifts", func(t *testing.T) {
		// F-06, discussion 269447764: the head row and the count both stay put while a
		// row deeper in the first page changes — the old head-only compare would have
		// answered "not shifted" and let the round answer a stale mix.
		roundRows := []interface{}{
			map[string]interface{}{"TaskId": "2099010101", "ObjectType": "preload", "ObjectPath": "http://example.com/a.html"},
			map[string]interface{}{"TaskId": "2099010102", "ObjectType": "preload", "ObjectPath": "http://example.com/b.html"},
		}
		firstPageKeys, err := preloadObjectCacheRowKeys(roundRows)
		require.NoError(t, err)
		recheckRows := []interface{}{
			roundRows[0],
			map[string]interface{}{"TaskId": "2099010109", "ObjectType": "preload", "ObjectPath": "http://example.com/c.html"},
		}
		page := map[string]interface{}{
			"Tasks":      map[string]interface{}{"CDNTask": recheckRows},
			"TotalCount": float64(2),
		}
		fetch := func(ctx context.Context, pageNum int) (map[string]interface{}, error) {
			return page, nil
		}
		shifted, err := preloadObjectCacheBoundaryShifted(context.Background(), fetch, 2, firstPageKeys, 2)
		require.NoError(t, err)
		assert.True(t, shifted, "a changed row behind the unchanged head means the boundary moved")
	})
}

// TestUnitPreloadObjectCacheObjectPathFilterValue covers the data source's ObjectPath
// filter normalization (formal-review F-05, discussion 269218162): the server rejects
// a scheme-less filter value with 400 InvalidParams, so it must be sent in the
// `http://`-prefixed echo form the task rows carry, while a scheme-carrying filter
// value passes through unchanged — case-insensitively so (formal review round 2,
// F-05, discussion 269466827): a mixed-case scheme is a scheme, and the value the
// server matches against the row's case-preserved echo passes through as written
// instead of being double-prefixed.
func TestUnitPreloadObjectCacheObjectPathFilterValue(t *testing.T) {
	for _, c := range []struct {
		name       string
		objectPath string
		expected   string
	}{
		{name: "scheme-less filter value gains the http echo prefix", objectPath: "example.com/a.html", expected: "http://example.com/a.html"},
		{name: "http filter value passes through", objectPath: "http://example.com/a.html", expected: "http://example.com/a.html"},
		{name: "https filter value passes through", objectPath: "https://example.com/a.html", expected: "https://example.com/a.html"},
		{name: "an uppercase http scheme passes through unchanged", objectPath: "HTTP://example.com/a.html", expected: "HTTP://example.com/a.html"},
		{name: "a mixed-case https scheme passes through unchanged", objectPath: "hTtPs://example.com/a.html", expected: "hTtPs://example.com/a.html"},
	} {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.expected, preloadObjectCacheObjectPathFilterValue(c.objectPath))
		})
	}
}

// TestUnitPreloadObjectCacheUnknownFilters covers the read-time unknown guard (the same
// formal-review F-17 pattern fixed on the refresh side, discussion 267891431): a filter
// still unknown when the data source is read cannot be silently dropped as if it were
// unset, or the request would run unfiltered and the wide result would be written to
// state as the final answer.
func TestUnitPreloadObjectCacheUnknownFilters(t *testing.T) {
	t.Run("a fully resolved configuration reports no unknown arguments", func(t *testing.T) {
		model := &cdnPreloadObjectCachesDataSourceModel{
			ObjectPath: types.StringValue("example.com/index.html"),
			Status:     types.StringValue("Complete"),
			StartTime:  types.StringValue("2026-12-16T00:00:00Z"),
			EndTime:    types.StringValue("2026-12-16T01:00:00Z"),
			OutputFile: types.StringValue(""),
		}
		assert.Empty(t, preloadObjectCacheUnknownFilters(model))
	})

	t.Run("null arguments are unset, not unknown", func(t *testing.T) {
		assert.Empty(t, preloadObjectCacheUnknownFilters(&cdnPreloadObjectCachesDataSourceModel{}))
	})

	t.Run("unknown arguments are reported in schema order", func(t *testing.T) {
		model := &cdnPreloadObjectCachesDataSourceModel{
			Status:     types.StringUnknown(),
			OutputFile: types.StringUnknown(),
		}
		assert.Equal(t, []string{"status", "output_file"}, preloadObjectCacheUnknownFilters(model))
	})

	t.Run("an unknown time filter is reported even when its pair is set", func(t *testing.T) {
		model := &cdnPreloadObjectCachesDataSourceModel{
			StartTime: types.StringValue("2026-12-16T00:00:00Z"),
			EndTime:   types.StringUnknown(),
		}
		assert.Equal(t, []string{"end_time"}, preloadObjectCacheUnknownFilters(model))
	})
}

// cdnPreloadObjectCachesSchemaOf builds the data source schema for the attribute tests.
func cdnPreloadObjectCachesSchemaOf(t *testing.T) datasourceschema.Schema {
	t.Helper()
	response := &datasource.SchemaResponse{}
	NewCdnPreloadObjectCachesDataSource().Schema(context.Background(), datasource.SchemaRequest{}, response)
	require.False(t, response.Diagnostics.HasError(), "diagnostics: %v", response.Diagnostics)
	return response.Schema
}

// validateCdnPreloadCachesStatus runs the status attribute's validators the way the
// framework runs them at plan time.
func validateCdnPreloadCachesStatus(t *testing.T, value types.String) *validator.StringResponse {
	t.Helper()
	attribute, ok := cdnPreloadObjectCachesSchemaOf(t).Attributes["status"].(datasourceschema.StringAttribute)
	require.True(t, ok, "status must stay a StringAttribute")
	require.NotEmpty(t, attribute.Validators, "status must keep the filter-domain validator")
	response := &validator.StringResponse{}
	for _, item := range attribute.Validators {
		item.ValidateString(context.Background(), validator.StringRequest{
			Path:        path.Root("status"),
			ConfigValue: value,
		}, response)
	}
	return response
}

// TestUnitPreloadObjectCacheStatusFilterValidator covers the status filter domain
// (formal-review F-02, discussion 269331487): DescribeRefreshTasks accepts only
// Complete, Refreshing and Failed as Status filter values — its parameter schema enum
// (definitionSha256 436d525b…) — while Timeout and Canceled are terminal statuses a
// task row can report but the API answers with 400 InvalidStatus when they are sent as
// filters (real-cloud RequestIds 01A29799-92EE-5633-A995-C67D9AC76735,
// 01A2978A-1E41-5352-B5D4-1755FAE7D847, 01A2978A-29F0-555A-BA80-B84D0DAF5DC0). The
// schema used to advertise the wider response domain as valid filter values, so a
// Timeout filter only failed at read time with the API's own error; the validator now
// rejects it at plan time with a diagnostic that names the accepted domain.
func TestUnitPreloadObjectCacheStatusFilterValidator(t *testing.T) {
	for _, status := range []string{"Complete", "Refreshing", "Failed"} {
		t.Run(status+" passes the plan-time check", func(t *testing.T) {
			response := validateCdnPreloadCachesStatus(t, types.StringValue(status))
			assert.False(t, response.Diagnostics.HasError(), "diagnostics: %v", response.Diagnostics)
		})
	}

	for _, status := range []string{"Timeout", "Canceled", "Refreshing ", "refreshing", "Pending"} {
		t.Run(strings.ToLower(status)+" is rejected at plan time", func(t *testing.T) {
			response := validateCdnPreloadCachesStatus(t, types.StringValue(status))
			require.True(t, response.Diagnostics.HasError(), "the value must be rejected")
			assert.Contains(t, response.Diagnostics.Errors()[0].Summary(), "Invalid Attribute Value")
			assert.Contains(t, response.Diagnostics.Errors()[0].Detail(), "Complete")
			assert.Contains(t, response.Diagnostics.Errors()[0].Detail(), "Failed")
		})
	}

	t.Run("an unset or unknown status defers to the read", func(t *testing.T) {
		for _, value := range []types.String{types.StringNull(), types.StringUnknown()} {
			response := validateCdnPreloadCachesStatus(t, value)
			assert.False(t, response.Diagnostics.HasError(), "diagnostics: %v", response.Diagnostics)
		}
	})
}
