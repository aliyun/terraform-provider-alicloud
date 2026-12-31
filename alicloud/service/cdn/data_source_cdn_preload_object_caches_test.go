package cdn_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

// The exist step submits one preload below a dedicated CDN domain and lists it
// back through the object_path, status and the paired start_time/end_time
// filters. The fake step filters on a path that was never preloaded, which
// must answer an empty list rather than an error.
func TestAccAliCloudCdnPreloadObjectCachesDataSource_basic(t *testing.T) {
	// The fixture registers a domain under alicloud-provider.cn, and a domestic
	// account cannot pass that root domain's ownership verification
	// (DomainOwnerVerifyFail at AddCdnDomain), so the case runs on the
	// international site and skips where no international credentials exist.
	acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
	resourceId := "data.alicloud_cdn_preload_object_caches.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scdnpreloadds%d", defaultRegionToTest, rand)
	domain := fmt.Sprintf("%s.alicloud-provider.cn", name)
	// The fixture preloads http://%s/index.html below a freshly registered
	// domain: a new domain carries no HTTPS certificate, so the object_path the
	// API answers — and the DS must expect — is the http form the preload
	// resource submits.
	objectPath := fmt.Sprintf("http://%s/index.html", domain)

	dsa := dataSourceAttr{
		resourceId: resourceId,
		existMapFunc: func(rand int) map[string]string {
			return map[string]string{
				"ids.#":                 "1",
				"tasks.#":               "1",
				"tasks.0.task_id":       acctest.CHECKSET,
				"tasks.0.object_path":   objectPath,
				"tasks.0.status":        "Complete",
				"tasks.0.process":       acctest.CHECKSET,
				"tasks.0.creation_time": acctest.CHECKSET,
			}
		},
		fakeMapFunc: func(rand int) map[string]string {
			return map[string]string{
				"ids.#":   "0",
				"tasks.#": "0",
			}
		},
	}

	dsa.dataSourceTestCheck(t, rand, dataSourceTestAccConfig{
		existConfig: testAccCdnPreloadObjectCachesDataSourceConfig(name, true),
		fakeConfig:  testAccCdnPreloadObjectCachesDataSourceConfig(name, false),
	})
}

// testAccCdnPreloadObjectCachesDataSourceConfig builds the same domain and
// preload task as the resource fixture — the origin is an OSS bucket serving
// /index.html with a 200, because preload actually fetches the origin and needs
// an address that answers 200 (a redirect origin leaves the task in the
// server-side Failed state, and a CDN-accelerated domain such as www.aliyun.com
// is rejected by AddCdnDomain with RetErrorSourceCircle). The object ACL is
// public-read for the same reason: the resource's acl argument defaults to
// private and the object ACL takes precedence over the bucket ACL, so an
// object left at the default answers the anonymous origin fetches with 403
// even below a public-read bucket. The fixture only manages the bucket-level
// Block Public Access of its own, per-test bucket — the account-level block is
// a property of the shared test account, and managing it here (the dual
// review's P1-04) would both race with the sibling tests of the same account
// and leave the account-level configuration deleted on destroy. The account
// level therefore has to be — and, on the test accounts, is — not blocking
// public access for this fixture to work; OSS only needs the bucket-level
// block off, because a new bucket comes with it on by default and while it is
// on, OSS rejects the public-read object ACL at upload time and answers the
// anonymous origin fetches with 403, leaving the preload task
// Failed. The object also waits for the CDN domain below: turning the
// bucket-level block off is a read-after-write propagation whose tail can
// outlast the block resource itself, and the domain's minutes-long creation
// is the buffer that lets the propagation finish before the public-read
// upload. The data source
// filters by the exact task object_path, status Complete and a paired
// start_time / end_time window around the fixture's own creation time in the
// exist variant (DescribeRefreshTasks requires the two time filters to be
// submitted together and only keeps about 3 days of task history, so the
// window is computed from the test start rather than pinned to a fixed date),
// and by a sibling path that was never preloaded in the fake variant.
func testAccCdnPreloadObjectCachesDataSourceConfig(name string, exist bool) string {
	objectPathFilter := "alicloud_cdn_preload_object_cache.default.object_path"
	statusFilter := "\n  status      = \"Complete\""
	now := time.Now().UTC()
	startTimeFilter := fmt.Sprintf("\n  start_time  = %q\n  end_time    = %q",
		now.Add(-2*time.Hour).Format(time.RFC3339), now.Add(2*time.Hour).Format(time.RFC3339))
	if !exist {
		objectPathFilter = `replace(alicloud_cdn_preload_object_cache.default.object_path, "/index.html", "/not-exist.txt")`
		statusFilter = ""
		startTimeFilter = ""
	}
	return fmt.Sprintf(`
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
# resource's
# read-back right after the put can still answer the previous value for a few
# seconds (OSS read-after-write propagation), which would leave the attribute
# in the state differing from the configuration and plan an update; the
# fixture ignores that attribute so the post-apply plan stays empty.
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

resource "alicloud_cdn_preload_object_cache" "default" {
  object_path = format("http://%%s/index.html", alicloud_cdn_domain_new.default.domain_name)

  depends_on = [alicloud_oss_bucket_object.default]
}

data "alicloud_cdn_preload_object_caches" "default" {
  object_path = %s%s%s
}
`, name, name, fmt.Sprintf("%s.alicloud-provider.cn", name), objectPathFilter, statusFilter, startTimeFilter)
}
