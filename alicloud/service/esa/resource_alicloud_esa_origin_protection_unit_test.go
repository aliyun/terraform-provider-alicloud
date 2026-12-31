package esa

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	clientpkg "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const esaOriginProtectionContractTransientMessage = "Failed to call the service. Try again later or contact technical support."

func esaOriginProtectionSDKErr(code, message string, status int) error {
	return &tea.SDKError{
		Code:       tea.String(code),
		Message:    tea.String(message),
		StatusCode: tea.Int(status),
	}
}

func esaOriginProtectionFastRetryBackoff(t *testing.T) {
	t.Helper()
	origCreate, origUpdate, origRead, origDelete := esaOriginProtectionCreatePolicy, esaOriginProtectionUpdatePolicy, esaOriginProtectionReadPolicy, esaOriginProtectionDeletePolicy
	fasten := func(p helper.RetryPolicy) helper.RetryPolicy {
		p.InitialBackoff = time.Millisecond
		p.BackoffStep = time.Millisecond
		p.MaxBackoff = time.Millisecond
		return p
	}
	esaOriginProtectionCreatePolicy = fasten(origCreate)
	esaOriginProtectionUpdatePolicy = fasten(origUpdate)
	esaOriginProtectionReadPolicy = fasten(origRead)
	esaOriginProtectionDeletePolicy = fasten(origDelete)
	t.Cleanup(func() {
		esaOriginProtectionCreatePolicy = origCreate
		esaOriginProtectionUpdatePolicy = origUpdate
		esaOriginProtectionReadPolicy = origRead
		esaOriginProtectionDeletePolicy = origDelete
	})
}

// Create reconciles remote state before every replay and keeps the non-idempotent write budgets without weakening terminal 4xx handling.
func TestUnitAliCloudESAOriginProtectionRetryClassification(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		createWant helper.RetryErrorClass
		updateWant helper.RetryErrorClass
	}{
		{"functionArgError", esaOriginProtectionSDKErr("FunctionArgError", "Failed to check the configured function parameters.", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"internalException", esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 400), helper.RetryClassCustom, helper.RetryClassCustom},
		{"internalExceptionNonContractMessage", esaOriginProtectionSDKErr("InternalException", "Invalid request context.", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"internalExceptionZeroStatus", &tea.SDKError{Code: tea.String("InternalException"), Message: tea.String(esaOriginProtectionContractTransientMessage)}, helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"invalidParameterConfigs", esaOriginProtectionSDKErr("InvalidParameter.Configs", "Invalid parameter configurations.", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"invalidParameterPrefixCollision", esaOriginProtectionSDKErr("InvalidParameter", "bad parameter", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"internalPrefixCollision", esaOriginProtectionSDKErr("Internal", "partial code", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"embeddedCodeInMessage", &tea.SDKError{Code: tea.String("UnknownCode"), Message: tea.String("InvalidParameter.Configs"), StatusCode: tea.Int(400)}, helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"embeddedCodeInData", &tea.SDKError{Code: tea.String("UnknownCode"), Message: tea.String("bad"), Data: tea.String("InvalidParameter.Configs"), StatusCode: tea.Int(400)}, helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"functionConflict", esaOriginProtectionSDKErr("FunctionConflict", "feature configuration conflicts", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"configConflicts", esaOriginProtectionSDKErr("ConfigConflicts", "duplicate configuration", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"functionArgConflict", esaOriginProtectionSDKErr("FunctionArgConflict.OriginProtection", "mutually exclusive", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"functionQuotaCheckFailed", esaOriginProtectionSDKErr("FunctionQuotaCheckFailed", "quota", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"argQuotaCheckFailed", esaOriginProtectionSDKErr("ArgQuotaCheckFailed", "quota", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"originProtectionNotExist", esaOriginProtectionSDKErr("OriginProtectionNotExist", "not configured", 400), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
		{"siteNotFound", esaOriginProtectionSDKErr("SiteNotFound", "site not found", 404), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},

		// Shared classes stay owned by helper.ClassifyRetryError, not the extra codes.
		{"throttling", esaOriginProtectionSDKErr("Throttling", "throttled", 400), helper.RetryClassThrottling, helper.RetryClassThrottling},
		{"messageCode5xx", esaOriginProtectionSDKErr("SomeCode", "code: 500, boom", 400), helper.RetryClassServer5xx, helper.RetryClassServer5xx},
		{"serviceUnavailable", esaOriginProtectionSDKErr("ServiceUnavailable", "unavailable", 503), helper.RetryClassTransientInfra, helper.RetryClassTransientInfra},

		// Only HTTP 400 InternalException with the contract message takes the custom
		// class; other statuses keep the bounded shared classes or stay terminal.
		{"internalExceptionOn500", esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 500), helper.RetryClassServer5xx, helper.RetryClassServer5xx},
		{"internalExceptionOn503", esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 503), helper.RetryClassTransientInfra, helper.RetryClassTransientInfra},
		{"functionArgErrorOn500", esaOriginProtectionSDKErr("FunctionArgError", "Failed to check the configured function parameters.", 500), helper.RetryClassServer5xx, helper.RetryClassServer5xx},
		{"invalidParameterConfigsOn503", esaOriginProtectionSDKErr("InvalidParameter.Configs", "Invalid parameter configurations.", 503), helper.RetryClassTransientInfra, helper.RetryClassTransientInfra},
		{"internalExceptionOn200Body", esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 200), helper.RetryClassNonRetryable, helper.RetryClassNonRetryable},
	}

	for _, c := range cases {
		t.Run("create/"+c.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(c.err, esaOriginProtectionCreatePolicy.ExtraRetryable); got != c.createWant {
				t.Fatalf("create policy ClassifyRetryError(%s) = %v, want %v", c.name, got, c.createWant)
			}
		})
		t.Run("update/"+c.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(c.err, esaOriginProtectionUpdatePolicy.ExtraRetryable); got != c.updateWant {
				t.Fatalf("update policy ClassifyRetryError(%s) = %v, want %v", c.name, got, c.updateWant)
			}
		})
		t.Run("delete/"+c.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(c.err, esaOriginProtectionDeletePolicy.ExtraRetryable); got != c.updateWant {
				t.Fatalf("delete policy ClassifyRetryError(%s) = %v, want %v", c.name, got, c.updateWant)
			}
		})
		t.Run("read/"+c.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(c.err, esaOriginProtectionReadPolicy.ExtraRetryable); got != c.updateWant {
				t.Fatalf("read policy ClassifyRetryError(%s) = %v, want %v", c.name, got, c.updateWant)
			}
		})
	}

	t.Run("complex-error-wrapping-contract-transient-retries", func(t *testing.T) {
		wrapped := errs.ComplexError{Cause: esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 400)}
		if !esaOriginProtectionIsTransientRetryCode(&wrapped) || !esaOriginProtectionIsTransientRetryCode(wrapped) {
			t.Fatal("complex error wrapping a contract transient error must retry")
		}
		wrappedNonContract := errs.ComplexError{Cause: esaOriginProtectionSDKErr("InternalException", "Invalid request context.", 400)}
		if esaOriginProtectionIsTransientRetryCode(&wrappedNonContract) || esaOriginProtectionIsTransientRetryCode(wrappedNonContract) {
			t.Fatal("complex error wrapping InternalException without the contract message must not retry")
		}
		if esaOriginProtectionIsTransientRetryCode(nil) {
			t.Fatal("nil error must not be classified as transient")
		}
	})
}

// TestUnitAliCloudESAOriginProtectionRetryGate pins bounded 5xx, transport, throttling, and contract-code retries with terminal 4xx rejection.
func TestUnitAliCloudESAOriginProtectionRetryGate(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")

	fast := func(p helper.RetryPolicy) helper.RetryPolicy {
		p.InitialBackoff = time.Millisecond
		p.BackoffStep = time.Millisecond
		p.MaxBackoff = time.Millisecond
		return p
	}
	policies := []struct {
		name                  string
		policy                helper.RetryPolicy
		wantServer5xxAttempts int
		wantTransientAttempts int
	}{
		{"create", fast(esaOriginProtectionCreatePolicy), 1, 1},
		{"update", fast(esaOriginProtectionUpdatePolicy), 2, 4},
		{"delete", fast(esaOriginProtectionDeletePolicy), 2, 4},
		{"read", fast(esaOriginProtectionReadPolicy), 3, 4},
	}

	run := func(policy helper.RetryPolicy, failFor func(attempt int) error) (int, error) {
		attempts := 0
		_, err := helper.RetryWithPolicy(context.Background(), 10*time.Second, policy, func() (map[string]interface{}, error) {
			attempts++
			if e := failFor(attempts); e != nil {
				return nil, e
			}
			return map[string]interface{}{"SiteId": "x"}, nil
		})
		return attempts, err
	}
	always := func(err error) func(int) error {
		return func(int) error { return err }
	}
	failFirst := func(err error, times int) func(int) error {
		return func(attempt int) error {
			if attempt <= times {
				return err
			}
			return nil
		}
	}

	terminal := esaOriginProtectionSDKErr("FunctionArgConflict.OriginProtection", "mutually exclusive", 400)
	internal := esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 400)
	internalNonContract := esaOriginProtectionSDKErr("InternalException", "Invalid request context.", 400)
	server5xx := esaOriginProtectionSDKErr("InternalError", "boom", 500)
	transient := esaOriginProtectionSDKErr("ServiceUnavailable", "unavailable", 503)
	transport := &url.Error{Op: "Post", URL: "https://esa.example.com", Err: io.EOF}
	throttling := esaOriginProtectionSDKErr("Throttling", "throttled", 400)

	for _, p := range policies {
		t.Run(p.name+"/terminal4xx", func(t *testing.T) {
			attempts, err := run(p.policy, always(terminal))
			if err == nil || attempts != 1 {
				t.Fatalf("terminal error must fail after one attempt: err=%v attempts=%d", err, attempts)
			}
		})
		t.Run(p.name+"/5xx-write-budget", func(t *testing.T) {
			attempts, err := run(p.policy, always(server5xx))
			if err == nil || attempts != p.wantServer5xxAttempts {
				t.Fatalf("5xx attempts = %d, want %d: err=%v", attempts, p.wantServer5xxAttempts, err)
			}
		})
		t.Run(p.name+"/transient-write-budget", func(t *testing.T) {
			attempts, err := run(p.policy, always(transient))
			if err == nil || attempts != p.wantTransientAttempts {
				t.Fatalf("transient attempts = %d, want %d: err=%v", attempts, p.wantTransientAttempts, err)
			}
		})
		t.Run(p.name+"/transport-error-retries", func(t *testing.T) {
			if p.wantTransientAttempts == 1 {
				attempts, err := run(p.policy, always(transport))
				if err == nil || attempts != 1 {
					t.Fatalf("transport attempts = %d, want 1 for a non-idempotent write: err=%v", attempts, err)
				}
				return
			}
			attempts, err := run(p.policy, failFirst(transport, p.wantTransientAttempts-1))
			if err != nil || attempts != p.wantTransientAttempts {
				t.Fatalf("transport attempts = %d, want %d: err=%v", attempts, p.wantTransientAttempts, err)
			}
		})
		t.Run(p.name+"/internalException-retries", func(t *testing.T) {
			attempts, err := run(p.policy, failFirst(internal, 2))
			if err != nil || attempts != 3 {
				t.Fatalf("InternalException must retry to success: err=%v attempts=%d", err, attempts)
			}
		})
		t.Run(p.name+"/internalException-non-contract-message-terminal", func(t *testing.T) {
			attempts, err := run(p.policy, always(internalNonContract))
			if err == nil || attempts != 1 {
				t.Fatalf("InternalException without the contract message must fail after one attempt: err=%v attempts=%d", err, attempts)
			}
		})
		t.Run(p.name+"/throttling-retries", func(t *testing.T) {
			attempts, err := run(p.policy, failFirst(throttling, 2))
			if err != nil || attempts != 3 {
				t.Fatalf("throttling must retry to success: err=%v attempts=%d", err, attempts)
			}
		})
		t.Run(p.name+"/functionArgError-terminal", func(t *testing.T) {
			attempts, err := run(p.policy, always(esaOriginProtectionSDKErr("FunctionArgError", "Failed to check the configured function parameters.", 400)))
			if err == nil || attempts != 1 || !strings.Contains(err.Error(), "FunctionArgError") {
				t.Fatalf("FunctionArgError must fail after one attempt preserving the error: err=%v attempts=%d", err, attempts)
			}
		})
		t.Run(p.name+"/invalidParameterConfigs-terminal", func(t *testing.T) {
			attempts, err := run(p.policy, always(esaOriginProtectionSDKErr("InvalidParameter.Configs", "Invalid parameter configurations.", 400)))
			if err == nil || attempts != 1 || !strings.Contains(err.Error(), "InvalidParameter.Configs") {
				t.Fatalf("InvalidParameter.Configs must fail after one attempt preserving the error: err=%v attempts=%d", err, attempts)
			}
		})
		t.Run(p.name+"/invalidParameter-prefix-terminal", func(t *testing.T) {
			attempts, err := run(p.policy, always(esaOriginProtectionSDKErr("InvalidParameter", "bad parameter", 400)))
			if err == nil || attempts != 1 {
				t.Fatalf("InvalidParameter must fail after one attempt: err=%v attempts=%d", err, attempts)
			}
		})
		t.Run(p.name+"/quota-terminal", func(t *testing.T) {
			for _, code := range []string{"ArgQuotaCheckFailed", "FunctionQuotaCheckFailed"} {
				attempts, err := run(p.policy, always(esaOriginProtectionSDKErr(code, "quota", 400)))
				if err == nil || attempts != 1 {
					t.Fatalf("%s must fail after one attempt: err=%v attempts=%d", code, err, attempts)
				}
			}
		})
		t.Run(p.name+"/transient-code-on-500-keeps-bounded-budget", func(t *testing.T) {
			attempts, err := run(p.policy, always(esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 500)))
			if err == nil || attempts != p.wantServer5xxAttempts {
				t.Fatalf("InternalException on 500 attempts = %d, want %d: err=%v", attempts, p.wantServer5xxAttempts, err)
			}
		})
		t.Run(p.name+"/transient-code-on-503-keeps-transient-budget", func(t *testing.T) {
			attempts, err := run(p.policy, always(esaOriginProtectionSDKErr("FunctionArgError", "Failed to check the configured function parameters.", 503)))
			if err == nil || attempts != p.wantTransientAttempts {
				t.Fatalf("FunctionArgError on 503 attempts = %d, want %d: err=%v", attempts, p.wantTransientAttempts, err)
			}
		})
	}

	t.Run("create/non-idempotent-ambiguous-outcomes-fail-once", func(t *testing.T) {
		createPolicy := fast(esaOriginProtectionCreatePolicy)
		for name, failure := range map[string]error{
			"server5xx":          server5xx,
			"serviceUnavailable": transient,
			"transport":          transport,
		} {
			attempts, err := run(createPolicy, always(failure))
			if err == nil || attempts != 1 {
				t.Fatalf("create %s attempts = %d, want 1: err=%v", name, attempts, err)
			}
		}
	})

	t.Run("policy-presets-match-operation-idempotency", func(t *testing.T) {
		if create, preset := esaOriginProtectionCreatePolicy, helper.NonIdempotentWritePolicy(); create.MaxThrottlingRetries != preset.MaxThrottlingRetries || create.MaxTransientInfraRetries != preset.MaxTransientInfraRetries || create.MaxServer5xxRetries != preset.MaxServer5xxRetries {
			t.Fatal("create policy must keep NonIdempotentWritePolicy budgets")
		}
		for _, testCase := range []struct {
			name string
			got  helper.RetryPolicy
			want helper.RetryPolicy
		}{
			{"update", esaOriginProtectionUpdatePolicy, helper.DefaultWritePolicy()},
			{"delete", esaOriginProtectionDeletePolicy, helper.DefaultWritePolicy()},
			{"read", esaOriginProtectionReadPolicy, helper.DefaultReadPolicy()},
		} {
			if testCase.got.MaxThrottlingRetries != testCase.want.MaxThrottlingRetries || testCase.got.MaxTransientInfraRetries != testCase.want.MaxTransientInfraRetries || testCase.got.MaxServer5xxRetries != testCase.want.MaxServer5xxRetries {
				t.Fatalf("%s policy must keep its shared preset budgets", testCase.name)
			}
		}
	})
}

func TestUnitAliCloudESAOriginProtectionMutualExclusion(t *testing.T) {
	cases := []struct {
		name     string
		auto     string
		converge string
		wantErr  bool
	}{
		{"both-on", "on", "on", true},
		{"auto-on-converge-off", "on", "off", false},
		{"auto-off-converge-on", "off", "on", false},
		{"converge-on-auto-unset", "", "on", false},
		{"auto-on-converge-unset", "on", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := esaOriginProtectionValidateMutualExclusion(c.auto, c.converge)
			if (err != nil) != c.wantErr {
				t.Fatalf("validation error = %v, wantErr %v", err, c.wantErr)
			}
			if c.wantErr && !strings.Contains(err.Error(), "auto_confirm_ip_list and origin_converge cannot both be on") {
				t.Fatalf("validation error does not identify the local conflict: %v", err)
			}
		})
	}
}

func TestUnitAliCloudESAOriginProtectionRecoverCreate(t *testing.T) {
	type response struct {
		object map[string]interface{}
		err    error
	}
	server5xx := esaOriginProtectionSDKErr("InternalError", "boom", 500)
	terminal := esaOriginProtectionSDKErr("FunctionArgConflict.OriginProtection", "mutually exclusive", 400)
	configConflict := esaOriginProtectionSDKErr("ConfigConflicts", "duplicate configuration", 400)
	notFound := esaOriginProtectionSDKErr("OriginProtectionNotExist", "not configured", 400)
	unreadable2xx := &clientpkg.UnreadableResponseError{StatusCode: 200, Cause: clientpkg.ErrUnreadableResponse}
	readFailure := esaOriginProtectionSDKErr("ReadFailed", "read failed", 500)
	cases := []struct {
		name            string
		createErr       error
		responses       []response
		wantID          string
		wantErrContains string
		wantCalls       int
		attempts        int
		timeout         time.Duration
		interval        time.Duration
	}{
		{name: "terminal-error-does-not-read", createErr: terminal, wantErrContains: "CreateOriginProtection", wantCalls: 0},
		{name: "canceled-error-does-not-read", createErr: context.Canceled, wantErrContains: "CreateOriginProtection", wantCalls: 0},
		{name: "initial-config-conflict-does-not-read", createErr: configConflict, wantErrContains: "CreateOriginProtection", wantCalls: 0},
		{name: "retry-config-conflict-adopts", createErr: configConflict, responses: []response{{object: map[string]interface{}{"OriginProtection": "on"}}}, wantID: "123", wantCalls: 1, attempts: 2},
		{name: "committed-on-adopted", createErr: server5xx, responses: []response{{object: map[string]interface{}{"OriginProtection": "on"}}}, wantID: "123", wantCalls: 1},
		{name: "unreadable-2xx-adopts-committed-on", createErr: unreadable2xx, responses: []response{{object: map[string]interface{}{"OriginProtection": "on"}}}, wantID: "123", wantCalls: 1},
		{name: "deadline-delayed-commit-adopted", createErr: context.DeadlineExceeded, responses: []response{{err: notFound}, {object: map[string]interface{}{"OriginProtection": "off"}}, {object: map[string]interface{}{"OriginProtection": "on"}}}, wantID: "123", wantCalls: 3, timeout: 15 * time.Second, interval: 3 * time.Second},
		{name: "off-is-not-adopted", createErr: server5xx, responses: []response{{object: map[string]interface{}{"OriginProtection": "off"}}}, wantErrContains: "recovery did not confirm", wantCalls: -1},
		{name: "missing-flag-is-not-adopted", createErr: server5xx, responses: []response{{object: map[string]interface{}{}}}, wantErrContains: "recovery did not confirm", wantCalls: -1},
		{name: "not-found-is-not-adopted", createErr: server5xx, responses: []response{{err: notFound}}, wantErrContains: "recovery did not confirm", wantCalls: -1},
		{name: "read-failure-is-preserved", createErr: server5xx, responses: []response{{err: readFailure}}, wantErrContains: "ReadFailed", wantCalls: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
			calls := 0
			timeout := c.timeout
			if timeout == 0 {
				timeout = 10 * time.Millisecond
			}
			interval := c.interval
			if interval == 0 {
				interval = time.Millisecond
			}
			describe := func(ctx context.Context, remaining time.Duration, id string) (map[string]interface{}, error) {
				if ctx == nil || ctx.Err() != nil || remaining <= 0 || remaining > timeout {
					t.Fatalf("invalid recovery context: ctx=%v remaining=%v timeout=%v", ctx, remaining, timeout)
				}
				if id != "123" {
					t.Fatalf("Describe SiteId = %q, want 123", id)
				}
				if len(c.responses) == 0 {
					t.Fatal("Describe must not be called")
				}
				index := calls
				if index >= len(c.responses) {
					index = len(c.responses) - 1
				}
				calls++
				return c.responses[index].object, c.responses[index].err
			}
			attempts := c.attempts
			if attempts == 0 {
				attempts = 1
			}
			object, err := esaOriginProtectionRecoverCreate(context.Background(), d, c.createErr, describe, attempts, timeout, interval)
			if c.wantID != "" {
				if err != nil || d.Id() != c.wantID || object == nil {
					t.Fatalf("recovery err=%v id=%q objectNil=%v, want adopted id %q and remote object", err, d.Id(), object == nil, c.wantID)
				}
			} else {
				if err == nil || d.Id() != "" || object != nil {
					t.Fatalf("recovery err=%v id=%q objectNil=%v, want original failure without adoption", err, d.Id(), object == nil)
				}
				if c.wantErrContains != "" && !strings.Contains(err.Error(), c.wantErrContains) {
					t.Fatalf("recovery error %q does not contain %q", err, c.wantErrContains)
				}
			}
			if c.wantCalls >= 0 && calls != c.wantCalls {
				t.Fatalf("Describe calls = %d, want %d", calls, c.wantCalls)
			}
			if c.wantCalls < 0 && calls == 0 {
				t.Fatal("Describe must be called while reconciling an ambiguous create")
			}
		})
	}

	t.Run("expired-parent-deadline-prevents-extra-recovery-window", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		calls := 0
		describe := func(context.Context, time.Duration, string) (map[string]interface{}, error) {
			calls++
			return map[string]interface{}{"OriginProtection": "on"}, nil
		}
		object, err := esaOriginProtectionRecoverCreate(ctx, d, context.DeadlineExceeded, describe, 1, 30*time.Second, time.Millisecond)
		if err == nil || object != nil || calls != 0 || d.Id() != "" {
			t.Fatalf("err=%v object=%v calls=%d id=%q, want no recovery beyond parent deadline", err, object, calls, d.Id())
		}
	})
}

func TestUnitAliCloudESAOriginProtectionJoinCreate(t *testing.T) {
	t.Run("delayed-success-outlives-operation-deadline", func(t *testing.T) {
		opCtx, opCancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer opCancel()
		results := make(chan esaOriginProtectionCreateResult, 1)
		go func() {
			time.Sleep(30 * time.Millisecond)
			results <- esaOriginProtectionCreateResult{object: map[string]interface{}{"RequestId": "created"}}
		}()
		<-opCtx.Done()
		object, err, completed := esaOriginProtectionJoinCreate(opCtx, time.Now().Add(time.Second), results)
		if !completed || err != nil || object["RequestId"] != "created" {
			t.Fatalf("completed=%v err=%v object=%v, want joined delayed success", completed, err, object)
		}
	})

	t.Run("join-remains-bounded", func(t *testing.T) {
		results := make(chan esaOriginProtectionCreateResult)
		object, err, completed := esaOriginProtectionJoinCreate(context.Background(), time.Now().Add(10*time.Millisecond), results)
		if completed || object != nil || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("completed=%v err=%v object=%v, want bounded join timeout", completed, err, object)
		}
	})

	t.Run("no-create-attempt-does-not-join", func(t *testing.T) {
		object, err, completed := esaOriginProtectionJoinCreate(context.Background(), time.Now().Add(100*time.Millisecond), nil)
		if completed || object != nil || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("completed=%v err=%v object=%v, want immediate no-attempt return", completed, err, object)
		}
	})
}

func TestUnitAliCloudESAOriginProtectionSiteIDMapping(t *testing.T) {
	cases := []struct {
		name  string
		value interface{}
		want  string
	}{
		{name: "float64-large-site-id", value: float64(195430549856388), want: "195430549856388"},
		{name: "json-number-large-site-id", value: json.Number("195430549856388"), want: "195430549856388"},
		{name: "string-site-id", value: "195430549856388", want: "195430549856388"},
		{name: "int64-site-id", value: int64(123), want: "123"},
		{name: "nil", value: nil, want: ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := esaOriginProtectionSiteIDString(testCase.value); got != testCase.want {
				t.Fatalf("site id = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestUnitAliCloudESAOriginProtectionCreateDeadline(t *testing.T) {
	type observedAction struct {
		name string
		at   time.Time
	}
	newClient := func(t *testing.T, createDelay time.Duration, createStatus int, createCode string, createResponded chan<- struct{}, getHook func(int) (time.Duration, int, string), actions *[]observedAction) *clientpkg.AliyunClient {
		t.Helper()
		var mu sync.Mutex
		var remoteMu sync.Mutex
		getCalls := 0
		remoteProtection, remoteConverge, remoteAutoConfirm := "off", "off", "off"
		return newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			action := r.Form.Get("Action")
			mu.Lock()
			*actions = append(*actions, observedAction{name: action, at: time.Now()})
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "GetOriginProtection":
				getCalls++
				if getHook != nil {
					delay, status, code := getHook(getCalls)
					if delay > 0 {
						select {
						case <-time.After(delay):
						case <-r.Context().Done():
							return
						}
					}
					if status != 0 {
						w.WriteHeader(status)
					}
					remoteMu.Lock()
					response := map[string]interface{}{"RequestId": "get", "OriginProtection": remoteProtection, "OriginConverge": remoteConverge, "AutoConfirmIPList": remoteAutoConfirm, "SiteId": 123}
					remoteMu.Unlock()
					if code != "" || status >= 400 {
						response["Code"] = code
						response["Message"] = "injected"
					}
					_ = json.NewEncoder(w).Encode(response)
					return
				}
				remoteMu.Lock()
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "base", "OriginProtection": remoteProtection, "OriginConverge": remoteConverge, "AutoConfirmIPList": remoteAutoConfirm, "SiteId": 123})
				remoteMu.Unlock()
			case "CreateOriginProtection":
				if createDelay > 0 {
					select {
					case <-time.After(createDelay):
					case <-r.Context().Done():
						return
					}
				}
				w.WriteHeader(createStatus)
				response := map[string]interface{}{"RequestId": "create"}
				if createStatus < 400 {
					remoteMu.Lock()
					remoteProtection = "on"
					response["OriginProtection"] = remoteProtection
					remoteMu.Unlock()
				}
				if createCode != "" || createStatus >= 400 {
					response["Code"] = createCode
					response["Message"] = "injected"
				}
				_ = json.NewEncoder(w).Encode(response)
				if createResponded != nil {
					close(createResponded)
				}
			case "UpdateOriginProtection":
				remoteMu.Lock()
				if values, ok := r.Form["OriginConverge"]; ok && len(values) > 0 {
					remoteConverge = values[0]
				}
				if values, ok := r.Form["AutoConfirmIPList"]; ok && len(values) > 0 {
					remoteAutoConfirm = values[0]
				}
				remoteMu.Unlock()
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
			default:
				t.Errorf("unexpected post-deadline action %q", action)
			}
		}))
	}

	t.Run("pre-deadline-dispatch-joins-late-success-and-converges-origin", func(t *testing.T) {
		var actions []observedAction
		client := newClient(t, 80*time.Millisecond, http.StatusOK, "", nil, nil, &actions)
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "on"})
		started := time.Now()
		err := esaOriginProtectionCreateWithBudget(d, client, 20*time.Millisecond, 150*time.Millisecond, nil, nil)
		if err != nil || d.Id() != "123" {
			t.Fatalf("err=%v id=%q, want joined late success with persisted ID", err, d.Id())
		}
		if got := d.Get("origin_converge"); got != "on" {
			t.Fatalf("origin_converge = %q, want configured on after late settlement", got)
		}
		if len(actions) != 4 || actions[0].name != "GetOriginProtection" || actions[1].name != "CreateOriginProtection" || actions[2].name != "UpdateOriginProtection" || actions[3].name != "GetOriginProtection" {
			t.Fatalf("actions = %#v, want baseline Get, Create, trailing Update and Read", actions)
		}
		if actions[1].at.After(started.Add(80 * time.Millisecond)) {
			t.Fatalf("Create started too late at %s, started %s", actions[1].at, started)
		}
		if actions[3].at.After(started.Add(170 * time.Millisecond)) {
			t.Fatalf("trailing Read exceeded settlement budget at %s, started %s", actions[3].at, started)
		}
	})

	for _, testCase := range []struct {
		name        string
		status      int
		code        string
		wantActions int
	}{
		{name: "late-retryable-error-preserved", status: http.StatusInternalServerError, code: "InternalError", wantActions: 3},
		{name: "late-terminal-error-preserved", status: http.StatusBadRequest, code: "FunctionArgConflict.OriginProtection", wantActions: 2},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var actions []observedAction
			responded := make(chan struct{})
			client := newClient(t, 80*time.Millisecond, testCase.status, testCase.code, responded, nil, &actions)
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
			err := esaOriginProtectionCreateWithBudget(d, client, 20*time.Millisecond, 150*time.Millisecond, nil, nil)
			<-responded
			if err == nil || !strings.Contains(err.Error(), testCase.code) || d.Id() != "" {
				t.Fatalf("err=%v id=%q, want late error without adoption", err, d.Id())
			}
			if len(actions) != testCase.wantActions || actions[0].name != "GetOriginProtection" || actions[1].name != "CreateOriginProtection" {
				t.Fatalf("actions = %#v, want %d actions with error-appropriate recovery", actions, testCase.wantActions)
			}
			if testCase.wantActions == 3 && actions[2].name != "GetOriginProtection" {
				t.Fatalf("actions = %#v, want one bounded recovery Get", actions)
			}
		})
	}

	t.Run("baseline-deadline-before-first-create-does-not-join", func(t *testing.T) {
		var actions []observedAction
		client := newClient(t, 0, http.StatusOK, "", nil, nil, &actions)
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		calls := 0
		retryTimeout := func(timeout time.Duration) time.Duration {
			calls++
			if calls == 2 {
				time.Sleep(60 * time.Millisecond)
			}
			return timeout
		}
		err := esaOriginProtectionCreateWithBudget(d, client, 30*time.Millisecond, 100*time.Millisecond, nil, retryTimeout)
		if err == nil || d.Id() != "" {
			t.Fatalf("err=%v id=%q, want zero-attempt deadline failure", err, d.Id())
		}
		for _, action := range actions {
			if action.name == "CreateOriginProtection" {
				t.Fatalf("Create was dispatched despite zero attempts: %#v", actions)
			}
		}
	})

	t.Run("join-grace-expiry-remains-bounded", func(t *testing.T) {
		var actions []observedAction
		client := newClient(t, 200*time.Millisecond, http.StatusOK, "", nil, nil, &actions)
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		started := time.Now()
		err := esaOriginProtectionCreateWithBudget(d, client, 20*time.Millisecond, 50*time.Millisecond, nil, nil)
		if err == nil || d.Id() != "" {
			t.Fatalf("err=%v id=%q, want bounded join failure", err, d.Id())
		}
		if elapsed := time.Since(started); elapsed > 180*time.Millisecond {
			t.Fatalf("join exceeded its grace: %s", elapsed)
		}
		if len(actions) != 2 || actions[1].name != "CreateOriginProtection" {
			t.Fatalf("actions = %#v, want only baseline Get and canceled Create", actions)
		}
	})

	t.Run("trailing-refresh-barrier-prevents-post-deadline-get", func(t *testing.T) {
		var actions []observedAction
		client := newClient(t, 0, http.StatusOK, "", nil, nil, &actions)
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		entered := make(chan struct{})
		release := make(chan struct{})
		result := make(chan error, 1)
		go func() {
			result <- esaOriginProtectionCreateWithBudget(d, client, 30*time.Millisecond, 100*time.Millisecond, func() {
				close(entered)
				<-release
			}, nil)
		}()
		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("Create did not reach the refresh barrier")
		}
		time.Sleep(60 * time.Millisecond)
		close(release)
		if err := <-result; err == nil || d.Id() != "123" {
			t.Fatalf("err=%v id=%q, want refresh deadline error with persisted ID", err, d.Id())
		}
		if len(actions) != 2 || actions[0].name != "GetOriginProtection" || actions[1].name != "CreateOriginProtection" {
			t.Fatalf("actions = %#v, want no post-deadline trailing Get", actions)
		}
	})

	t.Run("pre-deadline-final-get-does-not-retry-after-expiry", func(t *testing.T) {
		var actions []observedAction
		getHook := func(call int) (time.Duration, int, string) {
			if call == 2 {
				return 0, http.StatusInternalServerError, "InternalError"
			}
			return 0, 0, ""
		}
		client := newClient(t, 0, http.StatusOK, "", nil, getHook, &actions)
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		err := esaOriginProtectionCreateWithBudget(d, client, 30*time.Millisecond, 100*time.Millisecond, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "InternalError") || d.Id() != "123" {
			t.Fatalf("err=%v id=%q, want final-read InternalError with persisted ID", err, d.Id())
		}
		if len(actions) != 3 || actions[0].name != "GetOriginProtection" || actions[1].name != "CreateOriginProtection" || actions[2].name != "GetOriginProtection" {
			t.Fatalf("actions = %#v, want one baseline and one final Get without retry", actions)
		}
	})

	t.Run("abandoned-final-get-late-error-write-is-synchronized", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		entered := make(chan struct{})
		finished := make(chan struct{})
		result := make(chan error, 1)
		go func() {
			result <- esaOriginProtectionReadWithRPC(context.Background(), 30*time.Millisecond, func(timeout time.Duration) time.Duration { return timeout }, d, func(context.Context) (map[string]interface{}, error) {
				close(entered)
				time.Sleep(80 * time.Millisecond)
				return nil, esaOriginProtectionSDKErr("InternalError", "late read failure", 500)
			}, func(error) {
				close(finished)
			})
		}()
		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("final Get did not start")
		}
		err := <-result
		if err == nil || strings.Contains(err.Error(), "InternalError") || d.Id() != "123" {
			t.Fatalf("err=%v id=%q, want deadline return before the abandoned late error", err, d.Id())
		}
		<-finished
	})

	t.Run("late-error-recovery-adopts-observed-on", func(t *testing.T) {
		var actions []string
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			action := r.Form.Get("Action")
			actions = append(actions, action)
			w.Header().Set("Content-Type", "application/json")
			switch action {
			case "GetOriginProtection":
				originProtection := "off"
				if len(actions) > 2 {
					originProtection = "on"
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": originProtection, "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123})
			case "CreateOriginProtection":
				time.Sleep(80 * time.Millisecond)
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "injected"})
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		err := esaOriginProtectionCreateWithBudget(d, client, 20*time.Millisecond, 150*time.Millisecond, nil, nil)
		if err != nil || d.Id() != "123" {
			t.Fatalf("err=%v id=%q, want bounded recovery to adopt observed on", err, d.Id())
		}
		if len(actions) != 4 || actions[0] != "GetOriginProtection" || actions[1] != "CreateOriginProtection" || actions[2] != "GetOriginProtection" || actions[3] != "GetOriginProtection" {
			t.Fatalf("actions = %v, want baseline Get, Create, recovery Get and trailing Read", actions)
		}
	})
}

func TestUnitAliCloudESAOriginProtectionCreateAttempt(t *testing.T) {
	notFound := esaOriginProtectionSDKErr("OriginProtectionNotExist", "not configured", 400)
	readFailure := esaOriginProtectionSDKErr("ReadFailed", "read failed", 500)
	cases := []struct {
		name         string
		attempt      int
		readObject   map[string]interface{}
		readErr      error
		wantRead     int
		wantCreate   int
		wantErr      bool
		wantErrValue error
	}{
		{name: "first-attempt-creates-without-read", attempt: 1, wantRead: 0, wantCreate: 1},
		{name: "retry-adopts-existing-on", attempt: 2, readObject: map[string]interface{}{"OriginProtection": "on"}, wantRead: 1, wantCreate: 0},
		{name: "retry-creates-after-off", attempt: 2, readObject: map[string]interface{}{"OriginProtection": "off"}, wantRead: 1, wantCreate: 1},
		{name: "retry-creates-after-not-found", attempt: 2, readErr: notFound, wantRead: 1, wantCreate: 1},
		{name: "retry-unknown-state-stops-create", attempt: 2, readObject: map[string]interface{}{"OriginProtection": "pending"}, wantRead: 1, wantCreate: 0, wantErr: true},
		{name: "retry-read-failure-stops-create", attempt: 2, readErr: readFailure, wantRead: 1, wantCreate: 0, wantErr: true, wantErrValue: readFailure},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			readCalls := 0
			createCalls := 0
			read := func() (map[string]interface{}, error) {
				readCalls++
				return c.readObject, c.readErr
			}
			create := func() (map[string]interface{}, error) {
				createCalls++
				return map[string]interface{}{"RequestId": "created"}, nil
			}
			_, err := esaOriginProtectionCreateAttempt(c.attempt, create, read)
			if (err != nil) != c.wantErr {
				t.Fatalf("attempt error = %v, wantErr %v", err, c.wantErr)
			}
			if c.wantErrValue != nil && err != c.wantErrValue {
				t.Fatalf("attempt error = %v, want original error %v", err, c.wantErrValue)
			}
			if readCalls != c.wantRead || createCalls != c.wantCreate {
				t.Fatalf("read calls = %d, create calls = %d; want %d/%d", readCalls, createCalls, c.wantRead, c.wantCreate)
			}
		})
	}
}

func TestUnitAliCloudESAOriginProtectionRetryCreate(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	policy := esaOriginProtectionCreatePolicy
	policy.InitialBackoff = time.Millisecond
	policy.BackoffStep = time.Millisecond
	policy.MaxBackoff = time.Millisecond
	oldReadPolicy := esaOriginProtectionReadPolicy
	esaOriginProtectionReadPolicy.InitialBackoff = time.Millisecond
	esaOriginProtectionReadPolicy.BackoffStep = time.Millisecond
	esaOriginProtectionReadPolicy.MaxBackoff = time.Millisecond
	t.Cleanup(func() { esaOriginProtectionReadPolicy = oldReadPolicy })
	retryTimeout := func(timeout time.Duration) time.Duration { return timeout }
	server5xx := esaOriginProtectionSDKErr("InternalError", "boom", 500)
	internal := esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 400)
	configConflict := esaOriginProtectionSDKErr("ConfigConflicts", "duplicate configuration", 400)
	readFailure := esaOriginProtectionSDKErr("ReadFailed", "read failed", 400)

	t.Run("retry-read-on-adopts-without-second-create", func(t *testing.T) {
		createCalls, readCalls, recoverCalls := 0, 0, 0
		create := func(context.Context) (map[string]interface{}, error) {
			createCalls++
			return nil, internal
		}
		read := func(context.Context) (map[string]interface{}, error) {
			readCalls++
			if readCalls == 1 {
				return map[string]interface{}{"OriginProtection": "off"}, nil
			}
			return map[string]interface{}{"OriginProtection": "on"}, nil
		}
		recover := func(int, error) (map[string]interface{}, error) {
			recoverCalls++
			return nil, nil
		}
		adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
		if err != nil || adoptedRemote == nil || attempts != 2 || createCalls != 1 || readCalls != 2 || recoverCalls != 0 {
			t.Fatalf("err=%v attempts=%d create=%d read=%d recover=%d", err, attempts, createCalls, readCalls, recoverCalls)
		}
	})

	t.Run("server-5xx-does-not-replay-create", func(t *testing.T) {
		createCalls, readCalls, recoverCalls := 0, 0, 0
		create := func(context.Context) (map[string]interface{}, error) {
			createCalls++
			return nil, server5xx
		}
		read := func(context.Context) (map[string]interface{}, error) {
			readCalls++
			return nil, esaOriginProtectionSDKErr("OriginProtectionNotExist", "not configured", 400)
		}
		var recoveredErr error
		recover := func(attempts int, createErr error) (map[string]interface{}, error) {
			recoverCalls++
			recoveredErr = createErr
			return nil, nil
		}
		adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
		if err != nil || adoptedRemote != nil || attempts != 1 || createCalls != 1 || readCalls != 1 || recoverCalls != 1 || recoveredErr == nil || !strings.Contains(recoveredErr.Error(), "InternalError") {
			t.Fatalf("err=%v attempts=%d create=%d read=%d recover=%d recoveredErr=%v, want single non-idempotent create with recovery", err, attempts, createCalls, readCalls, recoverCalls, recoveredErr)
		}
	})

	for _, testCase := range []struct {
		name     string
		snapshot map[string]interface{}
	}{
		{name: "missing-field", snapshot: map[string]interface{}{}},
		{name: "nil-field", snapshot: map[string]interface{}{"OriginProtection": nil}},
		{name: "empty-field", snapshot: map[string]interface{}{"OriginProtection": ""}},
	} {
		t.Run("replay-"+testCase.name+"-permits-second-create", func(t *testing.T) {
			createCalls, readCalls, recoverCalls := 0, 0, 0
			create := func(context.Context) (map[string]interface{}, error) {
				createCalls++
				if createCalls == 1 {
					return nil, internal
				}
				return map[string]interface{}{"RequestId": "created"}, nil
			}
			read := func(context.Context) (map[string]interface{}, error) {
				readCalls++
				if readCalls == 1 {
					return map[string]interface{}{"OriginProtection": "off"}, nil
				}
				return testCase.snapshot, nil
			}
			recover := func(int, error) (map[string]interface{}, error) {
				recoverCalls++
				return nil, nil
			}
			adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
			if err != nil || adoptedRemote != nil || attempts != 2 || createCalls != 2 || readCalls != 2 || recoverCalls != 0 {
				t.Fatalf("err=%v attempts=%d create=%d read=%d recover=%d, want replay after uncommitted snapshot", err, attempts, createCalls, readCalls, recoverCalls)
			}
		})
	}

	for _, precondition := range []string{"off", "notfound"} {
		t.Run("retry-"+precondition+"-conflict-recovers", func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
			createCalls, preReadCalls, recoveryReadCalls := 0, 0, 0
			create := func(context.Context) (map[string]interface{}, error) {
				createCalls++
				if createCalls == 1 {
					return nil, internal
				}
				return nil, configConflict
			}
			read := func(context.Context) (map[string]interface{}, error) {
				preReadCalls++
				if precondition == "notfound" {
					return nil, esaOriginProtectionSDKErr("OriginProtectionNotExist", "not configured", 400)
				}
				return map[string]interface{}{"OriginProtection": "off"}, nil
			}
			recover := func(attempts int, createErr error) (map[string]interface{}, error) {
				describe := func(ctx context.Context, remaining time.Duration, id string) (map[string]interface{}, error) {
					recoveryReadCalls++
					return map[string]interface{}{"OriginProtection": "on"}, nil
				}
				return esaOriginProtectionRecoverCreate(context.Background(), d, createErr, describe, attempts, 10*time.Millisecond, time.Millisecond)
			}
			adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
			if err != nil || adoptedRemote == nil || attempts != 2 || d.Id() != "123" || createCalls != 2 || preReadCalls != 2 || recoveryReadCalls != 1 {
				t.Fatalf("err=%v attempts=%d id=%q create=%d preRead=%d recoveryRead=%d", err, attempts, d.Id(), createCalls, preReadCalls, recoveryReadCalls)
			}
		})
	}

	t.Run("initial-config-conflict-fails-without-retry-read", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		createCalls, preReadCalls, recoveryReadCalls := 0, 0, 0
		create := func(context.Context) (map[string]interface{}, error) {
			createCalls++
			return nil, configConflict
		}
		read := func(context.Context) (map[string]interface{}, error) {
			preReadCalls++
			return nil, nil
		}
		recover := func(attempts int, createErr error) (map[string]interface{}, error) {
			describe := func(ctx context.Context, remaining time.Duration, id string) (map[string]interface{}, error) {
				recoveryReadCalls++
				return map[string]interface{}{"OriginProtection": "on"}, nil
			}
			return esaOriginProtectionRecoverCreate(context.Background(), d, createErr, describe, attempts, 10*time.Millisecond, time.Millisecond)
		}
		adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
		if err == nil || adoptedRemote != nil || !strings.Contains(err.Error(), "ConfigConflicts") || attempts != 1 || d.Id() != "" || createCalls != 1 || preReadCalls != 1 || recoveryReadCalls != 0 {
			t.Fatalf("err=%v attempts=%d id=%q create=%d preRead=%d recoveryRead=%d", err, attempts, d.Id(), createCalls, preReadCalls, recoveryReadCalls)
		}
	})

	t.Run("retry-read-terminal-error-stops-create", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		createCalls, preReadCalls, recoveryReadCalls := 0, 0, 0
		create := func(context.Context) (map[string]interface{}, error) {
			createCalls++
			return nil, internal
		}
		read := func(context.Context) (map[string]interface{}, error) {
			preReadCalls++
			if preReadCalls == 1 {
				return map[string]interface{}{"OriginProtection": "off"}, nil
			}
			return nil, readFailure
		}
		recover := func(attempts int, createErr error) (map[string]interface{}, error) {
			describe := func(ctx context.Context, remaining time.Duration, id string) (map[string]interface{}, error) {
				recoveryReadCalls++
				return map[string]interface{}{"OriginProtection": "on"}, nil
			}
			return esaOriginProtectionRecoverCreate(context.Background(), d, createErr, describe, attempts, 10*time.Millisecond, time.Millisecond)
		}
		adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
		if err == nil || adoptedRemote != nil || !strings.Contains(err.Error(), "ReadFailed") || attempts != 2 || createCalls != 1 || preReadCalls != 2 || recoveryReadCalls != 0 {
			t.Fatalf("err=%v attempts=%d create=%d preRead=%d recoveryRead=%d", err, attempts, createCalls, preReadCalls, recoveryReadCalls)
		}
	})

	t.Run("baseline-parameter-codes-are-terminal", func(t *testing.T) {
		for _, code := range []string{"FunctionArgError", "InvalidParameter.Configs"} {
			t.Run(code, func(t *testing.T) {
				createCalls, readCalls, recoverCalls := 0, 0, 0
				create := func(context.Context) (map[string]interface{}, error) {
					createCalls++
					return map[string]interface{}{"RequestId": "created"}, nil
				}
				read := func(context.Context) (map[string]interface{}, error) {
					readCalls++
					return nil, esaOriginProtectionSDKErr(code, "invalid parameter configuration", 400)
				}
				recover := func(int, error) (map[string]interface{}, error) {
					recoverCalls++
					return nil, nil
				}
				adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
				if err == nil || !strings.Contains(err.Error(), code) || adoptedRemote != nil || attempts != 0 || createCalls != 0 || readCalls != 1 || recoverCalls != 0 {
					t.Fatalf("err=%v attempts=%d create=%d read=%d recover=%d, want terminal baseline error after one read", err, attempts, createCalls, readCalls, recoverCalls)
				}
			})
		}
	})

	t.Run("baseline-internal-exception-is-retried", func(t *testing.T) {
		createCalls, readCalls, recoverCalls := 0, 0, 0
		create := func(context.Context) (map[string]interface{}, error) {
			createCalls++
			return map[string]interface{}{"RequestId": "created"}, nil
		}
		read := func(context.Context) (map[string]interface{}, error) {
			readCalls++
			if readCalls == 1 {
				return nil, esaOriginProtectionSDKErr("InternalException", esaOriginProtectionContractTransientMessage, 400)
			}
			return map[string]interface{}{}, nil
		}
		recover := func(int, error) (map[string]interface{}, error) {
			recoverCalls++
			return nil, nil
		}
		adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
		if err != nil || adoptedRemote != nil || attempts != 1 || createCalls != 1 || readCalls != 2 || recoverCalls != 0 {
			t.Fatalf("err=%v attempts=%d create=%d read=%d recover=%d, want InternalException baseline retry", err, attempts, createCalls, readCalls, recoverCalls)
		}
	})

	t.Run("empty-baseline-permits-initial-create", func(t *testing.T) {
		createCalls, readCalls, recoverCalls := 0, 0, 0
		create := func(context.Context) (map[string]interface{}, error) {
			createCalls++
			return map[string]interface{}{"RequestId": "created"}, nil
		}
		read := func(context.Context) (map[string]interface{}, error) {
			readCalls++
			return map[string]interface{}{}, nil
		}
		recover := func(int, error) (map[string]interface{}, error) {
			recoverCalls++
			return nil, nil
		}
		adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
		if err != nil || adoptedRemote != nil || attempts != 1 || createCalls != 1 || readCalls != 1 || recoverCalls != 0 {
			t.Fatalf("err=%v attempts=%d create=%d read=%d recover=%d, want empty unconfigured baseline to create", err, attempts, createCalls, readCalls, recoverCalls)
		}
	})

	t.Run("preexisting-on-baseline-rejects-before-create", func(t *testing.T) {
		createCalls, readCalls, recoverCalls := 0, 0, 0
		create := func(context.Context) (map[string]interface{}, error) {
			createCalls++
			return nil, server5xx
		}
		read := func(context.Context) (map[string]interface{}, error) {
			readCalls++
			return map[string]interface{}{"OriginProtection": "on"}, nil
		}
		recover := func(int, error) (map[string]interface{}, error) {
			recoverCalls++
			return map[string]interface{}{"OriginProtection": "on"}, nil
		}
		adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
		if err == nil || adoptedRemote != nil || !strings.Contains(err.Error(), "ConfigConflicts") || attempts != 0 || createCalls != 0 || readCalls != 1 || recoverCalls != 0 {
			t.Fatalf("err=%v attempts=%d create=%d read=%d recover=%d, want pre-existing on rejection before any write", err, attempts, createCalls, readCalls, recoverCalls)
		}
	})
	t.Run("terminal-codes-fail-baseline-before-create", func(t *testing.T) {
		for _, code := range []string{"ArgQuotaCheckFailed", "FunctionQuotaCheckFailed", "InvalidParameter", "FunctionConflict"} {
			t.Run(code, func(t *testing.T) {
				createCalls, readCalls, recoverCalls := 0, 0, 0
				create := func(context.Context) (map[string]interface{}, error) {
					createCalls++
					return map[string]interface{}{"RequestId": "created"}, nil
				}
				read := func(context.Context) (map[string]interface{}, error) {
					readCalls++
					return nil, esaOriginProtectionSDKErr(code, "invalid parameter configuration", 400)
				}
				recover := func(int, error) (map[string]interface{}, error) {
					recoverCalls++
					return nil, nil
				}
				adoptedRemote, attempts, err := esaOriginProtectionRetryCreate(context.Background(), time.Second, retryTimeout, policy, create, read, recover)
				if err == nil || adoptedRemote != nil || attempts != 0 || createCalls != 0 || readCalls != 1 || recoverCalls != 0 {
					t.Fatalf("err=%v adopted=%v attempts=%d create=%d read=%d recover=%d, want terminal baseline error without retry or Create", err, adoptedRemote, attempts, createCalls, readCalls, recoverCalls)
				}
			})
		}
	})
}

func TestUnitAliCloudESAOriginProtectionAutoConfirmUpdateDecision(t *testing.T) {
	cases := []struct {
		name       string
		isNew      bool
		hasChange  bool
		adopted    bool
		wantUpdate bool
	}{
		{name: "normal-create-auto-only-does-not-repeat", isNew: true, hasChange: true, wantUpdate: false},
		{name: "adopted-create-auto-only-updates", isNew: true, hasChange: true, adopted: true, wantUpdate: true},
		{name: "existing-auto-change-updates", hasChange: true, wantUpdate: true},
		{name: "adopted-without-auto-change-does-not-update", isNew: true, adopted: true, wantUpdate: false},
		{name: "existing-adopted-without-auto-change-does-not-update", adopted: true, wantUpdate: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := esaOriginProtectionShouldUpdateAutoConfirm(c.isNew, c.hasChange, c.adopted); got != c.wantUpdate {
				t.Fatalf("decision = %v, want %v", got, c.wantUpdate)
			}
		})
	}
}

func TestUnitAliCloudESAOriginProtectionBuildUpdateRequest(t *testing.T) {
	t.Run("explicit-auto-on-overrides-adopted-off-and-origin-falls-back", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{
			"site_id":              "123",
			"auto_confirm_ip_list": "on",
		})
		d.SetId("123")
		remote := map[string]interface{}{"AutoConfirmIPList": "off", "OriginConverge": "off"}
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, remote, false, true)
		if err != nil {
			t.Fatal(err)
		}
		if request["SiteId"] != "123" || request["AutoConfirmIPList"] != "on" || request["OriginConverge"] != "off" {
			t.Fatalf("request = %#v, want explicit auto=on and remote origin=off", request)
		}
	})
	t.Run("omitted-values-retain-adopted-remote", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		remote := map[string]interface{}{"AutoConfirmIPList": "on", "OriginConverge": "off"}
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, remote, false, true)
		if err != nil {
			t.Fatal(err)
		}
		if request["AutoConfirmIPList"] != "on" || request["OriginConverge"] != "off" {
			t.Fatalf("request = %#v, want adopted remote values", request)
		}
	})
	t.Run("omitted-origin-retains-adopted-on", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		remote := map[string]interface{}{"AutoConfirmIPList": "off", "OriginConverge": "on"}
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, remote, false, false)
		if err != nil {
			t.Fatal(err)
		}
		if request["AutoConfirmIPList"] != "off" || request["OriginConverge"] != "on" {
			t.Fatalf("request = %#v, want removed origin to retain remote on", request)
		}
	})
	t.Run("normal-create-keeps-config", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{
			"site_id":              "123",
			"auto_confirm_ip_list": "on",
			"origin_converge":      "off",
		})
		d.SetId("123")
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, nil, true, true)
		if err != nil {
			t.Fatal(err)
		}
		if request["AutoConfirmIPList"] != "on" || request["OriginConverge"] != "off" {
			t.Fatalf("request = %#v, want configured values", request)
		}
	})
	t.Run("omitted-auto-uses-fresh-remote-instead-of-stale-state", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{
			"site_id":         "123",
			"origin_converge": "off",
		})
		d.SetId("123")
		remote := map[string]interface{}{"AutoConfirmIPList": "on", "OriginConverge": "off"}
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, remote, true, false)
		if err != nil {
			t.Fatal(err)
		}
		if request["AutoConfirmIPList"] != "on" || request["OriginConverge"] != "off" {
			t.Fatalf("request = %#v, want omitted auto preserved from fresh remote", request)
		}
	})
	t.Run("explicit-unchanged-auto-off-permits-origin-on", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{
			"site_id":              "123",
			"auto_confirm_ip_list": "off",
			"origin_converge":      "on",
		})
		d.SetId("123")
		remote := map[string]interface{}{"AutoConfirmIPList": "on", "OriginConverge": "off"}
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, remote, true, false)
		if err != nil {
			t.Fatal(err)
		}
		if request["AutoConfirmIPList"] != "off" || request["OriginConverge"] != "on" {
			t.Fatalf("request = %#v, want explicit off/on final values", request)
		}
	})
	t.Run("explicit-unchanged-origin-on-permits-auto-off", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{
			"site_id":              "123",
			"auto_confirm_ip_list": "off",
			"origin_converge":      "on",
		})
		d.SetId("123")
		remote := map[string]interface{}{"AutoConfirmIPList": "on", "OriginConverge": "off"}
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, remote, false, true)
		if err != nil {
			t.Fatal(err)
		}
		if request["AutoConfirmIPList"] != "off" || request["OriginConverge"] != "on" {
			t.Fatalf("request = %#v, want explicit off/on final values", request)
		}
	})
	t.Run("explicit-auto-on-with-remote-origin-on-is-rejected", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{
			"site_id":              "123",
			"auto_confirm_ip_list": "on",
		})
		d.SetId("123")
		remote := map[string]interface{}{"AutoConfirmIPList": "off", "OriginConverge": "on"}
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, remote, false, true)
		if err == nil || request != nil || !strings.Contains(err.Error(), "auto_confirm_ip_list and origin_converge cannot both be on") {
			t.Fatalf("request=%#v err=%v, want final-value mutual-exclusion rejection", request, err)
		}
	})
	t.Run("explicit-origin-on-with-remote-auto-on-is-rejected", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{
			"site_id":         "123",
			"origin_converge": "on",
		})
		d.SetId("123")
		remote := map[string]interface{}{"AutoConfirmIPList": "on", "OriginConverge": "off"}
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, remote, true, false)
		if err == nil || request != nil || !strings.Contains(err.Error(), "auto_confirm_ip_list and origin_converge cannot both be on") {
			t.Fatalf("request=%#v err=%v, want final-value mutual-exclusion rejection", request, err)
		}
	})
	t.Run("unchanged-auto-on-with-origin-on-is-rejected", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{
			"site_id":              "123",
			"auto_confirm_ip_list": "on",
			"origin_converge":      "on",
		})
		d.SetId("123")
		request, err := esaOriginProtectionBuildValidatedUpdateRequest(d, nil, false, false)
		if err == nil || request != nil || !strings.Contains(err.Error(), "auto_confirm_ip_list and origin_converge cannot both be on") {
			t.Fatalf("request=%#v err=%v, want state-aware final-value mutual-exclusion rejection", request, err)
		}
	})
}

func TestUnitAliCloudESAOriginProtectionSchemaValidation(t *testing.T) {
	resourceSchema := resourceAliCloudEsaOriginProtection().Schema
	for _, value := range []string{"on", "off"} {
		if _, errs := resourceSchema["origin_converge"].ValidateFunc(value, "origin_converge"); len(errs) != 0 {
			t.Fatalf("origin_converge=%q was rejected: %v", value, errs)
		}
	}
	for _, value := range []string{"enabled", "ON", "true"} {
		if _, errs := resourceSchema["origin_converge"].ValidateFunc(value, "origin_converge"); len(errs) == 0 {
			t.Fatalf("origin_converge=%q passed enum validation", value)
		}
	}
	for _, testCase := range []struct {
		value string
		valid bool
	}{
		{value: "1", valid: true},
		{value: "195505794895988", valid: true},
		{value: "0"},
		{value: "-1"},
		{value: "abc"},
		{value: ""},
	} {
		_, errs := resourceSchema["site_id"].ValidateFunc(testCase.value, "site_id")
		if testCase.valid && len(errs) != 0 {
			t.Fatalf("site_id=%q was rejected: %v", testCase.value, errs)
		}
		if !testCase.valid && len(errs) == 0 {
			t.Fatalf("site_id=%q passed positive-integer validation", testCase.value)
		}
	}
}

func newEsaOriginProtectionRPCClient(t *testing.T, handler http.Handler) *clientpkg.AliyunClient {
	t.Helper()
	return newEsaOriginProtectionRPCClientWithConfig(t, handler)
}

func newEsaOriginProtectionRPCClientWithConfig(t *testing.T, handler http.Handler, configure ...func(*clientconfig.Config)) *clientpkg.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	conf := &clientconfig.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "HTTP",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
		ClientReadTimeout:    2000,
		ClientConnectTimeout: 2000,
	}
	for _, configureFunc := range configure {
		configureFunc(conf)
	}
	apiClient, err := clientpkg.NewClient(conf)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("esa", endpoint)
	return apiClient
}

func TestUnitAliCloudESAOriginProtectionCreateAdoptedRemote(t *testing.T) {
	t.Setenv(helper.EnvRetryMax5xx, "")
	oldPolicy := esaOriginProtectionCreatePolicy
	esaOriginProtectionCreatePolicy.InitialBackoff = time.Millisecond
	esaOriginProtectionCreatePolicy.BackoffStep = time.Millisecond
	esaOriginProtectionCreatePolicy.MaxBackoff = time.Millisecond
	t.Cleanup(func() { esaOriginProtectionCreatePolicy = oldPolicy })

	t.Run("auto-only-adopted-off-updates-to-on", func(t *testing.T) {
		createCalls, getCalls, updateCalls := 0, 0, 0
		var updateBody map[string]string
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "CreateOriginProtection":
				createCalls++
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "boom"})
			case "GetOriginProtection":
				getCalls++
				originProtection, auto := "on", "on"
				if getCalls == 1 {
					originProtection, auto = "off", "off"
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": originProtection, "OriginConverge": "off", "AutoConfirmIPList": auto, "SiteId": 123})
			case "UpdateOriginProtection":
				updateCalls++
				updateBody = map[string]string{
					"SiteId":            r.Form.Get("SiteId"),
					"AutoConfirmIPList": r.Form.Get("AutoConfirmIPList"),
					"OriginConverge":    r.Form.Get("OriginConverge"),
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
			default:
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
				return
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "auto_confirm_ip_list": "on"})
		d.MarkNewResource()
		if err := resourceAliCloudEsaOriginProtectionCreate(d, client); err != nil {
			t.Fatal(err)
		}
		if createCalls != 1 || getCalls != 3 || updateCalls != 1 || d.Id() != "123" || d.Get("auto_confirm_ip_list") != "on" {
			t.Fatalf("create=%d get=%d update=%d id=%q auto=%q", createCalls, getCalls, updateCalls, d.Id(), d.Get("auto_confirm_ip_list"))
		}
		if updateBody["SiteId"] != "123" || updateBody["AutoConfirmIPList"] != "on" || updateBody["OriginConverge"] != "off" {
			t.Fatalf("update body = %#v, want serialized auto=on/origin=off", updateBody)
		}
	})

	t.Run("preexisting-on-is-rejected-before-create", func(t *testing.T) {
		createCalls, getCalls, updateCalls := 0, 0, 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "CreateOriginProtection":
				createCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "create"})
			case "GetOriginProtection":
				getCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123})
			case "UpdateOriginProtection":
				updateCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "auto_confirm_ip_list": "on"})
		d.MarkNewResource()
		err := resourceAliCloudEsaOriginProtectionCreate(d, client)
		if err == nil || !strings.Contains(err.Error(), "ConfigConflicts") || createCalls != 0 || getCalls != 1 || updateCalls != 0 || d.Id() != "" {
			t.Fatalf("err=%v create=%d get=%d update=%d id=%q, want existing on rejected without adoption", err, createCalls, getCalls, updateCalls, d.Id())
		}
	})

	t.Run("final-on-on-is-rejected-before-update", func(t *testing.T) {
		createCalls, getCalls, updateCalls := 0, 0, 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "CreateOriginProtection":
				createCalls++
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "boom"})
			case "GetOriginProtection":
				getCalls++
				if getCalls == 1 {
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "base", "OriginProtection": "off", "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123})
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "on", "AutoConfirmIPList": "off", "SiteId": 123})
			case "UpdateOriginProtection":
				updateCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "auto_confirm_ip_list": "on"})
		d.MarkNewResource()
		err := resourceAliCloudEsaOriginProtectionCreate(d, client)
		if err == nil || !strings.Contains(err.Error(), "auto_confirm_ip_list and origin_converge cannot both be on") || createCalls != 1 || updateCalls != 0 {
			t.Fatalf("err=%v create=%d update=%d, want local rejection without Update", err, createCalls, updateCalls)
		}
	})

	t.Run("missing-origin-is-refreshed-before-update", func(t *testing.T) {
		for _, testCase := range []struct {
			name         string
			setValue     bool
			value        interface{}
			freshMissing bool
			freshState   string
		}{
			{name: "missing", freshMissing: true},
			{name: "unsupported-fresh-state", freshMissing: true, freshState: "pending"},
			{name: "nil", setValue: true, value: nil},
			{name: "empty", setValue: true, value: ""},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				getCalls, updateCalls := 0, 0
				var updateBody map[string]string
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse form: %v", err)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "CreateOriginProtection":
						w.WriteHeader(http.StatusInternalServerError)
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "boom"})
					case "GetOriginProtection":
						getCalls++
						if getCalls == 1 {
							_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "base", "OriginProtection": "off", "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123})
							return
						}
						if getCalls == 2 {
							adopted := map[string]interface{}{"RequestId": "adopted", "OriginProtection": "on", "AutoConfirmIPList": "off", "SiteId": 123}
							if testCase.setValue {
								adopted["OriginConverge"] = testCase.value
							}
							_ = json.NewEncoder(w).Encode(adopted)
							return
						}
						if testCase.freshMissing {
							fresh := map[string]interface{}{"RequestId": "fresh", "OriginProtection": "on", "AutoConfirmIPList": "off", "SiteId": 123}
							if testCase.freshState != "" {
								fresh["OriginProtection"] = testCase.freshState
							}
							_ = json.NewEncoder(w).Encode(fresh)
							return
						}
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "fresh", "OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123})
					case "UpdateOriginProtection":
						updateCalls++
						updateBody = map[string]string{
							"SiteId":            r.Form.Get("SiteId"),
							"AutoConfirmIPList": r.Form.Get("AutoConfirmIPList"),
							"OriginConverge":    r.Form.Get("OriginConverge"),
						}
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
					}
				}))
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "auto_confirm_ip_list": "on"})
				d.MarkNewResource()
				err := resourceAliCloudEsaOriginProtectionCreate(d, client)
				if testCase.freshState != "" {
					if err == nil || !strings.Contains(err.Error(), "unsupported state") || getCalls != 3 || updateCalls != 0 {
						t.Fatalf("err=%v get=%d update=%d, want unsupported fresh state without Update", err, getCalls, updateCalls)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if getCalls != 4 || updateCalls != 1 || d.Id() != "123" {
					t.Fatalf("get=%d update=%d id=%q, want adopted snapshot refresh, Update and trailing Read", getCalls, updateCalls, d.Id())
				}
				if updateBody["SiteId"] != "123" || updateBody["AutoConfirmIPList"] != "on" || updateBody["OriginConverge"] != "off" {
					t.Fatalf("update body = %#v, want fresh remote origin=off", updateBody)
				}
			})
		}
	})
}

func TestUnitAliCloudESAOriginProtectionDelete(t *testing.T) {
	t.Run("origin-protection-not-exist-is-idempotent", func(t *testing.T) {
		deleteCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			deleteCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "OriginProtectionNotExist", "Message": "not configured"})
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		if err := resourceAliCloudEsaOriginProtectionDelete(d, client); err != nil || deleteCalls != 1 {
			t.Fatalf("err=%v delete=%d, want one idempotent Delete", err, deleteCalls)
		}
	})

	t.Run("other-terminal-error-is-preserved", func(t *testing.T) {
		deleteCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			deleteCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "Forbidden", "Message": "permission denied"})
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		err := resourceAliCloudEsaOriginProtectionDelete(d, client)
		if err == nil || !strings.Contains(err.Error(), "Forbidden") || deleteCalls != 1 {
			t.Fatalf("err=%v delete=%d, want terminal error preserved after one Delete", err, deleteCalls)
		}
	})

	t.Run("contract-transient-internal-exception-retries", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		deleteCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			deleteCalls++
			w.Header().Set("Content-Type", "application/json")
			if deleteCalls <= 2 {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalException", "Message": esaOriginProtectionContractTransientMessage})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "delete"})
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		if err := resourceAliCloudEsaOriginProtectionDelete(d, client); err != nil || deleteCalls != 3 {
			t.Fatalf("err=%v delete=%d, want retry to success after two contract transient failures", err, deleteCalls)
		}
	})

	t.Run("terminal-and-prefix-codes-fail-once", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		for _, testCase := range []struct {
			code    string
			message string
		}{
			{code: "ArgQuotaCheckFailed", message: "quota"},
			{code: "FunctionQuotaCheckFailed", message: "quota"},
			{code: "InvalidParameter", message: "terminal"},
			{code: "ConfigConflicts", message: "terminal"},
			{code: "FunctionArgError", message: "Failed to check the configured function parameters."},
			{code: "InvalidParameter.Configs", message: "Invalid parameter configurations."},
			{code: "InternalException", message: "Invalid request context."},
		} {
			t.Run(testCase.code, func(t *testing.T) {
				deleteCalls := 0
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					deleteCalls++
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": testCase.code, "Message": testCase.message})
				}))
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
				d.SetId("123")
				err := resourceAliCloudEsaOriginProtectionDelete(d, client)
				if err == nil || deleteCalls != 1 || !strings.Contains(err.Error(), testCase.code) {
					t.Fatalf("err=%v delete=%d, want %s fail after one request preserving the error", err, deleteCalls, testCase.code)
				}
			})
		}
	})

	t.Run("serviceUnavailable-single-layer-budget", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		deleteCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			deleteCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "ServiceUnavailable", "Message": "unavailable"})
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		if err := resourceAliCloudEsaOriginProtectionDelete(d, client); err == nil {
			t.Fatal("503 must fail after the single-layer write budget")
		}
		if deleteCalls != 4 {
			t.Fatalf("delete calls on 503 = %d, want 4 (initial request plus 3 transient retries)", deleteCalls)
		}
	})

	t.Run("server5xx-write-budget", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		deleteCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			deleteCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalError", "Message": "boom"})
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		if err := resourceAliCloudEsaOriginProtectionDelete(d, client); err == nil {
			t.Fatal("500 must fail after the write 5xx budget")
		}
		if deleteCalls != 2 {
			t.Fatalf("delete calls on 500 = %d, want 2 (initial request plus 1 server 5xx retry)", deleteCalls)
		}
	})

	t.Run("deadline-stops-retry-and-retains-last-error", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		deleteCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			deleteCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalException", "Message": esaOriginProtectionContractTransientMessage})
		}))
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
		defer cancel()
		deadline, _ := ctx.Deadline()
		start := time.Now()
		_, err := esaOriginProtectionRetry(ctx, client, deadline, esaOriginProtectionDeletePolicy, func(ctx context.Context) (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", "DeleteOriginProtection", map[string]interface{}{}, map[string]interface{}{"SiteId": "123"})
		})
		if err == nil || !strings.Contains(err.Error(), "InternalException") {
			t.Fatalf("error = %v, want retained last API error", err)
		}
		if deleteCalls < 2 {
			t.Fatalf("delete calls = %d, want retries before deadline", deleteCalls)
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("delete retry exceeded deadline bound: %v", elapsed)
		}
	})
}

func TestUnitAliCloudESAOriginProtectionReadTimeout(t *testing.T) {
	if timeout := resourceAliCloudEsaOriginProtection().Timeouts.Read; timeout == nil || *timeout != esaOriginProtectionDefaultReadTimeout {
		t.Fatalf("resource read timeout default = %v, want %v", timeout, esaOriginProtectionDefaultReadTimeout)
	}

	getResponse := map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "on", "AutoConfirmIPList": "off", "SiteId": 123}

	t.Run("read-single-request", func(t *testing.T) {
		getCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			getCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(getResponse)
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "off"})
		d.SetId("123")
		if err := resourceAliCloudEsaOriginProtectionRead(d, client); err != nil {
			t.Fatalf("read returned error: %v", err)
		}
		if getCalls != 1 || d.Get("origin_converge") != "on" || d.Get("auto_confirm_ip_list") != "off" || d.Get("site_id") != "123" {
			t.Fatalf("get=%d origin=%v auto=%v site=%v, want single converged read", getCalls, d.Get("origin_converge"), d.Get("auto_confirm_ip_list"), d.Get("site_id"))
		}
	})

	t.Run("contract-transient-internal-exception-retries", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		getCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			getCalls++
			w.Header().Set("Content-Type", "application/json")
			if getCalls <= 2 {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalException", "Message": esaOriginProtectionContractTransientMessage})
				return
			}
			_ = json.NewEncoder(w).Encode(getResponse)
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		if err := resourceAliCloudEsaOriginProtectionRead(d, client); err != nil || getCalls != 3 {
			t.Fatalf("err=%v get=%d, want retry to success after two contract transient failures", err, getCalls)
		}
	})

	t.Run("terminal-and-prefix-codes-fail-once", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		for _, testCase := range []struct {
			code    string
			message string
		}{
			{code: "ArgQuotaCheckFailed", message: "quota"},
			{code: "FunctionQuotaCheckFailed", message: "quota"},
			{code: "InvalidParameter", message: "terminal"},
			{code: "ConfigConflicts", message: "terminal"},
			{code: "FunctionArgError", message: "Failed to check the configured function parameters."},
			{code: "InvalidParameter.Configs", message: "Invalid parameter configurations."},
			{code: "InternalException", message: "Invalid request context."},
		} {
			t.Run(testCase.code, func(t *testing.T) {
				getCalls := 0
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					getCalls++
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": testCase.code, "Message": testCase.message})
				}))
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
				d.SetId("123")
				err := resourceAliCloudEsaOriginProtectionRead(d, client)
				if err == nil || getCalls != 1 || !strings.Contains(err.Error(), testCase.code) {
					t.Fatalf("err=%v get=%d, want %s fail after one request preserving the error", err, getCalls, testCase.code)
				}
			})
		}
	})

	t.Run("deadline-bounded-read-retains-last-error", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		getCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			getCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalException", "Message": esaOriginProtectionContractTransientMessage})
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		start := time.Now()
		err := esaOriginProtectionReadWithDeadline(context.Background(), d, client, time.Now().Add(120*time.Millisecond))
		if err == nil || !strings.Contains(err.Error(), "InternalException") {
			t.Fatalf("error = %v, want deadline error retaining the last API error", err)
		}
		if getCalls < 2 {
			t.Fatalf("get calls = %d, want retries before deadline", getCalls)
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("read retry exceeded deadline bound: %v", elapsed)
		}
	})

	t.Run("expired-deadline-skips-request", func(t *testing.T) {
		getCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			getCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(getResponse)
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		if err := esaOriginProtectionReadWithDeadline(context.Background(), d, client, time.Now().Add(-time.Second)); err == nil || getCalls != 0 {
			t.Fatalf("err=%v get=%d, want failure without issuing a request for an expired deadline", err, getCalls)
		}
	})

	t.Run("negative-max-retry-timeout-still-reads", func(t *testing.T) {
		getCalls := 0
		client := newEsaOriginProtectionRPCClientWithConfig(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			getCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(getResponse)
		}), func(conf *clientconfig.Config) { conf.MaxRetryTimeout = -1 })
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
		d.SetId("123")
		if err := resourceAliCloudEsaOriginProtectionRead(d, client); err != nil || getCalls != 1 {
			t.Fatalf("err=%v get=%d, want the bounded read to still issue one request", err, getCalls)
		}
	})

	t.Run("describe-timeout-bounds-retry", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		getCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			getCalls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalException", "Message": esaOriginProtectionContractTransientMessage})
		}))
		svc := EsaServiceV2{client}
		start := time.Now()
		if _, err := svc.DescribeEsaOriginProtectionWithTimeout(context.Background(), "123", 120*time.Millisecond); err == nil || !strings.Contains(err.Error(), "InternalException") {
			t.Fatalf("error = %v, want timeout-bounded describe retaining the last API error", err)
		}
		if getCalls < 2 {
			t.Fatalf("get calls = %d, want retries before timeout", getCalls)
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("describe exceeded timeout bound: %v", elapsed)
		}
	})

	t.Run("describe-non-positive-timeout-skips-request", func(t *testing.T) {
		getCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			getCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(getResponse)
		}))
		svc := EsaServiceV2{client}
		if _, err := svc.DescribeEsaOriginProtectionWithTimeout(context.Background(), "123", 0); err == nil || getCalls != 0 {
			t.Fatalf("err=%v get=%d, want non-positive timeout to fail without a request", err, getCalls)
		}
	})

	t.Run("describe-legacy-signature", func(t *testing.T) {
		getCalls := 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			getCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(getResponse)
		}))
		svc := EsaServiceV2{client}
		object, err := svc.DescribeEsaOriginProtection("123")
		if err != nil || object["OriginConverge"] != "on" || getCalls != 1 {
			t.Fatalf("err=%v object=%v get=%d, want legacy Describe to issue one request", err, object, getCalls)
		}
	})
}

func TestUnitAliCloudESAOriginProtectionUpdateContext(t *testing.T) {
	t.Run("write-request-is-canceled-at-operation-deadline", func(t *testing.T) {
		started := make(chan struct{}, 4)
		canceled := make(chan struct{}, 1)
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			if r.Form.Get("Action") != "UpdateOriginProtection" {
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
				return
			}
			started <- struct{}{}
			select {
			case <-r.Context().Done():
				canceled <- struct{}{}
			case <-time.After(2 * time.Second):
			}
		}))
		policy := esaOriginProtectionUpdatePolicy
		policy.InitialBackoff = time.Millisecond
		policy.BackoffStep = time.Millisecond
		policy.MaxBackoff = time.Millisecond
		retryTimeout := func(timeout time.Duration) time.Duration { return timeout }
		request := map[string]interface{}{"SiteId": "123", "OriginConverge": "off", "AutoConfirmIPList": "on"}
		_, err := esaOriginProtectionRetryUpdate(context.Background(), 50*time.Millisecond, retryTimeout, policy, func(ctx context.Context) (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, "ESA", "2024-09-10", "UpdateOriginProtection", nil, request)
		})
		if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
			t.Fatalf("error = %v, want operation deadline", err)
		}
		if len(started) != 1 {
			t.Fatalf("Update attempts = %d, want one canceled attempt", len(started))
		}
		select {
		case <-canceled:
		case <-time.After(time.Second):
			t.Fatal("server request context was not canceled after the Update deadline")
		}
	})

	t.Run("unchanged-auto-preads-and-serializes-fresh-remote", func(t *testing.T) {
		getCalls, updateCalls := 0, 0
		var updateBody map[string]string
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetOriginProtection":
				getCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": "on", "SiteId": 123})
			case "UpdateOriginProtection":
				updateCalls++
				updateBody = map[string]string{
					"SiteId":            r.Form.Get("SiteId"),
					"AutoConfirmIPList": r.Form.Get("AutoConfirmIPList"),
					"OriginConverge":    r.Form.Get("OriginConverge"),
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
			default:
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "off"})
		d.SetId("123")
		if err := resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, client, nil, time.Second); err != nil {
			t.Fatal(err)
		}
		if getCalls != 2 || updateCalls != 1 {
			t.Fatalf("get=%d update=%d, want pre-read, Update and trailing Read", getCalls, updateCalls)
		}
		if updateBody["SiteId"] != "123" || updateBody["AutoConfirmIPList"] != "on" || updateBody["OriginConverge"] != "off" {
			t.Fatalf("update body = %#v, want fresh remote auto=on", updateBody)
		}
		if d.Get("auto_confirm_ip_list") != "on" || d.Get("origin_converge") != "off" {
			t.Fatalf("state auto=%q origin=%q, want trailing Read convergence", d.Get("auto_confirm_ip_list"), d.Get("origin_converge"))
		}
	})

	t.Run("auto-only-update-uses-fresh-origin-through-sdkv2", func(t *testing.T) {
		for _, testCase := range []struct {
			name          string
			priorOrigin   string
			priorAuto     string
			configAuto    string
			configOrigin  string
			remoteOrigin  string
			remoteAuto    string
			wantOrigin    string
			wantAuto      string
			wantErrString string
		}{
			{
				name: "stale-origin-off-is-not-sent", priorOrigin: "off", priorAuto: "on", configAuto: "off",
				remoteOrigin: "on", remoteAuto: "on", wantOrigin: "on", wantAuto: "off",
			},
			{
				name: "fresh-on-on-conflict-blocks-write", priorOrigin: "off", priorAuto: "off", configAuto: "on",
				remoteOrigin: "on", remoteAuto: "off", wantErrString: "auto_confirm_ip_list and origin_converge cannot both be on",
			},
			{
				name: "explicit-unchanged-auto-off-permits-origin-on", priorOrigin: "off", priorAuto: "off", configAuto: "off", configOrigin: "on",
				remoteOrigin: "off", remoteAuto: "on", wantOrigin: "on", wantAuto: "off",
			},
			{
				name: "explicit-unchanged-origin-off-permits-auto-off", priorOrigin: "off", priorAuto: "on", configAuto: "off", configOrigin: "off",
				remoteOrigin: "on", remoteAuto: "on", wantOrigin: "off", wantAuto: "off",
			},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				getCalls, updateCalls := 0, 0
				remoteOrigin, remoteAuto := testCase.remoteOrigin, testCase.remoteAuto
				var updateBody map[string]string
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse form: %v", err)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "GetOriginProtection":
						getCalls++
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": remoteOrigin, "AutoConfirmIPList": remoteAuto, "SiteId": 123})
					case "UpdateOriginProtection":
						updateCalls++
						updateBody = map[string]string{
							"SiteId":            r.Form.Get("SiteId"),
							"AutoConfirmIPList": r.Form.Get("AutoConfirmIPList"),
							"OriginConverge":    r.Form.Get("OriginConverge"),
						}
						remoteOrigin = updateBody["OriginConverge"]
						remoteAuto = updateBody["AutoConfirmIPList"]
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
					default:
						t.Errorf("unexpected action %q", r.Form.Get("Action"))
					}
				}))
				r := resourceAliCloudEsaOriginProtection()
				r.Update = func(d *schema.ResourceData, meta interface{}) error {
					return resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, meta, nil, time.Second)
				}
				state := &terraform.InstanceState{ID: "123", Attributes: map[string]string{
					"id": "123", "site_id": "123", "auto_confirm_ip_list": testCase.priorAuto, "origin_converge": testCase.priorOrigin,
				}}
				configMap := map[string]interface{}{"site_id": "123", "auto_confirm_ip_list": testCase.configAuto}
				if testCase.configOrigin != "" {
					configMap["origin_converge"] = testCase.configOrigin
				}
				config := terraform.NewResourceConfigRaw(configMap)
				diff, err := r.Diff(context.Background(), state, config, client)
				if err != nil {
					t.Fatal(err)
				}
				if diff == nil || diff.Empty() {
					t.Fatal("want an Update for the configured field changes")
				}
				rawConfig := map[string]cty.Value{
					"site_id":              cty.StringVal("123"),
					"auto_confirm_ip_list": cty.StringVal(testCase.configAuto),
					"origin_converge":      cty.NullVal(cty.String),
				}
				if testCase.configOrigin != "" {
					rawConfig["origin_converge"] = cty.StringVal(testCase.configOrigin)
				}
				diff.RawConfig = cty.ObjectVal(rawConfig)
				newState, diags := r.Apply(context.Background(), state, diff, client)
				if testCase.wantErrString != "" {
					diagnosticText := ""
					for _, diagnostic := range diags {
						diagnosticText += diagnostic.Summary + " " + diagnostic.Detail
					}
					if !diags.HasError() || !strings.Contains(diagnosticText, testCase.wantErrString) || getCalls != 1 || updateCalls != 0 {
						t.Fatalf("diagnostics=%v get=%d update=%d, want fresh final-value rejection without Update", diags, getCalls, updateCalls)
					}
					return
				}
				if diags.HasError() {
					t.Fatalf("Apply diagnostics: %v", diags)
				}
				if getCalls != 2 || updateCalls != 1 {
					t.Fatalf("get=%d update=%d, want pre-read, Update and trailing Read", getCalls, updateCalls)
				}
				if updateBody["SiteId"] != "123" || updateBody["OriginConverge"] != testCase.wantOrigin || updateBody["AutoConfirmIPList"] != testCase.wantAuto {
					t.Fatalf("update body = %#v, want origin=%q auto=%q", updateBody, testCase.wantOrigin, testCase.wantAuto)
				}
				if newState.Attributes["origin_converge"] != testCase.wantOrigin || newState.Attributes["auto_confirm_ip_list"] != testCase.wantAuto {
					t.Fatalf("state = %#v, want fresh origin preserved and explicit auto applied", newState.Attributes)
				}
				nextDiff, err := r.Diff(context.Background(), newState, config, client)
				if err != nil {
					t.Fatal(err)
				}
				if !nextDiff.Empty() {
					t.Fatalf("next diff = %#v, want convergence after auto-only Update", nextDiff)
				}
			})
		}
	})

	t.Run("sdkv2-update-with-auto-absent-preserves-fresh-remote-on", func(t *testing.T) {
		getCalls, updateCalls := 0, 0
		remoteAuto := "on"
		updateAuto := "not-called"
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetOriginProtection":
				getCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": remoteAuto, "SiteId": 123})
			case "UpdateOriginProtection":
				updateCalls++
				updateAuto = r.Form.Get("AutoConfirmIPList")
				if updateAuto == "" {
					remoteAuto = "off"
				} else {
					remoteAuto = updateAuto
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
			default:
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
			}
		}))
		r := resourceAliCloudEsaOriginProtection()
		r.Update = func(d *schema.ResourceData, meta interface{}) error {
			return resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, meta, nil, time.Second)
		}
		state := &terraform.InstanceState{ID: "123", Attributes: map[string]string{
			"id":                   "123",
			"site_id":              "123",
			"auto_confirm_ip_list": "off",
			"origin_converge":      "on",
		}}
		config := terraform.NewResourceConfigRaw(map[string]interface{}{"site_id": "123", "origin_converge": "off"})
		diff, err := r.Diff(context.Background(), state, config, client)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || diff.Empty() {
			t.Fatal("want an origin_converge Update with auto_confirm_ip_list absent from config")
		}
		diff.RawConfig = cty.ObjectVal(map[string]cty.Value{
			"site_id":              cty.StringVal("123"),
			"auto_confirm_ip_list": cty.NullVal(cty.String),
			"origin_converge":      cty.StringVal("off"),
		})
		newState, diags := r.Apply(context.Background(), state, diff, client)
		if diags.HasError() {
			t.Fatalf("Apply diagnostics: %v", diags)
		}
		if getCalls != 2 || updateCalls != 1 || updateAuto != "on" {
			t.Fatalf("get=%d update=%d auto=%q, want pre-read + serialized auto=on + trailing Read", getCalls, updateCalls, updateAuto)
		}
		if newState.Attributes["auto_confirm_ip_list"] != "on" || newState.Attributes["origin_converge"] != "off" {
			t.Fatalf("state = %#v, want remote auto=on retained with auto absent from config", newState.Attributes)
		}
		nextDiff, err := r.Diff(context.Background(), newState, config, client)
		if err != nil {
			t.Fatal(err)
		}
		if !nextDiff.Empty() {
			t.Fatalf("next diff = %#v, want no drift after preserved Optional+Computed value", nextDiff)
		}
	})

	t.Run("update-read-paths-clear-id-for-absent-protection", func(t *testing.T) {
		notExist := esaOriginProtectionSDKErr("OriginProtectionNotExist", "not configured", 400)
		for _, testCase := range []struct {
			name   string
			object map[string]interface{}
			err    error
			wantID string
		}{
			{name: "not-exist-error", err: notExist},
			{name: "off-snapshot", object: map[string]interface{}{"OriginProtection": "off"}},
			{name: "empty-snapshot", object: map[string]interface{}{}},
			{name: "nil-flag", object: map[string]interface{}{"OriginProtection": nil}},
			{name: "on-snapshot", object: map[string]interface{}{"OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123}, wantID: "123"},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
				d.SetId("123")
				err := esaOriginProtectionReadWithRPC(context.Background(), time.Second, func(timeout time.Duration) time.Duration { return timeout }, d, func(context.Context) (map[string]interface{}, error) {
					return testCase.object, testCase.err
				}, nil)
				if err != nil || d.Id() != testCase.wantID {
					t.Fatalf("err=%v id=%q, want id %q", err, d.Id(), testCase.wantID)
				}
			})
		}
	})

	t.Run("main-and-update-reads-share-absence-semantics", func(t *testing.T) {
		for _, testCase := range []struct {
			name   string
			object map[string]interface{}
			code   string
			wantID string
		}{
			{name: "not-exist-error", code: "OriginProtectionNotExist"},
			{name: "off-snapshot", object: map[string]interface{}{"OriginProtection": "off"}},
			{name: "empty-snapshot", object: map[string]interface{}{}},
			{name: "nil-flag", object: map[string]interface{}{"OriginProtection": nil}},
			{name: "on-snapshot", object: map[string]interface{}{"OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123}, wantID: "123"},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					if testCase.code != "" {
						w.WriteHeader(http.StatusBadRequest)
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": testCase.code, "Message": "not configured"})
						return
					}
					_ = json.NewEncoder(w).Encode(testCase.object)
				}))
				mainData := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
				mainData.SetId("123")
				mainErr := resourceAliCloudEsaOriginProtectionRead(mainData, client)

				updateData := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
				updateData.SetId("123")
				var readErr error
				if testCase.code != "" {
					readErr = esaOriginProtectionSDKErr(testCase.code, "not configured", 400)
				}
				updateErr := esaOriginProtectionReadWithRPC(context.Background(), time.Second, func(timeout time.Duration) time.Duration { return timeout }, updateData, func(context.Context) (map[string]interface{}, error) {
					return testCase.object, readErr
				}, nil)

				if mainErr != nil || updateErr != nil || mainData.Id() != testCase.wantID || updateData.Id() != testCase.wantID {
					t.Fatalf("main err=%v id=%q; update err=%v id=%q; want id %q for both", mainErr, mainData.Id(), updateErr, updateData.Id(), testCase.wantID)
				}
			})
		}
	})

	t.Run("update-pre-read-not-exist-clears-id-without-write", func(t *testing.T) {
		getCalls, updateCalls := 0, 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetOriginProtection":
				getCalls++
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "OriginProtectionNotExist", "Message": "not configured"})
			case "UpdateOriginProtection":
				updateCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "off"})
		d.SetId("123")
		err := resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, client, nil, time.Second)
		if err != nil || d.Id() != "" || getCalls != 1 || updateCalls != 0 {
			t.Fatalf("err=%v id=%q get=%d update=%d, want absent state removal without Update", err, d.Id(), getCalls, updateCalls)
		}
	})

	t.Run("auto-update-write-not-exist-clears-id", func(t *testing.T) {
		getCalls, updateCalls := 0, 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetOriginProtection":
				getCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123})
			case "UpdateOriginProtection":
				updateCalls++
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "OriginProtectionNotExist", "Message": "not configured"})
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "auto_confirm_ip_list": "on", "origin_converge": "off"})
		d.SetId("123")
		err := resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, client, nil, time.Second)
		if err != nil || d.Id() != "" || getCalls != 1 || updateCalls != 1 {
			t.Fatalf("err=%v id=%q get=%d update=%d, want pre-read followed by absent write convergence without trailing Read", err, d.Id(), getCalls, updateCalls)
		}
	})

	t.Run("update-pre-read-terminal-codes-fail-fast", func(t *testing.T) {
		for _, code := range []string{"ArgQuotaCheckFailed", "FunctionQuotaCheckFailed", "InvalidParameter", "FunctionConflict"} {
			t.Run(code, func(t *testing.T) {
				getCalls, updateCalls := 0, 0
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse form: %v", err)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if r.Form.Get("Action") == "UpdateOriginProtection" {
						updateCalls++
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
						return
					}
					getCalls++
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": "invalid parameter configuration"})
				}))
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "off"})
				d.SetId("123")
				err := resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, client, nil, time.Second)
				if err == nil || !strings.Contains(err.Error(), code) || getCalls != 1 || updateCalls != 0 {
					t.Fatalf("err=%v get=%d update=%d, want terminal pre-read error without retry or Update", err, getCalls, updateCalls)
				}
			})
		}
	})

	t.Run("trailing-read-retries-contract-transient-codes-by-exact-match", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		for _, testCase := range []struct {
			name      string
			code      string
			message   string
			wantRetry bool
		}{
			{name: "InternalException/contract-message", code: "InternalException", message: esaOriginProtectionContractTransientMessage, wantRetry: true},
			{name: "InternalException/non-contract-message", code: "InternalException", message: "Invalid request context."},
			{name: "FunctionArgError/terminal", code: "FunctionArgError", message: "Function parameter check failed."},
			{name: "InvalidParameter.Configs/terminal", code: "InvalidParameter.Configs", message: "Invalid parameter configuration."},
			{name: "ArgQuotaCheckFailed/terminal", code: "ArgQuotaCheckFailed", message: "quota"},
			{name: "FunctionQuotaCheckFailed/terminal", code: "FunctionQuotaCheckFailed", message: "quota"},
			{name: "InvalidParameter/prefix-terminal", code: "InvalidParameter", message: "bad parameter"},
			{name: "ConfigConflicts/terminal", code: "ConfigConflicts", message: "duplicate"},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				getCalls, updateCalls := 0, 0
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse form: %v", err)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "GetOriginProtection":
						getCalls++
						if getCalls == 2 {
							w.WriteHeader(http.StatusBadRequest)
							_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": testCase.code, "Message": testCase.message})
							return
						}
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": "off", "SiteId": 123})
					case "UpdateOriginProtection":
						updateCalls++
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
					}
				}))
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "off"})
				d.SetId("123")
				err := resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, client, nil, 5*time.Second)
				wantGets := 2
				if testCase.wantRetry {
					wantGets = 3
					if err != nil {
						t.Fatal(err)
					}
				} else if err == nil || !strings.Contains(err.Error(), testCase.code) {
					t.Fatalf("err=%v, want terminal %s after the first trailing Read", err, testCase.code)
				}
				if getCalls != wantGets || updateCalls != 1 {
					t.Fatalf("get=%d update=%d, want %d Gets and one Update", getCalls, updateCalls, wantGets)
				}
			})
		}
	})

	t.Run("slow-write-and-read-share-one-total-deadline", func(t *testing.T) {
		getCalls, updateCalls := 0, 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetOriginProtection":
				getCalls++
				if getCalls > 1 {
					<-r.Context().Done()
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "pre-read", "OriginProtection": "on", "OriginConverge": "off", "AutoConfirmIPList": "on", "SiteId": 123})
			case "UpdateOriginProtection":
				updateCalls++
				select {
				case <-time.After(time.Second):
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
				case <-r.Context().Done():
				}
			default:
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "off"})
		d.SetId("123")
		started := time.Now()
		err := resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, client, nil, 2*time.Second)
		elapsed := time.Since(started)
		if err == nil {
			t.Fatal("want the shared operation deadline to stop the trailing Read")
		}
		if getCalls != 2 || updateCalls != 1 {
			t.Fatalf("get=%d update=%d, want no retries or extra requests after expiry", getCalls, updateCalls)
		}
		if elapsed >= 2500*time.Millisecond {
			t.Fatalf("Update and trailing Read took %v, want one 2s operation budget rather than independent budgets", elapsed)
		}
	})

	t.Run("deadline-exhaustion-retains-last-api-error", func(t *testing.T) {
		esaOriginProtectionFastRetryBackoff(t)
		getCalls, updateCalls := 0, 0
		client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.Form.Get("Action") {
			case "GetOriginProtection":
				getCalls++
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "on", "AutoConfirmIPList": "off", "SiteId": 123})
			case "UpdateOriginProtection":
				updateCalls++
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalException", "Message": esaOriginProtectionContractTransientMessage})
			default:
				t.Errorf("unexpected action %q", r.Form.Get("Action"))
			}
		}))
		d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "off"})
		d.SetId("123")
		start := time.Now()
		err := resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, client, nil, 120*time.Millisecond)
		if err == nil || !strings.Contains(err.Error(), "InternalException") {
			t.Fatalf("error = %v, want deadline error retaining the last API error", err)
		}
		if getCalls != 1 || updateCalls < 2 {
			t.Fatalf("get=%d update=%d, want one pre-read and retries before deadline", getCalls, updateCalls)
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("update retry exceeded deadline bound: %v", elapsed)
		}
	})
}

var esaOriginProtectionCoreType = tftypes.Object{AttributeTypes: map[string]tftypes.Type{
	"id":                   tftypes.String,
	"site_id":              tftypes.String,
	"auto_confirm_ip_list": tftypes.String,
	"origin_converge":      tftypes.String,
	"timeouts": tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"create": tftypes.String,
		"read":   tftypes.String,
		"update": tftypes.String,
		"delete": tftypes.String,
	}},
}}

func esaOriginProtectionCoreObject(t *testing.T, attributes map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(esaOriginProtectionCoreType.AttributeTypes))
	for name, attributeType := range esaOriginProtectionCoreType.AttributeTypes {
		if value, ok := attributes[name]; ok {
			values[name] = value
		} else {
			values[name] = tftypes.NewValue(attributeType, nil)
		}
	}
	return tftypes.NewValue(esaOriginProtectionCoreType, values)
}

func esaOriginProtectionCoreDynamic(t *testing.T, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(esaOriginProtectionCoreType, value)
	if err != nil {
		t.Fatal(err)
	}
	return &dynamic
}

func esaOriginProtectionCoreNull(t *testing.T) *tfprotov5.DynamicValue {
	t.Helper()
	return esaOriginProtectionCoreDynamic(t, tftypes.NewValue(esaOriginProtectionCoreType, nil))
}

func esaOriginProtectionCoreAttributes(t *testing.T, value *tfprotov5.DynamicValue) map[string]tftypes.Value {
	t.Helper()
	if value == nil {
		t.Fatal("missing dynamic value")
	}
	decoded, err := value.Unmarshal(esaOriginProtectionCoreType)
	if err != nil {
		t.Fatal(err)
	}
	attributes := map[string]tftypes.Value{}
	if err := decoded.As(&attributes); err != nil {
		t.Fatal(err)
	}
	return attributes
}

func esaOriginProtectionCoreString(t *testing.T, value tftypes.Value) string {
	t.Helper()
	if value.IsNull() {
		return ""
	}
	var result string
	if err := value.As(&result); err != nil {
		t.Fatal(err)
	}
	return result
}

func esaOriginProtectionCoreNoErrors(t *testing.T, action string, diagnostics []*tfprotov5.Diagnostic) {
	t.Helper()
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("%s: %s %s", action, diagnostic.Summary, diagnostic.Detail)
		}
	}
}

func TestUnitAliCloudESAOriginProtectionCoreLateCreate(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		configured bool
	}{
		{name: "omitted-optional-fields"},
		{name: "explicit-optional-fields", configured: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var actions []string
			remoteProtection, remoteConverge, remoteAutoConfirm := "off", "off", "on"
			client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse form: %v", err)
					return
				}
				action := r.Form.Get("Action")
				actions = append(actions, action)
				w.Header().Set("Content-Type", "application/json")
				switch action {
				case "GetOriginProtection":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": remoteProtection, "OriginConverge": remoteConverge, "AutoConfirmIPList": remoteAutoConfirm, "SiteId": 123})
				case "CreateOriginProtection":
					select {
					case <-time.After(80 * time.Millisecond):
					case <-r.Context().Done():
						return
					}
					remoteProtection = "on"
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "create", "OriginProtection": remoteProtection})
				case "UpdateOriginProtection":
					if values, ok := r.Form["OriginConverge"]; ok && len(values) > 0 {
						remoteConverge = values[0]
					}
					if values, ok := r.Form["AutoConfirmIPList"]; ok && len(values) > 0 {
						remoteAutoConfirm = values[0]
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
				default:
					t.Errorf("unexpected action %q", action)
				}
			}))
			provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
				"alicloud_esa_origin_protection": resourceAliCloudEsaOriginProtection(),
			}}
			provider.SetMeta(client)
			server := provider.GRPCProvider()
			attributes := map[string]tftypes.Value{
				"site_id": tftypes.NewValue(tftypes.String, "123"),
				"timeouts": tftypes.NewValue(esaOriginProtectionCoreType.AttributeTypes["timeouts"], map[string]tftypes.Value{
					"create": tftypes.NewValue(tftypes.String, "30ms"),
					"read":   tftypes.NewValue(tftypes.String, nil),
					"update": tftypes.NewValue(tftypes.String, nil),
					"delete": tftypes.NewValue(tftypes.String, nil),
				}),
			}
			if testCase.configured {
				attributes["auto_confirm_ip_list"] = tftypes.NewValue(tftypes.String, "on")
				attributes["origin_converge"] = tftypes.NewValue(tftypes.String, "off")
			}
			config := esaOriginProtectionCoreDynamic(t, esaOriginProtectionCoreObject(t, attributes))
			ctx := context.Background()
			createPlan, err := server.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
				TypeName: "alicloud_esa_origin_protection", PriorState: esaOriginProtectionCoreNull(t), ProposedNewState: config, Config: config,
			})
			if err != nil {
				t.Fatal(err)
			}
			esaOriginProtectionCoreNoErrors(t, "create plan", createPlan.Diagnostics)
			created, err := server.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
				TypeName: "alicloud_esa_origin_protection", PriorState: esaOriginProtectionCoreNull(t), PlannedState: createPlan.PlannedState, Config: config, PlannedPrivate: createPlan.PlannedPrivate, PlannedIdentity: createPlan.PlannedIdentity,
			})
			if err != nil {
				t.Fatal(err)
			}
			esaOriginProtectionCoreNoErrors(t, "create apply", created.Diagnostics)
			createdAttributes := esaOriginProtectionCoreAttributes(t, created.NewState)
			if got := esaOriginProtectionCoreString(t, createdAttributes["id"]); got != "123" {
				t.Fatalf("created id = %q, want 123", got)
			}
			refreshed, err := server.ReadResource(ctx, &tfprotov5.ReadResourceRequest{
				TypeName: "alicloud_esa_origin_protection", CurrentState: created.NewState, Private: created.Private, CurrentIdentity: created.NewIdentity,
			})
			if err != nil {
				t.Fatal(err)
			}
			esaOriginProtectionCoreNoErrors(t, "refresh", refreshed.Diagnostics)
			refreshedAttributes := esaOriginProtectionCoreAttributes(t, refreshed.NewState)
			if got := esaOriginProtectionCoreString(t, refreshedAttributes["auto_confirm_ip_list"]); got != "on" {
				t.Fatalf("refreshed auto_confirm_ip_list = %q, want on", got)
			}
			if got := esaOriginProtectionCoreString(t, refreshedAttributes["origin_converge"]); got != "off" {
				t.Fatalf("refreshed origin_converge = %q, want off", got)
			}
			nextPlan, err := server.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
				TypeName: "alicloud_esa_origin_protection", PriorState: refreshed.NewState, ProposedNewState: config, Config: config, PriorPrivate: refreshed.Private, PriorIdentity: refreshed.NewIdentity,
			})
			if err != nil {
				t.Fatal(err)
			}
			esaOriginProtectionCoreNoErrors(t, "next plan", nextPlan.Diagnostics)
			if len(nextPlan.RequiresReplace) != 0 {
				t.Fatalf("next plan requires replacement: %v", nextPlan.RequiresReplace)
			}
			if !bytes.Equal(nextPlan.PlannedState.MsgPack, refreshed.NewState.MsgPack) {
				t.Fatal("next plan is not empty after refresh")
			}
			wantActions := []string{"GetOriginProtection", "CreateOriginProtection", "GetOriginProtection", "GetOriginProtection"}
			if testCase.configured {
				wantActions = []string{"GetOriginProtection", "CreateOriginProtection", "UpdateOriginProtection", "GetOriginProtection", "GetOriginProtection"}
			}
			if len(actions) != len(wantActions) {
				t.Fatalf("actions = %v, want %v", actions, wantActions)
			}
			for i := range wantActions {
				if actions[i] != wantActions[i] {
					t.Fatalf("actions = %v, want %v", actions, wantActions)
				}
			}
		})
	}
}

func TestUnitAliCloudESAOriginProtectionCoreReadTimeout(t *testing.T) {
	esaOriginProtectionFastRetryBackoff(t)

	const configuredReadTimeout = 250 * time.Millisecond
	var mu sync.Mutex
	remoteProtection, remoteConverge, remoteAutoConfirm := "off", "off", "on"
	readFailing := false
	getCalls := 0
	client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
			return
		}
		action := r.Form.Get("Action")
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()
		switch action {
		case "GetOriginProtection":
			getCalls++
			if readFailing {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "InternalException", "Message": esaOriginProtectionContractTransientMessage})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": remoteProtection, "OriginConverge": remoteConverge, "AutoConfirmIPList": remoteAutoConfirm, "SiteId": 123})
		case "CreateOriginProtection":
			remoteProtection = "on"
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "create", "OriginProtection": remoteProtection})
		case "UpdateOriginProtection":
			if values, ok := r.Form["OriginConverge"]; ok && len(values) > 0 {
				remoteConverge = values[0]
			}
			if values, ok := r.Form["AutoConfirmIPList"]; ok && len(values) > 0 {
				remoteAutoConfirm = values[0]
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
		default:
			t.Errorf("unexpected action %q", action)
		}
	}))
	provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{
		"alicloud_esa_origin_protection": resourceAliCloudEsaOriginProtection(),
	}}
	provider.SetMeta(client)
	server := provider.GRPCProvider()
	attributes := map[string]tftypes.Value{
		"site_id": tftypes.NewValue(tftypes.String, "123"),
		"timeouts": tftypes.NewValue(esaOriginProtectionCoreType.AttributeTypes["timeouts"], map[string]tftypes.Value{
			"create": tftypes.NewValue(tftypes.String, "10s"),
			"read":   tftypes.NewValue(tftypes.String, configuredReadTimeout.String()),
			"update": tftypes.NewValue(tftypes.String, nil),
			"delete": tftypes.NewValue(tftypes.String, nil),
		}),
	}
	config := esaOriginProtectionCoreDynamic(t, esaOriginProtectionCoreObject(t, attributes))
	ctx := context.Background()
	createPlan, err := server.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
		TypeName: "alicloud_esa_origin_protection", PriorState: esaOriginProtectionCoreNull(t), ProposedNewState: config, Config: config,
	})
	if err != nil {
		t.Fatal(err)
	}
	esaOriginProtectionCoreNoErrors(t, "create plan", createPlan.Diagnostics)
	created, err := server.ApplyResourceChange(ctx, &tfprotov5.ApplyResourceChangeRequest{
		TypeName: "alicloud_esa_origin_protection", PriorState: esaOriginProtectionCoreNull(t), PlannedState: createPlan.PlannedState, Config: config, PlannedPrivate: createPlan.PlannedPrivate, PlannedIdentity: createPlan.PlannedIdentity,
	})
	if err != nil {
		t.Fatal(err)
	}
	esaOriginProtectionCoreNoErrors(t, "create apply", created.Diagnostics)
	createdAttributes := esaOriginProtectionCoreAttributes(t, created.NewState)
	if got := esaOriginProtectionCoreString(t, createdAttributes["id"]); got != "123" {
		t.Fatalf("created id = %q, want 123", got)
	}

	mu.Lock()
	readFailing = true
	getCalls = 0
	mu.Unlock()

	start := time.Now()
	type readOutcome struct {
		resp *tfprotov5.ReadResourceResponse
		err  error
	}
	refreshedCh := make(chan readOutcome, 1)
	go func() {
		refreshed, err := server.ReadResource(ctx, &tfprotov5.ReadResourceRequest{
			TypeName: "alicloud_esa_origin_protection", CurrentState: created.NewState, Private: created.Private, CurrentIdentity: created.NewIdentity,
		})
		refreshedCh <- readOutcome{resp: refreshed, err: err}
	}()
	var refreshed *tfprotov5.ReadResourceResponse
	select {
	case outcome := <-refreshedCh:
		if outcome.err != nil {
			t.Fatal(outcome.err)
		}
		refreshed = outcome.resp
	case <-time.After(configuredReadTimeout + 2*time.Second):
		t.Fatalf("refresh did not stop within the configured read timeout %v; it fell back to the SDK read default", configuredReadTimeout)
	}
	elapsed := time.Since(start)
	var diagnosticText []string
	for _, diagnostic := range refreshed.Diagnostics {
		if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
			diagnosticText = append(diagnosticText, diagnostic.Summary+" "+diagnostic.Detail)
		}
	}
	out := strings.Join(diagnosticText, "\n")
	if len(diagnosticText) == 0 || !strings.Contains(out, "InternalException") {
		t.Fatalf("refresh diagnostics = %q, want the deadline error retaining the last API error", out)
	}
	if !strings.Contains(out, "context deadline exceeded") {
		t.Fatalf("refresh diagnostics = %q, want the configured read timeout deadline", out)
	}
	if elapsed < configuredReadTimeout {
		t.Fatalf("refresh returned after %v, before the configured read timeout %v", elapsed, configuredReadTimeout)
	}
	mu.Lock()
	observedGets := getCalls
	mu.Unlock()
	if observedGets < 2 {
		t.Fatalf("refresh get calls = %d, want retries bounded by the configured read timeout", observedGets)
	}
}

func TestUnitAliCloudESAOriginProtectionWriteParameterCodes(t *testing.T) {
	esaOriginProtectionFastRetryBackoff(t)

	writes := []struct {
		name        string
		code        string
		message     string
		wantCalls   int
		wantSuccess bool
	}{
		{name: "functionArgError-terminal", code: "FunctionArgError", message: "Failed to check the configured function parameters.", wantCalls: 1},
		{name: "invalidParameterConfigs-terminal", code: "InvalidParameter.Configs", message: "Invalid parameter configurations.", wantCalls: 1},
		{name: "internalException-non-contract-terminal", code: "InternalException", message: "Invalid request context.", wantCalls: 1},
		{name: "internalException-contract-retries", code: "InternalException", message: esaOriginProtectionContractTransientMessage, wantCalls: 2, wantSuccess: true},
	}

	t.Run("create", func(t *testing.T) {
		for _, testCase := range writes {
			t.Run(testCase.name, func(t *testing.T) {
				createCalls := 0
				remoteProtection := "off"
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse form: %v", err)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "GetOriginProtection":
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": remoteProtection, "OriginConverge": "off", "AutoConfirmIPList": "on", "SiteId": 123})
					case "CreateOriginProtection":
						createCalls++
						if !testCase.wantSuccess || createCalls < testCase.wantCalls {
							w.WriteHeader(http.StatusBadRequest)
							_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": testCase.code, "Message": testCase.message})
							return
						}
						remoteProtection = "on"
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "create", "OriginProtection": remoteProtection})
					case "UpdateOriginProtection":
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
					default:
						t.Errorf("unexpected action %q", r.Form.Get("Action"))
					}
				}))
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123"})
				d.MarkNewResource()
				err := resourceAliCloudEsaOriginProtectionCreate(d, client)
				if testCase.wantSuccess {
					if err != nil || createCalls != testCase.wantCalls || d.Id() != "123" {
						t.Fatalf("err=%v create=%d id=%q, want retry to success after one contract transient rejection", err, createCalls, d.Id())
					}
					return
				}
				if err == nil || createCalls != testCase.wantCalls || !strings.Contains(err.Error(), testCase.code) || d.Id() != "" {
					t.Fatalf("err=%v create=%d id=%q, want %s fail after one request preserving the error", err, createCalls, d.Id(), testCase.code)
				}
			})
		}
	})

	t.Run("update", func(t *testing.T) {
		for _, testCase := range writes {
			t.Run(testCase.name, func(t *testing.T) {
				updateCalls := 0
				client := newEsaOriginProtectionRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if err := r.ParseForm(); err != nil {
						t.Errorf("parse form: %v", err)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					switch r.Form.Get("Action") {
					case "GetOriginProtection":
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "get", "OriginProtection": "on", "OriginConverge": "on", "AutoConfirmIPList": "off", "SiteId": 123})
					case "UpdateOriginProtection":
						updateCalls++
						if !testCase.wantSuccess || updateCalls < testCase.wantCalls {
							w.WriteHeader(http.StatusBadRequest)
							_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": testCase.code, "Message": testCase.message})
							return
						}
						_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "update"})
					default:
						t.Errorf("unexpected action %q", r.Form.Get("Action"))
					}
				}))
				d := schema.TestResourceDataRaw(t, resourceAliCloudEsaOriginProtection().Schema, map[string]interface{}{"site_id": "123", "origin_converge": "off"})
				d.SetId("123")
				err := resourceAliCloudEsaOriginProtectionUpdateWithAutoConfirm(context.Background(), d, client, nil, 5*time.Second)
				if testCase.wantSuccess {
					if err != nil || updateCalls != testCase.wantCalls {
						t.Fatalf("err=%v update=%d, want retry to success after one contract transient rejection", err, updateCalls)
					}
					return
				}
				if err == nil || updateCalls != testCase.wantCalls || !strings.Contains(err.Error(), testCase.code) {
					t.Fatalf("err=%v update=%d, want %s fail after one request preserving the error", err, updateCalls, testCase.code)
				}
			})
		}
	})
}
