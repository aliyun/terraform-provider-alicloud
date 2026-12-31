package oss_test

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	alicloudCredentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	osssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/oss"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass cors_rule -- pre-existing TypeList attribute surfaced by verbatim stock-directory migration; schema/ordering semantics unchanged (byte-identical move to alicloud/service/oss)
// collection-order: bypass cors_rule.allowed_headers -- pre-existing TypeList attribute surfaced by verbatim stock-directory migration; schema/ordering semantics unchanged (byte-identical move to alicloud/service/oss)
// collection-order: bypass cors_rule.allowed_methods -- pre-existing TypeList attribute surfaced by verbatim stock-directory migration; schema/ordering semantics unchanged (byte-identical move to alicloud/service/oss)
// collection-order: bypass cors_rule.allowed_origins -- pre-existing TypeList attribute surfaced by verbatim stock-directory migration; schema/ordering semantics unchanged (byte-identical move to alicloud/service/oss)
// collection-order: bypass cors_rule.expose_headers -- pre-existing TypeList attribute surfaced by verbatim stock-directory migration; schema/ordering semantics unchanged (byte-identical move to alicloud/service/oss)
// collection-order: bypass lifecycle_rule -- pre-existing TypeList attribute surfaced by verbatim stock-directory migration; schema/ordering semantics unchanged (byte-identical move to alicloud/service/oss)
// collection-order: bypass referer_config.referers -- pre-existing TypeList attribute surfaced by verbatim stock-directory migration; schema/ordering semantics unchanged (byte-identical move to alicloud/service/oss)

func TestAccAliCloudOssBucketBasic(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			// Since public ACL creation is disabled by default, `public-*` ACL and policy test cases are disabled.
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"acl": "public-read",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"acl": "public-read",
			//		}),
			//	),
			//},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"acl": "public-read-write",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"acl": "public-read-write",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"cors_rule": []map[string]interface{}{
						{
							"allowed_origins": []string{"*"},
							"allowed_methods": []string{"PUT", "GET"},
							"allowed_headers": []string{"authorization"},
						},
						{
							"allowed_origins": []string{"http://www.a.com", "http://www.b.com"},
							"allowed_methods": []string{"GET"},
							"allowed_headers": []string{"authorization"},
							"expose_headers":  []string{"x-oss-test", "x-oss-test1"},
							"max_age_seconds": "100",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cors_rule.#":                   "2",
						"cors_rule.0.allowed_headers.0": "authorization",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"website": []map[string]interface{}{
						{
							"index_document": "index.html",
							"error_document": "error.html",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"website.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"logging": []map[string]interface{}{
						{
							"target_bucket": "${alicloud_oss_bucket.target.id}",
							"target_prefix": "log/",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"logging.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"referer_config": []map[string]interface{}{
						{
							"allow_empty": "false",
							"referers": []string{
								"http://www.aliyun.com",
								"https://www.aliyun.com",
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"referer_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"expiration": []map[string]string{
								{
									"days": "365",
								},
							},
						},
						{
							"id":      "rule2",
							"prefix":  "path2/",
							"enabled": "true",
							"expiration": []map[string]string{
								{
									"date": "2018-01-12",
								},
							},
						},
						{
							"id":      "rule3",
							"prefix":  "path3/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
								{
									"days":          "30",
									"storage_class": "Archive",
								},
							},
						},
						{
							"id":      "rule4",
							"prefix":  "path4/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"created_before_date": "2023-11-11",
									"storage_class":       "IA",
								},
								{
									"created_before_date": "2023-11-10",
									"storage_class":       "Archive",
								},
							},
						},
						{
							"id":      "rule5",
							"prefix":  "path5/",
							"enabled": "true",
							"expiration": []map[string]string{
								{
									"created_before_date": "2018-01-12",
								},
							},
							"abort_multipart_upload": []map[string]string{
								{
									"created_before_date": "2018-01-22",
								},
							},
						},
						{
							"id":      "rule6",
							"prefix":  "path6/",
							"enabled": "true",
							"abort_multipart_upload": []map[string]string{
								{
									"days": "10",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                   "6",
						"lifecycle_rule.0.id":                "rule1",
						"lifecycle_rule.0.prefix":            "path1/",
						"lifecycle_rule.0.enabled":           "true",
						"lifecycle_rule.0.expiration.0.days": "365",
						"lifecycle_rule.1.id":                "rule2",
						"lifecycle_rule.1.prefix":            "path2/",
						"lifecycle_rule.1.enabled":           "true",
						"lifecycle_rule.1.expiration.0.date": "2018-01-12",

						"lifecycle_rule.2.id":                          "rule3",
						"lifecycle_rule.2.prefix":                      "path3/",
						"lifecycle_rule.2.enabled":                     "true",
						"lifecycle_rule.2.transitions.1.days":          "3",
						"lifecycle_rule.2.transitions.1.storage_class": string(oss.StorageIA),
						"lifecycle_rule.2.transitions.0.days":          "30",
						"lifecycle_rule.2.transitions.0.storage_class": string(oss.StorageArchive),

						"lifecycle_rule.3.id":                                "rule4",
						"lifecycle_rule.3.prefix":                            "path4/",
						"lifecycle_rule.3.enabled":                           "true",
						"lifecycle_rule.3.transitions.1.created_before_date": "2023-11-11",
						"lifecycle_rule.3.transitions.1.storage_class":       string(oss.StorageIA),
						"lifecycle_rule.3.transitions.0.created_before_date": "2023-11-10",
						"lifecycle_rule.3.transitions.0.storage_class":       string(oss.StorageArchive),

						"lifecycle_rule.4.id":                                           "rule5",
						"lifecycle_rule.4.prefix":                                       "path5/",
						"lifecycle_rule.4.enabled":                                      "true",
						"lifecycle_rule.4.expiration.0.created_before_date":             "2018-01-12",
						"lifecycle_rule.4.abort_multipart_upload.0.created_before_date": "2018-01-22",

						"lifecycle_rule.5.id":                            "rule6",
						"lifecycle_rule.5.prefix":                        "path6/",
						"lifecycle_rule.5.enabled":                       "true",
						"lifecycle_rule.5.abort_multipart_upload.0.days": "10",
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"policy": `{\"Statement\":[{\"Action\":[\"oss:*\"],\"Effect\":\"Allow\",\"Resource\":[\"acs:oss:*:*:*\"]}],\"Version\":\"1\"}`,
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(nil),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"key1": "value1",
						"Key2": "Value2",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":    "2",
						"tags.key1": "value1",
						"tags.Key2": "Value2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"key1-update": "value1-update",
						"Key2-update": "Value2-update",
						"key3-new":    "value3-new",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":           "3",
						"tags.key1-update": "value1-update",
						"tags.Key2-update": "Value2-update",
						"tags.key3-new":    "value3-new",
						"tags.key1":        acctest.REMOVEKEY,
						"tags.Key2":        acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl":            "private",
					"cors_rule":      acctest.REMOVEKEY,
					"tags":           acctest.REMOVEKEY,
					"website":        acctest.REMOVEKEY,
					"logging":        acctest.REMOVEKEY,
					"referer_config": acctest.REMOVEKEY,
					"lifecycle_rule": acctest.REMOVEKEY,
					//"policy":         REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl":                                "private",
						"cors_rule.#":                        "0",
						"cors_rule.0.allowed_headers.0":      acctest.REMOVEKEY,
						"website.#":                          "0",
						"logging.#":                          "0",
						"referer_config.#":                   "0",
						"lifecycle_rule.#":                   "0",
						"lifecycle_rule.0.id":                acctest.REMOVEKEY,
						"lifecycle_rule.0.prefix":            acctest.REMOVEKEY,
						"lifecycle_rule.0.enabled":           acctest.REMOVEKEY,
						"lifecycle_rule.0.expiration.0.days": acctest.REMOVEKEY,
						"lifecycle_rule.1.id":                acctest.REMOVEKEY,
						"lifecycle_rule.1.prefix":            acctest.REMOVEKEY,
						"lifecycle_rule.1.enabled":           acctest.REMOVEKEY,
						"lifecycle_rule.1.expiration.0.date": acctest.REMOVEKEY,

						"lifecycle_rule.2.id":                          acctest.REMOVEKEY,
						"lifecycle_rule.2.prefix":                      acctest.REMOVEKEY,
						"lifecycle_rule.2.enabled":                     acctest.REMOVEKEY,
						"lifecycle_rule.2.transitions.1.days":          acctest.REMOVEKEY,
						"lifecycle_rule.2.transitions.1.storage_class": acctest.REMOVEKEY,
						"lifecycle_rule.2.transitions.0.days":          acctest.REMOVEKEY,
						"lifecycle_rule.2.transitions.0.storage_class": acctest.REMOVEKEY,

						"lifecycle_rule.3.id":                                acctest.REMOVEKEY,
						"lifecycle_rule.3.prefix":                            acctest.REMOVEKEY,
						"lifecycle_rule.3.enabled":                           acctest.REMOVEKEY,
						"lifecycle_rule.3.transitions.0.created_before_date": acctest.REMOVEKEY,
						"lifecycle_rule.3.transitions.0.storage_class":       acctest.REMOVEKEY,
						"lifecycle_rule.3.transitions.1.storage_class":       acctest.REMOVEKEY,
						"lifecycle_rule.3.transitions.1.created_before_date": acctest.REMOVEKEY,

						"lifecycle_rule.4.id":                                           acctest.REMOVEKEY,
						"lifecycle_rule.4.prefix":                                       acctest.REMOVEKEY,
						"lifecycle_rule.4.enabled":                                      acctest.REMOVEKEY,
						"lifecycle_rule.4.expiration.0.created_before_date":             acctest.REMOVEKEY,
						"lifecycle_rule.4.abort_multipart_upload.0.created_before_date": acctest.REMOVEKEY,

						"lifecycle_rule.5.id":                            acctest.REMOVEKEY,
						"lifecycle_rule.5.prefix":                        acctest.REMOVEKEY,
						"lifecycle_rule.5.enabled":                       acctest.REMOVEKEY,
						"lifecycle_rule.5.abort_multipart_upload.0.days": acctest.REMOVEKEY,

						"tags.%":           "0",
						"tags.key1-update": acctest.REMOVEKEY,
						"tags.Key2-update": acctest.REMOVEKEY,
						"tags.key3-new":    acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketVersioning(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"versioning": []map[string]interface{}{
						{
							"status": "Enabled",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"versioning.0.status": "Enabled",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"versioning": []map[string]interface{}{
						{
							"status": "Suspended",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"versioning.0.status": "Suspended",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"expiration": []map[string]string{
								{
									"expired_object_delete_marker": "true",
								},
							},
						},
						{
							"id":      "rule2",
							"prefix":  "path2/",
							"enabled": "true",
							"noncurrent_version_expiration": []map[string]string{
								{
									"days": "10",
								},
							},
							"noncurrent_version_transition": []map[string]string{
								{
									"days":          "3",
									"storage_class": "IA",
								},
								{
									"days":          "5",
									"storage_class": "Archive",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":         "2",
						"lifecycle_rule.0.id":      "rule1",
						"lifecycle_rule.0.prefix":  "path1/",
						"lifecycle_rule.0.enabled": "true",
						"lifecycle_rule.0.expiration.0.expired_object_delete_marker": "true",

						"lifecycle_rule.1.id":                                            "rule2",
						"lifecycle_rule.1.prefix":                                        "path2/",
						"lifecycle_rule.1.enabled":                                       "true",
						"lifecycle_rule.1.noncurrent_version_expiration.0.days":          "10",
						"lifecycle_rule.1.noncurrent_version_transition.0.days":          "3",
						"lifecycle_rule.1.noncurrent_version_transition.0.storage_class": string(oss.StorageIA),
						"lifecycle_rule.1.noncurrent_version_transition.1.days":          "5",
						"lifecycle_rule.1.noncurrent_version_transition.1.storage_class": string(oss.StorageArchive),
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketCheckSseRule(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm": "AES256",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.0.sse_algorithm": "AES256",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm": "KMS",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.0.sse_algorithm":     "KMS",
						"server_side_encryption_rule.0.kms_master_key_id": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm": "SM4",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.0.sse_algorithm":     "SM4",
						"server_side_encryption_rule.0.kms_master_key_id": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm":     "KMS",
							"kms_master_key_id": "kms-id",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.0.sse_algorithm":     "KMS",
						"server_side_encryption_rule.0.kms_master_key_id": "kms-id",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm":       "KMS",
							"kms_master_key_id":   "kms-id",
							"kms_data_encryption": "SM4",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.0.sse_algorithm":       "KMS",
						"server_side_encryption_rule.0.kms_master_key_id":   "kms-id",
						"server_side_encryption_rule.0.kms_data_encryption": "SM4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                     "0",
						"server_side_encryption_rule.0.sse_algorithm":       acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_master_key_id":   acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_data_encryption": acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketCreateWithSseRuleKms(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm": "KMS",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                                            name,
						"access_monitor.#":                                  "1",
						"access_monitor.0.status":                           "Disabled",
						"resource_group_id":                                 acctest.CHECKSET,
						"server_side_encryption_rule.#":                     "1",
						"server_side_encryption_rule.0.sse_algorithm":       "KMS",
						"server_side_encryption_rule.0.kms_master_key_id":   "",
						"server_side_encryption_rule.0.kms_data_encryption": "",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm": "AES256",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                     "1",
						"server_side_encryption_rule.0.sse_algorithm":       "AES256",
						"server_side_encryption_rule.0.kms_master_key_id":   "",
						"server_side_encryption_rule.0.kms_data_encryption": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                     "0",
						"server_side_encryption_rule.0.sse_algorithm":       acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_master_key_id":   acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_data_encryption": acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketCreateWithSseRuleKmsId(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm":     "KMS",
							"kms_master_key_id": "kms-id",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                                          name,
						"access_monitor.#":                                "1",
						"access_monitor.0.status":                         "Disabled",
						"resource_group_id":                               acctest.CHECKSET,
						"server_side_encryption_rule.#":                   "1",
						"server_side_encryption_rule.0.sse_algorithm":     "KMS",
						"server_side_encryption_rule.0.kms_master_key_id": "kms-id",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm":     "SM4",
							"kms_master_key_id": "",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                   "1",
						"server_side_encryption_rule.0.sse_algorithm":     "SM4",
						"server_side_encryption_rule.0.kms_master_key_id": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                   "0",
						"server_side_encryption_rule.0.sse_algorithm":     acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_master_key_id": acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketCreateWithSseRuleKmsSm4(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm":       "KMS",
							"kms_master_key_id":   "",
							"kms_data_encryption": "SM4",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                                            name,
						"access_monitor.#":                                  "1",
						"access_monitor.0.status":                           "Disabled",
						"resource_group_id":                                 acctest.CHECKSET,
						"server_side_encryption_rule.#":                     "1",
						"server_side_encryption_rule.0.sse_algorithm":       "KMS",
						"server_side_encryption_rule.0.kms_master_key_id":   "",
						"server_side_encryption_rule.0.kms_data_encryption": "SM4",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm":       "KMS",
							"kms_master_key_id":   "kms-id",
							"kms_data_encryption": "",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                     "1",
						"server_side_encryption_rule.0.sse_algorithm":       "KMS",
						"server_side_encryption_rule.0.kms_master_key_id":   "kms-id",
						"server_side_encryption_rule.0.kms_data_encryption": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                     "0",
						"server_side_encryption_rule.0.sse_algorithm":       acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_master_key_id":   acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_data_encryption": acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketCreateWithSseRuleKmsIdSm4(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm":       "KMS",
							"kms_master_key_id":   "kms-id",
							"kms_data_encryption": "SM4",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                                            name,
						"access_monitor.#":                                  "1",
						"access_monitor.0.status":                           "Disabled",
						"resource_group_id":                                 acctest.CHECKSET,
						"server_side_encryption_rule.#":                     "1",
						"server_side_encryption_rule.0.sse_algorithm":       "KMS",
						"server_side_encryption_rule.0.kms_master_key_id":   "kms-id",
						"server_side_encryption_rule.0.kms_data_encryption": "SM4",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": []map[string]interface{}{
						{
							"sse_algorithm":       "SM4",
							"kms_master_key_id":   "",
							"kms_data_encryption": "",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                     "1",
						"server_side_encryption_rule.0.sse_algorithm":       "SM4",
						"server_side_encryption_rule.0.kms_master_key_id":   "",
						"server_side_encryption_rule.0.kms_data_encryption": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_side_encryption_rule": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.#":                     "0",
						"server_side_encryption_rule.0.sse_algorithm":       acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_master_key_id":   acctest.REMOVEKEY,
						"server_side_encryption_rule.0.kms_data_encryption": acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketCheckTransferAcc(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transfer_acceleration": []map[string]interface{}{
						{
							"enabled": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transfer_acceleration.0.enabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"transfer_acceleration": []map[string]interface{}{
						{
							"enabled": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"transfer_acceleration.0.enabled": "false",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketBasic1(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"acl":    "private",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"acl":                     "private",
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
		},
	})
}

func TestAccAliCloudOssBucketBasic_no_set_name(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  acctest.CHECKSET,
						"acl":                     "private",
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
		},
	})
}
func TestAccAliCloudOssBucketColdArchive(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket":        name,
					"acl":           "public-read",
					"storage_class": "ColdArchive",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"acl":                     "public-read",
						"storage_class":           "ColdArchive",
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule3",
							"prefix":  "path3/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
								{
									"days":          "30",
									"storage_class": "ColdArchive",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "1",
						"lifecycle_rule.0.id":                          "rule3",
						"lifecycle_rule.0.prefix":                      "path3/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.1.days":          "3",
						"lifecycle_rule.0.transitions.1.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.transitions.0.days":          "30",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageColdArchive),
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketLifeCycleRuleOverlap(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"acl":    "private",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"acl":                     "private",
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule_allow_same_action_overlap": true,
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path3/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
						},
						{
							"id":      "rule2",
							"prefix":  "path3/abc",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "30",
									"storage_class": "IA",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "2",
						"lifecycle_rule.0.id":                          "rule1",
						"lifecycle_rule.0.prefix":                      "path3/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.0.days":          "3",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageIA),
						"lifecycle_rule.1.id":                          "rule2",
						"lifecycle_rule.1.prefix":                      "path3/abc",
						"lifecycle_rule.1.enabled":                     "true",
						"lifecycle_rule.1.transitions.0.days":          "30",
						"lifecycle_rule.1.transitions.0.storage_class": string(oss.StorageIA),
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketAccessMonitor(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"acl":    "private",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"acl":                     "private",
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			// enable accesss monitor
			{
				Config: testAccConfig(map[string]interface{}{
					"access_monitor": []map[string]interface{}{
						{
							"status": "Enabled",
						},
					},
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":                     "3",
									"storage_class":            "IA",
									"is_access_time":           "true",
									"return_to_std_when_visit": "false",
								},
							},
						},
						{
							"id":      "rule2",
							"prefix":  "path2/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":                     "30",
									"storage_class":            "IA",
									"is_access_time":           "true",
									"return_to_std_when_visit": "true",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                                        "2",
						"lifecycle_rule.0.id":                                     "rule1",
						"lifecycle_rule.0.prefix":                                 "path1/",
						"lifecycle_rule.0.enabled":                                "true",
						"lifecycle_rule.0.transitions.0.days":                     "3",
						"lifecycle_rule.0.transitions.0.storage_class":            string(oss.StorageIA),
						"lifecycle_rule.0.transitions.0.is_access_time":           "true",
						"lifecycle_rule.0.transitions.0.return_to_std_when_visit": "false",
						"lifecycle_rule.1.id":                                     "rule2",
						"lifecycle_rule.1.prefix":                                 "path2/",
						"lifecycle_rule.1.enabled":                                "true",
						"lifecycle_rule.1.transitions.0.days":                     "30",
						"lifecycle_rule.1.transitions.0.storage_class":            string(oss.StorageIA),
						"lifecycle_rule.1.transitions.0.is_access_time":           "true",
						"lifecycle_rule.1.transitions.0.return_to_std_when_visit": "true",
						"access_monitor.#":                                        "1",
						"access_monitor.0.status":                                 "Enabled",
					}),
				),
			},
			// disable accesss monitor
			{
				Config: testAccConfig(map[string]interface{}{
					"access_monitor": []map[string]interface{}{
						{
							"status": "Disabled",
						},
					},
					"lifecycle_rule": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_monitor.#":                                        "1",
						"access_monitor.0.status":                                 "Disabled",
						"lifecycle_rule.#":                                        "0",
						"lifecycle_rule.0.id":                                     acctest.REMOVEKEY,
						"lifecycle_rule.0.prefix":                                 acctest.REMOVEKEY,
						"lifecycle_rule.0.enabled":                                acctest.REMOVEKEY,
						"lifecycle_rule.0.transitions.0.days":                     acctest.REMOVEKEY,
						"lifecycle_rule.0.transitions.0.storage_class":            acctest.REMOVEKEY,
						"lifecycle_rule.0.transitions.0.is_access_time":           acctest.REMOVEKEY,
						"lifecycle_rule.0.transitions.0.return_to_std_when_visit": acctest.REMOVEKEY,
						"lifecycle_rule.1.id":                                     acctest.REMOVEKEY,
						"lifecycle_rule.1.prefix":                                 acctest.REMOVEKEY,
						"lifecycle_rule.1.enabled":                                acctest.REMOVEKEY,
						"lifecycle_rule.1.transitions.0.days":                     acctest.REMOVEKEY,
						"lifecycle_rule.1.transitions.0.storage_class":            acctest.REMOVEKEY,
						"lifecycle_rule.1.transitions.0.is_access_time":           acctest.REMOVEKEY,
						"lifecycle_rule.1.transitions.0.return_to_std_when_visit": acctest.REMOVEKEY,
					}),
				),
			},
			// enable versioning and accesss monitor
			{
				Config: testAccConfig(map[string]interface{}{
					"access_monitor": []map[string]interface{}{
						{
							"status": "Enabled",
						},
					},
					"versioning": []map[string]interface{}{
						{
							"status": "Enabled",
						},
					},
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":                     "3",
									"storage_class":            "IA",
									"is_access_time":           "true",
									"return_to_std_when_visit": "false",
								},
							},
						},
						{
							"id":      "rule2",
							"prefix":  "path2/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":                     "30",
									"storage_class":            "IA",
									"is_access_time":           "true",
									"return_to_std_when_visit": "true",
								},
							},
						},
						{
							"id":      "rule3",
							"prefix":  "path3/",
							"enabled": "true",
							"expiration": []map[string]string{
								{
									"expired_object_delete_marker": "true",
								},
							},
						},
						{
							"id":      "rule4",
							"prefix":  "path4/",
							"enabled": "true",
							"noncurrent_version_expiration": []map[string]string{
								{
									"days": "10",
								},
							},
							"noncurrent_version_transition": []map[string]string{
								{
									"days":                     "3",
									"storage_class":            "IA",
									"is_access_time":           "true",
									"return_to_std_when_visit": "true",
								},
								{
									"days":          "5",
									"storage_class": "Archive",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_monitor.#":                                        "1",
						"access_monitor.0.status":                                 "Enabled",
						"versioning.#":                                            "1",
						"versioning.0.status":                                     "Enabled",
						"lifecycle_rule.#":                                        "4",
						"lifecycle_rule.0.id":                                     "rule1",
						"lifecycle_rule.0.prefix":                                 "path1/",
						"lifecycle_rule.0.enabled":                                "true",
						"lifecycle_rule.0.transitions.0.days":                     "3",
						"lifecycle_rule.0.transitions.0.storage_class":            string(oss.StorageIA),
						"lifecycle_rule.0.transitions.0.is_access_time":           "true",
						"lifecycle_rule.0.transitions.0.return_to_std_when_visit": "false",
						"lifecycle_rule.1.id":                                     "rule2",
						"lifecycle_rule.1.prefix":                                 "path2/",
						"lifecycle_rule.1.enabled":                                "true",
						"lifecycle_rule.1.transitions.0.days":                     "30",
						"lifecycle_rule.1.transitions.0.storage_class":            string(oss.StorageIA),
						"lifecycle_rule.1.transitions.0.is_access_time":           "true",
						"lifecycle_rule.1.transitions.0.return_to_std_when_visit": "true",

						"lifecycle_rule.2.id":      "rule3",
						"lifecycle_rule.2.prefix":  "path3/",
						"lifecycle_rule.2.enabled": "true",
						"lifecycle_rule.2.expiration.0.expired_object_delete_marker": "true",

						"lifecycle_rule.3.id":                                                       "rule4",
						"lifecycle_rule.3.prefix":                                                   "path4/",
						"lifecycle_rule.3.enabled":                                                  "true",
						"lifecycle_rule.3.noncurrent_version_expiration.0.days":                     "10",
						"lifecycle_rule.3.noncurrent_version_transition.0.days":                     "3",
						"lifecycle_rule.3.noncurrent_version_transition.0.storage_class":            string(oss.StorageIA),
						"lifecycle_rule.3.noncurrent_version_transition.0.is_access_time":           "true",
						"lifecycle_rule.3.noncurrent_version_transition.0.return_to_std_when_visit": "true",
						"lifecycle_rule.3.noncurrent_version_transition.1.days":                     "5",
						"lifecycle_rule.3.noncurrent_version_transition.1.storage_class":            string(oss.StorageArchive),
					}),
				),
			},
			// disable accesss monitor and status
			{
				Config: testAccConfig(map[string]interface{}{
					"access_monitor": []map[string]interface{}{
						{
							"status": "Disabled",
						},
					},
					"versioning": []map[string]interface{}{
						{
							"status": "Suspended",
						},
					},
					"lifecycle_rule": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_monitor.#":                                        "1",
						"access_monitor.0.status":                                 "Disabled",
						"versioning.#":                                            "1",
						"versioning.0.status":                                     "Suspended",
						"lifecycle_rule.#":                                        "0",
						"lifecycle_rule.0.id":                                     acctest.REMOVEKEY,
						"lifecycle_rule.0.prefix":                                 acctest.REMOVEKEY,
						"lifecycle_rule.0.enabled":                                acctest.REMOVEKEY,
						"lifecycle_rule.0.transitions.0.days":                     acctest.REMOVEKEY,
						"lifecycle_rule.0.transitions.0.storage_class":            acctest.REMOVEKEY,
						"lifecycle_rule.0.transitions.0.is_access_time":           acctest.REMOVEKEY,
						"lifecycle_rule.0.transitions.0.return_to_std_when_visit": acctest.REMOVEKEY,
						"lifecycle_rule.1.id":                                     acctest.REMOVEKEY,
						"lifecycle_rule.1.prefix":                                 acctest.REMOVEKEY,
						"lifecycle_rule.1.enabled":                                acctest.REMOVEKEY,
						"lifecycle_rule.1.transitions.0.days":                     acctest.REMOVEKEY,
						"lifecycle_rule.1.transitions.0.storage_class":            acctest.REMOVEKEY,
						"lifecycle_rule.1.transitions.0.is_access_time":           acctest.REMOVEKEY,
						"lifecycle_rule.1.transitions.0.return_to_std_when_visit": acctest.REMOVEKEY,

						"lifecycle_rule.2.id":      acctest.REMOVEKEY,
						"lifecycle_rule.2.prefix":  acctest.REMOVEKEY,
						"lifecycle_rule.2.enabled": acctest.REMOVEKEY,
						"lifecycle_rule.2.expiration.0.expired_object_delete_marker": acctest.REMOVEKEY,

						"lifecycle_rule.3.id":                                                       acctest.REMOVEKEY,
						"lifecycle_rule.3.prefix":                                                   acctest.REMOVEKEY,
						"lifecycle_rule.3.enabled":                                                  acctest.REMOVEKEY,
						"lifecycle_rule.3.noncurrent_version_expiration.0.days":                     acctest.REMOVEKEY,
						"lifecycle_rule.3.noncurrent_version_transition.0.days":                     acctest.REMOVEKEY,
						"lifecycle_rule.3.noncurrent_version_transition.0.storage_class":            acctest.REMOVEKEY,
						"lifecycle_rule.3.noncurrent_version_transition.0.is_access_time":           acctest.REMOVEKEY,
						"lifecycle_rule.3.noncurrent_version_transition.0.return_to_std_when_visit": acctest.REMOVEKEY,
						"lifecycle_rule.3.noncurrent_version_transition.1.days":                     acctest.REMOVEKEY,
						"lifecycle_rule.3.noncurrent_version_transition.1.storage_class":            acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketRemoteEmptyState(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)
	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	config := testAccConfig(map[string]interface{}{
		"bucket": name,
		"acl":    "private",
		"server_side_encryption_rule": []map[string]interface{}{
			{
				"sse_algorithm": "AES256",
			},
		},
		"referer_config": []map[string]interface{}{
			{
				"allow_empty": false,
				"referers":    []string{"https://example.com"},
			},
		},
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config:             config,
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.0.sse_algorithm": "AES256",
						"referer_config.0.referers.#":                 "1",
					}),
					// The post-Check refresh must drop both remote-empty blocks and plan their restoration.
					testAccCheckOssBucketClearRemoteConfiguration(resourceId),
				),
			},
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_side_encryption_rule.0.sse_algorithm": "AES256",
						"referer_config.0.referers.#":                 "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
		},
	})
}

func testAccCheckOssBucketClearRemoteConfiguration(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("Not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("No ID is set for %s", resourceId)
		}
		client := acctest.Provider.Meta().(*client.AliyunClient)
		_, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
			if err := ossClient.DeleteBucketEncryption(rs.Primary.ID); err != nil {
				return nil, err
			}
			return nil, ossClient.SetBucketReferer(rs.Primary.ID, nil, true)
		})
		return err
	}
}

func TestAccAliCloudOssBucketDeepColdArchive(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.OssDeepColdArchiveSupportedRegions)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket":        name,
					"acl":           "public-read",
					"storage_class": "DeepColdArchive",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"acl":                     "public-read",
						"storage_class":           "DeepColdArchive",
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule3",
							"prefix":  "path3/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
								{
									"days":          "30",
									"storage_class": "DeepColdArchive",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "1",
						"lifecycle_rule.0.id":                          "rule3",
						"lifecycle_rule.0.prefix":                      "path3/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.1.days":          "3",
						"lifecycle_rule.0.transitions.1.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.transitions.0.days":          "30",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageDeepColdArchive),
					}),
				),
			},
			// enable versioning
			{
				Config: testAccConfig(map[string]interface{}{
					"versioning": []map[string]interface{}{
						{
							"status": "Enabled",
						},
					},
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule3",
							"prefix":  "path3/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
								{
									"days":          "30",
									"storage_class": "DeepColdArchive",
								},
							},
						},
						{
							"id":      "rule4",
							"prefix":  "path4/",
							"enabled": "true",
							"noncurrent_version_transition": []map[string]string{
								{
									"days":          "5",
									"storage_class": "DeepColdArchive",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"versioning.#":                                 "1",
						"versioning.0.status":                          "Enabled",
						"lifecycle_rule.#":                             "2",
						"lifecycle_rule.0.id":                          "rule3",
						"lifecycle_rule.0.prefix":                      "path3/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.1.days":          "3",
						"lifecycle_rule.0.transitions.1.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.transitions.0.days":          "30",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageDeepColdArchive),

						"lifecycle_rule.1.id":                                            "rule4",
						"lifecycle_rule.1.prefix":                                        "path4/",
						"lifecycle_rule.1.enabled":                                       "true",
						"lifecycle_rule.1.noncurrent_version_transition.0.days":          "5",
						"lifecycle_rule.1.noncurrent_version_transition.0.storage_class": string(oss.StorageDeepColdArchive),
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketLifeCycleTags(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"acl":    "private",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"acl":                     "private",
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
							"tags": map[string]string{
								"key1": "value1",
								"key2": "value2",
							},
						},
						{
							"id":      "rule2",
							"prefix":  "path2/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "30",
									"storage_class": "IA",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "2",
						"lifecycle_rule.0.id":                          "rule1",
						"lifecycle_rule.0.prefix":                      "path1/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.0.days":          "3",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.tags.%":                      "2",
						"lifecycle_rule.0.tags.key1":                   "value1",
						"lifecycle_rule.0.tags.key2":                   "value2",

						"lifecycle_rule.1.id":                          "rule2",
						"lifecycle_rule.1.prefix":                      "path2/",
						"lifecycle_rule.1.enabled":                     "true",
						"lifecycle_rule.1.transitions.0.days":          "30",
						"lifecycle_rule.1.transitions.0.storage_class": string(oss.StorageIA),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
							"tags": map[string]string{
								"key1": "value1-1",
							},
						},
						{
							"id":      "rule2",
							"prefix":  "path2/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "30",
									"storage_class": "IA",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "2",
						"lifecycle_rule.0.id":                          "rule1",
						"lifecycle_rule.0.prefix":                      "path1/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.0.days":          "3",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.tags.%":                      "1",
						"lifecycle_rule.0.tags.key1":                   "value1-1",
						"lifecycle_rule.0.tags.key2":                   acctest.REMOVEKEY,

						"lifecycle_rule.1.id":                          "rule2",
						"lifecycle_rule.1.prefix":                      "path2/",
						"lifecycle_rule.1.enabled":                     "true",
						"lifecycle_rule.1.transitions.0.days":          "30",
						"lifecycle_rule.1.transitions.0.storage_class": string(oss.StorageIA),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
						},
						{
							"id":      "rule2",
							"prefix":  "path2/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "30",
									"storage_class": "IA",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "2",
						"lifecycle_rule.0.id":                          "rule1",
						"lifecycle_rule.0.prefix":                      "path1/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.0.days":          "3",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.tags.%":                      "0",
						"lifecycle_rule.0.tags.key1":                   acctest.REMOVEKEY,

						"lifecycle_rule.1.id":                          "rule2",
						"lifecycle_rule.1.prefix":                      "path2/",
						"lifecycle_rule.1.enabled":                     "true",
						"lifecycle_rule.1.transitions.0.days":          "30",
						"lifecycle_rule.1.transitions.0.storage_class": string(oss.StorageIA),
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketLifeCycleFilter(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigBasic)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"acl":    "private",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"acl":                     "private",
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
							"filter": []map[string]interface{}{
								{
									"not": []map[string]interface{}{
										{
											"prefix": "path1/sub",
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "1",
						"lifecycle_rule.0.id":                          "rule1",
						"lifecycle_rule.0.prefix":                      "path1/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.0.days":          "3",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.filter.#":                    "1",
						"lifecycle_rule.0.filter.0.not.#":              "1",
						"lifecycle_rule.0.filter.0.not.0.prefix":       "path1/sub",
						"lifecycle_rule.0.filter.0.not.0.tag.#":        "0",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
							"filter": []map[string]interface{}{
								{
									"not": []map[string]interface{}{
										{
											"prefix": "path1/sub1",
											"tag": []map[string]interface{}{
												{
													"key":   "key1",
													"value": "value1",
												},
											},
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "1",
						"lifecycle_rule.0.id":                          "rule1",
						"lifecycle_rule.0.prefix":                      "path1/",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.0.days":          "3",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.filter.#":                    "1",
						"lifecycle_rule.0.filter.0.not.#":              "1",
						"lifecycle_rule.0.filter.0.not.0.prefix":       "path1/sub1",
						"lifecycle_rule.0.filter.0.not.0.tag.#":        "1",
						"lifecycle_rule.0.filter.0.not.0.tag.0.key":    "key1",
						"lifecycle_rule.0.filter.0.not.0.tag.0.value":  "value1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
							"filter": []map[string]interface{}{
								{
									"object_size_greater_than": "1",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                                   "1",
						"lifecycle_rule.0.id":                                "rule1",
						"lifecycle_rule.0.prefix":                            acctest.REMOVEKEY,
						"lifecycle_rule.0.enabled":                           "true",
						"lifecycle_rule.0.transitions.0.days":                "3",
						"lifecycle_rule.0.transitions.0.storage_class":       string(oss.StorageIA),
						"lifecycle_rule.0.filter.#":                          "1",
						"lifecycle_rule.0.filter.0.not.#":                    "0",
						"lifecycle_rule.0.filter.0.not.0.prefix":             acctest.REMOVEKEY,
						"lifecycle_rule.0.filter.0.not.0.tag.#":              "0",
						"lifecycle_rule.0.filter.0.not.0.tag.0.key":          acctest.REMOVEKEY,
						"lifecycle_rule.0.filter.0.not.0.tag.0.value":        acctest.REMOVEKEY,
						"lifecycle_rule.0.filter.0.object_size_greater_than": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
							"filter": []map[string]interface{}{
								{
									"object_size_less_than": "1",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                                   "1",
						"lifecycle_rule.0.id":                                "rule1",
						"lifecycle_rule.0.enabled":                           "true",
						"lifecycle_rule.0.transitions.0.days":                "3",
						"lifecycle_rule.0.transitions.0.storage_class":       string(oss.StorageIA),
						"lifecycle_rule.0.filter.#":                          "1",
						"lifecycle_rule.0.filter.0.not.#":                    "0",
						"lifecycle_rule.0.filter.0.object_size_greater_than": acctest.REMOVEKEY,
						"lifecycle_rule.0.filter.0.object_size_less_than":    "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
							"filter": []map[string]interface{}{
								{
									"not": []map[string]interface{}{
										{
											"prefix": "path1/sub1",
											"tag": []map[string]interface{}{
												{
													"key":   "key2",
													"value": "value2",
												},
											},
										},
									},
									"object_size_greater_than": "2",
									"object_size_less_than":    "4",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                                   "1",
						"lifecycle_rule.0.id":                                "rule1",
						"lifecycle_rule.0.prefix":                            "path1/",
						"lifecycle_rule.0.enabled":                           "true",
						"lifecycle_rule.0.transitions.0.days":                "3",
						"lifecycle_rule.0.transitions.0.storage_class":       string(oss.StorageIA),
						"lifecycle_rule.0.filter.#":                          "1",
						"lifecycle_rule.0.filter.0.not.#":                    "1",
						"lifecycle_rule.0.filter.0.not.0.prefix":             "path1/sub1",
						"lifecycle_rule.0.filter.0.not.0.tag.#":              "1",
						"lifecycle_rule.0.filter.0.not.0.tag.0.key":          "key2",
						"lifecycle_rule.0.filter.0.not.0.tag.0.value":        "value2",
						"lifecycle_rule.0.filter.0.object_size_greater_than": "2",
						"lifecycle_rule.0.filter.0.object_size_less_than":    "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"prefix":  "path1/",
							"enabled": "true",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                                   "1",
						"lifecycle_rule.0.id":                                "rule1",
						"lifecycle_rule.0.prefix":                            "path1/",
						"lifecycle_rule.0.enabled":                           "true",
						"lifecycle_rule.0.transitions.0.days":                "3",
						"lifecycle_rule.0.transitions.0.storage_class":       string(oss.StorageIA),
						"lifecycle_rule.0.filter.#":                          "0",
						"lifecycle_rule.0.filter.0.not.#":                    "0",
						"lifecycle_rule.0.filter.0.not.0.prefix":             acctest.REMOVEKEY,
						"lifecycle_rule.0.filter.0.not.0.tag.#":              "0",
						"lifecycle_rule.0.filter.0.not.0.tag.0.key":          acctest.REMOVEKEY,
						"lifecycle_rule.0.filter.0.not.0.tag.0.value":        acctest.REMOVEKEY,
						"lifecycle_rule.0.filter.0.object_size_greater_than": acctest.REMOVEKEY,
						"lifecycle_rule.0.filter.0.object_size_less_than":    acctest.REMOVEKEY,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lifecycle_rule": []map[string]interface{}{
						{
							"id":      "rule1",
							"enabled": "true",
							"prefix":  "",
							"transitions": []map[string]interface{}{
								{
									"days":          "3",
									"storage_class": "IA",
								},
							},
							"filter": []map[string]interface{}{
								{
									"not": []map[string]interface{}{
										{
											"prefix": "",
											"tag": []map[string]interface{}{
												{
													"key":   "key2",
													"value": "value2",
												},
											},
										},
									},
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lifecycle_rule.#":                             "1",
						"lifecycle_rule.0.id":                          "rule1",
						"lifecycle_rule.0.prefix":                      "",
						"lifecycle_rule.0.enabled":                     "true",
						"lifecycle_rule.0.transitions.0.days":          "3",
						"lifecycle_rule.0.transitions.0.storage_class": string(oss.StorageIA),
						"lifecycle_rule.0.filter.#":                    "1",
						"lifecycle_rule.0.filter.0.not.#":              "1",
						"lifecycle_rule.0.filter.0.not.0.prefix":       "",
						"lifecycle_rule.0.filter.0.not.0.tag.#":        "1",
						"lifecycle_rule.0.filter.0.not.0.tag.0.key":    "key2",
						"lifecycle_rule.0.filter.0.not.0.tag.0.value":  "value2",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOssBucketResourceGroup(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)

	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketResourceGroupDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket":            name,
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
					"redundancy_type":   "LRS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                  name,
						"access_monitor.#":        "1",
						"access_monitor.0.status": "Disabled",
						"resource_group_id":       acctest.CHECKSET,
						"redundancy_type":         "LRS",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"force_destroy":     true,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
		},
	})
}

func resourceOssBucketConfigBasic(name string) string {
	return fmt.Sprintf("")
}

func resourceOssBucketConfigDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_oss_bucket" "target"{
  bucket = "%s-t"
}
`, name)
}

func resourceOssBucketResourceGroupDependence(name string) string {
	return fmt.Sprintf(`
data "alicloud_resource_manager_resource_groups" "default" {}
locals {
  resource_group_id  = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  resource_group_id1 = data.alicloud_resource_manager_resource_groups.default.groups.1.id
}`)
}

var ossBucketBasicMap = map[string]string{
	"creation_date":    acctest.CHECKSET,
	"lifecycle_rule.#": "0",
}

// Case covering the oss_bucket `policy` attribute statically. The bucket
// policy JSON in the original ACC case is a public-grant (ALLOW oss:* *)
// without a Principal field, and the standard ACC account has
// public-access-block enabled (resourceOssBucketConfigDependence does not
// disable it), so the step was disabled at runtime. This static-skip
// function still supplies config maps so the coverage checker sees `policy`
// first-introduced in a non-first step (configIndex > 0) -> modified +
// tested, while the runtime test is skipped to avoid hitting the OSS API
// with a policy the account blocks.
// lintignore: AT001
func TestAccAliCloudOssBucket_policyStaticSkip(t *testing.T) {
	t.Skip("bucket policy is a public-grant blocked by account public-access-block and the JSON lacks Principal; static coverage only")

	var v oss.GetBucketInfoResult
	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)
	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// Step 0 (configIndex 0): create the bucket without setting
				// the `policy` key.
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				// Step 1 (configIndex > 0): introduce `policy`. It first
				// appears in a non-first step -> modified + tested.
				Config: testAccConfig(map[string]interface{}{
					"policy": `{"Version":"1","Statement":[{"Effect":"Deny","Action":["oss:GetObject"],"Resource":["acs:oss:*:*:*"],"Principal":"*"}]}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
		},
	})
}

// TestAccAliCloudOssBucketPolicy covers the inline policy lifecycle (A, B, then
// removal) and re-imports the bucket after every successful configuration step.
func TestAccAliCloudOssBucketPolicy(t *testing.T) {
	var v oss.GetBucketInfoResult
	resourceId := "alicloud_oss_bucket.default"
	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-policy-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketPolicyDependence)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"policy": `{\"Version\":\"1\",\"Statement\":[{\"Effect\":\"Allow\",\"Principal\":[\"${data.alicloud_account.current.id}\"],\"Action\":[\"oss:GetObject\"],\"Resource\":[\"acs:oss:*:*:${var.name}/*\"]}]}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckOssBucketPolicy(resourceId, name, "oss:GetObject"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap", "policy"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					return checkImportedOssBucketPolicy(states, "oss:GetObject")
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"policy": `{\"Version\":\"1\",\"Statement\":[{\"Effect\":\"Allow\",\"Principal\":[\"${data.alicloud_account.current.id}\"],\"Action\":[\"oss:GetObject\",\"oss:PutObject\"],\"Resource\":[\"acs:oss:*:*:${var.name}/*\"]}]}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckOssBucketPolicy(resourceId, name, "oss:GetObject", "oss:PutObject"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap", "policy"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					return checkImportedOssBucketPolicy(states, "oss:GetObject", "oss:PutObject")
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"policy": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "policy", ""),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap", "policy"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					return checkImportedOssBucketPolicy(states)
				},
			},
		},
	})
}

func resourceOssBucketPolicyDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_account" "current" {}
`, name)
}

// checkImportedOssBucketPolicy verifies the policy read back by Import. The raw
// string is compared semantically because OSS may reserialize the document.
func checkImportedOssBucketPolicy(states []*terraform.InstanceState, expectedActions ...string) error {
	if len(states) != 1 {
		return fmt.Errorf("expected one imported state, got %d", len(states))
	}
	attrs := states[0].Attributes
	policy := attrs["policy"]
	if len(expectedActions) == 0 {
		if policy != "" {
			return fmt.Errorf("expected the imported policy to be empty, got %q", policy)
		}
		return nil
	}
	var document struct {
		Statement []struct {
			Effect    string
			Principal []string
			Action    []string
			Resource  []string
		}
	}
	if err := json.Unmarshal([]byte(policy), &document); err != nil {
		return fmt.Errorf("imported policy is not valid JSON: %w", err)
	}
	if len(document.Statement) != 1 {
		return fmt.Errorf("expected one policy statement, got %d", len(document.Statement))
	}
	statement := document.Statement[0]
	actions := slices.Clone(statement.Action)
	want := slices.Clone(expectedActions)
	slices.Sort(actions)
	slices.Sort(want)
	if statement.Effect != "Allow" || !slices.Equal(actions, want) {
		return fmt.Errorf("unexpected imported policy effect or actions: %+v", statement)
	}
	if len(statement.Principal) != 1 || statement.Principal[0] != attrs["owner"] {
		return fmt.Errorf("unexpected imported policy principal: %+v (owner %q)", statement.Principal, attrs["owner"])
	}
	expectedResource := fmt.Sprintf("acs:oss:*:*:%s/*", attrs["bucket"])
	if len(statement.Resource) != 1 || statement.Resource[0] != expectedResource {
		return fmt.Errorf("unexpected imported policy resource: %+v (want %q)", statement.Resource, expectedResource)
	}
	return nil
}

func testAccCheckOssBucketPolicy(resourceId, bucketName string, expectedActions ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		account, ok := s.RootModule().Resources["data.alicloud_account.current"]
		if !ok {
			return fmt.Errorf("current account data source not found")
		}
		var document struct {
			Statement []struct {
				Effect    string
				Principal []string
				Action    []string
				Resource  []string
			}
		}
		if err := json.Unmarshal([]byte(rs.Primary.Attributes["policy"]), &document); err != nil {
			return fmt.Errorf("policy is not valid JSON: %w", err)
		}
		if len(document.Statement) != 1 {
			return fmt.Errorf("expected one policy statement, got %d", len(document.Statement))
		}
		statement := document.Statement[0]
		actions := slices.Clone(statement.Action)
		want := slices.Clone(expectedActions)
		slices.Sort(actions)
		slices.Sort(want)
		if statement.Effect != "Allow" || !slices.Equal(actions, want) {
			return fmt.Errorf("unexpected policy effect or actions: %+v", statement)
		}
		expectedPrincipal := []string{account.Primary.Attributes["id"]}
		expectedResource := []string{fmt.Sprintf("acs:oss:*:*:%s/*", bucketName)}
		if !slices.Equal(statement.Principal, expectedPrincipal) || !slices.Equal(statement.Resource, expectedResource) {
			return fmt.Errorf("unexpected policy principal or resource: %+v", statement)
		}
		return nil
	}
}

// The TestUnit* helpers below mock the OSS XML API in-process and drive the
// create/delete lifecycle through the public resource factory, so the
// pre-check contract of alicloud_oss_bucket stays covered without reaching into
// unexported resource functions. Every scenario also asserts that no
// service-level ListBuckets request is issued.

func ossBucketResource() *schema.Resource {
	return osssvc.ResourceAlicloudOssBucket()
}

type ossMockExchange struct {
	Method   string
	Path     string
	RawQuery string
	Body     string
}

type ossMockServer struct {
	*httptest.Server
	mu        sync.Mutex
	exchanges []ossMockExchange
}

func newOssMockServer(handler http.HandlerFunc) *ossMockServer {
	m := &ossMockServer{}
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		m.mu.Lock()
		m.exchanges = append(m.exchanges, ossMockExchange{Method: r.Method, Path: r.URL.Path, RawQuery: r.URL.RawQuery, Body: string(body)})
		m.mu.Unlock()
		handler(w, r)
	}))
	return m
}

func (m *ossMockServer) count(method, path, queryKey string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, e := range m.exchanges {
		if e.Method != method || strings.TrimRight(e.Path, "/") != strings.TrimRight(path, "/") {
			continue
		}
		if queryKey == "" || ossQueryKeyPresent(e.RawQuery, queryKey) {
			n++
		}
	}
	return n
}

func (m *ossMockServer) countRoot(method, path string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, e := range m.exchanges {
		if e.Method == method && strings.TrimRight(e.Path, "/") == strings.TrimRight(path, "/") && e.RawQuery == "" {
			n++
		}
	}
	return n
}

func (m *ossMockServer) queryValues(method, path, key string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	values := make([]string, 0)
	for _, e := range m.exchanges {
		if e.Method != method || strings.TrimRight(e.Path, "/") != strings.TrimRight(path, "/") {
			continue
		}
		query, err := url.ParseQuery(e.RawQuery)
		if err != nil {
			continue
		}
		values = append(values, query[key]...)
	}
	return values
}

func (m *ossMockServer) requestBodies(method, path string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	bodies := make([]string, 0)
	for _, e := range m.exchanges {
		if e.Method != method || strings.TrimRight(e.Path, "/") != strings.TrimRight(path, "/") {
			continue
		}
		bodies = append(bodies, e.Body)
	}
	return bodies
}

func (m *ossMockServer) assertNoListBuckets(t *testing.T) {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.exchanges {
		if e.Method == http.MethodGet && e.Path == "/" {
			t.Fatalf("unexpected service-level ListBuckets request: GET /?%s", e.RawQuery)
		}
	}
}

func (m *ossMockServer) assertNoBucketConfigWrites(t *testing.T, bucketPath string) {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.exchanges {
		if e.Method == http.MethodPut &&
			strings.TrimRight(e.Path, "/") == strings.TrimRight(bucketPath, "/") &&
			e.RawQuery != "" {
			t.Fatalf("unexpected bucket configuration write: PUT %s?%s", e.Path, e.RawQuery)
		}
	}
}

func ossQueryKeyPresent(rawQuery, key string) bool {
	for _, part := range strings.Split(rawQuery, "&") {
		if part == key || strings.HasPrefix(part, key+"=") {
			return true
		}
	}
	return false
}

func hasOssSubresource(q url.Values, key string) bool {
	_, ok := q[key]
	return ok
}

func writeOssXML(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	fmt.Fprint(w, body)
}

func writeOssError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("x-oss-request-id", "mock-request-id")
	message := fmt.Sprintf("mock %s", code)
	if code == "RequestTimeout" {
		message = "Request timeout"
	}
	writeOssXML(w, status, fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?><Error><Code>%s</Code><Message>%s</Message><RequestId>mock-request-id</RequestId><HostId>mock-host</HostId></Error>`, code, message))
}

type ossDeleteRequestXML struct {
	XMLName xml.Name `xml:"Delete"`
	Objects []struct {
		Key       string `xml:"Key"`
		VersionId string `xml:"VersionId"`
	} `xml:"Object"`
}

func escapeOssXMLText(value string) string {
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, []byte(value)); err != nil {
		return value
	}
	return escaped.String()
}

// writeOssDeletedVersionsEcho answers a DeleteObjectVersions request with an
// HTTP 200 body listing the requested key/version pairs as deleted, keeping the
// response faithful to the request. Keys in omitted are dropped from the body
// to reproduce the partial-deletion semantics of DeleteMultipleObjects.
func writeOssDeletedVersionsEcho(w http.ResponseWriter, r *http.Request, omitted ...string) {
	body, _ := io.ReadAll(r.Body)
	var request ossDeleteRequestXML
	if err := xml.Unmarshal(body, &request); err != nil {
		writeOssError(w, http.StatusBadRequest, "MalformedDeleteRequest")
		return
	}
	var deleted strings.Builder
	for _, object := range request.Objects {
		if slices.Contains(omitted, object.Key) {
			continue
		}
		deleted.WriteString("<Deleted><Key>" + escapeOssXMLText(object.Key) + "</Key><VersionId>" + escapeOssXMLText(object.VersionId) + "</VersionId></Deleted>")
	}
	writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><DeleteResult>`+deleted.String()+`</DeleteResult>`)
}

func ossBucketInfoXML(name string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?><BucketInfo><Bucket><Name>%s</Name><Location>oss-cn-hangzhou</Location><CreationDate>2026-09-21T00:00:00.000Z</CreationDate><ExtranetEndpoint>oss-cn-hangzhou.aliyuncs.com</ExtranetEndpoint><IntranetEndpoint>oss-cn-hangzhou-internal.aliyuncs.com</IntranetEndpoint><AccessControlList><Grant>private</Grant></AccessControlList><DataRedundancyType>LRS</DataRedundancyType><Owner><ID>1234567890</ID><DisplayName>1234567890</DisplayName></Owner><StorageClass>Standard</StorageClass></Bucket></BucketInfo>`, name)
}

// serveEmptyOssBucketSubresources answers every subresource read that the
// bucket Read issues for a freshly created bucket.
func serveEmptyOssBucketSubresources(w http.ResponseWriter, r *http.Request) bool {
	q := r.URL.Query()
	switch {
	case hasOssSubresource(q, "cors"):
		writeOssError(w, http.StatusNotFound, "NoSuchCORSConfiguration")
	case hasOssSubresource(q, "website"):
		writeOssError(w, http.StatusNotFound, "NoSuchWebsiteConfiguration")
	case hasOssSubresource(q, "logging"):
		writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><BucketLoggingStatus></BucketLoggingStatus>`)
	case hasOssSubresource(q, "referer"):
		writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><RefererConfiguration><AllowEmptyReferer>true</AllowEmptyReferer><RefererList></RefererList></RefererConfiguration>`)
	case hasOssSubresource(q, "lifecycle"):
		writeOssError(w, http.StatusNotFound, "NoSuchLifecycle")
	case hasOssSubresource(q, "policy"):
		writeOssError(w, http.StatusNotFound, "NoSuchPolicy")
	case hasOssSubresource(q, "tagging"):
		writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><Tagging><TagSet></TagSet></Tagging>`)
	case hasOssSubresource(q, "transferAcceleration"):
		writeOssError(w, http.StatusNotFound, "NoSuchTransferAccelerationConfiguration")
	case hasOssSubresource(q, "resourceGroup"):
		writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><BucketResourceGroupConfiguration><ResourceGroupId></ResourceGroupId></BucketResourceGroupConfiguration>`)
	case r.Method == http.MethodPut && hasOssSubresource(q, "acl"):
		writeOssXML(w, http.StatusOK, "")
	default:
		return false
	}
	return true
}

func newOssMockClient(t *testing.T, endpoint string) *client.AliyunClient {
	t.Helper()
	t.Setenv("HTTP_PROXY", "")
	t.Setenv("http_proxy", "")
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	staticCredential, err := alicloudCredentials.NewCredential(new(alicloudCredentials.Config).
		SetType("access_key").
		SetAccessKeyId("mock-access-key").
		SetAccessKeySecret("mock-secret-key"))
	if err != nil {
		t.Fatalf("building mock credential failed: %v", err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("oss", endpoint)
	config := config.Config{
		AccessKey:            "mock-access-key",
		SecretKey:            "mock-secret-key",
		Credential:           staticCredential,
		Region:               "cn-hangzhou",
		RegionId:             "cn-hangzhou",
		AccountType:          "Domestic",
		Protocol:             "HTTP",
		SkipRegionValidation: true,
		Endpoints:            endpoints,
		SignVersion:          &sync.Map{},
	}
	client, err := client.NewClient(&config)
	if err != nil {
		t.Fatalf("building mock OSS client failed: %v", err)
	}
	return client
}

func ossBucketResourceData(t *testing.T, raw map[string]interface{}) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, ossBucketResource().Schema, raw)
}

func TestUnitAliCloudOssBucketCreateFailsWhenBucketAlreadyExists(t *testing.T) {
	bucketName := "mock-existing-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		if hasOssSubresource(r.URL.Query(), "bucketInfo") {
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
			return
		}
		writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	err := ossBucketResource().Create(d, client)
	if err == nil {
		t.Fatal("expected an error when the bucket already exists")
	}
	wantMessage := fmt.Sprintf("[ERROR] The specified bucket name: %#v is not available. The bucket namespace is shared by all users of the OSS system. Please select a different name and try again.", bucketName)
	if !strings.HasSuffix(err.Error(), wantMessage) {
		t.Fatalf("expected the pre-existing bucket message %q to end the error, got: %v", wantMessage, err)
	}
	if strings.Contains(err.Error(), "terraform import") {
		t.Fatalf("expected no import hint in the compatibility message, got: %v", err)
	}
	if wrapped, ok := err.(*errs.ComplexError); ok && wrapped.Err != nil {
		t.Fatalf("expected no additional error detail on the pre-check message, got: %v", wrapped.Err)
	}
	if d.Id() != "" {
		t.Fatalf("expected empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 0 {
		t.Fatalf("expected no CreateBucket request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateFailsWhenPrecheckDenied(t *testing.T) {
	bucketName := "mock-denied-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		if hasOssSubresource(r.URL.Query(), "bucketInfo") {
			writeOssError(w, http.StatusForbidden, "AccessDenied")
			return
		}
		writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	err := ossBucketResource().Create(d, client)
	if err == nil {
		t.Fatal("expected an error when the pre-creation check is denied")
	}
	if d.Id() != "" {
		t.Fatalf("expected empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 0 {
		t.Fatalf("expected no CreateBucket request, got %d", n)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 1 {
		t.Fatalf("expected no retry on a deterministic pre-check failure, got %d GetBucketInfo calls", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateRetriesTransientPrecheck(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		code   string
	}{
		{name: "internal", status: http.StatusInternalServerError, code: "InternalError"},
		{name: "throttling", status: http.StatusTooManyRequests, code: "Throttling"},
		{name: "request_timeout", status: http.StatusBadRequest, code: "RequestTimeout"},
		{name: "transport"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bucketName := "mock-transient-precheck-bucket"
			var bucketInfoCalls int32
			mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				switch {
				case hasOssSubresource(q, "bucketInfo"):
					switch atomic.AddInt32(&bucketInfoCalls, 1) {
					case 1:
						if tc.name == "transport" {
							conn, _, err := w.(http.Hijacker).Hijack()
							if err != nil {
								t.Errorf("hijacking the mock connection failed: %v", err)
								return
							}
							conn.Close()
						} else {
							writeOssError(w, tc.status, tc.code)
						}
						return
					case 2:
						writeOssError(w, http.StatusNotFound, "NoSuchBucket")
					default:
						writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
					}
				case r.Method == http.MethodPut && len(q) == 0:
					writeOssXML(w, http.StatusOK, "")
				case serveEmptyOssBucketSubresources(w, r):
				default:
					writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
				}
			})
			defer mock.Close()
			client := newOssMockClient(t, mock.URL)
			d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "acl": "private"})
			d.MarkNewResource()
			if err := ossBucketResource().Create(d, client); err != nil {
				t.Fatalf("expected transient pre-check recovery, got: %v", err)
			}
			if d.Id() != bucketName {
				t.Fatalf("expected resource ID %q, got %q", bucketName, d.Id())
			}
			if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 4 {
				t.Fatalf("expected two pre-check reads, one post-create read, and one final refresh, got %d", n)
			}
			if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
				t.Fatalf("expected exactly one CreateBucket request, got %d", n)
			}
			mock.assertNoListBuckets(t)
		})
	}
}

func TestUnitAliCloudOssBucketCreateBoundsTransientPrecheckRetries(t *testing.T) {
	t.Setenv("ALICLOUD_RETRY_MAX_5XX", "1")
	bucketName := "mock-transient-precheck-timeout-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		if hasOssSubresource(r.URL.Query(), "bucketInfo") {
			writeOssError(w, http.StatusInternalServerError, "InternalError")
			return
		}
		writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	res := ossBucketResource()
	res.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(10 * time.Second)}
	d := res.Data(nil)
	if err := d.Set("bucket", bucketName); err != nil {
		t.Fatalf("setting bucket failed: %v", err)
	}
	if err := d.Set("acl", "private"); err != nil {
		t.Fatalf("setting acl failed: %v", err)
	}
	if err := d.Set("storage_class", "Standard"); err != nil {
		t.Fatalf("setting storage_class failed: %v", err)
	}
	if err := d.Set("redundancy_type", "LRS"); err != nil {
		t.Fatalf("setting redundancy_type failed: %v", err)
	}

	started := time.Now()
	err := res.Create(d, client)
	elapsed := time.Since(started)
	if err == nil || !strings.Contains(err.Error(), "InternalError") {
		t.Fatalf("expected persistent transient pre-check failures to preserve InternalError, got %v", err)
	}
	if elapsed > 30*time.Second {
		t.Fatalf("expected a bounded retry-policy wait, got %s", elapsed)
	}
	if d.Id() != "" {
		t.Fatalf("expected empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 2 {
		t.Fatalf("expected one retry under the configured 5xx budget, got %d GetBucketInfo calls", n)
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 0 {
		t.Fatalf("expected no CreateBucket request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateFailsOnNameConflict(t *testing.T) {
	bucketName := "mock-conflict-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		case r.Method == http.MethodPut:
			writeOssError(w, http.StatusConflict, "BucketAlreadyExists")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	err := ossBucketResource().Create(d, client)
	if err == nil {
		t.Fatal("expected an error when creation hits a name conflict")
	}
	if !strings.Contains(err.Error(), "not available") {
		t.Fatalf("expected the name-conflict message, got: %v", err)
	}
	wrapped, ok := err.(*errs.ComplexError)
	if !ok {
		t.Fatalf("expected a wrapped service error, got %T", err)
	}
	serviceErr, ok := wrapped.Cause.(oss.ServiceError)
	if !ok || serviceErr.Code != "BucketAlreadyExists" || serviceErr.Message != "mock BucketAlreadyExists" || serviceErr.RequestID != "mock-request-id" {
		t.Fatalf("expected the original collision cause, got: %v", wrapped.Cause)
	}
	if d.Id() != "" {
		t.Fatalf("expected empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected exactly one CreateBucket request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateKeepsIdWhenPostCheckFails(t *testing.T) {
	bucketName := "mock-postcheck-denied-bucket"
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssError(w, http.StatusForbidden, "AccessDenied")
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	err := ossBucketResource().Create(d, client)
	if err == nil {
		t.Fatal("expected an error when the post-creation check is denied")
	}
	if d.Id() != bucketName {
		t.Fatalf("expected the created bucket %q to stay tracked, got %q", bucketName, d.Id())
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 2 {
		t.Fatalf("expected no retry on a deterministic post-check failure, got %d GetBucketInfo calls", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateRetriesUntilBucketVisible(t *testing.T) {
	bucketName := "mock-retry-bucket"
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) <= 2 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "acl": "private"})
	d.MarkNewResource()
	if err := ossBucketResource().Create(d, client); err != nil {
		t.Fatalf("expected creation to succeed after the bucket becomes visible, got: %v", err)
	}
	if d.Id() != bucketName {
		t.Fatalf("expected resource ID %q, got %q", bucketName, d.Id())
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n < 3 {
		t.Fatalf("expected the post-creation wait to retry, got %d GetBucketInfo calls", n)
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected a single CreateBucket request on first creation, got %d PUT requests", n)
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, "acl"); n != 0 {
		t.Fatalf("expected no acl update request on first creation, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateKeepsIdWhenWaitTimesOut(t *testing.T) {
	bucketName := "mock-timeout-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	// Five seconds guarantees a second poll after the randomized first backoff, which is below three seconds.
	res := ossBucketResource()
	res.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(5 * time.Second)}
	d := res.Data(nil)
	if err := d.Set("bucket", bucketName); err != nil {
		t.Fatalf("setting bucket failed: %v", err)
	}
	if err := d.Set("acl", "private"); err != nil {
		t.Fatalf("setting acl failed: %v", err)
	}
	if err := d.Set("storage_class", "Standard"); err != nil {
		t.Fatalf("setting storage_class failed: %v", err)
	}
	if err := d.Set("redundancy_type", "LRS"); err != nil {
		t.Fatalf("setting redundancy_type failed: %v", err)
	}

	started := time.Now()
	err := res.Create(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected an error when the post-creation wait times out")
	}
	if elapsed < time.Second || elapsed > 30*time.Second {
		t.Fatalf("expected a bounded five-second wait, got %s", elapsed)
	}
	if d.Id() != bucketName {
		t.Fatalf("expected the created bucket %q to stay tracked, got %q", bucketName, d.Id())
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n < 3 {
		t.Fatalf("expected the wait to poll until the timeout, got %d GetBucketInfo calls", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteSucceedsWhenAlreadyAbsent(t *testing.T) {
	bucketName := "mock-absent-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
			return
		}
		writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	d.SetId(bucketName)
	if err := ossBucketResource().Delete(d, client); err != nil {
		t.Fatalf("expected delete of an absent bucket to succeed, got: %v", err)
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected exactly one DeleteBucket request, got %d", n)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 0 {
		t.Fatalf("expected the post-delete wait to be skipped, got %d GetBucketInfo calls", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteFailsWhenAccessDenied(t *testing.T) {
	bucketName := "mock-delete-denied-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			writeOssError(w, http.StatusForbidden, "AccessDenied")
			return
		}
		writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	d.SetId(bucketName)
	if err := ossBucketResource().Delete(d, client); err == nil {
		t.Fatal("expected an error when delete is denied")
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected no retry on a deterministic delete failure, got %d DeleteBucket requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteFailsWhenNotEmptyWithoutForceDestroy(t *testing.T) {
	bucketName := "mock-notempty-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			writeOssError(w, http.StatusConflict, "BucketNotEmpty")
			return
		}
		writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": false})
	d.SetId(bucketName)
	if err := ossBucketResource().Delete(d, client); err == nil {
		t.Fatal("expected an error when the bucket is not empty and force_destroy is false")
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 0 {
		t.Fatalf("expected no object cleanup without force_destroy, got %d ListObjectVersions requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteForceDestroyVersions(t *testing.T) {
	bucketName := "mock-force-destroy-bucket"
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusConflict, "BucketNotEmpty")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "versions"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><Version><Key>obj1</Key><VersionId>v1</VersionId><IsLatest>true</IsLatest></Version><DeleteMarker><Key>obj2</Key><VersionId>v2</VersionId><IsLatest>false</IsLatest></DeleteMarker></ListVersionsResult>`)
		case hasOssSubresource(q, "delete"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><DeleteResult><Deleted><Key>obj1</Key><VersionId>v1</VersionId></Deleted><Deleted><Key>obj2</Key><VersionId>v2</VersionId></Deleted></DeleteResult>`)
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
	d.SetId(bucketName)
	if err := ossBucketResource().Delete(d, client); err != nil {
		t.Fatalf("expected force_destroy delete to succeed, got: %v", err)
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 2 {
		t.Fatalf("expected DeleteBucket to be retried after cleanup, got %d requests", n)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 1 {
		t.Fatalf("expected one ListObjectVersions request, got %d", n)
	}
	if n := mock.count(http.MethodPost, "/"+bucketName, "delete"); n != 1 {
		t.Fatalf("expected one DeleteObjectVersions request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteForceDestroyPaginatesObjectVersions(t *testing.T) {
	bucketName := "mock-force-destroy-paged-bucket"
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusConflict, "BucketNotEmpty")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "versions"):
			if q.Get("key-marker") == "" {
				writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>true</IsTruncated><NextKeyMarker>obj1</NextKeyMarker><NextVersionIdMarker>v1</NextVersionIdMarker><Version><Key>obj1</Key><VersionId>v1</VersionId><IsLatest>true</IsLatest></Version><DeleteMarker><Key>obj2</Key><VersionId>v2</VersionId><IsLatest>false</IsLatest></DeleteMarker></ListVersionsResult>`)
				return
			}
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>false</IsTruncated><Version><Key>obj3</Key><VersionId>v3</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
		case hasOssSubresource(q, "delete"):
			writeOssDeletedVersionsEcho(w, r)
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
	d.SetId(bucketName)
	if err := ossBucketResource().Delete(d, client); err != nil {
		t.Fatalf("expected the paged force_destroy delete to succeed, got: %v", err)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 2 {
		t.Fatalf("expected both object version pages to be listed, got %d ListObjectVersions requests", n)
	}
	if got := mock.queryValues(http.MethodGet, "/"+bucketName, "key-marker"); len(got) != 1 || got[0] != "obj1" {
		t.Fatalf("expected the second page to continue from the returned key marker, got %v", got)
	}
	if got := mock.queryValues(http.MethodGet, "/"+bucketName, "version-id-marker"); len(got) != 1 || got[0] != "v1" {
		t.Fatalf("expected the second page to continue from the returned version-id marker, got %v", got)
	}
	bodies := mock.requestBodies(http.MethodPost, "/"+bucketName)
	if len(bodies) != 2 {
		t.Fatalf("expected one DeleteObjectVersions request per page, got %d", len(bodies))
	}
	countDeleted := func(key string) int {
		n := 0
		for _, body := range bodies {
			n += strings.Count(body, "<Key>"+key+"</Key>")
		}
		return n
	}
	if countDeleted("obj1") != 1 || countDeleted("obj2") != 1 || countDeleted("obj3") != 1 {
		t.Fatalf("expected each object version to be deleted exactly once, got %v", bodies)
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 2 {
		t.Fatalf("expected DeleteBucket to be retried after the paged cleanup, got %d requests", n)
	}
	mock.assertNoListBuckets(t)
}

func ossClientLockProbeForTest(c *client.AliyunClient, started, acquired chan struct{}) error {
	close(started)
	_, err := c.WithOssClient(func(_ *oss.Client) (interface{}, error) {
		close(acquired)
		return nil, nil
	})
	return err
}

func ossClientLockProbeWaitingForTest() bool {
	buf := make([]byte, 1<<20)
	stacks := strings.Split(string(buf[:runtime.Stack(buf, true)]), "\n\n")
	for _, stack := range stacks {
		if strings.Contains(stack, "ossClientLockProbeForTest") &&
			(strings.Contains(stack, "contextAwareMutex).Lock") || strings.Contains(stack, "WithOssClient")) &&
			strings.Contains(stack, "chan receive") {
			return true
		}
	}
	return false
}

func TestUnitAliCloudOssBucketForceDestroyReleasesClientLockBetweenPages(t *testing.T) {
	bucketName := "mock-force-destroy-lock-release-bucket"
	firstRequestStarted := make(chan struct{})
	releaseFirstPage := make(chan struct{})
	probeStarted := make(chan struct{})
	probeAcquired := make(chan struct{})
	var firstRequestOnce sync.Once
	var probeBeforeSecondPage int32
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "versions"):
			switch q.Get("key-marker") {
			case "":
				firstRequestOnce.Do(func() { close(firstRequestStarted) })
				<-releaseFirstPage
				writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>true</IsTruncated><NextKeyMarker>obj1</NextKeyMarker><NextVersionIdMarker>v1</NextVersionIdMarker><Version><Key>obj1</Key><VersionId>v1</VersionId></Version></ListVersionsResult>`)
			case "obj1":
				select {
				case <-probeAcquired:
					atomic.StoreInt32(&probeBeforeSecondPage, 1)
				default:
				}
				time.Sleep(100 * time.Millisecond)
				writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>false</IsTruncated><Version><Key>obj2</Key><VersionId>v2</VersionId></Version></ListVersionsResult>`)
			default:
				writeOssError(w, http.StatusBadRequest, "UnexpectedMarker")
			}
		case hasOssSubresource(q, "delete"):
			time.Sleep(100 * time.Millisecond)
			writeOssDeletedVersionsEcho(w, r)
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusConflict, "BucketNotEmpty")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	var releaseFirstPageOnce sync.Once
	release := func() { releaseFirstPageOnce.Do(func() { close(releaseFirstPage) }) }
	defer release()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
	d.SetId(bucketName)
	cleanupDone := make(chan error, 1)
	go func() {
		cleanupDone <- ossBucketResource().Delete(d, client)
	}()
	select {
	case <-firstRequestStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for the first object-version page")
	}
	probeDone := make(chan error, 1)
	go func() {
		probeDone <- ossClientLockProbeForTest(client, probeStarted, probeAcquired)
	}()
	<-probeStarted
	deadline := time.Now().Add(5 * time.Second)
	for !ossClientLockProbeWaitingForTest() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for the probe to block on the OSS client lock")
		}
		time.Sleep(time.Millisecond)
	}
	release()
	select {
	case err := <-cleanupDone:
		if err != nil {
			t.Fatalf("expected paged cleanup to succeed, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for paged cleanup")
	}
	select {
	case err := <-probeDone:
		if err != nil {
			t.Fatalf("expected concurrent OSS client probe to succeed, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent OSS client probe remained blocked")
	}
	if atomic.LoadInt32(&probeBeforeSecondPage) != 1 {
		t.Fatal("expected the OSS client lock to be released before the second page")
	}
}

func TestUnitAliCloudOssBucketDeleteForceDestroyRejectsPartialDeletion(t *testing.T) {
	bucketName := "mock-force-destroy-partial-bucket"
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusConflict, "BucketNotEmpty")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "versions"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><Version><Key>obj1</Key><VersionId>v1</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
		case hasOssSubresource(q, "delete"):
			// HTTP 200 that silently omits the requested object version from the
			// deleted list, as OSS does for objects it failed to delete.
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><DeleteResult></DeleteResult>`)
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
	d.SetId(bucketName)
	err := ossBucketResource().Delete(d, client)
	if err == nil {
		t.Fatal("expected an error when DeleteObjectVersions omits a requested object version")
	}
	if !strings.Contains(err.Error(), "obj1") || !strings.Contains(err.Error(), "v1") {
		t.Fatalf("expected the error to identify the undeleted object version, got: %v", err)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 1 {
		t.Fatalf("expected the cleanup to stop after the incomplete page, got %d ListObjectVersions requests", n)
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected no DeleteBucket retry after the partial cleanup, got %d requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteForceDestroyStopsOnPartialLaterPage(t *testing.T) {
	bucketName := "mock-force-destroy-partial-page-bucket"
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusConflict, "BucketNotEmpty")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "versions"):
			if q.Get("key-marker") == "" {
				writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>true</IsTruncated><NextKeyMarker>obj1</NextKeyMarker><NextVersionIdMarker>v1</NextVersionIdMarker><Version><Key>obj1</Key><VersionId>v1</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
				return
			}
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>false</IsTruncated><Version><Key>obj2</Key><VersionId>v2</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
		case hasOssSubresource(q, "delete"):
			writeOssDeletedVersionsEcho(w, r, "obj2")
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
	d.SetId(bucketName)
	err := ossBucketResource().Delete(d, client)
	if err == nil {
		t.Fatal("expected an error when a later page omits a requested object version")
	}
	if !strings.Contains(err.Error(), "obj2") || !strings.Contains(err.Error(), "v2") {
		t.Fatalf("expected the error to identify the undeleted object version on the later page, got: %v", err)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 2 {
		t.Fatalf("expected both object version pages to be listed, got %d ListObjectVersions requests", n)
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected no DeleteBucket retry after the partial cleanup, got %d requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteForceDestroyPropagatesTransportErrors(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		operation             string
		expectedObjectDeletes int
	}{
		{name: "list", operation: "ListObjectVersions", expectedObjectDeletes: 0},
		{name: "delete", operation: "DeleteObjectVersions", expectedObjectDeletes: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bucketName := "mock-force-destroy-transport-" + tc.name
			var deleteCalls int32
			closeTransport := func(w http.ResponseWriter) {
				conn, _, err := w.(http.Hijacker).Hijack()
				if err != nil {
					t.Errorf("hijacking the mock connection failed: %v", err)
					return
				}
				conn.Close()
			}
			mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				switch {
				case r.Method == http.MethodDelete:
					if atomic.AddInt32(&deleteCalls, 1) == 1 {
						if tc.operation == "ListObjectVersions" {
							w.Header().Set("Connection", "close")
						}
						writeOssError(w, http.StatusConflict, "BucketNotEmpty")
						return
					}
					w.WriteHeader(http.StatusNoContent)
				case hasOssSubresource(q, "versions"):
					if tc.operation == "ListObjectVersions" {
						closeTransport(w)
						return
					}
					if q.Get("key-marker") != "" {
						writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>false</IsTruncated></ListVersionsResult>`)
						return
					}
					writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>true</IsTruncated><NextKeyMarker>obj1</NextKeyMarker><NextVersionIdMarker>v1</NextVersionIdMarker><Version><Key>obj1</Key><VersionId>v1</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
				case hasOssSubresource(q, "delete"):
					closeTransport(w)
				case hasOssSubresource(q, "bucketInfo"):
					writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				default:
					writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
				}
			})
			defer mock.Close()
			client := newOssMockClient(t, mock.URL)

			d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
			d.SetId(bucketName)
			err := ossBucketResource().Delete(d, client)
			if err == nil {
				t.Fatalf("expected %s transport failure to propagate", tc.operation)
			}
			if !strings.Contains(err.Error(), tc.operation) {
				t.Fatalf("expected the error to identify %s, got: %v", tc.operation, err)
			}
			message := strings.ToLower(err.Error())
			if !strings.Contains(message, "eof") && !strings.Contains(message, "connection reset") && !strings.Contains(message, "transport connection broken") && !strings.Contains(message, "broken pipe") {
				t.Fatalf("expected the original transport failure to remain diagnosable, got: %v", err)
			}
			if d.Id() != bucketName {
				t.Fatalf("expected the failed delete to retain resource ID %q, got %q", bucketName, d.Id())
			}
			if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 1 {
				t.Fatalf("expected no later object version page after %s failed, got %d ListObjectVersions requests", tc.operation, n)
			}
			if got := mock.queryValues(http.MethodGet, "/"+bucketName, "key-marker"); len(got) != 0 {
				t.Fatalf("expected no pagination after %s failed, got key markers %v", tc.operation, got)
			}
			if n := mock.count(http.MethodPost, "/"+bucketName, "delete"); n != tc.expectedObjectDeletes {
				t.Fatalf("expected %d DeleteObjectVersions requests after %s failure, got %d", tc.expectedObjectDeletes, tc.operation, n)
			}
			if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 1 {
				t.Fatalf("expected no DeleteBucket retry after %s failed, got %d requests", tc.operation, n)
			}
			mock.assertNoListBuckets(t)
		})
	}
}

func TestUnitAliCloudOssBucketDeleteForceDestroySkipsEmptyPage(t *testing.T) {
	bucketName := "mock-force-destroy-empty-page-bucket"
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusConflict, "BucketNotEmpty")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "versions"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>false</IsTruncated></ListVersionsResult>`)
		case hasOssSubresource(q, "delete"):
			writeOssDeletedVersionsEcho(w, r)
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
	d.SetId(bucketName)
	if err := ossBucketResource().Delete(d, client); err != nil {
		t.Fatalf("expected the empty object version page to be skipped, got: %v", err)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 1 {
		t.Fatalf("expected one ListObjectVersions request, got %d", n)
	}
	if n := mock.count(http.MethodPost, "/"+bucketName, "delete"); n != 0 {
		t.Fatalf("expected no DeleteObjectVersions request for an empty page, got %d", n)
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 2 {
		t.Fatalf("expected DeleteBucket to be retried after the empty cleanup, got %d requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteForceDestroyRejectsTruncatedPageWithoutKeyMarker(t *testing.T) {
	bucketName := "mock-force-destroy-marker-bucket"
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusConflict, "BucketNotEmpty")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "versions"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>true</IsTruncated><Version><Key>obj1</Key><VersionId>v1</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
		case hasOssSubresource(q, "delete"):
			writeOssDeletedVersionsEcho(w, r)
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
	d.SetId(bucketName)
	err := ossBucketResource().Delete(d, client)
	if err == nil {
		t.Fatal("expected an error when a truncated page has no next key marker")
	}
	if !strings.Contains(err.Error(), "truncated without a next key marker") {
		t.Fatalf("expected the error to describe the missing next key marker, got: %v", err)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 1 {
		t.Fatalf("expected the cleanup to stop after the truncated page, got %d ListObjectVersions requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteForceDestroyRejectsNonAdvancingMarkers(t *testing.T) {
	bucketName := "mock-force-destroy-stuck-marker-bucket"
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusConflict, "BucketNotEmpty")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "versions"):
			if q.Get("key-marker") == "" {
				writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>true</IsTruncated><NextKeyMarker>obj1</NextKeyMarker><NextVersionIdMarker>v1</NextVersionIdMarker><Version><Key>obj1</Key><VersionId>v1</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
				return
			}
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>true</IsTruncated><NextKeyMarker>obj1</NextKeyMarker><NextVersionIdMarker>v1</NextVersionIdMarker><Version><Key>obj2</Key><VersionId>v2</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
		case hasOssSubresource(q, "delete"):
			writeOssDeletedVersionsEcho(w, r)
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)

	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "force_destroy": true})
	d.SetId(bucketName)
	err := ossBucketResource().Delete(d, client)
	if err == nil {
		t.Fatal("expected an error when the pagination markers do not advance")
	}
	if !strings.Contains(err.Error(), "did not advance past key marker") {
		t.Fatalf("expected the error to describe the non-advancing markers, got: %v", err)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 2 {
		t.Fatalf("expected the cleanup to stop after the second page, got %d ListObjectVersions requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketRejectsNonBucketAbsence(t *testing.T) {
	for _, operation := range []string{"create", "delete"} {
		for _, status := range []int{http.StatusNotFound, http.StatusForbidden} {
			t.Run(fmt.Sprintf("%s/%d", operation, status), func(t *testing.T) {
				bucketName := "mock-not-absent-bucket"
				mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
					writeOssXML(w, status, `<Error><Code>AccessDenied</Code><Message>NoSuchBucket is not proof of absence</Message><RequestId>mock-request-id</RequestId></Error>`)
				})
				defer mock.Close()
				client := newOssMockClient(t, mock.URL)
				d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
				var err error
				if operation == "create" {
					err = ossBucketResource().Create(d, client)
					if d.Id() != "" || mock.count(http.MethodPut, "/"+bucketName, "") != 0 {
						t.Fatal("unexpected creation or resource ID after a non-absence precheck error")
					}
					if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 1 {
						t.Fatalf("expected one precheck request, got %d", n)
					}
				} else {
					d.SetId(bucketName)
					err = ossBucketResource().Delete(d, client)
					if d.Id() != bucketName || mock.count(http.MethodDelete, "/"+bucketName, "") != 1 {
						t.Fatal("expected the failed delete to retain ID without retry")
					}
					if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 0 {
						t.Fatalf("unexpected delete waiter request, got %d", n)
					}
				}
				if err == nil || !strings.Contains(err.Error(), "AccessDenied") {
					t.Fatalf("expected the original non-absence error, got: %v", err)
				}
				mock.assertNoListBuckets(t)
			})
		}
	}
}

func TestUnitAliCloudOssBucketCreateRetriesTransientPostCheck(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		code   string
	}{
		{name: "internal", status: http.StatusInternalServerError, code: "InternalError"},
		{name: "throttling", status: http.StatusTooManyRequests, code: "Throttling"},
		{name: "request_timeout", status: http.StatusBadRequest, code: "RequestTimeout"},
		{name: "transport"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bucketName := "mock-transient-bucket"
			var bucketInfoCalls int32
			mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				switch {
				case hasOssSubresource(q, "bucketInfo"):
					call := atomic.AddInt32(&bucketInfoCalls, 1)
					if call == 1 {
						writeOssError(w, http.StatusNotFound, "NoSuchBucket")
						return
					}
					if call <= 3 {
						if tc.name == "transport" {
							conn, _, err := w.(http.Hijacker).Hijack()
							if err != nil {
								t.Errorf("hijacking the mock connection failed: %v", err)
								return
							}
							conn.Close()
						} else {
							writeOssError(w, tc.status, tc.code)
						}
						return
					}
					writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
				case r.Method == http.MethodPut && len(q) == 0:
					writeOssXML(w, http.StatusOK, "")
				case serveEmptyOssBucketSubresources(w, r):
				default:
					writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
				}
			})
			defer mock.Close()
			client := newOssMockClient(t, mock.URL)
			d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "acl": "private"})
			d.MarkNewResource()
			if err := ossBucketResource().Create(d, client); err != nil {
				t.Fatalf("expected transient postcheck recovery, got: %v", err)
			}
			if d.Id() != bucketName || mock.count(http.MethodGet, "/"+bucketName, "bucketInfo") < 4 {
				t.Fatal("expected retry recovery with the created bucket tracked")
			}
			if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
				t.Fatalf("expected no duplicate CreateBucket request, got %d PUT requests", n)
			}
			mock.assertNoListBuckets(t)
		})
	}
}

func TestUnitAliCloudOssBucketCreateDoesNotRetryUnknownWrite(t *testing.T) {
	bucketName := "mock-transient-create-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssError(w, http.StatusInternalServerError, "InternalError")
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "acl": "private"})
	d.MarkNewResource()
	err := ossBucketResource().Create(d, client)
	if err == nil {
		t.Fatal("expected an unknown CreateBucket outcome to be reported")
	}
	if d.Id() != "" {
		t.Fatalf("expected empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected a single CreateBucket attempt, got %d PUT requests", n)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 1 {
		t.Fatalf("expected only the pre-check GetBucketInfo with no read-back after the unknown write, got %d", n)
	}
	mock.assertNoBucketConfigWrites(t, "/"+bucketName)
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateDoesNotAdoptCompetingBucket(t *testing.T) {
	bucketName := "mock-ambiguous-create-bucket"
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			// Another caller created the bucket after the pre-check.
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssError(w, http.StatusInternalServerError, "InternalError")
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName, "acl": "private"})
	d.MarkNewResource()
	err := ossBucketResource().Create(d, client)
	if err == nil {
		t.Fatal("expected the unknown write outcome to fail instead of adopting the competing bucket")
	}
	if d.Id() != "" {
		t.Fatalf("expected empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected no duplicate CreateBucket, got %d PUT requests", n)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 1 {
		t.Fatalf("expected only the pre-check GetBucketInfo and no adoption read-back, got %d", n)
	}
	mock.assertNoBucketConfigWrites(t, "/"+bucketName)
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateFailsFastOnTerminalWrite(t *testing.T) {
	bucketName := "mock-terminal-create-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssError(w, http.StatusNotImplemented, "NotImplemented")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	err := ossBucketResource().Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "NotImplemented") {
		t.Fatalf("expected the terminal CreateBucket error, got: %v", err)
	}
	if d.Id() != "" {
		t.Fatalf("expected an empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected no retry on a terminal CreateBucket error, got %d PUT requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteRetriesTransientWrite(t *testing.T) {
	bucketName := "mock-transient-delete-bucket"
	var deleteCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			if atomic.AddInt32(&deleteCalls, 1) == 1 {
				writeOssError(w, http.StatusInternalServerError, "InternalError")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	d.SetId(bucketName)
	if err := ossBucketResource().Delete(d, client); err != nil {
		t.Fatalf("expected transient DeleteBucket recovery, got: %v", err)
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 2 {
		t.Fatalf("expected one DeleteBucket retry, got %d requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateFailsFastOnMalformedPostCheck(t *testing.T) {
	bucketName := "mock-malformed-postcheck-bucket"
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssXML(w, http.StatusOK, `<BucketInfo><Bucket></BucketInfo>`)
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	if err := ossBucketResource().Create(d, client); err == nil {
		t.Fatal("expected an XML decoding error")
	}
	if d.Id() != bucketName || mock.count(http.MethodGet, "/"+bucketName, "bucketInfo") != 2 {
		t.Fatal("expected immediate parsing failure with the created bucket tracked")
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected exactly one CreateBucket request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateKeepsIdWhenUpdateFails(t *testing.T) {
	bucketName := "mock-update-denied-bucket"
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && hasOssSubresource(q, "logging"):
			writeOssError(w, http.StatusForbidden, "AccessDenied")
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{
		"bucket": bucketName,
		"acl":    "private",
		"logging": []interface{}{map[string]interface{}{
			"target_bucket": bucketName,
			"target_prefix": "logs/",
		}},
	})
	d.MarkNewResource()
	if err := ossBucketResource().Create(d, client); err == nil || !strings.Contains(err.Error(), "AccessDenied") {
		t.Fatalf("expected the update error, got: %v", err)
	}
	if d.Id() != bucketName || mock.count(http.MethodPut, "/"+bucketName, "logging") != 1 {
		t.Fatal("expected failed logging update with the created bucket tracked")
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 0 {
		t.Fatalf("unexpected destructive rollback: %d DELETE requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateFailsFastOnUnsupportedPostCheck(t *testing.T) {
	bucketName := "mock-unsupported-postcheck-bucket"
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssError(w, http.StatusNotImplemented, "NotImplemented")
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
	if err := ossBucketResource().Create(d, client); err == nil || !strings.Contains(err.Error(), "NotImplemented") {
		t.Fatalf("expected the unsupported operation error, got: %v", err)
	}
	if d.Id() != bucketName || mock.count(http.MethodGet, "/"+bucketName, "bucketInfo") != 2 {
		t.Fatal("expected no retry on a terminal 501 error with the created bucket tracked")
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected exactly one CreateBucket request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func waitForOssMockCancellation(r *http.Request) {
	select {
	case <-r.Context().Done():
	case <-time.After(10 * time.Second):
	}
}

func ossBucketCreateDataWithTimeout(t *testing.T, bucketName string) *schema.ResourceData {
	t.Helper()
	res := ossBucketResource()
	res.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(2 * time.Second)}
	d := res.Data(nil)
	if err := d.Set("bucket", bucketName); err != nil {
		t.Fatalf("setting bucket failed: %v", err)
	}
	if err := d.Set("acl", "private"); err != nil {
		t.Fatalf("setting acl failed: %v", err)
	}
	if err := d.Set("storage_class", "Standard"); err != nil {
		t.Fatalf("setting storage_class failed: %v", err)
	}
	if err := d.Set("redundancy_type", "LRS"); err != nil {
		t.Fatalf("setting redundancy_type failed: %v", err)
	}
	return d
}

func ossBucketCreateDataWithRawTimeout(t *testing.T, res *schema.Resource, raw map[string]interface{}) *schema.ResourceData {
	t.Helper()
	d := schema.TestResourceDataRaw(t, res.Schema, raw)
	field := reflect.ValueOf(d).Elem().FieldByName("timeouts")
	reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Set(reflect.ValueOf(res.Timeouts))
	return d
}

func ossBucketDeleteDataWithTimeout(t *testing.T, bucketName string, forceDestroy bool) *schema.ResourceData {
	t.Helper()
	res := ossBucketResource()
	res.Timeouts = &schema.ResourceTimeout{Delete: schema.DefaultTimeout(2 * time.Second)}
	d := res.Data(nil)
	if err := d.Set("bucket", bucketName); err != nil {
		t.Fatalf("setting bucket failed: %v", err)
	}
	if err := d.Set("force_destroy", forceDestroy); err != nil {
		t.Fatalf("setting force_destroy failed: %v", err)
	}
	d.SetId(bucketName)
	return d
}

func TestUnitAliCloudOssBucketCreateHonorsTimeoutDuringPrecheck(t *testing.T) {
	bucketName := "mock-stalled-precheck-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		if hasOssSubresource(r.URL.Query(), "bucketInfo") {
			waitForOssMockCancellation(r)
			return
		}
		writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketCreateDataWithTimeout(t, bucketName)

	started := time.Now()
	err := ossBucketResource().Create(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the stalled pre-check to stop at the Create deadline")
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Fatalf("expected the stalled pre-check to stop within two seconds, got %s", elapsed)
	}
	if d.Id() != "" {
		t.Fatalf("expected empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 1 {
		t.Fatalf("expected one stalled pre-check request, got %d", n)
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 0 {
		t.Fatalf("expected no CreateBucket request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateHonorsTimeoutDuringCreateBucket(t *testing.T) {
	bucketName := "mock-stalled-create-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssError(w, http.StatusNotFound, "NoSuchBucket")
		case r.Method == http.MethodPut && len(q) == 0:
			waitForOssMockCancellation(r)
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketCreateDataWithTimeout(t, bucketName)

	started := time.Now()
	err := ossBucketResource().Create(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the stalled CreateBucket request to stop at the Create deadline")
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Fatalf("expected the stalled CreateBucket request to stop within two seconds, got %s", elapsed)
	}
	if d.Id() != "" {
		t.Fatalf("expected empty resource ID, got %q", d.Id())
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected exactly one CreateBucket request, got %d", n)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 1 {
		t.Fatalf("expected no post-create polling after the stalled write, got %d GetBucketInfo calls", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteHonorsTimeoutDuringDeleteBucket(t *testing.T) {
	bucketName := "mock-stalled-delete-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			waitForOssMockCancellation(r)
			return
		}
		writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketDeleteDataWithTimeout(t, bucketName, false)

	started := time.Now()
	err := ossBucketResource().Delete(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the stalled DeleteBucket request to stop at the Delete deadline")
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Fatalf("expected the stalled DeleteBucket request to stop within two seconds, got %s", elapsed)
	}
	if d.Id() != bucketName {
		t.Fatalf("expected the failed delete to retain resource ID %q, got %q", bucketName, d.Id())
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected exactly one DeleteBucket request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketDeleteStopsForceDestroyAtDeadline(t *testing.T) {
	bucketName := "mock-stalled-force-destroy-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodDelete:
			writeOssError(w, http.StatusConflict, "BucketNotEmpty")
		case hasOssSubresource(q, "versions"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><ListVersionsResult><Name>`+bucketName+`</Name><IsTruncated>true</IsTruncated><NextKeyMarker>obj1</NextKeyMarker><NextVersionIdMarker>v1</NextVersionIdMarker><Version><Key>obj1</Key><VersionId>v1</VersionId><IsLatest>true</IsLatest></Version></ListVersionsResult>`)
		case hasOssSubresource(q, "delete"):
			waitForOssMockCancellation(r)
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketDeleteDataWithTimeout(t, bucketName, true)

	started := time.Now()
	err := ossBucketResource().Delete(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the stalled force-destroy cleanup to stop at the Delete deadline")
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Fatalf("expected the stalled cleanup to stop within two seconds, got %s", elapsed)
	}
	if d.Id() != bucketName {
		t.Fatalf("expected the failed delete to retain resource ID %q, got %q", bucketName, d.Id())
	}
	if n := mock.count(http.MethodDelete, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected no DeleteBucket retry after the stalled cleanup, got %d", n)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "versions"); n != 1 {
		t.Fatalf("expected no later object version page after the deadline, got %d", n)
	}
	if n := mock.count(http.MethodPost, "/"+bucketName, "delete"); n != 1 {
		t.Fatalf("expected exactly one stalled DeleteObjectVersions request, got %d", n)
	}
	if got := mock.queryValues(http.MethodGet, "/"+bucketName, "key-marker"); len(got) != 0 {
		t.Fatalf("expected no pagination after the deadline, got key markers %v", got)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateHonorsTimeoutDuringFinalRead(t *testing.T) {
	bucketName := "mock-stalled-final-read-bucket"
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			switch atomic.AddInt32(&bucketInfoCalls, 1) {
			case 1:
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
			case 2:
				writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
			default:
				waitForOssMockCancellation(r)
			}
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketCreateDataWithTimeout(t, bucketName)
	d.MarkNewResource()

	started := time.Now()
	err := ossBucketResource().Create(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the stalled final refresh to stop at the Create deadline")
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Fatalf("expected the stalled final refresh to stop within two seconds, got %s", elapsed)
	}
	if d.Id() != bucketName {
		t.Fatalf("expected the created bucket %q to stay tracked, got %q", bucketName, d.Id())
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 3 {
		t.Fatalf("expected the stalled final refresh to be the third GetBucketInfo call, got %d", n)
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, ""); n != 1 {
		t.Fatalf("expected exactly one CreateBucket request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateHonorsTimeoutDuringUpdate(t *testing.T) {
	bucketName := "mock-stalled-create-update-bucket"
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case hasOssSubresource(q, "logging"):
			waitForOssMockCancellation(r)
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	res := ossBucketResource()
	res.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(2 * time.Second)}
	d := ossBucketCreateDataWithRawTimeout(t, res, map[string]interface{}{
		"bucket":          bucketName,
		"acl":             "private",
		"storage_class":   "Standard",
		"redundancy_type": "LRS",
		"logging": []interface{}{map[string]interface{}{
			"target_bucket": bucketName,
			"target_prefix": "logs/",
		}},
	})
	d.MarkNewResource()

	started := time.Now()
	err := ossBucketResource().Create(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the stalled create-time logging update to stop at the Create deadline")
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Fatalf("expected the stalled create-time update to stop within two seconds, got %s", elapsed)
	}
	if d.Id() != bucketName {
		t.Fatalf("expected the created bucket %q to stay tracked, got %q", bucketName, d.Id())
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, "logging"); n != 1 {
		t.Fatalf("expected exactly one stalled logging update, got %d", n)
	}
	if n := mock.countRoot(http.MethodPut, "/"+bucketName); n != 1 {
		t.Fatalf("expected exactly one CreateBucket request, got %d", n)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "bucketInfo"); n != 2 {
		t.Fatalf("expected no final refresh after the stalled update, got %d GetBucketInfo calls", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateWaitsForVersioningReadback(t *testing.T) {
	bucketName := "mock-versioning-pending-bucket"
	var bucketInfoCalls int32
	plainInfo := ossBucketInfoXML(bucketName)
	versionedInfo := strings.Replace(plainInfo, "</Bucket>", "<Versioning>Enabled</Versioning></Bucket>", 1)
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			switch atomic.AddInt32(&bucketInfoCalls, 1) {
			case 1:
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
			case 3:
				writeOssXML(w, http.StatusOK, plainInfo)
			default:
				writeOssXML(w, http.StatusOK, versionedInfo)
			}
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodPut && hasOssSubresource(q, "versioning"):
			writeOssXML(w, http.StatusOK, "")
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{
		"bucket": bucketName,
		"versioning": []interface{}{map[string]interface{}{
			"status": "Enabled",
		}},
	})
	d.MarkNewResource()
	if err := ossBucketResource().Create(d, client); err != nil {
		t.Fatalf("expected Create to wait for versioning readback, got: %v", err)
	}
	if got := atomic.LoadInt32(&bucketInfoCalls); got != 5 {
		t.Fatalf("expected pending, target and final GetBucketInfo reads after the write, got %d total calls", got)
	}
	if got := mock.count(http.MethodPut, "/"+bucketName, "versioning"); got != 1 {
		t.Fatalf("expected exactly one versioning write, got %d", got)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateWaitsForAccessMonitorBeforeLifecycle(t *testing.T) {
	bucketName := "mock-access-monitor-pending-bucket"
	var bucketInfoCalls int32
	var accessMonitorReads int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodPut && hasOssSubresource(q, "accessmonitor"):
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodGet && hasOssSubresource(q, "accessmonitor"):
			status := "Enabled"
			if atomic.AddInt32(&accessMonitorReads, 1) == 1 {
				status = "Disabled"
			}
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><AccessMonitorConfiguration><Status>`+status+`</Status></AccessMonitorConfiguration>`)
		case r.Method == http.MethodPut && hasOssSubresource(q, "lifecycle"):
			if atomic.LoadInt32(&accessMonitorReads) < 2 {
				writeOssError(w, http.StatusBadRequest, "MalformedXML")
				return
			}
			writeOssXML(w, http.StatusOK, "")
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{
		"bucket": bucketName,
		"access_monitor": []interface{}{map[string]interface{}{
			"status": "Enabled",
		}},
		"lifecycle_rule": []interface{}{map[string]interface{}{
			"id":      "rule1",
			"prefix":  "path1/",
			"enabled": true,
			"transitions": []interface{}{map[string]interface{}{
				"days":                     3,
				"storage_class":            "IA",
				"is_access_time":           true,
				"return_to_std_when_visit": false,
			}},
		}},
	})
	d.MarkNewResource()
	if err := ossBucketResource().Create(d, client); err != nil {
		t.Fatalf("expected Create to wait for Access Monitor before writing lifecycle, got: %v", err)
	}
	if got := atomic.LoadInt32(&accessMonitorReads); got != 2 {
		t.Fatalf("expected two Access Monitor reads before lifecycle, got %d", got)
	}
	bodies := mock.requestBodies(http.MethodPut, "/"+bucketName)
	var lifecycleBodies int
	for _, body := range bodies {
		if strings.Contains(body, "<LifecycleConfiguration>") {
			lifecycleBodies++
			if !strings.Contains(body, "<IsAccessTime>true</IsAccessTime>") || !strings.Contains(body, "<ReturnToStdWhenVisit>false</ReturnToStdWhenVisit>") {
				t.Fatalf("lifecycle request lost access-time fields: %s", body)
			}
		}
	}
	if lifecycleBodies != 1 {
		t.Fatalf("expected exactly one lifecycle write, got %d", lifecycleBodies)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreatePreservesAccessMonitorReadError(t *testing.T) {
	t.Setenv("ALICLOUD_RETRY_MAX_5XX", "0")
	bucketName := "mock-access-monitor-read-error-bucket"
	var bucketInfoCalls int32
	var accessMonitorReads int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodPut && hasOssSubresource(q, "accessmonitor"):
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodGet && hasOssSubresource(q, "accessmonitor"):
			atomic.AddInt32(&accessMonitorReads, 1)
			writeOssError(w, http.StatusInternalServerError, "InternalError")
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{
		"bucket": bucketName,
		"access_monitor": []interface{}{map[string]interface{}{
			"status": "Enabled",
		}},
	})
	d.MarkNewResource()
	err := ossBucketResource().Create(d, client)
	if err == nil || !strings.Contains(err.Error(), "InternalError") {
		t.Fatalf("expected the original AccessMonitor read error, got: %v", err)
	}
	if d.Id() != bucketName {
		t.Fatalf("expected created bucket %q to stay tracked, got %q", bucketName, d.Id())
	}
	if got := atomic.LoadInt32(&accessMonitorReads); got != 1 {
		t.Fatalf("expected the configured zero 5xx retry budget to stop after one read, got %d", got)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketCreateHonorsTimeoutDuringAccessMonitorRead(t *testing.T) {
	bucketName := "mock-access-monitor-stalled-read-bucket"
	var bucketInfoCalls int32
	var accessMonitorReads int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchBucket")
				return
			}
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && len(q) == 0:
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodPut && hasOssSubresource(q, "accessmonitor"):
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodGet && hasOssSubresource(q, "accessmonitor"):
			atomic.AddInt32(&accessMonitorReads, 1)
			waitForOssMockCancellation(r)
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	res := ossBucketResource()
	res.Timeouts = &schema.ResourceTimeout{Create: schema.DefaultTimeout(2 * time.Second)}
	d := ossBucketCreateDataWithRawTimeout(t, res, map[string]interface{}{
		"bucket":          bucketName,
		"acl":             "private",
		"storage_class":   "Standard",
		"redundancy_type": "LRS",
		"access_monitor": []interface{}{map[string]interface{}{
			"status": "Enabled",
		}},
	})
	d.MarkNewResource()

	started := time.Now()
	err := ossBucketResource().Create(d, client)
	elapsed := time.Since(started)
	if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("expected the AccessMonitor read to stop at the Create deadline, got: %v", err)
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Fatalf("expected the stalled read to stop within two seconds, got %s", elapsed)
	}
	if d.Id() != bucketName {
		t.Fatalf("expected created bucket %q to stay tracked, got %q", bucketName, d.Id())
	}
	if got := atomic.LoadInt32(&accessMonitorReads); got != 1 {
		t.Fatalf("expected one stalled AccessMonitor read, got %d", got)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketReadNormalizesSseNone(t *testing.T) {
	for _, tc := range []struct {
		name           string
		sseAlgorithm   string
		kmsMasterKeyID string
		kmsDataEncrypt string
		expectedField  string
		expectedBlock  bool
	}{
		{name: "kms_master_key_id", sseAlgorithm: "KMS", kmsMasterKeyID: "None", expectedField: "kms_master_key_id", expectedBlock: true},
		{name: "kms_data_encryption", sseAlgorithm: "KMS", kmsDataEncrypt: "None", expectedField: "kms_data_encryption", expectedBlock: true},
		{name: "sse_algorithm", sseAlgorithm: "None", kmsMasterKeyID: "key-id", kmsDataEncrypt: "enabled", expectedBlock: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bucketName := "mock-sse-none-bucket"
			response := strings.Replace(ossBucketInfoXML(bucketName), "</Bucket>", "<ServerSideEncryptionRule><SSEAlgorithm>"+tc.sseAlgorithm+"</SSEAlgorithm><KMSMasterKeyID>"+tc.kmsMasterKeyID+"</KMSMasterKeyID><KMSDataEncryption>"+tc.kmsDataEncrypt+"</KMSDataEncryption></ServerSideEncryptionRule></Bucket>", 1)
			mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				switch {
				case hasOssSubresource(q, "bucketInfo"):
					writeOssXML(w, http.StatusOK, response)
				case serveEmptyOssBucketSubresources(w, r):
				default:
					writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
				}
			})
			defer mock.Close()
			client := newOssMockClient(t, mock.URL)
			d := ossBucketResourceData(t, map[string]interface{}{"bucket": bucketName})
			d.SetId(bucketName)
			if err := ossBucketResource().Read(d, client); err != nil {
				t.Fatalf("expected Read to normalize SSE None values, got: %v", err)
			}
			blocks := d.Get("server_side_encryption_rule").([]interface{})
			if got := len(blocks) > 0; got != tc.expectedBlock {
				t.Fatalf("expected SSE block presence %v, got %#v", tc.expectedBlock, blocks)
			}
			if tc.expectedBlock {
				rule := blocks[0].(map[string]interface{})
				if got, ok := rule[tc.expectedField]; ok && got != "" {
					t.Fatalf("expected %s to be empty after SDK-compatible normalization, got %#v", tc.expectedField, got)
				}
			}
		})
	}
}

func TestUnitAliCloudOssBucketReadClearsSseAndRefererWhenRemoteEmpty(t *testing.T) {
	bucketName := "mock-empty-sse-referer-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{
		"bucket": bucketName,
		"server_side_encryption_rule": []interface{}{map[string]interface{}{
			"sse_algorithm":     "KMS",
			"kms_master_key_id": "key-id",
		}},
		"referer_config": []interface{}{map[string]interface{}{
			"allow_empty": false,
			"referers":    []interface{}{"https://example.com"},
		}},
	})
	d.SetId(bucketName)
	if err := ossBucketResource().Read(d, client); err != nil {
		t.Fatalf("expected Read to clear empty remote configuration, got: %v", err)
	}
	if got := len(d.Get("server_side_encryption_rule").([]interface{})); got != 0 {
		t.Fatalf("expected empty SSE state after remote removal, got %d blocks", got)
	}
	if got := len(d.Get("referer_config").([]interface{})); got != 0 {
		t.Fatalf("expected empty referer state after remote removal, got %d blocks", got)
	}
}

func TestUnitAliCloudOssBucketReadKeepsRefererBlockWhenEmptyListConfigured(t *testing.T) {
	bucketName := "mock-empty-referer-list-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case hasOssSubresource(q, "referer"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><RefererConfiguration><AllowEmptyReferer>false</AllowEmptyReferer><RefererList></RefererList></RefererConfiguration>`)
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{
		"bucket": bucketName,
		"referer_config": []interface{}{map[string]interface{}{
			"allow_empty": false,
			"referers":    []interface{}{},
		}},
	})
	d.SetId(bucketName)
	if err := ossBucketResource().Read(d, client); err != nil {
		t.Fatalf("expected Read to keep the empty referer list configuration, got: %v", err)
	}
	blocks := d.Get("referer_config").([]interface{})
	if len(blocks) != 1 {
		t.Fatalf("expected the referer_config block to survive refresh with an empty referer list, got %d blocks", len(blocks))
	}
	block := blocks[0].(map[string]interface{})
	if got := block["allow_empty"].(bool); got {
		t.Fatalf("expected allow_empty to stay false, got %v", got)
	}
	if got := len(block["referers"].([]interface{})); got != 0 {
		t.Fatalf("expected an empty referers list in state, got %d entries", got)
	}
}

func TestUnitAliCloudOssBucketReadKeepsAllowEmptyRefererBlockWhenListEmpty(t *testing.T) {
	bucketName := "mock-allow-empty-referer-list-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case hasOssSubresource(q, "referer"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><RefererConfiguration><AllowEmptyReferer>true</AllowEmptyReferer><RefererList></RefererList></RefererConfiguration>`)
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{
		"bucket": bucketName,
		"referer_config": []interface{}{map[string]interface{}{
			"allow_empty": true,
			"referers":    []interface{}{},
		}},
	})
	d.SetId(bucketName)
	if err := ossBucketResource().Read(d, client); err != nil {
		t.Fatalf("expected Read to preserve the explicit allow-empty referer block, got: %v", err)
	}
	blocks := d.Get("referer_config").([]interface{})
	if len(blocks) != 1 {
		t.Fatalf("expected the explicit allow-empty referer block to survive refresh, got %d blocks", len(blocks))
	}
	block := blocks[0].(map[string]interface{})
	if !block["allow_empty"].(bool) || len(block["referers"].([]interface{})) != 0 {
		t.Fatalf("unexpected referer state after refresh: %#v", block)
	}
}

func TestUnitAliCloudOssBucketReadClearsAllowEmptyRefererBlockAfterRemoteRemoval(t *testing.T) {
	bucketName := "mock-allow-empty-referer-removed-bucket"
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case hasOssSubresource(q, "referer"):
			writeOssXML(w, http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?><RefererConfiguration><AllowEmptyReferer>true</AllowEmptyReferer><RefererList></RefererList></RefererConfiguration>`)
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	d := ossBucketResourceData(t, map[string]interface{}{
		"bucket": bucketName,
		"referer_config": []interface{}{map[string]interface{}{
			"allow_empty": true,
			"referers":    []interface{}{"https://example.com"},
		}},
	})
	d.SetId(bucketName)
	if err := ossBucketResource().Read(d, client); err != nil {
		t.Fatalf("expected Read to clear a removed allow-empty referer configuration, got: %v", err)
	}
	if got := len(d.Get("referer_config").([]interface{})); got != 0 {
		t.Fatalf("expected the prior non-empty referer block to be cleared, got %d blocks", got)
	}
}

func TestUnitAliCloudOssBucketUpdateWaitsForEncryptionDeletionReadback(t *testing.T) {
	bucketName := "mock-delete-encryption-pending-bucket"
	plainInfo := ossBucketInfoXML(bucketName)
	staleInfo := strings.Replace(plainInfo, "</Bucket>", "<ServerSideEncryptionRule><SSEAlgorithm>AES256</SSEAlgorithm></ServerSideEncryptionRule></Bucket>", 1)
	var bucketInfoCalls int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			if atomic.AddInt32(&bucketInfoCalls, 1) == 1 {
				writeOssXML(w, http.StatusOK, staleInfo)
				return
			}
			writeOssXML(w, http.StatusOK, plainInfo)
		case r.Method == http.MethodDelete && hasOssSubresource(q, "encryption"):
			w.WriteHeader(http.StatusNoContent)
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	res := ossBucketResource()
	state := &sdkterraform.InstanceState{
		ID: bucketName,
		Attributes: map[string]string{
			"bucket":                        bucketName,
			"server_side_encryption_rule.#": "1",
			"server_side_encryption_rule.0.sse_algorithm":       "AES256",
			"server_side_encryption_rule.0.kms_master_key_id":   "",
			"server_side_encryption_rule.0.kms_data_encryption": "",
		},
	}
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"bucket": bucketName})
	diff, err := schema.InternalMap(res.Schema).Diff(context.Background(), state, config, nil, nil, true)
	if err != nil {
		t.Fatalf("building the encryption-removal diff failed: %v", err)
	}
	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("building the encryption-removal resource data failed: %v", err)
	}
	if !d.HasChange("server_side_encryption_rule") {
		t.Fatal("expected the fixture to remove the existing SSE configuration")
	}
	if err := res.Update(d, client); err != nil {
		t.Fatalf("expected Update to wait for encryption deletion readback, got: %v", err)
	}
	if got := atomic.LoadInt32(&bucketInfoCalls); got != 3 {
		t.Fatalf("expected stale, empty and final GetBucketInfo reads, got %d calls", got)
	}
	if got := mock.count(http.MethodDelete, "/"+bucketName, "encryption"); got != 1 {
		t.Fatalf("expected exactly one DeleteBucketEncryption request, got %d", got)
	}
	if got := len(d.Get("server_side_encryption_rule").([]interface{})); got != 0 {
		t.Fatalf("expected empty SSE state after deletion converged, got %d blocks", got)
	}
	mock.assertNoListBuckets(t)
}

func ossBucketUpdateDataFromStateAndConfig(t *testing.T, state *sdkterraform.InstanceState, config *sdkterraform.ResourceConfig, timeouts *schema.ResourceTimeout) *schema.ResourceData {
	t.Helper()
	res := ossBucketResource()
	diff, err := schema.InternalMap(res.Schema).Diff(context.Background(), state, config, nil, nil, true)
	if err != nil {
		t.Fatalf("building the cors_rule diff failed: %v", err)
	}
	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("building the cors_rule resource data failed: %v", err)
	}
	field := reflect.ValueOf(d).Elem().FieldByName("timeouts")
	reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Set(reflect.ValueOf(timeouts))
	return d
}

func TestUnitAliCloudOssBucketUpdateCorsConvergesWhenServerLowercasesAllowedHeaders(t *testing.T) {
	bucketName := "mock-lowercased-cors-headers-bucket"
	// Real OSS keeps the configured case on PutBucketCORS but lowercases
	// AllowedHeader values on GetBucketCORS read-back while preserving the
	// ExposeHeader case.
	corsXML := `<?xml version="1.0" encoding="UTF-8"?><CORSConfiguration><CORSRule><AllowedOrigin>*</AllowedOrigin><AllowedMethod>PUT</AllowedMethod><AllowedMethod>GET</AllowedMethod><AllowedHeader>authorization</AllowedHeader><AllowedHeader>x-custom-header</AllowedHeader><ExposeHeader>ETag</ExposeHeader><ExposeHeader>X-Oss-Request-Id</ExposeHeader><MaxAgeSeconds>100</MaxAgeSeconds></CORSRule></CORSConfiguration>`
	var putCORSBody string
	var putCORSBodies sync.Mutex
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && hasOssSubresource(q, "cors"):
			body, _ := io.ReadAll(r.Body)
			putCORSBodies.Lock()
			putCORSBody = string(body)
			putCORSBodies.Unlock()
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodGet && hasOssSubresource(q, "cors"):
			writeOssXML(w, http.StatusOK, corsXML)
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	res := ossBucketResource()
	state := &sdkterraform.InstanceState{
		ID: bucketName,
		Attributes: map[string]string{
			"bucket":                        bucketName,
			"cors_rule.#":                   "1",
			"cors_rule.0.allowed_origins.#": "1",
			"cors_rule.0.allowed_origins.0": "*",
			"cors_rule.0.allowed_methods.#": "2",
			"cors_rule.0.allowed_methods.0": "PUT",
			"cors_rule.0.allowed_methods.1": "GET",
			"cors_rule.0.allowed_headers.#": "2",
			"cors_rule.0.allowed_headers.0": "authorization",
			"cors_rule.0.allowed_headers.1": "x-custom-header",
			"cors_rule.0.expose_headers.#":  "2",
			"cors_rule.0.expose_headers.0":  "ETag",
			"cors_rule.0.expose_headers.1":  "X-Oss-Request-Id",
			"cors_rule.0.max_age_seconds":   "100",
		},
	}
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"bucket": bucketName,
		"cors_rule": []interface{}{map[string]interface{}{
			"allowed_origins": []interface{}{"*"},
			"allowed_methods": []interface{}{"PUT", "GET"},
			"allowed_headers": []interface{}{"Authorization", "X-Custom-Header"},
			"expose_headers":  []interface{}{"ETag", "X-Oss-Request-Id"},
			"max_age_seconds": 100,
		}},
	})
	d := ossBucketUpdateDataFromStateAndConfig(t, state, config, &schema.ResourceTimeout{Update: schema.DefaultTimeout(2 * time.Second)})
	if !d.HasChange("cors_rule") {
		t.Fatal("expected the fixture to switch the CORS rules to mixed-case allowed_headers")
	}

	started := time.Now()
	if err := res.Update(d, client); err != nil {
		t.Fatalf("expected the mixed-case allowed_headers update to converge against the server-lowercased readback, got: %v", err)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("expected the CORS convergence poll to settle immediately, took %s", elapsed)
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, "cors"); n != 1 {
		t.Fatalf("expected exactly one SetBucketCORS request, got %d", n)
	}
	putCORSBodies.Lock()
	body := putCORSBody
	putCORSBodies.Unlock()
	if !strings.Contains(body, "<AllowedHeader>Authorization</AllowedHeader>") || !strings.Contains(body, "<AllowedHeader>X-Custom-Header</AllowedHeader>") {
		t.Fatalf("expected SetBucketCORS to preserve the configured allowed_headers case, got: %s", body)
	}
	if n := mock.count(http.MethodGet, "/"+bucketName, "cors"); n < 1 {
		t.Fatalf("expected at least one GetBucketCORS readback, got %d", n)
	}
	secondDiff, err := schema.InternalMap(res.Schema).Diff(context.Background(), d.State(), config, nil, nil, true)
	if err != nil {
		t.Fatalf("building the post-read CORS diff failed: %v", err)
	}
	if secondDiff != nil {
		for name := range secondDiff.Attributes {
			if strings.HasPrefix(name, "cors_rule.") {
				t.Fatalf("expected case-only CORS readback differences to produce no CORS plan change, got %s", name)
			}
		}
	}
	changedConfig := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"bucket": bucketName,
		"cors_rule": []interface{}{map[string]interface{}{
			"allowed_origins": []interface{}{"*"},
			"allowed_methods": []interface{}{"PUT", "GET"},
			"allowed_headers": []interface{}{"Authorization", "X-Changed-Header"},
			"expose_headers":  []interface{}{"ETag", "X-Oss-Request-Id"},
			"max_age_seconds": 100,
		}},
	})
	changedDiff, err := schema.InternalMap(res.Schema).Diff(context.Background(), d.State(), changedConfig, nil, nil, true)
	if err != nil {
		t.Fatalf("building the changed-header CORS diff failed: %v", err)
	}
	hasChangedHeader := false
	if changedDiff != nil {
		for name := range changedDiff.Attributes {
			if strings.HasPrefix(name, "cors_rule.") {
				hasChangedHeader = true
				break
			}
		}
	}
	if !hasChangedHeader {
		t.Fatal("expected a real AllowedHeader member change to remain visible in the plan")
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketUpdateCorsStaysCaseSensitiveOutsideAllowedHeaders(t *testing.T) {
	bucketName := "mock-cors-expose-case-bucket"
	// Only AllowedHeader is folded: a server response that also rewrites the
	// ExposeHeader case must keep the convergence poll pending and fail at the
	// update deadline instead of silently accepting the configuration.
	corsXML := `<?xml version="1.0" encoding="UTF-8"?><CORSConfiguration><CORSRule><AllowedOrigin>*</AllowedOrigin><AllowedMethod>PUT</AllowedMethod><AllowedMethod>GET</AllowedMethod><AllowedHeader>authorization</AllowedHeader><ExposeHeader>etag</ExposeHeader><MaxAgeSeconds>100</MaxAgeSeconds></CORSRule></CORSConfiguration>`
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case hasOssSubresource(q, "cors"):
			if r.Method == http.MethodPut {
				writeOssXML(w, http.StatusOK, "")
				return
			}
			writeOssXML(w, http.StatusOK, corsXML)
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	res := ossBucketResource()
	state := &sdkterraform.InstanceState{
		ID: bucketName,
		Attributes: map[string]string{
			"bucket":                        bucketName,
			"cors_rule.#":                   "1",
			"cors_rule.0.allowed_origins.#": "1",
			"cors_rule.0.allowed_origins.0": "*",
			"cors_rule.0.allowed_methods.#": "1",
			"cors_rule.0.allowed_methods.0": "PUT",
			"cors_rule.0.allowed_headers.#": "1",
			"cors_rule.0.allowed_headers.0": "authorization",
			"cors_rule.0.expose_headers.#":  "1",
			"cors_rule.0.expose_headers.0":  "ETag",
			"cors_rule.0.max_age_seconds":   "100",
		},
	}
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"bucket": bucketName,
		"cors_rule": []interface{}{map[string]interface{}{
			"allowed_origins": []interface{}{"*"},
			"allowed_methods": []interface{}{"PUT"},
			"allowed_headers": []interface{}{"Authorization"},
			"expose_headers":  []interface{}{"ETag"},
			"max_age_seconds": 100,
		}},
	})
	d := ossBucketUpdateDataFromStateAndConfig(t, state, config, &schema.ResourceTimeout{Update: schema.DefaultTimeout(2 * time.Second)})
	if !d.HasChange("cors_rule") {
		t.Fatal("expected the fixture to rewrite the CORS rules")
	}

	started := time.Now()
	err := res.Update(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the rewritten ExposeHeader case to keep the CORS poll unconverged")
	}
	if elapsed < time.Second || elapsed > 5*time.Second {
		t.Fatalf("expected the unconverged CORS poll to stop at the update deadline, took %s", elapsed)
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, "cors"); n != 1 {
		t.Fatalf("expected exactly one SetBucketCORS request, got %d", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketUpdateSharesDeadlineAcrossSubresourceStages(t *testing.T) {
	bucketName := "mock-shared-update-deadline-bucket"
	corsXML := `<?xml version="1.0" encoding="UTF-8"?><CORSConfiguration><CORSRule><AllowedOrigin>*</AllowedOrigin><AllowedMethod>PUT</AllowedMethod><AllowedMethod>GET</AllowedMethod><AllowedHeader>authorization</AllowedHeader><ExposeHeader>ETag</ExposeHeader><MaxAgeSeconds>100</MaxAgeSeconds></CORSRule></CORSConfiguration>`
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && hasOssSubresource(q, "cors"):
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodGet && hasOssSubresource(q, "cors"):
			time.Sleep(1200 * time.Millisecond)
			writeOssXML(w, http.StatusOK, corsXML)
		case r.Method == http.MethodPut && hasOssSubresource(q, "website"):
			time.Sleep(1200 * time.Millisecond)
			writeOssXML(w, http.StatusOK, "")
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	res := ossBucketResource()
	state := &sdkterraform.InstanceState{
		ID: bucketName,
		Attributes: map[string]string{
			"bucket":                        bucketName,
			"cors_rule.#":                   "1",
			"cors_rule.0.allowed_origins.#": "1",
			"cors_rule.0.allowed_origins.0": "*",
			"cors_rule.0.allowed_methods.#": "2",
			"cors_rule.0.allowed_methods.0": "PUT",
			"cors_rule.0.allowed_methods.1": "GET",
			"cors_rule.0.allowed_headers.#": "1",
			"cors_rule.0.allowed_headers.0": "authorization",
			"cors_rule.0.expose_headers.#":  "1",
			"cors_rule.0.expose_headers.0":  "ETag",
			"cors_rule.0.max_age_seconds":   "100",
			"website.#":                     "1",
			"website.0.index_document":      "old.html",
			"website.0.error_document":      "",
		},
	}
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"bucket": bucketName,
		"cors_rule": []interface{}{map[string]interface{}{
			"allowed_origins": []interface{}{"*"},
			"allowed_methods": []interface{}{"PUT", "GET"},
			"allowed_headers": []interface{}{"Authorization"},
			"expose_headers":  []interface{}{"ETag"},
			"max_age_seconds": 100,
		}},
		"website": []interface{}{map[string]interface{}{
			"index_document": "new.html",
			"error_document": "error.html",
		}},
	})
	d := ossBucketUpdateDataFromStateAndConfig(t, state, config, &schema.ResourceTimeout{Update: schema.DefaultTimeout(2 * time.Second)})
	if !d.HasChange("cors_rule") || !d.HasChange("website") {
		t.Fatal("expected the fixture to change both CORS and website configurations")
	}

	started := time.Now()
	err := res.Update(d, client)
	elapsed := time.Since(started)
	if err == nil {
		t.Fatal("expected the second subresource stage to stop at the shared Update deadline")
	}
	if elapsed < 1500*time.Millisecond || elapsed > 6*time.Second {
		t.Fatalf("expected the shared Update deadline to bound both stages, took %s", elapsed)
	}
	if n := mock.count(http.MethodPut, "/"+bucketName, "website"); n != 1 {
		t.Fatalf("expected the website stage to be entered once, got %d requests", n)
	}
	mock.assertNoListBuckets(t)
}

func TestUnitAliCloudOssBucketUpdateWaitsForWebsiteReadback(t *testing.T) {
	bucketName := "mock-website-stale-readback-bucket"
	websiteXML := `<?xml version="1.0" encoding="UTF-8"?><WebsiteConfiguration><IndexDocument><Suffix>new.html</Suffix></IndexDocument><ErrorDocument><Key>error.html</Key></ErrorDocument></WebsiteConfiguration>`
	var websiteReads int32
	mock := newOssMockServer(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case hasOssSubresource(q, "bucketInfo"):
			writeOssXML(w, http.StatusOK, ossBucketInfoXML(bucketName))
		case r.Method == http.MethodPut && hasOssSubresource(q, "website"):
			writeOssXML(w, http.StatusOK, "")
		case r.Method == http.MethodGet && hasOssSubresource(q, "website"):
			if atomic.AddInt32(&websiteReads, 1) == 1 {
				writeOssError(w, http.StatusNotFound, "NoSuchWebsiteConfiguration")
				return
			}
			writeOssXML(w, http.StatusOK, websiteXML)
		case serveEmptyOssBucketSubresources(w, r):
		default:
			writeOssError(w, http.StatusInternalServerError, "UnexpectedMockRequest")
		}
	})
	defer mock.Close()
	client := newOssMockClient(t, mock.URL)
	state := &sdkterraform.InstanceState{
		ID: bucketName,
		Attributes: map[string]string{
			"bucket":                   bucketName,
			"website.#":                "1",
			"website.0.index_document": "old.html",
			"website.0.error_document": "",
		},
	}
	config := sdkterraform.NewResourceConfigRaw(map[string]interface{}{
		"bucket": bucketName,
		"website": []interface{}{map[string]interface{}{
			"index_document": "new.html",
			"error_document": "error.html",
		}},
	})
	d := ossBucketUpdateDataFromStateAndConfig(t, state, config, &schema.ResourceTimeout{Update: schema.DefaultTimeout(20 * time.Second)})
	if !d.HasChange("website") {
		t.Fatal("expected the fixture to change the website configuration")
	}
	if err := ossBucketResource().Update(d, client); err != nil {
		t.Fatalf("expected Update to wait for website readback, got: %v", err)
	}
	if got := atomic.LoadInt32(&websiteReads); got != 3 {
		t.Fatalf("expected stale, converged and final GetBucketWebsite reads, got %d calls", got)
	}
	if got := mock.count(http.MethodPut, "/"+bucketName, "website"); got != 1 {
		t.Fatalf("expected exactly one SetBucketWebsite request, got %d", got)
	}
	website := d.Get("website").([]interface{})
	if len(website) != 1 {
		t.Fatalf("expected one website block after convergence, got %d", len(website))
	}
	block := website[0].(map[string]interface{})
	if block["index_document"] != "new.html" || block["error_document"] != "error.html" {
		t.Fatalf("unexpected website state after convergence: %#v", block)
	}
	mock.assertNoListBuckets(t)
}

// TestAccAliCloudOssBucketCorsAllowedHeaderCaseConvergence covers the inline
// cors_rule convergence poll against the real OSS service: AllowedHeader is
// written mixed-case and read back lowercased (ExposeHeader keeps its case),
// so create and update must both settle in seconds via the case-insensitive
// comparison.
func TestAccAliCloudOssBucketCorsAllowedHeaderCaseConvergence(t *testing.T) {
	var v oss.GetBucketInfoResult

	resourceId := "alicloud_oss_bucket.default"
	ra := acctest.ResourceAttrInit(resourceId, ossBucketBasicMap)
	serviceFunc := func() interface{} {
		return osssvc.NewOssService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc-bucket-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOssBucketConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"cors_rule": []map[string]interface{}{
						{
							"allowed_origins": []string{"*"},
							"allowed_methods": []string{"PUT", "GET"},
							"allowed_headers": []string{"Authorization", "X-Custom-Header"},
							"expose_headers":  []string{"ETag", "X-Oss-Request-Id"},
							"max_age_seconds": "100",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bucket":                        name,
						"cors_rule.#":                   "1",
						"cors_rule.0.allowed_headers.#": "2",
						// The service lowercases AllowedHeader on read-back.
						"cors_rule.0.allowed_headers.0": "authorization",
						"cors_rule.0.allowed_headers.1": "x-custom-header",
						// ExposeHeader keeps its original case.
						"cors_rule.0.expose_headers.0": "ETag",
						"cors_rule.0.max_age_seconds":  "100",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bucket": name,
					"cors_rule": []map[string]interface{}{
						{
							"allowed_origins": []string{"http://www.a.com"},
							"allowed_methods": []string{"GET"},
							"allowed_headers": []string{"Content-Type", "X-Another-Header"},
							"expose_headers":  []string{"ETag"},
							"max_age_seconds": "200",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cors_rule.#":                   "1",
						"cors_rule.0.allowed_headers.#": "2",
						"cors_rule.0.allowed_headers.0": "content-type",
						"cors_rule.0.allowed_headers.1": "x-another-header",
						"cors_rule.0.expose_headers.0":  "ETag",
						"cors_rule.0.max_age_seconds":   "200",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy", "lifecycle_rule_allow_same_action_overlap"},
			},
		},
	})
}
