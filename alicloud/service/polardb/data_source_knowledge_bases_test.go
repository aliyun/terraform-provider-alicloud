package polardb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tftypes "github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func knowledgeBasesUnitDataSource(t *testing.T, client *connectivity.AliyunClient) (fwdatasource.DataSource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	d := polardb.NewKnowledgeBasesDataSource()
	configurer, ok := d.(fwdatasource.DataSourceWithConfigure)
	if !ok {
		t.Fatal("knowledge bases data source does not implement DataSourceWithConfigure")
	}
	var configureResp fwdatasource.ConfigureResponse
	configurer.Configure(context.Background(), fwdatasource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring data source: %v", configureResp.Diagnostics)
	}
	var schemaResp fwdatasource.SchemaResponse
	d.Schema(context.Background(), fwdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building data source schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("data source schema type is %T", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return d, schemaResp.Schema, objectType
}

func knowledgeBasesUnitConfig(t *testing.T, objectType tftypes.Object) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for attrName, attrType := range objectType.AttributeTypes {
		values[attrName] = tftypes.NewValue(attrType, nil)
	}
	return tftypes.NewValue(objectType, values)
}

func TestUnitPolarDBKnowledgeBasesReadPreservesResponseNumbers(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response interface{}
		expected int64
		null     bool
	}{
		{name: "integer above float64 exact range", response: json.Number("9007199254740993"), expected: 9007199254740993},
		{name: "ordinary number", response: float64(42), expected: 42},
		{name: "null", response: nil, null: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, recorder := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
				return 200, map[string]interface{}{
					"Items": []interface{}{map[string]interface{}{
						"KnowledgeBaseId": "pkb-1",
						"TotalSizeBytes":  tc.response,
					}},
					"TotalRecordCount": 1,
				}
			})
			d, dataSourceSchema, objectType := knowledgeBasesUnitDataSource(t, client)
			config := knowledgeBasesUnitConfig(t, objectType)
			resp := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: dataSourceSchema, Raw: config}}
			d.Read(context.Background(), fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: dataSourceSchema, Raw: config}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read returned diagnostics: %v", resp.Diagnostics)
			}
			var bases types.List
			if diags := resp.State.GetAttribute(context.Background(), path.Root("bases"), &bases); diags.HasError() {
				t.Fatalf("reading bases: %v", diags)
			}
			elements := bases.Elements()
			if len(elements) != 1 {
				t.Fatalf("bases has %d elements, want 1", len(elements))
			}
			base, ok := elements[0].(types.Object)
			if !ok {
				t.Fatalf("bases element type is %T", elements[0])
			}
			got, ok := base.Attributes()["total_size_bytes"].(types.Int64)
			if !ok {
				t.Fatalf("total_size_bytes type is %T", base.Attributes()["total_size_bytes"])
			}
			if tc.null {
				if !got.IsNull() {
					t.Fatalf("total_size_bytes = %d, want null", got.ValueInt64())
				}
			} else if got.IsNull() || got.ValueInt64() != tc.expected {
				t.Fatalf("total_size_bytes = %v, want %d", got, tc.expected)
			}
			if got := recorder.count("DescribeKnowledgeBases"); got != 1 {
				t.Fatalf("read sent %d list requests, want 1", got)
			}
		})
	}
}

func testAccPolarDBKnowledgeBasesConfigInit(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s"
}
`, spaceId, name)
}

func testAccPolarDBKnowledgeBasesConfig(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s"
}

# depends_on defers the data source read to apply time: every filter is a literal, so
# Terraform would otherwise read the data source during plan, before the knowledge base
# above has been created, and capture an empty result for the whole step.
data "alicloud_polardb_knowledge_bases" "default" {
  knowledge_space_id = "%s"
  keyword            = "%s"
  status             = "Activation"

  depends_on = [alicloud_polardb_knowledge_base.default]
}
`, spaceId, name, spaceId, name)
}

func testAccPolarDBKnowledgeBasesConfigIds(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s"
}

data "alicloud_polardb_knowledge_bases" "default" {
  ids                = [alicloud_polardb_knowledge_base.default.id]
  knowledge_space_id = "%s"
}
`, spaceId, name, spaceId)
}

func testAccPolarDBKnowledgeBasesConfigEmpty(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s"
}

# depends_on keeps the read at apply time for the same reason as the step above, so the
# empty-result check exercises the query against an existing knowledge base.
data "alicloud_polardb_knowledge_bases" "empty" {
  knowledge_space_id = "%s"
  keyword            = "%s-no-such-base"

  depends_on = [alicloud_polardb_knowledge_base.default]
}
`, spaceId, name, spaceId, name)
}

func testAccPolarDBKnowledgeBasesConfigEmptyIds(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s"
}

# depends_on keeps the read at apply time against an existing knowledge base, so the
# known-empty ids filter is exercised while a non-empty target exists.
data "alicloud_polardb_knowledge_bases" "empty_ids" {
  knowledge_space_id = "%s"
  ids                = []

  depends_on = [alicloud_polardb_knowledge_base.default]
}
`, spaceId, name, spaceId)
}

// TestAccAliCloudPolarDBKnowledgeBasesBasic covers the server-side filters
// (KnowledgeSpaceId, Keyword, Status), the client-side ids filter, the bases output
// object and the empty-result shape.
func TestAccAliCloudPolarDBKnowledgeBasesBasic(t *testing.T) {
	if !knowledgeBaseExternalFixturesEnabled() {
		t.Skipf("%s must be set before the KnowledgeSpace fixture configures the provider", resource.EnvTfAcc)
	}
	testAccPreCheckPolarDBKnowledgeBase(t)
	fixture := acquirePolarDBKnowledgeSpace(t)
	resourceId := "alicloud_polardb_knowledge_base.default"
	dsId := "data.alicloud_polardb_knowledge_bases.default"
	dsEmptyId := "data.alicloud_polardb_knowledge_bases.empty"
	dsEmptyIdsId := "data.alicloud_polardb_knowledge_bases.empty_ids"
	rand := tfacctest.RandIntRange(1000, 9999999)
	name := fmt.Sprintf("tf-testAccPolarDBKBDS%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPolarDBKnowledgeBaseDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPolarDBKnowledgeBasesConfig(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "status", "Activation"),
					resource.TestCheckResourceAttr(dsId, "bases.#", "1"),
					resource.TestCheckResourceAttr(dsId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dsId, "bases.0.name", name),
					resource.TestCheckResourceAttr(dsId, "bases.0.knowledge_space_id", fixture.spaceId),
					resource.TestCheckResourceAttr(dsId, "bases.0.status", "Activation"),
					resource.TestCheckResourceAttr(dsId, "bases.0.knowledge_base_type", "PUBLIC"),
					resource.TestCheckResourceAttrSet(dsId, "bases.0.knowledge_base_id"),
					resource.TestCheckResourceAttrSet(dsId, "bases.0.total_size_bytes"),
					resource.TestCheckResourceAttrSet(dsId, "bases.0.binding_app_count"),
					resource.TestCheckResourceAttrSet(dsId, "bases.0.creation_time"),
					resource.TestCheckResourceAttrSet(dsId, "id"),
				),
			},
			{
				Config: testAccPolarDBKnowledgeBasesConfigIds(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dsId, "bases.#", "1"),
					resource.TestCheckResourceAttr(dsId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dsId, "bases.0.name", name),
				),
			},
			{
				// A keyword that matches nothing must produce an empty list, not an
				// error, so callers can count over the result.
				Config: testAccPolarDBKnowledgeBasesConfigEmpty(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dsEmptyId, "bases.#", "0"),
					resource.TestCheckResourceAttr(dsEmptyId, "ids.#", "0"),
				),
			},
			{
				// A configured empty ids list matches no knowledge base even while a
				// target exists in the space: both bases and ids must be empty.
				Config: testAccPolarDBKnowledgeBasesConfigEmptyIds(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "status", "Activation"),
					resource.TestCheckResourceAttr(dsEmptyIdsId, "bases.#", "0"),
					resource.TestCheckResourceAttr(dsEmptyIdsId, "ids.#", "0"),
				),
			},
		},
	})
}
