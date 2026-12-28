package threatdetection_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/threatdetection"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The Web Lock service authorizes a limited number of servers per account
// (the test account has a single authorization), so tests that bind different
// servers must not run concurrently on the shared account. The file lock
// serializes them across the concurrently executed acceptance test cases.
func testAccWebLockBindLockSingleton(t *testing.T) {
	t.Helper()
	file, err := os.OpenFile("/tmp/alicloud-threat-detection-web-lock-bind.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("opening the Web Lock Bind singleton lock: %s", err)
	}
	startedWaiting := time.Now()
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		file.Close()
		t.Fatalf("locking the Web Lock Bind singleton: %s", err)
	}
	t.Logf("Web Lock Bind singleton lock acquired at %s after %s", time.Now().UTC().Format(time.RFC3339Nano), time.Since(startedWaiting))
	t.Cleanup(func() {
		if err := syscall.Flock(int(file.Fd()), syscall.LOCK_UN); err != nil {
			t.Errorf("unlocking the Web Lock Bind singleton: %s", err)
		}
		if err := file.Close(); err != nil {
			t.Errorf("closing the Web Lock Bind singleton lock: %s", err)
		}
		t.Logf("Web Lock Bind singleton lock released at %s", time.Now().UTC().Format(time.RFC3339Nano))
	})
}

// TestAccAliCloudThreatDetectionWebLockBind_basic covers the whitelist
// protection scenario: minimal required properties plus the whitelist file
// type, the in-place status switch (on/off), directory trailing slash
// equivalence, Import after each successful step and destroy.
func TestAccAliCloudThreatDetectionWebLockBind_basic(t *testing.T) {
	testAccWebLockBindLockSingleton(t)
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_web_lock_bind.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionWebLockBindMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewSasService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeWebLockBind")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sThreatDetectionWebLockBind%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionWebLockBindBasicDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"uuid":                "${data.alicloud_threat_detection_assets.default.ids.2}",
					"dir":                 "/tmp",
					"mode":                "whitelist",
					"defence_mode":        "audit",
					"local_backup_dir":    "/usr/local/aegis/bak",
					"inclusive_file_type": "php;jsp;asp;aspx;js;cgi;html;htm;xml;shtml;shtm;jpg",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"uuid":                acctest.CHECKSET,
						"dir":                 "/tmp",
						"mode":                "whitelist",
						"defence_mode":        "audit",
						"local_backup_dir":    "/usr/local/aegis/bak",
						"inclusive_file_type": "php;jsp;asp;aspx;js;cgi;html;htm;xml;shtml;shtm;jpg",
						"status":              acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "on",
					"lang":   "zh",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "on",
						"lang":   "zh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "en",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "on",
						"lang":   "en",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "zh",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "off",
						"lang":   "zh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": acctest.REMOVEKEY,
					"lang":   acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "off",
						"lang":   acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				// The service appends a trailing slash to the stored directory;
				// changing only the spelling must not replace the resource.
				Config: testAccConfig(map[string]interface{}{
					"dir": "/tmp/",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dir":    "/tmp",
						"status": "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs := s.RootModule().Resources[resourceId]
					return rs.Primary.Attributes["uuid"] + ":" + rs.Primary.Attributes["dir"], nil
				},
			},
		},
	})
}

// TestAccAliCloudThreatDetectionWebLockBind_complete covers the blacklist
// scenario with the excluded directory, file and file type, then changes the
// excluded file to verify the ForceNew replacement path.
func TestAccAliCloudThreatDetectionWebLockBind_complete(t *testing.T) {
	testAccWebLockBindLockSingleton(t)
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_web_lock_bind.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionWebLockBindMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewSasService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeWebLockBind")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sThreatDetectionWebLockBind%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudThreatDetectionWebLockBindBasicDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"uuid":                "${data.alicloud_threat_detection_assets.default.ids.3}",
					"dir":                 "/opt/tmp",
					"mode":                "blacklist",
					"defence_mode":        "block",
					"local_backup_dir":    "/usr/local/aegis/bak",
					"exclusive_dir":       "/opt/exclude",
					"exclusive_file":      "/opt/exclude/exclude.log",
					"exclusive_file_type": "jpg;gif;png",
					"status":              "off",
					"lang":                "zh",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"uuid":                acctest.CHECKSET,
						"dir":                 "/opt/tmp",
						"mode":                "blacklist",
						"defence_mode":        "block",
						"local_backup_dir":    "/usr/local/aegis/bak",
						"exclusive_dir":       "/opt/exclude",
						"exclusive_file":      "/opt/exclude/exclude.log",
						"exclusive_file_type": "jpg;gif;png",
						"status":              "off",
						"lang":                "zh",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"exclusive_file": "/opt/exclude/exclude2.log",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"exclusive_file": "/opt/exclude/exclude2.log",
						"mode":           "blacklist",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
		},
	})
}

// TestAccAliCloudThreatDetectionWebLockBind_multiConfig verifies that deleting
// one directory configuration preserves its sibling and the shared binding and
// protection status. The final step removes the last configuration and checks
// both public list APIs directly instead of relying on a directory-less read.
func TestAccAliCloudThreatDetectionWebLockBind_multiConfig(t *testing.T) {
	testAccWebLockBindLockSingleton(t)
	resourceId := "alicloud_threat_detection_web_lock_bind.a"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sThreatDetectionWebLockBindMulti%d", acctest.DefaultRegionToTest, rand)
	var uuid string
	var configAID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckWebLockBindServerAbsent(&uuid),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionWebLockBindMultiConfig(name, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "uuid"),
					resource.TestCheckResourceAttr(resourceId, "dir", "/tmp/weblockbind-a"),
					resource.TestCheckResourceAttr(resourceId, "status", "on"),
					resource.TestCheckResourceAttr("alicloud_threat_detection_web_lock_bind.b", "dir", "/tmp/weblockbind-b"),
					testAccCaptureWebLockBindUUID(resourceId, &uuid),
					testAccCaptureWebLockBindConfigAID(&uuid, &configAID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
				ImportStateIdFunc:       testAccWebLockBindImportID(&uuid, "/tmp/weblockbind-a"),
			},
			{
				ResourceName:            "alicloud_threat_detection_web_lock_bind.b",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
				ImportStateIdFunc:       testAccWebLockBindImportID(&uuid, "/tmp/weblockbind-b"),
			},
			{
				Config: testAccAliCloudThreatDetectionWebLockBindMultiConfig(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "dir", "/tmp/weblockbind-a"),
					resource.TestCheckResourceAttr(resourceId, "status", "on"),
					testAccCheckWebLockBindSiblingPreserved(&uuid, &configAID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang"},
			},
			{
				Config: AlicloudThreatDetectionWebLockBindBasicDependence(name),
				Check:  testAccCheckWebLockBindServerAbsent(&uuid),
			},
		},
	})
}

func testAccWebLockBindImportID(uuid *string, dir string) func(*terraform.State) (string, error) {
	return func(state *terraform.State) (string, error) {
		if *uuid == "" {
			return "", fmt.Errorf("the server uuid was not captured before import")
		}
		return *uuid + ":" + dir, nil
	}
}

func testAccCaptureWebLockBindUUID(resourceId string, uuid *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.Attributes["uuid"] == "" {
			return fmt.Errorf("resource %s has no uuid in state", resourceId)
		}
		*uuid = rs.Primary.Attributes["uuid"]
		return nil
	}
}

func testAccCaptureWebLockBindConfigAID(uuid, configAID *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		_, configs, err := testAccReadWebLockBindRemote(*uuid)
		if err != nil {
			return err
		}
		for _, config := range configs {
			if strings.TrimSuffix(fmt.Sprint(config["Dir"]), "/") == "/tmp/weblockbind-a" {
				*configAID = fmt.Sprint(config["Id"])
			}
		}
		if *configAID == "" || *configAID == "<nil>" {
			return fmt.Errorf("configuration A has no Id in DescribeWebLockConfigList: %v", configs)
		}
		return nil
	}
}

func testAccCheckWebLockBindSiblingPreserved(uuid, configAID *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		return testAccWaitWebLockBindRemote(*uuid, func(bind map[string]interface{}, configs []map[string]interface{}) (bool, error) {
			if fmt.Sprint(bind["Status"]) != "on" {
				return false, nil
			}
			aFound := false
			for _, config := range configs {
				dir := strings.TrimSuffix(fmt.Sprint(config["Dir"]), "/")
				switch dir {
				case "/tmp/weblockbind-a":
					aFound = fmt.Sprint(config["Id"]) == *configAID && *configAID != ""
				case "/tmp/weblockbind-b":
					return false, nil
				}
			}
			return aFound && len(configs) == 1, nil
		})
	}
}

func testAccCheckWebLockBindServerAbsent(uuid *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		if *uuid == "" {
			for _, rs := range state.RootModule().Resources {
				if rs.Type == "alicloud_threat_detection_web_lock_bind" && rs.Primary != nil && rs.Primary.Attributes["uuid"] != "" {
					*uuid = rs.Primary.Attributes["uuid"]
					break
				}
			}
		}
		if *uuid == "" {
			return fmt.Errorf("the server uuid was not captured before destroy")
		}
		return testAccWaitWebLockBindRemote(*uuid, func(bind map[string]interface{}, configs []map[string]interface{}) (bool, error) {
			return len(bind) == 0 && len(configs) == 0, nil
		})
	}
}

func testAccWaitWebLockBindRemote(uuid string, accept func(map[string]interface{}, []map[string]interface{}) (bool, error)) error {
	if uuid == "" {
		return fmt.Errorf("the server uuid is empty")
	}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		bind, configs, err := testAccReadWebLockBindRemote(uuid)
		if err != nil {
			return err
		}
		ok, err := accept(bind, configs)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("server %s did not reach the expected Web Lock state; binding=%v configurations=%v", uuid, bind, configs)
		}
		time.Sleep(3 * time.Second)
	}
}

func testAccReadWebLockBindRemote(uuid string) (map[string]interface{}, []map[string]interface{}, error) {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	bindResponse, err := client.RpcPostWithContext(ctx, "Sas", "2018-12-03", "DescribeWebLockBindList", nil, map[string]interface{}{
		"Uuid":        uuid,
		"CurrentPage": 1,
		"PageSize":    50,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("reading binding for server %s: %w", uuid, err)
	}
	configResponse, err := client.RpcPostWithContext(ctx, "Sas", "2018-12-03", "DescribeWebLockConfigList", nil, map[string]interface{}{
		"Uuid": uuid,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("reading configurations for server %s: %w", uuid, err)
	}
	bind := map[string]interface{}{}
	if items, ok := bindResponse["BindList"].([]interface{}); ok {
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if ok && fmt.Sprint(item["Uuid"]) == uuid {
				bind = item
				break
			}
		}
	}
	configs := make([]map[string]interface{}, 0)
	if items, ok := configResponse["ConfigList"].([]interface{}); ok {
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if ok && fmt.Sprint(item["Uuid"]) == uuid {
				configs = append(configs, item)
			}
		}
	}
	if total, ok := configResponse["TotalCount"].(float64); ok && int(total) > len(configs) {
		return nil, nil, fmt.Errorf("configuration list is incomplete: TotalCount=%v returned=%d", total, len(configs))
	}
	return bind, configs, nil
}

func testAccAliCloudThreatDetectionWebLockBindMultiConfig(name string, includeB bool) string {
	configB := ""
	if includeB {
		configB = `
resource "alicloud_threat_detection_web_lock_bind" "b" {
  uuid                = data.alicloud_threat_detection_assets.default.ids.2
  dir                 = "/tmp/weblockbind-b"
  mode                = "whitelist"
  defence_mode        = "audit"
  local_backup_dir    = "/usr/local/aegis/bak"
  inclusive_file_type = "php;jsp;asp"
  status              = "on"
  lang                = "zh"

  depends_on = [alicloud_threat_detection_web_lock_bind.a]
}
`
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_threat_detection_assets" "default" {
  machine_types = "ecs"
}

resource "alicloud_threat_detection_web_lock_bind" "a" {
  uuid                = data.alicloud_threat_detection_assets.default.ids.2
  dir                 = "/tmp/weblockbind-a"
  mode                = "whitelist"
  defence_mode        = "audit"
  local_backup_dir    = "/usr/local/aegis/bak"
  inclusive_file_type = "php;jsp;asp"
  status              = "on"
  lang                = "zh"
}
%s
`, name, configB)
}

// TestAccAliCloudThreatDetectionWebLockBind_timeouts verifies that the
// official timeouts block is accepted and does not break the lifecycle.
func TestAccAliCloudThreatDetectionWebLockBind_timeouts(t *testing.T) {
	testAccWebLockBindLockSingleton(t)
	var v map[string]interface{}
	resourceId := "alicloud_threat_detection_web_lock_bind.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudThreatDetectionWebLockBindMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return threatdetection.NewSasService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeWebLockBind")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sThreatDetectionWebLockBind%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionWebLockBindTimeoutsConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"uuid": acctest.CHECKSET,
						"dir":  "/tmp/timeouts",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"lang", "timeouts"},
			},
		},
	})
}

// TestAccAliCloudThreatDetectionWebLockBind_invalidInput covers the input
// validation of JSON array strings, empty values and surrounding whitespace;
// all are rejected before any cloud write.
func TestAccAliCloudThreatDetectionWebLockBind_invalidInput(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid             = "invalid-uuid"
  dir              = "/tmp"
  mode             = "blacklist"
  defence_mode     = "block"
  local_backup_dir = "/usr/local/aegis/bak"
  exclusive_dir    = "[\"/opt/a\"]"
}
`,
				ExpectError: regexp.MustCompile(`(?s)JSON array\s+string is not\s+accepted`),
			},
			{
				Config: `
resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid                = "invalid-uuid"
  dir                 = "/tmp"
  mode                = "whitelist"
  defence_mode        = "audit"
  local_backup_dir    = "/usr/local/aegis/bak"
  inclusive_file_type = ""
}
`,
				ExpectError: regexp.MustCompile("must not be empty"),
			},
			{
				Config: `
resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid             = ""
  dir              = "/tmp"
  mode             = "whitelist"
  defence_mode     = "audit"
  local_backup_dir = "/usr/local/aegis/bak"
}
`,
				ExpectError: regexp.MustCompile("must not be empty"),
			},
			{
				Config: `
resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid             = "invalid-uuid"
  dir              = "/tmp"
  mode             = "whitelist"
  defence_mode     = "audit"
  local_backup_dir = " /usr/local/aegis/bak "
}
`,
				ExpectError: regexp.MustCompile(`(?s)leading or\s+trailing whitespace`),
			},
			{
				Config: `
resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid                = "invalid-uuid"
  dir                 = "/tmp"
  mode                = "blacklist"
  defence_mode        = "block"
  local_backup_dir    = "/usr/local/aegis/bak"
  exclusive_file      = "/opt/exclude/exclude.log"
  exclusive_file_type = "log"
}
`,
				ExpectError: regexp.MustCompile(`(?s)exclusive_dir.*must be configured when .*blacklist`),
			},
			{
				Config: `
resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid             = "invalid-uuid"
  dir              = "/tmp"
  mode             = "blacklist"
  defence_mode     = "block"
  local_backup_dir = "/usr/local/aegis/bak"
  exclusive_dir    = "/opt/exclude"
  exclusive_file   = "/opt/exclude/exclude.log"
}
`,
				ExpectError: regexp.MustCompile(`(?s)exclusive_file_type.*must be configured when .*blacklist`),
			},
			{
				Config: `
resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid             = "invalid-uuid"
  dir              = "/tmp"
  mode             = "blacklist"
  defence_mode     = "block"
  local_backup_dir = "/usr/local/aegis/bak"
  exclusive_dir    = "/opt/exclude"
}
`,
				ExpectError: regexp.MustCompile(`(?s)exclusive_file.*must be configured when .*blacklist`),
			},
			{
				Config: `
resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid             = "invalid-uuid"
  dir              = "/tmp"
  mode             = "whitelist"
  defence_mode     = "audit"
  local_backup_dir = "/usr/local/aegis/bak"
}
`,
				ExpectError: regexp.MustCompile(`(?s)inclusive_file_type.*must be configured when .*whitelist`),
			},
		},
	})
}

func testAccAliCloudThreatDetectionWebLockBindTimeoutsConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_threat_detection_assets" "default" {
  machine_types = "ecs"
}

resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid                = data.alicloud_threat_detection_assets.default.ids.4
  dir                 = "/tmp/timeouts"
  mode                = "whitelist"
  defence_mode        = "audit"
  local_backup_dir    = "/usr/local/aegis/bak"
  inclusive_file_type = "php;jsp;asp"

  timeouts {
    create = "10m"
    update = "5m"
    delete = "15m"
  }
}
`, name)
}

var AlicloudThreatDetectionWebLockBindMap = map[string]string{}

func AlicloudThreatDetectionWebLockBindBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_threat_detection_assets" "default" {
  machine_types = "ecs"
}

`, name)
}
