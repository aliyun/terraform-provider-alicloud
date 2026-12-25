package paiworkspace_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The only free, self-creatable resource type is the DLC public resource group
// (ResourceType=DLC, Spec={"clusterType":"share"}). MaxCompute needs an existing
// project and DataWorks activation (101000004), and ECS/Lingjun/ACS/FLINK and the
// SelfManaged* clusters are paid or quota bound, so those types are documented but
// not exercised here.
func TestAccAliCloudPaiWorkspaceResource_basic(t *testing.T) {
	// DEBUG prints the provider's sanitized request/response trace so the run log
	// carries the same-version wire evidence for Create, Read and Delete.
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_pai_workspace_resource.default"
	workspaceName := fmt.Sprintf("tfaccpw%d", tfacctest.RandIntRange(10000, 99999))
	resourceName := fmt.Sprintf("tfaccres%d", tfacctest.RandIntRange(10000, 99999))
	replacedName := fmt.Sprintf("tfaccresn%d", tfacctest.RandIntRange(10000, 99999))
	var bindingId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceResourceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspaceResourceConfigBasic(workspaceName, resourceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_id"),
					resource.TestCheckResourceAttr(resourceId, "name", resourceName),
					resource.TestCheckResourceAttr(resourceId, "resource_type", "DLC"),
					resource.TestCheckResourceAttr(resourceId, "env_type", "prod"),
					resource.TestCheckResourceAttr(resourceId, "spec.clusterType", "share"),
					resource.TestCheckResourceAttrSet(resourceId, "group_name"),
					resource.TestCheckResourceAttrSet(resourceId, "is_default"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						bindingId = rs.Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"spec"},
			},
			{
				// An explicit empty group_name is rejected at plan time instead of
				// being sent to the API, written to state and then causing a
				// replacement loop on the next refresh.
				Config:      testAccPaiWorkspaceResourceConfigBasicWithEmptyGroupName(workspaceName, resourceName),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("Invalid empty group_name"),
			},
			{
				// A real share→private transition must update the existing binding,
				// preserve its identity and converge after the provider read-back.
				Config: testAccPaiWorkspaceResourceConfigBasicWithSpec(workspaceName, resourceName, "private"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "spec.clusterType", "private"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource %s not found after spec update", resourceId)
						}
						if bindingId == "" {
							return fmt.Errorf("create identity was not captured")
						}
						if rs.Primary.ID != bindingId {
							return fmt.Errorf("spec update replaced identity: got %q, want %q", rs.Primary.ID, bindingId)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"spec"},
			},
			{
				// Any create-only attribute change (here name) must replace the
				// binding instead of an in-place update.
				Config: testAccPaiWorkspaceResourceConfigBasic(workspaceName, replacedName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "name", replacedName),
					resource.TestCheckResourceAttr(resourceId, "resource_type", "DLC"),
					resource.TestCheckResourceAttr(resourceId, "spec.clusterType", "share"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"spec"},
			},
		},
	})
}

// TestAccAliCloudPaiWorkspaceResource_complete exercises the optional
// group_name/spec removal semantics and proves that deleting the binding alone
// removes it while the parent workspace survives.
func TestAccAliCloudPaiWorkspaceResource_complete(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	resourceId := "alicloud_pai_workspace_resource.default"
	workspaceId := "alicloud_pai_workspace_workspace.default"
	workspaceName := fmt.Sprintf("tfaccpw%d", tfacctest.RandIntRange(10000, 99999))
	resourceName := fmt.Sprintf("tfaccres%d", tfacctest.RandIntRange(10000, 99999))
	groupName := fmt.Sprintf("tfaccgrp%d", tfacctest.RandIntRange(10000, 99999))

	var bindingId string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPaiWorkspaceResourceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccPaiWorkspaceResourceConfigComplete(workspaceName, resourceName, groupName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "resource_id"),
					resource.TestCheckResourceAttr(resourceId, "name", resourceName),
					resource.TestCheckResourceAttr(resourceId, "resource_type", "DLC"),
					resource.TestCheckResourceAttr(resourceId, "env_type", "prod"),
					resource.TestCheckResourceAttr(resourceId, "group_name", groupName),
					resource.TestCheckResourceAttr(resourceId, "spec.clusterType", "share"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok {
							return fmt.Errorf("resource %s not found in state", resourceId)
						}
						bindingId = rs.Primary.ID
						return nil
					},
				),
			},
			{
				// group_name and spec are Optional+Computed: removing them from the
				// configuration keeps the current values instead of planning a change
				// or a replacement. The imported state has not dropped them yet, so
				// this step runs before the import.
				Config: testAccPaiWorkspaceResourceConfigCompleteRequiredOnly(workspaceName, resourceName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "group_name", groupName),
					resource.TestCheckResourceAttr(resourceId, "spec.clusterType", "share"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"spec"},
			},
			{
				// Remove only the binding; the workspace stays. The independent check
				// lists the binding through the API after the provider Delete ran, so
				// a no-op Delete cannot be masked by the later workspace cascade.
				Config: testAccPaiWorkspaceResourceConfigWorkspaceOnly(workspaceName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroy),
					},
				},
				Check: testAccCheckPaiWorkspaceResourceGoneWithParent(&bindingId, workspaceId),
			},
		},
	})
}

type paiWorkspaceResourceCoreRecoveryRecorder struct {
	mu        sync.Mutex
	scenario  string
	recovered bool
	live      bool
	currentId string
	posts     int
	gets      int
	deletes   int
}

func (r *paiWorkspaceResourceCoreRecoveryRecorder) handle(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch {
	case req.Method == http.MethodPost && req.URL.Path == "/api/v1/workspaces/ws-1/resources":
		r.posts++
		if r.posts > 1 {
			r.currentId = "res-2"
		}
		r.live = true
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Resources": []interface{}{map[string]interface{}{"Id": r.currentId}}, "TotalCount": 1})
	case req.Method == http.MethodGet && req.URL.Path == "/api/v1/resources":
		r.gets++
		if !r.recovered {
			r.recovered = true
			if r.scenario == "permission" {
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "100700008", "Message": "No permission"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Resources": []interface{}{}, "TotalCount": 0})
			return
		}
		if !r.live {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Resources": []interface{}{}, "TotalCount": 0})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Resources": []interface{}{map[string]interface{}{
				"Id": r.currentId, "WorkspaceId": "ws-1", "ResourceType": "DLC", "Name": "core_recovery", "EnvType": "prod",
				"GroupName": "core-recovery", "Spec": map[string]interface{}{"clusterType": "share"}, "IsDefault": false, "GmtCreateTime": "2026-01-02T03:04:05Z",
			}},
			"TotalCount": 1,
		})
	case req.Method == http.MethodDelete && req.URL.Path == "/api/v1/workspaces/ws-1/resources":
		r.deletes++
		r.live = false
		_ = json.NewEncoder(w).Encode(map[string]interface{}{})
	default:
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"Code": "NotFound"})
	}
}

func (r *paiWorkspaceResourceCoreRecoveryRecorder) snapshot() (posts, deletes int, live bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.posts, r.deletes, r.live
}

func TestAccAliCloudPaiWorkspaceResource_createCoreRecovery(t *testing.T) {
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	for _, tc := range []struct {
		name         string
		scenario     string
		errorPattern string
	}{
		{name: "permission error", scenario: "permission", errorPattern: "100700008"},
		{name: "complete scan misses binding", scenario: "missing", errorPattern: `(?s)not\s+returned\s+by\s+ListResources`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &paiWorkspaceResourceCoreRecoveryRecorder{scenario: tc.scenario, currentId: "res-1"}
			server := httptest.NewServer(http.HandlerFunc(recorder.handle))
			t.Cleanup(server.Close)
			config := testAccPaiWorkspaceResourceCoreRecoveryConfig(strings.TrimPrefix(server.URL, "http://"))
			resourceId := "alicloud_pai_workspace_resource.default"
			resource.Test(t, resource.TestCase{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
				CheckDestroy: func(s *terraform.State) error {
					posts, deletes, live := recorder.snapshot()
					if posts != 2 || deletes != 2 || live {
						return fmt.Errorf("unexpected final lifecycle: POST=%d DELETE=%d live=%v; want 2/2/false", posts, deletes, live)
					}
					return nil
				},
				Steps: []resource.TestStep{
					{
						Config:      config,
						ExpectError: regexp.MustCompile(tc.errorPattern),
					},
					{
						RefreshState:       true,
						ExpectNonEmptyPlan: true,
						RefreshPlanChecks: resource.RefreshPlanChecks{
							PostRefresh: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
							},
						},
						Check: func(s *terraform.State) error {
							rs, ok := s.RootModule().Resources[resourceId]
							if !ok {
								return fmt.Errorf("confirmed identity was not persisted by Core")
							}
							if !rs.Primary.Tainted {
								return fmt.Errorf("failed Create with a confirmed identity must remain tainted")
							}
							if rs.Primary.ID != "ws-1:DLC:res-1" {
								return fmt.Errorf("state ID = %q, want the confirmed Create identity", rs.Primary.ID)
							}
							posts, deletes, _ := recorder.snapshot()
							if posts != 1 || deletes != 0 {
								return fmt.Errorf("refresh unexpectedly replayed writes: POST=%d DELETE=%d", posts, deletes)
							}
							return nil
						},
					},
					{
						Config: config,
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
							},
						},
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr(resourceId, "id", "ws-1:DLC:res-2"),
							resource.TestCheckResourceAttr(resourceId, "resource_id", "res-2"),
							func(s *terraform.State) error {
								rs := s.RootModule().Resources[resourceId]
								if rs.Primary.Tainted {
									return fmt.Errorf("replacement resource is still tainted")
								}
								posts, deletes, live := recorder.snapshot()
								if posts != 2 || deletes != 1 || !live {
									return fmt.Errorf("unexpected replacement lifecycle: POST=%d DELETE=%d live=%v", posts, deletes, live)
								}
								return nil
							},
						),
					},
					{
						ResourceName:      resourceId,
						ImportState:       true,
						ImportStateVerify: true,
					},
				},
			})
		})
	}
}

func testAccPaiWorkspaceResourceCoreRecoveryConfig(endpoint string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region                 = "cn-hangzhou"
  access_key             = "test-key"
  secret_key             = "test-secret"
  account_id             = "123456789"
  account_type           = "Domestic"
  protocol               = "HTTP"
  skip_region_validation = true
  endpoints {
    aiworkspace = %q
  }
}

resource "alicloud_pai_workspace_resource" "default" {
  workspace_id  = "ws-1"
  resource_type = "DLC"
  name          = "core_recovery"
  env_type      = "prod"
  group_name    = "core-recovery"
  spec = {
    clusterType = "share"
  }
}
`, endpoint)
}

func testAccPaiWorkspaceResourceConfigBasic(workspaceName, resourceName string) string {
	return fmt.Sprintf(`
variable "workspace_name" {
  default = "%s"
}

variable "resource_name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.workspace_name
  workspace_name = var.workspace_name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_resource" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  resource_type = "DLC"
  name          = var.resource_name
  env_type      = "prod"

  spec = {
    clusterType = "share"
  }
}
`, workspaceName, resourceName)
}

func testAccPaiWorkspaceResourceConfigBasicWithEmptyGroupName(workspaceName, resourceName string) string {
	return fmt.Sprintf(`
variable "workspace_name" {
  default = "%s"
}

variable "resource_name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.workspace_name
  workspace_name = var.workspace_name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_resource" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  resource_type = "DLC"
  name          = var.resource_name
  env_type      = "prod"
  group_name    = ""

  spec = {
    clusterType = "share"
  }
}
`, workspaceName, resourceName)
}

func testAccPaiWorkspaceResourceConfigBasicWithSpec(workspaceName, resourceName, clusterType string) string {
	return fmt.Sprintf(`
variable "workspace_name" {
  default = "%s"
}

variable "resource_name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.workspace_name
  workspace_name = var.workspace_name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_resource" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  resource_type = "DLC"
  name          = var.resource_name
  env_type      = "prod"

  spec = {
    clusterType = "%s"
  }
}
`, workspaceName, resourceName, clusterType)
}

func testAccPaiWorkspaceResourceConfigComplete(workspaceName, resourceName, groupName string) string {
	return fmt.Sprintf(`
variable "workspace_name" {
  default = "%s"
}

variable "resource_name" {
  default = "%s"
}

variable "group_name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.workspace_name
  workspace_name = var.workspace_name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_resource" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  resource_type = "DLC"
  name          = var.resource_name
  env_type      = "prod"
  group_name    = var.group_name

  spec = {
    clusterType = "share"
  }
}
`, workspaceName, resourceName, groupName)
}

func testAccPaiWorkspaceResourceConfigCompleteRequiredOnly(workspaceName, resourceName string) string {
	return fmt.Sprintf(`
variable "workspace_name" {
  default = "%s"
}

variable "resource_name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.workspace_name
  workspace_name = var.workspace_name
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_resource" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  resource_type = "DLC"
  name          = var.resource_name
  env_type      = "prod"
}
`, workspaceName, resourceName)
}

func testAccPaiWorkspaceResourceConfigWorkspaceOnly(workspaceName string) string {
	return fmt.Sprintf(`
variable "workspace_name" {
  default = "%s"
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.workspace_name
  workspace_name = var.workspace_name
  env_types      = ["prod"]
}
`, workspaceName)
}

func testAccCheckPaiWorkspaceResourceDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_pai_workspace_resource" {
			continue
		}
		workspaceId, resourceType, resourceId, err := paiWorkspaceResourceTestSplitId(rs.Primary.ID)
		if err != nil {
			return err
		}
		found, err := paiWorkspaceResourceTestExists(client, workspaceId, resourceType, resourceId)
		if err != nil {
			if paiWorkspaceResourceTestIsMissing(err) {
				continue
			}
			return fmt.Errorf("checking destroy of %s: %w", rs.Primary.ID, err)
		}
		if found {
			return fmt.Errorf("PAI workspace resource %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// testAccCheckPaiWorkspaceResourceGoneWithParent proves, through the API, that the
// binding was removed while the parent workspace still exists.
func testAccCheckPaiWorkspaceResourceGoneWithParent(bindingId *string, workspaceResourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if bindingId == nil || *bindingId == "" {
			return fmt.Errorf("binding id was not captured by the create step")
		}
		rs, ok := s.RootModule().Resources[workspaceResourceId]
		if !ok {
			return fmt.Errorf("workspace %s not found in state", workspaceResourceId)
		}
		workspaceId := rs.Primary.ID
		workspacePart, resourceType, resourceId, err := paiWorkspaceResourceTestSplitId(*bindingId)
		if err != nil {
			return err
		}
		if workspacePart != workspaceId {
			return fmt.Errorf("binding workspace %q does not match workspace %q", workspacePart, workspaceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		if err := paiWorkspaceResourceTestWorkspaceExists(client, workspaceId); err != nil {
			return err
		}
		items, err := paiWorkspaceResourceTestList(client, workspaceId, resourceType)
		if err != nil {
			return fmt.Errorf("listing bindings after delete: %w", err)
		}
		if _, found := items[resourceId]; found {
			return fmt.Errorf("binding %s still exists after its delete", *bindingId)
		}
		return nil
	}
}

// paiWorkspaceResourceTestSplitId validates the composite identity before any
// direct API call uses it.
func paiWorkspaceResourceTestSplitId(id string) (string, string, string, error) {
	parts := strings.SplitN(id, ":", 3)
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("invalid composite id %q", id)
	}
	return parts[0], parts[1], parts[2], nil
}

func paiWorkspaceResourceTestWorkspaceExists(client *client.AliyunClient, workspaceId string) error {
	if _, err := client.RoaGet("AIWorkSpace", "2021-02-04", fmt.Sprintf("/api/v1/workspaces/%s", workspaceId), nil, nil, nil); err != nil {
		return fmt.Errorf("workspace %s should still exist: %w", workspaceId, err)
	}
	return nil
}

// paiWorkspaceResourceTestList returns the bindings of one type in the workspace,
// keyed by Id. It paginates with TotalCount and fails when the page budget is
// exhausted instead of treating an unfinished scan as "not found".
func paiWorkspaceResourceTestList(client *client.AliyunClient, workspaceId, resourceType string) (map[string]map[string]interface{}, error) {
	const pageSize = 100
	result := map[string]map[string]interface{}{}
	seen := 0
	maxTotal := 0
	hasTotal := false
	for page := 1; page <= 1000; page++ {
		workspaceVal := workspaceId
		optionVal := "ListResourceByWorkspace"
		typeVal := resourceType
		pageVal := strconv.Itoa(page)
		sizeVal := strconv.Itoa(pageSize)
		query := map[string]*string{
			"WorkspaceId":   &workspaceVal,
			"Option":        &optionVal,
			"ResourceTypes": &typeVal,
			"PageNumber":    &pageVal,
			"PageSize":      &sizeVal,
		}
		response, err := client.RoaGet("AIWorkSpace", "2021-02-04", "/api/v1/resources", query, nil, nil)
		if err != nil {
			return nil, err
		}
		items, _ := response["Resources"].([]interface{})
		if total, ok := paiWorkspaceResourceTestInt(response["TotalCount"]); ok {
			if len(items) > 0 && total < seen+len(items) {
				return nil, fmt.Errorf("listing workspace %s resources %s returned TotalCount %d smaller than %d items", workspaceId, resourceType, total, seen+len(items))
			}
			if !hasTotal || total > maxTotal {
				maxTotal = total
			}
			hasTotal = true
		}
		if len(items) == 0 {
			if hasTotal && seen < maxTotal {
				return nil, fmt.Errorf("listing workspace %s resources %s returned an empty page %d after %d of %d items", workspaceId, resourceType, page, seen, maxTotal)
			}
			return result, nil
		}
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if id, _ := item["Id"].(string); id != "" {
				result[id] = item
			}
		}
		seen += len(items)
		if hasTotal && seen >= maxTotal {
			return result, nil
		}
	}
	return nil, fmt.Errorf("listing workspace %s resources %s did not finish after 1000 pages", workspaceId, resourceType)
}

func paiWorkspaceResourceTestInt(raw interface{}) (int, bool) {
	switch value := raw.(type) {
	case int:
		return value, true
	case int64:
		return int(value), true
	case float64:
		return int(value), true
	case string:
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return 0, false
		}
		return parsed, true
	}
	return 0, false
}

func paiWorkspaceResourceTestExists(client *client.AliyunClient, workspaceId, resourceType, resourceId string) (bool, error) {
	items, err := paiWorkspaceResourceTestList(client, workspaceId, resourceType)
	if err != nil {
		return false, err
	}
	_, found := items[resourceId]
	return found, nil
}

// paiWorkspaceResourceTestIsMissing mirrors the production missing check: only
// the documented missing code or a generic NotFound counts; permission and
// workspace-membership 404s must not be treated as deleted.
func paiWorkspaceResourceTestIsMissing(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsExpectedErrors(err, []string{"100400027"}) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		code := tea.StringValue(sdkErr.Code)
		if code == "100700008" || code == "100600006" {
			return false
		}
		if tea.IntValue(sdkErr.StatusCode) == 404 {
			return code == "" || code == "404" || strings.EqualFold(code, "NotFound")
		}
	}
	return false
}
