package sls_test

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudSlsStoreView_basic(t *testing.T) {
	resourceId := "alicloud_sls_store_view.default"
	rand := tfacctest.RandIntRange(100000, 999999)
	base := fmt.Sprintf("tfaccslssv%d", rand)
	store1 := base + "l1"
	store2 := base + "l2"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckStoreViewDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudStoreViewBasic(base, store1, store2, false, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "project_name", base),
					resource.TestCheckResourceAttr(resourceId, "store_view_name", base+"v"),
					resource.TestCheckResourceAttr(resourceId, "store_type", "logstore"),
					resource.TestCheckResourceAttr(resourceId, "stores.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.project", base),
					resource.TestCheckResourceAttr(resourceId, "stores.0.store_name", store1),
					resource.TestCheckNoResourceAttr(resourceId, "stores.0.query"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudStoreViewBasic(base, store1, store2, true, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "stores.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.store_name", store1),
					resource.TestCheckResourceAttr(resourceId, "stores.0.query", "*"),
					resource.TestCheckResourceAttr(resourceId, "stores.1.store_name", store2),
					resource.TestCheckNoResourceAttr(resourceId, "stores.1.query"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudStoreViewCrossProject(base, store1, store2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "project_name", base),
					resource.TestCheckResourceAttr(resourceId, "stores.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.project", base+"p2"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.store_name", store2),
					resource.TestCheckResourceAttrPair(resourceId, "stores.0.project", "alicloud_log_project.other", "project_name"),
					resource.TestCheckResourceAttrPair(resourceId, "stores.0.store_name", "alicloud_log_store.other", "logstore_name"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudStoreViewBasic(base, store1, store2, false, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "stores.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.store_name", store1),
					resource.TestCheckNoResourceAttr(resourceId, "stores.0.query"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the data view while the project stays alive must call
				// DeleteStoreView: GetStoreView then answers 404 StoreViewNotExist.
				// Without this step the project is destroyed together with the data
				// view in CheckDestroy, where a no-op Delete would still pass.
				Config: testAccAliCloudStoreViewRemoved(base, store1, store2),
				Check:  resource.ComposeTestCheckFunc(testAccCheckStoreViewRemoved(base, base+"v")),
			},
			{
				// Pre-create the data view out of band. CreateStoreView then fails
				// with StoreViewAlreadyExist; the provider must return the conflict
				// with import guidance instead of adopting the existing view.
				PreConfig:   testAccPreConfigCreateStoreView(t, base, base+"v", "logstore", store1),
				Config:      testAccAliCloudStoreViewBasic(base, store1, store2, false, false),
				ExpectError: regexp.MustCompile("(?s)StoreViewAlreadyExist.*terraform import"),
			},
			{
				// Deleting the parent project out of band makes GetStoreView answer
				// 404 ProjectNotExist; refresh must drop the view from state and the
				// next apply must recreate the project, stores and view.
				PreConfig: testAccPreConfigDeleteStoreViewParent(t, base, base+"v", store1, store2),
				Config:    testAccAliCloudStoreViewBasic(base, store1, store2, false, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "project_name", base),
					resource.TestCheckResourceAttr(resourceId, "store_type", "logstore"),
					resource.TestCheckResourceAttr(resourceId, "stores.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.store_name", store1),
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

func TestAccAliCloudSlsStoreView_regionMismatch(t *testing.T) {
	resourceId := "alicloud_sls_store_view.default"
	rand := tfacctest.RandIntRange(100000, 999999)
	base := fmt.Sprintf("tfaccslssvr%d", rand)
	store1 := base + "l1"
	store2 := base + "l2"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckStoreViewDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudStoreViewRegionProvider(base, store1, store2, string(config.EUWest1)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "project_name", base),
					resource.TestCheckResourceAttr(resourceId, "stores.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.store_name", store1),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Refreshing through a provider region/endpoint that differs from the
				// placement recorded when the data view was created must fail with a
				// configuration error and keep the state instead of treating the data
				// view as deleted; the view still exists in the original region.
				Config:      testAccAliCloudStoreViewRegionProvider(base, store1, store2, string(config.Hangzhou)),
				ExpectError: regexp.MustCompile("provider region or endpoint mismatch"),
			},
			{
				// Restoring the original region still manages the same data view.
				Config: testAccAliCloudStoreViewRegionProvider(base, store1, store2, string(config.EUWest1)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "project_name", base),
					resource.TestCheckResourceAttr(resourceId, "store_view_name", base+"v"),
					resource.TestCheckResourceAttr(resourceId, "stores.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.store_name", store1),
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

func TestAccAliCloudSlsStoreView_complete(t *testing.T) {
	resourceId := "alicloud_sls_store_view.default"
	rand := tfacctest.RandIntRange(100000, 999999)
	base := fmt.Sprintf("tfaccslssvm%d", rand)
	metricStore := base + "m"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckStoreViewDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudStoreViewMetric(base, metricStore, "*"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "project_name", base),
					resource.TestCheckResourceAttr(resourceId, "store_type", "metricstore"),
					resource.TestCheckResourceAttr(resourceId, "stores.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "stores.0.store_name", metricStore),
					resource.TestCheckResourceAttr(resourceId, "stores.0.query", "*"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicit empty query clears it on the server; the provider
				// keeps the configured empty value so the plan converges.
				Config: testAccAliCloudStoreViewMetric(base, metricStore, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "stores.0.query", ""),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The API omits an empty query, so an imported view reports the
				// query as unset; the explicit empty value and an unset query
				// are the same server state.
				ImportStateVerifyIgnore: []string{"stores.0.query"},
			},
			{
				Config: testAccAliCloudStoreViewMetricRemoved(base, metricStore),
				Check:  resource.ComposeTestCheckFunc(testAccCheckStoreViewRemoved(base, base+"mv")),
			},
		},
	})
}

func testAccCheckStoreViewDestroy(s *terraform.State) error {
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_sls_store_view" {
			continue
		}
		parts := strings.Split(rs.Primary.ID, ":")
		if len(parts) != 2 {
			return fmt.Errorf("unexpected store view ID %q", rs.Primary.ID)
		}
		_, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return slsClient.GetStoreView(parts[0], parts[1])
		})
		if err == nil {
			return fmt.Errorf("sls store view %s still exists", rs.Primary.ID)
		}
		var apiErr *sls.Error
		if errors.As(err, &apiErr) && apiErr.HTTPCode == 404 {
			// The removal step proves DeleteStoreView while the project is alive.
			// CheckDestroy is the final fallback after teardown, where the parent
			// project is gone too and ProjectNotExist implies the view is gone.
			if apiErr.Code == "StoreViewNotExist" || apiErr.Code == "ProjectNotExist" {
				continue
			}
		}
		return fmt.Errorf("checking sls store view %s failed: %s", rs.Primary.ID, err)
	}
	return nil
}

// testAccCheckStoreViewRemoved verifies the data view is deleted on the
// server while its parent project still exists, so a no-op Delete fails here
// instead of being masked by the later project teardown.
func testAccCheckStoreViewRemoved(project, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		_, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return slsClient.GetStoreView(project, name)
		})
		if err == nil {
			return fmt.Errorf("sls store view %s:%s still exists after it was removed from the configuration", project, name)
		}
		var apiErr *sls.Error
		if errors.As(err, &apiErr) && apiErr.HTTPCode == 404 && apiErr.Code == "StoreViewNotExist" {
			return nil
		}
		return fmt.Errorf("checking removed sls store view %s:%s failed: expected HTTP 404 StoreViewNotExist, got %s", project, name, err)
	}
}

func testAccAliCloudStoreViewRegionProvider(base, store1, store2, viewRegion string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  alias  = "view"
  region = %[4]q
}

variable "name" {
  default = "%[1]s"
}

resource "alicloud_log_project" "default" {
  provider     = alicloud.view
  project_name = var.name
  description  = "terraform example project for sls store view"
}

resource "alicloud_log_store" "store1" {
  provider      = alicloud.view
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "%[2]s"
}

resource "alicloud_log_store" "store2" {
  provider      = alicloud.view
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "%[3]s"
}

resource "alicloud_sls_store_view" "default" {
  provider        = alicloud.view
  project_name    = alicloud_log_project.default.project_name
  store_view_name = "${var.name}v"
  store_type      = "logstore"

  stores {
    project    = alicloud_log_project.default.project_name
    store_name = alicloud_log_store.store1.logstore_name
  }
}
`, base, store1, store2, viewRegion)
}

func testAccAliCloudStoreViewCrossProject(base, store1, store2 string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
  description  = "terraform example project for sls store view"
}

resource "alicloud_log_store" "store1" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "%s"
}

resource "alicloud_log_store" "store2" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "%s"
}

resource "alicloud_log_project" "other" {
  project_name = "${var.name}p2"
  description  = "second project for cross-project store view coverage"
}

resource "alicloud_log_store" "other" {
  project_name  = alicloud_log_project.other.project_name
  logstore_name = "%s"
}

resource "alicloud_sls_store_view" "default" {
  project_name    = alicloud_log_project.default.project_name
  store_view_name = "${var.name}v"
  store_type      = "logstore"

  stores {
    project    = alicloud_log_project.other.project_name
    store_name = alicloud_log_store.other.logstore_name
  }
}
`, base, store1, store2, store2)
}

func testAccAliCloudStoreViewBasic(base, store1, store2 string, twoStores, queryOnFirst bool) string {
	// Reference the log store resources instead of repeating their names as
	// literals so Terraform creates the stores before the data view.
	stores := fmt.Sprintf(`
  stores {
    project    = alicloud_log_project.default.project_name
    store_name = alicloud_log_store.store1.logstore_name%s
  }
`, storeViewQueryLine("*", queryOnFirst))
	if twoStores {
		stores += `
  stores {
    project    = alicloud_log_project.default.project_name
    store_name = alicloud_log_store.store2.logstore_name
  }
`
	}

	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
  description  = "terraform example project for sls store view"
}

resource "alicloud_log_store" "store1" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "%s"
}

resource "alicloud_log_store" "store2" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "%s"
}

resource "alicloud_sls_store_view" "default" {
  project_name    = alicloud_log_project.default.project_name
  store_view_name = "${var.name}v"
  store_type      = "logstore"
%s}
`, base, store1, store2, stores)
}

func testAccAliCloudStoreViewMetric(base, metricStore, query string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
  description  = "terraform example project for sls store view"
}

resource "alicloud_sls_metric_store" "default" {
  project_name      = alicloud_log_project.default.project_name
  metric_store_name = "%s"
  ttl               = 30
  shard_count       = 2
}

resource "alicloud_sls_store_view" "default" {
  project_name    = alicloud_log_project.default.project_name
  store_view_name = "${var.name}mv"
  store_type      = "metricstore"

  stores {
    project    = alicloud_log_project.default.project_name
    store_name = alicloud_sls_metric_store.default.metric_store_name%s
  }
}
`, base, metricStore, storeViewQueryLine(query, true))
}

func storeViewQueryLine(value string, include bool) string {
	if !include {
		return ""
	}
	return fmt.Sprintf("\n    query      = %q", value)
}

func testAccPreConfigCreateStoreView(t *testing.T, project, name, storeType, storeName string) func() {
	return func() {
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		_, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return nil, slsClient.CreateStoreView(project, &sls.StoreView{
				Name:      name,
				StoreType: storeType,
				Stores:    []*sls.StoreViewStore{{Project: project, StoreName: storeName}},
			})
		})
		if err != nil {
			t.Fatalf("creating store view %s:%s out of band: %s", project, name, err)
		}
	}
}

func testAccPreConfigDeleteStoreViewParent(t *testing.T, project, viewName string, logStores ...string) func() {
	return func() {
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		_, err := aliyunClient.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			if err := slsClient.DeleteStoreView(project, viewName); err != nil {
				var apiErr *sls.Error
				if !errors.As(err, &apiErr) || (apiErr.Code != "StoreViewNotExist" && apiErr.Code != "ProjectNotExist") {
					return nil, fmt.Errorf("deleting store view %s:%s: %s", project, viewName, err)
				}
			}
			for _, logStore := range logStores {
				if err := slsClient.DeleteLogStore(project, logStore); err != nil {
					var apiErr *sls.Error
					if !errors.As(err, &apiErr) || (apiErr.Code != "LogStoreNotExist" && apiErr.Code != "ProjectNotExist") {
						return nil, fmt.Errorf("deleting log store %s:%s: %s", project, logStore, err)
					}
				}
			}
			if err := slsClient.DeleteProject(project); err != nil {
				var apiErr *sls.Error
				if !errors.As(err, &apiErr) || apiErr.Code != "ProjectNotExist" {
					return nil, fmt.Errorf("deleting project %s: %s", project, err)
				}
			}
			return nil, nil
		})
		if err != nil {
			t.Fatalf("deleting parent project %s out of band: %s", project, err)
		}
	}
}

func testAccAliCloudStoreViewRemoved(base, store1, store2 string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "default" {
  project_name = "%s"
  description  = "terraform example project for sls store view"
}

resource "alicloud_log_store" "store1" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "%s"
}

resource "alicloud_log_store" "store2" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "%s"
}
`, base, store1, store2)
}

func testAccAliCloudStoreViewMetricRemoved(base, metricStore string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "default" {
  project_name = "%s"
  description  = "terraform example project for sls store view"
}

resource "alicloud_sls_metric_store" "default" {
  project_name      = alicloud_log_project.default.project_name
  metric_store_name = "%s"
  ttl               = 30
  shard_count       = 2
}
`, base, metricStore)
}
