package esa_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

const (
	siteDeliveryTaskSlsRegionEnv = "ALICLOUD_ESA_SITE_DELIVERY_TASK_SLS_REGION"

	siteDeliveryTaskSlsDefaultRegion = "cn-beijing"
)

type siteDeliveryTaskSlsFixture struct {
	Project  string
	LogStore string
	Region   string
}

// siteDeliveryTaskSlsFixtureFromName derives the SLS fixture from the case's random name: the
// project and log store are created by the case's own config, so the suite no longer depends on a
// pre-provisioned account fixture. SLS names only accept lowercase letters, digits, hyphens and
// underscores, so the task name is lowercased before use.
func siteDeliveryTaskSlsFixtureFromName(name string) siteDeliveryTaskSlsFixture {
	base := strings.ToLower(name)
	fixture := siteDeliveryTaskSlsFixture{
		Project:  fmt.Sprintf("%s-project", base),
		LogStore: fmt.Sprintf("%s-store", base),
		Region:   siteDeliveryTaskSlsDefaultRegion,
	}
	if v := strings.TrimSpace(os.Getenv(siteDeliveryTaskSlsRegionEnv)); v != "" {
		fixture.Region = v
	}
	return fixture
}

const siteDeliveryTaskSiteNameEnv = "ALICLOUD_ESA_SITE_DELIVERY_TASK_SITE_NAME"
const siteDeliveryTaskDefaultSiteName = "esa10181swfkzda4.queniuwk.cn"

func siteDeliveryTaskSiteNameFromEnv() string {
	if value := strings.TrimSpace(os.Getenv(siteDeliveryTaskSiteNameEnv)); value != "" {
		return value
	}
	return siteDeliveryTaskDefaultSiteName
}

func siteDeliveryTaskSiteSelection() string {
	return fmt.Sprintf("site_name = %q\n  site_search_type = \"exact\"", siteDeliveryTaskSiteNameFromEnv())
}

type siteDeliveryTaskCleanupRegistrar interface {
	Helper()
	Cleanup(func())
	Errorf(format string, args ...interface{})
}

type siteDeliveryTaskCleanupRecorder struct {
	cleanups []func()
	errors   []string
}

func (r *siteDeliveryTaskCleanupRecorder) Helper() {}

func (r *siteDeliveryTaskCleanupRecorder) Cleanup(fn func()) {
	r.cleanups = append(r.cleanups, fn)
}

func (r *siteDeliveryTaskCleanupRecorder) Errorf(format string, args ...interface{}) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func (r *siteDeliveryTaskCleanupRecorder) runCleanups() {
	for _, fn := range r.cleanups {
		fn()
	}
}

func testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(t siteDeliveryTaskCleanupRegistrar, siteId, taskName string, exists func(siteId, taskName string) (bool, error), remove func() error) {
	t.Helper()
	t.Cleanup(func() {
		existedBefore, listErr := exists(siteId, taskName)
		if listErr != nil {
			t.Errorf("out-of-band task %s:%s existence could not be checked before cleanup: %v", siteId, taskName, listErr)
			return
		}
		if !existedBefore {
			return
		}
		if err := remove(); err != nil {
			existsAfter, postListErr := exists(siteId, taskName)
			if postListErr != nil {
				t.Errorf("out-of-band task %s:%s delete failed with %v and absence could not be proven: %v", siteId, taskName, err, postListErr)
				return
			}
			if !existsAfter {
				return
			}
			t.Errorf("out-of-band task %s:%s could not be removed: %v", siteId, taskName, err)
		}
	})
}

func testAccSiteDeliveryTaskCreateOutOfBandWithCleanup(t siteDeliveryTaskCleanupRegistrar, siteId, taskName string, exists func(siteId, taskName string) (bool, error), create func() error, registerCleanup func()) error {
	t.Helper()
	existsBefore, err := exists(siteId, taskName)
	if err != nil {
		return fmt.Errorf("checking out-of-band task %s:%s before create: %w", siteId, taskName, err)
	}
	if existsBefore {
		return fmt.Errorf("out-of-band task %s:%s already exists; refusing to create or clean it up", siteId, taskName)
	}
	registerCleanup()
	return create()
}

// Real-time log delivery does not require an enterpriseplan ESA instance: CreateSiteDeliveryTask
// only needs a plan that supports it, and the acceptance account's advancedplan instance reports
// free delivery quota. The instance owns a single site slot, which the pending test site these
// cases share already occupies, so the cases run against that site instead of creating one.
//
// Every case takes its task_name from the per-case random `name`, so a task left behind by an
// interrupted run cannot collide with a later run (RealTimeLog.ProjectExistError) and the cases
// stay independent on the shared site. The fixture selects the authorized existing site by exact
// name, so unrelated advancedplan sites created by other tests cannot change the target.
// This resource has no sweeper, so a task abandoned by a killed run must be deleted before rerunning.

// siteDeliveryTaskBasicDependence renders the shared fixture used by the SLS cases: the account's
// site, plus the SLS project and log store the case itself creates. The task config below
// references those resources' attributes, so Terraform orders project → store → task within one
// apply and the delivery always targets a project that already exists when Create runs.
func siteDeliveryTaskBasicDependence(fixture siteDeliveryTaskSlsFixture) string {
	return fmt.Sprintf(`
data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "advancedplan"
  %s
}

resource "alicloud_log_project" "default" {
  name        = %q
  description = "Terraform acceptance test fixture for alicloud_esa_site_delivery_task"
}

resource "alicloud_log_store" "default" {
  project = alicloud_log_project.default.name
  name    = %q
}
`, siteDeliveryTaskSiteSelection(), fixture.Project, fixture.LogStore)
}

// testAccCheckSiteDeliveryTaskSlsFixture proves the case's own SLS fixture was created with the
// expected names. Without it a missing or misnamed project would only surface later, as an
// opaque CreateSiteDeliveryTask failure.
func testAccCheckSiteDeliveryTaskSlsFixture(fixture siteDeliveryTaskSlsFixture) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr("alicloud_log_project.default", "name", fixture.Project),
		resource.TestCheckResourceAttr("alicloud_log_store.default", "name", fixture.LogStore),
	)
}

// testAccSiteDeliveryTaskPreCheck pins the suite to the region the SLS fixture is created in. The
// log project is created by the default provider in the test region, and the task's
// sls_delivery.sls_region must point at the region that actually owns the project, so the
// fixture region and the test region must agree.
func testAccSiteDeliveryTaskPreCheck(t *testing.T, fixture siteDeliveryTaskSlsFixture) {
	acctest.PreCheck(t)
	acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.Region(fixture.Region)})
}

// Test ESA SiteDeliveryTask. >>> Resource test cases, automatically generated.
// Case resource_SiteDeliveryTask_test
func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_site_delivery_task.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEsaSiteDeliveryTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%d", acctest.DefaultRegionToTest, rand)
	sls := siteDeliveryTaskSlsFixtureFromName(name)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccSiteDeliveryTaskPreCheck(t, sls)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"sls_delivery": []map[string]interface{}{
						{
							"sls_project":   "${alicloud_log_project.default.name}",
							"sls_region":    sls.Region,
							"sls_log_store": "${alicloud_log_store.default.name}",
						},
					},
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "sls",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
					testAccCheckSiteDeliveryTaskSlsFixture(sls),
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"business_type": "dcdn_log_er",
				}),
				ExpectError: regexp.MustCompile(`business_type cannot be changed in place`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"discard_rate":  "0.1",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "OriginIP,ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"discard_rate":  "0.2",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":        "offline",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":        "online",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sls_delivery": []map[string]interface{}{
						{
							"sls_project":   "${alicloud_log_project.default.name}",
							"sls_region":    sls.Region,
							"sls_log_store": "${alicloud_log_store.default.name}-changed",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`sls_delivery cannot be changed in place`),
			},
		},
	})
}

var AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_testMap = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_testBasicDependence(name string) string {
	return siteDeliveryTaskBasicDependence(siteDeliveryTaskSlsFixtureFromName(name))
}

var (
	// The API can omit the whole standard-auth block. Ignore its two collection markers and
	// evidenced unrecoverable leaves explicitly, without excluding any other HTTP delivery field.
	siteDeliveryTaskHttpImportVerifyIgnore = []string{
		"http_delivery.0.standard_auth_param.#",
		"http_delivery.0.standard_auth_param.0.%",
		"http_delivery.0.standard_auth_param.0.private_key",
		"http_delivery.0.max_retry",
		"http_delivery.0.standard_auth_param.0.url_path",
		"http_delivery.0.standard_auth_param.0.expired_time",
	}
	siteDeliveryTaskOssImportVerifyIgnore = []string{
		"oss_delivery.0.aliuid",
	}
	siteDeliveryTaskKafkaImportVerifyIgnore = []string{
		"kafka_delivery.0.password",
		"kafka_delivery.0.user_name",
		"kafka_delivery.0.machanism_type",
	}
	siteDeliveryTaskS3ImportVerifyIgnore = []string{
		"s3_delivery.0.secret_key",
		"s3_delivery.0.access_key",
		"s3_delivery.0.prefix_path",
		"s3_delivery.0.s3_cmpt",
	}
)

// Case resource_SiteDeliveryTask_http_test
func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_http_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_site_delivery_task.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_http_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEsaSiteDeliveryTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_http_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id": "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"http_delivery": []map[string]interface{}{
						{
							"compress":        "gzip",
							"log_body_suffix": "cdnVersion:1.0",
							"standard_auth_param": []map[string]interface{}{
								{
									"private_key":  "***",
									"url_path":     "v1/log/upload",
									"expired_time": "300",
								},
							},
							"standard_auth_on": "false",
							"log_body_prefix":  "cdnVersion:1.0",
							"header_param": map[string]interface{}{
								"x-auth": "test-header-value",
							},
							"query_param": map[string]interface{}{
								"auth_token": "test-query-value",
							},
							"dest_url":          "http://11.177.129.13:8081",
							"max_batch_size":    "1000",
							"max_retry":         "3",
							"transform_timeout": "10",
							"max_batch_mb":      "5",
						},
					},
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "http",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
					testAccCheck(map[string]string{}),
					testAccCheckSiteDeliveryTaskHttpSinkParams(resourceId, "x-auth", "test-header-value", "auth_token", "test-query-value"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskHttpImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":        "offline",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskHttpImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskHttpImportVerifyIgnore,
			},
		},
	})
}

var AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_http_testMap = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_http_testBasicDependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "advancedplan"
  %s
}
`, siteDeliveryTaskSiteSelection())
}

// Case resource_SiteDeliveryTask_oss_test_test
func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_oss_test_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_site_delivery_task.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_oss_test_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEsaSiteDeliveryTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_oss_test_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"oss_delivery": []map[string]interface{}{
						{
							"bucket_name": "test-log3",
							"region":      "cn-hongkong",
							"prefix_path": "",
							"aliuid":      "1097011697834102",
						},
					},
					"delivery_type": "oss",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskOssImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":        "offline",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskOssImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskOssImportVerifyIgnore,
			},
		},
	})
}

var AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_oss_test_testMap = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_oss_test_testBasicDependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "advancedplan"
  %s
}
`, siteDeliveryTaskSiteSelection())
}

// Case resource_SiteDeliveryTask_kafka_test_test
func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_kafka_test_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_site_delivery_task.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_kafka_test_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEsaSiteDeliveryTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_kafka_test_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"kafka_delivery": []map[string]interface{}{
						{
							"compress":       "lz4",
							"user_name":      "kafkaadmin",
							"machanism_type": "plain",
							"brokers": []string{
								"11.177.129.13:9092",
								"11.177.129.14:9092",
							},
							"balancer":  "kafka.LeastBytes",
							"topic":     "access",
							"user_auth": "true",
							"password":  "kafkaadmin-cdnlog",
						},
					},
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "kafka",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
					testAccCheck(map[string]string{}),
				),
			},
			{
				// The first successful create must be importable before any update runs.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskKafkaImportVerifyIgnore,
			},
			{
				// A standalone ImportStateVerify step preserves the current order checker's
				// previous-apply snapshot. Apply the permutation directly after that import;
				// the post-apply plan must be empty.
				Config: testAccConfig(map[string]interface{}{
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"kafka_delivery": []map[string]interface{}{
						{
							"compress":       "lz4",
							"user_name":      "kafkaadmin",
							"machanism_type": "plain",
							"brokers": []string{
								"11.177.129.14:9092",
								"11.177.129.13:9092",
							},
							"balancer":  "kafka.LeastBytes",
							"topic":     "access",
							"user_auth": "true",
							"password":  "kafkaadmin-cdnlog",
						},
					},
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "kafka",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskKafkaImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":        "offline",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskKafkaImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskKafkaImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"kafka_delivery": []map[string]interface{}{
						{
							"compress":       "lz4",
							"user_name":      "kafkaadmin",
							"machanism_type": "plain",
							"brokers": []string{
								"11.177.129.14:9092",
								"11.177.129.15:9092",
							},
							"balancer":  "kafka.LeastBytes",
							"topic":     "access",
							"user_auth": "true",
							"password":  "kafkaadmin-cdnlog",
						},
					},
				}),
				ExpectError: regexp.MustCompile(`kafka_delivery cannot be changed in place`),
			},
		},
	})
}

var AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_kafka_test_testMap = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_kafka_test_testBasicDependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "advancedplan"
  %s
}
`, siteDeliveryTaskSiteSelection())
}

// Case resource_SiteDeliveryTask_aws3_test_test
func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_aws3_test_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_site_delivery_task.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_aws3_test_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEsaSiteDeliveryTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_aws3_test_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":      "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":  "global",
					"discard_rate": "0.0",
					"task_name":    name,
					"s3_delivery": []map[string]interface{}{
						{
							"secret_key":             "qYl*****PJeFh",
							"endpoint":               "https://s3.oss-cn-hangzhou.aliyuncs.com",
							"vertify_type":           "",
							"region":                 "us-east-2",
							"bucket_path":            "openapi-test-esa/test",
							"server_side_encryption": "false",
							"access_key":             "AK****YMC",
							"prefix_path":            "logriver-test/log",
							"s3_cmpt":                "true",
						},
					},
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "aws3",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskS3ImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":        "offline",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskS3ImportVerifyIgnore,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: siteDeliveryTaskS3ImportVerifyIgnore,
			},
		},
	})
}

var AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_aws3_test_testMap = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_aws3_test_testBasicDependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "advancedplan"
  %s
}
`, siteDeliveryTaskSiteSelection())
}

// Test ESA SiteDeliveryTask persisted-import secret recovery. <<< Resource test cases, automatically generated.
// Case resource_SiteDeliveryTask_importSecretRecovery_test
func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_importSecretRecovery_test(t *testing.T) {
	cases := []struct {
		name               string
		deliveryType       string
		deliveryField      string
		configField        string
		sink               map[string]interface{}
		configDelivery     []map[string]interface{}
		secretPaths        []string
		importVerifyIgnore []string
		configuredValue    map[string]string
	}{
		{
			name: "http", deliveryType: "http", deliveryField: "HttpDelivery", configField: "http_delivery",
			sink: map[string]interface{}{
				"Compress": "gzip", "LogBodySuffix": "cdnVersion:1.0", "StandardAuthOn": false,
				"LogBodyPrefix": "cdnVersion:1.0", "DestUrl": "http://11.177.129.13:8081",
				"MaxBatchSize": 1000, "MaxRetry": 3, "TransformTimeout": 10, "MaxBatchMB": 5,
				"HeaderParam": map[string]interface{}{"x-auth": map[string]interface{}{"StaticValue": "test-header-value"}},
				"QueryParam":  map[string]interface{}{"auth_token": map[string]interface{}{"StaticValue": "test-query-value"}},
				"StandardAuthParam": map[string]interface{}{
					"PrivateKey": "terraform-import-key", "UrlPath": "v1/log/upload", "ExpiredTime": 300,
				},
			},
			configDelivery: []map[string]interface{}{{
				"compress": "gzip", "log_body_suffix": "cdnVersion:1.0", "standard_auth_on": "false",
				"log_body_prefix": "cdnVersion:1.0", "dest_url": "http://11.177.129.13:8081",
				"max_batch_size": "1000", "max_retry": "3", "transform_timeout": "10", "max_batch_mb": "5",
				"header_param": map[string]interface{}{"x-auth": "test-header-value"},
				"query_param":  map[string]interface{}{"auth_token": "test-query-value"},
				"standard_auth_param": []map[string]interface{}{{
					"private_key": "terraform-import-key", "url_path": "v1/log/upload", "expired_time": "300",
				}},
			}},
			secretPaths:        []string{"http_delivery.0.standard_auth_param.0.private_key"},
			importVerifyIgnore: siteDeliveryTaskHttpImportVerifyIgnore,
			configuredValue:    map[string]string{"http_delivery.0.standard_auth_param.0.private_key": "terraform-import-key"},
		},
		{
			name: "kafka", deliveryType: "kafka", deliveryField: "KafkaDelivery", configField: "kafka_delivery",
			sink: map[string]interface{}{
				"Compress": "lz4", "UserName": "kafkaadmin", "MachanismType": "plain",
				"Brokers":  []string{"11.177.129.13:9092", "11.177.129.14:9092"},
				"Balancer": "kafka.LeastBytes", "Topic": "access", "UserAuth": true, "Password": "terraform-import-password",
			},
			configDelivery: []map[string]interface{}{{
				"compress": "lz4", "user_name": "kafkaadmin", "machanism_type": "plain",
				"brokers":  []string{"11.177.129.13:9092", "11.177.129.14:9092"},
				"balancer": "kafka.LeastBytes", "topic": "access", "user_auth": "true", "password": "terraform-import-password",
			}},
			secretPaths:        []string{"kafka_delivery.0.password"},
			importVerifyIgnore: siteDeliveryTaskKafkaImportVerifyIgnore,
			configuredValue:    map[string]string{"kafka_delivery.0.password": "terraform-import-password"},
		},
		{
			name: "s3", deliveryType: "aws3", deliveryField: "S3Delivery", configField: "s3_delivery",
			sink: map[string]interface{}{
				"SecretKey": "terraform-import-secret", "Endpoint": "https://s3.oss-cn-hangzhou.aliyuncs.com",
				"VertifyType": "", "Region": "us-east-2", "BucketPath": "openapi-test-esa/test",
				"ServerSideEncryption": false, "AccessKey": "terraform-import-access",
				"PrefixPath": "logriver-test/log", "S3Cmpt": true,
			},
			configDelivery: []map[string]interface{}{{
				"secret_key": "terraform-import-secret", "endpoint": "https://s3.oss-cn-hangzhou.aliyuncs.com",
				"vertify_type": "", "region": "us-east-2", "bucket_path": "openapi-test-esa/test",
				"server_side_encryption": "false", "access_key": "terraform-import-access",
				"prefix_path": "logriver-test/log", "s3_cmpt": "true",
			}},
			secretPaths:        []string{"s3_delivery.0.secret_key", "s3_delivery.0.access_key"},
			importVerifyIgnore: siteDeliveryTaskS3ImportVerifyIgnore,
			configuredValue: map[string]string{
				"s3_delivery.0.secret_key": "terraform-import-secret", "s3_delivery.0.access_key": "terraform-import-access",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resourceId := "alicloud_esa_site_delivery_task.default"
			rand := tfacctest.RandIntRange(10000, 99999)
			name := fmt.Sprintf("tf-testacc%sesasdtimport%d", acctest.DefaultRegionToTest, rand)
			importedName := name + "-adopted"
			importId := ""
			testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_http_testBasicDependence)
			configValues := func(taskName string) map[string]interface{} {
				return map[string]interface{}{
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     taskName,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": tc.deliveryType,
					tc.configField:  tc.configDelivery,
				}
			}
			resource.Test(t, resource.TestCase{
				PreCheck: func() {
					acctest.PreCheck(t)
					acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
				},
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
				CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
				Steps: []resource.TestStep{
					{
						Config: testAccConfig(configValues(name)),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
							func(s *terraform.State) error {
								siteId, _, err := testAccSiteDeliveryTaskSiteId(s, resourceId)
								if err != nil {
									return err
								}
								importId = siteId + ":" + importedName
								if err := testAccSiteDeliveryTaskCreateDeliveryOutOfBand(t, importedName, tc.deliveryType, tc.deliveryField, tc.sink)(s); err != nil {
									return err
								}
								return testAccCheckSiteDeliveryTaskResponsePlaceholders(importId, tc.name)(s)
							},
						),
					},
					{
						Config:  testAccConfig(configValues(name)),
						Destroy: true,
					},
					{
						Config:             testAccConfig(configValues(importedName)),
						ResourceName:       resourceId,
						ImportState:        true,
						ImportStatePersist: true,
						ImportStateIdFunc: func(s *terraform.State) (string, error) {
							if importId == "" {
								return "", fmt.Errorf("out-of-band import ID was not captured")
							}
							return importId, nil
						},
						ImportStateCheck: func(states []*terraform.InstanceState) error {
							if len(states) != 1 || states[0] == nil {
								return fmt.Errorf("expected one imported site delivery task state, got %d", len(states))
							}
							for _, path := range tc.secretPaths {
								if value, exists := states[0].Attributes[path]; exists && value != "" {
									return fmt.Errorf("imported secret %s unexpectedly contains a response value", path)
								}
							}
							return nil
						},
					},
					{
						Config:             testAccConfig(configValues(importedName)),
						PlanOnly:           true,
						ExpectNonEmptyPlan: true,
					},
					{
						Config:  testAccConfig(configValues(importedName)),
						Destroy: true,
					},
					{
						Config: testAccConfig(configValues(importedName)),
						Check: resource.ComposeTestCheckFunc(
							func(s *terraform.State) error {
								checks := make([]resource.TestCheckFunc, 0, len(tc.configuredValue)+1)
								checks = append(checks, resource.TestCheckResourceAttr(resourceId, "id", importId))
								for path, value := range tc.configuredValue {
									checks = append(checks, resource.TestCheckResourceAttr(resourceId, path, value))
								}
								return resource.ComposeTestCheckFunc(checks...)(s)
							},
						),
					},
					{
						ResourceName:            resourceId,
						ImportState:             true,
						ImportStateVerify:       true,
						ImportStateVerifyIgnore: tc.importVerifyIgnore,
					},
				},
			})
		})
	}
}

func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_first_online_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_site_delivery_task.default"
	ra := acctest.ResourceAttrInit(resourceId, siteDeliveryTaskFirstOnlineTestMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEsaSiteDeliveryTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%d", acctest.DefaultRegionToTest, rand)
	sls := siteDeliveryTaskSlsFixtureFromName(name)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, siteDeliveryTaskFirstOnlineTestBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccSiteDeliveryTaskPreCheck(t, sls)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"sls_delivery": []map[string]interface{}{
						{
							"sls_project":   "${alicloud_log_project.default.name}",
							"sls_region":    sls.Region,
							"sls_log_store": "${alicloud_log_store.default.name}",
						},
					},
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "sls",
					"status":        "invalid",
				}),
				ExpectError: regexp.MustCompile(`expected status to be one of`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sls_delivery": []map[string]interface{}{
						{
							"sls_project":   "${alicloud_log_project.default.name}",
							"sls_region":    sls.Region,
							"sls_log_store": "${alicloud_log_store.default.name}",
						},
					},
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "sls",
					"status":        "online",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
					testAccCheckSiteDeliveryTaskSlsFixture(sls),
					testAccCheck(map[string]string{
						"status": "online",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "offline",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "offline",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "online",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "online",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Same config as the previous step: re-applying must produce no change.
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "online",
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

var siteDeliveryTaskFirstOnlineTestMap = map[string]string{
	"id": acctest.CHECKSET,
}

func siteDeliveryTaskFirstOnlineTestBasicDependence(name string) string {
	return siteDeliveryTaskBasicDependence(siteDeliveryTaskSlsFixtureFromName(name))
}

// Test ESA SiteDeliveryTask first create with status offline. <<< Resource test cases, automatically generated.
// Case resource_SiteDeliveryTask_first_offline_test
func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_first_offline_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_site_delivery_task.default"
	ra := acctest.ResourceAttrInit(resourceId, siteDeliveryTaskFirstOfflineTestMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEsaSiteDeliveryTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%d", acctest.DefaultRegionToTest, rand)
	sls := siteDeliveryTaskSlsFixtureFromName(name)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, siteDeliveryTaskFirstOfflineTestBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccSiteDeliveryTaskPreCheck(t, sls)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"sls_delivery": []map[string]interface{}{
						{
							"sls_project":   "${alicloud_log_project.default.name}",
							"sls_region":    sls.Region,
							"sls_log_store": "${alicloud_log_store.default.name}",
						},
					},
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "sls",
					"status":        "offline",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
					testAccCheckSiteDeliveryTaskSlsFixture(sls),
					testAccCheck(map[string]string{
						"status": "offline",
					}),
					testAccCheckSiteDeliveryTaskOfflineListed(resourceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "offline",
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

var siteDeliveryTaskFirstOfflineTestMap = map[string]string{
	"id": acctest.CHECKSET,
}

func siteDeliveryTaskFirstOfflineTestBasicDependence(name string) string {
	return siteDeliveryTaskBasicDependence(siteDeliveryTaskSlsFixtureFromName(name))
}

// Case resource_SiteDeliveryTask_disappears_test
// 覆盖删除后回读语义：GetSiteDeliveryTask 对已删除任务返回 400 InternalError（非 404），因此
// Read 必须用完整成功的 ListSiteDeliveryTasks 才能判定任务消失并清理 state；同站点其它任务
// （非目标）不得受影响。已删除任务再次 Delete 的 400/406 也在本用例覆盖。
func TestAccAliCloudESASiteDeliveryTaskresource_SiteDeliveryTask_disappears_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_site_delivery_task.default"
	ra := acctest.ResourceAttrInit(resourceId, siteDeliveryTaskDisappearsTestMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeEsaSiteDeliveryTask")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%d", acctest.DefaultRegionToTest, rand)
	bystander := fmt.Sprintf("tf-testAcc%sESASiteDeliveryTask%db", acctest.DefaultRegionToTest, rand)
	sls := siteDeliveryTaskSlsFixtureFromName(name)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, siteDeliveryTaskDisappearsTestBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccSiteDeliveryTaskPreCheck(t, sls)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSiteDeliveryTaskDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"sls_delivery": []map[string]interface{}{
						{
							"sls_project":   "${alicloud_log_project.default.name}",
							"sls_region":    sls.Region,
							"sls_log_store": "${alicloud_log_store.default.name}",
						},
					},
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "sls",
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_esa_sites.default", "sites.#", "1"),
					testAccCheckSiteDeliveryTaskSlsFixture(sls),
					testAccCheck(map[string]string{}),
					testAccCheckSiteDeliveryTaskListed(resourceId, true),
				),
			},
			{
				// The first successful create must be importable before the disappearance
				// counterexample mutates the task out of band.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// 任务被带外删除后，Read 只能凭成功 List 证明其消失并清空 state，随后 plan 重新创建。
				Config: testAccConfig(map[string]interface{}{
					"sls_delivery": []map[string]interface{}{
						{
							"sls_project":   "${alicloud_log_project.default.name}",
							"sls_region":    sls.Region,
							"sls_log_store": "${alicloud_log_store.default.name}",
						},
					},
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "sls",
				}),
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					testAccSiteDeliveryTaskCreateOutOfBand(t, bystander, sls),
					testAccSiteDeliveryTaskDeleteOutOfBand(resourceId),
					testAccSiteDeliveryTaskRepeatDeleteOutOfBand(resourceId),
					testAccCheckSiteDeliveryTaskListed(resourceId, false),
					testAccCheckSiteDeliveryTaskByNameListed(bystander, true),
				),
			},
			{
				// 目标任务被重新创建；同站点的非目标任务保持存在，最后带外清理旁观任务。
				Config: testAccConfig(map[string]interface{}{
					"sls_delivery": []map[string]interface{}{
						{
							"sls_project":   "${alicloud_log_project.default.name}",
							"sls_region":    sls.Region,
							"sls_log_store": "${alicloud_log_store.default.name}",
						},
					},
					"site_id":       "${data.alicloud_esa_sites.default.sites.0.site_id}",
					"data_center":   "global",
					"discard_rate":  "0.0",
					"task_name":     name,
					"business_type": "dcdn_log_access_l1",
					"field_name":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
					"delivery_type": "sls",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
					testAccCheckSiteDeliveryTaskListed(resourceId, true),
					testAccCheckSiteDeliveryTaskByNameListed(bystander, true),
					testAccSiteDeliveryTaskDeleteByNameOutOfBand(bystander),
					testAccCheckSiteDeliveryTaskByNameListed(bystander, false),
					testAccCheckSiteDeliveryTaskListed(resourceId, true),
				),
			},
			{
				// The re-created task must import back to the same state.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var siteDeliveryTaskDisappearsTestMap = map[string]string{
	"id": acctest.CHECKSET,
}

func siteDeliveryTaskDisappearsTestBasicDependence(name string) string {
	return siteDeliveryTaskBasicDependence(siteDeliveryTaskSlsFixtureFromName(name))
}

// Test ESA SiteDeliveryTask. <<< Resource test cases, automatically generated.

// testAccSiteDeliveryTaskSinkParam 在 GetSiteDeliveryTask 返回的 SinkConfig 中定位指定参数集合。
// SinkConfig 在 OpenAPI 中为 any 类型，实际可能是对象或 JSON 字符串，两种形态都做兼容。
func testAccSiteDeliveryTaskSinkParam(sinkConfig interface{}, paramName string) map[string]interface{} {
	switch value := sinkConfig.(type) {
	case string:
		var decoded interface{}
		if err := json.Unmarshal([]byte(value), &decoded); err == nil {
			return testAccSiteDeliveryTaskSinkParam(decoded, paramName)
		}
	case []byte:
		return testAccSiteDeliveryTaskSinkParam(string(value), paramName)
	case map[string]interface{}:
		for key, item := range value {
			if strings.EqualFold(key, paramName) {
				if params, ok := item.(map[string]interface{}); ok {
					return params
				}
			}
		}
		for _, item := range value {
			if params := testAccSiteDeliveryTaskSinkParam(item, paramName); params != nil {
				return params
			}
		}
	}
	return nil
}

// testAccSiteDeliveryTaskSinkParamValue 读取参数集合中指定 key 的保存值，只接受
// {"StaticValue":"..."} 形态：扁平字符串视为未按契约保存，避免修复前的扁平序列化也能通过。
func testAccSiteDeliveryTaskSinkParamValue(params map[string]interface{}, key string) (string, bool) {
	for paramKey, paramValue := range params {
		if !strings.EqualFold(paramKey, key) {
			continue
		}
		switch value := paramValue.(type) {
		case map[string]interface{}:
			for staticKey, staticValueItem := range value {
				if strings.EqualFold(staticKey, "StaticValue") {
					text, ok := staticValueItem.(string)
					return text, ok
				}
			}
			return "", false
		case string:
			// 服务端可能把整个参数对象编码成 JSON 字符串；要求解码后仍是 StaticValue 形态。
			var decoded map[string]interface{}
			if err := json.Unmarshal([]byte(value), &decoded); err == nil {
				if staticItem, found := decoded["StaticValue"]; found {
					if text, ok := staticItem.(string); ok {
						return text, true
					}
				}
			}
			return "", false
		}
		return "", false
	}
	return "", false
}

func testAccSiteDeliveryTaskSinkField(sinkConfig interface{}, key string) (interface{}, bool) {
	switch value := sinkConfig.(type) {
	case string:
		var decoded interface{}
		if err := json.Unmarshal([]byte(value), &decoded); err == nil {
			return testAccSiteDeliveryTaskSinkField(decoded, key)
		}
	case []byte:
		return testAccSiteDeliveryTaskSinkField(string(value), key)
	case map[string]interface{}:
		for currentKey, item := range value {
			if strings.EqualFold(currentKey, key) {
				return item, true
			}
		}
		for _, item := range value {
			if found, ok := testAccSiteDeliveryTaskSinkField(item, key); ok {
				return found, true
			}
		}
	}
	return nil, false
}

func testAccSiteDeliveryTaskZeroPlaceholder(value interface{}) bool {
	switch v := value.(type) {
	case float64:
		return v == 0
	case json.Number:
		return v.String() == "0"
	case string:
		return v == "" || v == "0"
	default:
		return false
	}
}

func testAccCheckSiteDeliveryTaskResponsePlaceholders(importId, deliveryType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := esa.NewService(client).DescribeEsaSiteDeliveryTask(importId)
		if err != nil {
			return err
		}
		sinkConfig := object["SinkConfig"]
		switch deliveryType {
		case "http":
			for _, key := range []string{"MaxRetry", "ExpiredTime"} {
				value, ok := testAccSiteDeliveryTaskSinkField(sinkConfig, key)
				if ok && !testAccSiteDeliveryTaskZeroPlaceholder(value) {
					return fmt.Errorf("%s SinkConfig.%s = %#v, want omission or a zero placeholder", importId, key, value)
				}
			}
		case "kafka":
			for _, key := range []string{"UserName", "MachanismType"} {
				value, ok := testAccSiteDeliveryTaskSinkField(sinkConfig, key)
				text, stringValue := value.(string)
				if !ok || !stringValue || text != "" {
					return fmt.Errorf("%s SinkConfig.%s = %#v, want an empty-string placeholder", importId, key, value)
				}
			}
		}
		return nil
	}
}

// testAccCheckSiteDeliveryTaskHttpSinkParams 通过只读查询接口断言 HTTP 投递的
// HeaderParam/QueryParam 值已被服务端实际保存，而不是仅证明 Create 被接受。取值助手只接受
// {"StaticValue":"..."} 形态（对象或等价的 JSON 字符串），因此该断言同时证明服务端保存的是
// 修复后的嵌套形态，扁平字符串不会通过。
func testAccCheckSiteDeliveryTaskHttpSinkParams(resourceId, headerKey, headerValue, queryKey, queryValue string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		esaServiceV2 := esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
		object, err := esaServiceV2.DescribeEsaSiteDeliveryTask(rs.Primary.ID)
		if err != nil {
			return err
		}
		sinkConfig, ok := object["SinkConfig"]
		if !ok {
			return fmt.Errorf("GetSiteDeliveryTask response has no SinkConfig: %v", object)
		}
		headerParams := testAccSiteDeliveryTaskSinkParam(sinkConfig, "HeaderParam")
		if savedValue, found := testAccSiteDeliveryTaskSinkParamValue(headerParams, headerKey); !found || savedValue != headerValue {
			return fmt.Errorf("HeaderParam %q is not persisted as expected: found=%t, savedValue=%q, want %q, SinkConfig=%v", headerKey, found, savedValue, headerValue, sinkConfig)
		}
		queryParams := testAccSiteDeliveryTaskSinkParam(sinkConfig, "QueryParam")
		if savedValue, found := testAccSiteDeliveryTaskSinkParamValue(queryParams, queryKey); !found || savedValue != queryValue {
			return fmt.Errorf("QueryParam %q is not persisted as expected: found=%t, savedValue=%q, want %q, SinkConfig=%v", queryKey, found, savedValue, queryValue, sinkConfig)
		}
		return nil
	}
}

// testAccCheckSiteDeliveryTaskDestroy 用完整成功的 ListSiteDeliveryTasks 证明任务已删除。
// GetSiteDeliveryTask 对不存在的任务返回 400 InternalError 而非 404，不能用于销毁判定；List
// 失败时删除状态即为未证实，直接报错而不当作已销毁。
func testAccCheckSiteDeliveryTaskDestroy(s *terraform.State) error {
	esaServiceV2 := esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_esa_site_delivery_task" {
			continue
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("unexpected id format %q", rs.Primary.ID)
		}
		exists, err := esaServiceV2.SiteDeliveryTaskExists(parts[0], parts[1])
		if err != nil {
			return fmt.Errorf("checking destroy of %s: ListSiteDeliveryTasks failed, absence is unproven: %v", rs.Primary.ID, err)
		}
		if exists {
			return fmt.Errorf("resource %s still exists in ListSiteDeliveryTasks", rs.Primary.ID)
		}
	}
	return nil
}

func testAccSiteDeliveryTaskSiteId(s *terraform.State, resourceId string) (string, string, error) {
	rs, ok := s.RootModule().Resources[resourceId]
	if !ok {
		return "", "", fmt.Errorf("resource %s not found in state", resourceId)
	}
	parts := strings.SplitN(rs.Primary.ID, ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("unexpected id format %q", rs.Primary.ID)
	}
	return parts[0], parts[1], nil
}

func testAccCheckSiteDeliveryTaskListed(resourceId string, want bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		siteId, taskName, err := testAccSiteDeliveryTaskSiteId(s, resourceId)
		if err != nil {
			return err
		}
		esaServiceV2 := esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
		exists, err := esaServiceV2.SiteDeliveryTaskExists(siteId, taskName)
		if err != nil {
			return err
		}
		if exists != want {
			return fmt.Errorf("task %s:%s listed=%t, want %t", siteId, taskName, exists, want)
		}
		return nil
	}
}

func testAccCheckSiteDeliveryTaskOfflineListed(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		siteId, taskName, err := testAccSiteDeliveryTaskSiteId(s, resourceId)
		if err != nil {
			return err
		}
		esaServiceV2 := esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
		tasks, err := esaServiceV2.ListSiteDeliveryTasks(siteId)
		if err != nil {
			return err
		}
		for _, task := range tasks {
			if task["TaskName"] == taskName && task["Status"] == "offline" {
				return nil
			}
		}
		return fmt.Errorf("task %s:%s was not returned by ListSiteDeliveryTasks with Status=offline", siteId, taskName)
	}
}

func testAccCheckSiteDeliveryTaskByNameListed(taskName string, want bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceId := "alicloud_esa_site_delivery_task.default"
		siteId, _, err := testAccSiteDeliveryTaskSiteId(s, resourceId)
		if err != nil {
			return err
		}
		esaServiceV2 := esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
		exists, err := esaServiceV2.SiteDeliveryTaskExists(siteId, taskName)
		if err != nil {
			return err
		}
		if exists != want {
			return fmt.Errorf("task %s:%s listed=%t, want %t", siteId, taskName, exists, want)
		}
		return nil
	}
}

// testAccSiteDeliveryTaskCreateOutOfBand creates the bystander task outside Terraform state and
// registers its cleanup immediately, before any later check in the case can fail. The cleanup is
// bound to the site and task captured here, so it keeps working after the state read below is no
// longer available (for example once the target task has been deleted out of band and removed from
// state). The out-of-band task delivers into the same verified SLS fixture as the resource under
// test.
func testAccSiteDeliveryTaskCreateOutOfBand(t *testing.T, taskName string, sls siteDeliveryTaskSlsFixture) resource.TestCheckFunc {
	return testAccSiteDeliveryTaskCreateDeliveryOutOfBand(t, taskName, "sls", "SlsDelivery", map[string]interface{}{
		"SLSProject":  sls.Project,
		"SLSRegion":   sls.Region,
		"SLSLogStore": sls.LogStore,
	})
}

func testAccSiteDeliveryTaskCreateRPC(client *connectivity.AliyunClient, request map[string]interface{}) error {
	_, err := client.RpcPost("ESA", "2024-09-10", "CreateSiteDeliveryTask", map[string]interface{}{}, request, false)
	return err
}

func testAccSiteDeliveryTaskCreateDeliveryOutOfBand(t *testing.T, taskName, deliveryType, deliveryField string, sink map[string]interface{}) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		siteId, _, err := testAccSiteDeliveryTaskSiteId(s, "alicloud_esa_site_delivery_task.default")
		if err != nil {
			return err
		}
		sinkConfig, err := json.Marshal(sink)
		if err != nil {
			return fmt.Errorf("encoding %s for the out-of-band task failed: %v", deliveryField, err)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		esaServiceV2 := esa.NewService(client)
		request := map[string]interface{}{
			"SiteId":       siteId,
			"TaskName":     taskName,
			"DataCenter":   "global",
			"DeliveryType": deliveryType,
			"BusinessType": "dcdn_log_access_l1",
			"DiscardRate":  0.0,
			"FieldName":    "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID",
			deliveryField:  string(sinkConfig),
		}
		err = testAccSiteDeliveryTaskCreateOutOfBandWithCleanup(t, siteId, taskName,
			func(siteId, taskName string) (bool, error) {
				return esaServiceV2.SiteDeliveryTaskExists(siteId, taskName)
			},
			func() error {
				return testAccSiteDeliveryTaskCreateRPC(client, request)
			},
			func() {
				testAccSiteDeliveryTaskRegisterOutOfBandCleanup(t, siteId, taskName)
			})
		if err != nil {
			return fmt.Errorf("creating bystander task %s failed: %w", taskName, err)
		}
		return nil
	}
}

// testAccSiteDeliveryTaskRegisterOutOfBandCleanup is the acceptance-test wiring of
// the exported out-of-band cleanup registration with the live ESA client.
func testAccSiteDeliveryTaskRegisterOutOfBandCleanup(t *testing.T, siteId, taskName string) {
	esaServiceV2 := esa.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	start := time.Now()
	remaining := func() time.Duration {
		return time.Minute - time.Since(start)
	}
	exists := func(siteId, taskName string) (bool, error) {
		return esaServiceV2.SiteDeliveryTaskExists(siteId, taskName, remaining)
	}
	testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(t, siteId, taskName, exists, func() error {
		if remaining() <= 0 {
			return fmt.Errorf("out-of-band cleanup of %s:%s timed out", siteId, taskName)
		}
		return testAccSiteDeliveryTaskDelete(siteId, taskName)
	})
}
func testAccSiteDeliveryTaskDeleteOutOfBand(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		siteId, taskName, err := testAccSiteDeliveryTaskSiteId(s, resourceId)
		if err != nil {
			return err
		}
		return testAccSiteDeliveryTaskDelete(siteId, taskName)
	}
}

func testAccSiteDeliveryTaskRepeatDeleteOutOfBand(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		siteId, taskName, err := testAccSiteDeliveryTaskSiteId(s, resourceId)
		if err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		request := map[string]interface{}{"SiteId": siteId, "TaskName": taskName}
		_, err = client.RpcPost("ESA", "2024-09-10", "DeleteSiteDeliveryTask", map[string]interface{}{}, request, true)
		if err == nil {
			return fmt.Errorf("repeated out-of-band delete of %s:%s unexpectedly succeeded", siteId, taskName)
		}
		if !strings.Contains(err.Error(), "code: 400") && !strings.Contains(err.Error(), "code: 406") {
			return fmt.Errorf("repeated out-of-band delete of %s:%s returned an unexpected error: %w", siteId, taskName, err)
		}
		return nil
	}
}

func testAccSiteDeliveryTaskDeleteByNameOutOfBand(taskName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		siteId, _, err := testAccSiteDeliveryTaskSiteId(s, "alicloud_esa_site_delivery_task.default")
		if err != nil {
			return err
		}
		return testAccSiteDeliveryTaskDelete(siteId, taskName)
	}
}

func TestUnitAliCloudEsaSiteDeliveryTaskOutOfBandCleanup(t *testing.T) {
	const siteId = "185447364102380"
	const bystander = "bystander-task"
	const otherTask = "someone-elses-task"

	t.Run("CreateErrorAfterServerAcceptanceStillCleansUp", func(t *testing.T) {
		registrar := &siteDeliveryTaskCleanupRecorder{}
		present := false
		removed := 0
		createErr := fmt.Errorf("create response was lost")
		err := testAccSiteDeliveryTaskCreateOutOfBandWithCleanup(registrar, siteId, bystander,
			func(string, string) (bool, error) { return present, nil },
			func() error {
				present = true
				return createErr
			},
			func() {
				testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(registrar, siteId, bystander,
					func(string, string) (bool, error) { return present, nil },
					func() error {
						present = false
						removed++
						return nil
					})
			})
		assert.ErrorIs(t, err, createErr)
		assert.Len(t, registrar.cleanups, 1, "cleanup must be registered before Create can fail")
		registrar.runCleanups()
		assert.False(t, present)
		assert.Equal(t, 1, removed)
		assert.Empty(t, registrar.errors)
	})

	t.Run("PreexistingSameNameTaskIsNotCreatedOrDeleted", func(t *testing.T) {
		registrar := &siteDeliveryTaskCleanupRecorder{}
		createCalls := 0
		registerCalls := 0
		err := testAccSiteDeliveryTaskCreateOutOfBandWithCleanup(registrar, siteId, bystander,
			func(string, string) (bool, error) { return true, nil },
			func() error {
				createCalls++
				return nil
			},
			func() { registerCalls++ })
		assert.ErrorContains(t, err, "already exists")
		assert.Zero(t, createCalls)
		assert.Zero(t, registerCalls)
		assert.Empty(t, registrar.cleanups)
	})

	t.Run("RunsWhenTheCaseFailsMidwayAndLeavesOtherTasksAlone", func(t *testing.T) {
		registrar := &siteDeliveryTaskCleanupRecorder{}
		probed := make([]string, 0, 1)
		removed := 0
		testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(registrar, siteId, bystander,
			func(gotSiteId, gotTaskName string) (bool, error) {
				assert.Equal(t, siteId, gotSiteId)
				probed = append(probed, gotTaskName)
				return gotTaskName == bystander, nil
			},
			func() error {
				removed++
				return nil
			})
		assert.Len(t, registrar.cleanups, 1, "cleanup must be registered before a later check can fail")

		registrar.runCleanups()
		assert.Equal(t, []string{bystander}, probed)
		assert.Equal(t, 1, removed)
		assert.NotContains(t, probed, otherTask)
		assert.Empty(t, registrar.errors)
	})

	t.Run("ConvergesWhenALaterListProvesTheTaskGone", func(t *testing.T) {
		registrar := &siteDeliveryTaskCleanupRecorder{}
		probes := 0
		testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(registrar, siteId, bystander,
			func(string, string) (bool, error) {
				probes++
				return probes == 1, nil
			},
			func() error { return fmt.Errorf("code: 406, get project error") })
		registrar.runCleanups()
		assert.Equal(t, 2, probes)
		assert.Empty(t, registrar.errors)
	})

	t.Run("ReportsDeleteFailureWhenTheTaskIsStillListed", func(t *testing.T) {
		registrar := &siteDeliveryTaskCleanupRecorder{}
		testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(registrar, siteId, bystander,
			func(string, string) (bool, error) { return true, nil },
			func() error { return fmt.Errorf("code: 500, backend failure") })
		registrar.runCleanups()
		assert.Len(t, registrar.errors, 1)
		assert.Contains(t, registrar.errors[0], "backend failure")
	})

	t.Run("ReportsWhenAbsenceCannotBeProven", func(t *testing.T) {
		registrar := &siteDeliveryTaskCleanupRecorder{}
		testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(registrar, siteId, bystander,
			func(string, string) (bool, error) { return false, fmt.Errorf("code: 400, list denied") },
			func() error { return fmt.Errorf("code: 406, get project error") })
		registrar.runCleanups()
		assert.Len(t, registrar.errors, 1)
	})

	t.Run("ReportsThePreListErrorEvenWhenRemoveSucceeds", func(t *testing.T) {
		registrar := &siteDeliveryTaskCleanupRecorder{}
		removed := false
		testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(registrar, siteId, bystander,
			func(string, string) (bool, error) { return false, fmt.Errorf("code: 400, list denied") },
			func() error { removed = true; return nil })
		registrar.runCleanups()
		assert.False(t, removed, "the cleanup must not delete what it could not List")
		assert.Len(t, registrar.errors, 1)
		assert.Contains(t, registrar.errors[0], "list denied")
	})

	t.Run("ReportsDeleteAndPostListFailures", func(t *testing.T) {
		registrar := &siteDeliveryTaskCleanupRecorder{}
		probes := 0
		testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(registrar, siteId, bystander,
			func(string, string) (bool, error) {
				probes++
				if probes == 1 {
					return true, nil
				}
				return false, fmt.Errorf("code: 400, list denied")
			},
			func() error { return fmt.Errorf("code: 500, backend failure") })
		registrar.runCleanups()
		assert.Len(t, registrar.errors, 1)
		assert.Contains(t, registrar.errors[0], "backend failure")
		assert.Contains(t, registrar.errors[0], "list denied", "the cleanup must report why absence could not be proven")
	})
}

func TestUnitAliCloudEsaSiteDeliveryTaskSlsFixtureFromName(t *testing.T) {
	t.Setenv(siteDeliveryTaskSlsRegionEnv, "")
	fixture := siteDeliveryTaskSlsFixtureFromName("tf-testAccEsaSdt-Case-123")
	assert.Equal(t, "tf-testaccesasdt-case-123-project", fixture.Project)
	assert.Equal(t, "tf-testaccesasdt-case-123-store", fixture.LogStore)
	assert.Equal(t, siteDeliveryTaskSlsDefaultRegion, fixture.Region)

	t.Setenv(siteDeliveryTaskSlsRegionEnv, "cn-shanghai")
	assert.Equal(t, "cn-shanghai", siteDeliveryTaskSlsFixtureFromName("tf-testacc").Region)
}

func TestUnitAliCloudEsaSiteDeliveryTaskSiteSelection(t *testing.T) {
	t.Setenv(siteDeliveryTaskSiteNameEnv, "")
	assert.Equal(t, siteDeliveryTaskDefaultSiteName, siteDeliveryTaskSiteNameFromEnv())
	assert.Contains(t, siteDeliveryTaskSiteSelection(), "site_search_type = \"exact\"")
	t.Setenv(siteDeliveryTaskSiteNameEnv, "fixture.example.com")
	assert.Equal(t, "fixture.example.com", siteDeliveryTaskSiteNameFromEnv())
	assert.Contains(t, siteDeliveryTaskSiteSelection(), "site_name = \"fixture.example.com\"")
}

func testAccSiteDeliveryTaskRPCClient(t *testing.T, handler http.HandlerFunc) *connectivity.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	staticCredential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-secret-key"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("esa", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	client, err := connectivity.NewClient(&connectivity.Config{
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-secret-key", Credential: staticCredential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestUnitAliCloudEsaSiteDeliveryTaskOutOfBandCreateDoesNotReplay(t *testing.T) {
	var createCalls int32
	var present int32
	client := testAccSiteDeliveryTaskRPCClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse RPC request: %v", err)
			return
		}
		if got := r.Form.Get("Action"); got != "CreateSiteDeliveryTask" {
			t.Errorf("Action = %q, want CreateSiteDeliveryTask", got)
		}
		atomic.AddInt32(&createCalls, 1)
		atomic.StoreInt32(&present, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Code": "InternalError", "Message": "An internal exception occurred, please try again later.", "RequestId": "mock-create",
		})
	})
	registrar := &siteDeliveryTaskCleanupRecorder{}
	err := testAccSiteDeliveryTaskCreateOutOfBandWithCleanup(registrar, "123456", "task",
		func(string, string) (bool, error) { return atomic.LoadInt32(&present) == 1, nil },
		func() error {
			return testAccSiteDeliveryTaskCreateRPC(client, map[string]interface{}{"SiteId": "123456", "TaskName": "task"})
		},
		func() {
			testAccSiteDeliveryTaskRegisterOutOfBandCleanupWithApis(registrar, "123456", "task",
				func(string, string) (bool, error) { return atomic.LoadInt32(&present) == 1, nil },
				func() error { atomic.StoreInt32(&present, 0); return nil })
		})
	assert.ErrorContains(t, err, "InternalError")
	assert.Len(t, registrar.cleanups, 1)
	registrar.runCleanups()
	assert.Equal(t, int32(1), atomic.LoadInt32(&createCalls))
	assert.Zero(t, atomic.LoadInt32(&present))
	assert.Empty(t, registrar.errors)
}

func testAccSiteDeliveryTaskDelete(siteId, taskName string) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	request := map[string]interface{}{
		"SiteId":   siteId,
		"TaskName": taskName,
	}
	if _, err := client.RpcPost("ESA", "2024-09-10", "DeleteSiteDeliveryTask", map[string]interface{}{}, request, true); err != nil {
		return fmt.Errorf("out-of-band delete of %s:%s failed: %v", siteId, taskName, err)
	}
	return nil
}
