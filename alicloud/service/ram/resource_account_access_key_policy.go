package ram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	accountAccessKeyPolicyTypeName = "alicloud_ram_account_access_key_policy"

	imsProduct = "Ims"
	imsVersion = "2019-08-15"

	// accountAccessKeyPolicyWriteTimeout bounds retries of the Set call on
	// transient (5xx/throttling/network) errors only.
	accountAccessKeyPolicyWriteTimeout = 5 * time.Minute
	// accountAccessKeyPolicyConsistencyTimeout bounds the post-write read-back
	// wait. GetAccessKeyPolicyForAccount is eventually consistent after a write
	// (same behaviour as the per-access-key policy), so reading immediately can
	// persist a stale document and leave a non-empty plan.
	accountAccessKeyPolicyConsistencyTimeout = 3 * time.Minute
)

var (
	_ resource.Resource                          = &accountAccessKeyPolicyResource{}
	_ resource.ResourceWithImportState           = &accountAccessKeyPolicyResource{}
	_ validator.String                           = accountAccessKeyPolicyJSONValidator{}
	_ basetypes.StringTypable                    = accountAccessKeyPolicyType{}
	_ basetypes.StringValuable                   = accountAccessKeyPolicyValue{}
	_ basetypes.StringValuableWithSemanticEquals = accountAccessKeyPolicyValue{}
)

func NewAccountAccessKeyPolicyResource() resource.Resource {
	return &accountAccessKeyPolicyResource{}
}

type accountAccessKeyPolicyResource struct {
	fwadapt.ResourceBase
}

type accountAccessKeyPolicyResourceModel struct {
	Id              types.String                `tfsdk:"id"`
	AccessKeyPolicy accountAccessKeyPolicyValue `tfsdk:"access_key_policy"`
}

// accountAccessKeyPolicyType is the custom string type of access_key_policy. It
// exists so the value can report semantic equality: the server adds a "Version"
// field and may reorder Statements and IPList entries, so the stored document
// differs textually from the configured one without describing a different
// policy.
type accountAccessKeyPolicyType struct {
	basetypes.StringType
}

func (t accountAccessKeyPolicyType) Equal(o attr.Type) bool {
	other, ok := o.(accountAccessKeyPolicyType)
	if !ok {
		return false
	}
	return t.StringType.Equal(other.StringType)
}

func (t accountAccessKeyPolicyType) String() string {
	return "accountAccessKeyPolicyType"
}

func (t accountAccessKeyPolicyType) ValueFromString(ctx context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return accountAccessKeyPolicyValue{StringValue: in}, nil
}

func (t accountAccessKeyPolicyType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	stringValue, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type of %T", attrValue)
	}
	return accountAccessKeyPolicyValue{StringValue: stringValue}, nil
}

func (t accountAccessKeyPolicyType) ValueType(ctx context.Context) attr.Value {
	return accountAccessKeyPolicyValue{}
}

type accountAccessKeyPolicyValue struct {
	basetypes.StringValue
}

func (v accountAccessKeyPolicyValue) Type(ctx context.Context) attr.Type {
	return accountAccessKeyPolicyType{}
}

func (v accountAccessKeyPolicyValue) Equal(o attr.Value) bool {
	other, ok := o.(accountAccessKeyPolicyValue)
	if !ok {
		return false
	}
	return v.StringValue.Equal(other.StringValue)
}

// StringSemanticEquals reports whether the two documents describe the same
// policy, ignoring the server-managed "Version" field and the order of
// Statements and IPList entries. This keeps a stored server document from
// producing a perpetual diff against the configured document.
func (v accountAccessKeyPolicyValue) StringSemanticEquals(ctx context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	newValue, ok := newValuable.(accountAccessKeyPolicyValue)
	if !ok || v.IsNull() || v.IsUnknown() || newValue.IsNull() || newValue.IsUnknown() {
		return false, nil
	}
	return accountAccessKeyPolicyEquivalent(v.ValueString(), newValue.ValueString()), nil
}

func newAccountAccessKeyPolicyValue(policy string) accountAccessKeyPolicyValue {
	return accountAccessKeyPolicyValue{StringValue: basetypes.NewStringValue(policy)}
}

// accountAccessKeyPolicyJSONValidator rejects a policy document that is not
// valid JSON at plan time, so a malformed document fails locally instead of
// after the account-wide write has been attempted.
type accountAccessKeyPolicyJSONValidator struct{}

func (accountAccessKeyPolicyJSONValidator) Description(context.Context) string {
	return "must be a valid JSON document describing the account-level AccessKey network access restriction policy"
}

func (v accountAccessKeyPolicyJSONValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (accountAccessKeyPolicyJSONValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	if !json.Valid([]byte(value)) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid access_key_policy",
			"access_key_policy must be a valid JSON string")
		return
	}
	var document struct {
		Statements []struct {
			Type  string          `json:"Type"`
			Value json.RawMessage `json:"Value"`
		} `json:"Statements"`
	}
	if err := json.Unmarshal([]byte(value), &document); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid access_key_policy",
			"access_key_policy Statements must be an array")
		return
	}
	for i, statement := range document.Statements {
		switch statement.Type {
		case "VPCWhiteList":
			if len(statement.Value) == 0 || string(statement.Value) == "null" {
				resp.Diagnostics.AddAttributeError(req.Path, "Invalid access_key_policy",
					fmt.Sprintf("Statements[%d].Value is required for VPCWhiteList", i))
				return
			}
			var statementValue string
			if err := json.Unmarshal(statement.Value, &statementValue); err != nil {
				resp.Diagnostics.AddAttributeError(req.Path, "Invalid access_key_policy",
					fmt.Sprintf("Statements[%d].Value must be a string for VPCWhiteList", i))
				return
			}
			if statementValue == "" {
				resp.Diagnostics.AddAttributeError(req.Path, "Invalid access_key_policy",
					fmt.Sprintf("Statements[%d].Value is required for VPCWhiteList", i))
				return
			}
		case "ClassicWhiteList":
			if len(statement.Value) != 0 {
				resp.Diagnostics.AddAttributeError(req.Path, "Invalid access_key_policy",
					fmt.Sprintf("Statements[%d].Value must not be set for ClassicWhiteList", i))
				return
			}
		}
	}
	// The disabled empty baseline ("{}" or an Inactive document with no statements)
	// is the account's "no policy" state, which this resource does not manage: the
	// Get API reports it as absent, so writing it would clear the policy and then
	// fail Create or drop the resource from state on Update. Reject it before any
	// write; clearing the policy is done by destroying the resource.
	if isEmptyAccessKeyPolicy(value) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid access_key_policy",
			"access_key_policy must describe a managed account-level policy. The disabled empty baseline "+
				"(`{}` or {\"Version\":1,\"Status\":\"Inactive\",\"Statements\":[]}) represents 'no policy' and is not "+
				"managed by this resource; to clear the account-level policy, destroy the resource instead of configuring it.")
	}
}

func (r *accountAccessKeyPolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = accountAccessKeyPolicyTypeName
}

func (r *accountAccessKeyPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a RAM Account Access Key Policy resource. It manages the account-level network access " +
			"restriction policy for permanent AccessKeys of the primary account and RAM users; STS tokens and documented " +
			"service exclusions are outside its scope. An AccessKey-level policy, managed by alicloud_ram_access_key_policy, " +
			"takes precedence over this account-level policy.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource, which is the Alibaba Cloud account ID. The account-level policy is a per-account singleton, so this resource has no other identity.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"access_key_policy": schema.StringAttribute{
				CustomType: accountAccessKeyPolicyType{},
				Required:   true,
				Description: "The account-level network access restriction policy, in JSON format. For the structure of the policy document, " +
					"see [SetAccessKeyPolicy](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ims-2019-08-15-setaccesskeypolicy). " +
					"An Active policy applies to permanent AccessKeys, not STS tokens; documented cloud-service exclusions also apply. " +
					"A document that omits ClassicWhiteList rules denies all classic (public) network calls, and one that omits " +
					"VPCWhiteList rules denies all VPC network calls.",
				Validators: []validator.String{
					accountAccessKeyPolicyJSONValidator{},
				},
			},
		},
	}
}

func (r *accountAccessKeyPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accountAccessKeyPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId, err := resolveAccountAccessKeyPolicyAccountId(r.Meta())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: resolving the account ID", accountAccessKeyPolicyTypeName),
			errs.WrapErrorf(err, "Creating %s: resolving the account ID", accountAccessKeyPolicyTypeName).Error(),
		)
		return
	}

	policy := plan.AccessKeyPolicy.ValueString()
	writeErr := setAccountAccessKeyPolicy(ctx, r.Meta(), policy)
	if writeErr != nil && !accountAccessKeyPolicyWriteResultUnknown(writeErr) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling SetAccessKeyPolicyForAccount", accountAccessKeyPolicyTypeName),
			errs.WrapErrorf(writeErr, errs.DefaultErrorMsg, accountAccessKeyPolicyTypeName, "SetAccessKeyPolicyForAccount", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Persist the identity before the consistency wait, so a Read failure after
	// the accepted or possibly accepted write does not orphan the managed policy.
	tracked := plan
	tracked.Id = types.StringValue(accountId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &tracked)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := waitAccountAccessKeyPolicyConsistent(ctx, r.Meta(), accountId, policy, accountAccessKeyPolicyConsistencyTimeout); err != nil {
		summary := fmt.Sprintf("Creating %s: waiting for the policy to become readable", accountAccessKeyPolicyTypeName)
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, accountAccessKeyPolicyTypeName, "GetAccessKeyPolicyForAccount", errs.AlibabaCloudSdkGoERROR).Error()
		if writeErr != nil {
			summary = fmt.Sprintf("Creating %s: reconciling an unknown write result", accountAccessKeyPolicyTypeName)
			detail = fmt.Sprintf("SetAccessKeyPolicyForAccount returned an error with an unknown write result: %v; %s", writeErr, detail)
		}
		resp.Diagnostics.AddError(summary, detail)
		return
	}

}

func (r *accountAccessKeyPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accountAccessKeyPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId, err := validateAccountAccessKeyPolicyAccountId(r.Meta(), state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: validating the account ID", accountAccessKeyPolicyTypeName),
			err.Error(),
		)
		return
	}

	refreshed, exists, err := loadAccountAccessKeyPolicyState(ctx, r.Meta(), accountId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetAccessKeyPolicyForAccount", accountAccessKeyPolicyTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, accountAccessKeyPolicyTypeName, "GetAccessKeyPolicyForAccount", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &refreshed)...)
}

func (r *accountAccessKeyPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accountAccessKeyPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId, err := validateAccountAccessKeyPolicyAccountId(r.Meta(), state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: validating the account ID", accountAccessKeyPolicyTypeName),
			err.Error(),
		)
		return
	}

	policy := plan.AccessKeyPolicy.ValueString()
	writeErr := setAccountAccessKeyPolicy(ctx, r.Meta(), policy)
	if writeErr != nil && !accountAccessKeyPolicyWriteResultUnknown(writeErr) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling SetAccessKeyPolicyForAccount", accountAccessKeyPolicyTypeName),
			errs.WrapErrorf(writeErr, errs.DefaultErrorMsg, accountAccessKeyPolicyTypeName, "SetAccessKeyPolicyForAccount", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	if err := waitAccountAccessKeyPolicyConsistent(ctx, r.Meta(), accountId, policy, accountAccessKeyPolicyConsistencyTimeout); err != nil {
		summary := fmt.Sprintf("Updating %s: waiting for the policy to become readable", accountAccessKeyPolicyTypeName)
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, accountAccessKeyPolicyTypeName, "GetAccessKeyPolicyForAccount", errs.AlibabaCloudSdkGoERROR).Error()
		if writeErr != nil {
			summary = fmt.Sprintf("Updating %s: reconciling an unknown write result", accountAccessKeyPolicyTypeName)
			detail = fmt.Sprintf("SetAccessKeyPolicyForAccount returned an error with an unknown write result: %v; %s", writeErr, detail)
		}
		resp.Diagnostics.AddError(summary, detail)
		return
	}

	tracked := plan
	tracked.Id = types.StringValue(accountId)
	resp.Diagnostics.Append(resp.State.Set(ctx, &tracked)...)
}

func (r *accountAccessKeyPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accountAccessKeyPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := validateAccountAccessKeyPolicyAccountId(r.Meta(), state.Id.ValueString()); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: validating the account ID", accountAccessKeyPolicyTypeName),
			err.Error(),
		)
		return
	}

	// There is no dedicated delete API. The policy is cleared by setting a
	// disabled document with no statements, which resets the account to the
	// unrestricted baseline. This is the same reset document the per-access-key
	// resource uses on destroy.
	writeErr := setAccountAccessKeyPolicy(ctx, r.Meta(), ramAccessKeyPolicyResetDocument)
	if writeErr != nil && !accountAccessKeyPolicyWriteResultUnknown(writeErr) {
		if errs.IsExpectedErrors(writeErr, []string{"EntityNotExist.AccessKeyPolicy"}) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling SetAccessKeyPolicyForAccount", accountAccessKeyPolicyTypeName),
			errs.WrapErrorf(writeErr, errs.DefaultErrorMsg, accountAccessKeyPolicyTypeName, "SetAccessKeyPolicyForAccount", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// GetAccessKeyPolicyForAccount is eventually consistent, so an immediate read
	// after the reset can still return the pre-reset document. Wait until the
	// account reads back as the "no policy" baseline so a following check (or the
	// next plan) does not observe a stale, still-present policy.
	if err := waitAccountAccessKeyPolicyGone(ctx, r.Meta(), accountAccessKeyPolicyConsistencyTimeout); err != nil {
		summary := fmt.Sprintf("Deleting %s: waiting for the policy reset to converge", accountAccessKeyPolicyTypeName)
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, accountAccessKeyPolicyTypeName, "GetAccessKeyPolicyForAccount", errs.AlibabaCloudSdkGoERROR).Error()
		if writeErr != nil {
			summary = fmt.Sprintf("Deleting %s: reconciling an unknown write result", accountAccessKeyPolicyTypeName)
			detail = fmt.Sprintf("SetAccessKeyPolicyForAccount returned an error with an unknown write result: %v; %s", writeErr, detail)
		}
		resp.Diagnostics.AddError(summary, detail)
		return
	}
}

func (r *accountAccessKeyPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	accountId, err := validateAccountAccessKeyPolicyAccountId(r.Meta(), req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: validating the account ID", accountAccessKeyPolicyTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), accountId)...)
}

func resolveAccountAccessKeyPolicyAccountId(client *connectivity.AliyunClient) (string, error) {
	accountId, err := client.AccountId()
	if err != nil {
		return "", err
	}
	if accountId == "" {
		return "", fmt.Errorf("the provider could not resolve the current account ID")
	}
	return accountId, nil
}

func validateAccountAccessKeyPolicyAccountId(client *connectivity.AliyunClient, id string) (string, error) {
	accountId, err := resolveAccountAccessKeyPolicyAccountId(client)
	if err != nil {
		return "", err
	}
	if id == "" || id != accountId {
		return "", fmt.Errorf("the account access key policy ID %q does not match the provider account %q", id, accountId)
	}
	return accountId, nil
}

// loadAccountAccessKeyPolicyState reads the account-level policy and maps it onto
// the resource model. The second return value is false when no managed policy
// exists (the "no policy" baseline), in which case the resource must be removed
// from state.
func loadAccountAccessKeyPolicyState(ctx context.Context, client *connectivity.AliyunClient, id string) (accountAccessKeyPolicyResourceModel, bool, error) {
	policy, exists, err := getAccountAccessKeyPolicy(ctx, client)
	if err != nil {
		return accountAccessKeyPolicyResourceModel{}, false, err
	}
	if !exists {
		return accountAccessKeyPolicyResourceModel{}, false, nil
	}
	return accountAccessKeyPolicyResourceModel{
		Id:              types.StringValue(id),
		AccessKeyPolicy: newAccountAccessKeyPolicyValue(policy),
	}, true, nil
}

// getAccountAccessKeyPolicy reads the account-level policy. The second return
// value reports whether a managed policy exists: a missing document, or a
// disabled document with no statements, is the "no policy" baseline.
func getAccountAccessKeyPolicy(ctx context.Context, client *connectivity.AliyunClient) (string, bool, error) {
	response, callErr := helper.RetryWithPolicy(ctx, 1*time.Minute, helper.DefaultReadPolicy().WithExtraRetryable(accountAccessKeyPolicyRetryable), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, imsProduct, imsVersion, "GetAccessKeyPolicyForAccount", nil, map[string]interface{}{})
	})
	if callErr != nil {
		if errs.IsExpectedErrors(callErr, []string{"EntityNotExist.AccessKeyPolicy"}) {
			return "", false, nil
		}
		return "", false, callErr
	}
	logs.AddDebug("GetAccessKeyPolicyForAccount", map[string]interface{}{"AccessKeyPolicy": response["AccessKeyPolicy"]}, map[string]interface{}{})

	policyRaw, ok := response["AccessKeyPolicy"]
	if !ok || policyRaw == nil {
		return "", false, nil
	}
	policy := fmt.Sprint(policyRaw)
	if isEmptyAccessKeyPolicy(policy) {
		return "", false, nil
	}
	return policy, true, nil
}

var accountAccessKeyPolicySetRetry = func(ctx context.Context, timeout time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, timeout, policy, call)
}

// setAccountAccessKeyPolicy calls SetAccessKeyPolicyForAccount with the policy
// in the request body slot. Transient errors are retried; every other error is
// returned immediately, including a console-only restriction, which is terminal.
func setAccountAccessKeyPolicy(ctx context.Context, client *connectivity.AliyunClient, policy string) error {
	request := map[string]interface{}{"AccessKeyPolicy": policy}
	writeCtx, cancel := context.WithTimeout(ctx, accountAccessKeyPolicyWriteTimeout)
	defer cancel()
	var (
		lastUnknownWriteErr error
		unknownWriteErrMu   sync.Mutex
		retryFinished       atomic.Bool
	)
	// Preserve unknown outcomes and reject late callbacks at the retry boundary.
	response, err := accountAccessKeyPolicySetRetry(writeCtx, accountAccessKeyPolicyWriteTimeout, helper.DefaultWritePolicy().WithExtraRetryable(accountAccessKeyPolicyRetryable), func() (map[string]interface{}, error) {
		unknownWriteErrMu.Lock()
		defer unknownWriteErrMu.Unlock()
		if retryFinished.Load() {
			return nil, context.DeadlineExceeded
		}
		response, callErr := client.RpcPostWithContext(writeCtx, imsProduct, imsVersion, "SetAccessKeyPolicyForAccount", nil, request)
		if accountAccessKeyPolicyWriteResultUnknown(callErr) {
			lastUnknownWriteErr = callErr
		}
		return response, callErr
	})
	retryFinished.Store(true)
	if err == nil {
		logs.AddDebug("SetAccessKeyPolicyForAccount", map[string]interface{}{"AccessKeyPolicy": response["AccessKeyPolicy"]}, request)
		return nil
	}
	unknownWriteErrMu.Lock()
	lastErr := lastUnknownWriteErr
	unknownWriteErrMu.Unlock()
	if lastErr != nil && !accountAccessKeyPolicyWriteResultUnknown(err) {
		return errors.Join(err, lastErr)
	}
	return err
}

func accountAccessKeyPolicyRetryable(err error) bool {
	statusCode, ok := accountAccessKeyPolicyUnreadableStatusCode(err)
	return ok && statusCode >= 500 && statusCode < 600
}

func accountAccessKeyPolicyWriteResultUnknown(err error) bool {
	statusCode, ok := accountAccessKeyPolicyUnreadableStatusCode(err)
	if ok && ((statusCode >= 200 && statusCode < 300) || (statusCode >= 500 && statusCode < 600)) {
		return true
	}
	// A decodable 5xx proves response syntax, not that the server rejected the write.
	if accountAccessKeyPolicyHasUnknownSDKWriteResult(err) {
		return true
	}
	var transportErr *url.Error
	return errors.As(err, &transportErr) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

func accountAccessKeyPolicyHasUnknownSDKWriteResult(err error) bool {
	if err == nil {
		return false
	}
	if sdkErr, ok := err.(*tea.SDKError); ok {
		statusCode := tea.IntValue(sdkErr.StatusCode)
		return statusCode >= 500 && statusCode < 600
	}
	switch typed := err.(type) {
	case *errs.ComplexError:
		return accountAccessKeyPolicyHasUnknownSDKWriteResult(typed.Cause)
	case interface{ Unwrap() []error }:
		for _, nested := range typed.Unwrap() {
			if accountAccessKeyPolicyHasUnknownSDKWriteResult(nested) {
				return true
			}
		}
		return false
	case interface{ Unwrap() error }:
		return accountAccessKeyPolicyHasUnknownSDKWriteResult(typed.Unwrap())
	default:
		return false
	}
}

func accountAccessKeyPolicyUnreadableStatusCode(err error) (int, bool) {
	for err != nil {
		if responseErr, ok := err.(*connectivity.UnreadableResponseError); ok {
			return responseErr.StatusCode, true
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() []error }:
			for _, nested := range typed.Unwrap() {
				if statusCode, ok := accountAccessKeyPolicyUnreadableStatusCode(nested); ok {
					return statusCode, true
				}
			}
			return 0, false
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return 0, false
		}
	}
	return 0, false
}

// waitAccountAccessKeyPolicyConsistent polls until the policy read back equals
// the document just submitted.
func waitAccountAccessKeyPolicyConsistent(ctx context.Context, client *connectivity.AliyunClient, id, expected string, timeout time.Duration) error {
	return retry.RetryContext(ctx, timeout, func() *retry.RetryError {
		policy, exists, err := getAccountAccessKeyPolicy(ctx, client)
		if err != nil {
			return retry.NonRetryableError(err)
		}
		if exists && accountAccessKeyPolicyEquivalent(policy, expected) {
			return nil
		}
		if err := waitAccountAccessKeyPolicyRetry(ctx); err != nil {
			return retry.NonRetryableError(err)
		}
		return retry.RetryableError(fmt.Errorf("account access key policy %s not converged yet", id))
	})
}

// waitAccountAccessKeyPolicyGone polls until the account reads back as the
// "no policy" baseline twice in succession after a reset, absorbing both the
// initial write-to-read lag and a stale read following an already empty result.
func waitAccountAccessKeyPolicyGone(ctx context.Context, client *connectivity.AliyunClient, timeout time.Duration) error {
	consecutiveEmptyReads := 0
	return retry.RetryContext(ctx, timeout, func() *retry.RetryError {
		_, exists, err := getAccountAccessKeyPolicy(ctx, client)
		if err != nil {
			return retry.NonRetryableError(err)
		}
		if exists {
			consecutiveEmptyReads = 0
		} else {
			consecutiveEmptyReads++
			if consecutiveEmptyReads == 2 {
				return nil
			}
		}
		if err := waitAccountAccessKeyPolicyRetry(ctx); err != nil {
			return retry.NonRetryableError(err)
		}
		return retry.RetryableError(fmt.Errorf("account access key policy reset not converged yet"))
	})
}

func waitAccountAccessKeyPolicyRetry(ctx context.Context) error {
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// accountAccessKeyPolicyEquivalent reports whether two account-level policy
// documents describe the same policy. It ignores the server-managed "Version"
// field and the order of Statements and of IPList entries, which the server may
// change without altering the policy.
func accountAccessKeyPolicyEquivalent(a, b string) bool {
	na, okA := normalizeAccountAccessKeyPolicy(a)
	nb, okB := normalizeAccountAccessKeyPolicy(b)
	if !okA || !okB {
		return strings.TrimSpace(a) == strings.TrimSpace(b)
	}
	return na == nb
}

func normalizeAccountAccessKeyPolicy(s string) (string, bool) {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return s, false
	}
	delete(m, "Version")
	if rawStatements, ok := m["Statements"].([]interface{}); ok {
		canonical := make([]string, 0, len(rawStatements))
		for _, raw := range rawStatements {
			if statement, ok := raw.(map[string]interface{}); ok {
				if rawIPs, ok := statement["IPList"].([]interface{}); ok {
					ips := make([]string, 0, len(rawIPs))
					for _, ip := range rawIPs {
						ips = append(ips, fmt.Sprint(ip))
					}
					sort.Strings(ips)
					normalizedIPs := make([]interface{}, len(ips))
					for i, ip := range ips {
						normalizedIPs[i] = ip
					}
					statement["IPList"] = normalizedIPs
				}
			}
			b, err := json.Marshal(raw)
			if err != nil {
				return s, false
			}
			canonical = append(canonical, string(b))
		}
		sort.Strings(canonical)
		statements := make([]interface{}, len(canonical))
		for i, statement := range canonical {
			statements[i] = statement
		}
		m["Statements"] = statements
	}
	out, err := json.Marshal(m)
	if err != nil {
		return s, false
	}
	return string(out), true
}
