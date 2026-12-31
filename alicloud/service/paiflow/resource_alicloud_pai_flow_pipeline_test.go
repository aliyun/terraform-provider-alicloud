package paiflow_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/paiflow"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test PaiFlow Pipeline. >>> Resource test cases, automatically generated.
// Case Case02 10139
func TestAccAliCloudPaiFlowPipeline_basic10139(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_pai_flow_pipeline.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudPaiFlowPipelineMap10139)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return paiflow.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiFlowPipeline")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccpaiflow%d", rand)
	pipelineIdentifier := fmt.Sprintf("my_pipeline%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudPaiFlowPipelineBasicDependence10139)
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
					"workspace_id": "${alicloud_pai_workspace_workspace.defaultWjQD1e.id}",
					"manifest":     paiFlowPipelineManifest(pipelineIdentifier, "https://service.cn-hangzhou.maxcompute.aliyun.com/api"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"workspace_id": acctest.CHECKSET,
						"manifest":     acctest.CHECKSET,
					}),
					paiFlowPipelineStateManifestMatchesService(),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Re-applying the unchanged configuration must be a no-op: the manifest
				// read back from the service carries a server-managed metadata.uuid and
				// must not leave a diff.
				Config: testAccConfig(map[string]interface{}{
					"manifest": paiFlowPipelineManifest(pipelineIdentifier, "https://service.cn-hangzhou.maxcompute.aliyun.com/api"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"manifest": acctest.CHECKSET,
					}),
					paiFlowPipelineStateManifestMatchesService(),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Formatting-only manifest differences (quotes and key order) must not
				// produce a plan diff.
				Config: testAccConfig(map[string]interface{}{
					"manifest": paiFlowPipelineManifestReformatted(pipelineIdentifier, "https://service.cn-hangzhou.maxcompute.aliyun.com/api"),
				}),
				PlanOnly: true,
			},
			{
				// A semantically different manifest must still be detected and updated,
				// then converge after the service refreshes metadata.uuid again.
				Config: testAccConfig(map[string]interface{}{
					"manifest": paiFlowPipelineManifest(pipelineIdentifier, "https://service.cn-hangzhou.maxcompute.aliyun.com/api/v2"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"manifest": acctest.REGEXMATCH + "api/v2",
					}),
					paiFlowPipelineStateManifestMatchesService(),
				),
			},
			{
				// The state after the first semantic update must round-trip through a
				// standalone import before the next update.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// A top-level metadata.uuid supplied in the configuration is removed
				// before submitting, so the update succeeds and converges.
				Config: testAccConfig(map[string]interface{}{
					"manifest": paiFlowPipelineManifestWithTopLevelUUID(pipelineIdentifier, "https://service.cn-hangzhou.maxcompute.aliyun.com/api/v3"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"manifest": acctest.REGEXMATCH + "api/v3",
					}),
					paiFlowPipelineStateManifestMatchesService(),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// Importing the resource into a state without the target must plan
				// no changes against the current configuration.
				ResourceName:    resourceId,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
			},
		},
	})
}

func TestAccAliCloudPaiFlowPipeline_basic10139_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_pai_flow_pipeline.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudPaiFlowPipelineMap10139)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return paiflow.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribePaiFlowPipeline")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccpaiflow%d", rand)
	pipelineIdentifier := fmt.Sprintf("my_pipeline%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudPaiFlowPipelineBasicDependence10139)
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
					"workspace_id": "${alicloud_pai_workspace_workspace.defaultWjQD1e.id}",
					"manifest":     paiFlowPipelineManifest(pipelineIdentifier, "https://service.cn-hangzhou.maxcompute.aliyun.com/api"),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"workspace_id": acctest.CHECKSET,
						"manifest":     acctest.CHECKSET,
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

func paiFlowPipelineManifest(identifier, endpoint string) string {
	return `apiVersion: \"core/v1\"\nmetadata:\n  provider: \"` + "${data.alicloud_account.default.id}" + `\"\n  version: \"v1\"\n  identifier: \"` + identifier + `\"\n  name: \"source-transform\"\n  annotations: {}\n  labels: {}\nspec:\n  inputs:\n    artifacts: []\n    parameters:\n    - name: \"execution_maxcompute\"\n      type: \"Map\"\n      value:\n        spec:\n          endpoint: \"` + endpoint + `\"\n          odpsProject: \"test_i****\"\n  outputs:\n    artifacts: []\n    parameters: []\n  arguments:\n    artifacts: []\n    parameters: []\n  dependencies: []\n  initContainers: []\n  sideCarContainers: []\n  pipelines:\n  - apiVersion: \"core/v1\"\n    metadata:\n      provider: \"pai\"\n      version: \"v1\"\n      identifier: \"data_source\"\n      name: \"data-source\"\n      uuid: \"2ftahdnzcod2rt6u9q\"\n      displayName: \"读数据表-1\"\n      annotations: {}\n      labels: {}\n    spec:\n      inputs:\n        artifacts: []\n        parameters: []\n      outputs:\n        artifacts: []\n        parameters: []\n      arguments:\n        artifacts: []\n        parameters:\n        - name: \"inputTableName\"\n          value: \"pai_online_project.wumai_data\"\n        - name: \"execution\"\n          from: \"{{inputs.parameters.execution_maxcompute}}\"\n      dependencies: []\n      initContainers: []\n      sideCarContainers: []\n      pipelines: []\n      volumes: []\n  - apiVersion: \"core/v1\"\n    metadata:\n      provider: \"pai\"\n      version: \"v1\"\n      identifier: \"type_transform\"\n      name: \"type-transform\"\n      uuid: \"gacnnnl4ksvbabfh6l\"\n      displayName: \"类型转换-1\"\n      annotations: {}\n      labels: {}\n    spec:\n      inputs:\n        artifacts: []\n        parameters: []\n      outputs:\n        artifacts: []\n        parameters: []\n      arguments:\n        artifacts:\n        - name: \"inputTable\"\n          from: \"{{pipelines.data_source.outputs.artifacts.outputTable}}\"\n        parameters:\n        - name: \"cols_to_double\"\n          value: \"time,hour,pm2,pm10,so2,co,no2\"\n        - name: \"execution\"\n          from: \"{{inputs.parameters.execution_maxcompute}}\"\n      dependencies:\n      - \"data_source\"\n      initContainers: []\n      sideCarContainers: []\n      pipelines: []\n      volumes: []\n  volumes: []`
}

func paiFlowPipelineManifestReformatted(identifier, endpoint string) string {
	manifest := paiFlowPipelineManifest(identifier, endpoint)
	manifest = strings.Replace(manifest, `apiVersion: \"core/v1\"`, `apiVersion: core/v1`, 1)
	manifest = strings.Replace(manifest, `  annotations: {}\n  labels: {}`, `  labels: {}\n  annotations: {}`, 1)
	return manifest
}

func paiFlowPipelineManifestWithTopLevelUUID(identifier, endpoint string) string {
	manifest := paiFlowPipelineManifest(identifier, endpoint)
	return strings.Replace(manifest,
		`  annotations: {}\n  labels: {}\nspec:`,
		`  uuid: \"client-supplied-uuid\"\n  annotations: {}\n  labels: {}\nspec:`, 1)
}

func paiFlowPipelineStateManifestMatchesService() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources["alicloud_pai_flow_pipeline.default"]
		if !ok {
			return fmt.Errorf("resource alicloud_pai_flow_pipeline.default not found in state")
		}
		service := paiflow.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		objectRaw, err := service.DescribePaiFlowPipeline(rs.Primary.ID)
		if err != nil {
			return err
		}
		serviceManifest, _ := objectRaw["Manifest"].(string)
		if serviceManifest == "" {
			return fmt.Errorf("DescribePaiFlowPipeline returned an empty manifest for %s", rs.Primary.ID)
		}
		if got := rs.Primary.Attributes["manifest"]; got != serviceManifest {
			return fmt.Errorf("state manifest differs from the service manifest: state=%q service=%q", got, serviceManifest)
		}
		return nil
	}
}

const unitPaiFlowPipelineManifest = `apiVersion: "core/v1"
metadata:
  provider: "1326689413370000"
  version: "v1"
  identifier: "my_pipeline"
  name: "source-transform"
  annotations: {}
  labels: {}
spec:
  inputs:
    artifacts: []
    parameters:
    - name: "execution_maxcompute"
      type: "Map"
      value:
        spec:
          endpoint: "https://maxcompute.example.invalid/api"
          odpsProject: "test_i****"
  pipelines:
  - apiVersion: "core/v1"
    metadata:
      provider: "pai"
      version: "v1"
      identifier: "data_source"
      name: "data-source"
      uuid: "2ftahdnzcod2rt6u9q"
    spec:
      arguments:
        parameters:
        - name: "inputTableName"
          value: "pai_online_project.wumai_data"
`

const unitPaiFlowPipelineServerManifest = `apiVersion: core/v1
metadata:
  name: source-transform
  provider: "1326689413370000"
  identifier: my_pipeline
  version: "v1"
  uuid: "somvzo58m3yn0uv5qo"
  annotations: {}
  labels: {}
spec:
  pipelines:
  - apiVersion: core/v1
    metadata:
      name: data-source
      provider: pai
      identifier: data_source
      version: "v1"
      uuid: "2ftahdnzcod2rt6u9q"
    spec:
      arguments:
        parameters:
        - name: "inputTableName"
          value: "pai_online_project.wumai_data"
  inputs:
    artifacts: []
    parameters:
    - name: "execution_maxcompute"
      type: "Map"
      value:
        spec:
          endpoint: "https://maxcompute.example.invalid/api"
          odpsProject: "test_i****"
`

func TestUnitPaiFlowPipelineManifestDiffSuppressFunc(t *testing.T) {
	diffSuppress := paiflow.ResourcePaiFlowPipeline().Schema["manifest"].DiffSuppressFunc
	if diffSuppress == nil {
		t.Fatal("manifest schema should define DiffSuppressFunc")
	}

	cases := []struct {
		name string
		old  string
		new  string
		want bool
	}{
		{
			name: "identical manifests",
			old:  unitPaiFlowPipelineManifest,
			new:  unitPaiFlowPipelineManifest,
			want: true,
		},
		{
			name: "server normalized manifest with injected top-level uuid",
			old:  unitPaiFlowPipelineServerManifest,
			new:  unitPaiFlowPipelineManifest,
			want: true,
		},
		{
			name: "server refreshed top-level uuid",
			old:  strings.Replace(unitPaiFlowPipelineServerManifest, "somvzo58m3yn0uv5qo", "r56wsfkhxejlvycw1u", 1),
			new:  unitPaiFlowPipelineServerManifest,
			want: true,
		},
		{
			name: "format and quote differences",
			old:  unitPaiFlowPipelineManifest,
			new:  strings.Replace(unitPaiFlowPipelineManifest, `type: "Map"`, "type: Map", 1),
			want: true,
		},
		{
			name: "semantic manifest change",
			old:  unitPaiFlowPipelineServerManifest,
			new:  strings.Replace(unitPaiFlowPipelineManifest, `https://maxcompute.example.invalid/api"`, `https://maxcompute.example.invalid/api/v2"`, 1),
			want: false,
		},
		{
			name: "nested pipeline uuid change is not server managed",
			old:  unitPaiFlowPipelineServerManifest,
			new:  strings.Replace(unitPaiFlowPipelineManifest, "2ftahdnzcod2rt6u9q", "changednesteduuid0001", 1),
			want: false,
		},
		{
			name: "server injected metadata with only uuid matches metadata-less configuration",
			old:  "apiVersion: core/v1\nmetadata:\n  uuid: \"srv-only-uuid\"\nspec:\n  x: 1\n",
			new:  "apiVersion: core/v1\nspec:\n  x: 1\n",
			want: true,
		},
		{
			name: "server injected metadata with only uuid matches empty metadata configuration",
			old:  "apiVersion: core/v1\nmetadata:\n  uuid: \"srv-only-uuid\"\nspec:\n  x: 1\n",
			new:  "apiVersion: core/v1\nmetadata: {}\nspec:\n  x: 1\n",
			want: true,
		},
		{
			name: "empty metadata matches absent metadata",
			old:  "apiVersion: core/v1\nmetadata: {}\nspec:\n  x: 1\n",
			new:  "apiVersion: core/v1\nspec:\n  x: 1\n",
			want: true,
		},
		{
			name: "whitespace-only old manifest",
			old:  "  \n",
			new:  unitPaiFlowPipelineManifest,
			want: false,
		},
		{
			name: "empty old manifest",
			old:  "",
			new:  unitPaiFlowPipelineManifest,
			want: false,
		},
		{
			name: "empty new manifest",
			old:  unitPaiFlowPipelineManifest,
			new:  "",
			want: false,
		},
		{
			name: "both manifests empty",
			old:  "",
			new:  "",
			want: true,
		},
		{
			name: "invalid old manifest",
			old:  "apiVersion: [",
			new:  unitPaiFlowPipelineManifest,
			want: false,
		},
		{
			name: "invalid new manifest",
			old:  unitPaiFlowPipelineManifest,
			new:  "apiVersion: [",
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := diffSuppress("manifest", tc.old, tc.new, nil); got != tc.want {
				t.Fatalf("manifest DiffSuppressFunc() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitPaiFlowPipelineManifestStateFunc(t *testing.T) {
	stateFunc := paiflow.ResourcePaiFlowPipeline().Schema["manifest"].StateFunc
	if stateFunc == nil {
		t.Fatal("manifest schema should define StateFunc")
	}

	topLevelUUIDManifest := paiFlowPipelineManifestWithClientTopLevelUUID()

	cases := []struct {
		name     string
		in       string
		want     string
		rawEqual bool
	}{
		{
			name: "canonicalizes manifest without server-managed fields",
			in:   unitPaiFlowPipelineManifest,
			want: unitPaiFlowPipelineManifest,
		},
		{
			name: "removes top-level metadata uuid supplied in configuration",
			in:   topLevelUUIDManifest,
			want: unitPaiFlowPipelineManifest,
		},
		{
			name: "removes server-injected top-level uuid and keeps nested pipeline uuid",
			in:   unitPaiFlowPipelineServerManifest,
			want: unitPaiFlowPipelineManifest,
		},
		{
			name: "drops metadata left empty after removing uuid",
			in:   "apiVersion: \"core/v1\"\nmetadata:\n  uuid: \"client-supplied-uuid\"\nspec:\n  x: 1\n",
			want: "apiVersion: core/v1\nspec:\n  x: 1\n",
		},
		{
			name: "drops empty metadata mapping",
			in:   "apiVersion: core/v1\nmetadata: {}\nspec:\n  x: 1\n",
			want: "apiVersion: core/v1\nspec:\n  x: 1\n",
		},
		{
			name:     "empty manifest",
			in:       "",
			want:     "",
			rawEqual: true,
		},
		{
			name:     "invalid manifest is returned unchanged",
			in:       "apiVersion: [",
			want:     "apiVersion: [",
			rawEqual: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := stateFunc(tc.in)
			if tc.rawEqual {
				if got != tc.want {
					t.Fatalf("manifest StateFunc() = %q, want %q", got, tc.want)
				}
				return
			}
			equal, err := helper.CompareYamlTemplateAreEquivalent(got, tc.want)
			if err != nil {
				t.Fatalf("manifest StateFunc() output %q cannot be compared: %v", got, err)
			}
			if !equal {
				t.Fatalf("manifest StateFunc() = %q, want semantically %q", got, tc.want)
			}
		})
	}
}

func TestUnitPaiFlowPipelineManifestRequestDropsServerManagedUUID(t *testing.T) {
	r := paiflow.ResourcePaiFlowPipeline()
	recorded := make([]paiFlowPipelineUnitRequest, 0, 3)
	apiClient := newPaiFlowPipelineUnitClient(t, &recorded)
	configured := paiFlowPipelineManifestWithClientTopLevelUUID()
	workspaceId := "workspace-unit-test"

	createData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"workspace_id": workspaceId,
		"manifest":     configured,
	})
	if err := r.Create(createData, apiClient); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got := createData.Id(); got != "pipeline-unit-test" {
		t.Fatalf("Create() id = %q, want %q", got, "pipeline-unit-test")
	}
	if got, _ := createData.Get("manifest").(string); got != unitPaiFlowPipelineServerManifest {
		t.Fatalf("Create() stored manifest = %q, want the service manifest %q", got, unitPaiFlowPipelineServerManifest)
	}
	assertPaiFlowPipelineSubmittedManifest(t, recorded, http.MethodPost, "/api/v1/pipelines", workspaceId)

	updateData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"workspace_id": workspaceId,
		"manifest":     configured,
	})
	updateData.SetId("pipeline-unit-test")
	if err := r.Update(updateData, apiClient); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	assertPaiFlowPipelineSubmittedManifest(t, recorded, http.MethodPut, "/api/v1/pipelines/pipeline-unit-test", "")
}

type paiFlowPipelineUnitRequest struct {
	method string
	path   string
	body   map[string]interface{}
}

func newPaiFlowPipelineUnitClient(t *testing.T, recorded *[]paiFlowPipelineUnitRequest) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		var body map[string]interface{}
		if len(bytes.TrimSpace(raw)) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Errorf("unexpected request body %q: %v", raw, err)
			}
		}
		*recorded = append(*recorded, paiFlowPipelineUnitRequest{method: req.Method, path: req.URL.Path, body: body})
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodPost && req.URL.Path == "/api/v1/pipelines":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"PipelineId": "pipeline-unit-test", "RequestId": "unit-create"})
		case req.Method == http.MethodPut && req.URL.Path == "/api/v1/pipelines/pipeline-unit-test":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-update"})
		case req.Method == http.MethodGet && req.URL.Path == "/api/v1/pipelines/pipeline-unit-test":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Manifest":      unitPaiFlowPipelineServerManifest,
				"WorkspaceId":   "workspace-unit-test",
				"GmtCreateTime": "2026-01-01T00:00:00Z",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "200200004", "Message": "pipeline not found", "RequestId": "unit-not-found"})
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
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	apiClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("paiflow", endpoint)
	return apiClient
}

func paiFlowPipelineManifestWithClientTopLevelUUID() string {
	return strings.Replace(unitPaiFlowPipelineManifest, "metadata:\n  provider:", "metadata:\n  uuid: \"client-supplied-uuid\"\n  provider:", 1)
}

func assertPaiFlowPipelineSubmittedManifest(t *testing.T, recorded []paiFlowPipelineUnitRequest, method, path, workspaceId string) {
	t.Helper()
	for _, request := range recorded {
		if request.method != method || request.path != path {
			continue
		}
		if workspaceId != "" {
			if got := request.body["WorkspaceId"]; got != workspaceId {
				t.Fatalf("%s %s body WorkspaceId = %v, want %q", method, path, got, workspaceId)
			}
		}
		submitted, _ := request.body["Manifest"].(string)
		if submitted == "" {
			t.Fatalf("%s %s body has no Manifest: %#v", method, path, request.body)
		}
		if strings.Contains(submitted, "client-supplied-uuid") {
			t.Fatalf("%s %s submitted the client-supplied top-level uuid: %q", method, path, submitted)
		}
		equal, err := helper.CompareYamlTemplateAreEquivalent(submitted, unitPaiFlowPipelineManifest)
		if err != nil {
			t.Fatalf("%s %s submitted manifest cannot be compared: %v", method, path, err)
		}
		if !equal {
			t.Fatalf("%s %s submitted manifest = %q, want %q", method, path, submitted, unitPaiFlowPipelineManifest)
		}
		return
	}
	t.Fatalf("no %s %s request recorded: %#v", method, path, recorded)
}

var AliCloudPaiFlowPipelineMap10139 = map[string]string{
	"create_time": acctest.CHECKSET,
}

func AliCloudPaiFlowPipelineBasicDependence10139(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_account" "default" {
}

resource "alicloud_pai_workspace_workspace" "defaultWjQD1e" {
  description    = "paiflow resource record test"
  display_name   = var.name
  workspace_name = var.name
  env_types      = ["prod"]
}
`, name)
}

// Test PaiFlow Pipeline. <<< Resource test cases, automatically generated.
