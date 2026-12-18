package amqpopen_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/amqpopen"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Case 1
func TestAccAliCloudOnsStaticAccount_basic1775(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_amqp_static_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudOnsStaticAccountMap1775)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return amqpopen.NewAmqpOpenService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAmqpStaticAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sAmqpStaticAccount%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudOnsStaticAccountBasicDependence1775)
	// A suffixed (fake) key is used for PLAN-LEVEL rotation assertions only:
	// the server validates access_key and secret_key as one RAM credential
	// pair (CreateOrGetAccount rejects a secret_key that does not belong to
	// the configured access_key with a signature-validation error), so
	// applying such a value can never succeed and a "same access_key with a
	// different secret_key" rotation does not exist in the real credential
	// system. The plan-level assertions below keep verifying that a genuinely
	// changed key is never mistaken for the state removal, while the real
	// replacement path (the F-03 regression) is exercised through a tainted
	// replacement with the genuine credential pair.
	rotatedSecretKey := fmt.Sprintf("%s-rotated", os.Getenv("ALICLOUD_SECRET_KEY"))
	var accountCreateTime string
	// Snapshot of the applied state the import step compares its stable
	// attributes against (filled by captureAmqpStaticAccountState in the
	// replacement step immediately before the import).
	var appliedAccount *terraform.InstanceState
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": "${data.alicloud_amqp_instances.default.ids.0}",
					"access_key":  os.Getenv("ALICLOUD_ACCESS_KEY"),
					"secret_key":  os.Getenv("ALICLOUD_SECRET_KEY"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						// default (remove_sensitive_from_state unset):
						// password persisted from the API — the "existing
						// resource" baseline the toggle steps below start from.
						"password": acctest.CHECKSET,
					}),
					// Records create_time for the later no-replacement
					// assertions: the account is never recreated below until
					// the deliberate rotation step.
					checkAmqpStaticAccountCreateTime(resourceId, &accountCreateTime, false),
				),
			},
			// Toggling remove_sensitive_from_state on the resource created by
			// the previous step is an in-place update: the resource has no
			// server-side update operation, so the no-op Update only re-reads,
			// and the switch replaces BOTH the password and the user-provided
			// secret_key in state (the key with the non-reversible
			// tf-removed:<sha256> marker) without any ForceNew attribute
			// change. This covers the existing-resource upgrade path: apply
			// the argument once and the sensitive values an older provider
			// version wrote are cleared in that same apply.
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":                 "${data.alicloud_amqp_instances.default.ids.0}",
					"access_key":                  os.Getenv("ALICLOUD_ACCESS_KEY"),
					"secret_key":                  os.Getenv("ALICLOUD_SECRET_KEY"),
					"remove_sensitive_from_state": true,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						"password":    "",
						"secret_key":  acctest.REGEXMATCH + "^tf-removed:[0-9a-f]{64}$",
					}),
					checkAmqpStaticAccountCreateTime(resourceId, &accountCreateTime, false),
				),
			},
			// Re-applying the same configuration with the switch on must
			// produce an empty plan: the DiffSuppressFunc on secret_key
			// (amqpStaticAccountSecretKeyDiffSuppressFunc) suppresses the
			// state-marker-vs-config-value diff that the Read clearing would
			// otherwise record as a ForceNew change on every plan — the
			// permanent rebuild loop this design exists to prevent.
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":                 "${data.alicloud_amqp_instances.default.ids.0}",
					"access_key":                  os.Getenv("ALICLOUD_ACCESS_KEY"),
					"secret_key":                  os.Getenv("ALICLOUD_SECRET_KEY"),
					"remove_sensitive_from_state": true,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			// Toggling back to false re-populates the password from the API and
			// the secret_key from the configuration in the same in-place apply:
			// while the switch was on, Read had replaced the state secret_key
			// with the tf-removed:<sha256> marker, and the toggle-off plan sees
			// state marker vs config value. Suppression is keyed on the switch
			// being true in STATE (the clearing happened), not in the new
			// configuration, and the marker digest proves the config value is
			// the same key — so the plan stays an update and never records a
			// replacement. This is the core F-02 regression: with the
			// suppression keyed on the configuration-side switch, this exact
			// plan showed secret_key # forces replacement and the apply
			// DeleteAccount + CreateOrGetAccount'd the account, regenerating
			// the password and invalidating the old one even though neither
			// the account nor the key had changed.
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":                 "${data.alicloud_amqp_instances.default.ids.0}",
					"access_key":                  os.Getenv("ALICLOUD_ACCESS_KEY"),
					"secret_key":                  os.Getenv("ALICLOUD_SECRET_KEY"),
					"remove_sensitive_from_state": false,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						"password":    acctest.CHECKSET,
						"secret_key":  acctest.CHECKSET,
					}),
					// The account is the same one the first step created: the
					// create_time (and with it the password) must be unchanged
					// by the toggle round-trip.
					checkAmqpStaticAccountCreateTime(resourceId, &accountCreateTime, false),
				),
			},
			// A real secret_key rotation from the steady switch-off state plans a
			// replacement: the rotated key hashes to a digest that differs from
			// the re-persisted state value's, so the diff is not suppressed and
			// the ForceNew attribute stands. This is asserted at PLAN LEVEL
			// only: the server validates access_key and secret_key as one RAM
			// credential pair, so applying a suffixed (non-pair) key would be
			// rejected by the CreateOrGetAccount signature check — a real
			// rotation applies a genuinely different credential pair, which the
			// tainted-replacement step below exercises with the genuine pair.
			// (PlanOnly steps run their plan checks through PostApplyPreRefresh,
			// as there is no PreApply plan with that flag set.)
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":                 "${data.alicloud_amqp_instances.default.ids.0}",
					"access_key":                  os.Getenv("ALICLOUD_ACCESS_KEY"),
					"secret_key":                  rotatedSecretKey,
					"remove_sensitive_from_state": false,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
			// Re-enable the switch so the state secret_key is cleared back to
			// the tf-removed marker: in-place again (the account created by the
			// first step is untouched), and the set-up for the rotation and
			// replacement steps below. The configuration keeps the genuine
			// credential pair — the previous step's rotated value was plan-only
			// and never applied, so the state still holds the genuine key.
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":                 "${data.alicloud_amqp_instances.default.ids.0}",
					"access_key":                  os.Getenv("ALICLOUD_ACCESS_KEY"),
					"secret_key":                  os.Getenv("ALICLOUD_SECRET_KEY"),
					"remove_sensitive_from_state": true,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						"password":    "",
						"secret_key":  acctest.REGEXMATCH + "^tf-removed:[0-9a-f]{64}$",
					}),
					checkAmqpStaticAccountCreateTime(resourceId, &accountCreateTime, false),
				),
			},
			// A real secret_key rotation while the switch is on also plans a
			// replacement, again at plan level only: the rotated key hashes to
			// a digest that differs from the tf-removed marker's, so the
			// suppression never mistakes a genuine rotation for the clearing
			// residual — the other half of the F-02 regression (a rotation
			// must not be silently swallowed while the switch is on).
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":                 "${data.alicloud_amqp_instances.default.ids.0}",
					"access_key":                  os.Getenv("ALICLOUD_ACCESS_KEY"),
					"secret_key":                  rotatedSecretKey,
					"remove_sensitive_from_state": true,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
			// F-03 regression, cloud-side: a ForceNew replacement triggered while
			// the switch is on — here a terraform taint, the same replacement
			// semantics as changing another ForceNew attribute (instance_id/
			// access_key) in real usage — must still create the replacement
			// account successfully. The configuration keeps the GENUINE
			// credential pair: the previous step's rotated value was plan-only
			// and never applied, and a suffixed (fake) pair would be rejected by
			// the CreateOrGetAccount signature validation anyway. The
			// DiffSuppressFunc drops the cleared-key residual from the
			// replacement diff (the marker digest matches the configured key),
			// so the replacement Create starts stateless and must recover the
			// configured secret_key from the raw configuration to sign
			// CreateOrGetAccount; before the fallback it silently omitted
			// the required signature/secretSign and the apply failed with
			// the old account already deleted, leaving the resource
			// unrecoverable without manual repair.
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":                 "${data.alicloud_amqp_instances.default.ids.0}",
					"access_key":                  os.Getenv("ALICLOUD_ACCESS_KEY"),
					"secret_key":                  os.Getenv("ALICLOUD_SECRET_KEY"),
					"remove_sensitive_from_state": true,
				}),
				Taint: []string{resourceId},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						// The switch stays on across the replacement: the
						// fresh account's Read still clears both secrets
						// from state.
						"password":   "",
						"secret_key": acctest.REGEXMATCH + "^tf-removed:[0-9a-f]{64}$",
					}),
					// Recreated exactly once: a fresh account has a fresh
					// create_time; the framework's post-apply re-plan check
					// would fail a second replacement.
					checkAmqpStaticAccountCreateTime(resourceId, &accountCreateTime, true),
					// The import step that follows imports this account:
					// snapshot its applied state for the import check.
					captureAmqpStaticAccountState(resourceId, &appliedAccount),
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				// The global ImportStateVerify comparison stays off for the
				// reason it was switched off: secret_key is a Required +
				// ForceNew create-only credential the ListAccounts API never
				// returns, so an imported state can never hold it, and the
				// TestingCoverageRate checker allowed the base-master
				// ImportStateVerifyIgnore entry only through its neverReadBack
				// exemption — which lapsed once Read started writing
				// secret_key back into state under remove_sensitive_from_state,
				// and a ForceNew attribute may not appear in
				// ImportStateVerifyIgnore. Disabling the WHOLE comparison,
				// though, also dropped the regression on everything the import
				// CAN guarantee, so the import step keeps its assertions
				// through the ImportStateCheck below instead: the ID and its
				// <instance_id>:<access_key> parsing, the stable
				// instance_id/access_key/user_name/master_uid/create_time
				// Read/Import values against the applied state, and the
				// documented post-import behavior of the sensitive fields
				// (password re-persisted from the API while the switch is
				// unset, secret_key empty because the server never returns
				// it — the sole field-level exemption, asserted as actual
				// behavior rather than silently ignored).
				ImportStateVerify: false,
				ImportStateCheck:  checkAmqpStaticAccountImportState(&appliedAccount),
			},
		},
	})
}

// checkAmqpStaticAccountCreateTime records the account create_time on the
// first call and then asserts that it stayed the same (in-place toggle — the
// F-02 regression: a mere remove_sensitive_from_state toggle must never
// recreate the account) or changed (the deliberate tainted replacement, which
// recreates the account exactly once).
func checkAmqpStaticAccountCreateTime(resourceId string, createTime *string, replaced bool) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(resourceId, "create_time", func(v string) error {
		prev := *createTime
		*createTime = v
		if prev == "" {
			return nil
		}
		if replaced && v == prev {
			return fmt.Errorf("create_time %s unchanged, want the static account to be recreated", v)
		}
		if !replaced && v != prev {
			return fmt.Errorf("create_time changed from %s to %s, want an in-place update without recreating the static account", prev, v)
		}
		return nil
	})
}

// captureAmqpStaticAccountState snapshots the applied flatmap state of the
// static account so the import step can compare the imported state against
// the account the configuration produced — the attribute-level regression
// the disabled ImportStateVerify comparison would otherwise carry. The map is
// copied because the framework reuses the live state across steps.
func captureAmqpStaticAccountState(resourceId string, applied **terraform.InstanceState) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil {
			return fmt.Errorf("%s is missing from state", resourceId)
		}
		attributes := make(map[string]string, len(rs.Primary.Attributes))
		for key, value := range rs.Primary.Attributes {
			attributes[key] = value
		}
		*applied = &terraform.InstanceState{ID: rs.Primary.ID, Attributes: attributes}
		return nil
	}
}

// checkAmqpStaticAccountImportState is the targeted replacement for the
// globally disabled ImportStateVerify comparison: secret_key, the one field
// the ListAccounts API never returns, can never match an imported state, and
// a ForceNew attribute may not be listed in ImportStateVerifyIgnore — so
// instead of ignoring that single field (or switching the whole comparison
// off), every attribute the import CAN guarantee is asserted individually.
func checkAmqpStaticAccountImportState(applied **terraform.InstanceState) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if applied == nil || *applied == nil {
			return fmt.Errorf("the applied state was not captured before the import step")
		}
		if len(states) != 1 {
			return fmt.Errorf("expected one imported state, got %d", len(states))
		}
		imported := states[0]
		if imported.ID == "" {
			return fmt.Errorf("imported state has an empty id")
		}
		// ImportStatePassthrough carries the ID; Read parses it back into
		// instance_id/access_key, so each must equal its ID part.
		parts := strings.Split(imported.ID, ":")
		if len(parts) != 2 {
			return fmt.Errorf("imported id %q does not format as <instance_id>:<access_key>", imported.ID)
		}
		// The import must resolve the very account the configuration created.
		if imported.ID != (*applied).ID {
			return fmt.Errorf("imported id %s, want the same account as the applied state (%s)", imported.ID, (*applied).ID)
		}
		// The stable attributes Read populates from the ListAccounts object
		// must match the applied state of the same account — create_time
		// equality additionally proves the import resolved the account itself
		// rather than a different one on the instance.
		want := map[string]string{
			"instance_id": parts[0],
			"access_key":  parts[1],
			"user_name":   (*applied).Attributes["user_name"],
			"master_uid":  (*applied).Attributes["master_uid"],
			"create_time": (*applied).Attributes["create_time"],
		}
		for key, value := range want {
			if got := imported.Attributes[key]; got != value {
				return fmt.Errorf("imported state %s = %q, want %q", key, got, value)
			}
		}
		// The sensitive fields assert their documented post-import behavior.
		// The imported state carries no remove_sensitive_from_state, so Read
		// re-persists the API password (non-empty); secret_key stays empty
		// because the API never returns it — exactly the precondition behind
		// the documented one-time replacement on the first apply of the
		// configuration that sets the switch.
		if got := imported.Attributes["password"]; got == "" {
			return fmt.Errorf("imported state password is empty, want the API password re-persisted while remove_sensitive_from_state is unset in the imported state")
		}
		// The message must never echo the attribute value: a non-empty
		// secret_key is by definition a secret, and echoing it would write
		// the real key into the ACC/CI logs. Stating that the field should
		// not exist is all the diagnostics this failure needs.
		if imported.Attributes["secret_key"] != "" {
			return fmt.Errorf("imported state secret_key should be empty (the ListAccounts API never returns the key) but is unexpectedly non-empty; its value is deliberately not echoed to keep it out of the logs")
		}
		if got := imported.Attributes["remove_sensitive_from_state"]; got == "true" {
			return fmt.Errorf("imported state remove_sensitive_from_state = %q, want unset: an unset switch is what makes the first switch-on apply the documented one-time replacement", got)
		}
		return nil
	}
}

// TestUnitAliCloudAmqpStaticAccountImportStateSecretKeyRedaction guards the
// redaction of the import check's secret_key failure path (no-cloud unit
// regression): the check must still fail while the imported state carries a
// non-empty secret_key, but the error message must never contain the value —
// echoing it would write the real key into the ACC/CI logs. The sentinel is a
// fabricated value that exists nowhere else, so "error does not contain the
// sentinel" is proof the value is not leaked; the fabricated value is
// deliberately absent from the failure messages too.
func TestUnitAliCloudAmqpStaticAccountImportStateSecretKeyRedaction(t *testing.T) {
	const sentinel = "fabricated-secret-key-sentinel-never-a-real-credential"
	applied := &terraform.InstanceState{
		ID: "amqp-instance:fake-access-key",
		Attributes: map[string]string{
			"instance_id": "amqp-instance",
			"access_key":  "fake-access-key",
			"user_name":   "fake-user-name",
			"master_uid":  "1180000000000000",
			"create_time": "1700000000000",
		},
	}
	imported := &terraform.InstanceState{
		ID: applied.ID,
		Attributes: map[string]string{
			"instance_id": "amqp-instance",
			"access_key":  "fake-access-key",
			"user_name":   "fake-user-name",
			"master_uid":  "1180000000000000",
			"create_time": "1700000000000",
			"password":    "fake-api-password",
			"secret_key":  sentinel,
		},
	}

	err := checkAmqpStaticAccountImportState(&applied)([]*terraform.InstanceState{imported})
	if err == nil {
		t.Fatal("expected the import check to fail on an imported state with a non-empty secret_key, got nil")
	}
	if strings.Contains(err.Error(), sentinel) {
		t.Fatal("the import check error echoes the secret_key value: the failure message must never contain it")
	}
}

// amqpStaticAccountUnitTestSentinel is the fabricated secret_key the three
// protocol-level partial-state regressions below configure. It exists nowhere
// else, so a state slot or diagnostic carrying it is proof of a plaintext
// leak — the same sentinel discipline the import-redaction test above uses.
const amqpStaticAccountUnitTestSentinel = "fabricated-secret-key-sentinel-never-a-real-credential"

// amqpStaticAccountUnitTestRemovedMarker recomputes the documented
// remove_sensitive_from_state marker (tf-removed:<hex sha256>) independently
// of the provider implementation, so the assertions below pin the digest
// contract itself, not merely self-consistency with the provider code.
func amqpStaticAccountUnitTestRemovedMarker() string {
	sum := sha256.Sum256([]byte(amqpStaticAccountUnitTestSentinel))
	return "tf-removed:" + hex.EncodeToString(sum[:])
}

// amqpStaticAccountUnitTestClient serves the local amqp-open endpoint to the
// real AliyunClient, so the regressions below drive the actual Diff/Apply
// protocol path — including endpoint resolution, signing and error
// classification — without contacting any cloud account.
func amqpStaticAccountUnitTestClient(t *testing.T, serverURL string) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	// RpcPost("amqp-open", ...) resolves its endpoint through
	// ConvertKebabToSnake → "amqp_open", whose configured-endpoints key is
	// "onsproxy" (with "amqp_open" as the probed-endpoint reuse fallback), so
	// both keys are registered and every request reaches the mock without
	// network endpoint discovery.
	endpoints.Store("onsproxy", endpoint)
	endpoints.Store("amqp_open", endpoint)
	return client
}

// amqpStaticAccountUnitTestRawConfig builds the create-shape raw
// configuration (cty object with every schema attribute present, unset ones
// null) and its shimmed ResourceConfig, the same shape Terraform hands the
// provider at apply time.
func amqpStaticAccountUnitTestRawConfig(removeSensitive bool) (cty.Value, *sdktf.ResourceConfig) {
	resourceSchema := amqpopen.ResourceAmqpStaticAccount()
	block := resourceSchema.CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attributeType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attributeType)
	}
	attrs["instance_id"] = cty.StringVal("amqp-instance")
	attrs["access_key"] = cty.StringVal("fake-access-key")
	attrs["secret_key"] = cty.StringVal(amqpStaticAccountUnitTestSentinel)
	attrs["remove_sensitive_from_state"] = cty.BoolVal(removeSensitive)
	raw := cty.ObjectVal(attrs)
	return raw, sdktf.NewResourceConfigShimmed(raw, block)
}

func amqpStaticAccountUnitTestSetTimeoutMeta(diff *sdktf.InstanceDiff) {
	diff.Meta = map[string]interface{}{
		schema.TimeoutKey: map[string]interface{}{
			schema.TimeoutCreate: 5 * time.Minute,
			schema.TimeoutUpdate: 5 * time.Minute,
			schema.TimeoutDelete: 5 * time.Minute,
		},
	}
}

// amqpStaticAccountUnitTestDiagnosticText joins a diagnostics' summaries and
// details so the regressions can assert on the surfaced error text.
func amqpStaticAccountUnitTestDiagnosticText(diags diag.Diagnostics) string {
	var text strings.Builder
	for _, d := range diags {
		text.WriteString(d.Summary)
		text.WriteString(d.Detail)
	}
	return text.String()
}

// amqpStaticAccountUnitTestAssertSanitized asserts the sanitized slots every
// sanitized apply — failed or successful — must persist: the removed-key
// marker digest of the sentinel, an empty password, and no plaintext
// sentinel anywhere in the state or the diagnostics.
func amqpStaticAccountUnitTestAssertSanitized(t *testing.T, state *sdktf.InstanceState, diags diag.Diagnostics) {
	t.Helper()
	if got := state.Attributes["secret_key"]; got != amqpStaticAccountUnitTestRemovedMarker() {
		t.Errorf("state secret_key = %q, want the removed-key marker digest of the sentinel", got)
	}
	if got := state.Attributes["password"]; got != "" {
		t.Errorf("state password = %q, want the empty string", got)
	}
	for key, value := range state.Attributes {
		if strings.Contains(value, amqpStaticAccountUnitTestSentinel) {
			t.Errorf("state attribute %s carries the plaintext sentinel", key)
		}
	}
	if text := amqpStaticAccountUnitTestDiagnosticText(diags); strings.Contains(text, amqpStaticAccountUnitTestSentinel) {
		t.Errorf("diagnostics echo the plaintext sentinel: %s", text)
	}
}

// TestUnitAliCloudAmqpStaticAccountCreateSanitizesPartialStateOnReadFailure is
// the protocol-level regression for the reported P1: with
// remove_sensitive_from_state=true, CreateOrGetAccount succeeds and the
// post-create ListAccounts lookup returns an injected permanent 403. The
// failed apply must still persist its partial state sanitized — the marker
// digest and an empty password — instead of the configured secret_key in
// plaintext, which SDKv2 would otherwise merge in from the apply diff. The
// resource identity is established before the fallible read, so the partial
// state keeps the ID; the read error itself must surface unreplaced.
func TestUnitAliCloudAmqpStaticAccountCreateSanitizesPartialStateOnReadFailure(t *testing.T) {
	var mu sync.Mutex
	createCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Form.Get("Action"); action {
		case "CreateOrGetAccount":
			mu.Lock()
			createCalls++
			mu.Unlock()
			_, _ = w.Write([]byte(`{"Success":true}`))
		case "ListAccounts":
			// The injected permanent 403 from the P1 replay. Its code, status
			// and message keep helper.NeedRetry false (not Throttling or
			// ServiceUnavailable, not a 5xx) and errs.NotFoundError false
			// (403 with no not-found wording), so the read fails immediately
			// after the account is already created.
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"Code":"Forbidden","Message":"injected permanent failure for the partial-state regression","StatusCode":403,"RequestId":"unit-test"}`))
		default:
			t.Errorf("unexpected action: %q", action)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"unexpected action"}`))
		}
	}))
	t.Cleanup(server.Close)

	resourceSchema := amqpopen.ResourceAmqpStaticAccount()
	raw, config := amqpStaticAccountUnitTestRawConfig(true)
	diff, err := resourceSchema.Diff(context.Background(), nil, config, nil)
	if err != nil {
		t.Fatalf("create plan through the public resource entry failed: %s", err)
	}
	if diff == nil {
		t.Fatal("expected a create diff")
	}
	diff.RawConfig = raw
	amqpStaticAccountUnitTestSetTimeoutMeta(diff)

	state, diags := resourceSchema.Apply(context.Background(), nil, diff, amqpStaticAccountUnitTestClient(t, server.URL))
	if !diags.HasError() {
		t.Fatalf("the injected permanent ListAccounts failure must fail the create apply, got success: %v", diags)
	}
	if state == nil {
		t.Fatal("the failed apply must still return its partial state")
	}
	mu.Lock()
	calls := createCalls
	mu.Unlock()
	if calls != 1 {
		t.Fatalf("expected exactly one CreateOrGetAccount call before the failing read, got %d", calls)
	}
	if state.ID != "amqp-instance:fake-access-key" {
		t.Fatalf("partial state id = %q, want the created account identity", state.ID)
	}
	amqpStaticAccountUnitTestAssertSanitized(t, state, diags)
	// The original read diagnostic must survive sanitization unreplaced: the
	// error still names the failing ListAccounts call.
	if text := amqpStaticAccountUnitTestDiagnosticText(diags); !strings.Contains(text, "ListAccounts") {
		t.Fatalf("the failed apply must surface the original ListAccounts read error, got: %s", text)
	}
}

// TestUnitAliCloudAmqpStaticAccountUpdateSanitizesPartialStateOnReadFailure is
// the update-path half of the P1: an existing account in its steady
// switch-off state (plaintext secret_key from the configuration, password
// from the API) toggles remove_sensitive_from_state to true, and the
// in-place re-read fails with the injected permanent 403. The failed toggle
// apply must not persist the pre-toggle plaintext values SDKv2 would
// otherwise carry over from the prior state — the partial state keeps the
// resource ID and the applied switch value, and its secret slots are the
// same sanitized ones a successful toggle would persist.
func TestUnitAliCloudAmqpStaticAccountUpdateSanitizesPartialStateOnReadFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		// The toggle apply issues no write call — the amqp-open API has no
		// update operation for static accounts — so the only request the mock
		// must serve is the ListAccounts the in-place re-read sends, which
		// fails permanently.
		switch action := r.Form.Get("Action"); action {
		case "ListAccounts":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"Code":"Forbidden","Message":"injected permanent failure for the partial-state regression","StatusCode":403,"RequestId":"unit-test"}`))
		default:
			t.Errorf("unexpected action: %q", action)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"unexpected action"}`))
		}
	}))
	t.Cleanup(server.Close)

	// The pre-toggle steady state: switch off, the plaintext values a state
	// created (or toggled) before enabling remove_sensitive_from_state holds.
	priorState := &sdktf.InstanceState{
		ID: "amqp-instance:fake-access-key",
		Attributes: map[string]string{
			"id":                          "amqp-instance:fake-access-key",
			"instance_id":                 "amqp-instance",
			"access_key":                  "fake-access-key",
			"secret_key":                  amqpStaticAccountUnitTestSentinel,
			"user_name":                   "fake-user-name",
			"password":                    "fake-api-password",
			"remove_sensitive_from_state": "false",
			"master_uid":                  "1180000000000000",
			"create_time":                 "1700000000000",
		},
	}
	resourceSchema := amqpopen.ResourceAmqpStaticAccount()
	raw, config := amqpStaticAccountUnitTestRawConfig(true)
	priorState.RawConfig = raw
	diff, err := resourceSchema.Diff(context.Background(), priorState, config, nil)
	if err != nil {
		t.Fatalf("toggle plan through the public resource entry failed: %s", err)
	}
	if diff == nil {
		t.Fatal("expected the toggle plan to produce a diff")
	}
	if diff.RequiresNew() {
		t.Fatalf("the toggle must apply in place, got a replacement plan: %#v", diff)
	}
	diff.RawConfig = raw
	amqpStaticAccountUnitTestSetTimeoutMeta(diff)

	state, diags := resourceSchema.Apply(context.Background(), priorState, diff, amqpStaticAccountUnitTestClient(t, server.URL))
	if !diags.HasError() {
		t.Fatalf("the injected permanent ListAccounts failure must fail the toggle apply, got success: %v", diags)
	}
	if state == nil {
		t.Fatal("the failed apply must still return its partial state")
	}
	if state.ID != "amqp-instance:fake-access-key" {
		t.Fatalf("partial state id = %q, want the account identity preserved", state.ID)
	}
	if got := state.Attributes["remove_sensitive_from_state"]; got != "true" {
		t.Fatalf("partial state remove_sensitive_from_state = %q, want the toggle to have applied", got)
	}
	amqpStaticAccountUnitTestAssertSanitized(t, state, diags)
	if text := amqpStaticAccountUnitTestDiagnosticText(diags); !strings.Contains(text, "ListAccounts") {
		t.Fatalf("the failed apply must surface the original ListAccounts read error, got: %s", text)
	}
}

// TestUnitAliCloudAmqpStaticAccountSanitizedCreateMatchesSuccessfulCreate
// pins the success path and the digest semantics: a create where both
// CreateOrGetAccount and the ListAccounts read succeed persists exactly the
// same sanitized secret slots as the failed-apply regressions above — the
// same marker digest and an empty password, only the read-backed computed
// fields differing. It then replans against the sanitized state with the
// original plaintext configuration: the marker's digest matches the
// configured key, so the DiffSuppressFunc drops the residual and the plan
// stays free of any secret_key replacement.
func TestUnitAliCloudAmqpStaticAccountSanitizedCreateMatchesSuccessfulCreate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Form.Get("Action"); action {
		case "CreateOrGetAccount":
			_, _ = w.Write([]byte(`{"Success":true}`))
		case "ListAccounts":
			// Shaped as DescribeAmqpStaticAccount parses it: Data keyed by
			// instance id, the account matched by accessKey.
			_, _ = w.Write([]byte(`{"Data":{"amqp-instance":[{"accessKey":"fake-access-key","userName":"fake-user-name","password":"fake-api-password","masterUid":"1180000000000000","createTimestamp":"1700000000000"}]}}`))
		default:
			t.Errorf("unexpected action: %q", action)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"unexpected action"}`))
		}
	}))
	t.Cleanup(server.Close)

	resourceSchema := amqpopen.ResourceAmqpStaticAccount()
	raw, config := amqpStaticAccountUnitTestRawConfig(true)
	diff, err := resourceSchema.Diff(context.Background(), nil, config, nil)
	if err != nil {
		t.Fatalf("create plan through the public resource entry failed: %s", err)
	}
	if diff == nil {
		t.Fatal("expected a create diff")
	}
	diff.RawConfig = raw
	amqpStaticAccountUnitTestSetTimeoutMeta(diff)

	state, diags := resourceSchema.Apply(context.Background(), nil, diff, amqpStaticAccountUnitTestClient(t, server.URL))
	if diags.HasError() {
		t.Fatalf("the successful create apply must not error: %v", diags)
	}
	if state == nil || state.ID == "" {
		t.Fatal("the successful create must return applied state carrying the resource id")
	}
	if got := state.Attributes["user_name"]; got != "fake-user-name" {
		t.Fatalf("applied state user_name = %q, want the read-backed value", got)
	}
	if got := state.Attributes["master_uid"]; got != "1180000000000000" {
		t.Fatalf("applied state master_uid = %q, want the read-backed value", got)
	}
	if got := state.Attributes["create_time"]; got != "1700000000000" {
		t.Fatalf("applied state create_time = %q, want the read-backed value", got)
	}
	amqpStaticAccountUnitTestAssertSanitized(t, state, diags)

	nextDiff, err := resourceSchema.Diff(context.Background(), state, config, nil)
	if err != nil {
		t.Fatalf("plan against the sanitized state failed: %s", err)
	}
	if nextDiff == nil {
		return
	}
	if attr, ok := nextDiff.Attributes["secret_key"]; ok {
		t.Fatalf("plan against the sanitized state must not diff secret_key (the marker digest matches the configured key), got %#v", attr)
	}
	if nextDiff.RequiresNew() {
		t.Fatalf("plan against the sanitized state must not plan a replacement: %#v", nextDiff)
	}
}

var AliCloudOnsStaticAccountMap1775 = map[string]string{
	"user_name":   acctest.CHECKSET,
	"password":    acctest.CHECKSET,
	"master_uid":  acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

// The dependency pins the provider region to cn-hangzhou: the ACC runner's
// default test region is cn-beijing, but the only SERVING AMQP instance the
// test account owns (a required precondition — data.alicloud_amqp_instances
// filters by the provider region) lives in cn-hangzhou, so the data source
// would otherwise resolve an empty instance list. Same pattern as
// testAccKmsValueAddedServiceTwoRegionsConfig.
func AliCloudOnsStaticAccountBasicDependence1775(name string) string {
	return fmt.Sprintf(`
	provider "alicloud" {
	  region = "cn-hangzhou"
	}

	variable "name" {
  		default = "%s"
	}

	data "alicloud_amqp_instances" "default" {
	  status = "SERVING"
	}
`, name)
}
