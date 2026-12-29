package cloudmonitorservice_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	terraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

const cmsContactsDataSourceId = "data.alicloud_cms_contacts.default"

// TestAccAliCloudCmsContacts_basic queries the contacts data source with the
// name, name_regex, ids, email and phone filters against one known contact,
// and with a group_id and a workspace filter that match nothing. The
// zero-match steps exercise those server-side branches and prove the filters
// are honored: an ignored group_id or workspace would return the known
// contact and fail the empty assertion.
func TestAccAliCloudCmsContacts_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccCmsContacts%d", rand)
	email := fmt.Sprintf("tf-testacc-cms-contacts-%d@example.com", rand)
	phone := fmt.Sprintf("138%08d", rand)
	groupId := fmt.Sprintf("tf-testacc-no-such-group-%d", rand)
	workspace := fmt.Sprintf("tf-testacc-no-such-workspace-%d", rand)
	missingContactId := fmt.Sprintf("tf-testacc-no-such-contact-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsContactsConfig(name, email, phone, "name"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttrSet(cmsContactsDataSourceId, "contacts.0.contact_id"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.name", name),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.email", email),
					resource.TestCheckResourceAttrSet(cmsContactsDataSourceId, "contacts.0.update_time"),
				),
			},
			{
				Config: testAccCmsContactsConfig(name, email, phone, "name_regex"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.name", name),
				),
			},
			{
				Config: testAccCmsContactsFilteredConfig(name, email, phone, fmt.Sprintf("  ids = [alicloud_cms_contact.default.contact_id]\n")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.name", name),
				),
			},
			{
				// A configured ids list is preserved verbatim, including a
				// missing id and a duplicate, while contacts carries only the
				// matched contact.
				Config: testAccCmsContactsFilteredConfig(name, email, phone, fmt.Sprintf("  ids = [alicloud_cms_contact.default.contact_id, %q, alicloud_cms_contact.default.contact_id]\n", missingContactId)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "3"),
					resource.TestCheckResourceAttrPair(cmsContactsDataSourceId, "ids.0", "alicloud_cms_contact.default", "contact_id"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.1", missingContactId),
					resource.TestCheckResourceAttrPair(cmsContactsDataSourceId, "ids.2", "alicloud_cms_contact.default", "contact_id"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttrPair(cmsContactsDataSourceId, "contacts.0.contact_id", "alicloud_cms_contact.default", "contact_id"),
				),
			},
			{
				// A filter that excludes the configured contact narrows
				// contacts to empty without shrinking the configured ids.
				Config: testAccCmsContactsFilteredConfig(name, email, phone, fmt.Sprintf("  ids = [alicloud_cms_contact.default.contact_id, %q]\n  name = %q\n", missingContactId, fmt.Sprintf("tf-testacc-no-such-name-%d", rand))),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "2"),
					resource.TestCheckResourceAttrPair(cmsContactsDataSourceId, "ids.0", "alicloud_cms_contact.default", "contact_id"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.1", missingContactId),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "0"),
				),
			},
			{
				Config: testAccCmsContactsFilteredConfig(name, email, phone, fmt.Sprintf("  email = %q\n", email)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.email", email),
				),
			},
			{
				Config: testAccCmsContactsFilteredConfig(name, email, phone, fmt.Sprintf("  phone = %q\n", phone)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.name", name),
				),
			},
			{
				Config: testAccCmsContactsFilteredConfig(name, email, phone, fmt.Sprintf("  name = %q\n  group_id = %q\n", name, groupId)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "0"),
				),
			},
			{
				Config: testAccCmsContactsFilteredConfig(name, email, phone, fmt.Sprintf("  name = %q\n  workspace = %q\n", name, workspace)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "0"),
				),
			},
		},
	})
}

// TestAccAliCloudCmsContacts_empty asserts a filter that matches nothing
// yields an empty result instead of an error, and that an explicitly empty
// ids list yields no contacts while still exporting an owner-only
// output_file: the exported records carry contact channels, so the file
// permission is part of the contract.
func TestAccAliCloudCmsContacts_empty(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccCmsContactsEmpty%d", rand)
	email := fmt.Sprintf("tf-testacc-cms-contacts-empty-%d@example.com", rand)
	outputFile := filepath.Join(t.TempDir(), "cms_contacts_empty_ids.json")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsContactsConfig(name, email, "", "name_regex"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
				),
			},
			{
				Config: testAccCmsContactsEmptyConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "0"),
				),
			},
			{
				Config: testAccCmsContactsEmptyIdsConfig(outputFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "0"),
					checkCmsContactsOutputFilePrivate(outputFile),
				),
			},
		},
	})
}

// cmsContactsGroupFixture pairs one contact with one contact group that
// contains it, created through the raw API for the group_id filter test.
type cmsContactsGroupFixture struct {
	groupName   string
	groupId     string
	contactName string
	contactId   string
}

// TestAccAliCloudCmsContacts_groupId covers the group_id filter of the
// contacts data source against a real group: the members of the group are the
// only contacts returned, and a well-formed group id that matches no group
// returns no contacts because the data source resolves the group before
// listing, instead of letting ListContacts ignore the filter and return every
// contact of the account. The fixture is created through the raw API before
// the steps are built — the config references the group id directly, so it
// must exist before the TestCase is constructed — and it removes itself when
// the test ends: the helper registers the cleanup right after the contact id
// is known, so no deletion is deferred here.
func TestAccAliCloudCmsContacts_groupId(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	fixture := createCmsContactsGroupFixture(t, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsContactsGroupFilterConfig(fixture.groupId),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.0", fixture.contactId),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.contact_id", fixture.contactId),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.group_list.0", fixture.groupName),
				),
			},
			{
				Config: testAccCmsContactsGroupFilterConfig("00000000-0000-0000-0000-000000000000"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "0"),
				),
			},
		},
	})
}

// TestAccAliCloudCmsContacts_ungrouped covers the query_ungrouped_contacts
// filter of the contacts data source: a contact that belongs to no group is
// returned with an empty group_list, the grouped fixture contact is excluded
// when the filter is on, and the same contact comes back when the filter is
// explicitly false, which behaves like an unfiltered listing. The grouped
// fixture is created through the raw API for the same reason as the group_id
// test, and the ungrouped contact is provisioned through Terraform so the
// filter is exercised against the resource this change delivers. The middle
// step also pins that the name filter survives the combination: ListContacts
// ignores name once queryUngroupedContacts is sent, so without the local
// re-application the step-1 contact would leak into the step-2 result.
func TestAccAliCloudCmsContacts_ungrouped(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	fixture := createCmsContactsGroupFixture(t, rand)
	name := fmt.Sprintf("tf-testaccCmsContactsUngrp%d", rand)
	email := fmt.Sprintf("tf-testacc-cms-contacts-ungrp-%d@example.com", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCmsContactsFilteredConfig(name, email, "", fmt.Sprintf("  name = alicloud_cms_contact.default.name\n  query_ungrouped_contacts = true\n")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.name", name),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.group_list.#", "0"),
				),
			},
			{
				Config: testAccCmsContactsUngroupedFixtureConfig(fixture.contactName, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "0"),
				),
			},
			{
				Config: testAccCmsContactsUngroupedFixtureConfig(fixture.contactName, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.#", "1"),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.name", fixture.contactName),
					resource.TestCheckResourceAttr(cmsContactsDataSourceId, "contacts.0.group_list.0", fixture.groupName),
				),
			},
		},
	})
}

// testAccCmsContactsUngroupedFixtureConfig builds the data source narrowed by
// the exact name of the grouped fixture contact and the
// query_ungrouped_contacts filter, so the fixture is read without provisioning
// it through Terraform.
func testAccCmsContactsUngroupedFixtureConfig(contactName string, ungrouped bool) string {
	return fmt.Sprintf(`
data "alicloud_cms_contacts" "default" {
  name = %q
  query_ungrouped_contacts = %t
}
`, contactName, ungrouped)
}

// createCmsContactsGroupFixture creates one contact and one contact group
// that contains it through the raw API: the contact group resource of
// CMS 2.0 is delivered in a separate change, so a group cannot be provisioned
// through Terraform here. The shared provider is configured first because
// PreCheck runs later than the config rendering, so Meta() is still nil here.
// The removal of the fixture is registered by provisionCmsContactsGroupFixture
// as soon as the contact id is known, so no deletion is deferred by the
// callers: a failure here runs t.Fatalf, which ends the test goroutine through
// runtime.Goexit without unwinding the caller, so a deletion the caller would
// defer after the helper returned is never registered on exactly that path.
func createCmsContactsGroupFixture(t *testing.T, rand int) *cmsContactsGroupFixture {
	t.Helper()
	acctest.PreCheck(t)
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": acctest.DefaultRegionToTest})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring the provider for the group fixture: %v", diagnostics)
		}
	}
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)

	fixture := &cmsContactsGroupFixture{
		groupName:   fmt.Sprintf("tf-testaccCmsContactsGrp%d", rand),
		contactName: fmt.Sprintf("tf-testaccCmsContactsGrpC%d", rand),
	}
	email := fmt.Sprintf("tf-testacc-cms-contacts-grp-%d@example.com", rand)
	if err := provisionCmsContactsGroupFixture(t, client, fixture, email); err != nil {
		t.Fatalf("%s", err)
	}
	return fixture
}

// provisionCmsContactsGroupFixture provisions the fixture pair on the given
// client — the contact first, then the group that contains it — and registers
// the fixture cleanup with t.Cleanup immediately after the contact id is
// obtained, before the group is created. createCmsContactsGroupFixture turns
// the returned error into t.Fatalf, which ends the test goroutine through
// runtime.Goexit without unwinding the caller, so a deletion the caller would
// defer after the helper returned is never registered on exactly that path;
// t.Cleanup handlers run on the Goexit path too, which is why the cleanup must
// be registered here, between the two creation steps. The function returns an
// error instead of failing the test itself: the failure-path unit test drives
// it against the in-process server with the group creation replaced by a
// controlled error, and a subtest that fails marks its parent test as failed
// too, so the error return keeps the observation of the Goexit-triggering
// step possible without failing the unit test that pins the cleanup.
func provisionCmsContactsGroupFixture(t *testing.T, client *tfclient.AliyunClient, fixture *cmsContactsGroupFixture, email string) error {
	t.Helper()

	contactResponse, err := client.RoaPost("Cms", "2024-03-30", "/contact", nil, nil, map[string]interface{}{
		"name":  fixture.contactName,
		"email": email,
	}, true)
	if err != nil {
		return fmt.Errorf("creating the fixture contact: %w", err)
	}
	fixture.contactId, _ = contactResponse["contactId"].(string)
	if fixture.contactId == "" {
		return fmt.Errorf("creating the fixture contact: the response reports no contactId: %v", contactResponse)
	}

	// The contact exists on the server from here on, so its cleanup is
	// registered now: the group creation below can fail and end the test
	// goroutine through the t.Fatalf in createCmsContactsGroupFixture, and
	// only a cleanup already registered with t.Cleanup still runs on that
	// path.
	t.Cleanup(func() { deleteCmsContactsGroupFixture(t, client, fixture) })

	groupResponse, err := cmsContactsCreateContactGroup(client, fixture.groupName, []string{fixture.contactId})
	if err != nil {
		return fmt.Errorf("creating the fixture contact group: %w", err)
	}
	fixture.groupId, _ = groupResponse["contactGroupId"].(string)
	if fixture.groupId == "" {
		return fmt.Errorf("creating the fixture contact group: the response reports no contactGroupId: %v", groupResponse)
	}
	return nil
}

// cmsContactsCreateContactGroup creates the fixture contact group through the
// raw API. It is a package-level variable so the failure-path unit test can
// replace it with a controlled error — never a real or shared resource — and
// prove the contact created first is still cleaned up when this step fails.
var cmsContactsCreateContactGroup = func(client *tfclient.AliyunClient, groupName string, contactIds []string) (map[string]interface{}, error) {
	return client.RoaPost("Cms", "2024-03-30", "/contactGroup", nil, nil, map[string]interface{}{
		"name":     groupName,
		"contacts": contactIds,
	}, true)
}

// deleteCmsContactsGroupFixture removes the fixture: the group first so the
// contact is no longer referenced, then the contact. Both deletes are batch
// endpoints that take a JSON-encoded id list in the query string. Failures
// are reported with t.Errorf because the function runs from a t.Cleanup
// handler, where t.Fatalf is not allowed.
func deleteCmsContactsGroupFixture(t *testing.T, client *tfclient.AliyunClient, fixture *cmsContactsGroupFixture) {
	t.Helper()

	if fixture.groupId != "" {
		// json.Marshal of []string cannot fail.
		encoded, _ := json.Marshal([]string{fixture.groupId})
		if _, err := client.RoaDelete("Cms", "2024-03-30", "/contactGroups", map[string]*string{
			"contactGroupIds": helper.StringPointer(string(encoded)),
		}, nil, nil, true); err != nil {
			t.Errorf("deleting the fixture contact group %s: %s", fixture.groupId, err)
		}
	}
	if fixture.contactId != "" {
		// json.Marshal of []string cannot fail.
		encoded, _ := json.Marshal([]string{fixture.contactId})
		if _, err := client.RoaDelete("Cms", "2024-03-30", "/contacts", map[string]*string{
			"contactIds": helper.StringPointer(string(encoded)),
		}, nil, nil, true); err != nil {
			t.Errorf("deleting the fixture contact %s: %s", fixture.contactId, err)
		}
	}
}

// testAccCmsContactsGroupFilterConfig builds the data source narrowed by the
// group_id filter only: with no other filter, the step proves the group alone
// selects the returned contacts.
func testAccCmsContactsGroupFilterConfig(groupId string) string {
	return fmt.Sprintf(`
data "alicloud_cms_contacts" "default" {
  group_id = %q
}
`, groupId)
}

// testAccCmsContactsConfig builds a contact plus the data source filtered
// either by the exact name or by a name_regex anchored to that name. The
// filters reference the resource attribute instead of the literal name so the
// data source is read after the contact is applied: with a literal value the
// read happens at plan time, before the contact exists, and the first step of
// the test would see no results.
func testAccCmsContactsConfig(name, email, phone, filter string) string {
	filterBlock := "  name = alicloud_cms_contact.default.name\n"
	if filter == "name_regex" {
		filterBlock = "  name_regex = \"^${alicloud_cms_contact.default.name}$\"\n"
	}
	return testAccCmsContactsFilteredConfig(name, email, phone, filterBlock)
}

// testAccCmsContactsFilteredConfig builds a contact with an optional phone
// channel plus the data source with the given filter block, so each filter
// parameter is exercised against the same known contact.
func testAccCmsContactsFilteredConfig(name, email, phone, filterBlock string) string {
	phoneAttr := ""
	if phone != "" {
		phoneAttr = fmt.Sprintf("  phone = %q\n  phone_code = \"0086\"\n", phone)
	}
	return fmt.Sprintf(`
resource "alicloud_cms_contact" "default" {
  name  = %q
  email = %q
%s}

data "alicloud_cms_contacts" "default" {
%s}
`, name, email, phoneAttr, filterBlock)
}

func testAccCmsContactsEmptyConfig() string {
	return `
data "alicloud_cms_contacts" "default" {
  name_regex = "^tf-testacc-no-such-contact$"
}
`
}

// testAccCmsContactsEmptyIdsConfig builds the data source with an explicitly
// empty ids list and an output_file, so one step covers both contracts: the
// empty ids yield no contacts, and the exported records land in an owner-only
// file.
func testAccCmsContactsEmptyIdsConfig(outputFile string) string {
	return fmt.Sprintf(`
data "alicloud_cms_contacts" "default" {
  ids        = []
  output_file = %q
}
`, outputFile)
}

// checkCmsContactsOutputFilePrivate asserts the exported records land in an
// owner-only file: the records carry contact channels, so the file must not
// be group- or world-readable.
func checkCmsContactsOutputFilePrivate(file string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		info, err := os.Stat(file)
		if err != nil {
			return fmt.Errorf("output_file %s was not written: %w", file, err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			return fmt.Errorf("output_file %s has permission %o, want 600", file, perm)
		}
		return nil
	}
}

// The unit scenarios below drive the contacts data source Read directly
// against a real *connectivity.AliyunClient whose CMS ROA transport is
// pointed at an in-process httptest server (cmsContactsTestClient), following
// the metric-list harness. The server records every request, so the empty ids
// and empty group short-circuits are asserted on whether ListContacts was
// called at all, not only on the empty result.

type cmsContactsHarness struct {
	dataSource datasource.DataSource
	schema     fwschema.Schema
	objType    tftypes.Object
}

// newCmsContactsHarness builds the data source through its public factory and
// injects the real AliyunClient through the normal Framework Configure hook,
// so Meta() returns the test client and Read calls the genuine ROA transport.
func newCmsContactsHarness(t *testing.T, client *tfclient.AliyunClient) *cmsContactsHarness {
	t.Helper()
	ctx := context.Background()
	ds := cloudmonitorservice.NewContactsDataSource()
	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement datasource.DataSourceWithConfigure", ds)
	}
	var configureResp datasource.ConfigureResponse
	configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}
	var schemaResp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return &cmsContactsHarness{dataSource: ds, schema: schemaResp.Schema, objType: objType}
}

func (h *cmsContactsHarness) read(t *testing.T, overrides map[string]tftypes.Value) *datasource.ReadResponse {
	t.Helper()
	configValue := h.configValue(overrides)
	req := datasource.ReadRequest{Config: tfsdk.Config{Schema: h.schema, Raw: configValue}}
	// State holds the computed output; it starts empty (every attribute null)
	// and Read fills it. The Config above carries the input, so the two never
	// alias the same value.
	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: h.schema, Raw: tftypes.NewValue(h.objType, nil)}}
	h.dataSource.Read(context.Background(), req, resp)
	return resp
}

// configValue fills every attribute with a typed null and applies the
// overrides, which is what Terraform hands a data source for unset arguments.
func (h *cmsContactsHarness) configValue(overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(h.objType.AttributeTypes))
	for name, typ := range h.objType.AttributeTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return tftypes.NewValue(h.objType, values)
}

// cmsContactsStateListCount reads the length of a list attribute of the read
// state, so a scenario can assert the result stayed empty.
func cmsContactsStateListCount(t *testing.T, state tfsdk.State, name string) int {
	t.Helper()
	var list types.List
	if diags := state.GetAttribute(context.Background(), path.Root(name), &list); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if list.IsNull() || list.IsUnknown() {
		return 0
	}
	return len(list.Elements())
}

// cmsContactsStringListValue builds a tftypes list of strings for a config
// override, so a scenario can configure ids with the exact order and
// duplicates the data source consistency contract preserves.
func cmsContactsStringListValue(values ...string) tftypes.Value {
	elements := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, tftypes.NewValue(tftypes.String, value))
	}
	return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elements)
}

// cmsContactsStateStringList reads a list-of-strings attribute from the read
// state in order, so a scenario can assert the configured ids are preserved
// verbatim: order, duplicates and ids that matched no contact included.
func cmsContactsStateStringList(t *testing.T, state tfsdk.State, name string) []string {
	t.Helper()
	var list types.List
	if diags := state.GetAttribute(context.Background(), path.Root(name), &list); diags.HasError() {
		t.Fatalf("reading state attribute %q: %v", name, diags)
	}
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	values := make([]string, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		value, ok := element.(types.String)
		if !ok {
			t.Fatalf("state attribute %q holds element %T, want types.String", name, element)
		}
		values = append(values, value.ValueString())
	}
	return values
}

// TestUnitCmsContactsReadEmptyIdsSkipsListing pins the empty-ids
// short-circuit: an explicitly empty ids list can only produce an empty
// result, so the read must not page ListContacts at all.
func TestUnitCmsContactsReadEmptyIdsSkipsListing(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		t.Errorf("unexpected request to %s: an empty ids list must not trigger a listing", path)
		return map[string]interface{}{}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"ids": cmsContactsStringListValue(),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	if count := cmsContactsStateListCount(t, resp.State, "ids"); count != 0 {
		t.Fatalf("ids has %d entries, want 0", count)
	}
	var ids types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("ids"), &ids); diags.HasError() {
		t.Fatalf("reading state attribute ids: %v", diags)
	}
	if ids.IsNull() {
		t.Fatalf("state ids is null for an explicitly configured empty list, want an empty list")
	}
	if count := cmsContactsStateListCount(t, resp.State, "contacts"); count != 0 {
		t.Fatalf("contacts has %d entries, want 0", count)
	}
	if count := log.countSuffix("/contact"); count != 0 {
		t.Fatalf("ListContacts was called %d times for an empty ids list, want 0", count)
	}
}

// TestUnitCmsContactsReadPreservesConfiguredIds pins the data source
// consistency contract: a configured ids list is preserved verbatim in the
// returned state (including a missing id and duplicates, in configured
// order), while the contacts list carries only the intersection of the
// configured ids and the listing result.
func TestUnitCmsContactsReadPreservesConfiguredIds(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{"contactId": "contact-exists", "name": "exists"},
			map[string]interface{}{"contactId": "contact-unlisted", "name": "unlisted"},
		}}
	})
	harness := newCmsContactsHarness(t, client)
	configured := []string{"contact-missing", "contact-exists", "contact-missing"}
	resp := harness.read(t, map[string]tftypes.Value{
		"ids": cmsContactsStringListValue(configured...),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	ids := cmsContactsStateStringList(t, resp.State, "ids")
	if len(ids) != len(configured) {
		t.Fatalf("state ids = %v, want the configured list %v verbatim", ids, configured)
	}
	for i, want := range configured {
		if ids[i] != want {
			t.Fatalf("state ids[%d] = %q, want the configured value %q (state ids = %v)", i, ids[i], want, ids)
		}
	}
	if count := cmsContactsStateListCount(t, resp.State, "contacts"); count != 1 {
		t.Fatalf("contacts has %d entries, want the intersection size 1", count)
	}
	if got := log.firstQueryValue("/contact", "contactIds"); got != fmt.Sprintf("[%q,%q,%q]", configured[0], configured[1], configured[2]) {
		t.Fatalf("ListContacts was sent contactIds=%s, want the configured ids %v", got, configured)
	}
}

// TestUnitCmsContactsReadPreservesConfiguredIdsOrder pins the ordering part
// of the contract when the server returns the matched contacts in a different
// order than configured: state ids keeps the configured order, while the
// contacts list reports the intersection in server order.
func TestUnitCmsContactsReadPreservesConfiguredIdsOrder(t *testing.T) {
	client, _ := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{"contactId": "contact-a", "name": "a"},
			map[string]interface{}{"contactId": "contact-b", "name": "b"},
		}}
	})
	harness := newCmsContactsHarness(t, client)
	configured := []string{"contact-b", "contact-a"}
	resp := harness.read(t, map[string]tftypes.Value{
		"ids": cmsContactsStringListValue(configured...),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	ids := cmsContactsStateStringList(t, resp.State, "ids")
	if len(ids) != len(configured) || ids[0] != "contact-b" || ids[1] != "contact-a" {
		t.Fatalf("state ids = %v, want the configured order %v", ids, configured)
	}
	var contacts types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("contacts"), &contacts); diags.HasError() {
		t.Fatalf("reading state attribute contacts: %v", diags)
	}
	if len(contacts.Elements()) != 2 {
		t.Fatalf("contacts has %d entries, want 2", len(contacts.Elements()))
	}
	for i, want := range []string{"contact-a", "contact-b"} {
		element, ok := contacts.Elements()[i].(types.Object)
		if !ok {
			t.Fatalf("contacts[%d] is %T, want types.Object", i, contacts.Elements()[i])
		}
		if id, ok := element.Attributes()["contact_id"].(types.String); !ok || id.ValueString() != want {
			t.Fatalf("contacts[%d].contact_id = %v, want %q", i, element.Attributes()["contact_id"], want)
		}
	}
}

// TestUnitCmsContactsReadPreservesConfiguredIdsWhenOtherFilterExcludes pins
// the configured ids against the other local filters: a filter that excludes
// the only configured contact narrows contacts to empty, but state ids keeps
// the configured list instead of shrinking with the intersection.
func TestUnitCmsContactsReadPreservesConfiguredIdsWhenOtherFilterExcludes(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{"contactId": "contact-001", "name": "ops-oncall"},
		}}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"ids":  cmsContactsStringListValue("contact-001"),
		"name": tftypes.NewValue(tftypes.String, "no-such-name"),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	ids := cmsContactsStateStringList(t, resp.State, "ids")
	if len(ids) != 1 || ids[0] != "contact-001" {
		t.Fatalf("state ids = %v, want the configured list [contact-001] even though the name filter excluded it", ids)
	}
	if count := cmsContactsStateListCount(t, resp.State, "contacts"); count != 0 {
		t.Fatalf("contacts has %d entries, want 0 after the name filter excluded the contact", count)
	}
	if got := log.firstQueryValue("/contact", "name"); got != "no-such-name" {
		t.Fatalf("ListContacts was sent name=%q, want no-such-name", got)
	}
}

// TestUnitCmsContactsReadPreservesConfiguredIdsWithUnmatchedGroup pins the
// configured ids against a group_id that matches no group: the listing is
// skipped and contacts is empty, but state ids keeps the configured list
// instead of collapsing to an empty list.
func TestUnitCmsContactsReadPreservesConfiguredIdsWithUnmatchedGroup(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if strings.HasSuffix(path, "/contactGroups") {
			return map[string]interface{}{"contactGroups": []interface{}{}}
		}
		t.Errorf("unexpected request to %s: an unmatched group_id must not trigger a listing", path)
		return map[string]interface{}{}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"ids":      cmsContactsStringListValue("contact-001"),
		"group_id": tftypes.NewValue(tftypes.String, "group-missing"),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	ids := cmsContactsStateStringList(t, resp.State, "ids")
	if len(ids) != 1 || ids[0] != "contact-001" {
		t.Fatalf("state ids = %v, want the configured list [contact-001] for an unmatched group", ids)
	}
	if count := cmsContactsStateListCount(t, resp.State, "contacts"); count != 0 {
		t.Fatalf("contacts has %d entries, want 0 for an unmatched group", count)
	}
	if count := log.countSuffix("/contact"); count != 0 {
		t.Fatalf("ListContacts was called %d times for an unmatched group, want 0", count)
	}
}

// TestUnitCmsContactsReadComputesIdsWhenNotConfigured is the other half of
// the contract: when ids is omitted, the computed output lists the matched
// contact ids in listing order.
func TestUnitCmsContactsReadComputesIdsWhenNotConfigured(t *testing.T) {
	client, _ := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{"contactId": "contact-a", "name": "ops-a"},
			map[string]interface{}{"contactId": "contact-b", "name": "ops-b"},
		}}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"name": tftypes.NewValue(tftypes.String, "ops"),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	ids := cmsContactsStateStringList(t, resp.State, "ids")
	if len(ids) != 2 || ids[0] != "contact-a" || ids[1] != "contact-b" {
		t.Fatalf("state ids = %v, want the computed matched id list [contact-a contact-b]", ids)
	}
}

// TestUnitCmsContactsReadEmptyGroupSkipsListing pins the resolved-group
// short-circuit: a group that owns no members can only intersect to an empty
// result, so the read must not page ListContacts at all.
func TestUnitCmsContactsReadEmptyGroupSkipsListing(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if strings.HasSuffix(path, "/contactGroups") {
			return map[string]interface{}{"contactGroups": []interface{}{
				map[string]interface{}{
					"contactGroupId": "group-empty",
					"name":           "empty",
					"contactIds":     []interface{}{},
				},
			}}
		}
		t.Errorf("unexpected request to %s: a resolved group with no members must not trigger a listing", path)
		return map[string]interface{}{}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"group_id": tftypes.NewValue(tftypes.String, "group-empty"),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	if count := cmsContactsStateListCount(t, resp.State, "ids"); count != 0 {
		t.Fatalf("ids has %d entries, want 0", count)
	}
	if count := cmsContactsStateListCount(t, resp.State, "contacts"); count != 0 {
		t.Fatalf("contacts has %d entries, want 0", count)
	}
	if count := log.countSuffix("/contact"); count != 0 {
		t.Fatalf("ListContacts was called %d times for a group with no members, want 0", count)
	}
}

// TestUnitCmsContactsReadUngroupedSendsQueryAndFiltersLocally pins the
// query_ungrouped_contacts contract on the wire and on the result: the read
// must send queryUngroupedContacts=true, and a server that ignores the
// parameter and answers with grouped contacts cannot leak them into the
// result because the local guard keeps only the entries with an empty group
// list.
func TestUnitCmsContactsReadUngroupedSendsQueryAndFiltersLocally(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		// The server ignores queryUngroupedContacts and returns one grouped and
		// one ungrouped contact: the local guard must drop the grouped entry.
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{
				"contactId": "contact-grouped",
				"name":      "grouped",
				"groupList": []interface{}{"oncall"},
			},
			map[string]interface{}{
				"contactId": "contact-ungrouped",
				"name":      "ungrouped",
			},
		}}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"query_ungrouped_contacts": tftypes.NewValue(tftypes.Bool, true),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	if count := cmsContactsStateListCount(t, resp.State, "contacts"); count != 1 {
		t.Fatalf("contacts has %d entries, want 1", count)
	}
	var contacts types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("contacts"), &contacts); diags.HasError() {
		t.Fatalf("reading state attribute contacts: %v", diags)
	}
	// The object model is unexported, so the returned entry is inspected
	// through its raw attribute map instead of a typed model.
	element, ok := contacts.Elements()[0].(types.Object)
	if !ok {
		t.Fatalf("the first contacts entry is %T, want types.Object", contacts.Elements()[0])
	}
	if id, ok := element.Attributes()["contact_id"].(types.String); !ok || id.ValueString() != "contact-ungrouped" {
		t.Fatalf("the returned contact is %v, want contact-ungrouped", element.Attributes()["contact_id"])
	}
	if value := log.firstQueryValue("/contact", "queryUngroupedContacts"); value != "true" {
		t.Fatalf("ListContacts was sent queryUngroupedContacts=%q, want true", value)
	}
}

// TestUnitCmsContactsReadUngroupedAppliesNameLocally pins the server quirk the
// ungrouped filter exposes in the real endpoint: ListContacts ignores the name
// filter once queryUngroupedContacts is sent and answers with every ungrouped
// contact. The read must still send the name on the wire and re-apply it
// locally, so only the entry that matches survives instead of the whole
// ungrouped collection.
func TestUnitCmsContactsReadUngroupedAppliesNameLocally(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		// The server drops the name parameter and returns one matching and one
		// unrelated ungrouped contact: the local name guard must keep only the
		// matching entry.
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{"contactId": "contact-queried", "name": "queried"},
			map[string]interface{}{"contactId": "contact-other", "name": "other"},
		}}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"name":                     tftypes.NewValue(tftypes.String, "queried"),
		"query_ungrouped_contacts": tftypes.NewValue(tftypes.Bool, true),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	if count := cmsContactsStateListCount(t, resp.State, "contacts"); count != 1 {
		t.Fatalf("contacts has %d entries, want 1", count)
	}
	var contacts types.List
	if diags := resp.State.GetAttribute(context.Background(), path.Root("contacts"), &contacts); diags.HasError() {
		t.Fatalf("reading state attribute contacts: %v", diags)
	}
	element, ok := contacts.Elements()[0].(types.Object)
	if !ok {
		t.Fatalf("the first contacts entry is %T, want types.Object", contacts.Elements()[0])
	}
	if id, ok := element.Attributes()["contact_id"].(types.String); !ok || id.ValueString() != "contact-queried" {
		t.Fatalf("the returned contact is %v, want contact-queried", element.Attributes()["contact_id"])
	}
	if value := log.firstQueryValue("/contact", "name"); value != "queried" {
		t.Fatalf("ListContacts was sent name=%q, want queried", value)
	}
	if value := log.firstQueryValue("/contact", "queryUngroupedContacts"); value != "true" {
		t.Fatalf("ListContacts was sent queryUngroupedContacts=%q, want true", value)
	}
}

// TestUnitCmsContactsReadRejectsUngroupedWithGroupId pins the conflict
// diagnostic: query_ungrouped_contacts and group_id select disjoint sets of
// contacts, so combining them fails before any request is sent.
func TestUnitCmsContactsReadRejectsUngroupedWithGroupId(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		t.Errorf("unexpected request to %s: conflicting filters must not call the API", path)
		return map[string]interface{}{}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"group_id":                 tftypes.NewValue(tftypes.String, "group-001"),
		"query_ungrouped_contacts": tftypes.NewValue(tftypes.Bool, true),
	})
	if !resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source succeeded, want the conflicting-filters diagnostic")
	}
	if count := log.countSuffix("/contact"); count != 0 {
		t.Fatalf("ListContacts was called %d times for conflicting filters, want 0", count)
	}
}

// TestUnitCmsContactsReadListsWhenNotShortCircuited is the positive control
// for the two skip scenarios: with a plain name filter the listing runs and
// the contact is returned, so the skips above prove the short-circuits rather
// than a harness that never calls the API.
func TestUnitCmsContactsReadListsWhenNotShortCircuited(t *testing.T) {
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		if !strings.HasSuffix(path, "/contact") {
			t.Errorf("unexpected request to %s", path)
			return map[string]interface{}{}
		}
		return map[string]interface{}{"contacts": []interface{}{
			map[string]interface{}{
				"contactId": "contact-001",
				"name":      "ops-oncall",
				"email":     "oncall@example.com",
			},
		}}
	})
	harness := newCmsContactsHarness(t, client)
	resp := harness.read(t, map[string]tftypes.Value{
		"name": tftypes.NewValue(tftypes.String, "ops-oncall"),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}
	if count := cmsContactsStateListCount(t, resp.State, "contacts"); count != 1 {
		t.Fatalf("contacts has %d entries, want 1", count)
	}
	if count := cmsContactsStateListCount(t, resp.State, "ids"); count != 1 {
		t.Fatalf("ids has %d entries, want 1", count)
	}
	if count := log.countSuffix("/contact"); count != 1 {
		t.Fatalf("ListContacts was called %d times for a name-filtered read, want 1", count)
	}
}

// TestUnitCmsContactsGroupFixtureCleansContactOnGroupFailure pins the failure
// path of the group fixture: the contact is created first and the group
// second, so a group-creation failure is exactly the path where a cleanup
// registered too late would leak the contact. The group creation is replaced
// with a controlled error — no real or shared resource is involved — and the
// in-process server must see the contact delete reach the wire with the id of
// the contact the fixture just created, proving the t.Cleanup the helper
// registers right after the contact id is what removes the contact. The wire
// assertions run from a cleanup registered before the helper registers the
// delete: cleanups run in LIFO order, so the assertions observe the wire
// after the delete has been sent; t.Errorf is used because t.Fatalf is not
// allowed in a cleanup handler.
func TestUnitCmsContactsGroupFixtureCleansContactOnGroupFailure(t *testing.T) {
	contactId := "contact-fixture-group-failure"
	client, log := cmsContactsTestClient(t, func(path string, index int) map[string]interface{} {
		// The contact creation answers with the known id; the delete answers
		// with an empty object. The group creation never reaches the wire: the
		// injected creator below fails before the transport.
		if strings.HasSuffix(path, "/contact") {
			return map[string]interface{}{"contactId": contactId}
		}
		return map[string]interface{}{}
	})

	original := cmsContactsCreateContactGroup
	cmsContactsCreateContactGroup = func(*tfclient.AliyunClient, string, []string) (map[string]interface{}, error) {
		return nil, fmt.Errorf("injected contact group creation failure")
	}
	t.Cleanup(func() { cmsContactsCreateContactGroup = original })

	fixture := &cmsContactsGroupFixture{
		groupName:   "tf-testaccCmsContactsGrpUnit",
		contactName: "tf-testaccCmsContactsGrpCUnit",
	}

	// Registered before provisionCmsContactsGroupFixture registers the contact
	// delete, so this runs after the delete: cleanups run in LIFO order.
	t.Cleanup(func() {
		if count := log.countSuffix("/contactGroup"); count != 0 {
			t.Errorf("the contact group creation was sent to the server %d times, want the failure to be injected before the wire", count)
		}
		if count := log.countSuffix("/contacts"); count != 1 {
			t.Errorf("the fixture contact was deleted %d times, want exactly the one cleanup delete", count)
		}
		if ids := log.firstQueryValue("/contacts", "contactIds"); ids != fmt.Sprintf("[%q]", contactId) {
			t.Errorf("the contact delete carried contactIds %s, want the created contact %q", ids, contactId)
		}
	})

	if err := provisionCmsContactsGroupFixture(t, client, fixture, "tf-testacc-cms-contacts-grp-unit@example.com"); err == nil {
		t.Fatalf("the fixture provisioning succeeded, want a failure at the contact group creation step")
	}
}
