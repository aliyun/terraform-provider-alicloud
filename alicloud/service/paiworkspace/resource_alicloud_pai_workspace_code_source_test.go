package paiworkspace_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiworkspace"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

// Test PaiWorkspace CodeSource. >>> Resource test cases, automatically generated.
// Case TestCodeSource 9010
func TestAccAliCloudPaiWorkspaceCodeSource_basic9010(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_pai_workspace_code_source.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudPaiWorkspaceCodeSourceMap9010)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return paiworkspace.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiWorkspaceCodeSource")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1, 999)
	name := fmt.Sprintf("tf_testacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudPaiWorkspaceCodeSourceBasicDependence9010)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shenzhen"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"mount_path":             "/mnt/code/dir_01/",
					"code_repo":              "https://github.com/mattn/go-sqlite3.git",
					"description":            "desc-01",
					"code_repo_access_token": "token-01",
					"accessibility":          "PRIVATE",
					"display_name":           "codesource-test-01",
					"workspace_id":           "${alicloud_pai_workspace_workspace.defaultgklBnM.id}",
					"code_branch":            "master",
					"code_repo_user_name":    "user-01",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mount_path":             "/mnt/code/dir_01/",
						"code_repo":              "https://github.com/mattn/go-sqlite3.git",
						"description":            "desc-01",
						"code_repo_access_token": "token-01",
						"accessibility":          "PRIVATE",
						"display_name":           "codesource-test-01",
						"workspace_id":           acctest.CHECKSET,
						"code_branch":            "master",
						"code_repo_user_name":    "user-01",
						"clone_type":             "0",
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
					"mount_path":             "/mnt/code/dir_02/",
					"code_repo":              "https://github.com/mattn-02/go-sqlite3.git",
					"description":            "desc-02",
					"code_repo_access_token": "token-02",
					"display_name":           "codesource-test-02",
					"code_branch":            "master-02",
					"code_repo_user_name":    "user-02",
					"code_commit":            "0",
					"clone_type":             "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mount_path":             "/mnt/code/dir_02/",
						"code_repo":              "https://github.com/mattn-02/go-sqlite3.git",
						"description":            "desc-02",
						"code_repo_access_token": "token-02",
						"display_name":           "codesource-test-02",
						"code_branch":            "master-02",
						"code_repo_user_name":    "user-02",
						"code_commit":            "0",
						"clone_type":             "1",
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
					"code_commit":   "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"accessibility": "PUBLIC",
						"code_commit":   "1",
						"clone_type":    "1",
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
					"clone_type": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"clone_type": "0",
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

var AlicloudPaiWorkspaceCodeSourceMap9010 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func TestAccAliCloudPaiWorkspaceCodeSource_cloneTypeCreate(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceOne := "alicloud_pai_workspace_code_source.create_one"
	resourceZero := "alicloud_pai_workspace_code_source.create_zero"
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceOne, &v, func() interface{} {
		return paiworkspace.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiWorkspaceCodeSource")
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testacccs%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shenzhen"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspaceCodeSourceCloneTypeCreateConfig(name, rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceOne, "clone_type", "1"),
					resource.TestCheckResourceAttr(resourceOne, "display_name", fmt.Sprintf("codesource-ct-one-%d", rand)),
					resource.TestCheckResourceAttr(resourceZero, "clone_type", "0"),
					resource.TestCheckResourceAttr(resourceZero, "display_name", fmt.Sprintf("codesource-ct-zero-%d", rand)),
				),
			},
			{
				ResourceName:            resourceOne,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				ResourceName:            resourceZero,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func testAccPaiWorkspaceCodeSourceCloneTypeCreateConfig(name string, rand int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = "for-pop-test"
  display_name   = "CodeSourceTest_%d"
  workspace_name = var.name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_code_source" "create_one" {
  mount_path             = "/mnt/code/dir_01/"
  code_repo              = "https://github.com/mattn/go-sqlite3.git"
  description            = "desc-clone-one"
  code_repo_access_token = "token-01"
  accessibility          = "PRIVATE"
  display_name           = "codesource-ct-one-%d"
  workspace_id           = alicloud_pai_workspace_workspace.default.id
  code_branch            = "master"
  code_repo_user_name    = "user-01"
  clone_type             = 1
}

resource "alicloud_pai_workspace_code_source" "create_zero" {
  mount_path             = "/mnt/code/dir_02/"
  code_repo              = "https://github.com/mattn-02/go-sqlite3.git"
  description            = "desc-clone-zero"
  code_repo_access_token = "token-02"
  accessibility          = "PRIVATE"
  display_name           = "codesource-ct-zero-%d"
  workspace_id           = alicloud_pai_workspace_workspace.default.id
  code_branch            = "master-02"
  code_repo_user_name    = "user-02"
  clone_type             = 0
}
`, name, rand, rand, rand)
}

func AlicloudPaiWorkspaceCodeSourceBasicDependence9010(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_pai_workspace_workspace" "defaultgklBnM" {
  description    = "for-pop-test"
  display_name   = "CodeSourceTest_1732796226"
  workspace_name = var.name
  env_types      = ["prod"]
}


`, name)
}

func paiWorkspaceCodeSourceUnitResource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, registration := range paiworkspace.ServicePackage().SDKResources {
		if registration.TypeName == "alicloud_pai_workspace_code_source" {
			return registration.Factory()
		}
	}
	t.Fatal("alicloud_pai_workspace_code_source is not registered")
	return nil
}

func paiWorkspaceCodeSourceUnitRawConfig(r *schema.Resource, attrs map[string]interface{}) cty.Value {
	schemaType := r.CoreConfigSchema().ImpliedType()
	values := make(map[string]cty.Value, len(schemaType.AttributeTypes()))
	for name, attrType := range schemaType.AttributeTypes() {
		values[name] = cty.NullVal(attrType)
	}
	for key, value := range attrs {
		switch typed := value.(type) {
		case string:
			values[key] = cty.StringVal(typed)
		case int:
			values[key] = cty.NumberIntVal(int64(typed))
		}
	}
	return cty.ObjectVal(values)
}

func newPaiWorkspaceCodeSourceUnitClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-ak").SetAccessKeySecret("test-sk"))
	require.NoError(t, err)
	var endpoints, signVersion sync.Map
	c, err := client.NewClient(&config.Config{
		AccessKey:            "test-ak",
		SecretKey:            "test-sk",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            &endpoints,
		SignVersion:          &signVersion,
		SkipRegionValidation: true,
	})
	require.NoError(t, err)
	endpoints.Store("aiworkspace", endpoint)
	return c
}

// TestUnitAliCloudPaiWorkspaceCodeSourceCloneTypeCreate pins the CreateCodeSource
// request body on the wire: an explicit clone_type (including 0) must be sent as
// CloneType with the configured value, while an omitted argument must leave the
// key absent. The Get response deliberately returns a different value for the
// explicit-zero case so state is shown to come from the response, not the config.
func TestUnitAliCloudPaiWorkspaceCodeSourceCloneTypeCreate(t *testing.T) {
	r := paiWorkspaceCodeSourceUnitResource(t)
	intPtr := func(v int) *int { return &v }
	for _, tc := range []struct {
		name          string
		configured    *int
		remoteClone   int
		wantInRequest bool
		wantValue     int
	}{
		{"omits_when_unset", nil, 0, false, 0},
		{"sends_explicit_zero", intPtr(0), 1, true, 0},
		{"sends_explicit_one", intPtr(1), 1, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var createBody map[string]interface{}
			var mu sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch request.Method + " " + request.URL.Path {
				case "POST /api/v1/codesources":
					body, err := io.ReadAll(request.Body)
					if err != nil {
						t.Error(err)
					}
					decoded := make(map[string]interface{})
					if err := json.Unmarshal(body, &decoded); err != nil {
						t.Errorf("CreateCodeSource body is not JSON: %s", body)
					}
					createBody = decoded
					fmt.Fprint(w, `{"CodeSourceId":"code-1","RequestId":"req-create"}`)
				case "GET /api/v1/codesources/code-1":
					fmt.Fprintf(w, `{"Accessibility":"PRIVATE","CloneType":%d,"CodeBranch":"master","CodeRepo":"https://example.invalid/repo.git","CodeSourceId":"code-1","Description":"desc","DisplayName":"cs-1","MountPath":"/mnt/code/","WorkspaceId":"ws-1","RequestId":"req-get"}`, tc.remoteClone)
				default:
					t.Errorf("unexpected request %s %s", request.Method, request.URL.Path)
					http.NotFound(w, request)
				}
			}))
			defer server.Close()

			endpoint := strings.TrimPrefix(server.URL, "http://")
			cli := newPaiWorkspaceCodeSourceUnitClient(t, endpoint)
			attrs := map[string]interface{}{
				"workspace_id":  "ws-1",
				"display_name":  "cs-1",
				"code_repo":     "https://example.invalid/repo.git",
				"mount_path":    "/mnt/code/",
				"accessibility": "PRIVATE",
			}
			if tc.configured != nil {
				attrs["clone_type"] = *tc.configured
			}
			resourceConfig := sdkterraform.NewResourceConfigRaw(attrs)
			diff, err := r.Diff(context.Background(), nil, resourceConfig, cli)
			require.NoError(t, err)
			diff.RawConfig = paiWorkspaceCodeSourceUnitRawConfig(r, attrs)
			state, diags := r.Apply(context.Background(), nil, diff, cli)
			require.False(t, diags.HasError(), "%v", diags)

			mu.Lock()
			body := createBody
			mu.Unlock()
			require.NotNil(t, body)
			require.Equal(t, "ws-1", body["WorkspaceId"])
			if tc.wantInRequest {
				require.Contains(t, body, "CloneType")
				require.Equal(t, float64(tc.wantValue), body["CloneType"])
			} else {
				require.NotContains(t, body, "CloneType")
			}
			require.Equal(t, fmt.Sprintf("%d", tc.remoteClone), state.Attributes["clone_type"])
		})
	}
}

// Test PaiWorkspace CodeSource. <<< Resource test cases, automatically generated.
