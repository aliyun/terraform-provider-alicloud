// Package adb_test.
package adb_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/adb"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func adbLakeVersionTestRawConfigValue(t *testing.T, res *schema.Resource, config map[string]interface{}) cty.Value {
	t.Helper()
	attrTypes := res.CoreConfigSchema().ImpliedType().AttributeTypes()
	attrs := make(map[string]cty.Value, len(attrTypes))
	for name, attrType := range attrTypes {
		attrs[name] = cty.NullVal(attrType)
	}
	for key, raw := range config {
		attrType, ok := attrTypes[key]
		if !ok {
			t.Fatalf("unknown schema attribute %q", key)
		}
		switch {
		case attrType.Equals(cty.String):
			attrs[key] = cty.StringVal(fmt.Sprint(raw))
		case attrType.Equals(cty.Number):
			value, ok := raw.(int)
			if !ok {
				t.Fatalf("attribute %q expects int, got %T", key, raw)
			}
			attrs[key] = cty.NumberIntVal(int64(value))
		case attrType.Equals(cty.Bool):
			value, ok := raw.(bool)
			if !ok {
				t.Fatalf("attribute %q expects bool, got %T", key, raw)
			}
			attrs[key] = cty.BoolVal(value)
		default:
			t.Fatalf("unsupported attribute type for %q", key)
		}
	}
	return cty.ObjectVal(attrs)
}

// TestAccAliCloudADBDBClusterLakeVersion_prePaidForceDelete verifies force_delete:
// a Subscription cluster is converted to PayAsYouGo automatically during destroy
// so the real cluster is released. The final destroy runs the conversion and
// CheckDestroy verifies cleanup.
func TestAccAliCloudADBDBClusterLakeVersion_prePaidForceDelete(t *testing.T) {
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterLakeVersionBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version":                 "5.0",
					"vpc_id":                             "${alicloud_vpc.default.id}",
					"vswitch_id":                         "${alicloud_vswitch.default.id}",
					"zone_id":                            "${data.alicloud_adb_zones.default.ids.0}",
					"payment_type":                       "Subscription",
					"period":                             "1",
					"force_delete":                       "false",
					"compute_resource":                   "16ACU",
					"storage_resource":                   "0ACU",
					"routing_controller_node_size":       "4",
					"routing_controller_node_count_paid": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "Subscription",
						"force_delete": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"force_delete": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"force_delete": "true",
					}),
				),
			},
		},
	})
}

func TestUnitADBClusterForceDelete(t *testing.T) {
	for _, tc := range []struct {
		name               string
		conversionStatus   int
		conversionCode     string
		describeCode       string
		wantError          string
		wantDescribes      int32
		conversionDelay    time.Duration
		describeDelay      time.Duration
		deleteTimeout      time.Duration
		conversionsAtLeast int32
	}{
		{"billing_not_found_existing", 404, "BillingRouteMissing", "", "BillingRouteMissing", 1, 0, 0, 0, 0},
		{"billing_not_found_absent", 400, "InvalidDBCluster.NotFound", "InvalidDBCluster.NotFound", "", 1, 0, 0, 0, 0},
		{"billing_not_found_business_existing", 400, "InvalidDBCluster.NotFound", "", "InvalidDBCluster.NotFound", 1, 0, 0, 0, 0},
		{"billing_not_found_404_absent", 404, "BillingRouteMissing", "InvalidDBCluster.NotFound", "", 1, 0, 0, 0, 0},
		{"billing_not_found_describe_denied", 404, "BillingRouteMissing", "Forbidden.RAM", "BillingRouteMissing", 1, 0, 0, 0, 0},
		{"billing_other_error", 400, "NotAuthorized", "", "NotAuthorized", 0, 0, 0, 0, 0},
		{"conversion_budget", 200, "", "", "", 0, 1500 * time.Millisecond, 0, 0, 0},
		{"confirmation_budget", 404, "BillingRouteMissing", "", "", 1, 0, 4 * time.Second, 0, 0},
		// A freshly purchased subscription order is rejected with
		// ModifyPayTypeFailed until the order settles; the conversion must be
		// retried within the delete budget instead of failing the destroy on
		// the first rejection.
		{"modify_pay_type_failed_retried", 400, "ModifyPayTypeFailed", "", "ModifyPayTypeFailed", 0, 0, 0, 8 * time.Second, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var conversions, describes, deletes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				action := r.Form.Get("Action")
				idKey := "DBClusterId"
				if action == "ModifyDBClusterPayType" {
					idKey = "DbClusterId"
				}
				if r.Form.Get(idKey) != "am-force-delete" {
					t.Errorf("资源 ID 不符：%v", r.Form)
				}
				switch action {
				case "ModifyDBClusterPayType":
					conversions.Add(1)
					if r.Form.Get("PayType") != "Postpaid" || r.Form.Has("Period") || r.Form.Has("UsedTime") {
						t.Errorf("转换请求参数不符：%v", r.Form)
					}
					time.Sleep(tc.conversionDelay)
					w.WriteHeader(tc.conversionStatus)
					if tc.conversionStatus == 200 {
						_, _ = w.Write([]byte(`{}`))
					} else {
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"conversion rejected"}`, tc.conversionCode)
					}
				case "DescribeDBClusterAttribute":
					describes.Add(1)
					time.Sleep(tc.describeDelay)
					if tc.describeCode != "" {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"describe rejected"}`, tc.describeCode)
						return
					}
					_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"am-force-delete","DBClusterStatus":"Running","PayType":"Prepaid"}]}}`))
				case "DeleteDBCluster":
					deletes.Add(1)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"UnexpectedDelete","Message":"must not delete"}`))
				default:
					t.Errorf("非预期 Action：%s", action)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			client := newADBForceDeleteClient(t, server.URL)
			res := adb.ResourceAdbDbClusterLakeVersion()
			deleteTimeout := tc.deleteTimeout
			if deleteTimeout == 0 {
				deleteTimeout = 2 * time.Second
			}
			res.Timeouts.Delete = schema.DefaultTimeout(deleteTimeout)
			res.Timeouts.Update = schema.DefaultTimeout(2 * time.Second)
			d := res.Data(nil)
			d.SetId("am-force-delete")
			if err := d.Set("payment_type", "Subscription"); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("force_delete", true); err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			err := res.Delete(d, client)
			elapsed := time.Since(start)
			if tc.conversionDelay > 0 || tc.describeDelay > 0 {
				if err == nil {
					t.Error("删除预算耗尽后应返回错误")
				}
				if elapsed > 3200*time.Millisecond {
					t.Errorf("删除耗时 %s，超过共享预算容差 3200ms", elapsed)
				}
			} else if tc.wantError == "" {
				if err != nil {
					t.Errorf("确认资源不存在后应成功：%v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Errorf("应保留原转换错误 %q：%v", tc.wantError, err)
			}
			if tc.conversionsAtLeast > 0 {
				// The retry backoff is jittered, so only a lower bound on the
				// attempt count is stable: ModifyPayTypeFailed must not fail
				// the destroy on the first rejection.
				if conversions.Load() < tc.conversionsAtLeast {
					t.Errorf("转换应至少重试 %d 次而不是首次拒绝即失败（实际 %d 次）", tc.conversionsAtLeast, conversions.Load())
				}
			} else if conversions.Load() != 1 {
				t.Errorf("convert/describe/delete = %d/%d/%d，期望 1/%d/0", conversions.Load(), describes.Load(), deletes.Load(), tc.wantDescribes)
			}
			if describes.Load() != tc.wantDescribes || deletes.Load() != 0 {
				t.Errorf("convert/describe/delete = %d/%d/%d，期望 1/%d/0", conversions.Load(), describes.Load(), deletes.Load(), tc.wantDescribes)
			}
		})
	}
}

func newADBForceDeleteClient(t *testing.T, serverURL string) *tfclient.AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-access-key").SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatal(err)
	}
	var endpoints sync.Map
	endpoints.Store("adb", strings.TrimPrefix(serverURL, "http://"))
	client, err := tfclient.NewClient(&config.Config{
		SkipRegionValidation: true, RegionId: "cn-beijing", Protocol: "HTTP", AccountType: "Normal",
		AccessKey: "unit-test-access-key", SecretKey: "unit-test-access-key-secret", Credential: credential,
		Endpoints: &endpoints, SignVersion: &sync.Map{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAccAliCloudADBDBClusterLakeVersion_basic0(t *testing.T) {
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterLakeVersionBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version":                 "5.0",
					"vpc_id":                             "${alicloud_vpc.default.id}",
					"vswitch_id":                         "${alicloud_vswitch.default.id}",
					"zone_id":                            "${data.alicloud_adb_zones.default.ids.0}",
					"payment_type":                       "Subscription",
					"period":                             "1",
					"compute_resource":                   "16ACU",
					"storage_resource":                   "0ACU",
					"routing_controller_node_size":       "4",
					"routing_controller_node_count_paid": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_version":                 "5.0",
						"vpc_id":                             acctest.CHECKSET,
						"vswitch_id":                         acctest.CHECKSET,
						"zone_id":                            acctest.CHECKSET,
						"payment_type":                       "Subscription",
						"compute_resource":                   "16ACU",
						"storage_resource":                   "0ACU",
						"routing_controller_node_size":       "4",
						"routing_controller_node_count_paid": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"compute_resource": "32ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"compute_resource": "32ACU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"storage_resource": "24ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"storage_resource": "24ACU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": "10.23.1.1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips": "10.23.1.1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PayAsYouGo",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "Subscription",
					"period":       "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "Subscription",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PayAsYouGo",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
		},
	})
}

func TestAccAliCloudADBDBClusterLakeVersion_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	// cn-hangzhou ADB lake instance creation is currently unstable (product
	// side feedback 2026-12); cn-beijing rejects creation with
	// InvalidParameter.RoutingControllerNodeSize, so use cn-shanghai.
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterLakeVersionBasicDependence0Twin)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version":                 "5.0",
					"vpc_id":                             "${alicloud_vpc.default.id}",
					"vswitch_id":                         "${alicloud_vswitch.default.id}",
					"zone_id":                            "${data.alicloud_adb_zones.default.ids.0}",
					"payment_type":                       "Subscription",
					"secondary_vswitch_id":               "${alicloud_vswitch.secondary.id}",
					"secondary_zone_id":                  "${data.alicloud_adb_zones.default.ids.1}",
					"compute_resource":                   "16ACU",
					"storage_resource":                   "0ACU",
					"disk_encryption":                    "true",
					"kms_id":                             "${length(data.alicloud_kms_keys.default.ids) > 0 ? data.alicloud_kms_keys.default.ids[0] : alicloud_kms_key.default[0].id}",
					"security_ips":                       "10.23.1.0",
					"enable_ssl":                         "true",
					"db_cluster_description":             name,
					"resource_group_id":                  "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
					"period":                             "1",
					"enable_default_resource_group":      "false",
					"routing_controller_node_size":       "4",
					"routing_controller_node_count_paid": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_version":                 "5.0",
						"vpc_id":                             acctest.CHECKSET,
						"vswitch_id":                         acctest.CHECKSET,
						"zone_id":                            acctest.CHECKSET,
						"payment_type":                       "Subscription",
						"secondary_vswitch_id":               acctest.CHECKSET,
						"secondary_zone_id":                  acctest.CHECKSET,
						"compute_resource":                   "16ACU",
						"storage_resource":                   "0ACU",
						"disk_encryption":                    "true",
						"kms_id":                             acctest.CHECKSET,
						"security_ips":                       "10.23.1.0",
						"enable_ssl":                         "true",
						"db_cluster_description":             name,
						"resource_group_id":                  acctest.CHECKSET,
						"routing_controller_node_size":       "4",
						"routing_controller_node_count_paid": "2",
					}),
				),
			},
			{
				// Convert the Subscription cluster back to PayAsYouGo before the
				// post-test destroy, mirroring basic0: the resource Delete refuses
				// to destroy 'Subscription' instances, which left the cluster
				// hanging after the test.
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"payment_type": "PayAsYouGo",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
		},
	})
}

func TestAccAliCloudADBDBClusterLakeVersion_basic1(t *testing.T) {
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterLakeVersionBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version":                 "5.0",
					"vpc_id":                             "${alicloud_vpc.default.id}",
					"vswitch_id":                         "${alicloud_vswitch.default.id}",
					"zone_id":                            "${data.alicloud_adb_zones.default.ids.0}",
					"payment_type":                       "PayAsYouGo",
					"product_form":                       "IntegrationForm",
					"product_version":                    "EnterpriseVersion",
					"reserved_node_size":                 "8ACU",
					"reserved_node_count":                "3",
					"routing_controller_node_size":       "4",
					"routing_controller_node_count_paid": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_version":                 "5.0",
						"vpc_id":                             acctest.CHECKSET,
						"vswitch_id":                         acctest.CHECKSET,
						"zone_id":                            acctest.CHECKSET,
						"payment_type":                       "PayAsYouGo",
						"product_form":                       "IntegrationForm",
						"product_version":                    "EnterpriseVersion",
						"reserved_node_size":                 "8ACU",
						"reserved_node_count":                "3",
						"routing_controller_node_size":       "4",
						"routing_controller_node_count_paid": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"reserved_node_size": "12ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"reserved_node_size": "12ACU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"reserved_node_count": "6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"reserved_node_count": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"reserved_node_size":  "8ACU",
					"reserved_node_count": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"reserved_node_size":  "8ACU",
						"reserved_node_count": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"security_ips": "10.23.1.1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"security_ips": "10.23.1.1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"product_form": "LegacyForm",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
		},
	})
}

func TestAccAliCloudADBDBClusterLakeVersion_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	// cn-hangzhou ADB lake instance creation is currently unstable (product
	// side feedback 2026-12); cn-beijing rejects creation with
	// InvalidParameter.RoutingControllerNodeSize, so use cn-shanghai.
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterLakeVersionBasicDependence0Twin)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version":                 "5.0",
					"vpc_id":                             "${alicloud_vpc.default.id}",
					"vswitch_id":                         "${alicloud_vswitch.default.id}",
					"zone_id":                            "${data.alicloud_adb_zones.default.ids.0}",
					"payment_type":                       "PayAsYouGo",
					"product_form":                       "IntegrationForm",
					"product_version":                    "EnterpriseVersion",
					"reserved_node_size":                 "8ACU",
					"reserved_node_count":                "3",
					"disk_encryption":                    "true",
					"kms_id":                             "${length(data.alicloud_kms_keys.default.ids) > 0 ? data.alicloud_kms_keys.default.ids[0] : alicloud_kms_key.default[0].id}",
					"security_ips":                       "10.23.1.0",
					"enable_ssl":                         "true",
					"db_cluster_description":             name,
					"resource_group_id":                  "${data.alicloud_resource_manager_resource_groups.default.groups.1.id}",
					"enable_default_resource_group":      "false",
					"routing_controller_node_size":       "4",
					"routing_controller_node_count_paid": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_version":                 "5.0",
						"vpc_id":                             acctest.CHECKSET,
						"vswitch_id":                         acctest.CHECKSET,
						"zone_id":                            acctest.CHECKSET,
						"payment_type":                       "PayAsYouGo",
						"product_form":                       "IntegrationForm",
						"product_version":                    "EnterpriseVersion",
						"reserved_node_size":                 "8ACU",
						"reserved_node_count":                "3",
						"disk_encryption":                    "true",
						"kms_id":                             acctest.CHECKSET,
						"security_ips":                       "10.23.1.0",
						"enable_ssl":                         "true",
						"db_cluster_description":             name,
						"resource_group_id":                  acctest.CHECKSET,
						"routing_controller_node_size":       "4",
						"routing_controller_node_count_paid": "2",
					}),
				),
			},
			{
				// The RC pair is modifiable after creation and must be changed
				// together: scale both the node spec and the paid node count so
				// the modification coverage of the two Optional+Computed
				// attributes is exercised end-to-end against ModifyDBCluster.
				Config: testAccConfig(map[string]interface{}{
					"routing_controller_node_size":       "8",
					"routing_controller_node_count_paid": "4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"routing_controller_node_size":       "8",
						"routing_controller_node_count_paid": "4",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
		},
	})
}

var AliCloudAdbDbClusterLakeVersionMap0 = map[string]string{
	"product_form":           acctest.CHECKSET,
	"product_version":        acctest.CHECKSET,
	"reserved_node_size":     acctest.CHECKSET,
	"security_ips":           acctest.CHECKSET,
	"db_cluster_description": acctest.CHECKSET,
	"commodity_code":         acctest.CHECKSET,
	"connection_string":      acctest.CHECKSET,
	"engine":                 acctest.CHECKSET,
	"engine_version":         acctest.CHECKSET,
	"create_time":            acctest.CHECKSET,
	"lock_mode":              acctest.CHECKSET,
	"port":                   acctest.CHECKSET,
	"resource_group_id":      acctest.CHECKSET,
	"status":                 acctest.CHECKSET,
	// ssl_connection_string and ssl_expire_time are only populated when SSL is
	// enabled; they are empty when SSL is disabled. They are not added as
	// CHECKSET here because Map0 is checked at every test step, including steps
	// where SSL is not enabled. The dedicated steps that enable SSL verify
	// these attributes explicitly via their own CHECKSET assertions.
}

func AliCloudAdbDbClusterLakeVersionBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_adb_zones" "default" {
	}

	# The lake-version ACC runs on shared test accounts that do not always
	# carry the conventional "default-NODELETING" VPC: e.g. the domestic
	# slot-2 account has no named VPC at all, which left
	# data.alicloud_vpcs.default.ids an empty list and broke every test step
	# at plan time. Create a test-exclusive network instead — the VPC and
	# vswitch are free resources owned by the test itself and are destroyed
	# by the acceptance-test framework together with the cluster.
	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
		vpc_id     = alicloud_vpc.default.id
		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
		zone_id    = data.alicloud_adb_zones.default.ids.0
	}
`, name)
}

func AliCloudAdbDbClusterLakeVersionBasicDependence0Twin(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_adb_zones" "default" {
	}

	# Same test-exclusive network as AliCloudAdbDbClusterLakeVersionBasicDependence0
	# (see the comment there for why the "default-NODELETING" VPC lookup was
	# dropped); this twin variant adds the secondary vswitch in a second
	# ADB-supported zone.
	resource "alicloud_vpc" "default" {
		vpc_name   = var.name
		cidr_block = "172.16.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
		vpc_id     = alicloud_vpc.default.id
		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
		zone_id    = data.alicloud_adb_zones.default.ids.0
	}

	resource "alicloud_vswitch" "secondary" {
		vpc_id     = alicloud_vpc.default.id
		cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 1)
		zone_id    = data.alicloud_adb_zones.default.ids.1
	}

	# Reuse an existing Enabled KMS key when the test account has one: the
	# account-level KMS CreateKey risk-control quota (Rejected.LimitExceeded)
	# blocks unconditional key creation, and a scheduled-deletion key cannot
	# be recreated under the same quota. Fall back to creating a key only
	# when no Enabled key exists, and reference whichever one is used via the
	# kms_id conditional in the test configs.
	data "alicloud_kms_keys" "default" {
		status = "Enabled"
	}

	resource "alicloud_kms_key" "default" {
		count                = length(data.alicloud_kms_keys.default.ids) > 0 ? 0 : 1
		description          = var.name
		pending_window_in_days = "7"
		status               = "Enabled"
	}
`, name)
}

func TestUnitAliCloudAdbDbClusterLakeVersion(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_adb_db_cluster_lake_version"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_adb_db_cluster_lake_version"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"compute_resource":              "CreateDBClusterValue",
		"db_cluster_version":            "5.0",
		"enable_default_resource_group": true,
		"payment_type":                  "CreateDBClusterValue",
		"storage_resource":              "CreateDBClusterValue",
		"vswitch_id":                    "CreateDBClusterValue",
		"zone_id":                       "CreateDBClusterValue",
		"source_db_cluster_id":          "CreateDBClusterValue",
		"backup_set_id":                 "CreateDBClusterValue",
		"restore_type":                  "backup",
		"restore_to_time":               "2026-01-01T00:00:00Z",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := adbTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	ReadMockResponse := map[string]interface{}{
		// DescribeDBClusterAttribute
		"Items": map[string]interface{}{
			"DBCluster": []interface{}{
				map[string]interface{}{
					"CommodityCode":    "DefaultValue",
					"ComputeResource":  "CreateDBClusterValue",
					"ConnectionString": "DefaultValue",
					"CreationTime":     "DefaultValue",
					"DBClusterId":      "CreateDBClusterValue",
					"DBVersion":        "5.0",
					"Engine":           "DefaultValue",
					"EngineVersion":    "DefaultValue",
					"ExpireTime":       "DefaultValue",
					"Expired":          "DefaultValue",
					"LockMode":         "DefaultValue",
					"LockReason":       "DefaultValue",
					"PayType":          "CreateDBClusterValue",
					"Port":             "DefaultValue",
					"ResourceGroupId":  "DefaultValue",
					"DBClusterStatus":  "Running",
					"StorageResource":  "CreateDBClusterValue",
					"VPCId":            "CreateDBClusterValue",
					"VSwitchId":        "CreateDBClusterValue",
					"ZoneId":           "CreateDBClusterValue",
				},
			},
		},
	}
	CreateMockResponse := map[string]interface{}{
		// CreateDBCluster
		"DBClusterId":     "CreateDBClusterValue",
		"OrderId":         "MockValue",
		"RequestId":       "MockValue",
		"ResourceGroupId": "MockValue",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String(errorCode),
			Data:       tea.String(errorCode),
			Message:    tea.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_adb_db_cluster_lake_version", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewAdsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:    tea.String("loadEndpoint error"),
			Data:    tea.String("loadEndpoint error"),
			Message: tea.String("loadEndpoint error"),
		}
	})
	err = adb.ResourceAdbDbClusterLakeVersionCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// DescribeDBClusterAttribute Response
		"Items": map[string]interface{}{
			"DBCluster": []interface{}{
				map[string]interface{}{
					"DBClusterId": "CreateDBClusterValue",
				},
			},
		},
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateDBCluster" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						successResponseMock(ReadMockResponseDiff)
						return CreateMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := adb.ResourceAdbDbClusterLakeVersionCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_adb_db_cluster_lake_version"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Update
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewAdsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:    tea.String("loadEndpoint error"),
			Data:    tea.String("loadEndpoint error"),
			Message: tea.String("loadEndpoint error"),
		}
	})
	err = adb.ResourceAdbDbClusterLakeVersionUpdate(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	// ModifyDBCluster
	attributesDiff := map[string]interface{}{
		"compute_resource": "ModifyDBClusterValue",
		"storage_resource": "ModifyDBClusterValue",
	}
	diff, err := acctest.NewInstanceDiff("alicloud_adb_db_cluster_lake_version", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	rawConfig := make(map[string]interface{}, len(attributes)+2)
	for key, value := range attributes {
		rawConfig[key] = value
	}
	rawConfig["vpc_id"] = "CreateDBClusterValue"
	diff.RawState = adbLakeVersionTestRawConfigValue(t, adb.ResourceAdbDbClusterLakeVersion(), rawConfig)
	rawConfig["compute_resource"] = "ModifyDBClusterValue"
	rawConfig["storage_resource"] = "ModifyDBClusterValue"
	diff.RawConfig = adbLakeVersionTestRawConfigValue(t, adb.ResourceAdbDbClusterLakeVersion(), rawConfig)
	dExisted, _ = schema.InternalMap(p["alicloud_adb_db_cluster_lake_version"].Schema).Data(dInit.State(), diff)
	ReadMockResponseDiff = map[string]interface{}{
		// DescribeDBClusterAttribute Response
		"Items": map[string]interface{}{
			"DBCluster": []interface{}{
				map[string]interface{}{
					"ComputeResource": "ModifyDBClusterValue",
					"StorageResource": "ModifyDBClusterValue",
				},
			},
		},
	}
	errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "ModifyDBCluster" {
				switch errorCode {
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if retryIndex >= len(errorCodes)-1 {
						return successResponseMock(ReadMockResponseDiff)
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := adb.ResourceAdbDbClusterLakeVersionUpdate(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_adb_db_cluster_lake_version"].Schema).Data(dExisted.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "InvalidDBCluster.NotFound", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeDBClusterAttribute" {
				switch errorCode {
				case "{}", "InvalidDBCluster.NotFound":
					return notFoundResponseMock(errorCode)
				case "NonRetryableError":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := adb.ResourceAdbDbClusterLakeVersionRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "{}", "InvalidDBCluster.NotFound":
			assert.Nil(t, err)
		}
	}

	// Delete
	patches = gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewAdsClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:    tea.String("loadEndpoint error"),
			Data:    tea.String("loadEndpoint error"),
			Message: tea.String("loadEndpoint error"),
		}
	})
	err = adb.ResourceAdbDbClusterLakeVersionDelete(dExisted, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "InvalidDBCluster.NotFound"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches = gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DeleteDBCluster" {
				switch errorCode {
				case "NonRetryableError", "InvalidDBCluster.NotFound":
					return failedResponseMock(errorCode)
				default:
					retryIndex++
					if errorCodes[retryIndex] == "nil" {
						ReadMockResponse = map[string]interface{}{}
						return ReadMockResponse, nil
					}
					return failedResponseMock(errorCodes[retryIndex])
				}
			}
			return ReadMockResponse, nil
		})
		err := adb.ResourceAdbDbClusterLakeVersionDelete(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		case "InvalidDBCluster.NotFound":
			assert.Nil(t, err)
		}
	}
}

// TestUnitAdbDbClusterLakeVersionUpdateRetriesTransientWorkerState pins that
// ACS.Cluster.InvalidWorkerState is a ModifyDBCluster contract-declared
// transient code and ACS.Cluster.InvalidState is an observed transitional
// state code. ModifyDBCluster returns them while the cluster (or its worker
// nodes) is in a transitional state such as ClassChanging/Creating/Deleting —
// the very states that compute_resource, reserved-node, routing-controller
// scaling and product_form conversion updates enter most easily. The update
// must keep retrying them within the update budget and succeed once the write
// is accepted, instead of failing the apply on the first 400, mirroring the
// delete path's WithExtraCodes handling of the same pair. The resource is
// created through the real Create function first so the Update diff is built
// from a genuine post-create state. No cloud credentials are required.
func TestUnitAdbDbClusterLakeVersionUpdateRetriesTransientWorkerState(t *testing.T) {
	res := adb.ResourceAdbDbClusterLakeVersion()
	// Generous on purpose: two scripted 400s cost ~11s of write-policy
	// backoff (3s + 8s plus jitter), and the post-write waiter polls after
	// a 10s delay.
	res.Timeouts.Create = schema.DefaultTimeout(60 * time.Second)
	res.Timeouts.Update = schema.DefaultTimeout(60 * time.Second)
	d := res.Data(nil)
	d.MarkNewResource()
	for key, value := range map[string]interface{}{
		"db_cluster_version": "5.0",
		"payment_type":       "PayAsYouGo",
		"vpc_id":             "vpc-mock",
		"vswitch_id":         "vsw-mock",
		"zone_id":            "cn-beijing-h",
		"compute_resource":   "16ACU",
		"storage_resource":   "0ACU",
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}

	clusterId := "am-bp1mockworkerstate1"
	var modifies atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Form.Get("Action"); action {
		case "CreateDBCluster":
			_, _ = fmt.Fprintf(w, `{"DBClusterId":%q}`, clusterId)
		case "ModifyDBCluster":
			// The first two writes are rejected with transitional-state codes
			// while the cluster has not returned to Running yet; the third one
			// lands.
			n := int(modifies.Add(1))
			if n <= 2 {
				code := "ACS.Cluster.InvalidWorkerState"
				if n == 2 {
					code = "ACS.Cluster.InvalidState"
				}
				w.WriteHeader(http.StatusBadRequest)
				_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"cluster is in a transitional state"}`, code)
				return
			}
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDBClusterAttribute":
			// The server only reflects the resize once the ModifyDBCluster
			// write lands: report the pre-resize footprint until then, so the
			// post-create Read stores 16ACU and the update diff below is a
			// real change instead of a no-op against the read-back state.
			computeResource := "16ACU"
			if modifies.Load() >= 3 {
				computeResource = "32ACU"
			}
			_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"` + clusterId + `","DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ComputeResource":"` + computeResource + `","StorageResource":"0ACU","Engine":"ADB"}]}}`))
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newADBForceDeleteClient(t, server.URL)

	if err := res.Create(d, client); err != nil {
		t.Fatalf("mocked create failed: %s", err)
	}
	if d.Id() != clusterId {
		t.Fatalf("create did not set the id: %q", d.Id())
	}
	// Create's Update tail must not have issued any write call.
	if n := modifies.Load(); n != 0 {
		t.Fatalf("create issued %d ModifyDBCluster calls; expected none", n)
	}

	// Update diff: compute_resource 16ACU -> 32ACU drives the
	// ModifyDBCluster branch.
	attributes := map[string]interface{}{"compute_resource": "16ACU"}
	attributesDiff := map[string]interface{}{"compute_resource": "32ACU"}
	diff, err := acctest.NewInstanceDiff("alicloud_adb_db_cluster_lake_version", attributes, attributesDiff, d.State())
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionTestRawConfigValue(t, res, map[string]interface{}{
		"db_cluster_version": "5.0",
		"payment_type":       "PayAsYouGo",
		"vpc_id":             "vpc-mock",
		"vswitch_id":         "vsw-mock",
		"zone_id":            "cn-beijing-h",
		"compute_resource":   "32ACU",
		"storage_resource":   "0ACU",
	})
	diff.RawState = adbLakeVersionTestRawConfigValue(t, res, map[string]interface{}{
		"db_cluster_version": "5.0",
		"payment_type":       "PayAsYouGo",
		"vpc_id":             "vpc-mock",
		"vswitch_id":         "vsw-mock",
		"zone_id":            "cn-beijing-h",
		"compute_resource":   "16ACU",
		"storage_resource":   "0ACU",
	})
	dUpdate, _ := schema.InternalMap(res.Schema).Data(d.State(), diff)
	if !dUpdate.HasChange("compute_resource") {
		t.Fatal("update diff must change compute_resource relative to the post-create read-back state")
	}
	if err := res.Update(dUpdate, client); err != nil {
		t.Fatalf("update must retry through the transitional-state 400s instead of failing the apply: %s", err)
	}
	if n := modifies.Load(); n < 3 {
		t.Fatalf("ModifyDBCluster was called %d times; expected it retried through both transient codes before succeeding", n)
	}
}

func TestAccAliCloudADBDBClusterLakeVersion_basic_ssl(t *testing.T) {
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
	// The SSL lifecycle on this resource is the enable_ssl boolean; certificate
	// renewal is a repeatable operation handled by the standalone
	// alicloud_adb_db_cluster_lake_version_ssl_certificate_renew Action covered
	// by TestAccAliCloudADBDBClusterLakeVersionSslCertificateRenewAction in
	// action_db_cluster_lake_version_ssl_certificate_renew_test.go.
	// This test therefore only exercises the boolean lifecycle on the plain
	// BasicDependence0 template: the KMS-keyed Twin template stays with the
	// disk-encryption combos where the KMS dependency is actually needed.
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterLakeVersionBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		IDRefreshName:            resourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version":                 "5.0",
					"vpc_id":                             "${alicloud_vpc.default.id}",
					"vswitch_id":                         "${alicloud_vswitch.default.id}",
					"zone_id":                            "${data.alicloud_adb_zones.default.ids.0}",
					"payment_type":                       "PayAsYouGo",
					"product_form":                       "IntegrationForm",
					"product_version":                    "EnterpriseVersion",
					"reserved_node_size":                 "8ACU",
					"reserved_node_count":                "3",
					"routing_controller_node_size":       "4",
					"routing_controller_node_count_paid": "2",
					"security_ips":                       "10.23.1.0",
					"enable_ssl":                         "true",
					"db_cluster_description":             name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_version":                 "5.0",
						"vpc_id":                             acctest.CHECKSET,
						"vswitch_id":                         acctest.CHECKSET,
						"zone_id":                            acctest.CHECKSET,
						"payment_type":                       "PayAsYouGo",
						"product_form":                       "IntegrationForm",
						"product_version":                    "EnterpriseVersion",
						"reserved_node_size":                 "8ACU",
						"reserved_node_count":                "3",
						"routing_controller_node_size":       "4",
						"routing_controller_node_count_paid": "2",
						"security_ips":                       "10.23.1.0",
						"enable_ssl":                         "true",
						"db_cluster_description":             name,
						"ssl_connection_string":              acctest.CHECKSET,
						"ssl_expire_time":                    acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
			// Removing enable_ssl from the configuration retains the current
			// SSL state (Optional+Computed) and converges without a diff.
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": acctest.REMOVEKEY,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl":            "true",
						"ssl_connection_string": acctest.CHECKSET,
						"ssl_expire_time":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
			// Disable SSL via the boolean enable_ssl switch.
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl":            "false",
						"ssl_connection_string": acctest.REMOVEKEY,
						"ssl_expire_time":       acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
			// Re-enable SSL via the same boolean switch: the read-only
			// ssl_connection_string and ssl_expire_time come back with the
			// freshly issued certificate.
			{
				Config: testAccConfig(map[string]interface{}{
					"enable_ssl": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enable_ssl":            "true",
						"ssl_connection_string": acctest.CHECKSET,
						"ssl_expire_time":       acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
		},
	})
}

// TestAccAliCloudADBDBClusterLakeVersion_basic_upgrade verifies an existing
// LegacyForm cluster directly upgrades to IntegrationForm (Enterprise) via a
// single ModifyDBCluster call that sets ProductForm + ReservedNodeCount +
// ReservedNodeSize simultaneously, keeping the same instance ID (no rebuild/ForceNew).
//
// Unlike basic1 (which creates with IntegrationForm and then does
// Integration→Legacy→Integration), this test starts from a LegacyForm creation
// — the actual customer starting state — and performs a direct Legacy→Integration
// upgrade. The same instance ID is captured in Step 1 and verified unchanged in
// Step 2 via TestCheckResourceAttrWith.
//
// Note: product_version is NOT set in the upgrade config because it has ForceNew
// in the schema — setting it would trigger a rebuild, contradicting the
// customer's same-ID requirement. ModifyDBCluster does accept a request-only
// ProductVersion (enterprise_version) for the conversion — distinct from the
// Create-time enum — and the provider derives and sends it automatically
// whenever product_form changes to IntegrationForm, so the config stays free
// of ForceNew-triggering fields. After the conversion the server reports the
// cluster as EnterpriseVersion; Read backfills it into state, and because
// product_version is Optional+Computed the backfilled value raises no diff
// while the config keeps omitting it.
func TestAccAliCloudADBDBClusterLakeVersion_basic_upgrade(t *testing.T) {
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterLakeVersionBasicDependence0)
	var instanceID string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		IDRefreshName:            resourceId,
		IDRefreshIgnore:          []string{"compute_resource", "storage_resource"},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 1: Create with LegacyForm. This is the customer's
			// starting state — an existing LegacyForm (Data Lakehouse
			// Edition) cluster. compute_resource and storage_resource
			// are the primary resources for LegacyForm; product_version
			// and reserved_node are not applicable.
			//
			// Spec mapping reference (public docs): for Legacy→Integration
			// upgrade, the enterprise node spec×count (X) must satisfy
			// N < X <= M+N, where M=old compute cores, N=old storage cores.
			// Here M=32 (32ACU), N=0 (0ACU), M+N=32; target X=8ACU×3=24,
			// 0 < 24 <= 32. This is a candidate combination based on the
			// public mapping formula, not a proven root cause — the actual
			// ModifyDBCluster upgrade contract is pending real ACC / owner
			// confirmation.
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version": "5.0",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"vswitch_id":         "${alicloud_vswitch.default.id}",
					"zone_id":            "${data.alicloud_adb_zones.default.ids.0}",
					"payment_type":       "PayAsYouGo",
					"product_form":       "LegacyForm",
					"compute_resource":   "32ACU",
					"storage_resource":   "0ACU",
					// The RC pair is part of the lake-version purchase
					// contract regardless of product_form (cloud rejects
					// CreateDBCluster without it), so it is set here too
					// and carried unchanged through the Legacy→Integration
					// upgrade step.
					"routing_controller_node_size":       "4",
					"routing_controller_node_count_paid": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_version":                 "5.0",
						"vpc_id":                             acctest.CHECKSET,
						"vswitch_id":                         acctest.CHECKSET,
						"zone_id":                            acctest.CHECKSET,
						"payment_type":                       "PayAsYouGo",
						"product_form":                       "LegacyForm",
						"compute_resource":                   "32ACU",
						"storage_resource":                   "0ACU",
						"routing_controller_node_size":       "4",
						"routing_controller_node_count_paid": "2",
						// LegacyForm does not use product_version or
						// reserved_node; skip these from Map0 CHECKSET.
						"product_version":    acctest.REMOVEKEY,
						"reserved_node_size": acctest.REMOVEKEY,
					}),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						instanceID = value
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
			// Step 2: In-place upgrade LegacyForm → IntegrationForm.
			// A single ModifyDBCluster sets ProductForm + ReservedNodeCount
			// + ReservedNodeSize. Storage stays as recorded conversion residue
			// while compute is omitted, covering the one-field-omission path;
			// the post-apply plan must be empty without a marker-only diff.
			// product_version is NOT set (ForceNew would rebuild; the provider
			// derives the Modify-only ProductVersion=enterprise_version).
			// The instance ID must NOT change (no ForceNew) — this is
			// the customer's core requirement: direct enterprise
			// in-place upgrade, same instance ID, no rebuild.
			//
			// Post-conversion cluster shape verified against the real
			// service: the legacy compute is released (compute_resource
			// reads back 0ACU) and the reserved-node pair (8ACU×3) takes
			// over the compute, with the converted storage reported through
			// storage_resource (24ACU, the reserved-node total). The
			// checks below assert the server's real conversion result,
			// not the LegacyForm values from Step 1.
			{
				Config: testAccConfig(map[string]interface{}{
					"product_form":        "IntegrationForm",
					"reserved_node_size":  "8ACU",
					"reserved_node_count": "3",
					"compute_resource":    acctest.REMOVEKEY,
					"storage_resource":    "0ACU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"product_form":        "IntegrationForm",
						"reserved_node_size":  "8ACU",
						"reserved_node_count": "3",
						// The server reports the converted shape:
						// legacy compute cleared, the reserved-node total
						// carried by storage_resource, and the converted
						// cluster's EnterpriseVersion backfilled by Read
						// (Optional+Computed, so no diff while unset).
						"compute_resource": "0ACU",
						"storage_resource": "24ACU",
						"product_version":  "EnterpriseVersion",
					}),
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != instanceID {
							return fmt.Errorf("instance ID changed during in-place upgrade: expected %s, got %s — ForceNew should not trigger for ProductForm upgrade", instanceID, value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_default_resource_group", "source_db_cluster_id", "backup_set_id", "restore_type", "restore_to_time", "conversion_legacy_compute_resource", "conversion_legacy_storage_resource"},
			},
			// Forget the managed address without deleting the cluster before persistent Import.
			{
				Config: AliCloudAdbDbClusterLakeVersionBasicDependence0(name) + fmt.Sprintf(`
removed {
  from = %s
  lifecycle {
    destroy = false
  }
}
`, resourceId),
				Check: func(s *terraform.State) error {
					if _, ok := s.RootModule().Resources[resourceId]; ok {
						return fmt.Errorf("%s is still present in state after the removed block", resourceId)
					}
					return nil
				},
			},
			{
				Config:             testAccConfig(map[string]interface{}{}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					if instanceID == "" {
						return "", fmt.Errorf("instance ID was not captured before persistent import")
					}
					return instanceID, nil
				},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					for _, state := range states {
						if state == nil || state.ID != instanceID {
							continue
						}
						for _, key := range []string{"conversion_legacy_compute_resource", "conversion_legacy_storage_resource"} {
							if value := state.Attributes[key]; value != "" {
								return fmt.Errorf("fresh import unexpectedly restored %s=%q", key, value)
							}
						}
						for key, expected := range map[string]string{
							"product_form":     "IntegrationForm",
							"product_version":  "EnterpriseVersion",
							"compute_resource": "0ACU",
							"storage_resource": "24ACU",
						} {
							if actual := state.Attributes[key]; actual != expected {
								return fmt.Errorf("fresh import %s=%q, expected %q", key, actual, expected)
							}
						}
						return nil
					}
					return fmt.Errorf("fresh import state for %s was not found", instanceID)
				},
			},
			// Step 4: Follow the documented import migration boundary: remove the
			// old LegacyForm residue and verify an empty plan from the persisted
			// imported state before issuing any new scaling request.
			{
				Config: testAccConfig(map[string]interface{}{
					"compute_resource": acctest.REMOVEKEY,
					"storage_resource": acctest.REMOVEKEY,
				}),
				PlanOnly: true,
			},
			// Step 5: A value different from the recorded conversion residue
			// is a real post-upgrade scaling request, not conversion drift.
			// The converted Enterprise shape rejects these LegacyForm
			// compute/storage writes with NoNeedToScale, so the request must
			// reach ModifyDBCluster and surface that explicit rejection.
			{
				Config: testAccConfig(map[string]interface{}{
					"compute_resource": "16ACU",
					"storage_resource": "48ACU",
				}),
				ExpectError: regexp.MustCompile("NoNeedToScale"),
			},
			// Step 6: The rejected new values must remain visible in the next
			// plan; they are not silently suppressed as conversion residue.
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestAccAliCloudADBDBClusterLakeVersion_restore covers the restore-related
// create-only attributes (source_db_cluster_id, backup_set_id, restore_type,
// restore_to_time) so they are recognized by the attribute coverage check.
// They are send-only inputs of CreateDBCluster: the Update path has no
// HasChange branch for them and the Describe API does not return them, so
// against the real cloud this test cannot verify the restore behaviour — a
// real restore needs a real source cluster and backup-set fixture, which the
// ACC environment does not provide. Verifying the just-written config back
// from Terraform state (as an applied step would) only round-trips the
// config and stays green even if the Create request mapping is deleted, so
// the request serialization itself is pinned by
// TestUnitAdbDbClusterLakeVersionCreateRestoreRequestMapping, and the second
// step here is deliberately plan-only: it only proves the restore attributes
// are accepted by schema validation and produce a plan, without applying a
// change that no API branch implements.
func TestAccAliCloudADBDBClusterLakeVersion_restore(t *testing.T) {
	var v map[string]interface{}
	// cn-hangzhou ADB lake instance creation is currently unstable (product
	// side feedback 2026-12); cn-beijing rejects creation with
	// InvalidParameter.RoutingControllerNodeSize, so use cn-shanghai.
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
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAdbDbClusterLakeVersionBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_version": "5.0",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"vswitch_id":         "${alicloud_vswitch.default.id}",
					"zone_id":            "${data.alicloud_adb_zones.default.ids.0}",
					"payment_type":       "PayAsYouGo",
					"compute_resource":   "16ACU",
					"storage_resource":   "0ACU",
					// cn-shanghai now rejects a Create without the RC pair with
					// InvalidParameter.RoutingControllerNodeSize ("is required
					// for an RC purchase"), observed in a real ACC run.
					"routing_controller_node_size":       "4",
					"routing_controller_node_count_paid": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_version":                 "5.0",
						"payment_type":                       "PayAsYouGo",
						"compute_resource":                   "16ACU",
						"routing_controller_node_size":       "4",
						"routing_controller_node_count_paid": "2",
					}),
				),
			},
			{
				// Plan-only: setting the create-only restore attributes on an
				// existing cluster must not be applied — the Update path has
				// no branch for them, so an applied step would only assert
				// Terraform's own state readback and prove nothing about the
				// API. The CreateDBCluster request mapping for these
				// attributes is pinned by
				// TestUnitAdbDbClusterLakeVersionCreateRestoreRequestMapping.
				// A real end-to-end restore remains unverified until a real
				// source cluster / backup-set fixture is available.
				Config: testAccConfig(map[string]interface{}{
					"source_db_cluster_id": "am-source",
					"backup_set_id":        "bs-123",
					"restore_type":         "backup",
					"restore_to_time":      "2026-01-01T00:00:00Z",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestUnitAdbDbClusterLakeVersionDeleteBare404 pins that a bare 404 from
// DeleteDBCluster — e.g. the billing-layer BillingRouteMissing observed on a
// still Running cluster — is not proof that the cluster is gone. Only the
// contract-declared absent codes (InvalidDBCluster.NotFound /
// InvalidDBClusterId.NotFound) return nil directly; any other 404 must be
// confirmed through Describe first, and a cluster that still exists must
// fail the destroy instead of being silently dropped from the state. No
// cloud credentials are required.
func TestUnitAdbDbClusterLakeVersionDeleteBare404(t *testing.T) {
	for _, tc := range []struct {
		name         string
		describeCode string
		wantNil      bool
	}{
		// The delete itself got a 404 BillingRouteMissing while the cluster
		// is verifiably alive: the original error must propagate.
		{"cluster_still_running", "", false},
		// The delete got a 404 and Describe confirms the cluster is gone:
		// the destroy converges to success.
		{"cluster_confirmed_absent", "InvalidDBCluster.NotFound", true},
		// The delete got a 404 and Describe cannot confirm absence
		// (permission denied): propagate the original error rather than
		// guessing.
		{"describe_denied", "Forbidden.RAM", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deletes, describes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				if r.Form.Get("DBClusterId") != "am-bare-404" {
					t.Errorf("资源 ID 不符：%v", r.Form)
				}
				switch r.Form.Get("Action") {
				case "DeleteDBCluster":
					deletes.Add(1)
					w.WriteHeader(http.StatusNotFound)
					_, _ = fmt.Fprintf(w, `{"Code":"BillingRouteMissing","Message":"billing route is missing"}`)
				case "DescribeDBClusterAttribute":
					describes.Add(1)
					if tc.describeCode != "" {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"describe rejected"}`, tc.describeCode)
						return
					}
					_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"am-bare-404","DBClusterStatus":"Running","PayType":"Postpaid"}]}}`))
				default:
					t.Errorf("非预期 Action：%s", r.Form)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			client := newADBForceDeleteClient(t, server.URL)
			res := adb.ResourceAdbDbClusterLakeVersion()
			res.Timeouts.Delete = schema.DefaultTimeout(10 * time.Second)
			res.Timeouts.Update = schema.DefaultTimeout(10 * time.Second)
			d := res.Data(nil)
			d.SetId("am-bare-404")
			if err := d.Set("payment_type", "PayAsYouGo"); err != nil {
				t.Fatal(err)
			}
			err := res.Delete(d, client)
			if tc.wantNil {
				if err != nil {
					t.Errorf("Describe 确认集群已不存在后应返回 nil：%v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "BillingRouteMissing") {
				t.Errorf("集群仍存活时应保留原始 404 错误 BillingRouteMissing：%v", err)
			}
			if deletes.Load() != 1 || describes.Load() != 1 {
				t.Errorf("delete/describe = %d/%d，期望 1/1", deletes.Load(), describes.Load())
			}
		})
	}
}

// TestUnitAdbDbClusterLakeVersionConversionMarkerClearedOnConfigRemoval pins
// that removing a converted field from the configuration invalidates its
// residue marker. Re-adding the old value later is then a visible scaling
// request rather than a continuation of the conversion residue.
func TestUnitAdbDbClusterLakeVersionConversionMarkerClearedOnConfigRemoval(t *testing.T) {
	res := adb.ResourceAdbDbClusterLakeVersion()
	oldConfig := map[string]interface{}{
		"db_cluster_version":                 "5.0",
		"payment_type":                       "PayAsYouGo",
		"vpc_id":                             "vpc-mock",
		"vswitch_id":                         "vsw-mock",
		"zone_id":                            "cn-beijing-h",
		"product_form":                       "IntegrationForm",
		"product_version":                    "EnterpriseVersion",
		"compute_resource":                   "0ACU",
		"storage_resource":                   "24ACU",
		"reserved_node_size":                 "8ACU",
		"reserved_node_count":                3,
		"conversion_legacy_compute_resource": "32ACU",
		"conversion_legacy_storage_resource": "0ACU",
	}
	dOld := schema.TestResourceDataRaw(t, res.Schema, oldConfig)
	dOld.SetId("am-mock-marker-removal")
	oldState := dOld.State()
	newConfig := make(map[string]interface{}, len(oldConfig))
	for key, value := range oldConfig {
		newConfig[key] = value
	}
	delete(newConfig, "compute_resource")
	delete(newConfig, "storage_resource")
	delete(newConfig, "conversion_legacy_compute_resource")
	delete(newConfig, "conversion_legacy_storage_resource")

	diff, err := res.Diff(context.Background(), oldState, sdktf.NewResourceConfigRaw(newConfig), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"conversion_legacy_compute_resource", "conversion_legacy_storage_resource"} {
		attr, ok := diff.GetAttribute(marker)
		if !ok {
			t.Fatalf("%s must be cleared when its source field is removed from configuration", marker)
		}
		if attr.New != "" {
			t.Errorf("%s = %q，期望配置移除后清空", marker, attr.New)
		}
	}
}

// TestUnitAdbDbClusterLakeVersionFormConversionOmitsLegacyResources pins
// that a product_form conversion request must never
// carry the LegacyForm ComputeResource/StorageResource values — the real
// service reshapes the footprint during the conversion and rejects a
// conversion request that still carries them with 400 NoNeedToScale.
// The post-conversion Read
// must also backfill the re-shaped footprint (compute 0ACU, storage = the
// reserved-node total) so the state stops carrying the stale LegacyForm
// values.
func TestUnitAdbDbClusterLakeVersionFormConversionOmitsLegacyResources(t *testing.T) {
	res := adb.ResourceAdbDbClusterLakeVersion()
	res.Timeouts.Update = schema.DefaultTimeout(60 * time.Second)
	d := res.Data(nil)
	d.SetId("am-mock-conversion")
	for key, value := range map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "LegacyForm",
		"product_version":     "BasicVersion",
		"compute_resource":    "32ACU",
		"storage_resource":    "0ACU",
		"reserved_node_size":  "24ACU",
		"reserved_node_count": 3,
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}

	clusterId := "am-mock-conversion"
	var modifies atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Form.Get("Action"); action {
		case "ModifyDBCluster":
			modifies.Add(1)
			// The conversion request must carry the conversion parameter set
			// and none of the LegacyForm resource values.
			if r.Form.Has("ComputeResource") || r.Form.Has("StorageResource") {
				t.Errorf("转换请求不得携带 ComputeResource/StorageResource：%v", r.Form)
			}
			if r.Form.Get("ProductForm") != "IntegrationForm" ||
				r.Form.Get("ProductVersion") != "enterprise_version" ||
				!r.Form.Has("ReservedNodeSize") || !r.Form.Has("ReservedNodeCount") {
				t.Errorf("转换请求缺少转换参数集：%v", r.Form)
			}
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDBClusterAttribute":
			// The converted cluster: the reserved-node pair takes over the
			// compute and the legacy compute is cleared.
			_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"` + clusterId + `","DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ProductForm":"IntegrationForm","ProductVersion":"EnterpriseVersion","ComputeResource":"0ACU","StorageResource":"24ACU","ReservedNodeSize":"24ACU","ReservedNodeCount":"3","Engine":"ADB"}]}}`))
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newADBForceDeleteClient(t, server.URL)

	attributes := map[string]interface{}{"product_form": "LegacyForm"}
	attributesDiff := map[string]interface{}{"product_form": "IntegrationForm"}
	diff, err := acctest.NewInstanceDiff("alicloud_adb_db_cluster_lake_version", attributes, attributesDiff, d.State())
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionTestRawConfigValue(t, res, map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "IntegrationForm",
		"compute_resource":    "32ACU",
		"storage_resource":    "0ACU",
		"reserved_node_size":  "24ACU",
		"reserved_node_count": 3,
	})
	diff.RawState = adbLakeVersionTestRawConfigValue(t, res, map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "LegacyForm",
		"product_version":     "BasicVersion",
		"compute_resource":    "32ACU",
		"storage_resource":    "0ACU",
		"reserved_node_size":  "24ACU",
		"reserved_node_count": 3,
	})
	dUpdate, _ := schema.InternalMap(res.Schema).Data(d.State(), diff)
	if !dUpdate.HasChange("product_form") {
		t.Fatal("update diff must change product_form relative to the LegacyForm state")
	}
	if err := res.Update(dUpdate, client); err != nil {
		t.Fatalf("in-place conversion must succeed against the mocked service: %s", err)
	}
	if n := modifies.Load(); n != 1 {
		t.Fatalf("ModifyDBCluster was called %d times; expected exactly one conversion write", n)
	}
	// The post-conversion Read must have replaced the LegacyForm footprint
	// in the state: the plan no longer drifts 0ACU -> 32ACU on every apply.
	if got := dUpdate.Get("compute_resource"); got != "0ACU" {
		t.Errorf("转换后 compute_resource = %v，期望 0ACU", got)
	}
	if got := dUpdate.Get("storage_resource"); got != "24ACU" {
		t.Errorf("转换后 storage_resource = %v，期望 24ACU", got)
	}
	if got := dUpdate.Get("product_form"); got != "IntegrationForm" {
		t.Errorf("转换后 product_form = %v，期望 IntegrationForm", got)
	}
	if got := dUpdate.Get("conversion_legacy_compute_resource"); got != "32ACU" {
		t.Errorf("转换残留 compute 标记 = %v，期望 32ACU", got)
	}
	if got := dUpdate.Get("conversion_legacy_storage_resource"); got != "0ACU" {
		t.Errorf("转换残留 storage 标记 = %v，期望 0ACU", got)
	}
}

// TestUnitAdbDbClusterLakeVersionIntegrationFormScalingRequest pins that a
// post-conversion value different from the recorded residue is sent to
// ModifyDBCluster instead of being suppressed, and that the residue marker is
// cleared after that scaling succeeds.
func TestUnitAdbDbClusterLakeVersionIntegrationFormScalingRequest(t *testing.T) {
	res := adb.ResourceAdbDbClusterLakeVersion()
	res.Timeouts.Update = schema.DefaultTimeout(60 * time.Second)
	d := res.Data(nil)
	d.SetId("am-mock-integration-scale")
	for key, value := range map[string]interface{}{
		"db_cluster_version":                 "5.0",
		"payment_type":                       "PayAsYouGo",
		"vpc_id":                             "vpc-mock",
		"vswitch_id":                         "vsw-mock",
		"zone_id":                            "cn-beijing-h",
		"product_form":                       "IntegrationForm",
		"product_version":                    "EnterpriseVersion",
		"compute_resource":                   "0ACU",
		"storage_resource":                   "24ACU",
		"reserved_node_size":                 "8ACU",
		"reserved_node_count":                3,
		"conversion_legacy_compute_resource": "32ACU",
		"conversion_legacy_storage_resource": "0ACU",
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}

	clusterId := "am-mock-integration-scale"
	var modifies atomic.Int32
	var modifyForms []url.Values
	currentCompute, currentStorage := "0ACU", "24ACU"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Form.Get("Action"); action {
		case "ModifyDBCluster":
			modifies.Add(1)
			modifyForms = append(modifyForms, r.Form)
			currentCompute = r.Form.Get("ComputeResource")
			currentStorage = r.Form.Get("StorageResource")
			if r.Form.Has("ProductForm") {
				t.Errorf("未变更 product_form 时不得重复发送转换参数：%v", r.Form)
			}
			_, _ = w.Write([]byte(`{}`))
		case "DescribeDBClusterAttribute":
			_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"` + clusterId + `","DBClusterStatus":"Running","DBVersion":"5.0","PayType":"Postpaid","VPCId":"vpc-mock","VSwitchId":"vsw-mock","ZoneId":"cn-beijing-h","ProductForm":"IntegrationForm","ProductVersion":"EnterpriseVersion","ComputeResource":"` + currentCompute + `","StorageResource":"` + currentStorage + `","ReservedNodeSize":"8ACU","ReservedNodeCount":"3","Engine":"ADB"}]}}`))
		case "DescribeClusterAccessWhiteList":
			_, _ = w.Write([]byte(`{"Items":{"IPArray":[{"SecurityIPList":"127.0.0.1"}]}}`))
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"SSLEnabled":false}`))
		default:
			t.Errorf("unexpected action: %s", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)
	client := newADBForceDeleteClient(t, server.URL)

	attributes := map[string]interface{}{"compute_resource": "0ACU", "storage_resource": "24ACU"}
	attributesDiff := map[string]interface{}{"compute_resource": "16ACU", "storage_resource": "48ACU"}
	diff, err := acctest.NewInstanceDiff("alicloud_adb_db_cluster_lake_version", attributes, attributesDiff, d.State())
	if err != nil {
		t.Fatal(err)
	}
	diff.RawConfig = adbLakeVersionTestRawConfigValue(t, res, map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "IntegrationForm",
		"product_version":     "EnterpriseVersion",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
		"compute_resource":    "16ACU",
		"storage_resource":    "48ACU",
	})
	diff.RawState = adbLakeVersionTestRawConfigValue(t, res, map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "IntegrationForm",
		"product_version":     "EnterpriseVersion",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
		"compute_resource":    "0ACU",
		"storage_resource":    "24ACU",
	})
	dUpdate, _ := schema.InternalMap(res.Schema).Data(d.State(), diff)
	if !dUpdate.HasChange("compute_resource") || !dUpdate.HasChange("storage_resource") {
		t.Fatal("post-conversion new values must produce an update diff")
	}
	if err := res.Update(dUpdate, client); err != nil {
		t.Fatalf("post-conversion scaling must succeed against the mocked service: %s", err)
	}
	if n := modifies.Load(); n != 1 {
		t.Fatalf("ModifyDBCluster was called %d times; expected exactly one scaling write", n)
	}
	if got := dUpdate.Get("conversion_legacy_compute_resource"); got != "" {
		t.Errorf("显式 compute 扩缩容后残留标记 = %v，期望清空", got)
	}
	if got := dUpdate.Get("conversion_legacy_storage_resource"); got != "" {
		t.Errorf("显式 storage 扩缩容后残留标记 = %v，期望清空", got)
	}
	if got := dUpdate.Get("compute_resource"); got != "16ACU" {
		t.Errorf("扩缩容后 compute_resource = %v，期望 16ACU", got)
	}
	if got := dUpdate.Get("storage_resource"); got != "48ACU" {
		t.Errorf("扩缩容后 storage_resource = %v，期望 48ACU", got)
	}
	if got := modifyForms[0].Get("ComputeResource"); got != "16ACU" {
		t.Errorf("首次显式扩缩容 ComputeResource = %v，期望 16ACU", got)
	}
	if got := modifyForms[0].Get("StorageResource"); got != "48ACU" {
		t.Errorf("首次显式扩缩容 StorageResource = %v，期望 48ACU", got)
	}

	// After the marker was cleared by a successful scale, reverting to the
	// former legacy values is still a real change and must be sent again.
	secondAttributes := map[string]interface{}{"compute_resource": "16ACU", "storage_resource": "48ACU"}
	secondDiffValues := map[string]interface{}{"compute_resource": "32ACU", "storage_resource": "0ACU"}
	secondDiff, err := acctest.NewInstanceDiff("alicloud_adb_db_cluster_lake_version", secondAttributes, secondDiffValues, dUpdate.State())
	if err != nil {
		t.Fatal(err)
	}
	secondDiff.RawConfig = adbLakeVersionTestRawConfigValue(t, res, map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "IntegrationForm",
		"product_version":     "EnterpriseVersion",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
		"compute_resource":    "32ACU",
		"storage_resource":    "0ACU",
	})
	secondDiff.RawState = adbLakeVersionTestRawConfigValue(t, res, map[string]interface{}{
		"db_cluster_version":  "5.0",
		"payment_type":        "PayAsYouGo",
		"vpc_id":              "vpc-mock",
		"vswitch_id":          "vsw-mock",
		"zone_id":             "cn-beijing-h",
		"product_form":        "IntegrationForm",
		"product_version":     "EnterpriseVersion",
		"reserved_node_size":  "8ACU",
		"reserved_node_count": 3,
		"compute_resource":    "16ACU",
		"storage_resource":    "48ACU",
	})
	dSecond, _ := schema.InternalMap(res.Schema).Data(dUpdate.State(), secondDiff)
	if !dSecond.HasChange("compute_resource") || !dSecond.HasChange("storage_resource") {
		t.Fatal("reverting to former legacy values after a successful scale must remain visible")
	}
	if err := res.Update(dSecond, client); err != nil {
		t.Fatalf("scaling back after a successful scale must succeed against the mocked service: %s", err)
	}
	if n := modifies.Load(); n != 2 {
		t.Fatalf("ModifyDBCluster was called %d times; expected a second scaling write", n)
	}
	if got := modifyForms[1].Get("ComputeResource"); got != "32ACU" {
		t.Errorf("回改旧值 ComputeResource = %v，期望 32ACU", got)
	}
	if got := modifyForms[1].Get("StorageResource"); got != "0ACU" {
		t.Errorf("回改旧值 StorageResource = %v，期望 0ACU", got)
	}
}

// TestUnitAdbDbClusterLakeVersionConversionDeadlineSurfacesRejection pins the
// last-conversion-error hand-off: helper.RetryWithPolicy abandons an
// in-flight attempt when the delete budget expires, so the retry closure's
// lastConversionErr hand-off (store in the closure goroutine, load after
// RetryWithPolicy returns) has no happens-before edge and must be
// synchronized. Functionally the destroy failure must still surface the
// last observed rejection when it completed before the deadline, and the
// bare budget error when the attempt was abandoned mid-RPC.
func TestUnitAdbDbClusterLakeVersionConversionDeadlineSurfacesRejection(t *testing.T) {
	for _, tc := range []struct {
		name            string
		conversionDelay time.Duration
		deleteTimeout   time.Duration
		wantContains    string
	}{
		// The rejection completed before the deadline: the surfaced error
		// must carry the last rejection, not the bare context deadline.
		{"rejection_before_deadline", 700 * time.Millisecond, 2 * time.Second, "ModifyPayTypeFailed"},
		// The deadline fires while the attempt is still in flight: the
		// attempt is abandoned and the budget error surfaces. Under the
		// unsynchronized previous implementation this case is also the data
		// race window (store at ~3s, load at ~2s, no ordering edge).
		{"deadline_mid_rpc", 3 * time.Second, 2 * time.Second, "failed to convert"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var conversions, describes, deletes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				action := r.Form.Get("Action")
				idKey := "DBClusterId"
				if action == "ModifyDBClusterPayType" {
					idKey = "DbClusterId"
				}
				if r.Form.Get(idKey) != "am-deadline-race" {
					t.Errorf("资源 ID 不符：%v", r.Form)
				}
				switch action {
				case "ModifyDBClusterPayType":
					conversions.Add(1)
					time.Sleep(tc.conversionDelay)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = fmt.Fprintf(w, `{"Code":"ModifyPayTypeFailed","Message":"conversion rejected"}`)
				case "DescribeDBClusterAttribute":
					describes.Add(1)
					_, _ = w.Write([]byte(`{"Items":{"DBCluster":[{"DBClusterId":"am-deadline-race","DBClusterStatus":"Running","PayType":"Prepaid"}]}}`))
				case "DeleteDBCluster":
					deletes.Add(1)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"UnexpectedDelete","Message":"must not delete"}`))
				default:
					t.Errorf("非预期 Action：%s", action)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			client := newADBForceDeleteClient(t, server.URL)
			res := adb.ResourceAdbDbClusterLakeVersion()
			res.Timeouts.Delete = schema.DefaultTimeout(tc.deleteTimeout)
			res.Timeouts.Update = schema.DefaultTimeout(2 * time.Second)
			d := res.Data(nil)
			d.SetId("am-deadline-race")
			if err := d.Set("payment_type", "Subscription"); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("force_delete", true); err != nil {
				t.Fatal(err)
			}
			err := res.Delete(d, client)
			if err == nil || !strings.Contains(err.Error(), tc.wantContains) {
				t.Errorf("应返回包含 %q 的错误：%v", tc.wantContains, err)
			}
			// The conversion never succeeded, so the destroy must stop there:
			// neither the state waiter nor DeleteDBCluster itself may run
			// against a cluster that is still prepaid.
			if deletes.Load() != 0 || describes.Load() != 0 {
				t.Errorf("describe/delete = %d/%d，期望 0/0（conversions=%d）", describes.Load(), deletes.Load(), conversions.Load())
			}
		})
	}
}
