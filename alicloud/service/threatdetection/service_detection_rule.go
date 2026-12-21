package threatdetection

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

const (
	detectionRuleProduct             = "cloud-siem"
	detectionRuleApiVersion          = "2024-12-12"
	detectionRuleLang                = "zh"
	detectionRuleTypeCustom          = "custom"
	detectionRuleReadBudget          = 3 * time.Minute
	detectionRuleWriteBudget         = 3 * time.Minute
	detectionRuleAbsenceRecheckDelay = 2 * time.Second
)

// DetectionRuleRegion returns the cloud-siem data management center for the
// provider region. cloud-siem only serves the China mainland management center
// cn-hangzhou and the international management center ap-southeast-1, while the
// provider itself can be configured with any region.
var errDetectionRuleCreateIdentityMissing = errors.New("CreateDetectionRule response carried no DetectionRuleId")

func (s *Service) DetectionRuleRegion() string {
	if s.client.RegionId == "" || strings.HasPrefix(s.client.RegionId, "cn-") {
		return "cn-hangzhou"
	}
	return "ap-southeast-1"
}

func detectionRuleRequestBase(region string) map[string]interface{} {
	return map[string]interface{}{
		"RegionId": region,
		"Lang":     detectionRuleLang,
	}
}

// detectionRuleEndpoint returns the cloud-siem service endpoint. The service
// is served from cn-shanghai and ap-southeast-1 only (the China mainland
// management center RegionId is still cn-hangzhou), and the Location service
// does not resolve the cloud_siem product code, so the documented endpoint is
// used instead of endpoint discovery.
var detectionRuleEndpoint = func(region string) string {
	if region == "ap-southeast-1" {
		return "cloud-siem.ap-southeast-1.aliyuncs.com"
	}
	return "cloud-siem.cn-shanghai.aliyuncs.com"
}

func detectionRuleRetryBudget(ctx context.Context, fallback time.Duration) time.Duration {
	if _, ok := ctx.Deadline(); ok {
		return 0
	}
	return fallback
}

// Read operations share one absolute deadline across all pages and absence rechecks.
func detectionRuleReadContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); ok {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, detectionRuleReadBudget)
}

func (s *Service) detectionRuleCall(ctx context.Context, region, action string, request map[string]interface{}, policy helper.RetryPolicy, budget time.Duration) (map[string]interface{}, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// The caller's operation context owns the request budget. A default budget
	// applies only to callers without a deadline, so configurable CRUD timeouts
	// are not shortened by this transport layer.
	callCtx := ctx
	retryBudget := detectionRuleRetryBudget(callCtx, budget)
	endpoint := detectionRuleEndpoint(region)
	var attempted atomic.Bool
	response, err := helper.RetryWithPolicy(callCtx, retryBudget, policy, func() (map[string]interface{}, error) {
		if err := callCtx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, err)
		}
		attempted.Store(true)
		return s.client.RpcPostWithContextAndEndpoint(callCtx, detectionRuleProduct, detectionRuleApiVersion, action, nil, request, endpoint)
	})
	if err != nil && !attempted.Load() && callCtx.Err() != nil {
		err = fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, err)
	}
	return response, err
}

// DetectDetectionRule queries one custom detection rule by its ID. It returns
// nil without an error when the rule no longer exists. The listing is filtered
// by the rule ID, and the returned object identity is checked again because the
// service does not guarantee that the filter is exact.
func (s *Service) DetectDetectionRule(ctx context.Context, id string) (map[string]interface{}, error) {
	return detectDetectionRuleWithAbsenceRecheck(ctx, func(ctx context.Context) (map[string]interface{}, error) {
		return s.detectDetectionRuleByType(ctx, id, "", detectionRuleTypeCustom)
	}, detectionRuleAbsenceRecheckDelay)
}

func detectDetectionRuleWithAbsenceRecheck(ctx context.Context, fetch func(context.Context) (map[string]interface{}, error), delay time.Duration) (map[string]interface{}, error) {
	opCtx, cancel := detectionRuleReadContext(ctx)
	defer cancel()
	rule, err := fetch(opCtx)
	if rule != nil || err != nil {
		return rule, err
	}
	if delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-opCtx.Done():
			return nil, opCtx.Err()
		case <-timer.C:
		}
	}
	return fetch(opCtx)
}

func (s *Service) DetectDetectionRuleTemplate(ctx context.Context, id, version string) (map[string]interface{}, error) {
	return s.detectDetectionRuleByType(ctx, id, version, "custom_template")
}

func (s *Service) detectDetectionRuleByType(ctx context.Context, id, version, ruleType string) (map[string]interface{}, error) {
	request := detectionRuleRequestBase(s.DetectionRuleRegion())
	request["DetectionRuleId"] = id
	request["DetectionRuleType"] = ruleType
	request["PageSize"] = 100

	return detectDetectionRuleByPagesWithVersion(id, version, func(page int) ([]map[string]interface{}, int, error) {
		request["PageNumber"] = page
		response, err := s.detectionRuleCall(ctx, request["RegionId"].(string), "ListDetectionRules", request, helper.DefaultReadPolicy(), detectionRuleReadBudget)
		if err != nil {
			return nil, 0, err
		}
		logs.AddDebug("ListDetectionRules", response, request)
		return detectionRuleParseListPage(response)
	})
}

// detectDetectionRuleByPages walks the List pages and returns only the object
// whose ID matches exactly, so a filter that is not exact (or a target that
// appears on a later page) cannot attach another rule to the Terraform state.
func detectDetectionRuleByPages(id string, fetch func(page int) ([]map[string]interface{}, int, error)) (map[string]interface{}, error) {
	return detectDetectionRuleByPagesWithVersion(id, "", fetch)
}

func detectDetectionRuleByPagesWithVersion(id, version string, fetch func(page int) ([]map[string]interface{}, int, error)) (map[string]interface{}, error) {
	visited := 0
	for page := 1; page <= 1000; page++ {
		rules, total, err := fetch(page)
		if err != nil {
			return nil, err
		}
		for _, rule := range rules {
			if fmt.Sprint(rule["DetectionRuleId"]) != id {
				continue
			}
			if version != "" && fmt.Sprint(rule["DetectionRuleTemplateVersion"]) != version {
				continue
			}
			return rule, nil
		}
		visited += len(rules)
		if total >= 0 {
			if total < visited {
				return nil, fmt.Errorf("ListDetectionRules reported TotalCount %d after %d rules were read while looking up detection rule %s", total, visited, id)
			}
			if visited >= total {
				return nil, nil
			}
			continue
		}
		if len(rules) < 100 {
			return nil, fmt.Errorf("ListDetectionRules ended without a valid TotalCount while looking up detection rule %s", id)
		}
	}
	return nil, fmt.Errorf("ListDetectionRules exceeded 1000 pages while looking up the detection rule %s", id)
}

func detectionRuleParseListPage(response map[string]interface{}) ([]map[string]interface{}, int, error) {
	raw, ok := response["DetectionRules"].([]interface{})
	if !ok {
		return nil, 0, fmt.Errorf("ListDetectionRules response did not contain a DetectionRules array")
	}
	rules := make([]map[string]interface{}, 0, len(raw))
	for _, item := range raw {
		rule, ok := item.(map[string]interface{})
		if !ok {
			return nil, 0, fmt.Errorf("ListDetectionRules response contained a non-object DetectionRules item")
		}
		rules = append(rules, rule)
	}
	total := -1
	if value := detectionRuleInt64(response, "TotalCount"); !value.IsNull() {
		if value.ValueInt64() < 0 {
			return nil, 0, fmt.Errorf("ListDetectionRules returned negative TotalCount %d", value.ValueInt64())
		}
		total = int(value.ValueInt64())
	}
	return rules, total, nil
}

// ListDetectionRules reads one page of detection rules and returns the page
// objects together with the reported total count, or -1 when the count is absent.
func (s *Service) ListDetectionRules(ctx context.Context, request map[string]interface{}) ([]map[string]interface{}, int, error) {
	response, err := s.detectionRuleCall(ctx, request["RegionId"].(string), "ListDetectionRules", request, helper.DefaultReadPolicy(), detectionRuleReadBudget)
	if err != nil {
		return nil, 0, err
	}
	logs.AddDebug("ListDetectionRules", response, request)
	return detectionRuleParseListPage(response)
}

// CreateDetectionRule creates a detection rule and returns its ID. The create
// operation has no idempotency token, so it is not retried on transport or 5xx
// failures to avoid duplicate rules.
func (s *Service) CreateDetectionRule(ctx context.Context, request map[string]interface{}) (string, error) {
	response, err := s.detectionRuleCall(ctx, request["RegionId"].(string), "CreateDetectionRule", request, helper.NonIdempotentWritePolicy(), detectionRuleWriteBudget)
	if err != nil {
		return "", err
	}
	logs.AddDebug("CreateDetectionRule", response, request)

	id, _ := response["DetectionRuleId"].(string)
	if id == "" {
		return "", fmt.Errorf("%w: %v", errDetectionRuleCreateIdentityMissing, response)
	}
	return id, nil
}

// UpdateDetectionRule updates the supplied fields. Callers preserve retained
// fields and explicitly clear mappings according to the per-field API contract.
func (s *Service) UpdateDetectionRule(ctx context.Context, request map[string]interface{}) error {
	response, err := s.detectionRuleCall(ctx, request["RegionId"].(string), "UpdateDetectionRule", request, helper.DefaultWritePolicy(), detectionRuleWriteBudget)
	if err != nil {
		return err
	}
	logs.AddDebug("UpdateDetectionRule", response, request)
	return nil
}

// DeleteDetectionRule deletes a detection rule by its ID.
func (s *Service) DeleteDetectionRule(ctx context.Context, region, id string) error {
	request := detectionRuleRequestBase(region)
	request["DetectionRuleId"] = id

	response, err := s.detectionRuleCall(ctx, region, "DeleteDetectionRule", request, helper.DefaultWritePolicy(), detectionRuleWriteBudget)
	if err != nil {
		return err
	}
	logs.AddDebug("DeleteDetectionRule", response, request)
	return nil
}
