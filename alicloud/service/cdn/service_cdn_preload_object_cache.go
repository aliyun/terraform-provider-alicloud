// Package cdn. Handwritten service layer for the framework-native
// alicloud_cdn_preload_object_cache resource and alicloud_cdn_preload_object_caches data
// source. Preload tasks share the task-query APIs with the refresh pair, but this change
// set is delivered as an independent sibling MR, so the preload-side identifiers
// (preloadObjectCache*) are fully self-contained rather than shared with the refresh
// files; the deliberate small duplication is the price of each MR compiling alone. The
// RPC envelope comes from alicloud/client (RpcPostWithContext/RpcGetWithContext with the
// SDK auto-retry disabled) and the single retry layer is helper.RetryWithPolicy, per R5.8.
package cdn

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// preloadObjectCacheQueryTimeout bounds a single task query when the caller's context
// carries no deadline of its own.
const preloadObjectCacheQueryTimeout = 1 * time.Minute

// preloadObjectCachePageSize is the page size used by the DescribeRefreshTasks walk; the
// API accepts at most 100 per page and 50 keeps a conservative request rate.
const preloadObjectCachePageSize = 50

// preloadObjectCacheMaxPages bounds the DescribeRefreshTasks pagination walk so a
// server-side pagination loop cannot spin the data source read forever.
const preloadObjectCacheMaxPages = 100

// preloadObjectCacheListWalkAttempts bounds how many times the DescribeRefreshTasks
// walk restarts from page 1 after the task list grew mid-walk (formal review F-08,
// discussion 267938758): concurrent preload submissions land at the head of the
// newest-first list, and offset pages ahead cannot cover them without a restart. A
// list that keeps growing across every attempt ends the read with an explicit error
// rather than a silently truncated answer.
const preloadObjectCacheListWalkAttempts = 3

// preloadObjectCacheListWalkTotalBudget bounds the whole DescribeRefreshTasks walk —
// every round, page fetch, boundary recheck and drift recheck together — so one data
// source read cannot run for the sum of every page's budget (formal review round 4,
// F-06, discussion 269591725; the round-3 thread, discussion 269561370, asked for the
// same bound). The per-page budget (preloadObjectCacheQueryTimeout) still bounds each
// fetch, and preloadObjectCacheQueryBudget clamps a page started near the end of the
// total to the remaining total, so its request is cancelled when that runs out. A
// total that runs out while the caller's context is still alive ends the read with an
// explicit error naming the budget instead of continuing unbounded. It is a var so
// unit tests can shrink it.
var preloadObjectCacheListWalkTotalBudget = 10 * time.Minute

// preloadObjectCacheTransientRetryCodes lists the retry-later 400 answers of the
// task APIs: the flow-control and busy-service codes the other CDN resources in
// this package retry, plus PreloadQueueFull and QuotaPerMinuteExceeded.Refresh —
// the two codes the published PushObjectCache catalog (definitionSha256
// bbac9651…) documents as "please try again later" rejections of the submission
// itself. The submit adds InternalException and QuotaExceeded.Preload on top of
// this set (preloadObjectCacheSubmitRetryCodes) and the reads add
// InternalException (preloadObjectCacheReadRetryCodes); the two additions are
// documented on those lists.
var preloadObjectCacheTransientRetryCodes = []string{"FlowControlError", "ServiceBusy", "SystemBusy", "PreloadQueueFull", "QuotaPerMinuteExceeded.Refresh"}

// preloadObjectCacheSubmitRetryCodes are the retry-later 400 answers the
// PushObjectCache submission retries: the transient set above plus the two
// codes the surface contract's error catalog declares transient with
// is_transient=true — InternalException (HTTP 400) and QuotaExceeded.Preload
// (HTTP 400) (formal review round 2, F-01, discussion 269466799; the first
// round had deliberately excluded them, discussion 267912400, and the
// completed re-review ruled the contract's transient declaration wins). A
// code-matched retry is unlimited within the submit budget, so the round-2
// F-03 fix rides along (preloadObjectCacheSubmitTracked): a budget exhausted
// while the server keeps answering these codes surfaces the business code with
// an explicit "no preload task was created" statement instead of a bare
// deadline that the outcome-unknown diagnosis would misclassify. The daily
// quota answer QuotaExceeded.Preload still spins that budget when the quota
// truly cannot recover inside it; the surfaced business code keeps the failure
// actionable, and a create timeout the caller sets bounds the wait.
var preloadObjectCacheSubmitRetryCodes = append(append([]string(nil), preloadObjectCacheTransientRetryCodes...), "InternalException", "QuotaExceeded.Preload")

// preloadObjectCacheReadRetryCodes are the retry-later 400 answers of the task
// reads (DescribeRefreshTaskById and the DescribeRefreshTasks walk): the
// transient set above plus InternalException. The reads are idempotent and
// bounded, and the CDN surface declaration marks InternalException a transient
// busy answer of these queries — the same reading the domain-verify data source
// of this package already retries (cdnDomainVerifyDataRetryCodes), so a
// business-coded busy answer no longer fails the read on the first hit
// (formal-review F-03, discussion 269331507). The submit retries the code too
// (round 2, F-01, see preloadObjectCacheSubmitRetryCodes).
var preloadObjectCacheReadRetryCodes = append(append([]string(nil), preloadObjectCacheTransientRetryCodes...), "InternalException")

// preloadObjectCacheOfflineRetryCodes are the domain-liveness answers of
// PushObjectCache. InvalidDomain.Offline is a 404, but it is not a terminal
// rejection: a domain the domain config service already reports online —
// alicloud_cdn_domain_new waits for DomainStatus online before its create
// returns — still answers offline for minutes, because the CDN task subsystem
// accepts a domain later than the domain config service (real-cloud ACC 78064:
// three freshly created test domains failed their first submit on
// InvalidDomain.Offline). The submit therefore retries the answer inside a
// bounded wait (see submitPreloadObjectCache) instead of failing on the first
// attempt, and the exhausted wait still surfaces the business code — the
// deadline error masking the code was the actual complaint of formal-review
// F-06 (discussion 267906137).
var preloadObjectCacheOfflineRetryCodes = []string{"InvalidDomain.Offline"}

// preloadObjectCacheDomainOnlineWait bounds how long the submit keeps retrying a
// domain that still answers offline: the task subsystem trails the domain config
// service by minutes, so the submit waits instead of failing on the first answer,
// but the wait is bounded so a genuinely offline domain fails within minutes
// instead of spinning the whole create budget (the unlimited-retry half of the
// F-06 complaint). The wait never exceeds the caller's remaining operation budget,
// and it bounds only the offline pauses — not the submission attempts themselves,
// which keep the caller's full timeout (formal review round 3, F-04, discussion
// 269561348). It is a var so the unit tests can shrink it.
var preloadObjectCacheDomainOnlineWait = 10 * time.Minute

// preloadObjectCacheDomainOnlineInterval is the pause between two submission
// attempts while the domain still answers offline. It is a var so the unit
// tests can shrink it.
var preloadObjectCacheDomainOnlineInterval = 10 * time.Second

// preloadObjectCacheService carries the AliyunClient for the preload-pair RPC calls.
type preloadObjectCacheService struct {
	client *client.AliyunClient
}

// newPreloadObjectCacheService builds the preload-pair service from the provider client.
func newPreloadObjectCacheService(client *client.AliyunClient) *preloadObjectCacheService {
	return &preloadObjectCacheService{client: client}
}

// preloadObjectCacheQueryBudget returns how long a single query may retry: the whole
// preloadObjectCacheQueryTimeout, or the remaining operation budget when ctx already
// carries an earlier deadline.
func preloadObjectCacheQueryBudget(ctx context.Context) time.Duration {
	timeout := preloadObjectCacheQueryTimeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < timeout {
			return remaining
		}
	}
	return timeout
}

// preloadObjectCacheIsDeadline reports whether err carries context.DeadlineExceeded.
// errs.WrapErrorf wraps without implementing Unwrap — ComplexError only exposes its
// Cause/Err fields — so errors.Is alone cannot see a deadline wrapped by the query
// layer; this walks the ComplexError chain looking for one. The query budget's
// deadline surfaces as a bare context error out of RetryWithPolicy and then travels
// wrapped in a ComplexError (formal review round 4, F-05, discussion 269591715).
func preloadObjectCacheIsDeadline(err error) bool {
	for err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return true
		}
		ce, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		if ce.Cause != nil {
			if errors.Is(ce.Cause, context.DeadlineExceeded) {
				return true
			}
			err = ce.Cause
			continue
		}
		err = ce.Err
	}
	return false
}

// preloadObjectCacheQueryDeadlinePending reports whether a describe error carrying a
// query-budget deadline should keep the create wait polling: the deadline belongs to
// the query layer, so it stays pending while the caller's context is alive and only
// propagates when the caller itself is done (formal review round 4, F-05,
// discussion 269591715).
func preloadObjectCacheQueryDeadlinePending(ctx context.Context, err error) bool {
	return ctx.Err() == nil && preloadObjectCacheIsDeadline(err)
}

// newPreloadObjectCacheSubmitRetryPolicy builds the retry policy of the
// PushObjectCache submission. The write carries no client token and is not
// idempotent, so the policy base stays NonIdempotentWritePolicy: its transport
// budget remains at zero, because a retry after a gateway-class failure (the
// submission may have reached the server while the answer did not come back)
// could submit a second preload whose task id the caller never sees — such a
// failure is instead reported with the outcome-unknown diagnosis
// (preloadObjectCacheSubmitDiagnostic, formal-review F-03, discussion
// 267912399). The 5xx budget is raised to one bounded retry (formal review
// round 2, F-02, discussion 269466804): a zero-retry 500 InternalError failed
// the create on the first answer, and the re-review ruled the create budget
// must hold at least a bounded retry for it. The residual duplicate risk of
// that single retry is the same one the retry-later 400 codes below already
// carry, and a retried 5xx whose outcome stays unknown still flows through
// preloadObjectCacheSubmitDiagnostic. The retry-later 400 answers
// (preloadObjectCacheSubmitRetryCodes) join as code-matched retries; retrying
// one can duplicate the preload of the same paths, which leaves no
// server-side resource to corrupt, so the trade-off matches the other CDN
// resources in this package. InvalidDomain.Offline is retried by the submit's
// own bounded wait (preloadObjectCacheOfflineRetryCodes), not by this policy:
// an unlimited code-matched retry would spin the whole create budget and
// surface a context deadline instead of the business code (formal-review F-06).
//
// The constructor indirection (rather than a package var) exists so
// preloadObjectCacheSubmitTracked can rebuild the policy with a test-shrunk
// join grace without touching the production instance.
func newPreloadObjectCacheSubmitRetryPolicy() helper.RetryPolicy {
	policy := helper.NonIdempotentWritePolicy()
	policy.MaxServer5xxRetries = 1
	return policy.WithExtraCodes(preloadObjectCacheSubmitRetryCodes...)
}

// preloadObjectCacheSubmitRetryPolicy is the production retry policy of the
// PushObjectCache submission; see newPreloadObjectCacheSubmitRetryPolicy.
var preloadObjectCacheSubmitRetryPolicy = newPreloadObjectCacheSubmitRetryPolicy()

// preloadObjectCacheReadRetryPolicy is the retry policy of both task reads:
// DefaultReadPolicy already retries the throttling and 5xx infra classes within
// the bounded read budget, and preloadObjectCacheReadRetryCodes adds the
// business-coded busy answers (InternalException included, formal-review F-03,
// discussion 269331507).
var preloadObjectCacheReadRetryPolicy = helper.DefaultReadPolicy().
	WithExtraCodes(preloadObjectCacheReadRetryCodes...)

// submitPreloadObjectCache submits one PushObjectCache task and returns its task id. Area
// is only sent when configured: omitted, the API pushes to the CDN acceleration region of
// the domain itself. The write carries no client token and is not idempotent, so the
// retried classes stay narrow (NonIdempotentWritePolicy with one bounded 5xx retry,
// round 2 F-02): the pre-execution throttling and transient task-submission codes are
// retried — and when the budget runs out on them, the tracked wrapper surfaces the
// business code instead of a bare deadline (round 2 F-03) — while a 5xx that survives
// its single retry fails with the outcome-unknown diagnosis, because the retry of a
// non-idempotent write cannot be unbounded. InvalidDomain.Offline is the other retried
// exception, driven by the bounded domain-online wait, because the domain config
// service reports a domain online before the task subsystem accepts it.
func (s *preloadObjectCacheService) submitPreloadObjectCache(ctx context.Context, objectPath, area string, l2Preload bool, timeout time.Duration) (string, error) {
	request := map[string]interface{}{
		"ObjectPath": objectPath,
		"L2Preload":  fmt.Sprintf("%t", l2Preload),
	}
	if area != "" {
		request["Area"] = area
	}
	response, err := preloadObjectCacheSubmitWithDomainOnlineWait(ctx, timeout, func(ctx context.Context, budget time.Duration) (map[string]interface{}, error) {
		// Bind the request to the retry budget (the F-05 pattern fixed on the
		// refresh side, discussion 267931606): an attempt still in flight when the
		// budget runs out is aborted here, and its deadline error then flows
		// through the outcome-unknown diagnosis below — instead of an abandoned
		// request surfacing as a bare context error after the caller already
		// stopped waiting for it. The tracked wrapper (formal review round 2,
		// F-03, discussion 269466811) keeps one difference from a bare
		// RetryWithPolicy: when the budget runs out between attempts — after the
		// server kept rejecting the submission with a retry-later business code —
		// it surfaces that code with an explicit "no preload task was created"
		// statement instead of the bare deadline the outcome-unknown diagnosis
		// would misclassify.
		attemptCtx, cancel := context.WithTimeout(ctx, budget)
		defer cancel()
		return preloadObjectCacheSubmitTracked(attemptCtx, budget, preloadObjectCacheSubmitRetryPolicy, func() (map[string]interface{}, error) {
			return s.client.RpcPostWithContext(attemptCtx, "Cdn", "2018-05-10", "PushObjectCache", nil, request)
		})
	})
	logs.AddDebug("PushObjectCache", response, request)
	if err != nil {
		return "", errs.WrapErrorf(err, errs.DefaultErrorMsg, objectPath, "PushObjectCache", errs.AlibabaCloudSdkGoERROR)
	}
	id, err := preloadObjectCacheCreatedTaskId(response)
	if err != nil {
		// The server already accepted this submission (2xx): an unreadable task id
		// is an outcome-unknown exit, not a plain parse error (the F-06 pattern
		// fixed on the refresh side, discussion 267931607).
		return "", preloadObjectCacheAcceptedTaskIdDiagnostic(err)
	}
	return id, nil
}

// preloadObjectCacheSubmitWithDomainOnlineWait drives the PushObjectCache submission
// attempts with the bounded InvalidDomain.Offline wait. submitOnce runs one
// policy-retried attempt with the request bound to its budget (see
// submitPreloadObjectCache). The loop keeps two separate deadlines (formal review
// round 3, F-04, discussion 269561348): the submission budget spans the caller's
// whole timeout and is what every attempt sees, while the offline wait — bounded by
// preloadObjectCacheDomainOnlineWait, clamped to the remaining timeout — bounds only
// the pauses between attempts that the domain answered offline. Capping the whole
// loop at the wait bound truncated a long create timeout to the wait itself: the
// submission attempts are not the offline wait, and a domain that only comes online
// late deserves the full budget the caller configured. It returns the successful
// response, or the final error — already carrying the domain-online, the
// budget-ran-out or the outcome-unknown diagnosis — so the caller's wrap keeps the
// business code visible. A break with no attempt dispatched can only precede the
// first submit, so the bare deadline that path answers is definitive: nothing was
// submitted.
func preloadObjectCacheSubmitWithDomainOnlineWait(ctx context.Context, timeout time.Duration, submitOnce func(ctx context.Context, budget time.Duration) (map[string]interface{}, error)) (map[string]interface{}, error) {
	submitDeadline := time.Now().Add(timeout)
	// The offline wait never exceeds the caller's remaining timeout — the wait
	// is what the message names when it ends the loop, so the clamped value is
	// the truthful one to report.
	onlineWait := preloadObjectCacheDomainOnlineWait
	if remaining := time.Until(submitDeadline); remaining < onlineWait {
		onlineWait = remaining
	}
	onlineDeadline := time.Now().Add(onlineWait)
	var lastOffline error
	// budgetRanOut marks which deadline ended the loop: the clamped wait can
	// never run past the submission budget, so a time comparison alone cannot
	// tell the two endings apart once the deadlines coincide (formal review
	// round 3, F-04, discussion 269561348).
	budgetRanOut := false
	for {
		budget := time.Until(submitDeadline)
		if budget <= 0 || ctx.Err() != nil {
			if budget <= 0 {
				budgetRanOut = true
			}
			break
		}
		response, err := submitOnce(ctx, budget)
		if err == nil {
			return response, nil
		}
		if !errs.IsExpectedErrors(err, preloadObjectCacheOfflineRetryCodes) {
			return nil, preloadObjectCacheSubmitDiagnostic(err)
		}
		// Each offline answer rejected the request before execution, so no task
		// was created and no quota was spent: pausing and submitting again is
		// safe, and the wait gives the task subsystem time to accept the domain.
		lastOffline = err
		if remaining := time.Until(onlineDeadline); remaining <= 0 {
			break
		}
		pause := preloadObjectCacheDomainOnlineInterval
		if remaining := time.Until(onlineDeadline); remaining < pause {
			pause = remaining
		}
		if err := preloadObjectCachePause(ctx, pause); err != nil {
			// The context ended mid-wait, not the wait budget: the caller sees
			// its own cancellation instead of a domain diagnosis.
			return nil, err
		}
	}
	if lastOffline == nil {
		// No attempt was ever dispatched — an iteration that ran a submit either
		// returned its outcome or recorded an offline answer, so reaching this
		// break means the budget or the caller's context was already spent before
		// the first submit. Nothing was submitted, so the deadline is definitive
		// and stays bare; the outcome-unknown diagnosis belongs to dispatched
		// attempts, whose aborted errors return through
		// preloadObjectCacheSubmitDiagnostic above (the F-05 pattern fixed on the
		// refresh side, discussion 267931606).
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, context.DeadlineExceeded
	}
	if err := ctx.Err(); err != nil {
		// The caller cancelled, not a budget: its own error outranks the offline
		// diagnosis.
		return nil, err
	}
	if budgetRanOut {
		// The submission budget — not the offline wait — ended the loop while the
		// domain still answered offline (formal review round 3, F-04, discussion
		// 269561348). Every dispatched attempt was rejected before execution, so
		// no task was created, nothing is orphaned and no quota is spent; the
		// surfaced error keeps the business code and names both facts.
		return nil, fmt.Errorf("%w; the submission budget ran out while the domain still answered offline, so no preload task was created: every attempt was rejected before execution. Raise the create timeout and apply again once the CDN task subsystem accepts the domain", lastOffline)
	}
	// The bounded offline wait ran out while the domain still answered offline. The
	// business code stays in the error instead of being replaced by a context
	// deadline (the F-06 complaint), and the message names what did and did not
	// happen: no preload task was created, so nothing is orphaned and no quota is
	// spent.
	return nil, fmt.Errorf("%w; the domain still answered offline after the bounded %s wait, so no preload task was created: the domain config service reports a domain online before the CDN task subsystem accepts it — verify the domain in the CDN console and apply again once it is accepted", lastOffline, onlineWait)
}

// preloadObjectCachePause sleeps for the given pause or until the context ends,
// whichever happens first.
func preloadObjectCachePause(ctx context.Context, pause time.Duration) error {
	timer := time.NewTimer(pause)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// preloadObjectCacheSubmitJoinGrace bounds how long
// preloadObjectCacheSubmitTracked waits for an attempt that is still in flight
// after the submission budget ran out (formal review round 2, F-03, discussion
// 269466811). It mirrors helper.callJoinGrace (the SDK waiter's
// refreshGracePeriod): long enough for a straggling answer to land and be
// judged, short enough that the caller still fails within a bounded overshoot
// of its budget. It is a var so the unit tests can shrink it.
var preloadObjectCacheSubmitJoinGrace = 30 * time.Second

// preloadObjectCacheSubmitTracked runs helper.RetryWithPolicy for one
// budget-retried PushObjectCache attempt and preserves the last business
// rejection when the budget runs out on it (formal review round 2, F-03,
// discussion 269466811). RetryWithPolicy answers a context error from three of
// its exits — before dispatching a next attempt, after abandoning an attempt
// still in flight, and when the backoff wait itself crosses the deadline — and
// none of them carries the business code. For the first and third exit the
// last dispatched attempt already completed with a definitive pre-execution
// rejection (a retry-later 400 code: RetryClassCustom, or a throttling
// answer), so the budget ran out while the server kept refusing the
// submission: no task was created, and the surfaced error keeps the business
// code and says exactly that, instead of a bare deadline that
// preloadObjectCacheSubmitOutcomeUnknown would classify as
// "the submission outcome is unknown" with import advice for a task that
// cannot exist. An attempt abandoned in flight stays outcome-unknown: the
// wrapper first joins it within preloadObjectCacheSubmitJoinGrace, and only
// rewrites the error when the straggling answer proves a pre-execution
// rejection too; any other landing (a 5xx, a transport failure, an
// undecodable response — or no landing within the grace) keeps the original
// context error, whose outcome-unknown diagnosis is the truthful reading.
// The join re-checks whether an attempt is still in flight after every
// landing signal, because a stale token from an earlier attempt's landing can
// arrive while the joined attempt is still running, and a single drain would
// end the join early and lose the straggling answer (formal review round 3,
// F-02, discussion 269561316). The rewrite also requires that no dispatched
// attempt landed with an unknown-class answer at any point — not just that
// the final answer is a pre-execution rejection (formal review round 3,
// F-03, discussion 269561330): a 500 whose bounded retry then ran out on a
// retry-later 400 still leaves the submission outcome unknown, because the
// 500's request may have reached the server while its answer never came
// back, and rewriting that history into "no task was created" would invite a
// blind re-apply that submits a second preload. Errors RetryWithPolicy
// returns as-is (a finite 5xx budget exhausted, a non-retryable 4xx) pass
// through unchanged: their classes already carry the right diagnosis.
func preloadObjectCacheSubmitTracked(ctx context.Context, budget time.Duration, policy helper.RetryPolicy, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	var mu sync.Mutex
	var lastAnswer error
	var inFlight bool
	var sawUnknown bool
	landed := make(chan struct{}, 1)
	response, err := helper.RetryWithPolicy(ctx, budget, policy, func() (map[string]interface{}, error) {
		mu.Lock()
		inFlight = true
		mu.Unlock()
		answer, callErr := call()
		mu.Lock()
		lastAnswer = callErr
		inFlight = false
		if callErr != nil && preloadObjectCacheSubmitOutcomeUnknown(callErr) {
			// An unknown-class landing — a 5xx, a gateway/transport failure, an
			// undecodable response, or an aborted attempt's deadline/cancel —
			// marks the whole submission's outcome unknown (formal review round
			// 3, F-03, discussion 269561330); see the tail below.
			sawUnknown = true
		}
		// Coalesced landing signal, never blocking: a joining reader drains at
		// most one token per re-check; later landings refilled the buffer while
		// nobody was waiting, which the post-join mutex re-read makes
		// irrelevant anyway.
		select {
		case landed <- struct{}{}:
		default:
		}
		mu.Unlock()
		return answer, callErr
	})
	if err == nil || !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		return response, err
	}
	// The budget or the caller's context ended the retry loop. An attempt may
	// still be in flight (the abandoned exit); join it within the grace before
	// deciding, so a straggling pre-execution rejection can still prove no task
	// was created. A landing token only proves some attempt landed, not that
	// the joined one did, so the loop re-checks inFlight after each token and
	// keeps waiting while an attempt is still in flight (formal review round 3,
	// F-02, discussion 269561316).
	if busy := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return inFlight
	}(); busy {
		timer := time.NewTimer(preloadObjectCacheSubmitJoinGrace)
		defer timer.Stop()
		for busy {
			select {
			case <-landed:
				busy = func() bool {
					mu.Lock()
					defer mu.Unlock()
					return inFlight
				}()
			case <-timer.C:
				return response, err
			}
		}
	}
	// Read the landed answer under the mutex. The classification runs on the
	// last completed attempt; the pre-execution classes are the retry-later
	// business codes (Custom, the ExtraRetryable code matches) and the
	// throttling answers — both are the server refusing the submission before
	// executing it, so no task can exist behind them.
	answer := func() error {
		mu.Lock()
		defer mu.Unlock()
		return lastAnswer
	}()
	if answer == nil {
		// No attempt ever dispatched — the budget ended before the first submit.
		// Nothing was submitted and nothing was rejected either, so the bare
		// context error stands.
		return response, err
	}
	if unknown := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return sawUnknown
	}(); !unknown {
		switch helper.ClassifyRetryError(answer, policy.ExtraRetryable) {
		case helper.RetryClassCustom, helper.RetryClassThrottling:
			return response, fmt.Errorf("%w; the submission budget ran out while the server kept rejecting the submission with this answer, so no preload task was created: the request never reached execution. Fix the reported condition or raise the create timeout and apply again", answer)
		}
	}
	// The last answer is a 5xx, a transport failure or an undecodable response —
	// or some dispatched attempt landed with such an answer before a later one
	// was rejected pre-execution (formal review round 3, F-03, discussion
	// 269561330): the request may have reached the server while the answer did
	// not come back, so the original context error keeps the outcome-unknown
	// reading.
	return response, err
}

// preloadObjectCacheSubmitDiagnostic wraps a failed PushObjectCache submission whose
// class leaves the outcome unknown — the 5xx and gateway/transport failures whose
// retry the NonIdempotentWritePolicy refuses, a response that could not be decoded,
// and a deadline or cancellation that aborted a dispatched attempt — with the
// diagnosis and the reconciliation path (formal-review F-03, discussion 267912399,
// with the deadline/cancel class added by the F-05 pattern fixed on the refresh
// side, discussion 267931606): the request may have reached the server while the
// answer did not come back, so a preload task may exist whose id the caller never
// sees, and a blind re-apply would submit a second preload and spend quota. A 4xx
// business rejection is definitive (the task was not created) and passes through
// unchanged.
func preloadObjectCacheSubmitDiagnostic(err error) error {
	if !preloadObjectCacheSubmitOutcomeUnknown(err) {
		return err
	}
	return fmt.Errorf("%w; the submission outcome is unknown: the request may have reached the server while the answer did not come back, so a preload task may exist whose id was never seen. Before applying again, list the recent preload tasks with the data source alicloud_cdn_preload_object_caches filtered by object_path (and a start_time around now) and import the task id if one exists; a blind re-apply submits a second preload and spends quota", err)
}

// preloadObjectCacheSubmitOutcomeUnknown reports whether a failed submission means
// "no usable answer came back" rather than "the server rejected the submission":
// a 5xx answer, a gateway/transport failure or an undecodable response may mean
// the request was applied while the answer never arrived, while a 4xx answer
// proves the task was not created. A deadline or cancellation only ever escapes
// submitOnce after an attempt was dispatched — the loop checks the budget and the
// caller's context before each submit — so it belongs to the unknown class too:
// the abort says the caller stopped waiting, not that the server never received
// the request (the F-05 pattern fixed on the refresh side, discussion 267931606).
func preloadObjectCacheSubmitOutcomeUnknown(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassServer5xx, helper.RetryClassTransientInfra:
		return true
	}
	return errors.Is(err, client.ErrUnreadableResponse)
}

// preloadObjectCacheCreatedTaskId reads the task id out of a PushObjectCache response.
// The API answers a single PushTaskId for the one path this resource submits. A batch
// submission (a newline-separated ObjectPath) would answer a comma-separated id list
// whose tasks this resource cannot track; the object_path validator rejects that form at
// plan time, and this check is the defensive backstop for any other contract violation
// that still slips a composite id through.
func preloadObjectCacheCreatedTaskId(response map[string]interface{}) (string, error) {
	raw, ok := response["PushTaskId"]
	if !ok || raw == nil {
		return "", fmt.Errorf("the PushObjectCache response carries no PushTaskId")
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("the PushObjectCache PushTaskId is not a string")
	}
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("the PushObjectCache response carries an empty PushTaskId")
	}
	if strings.Contains(trimmed, ",") {
		return "", fmt.Errorf("the PushObjectCache response carries the composite PushTaskId %q: this resource tracks exactly one task, and a composite id means the request carried more than one path", trimmed)
	}
	return trimmed, nil
}

// preloadObjectCacheAcceptedTaskIdDiagnostic wraps the unusable-task-id error of a
// PushObjectCache answer the server already accepted (the F-06 pattern fixed on the
// refresh side, discussion 267931607): a 2xx whose PushTaskId is missing, mistyped,
// empty or composite leaves the task — if one was created — outside Terraform state
// with no id to track, the same outcome-unknown class as a 5xx whose answer never
// came back, and it must carry the same reconciliation guidance instead of
// surfacing as a bare parse error: a blind re-apply would submit a second preload
// of the same paths and spend quota.
func preloadObjectCacheAcceptedTaskIdDiagnostic(err error) error {
	return fmt.Errorf("%w; the submission was accepted, but its answer carries no single usable PushTaskId, so the task id is unknown: a preload task may exist outside Terraform state. Before applying again, list the recent preload tasks with the data source alicloud_cdn_preload_object_caches filtered by object_path (and a start_time around now) and import the task id if one exists; a blind re-apply submits a second preload and spends quota", err)
}

// describePreloadTask queries DescribeRefreshTaskById for the task this resource tracks.
// The query can only filter by TaskId, and the CDN task store hands one TaskId to every
// preload submitted for the same domain within the same second, so the answer can carry
// several rows: whenever the caller knows the object path it submitted, the row for this
// resource is re-identified by the TaskId+ObjectPath pair (and must be a preload row)
// instead of the first row the API happened to order first. It returns (nil, nil) when
// the id answers no row or only rows of another object type: the API keeps task history
// only for a bounded window, and an id outside it (or whose row for this path is outside
// it) is a gone resource. An empty objectPath is the import case — only the id is known
// — so the row must be a preload row (an all-refresh id errors, see
// preloadObjectCacheSelectRow) and more than one preload row (several distinct paths,
// or duplicate rows of one path) makes the import ambiguous, which is an error rather
// than a guess. A live id whose preload rows all answer other paths fails with
// errPreloadObjectCachePathMismatch instead (F-03).
func (s *preloadObjectCacheService) describePreloadTask(ctx context.Context, id, objectPath string) (map[string]interface{}, error) {
	budget := preloadObjectCacheQueryBudget(ctx)
	if budget <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, context.DeadlineExceeded
	}
	request := map[string]interface{}{"TaskId": id}
	// Bind the read request to the retry budget (formal review round 3, F-05,
	// discussion 269561360 — the same pattern the submit side adopted in round 2
	// and the refresh side before that, discussion 267931606): an attempt still in
	// flight when the budget runs out is aborted here, and its deadline error
	// flows through the budget-aware exits of RetryWithPolicy — instead of an
	// abandoned request surfacing as a bare context error after the retry loop
	// already gave up on it.
	attemptCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	response, err := helper.RetryWithPolicy(attemptCtx, budget, preloadObjectCacheReadRetryPolicy, func() (map[string]interface{}, error) {
		return s.client.RpcGetWithContext(attemptCtx, "Cdn", "2018-05-10", "DescribeRefreshTaskById", request, nil)
	})
	logs.AddDebug("DescribeRefreshTaskById", response, request)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DescribeRefreshTaskById", errs.AlibabaCloudSdkGoERROR)
	}
	rows, err := preloadObjectCacheTaskRows(response)
	if err != nil {
		return nil, err
	}
	return preloadObjectCacheSelectRow(rows, id, objectPath)
}

// errPreloadObjectCachePathMismatch marks the poll answer "the id is live but answers
// rows for other object paths": the waiter maps it to pending (a just-submitted task can
// trail its same-second siblings in visibility, and the row usually appears before the
// create budget runs out), while Read and Update surface it as an explicit error — the
// id is not the tracked task, so removing the resource would break the tracked task out
// of the state and the next apply would re-submit it (formal-review F-03, discussion
// 267906124).
var errPreloadObjectCachePathMismatch = errors.New("the CDN task id answered rows for other object paths")

// preloadObjectCacheSelectRow picks this resource's row out of a DescribeRefreshTaskById
// answer. The task this resource tracks always has object type preload — the resource
// submits PushObjectCache and nothing else — so rows of the id that answer another type
// (refresh tasks share the task store and the id space) are dropped from every
// identification instead of being adopted (formal-review F-04, discussion 267906131).
// objectPath re-identifies the row when the CDN task store shared the TaskId with
// same-second sibling preloads (P1-03, discussion 267964869): the submitted path is
// matched exactly first and only then against the server's scheme-prefix echo of a
// scheme-less submission, with several candidates in either pass an explicit ambiguity
// error rather than an order-dependent pick. An empty objectPath is the import case,
// where the row must be a preload row and exactly one preload row resolves the import:
// several distinct paths, or duplicate rows of one path, cannot be resolved to one row
// (formal-review F-04, discussion 269331527).
func preloadObjectCacheSelectRow(rows []interface{}, id, objectPath string) (map[string]interface{}, error) {
	matched := make([]map[string]interface{}, 0, 1)
	for _, raw := range rows {
		row, ok := raw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("reading DescribeRefreshTaskById: a task row is not an object")
		}
		rowId, err := preloadObjectCacheRowTaskId(row)
		if err != nil {
			return nil, err
		}
		if rowId == id {
			matched = append(matched, row)
		}
	}
	if len(matched) == 0 {
		return nil, nil
	}
	if objectPath == "" {
		// Import: only the id is known, but the imported resource is a preload
		// resource, so the row must be a preload row (P1-03 of the dual review moved
		// here from the resource Read: refresh tasks answer the same API).
		preloadRows := make([]map[string]interface{}, 0, len(matched))
		objectTypes := make([]string, 0, len(matched))
		for _, row := range matched {
			if preloadObjectCacheRowIsPreload(row) {
				preloadRows = append(preloadRows, row)
			} else if objectType, ok := row["ObjectType"].(string); ok && objectType != "" {
				objectTypes = append(objectTypes, objectType)
			}
		}
		if len(preloadRows) == 0 {
			return nil, fmt.Errorf("the CDN task %s has object type %s, not a preload task: only preload task ids can be imported into %s. Refresh task ids belong to alicloud_cdn_refresh_object_cache.", id, strings.Join(objectTypes, ", "), cdnPreloadObjectCacheTypeName)
		}
		// One preload row resolves the import; anything more — several distinct
		// paths, or duplicate rows of one path (a same-second resubmission shares
		// the task id) — cannot be told apart, so the import fails explicitly
		// instead of adopting whichever row came first (formal-review F-04,
		// discussion 269331527: adopting one row let the import pass while every
		// later Read failed the same-second ambiguity, so the ambiguity belongs
		// at the import boundary).
		if len(preloadRows) > 1 {
			paths := make([]string, 0, len(preloadRows))
			for _, row := range preloadRows {
				path, _ := row["ObjectPath"].(string)
				paths = append(paths, path)
			}
			sort.Strings(paths)
			return nil, fmt.Errorf("the CDN task id %s is shared by %d preload rows (%s); import cannot tell them apart, so such an id cannot be imported: recreate the preload with this resource instead", id, len(preloadRows), strings.Join(paths, ", "))
		}
		return preloadRows[0], nil
	}
	// The submitted path re-identifies the row in two passes (P1-03, discussion
	// 267964869): a full-path exact match first, then — only when no row echoes the
	// exact path — the `http://`-prefixed echo of a scheme-less submission. Each pass
	// resolves only a single matching row: the task store hands one TaskId to every
	// same-second preload of the same domain, so the id can answer several rows that
	// all match the path (two resubmissions of the same path), and an
	// order-dependent pick among them could report a sibling's success for this
	// task's wait. Several candidates are therefore an explicit ambiguity error, and
	// the exact pass keeps a scheme-carrying submission pinned to its own row
	// regardless of what its siblings echo; an explicitly https-carrying row is a
	// different submission, not the echo of a scheme-less one (formal-review F-01,
	// discussion 269218130).
	exact := make([]map[string]interface{}, 0, 1)
	echoed := make([]map[string]interface{}, 0, 1)
	for _, row := range matched {
		if !preloadObjectCacheRowIsPreload(row) {
			continue
		}
		path, _ := row["ObjectPath"].(string)
		if path == objectPath {
			exact = append(exact, row)
			continue
		}
		if preloadObjectCacheObjectPathEchoes(objectPath, path) {
			echoed = append(echoed, row)
		}
	}
	if len(exact) == 1 {
		return exact[0], nil
	}
	if len(exact) > 1 {
		return nil, fmt.Errorf("locating the CDN preload task %s: the id answers several preload rows carrying object_path %s, so the tracked row cannot be told apart from a same-second resubmission of the same path; the wait fails instead of reporting one of the siblings' status", id, objectPath)
	}
	if len(echoed) == 1 {
		return echoed[0], nil
	}
	if len(echoed) > 1 {
		// Every echoed row carries the same `http://`-prefixed echo of the one
		// scheme-less submission (formal-review F-01, discussion 269218130), so
		// several echoed rows are same-second resubmissions of that path — the
		// same shape the exact pass above answers with the same error. A
		// scheme-carrying sibling never reaches this branch: an explicitly
		// https-carrying row is a different submission, not the echo of a
		// scheme-less one.
		repeated := "http://" + objectPath
		return nil, fmt.Errorf("locating the CDN preload task %s: the id answers several preload rows echoing the scheme-less object_path %s, and %s is echoed by more than one row (a same-second resubmission of the same path shares the task id), so the tracked row cannot be told apart; the wait fails instead of reporting one of the siblings' status. Submitting the object_path with its scheme pins the task only when exactly one row echoes that scheme-qualified path, so a path echoed by duplicate rows cannot be pinned: check the task status in the CDN console, or recreate the preload for a task id of its own", id, objectPath, repeated)
	}
	// The id still answers rows, but none of them is a preload row for the path this
	// resource submitted. Two readings: every surviving row answers another object type
	// — the tracked preload fell out of the history window while same-second refresh
	// siblings of the shared id stayed — which is the same gone resource the caller
	// already handles for a fully missing id; or preload rows survive for other paths,
	// a same-second sibling share of the id, in which case the id is live but not the
	// tracked task, and the caller must fail explicitly instead of removing the
	// resource (errPreloadObjectCachePathMismatch, formal-review F-03).
	for _, row := range matched {
		if preloadObjectCacheRowIsPreload(row) {
			return nil, fmt.Errorf("locating the CDN preload task %s: %w, none carries object_path %s; the tracked task may have fallen out of the task history window while a same-second sibling task stayed, or the state holds a wrong id or path", id, errPreloadObjectCachePathMismatch, objectPath)
		}
	}
	return nil, nil
}

// preloadObjectCacheObjectPathEchoes reports whether an echoed task-row ObjectPath is
// the object path this resource submitted. The server normalizes the echo: a path
// submitted without a URL scheme comes back prefixed with `http://` (the live
// reproduction behind formal-review F-01), so the comparison accepts the submitted
// value plus the `http://`-prefixed echo. An explicitly `https://`-carrying row is a
// different submission (a same-second sibling of the shared task id), not the echo of
// a scheme-less one (formal-review F-01, discussion 269218130): treating it as an echo
// made the resource adopt a sibling's row and made the plan modifier normalize an
// https state it should have replaced. Nothing else is normalized — a different host,
// path or scheme stays a non-match.
func preloadObjectCacheObjectPathEchoes(submitted, echoed string) bool {
	return echoed == submitted ||
		echoed == "http://"+submitted
}

// preloadObjectCacheObjectPathHasScheme reports whether an object path carries a URL
// scheme, so the data source's server-side ObjectPath filter can send the same
// scheme-qualified form the task rows carry instead of the scheme-less form the
// server rejects (formal-review F-05, discussion 269218162). The check is
// case-insensitive (formal review round 2, F-05, discussion 269466827): the
// server accepts a mixed-case scheme in a submission and echoes it back as
// written, so `HTTP://…` is a scheme-carrying path, and judging it scheme-less
// would double-prefix the filter value (`http://HTTP://…`) and match nothing.
func preloadObjectCacheObjectPathHasScheme(objectPath string) bool {
	lower := strings.ToLower(objectPath)
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://")
}

// preloadObjectCacheObjectPathFilterValue is the ObjectPath value the data source's
// DescribeRefreshTasks filter sends: the task store echoes a scheme-less submission
// with an `http://` prefix (formal-review F-01) and rejects a scheme-less filter
// value with 400 InvalidParams, so a scheme-less filter value is normalized to the
// `http://`-prefixed echo form the rows carry. Only that echo is the scheme-less
// submission's row; an explicitly https-carrying row is a different submission.
// A scheme-carrying value passes through unchanged — including a mixed-case one
// (round-2 F-05): the server matches the filter against the row's own
// case-preserved echo, so rewriting the case here would break the match.
func preloadObjectCacheObjectPathFilterValue(objectPath string) string {
	if preloadObjectCacheObjectPathHasScheme(objectPath) {
		return objectPath
	}
	return "http://" + objectPath
}

// preloadObjectCachePendingRow is the placeholder a waiter poll returns while the task
// row is not yet visible in the task store. The SDK waiter counts a nil poll result as
// not-found and aborts after NotFoundChecks (20 by default) empty polls — long before
// the create budget runs out — so the missing-row case must answer non-nil with the
// pending state "" to keep waiting (formal-review F-01). The waiter only ever casts and
// forwards the placeholder; nothing mutates it.
var preloadObjectCachePendingRow = map[string]interface{}{}

// preloadObjectCacheRowIsPreload reports whether a DescribeRefreshTaskById row is a
// preload task. Refresh tasks (file, directory, regex) share the same task store and
// id space, so a refresh task id imported into this resource must be rejected instead
// of silently adopting a task the resource can never have created.
func preloadObjectCacheRowIsPreload(row map[string]interface{}) bool {
	objectType, _ := row["ObjectType"].(string)
	return strings.TrimSpace(strings.ToLower(objectType)) == "preload"
}

// preloadObjectCacheTaskRows extracts the task array out of a DescribeRefreshTaskById
// response. A missing or null Tasks key reads as zero rows, not as a broken answer: the
// published error catalog of DescribeRefreshTaskById carries only 400 parameter errors
// and 429 throttling — there is no not-found business code — so an envelope without
// Tasks is how the API answers "no task for this id" (formal-review F-02, discussion
// 267906121; the sibling list API DescribeRefreshTasks behaves the same way). A Tasks
// value of the wrong type is still a decode regression and errors.
func preloadObjectCacheTaskRows(response map[string]interface{}) ([]interface{}, error) {
	raw, ok := response["Tasks"]
	if !ok || raw == nil {
		return nil, nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("reading DescribeRefreshTaskById: the response Tasks is not an array")
	}
	return rows, nil
}

// preloadObjectCacheRowTaskId validates the identity of one task row.
func preloadObjectCacheRowTaskId(object map[string]interface{}) (string, error) {
	value, ok := object["TaskId"]
	if !ok || value == nil {
		return "", fmt.Errorf("reading a CDN preload task: the row carries no TaskId")
	}
	id, ok := value.(string)
	if !ok || id == "" {
		return "", fmt.Errorf("reading a CDN preload task: the row TaskId is not a non-empty string")
	}
	return id, nil
}

// preloadObjectCacheStateRefreshFunc polls one task's Status. The object path
// re-identifies the row among same-second sibling preloads sharing the TaskId, matching
// modulo the server's scheme-prefix echo normalization. A fail state aborts the wait; a
// missing row answers the placeholder with state "" so the caller's wait keeps pending
// for the whole create budget instead of tripping the SDK waiter's not-found counter
// while the task is not yet visible. A path-mismatch answer (the id is live but its
// preload rows answer other paths) also stays pending: a just-submitted task can trail
// its same-second siblings in visibility, and the row usually appears before the create
// budget runs out (formal-review F-03) — when the budget does run out, the deadline
// error is the truthful answer for that failure mode. A query-budget deadline of the
// describe itself is also not a create-layer answer: while the caller's context is
// alive the poll stays pending and the wait keeps polling within the create budget
// instead of the 1min sub-budget failing the wait (formal review round 4, F-05,
// discussion 269591715).
func (s *preloadObjectCacheService) preloadObjectCacheStateRefreshFunc(ctx context.Context, id, objectPath string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := s.describePreloadTask(ctx, id, objectPath)
		if err != nil {
			if errors.Is(err, errPreloadObjectCachePathMismatch) {
				return preloadObjectCachePendingRow, "", nil
			}
			// A query-budget deadline is a query-layer condition, not a
			// create-layer one: when the caller's context is still alive the
			// wait keeps polling within the create budget instead of the 1min
			// sub-budget escalating into a create-level deadline that fails the
			// wait while the task id is already in state (formal review round 4,
			// F-05, discussion 269591715). The caller's own cancellation or
			// deadline still propagates as-is below.
			if preloadObjectCacheQueryDeadlinePending(ctx, err) {
				return preloadObjectCachePendingRow, "", nil
			}
			return nil, "", err
		}
		if object == nil {
			return preloadObjectCachePendingRow, "", nil
		}
		current := ""
		if value, ok := object["Status"]; ok && value != nil {
			if text, ok := value.(string); ok {
				current = text
			} else {
				current = fmt.Sprint(value)
			}
		}
		for _, failState := range []string{"Timeout", "Canceled", "Failed"} {
			if current == failState {
				return object, current, fmt.Errorf("the CDN preload task %s (%s) reached fail state %q", id, objectPath, current)
			}
		}
		return object, current, nil
	}
}

// waitPreloadObjectCacheComplete polls the task until Status becomes Complete. The
// object path re-identifies the row among same-second sibling preloads sharing the
// TaskId. The submit answer is already pending at that point, so "" (not yet visible)
// and Refreshing (executing) both keep the wait alive, and a row that never becomes
// visible fails on the exhausted create budget instead of the SDK waiter's early
// not-found counter.
func (s *preloadObjectCacheService) waitPreloadObjectCacheComplete(ctx context.Context, id, objectPath string, timeout time.Duration) (map[string]interface{}, error) {
	stateConf := &retry.StateChangeConf{
		Pending:    []string{"", "Refreshing"},
		Target:     []string{"Complete"},
		Refresh:    s.preloadObjectCacheStateRefreshFunc(ctx, id, objectPath),
		Timeout:    timeout,
		Delay:      5 * time.Second,
		MinTimeout: 3 * time.Second,
	}
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	if object, ok := raw.(map[string]interface{}); ok {
		return object, nil
	}
	return nil, fmt.Errorf("waiting for the CDN preload task %s to complete: the final poll returned no task", id)
}

// listPreloadTasks walks DescribeRefreshTasks for the data source. ObjectType is pinned
// to preload on every request, which is also what makes the Status filter legal (the API
// requires ObjectType whenever Status is set); ObjectPath, Status, StartTime and EndTime
// map 1:1 onto the request. Rows from every page are concatenated; the walk stops when
// the raw collected count reaches a readable TotalCount or, while no page has answered a
// readable count, a short page arrives, and preloadObjectCacheMaxPages bounds it either
// way. Reaching the page bound without a completing signal is an error, not a silent
// prefix: the data source would otherwise report a truncated list as the whole answer.
// The collected rows are deduplicated by their identity key (TaskId + ObjectType +
// ObjectPath — formal-review F-08, discussion 267912402, with the type added by the
// F-01 pattern fixed on the refresh side, discussion 267931604): the walk's
// server-side filters can shift between page requests (a task completing changes the
// Status filter's answer mid-walk), and without dedup a row that wanders across a
// page boundary is collected twice — answering the data source with duplicate
// entries. The completion count, in turn, must use the raw row count: TotalCount is
// the server's raw-row basis, and the server keeps two rows for two identical
// same-second submissions of the same path and type, so a unique-count basis would
// never reach it and the walk would run to its page bound and error out on a
// healthy answer. The key is validated the same way the data source later reads
// each row, so a malformed row still fails the read instead of being silently
// skipped.
//
// The raw-count completion still has ways to lie on a newest-first, offset-paged list
// that changes mid-walk, so the walk reads the list in complete rounds and only ever
// returns one consistent round (P1-02, discussion 267964851; the growth half is
// formal review F-08's residual, discussion 267938758). Tasks submitted while the
// walk is between pages land at the head — above page 1's already-fetched window —
// and the offset pages ahead re-cover old rows, which still count toward the raw
// collected count, so the walk could reach TotalCount and end "complete" with the
// newest tasks silently missing. Tasks leaving the server-side filter mid-walk (a
// Refreshing task completes and drops out of a Status filter) shift the offset
// window the other way: the count shrinks, later pages slide up, and stale rows
// from earlier pages survive in a cross-round answer. The fix is one round per
// read: every round restarts with a fresh answer, a fresh deduplication set and a
// fresh count baseline (P1-02), restarts whenever a page answers a TotalCount that
// differs from the round's first page — grew or shrank (P1-01: the count must be
// each page's own answer, not the highest ever seen, or a shrinking list can never
// satisfy the old maximum and the walk pages to its bound collecting nothing) — and
// verifies the first page's boundary once more before returning — the whole page's
// ordered rows, not just its head — because a stable count can still hide a head
// insertion paired with a tail removal (the offset moved while the count stayed
// put), and an insertion into the middle of an already-fetched page hides the same
// way (formal review F-06, discussion 269447764): the pages after the insertion
// re-cover rows the round already collected, the deduplication drops them, and the
// round would answer a row short of the truth with no error. The re-coverage a
// drift produces and the server's same-second twin rows look alike on the page that
// carries them, so a cross-page duplicate alone cannot decide between the two: the
// round re-reads the page that first answered the duplicated key and compares its
// whole ordered key sequence — a drifted page no longer answers the rows the round
// fetched from it, a twin page still does. A page answering an explicit TotalCount of
// zero while still returning rows is a contradiction between the count basis and
// the page and restarts the same way, while an explicit zero with an empty page
// completes: the answer is empty. Restarts are bounded by
// preloadObjectCacheListWalkAttempts, and a list that keeps changing across every
// round ends the read with an explicit error instead of a truncated or stale
// answer; the count signals need a readable count, so while no page answers one
// the short-page rule keeps deciding on its own.
func (s *preloadObjectCacheService) listPreloadTasks(ctx context.Context, objectPath, status, startTime, endTime string) ([]interface{}, error) {
	fetchPage := func(ctx context.Context, page int) (map[string]interface{}, error) {
		request := map[string]interface{}{
			"PageNumber": page,
			"PageSize":   preloadObjectCachePageSize,
			"ObjectType": "preload",
		}
		if objectPath != "" {
			request["ObjectPath"] = preloadObjectCacheObjectPathFilterValue(objectPath)
		}
		if status != "" {
			request["Status"] = status
		}
		if startTime != "" {
			request["StartTime"] = startTime
		}
		if endTime != "" {
			request["EndTime"] = endTime
		}
		// Bind the page request to its own retry budget (formal review round 3,
		// F-06, discussion 269561370 — the F-05 pattern, discussions 267931606 and
		// 269561360, applied to the page fetch): an attempt still in flight when
		// the page budget runs out is aborted here, and its deadline error flows
		// through the budget-aware exits of RetryWithPolicy — instead of an
		// abandoned request surfacing as a bare context error after the retry
		// loop already gave up on it.
		budget := preloadObjectCacheQueryBudget(ctx)
		attemptCtx, cancel := context.WithTimeout(ctx, budget)
		defer cancel()
		response, err := helper.RetryWithPolicy(attemptCtx, budget, preloadObjectCacheReadRetryPolicy, func() (map[string]interface{}, error) {
			return s.client.RpcGetWithContext(attemptCtx, "Cdn", "2018-05-10", "DescribeRefreshTasks", request, nil)
		})
		logs.AddDebug("DescribeRefreshTasks", response, request)
		if err != nil {
			return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_cdn_preload_object_caches", "DescribeRefreshTasks", errs.AlibabaCloudSdkGoERROR)
		}
		return response, nil
	}
	return preloadObjectCacheListWalk(ctx, fetchPage)
}

// preloadObjectCachePageFetcher answers one DescribeRefreshTasks page: the raw response
// map of the request for that page number. The production fetcher wraps the retry
// policy, so it returns transport-shaped errors the walk propagates as-is.
type preloadObjectCachePageFetcher func(ctx context.Context, page int) (map[string]interface{}, error)

// preloadObjectCacheListWalk drives the DescribeRefreshTasks pagination: it reads the
// list in complete rounds through fetchPage — each round with its own answer, dedup
// set, count baseline and boundary recheck, per the rules described on
// listPreloadTasks — and returns the first consistent round, or an explicit error.
// The whole walk runs under preloadObjectCacheListWalkTotalBudget: the budget is
// clamped to the caller's deadline when it carries one, every round, page fetch and
// recheck runs on the budget's context, and preloadObjectCacheQueryBudget shrinks a
// page's own budget to the remaining total. A total that runs out while the caller
// is still alive ends the read with an explicit error instead of an unbounded read
// (formal review round 4, F-06, discussion 269591725).
func preloadObjectCacheListWalk(ctx context.Context, fetchPage preloadObjectCachePageFetcher) ([]interface{}, error) {
	budget := preloadObjectCacheListWalkTotalBudget
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < budget {
			budget = remaining
		}
	}
	walkCtx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	for attempt := 1; attempt <= preloadObjectCacheListWalkAttempts; attempt++ {
		rows, restart, err := preloadObjectCacheListWalkRound(walkCtx, fetchPage)
		if err != nil {
			// The caller's own cancellation or deadline surfaces as-is; only the
			// walk's total running out while the caller is still alive is
			// rewritten into the explicit budget error.
			if ctx.Err() == nil && walkCtx.Err() != nil && preloadObjectCacheIsDeadline(err) {
				return nil, fmt.Errorf("listing CDN preload tasks for alicloud_cdn_preload_object_caches: the read exceeded its total budget of %s (the pages, boundary and drift rechecks together); narrow the object_path/status/start_time/end_time filters, or read again once the task history settles", budget)
			}
			return nil, err
		}
		if !restart {
			return rows, nil
		}
	}
	return nil, fmt.Errorf("listing CDN preload tasks for alicloud_cdn_preload_object_caches: the task list kept changing across %d walk attempts (the TotalCount grew or shrank, or the page boundary moved, while the list was being read); read again once the submissions settle, or narrow the start_time/end_time window", preloadObjectCacheListWalkAttempts)
}

// preloadObjectCacheListWalkRound reads the task list once, from page 1 to a completing
// signal, with the round-local answer, deduplication set and count baseline (P1-02,
// discussion 267964851: state carried across rounds kept tasks that had left the
// server-side filter and stale statuses of tasks whose rows were re-read). It returns
// restart=true when the list shifted mid-read — a page answering a TotalCount that
// differs from the round's first page, an explicit zero contradicting the page's own
// rows, a page running out of rows while the count still claims more, a re-verified
// earlier page no longer answering the rows the round collected from it, or the
// boundary recheck finding page 1 moved — so the caller restarts from page 1 with
// fresh state.
func preloadObjectCacheListWalkRound(ctx context.Context, fetchPage preloadObjectCachePageFetcher) (rows []interface{}, restart bool, err error) {
	rows = make([]interface{}, 0)
	// seen maps each row's identity key to the page that first answered it: the
	// deduplication set, and — formal review F-06, discussion 269447764 — the page
	// a later duplicate must be verified against before the round accepts it.
	seen := make(map[string]int)
	// pageKeys remembers each fetched page's ordered identity keys for the drift
	// re-checks below.
	pageKeys := make(map[int][]string)
	// The completion count is the raw page-row count — the server's TotalCount basis
	// (see the listPreloadTasks comment) — while the answer itself keeps the
	// deduplicated rows.
	collected := 0
	// baseline is this round's first readable TotalCount; totalCount is the latest
	// readable one, and countReadable remembers whether any page answered a count at
	// all (a missing count and an explicit zero decide the walk differently — P1-01,
	// discussion 267964828).
	baseline := -1
	totalCount := 0
	countReadable := false
	for page := 1; page <= preloadObjectCacheMaxPages; page++ {
		if err := ctx.Err(); err != nil {
			return nil, false, err
		}
		budget := preloadObjectCacheQueryBudget(ctx)
		if budget <= 0 {
			if err := ctx.Err(); err != nil {
				return nil, false, err
			}
			return nil, false, context.DeadlineExceeded
		}
		response, err := fetchPage(ctx, page)
		if err != nil {
			return nil, false, err
		}
		pageRows, err := preloadObjectCacheListRows(response)
		if err != nil {
			return nil, false, err
		}
		fresh, keys, revisits, err := preloadObjectCacheCollectPageRows(pageRows, seen, page)
		if err != nil {
			return nil, false, err
		}
		rows = append(rows, fresh...)
		pageKeys[page] = keys
		collected += len(pageRows)
		// A row re-observed on a later page is either a genuine twin the server
		// answered twice or the offset window drifting under the read (F-06,
		// discussion 269447764): the re-coverage a middle insertion with a tail
		// removal produces looks exactly like a twin pair straddling the page
		// boundary, so the duplicate alone cannot decide. The page that first
		// answered the key can: a drifted list no longer answers that page's rows
		// in the order the round fetched them, while a stable twin list does.
		// Re-read it and compare. Every fetch that re-observes an earlier page's
		// key re-verifies that page (formal review round 3, F-07, discussion
		// 269561377): memoizing a page as verified after its first re-read let a
		// later duplicate of the same page skip the re-check, and a page that
		// drifted after its first verification — a mixed-round answer in the
		// making — passed silently. Several re-observed keys in one fetch can name
		// the same earlier page; each implicated page is re-read once per fetch,
		// not once per duplicate.
		implicated := make(map[int]bool)
		for _, earlier := range revisits {
			if implicated[earlier] {
				continue
			}
			implicated[earlier] = true
			drifted, err := preloadObjectCachePageDrifted(ctx, fetchPage, earlier, pageKeys[earlier])
			if err != nil {
				return nil, false, err
			}
			if drifted {
				return nil, true, nil
			}
		}
		count, present, err := preloadObjectCacheListTotalCount(response)
		if err != nil {
			return nil, false, err
		}
		if present {
			if baseline < 0 {
				baseline = count
			} else if count != baseline {
				// The list changed under the read: it either gained tasks (the new
				// rows sit at the head, above the pages still to fetch, so pressing
				// on would satisfy the raw count with re-covered old rows and end the
				// walk with the newest tasks missing — formal review F-08, discussion
				// 267938758) or lost tasks to the server-side filter (their departure
				// shifts every later page's offset window, and rows collected before
				// the change no longer belong to the answer — P1-01, discussion
				// 267964828, where keeping the historical maximum made the walk page
				// to its bound collecting nothing). Either way the round is unusable:
				// restart from page 1 with fresh state.
				return nil, true, nil
			}
			totalCount = count
			countReadable = true
		}
		if countReadable && totalCount == 0 && len(pageRows) > 0 {
			// The page carries rows while the count claims none: the count basis and
			// the page contradict each other, so the round cannot be trusted either.
			return nil, true, nil
		}
		if countReadable && len(pageRows) == 0 && collected < totalCount {
			// The pages ran out of rows while the count still claims more (P1-02,
			// discussion 267964851): the offset window drifted under the read, and
			// pressing on to the page bound would collect nothing and end in a bound
			// error with no diagnosis. Restart instead; a list that keeps failing the
			// same way across every attempt ends with the changed-list error.
			return nil, true, nil
		}
		if preloadObjectCachePageComplete(totalCount, countReadable, collected, len(pageRows)) {
			// Before returning the round, re-read page 1 and confirm the boundary
			// (P1-02, discussion 267964851): the offset window can move even while the
			// count stays constant — a head insertion paired with a tail removal —
			// and the re-covered rows still satisfy the raw count. Only the head row
			// used to be compared, which let an insertion into the middle of page 1
			// pass; the whole page's ordered keys are compared now (F-06, discussion
			// 269447764).
			shifted, err := preloadObjectCacheBoundaryShifted(ctx, fetchPage, baseline, pageKeys[1], len(rows))
			if err != nil {
				return nil, false, err
			}
			if shifted {
				return nil, true, nil
			}
			return rows, false, nil
		}
	}
	return nil, false, fmt.Errorf("listing CDN preload tasks for alicloud_cdn_preload_object_caches: the walk reached its %d-page bound with %d tasks collected (TotalCount %d) without a completing short page or count; narrow the object_path or the start_time/end_time window and read again", preloadObjectCacheMaxPages, len(rows), totalCount)
}

// preloadObjectCacheBoundaryShifted re-reads page 1 and reports whether the list's head
// moved since the round started: a different TotalCount, a flip between an empty and a
// non-empty page, or — formal review F-06, discussion 269447764 — any change in page
// 1's own rows, compared as the full ordered identity-key sequence the round fetched
// (firstPageKeys). The head row alone cannot expose an insertion into the middle of
// page 1 paired with a removal at the list's tail: the count stays put, the head row
// stays put, and the offset window still moved, so every row of the page is compared.
func preloadObjectCacheBoundaryShifted(ctx context.Context, fetchPage preloadObjectCachePageFetcher, baseline int, firstPageKeys []string, roundRows int) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if preloadObjectCacheQueryBudget(ctx) <= 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		return false, context.DeadlineExceeded
	}
	response, err := fetchPage(ctx, 1)
	if err != nil {
		return false, err
	}
	pageRows, err := preloadObjectCacheListRows(response)
	if err != nil {
		return false, err
	}
	count, present, err := preloadObjectCacheListTotalCount(response)
	if err != nil {
		return false, err
	}
	if present && baseline >= 0 && count != baseline {
		return true, nil
	}
	switch {
	case len(pageRows) == 0 && roundRows > 0:
		return true, nil
	case len(pageRows) > 0 && roundRows == 0:
		return true, nil
	case len(pageRows) == 0 && roundRows == 0:
		return false, nil
	}
	recheckKeys, err := preloadObjectCacheRowKeys(pageRows)
	if err != nil {
		return false, err
	}
	return !preloadObjectCacheSameKeys(recheckKeys, firstPageKeys), nil
}

// preloadObjectCachePageDrifted re-reads one already-fetched page and reports whether
// it still answers the rows the round collected from it: the same length and the same
// identity keys in the same order. The walk reaches it through a row re-observed on a
// later page (F-06, discussion 269447764) — either a genuine same-second twin pair the
// server answered twice, in which case the page re-reads identically, or the offset
// window drifting under the read, in which case the page answers a shifted window — so
// the comparison, not the duplicate alone, decides between accepting the twin and
// restarting the round.
func preloadObjectCachePageDrifted(ctx context.Context, fetchPage preloadObjectCachePageFetcher, page int, wantKeys []string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if preloadObjectCacheQueryBudget(ctx) <= 0 {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		return false, context.DeadlineExceeded
	}
	response, err := fetchPage(ctx, page)
	if err != nil {
		return false, err
	}
	pageRows, err := preloadObjectCacheListRows(response)
	if err != nil {
		return false, err
	}
	recheckKeys, err := preloadObjectCacheRowKeys(pageRows)
	if err != nil {
		return false, err
	}
	return !preloadObjectCacheSameKeys(recheckKeys, wantKeys), nil
}

// preloadObjectCacheRowKeys builds the ordered identity keys of one fetched page.
// fetchPage answers raw list rows; unlike the rows the walk collected
// (preloadObjectCacheCollectPageRows validates their type), a re-read page has not
// been type-checked yet, so a row that is not an object must surface as an error
// instead of a panic (formal-review F-02, discussion 269218149).
func preloadObjectCacheRowKeys(pageRows []interface{}) ([]string, error) {
	keys := make([]string, 0, len(pageRows))
	for _, row := range pageRows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("reading DescribeRefreshTasks: a task row is not an object")
		}
		key, err := preloadObjectCacheRowKey(object)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, nil
}

// preloadObjectCacheSameKeys reports whether two ordered key sequences match: the drift
// re-checks treat any difference — in length or in any position — as the page having
// answered a different window than the round collected.
func preloadObjectCacheSameKeys(recheckKeys, wantKeys []string) bool {
	if len(recheckKeys) != len(wantKeys) {
		return false
	}
	for i := range recheckKeys {
		if recheckKeys[i] != wantKeys[i] {
			return false
		}
	}
	return true
}

// preloadObjectCacheCollectPageRows deduplicates one DescribeRefreshTasks page into the
// walk's seen set and returns the rows the page adds to the answer, the page's ordered
// identity keys, and the earlier pages whose rows the page re-observed. The raw page
// length stays the caller's completion signal, so this returns rows, not a count. A
// re-observed key names the page that first answered it in seen, so the caller can
// re-verify that page before accepting the duplicate (F-06, discussion 269447764): a
// within-page duplicate is the server's same-second twin row and stays a silent
// deduplication — one page fetch is one consistent answer — while a cross-page one
// names its earlier page for the re-read. revisits may name the same page twice when
// several re-observed keys came from it; the caller re-verifies each page once.
func preloadObjectCacheCollectPageRows(pageRows []interface{}, seen map[string]int, page int) (fresh []interface{}, keys []string, revisits []int, err error) {
	fresh = make([]interface{}, 0, len(pageRows))
	keys = make([]string, 0, len(pageRows))
	revisits = make([]int, 0)
	for _, row := range pageRows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return nil, nil, nil, fmt.Errorf("reading DescribeRefreshTasks: a task row is not an object")
		}
		key, err := preloadObjectCacheRowKey(object)
		if err != nil {
			return nil, nil, nil, err
		}
		keys = append(keys, key)
		if first, duplicate := seen[key]; duplicate {
			if first < page {
				revisits = append(revisits, first)
			}
			continue
		}
		seen[key] = page
		fresh = append(fresh, row)
	}
	return fresh, keys, revisits, nil
}

// preloadObjectCacheRowKey builds the identity key of one task row for the list walk's
// duplicate guard: the TaskId plus the ObjectType plus the ObjectPath — the same triple
// the refresh side identifies rows with (the F-01 pattern fixed there, discussion
// 267931604; a preload row's type is always preload, but the triple keeps the pair's
// key aligned with the refresh side, and a same-second id shared with refresh
// siblings of the same path is still told apart by the type). The type is
// canonicalized the way preloadObjectCacheRowIsPreload compares it, so a row answering
// `preload` and one answering `Preload` key identically. The ObjectType and ObjectPath
// are optional in the list answer, so a missing value contributes the empty string
// rather than an error — only the TaskId is mandatory identity.
func preloadObjectCacheRowKey(object map[string]interface{}) (string, error) {
	id, err := preloadObjectCacheRowTaskId(object)
	if err != nil {
		return "", err
	}
	objectType, _ := object["ObjectType"].(string)
	objectPath, _ := object["ObjectPath"].(string)
	return id + "\x00" + preloadObjectCacheCanonicalObjectType(strings.TrimSpace(objectType)) + "\x00" + objectPath, nil
}

// preloadObjectCacheCanonicalObjectType reports the schema-facing object type for the
// API-facing value of a task row. The preload type is a single value, and the task
// store answers it lowercase (`preload`) while the row comparison on this side uses
// the canonical capitalized form; a value outside it is passed through unchanged so
// non-preload rows sharing an id still key distinctly from refresh rows of the same
// path.
func preloadObjectCacheCanonicalObjectType(value string) string {
	if strings.EqualFold(value, "Preload") {
		return "Preload"
	}
	return value
}

// preloadObjectCachePageComplete reports whether the pagination walk may stop after
// one page. collected is the raw row count of every page seen so far — the same basis
// the server counts TotalCount on (the F-01 pattern fixed on the refresh side,
// discussion 267931604): the answer is deduplicated, but its completion signal must
// not be, because the server keeps one row per submission even for two identical
// same-second ones. A readable TotalCount outranks a short page: the server can
// answer a partial page while its count still claims more rows, and letting that
// short page end the walk would report the collected prefix as the whole answer (the
// same formal-review F-13 pattern fixed on the refresh side, discussion 267891427),
// so the walk keeps paging until the collected count reaches the count — bounded by
// preloadObjectCacheMaxPages, whose bound errors out instead of truncating. An
// explicit readable count of zero is the empty answer and completes at once, while a
// page that answered no count at all must not treat the carried 0 as "everything
// collected" — an answer without TotalCount would silently truncate the list after
// its first page — so a short page stays the only completing signal for it
// (P1-01, discussion 267964828: the walk must tell the count's absence apart from
// its explicit zero).
func preloadObjectCachePageComplete(totalCount int, countReadable bool, collected, pageRows int) bool {
	if countReadable {
		return collected >= totalCount
	}
	return pageRows < preloadObjectCachePageSize
}

// preloadObjectCacheListRows extracts the task array out of a DescribeRefreshTasks
// response. The list answer legitimately carries no Tasks object when nothing matches,
// so missing or null maps to an empty page while a wrong type stays an error.
func preloadObjectCacheListRows(response map[string]interface{}) ([]interface{}, error) {
	tasks, ok := response["Tasks"]
	if !ok || tasks == nil {
		return nil, nil
	}
	tasksObject, ok := tasks.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("reading DescribeRefreshTasks: the response Tasks is not an object")
	}
	raw, ok := tasksObject["CDNTask"]
	if !ok || raw == nil {
		return nil, nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("reading DescribeRefreshTasks: the response Tasks.CDNTask is not an array")
	}
	return rows, nil
}

// preloadObjectCacheListTotalCount reads this page's own TotalCount and reports whether
// the page answered one at all — the two facts the walk's restart rules need separately
// (P1-01, discussion 267964828: tracking the highest count ever seen made a shrinking
// list unsatisfiable and the walk page to its bound collecting nothing, so the walk now
// compares each page's own answer and restarts on any change; and an explicit zero
// means an empty answer while a missing count means the short-page rule decides). The
// count is converted from its actual decoded type rather than re-parsed from a formatted
// string: the SDK decodes JSON numbers as float64, and Sscanf("%d") reads the
// scientific-notation form of a large count ("1e+06") as 1, which would silently end the
// walk after its first page. A missing TotalCount answers present=false without error; a
// present but unreadable count is an error instead of a guess.
func preloadObjectCacheListTotalCount(response map[string]interface{}) (count int, present bool, err error) {
	raw, ok := response["TotalCount"]
	if !ok || raw == nil {
		return 0, false, nil
	}
	var parsed float64
	switch value := raw.(type) {
	case float64:
		parsed = value
	case json.Number:
		parsed, err = value.Float64()
		if err != nil {
			return 0, true, fmt.Errorf("reading DescribeRefreshTasks: the response TotalCount %s is not a number", value.String())
		}
	case string:
		parsed, err = strconv.ParseFloat(value, 64)
		if err != nil {
			return 0, true, fmt.Errorf("reading DescribeRefreshTasks: the response TotalCount %q is not a number", value)
		}
	default:
		return 0, true, fmt.Errorf("reading DescribeRefreshTasks: the response TotalCount has type %T", raw)
	}
	if parsed < 0 || parsed > math.MaxInt32 || parsed != math.Trunc(parsed) {
		return 0, true, fmt.Errorf("reading DescribeRefreshTasks: the response TotalCount %v is not a whole count in range", raw)
	}
	return int(parsed), true, nil
}

// preloadObjectCacheString maps a task-row field onto a framework String value. A
// missing, null or empty field maps to null so omissions stay distinguishable from "".
func preloadObjectCacheString(object map[string]interface{}, key string) types.String {
	value, ok := object[key]
	if !ok || value == nil {
		return types.StringNull()
	}
	if text, ok := value.(string); ok {
		if text == "" {
			return types.StringNull()
		}
		return types.StringValue(text)
	}
	return types.StringValue(fmt.Sprint(value))
}
