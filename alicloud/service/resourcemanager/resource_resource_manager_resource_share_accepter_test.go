package resourcemanager_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/resourcemanager"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The schema is a contract of the accepter: the resource share ID is the only
// input, the invitation derived fields and the two computed lists are the
// observable state of the acceptance.
func TestUnitAliCloudResourceManagerResourceShareAccepter(t *testing.T) {
	ctx := context.Background()
	accepter := resourcemanager.NewResourceShareAccepterResource()

	metadataResponse := &fwresource.MetadataResponse{}
	accepter.Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "alicloud"}, metadataResponse)
	if metadataResponse.TypeName != "alicloud_resource_manager_resource_share_accepter" {
		t.Fatalf("TypeName = %q, want %q", metadataResponse.TypeName, "alicloud_resource_manager_resource_share_accepter")
	}

	schemaResponse := &fwresource.SchemaResponse{}
	accepter.Schema(ctx, fwresource.SchemaRequest{}, schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("Schema returned diagnostics: %s", schemaResponse.Diagnostics.Errors())
	}

	stringAttributes := map[string]struct {
		required bool
		computed bool
	}{
		"id":                           {computed: true},
		"resource_share_id":            {required: true},
		"resource_share_invitation_id": {computed: true},
		"sender_account_id":            {computed: true},
		"receiver_account_id":          {computed: true},
		"resource_share_name":          {computed: true},
		"status":                       {computed: true},
	}
	listAttributes := []string{"shared_resources", "invitation_failed_details"}

	if len(schemaResponse.Schema.Attributes) != len(stringAttributes)+len(listAttributes) {
		t.Fatalf("attribute count = %d, want %d", len(schemaResponse.Schema.Attributes), len(stringAttributes)+len(listAttributes))
	}

	for name, want := range stringAttributes {
		attribute, ok := schemaResponse.Schema.Attributes[name]
		if !ok {
			t.Fatalf("missing attribute %q", name)
		}
		stringAttribute, ok := attribute.(schema.StringAttribute)
		if !ok {
			t.Fatalf("attribute %q is not a StringAttribute", name)
		}
		if stringAttribute.Required != want.required {
			t.Fatalf("attribute %q Required = %v, want %v", name, stringAttribute.Required, want.required)
		}
		if stringAttribute.Computed != want.computed {
			t.Fatalf("attribute %q Computed = %v, want %v", name, stringAttribute.Computed, want.computed)
		}
	}

	// The resource share ID is the resource identity: an accepted invitation
	// record is cleaned up some time after acceptance, so changing the share
	// must replace the resource instead of updating it, and the resource ID
	// must be carried into the new state.
	resourceShareId := schemaResponse.Schema.Attributes["resource_share_id"].(schema.StringAttribute)
	if len(resourceShareId.PlanModifiers) != 1 || !strings.Contains(strings.ToLower(fmt.Sprintf("%T", resourceShareId.PlanModifiers[0])), "requiresreplace") {
		t.Fatalf("attribute resource_share_id must have exactly one RequiresReplace plan modifier, got %v", resourceShareId.PlanModifiers)
	}
	id := schemaResponse.Schema.Attributes["id"].(schema.StringAttribute)
	if len(id.PlanModifiers) != 1 || !strings.Contains(strings.ToLower(fmt.Sprintf("%T", id.PlanModifiers[0])), "usestateforunknown") {
		t.Fatalf("attribute id must have exactly one UseStateForUnknown plan modifier, got %v", id.PlanModifiers)
	}

	sharedResources := schemaResponse.Schema.Attributes["shared_resources"].(schema.ListAttribute)
	if !sharedResources.Computed {
		t.Fatalf("attribute shared_resources Computed = false, want true")
	}
	if _, ok := sharedResources.ElementType.(types.ObjectType); !ok {
		t.Fatalf("attribute shared_resources ElementType = %T, want types.ObjectType", sharedResources.ElementType)
	}

	invitationFailedDetails := schemaResponse.Schema.Attributes["invitation_failed_details"].(schema.ListAttribute)
	if !invitationFailedDetails.Computed {
		t.Fatalf("attribute invitation_failed_details Computed = false, want true")
	}
	if _, ok := invitationFailedDetails.ElementType.(types.ObjectType); !ok {
		t.Fatalf("attribute invitation_failed_details ElementType = %T, want types.ObjectType", invitationFailedDetails.ElementType)
	}

	if _, ok := schemaResponse.Schema.Blocks["timeouts"]; !ok {
		t.Fatalf("missing timeouts block")
	}
}

// Accepting a resource share must be performed by the receiver account, so
// this test needs two accounts. The owner account is supplied through
// ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 (falling back to the default
// credentials) and provisions the share and its invitation through the
// OpenAPI before the steps run. The receiver account is supplied through
// ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2 and is the ONLY account configured in
// the terraform processes of this test.
//
// This is a SUPPLEMENTAL lane, not the customer scenario: it verifies the
// accepter resource alone as the receiver account, with the owner side
// provisioned through the OpenAPI. The reattach harness of
// terraform-plugin-testing serves one plugin server per provider ADDRESS, so
// two unequal alicloud provider configurations in one test process share a
// single SDKv2 client and the last configuration wins; a dual provider alias
// configuration therefore cannot be exercised here. The real customer
// scenario — the owner side creating the share through terraform, both
// sides applying separately, and the documented dual alias single
// configuration — runs on the real terraform CLI in
// resource_resource_manager_resource_share_accepter_test.go, where each
// provider configuration is a separate plugin process and the accounts are
// asserted to be distinct.
func TestAccAliCloudResourceManagerResourceShareAccepter_basic(t *testing.T) {
	resourceId := "alicloud_resource_manager_resource_share_accepter.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccRmShareAccepter%d", rand)

	testAccPreCheckResourceManagerResourceShareAccepterProfiles(t)
	receiverAccountId := testAccResolveResourceManagerHandshakeInvitedAccountId(t)

	// The share and the invitation exist before the accepter is applied,
	// which is the basic cross-account acceptance.
	shareId := testAccResourceManagerResourceShareAccepterProvisionShare(t, name, receiverAccountId)
	t.Cleanup(func() {
		testAccResourceManagerResourceShareAccepterCleanupShare(t, shareId)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// No region pin: the resourcesharing endpoint is regionalized and
			// every region serves it, and the cross-account pair under test
			// (ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 with
			// ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2) is an international pair,
			// so the runner region flows through to the raw OpenAPI clients
			// and the configured providers unchanged.
			acctest.PreCheck(t)
			testAccPreCheckResourceManagerResourceShareAccepterProfiles(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// The destroy is the receiver side leave of the share:
		// DisassociateResourceShare with the OtherAccounts owner posture, so
		// the CheckDestroy asserts the leave held: the receiver account must
		// not list the share among the shares owned by other accounts
		// anymore. A share still listed after the destroy is the false
		// success the delete used to report. The share itself belongs to the
		// owner-side lifecycle of this test: the cleanup deletes it on the
		// owner account and re-verifies the receiver invisibility.
		CheckDestroy: testAccResourceManagerResourceShareAccepterCheckReceiverLeft,
		Steps: []resource.TestStep{
			{
				Config: ResourceManagerResourceShareAccepterConfig(shareId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "id", shareId),
					resource.TestCheckResourceAttr(resourceId, "status", "Accepted"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_share_invitation_id"),
					resource.TestCheckResourceAttrSet(resourceId, "sender_account_id"),
					resource.TestCheckResourceAttrSet(resourceId, "receiver_account_id"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_share_name"),
					resource.TestCheckResourceAttr(resourceId, "shared_resources.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The invitation record is cleaned up some time after the
				// acceptance, so the fields derived from it may be empty in
				// the imported state while they were recorded at acceptance
				// time.
				ImportStateVerifyIgnore: []string{"resource_share_invitation_id", "sender_account_id", "status", "invitation_failed_details"},
			},
		},
	})
}

// An invitation that was already accepted outside Terraform must not fail the
// create: the share is visible to the receiver, which counts as accepted. The
// invitation is accepted through the OpenAPI before the accepter is applied.
func TestAccAliCloudResourceManagerResourceShareAccepter_alreadyAccepted(t *testing.T) {
	resourceId := "alicloud_resource_manager_resource_share_accepter.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccRmShareAccepter%d", rand)

	testAccPreCheckResourceManagerResourceShareAccepterProfiles(t)
	receiverAccountId := testAccResolveResourceManagerHandshakeInvitedAccountId(t)

	shareId := testAccResourceManagerResourceShareAccepterProvisionShare(t, name, receiverAccountId)
	testAccResourceManagerResourceShareAccepterAcceptInvitation(t, shareId)
	t.Cleanup(func() {
		testAccResourceManagerResourceShareAccepterCleanupShare(t, shareId)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// No region pin, for the same reason as in the basic test: the
			// international account pair runs on the runner region.
			acctest.PreCheck(t)
			testAccPreCheckResourceManagerResourceShareAccepterProfiles(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// The same receiver side leave verdict as the basic test: the destroy
		// must leave the share, which the CheckDestroy asserts through the
		// receiver side visibility.
		CheckDestroy: testAccResourceManagerResourceShareAccepterCheckReceiverLeft,
		Steps: []resource.TestStep{
			{
				Config: ResourceManagerResourceShareAccepterConfig(shareId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "id", shareId),
					resource.TestCheckResourceAttr(resourceId, "status", "Accepted"),
					resource.TestCheckResourceAttrSet(resourceId, "receiver_account_id"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_share_name"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The invitation record is cleaned up some time after the
				// acceptance, so the fields derived from it may be empty in
				// the imported state while they were recorded at acceptance
				// time.
				ImportStateVerifyIgnore: []string{"resource_share_invitation_id", "sender_account_id", "status", "invitation_failed_details"},
			},
		},
	})
}

// Importing a share whose invitation was never accepted must fail: the
// receiver account cannot list the share until the invitation is accepted,
// so the import of a not-yet-accepted share is the import of a non-existent
// remote object. The invitation is deliberately NOT accepted by this test,
// and the import step carries its own receiver-account config: the import
// machinery writes and initializes that config but never applies it, so the
// acceptance never happens and the import runs against the pending
// invitation.
func TestAccAliCloudResourceManagerResourceShareAccepter_importUnaccepted(t *testing.T) {
	resourceId := "alicloud_resource_manager_resource_share_accepter.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccRmShareAccepter%d", rand)

	testAccPreCheckResourceManagerResourceShareAccepterProfiles(t)
	receiverAccountId := testAccResolveResourceManagerHandshakeInvitedAccountId(t)

	// The share exists on the owner account with the receiver as an inline
	// target, but the receiver never accepts the invitation, so the accepter
	// does not exist for the receiver account yet.
	shareId := testAccResourceManagerResourceShareAccepterProvisionShare(t, name, receiverAccountId)
	t.Cleanup(func() {
		testAccResourceManagerResourceShareAccepterCleanupShare(t, shareId)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			// No region pin, for the same reason as in the basic test: the
			// international account pair runs on the runner region.
			acctest.PreCheck(t)
			testAccPreCheckResourceManagerResourceShareAccepterProfiles(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// The accepter was never created (the import fails before any state
		// exists), so the destroy check has nothing to assert on the state.
		CheckDestroy: testAccResourceManagerResourceShareAccepterCheckReceiverLeft,
		Steps: []resource.TestStep{
			{
				// The import step's own config is loaded by the CLI import
				// command only: it is never applied, so the invitation stays
				// pending and the provider's Read runs as the receiver
				// account, finds no visible share, removes the imported
				// state, and the CLI import fails on the non-existent remote
				// object.
				Config:        ResourceManagerResourceShareAccepterConfig(shareId),
				ResourceName:  resourceId,
				ImportState:   true,
				ImportStateId: shareId,
				ExpectError:   regexp.MustCompile(`Cannot import non-existent remote object`),
			},
		},
	})
}

// testAccResourceShareAccepterRequest runs one ResourceSharing call with the
// flat parameters in the query string only, the same encoding as the
// query-only probes of the handshake tests and the provider's query-side
// callers: the gateway of this product swallows the parameters of the delete
// and list actions into EntityNotExists or empty listings when they are
// duplicated into the form body, so the parameters stay in the query string
// alone.
func testAccResourceShareAccepterRequest(client *sdk.Client, region, action string, params map[string]string) (map[string]interface{}, error) {
	request := requests.NewCommonRequest()
	request.Method = requests.POST
	request.Scheme = "https"
	request.Domain = fmt.Sprintf("resourcesharing.%s.aliyuncs.com", region)
	request.Version = "2020-01-10"
	request.Product = "ResourceSharing"
	request.ApiName = action
	for key, value := range params {
		request.QueryParams[key] = value
	}
	request.TransToAcsRequest()

	response, err := client.ProcessCommonRequest(request)
	if err != nil {
		return nil, err
	}
	result := make(map[string]interface{})
	_ = json.Unmarshal([]byte(response.GetHttpContentString()), &result)
	if response.IsSuccess() {
		return result, nil
	}
	code := fmt.Sprint(result["Code"])
	if code == "" || code == "<nil>" {
		code = fmt.Sprint(response.GetHttpStatus())
	}
	return nil, errs.NewProviderError(code, fmt.Sprint(result["Message"]))
}

// testAccResourceManagerResourceShareAccepterCheckReceiverLeft is the
// CheckDestroy of the accepter: the destroy of the accepter is the receiver
// side leave of the share, so the receiver account must no longer list the
// share among the shares owned by other accounts. A share still listed after
// the destroy is the false success the delete used to report.
func testAccResourceManagerResourceShareAccepterCheckReceiverLeft(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_resource_manager_resource_share_accepter" {
			continue
		}
		shareId := rs.Primary.ID
		if shareId == "" {
			shareId = rs.Primary.Attributes["resource_share_id"]
		}
		if shareId == "" {
			continue
		}
		if err := testAccResourceManagerResourceShareAccepterAssertReceiverLeft(shareId); err != nil {
			return err
		}
	}
	return nil
}

// testAccResourceManagerResourceShareAccepterAssertReceiverLeft fails when
// the receiver account still lists the given share: the leave settles within
// seconds, so a short retry absorbs the disassociation propagation, and a
// share still visible afterwards is a leak of the destroy.
func testAccResourceManagerResourceShareAccepterAssertReceiverLeft(shareId string) error {
	region := testAccResourceManagerResourceShareAccepterRegion()
	receiverAk := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_2"))
	receiverSk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_2"))
	if receiverAk == "" || receiverSk == "" {
		return fmt.Errorf("receiver account credentials are not set")
	}
	client, err := sdk.NewClientWithAccessKey(region, receiverAk, receiverSk)
	if err != nil {
		return fmt.Errorf("unable to create the receiver account client for the share %s: %s", shareId, err)
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	return retry.Retry(2*time.Minute, func() *retry.RetryError {
		result, err := testAccResourceShareAccepterRequest(client, region, "ListResourceShares", map[string]string{
			"ResourceShareIds.1": shareId,
			"ResourceOwner":      "OtherAccounts",
			"MaxResults":         "50",
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"EntityNotExists.ResourceShare"}) || errs.NotFoundError(err) {
				return nil
			}
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		shares, _ := result["ResourceShares"].([]interface{})
		for _, raw := range shares {
			if share, ok := raw.(map[string]interface{}); ok && fmt.Sprint(share["ResourceShareId"]) == shareId {
				wait()
				return retry.RetryableError(fmt.Errorf("the receiver account still lists the resource share %s after the destroy, so the accepter did not leave the share", shareId))
			}
		}
		return nil
	})
}

func testAccPreCheckResourceManagerResourceShareAccepterProfiles(t *testing.T) {
	// The owner falls back to the default credentials, the receiver never
	// does: the two accounts must be distinct.
	_, _ = testAccResourceManagerHandshakeManagementCredentials(t)
	if os.Getenv("ALICLOUD_ACCESS_KEY_2") == "" || os.Getenv("ALICLOUD_SECRET_KEY_2") == "" {
		t.Skipf("Skipping: set ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 and ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2 for the owner and receiver accounts")
	}
	testAccResolveResourceManagerHandshakeInvitedAccountId(t)
}

// testAccResourceManagerResourceShareAccepterRegion keeps the raw OpenAPI
// clients and the configured providers on the same regionalized
// resourcesharing endpoint: resourcesharing.aliyuncs.com does not resolve.
func testAccResourceManagerResourceShareAccepterRegion() string {
	if region := strings.TrimSpace(os.Getenv("ALICLOUD_REGION")); region != "" {
		return region
	}
	return "cn-hangzhou"
}

// ResourceManagerResourceShareAccepterConfig is the receiver account only:
// the accepter must run as the receiver, and the owner account never enters
// the terraform processes of this test (see the test comment).
func ResourceManagerResourceShareAccepterConfig(shareId string) string {
	region := testAccResourceManagerResourceShareAccepterRegion()
	return fmt.Sprintf(`
# Receiver account (accepts the invitation), explicit credentials so generic
# credential environment variables cannot override the account.
provider "alicloud" {
  region     = "%s"
  access_key = "%s"
  secret_key = "%s"
}

resource "alicloud_resource_manager_resource_share_accepter" "default" {
  resource_share_id = "%s"
}
`, region, os.Getenv("ALICLOUD_ACCESS_KEY_2"), os.Getenv("ALICLOUD_SECRET_KEY_2"), shareId)
}

// testAccResourceManagerResourceShareAccepterProvisionShare creates the
// resource share on the owner account with the receiver as an inline target,
// which generates the invitation, and returns the share ID. The inline
// targets of the resource share do not wait for the association to become
// Associated.
func testAccResourceManagerResourceShareAccepterProvisionShare(t *testing.T, name, receiverAccountId string) string {
	region := testAccResourceManagerResourceShareAccepterRegion()
	domain := fmt.Sprintf("resourcesharing.%s.aliyuncs.com", region)

	ownerAccessKey, ownerSecretKey := testAccResourceManagerHandshakeManagementCredentials(t)
	client, err := sdk.NewClientWithAccessKey(region, ownerAccessKey, ownerSecretKey)
	if err != nil {
		t.Fatalf("unable to create the owner account client: %s", err)
	}

	var shareId string
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		result, err := testAccResourceManagerHandshakeCommonRequest(client, "ResourceSharing", "2020-01-10", domain, "CreateResourceShare", map[string]string{
			"ResourceShareName":    name,
			"AllowExternalTargets": "true",
			"Targets.1":            receiverAccountId,
		})
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		// The share is nested in the ResourceShare object of the response.
		share, _ := result["ResourceShare"].(map[string]interface{})
		shareId = fmt.Sprint(share["ResourceShareId"])
		if shareId == "" || shareId == "<nil>" {
			return retry.NonRetryableError(fmt.Errorf("CreateResourceShare returned no resource share id: %v", result))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("unable to create the resource share for the acceptance test: %s", err)
	}
	return shareId
}

// testAccResourceManagerResourceShareAccepterAcceptInvitation accepts the
// pending invitation of the share through the OpenAPI directly, on behalf of
// the receiver account, before the accepter resource is applied.
func testAccResourceManagerResourceShareAccepterAcceptInvitation(t *testing.T, shareId string) {
	region := testAccResourceManagerResourceShareAccepterRegion()
	domain := fmt.Sprintf("resourcesharing.%s.aliyuncs.com", region)
	ak := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_2"))
	sk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_2"))
	if ak == "" || sk == "" {
		t.Fatalf("receiver account credentials are not set")
	}
	client, err := sdk.NewClientWithAccessKey(region, ak, sk)
	if err != nil {
		t.Fatalf("unable to create the receiver account client: %s", err)
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		result, err := testAccResourceManagerHandshakeCommonRequest(client, "ResourceSharing", "2020-01-10", domain, "ListResourceShareInvitations", map[string]string{
			"ResourceShareIds.1": shareId,
			"MaxResults":         "50",
		})
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		invitations, _ := result["ResourceShareInvitations"].([]interface{})
		for _, raw := range invitations {
			invitation, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if fmt.Sprint(invitation["ResourceShareId"]) != shareId {
				continue
			}
			invitationId := fmt.Sprint(invitation["ResourceShareInvitationId"])
			status := fmt.Sprint(invitation["Status"])
			if status == "Accepted" {
				return nil
			}
			if status != "Pending" {
				return retry.NonRetryableError(fmt.Errorf("invitation %s of the share %s is %s, not Pending", invitationId, shareId, status))
			}
			if _, err := testAccResourceManagerHandshakeCommonRequest(client, "ResourceSharing", "2020-01-10", domain, "AcceptResourceShareInvitation", map[string]string{
				"ResourceShareInvitationId": invitationId,
			}); err != nil {
				if errs.IsExpectedErrors(err, []string{"InvitationStatus.AlreadyAccepted"}) {
					return nil
				}
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		}
		wait()
		return retry.RetryableError(fmt.Errorf("no invitation of the share %s is visible to the receiver account yet", shareId))
	})
	if err != nil {
		t.Fatalf("unable to accept the invitation of the share %s: %s", shareId, err)
	}
}

// testAccResourceShareAccepterBodyErrorCode returns the error code of a
// response whose HTTP status was a success but whose body carries an error:
// a business error can arrive with an HTTP 2xx status and the error code
// only in the body, which the success branch of the request helpers treats
// as a completed call, so the callers that must observe the real outcome
// re-examine the body instead of trusting the status alone.
func testAccResourceShareAccepterBodyErrorCode(result map[string]interface{}) string {
	code := strings.TrimSpace(fmt.Sprint(result["Code"]))
	if code == "" || code == "<nil>" {
		return ""
	}
	return code
}

// testAccResourceManagerResourceShareAccepterCleanupShare deletes the share
// on the owner account after the steps, so a failed run cannot leak shares
// between attempts. The deletion is verified through the owner account
// itself: a deleted share keeps being listed by ID for a while with the
// status Deleted, so the share counts as deleted once its status is no
// longer Active, and a delete call whose outcome does not actually delete
// the share fails the test visibly instead of passing silently.
// DeleteResourceShare is an owner-side call that also works while the
// receiver is still associated, so this cleanup covers the runs where the
// receiver side destroy never ran.
func testAccResourceManagerResourceShareAccepterCleanupShare(t *testing.T, shareId string) {
	region := testAccResourceManagerResourceShareAccepterRegion()

	ownerAk, ownerSk := testAccResourceManagerHandshakeManagementCredentialValues()
	owner, err := sdk.NewClientWithAccessKey(region, ownerAk, ownerSk)
	if err != nil {
		t.Errorf("unable to create the owner account client for the cleanup of the share %s: %s", shareId, err)
		return
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		// The delete is reissued on every retry: a share already deleted
		// reports EntityNotExists.ResourceShare, which is the completed
		// outcome, and keeping the delete and the verification of its
		// outcome in one loop makes the loop the single owner of the
		// cleanup verdict. The request helper encodes the parameters in
		// the query string only: the gateway of this product swallows the
		// duplicated form-body position into EntityNotExists or empty
		// listings, which reported false cleanup success on real shares.
		result, err := testAccResourceShareAccepterRequest(owner, region, "DeleteResourceShare", map[string]string{
			"ResourceShareId": shareId,
		})
		if err == nil {
			// A delete response whose HTTP status succeeded but whose body
			// carries an error code did not delete the share: the code is
			// promoted to a delete failure so the outcome cannot pass
			// silently.
			if code := testAccResourceShareAccepterBodyErrorCode(result); code != "" {
				err = errs.NewProviderError(code, fmt.Sprint(result["Message"]))
			}
		}
		if err != nil && !errs.IsExpectedErrors(err, []string{"EntityNotExists.ResourceShare"}) {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		// A delete error of EntityNotExists.ResourceShare is the completed
		// delete outcome; the listing below still observes the outcome on
		// the owner account instead of assuming it.

		result, err = testAccResourceShareAccepterRequest(owner, region, "ListResourceShares", map[string]string{
			"ResourceShareIds.1": shareId,
			"ResourceOwner":      "Self",
			"MaxResults":         "50",
		})
		if err == nil {
			if code := testAccResourceShareAccepterBodyErrorCode(result); code != "" {
				err = errs.NewProviderError(code, fmt.Sprint(result["Message"]))
			}
		}
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"EntityNotExists.ResourceShare"}) {
				return nil
			}
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		shares, _ := result["ResourceShares"].([]interface{})
		for _, raw := range shares {
			if share, ok := raw.(map[string]interface{}); ok && fmt.Sprint(share["ResourceShareId"]) == shareId {
				// The owner account keeps listing a deleted share by ID with
				// the status Deleted, so the share counts as deleted once the
				// status is no longer Active; only a still-Active share keeps
				// the cleanup retrying.
				status := fmt.Sprint(share["ResourceShareStatus"])
				if status != "Active" {
					return nil
				}
				wait()
				return retry.RetryableError(fmt.Errorf("the resource share %s is still listed by the owner account after the delete (status %s)", shareId, status))
			}
		}
		return nil
	})
	if err != nil {
		t.Errorf("the resource share %s could not be deleted on the owner account: %s", shareId, err)
		return
	}
	t.Logf("the resource share %s was deleted on the owner account (status no longer Active)", shareId)
}

// The tests in this file drive the REAL terraform CLI as subprocesses instead
// of the terraform-plugin-testing reattach harness. The reattach harness
// serves one plugin server per provider ADDRESS, so two provider
// configurations of alicloud in one process (the default provider and an
// alias) share a single provider instance and a single SDKv2 client: the last
// ConfigureProvider call wins and both accounts' resource operations run as
// one account. The real CLI instead starts one plugin PROCESS per provider
// configuration, so the two configurations are isolated by construction.
// These tests prove the customer scenario end to end on the real CLI:
//
//   - TestAccAliCloudResourceManagerResourceShareCrossAccountCLI applies the
//     owner account and the receiver account in two separate working
//     directories with two separate states (the customer applies each side
//     on its own), and asserts the two account IDs are different, which is
//     the identity isolation the reattach harness cannot demonstrate.
//   - TestAccAliCloudResourceManagerResourceShareDualAliasCLI applies the
//     documented dual provider alias single configuration, the composition
//     the doc example promises, which only works on the real CLI.
//
// The provider binary for the CLI runs is built by the test itself and wired
// in through dev_overrides, so the CLI processes run the provider code of
// this branch, not a released version. The two accounts come from
// ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 (owner) and
// ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2 (receiver); credentials are passed to
// the CLI processes through the environment only and are never written to
// any file, log or diagnostic.

// TestAccAliCloudResourceManagerResourceShareCrossAccountCLI is the full
// customer scenario on the real CLI: the owner creates a prefix list and a
// resource share that shares the prefix list with the receiver account, the
// receiver accepts the share and reads the shared prefix list. Each side is
// applied separately with its own state directory.
func TestAccAliCloudResourceManagerResourceShareCrossAccountCLI(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Skipping: set TF_ACC to run acceptance tests")
	}

	ownerAk := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_1"))
	ownerSk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_1"))
	receiverAk := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_2"))
	receiverSk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_2"))
	if ownerAk == "" || ownerSk == "" || receiverAk == "" || receiverSk == "" {
		t.Skipf("Skipping: set ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 and ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2 for the owner and receiver accounts")
	}

	// The two accounts are resolved through STS before terraform runs, so the
	// test can assert the identities the CLI processes actually use. The
	// assertion that the two account IDs are DIFFERENT is the point of this
	// test: it is what the reattach harness cannot guarantee.
	ownerAccountId := testAccCLIResolveCallerIdentity(t, "owner", ownerAk, ownerSk)
	receiverAccountId := testAccCLIResolveCallerIdentity(t, "receiver", receiverAk, receiverSk)
	if ownerAccountId == receiverAccountId {
		t.Fatalf("the owner account %s and the receiver account %s are the same account", ownerAccountId, receiverAccountId)
	}
	t.Logf("owner account %s, receiver account %s: distinct accounts confirmed before the applies", ownerAccountId, receiverAccountId)

	region := testAccResourceManagerResourceShareAccepterRegion()
	terraformBin := testAccCLILocateTerraform(t)
	providerDir := testAccCLIBuildProvider(t)
	tfrcFile := testAccCLIWriteDevOverrides(t, providerDir)

	name := fmt.Sprintf("tf-testAccRmShareE2E%d", tfacctest.RandIntRange(10000, 99999))

	// The owner directory is the owner side of the customer scenario: the
	// prefix list and the resource share that shares it with the receiver
	// account. The receiver account ID is passed as a variable, the owner
	// credentials through the environment. The required_providers source
	// pins the provider address to aliyun/alicloud, so the dev_overrides of
	// the CLI config make the CLI run the freshly built provider binary of
	// this branch instead of a registry release without the accepter.
	ownerDir := t.TempDir()
	testAccCLIWriteFile(t, ownerDir, "main.tf", fmt.Sprintf(`
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

data "alicloud_account" "current" {}

variable "receiver_account_id" {
  type = string
}

resource "alicloud_vpc_prefix_list" "default" {
  prefix_list_name = "%[1]s"
  ip_version       = "IPV4"
  max_entries      = 2
  entrys {
    cidr = "10.0.1.0/24"
  }
  entrys {
    cidr = "10.0.2.0/24"
  }
}

resource "alicloud_resource_manager_resource_share" "default" {
  resource_share_name    = "%[1]s"
  allow_external_targets = true
  targets                = [var.receiver_account_id]
  resources {
    resource_id   = alicloud_vpc_prefix_list.default.id
    resource_type = "PrefixList"
  }
}

output "owner_account_id" {
  value = data.alicloud_account.current.id
}

output "prefix_list_id" {
  value = alicloud_vpc_prefix_list.default.id
}

output "resource_share_id" {
  value = alicloud_resource_manager_resource_share.default.id
}
`, name))

	ownerEnv := testAccCLIEnvironment(t, tfrcFile, region, ownerAk, ownerSk)
	ownerEnv = append(ownerEnv, fmt.Sprintf("TF_VAR_receiver_account_id=%s", receiverAccountId))
	receiverDir := t.TempDir()
	receiverEnv := testAccCLIEnvironment(t, tfrcFile, region, receiverAk, receiverSk)
	// The destroys are registered before the applies, so every resource
	// this test creates is cleaned up even when a later step fails. The
	// receiver destroy runs first: the accepter state of the receiver side
	// disappears before the owner side deletes the share itself.
	defer testAccCLIRetryRun(t, ownerEnv, terraformBin, ownerDir, "destroy")
	defer testAccCLIRetryRun(t, receiverEnv, terraformBin, receiverDir, "destroy")
	testAccCLIInitRun(t, ownerEnv, terraformBin, ownerDir)
	testAccCLIRun(t, ownerEnv, terraformBin, ownerDir, "apply", "-auto-approve")
	testAccCLILogState(t, ownerEnv, terraformBin, ownerDir, "owner")

	ownerAppliedAccountId := testAccCLIOutput(t, ownerEnv, terraformBin, ownerDir, "owner_account_id")
	prefixListId := testAccCLIOutput(t, ownerEnv, terraformBin, ownerDir, "prefix_list_id")
	shareId := testAccCLIOutput(t, ownerEnv, terraformBin, ownerDir, "resource_share_id")
	if ownerAppliedAccountId != ownerAccountId {
		t.Fatalf("the owner side applied as account %s, want the owner account %s", ownerAppliedAccountId, ownerAccountId)
	}
	t.Logf("owner side applied as account %s and created the prefix list %s", ownerAppliedAccountId, prefixListId)

	// The share must be visible to the receiver before the receiver side
	// applies, so the receiver data source cannot race the owner side. This
	// is a read-only verification through the OpenAPI on the receiver
	// account; it creates nothing.
	testAccCLIWaitShareVisibleToReceiver(t, region, receiverAk, receiverSk, name)

	// The receiver directory is the receiver side of the customer scenario:
	// it discovers the share shared with it, accepts the invitation through
	// the accepter resource, and references the shared prefix list. The
	// shared prefix list becomes readable only after the acceptance, so the
	// reference output is only asserted after the second apply.
	testAccCLIWriteFile(t, receiverDir, "main.tf", fmt.Sprintf(`
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

data "alicloud_account" "current" {}

data "alicloud_resource_manager_resource_shares" "shared" {
  resource_share_name = "%[1]s"
  resource_share_owner = "OtherAccounts"
}

resource "alicloud_resource_manager_resource_share_accepter" "default" {
  resource_share_id = data.alicloud_resource_manager_resource_shares.shared.shares.0.id
}

data "alicloud_vpc_prefix_lists" "shared" {
  prefix_list_name = "%[1]s"
}

output "receiver_account_id" {
  value = data.alicloud_account.current.id
}

output "accepter_status" {
  value = alicloud_resource_manager_resource_share_accepter.default.status
}

output "shared_prefix_list_id" {
  value = one(data.alicloud_vpc_prefix_lists.shared.lists[*].id)
}
`, name))

	testAccCLIInitRun(t, receiverEnv, terraformBin, receiverDir)
	testAccCLIRun(t, receiverEnv, terraformBin, receiverDir, "apply", "-auto-approve")
	testAccCLILogState(t, receiverEnv, terraformBin, receiverDir, "receiver")

	receiverAppliedAccountId := testAccCLIOutput(t, receiverEnv, terraformBin, receiverDir, "receiver_account_id")
	if receiverAppliedAccountId != receiverAccountId {
		t.Fatalf("the receiver side applied as account %s, want the receiver account %s", receiverAppliedAccountId, receiverAccountId)
	}
	if receiverAppliedAccountId == ownerAppliedAccountId {
		t.Fatalf("the two sides applied as the same account %s: the identity isolation of the real CLI is broken", receiverAppliedAccountId)
	}
	t.Logf("receiver side applied as account %s: the two sides ran as distinct accounts", receiverAppliedAccountId)

	accepterStatus := testAccCLIOutput(t, receiverEnv, terraformBin, receiverDir, "accepter_status")
	if accepterStatus != "Accepted" {
		t.Fatalf("the accepter status is %q, want Accepted", accepterStatus)
	}

	// The shared prefix list reference: the receiver references the prefix
	// list shared by the owner. The visibility of the shared prefix list
	// follows the acceptance, so the apply is repeated until the reference
	// resolves, then it must be exactly the owner's prefix list.
	sharedPrefixListId := ""
	for attempt := 1; attempt <= 12; attempt++ {
		testAccCLIRun(t, receiverEnv, terraformBin, receiverDir, "apply", "-auto-approve")
		if sharedPrefixListId = testAccCLIOutput(t, receiverEnv, terraformBin, receiverDir, "shared_prefix_list_id"); sharedPrefixListId != "" {
			break
		}
		t.Logf("the shared prefix list is not visible to the receiver yet (attempt %d), retrying", attempt)
		time.Sleep(10 * time.Second)
	}
	if sharedPrefixListId == "" {
		t.Fatalf("the receiver never saw the shared prefix list %s", prefixListId)
	}
	if sharedPrefixListId != prefixListId {
		t.Fatalf("the receiver referenced the prefix list %s, want the shared prefix list %s", sharedPrefixListId, prefixListId)
	}
	t.Logf("the receiver referenced the shared prefix list %s", sharedPrefixListId)

	testAccCLILogState(t, receiverEnv, terraformBin, receiverDir, "receiver")

	// The revoke and re-invite convergence of the stale receiver state: the
	// owner removes the receiver target and re-invites it, which leaves a
	// fresh Pending invitation and a share listed as Pending on the receiver
	// side. The next plan must drop the stale acceptance from the state and
	// propose the create again, and the apply must accept the fresh
	// invitation: the old code kept the state and the apply was a no-op.
	firstInvitationId := testAccCLIReceiverInvitationIdByStatus(t, region, receiverAk, receiverSk, shareId, "Accepted", "")
	testAccCLIOwnerTargetAssociation(t, region, ownerAk, ownerSk, shareId, receiverAccountId, "DisassociateResourceShare")
	testAccCLIOwnerTargetAssociation(t, region, ownerAk, ownerSk, shareId, receiverAccountId, "AssociateResourceShare")
	// The re-invite must be visible on the receiver side BEFORE the plan: a
	// share still listed as Active would keep the stale accepter state, so
	// the Pending listing is the precondition of the convergence plan.
	testAccCLIWaitShareStatusToReceiver(t, region, receiverAk, receiverSk, shareId, "Pending")
	freshInvitationId := testAccCLIReceiverInvitationIdByStatus(t, region, receiverAk, receiverSk, shareId, "Pending", firstInvitationId)
	t.Logf("the revoke and re-invite produced the fresh invitation %s", freshInvitationId)
	// The plan is the convergence proof: the refreshed state observes the
	// Pending listing of the re-shared target, drops the stale acceptance,
	// and proposes the create of the accepter again.
	testAccCLIPlanShowsCreate(t, receiverEnv, terraformBin, receiverDir, "alicloud_resource_manager_resource_share_accepter.default")
	testAccCLIRun(t, receiverEnv, terraformBin, receiverDir, "apply", "-auto-approve")
	reacceptedInvitationId := testAccCLIReceiverInvitationIdByStatus(t, region, receiverAk, receiverSk, shareId, "Accepted", firstInvitationId)
	if reacceptedInvitationId != freshInvitationId {
		t.Fatalf("the receiver accepted the invitation %s after the re-invite, want the fresh invitation %s", reacceptedInvitationId, freshInvitationId)
	}
	accepterStatus = testAccCLIOutput(t, receiverEnv, terraformBin, receiverDir, "accepter_status")
	if accepterStatus != "Accepted" {
		t.Fatalf("the accepter status after the re-invite is %q, want Accepted", accepterStatus)
	}
	// The shared prefix list reference must resolve again after the
	// re-acceptance: the resource association of the receiver follows the
	// fresh acceptance, so the apply is repeated until the reference
	// resolves, then it must still be exactly the owner's prefix list.
	sharedPrefixListId = ""
	for attempt := 1; attempt <= 12; attempt++ {
		testAccCLIRun(t, receiverEnv, terraformBin, receiverDir, "apply", "-auto-approve")
		if sharedPrefixListId = testAccCLIOutput(t, receiverEnv, terraformBin, receiverDir, "shared_prefix_list_id"); sharedPrefixListId != "" {
			break
		}
		t.Logf("the shared prefix list is not visible to the receiver again yet (attempt %d), retrying", attempt)
		time.Sleep(10 * time.Second)
	}
	if sharedPrefixListId != prefixListId {
		t.Fatalf("the receiver referenced the prefix list %s after the re-acceptance, want the shared prefix list %s", sharedPrefixListId, prefixListId)
	}
	t.Logf("the revoked and re-shared target converged: the receiver re-accepted the invitation %s and referenced the shared prefix list again", reacceptedInvitationId)
	testAccCLILogState(t, receiverEnv, terraformBin, receiverDir, "receiver after the re-acceptance")

	// The destroy honesty of the receiver side: the accepter destroy must
	// remove the receiver from the share, and a zero exit of the destroy
	// alone is not the verdict — the receiver side visibility and the owner
	// side association are probed through the OpenAPI afterwards. The old
	// code reported success while the receiver stayed inside the share.
	testAccCLIRun(t, receiverEnv, terraformBin, receiverDir, "destroy", "-auto-approve")
	testAccCLIWaitShareInvisibleToReceiver(t, region, receiverAk, receiverSk, shareId)
	testAccCLIAssertTargetDisassociated(t, region, ownerAk, ownerSk, shareId, receiverAccountId)
	t.Logf("the receiver side destroy left the share %s: the receiver no longer lists it and the owner side association is Disassociated", shareId)
	testAccCLILogState(t, receiverEnv, terraformBin, receiverDir, "receiver after the destroy")

	// The two sides have independent states: each directory holds its own
	// terraform.tfstate, and the state lists show only that side's
	// resources. The owner state has the prefix list and the share, the
	// receiver state has the accepter.
	for _, dir := range []string{ownerDir, receiverDir} {
		if _, err := os.Stat(filepath.Join(dir, "terraform.tfstate")); err != nil {
			t.Fatalf("no independent state in %s: %s", dir, err)
		}
	}
}

// TestAccAliCloudResourceManagerResourceShareDualAliasCLI applies the dual
// provider alias single configuration the accepter doc example documents: the
// default provider is the owner account and the aliased provider is the
// receiver account, in one root module and one apply. This composition is
// only valid on the real CLI, where the two provider configurations are two
// separate plugin processes; the reattach harness runs both as one account.
func TestAccAliCloudResourceManagerResourceShareDualAliasCLI(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Skipping: set TF_ACC to run acceptance tests")
	}

	ownerAk := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_1"))
	ownerSk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_1"))
	receiverAk := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_2"))
	receiverSk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_2"))
	if ownerAk == "" || ownerSk == "" || receiverAk == "" || receiverSk == "" {
		t.Skipf("Skipping: set ALICLOUD_ACCESS_KEY_1/SECRET_KEY_1 and ALICLOUD_ACCESS_KEY_2/SECRET_KEY_2 for the owner and receiver accounts")
	}

	ownerAccountId := testAccCLIResolveCallerIdentity(t, "owner", ownerAk, ownerSk)
	receiverAccountId := testAccCLIResolveCallerIdentity(t, "receiver", receiverAk, receiverSk)
	if ownerAccountId == receiverAccountId {
		t.Fatalf("the owner account %s and the receiver account %s are the same account", ownerAccountId, receiverAccountId)
	}

	region := testAccResourceManagerResourceShareAccepterRegion()
	terraformBin := testAccCLILocateTerraform(t)
	providerDir := testAccCLIBuildProvider(t)
	tfrcFile := testAccCLIWriteDevOverrides(t, providerDir)

	name := fmt.Sprintf("tf-testAccRmShareDual%d", tfacctest.RandIntRange(10000, 99999))

	// This is the doc example shape: the two accounts are selected through
	// the alicloud_test_accounts variable, the default provider is the owner
	// and the aliased provider is the receiver. The variable is sensitive
	// and its value is injected through the environment, never written to
	// the configuration or the state.
	dualDir := t.TempDir()
	testAccCLIWriteFile(t, dualDir, "main.tf", fmt.Sprintf(`
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "alicloud_test_accounts" {
  type = map(object({
    access_key     = string
    secret_key     = string
    security_token = optional(string)
  }))
  default   = {}
  sensitive = true
}

provider "alicloud" {
  access_key = var.alicloud_test_accounts["owner"].access_key
  secret_key = var.alicloud_test_accounts["owner"].secret_key
  region     = "%[1]s"
}

provider "alicloud" {
  alias      = "receiver"
  access_key = var.alicloud_test_accounts["receiver"].access_key
  secret_key = var.alicloud_test_accounts["receiver"].secret_key
  region     = "%[1]s"
}

data "alicloud_account" "owner" {}

data "alicloud_account" "receiver" {
  provider = alicloud.receiver
}

resource "alicloud_vpc_prefix_list" "default" {
  prefix_list_name = "%[2]s"
  ip_version       = "IPV4"
  max_entries      = 2
  entrys {
    cidr = "10.0.1.0/24"
  }
  entrys {
    cidr = "10.0.2.0/24"
  }
}

resource "alicloud_resource_manager_resource_share" "default" {
  resource_share_name    = "%[2]s"
  allow_external_targets = true
  targets                = [data.alicloud_account.receiver.id]
  resources {
    resource_id   = alicloud_vpc_prefix_list.default.id
    resource_type = "PrefixList"
  }
}

resource "alicloud_resource_manager_resource_share_accepter" "default" {
  provider         = alicloud.receiver
  resource_share_id = alicloud_resource_manager_resource_share.default.id
}

output "owner_account_id" {
  value = data.alicloud_account.owner.id
}

output "receiver_account_id" {
  value = data.alicloud_account.receiver.id
}

output "accepter_status" {
  value = alicloud_resource_manager_resource_share_accepter.default.status
}
`, region, name))

	accounts, err := json.Marshal(map[string]map[string]string{
		"owner":    {"access_key": ownerAk, "secret_key": ownerSk},
		"receiver": {"access_key": receiverAk, "secret_key": receiverSk},
	})
	if err != nil {
		t.Fatalf("unable to build the test accounts variable: %s", err)
	}

	dualEnv := testAccCLIEnvironment(t, tfrcFile, region, ownerAk, ownerSk)
	dualEnv = append(dualEnv, fmt.Sprintf("TF_VAR_alicloud_test_accounts=%s", accounts))
	// The destroy is registered before the applies, so the share and the
	// prefix list are cleaned up even when an assertion in between fails.
	defer testAccCLIRetryRun(t, dualEnv, terraformBin, dualDir, "destroy")
	testAccCLIInitRun(t, dualEnv, terraformBin, dualDir)
	testAccCLIRun(t, dualEnv, terraformBin, dualDir, "apply", "-auto-approve")
	testAccCLILogState(t, dualEnv, terraformBin, dualDir, "dual alias")

	dualOwnerAccountId := testAccCLIOutput(t, dualEnv, terraformBin, dualDir, "owner_account_id")
	dualReceiverAccountId := testAccCLIOutput(t, dualEnv, terraformBin, dualDir, "receiver_account_id")
	if dualOwnerAccountId != ownerAccountId {
		t.Fatalf("the default provider applied as account %s, want the owner account %s", dualOwnerAccountId, ownerAccountId)
	}
	if dualReceiverAccountId != receiverAccountId {
		t.Fatalf("the receiver alias applied as account %s, want the receiver account %s", dualReceiverAccountId, receiverAccountId)
	}
	if dualOwnerAccountId == dualReceiverAccountId {
		t.Fatalf("the two provider aliases applied as the same account %s: the real CLI did not isolate them", dualOwnerAccountId)
	}
	t.Logf("the dual alias single configuration applied with the owner account %s and the receiver account %s: distinct accounts confirmed", dualOwnerAccountId, dualReceiverAccountId)

	accepterStatus := testAccCLIOutput(t, dualEnv, terraformBin, dualDir, "accepter_status")
	if accepterStatus != "Accepted" {
		t.Fatalf("the accepter status is %q, want Accepted", accepterStatus)
	}
}

// testAccCLIRun executes a terraform command in the given directory and
// fails the test on a non-zero exit, keeping the command output as the
// evidence. Credentials never enter the command line or the configuration
// files, so the output carries no account secrets.
func testAccCLIRun(t *testing.T, env []string, terraformBin, dir string, args ...string) {
	t.Helper()
	command := exec.Command(terraformBin, append([]string{"-chdir=" + dir}, args...)...)
	command.Env = env
	output, err := command.CombinedOutput()
	t.Logf("terraform %s in %s:\n%s", strings.Join(args, " "), filepath.Base(dir), string(output))
	if err != nil {
		t.Fatalf("terraform %s in %s failed: %s", strings.Join(args, " "), dir, err)
	}
}

// testAccCLIInitRun runs terraform init and tolerates its failure: with the
// dev_overrides of the CLI config, the provider installation of init is
// unnecessary — the CLI itself warns that init "is not necessary and may
// error unexpectedly" under dev_overrides — and its registry query fails
// transiently, as the observed 502 Bad Gateway of the provider registry
// shows. The backend initialization of init completes before the provider
// installation step, so the following applies and destroys of the dev
// binary run on either way. A real configuration error is surfaced by the
// following apply instead of being masked here.
func testAccCLIInitRun(t *testing.T, env []string, terraformBin, dir string) {
	t.Helper()
	command := exec.Command(terraformBin, "-chdir="+dir, "init")
	command.Env = env
	output, err := command.CombinedOutput()
	if err != nil {
		t.Logf("terraform init in %s failed, which is tolerated because dev_overrides make the provider installation of init unnecessary:\n%s", dir, string(output))
		return
	}
	t.Logf("terraform init in %s:\n%s", dir, string(output))
}

// testAccCLIRetryRun runs a terraform command and retries it a few times:
// the destroy of the owner side deletes the share right before the prefix
// list, and the cloud needs a moment to drop the share association before
// the prefix list may be deleted.
func testAccCLIRetryRun(t *testing.T, env []string, terraformBin, dir, command string) {
	t.Helper()
	var lastErr error
	for attempt := 1; attempt <= 5; attempt++ {
		cmd := exec.Command(terraformBin, "-chdir="+dir, command, "-auto-approve")
		cmd.Env = env
		output, err := cmd.CombinedOutput()
		if err == nil {
			t.Logf("terraform %s in %s succeeded:\n%s", command, filepath.Base(dir), string(output))
			return
		}
		lastErr = err
		t.Logf("terraform %s in %s failed (attempt %d): %s\n%s", command, filepath.Base(dir), attempt, err, string(output))
		time.Sleep(20 * time.Second)
	}
	t.Errorf("terraform %s in %s failed after retries: %s", command, dir, lastErr)
}

// testAccCLIOutput reads one terraform output value. An empty output value is
// returned as an empty string, which the callers treat as not resolved yet.
func testAccCLIOutput(t *testing.T, env []string, terraformBin, dir, name string) string {
	t.Helper()
	command := exec.Command(terraformBin, "-chdir="+dir, "output", "-json", name)
	command.Env = env
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("terraform output %s in %s failed: %s\n%s", name, dir, err, string(output))
	}
	value := ""
	if err := json.Unmarshal(output, &value); err != nil {
		t.Fatalf("terraform output %s in %s returned %q, which is not a string: %s", name, dir, string(output), err)
	}
	return value
}

// testAccCLILogState logs the state of one side: the state list is the
// evidence of which resources each side manages independently.
func testAccCLILogState(t *testing.T, env []string, terraformBin, dir, side string) {
	t.Helper()
	command := exec.Command(terraformBin, "-chdir="+dir, "state", "list")
	command.Env = env
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("terraform state list in %s failed: %s\n%s", dir, err, string(output))
	}
	t.Logf("%s side state:\n%s", side, string(output))
}

// testAccCLIEnvironment builds the environment of one CLI invocation: the
// inherited environment minus the generic alicloud credential variables,
// plus the dev overrides CLI config, the region and the credentials of
// exactly one account, so the CLI process cannot run as any other account.
func testAccCLIEnvironment(t *testing.T, tfrcFile, region, accessKey, secretKey string) []string {
	t.Helper()
	var env []string
	for _, entry := range os.Environ() {
		switch {
		case strings.HasPrefix(entry, "ALICLOUD_ACCESS_KEY="),
			strings.HasPrefix(entry, "ALICLOUD_SECRET_KEY="),
			strings.HasPrefix(entry, "ALICLOUD_SECURITY_TOKEN="),
			strings.HasPrefix(entry, "ALICLOUD_ACCOUNT_ID="),
			strings.HasPrefix(entry, "TF_CLI_CONFIG_FILE="):
			// Dropped: re-added below for this invocation only.
		default:
			env = append(env, entry)
		}
	}
	env = append(env,
		"TF_CLI_CONFIG_FILE="+tfrcFile,
		"ALICLOUD_REGION="+region,
		"ALICLOUD_ACCESS_KEY="+accessKey,
		"ALICLOUD_SECRET_KEY="+secretKey,
	)
	return env
}

// testAccCLIWriteFile writes one file of a CLI working directory.
func testAccCLIWriteFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
		t.Fatalf("unable to write %s in %s: %s", name, dir, err)
	}
}

// testAccCLIWriteDevOverrides wires the freshly built provider binary into
// the CLI runs through dev_overrides, and returns the CLI config file to set
// TF_CLI_CONFIG_FILE to. dev_overrides makes the CLI execute the local
// provider binary as a real plugin subprocess, which is exactly the process
// model the real CLI users get.
func testAccCLIWriteDevOverrides(t *testing.T, providerDir string) string {
	t.Helper()
	content := fmt.Sprintf("provider_installation {\n  dev_overrides {\n    \"aliyun/alicloud\" = %q\n  }\n  direct {}\n}\n", providerDir)
	path := filepath.Join(t.TempDir(), "terraformrc")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("unable to write the CLI config: %s", err)
	}
	return path
}

// testAccCLILocateTerraform finds the terraform binary the CLI runs use. The
// reattach harness runs the same binary for its own terraform commands, so
// an environment that can run the other AccTests can run these too.
func testAccCLILocateTerraform(t *testing.T) string {
	t.Helper()
	if path := strings.TrimSpace(os.Getenv("TF_ACC_TERRAFORM_PATH")); path != "" {
		if _, err := exec.LookPath(path); err == nil {
			return path
		}
	}
	path, err := exec.LookPath("terraform")
	if err != nil {
		t.Fatalf("the real CLI tests need the terraform binary in PATH or TF_ACC_TERRAFORM_PATH: %s", err)
	}
	return path
}

// testAccCLIBuildProvider builds the provider binary of this branch. The
// build runs in the test environment like the test compilation itself, and
// the binary lands in a temporary directory, never in the repository.
func testAccCLIBuildProvider(t *testing.T) string {
	t.Helper()
	moduleRoot, err := testAccCLIModuleRoot()
	if err != nil {
		t.Fatalf("unable to locate the module root: %s", err)
	}
	dir := t.TempDir()
	command := exec.Command("go", "build", "-o", filepath.Join(dir, "terraform-provider-alicloud"), ".")
	command.Dir = moduleRoot
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("unable to build the provider binary for the real CLI runs: %s\n%s", err, string(output))
	}
	return dir
}

// testAccCLIModuleRoot walks up from the test working directory to the
// directory that holds go.mod, which is where the provider main package
// lives.
func testAccCLIModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above %s", dir)
		}
		dir = parent
	}
}

// testAccCLIResolveCallerIdentity resolves the account ID of one credential
// pair through STS GetCallerIdentity before any terraform run, so the
// accounts the CLI processes use can be asserted.
func testAccCLIResolveCallerIdentity(t *testing.T, side, accessKey, secretKey string) string {
	t.Helper()
	region := testAccResourceManagerResourceShareAccepterRegion()
	client, err := sdk.NewClientWithAccessKey(region, accessKey, secretKey)
	if err != nil {
		t.Fatalf("unable to create the %s account client: %s", side, err)
	}
	result, err := testAccResourceManagerHandshakeCommonRequest(client, "Sts", "2015-04-01", "sts.aliyuncs.com", "GetCallerIdentity", nil)
	if err != nil {
		t.Fatalf("unable to resolve the %s account identity: %s", side, err)
	}
	accountId := strings.TrimSpace(fmt.Sprint(result["AccountId"]))
	if accountId == "" || accountId == "<nil>" {
		t.Fatalf("STS GetCallerIdentity returned no AccountId for the %s account", side)
	}
	return accountId
}

// testAccCLIWaitShareVisibleToReceiver waits until the receiver account can
// list the share of the given name among the shares owned by other
// accounts, so the receiver side data source cannot race the owner side.
// This is a read-only verification on the receiver account.
func testAccCLIWaitShareVisibleToReceiver(t *testing.T, region, receiverAk, receiverSk, name string) {
	t.Helper()
	domain := fmt.Sprintf("resourcesharing.%s.aliyuncs.com", region)
	client, err := sdk.NewClientWithAccessKey(region, receiverAk, receiverSk)
	if err != nil {
		t.Fatalf("unable to create the receiver account client: %s", err)
	}
	deadline := time.Now().Add(5 * time.Minute)
	for {
		result, err := testAccResourceManagerHandshakeCommonRequest(client, "ResourceSharing", "2020-01-10", domain, "ListResourceShares", map[string]string{
			"MaxResults":    "50",
			"ResourceOwner": "OtherAccounts",
		})
		if err == nil {
			if shares, ok := result["ResourceShares"].([]interface{}); ok {
				for _, raw := range shares {
					if share, ok := raw.(map[string]interface{}); ok && fmt.Sprint(share["ResourceShareName"]) == name {
						t.Logf("the receiver account sees the share %s of the owner side", fmt.Sprint(share["ResourceShareId"]))
						return
					}
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the share %s never became visible to the receiver account: %v", name, err)
		}
		time.Sleep(10 * time.Second)
	}
}

// testAccCLIOwnerTargetAssociation removes or re-adds the receiver target of
// the share on the owner account: the owner side revoke and re-invite of the
// acceptance. The association of a just accepted target settles with a delay,
// and the re-invite races with the still running disassociation of the revoke,
// so an unsettled call is retried.
func testAccCLIOwnerTargetAssociation(t *testing.T, region, ownerAk, ownerSk, shareId, receiverAccountId, action string) {
	t.Helper()
	client, err := sdk.NewClientWithAccessKey(region, ownerAk, ownerSk)
	if err != nil {
		t.Fatalf("unable to create the owner account client: %s", err)
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		_, err := testAccResourceShareAccepterRequest(client, region, action, map[string]string{
			"ResourceShareId": shareId,
			"Targets.1":       receiverAccountId,
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidParameter.Targets", "AssociateConflict"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("unable to run %s for the share %s and the receiver %s: %s", action, shareId, receiverAccountId, err)
	}
}

// testAccCLIReceiverInvitationIdByStatus resolves the invitation of the share
// that carries the given status on the receiver account, skipping the
// excluded invitation, retrying the listing because the invitation records
// of a revoke and re-invite propagate with a delay. It fails the test when no
// such invitation appears.
func testAccCLIReceiverInvitationIdByStatus(t *testing.T, region, receiverAk, receiverSk, shareId, status, excludeInvitationId string) string {
	t.Helper()
	client, err := sdk.NewClientWithAccessKey(region, receiverAk, receiverSk)
	if err != nil {
		t.Fatalf("unable to create the receiver account client: %s", err)
	}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		result, err := testAccResourceShareAccepterRequest(client, region, "ListResourceShareInvitations", map[string]string{
			"ResourceShareIds.1": shareId,
			"MaxResults":         "50",
		})
		if err == nil {
			invitations, _ := result["ResourceShareInvitations"].([]interface{})
			for _, raw := range invitations {
				invitation, ok := raw.(map[string]interface{})
				if !ok || fmt.Sprint(invitation["ResourceShareId"]) != shareId {
					continue
				}
				invitationId := fmt.Sprint(invitation["ResourceShareInvitationId"])
				if invitationId == excludeInvitationId || fmt.Sprint(invitation["Status"]) != status {
					continue
				}
				return invitationId
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("no invitation of the share %s with the status %s became visible to the receiver account: %v", shareId, status, err)
		}
		time.Sleep(10 * time.Second)
	}
}

// testAccCLIWaitShareStatusToReceiver waits until the receiver account lists
// the share with the given status. A re-invited share is listed as Pending;
// a share still listed as Active would keep the stale accepter state, so the
// Pending listing is the precondition of the convergence plan.
func testAccCLIWaitShareStatusToReceiver(t *testing.T, region, receiverAk, receiverSk, shareId, status string) {
	t.Helper()
	client, err := sdk.NewClientWithAccessKey(region, receiverAk, receiverSk)
	if err != nil {
		t.Fatalf("unable to create the receiver account client: %s", err)
	}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		result, err := testAccResourceShareAccepterRequest(client, region, "ListResourceShares", map[string]string{
			"ResourceShareIds.1": shareId,
			"ResourceOwner":      "OtherAccounts",
			"MaxResults":         "50",
		})
		if err == nil {
			if shares, ok := result["ResourceShares"].([]interface{}); ok {
				for _, raw := range shares {
					if share, ok := raw.(map[string]interface{}); ok && fmt.Sprint(share["ResourceShareId"]) == shareId && fmt.Sprint(share["ResourceShareStatus"]) == status {
						t.Logf("the receiver account lists the resource share %s with the status %s", shareId, status)
						return
					}
				}
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the resource share %s never got the status %s on the receiver account side: %v", shareId, status, err)
		}
		time.Sleep(10 * time.Second)
	}
}

// testAccCLIWaitShareInvisibleToReceiver waits until the receiver account
// cannot list the share anymore, which is the actual verdict of the receiver
// side destroy: the receiver must be out of the share, not merely the
// destroy exit zero.
func testAccCLIWaitShareInvisibleToReceiver(t *testing.T, region, receiverAk, receiverSk, shareId string) {
	t.Helper()
	client, err := sdk.NewClientWithAccessKey(region, receiverAk, receiverSk)
	if err != nil {
		t.Fatalf("unable to create the receiver account client: %s", err)
	}
	deadline := time.Now().Add(5 * time.Minute)
	for {
		result, err := testAccResourceShareAccepterRequest(client, region, "ListResourceShares", map[string]string{
			"ResourceShareIds.1": shareId,
			"ResourceOwner":      "OtherAccounts",
			"MaxResults":         "50",
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"EntityNotExists.ResourceShare"}) || errs.NotFoundError(err) {
				t.Logf("the receiver account no longer lists the resource share %s: %s", shareId, err)
				return
			}
		} else {
			visible := false
			if shares, ok := result["ResourceShares"].([]interface{}); ok {
				for _, raw := range shares {
					if share, ok := raw.(map[string]interface{}); ok && fmt.Sprint(share["ResourceShareId"]) == shareId {
						visible = true
					}
				}
			}
			if !visible {
				t.Logf("the receiver account no longer lists the resource share %s", shareId)
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the resource share %s is still visible to the receiver account after the destroy: %v", shareId, err)
		}
		time.Sleep(10 * time.Second)
	}
}

// testAccCLIAssertTargetDisassociated asserts the owner side verdict of the
// receiver side destroy: the association of the receiver target must be
// Disassociated or gone from the share. An association still listed as
// Associated or in a settling state means the receiver never left.
func testAccCLIAssertTargetDisassociated(t *testing.T, region, ownerAk, ownerSk, shareId, receiverAccountId string) {
	t.Helper()
	client, err := sdk.NewClientWithAccessKey(region, ownerAk, ownerSk)
	if err != nil {
		t.Fatalf("unable to create the owner account client: %s", err)
	}
	deadline := time.Now().Add(5 * time.Minute)
	for {
		result, err := testAccResourceShareAccepterRequest(client, region, "ListResourceShareAssociations", map[string]string{
			"ResourceShareIds.1": shareId,
			"AssociationType":    "Target",
			"MaxResults":         "50",
		})
		if err == nil {
			associated := ""
			found := false
			if associations, ok := result["ResourceShareAssociations"].([]interface{}); ok {
				for _, raw := range associations {
					association, ok := raw.(map[string]interface{})
					if !ok || fmt.Sprint(association["EntityId"]) != receiverAccountId {
						continue
					}
					found = true
					associated = fmt.Sprint(association["AssociationStatus"])
				}
			}
			if !found || associated == "Disassociated" {
				t.Logf("the owner side association of the receiver %s in the share %s is %q", receiverAccountId, shareId, associated)
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("the owner side association of the receiver %s in the share %s is still %q", receiverAccountId, shareId, associated)
			}
		} else if time.Now().After(deadline) {
			t.Fatalf("unable to list the associations of the share %s on the owner account: %s", shareId, err)
		}
		time.Sleep(10 * time.Second)
	}
}

// testAccCLIPlanShowsCreate runs a plan in the given directory and asserts it
// proposes the create of the resource address: the plan is the convergence
// proof of a stale state, the refresh must drop the stale acceptance so the
// plan re-creates the accepter.
func testAccCLIPlanShowsCreate(t *testing.T, env []string, terraformBin, dir, address string) {
	t.Helper()
	planFile := "convergence.tfplan"
	command := exec.Command(terraformBin, "-chdir="+dir, "plan", "-out="+planFile, "-no-color")
	command.Env = env
	output, err := command.CombinedOutput()
	t.Logf("terraform plan in %s:\n%s", filepath.Base(dir), string(output))
	if err != nil {
		t.Fatalf("terraform plan in %s failed: %s", dir, err)
	}

	show := exec.Command(terraformBin, "-chdir="+dir, "show", "-json", "-no-color", planFile)
	show.Env = env
	showOutput, err := show.CombinedOutput()
	if err != nil {
		t.Fatalf("terraform show -json of the plan of %s failed: %s", dir, err)
	}
	var plan struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(showOutput, &plan); err != nil {
		t.Fatalf("terraform show -json of the plan of %s returned invalid JSON: %s", dir, err)
	}
	for _, change := range plan.ResourceChanges {
		if change.Address != address {
			continue
		}
		if len(change.Change.Actions) == 1 && change.Change.Actions[0] == "create" {
			t.Logf("terraform plan proposes the create of %s", address)
			return
		}
		t.Fatalf("terraform plan proposes %v for %s, want [create]", change.Change.Actions, address)
	}
	t.Fatalf("terraform plan of %s does not include %s at all, want a create", dir, address)
}
