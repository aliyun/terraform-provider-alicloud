package esa_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// ACC tests for alicloud_esa_edge_container_app_image_secret.
//
// The resource has no optional attributes (app_id, registry, username and
// password are all required), so the T01 `basic` first step and `complete`
// first step are equivalent; they are merged into _basic and the equivalence
// is recorded here instead of duplicating an identical config.
//
// The helpers below call ESA 2024-09-10 directly from Check/CheckDestroy, so
// every cloud call stays behind the TF_ACC gate and the assertions never
// verify the implementation with itself.

const esaEdgeContainerAppImageSecretResourceType = "alicloud_esa_edge_container_app_image_secret"

// TestAccAliCloudEsaEdgeContainerAppImageSecret_basic covers create, the
// no-change refresh, ForceNew replacement, import and deletion. All four
// configurable attributes are required, so this step also fulfils the
// `complete` first-step coverage.
func TestAccAliCloudEsaEdgeContainerAppImageSecret_basic(t *testing.T) {
	resourceId := esaEdgeContainerAppImageSecretResourceType + ".default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-%s-esa-image-secret-%d", strings.ToLower(acctest.DefaultRegionToTest), rand)

	var firstId, firstName, secondName string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccEsaEdgeContainerAppImageSecretCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config:  testAccEsaEdgeContainerAppImageSecretConfig(name, "registry-vpc.cn-hangzhou.aliyuncs.com", "admin", "TerraformExample123"),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceId, "app_id", "alicloud_esa_edge_container_app.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "registry", "registry-vpc.cn-hangzhou.aliyuncs.com"),
					resource.TestCheckResourceAttr(resourceId, "username", "admin"),
					resource.TestCheckResourceAttr(resourceId, "password", "TerraformExample123"),
					resource.TestCheckResourceAttrSet(resourceId, "name"),
					resource.TestMatchResourceAttr(resourceId, "id", regexp.MustCompile(`^app-[0-9]+:reg-[^:]+$`)),
					func(s *terraform.State) error {
						firstId = s.RootModule().Resources[resourceId].Primary.ID
						firstName = s.RootModule().Resources[resourceId].Primary.Attributes["name"]
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				// Every configurable attribute is ForceNew: changing the registry,
				// username and password destroys the old secret and creates a new
				// one, which carries a new server-generated name and therefore a new
				// resource ID. The old secret must be gone while the application is
				// still present.
				Config:  testAccEsaEdgeContainerAppImageSecretConfig(name, "registry-vpc.cn-shanghai.aliyuncs.com", "admin-renamed", "TerraformExample456"),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "registry", "registry-vpc.cn-shanghai.aliyuncs.com"),
					resource.TestCheckResourceAttr(resourceId, "username", "admin-renamed"),
					resource.TestCheckResourceAttr(resourceId, "password", "TerraformExample456"),
					resource.TestCheckResourceAttrSet(resourceId, "name"),
					func(s *terraform.State) error {
						current := s.RootModule().Resources[resourceId].Primary
						if current.ID == firstId {
							return fmt.Errorf("expected the %s to be replaced after a ForceNew attribute change, but the ID stayed %s", esaEdgeContainerAppImageSecretResourceType, current.ID)
						}
						secondName = current.Attributes["name"]
						return nil
					},
					testAccEsaEdgeContainerAppImageSecretCheckAbsent("alicloud_esa_edge_container_app.default", func() string { return firstName }),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				// Removing the secret from the configuration destroys it while the
				// application stays. A list call after the apply proves the destroy
				// actually removed the secret instead of relying on the application
				// also being gone at CheckDestroy time.
				Config:  testAccEsaEdgeContainerAppImageSecretAppOnlyConfig(name),
				Destroy: false,
				Check:   testAccEsaEdgeContainerAppImageSecretCheckAbsent("alicloud_esa_edge_container_app.default", func() string { return secondName }),
			},
		},
	})
}

// TestAccAliCloudEsaEdgeContainerAppImageSecret_identity creates two secrets in
// one application and proves that each resource is bound to its own
// server-generated name: the resource names differ, each resource's ID resolves
// to the listed item carrying its own registry, and removing one secret leaves
// the other in place. This is the collection read identity scenario required by
// R7.16.
func TestAccAliCloudEsaEdgeContainerAppImageSecret_identity(t *testing.T) {
	firstId := esaEdgeContainerAppImageSecretResourceType + ".first"
	secondId := esaEdgeContainerAppImageSecretResourceType + ".second"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-%s-esa-image-secret-identity-%d", strings.ToLower(acctest.DefaultRegionToTest), rand)

	var firstSecretName, secondSecretName string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccEsaEdgeContainerAppImageSecretCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config:  testAccEsaEdgeContainerAppImageSecretIdentityConfig(name),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(firstId, "name"),
					resource.TestCheckResourceAttrSet(secondId, "name"),
					resource.TestCheckResourceAttr(firstId, "registry", "registry-vpc.cn-hangzhou.aliyuncs.com"),
					resource.TestCheckResourceAttr(secondId, "registry", "registry-vpc.cn-shanghai.aliyuncs.com"),
					func(s *terraform.State) error {
						first := s.RootModule().Resources[firstId].Primary
						second := s.RootModule().Resources[secondId].Primary
						if first.Attributes["name"] == second.Attributes["name"] {
							return fmt.Errorf("the two image secrets in one application share the name %q", first.Attributes["name"])
						}
						firstSecretName = first.Attributes["name"]
						secondSecretName = second.Attributes["name"]
						return nil
					},
					testAccEsaEdgeContainerAppImageSecretCheckListed(firstId, "registry-vpc.cn-hangzhou.aliyuncs.com"),
					testAccEsaEdgeContainerAppImageSecretCheckListed(secondId, "registry-vpc.cn-shanghai.aliyuncs.com"),
				),
			},
			{
				ResourceName:            firstId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				ResourceName:            secondId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				// The second secret is removed while the first one stays managed:
				// the removed secret must disappear and the surviving one must still
				// be listed with its own registry and name.
				Config:  testAccEsaEdgeContainerAppImageSecretOnlyFirstConfig(name),
				Destroy: false,
				Check: resource.ComposeTestCheckFunc(
					testAccEsaEdgeContainerAppImageSecretCheckAbsent("alicloud_esa_edge_container_app.default", func() string { return secondSecretName }),
					testAccEsaEdgeContainerAppImageSecretCheckListed(firstId, "registry-vpc.cn-hangzhou.aliyuncs.com"),
					func(s *terraform.State) error {
						if s.RootModule().Resources[firstId].Primary.Attributes["name"] != firstSecretName {
							return fmt.Errorf("the surviving image secret %s changed its generated name from %q to %q", firstId, firstSecretName, s.RootModule().Resources[firstId].Primary.Attributes["name"])
						}
						return nil
					},
				),
			},
		},
	})
}

func testAccEsaEdgeContainerAppImageSecretConfig(name, registry, username, password string) string {
	return fmt.Sprintf(`
variable "name" {
  default = %q
}

resource "alicloud_esa_edge_container_app" "default" {
  edge_container_app_name = var.name
  service_port            = 80
  target_port             = 3000
  health_check_fail_times = 5
  health_check_interval   = 5
  health_check_host       = "example.com"
  health_check_uri        = "/"
  health_check_timeout    = 3
  health_check_succ_times = 2
  health_check_method     = "HEAD"
  health_check_port       = 80
  health_check_http_code  = "http_2xx"
  health_check_type       = "l7"
  remarks                 = "terraform acceptance test"
}

resource "alicloud_esa_edge_container_app_image_secret" "default" {
  app_id   = alicloud_esa_edge_container_app.default.id
  registry = %q
  username = %q
  password = %q
}
`, name, registry, username, password)
}

func testAccEsaEdgeContainerAppImageSecretAppOnlyConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = %q
}

resource "alicloud_esa_edge_container_app" "default" {
  edge_container_app_name = var.name
  service_port            = 80
  target_port             = 3000
  health_check_fail_times = 5
  health_check_interval   = 5
  health_check_host       = "example.com"
  health_check_uri        = "/"
  health_check_timeout    = 3
  health_check_succ_times = 2
  health_check_method     = "HEAD"
  health_check_port       = 80
  health_check_http_code  = "http_2xx"
  health_check_type       = "l7"
  remarks                 = "terraform acceptance test"
}
`, name)
}

func testAccEsaEdgeContainerAppImageSecretIdentityConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = %q
}

resource "alicloud_esa_edge_container_app" "default" {
  edge_container_app_name = var.name
  service_port            = 80
  target_port             = 3000
  health_check_fail_times = 5
  health_check_interval   = 5
  health_check_host       = "example.com"
  health_check_uri        = "/"
  health_check_timeout    = 3
  health_check_succ_times = 2
  health_check_method     = "HEAD"
  health_check_port       = 80
  health_check_http_code  = "http_2xx"
  health_check_type       = "l7"
  remarks                 = "terraform acceptance test"
}

resource "alicloud_esa_edge_container_app_image_secret" "first" {
  app_id   = alicloud_esa_edge_container_app.default.id
  registry = "registry-vpc.cn-hangzhou.aliyuncs.com"
  username = "admin"
  password = "TerraformExample123"
}

resource "alicloud_esa_edge_container_app_image_secret" "second" {
  app_id   = alicloud_esa_edge_container_app.default.id
  registry = "registry-vpc.cn-shanghai.aliyuncs.com"
  username = "admin2"
  password = "TerraformExample456"
}
`, name)
}

func testAccEsaEdgeContainerAppImageSecretOnlyFirstConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = %q
}

resource "alicloud_esa_edge_container_app" "default" {
  edge_container_app_name = var.name
  service_port            = 80
  target_port             = 3000
  health_check_fail_times = 5
  health_check_interval   = 5
  health_check_host       = "example.com"
  health_check_uri        = "/"
  health_check_timeout    = 3
  health_check_succ_times = 2
  health_check_method     = "HEAD"
  health_check_port       = 80
  health_check_http_code  = "http_2xx"
  health_check_type       = "l7"
  remarks                 = "terraform acceptance test"
}

resource "alicloud_esa_edge_container_app_image_secret" "first" {
  app_id   = alicloud_esa_edge_container_app.default.id
  registry = "registry-vpc.cn-hangzhou.aliyuncs.com"
  username = "admin"
  password = "TerraformExample123"
}
`, name)
}

func testAccEsaEdgeContainerAppImageSecretCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != esaEdgeContainerAppImageSecretResourceType {
			continue
		}
		appId, name, err := testAccEsaEdgeContainerAppImageSecretIdParts(rs.Primary.ID)
		if err != nil {
			return err
		}
		items, err := testAccEsaEdgeContainerAppImageSecretList(appId)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"InvalidApp.NotFound"}) {
				// Terraform destroys the secret before the application it depends
				// on, so a gone application implies the secret was destroyed first.
				// The direct delete proofs live in the explicit removal steps.
				continue
			}
			return err
		}
		for _, item := range items {
			if item["Name"] == name {
				return fmt.Errorf("%s %s:%s still exists after destroy", esaEdgeContainerAppImageSecretResourceType, appId, name)
			}
		}
	}
	return nil
}

func testAccEsaEdgeContainerAppImageSecretCheckListed(resourceId, expectedRegistry string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", resourceId)
		}
		appId, name, err := testAccEsaEdgeContainerAppImageSecretIdParts(rs.Primary.ID)
		if err != nil {
			return err
		}
		items, err := testAccEsaEdgeContainerAppImageSecretList(appId)
		if err != nil {
			return fmt.Errorf("listing image secrets of %s: %w", appId, err)
		}
		for _, item := range items {
			if item["Name"] != name {
				continue
			}
			if item["Registry"] != expectedRegistry {
				return fmt.Errorf("%s %s is listed with registry %v, want %q", esaEdgeContainerAppImageSecretResourceType, rs.Primary.ID, item["Registry"], expectedRegistry)
			}
			return nil
		}
		return fmt.Errorf("%s %s is not listed by ListEdgeContainerAppImageSecrets", esaEdgeContainerAppImageSecretResourceType, rs.Primary.ID)
	}
}

// testAccEsaEdgeContainerAppImageSecretCheckAbsent proves that the named secret
// is no longer listed for the application in state. It is used right after a
// destroy while the application still exists, so it cannot be satisfied by the
// application itself being deleted.
func testAccEsaEdgeContainerAppImageSecretCheckAbsent(appResourceId string, name func() string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		secretName := name()
		if secretName == "" {
			return fmt.Errorf("no secret name was captured before the delete check")
		}
		appResource, ok := s.RootModule().Resources[appResourceId]
		if !ok {
			return fmt.Errorf("%s not found in state", appResourceId)
		}
		items, err := testAccEsaEdgeContainerAppImageSecretList(appResource.Primary.ID)
		if err != nil {
			return fmt.Errorf("listing image secrets of %s: %w", appResource.Primary.ID, err)
		}
		for _, item := range items {
			if item["Name"] == secretName {
				return fmt.Errorf("%s %s is still listed after destroy", esaEdgeContainerAppImageSecretResourceType, secretName)
			}
		}
		return nil
	}
}

func testAccEsaEdgeContainerAppImageSecretIdParts(id string) (appId, name string, err error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid %s ID %q", esaEdgeContainerAppImageSecretResourceType, id)
	}
	return parts[0], parts[1], nil
}

func testAccEsaEdgeContainerAppImageSecretList(appId string) ([]map[string]interface{}, error) {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	request := map[string]interface{}{
		"AppId":    appId,
		"RegionId": client.RegionId,
	}
	var response map[string]interface{}
	var err error
	// The list API enforces account flow control; the out-of-band assertions
	// must survive a throttling window instead of failing the case.
	for attempt := 0; attempt < 5; attempt++ {
		response, err = client.RpcPost("ESA", "2024-09-10", "ListEdgeContainerAppImageSecrets", nil, request, false)
		if err == nil {
			break
		}
		if !errs.IsExpectedErrors(err, []string{"Throttling.Api", "Throttling"}) {
			return nil, err
		}
		time.Sleep(45 * time.Second)
	}
	if err != nil {
		return nil, err
	}
	rawValue, present := response["ImageSecretList"]
	if !present {
		return nil, fmt.Errorf("ListEdgeContainerAppImageSecrets response for application %s did not include ImageSecretList", appId)
	}
	raw, ok := rawValue.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ListEdgeContainerAppImageSecrets response for application %s has an unexpected ImageSecretList type %T", appId, rawValue)
	}
	items := make([]map[string]interface{}, 0, len(raw))
	for index, entry := range raw {
		item, ok := entry.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("ListEdgeContainerAppImageSecrets response for application %s has an unexpected entry type %T at index %d", appId, entry, index)
		}
		if name, _ := item["Name"].(string); name == "" {
			return nil, fmt.Errorf("ListEdgeContainerAppImageSecrets response for application %s has an entry without a Name at index %d", appId, index)
		}
		items = append(items, item)
	}
	return items, nil
}
