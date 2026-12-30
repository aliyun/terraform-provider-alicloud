// Package adb_test.
package adb_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/adb"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// TestAccAliCloudADBDBClusterLakeVersionSslCertificateRenewAction exercises
// the standalone certificate-renewal Action. Requires Terraform >= 1.14.
// The SSL lifecycle stays on the enable_ssl boolean and is never toggled
// here: every invocation of
// alicloud_adb_db_cluster_lake_version_ssl_certificate_renew sends
// ModifyDBClusterSSL with SSLEnabled=Update directly, so the certificate can
// be renewed repeatedly on the same cluster.
//
// The terraform-plugin-testing engine cannot drive the explicit
// "terraform apply -invoke" command form, so the two consecutive renewals use
// the config-side action_trigger (the same mechanism as the in-repository
// alicloud_ssl_certificates_service_pca_cert_sync Action test): steps 2 and 3
// each make an unrelated description-only change to raise after_update while
// the SSL configuration (enable_ssl = true) stays unchanged. Step 4 re-applies
// step 3's config verbatim — an ordinary apply that raises no event — and
// proves no renewal request was sent by asserting the expiry is still the one
// observed after the second renewal.
func TestAccAliCloudADBDBClusterLakeVersionSslCertificateRenewAction(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Shanghai})
	resourceId := "alicloud_adb_db_cluster_lake_version.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAdbDbClusterLakeVersionMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return adb.NewAdbService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeAdbDbClusterLakeVersion")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%sadbdbclusterlakeversion%d", acctest.DefaultRegionToTest, rand)
	// DescribeDBClusterSSL reports ExpireTime as a second-granularity UTC
	// timestamp (yyyy-MM-ddTHH:mm:ssZ), so a genuine re-issue must report a
	// different string even when two renewals run minutes apart.
	var sslEndpointBeforeRenewal, sslExpireBeforeRenewal, sslExpireFirstRenewal, sslExpireSecondRenewal string
	captureSslBeforeRenewal := resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttrWith(resourceId, "ssl_connection_string", func(value string) error {
			if value == "" {
				return fmt.Errorf("expected a non-empty ssl_connection_string before renewal")
			}
			sslEndpointBeforeRenewal = value
			return nil
		}),
		resource.TestCheckResourceAttrWith(resourceId, "ssl_expire_time", func(value string) error {
			if value == "" {
				return fmt.Errorf("expected a non-empty ssl_expire_time before renewal")
			}
			sslExpireBeforeRenewal = value
			return nil
		}),
	)
	// sslRenewalCheck anchors on the resource id so it runs with the cluster
	// present, then polls the SSL read API: the action returns as soon as
	// ModifyDBClusterSSL accepts the request, while the certificate rotation
	// completes asynchronously on the server. It asserts the bound endpoint
	// stayed the same and records the renewed expiry into renewedExpire for
	// the next step's comparison.
	sslRenewalCheck := func(previousExpire, renewedExpire *string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
			if sslEndpointBeforeRenewal == "" || *previousExpire == "" {
				return fmt.Errorf("pre-renewal SSL endpoint/expiry was not captured by the preceding step")
			}
			return retry.RetryContext(context.Background(), 3*time.Minute, func() *retry.RetryError {
				object, err := adb.NewAdbService(acctest.Provider.Meta().(*tfclient.AliyunClient)).DescribeAdbDbClusterLakeVersionDBClusterSSL(value)
				if err != nil {
					return retry.NonRetryableError(fmt.Errorf("reading SSL attributes via DescribeDBClusterSSL after renewal: %w", err))
				}
				endpoint := fmt.Sprint(object["ConnectionString"])
				if endpoint != sslEndpointBeforeRenewal {
					return retry.NonRetryableError(fmt.Errorf("renewal changed the bound SSL endpoint: before %q, after %q", sslEndpointBeforeRenewal, endpoint))
				}
				expireTime := fmt.Sprint(object["ExpireTime"])
				if expireTime == "" {
					return retry.RetryableError(fmt.Errorf("renewal has not reported an ExpireTime yet"))
				}
				if expireTime == *previousExpire {
					return retry.RetryableError(fmt.Errorf("renewed certificate not visible yet: ExpireTime is still %q", expireTime))
				}
				*renewedExpire = expireTime
				return nil
			})
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Create the SSL-enabled cluster. The action block is already
			// declared but only listens for after_update, so the create
			// itself must not renew anything.
			{
				Config: testAccAdbDbClusterLakeVersionSslCertificateRenewActionConfig(name, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type":                       "PayAsYouGo",
						"product_form":                       "IntegrationForm",
						"product_version":                    "EnterpriseVersion",
						"reserved_node_size":                 "8ACU",
						"reserved_node_count":                "3",
						"routing_controller_node_size":       "4",
						"routing_controller_node_count_paid": "2",
						"enable_ssl":                         "true",
						"db_cluster_description":             name,
						"ssl_connection_string":              acctest.CHECKSET,
						"ssl_expire_time":                    acctest.CHECKSET,
					}),
					// Snapshot the certificate the cluster was created
					// with so the first renewal can prove both invariants.
					captureSslBeforeRenewal,
				),
			},
			// First renewal: the description-only change raises
			// after_update with the SSL configuration untouched, and the
			// action invokes ModifyDBClusterSSL with SSLEnabled=Update.
			{
				Config: testAccAdbDbClusterLakeVersionSslCertificateRenewActionConfig(name, name+"-renewed-1st"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl":             "true",
						"db_cluster_description": name + "-renewed-1st",
					}),
					sslRenewalCheck(&sslExpireBeforeRenewal, &sslExpireFirstRenewal),
				),
			},
			// Second renewal on the same cluster with the same unchanged
			// SSL configuration — the repeatable renewal that the removed
			// ssl_enabled attribute could not express without toggling.
			{
				Config: testAccAdbDbClusterLakeVersionSslCertificateRenewActionConfig(name, name+"-renewed-2nd"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl":             "true",
						"db_cluster_description": name + "-renewed-2nd",
					}),
					sslRenewalCheck(&sslExpireFirstRenewal, &sslExpireSecondRenewal),
				),
			},
			// Ordinary apply: step 3's config re-applied verbatim. No
			// resource update happens, so no event fires and no renewal
			// request is sent — the expiry stays at the value observed
			// after the second renewal and the endpoint is unchanged.
			{
				Config: testAccAdbDbClusterLakeVersionSslCertificateRenewActionConfig(name, name+"-renewed-2nd"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl":             "true",
						"db_cluster_description": name + "-renewed-2nd",
						"ssl_connection_string":  acctest.CHECKSET,
						"ssl_expire_time":        acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if sslExpireSecondRenewal == "" {
							return fmt.Errorf("the second renewal did not record an expiry for the ordinary-apply comparison")
						}
						object, err := adb.NewAdbService(acctest.Provider.Meta().(*tfclient.AliyunClient)).DescribeAdbDbClusterLakeVersionDBClusterSSL(value)
						if err != nil {
							return fmt.Errorf("reading SSL attributes via DescribeDBClusterSSL after the ordinary apply: %w", err)
						}
						if endpoint := fmt.Sprint(object["ConnectionString"]); endpoint != sslEndpointBeforeRenewal {
							return fmt.Errorf("ordinary apply changed the bound SSL endpoint: before %q, after %q", sslEndpointBeforeRenewal, endpoint)
						}
						if expireTime := fmt.Sprint(object["ExpireTime"]); expireTime != sslExpireSecondRenewal {
							return fmt.Errorf("ordinary apply renewed the certificate: ExpireTime changed from %q to %q", sslExpireSecondRenewal, expireTime)
						}
						return nil
					}),
				),
			},
		},
	})
}

// testAccAdbDbClusterLakeVersionSslCertificateRenewActionConfig builds the
// raw HCL for the renewal Action test: acctest.ResourceTestAccConfig cannot
// carry the Terraform 1.14 action_trigger/action blocks, so this dedicated
// config function (the same approach as the pca_cert_sync Action test)
// embeds the plain BasicDependence0 template — no KMS-keyed disk encryption,
// so the test runs on the shared ACC accounts.
func testAccAdbDbClusterLakeVersionSslCertificateRenewActionConfig(name, description string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_adb_db_cluster_lake_version" "default" {
  db_cluster_version                 = "5.0"
  vpc_id                             = alicloud_vpc.default.id
  vswitch_id                         = alicloud_vswitch.default.id
  zone_id                            = data.alicloud_adb_zones.default.ids.0
  payment_type                       = "PayAsYouGo"
  product_form                       = "IntegrationForm"
  product_version                    = "EnterpriseVersion"
  reserved_node_size                 = "8ACU"
  reserved_node_count                = 3
  routing_controller_node_size       = "4"
  routing_controller_node_count_paid = 2
  security_ips                       = "10.23.1.0"
  enable_ssl                         = true
  db_cluster_description             = %[2]q

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.alicloud_adb_db_cluster_lake_version_ssl_certificate_renew.renew]
    }
  }
}

action "alicloud_adb_db_cluster_lake_version_ssl_certificate_renew" "renew" {
  config {
    db_cluster_id = caller.id
  }
}
`, AliCloudAdbDbClusterLakeVersionBasicDependence0(name), description)
}
