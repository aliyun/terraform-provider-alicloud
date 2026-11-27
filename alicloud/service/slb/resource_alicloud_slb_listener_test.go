package slb_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/slb"
	"github.com/hashicorp/go-cty/cty"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var slbListenerXForwardedPortRegions = []connectivity.Region{
	connectivity.Hangzhou,
	connectivity.Shanghai,
	connectivity.Qingdao,
	connectivity.Beijing,
	connectivity.Zhangjiakou,
	connectivity.Shenzhen,
	connectivity.Hongkong,
	connectivity.APSouthEast1,
}

func TestAccAliCloudSLBListener_http_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"backend_port":              "80",
					"frontend_port":             "80",
					"protocol":                  "http",
					"bandwidth":                 "10",
					"sticky_session":            "on",
					"sticky_session_type":       "insert",
					"cookie_timeout":            "86400",
					"cookie":                    "testslblistenercookie",
					"health_check":              "on",
					"health_check_domain":       "ali.com",
					"health_check_uri":          "/cons",
					"health_check_connect_port": "20",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "5",
					"health_check_http_code":    "http_2xx,http_3xx",
					"x_forwarded_for": []map[string]interface{}{
						{
							"retrive_slb_ip": "true",
							"retrive_slb_id": "true",
						},
					},
					"acl_status":      "on",
					"acl_type":        "white",
					"acl_id":          "${alicloud_slb_acl.default.id}",
					"request_timeout": "80",
					"idle_timeout":    "30",
					"description":     name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":                    CHECKSET,
						"backend_port":                        "80",
						"frontend_port":                       "80",
						"protocol":                            "http",
						"bandwidth":                           "10",
						"scheduler":                           string(slb.WRRScheduler),
						"sticky_session":                      string(slb.OnFlag),
						"sticky_session_type":                 string(slb.InsertStickySessionType),
						"cookie_timeout":                      "86400",
						"health_check":                        "on",
						"health_check_uri":                    "/cons",
						"health_check_domain":                 "ali.com",
						"health_check_connect_port":           "20",
						"healthy_threshold":                   "8",
						"unhealthy_threshold":                 "8",
						"health_check_timeout":                "8",
						"health_check_interval":               "5",
						"health_check_http_code":              string(slb.HTTP_2XX) + "," + string(slb.HTTP_3XX),
						"x_forwarded_for.0.retrive_client_ip": "true",
						"x_forwarded_for.0.retrive_slb_ip":    "true",
						"x_forwarded_for.0.retrive_slb_id":    "true",
						"x_forwarded_for.0.retrive_slb_proto": "false",
						"acl_status":                          "on",
						"acl_type":                            string(slb.AclTypeWhite),
						"acl_id":                              CHECKSET,
						"gzip":                                "true",
						"idle_timeout":                        "30",
						"request_timeout":                     "80",
						"description":                         name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth": "15",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": "15",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": string(slb.WLCScheduler),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": string(slb.WLCScheduler),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cookie_timeout": "80000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cookie_timeout": "80000",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_uri": "/con",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_uri": "/con",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_domain": "al.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_domain": "al.com",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_connect_port": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_connect_port": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"unhealthy_threshold": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"unhealthy_threshold": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_timeout": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_timeout": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval": "4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval": "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gzip": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gzip": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"idle_timeout": "40",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"idle_timeout": "40",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"request_timeout": "90",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"request_timeout": "90",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check": "off",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_status": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_status": "off",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session_type": string(slb.ServerStickySessionType),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_type": string(slb.ServerStickySessionType),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": string(slb.RRScheduler),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": string(slb.RRScheduler),
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_Forward(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerForwardConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccSlbListenerHttpForward)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id": "${alicloud_slb_load_balancer.default.id}",
					"frontend_port":    "80",
					"protocol":         "http",
					"listener_forward": "on",
					"forward_port":     "${alicloud_slb_listener.default-1.frontend_port}",
					"acl_status":       "on",
					"acl_type":         "white",
					"acl_ids":          "${alicloud_slb_acl.acl.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":          CHECKSET,
						"frontend_port":             "80",
						"protocol":                  "http",
						"listener_forward":          "on",
						"forward_port":              "443",
						"bandwidth":                 NOSET,
						"scheduler":                 string(slb.WRRScheduler),
						"sticky_session":            NOSET,
						"sticky_session_type":       NOSET,
						"cookie_timeout":            NOSET,
						"health_check":              NOSET,
						"health_check_uri":          NOSET,
						"health_check_domain":       NOSET,
						"health_check_connect_port": NOSET,
						"healthy_threshold":         "3",
						"unhealthy_threshold":       "3",
						"health_check_timeout":      "5",
						"health_check_interval":     "2",
						"acl_status":                "on",
						"acl_type":                  string(slb.AclTypeWhite),
						"acl_ids.#":                 "3",
						"gzip":                      NOSET,
						"idle_timeout":              NOSET,
						"request_timeout":           NOSET,
						"health_check_http_code":    NOSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_same_port(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerSamePort%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccSlbListenerSamePort)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id": "${alicloud_slb_load_balancer.default.id}",
					"frontend_port":    "80",
					"protocol":         "tcp",
					"bandwidth":        "10",
					"backend_port":     "80",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id": CHECKSET,
						"frontend_port":    "80",
						"protocol":         "tcp",
						"bandwidth":        "10",
						"backend_port":     "80",
					}),
				),
			},
		},
	})
}

func testAccCheckSlbListenerDescribeEvidence(t *testing.T, resourceId, phase string, expected map[string]interface{}, absent ...string) resource.TestCheckFunc {
	t.Helper()
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource %s", resourceId)
		}
		object, err := slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient)).DescribeSlbListener(rs.Primary.ID)
		if err != nil {
			return err
		}
		requestId, ok := object["RequestId"].(string)
		if !ok || requestId == "" {
			return fmt.Errorf("Describe response for %s has no RequestId", phase)
		}
		for key, want := range expected {
			got, ok := object[key]
			if !ok || fmt.Sprint(got) != fmt.Sprint(want) {
				return fmt.Errorf("Describe response for %s field %s: got %v (present=%t), want %v", phase, key, got, ok, want)
			}
		}
		for _, key := range absent {
			if got, ok := object[key]; ok {
				return fmt.Errorf("Describe response for %s unexpectedly contains %s=%v", phase, key, got)
			}
		}
		payload, err := json.Marshal(object)
		if err != nil {
			return err
		}
		fmt.Printf("SLB_LISTENER_DESCRIBE_EVIDENCE phase=%q listener_id=%q request_id=%q response=%s\n", phase, rs.Primary.ID, requestId, payload)
		return nil
	}
}

func TestAccAliCloudSLBListener_https_update(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbHTTPSListenerCertificateUpdateDependence)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, slbListenerXForwardedPortRegions)
		},
		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"backend_port":              "80",
					"frontend_port":             "80",
					"protocol":                  "https",
					"bandwidth":                 "10",
					"sticky_session":            "on",
					"sticky_session_type":       "insert",
					"cookie_timeout":            "86400",
					"cookie":                    "testslblistenercookie",
					"health_check":              "on",
					"health_check_uri":          "/cons",
					"health_check_domain":       "internal-health-check",
					"health_check_connect_port": "20",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "5",
					"health_check_http_code":    "http_2xx,http_3xx",
					"x_forwarded_for": []map[string]interface{}{
						{
							"retrive_slb_ip":          "true",
							"retrive_slb_id":          "true",
							"retrive_slb_port":        "true",
							"retrive_client_src_port": "true",
						},
					},
					"request_timeout":       "80",
					"idle_timeout":          "30",
					"enable_http2":          "on",
					"tls_cipher_policy":     "tls_cipher_policy_1_2",
					"server_certificate_id": "${alicloud_slb_server_certificate.default.id}",
					"ca_certificate_id":     "${alicloud_slb_ca_certificate.default.id}",
					"description":           name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":                   CHECKSET,
						"frontend_port":                      "80",
						"backend_port":                       "80",
						"protocol":                           "https",
						"bandwidth":                          "10",
						"scheduler":                          string(slb.WRRScheduler),
						"sticky_session":                     string(slb.OnFlag),
						"sticky_session_type":                string(slb.InsertStickySessionType),
						"cookie_timeout":                     "86400",
						"health_check":                       "on",
						"health_check_connect_port":          "20",
						"health_check_domain":                "internal-health-check",
						"healthy_threshold":                  "8",
						"unhealthy_threshold":                "8",
						"health_check_timeout":               "8",
						"health_check_interval":              "5",
						"gzip":                               "true",
						"idle_timeout":                       "30",
						"request_timeout":                    "80",
						"health_check_http_code":             string(slb.HTTP_2XX) + "," + string(slb.HTTP_3XX),
						"server_certificate_id":              CHECKSET,
						"ca_certificate_id":                  CHECKSET,
						"enable_http2":                       "on",
						"x_forwarded_for.#":                  "1",
						"x_forwarded_for.0.retrive_slb_port": "true",
						"x_forwarded_for.0.retrive_client_src_port": "true",
						"tls_cipher_policy":                         "tls_cipher_policy_1_2",
						"description":                               name,
					}),
					testAccCheckSlbListenerDescribeEvidence(t, resourceId, "https-insert", map[string]interface{}{
						"StickySessionType": "insert",
						"CookieTimeout":     86400,
					}, "Cookie"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "cookie"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session_type": string(slb.ServerStickySessionType),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_type": string(slb.ServerStickySessionType),
						"cookie":              "testslblistenercookie",
					}),
					testAccCheckSlbListenerDescribeEvidence(t, resourceId, "https-server", map[string]interface{}{
						"StickySessionType": "server",
						"Cookie":            "testslblistenercookie",
					}, "CookieTimeout"),
				),
			},
			{
				// Verify the server-type update on its own before changing the cookie.
				// CookieTimeout is not returned while StickySessionType is server.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "cookie_timeout"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cookie": "testslblistenercookie2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cookie": "testslblistenercookie2",
					}),
				),
			},
			{
				// DescribeLoadBalancerHTTPSListenerAttribute does not return CookieTimeout
				// while StickySessionType is server, so the imported state cannot carry the
				// insert-type value configured earlier.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "cookie_timeout"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session_type": string(slb.InsertStickySessionType),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session_type": string(slb.InsertStickySessionType),
					}),
				),
			},
			{
				// DescribeLoadBalancerHTTPSListenerAttribute only returns Cookie while
				// StickySessionType is server, so the imported state cannot carry the
				// value observed during the server-type steps.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "cookie"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_http2": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_http2": "off",
					}),
				),
			},
			{
				// Cookie is only returned by the Describe API while StickySessionType is
				// server; insert-type imports cannot carry the value kept in state.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "cookie"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_certificate_id": "${alicloud_slb_server_certificate.default2.id}",
					"ca_certificate_id":     "${alicloud_slb_ca_certificate.default2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_certificate_id": CHECKSET,
						"ca_certificate_id":     CHECKSET,
					}),
					testAccCheckSlbListenerCertificateSwitched(resourceId, "server_certificate_id", "alicloud_slb_server_certificate.default2", "alicloud_slb_server_certificate.default"),
					testAccCheckSlbListenerCertificateSwitched(resourceId, "ca_certificate_id", "alicloud_slb_ca_certificate.default2", "alicloud_slb_ca_certificate.default"),
				),
			},
			{
				// Cookie is only returned by the Describe API while StickySessionType is
				// server; insert-type imports cannot carry the value kept in state.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "cookie"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"x_forwarded_for": []map[string]interface{}{
						{
							"retrive_slb_ip":          "true",
							"retrive_slb_id":          "true",
							"retrive_slb_port":        "false",
							"retrive_client_src_port": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"x_forwarded_for.0.retrive_slb_port":        "false",
						"x_forwarded_for.0.retrive_client_src_port": "false",
					}),
				),
			},
			{
				// Cookie is only returned by the Describe API while StickySessionType is
				// server; insert-type imports cannot carry the value kept in state.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "cookie"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tls_cipher_policy": "tls_cipher_policy_1_1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tls_cipher_policy": "tls_cipher_policy_1_1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scheduler": string(slb.WLCScheduler),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scheduler": string(slb.WLCScheduler),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cookie_timeout": "80000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cookie_timeout": "80000",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_uri": "/con",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_uri": "/con",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_connect_port": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_connect_port": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"unhealthy_threshold": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"unhealthy_threshold": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_timeout": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_timeout": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval": "4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval": "4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gzip": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gzip": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"idle_timeout": "40",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"idle_timeout": "40",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"request_timeout": "90",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"request_timeout": "90",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check": "off",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth": "15",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": "15",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_status": "on",
					"acl_type":   "white",
					"acl_id":     "${alicloud_slb_acl.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_status": "on",
						"acl_type":   string(slb.AclTypeWhite),
						"acl_id":     CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_id": "${alicloud_slb_acl.acl.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_id": CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_status": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_status":          "off",
						"health_check_domain": "internal-health-check",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"sticky_session": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"sticky_session": "off",
					}),
				),
			},
			{
				// Describe omits disabled-feature attributes; acl_id also ignores its acl_ids flatmap keys.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"delete_protection_validation", "cookie",
					"acl_id", "acl_type",
					"health_check_connect_port", "health_check_domain", "health_check_http_code",
					"health_check_interval", "health_check_method", "health_check_timeout",
					"health_check_uri", "healthy_threshold", "unhealthy_threshold", "sticky_session_type",
				},
			},
		},
	})
}

func TestAccAliCloudSLBListener_tcp_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"frontend_port":             "22",
					"backend_port":              "22",
					"protocol":                  "tcp",
					"scheduler":                 string(slb.WRRScheduler),
					"bandwidth":                 "10",
					"acl_status":                "on",
					"acl_type":                  string(slb.AclTypeBlack),
					"acl_id":                    "${alicloud_slb_acl.default.id}",
					"persistence_timeout":       "3600",
					"health_check_type":         string(slb.HTTPHealthCheckType),
					"health_check_domain":       "",
					"health_check_uri":          "/console",
					"health_check_connect_port": "20",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "5",
					"health_check_http_code":    string(slb.HTTP_2XX),
					"established_timeout":       "600",
					"description":               name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":          CHECKSET,
						"frontend_port":             "22",
						"backend_port":              "22",
						"protocol":                  "tcp",
						"scheduler":                 string(slb.WRRScheduler),
						"bandwidth":                 "10",
						"acl_status":                "on",
						"acl_type":                  string(slb.AclTypeBlack),
						"acl_id":                    CHECKSET,
						"persistence_timeout":       "3600",
						"health_check_type":         string(slb.HTTPHealthCheckType),
						"health_check_domain":       "",
						"health_check_uri":          "/console",
						"health_check_connect_port": "20",
						"healthy_threshold":         "8",
						"unhealthy_threshold":       "8",
						"health_check_timeout":      "8",
						"health_check_interval":     "5",
						"health_check_http_code":    string(slb.HTTP_2XX),
						"established_timeout":       "600",
						"description":               name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"persistence_timeout": "3000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"persistence_timeout": "3000",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_uri": "/cn",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_uri": "/cn",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_http_code": string(slb.HTTP_2XX) + "," + string(slb.HTTP_3XX),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_http_code": string(slb.HTTP_2XX) + "," + string(slb.HTTP_3XX),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_type": string(slb.TCPHealthCheckType),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_type":      string(slb.TCPHealthCheckType),
						"health_check_http_code": "",
						"health_check_uri":       "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"established_timeout": "500",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"established_timeout": "500",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_connect_port": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_connect_port": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"unhealthy_threshold": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"unhealthy_threshold": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_timeout": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_timeout": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval": "4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval": "4",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_tcp_server_group(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerServerGroupConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.Beijing})
			acctest.PreCheck(t)
		},
		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"frontend_port":             "22",
					"protocol":                  "tcp",
					"backend_port":              "22",
					"bandwidth":                 "10",
					"persistence_timeout":       "3600",
					"health_check_type":         "http",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "5",
					"health_check_http_code":    "http_2xx",
					"health_check_connect_port": "20",
					"health_check_uri":          "/console",
					"established_timeout":       "600",
					"server_group_id":           "${alicloud_slb_server_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":          CHECKSET,
						"frontend_port":             "22",
						"backend_port":              "22",
						"protocol":                  "tcp",
						"bandwidth":                 "10",
						"persistence_timeout":       "3600",
						"health_check_type":         "http",
						"healthy_threshold":         "8",
						"unhealthy_threshold":       "8",
						"health_check_timeout":      "8",
						"health_check_interval":     "5",
						"health_check_http_code":    "http_2xx",
						"health_check_connect_port": "20",
						"health_check_uri":          "/console",
						"established_timeout":       "600",
						"server_group_id":           CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"server_group_id": "",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"server_group_id": "",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"master_slave_server_group_id": "${alicloud_slb_master_slave_server_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"master_slave_server_group_id": CHECKSET,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_udp_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"backend_port":              "2001",
					"frontend_port":             "2001",
					"protocol":                  "udp",
					"bandwidth":                 "10",
					"scheduler":                 string(slb.WRRScheduler),
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "4",
					"persistence_timeout":       "3600",
					"health_check_connect_port": "20",
					"acl_status":                "on",
					"acl_type":                  string(slb.AclTypeBlack),
					"acl_id":                    "${alicloud_slb_acl.default.id}",
					"description":               name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(
						map[string]string{
							"load_balancer_id":          CHECKSET,
							"backend_port":              "2001",
							"frontend_port":             "2001",
							"protocol":                  "udp",
							"bandwidth":                 "10",
							"scheduler":                 string(slb.WRRScheduler),
							"healthy_threshold":         "8",
							"unhealthy_threshold":       "8",
							"health_check_timeout":      "8",
							"health_check_interval":     "4",
							"persistence_timeout":       "3600",
							"health_check_connect_port": "20",
							"acl_status":                "on",
							"acl_type":                  string(slb.AclTypeBlack),
							"acl_id":                    CHECKSET,
							"description":               name,
						}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_connect_port": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_connect_port": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"healthy_threshold": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"healthy_threshold": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"unhealthy_threshold": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"unhealthy_threshold": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_timeout": "9",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_timeout": "9",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_interval": "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_interval": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"persistence_timeout": "3000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"persistence_timeout": "3000",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth": "15",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": "15",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_http_healcheckmethod(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, connectivity.HttpHttpsHealthCheckMehtodSupportedRegions)
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"backend_port":              "80",
					"frontend_port":             "80",
					"protocol":                  "http",
					"bandwidth":                 "10",
					"sticky_session":            "on",
					"sticky_session_type":       "insert",
					"cookie_timeout":            "86400",
					"cookie":                    "testslblistenercookie",
					"health_check":              "on",
					"health_check_domain":       "ali.com",
					"health_check_method":       "head",
					"health_check_uri":          "/cons",
					"health_check_connect_port": "20",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "5",
					"health_check_http_code":    "http_2xx,http_3xx",
					"x_forwarded_for": []map[string]interface{}{
						{
							"retrive_slb_ip": "true",
							"retrive_slb_id": "true",
						},
					},
					"acl_status":      "on",
					"acl_type":        "white",
					"acl_id":          "${alicloud_slb_acl.default.id}",
					"request_timeout": "80",
					"idle_timeout":    "30",
					"description":     name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":                    CHECKSET,
						"backend_port":                        "80",
						"frontend_port":                       "80",
						"protocol":                            "http",
						"bandwidth":                           "10",
						"scheduler":                           string(slb.WRRScheduler),
						"sticky_session":                      string(slb.OnFlag),
						"sticky_session_type":                 string(slb.InsertStickySessionType),
						"cookie_timeout":                      "86400",
						"health_check":                        "on",
						"health_check_uri":                    "/cons",
						"health_check_domain":                 "ali.com",
						"health_check_method":                 "head",
						"health_check_connect_port":           "20",
						"healthy_threshold":                   "8",
						"unhealthy_threshold":                 "8",
						"health_check_timeout":                "8",
						"health_check_interval":               "5",
						"health_check_http_code":              string(slb.HTTP_2XX) + "," + string(slb.HTTP_3XX),
						"x_forwarded_for.0.retrive_client_ip": "true",
						"x_forwarded_for.0.retrive_slb_ip":    "true",
						"x_forwarded_for.0.retrive_slb_id":    "true",
						"x_forwarded_for.0.retrive_slb_proto": "false",
						"acl_status":                          "on",
						"acl_type":                            string(slb.AclTypeWhite),
						"acl_id":                              CHECKSET,
						"gzip":                                "true",
						"idle_timeout":                        "30",
						"request_timeout":                     "80",
						"description":                         name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_method": "get",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_method": "get",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_https_healcheckmethod(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbHTTPSListenerConfigDependence)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, connectivity.HttpHttpsHealthCheckMehtodSupportedRegions)
			acctest.PreCheck(t)
		},
		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"backend_port":              "80",
					"frontend_port":             "80",
					"protocol":                  "https",
					"bandwidth":                 "10",
					"sticky_session":            "on",
					"sticky_session_type":       "insert",
					"cookie_timeout":            "86400",
					"cookie":                    "testslblistenercookie",
					"health_check":              "on",
					"health_check_uri":          "/cons",
					"health_check_method":       "head",
					"health_check_connect_port": "20",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "5",
					"health_check_http_code":    "http_2xx,http_3xx",
					"x_forwarded_for": []map[string]interface{}{
						{
							"retrive_slb_ip": "true",
							"retrive_slb_id": "true",
						},
					},
					"request_timeout":       "80",
					"idle_timeout":          "30",
					"enable_http2":          "on",
					"tls_cipher_policy":     "tls_cipher_policy_1_2",
					"server_certificate_id": "${alicloud_slb_server_certificate.default.id}",
					"description":           name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":          CHECKSET,
						"frontend_port":             "80",
						"backend_port":              "80",
						"protocol":                  "https",
						"bandwidth":                 "10",
						"scheduler":                 string(slb.WRRScheduler),
						"sticky_session":            string(slb.OnFlag),
						"sticky_session_type":       string(slb.InsertStickySessionType),
						"cookie_timeout":            "86400",
						"health_check":              "on",
						"health_check_method":       "head",
						"health_check_connect_port": "20",
						"healthy_threshold":         "8",
						"unhealthy_threshold":       "8",
						"health_check_timeout":      "8",
						"health_check_interval":     "5",
						"gzip":                      "true",
						"idle_timeout":              "30",
						"request_timeout":           "80",
						"health_check_http_code":    string(slb.HTTP_2XX) + "," + string(slb.HTTP_3XX),
						"server_certificate_id":     CHECKSET,
						"enable_http2":              "on",
						"x_forwarded_for.#":         "1",
						"tls_cipher_policy":         "tls_cipher_policy_1_2",
						"description":               name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_method": "get",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_method": "get",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_status": "on",
					"acl_type":   "white",
					"acl_ids":    "${alicloud_slb_acl.acl.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_status": "on",
						"acl_type":   string(slb.AclTypeWhite),
						"acl_ids.#":  "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_ids": []string{"${alicloud_slb_acl.acl.0.id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_ids": "${alicloud_slb_acl.acl.*.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_ids.#": "3",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_tcp_ProxyProtocolV2Enabled(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"frontend_port":             "22",
					"backend_port":              "22",
					"protocol":                  "tcp",
					"scheduler":                 string(slb.WRRScheduler),
					"bandwidth":                 "10",
					"acl_status":                "on",
					"acl_type":                  string(slb.AclTypeBlack),
					"acl_id":                    "${alicloud_slb_acl.default.id}",
					"persistence_timeout":       "3600",
					"health_check_type":         string(slb.HTTPHealthCheckType),
					"health_check_domain":       "",
					"health_check_uri":          "/console",
					"health_check_connect_port": "20",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "5",
					"health_check_http_code":    string(slb.HTTP_2XX),
					"established_timeout":       "600",
					"description":               name,
					"proxy_protocol_v2_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":          CHECKSET,
						"frontend_port":             "22",
						"backend_port":              "22",
						"protocol":                  "tcp",
						"scheduler":                 string(slb.WRRScheduler),
						"bandwidth":                 "10",
						"acl_status":                "on",
						"acl_type":                  string(slb.AclTypeBlack),
						"acl_id":                    CHECKSET,
						"persistence_timeout":       "3600",
						"health_check_type":         string(slb.HTTPHealthCheckType),
						"health_check_domain":       "",
						"health_check_uri":          "/console",
						"health_check_connect_port": "20",
						"healthy_threshold":         "8",
						"unhealthy_threshold":       "8",
						"health_check_timeout":      "8",
						"health_check_interval":     "5",
						"health_check_http_code":    string(slb.HTTP_2XX),
						"established_timeout":       "600",
						"description":               name,
						"proxy_protocol_v2_enabled": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_v2_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proxy_protocol_v2_enabled": "false",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_udp_ProxyProtocolV2Enabled(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"backend_port":              "2001",
					"frontend_port":             "2001",
					"protocol":                  "udp",
					"bandwidth":                 "10",
					"scheduler":                 string(slb.WRRScheduler),
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "4",
					"persistence_timeout":       "3600",
					"health_check_connect_port": "20",
					"acl_status":                "on",
					"acl_type":                  string(slb.AclTypeBlack),
					"acl_id":                    "${alicloud_slb_acl.default.id}",
					"description":               name,
					"proxy_protocol_v2_enabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(
						map[string]string{
							"load_balancer_id":          CHECKSET,
							"backend_port":              "2001",
							"frontend_port":             "2001",
							"protocol":                  "udp",
							"bandwidth":                 "10",
							"scheduler":                 string(slb.WRRScheduler),
							"healthy_threshold":         "8",
							"unhealthy_threshold":       "8",
							"health_check_timeout":      "8",
							"health_check_interval":     "4",
							"persistence_timeout":       "3600",
							"health_check_connect_port": "20",
							"acl_status":                "on",
							"acl_type":                  string(slb.AclTypeBlack),
							"acl_id":                    CHECKSET,
							"description":               name,
							"proxy_protocol_v2_enabled": "true",
						}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"proxy_protocol_v2_enabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"proxy_protocol_v2_enabled": "false",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudSLBListener_http_xforwardedfor(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, slbListenerXForwardedPortRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"backend_port":              "80",
					"frontend_port":             "80",
					"protocol":                  "http",
					"bandwidth":                 "10",
					"health_check":              "on",
					"health_check_uri":          "/cons",
					"health_check_connect_port": "20",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "5",
					"x_forwarded_for": []map[string]interface{}{
						{
							"retrive_slb_ip":          "true",
							"retrive_slb_id":          "true",
							"retrive_slb_proto":       "true",
							"retrive_slb_port":        "true",
							"retrive_client_src_port": "true",
						},
					},
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":                          CHECKSET,
						"backend_port":                              "80",
						"frontend_port":                             "80",
						"protocol":                                  "http",
						"bandwidth":                                 "10",
						"health_check":                              "on",
						"x_forwarded_for.0.retrive_slb_ip":          "true",
						"x_forwarded_for.0.retrive_slb_id":          "true",
						"x_forwarded_for.0.retrive_slb_proto":       "true",
						"x_forwarded_for.0.retrive_slb_port":        "true",
						"x_forwarded_for.0.retrive_client_src_port": "true",
						"description":                               name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"x_forwarded_for": []map[string]interface{}{
						{
							"retrive_slb_ip":          "false",
							"retrive_slb_id":          "false",
							"retrive_slb_proto":       "false",
							"retrive_slb_port":        "false",
							"retrive_client_src_port": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"x_forwarded_for.0.retrive_slb_ip":          "false",
						"x_forwarded_for.0.retrive_slb_id":          "false",
						"x_forwarded_for.0.retrive_slb_proto":       "false",
						"x_forwarded_for.0.retrive_slb_port":        "false",
						"x_forwarded_for.0.retrive_client_src_port": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func TestAccAliCloudSLBListener_tcp_ConnectionDrain(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":             "${alicloud_slb_load_balancer.default.id}",
					"backend_port":                 "22",
					"frontend_port":                "22",
					"protocol":                     "tcp",
					"bandwidth":                    "10",
					"established_timeout":          "600",
					"connection_drain_timeout":     "300",
					"syn_proxy":                    "enable",
					"description":                  name,
					"delete_protection_validation": false,
				}),
				ExpectError: regexp.MustCompile("connection_drain,connection_drain_timeout"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain":             "on",
					"connection_drain_timeout":     "300",
					"syn_proxy":                    "enable",
					"description":                  name,
					"delete_protection_validation": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id":         CHECKSET,
						"backend_port":             "22",
						"frontend_port":            "22",
						"protocol":                 "tcp",
						"bandwidth":                "10",
						"established_timeout":      "600",
						"connection_drain":         "on",
						"connection_drain_timeout": "300",
						"syn_proxy":                "enable",
						"description":              name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain":         REMOVEKEY,
					"connection_drain_timeout": "600",
					"syn_proxy":                "disable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain":         "on",
						"connection_drain_timeout": "600",
						"syn_proxy":                "disable",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain_timeout": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain":         "on",
						"connection_drain_timeout": "600",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_drain": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_drain": "off",
					}),
				),
			},
			{
				// Verify the drain-off update on its own before removing syn_proxy.
				// ConnectionDrainTimeout is not returned while ConnectionDrain is off.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "connection_drain_timeout"},
			},
			{
				// syn_proxy is Optional+Computed, so removing it from the configuration
				// keeps the last value applied to the listener.
				Config: testAccConfig(map[string]interface{}{
					"syn_proxy": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"syn_proxy":        "disable",
						"connection_drain": "off",
					}),
				),
			},
			{
				// DescribeLoadBalancerTCPListenerAttribute only returns ConnectionDrainTimeout
				// when ConnectionDrain is on, so the imported state cannot carry the value
				// configured before drain was turned off.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation", "connection_drain_timeout"},
			},
		},
	})
}

func TestAccAliCloudSLBListener_udp_HealthCheck(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_listener.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeSlbListener")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testAccSlbListenerConfigSpot%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceSlbListenerConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckSlbListenerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_id":          "${alicloud_slb_load_balancer.default.id}",
					"backend_port":              "2001",
					"frontend_port":             "2001",
					"protocol":                  "udp",
					"bandwidth":                 "10",
					"healthy_threshold":         "8",
					"unhealthy_threshold":       "8",
					"health_check_timeout":      "8",
					"health_check_interval":     "4",
					"health_check_connect_port": "20",
					"health_check_req":          "hello",
					"health_check_exp":          "ok",
					"description":               name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_id": CHECKSET,
						"backend_port":     "2001",
						"frontend_port":    "2001",
						"protocol":         "udp",
						"bandwidth":        "10",
						"health_check_req": "hello",
						"health_check_exp": "ok",
						"description":      name,
					}),
					testAccCheckSlbListenerDescribeEvidence(t, resourceId, "udp-create", map[string]interface{}{
						"HealthCheckReq": "hello",
						"HealthCheckExp": "ok",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_req": "world",
					"health_check_exp": "done",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_req": "world",
						"health_check_exp": "done",
					}),
					testAccCheckSlbListenerDescribeEvidence(t, resourceId, "udp-update", map[string]interface{}{
						"HealthCheckReq": "world",
						"HealthCheckExp": "done",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_req": REMOVEKEY,
					"health_check_exp": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_req": "world",
						"health_check_exp": "done",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"delete_protection_validation"},
			},
		},
	})
}

func testAccSlbListenerHttpForward(name string) string {
	return fmt.Sprintf(`
	%s
	resource "alicloud_slb_listener" "default-1" {
		load_balancer_id = "${alicloud_slb_load_balancer.default.id}"
		backend_port = 80
		frontend_port = 443
		protocol = "https"
		sticky_session = "off"
		health_check = "on"
		health_check_uri = "/cons"
		health_check_connect_port = 20
		healthy_threshold = 8
		unhealthy_threshold = 8
		health_check_timeout = 8
		health_check_interval = 5
		health_check_http_code = "http_2xx,http_3xx"
		bandwidth = 10
		server_certificate_id= "${alicloud_slb_server_certificate.default.id}"
	}
	`, resourceSlbHTTPSListenerConfigDependence(name))
}

func testAccSlbListenerSamePort(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}
	resource "alicloud_slb_listener" "default-1" {
		load_balancer_id = "${alicloud_slb_load_balancer.default.id}"
		frontend_port = 80
		protocol = "udp"
		bandwidth = "10"
		backend_port = 80
	}`, SlbListenerCommonTestCase, name)
}

func resourceSlbListenerConfigDependence(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}
	`, SlbListenerCommonTestCase, name)
}

func resourceSlbListenerServerGroupConfigDependence(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}
	`, SlbListenerVserverCommonTestCase, name)
}

// Use an internal load balancer to isolate ACL convergence from public-network automation.
const slbListenerInternalCommonTestCase = `
variable "ip_version" {
  default = "ipv4"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
resource "alicloud_vpc" "default" {
  vpc_name   = "${var.name}"
  cidr_block = "192.168.0.0/16"
}
resource "alicloud_vswitch" "default" {
  vswitch_name = "${var.name}"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}
resource "alicloud_slb_load_balancer" "default" {
  load_balancer_name = "${var.name}"
  address_type       = "intranet"
  vswitch_id         = alicloud_vswitch.default.id
  load_balancer_spec = "slb.s1.small"
}
resource "alicloud_slb_acl" "default" {
  name       = "${var.name}"
  ip_version = "${var.ip_version}"
  entry_list {
    entry   = "10.10.10.0/24"
    comment = "first"
  }
  entry_list {
    entry   = "168.10.10.0/24"
    comment = "second"
  }
}
`

func resourceSlbHTTPSListenerConfigDependence(name string) string {
	return resourceSlbHTTPSListenerConfigDependenceWithBase(name, SlbListenerCommonTestCase)
}

func resourceSlbHTTPSListenerConfigDependenceWithBase(name, base string) string {
	return fmt.Sprintf(`
	%s
    variable "name" {
		default = "%s"
	}

    resource "alicloud_slb_ca_certificate" "default" {
	  ca_certificate_name           = "${var.name}"
	  ca_certificate = "-----BEGIN CERTIFICATE-----\nMIIDRjCCAq+gAwIBAgIJAJn3ox4K13PoMA0GCSqGSIb3DQEBBQUAMHYxCzAJBgNV\nBAYTAkNOMQswCQYDVQQIEwJCSjELMAkGA1UEBxMCQkoxDDAKBgNVBAoTA0FMSTEP\nMA0GA1UECxMGQUxJWVVOMQ0wCwYDVQQDEwR0ZXN0MR8wHQYJKoZIhvcNAQkBFhB0\nZXN0QGhvdG1haWwuY29tMB4XDTE0MTEyNDA2MDQyNVoXDTI0MTEyMTA2MDQyNVow\ndjELMAkGA1UEBhMCQ04xCzAJBgNVBAgTAkJKMQswCQYDVQQHEwJCSjEMMAoGA1UE\nChMDQUxJMQ8wDQYDVQQLEwZBTElZVU4xDTALBgNVBAMTBHRlc3QxHzAdBgkqhkiG\n9w0BCQEWEHRlc3RAaG90bWFpbC5jb20wgZ8wDQYJKoZIhvcNAQEBBQADgY0AMIGJ\nAoGBAM7SS3e9+Nj0HKAsRuIDNSsS3UK6b+62YQb2uuhKrp1HMrOx61WSDR2qkAnB\ncoG00Uz38EE+9DLYNUVQBK7aSgLP5M1Ak4wr4GqGyCgjejzzh3DshUzLCCy2rook\nKOyRTlPX+Q5l7rE1fcSNzgepcae5i2sE1XXXzLRIDIvQxcspAgMBAAGjgdswgdgw\nHQYDVR0OBBYEFBdy+OuMsvbkV7R14f0OyoLoh2z4MIGoBgNVHSMEgaAwgZ2AFBdy\n+OuMsvbkV7R14f0OyoLoh2z4oXqkeDB2MQswCQYDVQQGEwJDTjELMAkGA1UECBMC\nQkoxCzAJBgNVBAcTAkJKMQwwCgYDVQQKEwNBTEkxDzANBgNVBAsTBkFMSVlVTjEN\nMAsGA1UEAxMEdGVzdDEfMB0GCSqGSIb3DQEJARYQdGVzdEBob3RtYWlsLmNvbYIJ\nAJn3ox4K13PoMAwGA1UdEwQFMAMBAf8wDQYJKoZIhvcNAQEFBQADgYEAY7KOsnyT\ncQzfhiiG7ASjiPakw5wXoycHt5GCvLG5htp2TKVzgv9QTliA3gtfv6oV4zRZx7X1\nOfi6hVgErtHaXJheuPVeW6eAW8mHBoEfvDAfU3y9waYrtUevSl07643bzKL6v+Qd\nDUBTxOAvSYfXTtI90EAxEG/bJJyOm5LqoiA=\n-----END CERTIFICATE-----"
    }
    resource "alicloud_slb_server_certificate" "default" {
		name = "${var.name}"
		server_certificate = "-----BEGIN CERTIFICATE-----\nMIIDRjCCAq+gAwIBAgIJAJn3ox4K13PoMA0GCSqGSIb3DQEBBQUAMHYxCzAJBgNV\nBAYTAkNOMQswCQYDVQQIEwJCSjELMAkGA1UEBxMCQkoxDDAKBgNVBAoTA0FMSTEP\nMA0GA1UECxMGQUxJWVVOMQ0wCwYDVQQDEwR0ZXN0MR8wHQYJKoZIhvcNAQkBFhB0\nZXN0QGhvdG1haWwuY29tMB4XDTE0MTEyNDA2MDQyNVoXDTI0MTEyMTA2MDQyNVow\ndjELMAkGA1UEBhMCQ04xCzAJBgNVBAgTAkJKMQswCQYDVQQHEwJCSjEMMAoGA1UE\nChMDQUxJMQ8wDQYDVQQLEwZBTElZVU4xDTALBgNVBAMTBHRlc3QxHzAdBgkqhkiG\n9w0BCQEWEHRlc3RAaG90bWFpbC5jb20wgZ8wDQYJKoZIhvcNAQEBBQADgY0AMIGJ\nAoGBAM7SS3e9+Nj0HKAsRuIDNSsS3UK6b+62YQb2uuhKrp1HMrOx61WSDR2qkAnB\ncoG00Uz38EE+9DLYNUVQBK7aSgLP5M1Ak4wr4GqGyCgjejzzh3DshUzLCCy2rook\nKOyRTlPX+Q5l7rE1fcSNzgepcae5i2sE1XXXzLRIDIvQxcspAgMBAAGjgdswgdgw\nHQYDVR0OBBYEFBdy+OuMsvbkV7R14f0OyoLoh2z4MIGoBgNVHSMEgaAwgZ2AFBdy\n+OuMsvbkV7R14f0OyoLoh2z4oXqkeDB2MQswCQYDVQQGEwJDTjELMAkGA1UECBMC\nQkoxCzAJBgNVBAcTAkJKMQwwCgYDVQQKEwNBTEkxDzANBgNVBAsTBkFMSVlVTjEN\nMAsGA1UEAxMEdGVzdDEfMB0GCSqGSIb3DQEJARYQdGVzdEBob3RtYWlsLmNvbYIJ\nAJn3ox4K13PoMAwGA1UdEwQFMAMBAf8wDQYJKoZIhvcNAQEFBQADgYEAY7KOsnyT\ncQzfhiiG7ASjiPakw5wXoycHt5GCvLG5htp2TKVzgv9QTliA3gtfv6oV4zRZx7X1\nOfi6hVgErtHaXJheuPVeW6eAW8mHBoEfvDAfU3y9waYrtUevSl07643bzKL6v+Qd\nDUBTxOAvSYfXTtI90EAxEG/bJJyOm5LqoiA=\n-----END CERTIFICATE-----"
		private_key = "-----BEGIN RSA PRIVATE KEY-----\nMIICXAIBAAKBgQDO0kt3vfjY9BygLEbiAzUrEt1Cum/utmEG9rroSq6dRzKzsetV\nkg0dqpAJwXKBtNFM9/BBPvQy2DVFUASu2koCz+TNQJOMK+BqhsgoI3o884dw7IVM\nywgstq6KJCjskU5T1/kOZe6xNX3Ejc4HqXGnuYtrBNV118y0SAyL0MXLKQIDAQAB\nAoGAfe3NxbsGKhN42o4bGsKZPQDfeCHMxayGp5bTd10BtQIE/ST4BcJH+ihAS7Bd\n6FwQlKzivNd4GP1MckemklCXfsVckdL94e8ZbJl23GdWul3v8V+KndJHqv5zVJmP\nhwWoKimwIBTb2s0ctVryr2f18N4hhyFw1yGp0VxclGHkjgECQQD9CvllsnOwHpP4\nMdrDHbdb29QrobKyKW8pPcDd+sth+kP6Y8MnCVuAKXCKj5FeIsgVtfluPOsZjPzz\n71QQWS1dAkEA0T0KXO8gaBQwJhIoo/w6hy5JGZnrNSpOPp5xvJuMAafs2eyvmhJm\nEv9SN/Pf2VYa1z6FEnBaLOVD6hf6YQIsPQJAX/CZPoW6dzwgvimo1/GcY6eleiWE\nqygqjWhsh71e/3bz7yuEAnj5yE3t7Zshcp+dXR3xxGo0eSuLfLFxHgGxwQJAAxf8\n9DzQ5NkPkTCJi0sqbl8/03IUKTgT6hcbpWdDXa7m8J3wRr3o5nUB+TPQ5nzAbthM\nzWX931YQeACcwhxvHQJBAN5mTzzJD4w4Ma6YTaNHyXakdYfyAWrOkPIWZxfhMfXe\nDrlNdiysTI4Dd1dLeErVpjsckAaOW/JDG5PCSwkaMxk=\n-----END RSA PRIVATE KEY-----"
	}

resource "alicloud_slb_acl" "acl" {
  count      = 3
  name       = "${var.name}-${count.index}"
  ip_version = "ipv4"
}
	`, base, name)
}

// resourceSlbHTTPSListenerCertificateUpdateDependence extends the HTTPS listener
// dependence with a second CA/server certificate pair so the https_update case can
// exercise certificate replacement with a different certificate ID.
func resourceSlbHTTPSListenerCertificateUpdateDependence(name string) string {
	return fmt.Sprintf(`
	%s
	resource "alicloud_slb_ca_certificate" "default2" {
	  ca_certificate_name = "${var.name}-2"
	  ca_certificate      = alicloud_slb_ca_certificate.default.ca_certificate
	}
	resource "alicloud_slb_server_certificate" "default2" {
	  name               = "${var.name}-2"
	  server_certificate = alicloud_slb_server_certificate.default.server_certificate
	  private_key        = alicloud_slb_server_certificate.default.private_key
	}
	`, resourceSlbHTTPSListenerConfigDependenceWithBase(name, slbListenerInternalCommonTestCase))
}

// testAccCheckSlbListenerCertificateSwitched asserts that the listener attribute
// references the replacement certificate and that the replacement really has a
// different ID from the original certificate.
func testAccCheckSlbListenerCertificateSwitched(resourceId, attrName, newCertResource, oldCertResource string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", resourceId)
		}
		newCert, ok := s.RootModule().Resources[newCertResource]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", newCertResource)
		}
		oldCert, ok := s.RootModule().Resources[oldCertResource]
		if !ok {
			return fmt.Errorf("can't find resource by id: %s", oldCertResource)
		}
		if newCert.Primary.ID == oldCert.Primary.ID {
			return fmt.Errorf("expected %s and %s to have different certificate IDs, both are %s", newCertResource, oldCertResource, newCert.Primary.ID)
		}
		if got := rs.Primary.Attributes[attrName]; got != newCert.Primary.ID {
			return fmt.Errorf("expected %s.%s to be %s, got %s", resourceId, attrName, newCert.Primary.ID, got)
		}
		return nil
	}
}

func testAccCheckSlbListenerDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	slbService := slb.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_slb_listener" {
			continue
		}
		protocol := ""
		port := 0
		var err error
		// Try to find the Slb
		parts := strings.Split(rs.Primary.ID, ":")
		if len(parts) == 3 {
			protocol = parts[1]
			port, err = strconv.Atoi(parts[2])
		} else {
			port, err = strconv.Atoi(parts[1])
		}
		if err != nil {
			return fmt.Errorf("Parsing SlbListener's id got an error: %#v", err)
		}
		loadBalancer, err := slbService.DescribeSlb(parts[0])
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("DescribeLoadBalancerAttribute got an error: %#v", err)
		}
		if len(parts) == 3 {
			for _, portAndProtocol := range loadBalancer.ListenerPortsAndProtocol.ListenerPortAndProtocol {
				if portAndProtocol.ListenerPort == port && portAndProtocol.ListenerProtocol == protocol {
					return fmt.Errorf("SLB listener still exist")
				}
			}
		} else {
			for _, portAndProtocol := range loadBalancer.ListenerPortsAndProtocol.ListenerPortAndProtocol {
				if portAndProtocol.ListenerPort == port {
					return fmt.Errorf("SLB listener still exist")
				}
			}
		}

	}

	return nil
}

// unitTestSlbListenerMock answers the SLB APIs the listener resource uses
// during Create/Update/Read. Only the HTTP boundary is simulated; the real resource
// schema, argument builders, retry and state handling run unchanged.
type unitTestSlbListenerMock struct {
	mu                 sync.Mutex
	aclStatus          string
	listenerProtocol   string
	setErrorCode       string
	actions            []string
	createCalls        []map[string][]string
	createErrorCodes   []string
	setCalls           []map[string][]string
	describeCalls      int
	listenerAttributes map[string]interface{}
}

func (m *unitTestSlbListenerMock) handler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse mock request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		m.actions = append(m.actions, req.Form.Get("Action"))
		w.Header().Set("Content-Type", "application/json")
		switch req.Form.Get("Action") {
		case "CreateLoadBalancerHTTPListener", "CreateLoadBalancerHTTPSListener", "CreateLoadBalancerTCPListener", "CreateLoadBalancerUDPListener":
			m.createCalls = append(m.createCalls, map[string][]string(req.Form))
			code := "InvalidParameter"
			if len(m.createErrorCodes) > 0 {
				code = m.createErrorCodes[0]
				m.createErrorCodes = m.createErrorCodes[1:]
			}
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "unit-test-create-rejected",
				"HostId":    "slb.aliyuncs.com",
				"Code":      code,
				"Message":   "synthetic create rejection after request capture",
			})
			return
		case "DescribeLoadBalancerAttribute":
			protocol := m.listenerProtocol
			if protocol == "" {
				protocol = "http"
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId":          "unit-test-describe-load-balancer",
				"LoadBalancerId":     "lb-unit",
				"LoadBalancerStatus": "active",
				"ListenerPortsAndProtocol": map[string]interface{}{
					"ListenerPortAndProtocol": []interface{}{
						map[string]interface{}{
							"ListenerPort":     80,
							"ListenerProtocol": protocol,
							"ListenerForward":  "off",
							"ForwardPort":      0,
						},
					},
				},
			})
		case "DescribeLoadBalancerHTTPListenerAttribute", "DescribeLoadBalancerHTTPSListenerAttribute":
			m.describeCalls++
			m.writeListenerAttributes(w, map[string]interface{}{
				"RequestId":    "unit-test-describe-listener",
				"ListenerPort": 80,
				"Status":       "running",
				"AclStatus":    m.aclStatus,
				"AclType":      "white",
				"AclId":        "acl-unit",
			})
		case "DescribeLoadBalancerTCPListenerAttribute":
			m.describeCalls++
			m.writeListenerAttributes(w, map[string]interface{}{
				"RequestId":    "unit-test-describe-tcp-listener",
				"ListenerPort": 80,
				"Status":       "running",
			})
		case "DescribeLoadBalancerUDPListenerAttribute":
			m.describeCalls++
			m.writeListenerAttributes(w, map[string]interface{}{
				"RequestId":      "unit-test-describe-udp-listener",
				"ListenerPort":   80,
				"Status":         "running",
				"HealthCheckReq": "remoteReq",
				"HealthCheckExp": "remoteExp",
			})
		case "SetLoadBalancerHTTPListenerAttribute", "SetLoadBalancerHTTPSListenerAttribute", "SetLoadBalancerTCPListenerAttribute", "SetLoadBalancerUDPListenerAttribute":
			m.setCalls = append(m.setCalls, map[string][]string(req.Form))
			if m.setErrorCode != "" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"RequestId": "unit-test-set-rejected",
					"HostId":    "slb.aliyuncs.com",
					"Code":      m.setErrorCode,
					"Message":   "mock rejection",
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"RequestId": "unit-test-set-ok"})
		default:
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "unit-test-unknown-action",
				"Code":      "InvalidAction",
				"Message":   req.Form.Get("Action"),
			})
		}
	}
}

func (m *unitTestSlbListenerMock) writeListenerAttributes(w http.ResponseWriter, attributes map[string]interface{}) {
	for key, value := range m.listenerAttributes {
		attributes[key] = value
	}
	_ = json.NewEncoder(w).Encode(attributes)
}

var (
	unitTestSlbListenerCertOnce sync.Once
	unitTestSlbListenerCert     tls.Certificate
	unitTestSlbListenerCertPEM  []byte
	unitTestSlbListenerCertErr  error
)

// unitTestSlbListenerCertificate returns one process-wide self-signed
// certificate for 127.0.0.1. The listener CommonRequest path pins the scheme to
// HTTPS (BuildSlbCommonRequest), so the mock API must serve TLS; Go's root pool
// is loaded once per process, so every mock server must reuse this certificate.
func unitTestSlbListenerCertificate(t *testing.T) (tls.Certificate, []byte) {
	t.Helper()
	unitTestSlbListenerCertOnce.Do(func() {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			unitTestSlbListenerCertErr = err
			return
		}
		template := &x509.Certificate{
			SerialNumber:          big.NewInt(1),
			Subject:               pkix.Name{CommonName: "unit-test-slb-listener"},
			NotBefore:             time.Now().Add(-time.Hour),
			NotAfter:              time.Now().Add(24 * time.Hour),
			KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
			ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			BasicConstraintsValid: true,
			IsCA:                  true,
			DNSNames:              []string{"localhost"},
			IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
		}
		der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
		if err != nil {
			unitTestSlbListenerCertErr = err
			return
		}
		unitTestSlbListenerCert = tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
		unitTestSlbListenerCertPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	})
	if unitTestSlbListenerCertErr != nil {
		t.Fatalf("build mock TLS certificate: %v", unitTestSlbListenerCertErr)
	}
	return unitTestSlbListenerCert, unitTestSlbListenerCertPEM
}

func newUnitTestSlbListenerClient(t *testing.T, mock *unitTestSlbListenerMock) *connectivity.AliyunClient {
	t.Helper()
	cert, certPEM := unitTestSlbListenerCertificate(t)
	caFile := filepath.Join(t.TempDir(), "unit-test-slb-listener-ca.pem")
	if err := os.WriteFile(caFile, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSL_CERT_FILE", caFile)
	server := httptest.NewUnstartedServer(mock.handler(t))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	server.StartTLS()
	t.Cleanup(server.Close)
	endpoint := server.Listener.Addr().String()
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).SetType("access_key").
		SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("slb", endpoint)
	config := &connectivity.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "HTTPS",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func unitTestSlbListenerChangeData(t *testing.T, config map[string]interface{}, diff map[string]interface{}) *sdkschema.ResourceData {
	t.Helper()
	r := slb.ResourceListener()
	d := sdkschema.TestResourceDataRaw(t, r.Schema, config)
	d.SetId("lb-unit:http:80")
	instanceDiff, err := acctest.NewInstanceDiff("alicloud_slb_listener", config, diff, d.State())
	if err != nil {
		t.Fatal(err)
	}
	d, err = sdkschema.InternalMap(r.Schema).Data(d.State(), instanceDiff)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func unitTestSlbListenerAclConfig(aclStatus string) map[string]interface{} {
	return map[string]interface{}{
		"load_balancer_id": "lb-unit",
		"frontend_port":    80,
		"protocol":         "http",
		"acl_status":       aclStatus,
		"acl_type":         "white",
		"acl_id":           "acl-unit",
	}
}

// TestUnitAliCloudSLBListenerConnectionDrainRequiresTimeoutBeforeCreate pins
// the public Create entry's validation order: the invalid combination returns
// the exact local error before any SLB request or listener ID is produced.
func TestUnitAliCloudSLBListenerConnectionDrainRequiresTimeoutBeforeCreate(t *testing.T) {
	mock := &unitTestSlbListenerMock{}
	client := newUnitTestSlbListenerClient(t, mock)
	r := slb.ResourceListener()
	d := sdkschema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"load_balancer_id": "lb-unit",
		"frontend_port":    80,
		"backend_port":     80,
		"protocol":         "tcp",
		"bandwidth":        10,
		"connection_drain": "on",
	})

	err := r.Create(d, client)
	if err == nil {
		t.Fatal("expected connection_drain without connection_drain_timeout to be rejected")
	}
	want := "'connection_drain_timeout': required field is not set when the ConnectionDrain is on."
	complexErr, ok := err.(*errs.ComplexError)
	if !ok || complexErr.Cause == nil || complexErr.Cause.Error() != want {
		t.Fatalf("expected exact validation cause %q, got: %v", want, err)
	}
	if d.Id() != "" {
		t.Fatalf("expected no listener ID after local validation failed, got %q", d.Id())
	}
	if len(mock.actions) != 0 {
		t.Fatalf("expected no SLB requests before validation, got actions %v", mock.actions)
	}
}

func TestUnitAliCloudSLBListenerConnectionDrainTimeoutValidation(t *testing.T) {
	r := slb.ResourceListener()
	t.Run("new_timeout_without_switch_rejected_during_diff", func(t *testing.T) {
		raw, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{
			"protocol":                 cty.StringVal("tcp"),
			"connection_drain_timeout": cty.NumberIntVal(300),
		})
		if diags := r.Validate(config); diags.HasError() {
			t.Fatalf("field validation must leave the lifecycle combination to Diff, got %v", diags)
		}
		_, err := r.Diff(context.Background(), &sdktf.InstanceState{RawConfig: raw}, config, nil)
		if err == nil || !strings.Contains(err.Error(), "connection_drain,connection_drain_timeout") || !strings.Contains(err.Error(), "must be specified") {
			t.Fatalf("expected new-listener timeout-only Diff rejection, got %v", err)
		}
	})
	t.Run("new_unknown_protocol_resolved_tcp_timeout_only_rejected_before_create", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "tcp"}
		client := newUnitTestSlbListenerClient(t, mock)
		raw, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{
			"protocol":                 cty.UnknownVal(cty.String),
			"connection_drain_timeout": cty.NumberIntVal(600),
		})
		priorState := &sdktf.InstanceState{RawConfig: raw}
		diff, err := r.Diff(context.Background(), priorState, config, nil)
		if err != nil {
			t.Fatalf("unknown protocol must defer the combination check, got %v", err)
		}
		if diff == nil || diff.Attributes["protocol"] == nil {
			t.Fatalf("expected an unresolved protocol Diff, got %#v", diff)
		}
		diff.Attributes["protocol"].New = "tcp"
		diff.Attributes["protocol"].NewComputed = false
		if drainDiff := diff.Attributes["connection_drain"]; drainDiff != nil {
			drainDiff.New = ""
			drainDiff.NewComputed = false
		}
		if timeoutDiff := diff.Attributes["connection_drain_timeout"]; timeoutDiff != nil {
			timeoutDiff.New = "600"
			timeoutDiff.NewComputed = false
		}
		diff.RawConfig = raw
		newState, diags := r.Apply(context.Background(), priorState, diff, client)
		if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "connection_drain,connection_drain_timeout") || !strings.Contains(fmt.Sprint(diags), "must be specified") {
			t.Fatalf("expected resolved TCP timeout-only Create rejection, got %v", diags)
		}
		if newState != nil && newState.ID != "" {
			t.Fatalf("expected no listener ID after rejected Create, got %q", newState.ID)
		}
		if len(mock.actions) != 0 {
			t.Fatalf("expected no SLB requests after resolved Create validation, got %v", mock.actions)
		}
	})
	t.Run("explicit_off_with_timeout_allowed", func(t *testing.T) {
		raw, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{
			"protocol":                 cty.StringVal("tcp"),
			"connection_drain":         cty.StringVal("off"),
			"connection_drain_timeout": cty.NumberIntVal(300),
		})
		if diags := r.Validate(config); diags.HasError() {
			t.Fatalf("explicit off with timeout must pass field validation, got %v", diags)
		}
		if _, err := r.Diff(context.Background(), &sdktf.InstanceState{RawConfig: raw}, config, nil); err != nil {
			t.Fatalf("explicit off with timeout must pass Diff, got %v", err)
		}
	})
	t.Run("existing_on_with_timeout_only_validate_diff_apply_and_converge", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "tcp", listenerAttributes: map[string]interface{}{
			"ConnectionDrain":        "on",
			"ConnectionDrainTimeout": 600,
		}}
		client := newUnitTestSlbListenerClient(t, mock)
		oldConfig := unitTestSlbListenerConfig("tcp")
		oldConfig["connection_drain"] = "on"
		oldConfig["connection_drain_timeout"] = 300
		oldData := sdkschema.TestResourceDataRaw(t, r.Schema, oldConfig)
		oldData.SetId("lb-unit:tcp:80")
		raw, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{
			"protocol":                 cty.StringVal("tcp"),
			"connection_drain_timeout": cty.NumberIntVal(600),
		})
		if diags := r.Validate(config); diags.HasError() {
			t.Fatalf("existing-listener timeout-only configuration must pass Validate, got %v", diags)
		}
		priorState := oldData.State()
		priorState.RawConfig = raw
		diff, err := r.Diff(context.Background(), priorState, config, nil)
		if err != nil {
			t.Fatalf("existing-listener timeout-only Diff must inherit drain from state, got %v", err)
		}
		if diff == nil || diff.Attributes["connection_drain_timeout"] == nil || diff.Attributes["connection_drain_timeout"].Old != "300" || diff.Attributes["connection_drain_timeout"].New != "600" {
			t.Fatalf("expected timeout 300 -> 600 Diff, got %#v", diff)
		}
		diff.RawConfig = raw
		newState, diags := r.Apply(context.Background(), priorState, diff, client)
		if diags.HasError() {
			t.Fatalf("existing-listener timeout-only Apply failed: %v", diags)
		}
		if len(mock.setCalls) != 1 {
			t.Fatalf("expected one Set request, got %d", len(mock.setCalls))
		}
		for key, want := range map[string]string{"ConnectionDrain": "on", "ConnectionDrainTimeout": "600"} {
			if got := mock.setCalls[0][key]; len(got) != 1 || got[0] != want {
				t.Errorf("Set parameter %s = %v, want %q", key, got, want)
			}
		}
		for key, want := range map[string]string{"connection_drain": "on", "connection_drain_timeout": "600"} {
			if got := newState.Attributes[key]; got != want {
				t.Errorf("readback state %s = %q, want %q", key, got, want)
			}
		}
		diff, err = r.Diff(context.Background(), newState, config, nil)
		if err != nil {
			t.Fatalf("plan after timeout-only update: %v", err)
		}
		unitTestSlbListenerAssertNoPlan(t, diff)
	})
}

// TestUnitAliCloudSLBListenerUDPHealthCheckSetRequest pins the Slb 2014-05-15 contract:
// SetLoadBalancerUDPListenerAttribute uses camelCase healthCheckReq/healthCheckExp,
// while DescribeLoadBalancerUDPListenerAttribute returns PascalCase HealthCheckReq/HealthCheckExp.
func TestUnitAliCloudSLBListenerUDPHealthCheckSetRequest(t *testing.T) {
	mock := &unitTestSlbListenerMock{listenerProtocol: "udp"}
	client := newUnitTestSlbListenerClient(t, mock)
	config := map[string]interface{}{
		"load_balancer_id": "lb-unit",
		"frontend_port":    80,
		"backend_port":     80,
		"protocol":         "udp",
		"bandwidth":        10,
		"health_check_req": "world",
		"health_check_exp": "done",
	}
	d := unitTestSlbListenerChangeData(t, config, map[string]interface{}{
		"health_check_req": "hello",
		"health_check_exp": "ok",
	})

	if err := slb.ResourceListener().Update(d, client); err != nil {
		t.Fatalf("update UDP health check: %v", err)
	}
	if len(mock.setCalls) != 1 {
		t.Fatalf("expected one Set request, got %d", len(mock.setCalls))
	}
	set := mock.setCalls[0]
	for key, want := range map[string]string{"healthCheckReq": "hello", "healthCheckExp": "ok"} {
		if got := set[key]; len(got) != 1 || got[0] != want {
			t.Fatalf("expected %s=%q, got %v", key, want, got)
		}
	}
	for _, key := range []string{"HealthCheckReq", "HealthCheckExp"} {
		if got, ok := set[key]; ok {
			t.Fatalf("unexpected PascalCase Set parameter %s=%v", key, got)
		}
	}
	if got := d.Get("health_check_req").(string); got != "remoteReq" {
		t.Fatalf("expected health_check_req state remoteReq, got %q", got)
	}
	if got := d.Get("health_check_exp").(string); got != "remoteExp" {
		t.Fatalf("expected health_check_exp state remoteExp, got %q", got)
	}
}

// TestUnitAliCloudSLBListenerAclStatusSetRequest pins the request Update builds
// when acl_status flips from on to off: the Set call must carry the new status
// together with the ACL identity, and the successful response must be recorded
// in state. This exercises the real resource code against a mocked SLB API; it
// is request-level evidence only, not proof that a cloud-side close succeeded.
func TestUnitAliCloudSLBListenerAclStatusSetRequest(t *testing.T) {
	mock := &unitTestSlbListenerMock{aclStatus: "off"}
	client := newUnitTestSlbListenerClient(t, mock)
	d := unitTestSlbListenerChangeData(t, unitTestSlbListenerAclConfig("on"), map[string]interface{}{"acl_status": "off"})

	if err := slb.ResourceListener().Update(d, client); err != nil {
		t.Fatalf("Update returned an error: %v", err)
	}
	if len(mock.setCalls) != 1 {
		t.Fatalf("expected exactly one Set call, got %d", len(mock.setCalls))
	}
	setCall := mock.setCalls[0]
	for key, want := range map[string]string{
		"AclStatus":      "off",
		"AclType":        "white",
		"AclId":          "acl-unit",
		"LoadBalancerId": "lb-unit",
		"ListenerPort":   "80",
	} {
		if got := setCall[key]; len(got) != 1 || got[0] != want {
			t.Errorf("Set request param %s = %v, want %q", key, got, want)
		}
	}
	if got := d.Get("acl_status").(string); got != "off" {
		t.Fatalf("state acl_status = %q, want off after a successful Set and Read", got)
	}
}

// TestUnitAliCloudSLBListenerAclStatusSetFailure verifies a non-retryable API
// rejection of the ACL status change is returned to Terraform instead of being
// swallowed, and that the provider does not loop on that error.
func TestUnitAliCloudSLBListenerAclStatusSetFailure(t *testing.T) {
	mock := &unitTestSlbListenerMock{aclStatus: "on", setErrorCode: "InvalidParameter"}
	client := newUnitTestSlbListenerClient(t, mock)
	d := unitTestSlbListenerChangeData(t, unitTestSlbListenerAclConfig("on"), map[string]interface{}{"acl_status": "off"})

	err := slb.ResourceListener().Update(d, client)
	if err == nil {
		t.Fatal("expected the rejected Set call to surface as an error")
	}
	if !strings.Contains(err.Error(), "InvalidParameter") {
		t.Fatalf("expected the API error code in the returned error, got: %v", err)
	}
	if len(mock.setCalls) != 1 {
		t.Fatalf("expected the non-retryable rejection to stop after one Set call, got %d", len(mock.setCalls))
	}
	if mock.describeCalls != 0 {
		t.Fatalf("expected no post-Set Read after a failed Set, got %d Describe calls", mock.describeCalls)
	}
}

// TestUnitAliCloudSLBListenerAclStatusRead pins that Read records whatever the
// API returns and that an out-of-band re-enable is detected as a plan diff.
func TestUnitAliCloudSLBListenerAclStatusRead(t *testing.T) {
	for _, remoteAclStatus := range []string{"off", "on"} {
		t.Run(remoteAclStatus, func(t *testing.T) {
			mock := &unitTestSlbListenerMock{aclStatus: remoteAclStatus}
			client := newUnitTestSlbListenerClient(t, mock)
			r := slb.ResourceListener()
			d := sdkschema.TestResourceDataRaw(t, r.Schema, unitTestSlbListenerAclConfig("off"))
			d.SetId("lb-unit:http:80")

			if err := r.Read(d, client); err != nil {
				t.Fatalf("Read returned an error: %v", err)
			}
			if got := d.Get("acl_status").(string); got != remoteAclStatus {
				t.Fatalf("state acl_status = %q, want the API value %q", got, remoteAclStatus)
			}
			if got := d.Get("acl_type").(string); got != "white" {
				t.Fatalf("state acl_type = %q, want white", got)
			}
			if got := d.Get("acl_id").(string); got != "acl-unit" {
				t.Fatalf("state acl_id = %q, want acl-unit", got)
			}

			diff, err := r.Diff(context.Background(), d.State(), sdktf.NewResourceConfigRaw(map[string]interface{}{
				"load_balancer_id": "lb-unit",
				"frontend_port":    80,
				"protocol":         "http",
			}), nil)
			if err != nil {
				t.Fatal(err)
			}
			aclDiff := diff.Attributes["acl_status"]
			if remoteAclStatus == "off" {
				if aclDiff != nil {
					t.Fatalf("expected no acl_status change when the API still returns off, got %#v", aclDiff)
				}
				return
			}
			if aclDiff == nil || aclDiff.Old != "on" || aclDiff.New != "off" {
				t.Fatalf("expected the drift from on back to the configured off to be planned, got %#v", aclDiff)
			}
		})
	}
}

func unitTestSlbListenerConfig(protocol string) map[string]interface{} {
	return map[string]interface{}{
		"load_balancer_id": "lb-unit",
		"frontend_port":    80,
		"backend_port":     80,
		"protocol":         protocol,
		"bandwidth":        10,
	}
}

func unitTestSlbListenerRawConfig(t *testing.T, r *sdkschema.Resource, values map[string]cty.Value) (cty.Value, *sdktf.ResourceConfig) {
	t.Helper()
	block := r.CoreConfigSchema()
	attrs := map[string]cty.Value{}
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["load_balancer_id"] = cty.StringVal("lb-unit")
	attrs["frontend_port"] = cty.NumberIntVal(80)
	attrs["backend_port"] = cty.NumberIntVal(80)
	attrs["bandwidth"] = cty.NumberIntVal(10)
	for key, value := range values {
		attrs[key] = value
	}
	raw := cty.ObjectVal(attrs)
	return raw, sdktf.NewResourceConfigShimmed(raw, block)
}

func unitTestSlbListenerXFF(values map[string]cty.Value) cty.Value {
	attrs := map[string]cty.Value{
		"retrive_client_ip":       cty.NullVal(cty.Bool),
		"retrive_slb_ip":          cty.False,
		"retrive_slb_id":          cty.False,
		"retrive_slb_proto":       cty.False,
		"retrive_slb_port":        cty.NullVal(cty.Bool),
		"retrive_client_src_port": cty.NullVal(cty.Bool),
	}
	for key, value := range values {
		attrs[key] = value
	}
	return cty.ListVal([]cty.Value{cty.ObjectVal(attrs)})
}

func unitTestSlbListenerApplyCreate(t *testing.T, r *sdkschema.Resource, client *connectivity.AliyunClient, raw cty.Value, config *sdktf.ResourceConfig) {
	t.Helper()
	diff, err := r.Diff(context.Background(), nil, config, nil)
	if err != nil {
		t.Fatalf("create diff failed: %v", err)
	}
	if diff == nil {
		t.Fatal("expected a create diff")
	}
	diff.RawConfig = raw
	if _, diags := r.Apply(context.Background(), nil, diff, client); !diags.HasError() {
		t.Fatal("expected the synthetic Create rejection after request capture")
	}
}

func unitTestSlbListenerApplyUpdate(t *testing.T, r *sdkschema.Resource, client *connectivity.AliyunClient, state *sdktf.InstanceState, raw cty.Value, config *sdktf.ResourceConfig) *sdktf.InstanceState {
	t.Helper()
	diff, err := r.Diff(context.Background(), state, config, nil)
	if err != nil {
		t.Fatalf("update diff failed: %v", err)
	}
	if diff == nil {
		t.Fatal("expected an update diff")
	}
	diff.RawConfig = raw
	newState, diags := r.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("update apply failed: %v", diags)
	}
	if newState == nil {
		t.Fatal("expected state after update")
	}
	return newState
}

func unitTestSlbListenerAssertCreate(t *testing.T, mock *unitTestSlbListenerMock, action string, want map[string]string, absent []string) {
	t.Helper()
	if len(mock.createCalls) != 1 {
		t.Fatalf("expected one Create request, got %d", len(mock.createCalls))
	}
	if len(mock.actions) != 1 || mock.actions[0] != action {
		t.Fatalf("expected only %s before the synthetic rejection, got %v", action, mock.actions)
	}
	form := mock.createCalls[0]
	for key, expected := range want {
		if got := form[key]; len(got) != 1 || got[0] != expected {
			t.Errorf("Create parameter %s = %v, want %q", key, got, expected)
		}
	}
	for _, key := range absent {
		if got, ok := form[key]; ok {
			t.Errorf("Create parameter %s must be omitted, got %v", key, got)
		}
	}
}

func unitTestSlbListenerAssertNoPlan(t *testing.T, diff *sdktf.InstanceDiff) {
	t.Helper()
	if diff == nil {
		return
	}
	for key, attribute := range diff.Attributes {
		if attribute.Old != attribute.New || attribute.NewComputed || attribute.NewRemoved {
			t.Fatalf("expected an empty refresh/plan, got %s: %#v", key, attribute)
		}
	}
}

func TestUnitAliCloudSLBListenerCreateRequestBeforeStart(t *testing.T) {
	t.Run("listener_processing_retried_then_terminal_error", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "udp", createErrorCodes: []string{"ListenerProcessing", "InvalidParameter"}}
		client := newUnitTestSlbListenerClient(t, mock)
		r := slb.ResourceListener()
		d := sdkschema.TestResourceDataRaw(t, r.Schema, unitTestSlbListenerConfig("udp"))
		if err := r.Create(d, client); err == nil || !strings.Contains(err.Error(), "InvalidParameter") {
			t.Fatalf("expected the terminal Create error after one retry, got %v", err)
		}
		if len(mock.createCalls) != 2 {
			t.Fatalf("expected one ListenerProcessing retry followed by the terminal response, got %d Create calls", len(mock.createCalls))
		}
		if len(mock.actions) != 2 || mock.actions[0] != "CreateLoadBalancerUDPListener" || mock.actions[1] != "CreateLoadBalancerUDPListener" {
			t.Fatalf("expected two Create actions and no Start, got %v", mock.actions)
		}
		for key, want := range map[string]string{"LoadBalancerId": "lb-unit", "ListenerPort": "80", "BackendServerPort": "80"} {
			first, second := mock.createCalls[0][key], mock.createCalls[1][key]
			if len(first) != 1 || len(second) != 1 || first[0] != want || second[0] != want {
				t.Fatalf("replayed Create parameter %s changed: first=%v second=%v", key, first, second)
			}
		}
	})

	t.Run("udp_health_check", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "udp"}
		client := newUnitTestSlbListenerClient(t, mock)
		r := slb.ResourceListener()
		config := unitTestSlbListenerConfig("udp")
		config["health_check_req"] = "hello"
		config["health_check_exp"] = "ok"
		d := sdkschema.TestResourceDataRaw(t, r.Schema, config)
		if err := r.Create(d, client); err == nil {
			t.Fatal("expected the synthetic Create rejection")
		}
		unitTestSlbListenerAssertCreate(t, mock, "CreateLoadBalancerUDPListener", map[string]string{
			"healthCheckReq": "hello",
			"healthCheckExp": "ok",
		}, nil)
	})

	t.Run("tcp_connection_drain_without_syn_proxy", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "tcp"}
		client := newUnitTestSlbListenerClient(t, mock)
		r := slb.ResourceListener()
		config := unitTestSlbListenerConfig("tcp")
		config["connection_drain"] = "on"
		config["connection_drain_timeout"] = 300
		config["syn_proxy"] = "enable"
		d := sdkschema.TestResourceDataRaw(t, r.Schema, config)
		if err := r.Create(d, client); err == nil {
			t.Fatal("expected the synthetic Create rejection")
		}
		unitTestSlbListenerAssertCreate(t, mock, "CreateLoadBalancerTCPListener", map[string]string{
			"ConnectionDrain":        "on",
			"ConnectionDrainTimeout": "300",
		}, []string{"SynProxy"})
	})

	for _, protocol := range []string{"http", "https"} {
		t.Run(protocol+"_xff_ports_enabled", func(t *testing.T) {
			mock := &unitTestSlbListenerMock{listenerProtocol: protocol}
			client := newUnitTestSlbListenerClient(t, mock)
			r := slb.ResourceListener()
			values := map[string]cty.Value{
				"protocol": cty.StringVal(protocol),
				"x_forwarded_for": unitTestSlbListenerXFF(map[string]cty.Value{
					"retrive_slb_port":        cty.True,
					"retrive_client_src_port": cty.True,
				}),
			}
			if protocol == "https" {
				values["server_certificate_id"] = cty.StringVal("cert-unit")
			}
			raw, config := unitTestSlbListenerRawConfig(t, r, values)
			unitTestSlbListenerApplyCreate(t, r, client, raw, config)
			unitTestSlbListenerAssertCreate(t, mock, fmt.Sprintf("CreateLoadBalancer%sListener", strings.ToUpper(protocol)), map[string]string{
				"XForwardedFor_SLBPORT":       "on",
				"XForwardedFor_ClientSrcPort": "on",
			}, nil)
		})
	}

	for _, testCase := range []struct {
		name string
		xff  cty.Value
		want map[string]string
	}{
		{
			name: "http_xff_ports_explicitly_disabled",
			xff: unitTestSlbListenerXFF(map[string]cty.Value{
				"retrive_slb_port":        cty.False,
				"retrive_client_src_port": cty.False,
			}),
			want: map[string]string{
				"XForwardedFor_SLBPORT":       "off",
				"XForwardedFor_ClientSrcPort": "off",
			},
		},
		{
			name: "http_legacy_xff_block_omits_new_ports",
			xff:  unitTestSlbListenerXFF(nil),
			want: nil,
		},
		{
			name: "http_omitted_xff_block_omits_new_ports",
			xff:  cty.NilVal,
			want: nil,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			mock := &unitTestSlbListenerMock{listenerProtocol: "http"}
			client := newUnitTestSlbListenerClient(t, mock)
			r := slb.ResourceListener()
			values := map[string]cty.Value{"protocol": cty.StringVal("http")}
			if testCase.xff != cty.NilVal {
				values["x_forwarded_for"] = testCase.xff
			}
			raw, config := unitTestSlbListenerRawConfig(t, r, values)
			unitTestSlbListenerApplyCreate(t, r, client, raw, config)
			var absent []string
			if len(testCase.want) == 0 {
				absent = []string{"XForwardedFor_SLBPORT", "XForwardedFor_ClientSrcPort"}
			}
			unitTestSlbListenerAssertCreate(t, mock, "CreateLoadBalancerHTTPListener", testCase.want, absent)
		})
	}
}

func TestUnitAliCloudSLBListenerOptionalComputedStateUpgrade(t *testing.T) {
	legacyXFF := func() []interface{} {
		return []interface{}{map[string]interface{}{
			"retrive_slb_ip":    true,
			"retrive_slb_id":    true,
			"retrive_slb_proto": true,
		}}
	}
	assertXFFReadback := func(t *testing.T, d *sdkschema.ResourceData, slbPort, clientSrcPort bool) {
		t.Helper()
		xff := d.Get("x_forwarded_for").([]interface{})[0].(map[string]interface{})
		if got := xff["retrive_slb_port"].(bool); got != slbPort {
			t.Fatalf("Read did not introduce retrive_slb_port=%t into the old state, got %t", slbPort, got)
		}
		if got := xff["retrive_client_src_port"].(bool); got != clientSrcPort {
			t.Fatalf("Read did not introduce retrive_client_src_port=%t into the old state, got %t", clientSrcPort, got)
		}
	}
	remoteXFF := func(slbPort, clientSrcPort string) map[string]interface{} {
		return map[string]interface{}{
			"XForwardedFor":               "on",
			"XForwardedFor_SLBIP":         "on",
			"XForwardedFor_SLBID":         "on",
			"XForwardedFor_proto":         "on",
			"XForwardedFor_SLBPORT":       slbPort,
			"XForwardedFor_ClientSrcPort": clientSrcPort,
		}
	}

	for _, testCase := range []struct {
		name      string
		omitBlock bool
		remoteXFF map[string]interface{}
	}{
		{name: "legacy_xff_block_unchanged", remoteXFF: remoteXFF("on", "on")},
		{name: "omitted_xff_block_unchanged", omitBlock: true, remoteXFF: remoteXFF("on", "on")},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			mock := &unitTestSlbListenerMock{listenerProtocol: "http", aclStatus: "off", listenerAttributes: testCase.remoteXFF}
			client := newUnitTestSlbListenerClient(t, mock)
			r := slb.ResourceListener()
			oldConfig := unitTestSlbListenerConfig("http")
			oldConfig["x_forwarded_for"] = legacyXFF()
			d := sdkschema.TestResourceDataRaw(t, r.Schema, oldConfig)
			d.SetId("lb-unit:http:80")
			if err := r.Read(d, client); err != nil {
				t.Fatalf("read old state: %v", err)
			}
			assertXFFReadback(t, d, true, true)
			values := map[string]cty.Value{"protocol": cty.StringVal("http")}
			if !testCase.omitBlock {
				values["x_forwarded_for"] = unitTestSlbListenerXFF(map[string]cty.Value{
					"retrive_slb_ip":    cty.True,
					"retrive_slb_id":    cty.True,
					"retrive_slb_proto": cty.True,
				})
			}
			_, config := unitTestSlbListenerRawConfig(t, r, values)
			diff, err := r.Diff(context.Background(), d.State(), config, nil)
			if err != nil {
				t.Fatalf("plan unchanged legacy configuration: %v", err)
			}
			unitTestSlbListenerAssertNoPlan(t, diff)

			values["description"] = cty.StringVal("unrelated-update")
			raw, config := unitTestSlbListenerRawConfig(t, r, values)
			newState := unitTestSlbListenerApplyUpdate(t, r, client, d.State(), raw, config)
			if len(mock.setCalls) != 1 {
				t.Fatalf("expected one unrelated Set request, got %d", len(mock.setCalls))
			}
			for _, key := range []string{"XForwardedFor_SLBPORT", "XForwardedFor_ClientSrcPort"} {
				if got, ok := mock.setCalls[0][key]; ok {
					t.Fatalf("unrelated update must omit %s, got %v", key, got)
				}
			}
			diff, err = r.Diff(context.Background(), newState, config, nil)
			if err != nil {
				t.Fatalf("plan after unrelated update: %v", err)
			}
			unitTestSlbListenerAssertNoPlan(t, diff)
		})
	}

	for _, protocol := range []string{"tcp", "udp"} {
		t.Run(protocol+"_xff_fields_omitted_from_set", func(t *testing.T) {
			mock := &unitTestSlbListenerMock{listenerProtocol: protocol}
			client := newUnitTestSlbListenerClient(t, mock)
			r := slb.ResourceListener()
			oldConfig := unitTestSlbListenerConfig(protocol)
			oldConfig["description"] = "old"
			oldConfig["x_forwarded_for"] = []interface{}{map[string]interface{}{
				"retrive_client_ip":       false,
				"retrive_slb_ip":          false,
				"retrive_slb_id":          false,
				"retrive_slb_proto":       false,
				"retrive_slb_port":        true,
				"retrive_client_src_port": true,
			}}
			d := sdkschema.TestResourceDataRaw(t, r.Schema, oldConfig)
			d.SetId(fmt.Sprintf("lb-unit:%s:80", protocol))
			raw, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{
				"protocol":    cty.StringVal(protocol),
				"description": cty.StringVal("unrelated-update"),
				"x_forwarded_for": unitTestSlbListenerXFF(map[string]cty.Value{
					"retrive_slb_port":        cty.True,
					"retrive_client_src_port": cty.True,
				}),
			})
			unitTestSlbListenerApplyUpdate(t, r, client, d.State(), raw, config)
			if len(mock.setCalls) != 1 {
				t.Fatalf("expected one unrelated Set request, got %d", len(mock.setCalls))
			}
			for _, key := range []string{"XForwardedFor_SLBPORT", "XForwardedFor_ClientSrcPort"} {
				if got, ok := mock.setCalls[0][key]; ok {
					t.Fatalf("%s Set must omit HTTP-only parameter %s, got %v", protocol, key, got)
				}
			}
		})
	}

	t.Run("xff_explicit_disable_readback_and_convergence", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "http", aclStatus: "off", listenerAttributes: remoteXFF("on", "on")}
		client := newUnitTestSlbListenerClient(t, mock)
		r := slb.ResourceListener()
		oldConfig := unitTestSlbListenerConfig("http")
		oldConfig["x_forwarded_for"] = legacyXFF()
		d := sdkschema.TestResourceDataRaw(t, r.Schema, oldConfig)
		d.SetId("lb-unit:http:80")
		if err := r.Read(d, client); err != nil {
			t.Fatalf("read old state: %v", err)
		}
		assertXFFReadback(t, d, true, true)
		mock.listenerAttributes = remoteXFF("off", "off")
		raw, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{
			"protocol": cty.StringVal("http"),
			"x_forwarded_for": unitTestSlbListenerXFF(map[string]cty.Value{
				"retrive_slb_ip":          cty.True,
				"retrive_slb_id":          cty.True,
				"retrive_slb_proto":       cty.True,
				"retrive_slb_port":        cty.False,
				"retrive_client_src_port": cty.False,
			}),
		})
		newState := unitTestSlbListenerApplyUpdate(t, r, client, d.State(), raw, config)
		if len(mock.setCalls) != 1 {
			t.Fatalf("expected one Set request, got %d", len(mock.setCalls))
		}
		for _, key := range []string{"XForwardedFor_SLBPORT", "XForwardedFor_ClientSrcPort"} {
			if got := mock.setCalls[0][key]; len(got) != 1 || got[0] != "off" {
				t.Errorf("Set parameter %s = %v, want off", key, got)
			}
		}
		for _, key := range []string{"x_forwarded_for.0.retrive_slb_port", "x_forwarded_for.0.retrive_client_src_port"} {
			if got := newState.Attributes[key]; got != "false" {
				t.Errorf("readback state %s = %q, want false", key, got)
			}
		}
		diff, err := r.Diff(context.Background(), newState, config, nil)
		if err != nil {
			t.Fatalf("plan after explicit disable: %v", err)
		}
		unitTestSlbListenerAssertNoPlan(t, diff)
	})

	t.Run("udp_old_state_omitted_unchanged", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "udp"}
		client := newUnitTestSlbListenerClient(t, mock)
		r := slb.ResourceListener()
		d := sdkschema.TestResourceDataRaw(t, r.Schema, unitTestSlbListenerConfig("udp"))
		d.SetId("lb-unit:udp:80")
		if err := r.Read(d, client); err != nil {
			t.Fatalf("read old state: %v", err)
		}
		if got := d.Get("health_check_req").(string); got != "remoteReq" {
			t.Fatalf("Read did not introduce health_check_req into the old state, got %q", got)
		}
		if got := d.Get("health_check_exp").(string); got != "remoteExp" {
			t.Fatalf("Read did not introduce health_check_exp into the old state, got %q", got)
		}
		_, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{"protocol": cty.StringVal("udp")})
		diff, err := r.Diff(context.Background(), d.State(), config, nil)
		if err != nil {
			t.Fatalf("plan with UDP health checks omitted: %v", err)
		}
		unitTestSlbListenerAssertNoPlan(t, diff)
	})

	t.Run("connection_drain_omitted_unchanged", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "tcp", listenerAttributes: map[string]interface{}{
			"ConnectionDrain":        "on",
			"ConnectionDrainTimeout": 300,
		}}
		client := newUnitTestSlbListenerClient(t, mock)
		r := slb.ResourceListener()
		oldConfig := unitTestSlbListenerConfig("tcp")
		d := sdkschema.TestResourceDataRaw(t, r.Schema, oldConfig)
		d.SetId("lb-unit:tcp:80")
		if err := r.Read(d, client); err != nil {
			t.Fatalf("read old state: %v", err)
		}
		if got := d.Get("connection_drain").(string); got != "on" {
			t.Fatalf("Read did not introduce connection_drain=on into the old state, got %q", got)
		}
		if got := d.Get("connection_drain_timeout").(int); got != 300 {
			t.Fatalf("Read did not introduce connection_drain_timeout=300 into the old state, got %d", got)
		}
		_, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{"protocol": cty.StringVal("tcp")})
		diff, err := r.Diff(context.Background(), d.State(), config, nil)
		if err != nil {
			t.Fatalf("plan with connection_drain omitted: %v", err)
		}
		unitTestSlbListenerAssertNoPlan(t, diff)

		raw, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{
			"protocol":    cty.StringVal("tcp"),
			"description": cty.StringVal("unrelated-update"),
		})
		newState := unitTestSlbListenerApplyUpdate(t, r, client, d.State(), raw, config)
		if len(mock.setCalls) != 1 {
			t.Fatalf("expected one unrelated Set request, got %d", len(mock.setCalls))
		}
		for _, key := range []string{"ConnectionDrain", "ConnectionDrainTimeout"} {
			if got, ok := mock.setCalls[0][key]; ok {
				t.Fatalf("unrelated update must omit %s, got %v", key, got)
			}
		}
		diff, err = r.Diff(context.Background(), newState, config, nil)
		if err != nil {
			t.Fatalf("plan after unrelated TCP update: %v", err)
		}
		unitTestSlbListenerAssertNoPlan(t, diff)
	})

	t.Run("connection_drain_explicit_disable_readback_and_convergence", func(t *testing.T) {
		mock := &unitTestSlbListenerMock{listenerProtocol: "tcp", listenerAttributes: map[string]interface{}{
			"ConnectionDrain":        "on",
			"ConnectionDrainTimeout": 300,
		}}
		client := newUnitTestSlbListenerClient(t, mock)
		r := slb.ResourceListener()
		oldConfig := unitTestSlbListenerConfig("tcp")
		d := sdkschema.TestResourceDataRaw(t, r.Schema, oldConfig)
		d.SetId("lb-unit:tcp:80")
		if err := r.Read(d, client); err != nil {
			t.Fatalf("read old state: %v", err)
		}
		if got := d.Get("connection_drain").(string); got != "on" {
			t.Fatalf("Read did not introduce connection_drain=on into the old state, got %q", got)
		}
		mock.listenerAttributes = map[string]interface{}{"ConnectionDrain": "off"}
		raw, config := unitTestSlbListenerRawConfig(t, r, map[string]cty.Value{
			"protocol":         cty.StringVal("tcp"),
			"connection_drain": cty.StringVal("off"),
		})
		newState := unitTestSlbListenerApplyUpdate(t, r, client, d.State(), raw, config)
		if len(mock.setCalls) != 1 {
			t.Fatalf("expected one Set request, got %d", len(mock.setCalls))
		}
		if got := mock.setCalls[0]["ConnectionDrain"]; len(got) != 1 || got[0] != "off" {
			t.Fatalf("Set ConnectionDrain = %v, want off", got)
		}
		if got := newState.Attributes["connection_drain"]; got != "off" {
			t.Fatalf("readback connection_drain = %q, want off", got)
		}
		diff, err := r.Diff(context.Background(), newState, config, nil)
		if err != nil {
			t.Fatalf("plan after explicit drain disable: %v", err)
		}
		unitTestSlbListenerAssertNoPlan(t, diff)
	})
}
