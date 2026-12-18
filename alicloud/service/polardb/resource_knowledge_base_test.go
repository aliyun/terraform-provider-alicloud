package polardb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	tfconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tftypes "github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func knowledgeBaseUnitResource(t *testing.T, client *tfclient.AliyunClient) (fwresource.Resource, fwschema.Schema, tftypes.Object) {
	t.Helper()
	r := polardb.NewKnowledgeBaseResource()
	configurer, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatal("knowledge base resource does not implement ResourceWithConfigure")
	}
	var configureResp fwresource.ConfigureResponse
	configurer.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring resource: %v", configureResp.Diagnostics)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(context.Background(), fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType, ok := schemaResp.Schema.Type().TerraformType(context.Background()).(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type is %T", schemaResp.Schema.Type().TerraformType(context.Background()))
	}
	return r, schemaResp.Schema, objectType
}

func knowledgeBaseUnitTimeoutsValue(t *testing.T, objectType tftypes.Object, create string) tftypes.Value {
	t.Helper()
	timeoutsType, ok := objectType.AttributeTypes["timeouts"].(tftypes.Object)
	if !ok {
		t.Fatalf("timeouts attribute type is %T, want object", objectType.AttributeTypes["timeouts"])
	}
	values := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
	for name, attrType := range timeoutsType.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	if create != "" {
		createType, ok := timeoutsType.AttributeTypes["create"]
		if !ok {
			t.Fatal("timeouts block has no create attribute")
		}
		values["create"] = tftypes.NewValue(createType, create)
	}
	return tftypes.NewValue(timeoutsType, values)
}

func knowledgeBaseUnitCreatePlan(t *testing.T, objectType tftypes.Object, spaceID, name, description, createTimeout string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for attrName, attrType := range objectType.AttributeTypes {
		values[attrName] = tftypes.NewValue(attrType, nil)
	}
	values["timeouts"] = knowledgeBaseUnitTimeoutsValue(t, objectType, createTimeout)
	values["knowledge_space_id"] = tftypes.NewValue(tftypes.String, spaceID)
	values["name"] = tftypes.NewValue(tftypes.String, name)
	if description != "" {
		values["description"] = tftypes.NewValue(tftypes.String, description)
	}
	return tftypes.NewValue(objectType, values)
}

func knowledgeBaseUnitReadState(t *testing.T, objectType tftypes.Object, id string) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for attrName, attrType := range objectType.AttributeTypes {
		values[attrName] = tftypes.NewValue(attrType, nil)
	}
	values["timeouts"] = knowledgeBaseUnitTimeoutsValue(t, objectType, "")
	values["id"] = tftypes.NewValue(tftypes.String, id)
	return tftypes.NewValue(objectType, values)
}

func knowledgeBaseUnitCreate(t *testing.T, r fwresource.Resource, resourceSchema fwschema.Schema, plan tftypes.Value) *fwresource.CreateResponse {
	t.Helper()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: plan}}
	r.Create(context.Background(), fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: plan},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: plan},
	}, resp)
	return resp
}

func TestUnitPolarDBKnowledgeBaseCreateReconcilesMatchingCandidate(t *testing.T) {
	client, recorder := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
		switch action {
		case "CreateKnowledgeBase":
			return 500, map[string]interface{}{"Code": "InternalError", "Message": "unit test"}
		case "DescribeKnowledgeBases":
			return 200, map[string]interface{}{
				"Items": []interface{}{
					map[string]interface{}{"KnowledgeBaseId": "pkb-old", "Name": "demo", "Description": "new", "KnowledgeBaseType": "PUBLIC"},
				},
				"TotalRecordCount": 1,
			}
		}
		return 0, nil
	})
	r, resourceSchema, objectType := knowledgeBaseUnitResource(t, client)
	plan := knowledgeBaseUnitCreatePlan(t, objectType, "pks-1", "demo", "new", "")
	resp := knowledgeBaseUnitCreate(t, r, resourceSchema, plan)
	if !resp.Diagnostics.HasError() {
		t.Fatal("create must not adopt an identical pre-existing object after an unknown outcome")
	}
	diagnostics := fmt.Sprint(resp.Diagnostics)
	for _, expected := range []string{"outcome is unknown", "pkb-old", "none was adopted", "import"} {
		if !strings.Contains(diagnostics, expected) {
			t.Fatalf("create diagnostics lack %q: %v", expected, resp.Diagnostics)
		}
	}
	var idValue types.String
	if diags := resp.State.GetAttribute(context.Background(), path.Root("id"), &idValue); diags.HasError() {
		t.Fatalf("reading id after rejected reconcile: %v", diags)
	}
	if !idValue.IsNull() {
		t.Fatalf("create adopted candidate id %q into state", idValue.ValueString())
	}
	if got := recorder.count("CreateKnowledgeBase"); got != 1 {
		t.Fatalf("create sent %d CreateKnowledgeBase requests, want 1", got)
	}
	if got := recorder.count("DescribeKnowledgeBases"); got != 1 {
		t.Fatalf("create sent %d reconciliation lookups, want 1", got)
	}
	if got := recorder.count("DescribeKnowledgeBaseAttribute"); got != 0 {
		t.Fatalf("create continued to wait on an unverified candidate: %d attribute reads", got)
	}
}

func TestUnitPolarDBKnowledgeBaseCreateRejectsMismatchedCandidate(t *testing.T) {
	client, recorder := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
		switch action {
		case "CreateKnowledgeBase":
			return 200, map[string]interface{}{"RequestId": "unit"}
		case "DescribeKnowledgeBases":
			return 200, map[string]interface{}{
				"Items": []interface{}{
					map[string]interface{}{"KnowledgeBaseId": "pkb-old", "Name": "demo", "Description": "old", "KnowledgeBaseType": "PUBLIC"},
				},
				"TotalRecordCount": 1,
			}
		}
		return 0, nil
	})
	r, resourceSchema, objectType := knowledgeBaseUnitResource(t, client)
	plan := knowledgeBaseUnitCreatePlan(t, objectType, "pks-1", "demo", "new", "")
	resp := knowledgeBaseUnitCreate(t, r, resourceSchema, plan)
	if !resp.Diagnostics.HasError() {
		t.Fatal("create must not adopt a candidate whose explicit attributes differ")
	}
	if !strings.Contains(fmt.Sprint(resp.Diagnostics), "no usable KnowledgeBaseId") {
		t.Fatalf("create diagnostics do not explain the missing id: %v", resp.Diagnostics)
	}
	if got := recorder.count("DescribeKnowledgeBaseAttribute"); got != 0 {
		t.Fatalf("create continued to wait on a rejected candidate: %d attribute reads", got)
	}
}

func TestUnitPolarDBKnowledgeBaseCreateUnknownOutcomeSharesBudget(t *testing.T) {
	blocked := make(chan struct{})
	client, recorder := knowledgeBaseServiceUnitClient(t, func(action string, form url.Values) (int, map[string]interface{}) {
		switch action {
		case "CreateKnowledgeBase":
			return 500, map[string]interface{}{"Code": "InternalError", "Message": "unit test"}
		case "DescribeKnowledgeBases":
			select {
			case <-blocked:
			case <-time.After(30 * time.Second):
			}
			return 0, nil
		}
		return 0, nil
	})
	defer close(blocked)

	r, resourceSchema, objectType := knowledgeBaseUnitResource(t, client)
	plan := knowledgeBaseUnitCreatePlan(t, objectType, "pks-1", "demo", "new", "1s")
	started := time.Now()
	resp := knowledgeBaseUnitCreate(t, r, resourceSchema, plan)
	elapsed := time.Since(started)
	if !resp.Diagnostics.HasError() {
		t.Fatal("create with an unreachable reconcile must fail")
	}
	if elapsed > 10*time.Second {
		t.Fatalf("create reconcile ran for %s after a 1s create timeout, want it bounded by the operation timeout", elapsed)
	}
	if got := recorder.count("CreateKnowledgeBase"); got != 1 {
		t.Fatalf("create sent %d CreateKnowledgeBase requests, want 1", got)
	}
	if got := recorder.count("DescribeKnowledgeBases"); got != 1 {
		t.Fatalf("create reconcile sent %d DescribeKnowledgeBases requests, want 1", got)
	}
}

func TestUnitPolarDBKnowledgeBaseReadPreservesResponseNumbers(t *testing.T) {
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
					"KnowledgeBaseId": "pkb-1",
					"TotalSizeBytes":  tc.response,
				}
			})
			r, resourceSchema, objectType := knowledgeBaseUnitResource(t, client)
			state := knowledgeBaseUnitReadState(t, objectType, "pkb-1")
			resp := &fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: state}}
			r.Read(context.Background(), fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: state}}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read returned diagnostics: %v", resp.Diagnostics)
			}
			var got types.Int64
			if diags := resp.State.GetAttribute(context.Background(), path.Root("total_size_bytes"), &got); diags.HasError() {
				t.Fatalf("reading total_size_bytes: %v", diags)
			}
			if tc.null {
				if !got.IsNull() {
					t.Fatalf("total_size_bytes = %d, want null", got.ValueInt64())
				}
			} else if got.IsNull() || got.ValueInt64() != tc.expected {
				t.Fatalf("total_size_bytes = %v, want %d", got, tc.expected)
			}
			if got := recorder.count("DescribeKnowledgeBaseAttribute"); got != 1 {
				t.Fatalf("read sent %d attribute requests, want 1", got)
			}
		})
	}
}

// testAccPreCheckPolarDBKnowledgeBase gates the ACC run on the environment and the
// Beijing region: the shared KnowledgeSpace fixture only creates its VPC, bucket and
// space there, so a run in another region would fail on the fixture, not the resource.
func testAccPreCheckPolarDBKnowledgeBase(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, []tfconfig.Region{tfconfig.Beijing})
}

// testAccCheckPolarDBKnowledgeBaseDestroy fails while any knowledge base of the test
// still answers DescribeKnowledgeBaseAttribute.
func testAccCheckPolarDBKnowledgeBaseDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	service := polardb.NewService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_polardb_knowledge_base" {
			continue
		}
		if rs.Primary.ID == "" {
			continue
		}
		_, err := service.DescribeKnowledgeBaseAttributeContext(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) || polardb.IsKnowledgeBaseNotFound(err) {
				continue
			}
			return fmt.Errorf("checking knowledge base %s after destroy: %w", rs.Primary.ID, err)
		}
		return fmt.Errorf("knowledge base %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccPolarDBKnowledgeBaseConfigBasic(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s"
}
`, spaceId, name)
}

func testAccPolarDBKnowledgeBaseConfigBasicUpdated(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s"
  description        = "updated by tf-testAcc"
  search_mode        = "semantic"
  source_delete_sync_enabled = true
}
`, spaceId, name)
}

func testAccPolarDBKnowledgeBaseConfigBasicEmptyDescription(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s"
  description        = ""
  search_mode        = "semantic"
  source_delete_sync_enabled = true
}
`, spaceId, name)
}

func testAccPolarDBKnowledgeBaseConfigComplete(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id          = "%s"
  name                        = "%s"
  description                 = "created by tf-testAcc"
  search_mode                 = "knn"
  knowledge_base_type         = "PERSONAL"
  source_delete_sync_enabled  = true
}
`, spaceId, name)
}

func testAccPolarDBKnowledgeBaseConfigCompleteUpdated(spaceId, name string) string {
	return fmt.Sprintf(`
resource "alicloud_polardb_knowledge_base" "default" {
  knowledge_space_id = "%s"
  name               = "%s-updated"
  search_mode        = "rrf"
}
`, spaceId, name)
}

// TestAccAliCloudPolarDBKnowledgeBaseBasic covers the minimum create (the service
// defaults fill SearchMode, KnowledgeBaseType and SourceDeleteSyncEnabled), the read of
// every computed attribute, an update of all updatable fields, import and destroy.
func TestAccAliCloudPolarDBKnowledgeBaseBasic(t *testing.T) {
	if !knowledgeBaseExternalFixturesEnabled() {
		t.Skipf("%s must be set before the KnowledgeSpace fixture configures the provider", resource.EnvTfAcc)
	}
	testAccPreCheckPolarDBKnowledgeBase(t)
	fixture := acquirePolarDBKnowledgeSpace(t)
	resourceId := "alicloud_polardb_knowledge_base.default"
	rand := tfacctest.RandIntRange(1000, 9999999)
	name := fmt.Sprintf("tf-testAccPolarDBKBBasic%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPolarDBKnowledgeBaseDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPolarDBKnowledgeBaseConfigBasic(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "name", name),
					resource.TestCheckResourceAttr(resourceId, "knowledge_space_id", fixture.spaceId),
					// The service defaults the omitted optional fields; the read must
					// persist them so later plans see no diff.
					resource.TestCheckResourceAttr(resourceId, "search_mode", "balanced"),
					resource.TestCheckResourceAttr(resourceId, "knowledge_base_type", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceId, "source_delete_sync_enabled", "false"),
					resource.TestCheckResourceAttr(resourceId, "status", "Activation"),
					resource.TestCheckResourceAttr(resourceId, "total_docs", "0"),
					resource.TestCheckResourceAttrSet(resourceId, "total_size_bytes"),
					resource.TestCheckResourceAttrSet(resourceId, "binding_app_count"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "creation_time"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Update only changes the updatable fields; KnowledgeSpaceId and
				// KnowledgeBaseType are create-only and stay untouched.
				Config: testAccPolarDBKnowledgeBaseConfigBasicUpdated(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "name", name),
					resource.TestCheckResourceAttr(resourceId, "description", "updated by tf-testAcc"),
					resource.TestCheckResourceAttr(resourceId, "search_mode", "semantic"),
					resource.TestCheckResourceAttr(resourceId, "source_delete_sync_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "knowledge_base_type", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceId, "status", "Activation"),
				),
			},
			{
				// Each successful configuration is imported right away so the
				// state shape after an update is verified independently.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicitly configured empty description is rejected at
				// validation: the service ignores an empty Description (the
				// previous value is kept, so waiting for the requested value
				// times out), and Terraform rejects a provider planning a null
				// or unknown value for a known config value, so the empty string
				// cannot converge to anything. Fail fast with guidance instead of
				// drifting or timing out.
				Config:      testAccPolarDBKnowledgeBaseConfigBasicEmptyDescription(fixture.spaceId, name),
				ExpectError: regexp.MustCompile(`Attribute description string length must be at least 1`),
			},
			{
				// The framework runs the post-test destroy against the last
				// step's configuration, and destroy plans validate that
				// configuration too (the destroy fails with the same length
				// diagnostic when the empty-description step stays last).
				// Restore a valid configuration before the final import so the
				// cleanup can plan and destroy.
				Config: testAccPolarDBKnowledgeBaseConfigBasicUpdated(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "name", name),
					resource.TestCheckResourceAttr(resourceId, "description", "updated by tf-testAcc"),
					resource.TestCheckResourceAttr(resourceId, "search_mode", "semantic"),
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

// TestAccAliCloudPolarDBKnowledgeBaseComplete covers the full-attribute create, an
// update that removes optional attributes from the configuration (the update must keep
// the current service values for the omitted fields), import and destroy.
func TestAccAliCloudPolarDBKnowledgeBaseComplete(t *testing.T) {
	if !knowledgeBaseExternalFixturesEnabled() {
		t.Skipf("%s must be set before the KnowledgeSpace fixture configures the provider", resource.EnvTfAcc)
	}
	testAccPreCheckPolarDBKnowledgeBase(t)
	fixture := acquirePolarDBKnowledgeSpace(t)
	resourceId := "alicloud_polardb_knowledge_base.default"
	rand := tfacctest.RandIntRange(1000, 9999999)
	name := fmt.Sprintf("tf-testAccPolarDBKBComp%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPolarDBKnowledgeBaseDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPolarDBKnowledgeBaseConfigComplete(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "name", name),
					resource.TestCheckResourceAttr(resourceId, "knowledge_space_id", fixture.spaceId),
					resource.TestCheckResourceAttr(resourceId, "description", "created by tf-testAcc"),
					resource.TestCheckResourceAttr(resourceId, "search_mode", "knn"),
					resource.TestCheckResourceAttr(resourceId, "knowledge_base_type", "PERSONAL"),
					resource.TestCheckResourceAttr(resourceId, "source_delete_sync_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "status", "Activation"),
					resource.TestCheckResourceAttrSet(resourceId, "shard_count"),
					resource.TestCheckResourceAttrSet(resourceId, "total_size_bytes"),
					resource.TestCheckResourceAttrSet(resourceId, "binding_app_count"),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "creation_time"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Description and SourceDeleteSyncEnabled are omitted from the new
				// configuration; UpdateKnowledgeBase only accepts the changed Name and
				// SearchMode, so the current service values survive the update.
				Config: testAccPolarDBKnowledgeBaseConfigCompleteUpdated(fixture.spaceId, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "name", fmt.Sprintf("%s-updated", name)),
					resource.TestCheckResourceAttr(resourceId, "search_mode", "rrf"),
					resource.TestCheckResourceAttr(resourceId, "description", "created by tf-testAcc"),
					resource.TestCheckResourceAttr(resourceId, "source_delete_sync_enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "knowledge_base_type", "PERSONAL"),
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
