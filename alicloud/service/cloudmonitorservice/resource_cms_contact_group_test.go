package cloudmonitorservice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const cmsContactGroupResourceId = "alicloud_cms_contact_group.default"

// cmsContactGroupMemberId is a synthetic member id: the CMS 2.0 API stores
// and reports contact group members as opaque strings without validating
// them against the contact registry, so the membership lifecycle can be
// exercised without creating a contact fixture and without depending on the
// alicloud_cms_contact resource, which is delivered in a separate change.
const cmsContactGroupMemberId = "11111111-2222-3333-4444-555555555555"

// cmsDefaultContactResourceId and cmsOtherContactResourceId name the two
// alicloud_cms_contact resources of the cross-resource test
// TestAccAliCloudCmsContactGroup_withContact: the group holds the contact_id
// output of the default contact as its member, and the update step swaps the
// member to the other contact. The contact resource is delivered in a
// separate change, so the local names stay distinct from the ones its own
// test file declares and the package keeps compiling once both merge.
const (
	cmsDefaultContactResourceId = "alicloud_cms_contact.default"
	cmsOtherContactResourceId   = "alicloud_cms_contact.other"
)

func init() {
	resource.AddTestSweepers("alicloud_cms_contact_group", &resource.Sweeper{
		Name: "alicloud_cms_contact_group",
		F:    testSweepCmsContactGroup,
	})
}

func testSweepCmsContactGroup(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)
	service := cloudmonitorservice.NewCmsServiceV2(client)

	prefixes := []string{
		"tf-testacc",
		"tf_testacc",
		"terraform-example",
	}

	groups, err := service.DescribeCmsContactGroups(context.Background())
	if err != nil {
		return fmt.Errorf("describing CMS contact groups failed: %s", err)
	}
	for _, object := range groups {
		name, _ := object["name"].(string)
		id, _ := object["contactGroupId"].(string)
		skip := true
		if !sweep.SweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping CMS contact group: %s ", name)
				continue
			}
		}
		log.Printf("[INFO] delete CMS contact group: %s ", name)
		if err := service.DeleteCmsContactGroupWithId(context.Background(), id); err != nil {
			log.Printf("[ERROR] Failed to delete CMS contact group (%s): %s", name, err)
		}
	}
	return nil
}

// TestAccAliCloudCmsContactGroup_basic covers the create, replace, update and
// import lifecycles of a CMS 2.0 contact group with member contacts. The
// member is the synthetic opaque id the API stores and reports verbatim, so
// the test does not depend on the alicloud_cms_contact resource, which is
// delivered in a separate change. The PlanOnly steps prove the read-back
// converges: an omitted workspace stays null instead of picking up the
// account default the API echoes, the recreated group without members
// converges after an explicitly empty list, and an omitted contacts list
// retains the members.
func TestAccAliCloudCmsContactGroup_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccCmsContactGroup%d", rand)
	updatedName := fmt.Sprintf("%s-updated", name)

	// saveGroupId records the id before the member-clearing replace step so
	// the step can prove the group was actually recreated.
	var groupIdBefore string
	saveGroupId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[cmsContactGroupResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in the state", cmsContactGroupResourceId)
		}
		groupIdBefore = rs.Primary.ID
		return nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		IDRefreshName:            cmsContactGroupResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsContactGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsContactGroupConfig(name, cmsContactGroupMemberId, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "name", name),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.0", cmsContactGroupMemberId),
					resource.TestCheckResourceAttrSet(cmsContactGroupResourceId, "id"),
					resource.TestCheckResourceAttrSet(cmsContactGroupResourceId, "contact_group_id"),
					saveGroupId,
				),
			},
			{
				// Convergence: the plan must stay empty after the read-back, so
				// the workspace the API echoes cannot force a replacement when
				// the attribute is not configured.
				Config:   testAccCmsContactGroupConfig(name, cmsContactGroupMemberId, true),
				PlanOnly: true,
			},
			{
				ResourceName:      cmsContactGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicitly empty list is the request for a group without
				// members. The API keeps the stored members when the contacts
				// field is omitted or empty, so the provider reaches the empty
				// group by recreating it, together with the rename.
				Config: testAccCmsContactGroupConfig(updatedName, cmsContactGroupMemberId, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.#", "0"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[cmsContactGroupResourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in the state", cmsContactGroupResourceId)
						}
						if rs.Primary.ID == groupIdBefore {
							return fmt.Errorf("expected the contact group to be recreated when every member is cleared, but the id %s is unchanged", groupIdBefore)
						}
						return nil
					},
				),
			},
			{
				// The recreated group without members is importable as-is: the
				// member list is fully readable, so no attribute needs to be
				// ignored.
				ResourceName:      cmsContactGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Convergence: the recreated group without members must not
				// leave a permanent diff.
				Config:   testAccCmsContactGroupConfig(updatedName, cmsContactGroupMemberId, false),
				PlanOnly: true,
			},
			{
				Config: testAccCmsContactGroupConfig(updatedName, cmsContactGroupMemberId, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.0", cmsContactGroupMemberId),
				),
			},
			{
				// The re-attached member list round-trips through an import
				// as well.
				ResourceName:      cmsContactGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An omitted contacts list retains the members: the update
				// body omits the field and the API keeps the stored list.
				Config: testAccCmsContactGroupConfig(updatedName, "", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.0", cmsContactGroupMemberId),
				),
			},
			{
				// Convergence: the retained members must not leave a diff
				// while the attribute stays omitted.
				Config:   testAccCmsContactGroupConfig(updatedName, "", false),
				PlanOnly: true,
			},
			{
				ResourceName:      cmsContactGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudCmsContactGroup_disappear checks the plan stays non-empty
// after the contact group is removed outside of Terraform.
func TestAccAliCloudCmsContactGroup_disappear(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccCmsContactGroupDisp%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// IDRefreshName is intentionally omitted: the step's Check deletes
		// the contact group out of band, so the ID-only refresh probe that
		// IDRefreshName triggers after the steps would fail with "Resource
		// gone!" before the next step can validate the replacement plan.
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsContactGroupDestroy,
		Steps: []resource.TestStep{
			{
				// The Check deletes the group out of band, so the refresh
				// after the step already sees it gone and the plan reports a
				// replacement.
				Config:             testAccCmsContactGroupConfig(name, "", false),
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "name", name),
					testAccCmsContactGroupDisappearTestHelper,
				),
			},
			{
				Config:             testAccCmsContactGroupConfig(name, "", false),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// testAccCmsContactGroupDisappearTestHelper deletes the contact group out of
// band so the next plan must report a replacement.
func testAccCmsContactGroupDisappearTestHelper(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cms_contact_group" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		if err := cloudmonitorservice.NewCmsServiceV2(client).DeleteCmsContactGroupWithId(context.Background(), rs.Primary.ID); err != nil {
			return err
		}
	}
	return nil
}

// TestAccAliCloudCmsContactGroup_withContact covers the pure-Terraform
// cross-resource lifecycle of AC2: the contact group holds a member list that
// references the contact_id output of an alicloud_cms_contact resource
// provisioned by the same config, instead of the synthetic opaque member id
// the basic test uses. The reference is proven on both sides: the group
// reports the contact id of the referenced contact, and the refreshed contact
// reports the group in group_list. The update step renames the group and
// swaps the member to a second contact, so the authoritative non-empty member
// list replaces the stored membership across an update, and the swapped
// reference shows on the contact side as well. The destroy is covered by
// CheckDestroy for both resources, and the reference in the config orders the
// apply (the referenced contact first) and the destroy (the group first).
func TestAccAliCloudCmsContactGroup_withContact(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	groupName := fmt.Sprintf("tf-testaccCmsContactGroupWc%d", rand)
	updatedGroupName := fmt.Sprintf("%s-updated", groupName)
	contactName := fmt.Sprintf("tf-testaccCmsContactWc%d", rand)
	contactEmail := fmt.Sprintf("tf-testacc-cms-contact-group-wc-%d@example.com", rand)
	otherContactName := fmt.Sprintf("%s-other", contactName)
	otherContactEmail := fmt.Sprintf("tf-testacc-cms-contact-group-wc-%d-other@example.com", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccSkipWithoutCmsContactResource(t)
		},
		IDRefreshName:            cmsContactGroupResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckCmsContactGroupDestroy,
			testAccCheckCmsContactWithContactDestroy,
		),
		Steps: []resource.TestStep{
			{
				// Create: the contact is provisioned first and the group
				// references its contact_id output, so Terraform orders the
				// apply and the destroy (the group before the contact).
				Config: testAccCmsContactGroupWithContactConfig(groupName, contactName, contactEmail, "", "", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "name", groupName),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttrPair(cmsContactGroupResourceId, "contacts.0", cmsDefaultContactResourceId, "contact_id"),
					resource.TestCheckResourceAttrSet(cmsContactGroupResourceId, "id"),
					resource.TestCheckResourceAttrSet(cmsContactGroupResourceId, "contact_group_id"),
				),
			},
			{
				// Reference establishment on the contact side: the refreshed
				// contact reports the group in group_list, so the referenced
				// membership exists server-side and not only in the state of
				// the group.
				Config: testAccCmsContactGroupWithContactConfig(groupName, contactName, contactEmail, "", "", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsDefaultContactResourceId, "group_list.#", "1"),
					resource.TestCheckResourceAttr(cmsDefaultContactResourceId, "group_list.0", groupName),
				),
			},
			{
				// Convergence: the read-back of both sides of the reference
				// must keep the plan empty.
				Config:   testAccCmsContactGroupWithContactConfig(groupName, contactName, contactEmail, "", "", false),
				PlanOnly: true,
			},
			{
				ResourceName:      cmsContactGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Update: the group is renamed and the membership swaps to a
				// second contact provisioned in the same step. A configured
				// non-empty list is the authoritative membership, so the
				// update replaces the stored member with exactly the new one.
				Config: testAccCmsContactGroupWithContactConfig(updatedGroupName, contactName, contactEmail, otherContactName, otherContactEmail, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "name", updatedGroupName),
					resource.TestCheckResourceAttr(cmsContactGroupResourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttrPair(cmsContactGroupResourceId, "contacts.0", cmsOtherContactResourceId, "contact_id"),
				),
			},
			{
				// The swapped membership shows on the contact side after the
				// refresh: the new member reports the renamed group while the
				// removed contact no longer does.
				Config: testAccCmsContactGroupWithContactConfig(updatedGroupName, contactName, contactEmail, otherContactName, otherContactEmail, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsOtherContactResourceId, "group_list.#", "1"),
					resource.TestCheckResourceAttr(cmsOtherContactResourceId, "group_list.0", updatedGroupName),
					resource.TestCheckNoResourceAttr(cmsDefaultContactResourceId, "group_list.0"),
				),
			},
			{
				// Convergence: the swapped membership must not leave a diff.
				Config:   testAccCmsContactGroupWithContactConfig(updatedGroupName, contactName, contactEmail, otherContactName, otherContactEmail, true),
				PlanOnly: true,
			},
			{
				// The swapped member list round-trips through an import as
				// well: the member ids are fully readable, so no attribute
				// needs to be ignored.
				ResourceName:      cmsContactGroupResourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// testAccSkipWithoutCmsContactResource skips the cross-resource test when the
// alicloud_cms_contact resource is not registered in this build: the contact
// resource is delivered in a separate change, so this branch carries the test
// before the resource it references merges. The probe asks the same muxed
// provider server the test runs against for its schema, so the guard sees
// exactly the resources the under-test provider serves and stays correct
// under any merge order of the two changes.
func testAccSkipWithoutCmsContactResource(t *testing.T) {
	server, err := acctest.ProtoV5ProviderFactories()["alicloud"]()
	if err != nil {
		t.Fatalf("muxing the SDK v2 and framework providers: %s", err)
	}
	resp, err := server.GetProviderSchema(context.Background(), &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatalf("GetProviderSchema on the muxed provider: %s", err)
	}
	if _, ok := resp.ResourceSchemas["alicloud_cms_contact"]; !ok {
		t.Skipf("resource alicloud_cms_contact is not registered in this build")
	}
}

func testAccCheckCmsContactGroupDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	service := cloudmonitorservice.NewCmsServiceV2(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cms_contact_group" {
			continue
		}
		object, err := service.DescribeCmsContactGroupWithId(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing CMS contact group %s failed: %s", rs.Primary.ID, err)
		}
		if object != nil {
			return fmt.Errorf("CMS contact group %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testAccCheckCmsContactWithContactDestroy verifies the contacts of the
// cross-resource test are gone after the destroy. It reads the contact
// registry through the shared ROA client with the same read retry policy the
// contact service uses, instead of the CmsServiceV2 contact helpers, which
// this branch does not carry: the contact resource and its service methods
// are delivered in a separate change.
func testAccCheckCmsContactWithContactDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cms_contact" {
			continue
		}
		// json.Marshal of []string cannot fail. ListContacts takes contactIds
		// as a JSON array (style json), so the id is wrapped in ["..."] the
		// same way the shared contact service encodes it with contactIdsQuery.
		encoded, _ := json.Marshal([]string{rs.Primary.ID})
		query := map[string]*string{"contactIds": helper.StringPointer(string(encoded))}
		response, err := helper.RetryWithPolicy(context.Background(), 2*time.Minute, helper.DefaultReadPolicy().WithExtraCodes("FrequencyLimit"), func() (map[string]interface{}, error) {
			// RoaGetNoRetry disables the SDK auto-retry so RetryWithPolicy
			// is the single owner of the retry decisions.
			return client.RoaGetNoRetry("Cms", "2024-03-30", "/contact", query, nil, nil)
		})
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing CMS contact %s failed: %s", rs.Primary.ID, err)
		}
		// The registry answers a single filter with the matching contacts, so
		// an entry carrying the id of the destroyed contact is a leak; a
		// missing key or an empty array simply holds no leak.
		list, ok := response["contacts"].([]interface{})
		if !ok {
			continue
		}
		for _, object := range list {
			contactId, _ := object.(map[string]interface{})["contactId"].(string)
			if contactId == rs.Primary.ID {
				return fmt.Errorf("CMS contact %s still exists", rs.Primary.ID)
			}
		}
	}
	return nil
}

// testAccCmsContactGroupConfig interpolates the synthetic member id into the
// member list; withContacts=false configures an explicitly empty member list,
// which recreates the group without members because the API keeps the stored
// members when the contacts field is omitted or empty, and an empty contactId
// omits the attribute entirely so the stored members are retained.
func testAccCmsContactGroupConfig(name, contactId string, withContacts bool) string {
	contactsAttr := ""
	if contactId != "" {
		if withContacts {
			contactsAttr = fmt.Sprintf("  contacts = [%q]\n", contactId)
		} else {
			contactsAttr = "  contacts = []\n"
		}
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cms_contact_group" "default" {
  name = var.name
%s}
`, name, contactsAttr)
}

// testAccCmsContactGroupWithContactConfig builds the cross-resource config of
// TestAccAliCloudCmsContactGroup_withContact: the group references the
// contact_id output of a real alicloud_cms_contact resource instead of a
// synthetic member id. withOtherContact=false holds the default contact as
// the only member; true provisions a second contact and swaps the member list
// to it, so the update replaces the stored membership. The contact names and
// emails stay constant across the steps so only the group changes.
func testAccCmsContactGroupWithContactConfig(groupName, contactName, contactEmail, otherContactName, otherContactEmail string, withOtherContact bool) string {
	otherContact := ""
	contactsAttr := "  contacts = [alicloud_cms_contact.default.contact_id]\n"
	if withOtherContact {
		otherContact = fmt.Sprintf(`
resource "alicloud_cms_contact" "other" {
  name  = %q
  email = %q
}
`, otherContactName, otherContactEmail)
		contactsAttr = "  contacts = [alicloud_cms_contact.other.contact_id]\n"
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cms_contact" "default" {
  name  = "%s"
  email = "%s"
}
%s
resource "alicloud_cms_contact_group" "default" {
  name = var.name
%s}
`, groupName, contactName, contactEmail, otherContact, contactsAttr)
}
