package esa

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestUnitErrorPagesRedirectRuleNotExist pins the not-found tolerance shared by the
// Delete call site and DescribeErrorPagesRedirectRule: the generic codes plus the codes
// the DeleteErrorPagesRedirectRule contract declares for a missing config (404
// ConfigNotFound, 400 InvalidConfigId) and the parent-site absence codes the rest of
// the ESA package tolerates when a site is deleted out-of-band (a rule cannot outlive
// its site). Other structured codes, unstructured errors and nil must stay
// non-tolerated so real failures still surface.
func TestUnitErrorPagesRedirectRuleNotExist(t *testing.T) {
	teaSDKError := func(code, message string) error {
		return &tea.SDKError{
			Code:    tea.String(code),
			Message: tea.String(message),
		}
	}
	cases := map[string]struct {
		err  error
		want bool
	}{
		"nil":                          {err: nil, want: false},
		"nilCode":                      {err: &tea.SDKError{Message: tea.String("The specified configid does not exist.")}, want: false},
		"genericTyped":                 {err: teaSDKError("ResourceNotFound", "The resource not exist."), want: true},
		"genericWithResourceSuffix":    {err: teaSDKError("ResourceNotFound.ErrorPagesRedirectRule", "The resource not exist."), want: true},
		"delete404ConfigNotFound":      {err: teaSDKError("ConfigNotFound", "The specified configid does not exist."), want: true},
		"delete400InvalidConfigId":     {err: teaSDKError("InvalidConfigId", "The input configuration ID: ConfigId it does not exist."), want: true},
		"parentSiteNotFound":           {err: teaSDKError("SiteNotFound", "site not found"), want: true},
		"parentSiteNotFoundNotFound":   {err: teaSDKError("SiteNotFound.NotFound", "site not found"), want: true},
		"parentSiteLegacyCode32":       {err: teaSDKError("32", "site not found"), want: true},
		"parentSiteLegacyCode101":      {err: teaSDKError("101", "site not found"), want: true},
		"wrappedParentSiteNotFound":    {err: fmt.Errorf("deleting rule: %w", teaSDKError("SiteNotFound", "site not found")), want: true},
		"wrappedDelete404":             {err: fmt.Errorf("deleting rule: %w", teaSDKError("ConfigNotFound", "The specified configid does not exist.")), want: true},
		"complexWrappedDelete400":      {err: errs.WrapError(teaSDKError("InvalidConfigId", "The input configuration ID: ConfigId it does not exist.")), want: true},
		"getDeclaredInternalException": {err: teaSDKError("InternalException", "server error"), want: false},
		"otherStructuredCode":          {err: teaSDKError("OperationConflict", "conflict"), want: false},
		"messageOnlyNotFound":          {err: teaSDKError("", "The specified configid does not exist."), want: false},
		"plainError":                   {err: fmt.Errorf("ConfigNotFound"), want: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := errorPagesRedirectRuleNotExist(c.err); got != c.want {
				t.Fatalf("errorPagesRedirectRuleNotExist() = %v, want %v", got, c.want)
			}
		})
	}
}

// TestUnitErrorPagesRedirectRuleRetryableDomain pins the product-specific retry
// classifier: only the conflict/status/busy codes every v1 ESA call site retries
// (TooManyRequests/LockFailed/*.ServiceBusy plus gap#5's OperationConflict,
// LastTokenProcessing, IncorrectStatus, SystemBusy and the DependencyViolation
// prefix family) are domain-retryable, together with InternalException — the
// only 4xx-family code the ErrorPagesRedirectRule error table declares for
// Get/Delete, whose code-table text ("调用服务失败，请稍后重试") is the
// call-failed-retry-later transient form the v1 esa family already retries.
// Generic transients (throttling, 5xx, transport) are owned by
// helper.ClassifyRetryError and the shared budgets, so they must stay out of
// the domain function; unstructured errors and unknown structured codes stay
// fatal.
func TestUnitErrorPagesRedirectRuleRetryableDomain(t *testing.T) {
	teaSDKError := func(code, message string) error {
		return &tea.SDKError{
			Code:    tea.String(code),
			Message: tea.String(message),
		}
	}
	cases := map[string]struct {
		err  error
		want bool
	}{
		"nil":                 {err: nil, want: false},
		"internalException":   {err: teaSDKError("InternalException", "server error"), want: true},
		"otherStructuredCode": {err: teaSDKError("UnknownCode", "mismatch"), want: false},
		"plainError":          {err: fmt.Errorf("some failure"), want: false},
		"nilCodeOrMessage":    {err: &tea.SDKError{Message: tea.String("mismatch")}, want: false},

		"siteServiceBusy":   {err: teaSDKError("Site.ServiceBusy", "site busy"), want: true},
		"recordServiceBusy": {err: teaSDKError("Record.ServiceBusy", "record busy"), want: true},
		"tooManyRequests":   {err: teaSDKError("TooManyRequests", "throttled"), want: true},
		"lockFailed":        {err: teaSDKError("LockFailed", "locked"), want: true},

		"dependencyViolation": {err: teaSDKError("DependencyViolation.HaVip", "deps"), want: true},
		"lastTokenProcessing": {err: teaSDKError("LastTokenProcessing", "processing"), want: true},
		"incorrectStatus":     {err: teaSDKError("IncorrectStatus", "status"), want: true},
		"systemBusy":          {err: teaSDKError("SystemBusy", "busy"), want: true},

		// Generic classes owned by helper.ClassifyRetryError, not this domain.
		"serviceUnavailable": {err: teaSDKError("ServiceUnavailable", "unavailable"), want: false},
		"throttling":         {err: teaSDKError("Throttling", "throttled"), want: false},
		"messageCode5xx":     {err: teaSDKError("SomeCode", "code: 500, boom"), want: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := errorPagesRedirectRuleRetryableDomain(c.err); got != c.want {
				t.Fatalf("errorPagesRedirectRuleRetryableDomain() = %v, want %v", got, c.want)
			}
		})
	}
}

// TestUnitErrorPagesRedirectRuleRetryClassification pins the delegation to the shared
// classifier: the generic transients the old local needRetry matched (throttling,
// ServiceUnavailable/5xx message, "Post https://" transport, Client.Timeout) are still
// retryable classes through helper.ClassifyRetryError with this domain function as the
// extra hook, the domain codes land in the custom class, and the v1
// "code: 500, 您已开通过" answer stays non-retryable.
func TestUnitErrorPagesRedirectRuleRetryClassification(t *testing.T) {
	teaSDKError := func(code, message string) error {
		return &tea.SDKError{
			Code:    tea.String(code),
			Message: tea.String(message),
		}
	}
	cases := map[string]struct {
		err  error
		want helper.RetryErrorClass
	}{
		"throttling":              {err: teaSDKError("Throttling", "throttled"), want: helper.RetryClassThrottling},
		"rejectedThrottling":      {err: teaSDKError("Rejected.Throttling", "throttled"), want: helper.RetryClassThrottling},
		"serviceUnavailable":      {err: teaSDKError("ServiceUnavailable", "unavailable"), want: helper.RetryClassTransientInfra},
		"messageCode5xx":          {err: teaSDKError("SomeCode", "code: 500, boom"), want: helper.RetryClassServer5xx},
		"messageClientTimeout":    {err: teaSDKError("SomeCode", "Client.Timeout"), want: helper.RetryClassTransientInfra},
		"postPrefixOnPlainString": {err: fmt.Errorf("Post https://esa.example.com: timeout"), want: helper.RetryClassTransientInfra},

		"domainTooManyRequests": {err: teaSDKError("TooManyRequests", "throttled"), want: helper.RetryClassCustom},
		"domainLockFailed":      {err: teaSDKError("LockFailed", "locked"), want: helper.RetryClassCustom},
		"internalException":     {err: teaSDKError("InternalException", "server error"), want: helper.RetryClassCustom},

		"nonRetryableOpenClause": {err: teaSDKError("SomeCode", "code: 500, 您已开通过"), want: helper.RetryClassNonRetryable},
		"plainError":             {err: fmt.Errorf("some failure"), want: helper.RetryClassNonRetryable},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(c.err, errorPagesRedirectRuleRetryableDomain); got != c.want {
				t.Fatalf("ClassifyRetryError() = %v, want %v", got, c.want)
			}
		})
	}
}

// TestUnitErrorPagesRedirectRuleSelectReadObject pins the identity-mismatch guard
// of the Get read path: a non-empty response that carries no rule matching the
// requested identity must surface as an error (258767439), while an empty response
// stays a clean "gone" and a matching row returns the row unchanged.
func TestUnitErrorPagesRedirectRuleSelectReadObject(t *testing.T) {
	identities := []fwReadIdentity{{Path: "ConfigId", Value: "123"}}
	otherRow := map[string]interface{}{"ConfigId": "456", "Rule": "other"}
	matchRow := map[string]interface{}{"ConfigId": "123", "Rule": "match"}

	if response, err := errorPagesRedirectRuleSelectReadObject(nil, identities); response != nil || err != nil {
		t.Fatalf("raw nil: got (%v, %v), want (nil, nil)", response, err)
	}
	if _, err := errorPagesRedirectRuleSelectReadObject([]interface{}{otherRow}, identities); err == nil {
		t.Fatal("list with no matching row: got nil error, want identity mismatch error")
	}
	if _, err := errorPagesRedirectRuleSelectReadObject(otherRow, identities); err == nil {
		t.Fatal("single object with a different identity: got nil error, want identity mismatch error")
	}
	response, err := errorPagesRedirectRuleSelectReadObject([]interface{}{otherRow, matchRow}, identities)
	if err != nil {
		t.Fatalf("list with one matching row: unexpected error %v", err)
	}
	if response["Rule"] != "match" {
		t.Fatalf("matching row: got Rule %v, want match", response["Rule"])
	}
}

// TestUnitErrorPagesRedirectRuleExactString pins the exact-decimal rendering of
// response scalars: the RpcPostWithContext decode path yields float64 numbers,
// and the composite id <site_id>:<config_id> must never carry scientific
// notation ("5.33219931910144e+14"), whether composed after Create or matched
// in the Get identity guard.
func TestUnitErrorPagesRedirectRuleExactString(t *testing.T) {
	cases := map[string]struct {
		value interface{}
		want  string
	}{
		"string":         {value: "533219931910144", want: "533219931910144"},
		"int":            {value: 533219931910144, want: "533219931910144"},
		"int64":          {value: int64(533219931910144), want: "533219931910144"},
		"integralFloat":  {value: float64(533219931910144), want: "533219931910144"},
		"jsonNumber":     {value: json.Number("533219931910144"), want: "533219931910144"},
		"fractional":     {value: float64(1.5), want: "1.5"},
		"negativeInt":    {value: -42, want: "-42"},
		"boolFallback":   {value: true, want: "true"},
		"fallbackStruct": {value: []string{"a"}, want: "[a]"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := fwExactString(c.value); got != c.want {
				t.Fatalf("fwExactString(%v) = %q, want %q", c.value, got, c.want)
			}
		})
	}

	// A Get response whose ConfigId decodes as float64 must match the identity
	// requested by the composite id string.
	row := map[string]interface{}{"ConfigId": float64(533219931910144), "Rule": "match"}
	response, err := errorPagesRedirectRuleSelectReadObject(row, []fwReadIdentity{{Path: "ConfigId", Value: "533219931910144"}})
	if err != nil {
		t.Fatalf("float64 identity row: unexpected error %v", err)
	}
	if response["Rule"] != "match" {
		t.Fatalf("float64 identity row: got Rule %v, want match", response["Rule"])
	}
}

// TestUnitErrorPagesRedirectRuleApplyMappingGuards pins the mis-declared mapping
// guards added in fwApplyMappings: scoped-const without a parent separator and
// concat| without separator+properties report the broken declaration instead of
// panicking or silently emitting an empty string (258767442/258767445).
func TestUnitErrorPagesRedirectRuleApplyMappingGuards(t *testing.T) {
	values := map[string]interface{}{"Rule": "match", "Host": "example.com"}
	if err := fwApplyMappings(map[string]interface{}{}, values, []fwMapping{
		{Source: "Rule", Target: "Body.Rule", Encoding: "scoped-const"},
	}, false); err == nil {
		t.Fatal("scoped-const without a parent path: got nil error, want guard error")
	}
	if err := fwApplyMappings(map[string]interface{}{}, values, []fwMapping{
		{Source: "Rule", Target: "Body.Rule", Encoding: "concat|"},
	}, false); err == nil {
		t.Fatal("concat| without separator and properties: got nil error, want guard error")
	}
}

// TestUnitErrorPagesRedirectRuleElementProblems pins the plan-time element
// validation: target_url must be a non-empty absolute URL and status_code one of
// the documented codes; null fields are "required" errors and unknown values are
// left to apply time (258767448).
func TestUnitErrorPagesRedirectRuleElementProblems(t *testing.T) {
	element := func(targetURL, statusCode types.String) types.Object {
		object, _ := types.ObjectValue(errorPagesRedirectRuleErrorPagesRedirectAttrTypes, map[string]attr.Value{
			"target_url":  targetURL,
			"status_code": statusCode,
		})
		return object
	}
	hasProblem := func(problems []errorPagesRedirectElementProblem, field string) bool {
		for _, problem := range problems {
			if problem.Field == field {
				return true
			}
		}
		return false
	}
	if problems := errorPagesRedirectElementProblems(types.ObjectNull(errorPagesRedirectRuleErrorPagesRedirectAttrTypes)); problems != nil {
		t.Fatalf("null element: got %v, want no problems", problems)
	}
	if problems := errorPagesRedirectElementProblems(element(types.StringValue("https://example.com/notfound"), types.StringValue("404"))); len(problems) != 0 {
		t.Fatalf("valid element: got %v, want no problems", problems)
	}
	if problems := errorPagesRedirectElementProblems(element(types.StringValue("https://example.com/notfound"), types.StringUnknown())); len(problems) != 0 {
		t.Fatalf("unknown status_code: got %v, want no problems (apply-time check)", problems)
	}
	if problems := errorPagesRedirectElementProblems(element(types.StringValue("https://example.com/notfound"), types.StringValue("599"))); !hasProblem(problems, "status_code") {
		t.Fatalf("invalid status_code: got %v, want a status_code problem", problems)
	}
	if problems := errorPagesRedirectElementProblems(element(types.StringValue("https://example.com/notfound"), types.StringNull())); !hasProblem(problems, "status_code") {
		t.Fatalf("null status_code: got %v, want a status_code problem", problems)
	}
	if problems := errorPagesRedirectElementProblems(element(types.StringNull(), types.StringValue("404"))); !hasProblem(problems, "target_url") {
		t.Fatalf("null target_url: got %v, want a target_url problem", problems)
	}
	if problems := errorPagesRedirectElementProblems(element(types.StringValue(""), types.StringValue("404"))); !hasProblem(problems, "target_url") {
		t.Fatalf("empty target_url: got %v, want a target_url problem", problems)
	}
	if problems := errorPagesRedirectElementProblems(element(types.StringValue("example.com/notfound"), types.StringValue("404"))); !hasProblem(problems, "target_url") {
		t.Fatalf("relative target_url: got %v, want a target_url problem", problems)
	}
}

// TestUnitErrorPagesRedirectRuleStateScalarFallback pins the response-omitted
// scalar fallback with a KNOWN prior: a Get response that omits
// rule/rule_name/rule_enable/sequence keeps the prior value instead of becoming
// null (258767454), while present-empty values still round-trip as "". The
// unknown-prior counterpart (raw create plan + omitted response keys) is pinned
// by TestUnitErrorPagesRedirectRuleStateUnknownPrior.
func TestUnitErrorPagesRedirectRuleStateScalarFallback(t *testing.T) {
	prior := &errorPagesRedirectRuleResourceModel{
		Id:          types.StringValue("123:456"),
		ConfigId:    types.Int64Value(456),
		ConfigType:  types.StringValue("error_pages_redirect"),
		SiteId:      types.Int64Value(123),
		SiteVersion: types.Int64Value(9),
		Rule:        types.StringValue("match"),
		RuleName:    types.StringValue("name"),
		RuleEnable:  types.StringValue("ON"),
		Sequence:    types.Int64Value(7),
	}
	globalObject := map[string]interface{}{
		"SiteId":     "123",
		"ConfigId":   "456",
		"ConfigType": "error_pages_redirect",
	}
	state := errorPagesRedirectRuleState(globalObject, prior)
	if got := state.Rule.ValueString(); got != "match" {
		t.Fatalf("Rule: got %q, want prior value match", got)
	}
	if got := state.RuleName.ValueString(); got != "name" {
		t.Fatalf("RuleName: got %q, want prior value name", got)
	}
	if got := state.RuleEnable.ValueString(); got != "ON" {
		t.Fatalf("RuleEnable: got %q, want prior value ON", got)
	}
	if got := state.Sequence.ValueInt64(); got != 7 {
		t.Fatalf("Sequence: got %d, want prior value 7", got)
	}
	if got := state.SiteVersion.ValueInt64(); got != 9 {
		t.Fatalf("SiteVersion: got %d, want prior value 9", got)
	}
	if got := state.Id.ValueString(); got != "123:456" {
		t.Fatalf("Id: got %q, want 123:456", got)
	}

	// Present-empty response values are not replaced by the prior fallback.
	emptyObject := map[string]interface{}{
		"SiteId":     "123",
		"ConfigId":   "456",
		"ConfigType": "error_pages_redirect",
		"Rule":       "",
	}
	state = errorPagesRedirectRuleState(emptyObject, prior)
	if got := state.Rule.ValueString(); got != "" {
		t.Fatalf("Rule present-empty: got %q, want \"\" (no prior fallback)", got)
	}
}

// TestUnitErrorPagesRedirectRuleStateUnknownPrior pins the MR review 262907867
// counterexample: Create and Update pass the raw plan as prior, whose
// Optional+Computed trio is UNKNOWN when the create config omits it, so a Get
// response that omits those keys must NOT copy the unknown into the final
// state — the attributes stay legal nulls and Terraform can accept the apply
// result. Response-present keys still win over an unknown prior, and the same
// guard keeps an unknown timeouts object from leaking through.
func TestUnitErrorPagesRedirectRuleStateUnknownPrior(t *testing.T) {
	prior := &errorPagesRedirectRuleResourceModel{
		Id:          types.StringValue("123:456"),
		SiteId:      types.Int64Value(123),
		ConfigId:    types.Int64Unknown(),
		ConfigType:  types.StringUnknown(),
		Rule:        types.StringUnknown(),
		RuleName:    types.StringUnknown(),
		RuleEnable:  types.StringUnknown(),
		Sequence:    types.Int64Unknown(),
		SiteVersion: types.Int64Unknown(),
		Timeouts: timeouts.Value{Object: types.ObjectUnknown(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
	}
	globalObject := map[string]interface{}{
		"SiteId":     "123",
		"ConfigId":   "456",
		"ConfigType": "error_pages_redirect",
	}
	state := errorPagesRedirectRuleState(globalObject, prior)
	if state.Rule.IsUnknown() || !state.Rule.IsNull() {
		t.Fatalf("Rule: unknown=%t null=%t, want a legal null (unknown prior not copied)", state.Rule.IsUnknown(), state.Rule.IsNull())
	}
	if state.RuleEnable.IsUnknown() || !state.RuleEnable.IsNull() {
		t.Fatalf("RuleEnable: unknown=%t null=%t, want a legal null (unknown prior not copied)", state.RuleEnable.IsUnknown(), state.RuleEnable.IsNull())
	}
	if state.RuleName.IsUnknown() || !state.RuleName.IsNull() {
		t.Fatalf("RuleName: unknown=%t null=%t, want a legal null (unknown prior not copied)", state.RuleName.IsUnknown(), state.RuleName.IsNull())
	}
	if state.Sequence.IsUnknown() || !state.Sequence.IsNull() {
		t.Fatalf("Sequence: unknown=%t null=%t, want a legal null (unknown prior not copied)", state.Sequence.IsUnknown(), state.Sequence.IsNull())
	}
	if state.SiteVersion.IsUnknown() || !state.SiteVersion.IsNull() {
		t.Fatalf("SiteVersion: unknown=%t null=%t, want a legal null (unknown prior not copied)", state.SiteVersion.IsUnknown(), state.SiteVersion.IsNull())
	}
	if state.Timeouts.IsUnknown() || !state.Timeouts.IsNull() {
		t.Fatalf("Timeouts: unknown=%t null=%t, want the null default (unknown prior not copied)", state.Timeouts.IsUnknown(), state.Timeouts.IsNull())
	}
	// Response-present keys still win over an unknown prior.
	if got := state.ConfigId.ValueInt64(); got != 456 {
		t.Fatalf("ConfigId: got %d, want 456 from the response", got)
	}
	if got := state.ConfigType.ValueString(); got != "error_pages_redirect" {
		t.Fatalf("ConfigType: got %q, want error_pages_redirect from the response", got)
	}
	if got := state.SiteId.ValueInt64(); got != 123 {
		t.Fatalf("SiteId: got %d, want 123 from the response", got)
	}
	if got := state.Id.ValueString(); got != "123:456" {
		t.Fatalf("Id: got %q, want 123:456", got)
	}
}
