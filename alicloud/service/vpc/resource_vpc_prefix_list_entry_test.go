package vpc_test

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// ACC tests for alicloud_vpc_prefix_list_entry. The helpers below talk to VPC
// 2016-04-28 directly, but they are only invoked from Check/PreConfig/
// CheckDestroy inside resource.Test, so every cloud call stays behind the
// TF_ACC gate. Raw out-of-band calls reuse the map-based RpcPost shape of the
// SDKv2 prefix list resource rather than the resource under test, so the
// assertions never verify the implementation with itself.
//
// Steps whose Config is a raw HCL string (rather than a
// testAccConfig(map[string]interface{}) attribute map) carry an explicit
// "Destroy: false": it is a no-op for test execution, but its "Destroy:" line
// is recognised by scripts/testing/testing_coverage_rate_check.go as a
// step-end sentinel for such steps.
//
// Unlike the SDKv2-shaped testAccProviderFactory used by the rest of this
// suite, these tests take ProtoV5ProviderFactories: the resource under test is
// registered in the ServicePackage's Framework section, which is served only
// by the muxed provider server (SDKv2 half + framework half), never by the raw
// *schema.Provider the local factory hands out.

func TestAccAliCloudVPCPrefixListEntry_basic(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	const cidr = "172.16.100.0/24"

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccVpcPrefixListEntryDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           cidr,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttrPair(resourceId, "prefix_list_id", "alicloud_vpc_prefix_list.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					resource.TestCheckResourceAttr(resourceId, "region_id", defaultRegionToTest),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A description on a fresh entry: Create sends it together with the CIDR.
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           cidr,
					"description":    "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Renaming the description keeps the same entry (same composite ID):
				// ModifyVpcPrefixList updates the description of an existing CIDR in
				// place instead of replacing the entry.
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           cidr,
					"description":    "${var.name}-renamed",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-renamed"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the description from the config of an entry that has one is
				// rejected at plan time: ModifyVpcPrefixList has no native clear (the
				// contract documents AddPrefixListEntry.N.Description as 1 to 128
				// characters), and emulating one with remove-then-add would briefly
				// withdraw the CIDR from every resource associated with the prefix
				// list, so no Add or Remove is sent. The attribute map persists
				// across the steps of one test, so omitting the key would keep step
				// 5's value and render the same config again; the REMOVEKEY sentinel
				// actually drops it.
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           cidr,
					"description":    acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile(`clearing the description is not supported`),
			},
			{
				// The rejected clear must have left the entry, its ID and its
				// description untouched, so re-planning step 5's config is a no-change
				// apply and the cloud entry still carries that description.
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           cidr,
					"description":    "${var.name}-renamed",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-renamed"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
					testAccVpcPrefixListEntryCheckCloudEntryDescription("alicloud_vpc_prefix_list.default", cidr, name+"-renamed"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_concurrent(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.entry"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	// Ten entries applied in parallel by one `count` block: the concurrent
	// Creates share one prefix list, which is exactly the cross-module shape the
	// resource exists for, and exercise the per-prefix-list serialisation on top
	// of the backend's distributed lock.
	const entryCount = 10

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
%[1]s

resource "alicloud_vpc_prefix_list_entry" "entry" {
  count = %[2]d

  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "172.16.${count.index}.0/24"
  description    = "entry ${count.index}"
}
`, testAccVpcPrefixListEntryDependence(name, "IPV4", 20), entryCount),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId+".0", "cidr", "172.16.0.0/24"),
					resource.TestCheckResourceAttr(resourceId+".0", "description", "entry 0"),
					resource.TestCheckResourceAttr(resourceId+".9", "cidr", "172.16.9.0/24"),
					resource.TestCheckResourceAttr(resourceId+".9", "description", "entry 9"),
					resource.TestCheckResourceAttrPair(resourceId+".0", "prefix_list_id", "alicloud_vpc_prefix_list.default", "id"),
					resource.TestCheckResourceAttr(resourceId+".0", "status", "Created"),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", entryCount),
				),
			},
			{
				// Count-based resources import through the bracketed instance
				// address, which the terraform CLI accepts, while the state shim
				// handed to the checks keys count instances with the legacy dotted
				// spelling — the ImportStateIdFunc resolves the composite ID from
				// that key.
				ResourceName:      resourceId + "[3]",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[resourceId+".3"]
					if !ok {
						return "", fmt.Errorf("prefix list entry %s.3 not found in state", resourceId)
					}
					return rs.Primary.ID, nil
				},
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_pagination(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	const cidr = "10.0.1.0/24"
	// 40 seeded entries + the one under test = 41. The test account's
	// prefix-list max-entry quota caps a list at 50, so this is the largest
	// entry set this scenario can exercise; at the resource's page size of
	// 100 the whole set fits in a single page, so the multi-page walk itself
	// is pinned without the cloud by the unit test on the service. This
	// scenario keeps asserting the API's own contract: the check helper pages
	// at an independent size of 20 and requires a full first page that
	// carries a NextToken.
	const seededCount = 40

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				// Parent only. The 40 entries are seeded out-of-band in Check (one
				// ModifyVpcPrefixList call), so the entry under test is created in
				// the NEXT step and lands behind the seeded ones.
				Config:  testAccVpcPrefixListEntryDependence(name, "IPV4", 50),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					testAccVpcPrefixListEntrySeedEntries("alicloud_vpc_prefix_list.default", "172.17", seededCount),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", seededCount),
				),
			},
			{
				Config: fmt.Sprintf(`
%[1]s

resource "alicloud_vpc_prefix_list_entry" "default" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "%[2]s"
}
`, testAccVpcPrefixListEntryDependence(name, "IPV4", 50), cidr),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", seededCount+1),
				),
			},
			{
				// Refresh with the full 41-entry cloud state present: the read must
				// return the whole entry set (a single 100-entry page here; the
				// multi-page walk is pinned by the unit test) and find the entry,
				// otherwise the entry drops out of state here.
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckPagination(seededCount+1),
				),
			},
			{
				// Import reads the same 41 entries through the same read path.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_manualDeleteRecovery(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	const cidr = "172.16.200.0/24"
	var parentId string

	entryConfig := fmt.Sprintf(`
%[1]s

resource "alicloud_vpc_prefix_list_entry" "default" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "%[2]s"
  description    = var.name
}
`, testAccVpcPrefixListEntryDependence(name, "IPV4", 20), cidr)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config:  entryConfig,
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					testAccVpcPrefixListEntryCaptureParentId("alicloud_vpc_prefix_list.default", &parentId),
				),
			},
			{
				// Remove the entry out-of-band (console, another tool, another
				// state) while Terraform still records it: the refresh must drop it
				// from state and the unchanged config must recreate it.
				PreConfig: func() {
					client := testAccVpcPrefixListEntryClient()
					remove := []map[string]interface{}{{"Cidr": cidr}}
					if err := testAccVpcPrefixListEntryModifyCloud(client, parentId, nil, remove); err != nil {
						t.Fatalf("failed to remove the entry out-of-band to simulate a state gap: %s", err)
					}
					if err := testAccVpcPrefixListEntryWaitStatus(client, parentId, "Created", 2*time.Minute); err != nil {
						t.Fatalf("waiting for prefix list %s to become Created after the out-of-band removal: %s", parentId, err)
					}
				},
				Config:  entryConfig,
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckCloudEntry("alicloud_vpc_prefix_list.default", cidr),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_parentDeleted(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	const cidr = "172.16.201.0/24"
	var parentId string

	entryConfig := fmt.Sprintf(`
%[1]s

resource "alicloud_vpc_prefix_list_entry" "default" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "%[2]s"
  description    = var.name
}
`, testAccVpcPrefixListEntryDependence(name, "IPV4", 20), cidr)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config:  entryConfig,
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					testAccVpcPrefixListEntryCaptureParentId("alicloud_vpc_prefix_list.default", &parentId),
				),
			},
			{
				// Delete the parent prefix list out-of-band. The refresh must
				// remove both the parent and the entry from state without error.
				// The step keeps only the parent in the config: the entry is not
				// recreated against a deleted list, the follow-up plan converges
				// once the parent is re-created, and the final destroy has no
				// entry left to remove from a deleted list.
				PreConfig: func() {
					client := testAccVpcPrefixListEntryClient()
					if err := testAccVpcPrefixListEntryDeletePrefixListCloud(client, parentId); err != nil {
						t.Fatalf("failed to delete the parent prefix list out-of-band: %s", err)
					}
					if err := testAccVpcPrefixListEntryWaitStatus(client, parentId, "Deleted", 3*time.Minute); err != nil {
						t.Fatalf("waiting for prefix list %s to disappear: %s", parentId, err)
					}
				},
				Config:  testAccVpcPrefixListEntryDependence(name, "IPV4", 20),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					testAccVpcPrefixListEntryCheckAbsent(resourceId),
					resource.TestCheckResourceAttr("alicloud_vpc_prefix_list.default", "status", "Created"),
				),
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_maxEntriesExceeded(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	const cidr = "10.9.0.0/24"
	const seededCount = 6
	// freedSeedCidr is the first of the 172.18.x.0/24 seeds; the last step
	// removes it out-of-band to make room for the rejected CIDR.
	const freedSeedCidr = "172.18.0.0/24"
	var parentId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				// Parent whose max_entries is fully consumed by out-of-band seeded
				// entries, so the next step's Create hits the quota.
				Config:  testAccVpcPrefixListEntryDependence(name, "IPV4", seededCount),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					testAccVpcPrefixListEntrySeedEntries("alicloud_vpc_prefix_list.default", "172.18", seededCount),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", seededCount),
					testAccVpcPrefixListEntryCaptureParentId("alicloud_vpc_prefix_list.default", &parentId),
				),
			},
			{
				Config: fmt.Sprintf(`
%[1]s

resource "alicloud_vpc_prefix_list_entry" "default" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "%[2]s"
}
`, testAccVpcPrefixListEntryDependence(name, "IPV4", seededCount), cidr),
				Destroy: false,
				// The quota error is not in the modify retry whitelist, so Create
				// must surface it immediately instead of burning the create
				// timeout in retries.
				ExpectError: regexp.MustCompile(`OperationFailed\.CidrCountExceedMaxCount`),
			},
			{
				// A deterministic rejection must leave the failed resource out of
				// the state. The framework refreshes before every step's plan —
				// PlanOnly steps included — and Read removes an entry that is
				// missing from the cloud, so a plain parent-only plan could not
				// tell a rejected create from a state-persisting one: the refresh
				// would erase the phantom entry before the plan either way.
				// Instead, this step's PreConfig first makes the rejected CIDR
				// real: out-of-band, one seeded entry gives way to it, so the
				// list stays at max_entries yet Read can find the CIDR. The empty
				// state the classifier keeps refreshes to the parent alone and
				// the parent-only config plans nothing; a regression that
				// persisted the entry despite the quota error would keep a live
				// entry through the refresh, and the plan would show a destroy,
				// failing the empty-plan expectation.
				PreConfig: func() {
					client := testAccVpcPrefixListEntryClient()
					// Remove a seed first, so seeding the rejected CIDR itself
					// cannot hit the quota the create path just hit.
					remove := []map[string]interface{}{{"Cidr": freedSeedCidr}}
					if err := testAccVpcPrefixListEntryModifyCloud(client, parentId, nil, remove); err != nil {
						t.Fatalf("failed to remove the seed %s from prefix list %s out-of-band: %s", freedSeedCidr, parentId, err)
					}
					if err := testAccVpcPrefixListEntryWaitStatus(client, parentId, "Created", 2*time.Minute); err != nil {
						t.Fatalf("waiting for prefix list %s to become Created after freeing the slot: %s", parentId, err)
					}
					add := []map[string]interface{}{{"Cidr": cidr}}
					if err := testAccVpcPrefixListEntryModifyCloud(client, parentId, add, nil); err != nil {
						t.Fatalf("failed to seed the rejected CIDR %s into prefix list %s: %s", cidr, parentId, err)
					}
					if err := testAccVpcPrefixListEntryWaitStatus(client, parentId, "Created", 2*time.Minute); err != nil {
						t.Fatalf("waiting for prefix list %s to become Created after seeding %s: %s", parentId, cidr, err)
					}
				},
				Config:   testAccVpcPrefixListEntryDependence(name, "IPV4", seededCount),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_ipv6(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	// A non-canonical IPv6 spelling: the backend rejects it with
	// IllegalParam.CidrBlock instead of normalising it, so the resource sends
	// the canonical form (2408:4004::/48) to the API while the state keeps the
	// configured spelling and reads match by network equality, so no spurious
	// diff appears.
	const cidr = "2408:4004:0000::/48"
	// The canonical spelling of the same network the entry above carries: switching
	// to it in the configuration must not replace the entry, because the plan
	// modifier compares networks, not strings.
	const equivalentCidr = "2408:4004::/48"
	// A genuinely different network: switching to it must still replace the entry.
	const otherCidr = "2408:4005::/48"

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccVpcPrefixListEntryDependenceIpv6)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           cidr,
					"description":    "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
					testAccVpcPrefixListEntryCheckCloudEntry("alicloud_vpc_prefix_list.default", cidr),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Renaming under IPv6: the update path must also match the entry by
				// network equality and update the description in place.
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           cidr,
					"description":    "${var.name}-renamed",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-renamed"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An equivalent spelling of the same network must be a no-op: the
				// plan modifier decides replacement by network equality, so the
				// planned cidr is rewritten to the prior spelling, the plan stays
				// empty, no ModifyVpcPrefixList is sent, and the state and the
				// composite ID keep the spelling the resource was created with. A
				// string-equality RequiresReplace would destroy and recreate the
				// entry here, withdrawing the prefix from its associated resources
				// for a full convergence window, and the state cidr and ID would
				// come back in the new spelling — which the assertions below
				// pin to the original.
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           equivalentCidr,
					"description":    "${var.name}-renamed",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-renamed"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
					testAccVpcPrefixListEntryCheckCloudEntry("alicloud_vpc_prefix_list.default", cidr),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", 1),
				),
			},
			{
				// The contrast case: a different network must still plan a
				// replacement, and the entry the replacement leaves behind must
				// be the new network's — one entry, the old CIDR gone.
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_id": "${alicloud_vpc_prefix_list.default.id}",
					"cidr":           otherCidr,
					"description":    "${var.name}-renamed",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", otherCidr),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-renamed"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, otherCidr),
					testAccVpcPrefixListEntryCheckCloudEntry("alicloud_vpc_prefix_list.default", otherCidr),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", 1),
				),
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_unknownCidrDifferentNetwork(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	// The CIDR the entry is created with, and the CIDR the churn-derived local
	// resolves to on the second step: the second step's planned cidr is unknown,
	// and its apply-time resolution names a different network.
	const firstCidr = "10.0.1.0/24"
	const secondCidr = "10.0.2.0/24"

	// The first step creates the entry with a literal CIDR, so the state carries
	// a concrete network. The second step swaps the literal for a local derived
	// from terraform_data.churn.output: timestamp() stays unknown until apply,
	// the ternary never takes its first arm, and the planned cidr is therefore
	// unknown while the state's is known — an update that only learns its
	// network at apply time.
	//
	// An earlier shape of this test derived the flip from the live entry count
	// through a prefix-lists data source whose read was deferred to apply. That
	// construct is self-referential once the plan is a replacement: Terraform
	// runs the destroy half of the replace before the deferred read (observed
	// in task 44637), the read sees the emptied list, and the local falls back
	// to its first arm — the apply completes without the inconsistent final
	// plan, but the entry never moves to the second network. Deriving the flip
	// from the churn alone keeps the apply-time resolution independent of the
	// entry being replaced, so the flip survives the replacement the plan now
	// carries.
	//
	// CLI-verified at 543459c5 (the MR head before the fix): the saved plan
	// carried an in-place update with cidr "(known after apply)", and the
	// apply-time final plan resolved to the different network and required the
	// replacement, which Terraform rejects as an inconsistent final plan. The
	// plan modifier now decides the replacement while the value is still
	// unknown — the same decision the built-in RequiresReplace makes for this
	// shape, verified side by side in the same probe — so the saved and final
	// plans stay on the same action and the entry moves to the new network.
	firstConfig := fmt.Sprintf(`
%[1]s

resource "alicloud_vpc_prefix_list_entry" "default" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "%[2]s"
  description    = var.name
}
`, testAccVpcPrefixListEntryDependence0(name), firstCidr)

	secondConfig := fmt.Sprintf(`
%[1]s

resource "terraform_data" "churn" {
  input = timestamp()
}

locals {
  entry_cidr = terraform_data.churn.output == "never-equal" ? "%[2]s" : "%[3]s"
}

resource "alicloud_vpc_prefix_list_entry" "default" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = local.entry_cidr
  description    = var.name
}
`, testAccVpcPrefixListEntryDependence0(name), firstCidr, secondCidr)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				// A literal CIDR creates the entry with a known network and
				// leaves a converged plan behind.
				Config:  firstConfig,
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", firstCidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, firstCidr),
					testAccVpcPrefixListEntryCheckCloudEntry("alicloud_vpc_prefix_list.default", firstCidr),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", 1),
				),
			},
			{
				// The churn-derived cidr is unknown against the known state, so the
				// modifier must have decided the replacement up front — a
				// pass-through would save the in-place update that apply then
				// widens to the replacement when the value resolves to
				// secondCidr, and Terraform would abort here with an
				// inconsistent final plan. The replacement leaves exactly one
				// entry, in the new network.
				Config:             secondConfig,
				Destroy:            false,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", secondCidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, secondCidr),
					testAccVpcPrefixListEntryCheckCloudEntry("alicloud_vpc_prefix_list.default", secondCidr),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", 1),
				),
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_unknownCidrSameNetwork(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	// Both arms of the local carry the same CIDR, so the unknown always resolves
	// to the network the entry already occupies.
	const cidr = "10.0.3.0/24"

	// The same churn deferral as the different-network test, but the value the
	// unknown resolves to never moves: an update whose planned cidr is unknown
	// that resolves to the same network. The modifier decides the replacement
	// while the value is unknown — the decision the built-in RequiresReplace
	// makes for the same shape — so the saved and the apply-time final plan stay
	// on the same action and the apply converges. The cost is the churn any
	// ForceNew attribute referencing an unknown pays when the value resolves
	// unchanged: the entry is replaced rather than left in place. The assertions
	// pin only the outcome — one entry, in the network it already occupied —
	// because whether the replacement churns or converges in place is Terraform
	// core's decision, not this resource's contract.
	entryConfig := fmt.Sprintf(`
%[1]s

resource "terraform_data" "churn" {
  input = timestamp()
}

data "alicloud_vpc_prefix_lists" "live" {
  ids         = [alicloud_vpc_prefix_list.default.id]
  output_file = "/tmp/tf-testacc-vpc-prefix-list-entry-unknown-%[2]d-${terraform_data.churn.output}"
}

locals {
  entry_cidr = terraform_data.churn.output == "never-equal" ? "%[3]s" : "%[3]s"
}

resource "alicloud_vpc_prefix_list_entry" "default" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = local.entry_cidr
  description    = var.name
}
`, testAccVpcPrefixListEntryDependence0(name), rand, cidr)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config:             entryConfig,
				Destroy:            false,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
					testAccVpcPrefixListEntryCheckCloudEntry("alicloud_vpc_prefix_list.default", cidr),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", 1),
				),
			},
			{
				// The unknown resolves to the CIDR the state already carries. The
				// apply must still succeed and leave the one entry in place: this is
				// the boundary the review asked to keep honest — an unknown plan
				// value no longer falls back to an in-place update, it takes the
				// replacement decision, and a same-network resolution is the
				// accepted cost of that decision.
				Config:             entryConfig,
				Destroy:            false,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidr),
					testAccVpcPrefixListEntryCheckCloudEntry("alicloud_vpc_prefix_list.default", cidr),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", 1),
				),
			},
		},
	})
}

func TestAccAliCloudVPCPrefixListEntry_routeTableAssociation(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.default"
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAcc-VpcPrefixListEntry-%d", rand)
	const cidr = "172.19.1.0/24"
	const secondCidr = "172.19.2.0/24"

	// CreateRouteEntry accepts a prefix list ID as DestinationCidrBlock, so the
	// in-band alicloud_route_entry below establishes the prefix-list <-> route
	// table association, and Terraform's dependency graph also tears the route
	// entry down before the prefix list. descriptionLine is the full `description`
	// attribute line of the entry block, or empty to omit the attribute — the clear
	// rejection step must plan without it.
	associationConfig := func(descriptionLine, secondBlock string) string {
		return fmt.Sprintf(`
%[1]s

resource "alicloud_vpc_prefix_list" "default" {
  prefix_list_name = var.name
  ip_version       = "IPV4"
  max_entries      = 20

  lifecycle {
    ignore_changes = [entrys]
  }
}

resource "alicloud_vpc_prefix_list_entry" "default" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "%[2]s"
%[3]s
}
%[4]s

resource "alicloud_route_entry" "default" {
  route_table_id        = alicloud_vpc.default.route_table_id
  destination_cidrblock = alicloud_vpc_prefix_list.default.id
  nexthop_type          = "Instance"
  nexthop_id            = alicloud_instance.default.id
}
`, testAccVpcPrefixListEntryRouteDependence(name), cidr, descriptionLine, secondBlock)
	}
	secondEntryBlock := fmt.Sprintf(`
resource "alicloud_vpc_prefix_list_entry" "second" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "%s"
  description    = "second entry"
}
`, secondCidr)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config:  associationConfig("  description    = var.name", ""),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					resource.TestCheckResourceAttr("alicloud_route_entry.default", "nexthop_type", "Instance"),
					testAccVpcPrefixListEntryCheckAssociationCreated(),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Rename an entry while the prefix list is associated with the route
				// table: the change re-pushes the CIDR list to the associated
				// resources and the parent must converge back to Created.
				Config:  associationConfig(`  description    = "${var.name}-renamed"`, ""),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-renamed"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckAssociationCreated(),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Append a second entry under the same association: another
				// re-push, and both entries plus the association must converge.
				Config:  associationConfig(`  description    = "${var.name}-renamed"`, secondEntryBlock),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr("alicloud_vpc_prefix_list_entry.second", "cidr", secondCidr),
					resource.TestCheckResourceAttr("alicloud_vpc_prefix_list_entry.second", "description", "second entry"),
					resource.TestCheckResourceAttr("alicloud_vpc_prefix_list_entry.second", "status", "Created"),
					testAccVpcPrefixListEntryCheckAssociationCreated(),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", 2),
				),
			},
			{
				ResourceName:      "alicloud_vpc_prefix_list_entry.second",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Omitting the description while the prefix list is associated with
				// the route table is rejected before any write: no Remove/Add is
				// sent, so the CIDR is never withdrawn from the route table and the
				// association must stay untouched.
				Config:      associationConfig("", secondEntryBlock),
				Destroy:     false,
				ExpectError: regexp.MustCompile(`clearing the description is not supported`),
			},
			{
				// The rejected clear left both entries, their descriptions and the
				// association in place, so re-planning the previous config is a
				// no-change apply.
				Config:  associationConfig(`  description    = "${var.name}-renamed"`, secondEntryBlock),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidr),
					resource.TestCheckResourceAttr(resourceId, "description", name+"-renamed"),
					resource.TestCheckResourceAttr("alicloud_vpc_prefix_list_entry.second", "cidr", secondCidr),
					resource.TestCheckResourceAttr("alicloud_vpc_prefix_list_entry.second", "description", "second entry"),
					testAccVpcPrefixListEntryCheckAssociationCreated(),
					testAccVpcPrefixListEntryCheckCloudCount("alicloud_vpc_prefix_list.default", 2),
					testAccVpcPrefixListEntryCheckCloudEntryDescription("alicloud_vpc_prefix_list.default", cidr, name+"-renamed"),
				),
			},
		},
	})
}

// TestAccAliCloudVPCPrefixListEntry_dualState proves the requirement that two
// independent states manage different CIDRs of the same prefix list. State A
// (this test's working directory) owns the list — with the entrys
// ignore_changes the documented mutual exclusion calls for — plus its own
// entry; state B (a nested TestCase running in its own working directory, with
// its own state file) attaches a different entry to the same list by the
// captured list ID, holding no resource of the list itself. While both states
// are alive the list carries both entries and re-applying B's configuration
// plans nothing; destroying B removes only B's CIDR, after which A's
// re-application plans nothing, A's entry is still on the cloud, and B's CIDR
// is gone.
//
// Two limitations are inherent to running both states inside one test process
// and are disclosed rather than papered over: A's empty plan is asserted after
// B's destruction (the framework does not expose A's working directory to the
// step PreConfig that runs B, so A cannot be re-planned while B is alive — the
// semantics its plan relies on, the ignored entrys set, are the same either
// way), and the per-list write slot (lockPrefixListEntry) is in-process, so
// the two states serialise on it here — two separate terraform processes would
// contend only at the API level, which this run does not exercise.
func TestAccAliCloudVPCPrefixListEntry_dualState(t *testing.T) {
	resourceId := "alicloud_vpc_prefix_list_entry.statea"
	entryBId := "alicloud_vpc_prefix_list_entry.stateb"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcprefixlistentry%d", defaultRegionToTest, rand)
	const cidrA = "172.21.1.0/24"
	const cidrB = "172.21.2.0/24"
	var parentId string

	// Out-of-band cloud assertions against the captured list ID, usable from
	// state B's nested steps (whose state holds no resource of the list, so
	// the address-based helpers do not apply) and from this test's own steps.
	cloudCount := func(want int) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			client := testAccVpcPrefixListEntryClient()
			entries, err := testAccVpcPrefixListEntryListEntries(client, parentId)
			if err != nil {
				return err
			}
			if len(entries) != want {
				return fmt.Errorf("prefix list %s holds %d entries on the cloud, want %d", parentId, len(entries), want)
			}
			return nil
		}
	}
	cloudEntry := func(cidr string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			client := testAccVpcPrefixListEntryClient()
			entry, err := testAccVpcPrefixListEntryFindCloud(client, parentId, cidr)
			if err != nil {
				return err
			}
			if entry == nil {
				return fmt.Errorf("entry %s is absent from prefix list %s on the cloud", cidr, parentId)
			}
			return nil
		}
	}
	cloudEntryAbsent := func(cidr string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			client := testAccVpcPrefixListEntryClient()
			entry, err := testAccVpcPrefixListEntryFindCloud(client, parentId, cidr)
			if err != nil {
				return err
			}
			if entry != nil {
				return fmt.Errorf("entry %s is still present in prefix list %s on the cloud", cidr, parentId)
			}
			return nil
		}
	}

	stateAConfig := fmt.Sprintf(`
%[1]s

resource "alicloud_vpc_prefix_list_entry" "statea" {
  prefix_list_id = alicloud_vpc_prefix_list.default.id
  cidr           = "%[2]s"
  description    = "state a entry"
}
`, testAccVpcPrefixListEntryDependence(name, "IPV4", 20), cidrA)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
		Steps: []resource.TestStep{
			{
				// State A: the list plus its own entry. CaptureParentId must run
				// before the cloud closures, which read the captured ID.
				Config: stateAConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidrA),
					resource.TestCheckResourceAttr(resourceId, "description", "state a entry"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidrA),
					testAccVpcPrefixListEntryCaptureParentId("alicloud_vpc_prefix_list.default", &parentId),
					cloudCount(1),
					cloudEntry(cidrA),
				),
			},
			{
				// State B runs entirely inside this PreConfig: a nested TestCase
				// with its own working directory and state file, attaching entry B
				// to the same list by the captured ID. It creates B, re-applies the
				// same configuration — the framework asserts the empty plan, which
				// is the point: B's state knows nothing about A's entry — and then
				// its deferred destroy removes only B, with its CheckDestroy
				// asserting B's CIDR is gone, all before this step plans state A
				// again.
				PreConfig: func() {
					if parentId == "" {
						t.Fatalf("the first step did not capture the parent prefix list id")
					}
					stateBConfig := fmt.Sprintf(`
resource "alicloud_vpc_prefix_list_entry" "stateb" {
  prefix_list_id = "%[1]s"
  cidr           = "%[2]s"
  description    = "state b entry"
}
`, parentId, cidrB)

					resource.Test(t, resource.TestCase{
						PreCheck: func() {
							testAccPreCheck(t)
						},
						ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
						CheckDestroy:             testAccVpcPrefixListEntryCheckDestroy,
						Steps: []resource.TestStep{
							{
								// State B attaches its entry to the list state A
								// owns: both entries must be on the cloud now.
								Config: stateBConfig,
								Check: resource.ComposeTestCheckFunc(
									resource.TestCheckResourceAttr(entryBId, "cidr", cidrB),
									resource.TestCheckResourceAttr(entryBId, "description", "state b entry"),
									resource.TestCheckResourceAttr(entryBId, "status", "Created"),
									resource.TestCheckResourceAttr(entryBId, "id", parentId+"#"+cidrB),
									cloudCount(2),
									cloudEntry(cidrA),
									cloudEntry(cidrB),
								),
							},
							{
								// Re-applying B's unchanged configuration while A
								// also manages the list: the plan must stay empty,
								// which the framework asserts after the apply.
								Config: stateBConfig,
								Check: resource.ComposeTestCheckFunc(
									resource.TestCheckResourceAttr(entryBId, "cidr", cidrB),
									cloudCount(2),
									cloudEntry(cidrA),
									cloudEntry(cidrB),
								),
							},
						},
					})
				},
				// State A again, after B was destroyed in its own working
				// directory: the refresh must fold the list back to one entry,
				// the plan must stay empty, and only B's CIDR may be gone.
				Config: stateAConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "cidr", cidrA),
					resource.TestCheckResourceAttr(resourceId, "description", "state a entry"),
					resource.TestCheckResourceAttr(resourceId, "status", "Created"),
					testAccVpcPrefixListEntryCheckId(resourceId, cidrA),
					cloudCount(1),
					cloudEntry(cidrA),
					cloudEntryAbsent(cidrB),
				),
			},
		},
	})
}

// testAccVpcPrefixListEntryDependence renders the parent prefix list that the
// entry scenarios attach to; ipVersion and maxEntries are the two parent knobs
// the scenarios vary. The parent ignores entrys: its Read records every cloud
// entry of the list (including the ones the entry resources under test own), so
// without ignore_changes every step would end with a non-empty refresh plan
// proposing to remove those entries — the documented mutual exclusion between
// the inline entrys field and this resource.
func testAccVpcPrefixListEntryDependence(name, ipVersion string, maxEntries int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_vpc_prefix_list" "default" {
  prefix_list_name = var.name
  ip_version       = "%s"
  max_entries      = %d

  lifecycle {
    ignore_changes = [entrys]
  }
}
`, name, ipVersion, maxEntries)
}

func testAccVpcPrefixListEntryDependence0(name string) string {
	return testAccVpcPrefixListEntryDependence(name, "IPV4", 20)
}

func testAccVpcPrefixListEntryDependenceIpv6(name string) string {
	return testAccVpcPrefixListEntryDependence(name, "IPV6", 20)
}

// testAccVpcPrefixListEntryRouteDependence renders the VPC/vSwitch/instance
// fixture the route-entry scenario routes through. The instance type is
// selected family-first (ecs.g8i, as the traffic mirror fixtures do) and the
// zone is then derived from that type: filtering instance_types by zone and
// image instead answers an empty list in the test region, whose .0.id
// indexing fails the pre-apply plan before the entry code path under test is
// ever reached. The image is likewise queried for that instance type:
// RunInstances rejects g8i instances with images outside the family's
// supported set, so a name_regex pick of the newest Ubuntu would fail the
// apply with InvalidParameter.NotMatch.
func testAccVpcPrefixListEntryRouteDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_instance_types" "default" {
  instance_type_family = "ecs.g8i"
}

data "alicloud_zones" "default" {
  available_resource_creation = "Instance"
  available_instance_type     = data.alicloud_instance_types.default.instance_types.0.id
}

data "alicloud_images" "default" {
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
  os_type       = "linux"
  most_recent   = true
  owners        = "system"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  image_id                   = data.alicloud_images.default.images.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  security_groups            = alicloud_security_group.default.*.id
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = "10"
  availability_zone          = data.alicloud_zones.default.zones.0.id
  instance_charge_type       = "PostPaid"
  system_disk_category       = "cloud_essd"
  vswitch_id                 = alicloud_vswitch.default.id
  instance_name              = var.name
}
`, name)
}

// testAccVpcPrefixListEntryClient returns the provider's shared client for the
// out-of-band checks.
func testAccVpcPrefixListEntryClient() *connectivity.AliyunClient {
	return testAccProvider.Meta().(*connectivity.AliyunClient)
}

// testAccVpcPrefixListEntryIdParts splits the composite resource ID
// <prefix-list-id>#<cidr>; the "#" separator keeps IPv6 CIDRs (which contain
// ":") unambiguous.
func testAccVpcPrefixListEntryIdParts(id string) (string, string, error) {
	parts := strings.SplitN(id, "#", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid prefix list entry id %q: want <prefix-list-id>#<cidr>", id)
	}
	return parts[0], parts[1], nil
}

// testAccVpcPrefixListEntryDescribePrefixList reads one prefix list through
// ListPrefixLists. A missing list answers an empty array, returned as (nil, nil).
func testAccVpcPrefixListEntryDescribePrefixList(client *connectivity.AliyunClient, prefixListId string) (map[string]interface{}, error) {
	action := "ListPrefixLists"
	request := map[string]interface{}{
		"PrefixListIds.1": prefixListId,
		"RegionId":        client.RegionId,
	}
	response, err := client.RpcPost("Vpc", "2016-04-28", action, nil, request, true)
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, fmt.Errorf("calling %s for prefix list %s: %s", action, prefixListId, err)
	}
	raw, _ := response["PrefixLists"].([]interface{})
	if len(raw) == 0 {
		return nil, nil
	}
	object, ok := raw[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("%s returned a PrefixLists element of %T for %s, want an object", action, raw[0], prefixListId)
	}
	return object, nil
}

// testAccVpcPrefixListEntryWaitStatus polls ListPrefixLists until the prefix
// list reaches status ("Created"), or until it is gone ("Deleted").
func testAccVpcPrefixListEntryWaitStatus(client *connectivity.AliyunClient, prefixListId, status string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		parent, err := testAccVpcPrefixListEntryDescribePrefixList(client, prefixListId)
		if err != nil {
			return fmt.Errorf("waiting for prefix list %s to become %s: %s", prefixListId, status, err)
		}
		if parent == nil {
			if status == "Deleted" {
				return nil
			}
			return fmt.Errorf("prefix list %s disappeared while waiting for %s", prefixListId, status)
		}
		if fmt.Sprint(parent["Status"]) == status {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for prefix list %s to become %s (last status %q)", prefixListId, status, fmt.Sprint(parent["Status"]))
		}
		time.Sleep(3 * time.Second)
	}
}

// testAccVpcPrefixListEntryGetEntriesPage fetches ONE GetVpcPrefixListEntries
// page (MaxResults 20, an independent page size that is deliberately NOT the
// resource's 100) and returns its entries plus the NextToken, so callers can
// assert the API's pagination contract on a boundary the resource's own walk
// would not reach, instead of trusting the resource's reader.
func testAccVpcPrefixListEntryGetEntriesPage(client *connectivity.AliyunClient, prefixListId, nextToken string) ([]map[string]interface{}, string, error) {
	action := "GetVpcPrefixListEntries"
	body := map[string]interface{}{
		"PrefixListId": prefixListId,
		"RegionId":     client.RegionId,
		"MaxResults":   20,
	}
	if nextToken != "" {
		body["NextToken"] = nextToken
	}
	response, err := client.RpcPost("Vpc", "2016-04-28", action, nil, body, true)
	logs.AddDebug(action, response, body)
	if err != nil {
		return nil, "", fmt.Errorf("calling %s for prefix list %s: %s", action, prefixListId, err)
	}
	entries := make([]map[string]interface{}, 0)
	if raw, ok := response["PrefixListEntry"].([]interface{}); ok {
		for i, item := range raw {
			entry, ok := item.(map[string]interface{})
			if !ok {
				return nil, "", fmt.Errorf("%s returned a PrefixListEntry[%d] of %T for %s, want an object", action, i, item, prefixListId)
			}
			entries = append(entries, entry)
		}
	}
	token, _ := response["NextToken"].(string)
	return entries, token, nil
}

// testAccVpcPrefixListEntryListEntries reads the whole entry set of one prefix
// list by following the NextToken pagination to the end.
func testAccVpcPrefixListEntryListEntries(client *connectivity.AliyunClient, prefixListId string) ([]map[string]interface{}, error) {
	entries := make([]map[string]interface{}, 0)
	nextToken := ""
	for {
		page, token, err := testAccVpcPrefixListEntryGetEntriesPage(client, prefixListId, nextToken)
		if err != nil {
			return nil, err
		}
		entries = append(entries, page...)
		if token == "" {
			return entries, nil
		}
		nextToken = token
	}
}

// testAccVpcPrefixListEntryCidrEqual reports whether two CIDR strings denote
// the same network: exact first, then parsed-network equality, because the
// backend may normalise IPv6 spellings.
func testAccVpcPrefixListEntryCidrEqual(a, b string) bool {
	if a == b {
		return true
	}
	_, aNet, aErr := net.ParseCIDR(a)
	_, bNet, bErr := net.ParseCIDR(b)
	if aErr != nil || bErr != nil {
		return false
	}
	return aNet.String() == bNet.String()
}

// testAccVpcPrefixListEntryFindCloud returns the cloud entry whose Cidr matches
// cidr by network equality, or nil when the prefix list holds no such entry
// (including when the prefix list itself no longer exists).
func testAccVpcPrefixListEntryFindCloud(client *connectivity.AliyunClient, prefixListId, cidr string) (map[string]interface{}, error) {
	parent, err := testAccVpcPrefixListEntryDescribePrefixList(client, prefixListId)
	if err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, nil
	}
	entries, err := testAccVpcPrefixListEntryListEntries(client, prefixListId)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if testAccVpcPrefixListEntryCidrEqual(fmt.Sprint(entry["Cidr"]), cidr) {
			return entry, nil
		}
	}
	return nil, nil
}

// testAccVpcPrefixListEntryModifyCloud performs an out-of-band
// ModifyVpcPrefixList with the given add/remove payloads, mirroring the map
// request shape of the SDKv2 prefix list resource. The ClientToken is rebuilt
// per attempt so retries do not collide with LastTokenProcessing.
func testAccVpcPrefixListEntryModifyCloud(client *connectivity.AliyunClient, prefixListId string, add, remove []map[string]interface{}) error {
	action := "ModifyVpcPrefixList"
	request := map[string]interface{}{
		"PrefixListId": prefixListId,
		"RegionId":     client.RegionId,
	}
	if len(add) > 0 {
		request["AddPrefixListEntry"] = add
	}
	if len(remove) > 0 {
		request["RemovePrefixListEntry"] = remove
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	return retry.Retry(2*time.Minute, func() *retry.RetryError {
		request["ClientToken"] = helper.BuildClientToken(action)
		response, err := client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"IncorrectStatus.PrefixList", "IncorrectStatus.PrefixListRelation", "OperationConflict"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
}

// testAccVpcPrefixListEntryDeletePrefixListCloud deletes a prefix list
// out-of-band, standing in for a parent removed outside Terraform.
func testAccVpcPrefixListEntryDeletePrefixListCloud(client *connectivity.AliyunClient, prefixListId string) error {
	action := "DeleteVpcPrefixList"
	request := map[string]interface{}{
		"PrefixListId": prefixListId,
		"RegionId":     client.RegionId,
	}
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	return retry.Retry(2*time.Minute, func() *retry.RetryError {
		request["ClientToken"] = helper.BuildClientToken(action)
		response, err := client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
		if err != nil {
			if helper.NeedRetry(err) || errs.IsExpectedErrors(err, []string{"IncorrectStatus.PrefixList", "IncorrectStatus.PrefixListRelation", "OperationConflict"}) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug(action, response, request)
		return nil
	})
}

// testAccVpcPrefixListEntryGetAssociations reads every association of one
// prefix list through GetVpcPrefixListAssociations, following NextToken.
func testAccVpcPrefixListEntryGetAssociations(client *connectivity.AliyunClient, prefixListId string) ([]map[string]interface{}, error) {
	action := "GetVpcPrefixListAssociations"
	body := map[string]interface{}{
		"PrefixListId": prefixListId,
		"RegionId":     client.RegionId,
		"MaxResults":   100,
	}
	associations := make([]map[string]interface{}, 0)
	for {
		response, err := client.RpcPost("Vpc", "2016-04-28", action, nil, body, true)
		logs.AddDebug(action, response, body)
		if err != nil {
			return nil, fmt.Errorf("calling %s for prefix list %s: %s", action, prefixListId, err)
		}
		if raw, ok := response["PrefixListAssociation"].([]interface{}); ok {
			for i, item := range raw {
				association, ok := item.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("%s returned a PrefixListAssociation[%d] of %T for %s, want an object", action, i, item, prefixListId)
				}
				associations = append(associations, association)
			}
		}
		nextToken, _ := response["NextToken"].(string)
		if nextToken == "" {
			return associations, nil
		}
		body["NextToken"] = nextToken
	}
}

// testAccVpcPrefixListEntryWaitAssociation polls GetVpcPrefixListAssociations
// until the prefix list holds one association of resourceType whose Status
// reached target, proving the re-pushed CIDR list reached the associated
// resource.
func testAccVpcPrefixListEntryWaitAssociation(client *connectivity.AliyunClient, prefixListId, resourceType, status string, timeout time.Duration) ([]map[string]interface{}, error) {
	deadline := time.Now().Add(timeout)
	for {
		associations, err := testAccVpcPrefixListEntryGetAssociations(client, prefixListId)
		if err != nil {
			return nil, err
		}
		for _, association := range associations {
			if fmt.Sprint(association["ResourceType"]) == resourceType && fmt.Sprint(association["Status"]) == status {
				return associations, nil
			}
		}
		if time.Now().After(deadline) {
			return associations, fmt.Errorf("timeout waiting for a %s association of prefix list %s to become %s, last associations: %v", resourceType, prefixListId, status, associations)
		}
		time.Sleep(3 * time.Second)
	}
}

// testAccVpcPrefixListEntryStateResourceId returns the cloud ID recorded in
// state for one Terraform resource instance.
func testAccVpcPrefixListEntryStateResourceId(s *terraform.State, resourceId string) (string, error) {
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok {
		return "", fmt.Errorf("not found: %s", resourceId)
	}
	if rs.Primary.ID == "" {
		return "", fmt.Errorf("%s id is empty", resourceId)
	}
	return rs.Primary.ID, nil
}

// testAccVpcPrefixListEntryCheckId asserts the composite resource ID
// <prefix-list-id>#<cidr> built from the state of the parent resource.
func testAccVpcPrefixListEntryCheckId(resourceId, cidr string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		entryId, err := testAccVpcPrefixListEntryStateResourceId(s, resourceId)
		if err != nil {
			return err
		}
		parentId, err := testAccVpcPrefixListEntryStateResourceId(s, "alicloud_vpc_prefix_list.default")
		if err != nil {
			return err
		}
		want := parentId + "#" + cidr
		if entryId != want {
			return fmt.Errorf("%s id = %q, want %q", resourceId, entryId, want)
		}
		return nil
	}
}

// testAccVpcPrefixListEntryCaptureParentId records the parent prefix list ID
// from state so a later step's PreConfig can act on it out-of-band.
func testAccVpcPrefixListEntryCaptureParentId(parentResourceId string, prefixListId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		parentId, err := testAccVpcPrefixListEntryStateResourceId(s, parentResourceId)
		if err != nil {
			return err
		}
		*prefixListId = parentId
		return nil
	}
}

// testAccVpcPrefixListEntryCheckAbsent asserts a resource was removed from
// state by a refresh.
func testAccVpcPrefixListEntryCheckAbsent(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, ok := s.RootModule().Resources[resourceId]; ok {
			return fmt.Errorf("%s is still in state after refresh", resourceId)
		}
		return nil
	}
}

// testAccVpcPrefixListEntryCheckCloudCount asserts how many entries the prefix
// list holds on the cloud, counted through the paginated out-of-band read.
func testAccVpcPrefixListEntryCheckCloudCount(parentResourceId string, want int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccVpcPrefixListEntryClient()
		parentId, err := testAccVpcPrefixListEntryStateResourceId(s, parentResourceId)
		if err != nil {
			return err
		}
		entries, err := testAccVpcPrefixListEntryListEntries(client, parentId)
		if err != nil {
			return err
		}
		if len(entries) != want {
			return fmt.Errorf("prefix list %s holds %d entries on the cloud, want %d", parentId, len(entries), want)
		}
		return nil
	}
}

// testAccVpcPrefixListEntryCheckCloudEntry asserts the entry exists on the
// cloud, matched by network equality through the out-of-band read.
func testAccVpcPrefixListEntryCheckCloudEntry(parentResourceId, cidr string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccVpcPrefixListEntryClient()
		parentId, err := testAccVpcPrefixListEntryStateResourceId(s, parentResourceId)
		if err != nil {
			return err
		}
		entry, err := testAccVpcPrefixListEntryFindCloud(client, parentId, cidr)
		if err != nil {
			return err
		}
		if entry == nil {
			return fmt.Errorf("entry %s is absent from prefix list %s on the cloud", cidr, parentId)
		}
		return nil
	}
}

// testAccVpcPrefixListEntryCheckCloudEntryDescription asserts the cloud entry's
// description equals want (nil normalised to the empty string, which only an entry
// created without a description carries), so the description is verified against the
// cloud and not only against state — including after a rejected clear, which must
// leave it untouched.
func testAccVpcPrefixListEntryCheckCloudEntryDescription(parentResourceId, cidr, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccVpcPrefixListEntryClient()
		parentId, err := testAccVpcPrefixListEntryStateResourceId(s, parentResourceId)
		if err != nil {
			return err
		}
		entry, err := testAccVpcPrefixListEntryFindCloud(client, parentId, cidr)
		if err != nil {
			return err
		}
		if entry == nil {
			return fmt.Errorf("entry %s is absent from prefix list %s on the cloud", cidr, parentId)
		}
		got, _ := entry["Description"].(string)
		if got != want {
			return fmt.Errorf("entry %s of prefix list %s has description %q, want %q", cidr, parentId, got, want)
		}
		return nil
	}
}

// testAccVpcPrefixListEntrySeedEntries adds count entries to the prefix list
// in ONE out-of-band ModifyVpcPrefixList call, then waits for the list to
// return to Created. The seeds use the 172.<network>.<i>.0/24 space, distinct
// from any CIDR the entry resources under test configure.
func testAccVpcPrefixListEntrySeedEntries(parentResourceId, network string, count int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccVpcPrefixListEntryClient()
		parentId, err := testAccVpcPrefixListEntryStateResourceId(s, parentResourceId)
		if err != nil {
			return err
		}
		add := make([]map[string]interface{}, 0, count)
		for i := 0; i < count; i++ {
			add = append(add, map[string]interface{}{
				"Cidr":        fmt.Sprintf("%s.%d.0/24", network, i),
				"Description": fmt.Sprintf("seed %d", i),
			})
		}
		if err := testAccVpcPrefixListEntryModifyCloud(client, parentId, add, nil); err != nil {
			return fmt.Errorf("seeding %d entries into prefix list %s: %s", count, parentId, err)
		}
		return testAccVpcPrefixListEntryWaitStatus(client, parentId, "Created", 3*time.Minute)
	}
}

// testAccVpcPrefixListEntryCheckPagination asserts the cloud-side pagination
// contract the resource relies on, at the helper's own independent page size
// of 20 (not the resource's 100, which the quota-capped scenario cannot
// span): with want > 20 entries, the first GetVpcPrefixListEntries page is
// full (20) and carries a NextToken, and following the tokens collects the
// whole entry set.
func testAccVpcPrefixListEntryCheckPagination(want int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccVpcPrefixListEntryClient()
		parentId, err := testAccVpcPrefixListEntryStateResourceId(s, "alicloud_vpc_prefix_list.default")
		if err != nil {
			return err
		}
		page, nextToken, err := testAccVpcPrefixListEntryGetEntriesPage(client, parentId, "")
		if err != nil {
			return err
		}
		if len(page) != 20 {
			return fmt.Errorf("first GetVpcPrefixListEntries page of prefix list %s returned %d entries, want a full page of 20", parentId, len(page))
		}
		if nextToken == "" {
			return fmt.Errorf("first GetVpcPrefixListEntries page of prefix list %s returned no NextToken although the list holds %d entries", parentId, want)
		}
		all, err := testAccVpcPrefixListEntryListEntries(client, parentId)
		if err != nil {
			return err
		}
		if len(all) != want {
			return fmt.Errorf("prefix list %s holds %d entries across all pages, want %d", parentId, len(all), want)
		}
		return nil
	}
}

// testAccVpcPrefixListEntryCheckAssociationCreated asserts the prefix list is
// associated with the VPC's default route table (established by the in-band
// alicloud_route_entry whose destination is the prefix list ID) and that the
// association converged to Created, i.e. the route table received the latest
// CIDR set.
func testAccVpcPrefixListEntryCheckAssociationCreated() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := testAccVpcPrefixListEntryClient()
		parentId, err := testAccVpcPrefixListEntryStateResourceId(s, "alicloud_vpc_prefix_list.default")
		if err != nil {
			return err
		}
		vpcRs, ok := s.RootModule().Resources["alicloud_vpc.default"]
		if !ok {
			return fmt.Errorf("not found: alicloud_vpc.default")
		}
		routeTableId := vpcRs.Primary.Attributes["route_table_id"]
		if routeTableId == "" {
			return fmt.Errorf("alicloud_vpc.default route_table_id is empty")
		}
		associations, err := testAccVpcPrefixListEntryWaitAssociation(client, parentId, "vpcRouteTable", "Created", 2*time.Minute)
		if err != nil {
			return err
		}
		for _, association := range associations {
			if fmt.Sprint(association["ResourceId"]) == routeTableId {
				return nil
			}
		}
		return fmt.Errorf("prefix list %s has no association with route table %s (associations: %v)", parentId, routeTableId, associations)
	}
}

// testAccVpcPrefixListEntryCheckDestroy asserts every entry resource recorded
// in state is gone from the cloud: either its CIDR is absent, or the parent
// prefix list itself was deleted.
func testAccVpcPrefixListEntryCheckDestroy(s *terraform.State) error {
	client := testAccVpcPrefixListEntryClient()
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_vpc_prefix_list_entry" {
			continue
		}
		prefixListId, cidr, err := testAccVpcPrefixListEntryIdParts(rs.Primary.ID)
		if err != nil {
			return err
		}
		entry, err := testAccVpcPrefixListEntryFindCloud(client, prefixListId, cidr)
		if err != nil {
			return fmt.Errorf("checking entry %s after destroy: %s", rs.Primary.ID, err)
		}
		if entry != nil {
			return fmt.Errorf("entry %s still exists after destroy", rs.Primary.ID)
		}
	}
	return nil
}
