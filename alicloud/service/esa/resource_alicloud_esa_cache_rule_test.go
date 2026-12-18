package esa_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test ESA CacheRule. >>> Resource test cases, automatically generated.
// Case resource_cacherule_test
func TestAccAliCloudESACacheRuleresource_cacherule_test(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_cache_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudesacacheruleresourceCacheruleTestmap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaCacheRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESACacheRule%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudesacacheruleresourceCacheruleTestbasicdependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"edge_cache_ttl":              "300",
					"site_id":                     "${data.alicloud_esa_sites.default.sites.0.id}",
					"edge_cache_mode":             "follow_origin",
					"edge_status_code_cache_ttl":  "4xx=30",
					"browser_cache_mode":          "no_cache",
					"user_geo":                    "off",
					"browser_cache_ttl":           "300",
					"include_cookie":              "cookie_exapmle",
					"rule_name":                   "rule_example",
					"rule_enable":                 "off",
					"query_string_mode":           "ignore_all",
					"query_string":                "example",
					"bypass_cache":                "cache_all",
					"check_presence_header":       "headername",
					"sort_query_string_for_cache": "off",
					"check_presence_cookie":       "cookiename",
					"user_device_type":            "off",
					"cache_reserve_eligibility":   "bypass_cache_reserve",
					"rule":                        "http.host eq \\\"video.example.com\\\"",
					"user_language":               "off",
					"serve_stale":                 "off",
					"cache_deception_armor":       "off",
					"site_version":                "0",
					"include_header":              "example",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"edge_cache_ttl":              "300",
						"site_id":                     acctest.CHECKSET,
						"edge_cache_mode":             "follow_origin",
						"edge_status_code_cache_ttl":  "4xx=30",
						"browser_cache_mode":          "no_cache",
						"user_geo":                    "off",
						"browser_cache_ttl":           "300",
						"include_cookie":              "cookie_exapmle",
						"rule_name":                   "rule_example",
						"rule_enable":                 "off",
						"query_string_mode":           "ignore_all",
						"query_string":                "example",
						"bypass_cache":                "cache_all",
						"check_presence_header":       "headername",
						"sort_query_string_for_cache": "off",
						"check_presence_cookie":       "cookiename",
						"user_device_type":            "off",
						"cache_reserve_eligibility":   "bypass_cache_reserve",
						"rule":                        acctest.CHECKSET,
						"user_language":               "off",
						"serve_stale":                 "off",
						"cache_deception_armor":       "off",
						"site_version":                "0",
						"include_header":              "example",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"edge_cache_ttl": "400",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"edge_cache_ttl": "400",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_enable": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_enable": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_string_mode": "exclude_query_string",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_string_mode": "exclude_query_string",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"query_string": "shili",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"query_string": "shili",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"edge_cache_mode": "no_cache",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"edge_cache_mode": "no_cache",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bypass_cache": "bypass_all",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bypass_cache": "bypass_all",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"edge_status_code_cache_ttl": "500=30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"edge_status_code_cache_ttl": "500=30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"check_presence_header": "headernamee",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"check_presence_header": "headernamee",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sort_query_string_for_cache": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sort_query_string_for_cache": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"check_presence_cookie": "cookienamee",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"check_presence_cookie": "cookienamee",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"browser_cache_mode": "follow_origin",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"browser_cache_mode": "follow_origin",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_device_type": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_device_type": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_geo": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_geo": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"browser_cache_ttl": "400",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"browser_cache_ttl": "400",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"include_cookie": "cookie_shili",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"include_cookie": "cookie_shili",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cache_reserve_eligibility": "eligible_for_cache_reserve",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cache_reserve_eligibility": "eligible_for_cache_reserve",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"additional_cacheable_ports": "8880,2052,2082,2086,2095,2053,2083,2087,2096,8443",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"additional_cacheable_ports": "8880,2052,2082,2086,2095,2053,2083,2087,2096,8443",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"additional_cacheable_ports": "8880",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"additional_cacheable_ports": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule": "http.host eq \\\"videoo.example.com\\\"",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_language": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_language": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"serve_stale": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"serve_stale": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cache_deception_armor": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cache_deception_armor": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rule_name": "rule_shili",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rule_name": "rule_shili",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"include_header": "shili",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"include_header": "shili",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"post_body_cache_key": "md5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"post_body_cache_key": "md5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"post_body_size_limit": "8",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"post_body_size_limit": "8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"post_cache": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"post_cache": "on",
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

var AliCloudesacacheruleresourceCacheruleTestmap = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudesacacheruleresourceCacheruleTestbasicdependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

`, name)
}

// Test ESA CacheRule. <<< Resource test cases, automatically generated.

// Test Esa CacheRule. >>> Resource test cases, automatically generated.
// Case resource_cacherule_test 12002
func TestAccAliCloudEsaCacheRule_basic12002(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_cache_rule.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudEsaCacheRuleMap12002)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaCacheRule")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccesa%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudEsaCacheRuleBasicDependence12002)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"edge_cache_ttl":              "300",
					"site_id":                     "${data.alicloud_esa_sites.default.sites.0.id}",
					"edge_cache_mode":             "follow_origin",
					"edge_status_code_cache_ttl":  "500=30",
					"browser_cache_mode":          "no_cache",
					"user_geo":                    "off",
					"browser_cache_ttl":           "300",
					"include_cookie":              "cookie_exapmle",
					"rule_name":                   "rule_example",
					"rule_enable":                 "off",
					"query_string_mode":           "ignore_all",
					"query_string":                "example",
					"bypass_cache":                "cache_all",
					"check_presence_header":       "headername",
					"sort_query_string_for_cache": "off",
					"check_presence_cookie":       "cookiename",
					"user_device_type":            "off",
					"cache_reserve_eligibility":   "bypass_cache_reserve",
					"rule":                        "http.host eq \\\"video.example.com\\\"",
					"user_language":               "off",
					"serve_stale":                 "off",
					"cache_deception_armor":       "off",
					"site_version":                "0",
					"include_header":              "example",
					"post_body_cache_key":         "md5",
					"post_body_size_limit":        "8",
					"post_cache":                  "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"edge_cache_ttl":              acctest.CHECKSET,
						"site_id":                     acctest.CHECKSET,
						"edge_cache_mode":             "follow_origin",
						"edge_status_code_cache_ttl":  "500=30",
						"browser_cache_mode":          "no_cache",
						"user_geo":                    "off",
						"browser_cache_ttl":           acctest.CHECKSET,
						"include_cookie":              "cookie_exapmle",
						"rule_name":                   "rule_example",
						"rule_enable":                 "off",
						"query_string_mode":           "ignore_all",
						"query_string":                "example",
						"bypass_cache":                "cache_all",
						"check_presence_header":       "headername",
						"sort_query_string_for_cache": "off",
						"check_presence_cookie":       "cookiename",
						"user_device_type":            "off",
						"cache_reserve_eligibility":   "bypass_cache_reserve",
						"rule":                        "http.host eq \"video.example.com\"",
						"user_language":               "off",
						"serve_stale":                 "off",
						"cache_deception_armor":       "off",
						"site_version":                "0",
						"include_header":              "example",
						"post_body_cache_key":         "md5",
						"post_body_size_limit":        "8",
						"post_cache":                  "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"edge_cache_ttl":              "400",
					"edge_cache_mode":             "no_cache",
					"edge_status_code_cache_ttl":  "4xx=30",
					"browser_cache_mode":          "follow_origin",
					"user_geo":                    "on",
					"browser_cache_ttl":           "400",
					"include_cookie":              "cookie_shili",
					"rule_name":                   "rule_shili",
					"rule_enable":                 "on",
					"query_string_mode":           "exclude_query_string",
					"query_string":                "shili",
					"bypass_cache":                "bypass_all",
					"check_presence_header":       "headernamee",
					"sort_query_string_for_cache": "on",
					"check_presence_cookie":       "cookienamee",
					"user_device_type":            "on",
					"cache_reserve_eligibility":   "eligible_for_cache_reserve",
					"additional_cacheable_ports":  "8880,2052,2082,2086,2095,2053,2083,2087,2096,8443",
					"rule":                        "http.host eq \\\"videoo.example.com\\\"",
					"user_language":               "on",
					"serve_stale":                 "on",
					"cache_deception_armor":       "on",
					"include_header":              "shili",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"edge_cache_ttl":              acctest.CHECKSET,
						"edge_cache_mode":             "no_cache",
						"edge_status_code_cache_ttl":  "4xx=30",
						"browser_cache_mode":          "follow_origin",
						"user_geo":                    "on",
						"browser_cache_ttl":           acctest.CHECKSET,
						"include_cookie":              "cookie_shili",
						"rule_name":                   "rule_shili",
						"rule_enable":                 "on",
						"query_string_mode":           "exclude_query_string",
						"query_string":                "shili",
						"bypass_cache":                "bypass_all",
						"check_presence_header":       "headernamee",
						"sort_query_string_for_cache": "on",
						"check_presence_cookie":       "cookienamee",
						"user_device_type":            "on",
						"cache_reserve_eligibility":   "eligible_for_cache_reserve",
						"additional_cacheable_ports":  "8880,2052,2082,2086,2095,2053,2083,2087,2096,8443",
						"rule":                        "http.host eq \"videoo.example.com\"",
						"user_language":               "on",
						"serve_stale":                 "on",
						"cache_deception_armor":       "on",
						"include_header":              "shili",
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

var AliCloudEsaCacheRuleMap12002 = map[string]string{
	"cache_rule_id": acctest.CHECKSET,
}

func AliCloudEsaCacheRuleBasicDependence12002(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}
`, name)
}

// Test Esa CacheRule. <<< Resource test cases, automatically generated.
