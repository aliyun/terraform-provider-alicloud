package threatdetection

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

const (
	normalizationRuleLang = "zh"

	normalizationRulePageSize = 50
	normalizationRuleMaxPages = 200

	normalizationRuleReadBudget = 5 * time.Minute

	normalizationRuleMinVersion int64 = 1
	normalizationRuleMaxVersion int64 = math.MaxInt32
)

// normalizationRuleReadContext bounds read-only normalization rule calls with
// one absolute deadline; callers that already carry an operation deadline keep
// their remaining budget.
func normalizationRuleReadContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, normalizationRuleReadBudget)
}

func (s *Service) normalizationRuleRequestBase() map[string]interface{} {
	return map[string]interface{}{
		"Lang": normalizationRuleLang,
	}
}

// normalizationRuleIsTypedNotFound reports whether err carries a typed not-found
// response. responseRuleCall wraps RPC errors in errs.ComplexError, which keeps
// its cause in a field instead of implementing errors.Unwrap, so
// errs.IsTypedNotFound cannot see the tea SDK error through the wrap; walk the
// cause chain explicitly and never match on error text.
func normalizationRuleIsTypedNotFound(err error) bool {
	for err != nil {
		if errs.IsTypedNotFound(err) {
			return true
		}
		switch typed := err.(type) {
		case *errs.ComplexError:
			err = typed.Cause
		case errs.ComplexError:
			err = typed.Cause
		case interface{ Unwrap() error }:
			err = typed.Unwrap()
		default:
			return false
		}
	}
	return false
}

// normalizationRuleIsAbsent reports whether err proves the normalization rule
// is absent. The service contract declares the missing rule as HTTP 400
// InvalidParameter(locate_rule); a typed 404 from the SDK remains accepted.
// Other InvalidParameter failures (including a security domain scope rejection)
// are not absence proof and stay errors.
func normalizationRuleIsAbsent(err error) bool {
	if normalizationRuleIsTypedNotFound(err) {
		return true
	}
	sdkErr := responseRuleWriteSDKError(err)
	if sdkErr == nil || tea.IntValue(sdkErr.StatusCode) != http.StatusBadRequest {
		return false
	}
	code, message := responseRuleWriteErrorDetails(sdkErr)
	return code == responseRuleAbsentParameterCode &&
		strings.Contains(strings.ToLower(responseRuleStripRpcEnvelope(message)), responseRuleAbsentParameterToken)
}

// normalizationRuleInvalidParameter reports whether err is an HTTP 400
// InvalidParameter response. The security domain of GetNormalizationRule acts
// as a scope guard that rejects a stale domain with that shape.
func normalizationRuleInvalidParameter(err error) bool {
	sdkErr := responseRuleWriteSDKError(err)
	if sdkErr == nil || tea.IntValue(sdkErr.StatusCode) != http.StatusBadRequest {
		return false
	}
	code, _ := responseRuleWriteErrorDetails(sdkErr)
	return code == responseRuleAbsentParameterCode
}

// DescribeNormalizationRule queries one normalization rule by its ID. A missing
// rule (the contract-declared InvalidParameter(locate_rule), a typed not-found,
// or an empty GetNormalizationRule response) yields nil; other failures are
// returned as errors. A domain-scoped lookup that the scope guard rejects with
// 400 InvalidParameter is retried once without the domain filter so a stale
// security domain cannot block reads or deletes.
func (s *Service) DescribeNormalizationRule(ctx context.Context, id, securityDomainID string) (map[string]interface{}, error) {
	if id == "" {
		return nil, fmt.Errorf("the normalization rule id is empty")
	}
	opCtx, cancel := normalizationRuleReadContext(ctx)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := s.normalizationRuleRequestBase()
	request["NormalizationRuleId"] = id
	if securityDomainID != "" {
		request["NormalizationSecurityDomainId"] = securityDomainID
	}
	response, err := responseRuleCall(opCtx, s.client, "GetNormalizationRule", request, normalizationRuleTypeName, deadline, helper.DefaultReadPolicy())
	if err != nil {
		if normalizationRuleIsAbsent(err) {
			return nil, nil
		}
		if securityDomainID == "" || !normalizationRuleInvalidParameter(err) {
			return nil, err
		}
		fallback := s.normalizationRuleRequestBase()
		fallback["NormalizationRuleId"] = id
		response, err = responseRuleCall(opCtx, s.client, "GetNormalizationRule", fallback, normalizationRuleTypeName, deadline, helper.DefaultReadPolicy())
		if err != nil {
			if normalizationRuleIsAbsent(err) {
				return nil, nil
			}
			return nil, err
		}
	}
	rule, ok := response["NormalizationRule"].(map[string]interface{})
	if !ok || len(rule) == 0 {
		return nil, nil
	}
	return rule, nil
}

// ListNormalizationRules reads one page of normalization rules and returns the
// page objects, the reported total count (-1 when absent) and the next-page
// token (empty when absent).
func (s *Service) ListNormalizationRules(ctx context.Context, request map[string]interface{}) ([]map[string]interface{}, int, string, error) {
	opCtx, cancel := normalizationRuleReadContext(ctx)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	response, err := responseRuleCall(opCtx, s.client, "ListNormalizationRules", request, normalizationRulesDataSourceTypeName, deadline, helper.DefaultReadPolicy())
	if err != nil {
		return nil, 0, "", err
	}
	rules, total, nextToken, err := normalizationRuleParseListPage(response)
	if err != nil {
		return nil, 0, "", err
	}
	return rules, total, nextToken, nil
}

func normalizationRuleParseListPage(response map[string]interface{}) ([]map[string]interface{}, int, string, error) {
	total := -1
	if reported, ok := responseRuleTotalCount(response); ok {
		total = reported
	}
	nextToken := ""
	if token, ok := response["NextToken"].(string); ok {
		nextToken = strings.TrimSpace(token)
	}
	raw := response["NormalizationRules"]
	if raw == nil {
		return []map[string]interface{}{}, total, nextToken, nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, 0, "", fmt.Errorf("ListNormalizationRules response did not contain a NormalizationRules array")
	}
	rules := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		rule, ok := item.(map[string]interface{})
		if !ok {
			return nil, 0, "", fmt.Errorf("ListNormalizationRules response contained a non-object NormalizationRules item")
		}
		rules = append(rules, rule)
	}
	return rules, total, nextToken, nil
}

// CreateNormalizationRule creates a normalization rule and returns its ID. The
// create request has no confirmed server-side idempotency token, so it is not
// retried on transport or 5xx failures to avoid duplicate rules.
func (s *Service) CreateNormalizationRule(ctx context.Context, request map[string]interface{}) (string, error) {
	opCtx, cancel := normalizationRuleReadContext(ctx)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	response, err := responseRuleCall(opCtx, s.client, "CreateNormalizationRule", request, normalizationRuleTypeName, deadline, helper.NonIdempotentWritePolicy())
	if err != nil {
		return "", err
	}
	id, _ := response["NormalizationRuleId"].(string)
	if id == "" {
		return "", fmt.Errorf("%w: %v", errNormalizationRuleCreateIdentityMissing, response)
	}
	return id, nil
}

// UpdateNormalizationRule updates the supplied normalization rule fields.
func (s *Service) UpdateNormalizationRule(ctx context.Context, request map[string]interface{}) error {
	opCtx, cancel := normalizationRuleReadContext(ctx)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	_, err := responseRuleCall(opCtx, s.client, "UpdateNormalizationRule", request, normalizationRuleTypeName, deadline, helper.DefaultWritePolicy())
	return err
}

// DeleteNormalizationRule deletes a normalization rule by its ID.
func (s *Service) DeleteNormalizationRule(ctx context.Context, id string) error {
	opCtx, cancel := normalizationRuleReadContext(ctx)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := s.normalizationRuleRequestBase()
	request["NormalizationRuleId"] = id
	_, err := responseRuleCall(opCtx, s.client, "DeleteNormalizationRule", request, normalizationRuleTypeName, deadline, helper.DefaultWritePolicy())
	return err
}

// SetDefaultNormalizationRuleVersion switches the default version of a custom
// normalization rule to the requested version.
func (s *Service) SetDefaultNormalizationRuleVersion(ctx context.Context, id string, version int64) error {
	if version < normalizationRuleMinVersion || version > normalizationRuleMaxVersion {
		return fmt.Errorf("normalization_rule_version %d is outside the supported range %d..%d", version, normalizationRuleMinVersion, normalizationRuleMaxVersion)
	}
	opCtx, cancel := normalizationRuleReadContext(ctx)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	request := s.normalizationRuleRequestBase()
	request["NormalizationRuleId"] = id
	request["NormalizationRuleVersion"] = int32(version)
	_, err := responseRuleCall(opCtx, s.client, "SetDefaultNormalizationRuleVersion", request, normalizationRuleTypeName, deadline, helper.DefaultWritePolicy())
	return err
}
