package ecs

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// diagnosticReportDescribeDefaultTimeout bounds one DescribeDiagnosticReportAttributes
// lookup for callers that do not run inside an operation budget, such as the
// acceptance test destroy check. CRUD entries pass the remaining time of their
// operation deadline to describeDiagnosticReport instead.
const diagnosticReportDescribeDefaultTimeout = 1 * time.Minute

// DescribeDiagnosticReport returns the attributes of a diagnostic report. A
// report whose status is gone is reported as NotFound: the API answers 403
// InvalidParameter.ReportNotExist (or a 404) once the report is deleted, and a
// deleted report can still come back as a legal 200 envelope that only carries
// RequestId. Any other shape is an error, never a silent removal from state.
//
// Callers without an operation budget (such as the acceptance test destroy
// check) receive one bounded lookup budget; CRUD entries call
// describeDiagnosticReport with their own operation context and remaining time.
func (s *Service) DescribeDiagnosticReport(ctx context.Context, id string) (map[string]interface{}, error) {
	callCtx, cancel := context.WithTimeout(ctx, diagnosticReportDescribeDefaultTimeout)
	defer cancel()
	return s.describeDiagnosticReport(callCtx, id, diagnosticReportDescribeDefaultTimeout)
}

// describeDiagnosticReport bounds the lookup by the deadline carried by ctx,
// with timeout being the remaining budget passed to the single-call retry. The
// CRUD entries pass their operation context and time.Until(deadline), so the
// lookup consumes the same operation budget and cancellation reaches the HTTP
// request itself.
func (s *Service) describeDiagnosticReport(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	client := s.client
	action := "DescribeDiagnosticReportAttributes"
	request := map[string]interface{}{
		"RegionId": client.RegionId,
		"ReportId": id,
	}
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, context.DeadlineExceeded
	}
	response, err := helper.RetryWithPolicy(ctx, client.GetRetryTimeout(timeout), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "Ecs", "2014-05-26", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidParameter.ReportNotExist", "InvalidResource.NotFound"}) || errs.NotFoundError(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("DiagnosticReport", id), errs.NotFoundMsg, response)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	if response == nil {
		return nil, errs.WrapErrorf(fmt.Errorf("the response is empty"), errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}

	if raw, ok := response["ReportId"]; ok {
		reportId, ok := raw.(string)
		if !ok || reportId == "" {
			return nil, fmt.Errorf("describing DiagnosticReport %s: the response carries a malformed ReportId: %v", id, raw)
		}
		if reportId != id {
			return nil, fmt.Errorf("describing DiagnosticReport %s: the response describes report %s instead", id, reportId)
		}
		return response, nil
	}
	if isLegalGoneDiagnosticReportEnvelope(response) {
		return nil, errs.WrapErrorf(errs.NotFoundErr("DiagnosticReport", id), errs.NotFoundMsg, response)
	}
	return nil, fmt.Errorf("describing DiagnosticReport %s: the response carries neither a ReportId nor a legal empty envelope", id)
}

// isLegalGoneDiagnosticReportEnvelope reports whether the response is the
// documented "report no longer exists" answer: a 200 with RequestId only. The
// transport injects _headers into every decoded response, so it is ignored; any
// other business field means the answer is malformed rather than a deletion.
func isLegalGoneDiagnosticReportEnvelope(response map[string]interface{}) bool {
	requestIdSeen := false
	for key, value := range response {
		switch key {
		case "_headers":
			continue
		case "RequestId":
			v, ok := value.(string)
			if !ok || v == "" {
				return false
			}
			requestIdSeen = true
		default:
			return false
		}
	}
	return requestIdSeen
}
