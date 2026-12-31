package cdn_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The preload task has no delete or cancel API: the resource delete only drops
// the task from Terraform state and the submitted preload keeps warming the CDN
// nodes, so there is no server-side absence a CheckDestroy could assert.

func TestAccAliCloudCDNPreloadObjectCache_basic(t *testing.T) {
	// The fixture registers a domain under alicloud-provider.cn, and a domestic
	// account cannot pass that root domain's ownership verification
	// (DomainOwnerVerifyFail at AddCdnDomain), so the case runs on the
	// international site and skips where no international credentials exist.
	acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
	resourceId := "alicloud_cdn_preload_object_cache.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scdnpreload%d", defaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCdnPreloadObjectCacheConfig(name, "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "object_path"),
					// l2_preload has no schema default: an unset value stays null in the
					// state, which is also what an imported task carries, so the basic
					// case asserts the absence instead of a defaulted false.
					resource.TestCheckNoResourceAttr(resourceId, "l2_preload"),
					resource.TestCheckResourceAttr(resourceId, "status", "Complete"),
					resource.TestCheckResourceAttrSet(resourceId, "process"),
					resource.TestCheckResourceAttrSet(resourceId, "creation_time"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// An L2 preload exercises the l2_preload flag together with an explicit area,
// the two arguments the basic case leaves at their defaults.
func TestAccAliCloudCDNPreloadObjectCache_complete(t *testing.T) {
	// Same fixture and root-domain ownership constraint as the basic case.
	acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
	resourceId := "alicloud_cdn_preload_object_cache.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scdnpreloadl2%d", defaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCdnPreloadObjectCacheConfig(name, "overseas", "true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "object_path"),
					resource.TestCheckResourceAttr(resourceId, "area", "overseas"),
					resource.TestCheckResourceAttr(resourceId, "l2_preload", "true"),
					resource.TestCheckResourceAttr(resourceId, "status", "Complete"),
					resource.TestCheckResourceAttrSet(resourceId, "process"),
					resource.TestCheckResourceAttrSet(resourceId, "creation_time"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"area", "l2_preload", "timeouts"},
			},
		},
	})
}

// A scheme-less object_path is accepted by PushObjectCache and echoed by the task
// APIs with an http:// prefix (formal-review F-01's live reproduction): the create
// must still wait the task out to Complete — the row is matched modulo the prefix —
// and the state keeps the configured value so the echo plans no replacement.
func TestAccAliCloudCDNPreloadObjectCache_schemeless(t *testing.T) {
	// Same fixture and root-domain ownership constraint as the basic case.
	acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
	resourceId := "alicloud_cdn_preload_object_cache.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scdnpreloadschem%d", defaultRegionToTest, rand)
	domain := fmt.Sprintf("%s.alicloud-provider.cn", name)

	importedID := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccCdnPreloadObjectCacheConfigWithFormat(name, "", "", "%s/index.html"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					// The state keeps the configured scheme-less value: adopting the
					// http-prefixed echo here would plan a replacement on every apply.
					resource.TestCheckResourceAttr(resourceId, "object_path", domain+"/index.html"),
					resource.TestCheckResourceAttr(resourceId, "status", "Complete"),
					resource.TestCheckResourceAttrSet(resourceId, "process"),
					resource.TestCheckResourceAttrSet(resourceId, "creation_time"),
				),
			},
			{
				// Formal-review F-01 (discussion 267917381): importing a scheme-less
				// task adopts the server-echoed http://-prefixed object_path, so the
				// import verification ignores that one attribute. The echo adoption
				// itself is asserted below against the imported state, and the task
				// id is captured the same way: an import step never runs the step's
				// Check function (the test helper only invokes Check for config
				// steps), so a Check closure here would silently leave the id empty
				// for the next step.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"object_path", "timeouts"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected one imported %s instance, got %d", resourceId, len(states))
					}
					importedID = states[0].ID
					// The import reads the task row back, so the imported state
					// carries the echoed form: this is the adoption the resource
					// documents for scheme-less tasks.
					echoed := "http://" + domain + "/index.html"
					if got := states[0].Attributes["object_path"]; got != echoed {
						return fmt.Errorf("expected the imported %s object_path to adopt the echoed %q, got %q", resourceId, echoed, got)
					}
					return nil
				},
			},
			{
				// The same scheme-less configuration applies again without
				// resubmitting the task. The state this step starts from is the
				// step-1 state, not the imported one: terraform-plugin-testing
				// discards the state an import step produces (ImportStatePersist
				// defaults to false, documented v1.16.0 semantics), so object_path
				// stays the configured scheme-less value — the echo adoption was
				// asserted inside the import step above, and the plan-time
				// normalization of an echoed state is covered by
				// TestUnitPreloadObjectCacheEchoPlanModifier. What this step proves
				// is that re-applying the scheme-less configuration neither
				// replaces the task nor drifts the id.
				Config: testAccCdnPreloadObjectCacheConfigWithFormat(name, "", "", "%s/index.html"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPtr(resourceId, "id", &importedID),
					resource.TestCheckResourceAttr(resourceId, "object_path", domain+"/index.html"),
					resource.TestCheckResourceAttr(resourceId, "status", "Complete"),
				),
			},
		},
	})
}

// testAccCdnPreloadObjectCacheConfig builds one CDN domain (the same
// alicloud_cdn_domain_new fixture the sibling CDN tests use, overseas scope so
// no ICP filing is needed) and one preload task below it. The origin is an OSS
// bucket that serves /index.html with a 200: preload actually fetches the
// origin, so the fixture needs an address that answers 200 — an origin
// answering a redirect leaves the task in the server-side Failed state
// ("Origin Return StatusCode 302"), and a CDN-accelerated domain such as
// www.aliyun.com is rejected by AddCdnDomain with RetErrorSourceCircle. The
// bucket is public-read so the CDN nodes fetch the object without
// authentication. The fixture only manages the bucket-level Block Public
// Access of its own, per-test bucket: the account-level block is a property of
// the shared test account, and managing it here (the dual review's P1-04)
// would both race with the sibling tests of the same account and leave the
// account-level configuration deleted on destroy. The account level therefore
// has to be — and, on the test accounts, is — not blocking public access for
// this fixture to work; OSS only needs the bucket-level block off, because a
// new bucket comes with it on by default and while it is on, OSS rejects the
// public-read object ACL at upload time (403 AccessDenied, Ec 0016-00000901)
// and answers the anonymous origin fetches with 403, leaving the preload task
// Failed ("Origin Return StatusCode 403"). The object itself is also
// public-read: the resource's acl argument defaults to private, and the object
// ACL takes precedence over the bucket ACL, so an object left at the default
// answers the anonymous origin fetches with 403 even below a public-read
// bucket. The object depends on the bucket-level public access block so the
// public-read ACL lands after the block is off, and on the CDN domain as well:
// turning the block off is a read-after-write propagation whose tail can
// outlast the block resource, and the domain's minutes-long creation is the
// buffer that lets the propagation finish before the public-read upload. The
// task also waits for the object, so the origin serves the preloaded path when
// the task runs. Area and l2_preload are appended only when set, so the basic
// case leaves them unset (null).
func testAccCdnPreloadObjectCacheConfig(name, area, l2Preload string) string {
	return testAccCdnPreloadObjectCacheConfigWithFormat(name, area, l2Preload, "http://%s/index.html")
}

// testAccCdnPreloadObjectCacheConfigWithFormat is testAccCdnPreloadObjectCacheConfig
// with the object_path HCL format factored out, so the scheme-less case can submit the
// same path without a URL scheme. pathFormat is an HCL format() template whose single
// argument is the CDN domain name (for example `http://%s/index.html`).
func testAccCdnPreloadObjectCacheConfigWithFormat(name, area, l2Preload, pathFormat string) string {
	config := fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_oss_bucket" "default" {
  bucket = "%s"
  acl    = "public-read"
}

# A new bucket comes with the bucket-level Block Public Access on by default:
# while it is on, OSS rejects the public-read object ACL and the anonymous
# origin fetches below, so it is turned off right after the bucket exists. Only
# this bucket's block is managed — the account-level block belongs to the
# shared test account and stays untouched (P1-04 of the dual review). The block
# resource's read-back right after the put can still answer the previous value
# for a few seconds (OSS read-after-write propagation), which would leave the
# attribute in the state differing from the configuration and plan an update;
# the fixture ignores that attribute so the post-apply plan stays empty.
resource "alicloud_oss_bucket_public_access_block" "default" {
  bucket              = alicloud_oss_bucket.default.bucket
  block_public_access = false

  lifecycle {
    ignore_changes = [block_public_access]
  }
}

# The object waits for both the bucket-level block and the CDN domain: turning
# the block off is a read-after-write propagation, and OSS can keep rejecting
# the public-read object ACL (403 AccessDenied, Ec 0016-00000901) for a while
# after the block resource completed, so the object also sits behind the CDN
# domain, whose minutes-long creation is a natural buffer for the propagation.
resource "alicloud_oss_bucket_object" "default" {
  bucket  = alicloud_oss_bucket.default.bucket
  key     = "index.html"
  content = "tf-testacc cdn preload index"
  acl     = "public-read"

  depends_on = [
    alicloud_oss_bucket_public_access_block.default,
    alicloud_cdn_domain_new.default,
  ]
}

resource "alicloud_cdn_domain_new" "default" {
  domain_name = "%s"
  cdn_type    = "web"
  scope       = "overseas"
  sources {
    content = format("%%s.%%s", alicloud_oss_bucket.default.bucket, alicloud_oss_bucket.default.extranet_endpoint)
    type     = "oss"
    priority = 20
    port     = 80
    weight   = 10
  }
}
`, name, name, fmt.Sprintf("%s.alicloud-provider.cn", name))
	preload := fmt.Sprintf(`
resource "alicloud_cdn_preload_object_cache" "default" {
  object_path = format("%s", alicloud_cdn_domain_new.default.domain_name)

  depends_on = [alicloud_oss_bucket_object.default]
`, pathFormat)
	if area != "" {
		preload += fmt.Sprintf("  area       = \"%s\"\n", area)
	}
	if l2Preload != "" {
		preload += fmt.Sprintf("  l2_preload = %s\n", l2Preload)
	}
	return config + preload + "}\n"
}
