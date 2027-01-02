package apig_test

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigPolicyAttachmentResourceId = "alicloud_apig_policy_attachment.default"

func TestAccAliCloudApigPolicyAttachment_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-policy-attachment-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigPolicyAttachmentResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPolicyAttachmentConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "policy_id", "alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "gateway_id", "alicloud_apig_gateway.default", "id"),
					resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "environment_id", "alicloud_apig_gateway.default", "environments.0.environment_id"),
					resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "attach_resource_id", "alicloud_apig_http_api.attachment", "id"),
					resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "attach_resource_type", "HttpApi"),
				),
			},
			{
				ResourceName:      apigPolicyAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Every writable attribute is RequiresReplace, so a timeouts-only
			// change is the only plan that reaches Update in place. The two
			// steps below drive that path twice (setting the block, then
			// changing its value) and assert the Update read-back kept every
			// attribute known and populated instead of persisting the
			// Computed-only config as an unknown value.
			{
				Config: testAccApigPolicyAttachmentConfigWithTimeouts(name, "10m"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigPolicyAttachmentPostUpdate(),
					resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "timeouts.create", "10m"),
				),
			},
			{
				Config: testAccApigPolicyAttachmentConfigWithTimeouts(name, "15m"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigPolicyAttachmentPostUpdate(),
					resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "timeouts.create", "15m"),
				),
			},
		},
	})
}

// testAccCheckApigPolicyAttachmentPostUpdate asserts the state a
// timeouts-only update must leave behind: the id is kept, every ForceNew
// attribute still carries its configured value (Update must not regress them
// to unknown or empty), and the Computed-only config is a known, non-empty
// value read back from the remote attachment instead of the plan's unknown.
func testAccCheckApigPolicyAttachmentPostUpdate() resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttrSet(apigPolicyAttachmentResourceId, "id"),
		resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "policy_id", "alicloud_apig_policy.default", "id"),
		resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "gateway_id", "alicloud_apig_gateway.default", "id"),
		resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "environment_id", "alicloud_apig_gateway.default", "environments.0.environment_id"),
		resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "attach_resource_id", "alicloud_apig_http_api.attachment", "id"),
		resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "attach_resource_type", "HttpApi"),
		resource.TestCheckResourceAttrSet(apigPolicyAttachmentResourceId, "config"),
	)
}

// TestAccAliCloudApigPolicyAttachment_gateway covers a Gateway-level mount,
// whose attachment is environment-independent: the configuration omits
// environment_id, the API assigns the scope, and the value the service
// reports — "*", which ListPolicies documents as covering every environment —
// is recorded in the state. The step after the apply proves the next plan is
// empty, and the import step verifies the read-back maps every field. The
// final step changes only timeouts with environment_id still omitted and
// asserts an in-place update that keeps the attachment id.
func TestAccAliCloudApigPolicyAttachment_gateway(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-policy-attachment-gw-%d", rand)
	var attachmentID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigPolicyAttachmentResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPolicyAttachmentGatewayConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigPolicyAttachmentResourceId, "id"),
					captureApigPolicyAttachmentId(&attachmentID),
					resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "policy_id", "alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "gateway_id", "alicloud_apig_gateway.default", "id"),
					resource.TestCheckResourceAttrPair(apigPolicyAttachmentResourceId, "attach_resource_id", "alicloud_apig_gateway.default", "id"),
					resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "attach_resource_type", "Gateway"),
					resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "environment_id", "*"),
					testAccCheckApigPolicyAttachmentEnvironmentMatchesCloud(
						apigPolicyAttachmentResourceId, "alicloud_apig_policy.default", "alicloud_apig_gateway.default"),
				),
			},
			{
				ResourceName:      apigPolicyAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccApigPolicyAttachmentGatewayConfig(name),
				PlanOnly: true,
			},
			{
				Config: testAccApigPolicyAttachmentGatewayConfigWithTimeouts(name, "10m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(apigPolicyAttachmentResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					checkApigPolicyAttachmentIdUnchanged(&attachmentID),
					resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "environment_id", "*"),
					resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "timeouts.create", "10m"),
					testAccCheckApigPolicyAttachmentEnvironmentMatchesCloud(
						apigPolicyAttachmentResourceId, "alicloud_apig_policy.default", "alicloud_apig_gateway.default"),
				),
			},
		},
	})
}

// TestAccAliCloudApigPolicyAttachment_gatewayConcreteEnvironmentRejected
// covers the other half of the environment contract: explicitly declaring a
// concrete environment for an environment-independent mount must not
// silently record a value the server does not report. The service creates the
// attachment and reports it as environment-independent, so the create fails
// with an identifiable error instead of writing an inconsistent state; the
// following steps run the recovery the error describes — removing
// environment_id and applying again — and verify the tainted attachment is
// destroyed and recreated with the server-assigned scope.
func TestAccAliCloudApigPolicyAttachment_gatewayConcreteEnvironmentRejected(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-policy-attachment-gw-env-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccApigPolicyAttachmentGatewayConcreteEnvironmentConfig(name),
				ExpectError: regexp.MustCompile(`reads back environment-independent`),
			},
			{
				Config: testAccApigPolicyAttachmentGatewayConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttr(apigPolicyAttachmentResourceId, "environment_id", "*"),
					testAccCheckApigPolicyAttachmentEnvironmentMatchesCloud(
						apigPolicyAttachmentResourceId, "alicloud_apig_policy.default", "alicloud_apig_gateway.default"),
				),
			},
			{
				ResourceName:      apigPolicyAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccApigPolicyAttachmentGatewayConfig(name),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudApigPolicyAttachment_dataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-policy-attachment-ds-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigPolicyAttachmentResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPolicyAttachmentDataSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.default", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "ids.0", apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.id", apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.policy_id", "alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.gateway_id", "alicloud_apig_gateway.default", "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.attach_resource_id", "alicloud_apig_http_api.attachment", "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.default", "attachments.0.attach_resource_type", "HttpApi"),
				),
			},
			{
				Config: testAccApigPolicyAttachmentDataSourceFilteredConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.filtered", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.filtered", "ids.0", apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.filtered", "attachments.0.id", apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.filtered", "attachments.0.policy_id", "alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.filtered", "attachments.0.attach_resource_type", "HttpApi"),
				),
			},
			{
				Config: testAccApigPolicyAttachmentDataSourceEmptyConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.empty", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.empty", "attachments.#", "0"),
				),
			},
		},
	})
}

// TestAccAliCloudApigPolicyAttachment_multiRecordNoTakeover pins the boundary
// of the single-binding contract against a record that covers several
// resources. The cloud state is one CreateAndAttachPolicy record binding the
// policy to both HTTP APIs; the configuration then declares
// alicloud_apig_policy_attachment for only one of them. The create must not
// take the record over — DeletePolicyAttachment removes the whole attachment,
// so a state entry for it would make a later destroy remove the binding of
// the API the configuration never declared. The step fails with the
// scope-mismatch error, and the follow-up step verifies through ListPolicies
// directly — not through the Terraform exit code — that the record still
// covers exactly both APIs.
func TestAccAliCloudApigPolicyAttachment_multiRecordNoTakeover(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-policy-attachment-no-takeover-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPolicyAttachmentMultiRecordConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigPolicyAttachmentRecordCovers(
						"alicloud_apig_policy.default", "alicloud_apig_gateway.default",
						[]string{"alicloud_apig_http_api.default", "alicloud_apig_http_api.attachment"}),
				),
			},
			{
				Config: testAccApigPolicyAttachmentMultiRecordWithSingleAttachmentConfig(name),
				ExpectError: regexp.MustCompile(
					`covers a different set of resources|the attachment already exists`),
			},
			{
				Config: testAccApigPolicyAttachmentMultiRecordConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigPolicyAttachmentRecordCovers(
						"alicloud_apig_policy.default", "alicloud_apig_gateway.default",
						[]string{"alicloud_apig_http_api.default", "alicloud_apig_http_api.attachment"}),
				),
			},
		},
	})
}

// TestAccAliCloudApigPolicyAttachment_multiRecordImportReject pins the import
// half of the single-binding contract: importing the record that covers both
// HTTP APIs must fail instead of recording it in the state. GetPolicyAttachment
// reports a record that covers several resources with a comma-joined
// attachResourceId or an attachResourceIds list — forms a single binding
// cannot carry — and DeletePolicyAttachment removes the whole attachment, so
// the read-back guard rejects the import while leaving the remote attachment
// untouched. The import step carries its own Config: the CLI resolves the
// import address in the step configuration and refuses an address the
// configuration does not declare, and the prior step's config declares no
// attachment resource. Plugin-testing writes that config to a fresh directory
// for terraform import only — it is never applied — so the multi-record policy
// and its covered set survive the step untouched.
func TestAccAliCloudApigPolicyAttachment_multiRecordImportReject(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-policy-attachment-import-%d", rand)

	var multiRecordId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPolicyAttachmentMultiRecordConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigPolicyAttachmentResolveRecordId(
						&multiRecordId, "alicloud_apig_policy.default", "alicloud_apig_gateway.default"),
				),
			},
			{
				// Declares the import target in the configuration this step
				// carries: the CLI refuses an import address the config does
				// not declare, and the prior step's config has no attachment
				// resource. The config is written to the fresh import
				// directory and never applied, so it changes nothing remote.
				Config:            testAccApigPolicyAttachmentMultiRecordWithSingleAttachmentConfig(name),
				ResourceName:      apigPolicyAttachmentResourceId,
				ImportState:       true,
				ImportStateVerify: false,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					if multiRecordId == "" {
						return "", fmt.Errorf("multi-record attachment id was not captured")
					}
					return multiRecordId, nil
				},
				ExpectError: regexp.MustCompile(`covers several resources`),
			},
		},
	})
}

// TestAccAliCloudApigPolicyAttachment_preexistingExactMatchNoAdoption pins
// the takeover boundary of the conflict resolution against a real cloud: the
// conflicting attachment covers exactly the declared attach point — here one
// created beforehand by alicloud_apig_policy with attach_resource_ids — and
// the create still must not take it over. This is the end-to-end half of the
// lost-write regression: the unit tests inject the first connection failure
// and the lost 409 response, which a real apply cannot schedule, and prove
// resolution then reports the write as unattributable; this test drives the
// same create against the real Conflict.PolicyAttachConflict and proves the
// remote attachment is what the wording promises it stays — untouched. Every
// failed apply, the retry apply, and the follow-up step all observe the
// attachment through ListPolicies directly, comparing the record id and the
// covered set against the one captured before the first failure. The last
// step runs the recovery path the errors direct the user to: importing the
// conflicting attachment — the same path a user whose create response really
// was lost has to take — and the teardown then destroys the imported
// attachment through this resource, so CheckDestroy verifies the managed
// lifecycle works from import on.
func TestAccAliCloudApigPolicyAttachment_preexistingExactMatchNoAdoption(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-policy-attachment-exact-%d", rand)

	var exactRecordId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPolicyAttachmentDependenceWithoutAttachment(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigPolicyAttachmentRecordCovers(
						"alicloud_apig_policy.default", "alicloud_apig_gateway.default",
						[]string{"alicloud_apig_http_api.default"}),
					testAccCheckApigPolicyAttachmentResolveRecordId(
						&exactRecordId, "alicloud_apig_policy.default", "alicloud_apig_gateway.default"),
				),
			},
			{
				// The pre-existing attachment covers exactly the declared attach
				// point, so the create meets a real Conflict.PolicyAttachConflict
				// whose lookup resolves an exact-match candidate. It must fail
				// without recording anything in the state. A transient transport
				// failure during the create would set the lost-response flag and
				// switch the error to the unattributable wording — either
				// wording is a pass here, taking the attachment over is not.
				Config: testAccApigPolicyAttachmentExactMatchConflictConfig(name),
				ExpectError: regexp.MustCompile(
					`already existed on the server|does not take it over automatically`),
			},
			{
				// The apply a retry of the failed one equals: same conflict,
				// same refusal. This mirrors the P1 scenario's second attempt
				// (first request failed, retried create meets the conflict)
				// as closely as a real apply can: repeated creates against the
				// same pre-existing attachment, none of them converging by
				// adoption.
				Config: testAccApigPolicyAttachmentExactMatchConflictConfig(name),
				ExpectError: regexp.MustCompile(
					`already existed on the server|does not take it over automatically`),
			},
			{
				// The cloud state after both failed applies and their lookups:
				// the same sole attachment record, same id, still covering
				// exactly the one API it covered before the first failure.
				Config: testAccApigPolicyAttachmentDependenceWithoutAttachment(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApigPolicyAttachmentRecordCovers(
						"alicloud_apig_policy.default", "alicloud_apig_gateway.default",
						[]string{"alicloud_apig_http_api.default"}),
					testAccCheckApigPolicyAttachmentRecordIdIs(
						&exactRecordId, "alicloud_apig_policy.default", "alicloud_apig_gateway.default"),
				),
			},
			{
				// The recovery path both conflict wordings direct the user to:
				// import the conflicting attachment. The step carries its own
				// Config because the CLI refuses an import address the
				// configuration does not declare, and the prior step's config
				// has no attachment resource; that config is never applied, so
				// the import observes the attachment without another create.
				//
				// ImportStateVerify stays off: it requires the imported
				// resource to already exist in the prior state with the same
				// type and id, and the failed applies of this test are
				// designed to never record the attachment there — that
				// verification would fail on the very behavior the test
				// exists to prove. The import itself is verified by
				// testAccCheckApigPolicyAttachmentImportState instead, which
				// holds the import to the same standard without the
				// prior-state requirement.
				//
				// ImportStatePersist keeps the imported attachment in the
				// main state of the test case, so the teardown destroy runs
				// through this resource: the managed lifecycle the import
				// recovers into — including destroying the imported record —
				// is exercised end to end, and CheckDestroy then verifies
				// the record is gone.
				Config:             testAccApigPolicyAttachmentExactMatchConflictConfig(name),
				ResourceName:       apigPolicyAttachmentResourceId,
				ImportState:        true,
				ImportStateVerify:  false,
				ImportStatePersist: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					if exactRecordId == "" {
						return "", fmt.Errorf("pre-existing attachment id was not captured")
					}
					return exactRecordId, nil
				},
				ImportStateCheck: testAccCheckApigPolicyAttachmentImportState(&exactRecordId),
			},
		},
	})
}

func captureApigPolicyAttachmentId(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigPolicyAttachmentResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigPolicyAttachmentResourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty id", apigPolicyAttachmentResourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func checkApigPolicyAttachmentIdUnchanged(target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigPolicyAttachmentResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", apigPolicyAttachmentResourceId)
		}
		if *target == "" {
			return fmt.Errorf("attachment id was not captured by an earlier step")
		}
		if rs.Primary.ID != *target {
			return fmt.Errorf("attachment id changed from %s to %s during an in-place update", *target, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckApigPolicyAttachmentDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_policy_attachment" {
			continue
		}

		action := fmt.Sprintf("/v1/policy-attachments/%s", rs.Primary.ID)
		response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"NotFound.PolicyAttachmentNotFound"}) || errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("CheckDestroy (GetPolicyAttachment %s): %s", rs.Primary.ID, err)
		}
		// A successful GET with an empty data body also means the attachment is gone.
		if _, pathErr := jsonpath.Get("$.data", response); pathErr != nil {
			continue
		}
		return fmt.Errorf("policy attachment %s still exists", rs.Primary.ID)
	}
	return nil
}

// testAccCheckApigPolicyAttachmentEnvironmentMatchesCloud ties the recorded
// environment_id to the cloud through two independent reads: the state value
// must equal the GetPolicyAttachment read-back, and that read-back must equal
// the environmentId of the same attachment entry in ListPolicies (the field
// whose "*" value the service documents as environment-independent). It is
// what lets an omitted-environment mount assert the value the API assigned
// instead of only a locally echoed one.
func testAccCheckApigPolicyAttachmentEnvironmentMatchesCloud(attachmentAddress, policyAddress, gatewayAddress string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		attachmentId, err := testAccApigPolicyAttachmentStateId(s, attachmentAddress)
		if err != nil {
			return err
		}
		policyId, err := testAccApigPolicyAttachmentStateId(s, policyAddress)
		if err != nil {
			return err
		}
		gatewayId, err := testAccApigPolicyAttachmentStateId(s, gatewayAddress)
		if err != nil {
			return err
		}
		attachmentState, ok := s.RootModule().Resources[attachmentAddress]
		if !ok {
			return fmt.Errorf("resource %s not found in the state", attachmentAddress)
		}
		stateEnvironment := attachmentState.Primary.Attributes["environment_id"]

		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		action := fmt.Sprintf("/v1/policy-attachments/%s", attachmentId)
		response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
		if err != nil {
			return fmt.Errorf("reading attachment %s: %s", attachmentId, err)
		}
		data, pathErr := jsonpath.Get("$.data", response)
		if pathErr != nil {
			return fmt.Errorf("reading attachment %s: response carries no data: %s", attachmentId, pathErr)
		}
		record, ok := data.(map[string]interface{})
		if !ok {
			return fmt.Errorf("reading attachment %s: response data is not an object", attachmentId)
		}
		serverEnvironment := fmt.Sprint(record["environmentId"])
		if stateEnvironment != serverEnvironment {
			return fmt.Errorf("attachment %s: state environment_id %q does not match the GetPolicyAttachment read-back %q",
				attachmentId, stateEnvironment, serverEnvironment)
		}

		records, err := testAccApigPolicyAttachmentRecordsForPolicy(client, policyId, gatewayId)
		if err != nil {
			return err
		}
		found := false
		listEnvironment := ""
		for _, entry := range records {
			if fmt.Sprint(entry["policyAttachmentId"]) != attachmentId {
				continue
			}
			found = true
			listEnvironment = fmt.Sprint(entry["environmentId"])
			break
		}
		if !found {
			return fmt.Errorf("ListPolicies on gateway %s reports no attachment %s", gatewayId, attachmentId)
		}
		if listEnvironment != serverEnvironment {
			return fmt.Errorf("attachment %s: GetPolicyAttachment environmentId %q does not match the ListPolicies entry %q",
				attachmentId, serverEnvironment, listEnvironment)
		}
		return nil
	}
}

// testAccCheckApigPolicyAttachmentImportState verifies the import step of
// the pre-existing-attachment recovery: the imported instance must carry the
// exact pre-existing record id and every identity attribute, and those
// attributes must match a GetPolicyAttachment read issued independently of
// the import — the same independent-query standard the record checks around
// the failed applies use, applied to what the import wrote into the state.
func testAccCheckApigPolicyAttachmentImportState(expectedRecordId *string) resource.ImportStateCheckFunc {
	identityAttributes := []struct{ attribute, responseKey string }{
		{"policy_id", "policyId"},
		{"gateway_id", "gatewayId"},
		{"environment_id", "environmentId"},
		{"attach_resource_id", "attachResourceId"},
		{"attach_resource_type", "attachResourceType"},
	}

	return func(states []*terraform.InstanceState) error {
		var imported *terraform.InstanceState
		for _, is := range states {
			if is == nil || is.Ephemeral.Type != "alicloud_apig_policy_attachment" {
				continue
			}
			if imported != nil {
				return fmt.Errorf("imported state holds more than one policy attachment")
			}
			imported = is
		}
		if imported == nil {
			return fmt.Errorf("imported state holds no policy attachment")
		}
		if expectedRecordId == nil || *expectedRecordId == "" {
			return fmt.Errorf("pre-existing attachment id was not captured")
		}
		if imported.ID != *expectedRecordId {
			return fmt.Errorf("imported attachment id %q, expected the pre-existing record %q", imported.ID, *expectedRecordId)
		}
		for _, pair := range identityAttributes {
			if imported.Attributes[pair.attribute] == "" {
				return fmt.Errorf("imported attachment %s is missing %s", imported.ID, pair.attribute)
			}
		}

		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		action := fmt.Sprintf("/v1/policy-attachments/%s", imported.ID)
		response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
		if err != nil {
			return fmt.Errorf("verifying imported attachment %s: %s", imported.ID, err)
		}
		data, pathErr := jsonpath.Get("$.data", response)
		if pathErr != nil {
			return fmt.Errorf("verifying imported attachment %s: response carries no data: %s", imported.ID, pathErr)
		}
		record, ok := data.(map[string]interface{})
		if !ok {
			return fmt.Errorf("verifying imported attachment %s: response data is not an object", imported.ID)
		}
		for _, pair := range identityAttributes {
			server := fmt.Sprintf("%v", record[pair.responseKey])
			if server != imported.Attributes[pair.attribute] {
				return fmt.Errorf("imported attachment %s: %s %q does not match the server record %q",
					imported.ID, pair.attribute, imported.Attributes[pair.attribute], server)
			}
		}
		return nil
	}
}

// testAccApigPolicyAttachmentDependence builds the dependency chain:
// gateway (provides the environment) -> http_api (two of them) -> policy
// (attached to the first http_api at creation) -> policy_attachment
// (attached to the second http_api). A distinct target avoids re-attaching
// the policy to a resource it is already attached to.
func testAccApigPolicyAttachmentDependence(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.attachment.id
  attach_resource_type = "HttpApi"
}
`, testAccApigPolicyAttachmentDependenceWithoutAttachment(name))
}

func testAccApigPolicyAttachmentConfig(name string) string {
	return testAccApigPolicyAttachmentDependence(name)
}

// testAccApigPolicyAttachmentConfigWithTimeouts returns the same dependency
// chain with a timeouts block: relative to the plain config the only change
// is the create timeout, so the framework plans an in-place update instead
// of a replacement.
func testAccApigPolicyAttachmentConfigWithTimeouts(name, createTimeout string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.attachment.id
  attach_resource_type = "HttpApi"

  timeouts {
    create = "%s"
  }
}
`, testAccApigPolicyAttachmentDependenceWithoutAttachment(name), createTimeout)
}

// testAccApigPolicyAttachmentGatewayAndApis is the dependency chain the
// policy-attachment tests share: a gateway (whose first environment the
// attachments scope) and two HTTP APIs to attach policies to.
func testAccApigPolicyAttachmentGatewayAndApis(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_http_api" "default" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "policy attachment test http api"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_http_api" "attachment" {
  http_api_name = "${var.name}api2"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "policy attachment target http api"
  base_path     = "/${var.name}2"
}
`, testAccApigPolicyAttachmentGatewayOnly(name))
}

// testAccApigPolicyAttachmentGatewayOnly builds the dependency of the
// Gateway-level mounts: a gateway whose whole instance is the attach target.
func testAccApigPolicyAttachmentGatewayOnly(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}
`, name)
}

// testAccApigPolicyAttachmentGatewayDependence is the Gateway-level
// dependency chain minus the attachment itself: the gateway and the
// standalone IpAccessControl policy the attachment mounts.
func testAccApigPolicyAttachmentGatewayDependence(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy"
  policy_class_name = "IpAccessControl"
  policy_config     = "{\"name\":\"${var.name}-ipacl\",\"ipAccessControlResourceName\":\"${var.name}gw\",\"ipAccessControlResourceType\":\"Gateway\",\"ipAccessControlType\":\"White\",\"ipAccessControlContent\":\"192.168.1.0/24,10.0.0.1\",\"protocolLayer\":\"L7\",\"enable\":true}"
}
`, testAccApigPolicyAttachmentGatewayOnly(name))
}

// testAccApigPolicyAttachmentGatewayConfig mounts the policy on the whole
// gateway and omits environment_id: the mount is environment-independent, so
// the API assigns the scope.
func testAccApigPolicyAttachmentGatewayConfig(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_id   = alicloud_apig_gateway.default.id
  attach_resource_type = "Gateway"
}
`, testAccApigPolicyAttachmentGatewayDependence(name))
}

// testAccApigPolicyAttachmentGatewayConfigWithTimeouts is the Gateway mount
// config with a timeouts block: environment_id stays omitted, so relative to
// the plain config the only change is the create timeout.
func testAccApigPolicyAttachmentGatewayConfigWithTimeouts(name, createTimeout string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_id   = alicloud_apig_gateway.default.id
  attach_resource_type = "Gateway"

  timeouts {
    create = "%s"
  }
}
`, testAccApigPolicyAttachmentGatewayDependence(name), createTimeout)
}

// testAccApigPolicyAttachmentGatewayConcreteEnvironmentConfig declares a
// concrete environment for the environment-independent Gateway mount, the
// shape the create must refuse instead of recording a value the server does
// not report.
func testAccApigPolicyAttachmentGatewayConcreteEnvironmentConfig(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_gateway.default.id
  attach_resource_type = "Gateway"
}
`, testAccApigPolicyAttachmentGatewayDependence(name))
}

// testAccApigPolicyAttachmentDependenceWithoutAttachment is the shared
// dependency chain minus the policy attachment itself, so config helpers can
// redeclare the attachment with a different timeouts block.
func testAccApigPolicyAttachmentDependenceWithoutAttachment(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy" "default" {
  policy_name          = "${var.name}policy"
  policy_class_name    = "RateLimit"
  policy_config        = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_type = "HttpApi"
  attach_resource_ids  = [alicloud_apig_http_api.default.id]
}
`, testAccApigPolicyAttachmentGatewayAndApis(name))
}

func testAccApigPolicyAttachmentDataSourceConfig(name string) string {
	return fmt.Sprintf(`
%s

data "alicloud_apig_policy_attachments" "default" {
  gateway_id         = alicloud_apig_gateway.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id = alicloud_apig_http_api.attachment.id

  # The filter attributes reference the gateway, the environment and the HTTP
  # API the attachment binds — all siblings of the attachment resource, so
  # without an explicit edge the data source resolves at plan time, possibly
  # before the attachment is applied, and ids.# collapses to 0. Depending on
  # the attachment defers this read until the binding exists; the filters
  # above keep narrowing the query itself.
  depends_on = [alicloud_apig_policy_attachment.default]
}
`, testAccApigPolicyAttachmentDependence(name))
}

// testAccApigPolicyAttachmentDataSourceFilteredConfig combines every filter
// argument: name_regex matches the policy name, ids and attach_resource_id /
// attach_resource_type select the single attachment, and output_file dumps
// the result set.
func testAccApigPolicyAttachmentDataSourceFilteredConfig(name string) string {
	return fmt.Sprintf(`
%s

data "alicloud_apig_policy_attachments" "filtered" {
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  name_regex           = "^%spolicy$"
  ids                  = [alicloud_apig_policy_attachment.default.id]
  attach_resource_id   = alicloud_apig_http_api.attachment.id
  attach_resource_type = "HttpApi"
  output_file          = "/tmp/policy_attachments.json"
}
`, testAccApigPolicyAttachmentDependence(name), name)
}

// testAccApigPolicyAttachmentDataSourceEmptyConfig requests an id that does
// not exist: the result set must be empty instead of erroring.
func testAccApigPolicyAttachmentDataSourceEmptyConfig(name string) string {
	return fmt.Sprintf(`
%s

data "alicloud_apig_policy_attachments" "empty" {
  gateway_id = alicloud_apig_gateway.default.id
  ids        = ["${alicloud_apig_policy_attachment.default.id}-fake"]
}
`, testAccApigPolicyAttachmentDependence(name))
}

// testAccApigPolicyAttachmentMultiRecordConfig binds the policy to both HTTP
// APIs with one CreateAndAttachPolicy record: the cloud then holds a single
// attachment covering two resources, the record shape the single-binding
// contract must refuse to manage.
func testAccApigPolicyAttachmentMultiRecordConfig(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy" "default" {
  policy_name          = "${var.name}policy"
  policy_class_name    = "RateLimit"
  policy_config        = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_type = "HttpApi"
  attach_resource_ids  = [alicloud_apig_http_api.default.id, alicloud_apig_http_api.attachment.id]
}
`, testAccApigPolicyAttachmentGatewayAndApis(name))
}

// testAccApigPolicyAttachmentMultiRecordWithSingleAttachmentConfig keeps the
// multi-record policy untouched — its attach fields are ForceNew, so the
// record and its covered set survive the step — and declares the
// single-binding resource for one of the covered APIs: its create must fail
// with the scope-mismatch error instead of taking the record over.
func testAccApigPolicyAttachmentMultiRecordWithSingleAttachmentConfig(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}
`, testAccApigPolicyAttachmentMultiRecordConfig(name))
}

// testAccApigPolicyAttachmentExactMatchConflictConfig declares the
// single-binding attachment resource for the attach point the policy resource
// already bound through create-and-attach, so the create runs into a real
// Conflict.PolicyAttachConflict whose ListPolicies lookup resolves an
// attachment covering exactly the declared attach point — the pre-existing
// attachment the no-takeover contract has to refuse in its most tempting
// shape, the one the old code adopted.
func testAccApigPolicyAttachmentExactMatchConflictConfig(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}
`, testAccApigPolicyAttachmentDependenceWithoutAttachment(name))
}

// testAccApigPolicyAttachmentStateId resolves a resource address in the test
// state to its primary id.
func testAccApigPolicyAttachmentStateId(s *terraform.State, address string) (string, error) {
	rs, ok := s.RootModule().Resources[address]
	if !ok {
		return "", fmt.Errorf("resource %s not found in the state", address)
	}
	if rs.Primary.ID == "" {
		return "", fmt.Errorf("resource %s has no id in the state", address)
	}
	return rs.Primary.ID, nil
}

// testAccApigPolicyAttachmentEntryResourceIds mirrors the resource's
// policyAttachmentEntryResourceIds: an attachment entry reports the resources
// it covers as a singular attachResourceId — comma-joined when the record
// covers several — and, on some entries, an attachResourceIds list as well.
func testAccApigPolicyAttachmentEntryResourceIds(attachment map[string]interface{}) []string {
	var ids []string
	if v, ok := attachment["attachResourceId"].(string); ok && v != "" {
		ids = append(ids, strings.Split(v, ",")...)
	}
	for _, raw := range convert.ConvertToInterfaceArray(attachment["attachResourceIds"]) {
		ids = append(ids, fmt.Sprint(raw))
	}
	return ids
}

// testAccApigPolicyAttachmentListRecords walks ListPolicies with
// withAttachments=true — APIG has no ListPolicyAttachments API — and returns
// every attachment record the policy carries on the gateway. It is a plain
// RoaGet walk, deliberately independent of the resource and data source
// implementations, so the checks below observe the cloud the way the review
// asked: through the API itself, not through the Terraform state or exit
// code.
func testAccApigPolicyAttachmentListRecords(client *tfclient.AliyunClient, policyId, gatewayId string) ([]map[string]interface{}, error) {
	action := "/v1/policies"
	query := map[string]*string{
		"withAttachments": helper.StringPointer("true"),
		"pageSize":        helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
		"gatewayId":       helper.StringPointer(gatewayId),
		"pageNumber":      helper.StringPointer("1"),
	}
	records := make([]map[string]interface{}, 0)
	for {
		response, err := client.RoaGet("APIG", "2024-03-27", action, query, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("calling ListPolicies (gateway %s): %s", gatewayId, err)
		}
		pageRaw, err := jsonpath.Get("$.data.items[*]", response)
		if err != nil {
			return nil, fmt.Errorf("reading $.data.items[*] of ListPolicies: %s", err)
		}
		page := convert.ConvertToInterfaceArray(pageRaw)
		for _, raw := range page {
			object, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if fmt.Sprint(object["policyId"]) != policyId {
				continue
			}
			for _, attachmentRaw := range convert.ConvertToInterfaceArray(object["attachments"]) {
				if attachment, ok := attachmentRaw.(map[string]interface{}); ok {
					records = append(records, attachment)
				}
			}
		}
		if len(page) < helper.PageSizeLarge {
			break
		}
		pageNumber, err := strconv.Atoi(*query["pageNumber"])
		if err != nil {
			return nil, fmt.Errorf("parsing ListPolicies pageNumber: %s", err)
		}
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber + 1))
	}
	return records, nil
}

// testAccApigPolicyAttachmentRecordsForPolicy waits, bounded, for ListPolicies
// to report the policy's attachment records on the gateway. The list
// projection can lag the write — the data source test observed ids.#=0
// immediately after apply for that reason — so a policy whose records are not
// visible yet is retried for a bounded window; a visible record set is
// returned at once, because a set that does not match the expectation is an
// assertion failure, not lag.
func testAccApigPolicyAttachmentRecordsForPolicy(client *tfclient.AliyunClient, policyId, gatewayId string) ([]map[string]interface{}, error) {
	var records []map[string]interface{}
	wait := helper.IncrementalWait(5*time.Second, 5*time.Second)
	err := resource.Retry(2*time.Minute, func() *resource.RetryError {
		var err error
		records, err = testAccApigPolicyAttachmentListRecords(client, policyId, gatewayId)
		if err != nil {
			return resource.NonRetryableError(err)
		}
		if len(records) == 0 {
			wait()
			return resource.RetryableError(fmt.Errorf("policy %s has no attachment records visible on gateway %s yet", policyId, gatewayId))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

// testAccCheckApigPolicyAttachmentRecordCovers asserts, through ListPolicies
// directly, that the policy is bound to exactly the wanted resources on the
// gateway by exactly one attachment record. Reading the cloud through the API
// is the point: a rejected Terraform step alone cannot show that the second
// API's binding survived, which is what "no takeover" actually promises.
func testAccCheckApigPolicyAttachmentRecordCovers(policyAddress, gatewayAddress string, apiAddresses []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		policyId, err := testAccApigPolicyAttachmentStateId(s, policyAddress)
		if err != nil {
			return err
		}
		gatewayId, err := testAccApigPolicyAttachmentStateId(s, gatewayAddress)
		if err != nil {
			return err
		}
		wanted := make([]string, 0, len(apiAddresses))
		for _, address := range apiAddresses {
			id, err := testAccApigPolicyAttachmentStateId(s, address)
			if err != nil {
				return err
			}
			wanted = append(wanted, id)
		}
		sort.Strings(wanted)

		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		records, err := testAccApigPolicyAttachmentRecordsForPolicy(client, policyId, gatewayId)
		if err != nil {
			return err
		}
		if len(records) != 1 {
			return fmt.Errorf("policy %s carries %d attachment records on gateway %s, want exactly 1", policyId, len(records), gatewayId)
		}
		coveredSet := make(map[string]struct{})
		for _, id := range testAccApigPolicyAttachmentEntryResourceIds(records[0]) {
			if id != "" {
				coveredSet[id] = struct{}{}
			}
		}
		covered := make([]string, 0, len(coveredSet))
		for id := range coveredSet {
			covered = append(covered, id)
		}
		sort.Strings(covered)
		if strings.Join(covered, ",") != strings.Join(wanted, ",") {
			return fmt.Errorf("attachment %s covers [%s], want exactly [%s]",
				fmt.Sprint(records[0]["policyAttachmentId"]), strings.Join(covered, ", "), strings.Join(wanted, ", "))
		}
		return nil
	}
}

// testAccCheckApigPolicyAttachmentResolveRecordId captures the id of the sole
// attachment record binding the policy on the gateway, so a later import step
// can address the multi-resource record directly.
func testAccCheckApigPolicyAttachmentResolveRecordId(id *string, policyAddress, gatewayAddress string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		policyId, err := testAccApigPolicyAttachmentStateId(s, policyAddress)
		if err != nil {
			return err
		}
		gatewayId, err := testAccApigPolicyAttachmentStateId(s, gatewayAddress)
		if err != nil {
			return err
		}

		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		records, err := testAccApigPolicyAttachmentRecordsForPolicy(client, policyId, gatewayId)
		if err != nil {
			return err
		}
		if len(records) != 1 {
			return fmt.Errorf("policy %s carries %d attachment records on gateway %s, want exactly 1", policyId, len(records), gatewayId)
		}
		*id = fmt.Sprint(records[0]["policyAttachmentId"])
		return nil
	}
}

// testAccCheckApigPolicyAttachmentRecordIdIs asserts, through ListPolicies
// directly, that the sole attachment record binding the policy on the gateway
// is still the record an earlier step captured by id: the failed applies must
// leave the pre-existing attachment they conflicted with exactly as they
// found it — same record, same id, not deleted, not replaced — which is what
// "no takeover" promises the remote state.
func testAccCheckApigPolicyAttachmentRecordIdIs(id *string, policyAddress, gatewayAddress string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		policyId, err := testAccApigPolicyAttachmentStateId(s, policyAddress)
		if err != nil {
			return err
		}
		gatewayId, err := testAccApigPolicyAttachmentStateId(s, gatewayAddress)
		if err != nil {
			return err
		}

		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		records, err := testAccApigPolicyAttachmentRecordsForPolicy(client, policyId, gatewayId)
		if err != nil {
			return err
		}
		if len(records) != 1 {
			return fmt.Errorf("policy %s carries %d attachment records on gateway %s, want exactly 1", policyId, len(records), gatewayId)
		}
		got := fmt.Sprint(records[0]["policyAttachmentId"])
		if got != *id {
			return fmt.Errorf("policy %s carries attachment record %s on gateway %s, want the record %s captured before the failed applies — a failed create must leave the conflicting attachment untouched", policyId, got, gatewayId, *id)
		}
		return nil
	}
}
