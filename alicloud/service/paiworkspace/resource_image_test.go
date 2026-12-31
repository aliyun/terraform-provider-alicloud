package paiworkspace_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiworkspace"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudPaiWorkspaceImage_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	workspaceName := fmt.Sprintf("tfimgws%d", rand)
	imageName := fmt.Sprintf("tf-testacc-image-%d", rand)
	imageUri := "registry.cn-hangzhou.aliyuncs.com/tf-testacc/pai-image:latest"
	resourceId := "alicloud_pai_workspace_image.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccPaiWorkspaceImageCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", nil, "", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "image_name", imageName),
					resource.TestCheckResourceAttr(resourceId, "image_uri", imageUri),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PRIVATE"),
					resource.TestCheckResourceAttrPair(resourceId, "workspace_id", "alicloud_pai_workspace_workspace.default", "id"),
					resource.TestCheckResourceAttrSet(resourceId, "user_id"),
					resource.TestCheckResourceAttr(resourceId, "region_id", "cn-hangzhou"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", map[string]string{
					"system.framework":     "PyTorch",
					"system.pythonVersion": "3.9",
				}, "Build", "build-tf-testacc"),
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PRIVATE"),
					resource.TestCheckResourceAttr(resourceId, "source_type", "Build"),
					resource.TestCheckResourceAttr(resourceId, "source_id", "build-tf-testacc"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.framework",
						"value": "PyTorch",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.pythonVersion",
						"value": "3.9",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", map[string]string{
					"system.framework": "TensorFlow",
				}, "Build", "build-tf-testacc"),
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.framework",
						"value": "TensorFlow",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PUBLIC", map[string]string{
					"system.framework": "TensorFlow",
				}, "Build", "build-tf-testacc"),
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "1"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PUBLIC", map[string]string{}, "Build", "build-tf-testacc"),
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "0"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The API has no PUBLIC-to-PRIVATE downgrade, so this change must replace.
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", map[string]string{}, "Build", "build-tf-testacc"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PRIVATE"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "0"),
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

func TestAccAliCloudPaiWorkspaceImage_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	workspaceName := fmt.Sprintf("tfimgwsc%d", rand)
	imageName := fmt.Sprintf("tf-testacc-image-c-%d", rand)
	imageUri := "registry.cn-hangzhou.aliyuncs.com/tf-testacc/pai-image:complete"
	resourceId := "alicloud_pai_workspace_image.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccPaiWorkspaceImageCheckDestroy,
		Steps: []resource.TestStep{
			{
				// Covers creating an image whose source type is Import.
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", map[string]string{
					"system.framework":     "PyTorch",
					"system.pythonVersion": "3.9",
				}, "Import", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "image_name", imageName),
					resource.TestCheckResourceAttr(resourceId, "image_uri", imageUri),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PRIVATE"),
					resource.TestCheckResourceAttr(resourceId, "source_type", "Import"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.framework",
						"value": "PyTorch",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.pythonVersion",
						"value": "3.9",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// source_type and source_id are ForceNew, so switching to Build replaces the image.
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", map[string]string{
					"system.framework":     "PyTorch",
					"system.pythonVersion": "3.9",
				}, "Build", "build-tf-testacc"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PRIVATE"),
					resource.TestCheckResourceAttr(resourceId, "source_type", "Build"),
					resource.TestCheckResourceAttr(resourceId, "source_id", "build-tf-testacc"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.framework",
						"value": "PyTorch",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.pythonVersion",
						"value": "3.9",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", map[string]string{
					"system.framework":     "PyTorch",
					"system.pythonVersion": "3.10",
				}, "Build", "build-tf-testacc"),
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.framework",
						"value": "PyTorch",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.pythonVersion",
						"value": "3.10",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// source_type and source_id are Optional+Computed: removing them
				// from the configuration keeps the values recorded in state.
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", map[string]string{
					"system.framework":     "PyTorch",
					"system.pythonVersion": "3.10",
				}, "", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PRIVATE"),
					resource.TestCheckResourceAttr(resourceId, "source_type", "Build"),
					resource.TestCheckResourceAttr(resourceId, "source_id", "build-tf-testacc"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "2"),
				),
			},
			{
				// labels is Optional+Computed: omitting it after it was configured
				// keeps the labels currently reported by the API with no update.
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PRIVATE", nil, "", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PRIVATE"),
					resource.TestCheckResourceAttr(resourceId, "source_type", "Build"),
					resource.TestCheckResourceAttr(resourceId, "source_id", "build-tf-testacc"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.framework",
						"value": "PyTorch",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.pythonVersion",
						"value": "3.10",
					}),
				),
			},
			{
				// Updating another attribute while labels, source_type and source_id
				// stay omitted must keep the recorded values and update in place.
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PUBLIC", nil, "", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceId, "source_type", "Build"),
					resource.TestCheckResourceAttr(resourceId, "source_id", "build-tf-testacc"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.framework",
						"value": "PyTorch",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.pythonVersion",
						"value": "3.10",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Explicitly setting labels again after omitting them applies the new value.
				Config: testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, "PUBLIC", map[string]string{
					"system.framework": "TensorFlow",
				}, "", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "accessibility", "PUBLIC"),
					resource.TestCheckResourceAttr(resourceId, "source_type", "Build"),
					resource.TestCheckResourceAttr(resourceId, "source_id", "build-tf-testacc"),
					resource.TestCheckResourceAttr(resourceId, "labels.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "labels.*", map[string]string{
						"key":   "system.framework",
						"value": "TensorFlow",
					}),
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

func TestAccAliCloudPaiWorkspaceImage_labelFilter(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	workspaceName := fmt.Sprintf("tfimgwsf%d", rand)
	imageNameA := fmt.Sprintf("tf-testacc-image-a-%d", rand)
	imageNameB := fmt.Sprintf("tf-testacc-image-b-%d", rand)
	imageUri := "registry.cn-hangzhou.aliyuncs.com/tf-testacc/pai-image:label-filter"
	resourceA := "alicloud_pai_workspace_image.a"
	resourceB := "alicloud_pai_workspace_image.b"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccPaiWorkspaceImageCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspaceImageLabelFilterConfig(workspaceName, imageNameA, imageNameB, imageUri),
				Check: resource.ComposeTestCheckFunc(
					testAccPaiWorkspaceImageCheckExists(resourceA),
					testAccPaiWorkspaceImageCheckExists(resourceB),
					testAccPaiWorkspaceImageCheckLabelFilter(t, resourceA, resourceB),
				),
			},
			{
				ResourceName:      resourceA,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      resourceB,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccPaiWorkspaceImageLabelFilterConfig(workspaceName, imageNameA, imageNameB, imageUri string) string {
	return fmt.Sprintf(`
variable "name" {
  default = %q
}

resource "alicloud_pai_workspace_workspace" "default" {
  workspace_name = var.name
  description    = var.name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_image" "a" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  image_name    = %q
  image_uri     = %q
  accessibility = "PRIVATE"
  source_type   = "Import"
  labels = [{
    key   = "system.framework"
    value = "PyTorch"
  }]
}

resource "alicloud_pai_workspace_image" "b" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  image_name    = %q
  image_uri     = %q
  accessibility = "PRIVATE"
  source_type   = "Import"
  labels = [{
    key   = "system.framework"
    value = "TensorFlow"
  }]
}
`, workspaceName, imageNameA, imageUri, imageNameB, imageUri)
}

func testAccPaiWorkspaceImageCheckLabelFilter(t *testing.T, resourceA, resourceB string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rsA, ok := s.RootModule().Resources[resourceA]
		if !ok || rsA.Primary.ID == "" {
			return fmt.Errorf("image A %s is missing from state", resourceA)
		}
		rsB, ok := s.RootModule().Resources[resourceB]
		if !ok || rsB.Primary.ID == "" {
			return fmt.Errorf("image B %s is missing from state", resourceB)
		}
		workspaceA := rsA.Primary.Attributes["workspace_id"]
		workspaceB := rsB.Primary.Attributes["workspace_id"]
		if workspaceA == "" || workspaceA != workspaceB {
			return fmt.Errorf("images A and B must share one workspace, got %q and %q", workspaceA, workspaceB)
		}

		apiClient := acctest.Provider.Meta().(*client.AliyunClient)
		verbose := "true"
		getB, err := apiClient.RoaGet("AIWorkSpace", "2021-02-04", fmt.Sprintf("/api/v1/images/%s", rsB.Primary.ID), map[string]*string{"Verbose": &verbose}, nil, nil)
		if err != nil {
			return fmt.Errorf("reading image B %s before the label filter check: %v", rsB.Primary.ID, err)
		}
		_, getBHasLabels := getB["Labels"]
		t.Logf("GetImage B with Verbose=true returned the Labels member: %t", getBHasLabels)

		for _, target := range []struct {
			name      string
			imageID   string
			wantValue string
		}{
			{name: "A", imageID: rsA.Primary.ID, wantValue: "PyTorch"},
			{name: "B", imageID: rsB.Primary.ID, wantValue: "TensorFlow"},
		} {
			imageID := target.imageID
			response, err := apiClient.RoaGet("AIWorkSpace", "2021-02-04", "/api/v1/image/labels", map[string]*string{"ImageId": &imageID}, nil, nil)
			if err != nil {
				return fmt.Errorf("listing labels for image %s %s: %v", target.name, target.imageID, err)
			}
			rawLabels, ok := response["Labels"].([]interface{})
			if !ok {
				return fmt.Errorf("image %s labels response has type %T", target.name, response["Labels"])
			}
			if len(rawLabels) != 1 {
				return fmt.Errorf("image %s in workspace %s returned %d labels, want only its own label: %v", target.name, workspaceA, len(rawLabels), rawLabels)
			}
			label, ok := rawLabels[0].(map[string]interface{})
			if !ok {
				return fmt.Errorf("image %s label has type %T", target.name, rawLabels[0])
			}
			if got := label["Key"]; got != "system.framework" {
				return fmt.Errorf("image %s label key = %v", target.name, got)
			}
			if got := label["Value"]; got != target.wantValue {
				return fmt.Errorf("image %s label value = %v, want %s; response may contain the other image's labels", target.name, got, target.wantValue)
			}
		}
		return nil
	}
}

func testAccPaiWorkspaceImageConfig(workspaceName, imageName, imageUri, accessibility string, labels map[string]string, sourceType, sourceId string) string {
	labelsHcl := ""
	if labels != nil && len(labels) == 0 {
		labelsHcl = "\n  labels = []"
	} else if len(labels) > 0 {
		labelsHcl = "\n  labels = ["
		keys := make([]string, 0, len(labels))
		for key := range labels {
			keys = append(keys, key)
		}
		// Keep the rendered configuration deterministic.
		for i := 0; i < len(keys); i++ {
			for j := i + 1; j < len(keys); j++ {
				if keys[j] < keys[i] {
					keys[i], keys[j] = keys[j], keys[i]
				}
			}
		}
		for _, key := range keys {
			labelsHcl += fmt.Sprintf("\n    {\n      key   = %q\n      value = %q\n    },", key, labels[key])
		}
		labelsHcl += "\n  ]"
	}
	sourceHcl := ""
	if sourceType != "" {
		sourceHcl = fmt.Sprintf("\n  source_type = %q", sourceType)
	}
	if sourceId != "" {
		sourceHcl += fmt.Sprintf("\n  source_id = %q", sourceId)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  workspace_name = var.name
  description    = var.name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_image" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  image_name    = %q
  image_uri     = %q
  accessibility = %q%s%s
}
`, workspaceName, imageName, imageUri, accessibility, labelsHcl, sourceHcl)
}

func testAccPaiWorkspaceImageCheckExists(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is missing from state", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty ID", resourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := client.RoaGet("AIWorkSpace", "2021-02-04", fmt.Sprintf("/api/v1/images/%s", rs.Primary.ID), map[string]*string{"Verbose": func() *string { v := "true"; return &v }()}, nil, nil)
		if err != nil {
			return fmt.Errorf("reading image %s: %v", rs.Primary.ID, err)
		}
		if name, ok := response["Name"].(string); !ok || name == "" {
			return fmt.Errorf("image %s returned no Name", rs.Primary.ID)
		}
		return nil
	}
}

func testAccPaiWorkspaceImageCheckDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_pai_workspace_image" {
			continue
		}
		if rs.Primary.ID == "" {
			continue
		}
		_, err := client.RoaGet("AIWorkSpace", "2021-02-04", fmt.Sprintf("/api/v1/images/%s", rs.Primary.ID), nil, nil, nil)
		if err == nil {
			return fmt.Errorf("image %s still exists after destroy", rs.Primary.ID)
		}
		if !errs.IsExpectedErrors(err, []string{"201200002"}) {
			return fmt.Errorf("checking destroyed image %s: %v", rs.Primary.ID, err)
		}
	}
	return nil
}

func imageUnitSchema(t *testing.T) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	paiworkspace.NewImageResource().Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}

func imageUnitObject(t *testing.T, objType tftypes.Object, accessibility tftypes.Value) tftypes.Value {
	t.Helper()
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, typ := range objType.AttributeTypes {
		switch name {
		case "id":
			values[name] = tftypes.NewValue(tftypes.String, "image-1234567890abcdef")
		case "workspace_id":
			values[name] = tftypes.NewValue(tftypes.String, "ws-1")
		case "image_name":
			values[name] = tftypes.NewValue(tftypes.String, "tf-testacc-image")
		case "image_uri":
			values[name] = tftypes.NewValue(tftypes.String, "registry.cn-hangzhou.aliyuncs.com/example/nlp:gpu")
		case "accessibility":
			values[name] = accessibility
		default:
			values[name] = tftypes.NewValue(typ, nil)
		}
	}
	return tftypes.NewValue(objType, values)
}

// TestUnitImageAccessibilityRequiresReplace drives the accessibility plan
// modifier through the public schema: a PUBLIC image must be replaced whenever
// the plan may resolve to PRIVATE, including an unknown plan value, so the
// saved and final plans keep the same action.
func TestUnitImageAccessibilityRequiresReplace(t *testing.T) {
	ctx := context.Background()
	resourceSchema, objType := imageUnitSchema(t)
	attribute, ok := resourceSchema.Attributes["accessibility"].(fwschema.StringAttribute)
	if !ok || len(attribute.PlanModifiers) != 1 {
		t.Fatalf("accessibility must be a string attribute with one plan modifier, got %#v", resourceSchema.Attributes["accessibility"])
	}
	modifier := attribute.PlanModifiers[0]
	stateObject := func(accessibility string) tftypes.Value {
		return imageUnitObject(t, objType, tftypes.NewValue(tftypes.String, accessibility))
	}
	planObject := func(accessibility tftypes.Value) tftypes.Value {
		return imageUnitObject(t, objType, accessibility)
	}
	nullObject := tftypes.NewValue(objType, nil)

	tests := []struct {
		name        string
		state       tftypes.Value
		plan        tftypes.Value
		stateValue  types.String
		planValue   types.String
		wantReplace bool
	}{
		{name: "create has no prior state", state: nullObject, plan: planObject(tftypes.NewValue(tftypes.String, "PRIVATE")), stateValue: types.StringNull(), planValue: types.StringValue("PRIVATE")},
		{name: "destroy has no planned value", state: stateObject("PUBLIC"), plan: nullObject, stateValue: types.StringValue("PUBLIC"), planValue: types.StringNull()},
		{name: "unchanged public", state: stateObject("PUBLIC"), plan: planObject(tftypes.NewValue(tftypes.String, "PUBLIC")), stateValue: types.StringValue("PUBLIC"), planValue: types.StringValue("PUBLIC")},
		{name: "private published in place", state: stateObject("PRIVATE"), plan: planObject(tftypes.NewValue(tftypes.String, "PUBLIC")), stateValue: types.StringValue("PRIVATE"), planValue: types.StringValue("PUBLIC")},
		{name: "known downgrade replaces", state: stateObject("PUBLIC"), plan: planObject(tftypes.NewValue(tftypes.String, "PRIVATE")), stateValue: types.StringValue("PUBLIC"), planValue: types.StringValue("PRIVATE"), wantReplace: true},
		{name: "unknown plan value on public replaces", state: stateObject("PUBLIC"), plan: planObject(tftypes.NewValue(tftypes.String, tftypes.UnknownValue)), stateValue: types.StringValue("PUBLIC"), planValue: types.StringUnknown(), wantReplace: true},
		{name: "unknown plan value on private stays update", state: stateObject("PRIVATE"), plan: planObject(tftypes.NewValue(tftypes.String, tftypes.UnknownValue)), stateValue: types.StringValue("PRIVATE"), planValue: types.StringUnknown()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := planmodifier.StringResponse{PlanValue: tt.planValue}
			modifier.PlanModifyString(ctx, planmodifier.StringRequest{
				State:      tfsdk.State{Schema: resourceSchema, Raw: tt.state},
				Plan:       tfsdk.Plan{Schema: resourceSchema, Raw: tt.plan},
				StateValue: tt.stateValue,
				PlanValue:  tt.planValue,
			}, &resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("plan modifier diagnostics = %v", resp.Diagnostics)
			}
			if resp.RequiresReplace != tt.wantReplace {
				t.Fatalf("RequiresReplace = %v, want %v", resp.RequiresReplace, tt.wantReplace)
			}
		})
	}
}

func TestUnitImageReadFallbackFiltersLabelsByImageID(t *testing.T) {
	const (
		workspaceID = "ws-ab"
		imageA      = "image-a"
		imageB      = "image-1234567890abcdef"
	)
	labelsByImage := map[string][]map[string]string{
		imageA: {{"Key": "system.framework", "Value": "from-a"}},
		imageB: {{"Key": "system.framework", "Value": "from-b"}},
	}
	var getImageCalls int
	var fallbackImageIDs []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if req.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "MethodNotAllowed"})
			return
		}
		switch req.URL.EscapedPath() {
		case "/api/v1/images/" + imageB:
			getImageCalls++
			if verbose := req.URL.Query().Get("Verbose"); verbose != "true" {
				t.Errorf("GetImage Verbose = %q, want true", verbose)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"WorkspaceId":   workspaceID,
				"Name":          "image-b",
				"ImageUri":      "registry.cn-hangzhou.aliyuncs.com/example/image-b:latest",
				"Accessibility": "PRIVATE",
				"SourceType":    "Import",
				"SourceId":      "source-b",
				"UserId":        "user-b",
			})
		case "/api/v1/image/labels":
			imageID := req.URL.Query().Get("ImageId")
			fallbackImageIDs = append(fallbackImageIDs, imageID)
			var labels []map[string]string
			if imageID == "" {
				labels = append(labels, labelsByImage[imageA]...)
				labels = append(labels, labelsByImage[imageB]...)
			} else {
				labels = labelsByImage[imageID]
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Labels": labels, "TotalCount": len(labels)})
		default:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "201200002", "Message": "unexpected image"})
		}
	}))
	t.Cleanup(server.Close)

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	apiClient, err := client.NewClient(&config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("aiworkspace", endpoint)

	imageResource := paiworkspace.NewImageResource()
	configurable, ok := imageResource.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", imageResource)
	}
	var configureResp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: apiClient}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}

	ctx := context.Background()
	resourceSchema, objType := imageUnitSchema(t)
	stateRaw := imageUnitObject(t, objType, tftypes.NewValue(tftypes.String, "PRIVATE"))
	req := fwresource.ReadRequest{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	resp := fwresource.ReadResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateRaw}}
	imageResource.Read(ctx, req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading image B: %v", resp.Diagnostics)
	}
	if getImageCalls != 1 {
		t.Fatalf("GetImage calls = %d, want 1", getImageCalls)
	}
	if len(fallbackImageIDs) != 1 || fallbackImageIDs[0] != imageB {
		t.Fatalf("ListImageLabels ImageId values = %v, want [%s]", fallbackImageIDs, imageB)
	}
	var labels types.Set
	diags := resp.State.GetAttribute(ctx, path.Root("labels"), &labels)
	if diags.HasError() {
		t.Fatalf("reading labels from state: %v", diags)
	}
	if labels.IsNull() || len(labels.Elements()) != 1 {
		t.Fatalf("image B labels = %v, want only B's label", labels)
	}
	label := labels.Elements()[0].(types.Object)
	if got := label.Attributes()["key"].(types.String).ValueString(); got != "system.framework" {
		t.Fatalf("image B label key = %q", got)
	}
	if got := label.Attributes()["value"].(types.String).ValueString(); got != "from-b" {
		t.Fatalf("image B label value = %q, want from-b; A and B share workspace %s", got, workspaceID)
	}
}

func TestUnitImageLabelsValidator(t *testing.T) {
	ctx := context.Background()
	resourceSchema, _ := imageUnitSchema(t)
	attribute, ok := resourceSchema.Attributes["labels"].(fwschema.SetAttribute)
	if !ok || len(attribute.Validators) == 0 {
		t.Fatalf("labels must be a set attribute with validators, got %#v", resourceSchema.Attributes["labels"])
	}
	objectType := types.ObjectType{AttrTypes: map[string]attr.Type{"key": types.StringType, "value": types.StringType}}
	label := func(key, value string) attr.Value {
		return types.ObjectValueMust(objectType.AttrTypes, map[string]attr.Value{
			"key":   types.StringValue(key),
			"value": types.StringValue(value),
		})
	}
	labelsOf := func(labels ...attr.Value) types.Set {
		return types.SetValueMust(objectType, labels)
	}

	tests := []struct {
		name      string
		labels    types.Set
		wantError bool
	}{
		{name: "omitted labels", labels: types.SetNull(objectType)},
		{name: "valid labels", labels: labelsOf(label("system.framework", "PyTorch"), label("system.pythonVersion", "3.9"))},
		{name: "empty key", labels: labelsOf(label("", "x")), wantError: true},
		{name: "unsupported key", labels: labelsOf(label("env", "prod")), wantError: true},
		{name: "duplicate keys", labels: labelsOf(label("system.framework", "PyTorch"), label("system.framework", "TensorFlow")), wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp validator.SetResponse
			for _, v := range attribute.Validators {
				v.ValidateSet(ctx, validator.SetRequest{Path: path.Root("labels"), ConfigValue: tt.labels}, &resp)
			}
			if resp.Diagnostics.HasError() != tt.wantError {
				t.Fatalf("validation error = %v, want error %v", resp.Diagnostics, tt.wantError)
			}
		})
	}
}

// TestUnitImageSourceIDValidatorRejectsEmpty proves a configured empty
// source_id is rejected at plan time instead of reaching apply and failing the
// plan/state consistency check.
func TestUnitImageSourceIDValidatorRejectsEmpty(t *testing.T) {
	ctx := context.Background()
	resourceSchema, _ := imageUnitSchema(t)
	attribute, ok := resourceSchema.Attributes["source_id"].(fwschema.StringAttribute)
	if !ok || len(attribute.Validators) == 0 {
		t.Fatalf("source_id must be a string attribute with validators, got %#v", resourceSchema.Attributes["source_id"])
	}
	tests := []struct {
		name      string
		value     types.String
		wantError bool
	}{
		{name: "omitted", value: types.StringNull()},
		{name: "unknown", value: types.StringUnknown()},
		{name: "configured value", value: types.StringValue("build-tf-testacc")},
		{name: "empty string", value: types.StringValue(""), wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp validator.StringResponse
			for _, v := range attribute.Validators {
				v.ValidateString(ctx, validator.StringRequest{Path: path.Root("source_id"), ConfigValue: tt.value}, &resp)
			}
			if resp.Diagnostics.HasError() != tt.wantError {
				t.Fatalf("source_id=%v validation error = %v, want error %v", tt.value, resp.Diagnostics, tt.wantError)
			}
		})
	}
}
