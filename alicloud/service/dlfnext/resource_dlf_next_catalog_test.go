package dlfnext_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/dlfnext"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const testAccDlfNextCatalogRegion = "cn-hangzhou"

func TestAccAliCloudDlfNextCatalog_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_dlf_next_catalog.default"
	catalogName := fmt.Sprintf("tf-testAccDlfCatalogBasic%d", tfacctest.RandIntRange(1000, 9999))

	t.Cleanup(func() { testAccDlfNextCatalogBestEffortCleanup(t, catalogName) })

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextCatalogDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDlfNextCatalogMinimalConfig(catalogName),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "id", catalogName),
					resource.TestCheckResourceAttr(resourceId, "name", catalogName),
					resource.TestCheckResourceAttr(resourceId, "type", "PAIMON"),
					resource.TestCheckResourceAttr(resourceId, "status", "RUNNING"),
					testAccAlicloudDlfNextCatalogCatalogId(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "is_shared", "false"),
					resource.TestCheckNoResourceAttr(resourceId, "options.%"),
					resource.TestCheckResourceAttrSet(resourceId, "remote_options.dlf.trashed-file-retained-days"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
			},
			{
				Config:      testAccDlfNextCatalogDuplicateConfig(catalogName),
				ExpectError: regexp.MustCompile("a DlfNext Catalog with this name already exists; run `terraform import\\s+alicloud_dlf_next_catalog\\.<name> <name>`"),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "id", catalogName),
				),
			},
			{
				Config: testAccDlfNextCatalogCompleteConfig(catalogName, map[string]string{"comment": "c1", "description": "d1"}),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "options.comment", "c1"),
					resource.TestCheckResourceAttr(resourceId, "options.description", "d1"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, "comment", "c1"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, "description", "d1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
			},
			{
				Config: testAccDlfNextCatalogCompleteConfig(catalogName, map[string]string{}),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "options.%", "0"),
					testAccAlicloudDlfNextCatalogRemoteOptionAbsent(resourceId, "comment"),
					testAccAlicloudDlfNextCatalogRemoteOptionAbsent(resourceId, "description"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
			},
			{
				Config: testAccDlfNextCatalogMinimalConfig(catalogName),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "type", "PAIMON"),
					resource.TestCheckResourceAttr(resourceId, "is_shared", "false"),
					resource.TestCheckNoResourceAttr(resourceId, "options.%"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
			},
		},
	})
}

func TestAccAliCloudDlfNextCatalog_complete(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_dlf_next_catalog.default"
	catalogName := fmt.Sprintf("tf-testAccDlfCatalog%d", tfacctest.RandIntRange(1000, 9999))

	t.Cleanup(func() { testAccDlfNextCatalogBestEffortCleanup(t, catalogName) })

	const serverDefault1 = "dlf.trashed-file-retained-days"
	const serverDefault2 = "storage.data.redundancy.type"

	// Complete configuration -> data source (basic, ids, regex) -> options
	// update -> clear -> import -> re-adopt.
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextCatalogDestroy,
		Steps: []resource.TestStep{
			{
				// A valid share_id is issued only by DLF's external sharing workflow;
				// this test cannot manufacture one without modifying out-of-scope
				// sharing state. Unit coverage exercises shareId request/read mapping.
				Config: testAccDlfNextCatalogCompleteConfig(catalogName, map[string]string{
					"comment":     "c1",
					"description": "d1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "id", catalogName),
					resource.TestCheckResourceAttr(resourceId, "name", catalogName),
					resource.TestCheckResourceAttr(resourceId, "type", "PAIMON"),
					// owner/created_by track the account that runs Terraform, so
					// only their presence can be asserted, not their values.
					resource.TestCheckResourceAttrSet(resourceId, "owner"),
					resource.TestCheckResourceAttr(resourceId, "status", "RUNNING"),
					resource.TestCheckResourceAttr(resourceId, "is_shared", "false"),
					resource.TestCheckResourceAttr(resourceId, "options.comment", "c1"),
					resource.TestCheckResourceAttr(resourceId, "options.description", "d1"),
					resource.TestCheckResourceAttrSet(resourceId, "remote_options.dlf.trashed-file-retained-days"),
					resource.TestCheckResourceAttrSet(resourceId, "remote_options.storage.data.redundancy.type"),
					testAccAlicloudDlfNextCatalogCatalogId(resourceId, &v),
					resource.TestCheckResourceAttrSet(resourceId, "created_at"),
					resource.TestCheckResourceAttrSet(resourceId, "created_by"),
					resource.TestCheckResourceAttrSet(resourceId, "updated_at"),
					resource.TestCheckResourceAttrSet(resourceId, "updated_by"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, "comment", "c1"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, "description", "d1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
				ImportStatePersist:      false,
			},
			{
				// ImportStatePersist=false keeps the original applied state, so the
				// imported null options do not participate in this no-op plan.
				// Omitting type and is_shared/share_id must not plan any change:
				// the computed values keep their state.
				Config:             testAccDlfNextCatalogConfig(catalogName, map[string]string{"comment": "c1", "description": "d1"}, false, false),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "type", "PAIMON"),
					resource.TestCheckResourceAttr(resourceId, "is_shared", "false"),
				),
			},
			{
				// Data source basic: pattern bound to the resource plus output_file.
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{
					"comment":     "c1",
					"description": "d1",
				}, "  catalog_name_pattern = alicloud_dlf_next_catalog.default.name\n  output_file = \"/tmp/dlf-next-catalogs.json\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.0.name", catalogName),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.0.type", "PAIMON"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.0.id", catalogName),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.0.status", "RUNNING"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.0.is_shared", "false"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.0.share_id", ""),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.0.options.comment", "c1"),
					resource.TestCheckResourceAttrSet("data.alicloud_dlf_next_catalogs.default", "catalogs.0.owner"),
					resource.TestCheckResourceAttrSet("data.alicloud_dlf_next_catalogs.default", "catalogs.0.created_at"),
					resource.TestCheckResourceAttrSet("data.alicloud_dlf_next_catalogs.default", "catalogs.0.created_by"),
					resource.TestCheckResourceAttrSet("data.alicloud_dlf_next_catalogs.default", "catalogs.0.updated_at"),
					resource.TestCheckResourceAttrSet("data.alicloud_dlf_next_catalogs.default", "catalogs.0.updated_by"),
					resource.TestCheckResourceAttrPair(resourceId, "catalog_id", "data.alicloud_dlf_next_catalogs.default", "catalogs.0.catalog_id"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "ids.0", catalogName),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "names.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "names.0", catalogName),
					testAccDlfNextCatalogsOutputFileContents("/tmp/dlf-next-catalogs.json", catalogName),
				),
			},
			{
				// ids filter WITHOUT the server-side pattern, so the filter is
				// proven independently of catalogNamePattern.
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{
					"comment":     "c1",
					"description": "d1",
				}, fmt.Sprintf("  ids = [\"%s\"]", catalogName)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.0.name", catalogName),
				),
			},
			{
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{
					"comment":     "c1",
					"description": "d1",
				}, fmt.Sprintf("  name_regex = \"^%s$\"", catalogName)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.#", "1"),
				),
			},
			{
				Config: testAccDlfNextCatalogWithDataSource(catalogName, map[string]string{
					"comment":     "c1",
					"description": "d1",
				}, "  name_regex = \"^no-such-dlf-catalog-.*$\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_dlf_next_catalogs.default", "catalogs.#", "0"),
				),
			},
			{
				// Options update: remove description via AlterCatalog removals.
				Config: testAccDlfNextCatalogCompleteConfig(catalogName, map[string]string{
					"comment": "c2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "options.comment", "c2"),
					testAccAlicloudDlfNextCatalogRemoteOptionAbsent(resourceId, "description"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, serverDefault1, ""),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, serverDefault2, ""),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
			},
			{
				// Options clear (two-state).
				Config: testAccDlfNextCatalogCompleteConfig(catalogName, map[string]string{}),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "options.%", "0"),
					testAccAlicloudDlfNextCatalogRemoteOptionAbsent(resourceId, "comment"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, serverDefault1, ""),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, serverDefault2, ""),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
			},
			{
				// Omitting everything after the clear step must be a no-op for the
				// computed create attributes and must not re-adopt any option:
				// options is null (not {}) and type keeps its state value.
				Config: testAccDlfNextCatalogMinimalConfig(catalogName),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "type", "PAIMON"),
					resource.TestCheckResourceAttr(resourceId, "is_shared", "false"),
					resource.TestCheckNoResourceAttr(resourceId, "options.%"),
					testAccAlicloudDlfNextCatalogRemoteOptionAbsent(resourceId, "comment"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
			},
			{
				Config: testAccDlfNextCatalogCompleteConfig(catalogName, map[string]string{"comment": "adopted"}),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "options.comment", "adopted"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, "comment", "adopted"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options"},
			},
		},
	})
}

func TestAccAliCloudDlfNextCatalog_optionRemovalRejected(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_dlf_next_catalog.default"
	catalogName := fmt.Sprintf("tf-testAccDlfCatalogTimeout%d", tfacctest.RandIntRange(1000, 9999))
	const retainedOption = "dlf.discovery-query-results-retained-days"
	initialTimeouts := `
  timeouts {
    create = "10m"
    read   = "2m"
    update = "10m"
    delete = "10m"
  }`
	updatedTimeouts := `
  timeouts {
    create = "11m"
    read   = "3m"
    update = "11m"
    delete = "11m"
  }`

	t.Cleanup(func() { testAccDlfNextCatalogBestEffortCleanup(t, catalogName) })

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAlicloudDlfNextCatalogDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccDlfNextCatalogConfigWithTimeouts(catalogName, map[string]string{
					"comment":      "c1",
					retainedOption: "7",
				}, true, true, initialTimeouts),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "options.comment", "c1"),
					resource.TestCheckResourceAttr(resourceId, "options."+retainedOption, "7"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "10m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.read", "2m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.update", "10m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.delete", "10m"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options", "timeouts"},
			},
			{
				Config: testAccDlfNextCatalogConfigWithTimeouts(catalogName, map[string]string{
					"comment": "c2",
				}, true, true, initialTimeouts),
				ExpectError: regexp.MustCompile(`(?s)removal.*dlf\.discovery-query-results-retained-days.*still present`),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "options.comment", "c2"),
					resource.TestCheckResourceAttr(resourceId, "options."+retainedOption, "7"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, "comment", "c2"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, retainedOption, "7"),
				),
			},
			{
				Config: testAccDlfNextCatalogConfigWithTimeouts(catalogName, map[string]string{
					"comment":      "c2",
					retainedOption: "7",
				}, true, true, initialTimeouts),
				Check: resource.ComposeTestCheckFunc(
					testAccAlicloudDlfNextCatalogExists(resourceId, &v),
					resource.TestCheckResourceAttr(resourceId, "options.comment", "c2"),
					resource.TestCheckResourceAttr(resourceId, "options."+retainedOption, "7"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options", "timeouts"},
			},
			{
				Config: testAccDlfNextCatalogConfigWithTimeouts(catalogName, map[string]string{
					"comment":      "c2",
					retainedOption: "7",
				}, true, true, updatedTimeouts),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "11m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.read", "3m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.update", "11m"),
					resource.TestCheckResourceAttr(resourceId, "timeouts.delete", "11m"),
					testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, "comment", "c2"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"options", "timeouts"},
			},
		},
	})
}

func TestUnitDlfNextCatalogShareIdValidation(t *testing.T) {
	schemaResp := fwresource.SchemaResponse{}
	dlfnext.NewCatalogResource().Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	attribute, ok := schemaResp.Schema.Attributes["share_id"].(schema.StringAttribute)
	if !ok {
		t.Fatal("share_id must be a string attribute")
	}
	if len(attribute.Validators) == 0 {
		t.Fatal("share_id must reject an explicitly configured empty string")
	}

	for _, tc := range []struct {
		name      string
		value     types.String
		wantError bool
	}{
		{name: "omitted", value: types.StringNull()},
		{name: "unknown computed value", value: types.StringUnknown()},
		{name: "explicit empty", value: types.StringValue(""), wantError: true},
		{name: "non-empty", value: types.StringValue("share-1")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hasError := false
			for _, attributeValidator := range attribute.Validators {
				validatorResp := validator.StringResponse{}
				attributeValidator.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root("share_id"),
					ConfigValue: tc.value,
				}, &validatorResp)
				hasError = hasError || validatorResp.Diagnostics.HasError()
			}
			if hasError != tc.wantError {
				t.Fatalf("share_id validation error = %v, want %v", hasError, tc.wantError)
			}
		})
	}
}

// TestAccAliCloudDlfNextCatalog_invalidTypeRejected is a plan-only check that an
// undocumented type is rejected by the schema validator before any API call.
func TestAccAliCloudDlfNextCatalog_invalidTypeRejected(t *testing.T) {
	catalogName := fmt.Sprintf("tf-testAccDlfCatalogType%d", tfacctest.RandIntRange(1000, 9999))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "alicloud" {
  region = %q
}
resource "alicloud_dlf_next_catalog" "default" {
  name = %q
  type = "DELTA"
}`, testAccDlfNextCatalogRegion, catalogName),
				ExpectError: regexp.MustCompile(`must be one of`),
			},
		},
	})
}

func testAccAlicloudDlfNextCatalogExists(resourceId string, v *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("Not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("No DlfNext Catalog ID is set")
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := dlfnext.NewService(client).DescribeCatalog(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("Error describing DlfNext Catalog: %s", err)
		}
		*v = object
		return nil
	}
}

func testAccAlicloudDlfNextCatalogCatalogId(resourceId string, v *map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("Not found: %s", resourceId)
		}
		if v == nil || *v == nil {
			return fmt.Errorf("DlfNext Catalog API object was not captured")
		}
		apiID, _ := (*v)["id"].(string)
		if apiID == "" {
			return fmt.Errorf("DlfNext Catalog API id is empty: %v", *v)
		}
		if apiID == rs.Primary.ID {
			return fmt.Errorf("catalog_id must be the API catalog ID, not the catalog name %q", apiID)
		}
		if !strings.HasPrefix(apiID, "clg-") {
			return fmt.Errorf("catalog_id %q does not have the documented clg- prefix", apiID)
		}
		if got := rs.Primary.Attributes["catalog_id"]; got != apiID {
			return fmt.Errorf("catalog_id = %q, want API catalog ID %q", got, apiID)
		}
		return nil
	}
}

func testAccCheckAlicloudDlfNextCatalogDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	return testAccCheckAlicloudDlfNextCatalogDestroyWithDescribe(s, dlfnext.NewService(client).DescribeCatalog)
}

func testAccCheckAlicloudDlfNextCatalogDestroyWithDescribe(s *terraform.State, describe func(context.Context, string) (map[string]interface{}, error)) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_dlf_next_catalog" {
			continue
		}
		_, err := describe(context.Background(), rs.Primary.ID)
		if err != nil {
			if dlfnext.IsCatalogNotFoundError(err) {
				continue
			}
			return fmt.Errorf("Error checking DlfNext Catalog destroy: %s", err)
		}
		return fmt.Errorf("DlfNext Catalog still exists: %s", rs.Primary.ID)
	}
	return nil
}

func testAccDlfNextCatalogBestEffortCleanup(t *testing.T, catalogName string) {
	meta := acctest.Provider.Meta()
	if meta == nil {
		return
	}
	client := meta.(*connectivity.AliyunClient)
	service := dlfnext.NewService(client)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	action := fmt.Sprintf("/dlf/v1/catalogs/%s", catalogName)
	query := make(map[string]*string)
	drop := func() error {
		_, err := client.RoaDelete("DlfNext", "2025-03-10", action, query, nil, nil, false)
		return err
	}
	testAccDlfNextCatalogBestEffortCleanupWith(t, ctx, catalogName, service.DescribeCatalog, drop, service.WaitForCatalogGone)
}

func testAccDlfNextCatalogBestEffortCleanupWith(
	t *testing.T,
	ctx context.Context,
	catalogName string,
	describe func(context.Context, string) (map[string]interface{}, error),
	drop func() error,
	waitForGone func(context.Context, string, time.Time) error,
) {
	if _, err := describe(ctx, catalogName); err != nil {
		if dlfnext.IsCatalogNotFoundError(err) {
			return
		}
		t.Logf("cleanup: GetCatalog %s failed (will still attempt Drop): %s", catalogName, err)
	}

	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		err := drop()
		if err == nil {
			break
		}
		if dlfnext.IsCatalogNotFoundError(err) {
			return
		}
		if dlfnext.IsCatalogBackendCapacityError(err) {
			t.Logf("cleanup: DropCatalog %s hit backend capacity limit (not retried): %s", catalogName, err)
			break
		}
		if strings.Contains(err.Error(), "is being created") || helper.NeedRetry(err) {
			timer := time.NewTimer(3 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			continue
		}
		t.Logf("cleanup: DropCatalog %s failed: %s", catalogName, err)
		break
	}

	if err := waitForGone(ctx, catalogName, time.Now().Add(2*time.Minute)); err != nil {
		t.Logf("cleanup: WaitForGone %s failed (catalog may still be reaping): %s", catalogName, err)
	}
}

func TestUnitDlfNextCatalogCleanupRejectsNotFoundAuthorizationError(t *testing.T) {
	authorizationErr := errs.WrapErrorf(&tea.SDKError{
		StatusCode: tea.Int(403),
		Code:       tea.String("APINotAuthorize"),
		Message:    tea.String("NotFound: access denied"),
	}, errs.DefaultErrorMsg, "catalog", "/dlf/v1/catalogs/catalog", errs.AlibabaCloudSdkGoERROR)
	if !errs.NotFoundError(authorizationErr) {
		t.Fatal("fixture must reproduce the broad NotFound classifier")
	}
	if dlfnext.IsCatalogNotFoundError(authorizationErr) {
		t.Fatal("DLF absence classifier must reject authorization errors containing NotFound text")
	}

	state := &terraform.State{Modules: []*terraform.ModuleState{{
		Path: []string{},
		Resources: map[string]*terraform.ResourceState{
			"alicloud_dlf_next_catalog.default": {
				Type:    "alicloud_dlf_next_catalog",
				Primary: &terraform.InstanceState{ID: "catalog"},
			},
		},
	}}}
	err := testAccCheckAlicloudDlfNextCatalogDestroyWithDescribe(state, func(context.Context, string) (map[string]interface{}, error) {
		return nil, authorizationErr
	})
	if err == nil || !strings.Contains(err.Error(), "Error checking DlfNext Catalog destroy") {
		t.Fatalf("CheckDestroy must propagate non-absence authorization errors, err=%v", err)
	}

	dropCalls := 0
	waitCalls := 0
	testAccDlfNextCatalogBestEffortCleanupWith(t, context.Background(), "catalog",
		func(context.Context, string) (map[string]interface{}, error) { return nil, authorizationErr },
		func() error { dropCalls++; return authorizationErr },
		func(context.Context, string, time.Time) error { waitCalls++; return nil },
	)
	if dropCalls != 1 {
		t.Fatalf("authorization failure must not skip DropCatalog, calls=%d", dropCalls)
	}
	if waitCalls != 1 {
		t.Fatalf("non-absence Drop failure must not be mistaken for confirmed absence, waits=%d", waitCalls)
	}

	absenceErr := errs.WrapErrorf(errs.NotFoundErr("DlfNextCatalog", "catalog"), errs.NotFoundMsg, nil)
	if err := testAccCheckAlicloudDlfNextCatalogDestroyWithDescribe(state, func(context.Context, string) (map[string]interface{}, error) {
		return nil, absenceErr
	}); err != nil {
		t.Fatalf("confirmed absence must pass CheckDestroy: %v", err)
	}
	dropCalls = 0
	testAccDlfNextCatalogBestEffortCleanupWith(t, context.Background(), "catalog",
		func(context.Context, string) (map[string]interface{}, error) { return nil, absenceErr },
		func() error { dropCalls++; return nil },
		func(context.Context, string, time.Time) error { return nil },
	)
	if dropCalls != 0 {
		t.Fatalf("confirmed absence must skip DropCatalog, calls=%d", dropCalls)
	}
}

func testAccDlfNextCatalogsOutputFileContents(path, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading output_file %s: %s", path, err)
		}
		if !strings.Contains(string(data), want) {
			return fmt.Errorf("output_file %s does not contain %q: %s", path, want, string(data))
		}
		return nil
	}
}

func testAccAlicloudDlfNextCatalogRemoteOptionSet(resourceId, key, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		obj, err := dlfnext.NewService(client).DescribeCatalog(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("DescribeCatalog: %s", err)
		}
		opts, _ := obj["options"].(map[string]interface{})
		v, exists := opts[key]
		if !exists {
			return fmt.Errorf("remote options missing key %q (real GetCatalog), options=%v", key, opts)
		}
		if want != "" && fmt.Sprint(v) != want {
			return fmt.Errorf("remote options %q = %v, want %q (real GetCatalog)", key, v, want)
		}
		return nil
	}
}

func testAccAlicloudDlfNextCatalogRemoteOptionAbsent(resourceId, key string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		obj, err := dlfnext.NewService(client).DescribeCatalog(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("DescribeCatalog: %s", err)
		}
		opts, _ := obj["options"].(map[string]interface{})
		if _, exists := opts[key]; exists {
			return fmt.Errorf("remote options still has key %q (should be removed by AlterCatalog), options=%v", key, opts)
		}
		return nil
	}
}

// testAccDlfNextCatalogCompleteConfig renders the complete resource config with
// quoted dotted option keys and an explicit is_shared = false.
func testAccDlfNextCatalogCompleteConfig(catalogName string, options map[string]string) string {
	return testAccDlfNextCatalogConfig(catalogName, options, true, true)
}

// testAccDlfNextCatalogMinimalConfig renders the smallest valid config: only
// the required name, with type/is_shared/options all omitted.
func testAccDlfNextCatalogMinimalConfig(catalogName string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = %q
}
resource "alicloud_dlf_next_catalog" "default" {
  name = %q
}`, testAccDlfNextCatalogRegion, catalogName)
}

func testAccDlfNextCatalogDuplicateConfig(catalogName string) string {
	return testAccDlfNextCatalogMinimalConfig(catalogName) + fmt.Sprintf(`
resource "alicloud_dlf_next_catalog" "duplicate" {
  depends_on = [alicloud_dlf_next_catalog.default]
  name       = %q
}`, catalogName)
}

// testAccDlfNextCatalogConfig renders the resource config; includeType and
// includeIsShared control the two Optional+Computed create attributes.
func testAccDlfNextCatalogConfig(catalogName string, options map[string]string, includeType, includeIsShared bool) string {
	return testAccDlfNextCatalogConfigWithTimeouts(catalogName, options, includeType, includeIsShared, "")
}

func testAccDlfNextCatalogConfigWithTimeouts(catalogName string, options map[string]string, includeType, includeIsShared bool, timeoutsBlock string) string {
	keys := make([]string, 0, len(options))
	for k := range options {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var block string
	if len(keys) == 0 {
		block = "  options = {}"
	} else {
		var b strings.Builder
		b.WriteString("  options = {")
		for _, k := range keys {
			b.WriteString(fmt.Sprintf("\n    %q = %q", k, options[k]))
		}
		b.WriteString("\n  }")
		block = b.String()
	}
	isSharedLine := ""
	if includeIsShared {
		isSharedLine = "  is_shared = false"
	}
	typeLine := ""
	if includeType {
		typeLine = `  type = "PAIMON"`
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = %q
}
resource "alicloud_dlf_next_catalog" "default" {
  name = %q
%s
%s
%s
%s
}`, testAccDlfNextCatalogRegion, catalogName, typeLine, isSharedLine, block, timeoutsBlock)
}

// testAccDlfNextCatalogWithDataSource renders the resource and a data source
// with the extra filter line. The resource block is complete so every step
// keeps the same managed configuration.
func testAccDlfNextCatalogWithDataSource(catalogName string, options map[string]string, dataSourceLines string) string {
	return testAccDlfNextCatalogCompleteConfig(catalogName, options) + fmt.Sprintf(`
data "alicloud_dlf_next_catalogs" "default" {
%s
}
`, dataSourceLines)
}
