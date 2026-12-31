package sls_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/stretchr/testify/require"
)

func TestUnitAliCloudSlsMachineGroupMembership(t *testing.T) {
	var r *schema.Resource
	for _, registration := range sls.ServicePackage().SDKResources {
		if registration.TypeName == "alicloud_sls_machine_group" {
			r = registration.Factory()
			break
		}
	}
	require.NotNil(t, r)

	const id = "test-project:test-group"
	attributes := map[string]interface{}{"groupTopic": "test-topic", "externalName": "test-external"}
	members := []interface{}{"192.168.1.1"}
	var mu sync.Mutex
	var writes int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /machinegroups/test-group":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"groupName": "test-group", "groupType": "", "machineIdentifyType": "ip", "groupAttribute": attributes, "machineList": members,
			})
		case "PUT /machinegroups/test-group":
			var body map[string]interface{}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Error(err)
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
			list, ok := body["machineList"].([]interface{})
			if !ok || body["groupName"] != "test-group" || body["machineIdentifyType"] != "ip" || body["groupType"] != "" || !reflectGroupAttributeEqual(body["groupAttribute"], attributes) {
				t.Errorf("unexpected machine group request: %#v", body)
				http.Error(w, "invalid machine group update", http.StatusBadRequest)
				return
			}
			members = list
			writes++
			fmt.Fprint(w, `{}`)
		default:
			t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()

	t.Setenv("HTTP_PROXY", server.URL)
	endpoint, err := url.Parse(server.URL)
	require.NoError(t, err)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").SetAccessKeyId("test-ak").SetAccessKeySecret("test-sk"))
	require.NoError(t, err)
	conf := config.Config{
		RegionId: "cn-hangzhou", AccountType: "Domestic", Credential: credential,
		AccessKey: "test-ak", SecretKey: "test-sk", SkipRegionValidation: true, Protocol: "http",
		Endpoints: new(sync.Map), SignVersion: new(sync.Map),
	}
	client, err := client.NewClient(&conf)
	require.NoError(t, err)
	conf.Endpoints.Store("sls", "sls.invalid:"+endpoint.Port())

	ctx := context.Background()
	d := r.Data(nil)
	d.SetId(id)
	require.NoError(t, r.Read(d, client))
	state := d.State()
	for _, desired := range [][]interface{}{{"192.168.1.2", "192.168.1.3"}, {}} {
		config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
			"project_name": "test-project", "group_name": "test-group", "machine_identify_type": "ip",
			"group_attribute": []interface{}{map[string]interface{}{"group_topic": "test-topic", "external_name": "test-external"}},
			"machine_list":    desired,
		})
		diff, err := r.Diff(ctx, state, config, client)
		require.NoError(t, err)
		require.NotNil(t, diff)
		require.False(t, diff.RequiresNew(), "machine_list changes must not replace the machine group")

		result, diags := r.Apply(ctx, state, diff, client)
		require.False(t, diags.HasError(), "%v", diags)
		require.Equal(t, id, result.ID)
		require.Equal(t, strconv.Itoa(len(desired)), result.Attributes["machine_list.#"])
		state = result

		mu.Lock()
		updated := append([]interface{}{}, members...)
		mu.Unlock()
		require.ElementsMatch(t, desired, updated)
	}
	mu.Lock()
	gotWrites := writes
	mu.Unlock()
	require.Equal(t, 2, gotWrites)
}

func reflectGroupAttributeEqual(value interface{}, want map[string]interface{}) bool {
	got, ok := value.(map[string]interface{})
	return ok && len(got) == len(want) && got["groupTopic"] == want["groupTopic"] && got["externalName"] == want["externalName"]
}

// Test Sls MachineGroup. >>> Resource test cases, automatically generated.
// Case machine_group_terrafrom 10981
func TestAccAliCloudSlsMachineGroup_basic10981(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_sls_machine_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsMachineGroupMap10981)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return sls.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsMachineGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccsls%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsMachineGroupBasicDependence10981)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":            "group1",
					"group_type":            "test",
					"project_name":          "${alicloud_log_project.defaultyJqrue.project_name}",
					"machine_identify_type": "ip",
					"group_attribute": []map[string]interface{}{
						{
							"group_topic":   "test",
							"external_name": "test",
						},
					},
					"machine_list": []string{
						"192.168.1.1"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":            "group1",
						"group_type":            "test",
						"project_name":          acctest.CHECKSET,
						"machine_identify_type": "ip",
						"machine_list.#":        "1",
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

var AlicloudSlsMachineGroupMap10981 = map[string]string{}

func AlicloudSlsMachineGroupBasicDependence10981(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "project_name" {
  default = "project-for-machine-group-terraform"
}

resource "alicloud_log_project" "defaultyJqrue" {
  description = "for terraform test"
  name        = var.name
}


`, name)
}

// Case machine_group_unordered_list 10982
func TestAccAliCloudSlsMachineGroup_basic10982(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_sls_machine_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsMachineGroupMap10982)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return sls.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsMachineGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccsls%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsMachineGroupBasicDependence10982)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":            "group_unordered",
					"group_type":            "test",
					"project_name":          "${alicloud_log_project.defaultyJqrue.project_name}",
					"machine_identify_type": "ip",
					"group_attribute": []map[string]interface{}{
						{
							"group_topic":   "test",
							"external_name": "test",
						},
					},
					"machine_list": []string{
						"192.168.1.1",
						"192.168.1.2",
						"192.168.1.3",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"group_name":            "group_unordered",
						"group_type":            "test",
						"project_name":          acctest.CHECKSET,
						"machine_identify_type": "ip",
						"machine_list.#":        "3",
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

var AlicloudSlsMachineGroupMap10982 = map[string]string{}

func AlicloudSlsMachineGroupBasicDependence10982(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "project_name" {
  default = "project-for-machine-group-terraform-unordered"
}

resource "alicloud_log_project" "defaultyJqrue" {
  description = "for terraform test"
  name        = var.name
}


`, name)
}

// Test Sls MachineGroup. <<< Resource test cases, automatically generated.

func machineGroupMembershipProjectConfig(name string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "defaultyJqrue" {
  project_name        = %q
  description         = "Terraform SLS machine group membership acceptance test"
  recycle_bin_enabled = false
}
`, name)
}

func TestAccAliCloudSlsMachineGroup_membershipInPlace(t *testing.T) {
	const resourceID = "alicloud_sls_machine_group.default"
	var group map[string]interface{}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceID, &group, func() interface{} {
		return sls.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlsMachineGroup")
	rac := acctest.ResourceAttrCheckInit(rc, acctest.ResourceAttrInit(resourceID, map[string]string{}))
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	testAccConfig := acctest.ResourceTestAccConfig(resourceID, name, machineGroupMembershipProjectConfig)
	update := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceID, plancheck.ResourceActionUpdate)},
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"group_name":            "membership-test",
					"project_name":          "${alicloud_log_project.defaultyJqrue.project_name}",
					"machine_identify_type": "ip",
					"group_attribute": []map[string]interface{}{
						{"group_topic": "membership-test", "external_name": "test-external"},
					},
					"machine_list": []string{"192.168.1.1"},
				}),
				Check: resource.TestCheckTypeSetElemAttr(resourceID, "machine_list.*", "192.168.1.1"),
			},
			{
				ConfigPlanChecks: update,
				Config: testAccConfig(map[string]interface{}{
					"machine_list": []string{"192.168.1.2", "192.168.1.3"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceID, "machine_list.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceID, "machine_list.*", "192.168.1.2"),
					resource.TestCheckTypeSetElemAttr(resourceID, "machine_list.*", "192.168.1.3"),
					resource.TestCheckResourceAttr(resourceID, "group_attribute.0.group_topic", "membership-test"),
					resource.TestCheckResourceAttr(resourceID, "group_attribute.0.external_name", "test-external"),
				),
			},
			{
				ConfigPlanChecks: update,
				Config: testAccConfig(map[string]interface{}{
					"machine_list": []string{},
				}),
				Check: resource.TestCheckResourceAttr(resourceID, "machine_list.#", "0"),
			},
			{
				ResourceName:      resourceID,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
