package live_test

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerror "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/denverdino/aliyungo/common"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The shared acceptance-test accounts have Live enabled only in some slots and
// only some slots can register domains under demo.alicloud.com. Point the tests
// at a registered domain/region with ALICLOUD_LIVE_TEST_DOMAIN /
// ALICLOUD_LIVE_TEST_REGION when the environment provides one.
var (
	liveLiveSnapshotNotifyConfigTestDomain = liveLiveSnapshotNotifyConfigEnv("ALICLOUD_LIVE_TEST_DOMAIN", fmt.Sprintf("tf-testacc%d.demo.alicloud.com", tfacctest.RandIntRange(100000, 999999)))
	liveLiveSnapshotNotifyConfigTestRegion = liveLiveSnapshotNotifyConfigEnv("ALICLOUD_LIVE_TEST_REGION", "cn-shanghai")
)

func liveLiveSnapshotNotifyConfigEnv(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

// liveLiveSnapshotNotifyConfigImportId returns the import ID that restores the
// configured region: the plain domain form only covers the default region.
func liveLiveSnapshotNotifyConfigImportId(domain, region string) string {
	if region == "cn-shanghai" {
		return domain
	}
	return fmt.Sprintf("%s,%s", region, domain)
}

func TestAccAliCloudLiveLiveSnapshotNotifyConfig_basic(t *testing.T) {
	resourceId := "alicloud_live_live_snapshot_notify_config.default"
	domain := liveLiveSnapshotNotifyConfigTestDomain
	region := liveLiveSnapshotNotifyConfigTestRegion
	notifyUrl := "https://example.com/snapshot/notify"
	updatedNotifyUrl := "https://www.aliyun.com/snapshot/notify"
	authKey := "1234567890abcdef"
	importId := liveLiveSnapshotNotifyConfigImportId(domain, region)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveLiveSnapshotNotifyConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, notifyUrl, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "id", domain),
					resource.TestCheckResourceAttr(resourceId, "domain_name", domain),
					resource.TestCheckResourceAttr(resourceId, "notify_url", notifyUrl),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "no"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_present", "false"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_version", "1"),
					resource.TestCheckResourceAttr(resourceId, "region_id", region),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           importId,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           fmt.Sprintf("%s,%s", region, domain),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, notifyUrl, `
  notify_req_auth = "yes"`),
				ExpectError: regexp.MustCompile("`notify_auth_key` is required when `notify_req_auth` is `yes`"),
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, updatedNotifyUrl, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", updatedNotifyUrl),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "no"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           importId,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, updatedNotifyUrl, fmt.Sprintf(`
  notify_req_auth = "yes"
  notify_auth_key = "%s"`, authKey)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "yes"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_present", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_version", "1"),
					testAccCheckLiveLiveSnapshotNotifyConfigAuthKeyReadback(t, domain, region, true, authKey),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           importId,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, notifyUrl, fmt.Sprintf(`
  notify_auth_key = "%s"`, strings.Repeat("a", 15))),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("string length must be between 16 and 32"),
			},
			{
				// Disabling auth retains the service-side key while state stores
				// only its non-sensitive presence marker and the next plan stays stable.
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, notifyUrl, `
  notify_req_auth = "no"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", notifyUrl),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "no"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_present", "true"),
					testAccCheckLiveLiveSnapshotNotifyConfigAuthKeyReadback(t, domain, region, true, authKey),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           importId,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
		},
	})
}

func TestAccAliCloudLiveLiveSnapshotNotifyConfig_complete(t *testing.T) {
	resourceId := "alicloud_live_live_snapshot_notify_config.default"
	domain := liveLiveSnapshotNotifyConfigTestDomain
	region := liveLiveSnapshotNotifyConfigTestRegion
	notifyUrl := "https://example.com/snapshot/notify"
	updatedNotifyUrl := "https://www.aliyun.com/snapshot/notify-complete"
	retainedKeyNotifyUrl := "https://www.aliyun.com/snapshot/notify-omitted-key"
	authKey := "1234567890abcdef"
	updatedAuthKey := "abcdef1234567890"
	importId := liveLiveSnapshotNotifyConfigImportId(domain, region)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveLiveSnapshotNotifyConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLiveLiveSnapshotNotifyConfigComplete(domain, region, notifyUrl, authKey, 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "id", domain),
					resource.TestCheckResourceAttr(resourceId, "domain_name", domain),
					resource.TestCheckResourceAttr(resourceId, "notify_url", notifyUrl),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "yes"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_present", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_version", "1"),
					resource.TestCheckResourceAttr(resourceId, "region_id", region),
					resource.TestCheckResourceAttr(resourceId, "timeouts.create", "10m"),
					testAccCheckLiveLiveSnapshotNotifyConfigAuthKeyReadback(t, domain, region, true, authKey),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           importId,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigComplete(domain, region, updatedNotifyUrl, authKey, 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", updatedNotifyUrl),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "yes"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_present", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_version", "1"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           importId,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigComplete(domain, region, updatedNotifyUrl, updatedAuthKey, 2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "yes"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_present", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_version", "2"),
					testAccCheckLiveLiveSnapshotNotifyConfigAuthKeyReadback(t, domain, region, true, updatedAuthKey),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           importId,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
			{
				// Omit the key while updating another attribute: the current service
				// key is reused without exposing it in plan or state.
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, retainedKeyNotifyUrl, `
  notify_req_auth = "yes"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", retainedKeyNotifyUrl),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "yes"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_present", "true"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_version", "2"),
					testAccCheckLiveLiveSnapshotNotifyConfigAuthKeyReadback(t, domain, region, true, updatedAuthKey),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           importId,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
		},
	})
}

func TestAccAliCloudLiveLiveSnapshotNotifyConfig_import(t *testing.T) {
	resourceId := "alicloud_live_live_snapshot_notify_config.default"
	domain := liveLiveSnapshotNotifyConfigTestDomain
	region := liveLiveSnapshotNotifyConfigTestRegion
	authKey := "1234567890abcdef"
	updatedNotifyUrl := "https://www.aliyun.com/snapshot/imported"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccLiveLiveSnapshotNotifyConfigPrepareImportFixture(t, domain, region, "https://example.com/snapshot/original", authKey)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveLiveSnapshotNotifyConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config:             testAccLiveLiveSnapshotNotifyConfigDomainOnly(domain, region),
				ResourceName:       "alicloud_live_domain.default",
				ImportState:        true,
				ImportStateId:      domain,
				ImportStatePersist: true,
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, "https://example.com/snapshot/original", fmt.Sprintf(`
  notify_req_auth = "yes"
  notify_auth_key = %q`, authKey)),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateId:      liveLiveSnapshotNotifyConfigImportId(domain, region),
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					var state *terraform.InstanceState
					for _, candidate := range states {
						if _, ok := candidate.Attributes["notify_url"]; !ok {
							continue
						}
						if state != nil {
							return fmt.Errorf("expected one imported target state, got multiple")
						}
						state = candidate
					}
					if state == nil {
						return fmt.Errorf("imported target state is missing")
					}
					if state.ID != domain || state.Attributes["notify_url"] != "https://example.com/snapshot/original" || state.Attributes["notify_req_auth"] != "yes" || state.Attributes["notify_auth_key_present"] != "true" {
						return fmt.Errorf("imported target identity or configuration mismatch")
					}
					if _, ok := state.Attributes["notify_auth_key"]; ok {
						return fmt.Errorf("imported state contains the write-only key")
					}
					if _, ok := state.Attributes["notify_auth_key_version"]; ok {
						return fmt.Errorf("imported state unexpectedly contains the local key version")
					}
					return nil
				},
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, updatedNotifyUrl, `
  notify_req_auth = "yes"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "notify_url", updatedNotifyUrl),
					resource.TestCheckResourceAttr(resourceId, "notify_req_auth", "yes"),
					resource.TestCheckResourceAttr(resourceId, "notify_auth_key_present", "true"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key"),
					resource.TestCheckNoResourceAttr(resourceId, "notify_auth_key_version"),
					testAccCheckLiveLiveSnapshotNotifyConfigAuthKeyReadback(t, domain, region, true, authKey),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateId:           liveLiveSnapshotNotifyConfigImportId(domain, region),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"notify_auth_key", "notify_auth_key_version", "timeouts"},
			},
		},
	})
}

func TestAccAliCloudLiveLiveSnapshotNotifyConfig_conflict(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveLiveSnapshotNotifyConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLiveLiveSnapshotNotifyConfigConflict(
					liveLiveSnapshotNotifyConfigTestDomain,
					liveLiveSnapshotNotifyConfigTestRegion,
					"https://example.com/snapshot/notify",
					"https://example.com/snapshot/notify",
				),
				ExpectError: regexp.MustCompile(`(?s)ConfigAlreadyExists.*terraform import\s+alicloud_live_live_snapshot_notify_config`),
			},
			{
				Config: testAccLiveLiveSnapshotNotifyConfigConflict(
					liveLiveSnapshotNotifyConfigTestDomain,
					liveLiveSnapshotNotifyConfigTestRegion,
					"https://example.com/snapshot/notify",
					"https://www.aliyun.com/snapshot/different",
				),
				ExpectError: regexp.MustCompile(`(?s)ConfigAlreadyExists.*terraform import\s+alicloud_live_live_snapshot_notify_config`),
			},
		},
	})
}

func TestAccAliCloudLiveLiveSnapshotNotifyConfig_missingAuthKey(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveLiveSnapshotNotifyConfigDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLiveLiveSnapshotNotifyConfigBasic(liveLiveSnapshotNotifyConfigTestDomain, liveLiveSnapshotNotifyConfigTestRegion, "https://example.com/snapshot/notify", `
  notify_req_auth = "yes"`),
				ExpectError: regexp.MustCompile("`notify_auth_key` is required when `notify_req_auth` is `yes`"),
			},
		},
	})
}

func testAccLiveLiveSnapshotNotifyConfigPrepareImportFixture(t *testing.T, domain, region, notifyUrl, authKey string) {
	t.Helper()
	acctest.PreCheck(t)
	if acctest.Provider.Meta() == nil {
		raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{})
		if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
			t.Fatalf("configuring provider for import fixture: %v", diagnostics)
		}
	}
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	_, err := aliyunClient.RpcPost("live", "2016-11-01", "AddLiveDomain", nil, map[string]interface{}{
		"DomainName": domain, "LiveDomainType": "liveVideo", "Region": region,
	}, false)
	if err != nil {
		t.Fatalf("creating import fixture domain: %v", err)
	}
	t.Cleanup(func() {
		_, err := aliyunClient.RpcPost("live", "2016-11-01", "DeleteLiveSnapshotNotifyConfig", nil, map[string]interface{}{
			"DomainName": domain, "RegionId": region,
		}, false)
		if err != nil && !liveLiveSnapshotNotifyConfigTestIsAbsentError(err) {
			t.Errorf("cleaning import fixture config: %v", err)
		}
		_, err = aliyunClient.RpcPost("live", "2016-11-01", "DeleteLiveDomain", nil, map[string]interface{}{
			"DomainName": domain,
		}, false)
		if err != nil && liveLiveSnapshotNotifyConfigTestErrorCode(err) != "InvalidDomain.NotFound" {
			t.Errorf("cleaning import fixture domain: %v", err)
		}
	})

	deadline := time.Now().Add(10 * time.Minute)
	for {
		response, describeErr := aliyunClient.RpcPost("live", "2016-11-01", "DescribeLiveDomainDetail", nil, map[string]interface{}{
			"DomainName": domain,
		}, false)
		detail, _ := response["DomainDetail"].(map[string]interface{})
		if describeErr == nil && detail["DomainStatus"] == "online" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("import fixture domain did not become online: %v", describeErr)
		}
		time.Sleep(2 * time.Second)
	}
	_, err = aliyunClient.RpcPost("live", "2016-11-01", "AddLiveSnapshotNotifyConfig", nil, map[string]interface{}{
		"DomainName": domain, "RegionId": region, "NotifyUrl": notifyUrl,
		"NotifyReqAuth": "yes", "NotifyAuthKey": authKey,
	}, false)
	if err != nil {
		t.Fatalf("creating import fixture config: %v", err)
	}
}

func testAccLiveLiveSnapshotNotifyConfigConflict(domain, region, notifyUrl, duplicateNotifyUrl string) string {
	return fmt.Sprintf(`
resource "alicloud_live_domain" "default" {
  domain_type = "liveVideo"
  domain_name = "%s"
  region      = "%s"
}

resource "alicloud_live_live_snapshot_notify_config" "default" {
  domain_name = alicloud_live_domain.default.domain_name
  notify_url  = "%s"
  region_id   = "%s"
}

resource "alicloud_live_live_snapshot_notify_config" "duplicate" {
  domain_name = alicloud_live_live_snapshot_notify_config.default.domain_name
  notify_url  = "%s"
  region_id   = "%s"
}
`, domain, region, notifyUrl, region, duplicateNotifyUrl, region)
}

func testAccLiveLiveSnapshotNotifyConfigDomainOnly(domain, region string) string {
	return fmt.Sprintf(`
resource "alicloud_live_domain" "default" {
  domain_type = "liveVideo"
  domain_name = "%s"
  region      = "%s"
}
`, domain, region)
}

func testAccLiveLiveSnapshotNotifyConfigBasic(domain, region, notifyUrl, extra string) string {
	return fmt.Sprintf(`
resource "alicloud_live_domain" "default" {
  domain_type = "liveVideo"
  domain_name = "%s"
  region      = "%s"
}

resource "alicloud_live_live_snapshot_notify_config" "default" {
  domain_name = alicloud_live_domain.default.domain_name
  notify_url  = "%s"
  region_id   = "%s"%s
}
`, domain, region, notifyUrl, region, extra)
}

func testAccLiveLiveSnapshotNotifyConfigComplete(domain, region, notifyUrl, authKey string, version int) string {
	return fmt.Sprintf(`
resource "alicloud_live_domain" "default" {
  domain_type = "liveVideo"
  domain_name = "%s"
  region      = "%s"
}

resource "alicloud_live_live_snapshot_notify_config" "default" {
  domain_name            = alicloud_live_domain.default.domain_name
  notify_url             = "%s"
  notify_req_auth        = "yes"
  notify_auth_key        = "%s"
  notify_auth_key_version = %d
  region_id              = "%s"

  timeouts {
    create = "10m"
    read   = "10m"
    update = "10m"
    delete = "10m"
  }
}
`, domain, region, notifyUrl, authKey, version, region)
}

// testAccCheckLiveLiveSnapshotNotifyConfigAuthKeyReadback verifies that Describe
// returns (or omits) NotifyAuthKey as expected without printing the secret
// value, so the authentication key retention policy has assertion evidence.
func testAccCheckLiveLiveSnapshotNotifyConfigAuthKeyReadback(t *testing.T, domain, region string, wantPresent bool, wantValue string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := aliyunClient.RpcPost("live", "2016-11-01", "DescribeLiveSnapshotNotifyConfig", nil, map[string]interface{}{
			"DomainName": domain,
			"RegionId":   region,
		}, false)
		if err != nil {
			return fmt.Errorf("describing snapshot notify config %s: %w", domain, err)
		}
		raw, present := response["NotifyAuthKey"]
		value, _ := raw.(string)
		t.Logf("notify_auth_key readback: present=%t empty=%t matches_expected=%t", present, value == "", !wantPresent || value == wantValue)
		if present != wantPresent {
			return fmt.Errorf("DescribeLiveSnapshotNotifyConfig NotifyAuthKey present=%t, expected present=%t", present, wantPresent)
		}
		if wantPresent && value != wantValue {
			return fmt.Errorf("DescribeLiveSnapshotNotifyConfig NotifyAuthKey does not match the expected value")
		}
		return nil
	}
}

func testAccCheckLiveLiveSnapshotNotifyConfigDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_live_live_snapshot_notify_config" {
			continue
		}
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := aliyunClient.RpcPost("live", "2016-11-01", "DescribeLiveSnapshotNotifyConfig", nil, map[string]interface{}{
			"DomainName": rs.Primary.ID,
			"RegionId":   liveLiveSnapshotNotifyConfigTestRegion,
		}, false)
		if err != nil {
			// Exact not-found codes prove the configuration is absent. Once the
			// test domain has been deleted the service can also answer
			// InvalidRegion; unlike production Read/Delete, the test can verify
			// that parent domain is gone before accepting the destroy as clean.
			if liveLiveSnapshotNotifyConfigTestIsAbsentError(err) {
				continue
			}
			if liveLiveSnapshotNotifyConfigTestIsInvalidRegionError(err) {
				_, domainErr := aliyunClient.RpcPost("live", "2016-11-01", "DescribeLiveDomainDetail", nil, map[string]interface{}{
					"DomainName": rs.Primary.ID,
				}, false)
				if domainErr != nil && liveLiveSnapshotNotifyConfigTestErrorCode(domainErr) == "InvalidDomain.NotFound" {
					continue
				}
				return fmt.Errorf("checking destroy of %s %s: InvalidRegion and parent domain absence not confirmed: %v", rs.Type, rs.Primary.ID, domainErr)
			}
			return fmt.Errorf("checking destroy of %s %s: %w", rs.Type, rs.Primary.ID, err)
		}
		if notifyUrl, _ := response["NotifyUrl"].(string); notifyUrl != "" {
			return fmt.Errorf("the resource %s %s was not destroyed: the snapshot notify config still exists", rs.Type, rs.Primary.ID)
		}
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_live_domain" {
			continue
		}
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		domainName := rs.Primary.Attributes["domain_name"]
		if domainName == "" {
			domainName = rs.Primary.ID
		}
		_, err := aliyunClient.RpcPost("live", "2016-11-01", "DescribeLiveDomainDetail", nil, map[string]interface{}{
			"DomainName": domainName,
		}, false)
		if err == nil {
			return fmt.Errorf("the dependency %s %s was not destroyed: the live domain still exists", rs.Type, domainName)
		}
		if liveLiveSnapshotNotifyConfigTestErrorCode(err) != "InvalidDomain.NotFound" {
			return fmt.Errorf("checking destroy of dependency %s %s: %w", rs.Type, domainName, err)
		}
	}
	return nil
}

// liveLiveSnapshotNotifyConfigTestIsInvalidRegionError reports the ambiguous
// region rejection that teardown can return after the parent domain is gone.
func liveLiveSnapshotNotifyConfigTestIsInvalidRegionError(err error) bool {
	return liveLiveSnapshotNotifyConfigTestErrorCode(err) == "InvalidRegion"
}

// liveLiveSnapshotNotifyConfigTestIsAbsentError mirrors the read-side absence
// predicate so the destroy check accepts only exact absence business codes.
func liveLiveSnapshotNotifyConfigTestIsAbsentError(err error) bool {
	code := liveLiveSnapshotNotifyConfigTestErrorCode(err)
	return code == "InvalidDomain.NotFound" || code == "ConfigNotFound"
}

func liveLiveSnapshotNotifyConfigTestErrorCode(err error) string {
	if err == nil {
		return ""
	}
	for {
		ce, ok := err.(*errs.ComplexError)
		if !ok || ce.Cause == nil {
			break
		}
		err = ce.Cause
	}
	var code string
	switch e := err.(type) {
	case *tea.SDKError:
		code = tea.StringValue(e.Code)
	case *sdkerror.ServerError:
		code = e.ErrorCode()
	case *sdkerror.ClientError:
		code = e.ErrorCode()
	case *errs.ProviderError:
		code = e.ErrorCode()
	case *common.Error:
		code = e.Code
	}
	return code
}
