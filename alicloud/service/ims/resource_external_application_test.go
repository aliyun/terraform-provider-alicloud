package ims_test

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// testAccImsExternalApplicationAppId is a multi-tenant NativeApp created once in
// a dedicated account and never installed anywhere by default, so each test run
// installs and uninstalls it without touching a pre-existing installation. An
// external application must be created by another Alibaba Cloud account and
// cannot be built by the test itself, so the ID is a fixed fixture.
//
//   - AppName: tf-acc-ims-extapp
//   - Owner account: 1616080591216318
//   - AppPrincipalName: tf-acc-ims-extapp@app.1616080591216318.onaliyun.com
//   - PredefinedScopes: openid (required), aliuid, profile
//
// The resource account must differ from the app owner, so run the acceptance
// tests on another domestic slot (for example --account-slot 2). The two test
// functions share the single fixture application and must run serially
// (--test-concurrency 1).
const testAccImsExternalApplicationAppId = "4027467096422532028"

const testAccImsExternalApplicationAppOwnerId = "1616080591216318"

const testAccImsExternalApplicationAppPrincipalName = "tf-acc-ims-extapp@app.1616080591216318.onaliyun.com"

// testAccImsExternalApplicationPreCheck rejects a runner account that owns the
// fixture application: an account cannot install an application it owns, so
// failing before the API call keeps the fixture out of a misleading API error.
func testAccImsExternalApplicationPreCheck(t *testing.T) {
	acctest.PreCheck(t)
	if accountId := os.Getenv("ALICLOUD_ACCOUNT_ID"); accountId == testAccImsExternalApplicationAppOwnerId {
		t.Fatalf("alicloud_ims_external_application acceptance tests need an account different from the fixture owner %s; run on another slot (for example --account-slot 2)", testAccImsExternalApplicationAppOwnerId)
	}
}

func TestAccAliCloudImsExternalApplication(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccImsExternalApplicationPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccImsExternalApplicationConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "id", testAccImsExternalApplicationAppId),
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "app_id", testAccImsExternalApplicationAppId),
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "display_name", "tf-acc-ims-extapp"),
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "app_principal_name", testAccImsExternalApplicationAppPrincipalName),
					resource.TestCheckResourceAttrSet("alicloud_ims_external_application.default", "tenant_id"),
					resource.TestCheckResourceAttrSet("alicloud_ims_external_application.default", "create_date"),
					resource.TestCheckResourceAttrSet("alicloud_ims_external_application.default", "update_date"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "openid"),
				),
			},
			{
				ResourceName:      "alicloud_ims_external_application.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// openid is mandatory on the server: a configured set without it
				// is rejected at plan time instead of installing a set that can
				// never match the read-back.
				Config:      testAccImsExternalApplicationConfigWithScopes("aliuid"),
				ExpectError: regexp.MustCompile(`must include ` + "`openid`"),
			},
			{
				// An explicitly empty set is rejected for the same reason.
				Config:      testAccImsExternalApplicationConfigWithScopes(),
				ExpectError: regexp.MustCompile(`must include ` + "`openid`"),
			},
			{
				Config: testAccImsExternalApplicationConfigWithScopes("openid"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "scopes.#", "1"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "openid"),
					resource.TestCheckResourceAttrSet("alicloud_ims_external_application.default", "update_date"),
				),
			},
			{
				ResourceName:      "alicloud_ims_external_application.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing scopes from the configuration keeps the installed
				// scopes: the attribute is Optional+Computed and the previous
				// state is kept when the configuration is null.
				Config: testAccImsExternalApplicationConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "scopes.#", "1"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "openid"),
				),
			},
			{
				ResourceName:      "alicloud_ims_external_application.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudImsExternalApplication_complete(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccImsExternalApplicationPreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// Complete creation: every configurable attribute is set at create.
				Config: testAccImsExternalApplicationConfigWithScopes("openid", "aliuid"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "id", testAccImsExternalApplicationAppId),
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "app_id", testAccImsExternalApplicationAppId),
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "display_name", "tf-acc-ims-extapp"),
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "app_principal_name", testAccImsExternalApplicationAppPrincipalName),
					resource.TestCheckResourceAttrSet("alicloud_ims_external_application.default", "tenant_id"),
					resource.TestCheckResourceAttrSet("alicloud_ims_external_application.default", "create_date"),
					resource.TestCheckResourceAttrSet("alicloud_ims_external_application.default", "update_date"),
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "aliuid"),
				),
			},
			{
				ResourceName:      "alicloud_ims_external_application.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccImsExternalApplicationConfigWithScopes("openid", "profile"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "id", testAccImsExternalApplicationAppId),
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "profile"),
				),
			},
			{
				ResourceName:      "alicloud_ims_external_application.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing scopes from the configuration keeps the installed
				// scopes: the attribute is Optional+Computed and the previous
				// state is kept when the configuration is null.
				Config: testAccImsExternalApplicationConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "profile"),
				),
			},
			{
				Config: testAccImsExternalApplicationConfigWithScopes("openid", "aliuid"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ims_external_application.default", "scopes.#", "2"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "openid"),
					resource.TestCheckTypeSetElemAttr("alicloud_ims_external_application.default", "scopes.*", "aliuid"),
				),
			},
			{
				ResourceName:      "alicloud_ims_external_application.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccImsExternalApplicationConfigBasic() string {
	return fmt.Sprintf(`
resource "alicloud_ims_external_application" "default" {
  app_id = %q
}
`, testAccImsExternalApplicationAppId)
}

func testAccImsExternalApplicationConfigWithScopes(scopes ...string) string {
	quoted := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		quoted = append(quoted, fmt.Sprintf("%q", scope))
	}
	return fmt.Sprintf(`
resource "alicloud_ims_external_application" "default" {
  app_id = %q
  scopes = [%s]
}
`, testAccImsExternalApplicationAppId, strings.Join(quoted, ", "))
}
