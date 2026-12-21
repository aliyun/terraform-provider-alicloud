package paiworkspace_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiworkspace"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test PaiWorkspace Model. >>> Resource test cases, automatically generated.

// collection-order: bypass labels -- pre-existing TypeList; the API does not preserve reordered labels (non-convergent reorder apply), so reorder suppression/normalization is a separate change outside this CR.

// Case 模型测试用例_20241223 9669
func TestAccAliCloudPaiWorkspaceModel_basic9669(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_pai_workspace_model.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudPaiWorkspaceModelMap9669)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return paiworkspace.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiWorkspaceModel")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudPaiWorkspaceModelBasicDependence9669)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"model_name":   name,
					"workspace_id": "${alicloud_pai_workspace_workspace.defaultDI9fsL.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"model_name":   name,
						"workspace_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"accessibility": "PUBLIC",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"accessibility": "PUBLIC",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"domain": "aigc",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"domain": "aigc",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"extra_info": map[string]interface{}{
						"test": "15",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"extra_info.%":    "1",
						"extra_info.test": "15",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"labels": []map[string]interface{}{
						{
							"key":   "base_model",
							"value": "SD 1.5",
						},
						{
							"key":   "k1",
							"value": "v1",
						},
						{
							"key":   "k2",
							"value": "v2",
						},
						{
							"key":   "k3",
							"value": "v3",
						},
						{
							"key":   "k4",
							"value": "v4",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"labels.#": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"labels": []map[string]interface{}{
						{
							"key":   "base_model",
							"value": "SD 1.5",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"labels.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"labels": []map[string]interface{}{
						{
							"key":   "base_model",
							"value": "SD 1.5",
						},
						{
							"key":   "k1",
							"value": "v1",
						},
						{
							"key":   "k2",
							"value": "v2",
						},
						{
							"key":   "k3",
							"value": "v3",
						},
						{
							"key":   "k4",
							"value": "v4",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"labels.#": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"model_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"model_description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"model_doc": "https://***.md",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"model_doc": "https://***.md",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"model_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"model_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"model_type": "Checkpoint",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"model_type": "Checkpoint",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_number": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_number": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameter_size": "3000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameter_size": "3000",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameter_size": "6000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameter_size": "6000",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameter_size": "0",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameter_size": "6000",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameter_size": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameter_size": "6000",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"origin": "Civitai",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"origin": "Civitai",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"task": "text-to-image-synthesis",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"task": "text-to-image-synthesis",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func TestAccAliCloudPaiWorkspaceModel_basic9669_twin(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_pai_workspace_model.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudPaiWorkspaceModelMap9669)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return paiworkspace.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiWorkspaceModel")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudPaiWorkspaceModelBasicDependence9669)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"model_name":        name,
					"workspace_id":      "${alicloud_pai_workspace_workspace.defaultDI9fsL.id}",
					"origin":            "Civitai",
					"task":              "text-to-image-synthesis",
					"accessibility":     "PUBLIC",
					"model_type":        "Checkpoint",
					"order_number":      "1",
					"parameter_size":    "3000",
					"model_description": "ModelDescription.",
					"model_doc":         "https://eas-***.oss-cn-hangzhou.aliyuncs.com/s**.safetensors",
					"domain":            "aigc",
					"labels": []map[string]interface{}{
						{
							"key":   "base_model",
							"value": "SD 1.5",
						},
						{
							"key":   "k1",
							"value": "v1",
						},
						{
							"key":   "k2",
							"value": "v2",
						},
					},
					"extra_info": map[string]interface{}{
						"test": "15",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"model_name":        name,
						"workspace_id":      acctest.CHECKSET,
						"origin":            "Civitai",
						"task":              "text-to-image-synthesis",
						"accessibility":     "PUBLIC",
						"model_type":        "Checkpoint",
						"order_number":      "1",
						"parameter_size":    "3000",
						"model_description": "ModelDescription.",
						"model_doc":         "https://eas-***.oss-cn-hangzhou.aliyuncs.com/s**.safetensors",
						"domain":            "aigc",
						"labels.#":          "3",
						"extra_info.%":      "1",
						"extra_info.test":   "15",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

var AliCloudPaiWorkspaceModelMap9669 = map[string]string{}

// Case omitted workspace_id: CreateModel without WorkspaceId is routed to the account's PAI
// Workspace DefaultWorkspace, so this scenario only runs on accounts that have one. The
// shared test accounts differ; when the account has no DefaultWorkspace the case skips with
// the real API precondition instead of silently dropping the coverage.
func TestAccAliCloudPaiWorkspaceModel_complete9669_omittedWorkspace(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_pai_workspace_model.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudPaiWorkspaceModelMap9669)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return paiworkspace.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiWorkspaceModel")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tfacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudPaiWorkspaceModelOmittedWorkspaceDependence9669)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			preCheckPaiWorkspaceDefaultWorkspace(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"model_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"model_name":   name,
						"workspace_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"accessibility": "PUBLIC",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"accessibility": "PUBLIC",
						"workspace_id":  acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func configurePaiWorkspaceDefaultWorkspaceClient(expectedRegion string, configure func() error, meta func() interface{}) (*client.AliyunClient, error) {
	if err := configure(); err != nil {
		return nil, fmt.Errorf("configuring the provider for the PAI Workspace default workspace read: %w", err)
	}
	rawMeta := meta()
	cli, ok := rawMeta.(*client.AliyunClient)
	if !ok || cli == nil {
		return nil, fmt.Errorf("reading the PAI Workspace default workspace client: unexpected provider meta %T", rawMeta)
	}
	if cli.RegionId != expectedRegion {
		return nil, fmt.Errorf("PAI Workspace default workspace client region mismatch: configured %s, current test region %s", cli.RegionId, expectedRegion)
	}
	return cli, nil
}

func paiWorkspaceDefaultWorkspaceID(response map[string]interface{}) (string, error) {
	id, ok := response["WorkspaceId"].(string)
	if !ok || strings.TrimSpace(id) == "" {
		return "", fmt.Errorf("GetDefaultWorkspace returned a successful response without a non-empty string WorkspaceId: %v", response)
	}
	return id, nil
}

func isPaiWorkspaceDefaultWorkspaceNotExist(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "Default workspace not exist") || strings.Contains(err.Error(), "100400020"))
}

func preCheckPaiWorkspaceDefaultWorkspace(t *testing.T) {
	expectedRegion := os.Getenv("ALICLOUD_REGION")
	cli, err := configurePaiWorkspaceDefaultWorkspaceClient(expectedRegion, func() error {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			return fmt.Errorf("%v", diagnostics)
		}
		return nil
	}, acctest.Provider.Meta)
	if err != nil {
		t.Fatalf("preparing the PAI Workspace default workspace precheck: %v", err)
	}
	response, err := cli.RoaGetNoRetry("AIWorkSpace", "2021-02-04", "/api/v1/defaultWorkspaces", map[string]*string{}, nil, nil)
	if err != nil {
		if isPaiWorkspaceDefaultWorkspaceNotExist(err) {
			t.Skipf("Skipping omitted workspace_id case: the test account has no PAI Workspace DefaultWorkspace in region %s: %v", cli.RegionId, err)
		}
		t.Fatalf("reading the PAI Workspace default workspace in region %s: %v", cli.RegionId, err)
	}
	if _, err := paiWorkspaceDefaultWorkspaceID(response); err != nil {
		t.Fatalf("reading the PAI Workspace default workspace in region %s: %v", cli.RegionId, err)
	}
}

func TestUnitPaiWorkspaceDefaultWorkspaceResponse(t *testing.T) {
	testCases := []struct {
		name     string
		response map[string]interface{}
		wantID   string
		wantErr  bool
	}{
		{name: "valid workspace", response: map[string]interface{}{"WorkspaceId": "ws-123"}, wantID: "ws-123"},
		{name: "missing workspace id", response: map[string]interface{}{}, wantErr: true},
		{name: "nil workspace id", response: map[string]interface{}{"WorkspaceId": nil}, wantErr: true},
		{name: "empty workspace id", response: map[string]interface{}{"WorkspaceId": ""}, wantErr: true},
		{name: "blank workspace id", response: map[string]interface{}{"WorkspaceId": "  "}, wantErr: true},
		{name: "wrong workspace id type", response: map[string]interface{}{"WorkspaceId": 123}, wantErr: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			id, err := paiWorkspaceDefaultWorkspaceID(tc.response)
			if (err != nil) != tc.wantErr {
				t.Fatalf("expected error=%t, got %v", tc.wantErr, err)
			}
			if id != tc.wantID {
				t.Fatalf("expected workspace id %q, got %q", tc.wantID, id)
			}
		})
	}
}

func TestUnitPaiWorkspaceDefaultWorkspaceErrorClassification(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		wantSkip bool
	}{
		{name: "no default workspace message", err: errors.New("Default workspace not exist"), wantSkip: true},
		{name: "no default workspace code", err: errors.New("code: 100400020"), wantSkip: true},
		{name: "permission error", err: errors.New("NoPermission"), wantSkip: false},
		{name: "empty error", err: nil, wantSkip: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isPaiWorkspaceDefaultWorkspaceNotExist(tc.err); got != tc.wantSkip {
				t.Fatalf("expected skip=%t, got %t", tc.wantSkip, got)
			}
		})
	}
}

func TestUnitPaiWorkspaceDefaultWorkspaceClientConfiguration(t *testing.T) {
	testCases := []struct {
		name             string
		initialRegion    string
		configuredRegion string
		currentRegion    string
		configureErr     error
		nilMeta          bool
		wantErr          string
	}{
		{
			name:             "stale meta is reconfigured to current region",
			initialRegion:    "cn-shenzhen",
			configuredRegion: "cn-hangzhou",
			currentRegion:    "cn-hangzhou",
		},
		{
			name:             "current meta is still reconfigured",
			initialRegion:    "cn-hangzhou",
			configuredRegion: "cn-hangzhou",
			currentRegion:    "cn-hangzhou",
		},
		{
			name:             "region mismatch is rejected",
			initialRegion:    "cn-shenzhen",
			configuredRegion: "cn-shenzhen",
			currentRegion:    "cn-hangzhou",
			wantErr:          "region mismatch",
		},
		{
			name:             "configure failure is returned",
			initialRegion:    "cn-shenzhen",
			configuredRegion: "cn-hangzhou",
			currentRegion:    "cn-hangzhou",
			configureErr:     errors.New("configure failed"),
			wantErr:          "configure failed",
		},
		{
			name:             "nil meta is rejected",
			initialRegion:    "cn-shenzhen",
			configuredRegion: "cn-hangzhou",
			currentRegion:    "cn-hangzhou",
			nilMeta:          true,
			wantErr:          "unexpected provider meta",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			configureCalls := 0
			currentClient := &client.AliyunClient{RegionId: tc.initialRegion}
			cli, err := configurePaiWorkspaceDefaultWorkspaceClient(tc.currentRegion, func() error {
				configureCalls++
				currentClient.RegionId = tc.configuredRegion
				return tc.configureErr
			}, func() interface{} {
				if tc.nilMeta {
					return nil
				}
				return currentClient
			})
			if configureCalls != 1 {
				t.Fatalf("expected exactly one configure call, got %d", configureCalls)
			}
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cli != currentClient || cli.RegionId != tc.currentRegion {
				t.Fatalf("expected current client in region %s, got %#v", tc.currentRegion, cli)
			}
		})
	}
}

func AliCloudPaiWorkspaceModelOmittedWorkspaceDependence9669(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}
`, name)
}

func AliCloudPaiWorkspaceModelBasicDependence9669(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_pai_workspace_workspace" "defaultDI9fsL" {
  description    = "826"
  workspace_name = var.name
  env_types      = ["prod"]
  display_name   = var.name
}


`, name)
}

// Test PaiWorkspace Model. <<< Resource test cases, automatically generated.
