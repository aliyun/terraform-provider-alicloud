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
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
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
			{
				Config: testAccConfig(map[string]interface{}{
					"code_repo_access_token": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_access_token": "token-02",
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
					"description": "desc-03",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":            "desc-03",
						"code_repo_access_token": "token-02",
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
					"code_repo_access_token": "token-03",
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"code_repo_access_token": "token-03",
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

func TestUnitPaiWorkspaceCodeSourceAccessTokenIsSensitive(t *testing.T) {
	token := paiworkspace.ResourcePaiWorkspaceCodeSource().Schema["code_repo_access_token"]
	if token == nil {
		t.Fatal("code_repo_access_token schema is missing")
	}
	if !token.Sensitive {
		t.Fatal("code_repo_access_token must be marked Sensitive")
	}
	if token.DiffSuppressFunc != nil {
		t.Fatal("code_repo_access_token must not suppress diffs; omission is handled as Optional+Computed")
	}
	if token.Type != schema.TypeString || !token.Optional || !token.Computed || token.Required || token.WriteOnly {
		t.Fatalf("code_repo_access_token schema shape changed: type=%v optional=%v computed=%v required=%v writeOnly=%v",
			token.Type, token.Optional, token.Computed, token.Required, token.WriteOnly)
	}
}

func TestUnitPaiWorkspaceCodeSourceAccessTokenRequests(t *testing.T) {
	type capturedRequest struct {
		method string
		path   string
		body   map[string]interface{}
	}

	var mu sync.Mutex
	var requests []capturedRequest
	stored := map[string]interface{}{}
	const codeSourceID = "code-unit-1"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body map[string]interface{}
		if req.Body != nil {
			raw, err := io.ReadAll(req.Body)
			if err != nil {
				t.Errorf("read request body: %v", err)
			}
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Errorf("decode request body: %v", err)
				}
			}
		}
		mu.Lock()
		requests = append(requests, capturedRequest{method: req.Method, path: req.URL.Path, body: body})
		response := map[string]interface{}{"RequestId": "unit-request"}
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/api/v1/codesources":
			stored = map[string]interface{}{"CodeSourceId": codeSourceID}
			for key, value := range body {
				stored[key] = value
			}
			response["CodeSourceId"] = codeSourceID
		case req.Method == http.MethodPut && req.URL.Path == "/api/v1/codesources/"+codeSourceID:
			replaced := map[string]interface{}{"CodeSourceId": codeSourceID}
			for key, value := range body {
				replaced[key] = value
			}
			stored = replaced
			response["CodeSourceId"] = codeSourceID
		case req.Method == http.MethodGet && req.URL.Path == "/api/v1/codesources/"+codeSourceID:
			for key, value := range stored {
				response[key] = value
			}
		case req.Method == http.MethodDelete:
			stored = map[string]interface{}{}
		}
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
	defer server.Close()

	cli := paiWorkspaceCodeSourceUnitTestClient(t, server)
	r := paiworkspace.ResourcePaiWorkspaceCodeSource()
	ctx := context.Background()

	requestCount := func() int {
		mu.Lock()
		defer mu.Unlock()
		return len(requests)
	}
	lastRequest := func(method string) capturedRequest {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		for i := len(requests) - 1; i >= 0; i-- {
			if requests[i].method == method {
				return requests[i]
			}
		}
		t.Fatalf("no %s request captured", method)
		return capturedRequest{}
	}
	assertValue := func(body map[string]interface{}, key string, want interface{}) {
		t.Helper()
		got, ok := body[key]
		if !ok {
			t.Fatalf("request body is missing %q: %#v", key, body)
		}
		if got != want {
			t.Fatalf("request body %q = %#v, want %#v", key, got, want)
		}
	}
	assertMissing := func(body map[string]interface{}, key string) {
		t.Helper()
		if value, ok := body[key]; ok {
			t.Fatalf("request body must omit %q, got %#v", key, value)
		}
	}
	priorState := func(token string) *sdkterraform.InstanceState {
		return &sdkterraform.InstanceState{ID: codeSourceID, Attributes: map[string]string{
			"id":                     codeSourceID,
			"workspace_id":           "ws-unit",
			"display_name":           "codesource-unit",
			"code_repo":              "https://github.com/mattn/go-sqlite3.git",
			"mount_path":             "/mnt/code/dir_01/",
			"accessibility":          "PRIVATE",
			"code_repo_access_token": token,
		}}
	}
	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"workspace_id":  "ws-unit",
			"display_name":  "codesource-unit",
			"code_repo":     "https://github.com/mattn/go-sqlite3.git",
			"mount_path":    "/mnt/code/dir_01/",
			"accessibility": "PRIVATE",
		}
	}

	// Create sends a configured token and omits the key when the token is not configured.
	createData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"workspace_id":           "ws-unit",
		"display_name":           "codesource-unit",
		"code_repo":              "https://github.com/mattn/go-sqlite3.git",
		"mount_path":             "/mnt/code/dir_01/",
		"accessibility":          "PRIVATE",
		"code_repo_access_token": "token-01",
	})
	if err := r.Create(createData, cli); err != nil {
		t.Fatalf("create with token: %v", err)
	}
	assertValue(lastRequest(http.MethodPost).body, "CodeRepoAccessToken", "token-01")

	createData = schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"workspace_id":  "ws-unit",
		"display_name":  "codesource-unit",
		"code_repo":     "https://github.com/mattn/go-sqlite3.git",
		"mount_path":    "/mnt/code/dir_01/",
		"accessibility": "PRIVATE",
	})
	if err := r.Create(createData, cli); err != nil {
		t.Fatalf("create without token: %v", err)
	}
	assertMissing(lastRequest(http.MethodPost).body, "CodeRepoAccessToken")

	// Removing the token from configuration alone plans no change and sends no update request.
	omittedConfig := baseConfig()
	prior := priorState("token-02")
	requestsBefore := requestCount()
	diff, err := r.Diff(ctx, prior, sdkterraform.NewResourceConfigRaw(omittedConfig), cli)
	if err != nil {
		t.Fatalf("diff for omitted token: %v", err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("omitting code_repo_access_token must not plan a change: %#v", diff)
	}
	if requestCount() != requestsBefore {
		t.Fatalf("omitting code_repo_access_token must not send an update request")
	}

	// Omitting the token while updating another attribute retains and resends the prior token.
	unrelatedConfig := baseConfig()
	unrelatedConfig["description"] = "desc-03"
	prior = priorState("token-02")
	diff, err = r.Diff(ctx, prior, sdkterraform.NewResourceConfigRaw(unrelatedConfig), cli)
	if err != nil {
		t.Fatalf("diff for unrelated update: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatalf("expected a plan for the unrelated description update")
	}
	next, diags := r.Apply(ctx, prior, diff, cli)
	if diags.HasError() {
		t.Fatalf("apply unrelated update: %v", diags)
	}
	updateBody := lastRequest(http.MethodPut).body
	assertValue(updateBody, "Description", "desc-03")
	assertValue(updateBody, "CodeRepoAccessToken", "token-02")
	if got := next.Attributes["code_repo_access_token"]; got != "token-02" {
		t.Fatalf("state code_repo_access_token = %q, want %q", got, "token-02")
	}
	again, err := r.Diff(ctx, next, sdkterraform.NewResourceConfigRaw(unrelatedConfig), cli)
	if err != nil {
		t.Fatalf("diff after unrelated update: %v", err)
	}
	if again != nil && !again.Empty() {
		t.Fatalf("omitted token configuration did not converge: %#v", again)
	}

	// An explicit empty string is interpreted as unset for this Optional+Computed
	// sensitive field: it plans no change, sends no update and keeps the prior token.
	emptyConfig := baseConfig()
	emptyConfig["code_repo_access_token"] = ""
	prior = priorState("token-02")
	requestsBefore = requestCount()
	diff, err = r.Diff(ctx, prior, sdkterraform.NewResourceConfigRaw(emptyConfig), cli)
	if err != nil {
		t.Fatalf("diff for explicit empty token: %v", err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("explicit empty code_repo_access_token must be treated as unset: %#v", diff)
	}
	if requestCount() != requestsBefore {
		t.Fatalf("explicit empty code_repo_access_token must not send an update request")
	}

	// An explicit empty string combined with an unrelated update keeps and resends the prior token.
	emptyUnrelatedConfig := baseConfig()
	emptyUnrelatedConfig["code_repo_access_token"] = ""
	emptyUnrelatedConfig["description"] = "desc-04"
	prior = priorState("token-02")
	diff, err = r.Diff(ctx, prior, sdkterraform.NewResourceConfigRaw(emptyUnrelatedConfig), cli)
	if err != nil {
		t.Fatalf("diff for empty token with unrelated update: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatalf("expected a plan for the unrelated description update with empty token")
	}
	if _, diags = r.Apply(ctx, prior, diff, cli); diags.HasError() {
		t.Fatalf("apply unrelated update with empty token: %v", diags)
	}
	updateBody = lastRequest(http.MethodPut).body
	assertValue(updateBody, "Description", "desc-04")
	assertValue(updateBody, "CodeRepoAccessToken", "token-02")

	// Changing the token to another non-empty value sends the new token.
	rotatedConfig := baseConfig()
	rotatedConfig["code_repo_access_token"] = "token-03"
	prior = priorState("token-02")
	diff, err = r.Diff(ctx, prior, sdkterraform.NewResourceConfigRaw(rotatedConfig), cli)
	if err != nil {
		t.Fatalf("diff for rotated token: %v", err)
	}
	if diff == nil || diff.Empty() {
		t.Fatalf("expected a plan for the rotated token")
	}
	next, diags = r.Apply(ctx, prior, diff, cli)
	if diags.HasError() {
		t.Fatalf("apply rotated token: %v", diags)
	}
	updateBody = lastRequest(http.MethodPut).body
	assertValue(updateBody, "CodeRepoAccessToken", "token-03")
	if next.ID != codeSourceID {
		t.Fatalf("rotated token must keep the same code source ID, got %q", next.ID)
	}
	if got := next.Attributes["code_repo_access_token"]; got != "token-03" {
		t.Fatalf("state code_repo_access_token = %q, want %q", got, "token-03")
	}
}

func paiWorkspaceCodeSourceUnitTestClient(t *testing.T, server *httptest.Server) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountId:            "1234567890123456",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	cli, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("paiworkspace", endpoint)
	endpoints.Store("aiworkspace", endpoint)
	return cli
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
