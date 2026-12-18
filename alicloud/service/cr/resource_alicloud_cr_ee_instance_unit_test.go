package cr

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// TestUnitCrEeInstanceIntlEmptyListSelfHeal covers the site-misjudgement
// self-heal branch added to DescribeInstanceQueryAvailableInstances
// (service_cr_v2.go) for Bug 88792900: an international account whose
// getAccountType() probe cleared AccountType (so IsInternationalAccount() ==
// false) queries BssOpenApi QueryAvailableInstances with
// ProductType=acr_ee_public_cn and receives HTTP 200 Success with an empty
// InstanceList. Before the fix that empty list was misread as NotFound,
// blanking payment_type (Required + ForceNew) and triggering an unwanted
// destroy/rebuild on plan. The self-heal retries once with
// acr_ee_public_intl + the international BssOpenApi endpoint and returns the
// located instance.
//
// A real TestAcc cannot reproduce this branch: it requires an international
// account whose AccountType was cleared by the cfw_pre_intl probe AND a
// CN-product QueryAvailableInstances response that is Success+empty — a
// gateway/account edge case not constructable in the shared acceptance
// account. The gomonkey unit test exercises the branch deterministically.
//
// Mocking notes:
//   - AliyunClient.RpcPostWithEndpoint is a one-line tail call into
//     rpcRequest, so the CI toolchain inlines it and a gomonkey patch on that
//     method is bypassed. The patchable layer is the tea-rpc SDK client's
//     DoRequest — the same layer used by this package's
//     endpoint_acl_policy / chart unit tests — so the mock is applied there.
//     With the minimal AliyunClient (dummy credentials, non-empty AccountType
//     so Client() skips the getAccountType network probe) the real
//     rpcRequest still resolves the BssOpenApi endpoint and builds the SDK
//     client, then the patched DoRequest returns the canned responses.
//   - IsInternationalAccount() is likewise too small to patch reliably, so
//     the CN vs INTL path is selected by setting Config.AccountType ("test"
//     => false, "International" => true) instead of patching the method.
func TestUnitCrEeInstanceIntlEmptyListSelfHeal(t *testing.T) {
	newClient := func(accountType string) *tfclient.AliyunClient {
		credential, err := credentials.NewCredential(new(credentials.Config).
			SetType("access_key").
			SetAccessKeyId("test-key").
			SetAccessKeySecret("test-secret"))
		if err != nil {
			t.Fatalf("failed to create credential: %s", err)
		}
		config := &config.Config{AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
			RegionId: "cn-hangzhou", AccountType: accountType, Protocol: "http", Endpoints: new(sync.Map),
			SignVersion: new(sync.Map), SkipRegionValidation: true}
		c, err := tfclient.NewClient(config)
		if err != nil {
			t.Fatalf("failed to create client: %s", err)
		}
		return c
	}

	p := unitTestProvider().ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_cr_ee_instance"].Schema).Data(nil, nil)
	d.SetId("cri-xmafmag1gmkxi9iq")

	// CN-product response: HTTP 200 Success with an empty InstanceList — the
	// site-misjudgement symptom that previously caused the false NotFound.
	cnEmptyResponse := map[string]interface{}{
		"Data": map[string]interface{}{
			"InstanceList": []interface{}{},
		},
	}
	// INTL-product response: the international retry locates the instance
	// carrying the billing fields Read maps to payment_type / renewal_status /
	// end_time; returning them prevents the ForceNew rebuild.
	intlFoundResponse := map[string]interface{}{
		"Data": map[string]interface{}{
			"InstanceList": []interface{}{
				map[string]interface{}{
					"SubscriptionType": "Subscription",
					"RenewStatus":      "ManualRenewal",
					"EndTime":          "2027-11-11T00:00:00Z",
					"Region":           "eu-central-1",
					"RenewalDuration":  1,
					"CreateTime":       "2026-11-11T00:00:00Z",
				},
			},
		},
	}

	// SelfHealLocatesInstanceViaIntlRetry: the CN query returns Success+empty,
	// the self-heal retries with acr_ee_public_intl + the international
	// endpoint, and the INTL query locates the instance. The method must
	// return the instance (with SubscriptionType) instead of NotFound, so Read
	// keeps payment_type and does not ForceNew.
	t.Run("SelfHealLocatesInstanceViaIntlRetry", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
			func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string,
				_ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if body["ProductType"] == "acr_ee_public_cn" {
					return cnEmptyResponse, nil
				}
				return intlFoundResponse, nil
			})
		defer patches.Reset()
		svc := NewCrServiceV2(newClient("test"))
		result, err := svc.DescribeInstanceQueryAvailableInstances(d)
		assert.Nil(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "Subscription", result["SubscriptionType"])
		assert.Equal(t, "ManualRenewal", result["RenewStatus"])
	})

	// SelfHealStillEmptyReturnsNotFound: both CN and INTL return Success+empty.
	// The self-heal fires but does not locate the instance; the method must
	// fall through to NotFound (the pre-fix tolerance Read relies on), not
	// panic or blank state silently.
	t.Run("SelfHealStillEmptyReturnsNotFound", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
			func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string,
				_ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				return cnEmptyResponse, nil
			})
		defer patches.Reset()
		svc := NewCrServiceV2(newClient("test"))
		_, err := svc.DescribeInstanceQueryAvailableInstances(d)
		assert.NotNil(t, err)
		assert.True(t, errs.NotFoundError(err))
	})

	// IntlAccountNoSelfHeal: when IsInternationalAccount() is true,
	// ProductType is acr_ee_public_intl up front; the self-heal condition
	// (ProductType == acr_ee_public_cn) is not met, so an empty list goes
	// straight to NotFound — correct for a properly-detected international
	// account whose instance is genuinely absent.
	t.Run("IntlAccountNoSelfHeal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
			func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string,
				_ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				return cnEmptyResponse, nil
			})
		defer patches.Reset()
		svc := NewCrServiceV2(newClient("International"))
		_, err := svc.DescribeInstanceQueryAvailableInstances(d)
		assert.NotNil(t, err)
		assert.True(t, errs.NotFoundError(err))
	})
}

// TestUnitCrEeInstanceRenewalRequestGuards covers the request-level contract
// of the renewal-in-place design (Aone Bug 88659153 / the P1 review comment on
// MR 31041171): when renewal settings are configured explicitly,
// CreateInstance already carries them (RenewalStatus / RenewalPeriod), and
// the create-time pass through the Update handler must NOT send a second
// SetRenewal billing request — before the !d.IsNewResource() guard the empty
// prior state made d.HasChange("renewal_status") fire on the new resource, so
// callers who could buy the instance but lacked
// bss:ModifyPrepaidInstanceAutoRenew got an apply error after a successful
// purchase. The update case pins the opposite side: changing renewal settings
// on an existing instance calls SetRenewal exactly once and never
// re-purchases. Request-level means the assertions inspect the actual call
// count and serialized request bodies, so a regression that re-introduces the
// duplicate billing call fails the create subtest while a regression that
// drops in-place renewal fails the update subtest.
//
// The flows are driven through Resource.Diff and Resource.Apply — the real
// SDK apply path, which marks the new resource on create, so
// d.IsNewResource / d.HasChange carry the exact plan/apply semantics — with
// the tea-rpc DoRequest layer mocked the same way as
// TestUnitCrEeInstanceIntlEmptyListSelfHeal above. The mock dispatches on the
// DoRequest action name (the first parameter, see rpcRequest in
// alicloud/client/client.go) and captures the request bodies. The state
// waiter's first poll runs immediately, so the canned RUNNING GetInstance
// response keeps the create subtest fast.
func TestUnitCrEeInstanceRenewalRequestGuards(t *testing.T) {
	newClient := func() *tfclient.AliyunClient {
		credential, err := credentials.NewCredential(new(credentials.Config).
			SetType("access_key").
			SetAccessKeyId("test-key").
			SetAccessKeySecret("test-secret"))
		if err != nil {
			t.Fatalf("failed to create credential: %s", err)
		}
		config := &config.Config{AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
			RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http", Endpoints: new(sync.Map),
			SignVersion: new(sync.Map), SkipRegionValidation: true}
		c, err := tfclient.NewClient(config)
		if err != nil {
			t.Fatalf("failed to create client: %s", err)
		}
		return c
	}

	crResource := unitTestProvider().ResourcesMap["alicloud_cr_ee_instance"]

	// Canned responses shaped exactly as the CRUD code parses them:
	// CreateInstance (response Code plus $.Data.InstanceId), GetInstance
	// (top-level InstanceStatus for the create waiter and the Read field
	// mapping), QueryAvailableInstances ($.Data.InstanceList[*]) and
	// ListInstanceEndpoint ($.Endpoints).
	createInstanceResponse := map[string]interface{}{
		"Code": "Success",
		"Data": map[string]interface{}{"InstanceId": "cri-unit-mock"},
	}
	getInstanceResponse := map[string]interface{}{
		"Code":                  "Success",
		"InstanceId":            "cri-unit-mock",
		"InstanceName":          "tf-unit-cr",
		"InstanceStatus":        "RUNNING",
		"InstanceSpecification": "Standard",
		"ResourceGroupId":       "",
		"CreateTime":            int64(1733097600000),
		"Tags":                  []interface{}{},
	}
	queryAvailableInstancesResponse := map[string]interface{}{
		"Code": "Success",
		"Data": map[string]interface{}{
			"InstanceList": []interface{}{
				map[string]interface{}{
					"SubscriptionType": "Subscription",
					"RenewStatus":      "AutoRenewal",
					"RenewalDuration":  1,
					"EndTime":          "2027-12-02T00:00:00Z",
					"Region":           "cn-hangzhou",
					"CreateTime":       int64(1733097600000),
				},
			},
		},
	}
	listInstanceEndpointResponse := map[string]interface{}{
		"Endpoints": []interface{}{},
	}

	// renewalCallLog records the billing requests a flow issues. The mock
	// dispatches on the DoRequest action name and captures the request
	// parameter map (the second map parameter).
	type renewalCallLog struct {
		createInstance     int
		setRenewal         int
		createInstanceBody map[string]interface{}
		setRenewalBody     map[string]interface{}
	}
	newPatch := func(log *renewalCallLog) *gomonkey.Patches {
		return gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
			func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string,
				_ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				switch *action {
				case "CreateInstance":
					log.createInstance++
					log.createInstanceBody = body
					return createInstanceResponse, nil
				case "SetRenewal":
					log.setRenewal++
					log.setRenewalBody = body
					return map[string]interface{}{"Code": "Success"}, nil
				case "GetInstance":
					return getInstanceResponse, nil
				case "QueryAvailableInstances":
					return queryAvailableInstancesResponse, nil
				case "ListInstanceEndpoint":
					return listInstanceEndpointResponse, nil
				}
				return map[string]interface{}{"Code": "Success"}, nil
			})
	}

	// CreateCarriesRenewalParamsWithoutSetRenewal: an explicit renewal config
	// (AutoRenewal + renew_period) is serialized with CreateInstance, and the
	// create-time pass through the Update handler must not send a second
	// SetRenewal — zero calls here is the regression discriminator (the
	// pre-guard code sent exactly one on this flow).
	t.Run("CreateCarriesRenewalParamsWithoutSetRenewal", func(t *testing.T) {
		log := &renewalCallLog{}
		patches := newPatch(log)
		defer patches.Reset()

		config := map[string]interface{}{
			"instance_name":  "tf-unit-cr",
			"instance_type":  "Standard",
			"payment_type":   "Subscription",
			"renewal_status": "AutoRenewal",
			"renew_period":   1,
			"period":         1,
		}
		diff, err := crResource.Diff(context.Background(), nil, sdktf.NewResourceConfigRaw(config), newClient())
		if err != nil || diff == nil {
			t.Fatalf("diff for the create plan failed: %v", err)
		}
		state, diags := crResource.Apply(context.Background(), nil, diff, newClient())
		if diags.HasError() {
			t.Fatalf("create through the public entry failed: %v", diags)
		}

		assert.Equal(t, 1, log.createInstance)
		assert.Equal(t, "Subscription", log.createInstanceBody["SubscriptionType"])
		assert.Equal(t, "AutoRenewal", log.createInstanceBody["RenewalStatus"])
		assert.Equal(t, 1, log.createInstanceBody["Period"])
		assert.Equal(t, 1, log.createInstanceBody["RenewPeriod"])
		assert.Equal(t, "acr", log.createInstanceBody["ProductCode"])
		assert.Equal(t, "acr_ee_public_cn", log.createInstanceBody["ProductType"])
		assert.Equal(t, 0, log.setRenewal)
		if state == nil || state.ID != "cri-unit-mock" {
			t.Fatalf("unexpected state after create: %#v", state)
		}
	})

	// UpdateRenewalCallsSetRenewalExactlyOnce: flipping renewal settings on an
	// existing instance issues exactly one SetRenewal carrying the configured
	// parameters, and never re-purchases (zero CreateInstance) — the in-place
	// renewal contract that keeps payment_type ForceNew safe.
	t.Run("UpdateRenewalCallsSetRenewalExactlyOnce", func(t *testing.T) {
		log := &renewalCallLog{}
		patches := newPatch(log)
		defer patches.Reset()

		prev := schema.TestResourceDataRaw(t, crResource.Schema, map[string]interface{}{
			"instance_name":  "tf-unit-cr",
			"instance_type":  "Standard",
			"payment_type":   "Subscription",
			"renewal_status": "ManualRenewal",
			"renew_period":   0,
		})
		prev.SetId("cri-unit-mock")
		updated := map[string]interface{}{
			"instance_name":  "tf-unit-cr",
			"instance_type":  "Standard",
			"payment_type":   "Subscription",
			"renewal_status": "AutoRenewal",
			"renew_period":   1,
		}
		diff, err := crResource.Diff(context.Background(), prev.State(), sdktf.NewResourceConfigRaw(updated), newClient())
		if err != nil || diff == nil {
			t.Fatalf("diff for the update plan failed: %v", err)
		}
		if diff.Attributes["renewal_status"] == nil {
			t.Fatalf("renewal_status change lost from the plan: %#v", diff.Attributes)
		}
		state, diags := crResource.Apply(context.Background(), prev.State(), diff, newClient())
		if diags.HasError() {
			t.Fatalf("update through the public entry failed: %v", diags)
		}

		assert.Equal(t, 0, log.createInstance)
		assert.Equal(t, 1, log.setRenewal)
		assert.Equal(t, "cri-unit-mock", log.setRenewalBody["InstanceIDs"])
		assert.Equal(t, "Subscription", log.setRenewalBody["SubscriptionType"])
		assert.Equal(t, "AutoRenewal", log.setRenewalBody["RenewalStatus"])
		assert.Equal(t, "M", log.setRenewalBody["RenewalPeriodUnit"])
		assert.Equal(t, 1, log.setRenewalBody["RenewalPeriod"])
		assert.Equal(t, "acr", log.setRenewalBody["ProductCode"])
		assert.Equal(t, "acr_ee_public_cn", log.setRenewalBody["ProductType"])
		if state == nil || state.ID != "cri-unit-mock" {
			t.Fatalf("unexpected state after update: %#v", state)
		}
	})

	// UpdateAutoRenewalWithoutPositivePeriodFailsLocally: switching renewal
	// settings to AutoRenewal without a positive renew_period — whether the
	// attribute is missing or explicitly set to zero — must fail locally with
	// an error naming renew_period and issue zero SetRenewal requests: the
	// SetRenewal contract requires a positive RenewalPeriod for AutoRenewal,
	// so the provider must not serialize the incomplete request (or
	// RenewalPeriod = 0, which the pre-fix GetOkExists staging could send for
	// an explicit zero) and wait for the server to reject it.
	t.Run("UpdateAutoRenewalWithoutPositivePeriodFailsLocally", func(t *testing.T) {
		updatedConfigs := map[string]map[string]interface{}{
			"PeriodMissing": {
				"instance_name":  "tf-unit-cr",
				"instance_type":  "Standard",
				"payment_type":   "Subscription",
				"renewal_status": "AutoRenewal",
			},
			"PeriodExplicitZero": {
				"instance_name":  "tf-unit-cr",
				"instance_type":  "Standard",
				"payment_type":   "Subscription",
				"renewal_status": "AutoRenewal",
				"renew_period":   0,
			},
		}
		for name, updated := range updatedConfigs {
			updated := updated
			t.Run(name, func(t *testing.T) {
				log := &renewalCallLog{}
				patches := newPatch(log)
				defer patches.Reset()

				prev := schema.TestResourceDataRaw(t, crResource.Schema, map[string]interface{}{
					"instance_name":  "tf-unit-cr",
					"instance_type":  "Standard",
					"payment_type":   "Subscription",
					"renewal_status": "ManualRenewal",
					"renew_period":   0,
				})
				prev.SetId("cri-unit-mock")
				diff, err := crResource.Diff(context.Background(), prev.State(), sdktf.NewResourceConfigRaw(updated), newClient())
				if err != nil || diff == nil {
					t.Fatalf("diff for the update plan failed: %v", err)
				}
				_, diags := crResource.Apply(context.Background(), prev.State(), diff, newClient())

				assert.True(t, diags.HasError())
				assert.Contains(t, fmt.Sprintf("%v", diags), "renew_period")
				assert.Equal(t, 0, log.setRenewal)
				assert.Equal(t, 0, log.createInstance)
			})
		}
	})
}

// TestUnitCrEeInstanceRenewalSiteCorrectionBoundsRequests covers the P2 review
// finding on MR 31041171 (Aone Bug 88659153): the SetRenewal site-correction
// branch keyed on !client.IsInternationalAccount() — which stays false for a
// domestic-detected account — made every consecutive NotApplicable retryable
// with no backoff, so an update against an instance billed under the
// international product code hammered the endpoint until the whole Update
// timeout elapsed. The fixed contract, pinned at the request level:
//   - the first NotApplicable switches ProductType to acr_ee_public_intl and
//     the endpoint to the international BssOpenApi endpoint exactly once;
//   - NotApplicable after the correction is terminal: the update surfaces the
//     server error instead of issuing further requests;
//   - a NotApplicable that the international retry resolves completes the
//     in-place renewal without re-purchasing.
//
// The SetRenewal call count is the regression discriminator: the pre-fix code
// issued unbacked requests until the 5-minute Update timeout. The single
// site-correction retry waits one shared-policy backoff (up to ~3s jitter), so
// each subtest takes a couple of seconds. The request body is snapshotted per
// call because the retry mutates the same request map in place when switching
// the product code.
func TestUnitCrEeInstanceRenewalSiteCorrectionBoundsRequests(t *testing.T) {
	newClient := func() *tfclient.AliyunClient {
		credential, err := credentials.NewCredential(new(credentials.Config).
			SetType("access_key").
			SetAccessKeyId("test-key").
			SetAccessKeySecret("test-secret"))
		if err != nil {
			t.Fatalf("failed to create credential: %s", err)
		}
		config := &config.Config{AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
			RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http", Endpoints: new(sync.Map),
			SignVersion: new(sync.Map), SkipRegionValidation: true}
		c, err := tfclient.NewClient(config)
		if err != nil {
			t.Fatalf("failed to create client: %s", err)
		}
		return c
	}

	crResource := unitTestProvider().ResourcesMap["alicloud_cr_ee_instance"]

	// BssOpenApi SetRenewal business rejection for the wrong-site product
	// code: HTTP 200 with a non-success Code, which the shared rpcRequest
	// formatError converts into *tea.SDKError{Code: "NotApplicable"} — the
	// error shape the real gateway returns for this case.
	notApplicableResponse := map[string]interface{}{
		"Code":    "NotApplicable",
		"Message": "the instance is not applicable for the product",
	}
	getInstanceResponse := map[string]interface{}{
		"Code":                  "Success",
		"InstanceId":            "cri-unit-mock",
		"InstanceName":          "tf-unit-cr",
		"InstanceStatus":        "RUNNING",
		"InstanceSpecification": "Standard",
		"ResourceGroupId":       "",
		"CreateTime":            int64(1733097600000),
		"Tags":                  []interface{}{},
	}
	queryAvailableInstancesResponse := map[string]interface{}{
		"Code": "Success",
		"Data": map[string]interface{}{
			"InstanceList": []interface{}{
				map[string]interface{}{
					"SubscriptionType": "Subscription",
					"RenewStatus":      "AutoRenewal",
					"RenewalDuration":  1,
					"EndTime":          "2027-12-02T00:00:00Z",
					"Region":           "cn-hangzhou",
					"CreateTime":       int64(1733097600000),
				},
			},
		},
	}
	listInstanceEndpointResponse := map[string]interface{}{
		"Endpoints": []interface{}{},
	}

	// siteCorrectionLog records every billing request the flow issues, in
	// order, with a per-call snapshot of the request body: the retry mutates
	// the same request map in place when switching the product code.
	type siteCorrectionLog struct {
		createInstance int
		setRenewal     []map[string]interface{}
	}
	newPatch := func(log *siteCorrectionLog, intlResponse map[string]interface{}) *gomonkey.Patches {
		return gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
			func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string,
				_ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				switch *action {
				case "CreateInstance":
					log.createInstance++
					return map[string]interface{}{"Code": "Success"}, nil
				case "SetRenewal":
					snapshot := make(map[string]interface{}, len(body))
					for key, value := range body {
						snapshot[key] = value
					}
					log.setRenewal = append(log.setRenewal, snapshot)
					if body["ProductType"] == "acr_ee_public_cn" {
						return notApplicableResponse, nil
					}
					return intlResponse, nil
				case "GetInstance":
					return getInstanceResponse, nil
				case "QueryAvailableInstances":
					return queryAvailableInstancesResponse, nil
				case "ListInstanceEndpoint":
					return listInstanceEndpointResponse, nil
				}
				return map[string]interface{}{"Code": "Success"}, nil
			})
	}

	// newPlan builds the in-place renewal update from a prior state. The
	// prior state must reach Apply: a nil state would mark the resource new
	// and skip the whole renewal block.
	newPlan := func(t *testing.T, cli *tfclient.AliyunClient) (*sdktf.InstanceDiff, *sdktf.InstanceState) {
		prev := schema.TestResourceDataRaw(t, crResource.Schema, map[string]interface{}{
			"instance_name":  "tf-unit-cr",
			"instance_type":  "Standard",
			"payment_type":   "Subscription",
			"renewal_status": "ManualRenewal",
			"renew_period":   0,
		})
		prev.SetId("cri-unit-mock")
		updated := map[string]interface{}{
			"instance_name":  "tf-unit-cr",
			"instance_type":  "Standard",
			"payment_type":   "Subscription",
			"renewal_status": "AutoRenewal",
			"renew_period":   1,
		}
		diff, err := crResource.Diff(context.Background(), prev.State(), sdktf.NewResourceConfigRaw(updated), cli)
		if err != nil || diff == nil {
			t.Fatalf("diff for the update plan failed: %v", err)
		}
		return diff, prev.State()
	}

	// NotApplicableAfterSiteCorrectionIsTerminal: both the domestic and the
	// international product codes are rejected. The site correction fires
	// exactly once (the second request carries acr_ee_public_intl), the
	// second NotApplicable is terminal, and no further request is issued —
	// two billing requests total, where the pre-fix code looped without
	// backoff until the Update timeout.
	t.Run("NotApplicableAfterSiteCorrectionIsTerminal", func(t *testing.T) {
		log := &siteCorrectionLog{}
		patches := newPatch(log, notApplicableResponse)
		defer patches.Reset()

		diff, prevState := newPlan(t, newClient())
		_, diags := crResource.Apply(context.Background(), prevState, diff, newClient())

		assert.True(t, diags.HasError())
		assert.Contains(t, fmt.Sprintf("%v", diags), "NotApplicable")
		assert.Equal(t, 2, len(log.setRenewal))
		assert.Equal(t, "acr_ee_public_cn", log.setRenewal[0]["ProductType"])
		assert.Equal(t, "acr_ee_public_intl", log.setRenewal[1]["ProductType"])
		assert.Equal(t, 0, log.createInstance)
	})

	// SiteCorrectionResolvesInPlaceRenewal: the domestic product code is
	// rejected, the single site correction retries internationally, and the
	// international request succeeds — the in-place renewal completes with
	// two billing requests and no re-purchase.
	t.Run("SiteCorrectionResolvesInPlaceRenewal", func(t *testing.T) {
		log := &siteCorrectionLog{}
		patches := newPatch(log, map[string]interface{}{"Code": "Success"})
		defer patches.Reset()

		diff, prevState := newPlan(t, newClient())
		state, diags := crResource.Apply(context.Background(), prevState, diff, newClient())
		if diags.HasError() {
			t.Fatalf("update through the public entry failed: %v", diags)
		}

		assert.Equal(t, 2, len(log.setRenewal))
		assert.Equal(t, "acr_ee_public_cn", log.setRenewal[0]["ProductType"])
		assert.Equal(t, "acr_ee_public_intl", log.setRenewal[1]["ProductType"])
		assert.Equal(t, "cri-unit-mock", log.setRenewal[1]["InstanceIDs"])
		assert.Equal(t, "AutoRenewal", log.setRenewal[1]["RenewalStatus"])
		assert.Equal(t, 1, log.setRenewal[1]["RenewalPeriod"])
		assert.Equal(t, 0, log.createInstance)
		if state == nil || state.ID != "cri-unit-mock" {
			t.Fatalf("unexpected state after update: %#v", state)
		}
	})
}

// TestUnitCrEeInstanceUnmanagedRenewalKeepsObservedPeriod covers the P1
// regression from the Jarvis verification replay on MR 31041171 head 7ce0129f
// (Aone Bug 88659153): on an existing Subscription instance with
// AutoRenewal and RenewalDuration=12, a config that manages other attributes
// but omits BOTH renewal arguments had its SDK refresh set renew_period=12
// (Read maps RenewalDuration), planned renew_period 12→0 (renew_period was
// Optional-only, so the omission read as removal) while renewal_status kept
// AutoRenewal, and the apply then failed at the required-period guard on two
// successive runs — a change in failure mode versus the baseline replacement
// plan. The fix marks renew_period Optional+Computed so helper/schema's
// diffString drops the removal (removed && Computed returns no diff) and the
// observed period is preserved when the argument is unmanaged. The subtests
// pin, at the request level and through the public Diff/Apply entries:
//   - the exact P1 replay (two successive no-op rounds) yields no renewal
//     diff entries, no apply error, no SetRenewal and no re-purchase, with the
//     observed period kept in state;
//   - an unrelated in-place update (tags) with renewal unmanaged never
//     touches SetRenewal;
//   - an explicitly configured renewal change under AutoRenewal still calls
//     SetRenewal exactly once with the configured period (the guard only
//     blocks an AutoRenewal plan that stages no positive period).
func TestUnitCrEeInstanceUnmanagedRenewalKeepsObservedPeriod(t *testing.T) {
	newClient := func() *tfclient.AliyunClient {
		credential, err := credentials.NewCredential(new(credentials.Config).
			SetType("access_key").
			SetAccessKeyId("test-key").
			SetAccessKeySecret("test-secret"))
		if err != nil {
			t.Fatalf("failed to create credential: %s", err)
		}
		config := &config.Config{AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
			RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http", Endpoints: new(sync.Map),
			SignVersion: new(sync.Map), SkipRegionValidation: true}
		c, err := tfclient.NewClient(config)
		if err != nil {
			t.Fatalf("failed to create client: %s", err)
		}
		return c
	}

	crResource := unitTestProvider().ResourcesMap["alicloud_cr_ee_instance"]

	// The P1 replay's observed instance: the QueryAvailableInstances refresh
	// reports AutoRenewal with RenewalDuration 12 — the values Read maps to
	// renewal_status / renew_period.
	getInstanceResponse := map[string]interface{}{
		"Code":                  "Success",
		"InstanceId":            "cri-unit-mock",
		"InstanceName":          "tf-unit-cr",
		"InstanceStatus":        "RUNNING",
		"InstanceSpecification": "Standard",
		"ResourceGroupId":       "",
		"CreateTime":            int64(1733097600000),
		"Tags":                  []interface{}{},
	}
	queryAvailableInstancesResponse := map[string]interface{}{
		"Code": "Success",
		"Data": map[string]interface{}{
			"InstanceList": []interface{}{
				map[string]interface{}{
					"SubscriptionType": "Subscription",
					"RenewStatus":      "AutoRenewal",
					"RenewalDuration":  12,
					"EndTime":          "2027-12-02T00:00:00Z",
					"Region":           "cn-hangzhou",
					"CreateTime":       int64(1733097600000),
				},
			},
		},
	}
	listInstanceEndpointResponse := map[string]interface{}{
		"Endpoints": []interface{}{},
	}

	type unmanagedRenewalLog struct {
		createInstance int
		setRenewal     int
		tagResources   int
		setRenewalBody map[string]interface{}
	}
	newPatch := func(log *unmanagedRenewalLog) *gomonkey.Patches {
		return gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest",
			func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string,
				_ map[string]interface{}, body map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				switch *action {
				case "CreateInstance":
					log.createInstance++
					return map[string]interface{}{"Code": "Success"}, nil
				case "SetRenewal":
					log.setRenewal++
					log.setRenewalBody = body
					return map[string]interface{}{"Code": "Success"}, nil
				case "TagResources":
					log.tagResources++
					return map[string]interface{}{"Code": "Success"}, nil
				case "GetInstance":
					return getInstanceResponse, nil
				case "QueryAvailableInstances":
					return queryAvailableInstancesResponse, nil
				case "ListInstanceEndpoint":
					return listInstanceEndpointResponse, nil
				}
				return map[string]interface{}{"Code": "Success"}, nil
			})
	}

	// newObservedState builds the prior state the SDK replay would refresh:
	// an existing Subscription instance observed with AutoRenewal and a
	// renewal period of 12.
	newObservedState := func(t *testing.T) *sdktf.InstanceState {
		prev := schema.TestResourceDataRaw(t, crResource.Schema, map[string]interface{}{
			"instance_name":  "tf-unit-cr",
			"instance_type":  "Standard",
			"payment_type":   "Subscription",
			"renewal_status": "AutoRenewal",
			"renew_period":   12,
		})
		prev.SetId("cri-unit-mock")
		return prev.State()
	}

	// UnmanagedRenewalPlansNoChangeAcrossSuccessiveRounds: the exact P1 —
	// the config omits both renewal arguments on the observed instance. Each
	// of the two successive rounds must plan no renewal change: with the
	// Optional-only schema the first round planned renew_period 12→0 and the
	// apply failed at the required-period guard. Resource.Diff returns a nil
	// diff when the plan is empty — the strongest no-op outcome (nothing at
	// all is planned). A non-nil diff (the first round typically also plans
	// reads for Computed attributes absent from the hand-built prior state)
	// is applied to prove the update handler no longer trips the guard on
	// the unmanaged omission, and zero SetRenewal / CreateInstance requests
	// prove neither a renewal call nor a re-purchase was issued.
	t.Run("UnmanagedRenewalPlansNoChangeAcrossSuccessiveRounds", func(t *testing.T) {
		log := &unmanagedRenewalLog{}
		patches := newPatch(log)
		defer patches.Reset()

		config := map[string]interface{}{
			"instance_name": "tf-unit-cr",
			"instance_type": "Standard",
			"payment_type":  "Subscription",
		}
		state := newObservedState(t)
		for round := 1; round <= 2; round++ {
			diff, err := crResource.Diff(context.Background(), state, sdktf.NewResourceConfigRaw(config), newClient())
			if err != nil {
				t.Fatalf("diff for no-op round %d failed: %v", round, err)
			}
			// A nil diff means the plan is empty: no renewal change and
			// nothing else to apply. Terraform core would not call the
			// provider for an empty plan (and Resource.Apply cannot take a
			// nil diff), so a clean empty plan is the no-op result itself.
			if diff == nil {
				continue
			}
			assert.Nil(t, diff.Attributes["renew_period"],
				"round %d planned a renew_period change: %#v", round, diff.Attributes["renew_period"])
			assert.Nil(t, diff.Attributes["renewal_status"],
				"round %d planned a renewal_status change: %#v", round, diff.Attributes["renewal_status"])
			assert.False(t, diff.RequiresNew(), "round %d planned a replacement", round)
			applied, diags := crResource.Apply(context.Background(), state, diff, newClient())
			if diags.HasError() {
				t.Fatalf("apply for no-op round %d failed: %v", round, diags)
			}
			if applied == nil || applied.ID != "cri-unit-mock" {
				t.Fatalf("unexpected state after no-op round %d: %#v", round, applied)
			}
			assert.Equal(t, "AutoRenewal", applied.Attributes["renewal_status"],
				"round %d lost the observed renewal_status", round)
			assert.Equal(t, "12", applied.Attributes["renew_period"],
				"round %d lost the observed renew_period", round)
			state = applied
		}

		assert.Equal(t, 0, log.setRenewal)
		assert.Equal(t, 0, log.createInstance)
	})

	// UnrelatedUpdateLeavesRenewalUntouched: a tags-only update on the
	// observed instance with renewal still unmanaged applies in place, tags
	// the instance once, and never issues a billing request — the omission
	// must not turn an unrelated update into a renewal change.
	t.Run("UnrelatedUpdateLeavesRenewalUntouched", func(t *testing.T) {
		log := &unmanagedRenewalLog{}
		patches := newPatch(log)
		defer patches.Reset()

		config := map[string]interface{}{
			"instance_name": "tf-unit-cr",
			"instance_type": "Standard",
			"payment_type":  "Subscription",
			"tags":          map[string]interface{}{"Env": "P1Replay"},
		}
		prevState := newObservedState(t)
		diff, err := crResource.Diff(context.Background(), prevState, sdktf.NewResourceConfigRaw(config), newClient())
		if err != nil || diff == nil {
			t.Fatalf("diff for the tags update failed: %v", err)
		}
		assert.Nil(t, diff.Attributes["renew_period"])
		assert.Nil(t, diff.Attributes["renewal_status"])
		state, diags := crResource.Apply(context.Background(), prevState, diff, newClient())
		if diags.HasError() {
			t.Fatalf("tags update through the public entry failed: %v", diags)
		}

		assert.Equal(t, 1, log.tagResources)
		assert.Equal(t, 0, log.setRenewal)
		assert.Equal(t, 0, log.createInstance)
		if state == nil || state.ID != "cri-unit-mock" {
			t.Fatalf("unexpected state after the tags update: %#v", state)
		}
	})

	// ExplicitRenewalChangeStillCallsSetRenewal: with the period preserved
	// when unmanaged, an explicitly configured change under AutoRenewal
	// (12→3) must keep flowing to SetRenewal exactly once with the
	// configured values — preserving the observed period must not suppress
	// managed changes.
	t.Run("ExplicitRenewalChangeStillCallsSetRenewal", func(t *testing.T) {
		log := &unmanagedRenewalLog{}
		patches := newPatch(log)
		defer patches.Reset()

		config := map[string]interface{}{
			"instance_name":  "tf-unit-cr",
			"instance_type":  "Standard",
			"payment_type":   "Subscription",
			"renewal_status": "AutoRenewal",
			"renew_period":   3,
		}
		prevState := newObservedState(t)
		diff, err := crResource.Diff(context.Background(), prevState, sdktf.NewResourceConfigRaw(config), newClient())
		if err != nil || diff == nil {
			t.Fatalf("diff for the explicit renewal change failed: %v", err)
		}
		if diff.Attributes["renew_period"] == nil {
			t.Fatalf("explicit renew_period change lost from the plan: %#v", diff.Attributes)
		}
		state, diags := crResource.Apply(context.Background(), prevState, diff, newClient())
		if diags.HasError() {
			t.Fatalf("renewal change through the public entry failed: %v", diags)
		}

		assert.Equal(t, 1, log.setRenewal)
		assert.Equal(t, "cri-unit-mock", log.setRenewalBody["InstanceIDs"])
		assert.Equal(t, "AutoRenewal", log.setRenewalBody["RenewalStatus"])
		assert.Equal(t, "M", log.setRenewalBody["RenewalPeriodUnit"])
		assert.Equal(t, 3, log.setRenewalBody["RenewalPeriod"])
		assert.Equal(t, 0, log.createInstance)
		if state == nil || state.ID != "cri-unit-mock" {
			t.Fatalf("unexpected state after the renewal change: %#v", state)
		}
	})
}
