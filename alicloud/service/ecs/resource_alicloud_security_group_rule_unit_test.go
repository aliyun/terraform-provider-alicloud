package ecs

// White-box unit tests for the alicloud_security_group_rule destroy
// idempotency. The tests call the unexported CRUD functions
// resourceAliyunSecurityGroupRuleDelete / resourceAliyunSecurityGroupRuleRead
// and deleteSecurityGroupRule, so they live in the internal package ecs test
// binary — the <stem>_unit_test.go complement of the external package ecs_test
// companion, per scripts/ci/provider-layout.md. deleteSecurityGroupRule and the
// Service lookup methods are replaced with gomonkey so the retry bodies receive
// the same WrapErrorf-wrapped *errors.ServerError the real
// RevokeSecurityGroup / RevokeSecurityGroupEgress / DescribeSecurityGroupRule
// calls produce, without cloud credentials.

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

// unitSecurityGroupRuleId is a state-complete eight-part rule ID: Delete parses
// policy and priority out of it instead of reading state, so no meta client is
// needed before the revoke call.
const unitSecurityGroupRuleId = "sg-unit-test:ingress:tcp:80/80:intranet:0.0.0.0/0:accept:1"

// unitSecurityGroupRuleIdempotentCodes mirrors the inline idempotency list in
// resourceAliyunSecurityGroupRuleDelete. The production list stays inline so
// the breaking-change CI can scan the literal, so the tests pin it through the
// full Delete behavior in TestUnitSecurityGroupRuleDeleteRuleNotExist and only
// use this local copy to draw the negative boundary below.
var unitSecurityGroupRuleIdempotentCodes = []string{
	"InvalidSecurityGroupId.NotFound",
	"InvalidSecurityGroupRule.RuleNotExist",
	"InvalidGroupAuthItem.NotFound",
}

// newSecurityGroupRuleServerError builds a synthetic SDK ServerError with the
// given HTTP status and ECS error code, mirroring how the real SDK deserializes
// an error response (the code is parsed out of the JSON body's "Code" field).
// The message deliberately avoids "NotFound" and "not found" so the generic
// message and HTTP 404 fallbacks in NotFoundError cannot mask the assertions
// below: a successful delete must come from the explicit idempotency codes.
func newSecurityGroupRuleServerError(t *testing.T, httpStatus int, code string) *sdkerrors.ServerError {
	t.Helper()
	body := fmt.Sprintf(`{"Code":%q,"Message":"the specified security group rule does not exist"}`, code)
	err := sdkerrors.NewServerError(httpStatus, body, "")
	se, ok := err.(*sdkerrors.ServerError)
	if !ok {
		t.Fatalf("NewServerError did not return *ServerError: %T", err)
	}
	return se
}

// securityGroupRuleRevokeError reproduces the error deleteSecurityGroupRule
// returns when RevokeSecurityGroup / RevokeSecurityGroupEgress fail: the SDK
// ServerError wrapped with the resource error format.
func securityGroupRuleRevokeError(t *testing.T, httpStatus int, code string) error {
	t.Helper()
	return errs.WrapErrorf(newSecurityGroupRuleServerError(t, httpStatus, code), errs.DefaultErrorMsg, unitSecurityGroupRuleId, "RevokeSecurityGroup", errs.AlibabaCloudSdkGoERROR)
}

// unitSecurityGroupRuleTestResourceData builds the ResourceData Delete parses
// the eight-part ID from, with a client that only the patched service method
// would touch.
func unitSecurityGroupRuleTestResourceData(t *testing.T) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, resourceAliyunSecurityGroupRule().Schema, map[string]interface{}{})
	d.SetId(unitSecurityGroupRuleId)
	return d
}

// TestUnitSecurityGroupRuleDeleteRuleNotExist reproduces the reported destroy
// failure: the rule is deleted out of band (via a direct Revoke API
// call) between Read and Delete, so the revoke answers with a rule-not-exist
// error code. Delete must confirm the rule is really absent and only then treat
// the revoke as successful (return nil on the first attempt) instead of
// retrying for five minutes and then failing the destroy.
func TestUnitSecurityGroupRuleDeleteRuleNotExist(t *testing.T) {
	for _, tc := range []struct {
		name       string
		code       string
		httpStatus int
	}{
		{"the rule was revoked via the API between Read and Delete", "InvalidSecurityGroupRule.RuleNotExist", http.StatusBadRequest},
		{"the legacy group auth item is gone", "InvalidGroupAuthItem.NotFound", http.StatusForbidden},
		{"the security group itself is gone", "InvalidSecurityGroupId.NotFound", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			revokeErr := securityGroupRuleRevokeError(t, tc.httpStatus, tc.code)
			calls := 0
			patches := gomonkey.ApplyFunc(deleteSecurityGroupRule, func(_ *schema.ResourceData, _ interface{}) error {
				calls++
				return revokeErr
			})
			defer patches.Reset()
			verifications := 0
			identityPatches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSecurityGroupRuleByIdentity", func(_ *Service, id string) (*ecs.Permission, error) {
				verifications++
				if id != unitSecurityGroupRuleId {
					t.Errorf("expected the verification to look up %s, got %s", unitSecurityGroupRuleId, id)
				}
				return nil, nil
			})
			defer identityPatches.Reset()

			d := unitSecurityGroupRuleTestResourceData(t)

			if err := resourceAliyunSecurityGroupRuleDelete(d, &connectivity.AliyunClient{}); err != nil {
				t.Fatalf("expected Delete to treat a verified-absent rule with code %s as a successful revoke, got %v", tc.code, err)
			}
			if calls != 1 {
				t.Fatalf("expected exactly one revoke attempt, got %d", calls)
			}
			if verifications != 1 {
				t.Fatalf("expected exactly one existence verification, got %d", verifications)
			}
		})
	}
}

// TestUnitSecurityGroupRuleDeleteDriftedRuleFails reproduces the failure mode
// where the rule is still in effect in the cloud, but a drifted
// attribute (the priority was modified out of band) makes RevokeSecurityGroup
// answer with the same rule-not-exist code as an already deleted rule. Delete
// must keep the failure on the retry path and return the revoke error after the
// retry window instead of silently dropping the rule from state. The retry
// timeout is shortened for the duration of the test: the production five-minute
// window exists to ride out eventual consistency, while this test only needs
// the loop's decision, so the loop is driven to real exhaustion.
func TestUnitSecurityGroupRuleDeleteDriftedRuleFails(t *testing.T) {
	previous := securityGroupRuleDeleteRetryTimeout
	securityGroupRuleDeleteRetryTimeout = 2 * time.Second
	t.Cleanup(func() { securityGroupRuleDeleteRetryTimeout = previous })

	revokeErr := securityGroupRuleRevokeError(t, http.StatusBadRequest, "InvalidSecurityGroupRule.RuleNotExist")
	calls := 0
	patches := gomonkey.ApplyFunc(deleteSecurityGroupRule, func(_ *schema.ResourceData, _ interface{}) error {
		calls++
		return revokeErr
	})
	defer patches.Reset()
	identityPatches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSecurityGroupRuleByIdentity", func(_ *Service, _ string) (*ecs.Permission, error) {
		return &ecs.Permission{}, nil
	})
	defer identityPatches.Reset()

	d := unitSecurityGroupRuleTestResourceData(t)

	err := resourceAliyunSecurityGroupRuleDelete(d, &connectivity.AliyunClient{})
	if err == nil {
		t.Fatal("expected Delete to fail while an identity-matched rule is still in effect, got a silent success")
	}
	if !strings.Contains(err.Error(), "InvalidSecurityGroupRule.RuleNotExist") {
		t.Fatalf("expected the surfaced error to be the real revoke failure, got %v", err)
	}
	if calls < 2 {
		t.Fatalf("expected the retry loop to keep revoking while the rule is in effect, got %d attempts", calls)
	}
}

// TestUnitSecurityGroupRuleDeleteVerifyErrorRetries keeps a failed existence
// verification on the retry path: a throttled DescribeSecurityGroupAttribute
// must not be read as "the rule is gone". The retry timeout is shortened the
// same way as in TestUnitSecurityGroupRuleDeleteDriftedRuleFails.
func TestUnitSecurityGroupRuleDeleteVerifyErrorRetries(t *testing.T) {
	previous := securityGroupRuleDeleteRetryTimeout
	securityGroupRuleDeleteRetryTimeout = 2 * time.Second
	t.Cleanup(func() { securityGroupRuleDeleteRetryTimeout = previous })

	revokeErr := securityGroupRuleRevokeError(t, http.StatusBadRequest, "InvalidSecurityGroupRule.RuleNotExist")
	patches := gomonkey.ApplyFunc(deleteSecurityGroupRule, func(_ *schema.ResourceData, _ interface{}) error {
		return revokeErr
	})
	defer patches.Reset()
	identityPatches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSecurityGroupRuleByIdentity", func(_ *Service, _ string) (*ecs.Permission, error) {
		return nil, securityGroupRuleRevokeError(t, http.StatusBadRequest, "Throttling")
	})
	defer identityPatches.Reset()

	d := unitSecurityGroupRuleTestResourceData(t)

	err := resourceAliyunSecurityGroupRuleDelete(d, &connectivity.AliyunClient{})
	if err == nil {
		t.Fatal("expected Delete to fail while the rule's existence cannot be verified, got a silent success")
	}
	if !strings.Contains(err.Error(), "Throttling") {
		t.Fatalf("expected the surfaced error to be the real verification failure, got %v", err)
	}
}

// TestUnitSecurityGroupRuleDeleteUnrelatedErrorsRetry keeps unrelated revoke
// failures on the retry path: throttling, server and permission errors must not
// be classified as a successful delete. These cases assert the classification
// the Delete retry body uses directly, because driving the full Delete would
// retry the request for the whole five-minute window before failing.
func TestUnitSecurityGroupRuleDeleteUnrelatedErrorsRetry(t *testing.T) {
	for _, tc := range []struct {
		name       string
		code       string
		httpStatus int
	}{
		{"throttling is transient", "Throttling", http.StatusBadRequest},
		{"server errors are transient", "InternalError", http.StatusInternalServerError},
		{"a permission error is terminal, not absent", "Forbidden", http.StatusForbidden},
		{"the rule-id form code is not used by this resource", "InvalidSecurityGroupRuleId.NotFound", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := securityGroupRuleRevokeError(t, tc.httpStatus, tc.code)
			if errs.NotFoundError(err) {
				t.Fatalf("expected code %s not to hit the generic NotFound fallback", tc.code)
			}
			if errs.IsExpectedErrors(err, unitSecurityGroupRuleIdempotentCodes) {
				t.Fatalf("expected code %s to stay on the retry path", tc.code)
			}
		})
	}
}

// securityGroupRuleReadNotFoundErr reproduces the error DescribeSecurityGroupRule
// returns when the full-tuple lookup misses a rule: the same
// WrapErrorf(NotFoundErr(...), NotFoundMsg, ...) shape the service builds, so
// the Read not-found classification treats it as not found.
func securityGroupRuleReadNotFoundErr(t *testing.T) error {
	t.Helper()
	return errs.WrapErrorf(errs.NotFoundErr("Security Group Rule", unitSecurityGroupRuleId), errs.NotFoundMsg, errs.ProviderERROR, "")
}

// unitSecurityGroupRulePatchReadNotFound patches the full-tuple lookup Read
// starts from so it reports the rule as not found, without cloud credentials.
func unitSecurityGroupRulePatchReadNotFound(t *testing.T) *gomonkey.Patches {
	t.Helper()
	return gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSecurityGroupRule", func(_ *Service, _ string) (ecs.Permission, error) {
		return ecs.Permission{}, securityGroupRuleReadNotFoundErr(t)
	})
}

// TestUnitSecurityGroupRuleReadDriftedRuleRefreshesState pins the Read fix: the
// full-tuple lookup misses a rule whose policy or priority
// drifted out of band, so Read must not drop the resource from state — a
// default-refresh destroy would then succeed without ever reaching Delete,
// leaving the still-effective rule behind. Read confirms by identity and
// refreshes state to the cloud tuple, including the ID, which Delete parses
// policy and priority from when revoking.
func TestUnitSecurityGroupRuleReadDriftedRuleRefreshesState(t *testing.T) {
	describePatches := unitSecurityGroupRulePatchReadNotFound(t)
	defer describePatches.Reset()
	identityPatches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSecurityGroupRuleByIdentity", func(_ *Service, id string) (*ecs.Permission, error) {
		if id != unitSecurityGroupRuleId {
			t.Errorf("expected the identity fallback to look up %s, got %s", unitSecurityGroupRuleId, id)
		}
		return &ecs.Permission{
			SecurityGroupRuleId: "r-unit-drifted",
			Direction:           "ingress",
			IpProtocol:          "TCP",
			PortRange:           "80/80",
			NicType:             "intranet",
			Policy:              "Accept",
			Priority:            "2",
			SourceCidrIp:        "0.0.0.0/0",
			Description:         "drifted out of band",
		}, nil
	})
	defer identityPatches.Reset()

	d := unitSecurityGroupRuleTestResourceData(t)

	if err := resourceAliyunSecurityGroupRuleRead(d, &connectivity.AliyunClient{}); err != nil {
		t.Fatalf("expected Read to refresh the drifted rule instead of failing, got %v", err)
	}
	driftedId := "sg-unit-test:ingress:tcp:80/80:intranet:0.0.0.0/0:accept:2"
	if d.Id() != driftedId {
		t.Fatalf("expected the ID to be rebuilt on the drifted tuple %s, got %s", driftedId, d.Id())
	}
	if priority := d.Get("priority").(int); priority != 2 {
		t.Fatalf("expected state priority to follow the cloud value 2, got %v", priority)
	}
	if policy := d.Get("policy").(string); policy != "accept" {
		t.Fatalf("expected state policy to follow the cloud value accept, got %s", policy)
	}
	if protocol := d.Get("ip_protocol").(string); protocol != "tcp" {
		t.Fatalf("expected state ip_protocol to be tcp, got %s", protocol)
	}
	if cidr := d.Get("cidr_ip").(string); cidr != "0.0.0.0/0" {
		t.Fatalf("expected state cidr_ip to be 0.0.0.0/0, got %s", cidr)
	}
	if ruleId := d.Get("security_group_rule_id").(string); ruleId != "r-unit-drifted" {
		t.Fatalf("expected state security_group_rule_id to be r-unit-drifted, got %s", ruleId)
	}
}

// TestUnitSecurityGroupRuleReadMissingRuleDropsState keeps the legacy semantic
// for rules that are really gone: when the identity lookup misses as well, Read
// drops the resource from state as before.
func TestUnitSecurityGroupRuleReadMissingRuleDropsState(t *testing.T) {
	describePatches := unitSecurityGroupRulePatchReadNotFound(t)
	defer describePatches.Reset()
	identityPatches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSecurityGroupRuleByIdentity", func(_ *Service, _ string) (*ecs.Permission, error) {
		return nil, nil
	})
	defer identityPatches.Reset()

	d := unitSecurityGroupRuleTestResourceData(t)

	if err := resourceAliyunSecurityGroupRuleRead(d, &connectivity.AliyunClient{}); err != nil {
		t.Fatalf("expected Read to drop the absent rule without an error, got %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("expected the absent rule to be dropped from state, got %s", d.Id())
	}
}

// TestUnitSecurityGroupRuleReadIdentityLookupErrorFails keeps a failed identity
// lookup on the error path: a throttled DescribeSecurityGroupAttribute must not
// be read as "the rule is gone" and silently drop the resource from state.
func TestUnitSecurityGroupRuleReadIdentityLookupErrorFails(t *testing.T) {
	describePatches := unitSecurityGroupRulePatchReadNotFound(t)
	defer describePatches.Reset()
	identityPatches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSecurityGroupRuleByIdentity", func(_ *Service, _ string) (*ecs.Permission, error) {
		return nil, securityGroupRuleRevokeError(t, http.StatusBadRequest, "Throttling")
	})
	defer identityPatches.Reset()

	d := unitSecurityGroupRuleTestResourceData(t)

	err := resourceAliyunSecurityGroupRuleRead(d, &connectivity.AliyunClient{})
	if err == nil {
		t.Fatal("expected Read to fail while the rule's existence cannot be verified, got a silent state drop")
	}
	if !strings.Contains(err.Error(), "Throttling") {
		t.Fatalf("expected the surfaced error to be the real verification failure, got %v", err)
	}
	if d.Id() != unitSecurityGroupRuleId {
		t.Fatalf("expected state to be preserved while existence cannot be verified, got %q", d.Id())
	}
}
