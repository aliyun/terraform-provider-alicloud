package slb_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/slb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func init() {
	resource.AddTestSweepers("alicloud_slb_load_balancer", &resource.Sweeper{
		Name: "alicloud_slb_load_balancer",
		F:    testSweepSLBs,
		// When implemented, these should be removed firstly
		Dependencies: []string{
			"alicloud_cs_kubernetes",
		},
	})
}

func testSweepSLBs(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	k8sPrefix := "kubernetes"

	action := "DescribeLoadBalancers"
	request := make(map[string]interface{})
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	request["RegionId"] = client.RegionId
	var response map[string]interface{}
	slbs := make([]map[string]interface{}, 0)
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("Slb", "2014-05-15", action, nil, request, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("Error retrieving SLBs: %s", err)
		}
		resp, err := jsonpath.Get("$.LoadBalancers.LoadBalancer", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.LoadBalancers.LoadBalancer", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			slbs = append(slbs, item)
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	vpcService := slbTestVpcService{client: client}
	csService := slbTestCsService{client: client}
	for _, loadBalancer := range slbs {
		name := fmt.Sprint(loadBalancer["LoadBalancerName"])
		id := fmt.Sprint(loadBalancer["LoadBalancerId"])
		skip := true
		if !sweep.SweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			// If a slb name is set by other service, it should be fetched by vswitch name and deleted.
			if skip {
				if need, err := vpcService.needSweepVpc(fmt.Sprint(loadBalancer["VpcId"]), fmt.Sprint(loadBalancer["VSwitchId"])); err == nil {
					skip = !need
				}

			}
			// If a slb tag key has prefix "kubernetes", this is a slb for k8s cluster and it should be deleted if cluster not exist.
			if skip {
				if resp, err := jsonpath.Get("$.Tags.Tag", loadBalancer); err == nil {
					tag, _ := resp.([]interface{})
					for _, v := range tag {
						t, _ := v.(map[string]interface{})
						if strings.HasPrefix(strings.ToLower(t["TagKey"].(string)), strings.ToLower(k8sPrefix)) {
							err := csService.describeCsKubernetes(name)
							if errs.NotFoundError(err) {
								skip = false
							} else {
								skip = true
								break
							}
						}
					}
				}
			}
			if skip {
				log.Printf("[INFO] Skipping SLB: %s (%s)", name, id)
				continue
			}
		}
		log.Printf("[INFO] Deleting SLB: %s (%s)", name, id)
		if err := slbSweepLoadBalancer(client, id); err != nil {
			log.Printf("[ERROR] Failed to delete SLB (%s (%s)): %s", name, id, err)
		}
	}
	return nil
}

func TestUnitLoadBalancerCreateRetryable(t *testing.T) {
	for _, code := range []string{
		"OperationFailed.TokenIsProcessing",
		"SystemBusy",
		"SDK.ServerUnreachable",
		"QueryOrderError",
		"CreateOrderTimeout",
		"TradeSyncCreateSubError",
	} {
		t.Run(code, func(t *testing.T) {
			err := &tea.SDKError{
				Code:    tea.String(code),
				Message: tea.String("please try again later"),
				Data:    tea.String(""),
			}
			if !slb.LoadBalancerCreateRetryableForTest(err) {
				t.Fatalf("CreateLoadBalancer error %s was not classified as retryable", code)
			}
		})
	}

	throttling := &tea.SDKError{Code: tea.String("Throttling"), Message: tea.String("rate limit"), Data: tea.String("")}
	if !slb.LoadBalancerCreateRetryableForTest(throttling) {
		t.Fatal("the existing NeedRetry classification was not preserved")
	}

	terminal := &tea.SDKError{Code: tea.String("InvalidParameter"), Message: tea.String("invalid input"), Data: tea.String("")}
	if slb.LoadBalancerCreateRetryableForTest(terminal) {
		t.Fatal("InvalidParameter must keep failing fast")
	}
	if slb.LoadBalancerCreateRetryableForTest(nil) {
		t.Fatal("nil must not be classified as retryable")
	}
}

// TestAccAliCloudSLBLoadBalancer_prePaidForceDelete verifies force_delete: a
// Subscription load balancer is converted to PayAsYouGo automatically during
// destroy so the real instance is released. The final destroy runs the
// conversion and CheckDestroy verifies cleanup.
func TestAccAliCloudSLBLoadBalancer_prePaidForceDelete(t *testing.T) {
	for _, status := range []string{"active", "inactive"} {
		t.Run(status, func(t *testing.T) {
			var v map[string]interface{}
			resourceId := "alicloud_slb_load_balancer.default"
			ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbLoadBalancerMap0)
			rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
				return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
			}, "DescribeSlbLoadBalancer")
			rac := acctest.ResourceAttrCheckInit(rc, ra)
			rand := tfacctest.RandIntRange(10000, 99999)
			name := fmt.Sprintf("tf-testacc%sslbloadbalancer%d", acctest.DefaultRegionToTest, rand)
			testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSlbLoadBalancerBasicDependence0)
			resource.Test(t, resource.TestCase{
				PreCheck: func() {
					acctest.PreCheck(t)
					acctest.PreCheckPrePaidResources(t)
				},

				ProviderFactories: acctest.SDKProviderFactories,
				CheckDestroy:      rac.CheckResourceDestroy(),
				Steps: []resource.TestStep{
					{
						Config: testAccConfig(map[string]interface{}{
							"address_ip_version":   "ipv4",
							"period":               "1",
							"payment_type":         "Subscription",
							"force_delete":         "false",
							"load_balancer_name":   "${var.name}",
							"load_balancer_spec":   "slb.s3.small",
							"internet_charge_type": "PayByBandwidth",
						}),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr(resourceId, "payment_type", "Subscription"),
							resource.TestCheckResourceAttr(resourceId, "force_delete", "false"),
							resource.TestCheckResourceAttr(resourceId, "load_balancer_name", name),
							resource.TestCheckResourceAttr(resourceId, "load_balancer_spec", "slb.s3.small"),
						),
					},
					{
						Config: testAccConfig(map[string]interface{}{
							"force_delete": "true",
							"status":       status,
						}),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr(resourceId, "force_delete", "true"),
							resource.TestCheckResourceAttr(resourceId, "status", status),
						),
					},
				},
			})
		})
	}
}

func TestUnitSLBLoadBalancerForceDeleteErrors(t *testing.T) {
	for _, tc := range []struct {
		name             string
		conversionStatus int
		conversionBody   string
		describeError    string
		failDescribeAt   int32
		wantError        string
		wantDescribes    int32
	}{
		{"billing_http_not_found_existing", 404, `{"Code":"BillingRouteMissing","Message":"billing route missing"}`, "", 0, "BillingRouteMissing", 1},
		{"billing_business_not_found_existing", 200, `{"Success":false,"Code":"InvalidProduct","Message":"Product NotFound"}`, "", 0, "InvalidProduct", 1},
		{"billing_not_found_absent", 404, `{"Code":"BillingRouteMissing","Message":"billing route missing"}`, "InvalidLoadBalancerId.NotFound", 1, "", 1},
		{"billing_not_found_describe_denied", 404, `{"Code":"BillingRouteMissing","Message":"billing route missing"}`, "Forbidden.RAM", 1, "BillingRouteMissing", 1},
		{"billing_resource_not_exists_absent", 200, `{"Success":false,"Code":"ResourceNotExists","Message":"resource does not exist"}`, "InvalidLoadBalancerId.NotFound", 1, "", 1},
		{"billing_resource_not_exists_existing", 200, `{"Success":false,"Code":"ResourceNotExists","Message":"resource does not exist"}`, "", 0, "ResourceNotExists", 1},
		{"billing_resource_not_exists_describe_denied", 200, `{"Success":false,"Code":"ResourceNotExists","Message":"resource does not exist"}`, "Forbidden.RAM", 1, "ResourceNotExists", 1},
		{"billing_other_error", 400, `{"Code":"NotAuthorized","Message":"conversion rejected"}`, "", 0, "NotAuthorized", 0},
		{"status_wait_not_found", 200, `{"Success":true}`, "InvalidLoadBalancerId.NotFound", 1, "", 2},
		{"pay_type_wait_not_found", 200, `{"Success":true}`, "InvalidLoadBalancerId.NotFound", 2, "", 3},
		{"status_wait_denied", 200, `{"Success":true}`, "Forbidden.RAM", 1, "Forbidden.RAM", 1},
		{"pay_type_wait_denied", 200, `{"Success":true}`, "Forbidden.RAM", 2, "Forbidden.RAM", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var conversions, describes, deletes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "ConvertChargeType":
					conversions.Add(1)
					if r.Form.Get("InstanceId") != "lb-force-delete" || r.Form.Get("SubscriptionType") != "Subscription" || r.Form.Get("ProductCode") != "slb" {
						t.Errorf("转换请求参数不符：%v", r.Form)
					}
					w.WriteHeader(tc.conversionStatus)
					_, _ = w.Write([]byte(tc.conversionBody))
				case "DescribeLoadBalancerAttribute":
					n := describes.Add(1)
					if tc.failDescribeAt > 0 && n >= tc.failDescribeAt {
						w.WriteHeader(http.StatusBadRequest)
						_, _ = fmt.Fprintf(w, `{"Code":%q,"Message":"describe rejected"}`, tc.describeError)
						return
					}
					_, _ = w.Write([]byte(`{"LoadBalancerId":"lb-force-delete","LoadBalancerStatus":"active","PayType":"PrePay"}`))
				case "DeleteLoadBalancer":
					deletes.Add(1)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"UnexpectedDelete","Message":"must not delete"}`))
				default:
					t.Errorf("非预期 Action：%s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			client := newSLBForceDeleteClient(t, server.URL)
			res := slb.ResourceLoadBalancer()
			res.Timeouts.Delete = schema.DefaultTimeout(20 * time.Second)
			d := res.Data(nil)
			d.SetId("lb-force-delete")
			if err := d.Set("payment_type", "Subscription"); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("force_delete", true); err != nil {
				t.Fatal(err)
			}
			err := res.Delete(d, client)
			if tc.wantError == "" {
				if err != nil {
					t.Errorf("确认资源不存在后应成功：%v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Errorf("应保留错误 %q，实际：%v", tc.wantError, err)
			}
			if conversions.Load() != 1 || describes.Load() != tc.wantDescribes || deletes.Load() != 0 {
				t.Errorf("调用次数 convert/describe/delete = %d/%d/%d，期望 1/%d/0", conversions.Load(), describes.Load(), deletes.Load(), tc.wantDescribes)
			}
		})
	}
}

func TestUnitSLBLoadBalancerForceDeleteEndpointFallback(t *testing.T) {
	var conversions atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("Action") != "ConvertChargeType" {
			t.Errorf("非预期 Action：%s", r.Form.Get("Action"))
		}
		n := conversions.Add(1)
		if n == 2 && r.Host != config.BssOpenAPIEndpointInternational {
			t.Errorf("未回退到国际 endpoint：%s", r.Host)
		}
		w.WriteHeader(http.StatusBadRequest)
		if n > 2 {
			// 给旧实现提供有限的失败出口，避免测试等待整个删除超时。
			_, _ = w.Write([]byte(`{"Code":"UnexpectedRetry","Message":"fallback repeated"}`))
			return
		}
		_, _ = w.Write([]byte(`{"Code":"NotApplicable","Message":"account not applicable"}`))
	}))
	defer server.Close()
	client := newSLBForceDeleteClient(t, server.URL)
	// 代理只返回模拟响应，不转发请求；硬编码的国际域名也不会访问外网。
	t.Setenv("HTTP_PROXY", server.URL)
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	res := slb.ResourceLoadBalancer()
	res.Timeouts.Delete = schema.DefaultTimeout(20 * time.Second)
	d := res.Data(nil)
	d.SetId("lb-force-delete")
	if err := d.Set("payment_type", "Subscription"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("force_delete", true); err != nil {
		t.Fatal(err)
	}
	err := res.Delete(d, client)
	if err == nil || !strings.Contains(err.Error(), "NotApplicable") {
		t.Errorf("应返回国际 endpoint 的 NotApplicable：%v", err)
	}
	if got := conversions.Load(); got != 2 {
		t.Errorf("只允许一次回退，应调用两次，实际 %d 次", got)
	}
}

func TestUnitSLBLoadBalancerForceDeleteInactive(t *testing.T) {
	var conversions, describes, deletes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ConvertChargeType":
			conversions.Add(1)
			_, _ = w.Write([]byte(`{"Success":true}`))
		case "DescribeLoadBalancerAttribute":
			n := describes.Add(1)
			if deletes.Load() > 0 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"InvalidLoadBalancerId.NotFound","Message":"instance does not exist"}`))
				return
			}
			if n > 3 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"Code":"UnexpectedStatusWait","Message":"inactive must not block deletion after conversion"}`))
				return
			}
			payType := "PrePay"
			if n == 3 {
				payType = "PayOnDemand"
			}
			_, _ = fmt.Fprintf(w, `{"LoadBalancerId":"lb-force-delete","LoadBalancerStatus":"inactive","PayType":%q}`, payType)
		case "DeleteLoadBalancer":
			if describes.Load() < 3 {
				t.Error("付费类型尚未收敛就调用了 DeleteLoadBalancer")
			}
			deletes.Add(1)
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("非预期 Action：%s", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	client := newSLBForceDeleteClient(t, server.URL)
	res := slb.ResourceLoadBalancer()
	res.Timeouts.Delete = schema.DefaultTimeout(20 * time.Second)
	d := res.Data(nil)
	d.SetId("lb-force-delete")
	if err := d.Set("payment_type", "Subscription"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set("force_delete", true); err != nil {
		t.Fatal(err)
	}
	if err := res.Delete(d, client); err != nil {
		t.Errorf("inactive 实例应在 PayType 收敛后删除：%v", err)
	}
	if conversions.Load() != 1 || describes.Load() != 4 || deletes.Load() != 1 {
		t.Errorf("调用次数 convert/describe/delete = %d/%d/%d，期望 1/4/1", conversions.Load(), describes.Load(), deletes.Load())
	}
}

func TestUnitSLBLoadBalancerForceDeleteDeadline(t *testing.T) {
	for _, tc := range []struct {
		name          string
		wantDescribes int32
	}{
		{"conversion_budget", 0},
		{"confirmation_budget", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var conversions, describes, deletes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = r.ParseForm()
				w.Header().Set("Content-Type", "application/json")
				switch r.Form.Get("Action") {
				case "ConvertChargeType":
					conversions.Add(1)
					if tc.name == "conversion_budget" {
						time.Sleep(1500 * time.Millisecond)
						_, _ = w.Write([]byte(`{"Success":true}`))
						return
					}
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"Code":"BillingRouteMissing","Message":"billing route missing"}`))
				case "DescribeLoadBalancerAttribute":
					describes.Add(1)
					if tc.name == "confirmation_budget" {
						time.Sleep(4 * time.Second)
					}
					_, _ = w.Write([]byte(`{"LoadBalancerId":"lb-force-delete","LoadBalancerStatus":"active","PayType":"PrePay"}`))
				case "DeleteLoadBalancer":
					deletes.Add(1)
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"Code":"UnexpectedDelete","Message":"must not delete"}`))
				default:
					t.Errorf("非预期 Action：%s", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			client := newSLBForceDeleteClient(t, server.URL)
			res := slb.ResourceLoadBalancer()
			res.Timeouts.Delete = schema.DefaultTimeout(2 * time.Second)
			d := res.Data(nil)
			d.SetId("lb-force-delete")
			if err := d.Set("payment_type", "Subscription"); err != nil {
				t.Fatal(err)
			}
			if err := d.Set("force_delete", true); err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			err := res.Delete(d, client)
			elapsed := time.Since(start)
			if err == nil {
				t.Error("删除预算耗尽后应返回错误")
			}
			if elapsed > 3200*time.Millisecond {
				t.Errorf("删除耗时 %s，超过共享预算容差 3200ms", elapsed)
			}
			if conversions.Load() != 1 || describes.Load() != tc.wantDescribes || deletes.Load() != 0 {
				t.Errorf("convert/describe/delete = %d/%d/%d，期望 1/%d/0", conversions.Load(), describes.Load(), deletes.Load(), tc.wantDescribes)
			}
		})
	}
}

func newSLBForceDeleteClient(t *testing.T, serverURL string) *client.AliyunClient {
	t.Helper()
	for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"} {
		t.Setenv(name, "")
	}
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-test-access-key").
		SetAccessKeySecret("unit-test-access-key-secret"))
	if err != nil {
		t.Fatal(err)
	}
	var endpoints sync.Map
	endpoint := strings.TrimPrefix(serverURL, "http://")
	endpoints.Store("slb", endpoint)
	endpoints.Store("bssopenapi", endpoint)
	c, err := client.NewClient(&config.Config{
		SkipRegionValidation: true,
		RegionId:             "cn-beijing",
		Protocol:             "HTTP",
		AccountType:          "Normal",
		AccessKey:            "unit-test-access-key",
		SecretKey:            "unit-test-access-key-secret",
		Credential:           credential,
		Endpoints:            &endpoints,
		SignVersion:          &sync.Map{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAccAliCloudSLBLoadBalancer_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslbloadbalancer%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSlbLoadBalancerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"address_ip_version":   "ipv4",
					"period":               "1",
					"load_balancer_name":   "${var.name}",
					"load_balancer_spec":   "slb.s3.small",
					"internet_charge_type": "PayByBandwidth",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name":   name,
						"load_balancer_spec":   "slb.s3.small",
						"internet_charge_type": "PayByBandwidth",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"payment_type": "PayAsYouGo",
					"period":       "2",
					"bandwidth":    `5`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": "5",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_protection": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_protection": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_protection": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_protection": "off",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name": name + "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name": name + "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_status": "ConsoleProtection",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_status": "ConsoleProtection",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_reason": "tf-test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_reason": "tf-test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_spec": "slb.s2.small",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_spec": "slb.s2.small",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "inactive",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "inactive",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "active",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "active",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name":             "${var.name}",
					"modification_protection_status": "ConsoleProtection",
					"load_balancer_spec":             "slb.s1.small",
					"bandwidth":                      `1`,
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name":             name,
						"modification_protection_status": "ConsoleProtection",
						"load_balancer_spec":             "slb.s1.small",
						"bandwidth":                      `1`,
						"tags.%":                         "2",
						"tags.Created":                   "TF-update",
						"tags.For":                       "Test-update",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "1",
						"tags.Created": "TF-update",
						"tags.For":     NOSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": CLEARMAP,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": NOSET,
						"tags.For":     NOSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// ModifyLoadBalancerInternetSpec: changing the public billing mode takes effect at
				// 00:00 the next day, so the readback keeps PayByBandwidth during this test and the
				// pending switch is expected in the plan. Under PayByTraffic the Bandwidth value is
				// not applied either (CreateLoadBalancer), so no exact value is asserted.
				ExpectNonEmptyPlan: true,
				Config: testAccConfig(map[string]interface{}{
					"internet_charge_type": "PayByTraffic",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": CHECKSET,
					}),
				),
			},
		},
	})
}

var AliCloudSlbLoadBalancerMap0 = map[string]string{
	"address":                        CHECKSET,
	"address_ip_version":             "ipv4",
	"address_type":                   "internet",
	"bandwidth":                      CHECKSET,
	"delete_protection":              "off",
	"internet_charge_type":           "PayByBandwidth",
	"load_balancer_name":             "",
	"master_zone_id":                 CHECKSET,
	"modification_protection_reason": "",
	"modification_protection_status": CHECKSET,
	"payment_type":                   "PayAsYouGo",
	"resource_group_id":              CHECKSET,
	"slave_zone_id":                  CHECKSET,
	"load_balancer_spec":             "slb.s1.small",
	"instance_charge_type":           "PayBySpec",
	"status":                         "active",
	"tags.#":                         "0",
	"vpc_id":                         "",
	"vswitch_id":                     "",
}

func AliCloudSlbLoadBalancerBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}
`, name)
}

func TestAccAliCloudSLBLoadBalancer_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbLoadBalancerMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslbloadbalancer%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSlbLoadBalancerBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"address_type":       "intranet",
					"load_balancer_name": "${var.name}",
					"load_balancer_spec": "slb.s1.small",
					"vswitch_id":         "${alicloud_vswitch.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_type":       "intranet",
						"load_balancer_name": name,
						"load_balancer_spec": "slb.s1.small",
						"vswitch_id":         CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_protection": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_protection": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name": name + "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name": name + "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_status": "NonProtection",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_status": "NonProtection",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_spec": "slb.s2.small",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_spec": "slb.s2.small",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "inactive",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "inactive",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "active",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "active",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_protection":              "off",
					"load_balancer_name":             "${var.name}",
					"modification_protection_status": "ConsoleProtection",
					"load_balancer_spec":             "slb.s1.small",
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_protection":              "off",
						"load_balancer_name":             name,
						"modification_protection_status": "ConsoleProtection",
						"load_balancer_spec":             "slb.s1.small",
						"tags.%":                         "2",
						"tags.Created":                   "TF-update",
						"tags.For":                       "Test-update",
					}),
				),
			},
		},
	})
}

var AliCloudSlbLoadBalancerMap1 = map[string]string{
	"address":                        CHECKSET,
	"address_ip_version":             "ipv4",
	"address_type":                   "intranet",
	"bandwidth":                      CHECKSET,
	"delete_protection":              "off",
	"internet_charge_type":           "PayByTraffic",
	"load_balancer_name":             "",
	"master_zone_id":                 CHECKSET,
	"modification_protection_reason": "",
	"modification_protection_status": CHECKSET,
	"payment_type":                   "PayAsYouGo",
	"resource_group_id":              CHECKSET,
	"slave_zone_id":                  CHECKSET,
	"load_balancer_spec":             "slb.s1.small",
	"status":                         "active",
	"tags.#":                         "0",
	"vpc_id":                         CHECKSET,
	"vswitch_id":                     CHECKSET,
}

func AliCloudSlbLoadBalancerBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}


	data "alicloud_slb_zones" "default" {
		available_slb_address_type = "vpc"
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/24"
  		zone_id      = data.alicloud_slb_zones.default.zones.0.id
	}
`, name)
}

func AliCloudSlbLoadBalancerVpcDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_slb_zones" "default" {
  available_slb_address_type = "vpc"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/24"
  zone_id      = data.alicloud_slb_zones.default.zones.0.id
}

resource "alicloud_vpc" "default2" {
  vpc_name   = "${var.name}-2"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default2" {
  vswitch_name = "${var.name}-2"
  vpc_id       = alicloud_vpc.default2.id
  cidr_block   = "172.16.192.0/24"
  zone_id      = data.alicloud_slb_zones.default.zones.0.id
}
`, name)
}

func TestAccAliCloudSLBLoadBalancer_vpcId(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbLoadBalancerMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslbloadbalancervpc%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSlbLoadBalancerVpcDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"address_type":       "intranet",
					"load_balancer_name": "${var.name}",
					"load_balancer_spec": "slb.s1.small",
					"vpc_id":             "${alicloud_vpc.default.id}",
					"vswitch_id":         "${alicloud_vswitch.default.id}",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_type":       "intranet",
						"load_balancer_name": name,
						"load_balancer_spec": "slb.s1.small",
						"vpc_id":             CHECKSET,
						"vswitch_id":         CHECKSET,
						"tags.%":             "2",
						"tags.Created":       "TF",
						"tags.For":           "Test",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "vpc_id", "alicloud_vpc.default", "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Switch to a vswitch of another VPC without configuring vpc_id again:
				// the replacement must derive the VPC from the new vswitch.
				Config: testAccConfig(map[string]interface{}{
					"address_type":       "intranet",
					"load_balancer_name": "${var.name}",
					"load_balancer_spec": "slb.s1.small",
					"vpc_id":             REMOVEKEY,
					"vswitch_id":         "${alicloud_vswitch.default2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_type":       "intranet",
						"load_balancer_name": name,
						"load_balancer_spec": "slb.s1.small",
						"vpc_id":             CHECKSET,
						"vswitch_id":         CHECKSET,
						"tags.%":             "2",
						"tags.Created":       "TF",
						"tags.For":           "Test",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "vpc_id", "alicloud_vpc.default2", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "vswitch_id", "alicloud_vswitch.default2", "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudSLBLoadBalancer_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbLoadBalancerMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslbloadbalancer%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSlbLoadBalancerBasicDependence2)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"address_type":                   "intranet",
					"load_balancer_name":             name,
					"specification":                  "slb.s1.small",
					"vswitch_id":                     "${alicloud_vswitch.default.id}",
					"address":                        "${cidrhost(alicloud_vswitch.default.cidr_block, 1)}",
					"master_zone_id":                 "${local.slb_master_zone}",
					"modification_protection_status": "ConsoleProtection",
					"modification_protection_reason": name,
					"payment_type":                   "PayAsYouGo",
					"resource_group_id":              "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"slave_zone_id":                  "${local.slb_slave_zone}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_type":                   "intranet",
						"load_balancer_name":             name,
						"specification":                  "slb.s1.small",
						"vswitch_id":                     CHECKSET,
						"address":                        CHECKSET,
						"master_zone_id":                 CHECKSET,
						"modification_protection_status": "ConsoleProtection",
						"modification_protection_reason": name,
						"payment_type":                   "PayAsYouGo",
						"resource_group_id":              CHECKSET,
						"slave_zone_id":                  CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudSLBLoadBalancer_basic3(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbLoadBalancerMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslbloadbalancer%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSlbLoadBalancerBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name":   "${var.name}",
					"load_balancer_spec":   "slb.s3.small",
					"internet_charge_type": "PayByTraffic",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name":   name,
						"load_balancer_spec":   "slb.s3.small",
						"internet_charge_type": "PayByTraffic",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_charge_type": "PayByCLCU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_charge_type": "PayByCLCU",
						"load_balancer_spec":   "slb.lcu.elastic",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudSLBLoadBalancer_basic4(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_slb_load_balancer.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudSlbLoadBalancerMap2)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return slb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeSlbLoadBalancer")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslbloadbalancer%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudSlbLoadBalancerBasicDependence2)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"address_type":         "intranet",
					"load_balancer_name":   name,
					"vswitch_id":           "${alicloud_vswitch.default.id}",
					"address":              "${cidrhost(alicloud_vswitch.default.cidr_block, 1)}",
					"master_zone_id":       "${local.slb_master_zone}",
					"resource_group_id":    "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"slave_zone_id":        "${local.slb_slave_zone}",
					"instance_charge_type": "PayByCLCU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_type":       "intranet",
						"load_balancer_name": name,
						"specification":      "slb.lcu.elastic",
						"load_balancer_spec": "slb.lcu.elastic",
						"vswitch_id":         CHECKSET,
						"address":            CHECKSET,
						"master_zone_id":     CHECKSET,
						"payment_type":       "PayAsYouGo",
						"resource_group_id":  CHECKSET,
						"slave_zone_id":      CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_protection": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_protection": "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delete_protection": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delete_protection": "off",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name": name + "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name": name + "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_status": "ConsoleProtection",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_status": "ConsoleProtection",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"modification_protection_reason": "tf-test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"modification_protection_reason": "tf-test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "inactive",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "inactive",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "active",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "active",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"load_balancer_name":             "${var.name}",
					"modification_protection_status": "ConsoleProtection",
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"load_balancer_name":             name,
						"modification_protection_status": "ConsoleProtection",
						"tags.%":                         "2",
						"tags.Created":                   "TF-update",
						"tags.For":                       "Test-update",
					}),
				),
			},
		},
	})
}

var AliCloudSlbLoadBalancerMap2 = map[string]string{
	"address_ip_version":   "ipv4",
	"address_type":         "intranet",
	"bandwidth":            CHECKSET,
	"delete_protection":    "off",
	"internet_charge_type": "PayByTraffic",
	"resource_group_id":    CHECKSET,
	"slave_zone_id":        CHECKSET,
	"load_balancer_spec":   "slb.s1.small",
	"status":               "active",
	"tags.#":               "0",
}

func AliCloudSlbLoadBalancerBasicDependence2(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}

	data "alicloud_slb_zones" "default" {
		available_slb_address_type = "vpc"
	}

	locals {
		slb_zone_pairs  = sort([for z in data.alicloud_slb_zones.default.zones : "${z.master_zone_id}|${z.slave_zone_id}" if z.slave_zone_id != ""])
		slb_master_zone = split("|", local.slb_zone_pairs[0])[0]
		slb_slave_zone  = split("|", local.slb_zone_pairs[0])[1]
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "192.168.0.0/16"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "192.168.192.0/24"
		zone_id      = local.slb_master_zone
	}
`, name)
}

const (
	// slbLoadBalancerTagsLimit is the documented tags contract shared by
	// alicloud_slb and alicloud_slb_load_balancer: Slb 2014-05-15
	// CreateLoadBalancer.Tag and TagResources allow at most 20 tags.
	slbLoadBalancerTagsLimit = 20
)

// slbLoadBalancerTagsMap builds a tags value with the given key prefix:
// null for an omitted tags argument, otherwise a map of the given size.
// The raw map mirrors the same tags for the plain resource configuration.
func slbLoadBalancerTagsMap(prefix string, n int) (cty.Value, map[string]interface{}) {
	if n < 0 {
		return cty.NullVal(cty.Map(cty.String)), nil
	}
	tags := make(map[string]cty.Value, n)
	tagsRaw := make(map[string]interface{}, n)
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("%s-%02d", prefix, i)
		value := fmt.Sprintf("%s-value-%02d", prefix, i)
		tags[key] = cty.StringVal(value)
		tagsRaw[key] = value
	}
	return cty.MapVal(tags), tagsRaw
}

// slbLoadBalancerTagsRawValue mirrors how Terraform hands a planned value to
// the SDK: every attribute is present with its core type, unconfigured ones
// null, and only the tags attribute populated.
func slbLoadBalancerTagsRawValue(loadBalancerResource *schema.Resource, tags cty.Value) cty.Value {
	attrs := map[string]cty.Value{}
	for name, attributeType := range loadBalancerResource.CoreConfigSchema().ImpliedType().AttributeTypes() {
		attrs[name] = cty.NullVal(attributeType)
	}
	attrs["tags"] = tags
	return cty.ObjectVal(attrs)
}

// slbLoadBalancerTagsState builds the diff input state: an empty state for
// create, and an existing instance for update. The flatmap stores the state
// tags ("tags.%", "tags.<key>") the SDK readers understand, RawState keeps
// the cty object form the tags-count guard compares against.
func slbLoadBalancerTagsState(existing bool, loadBalancerResource *schema.Resource, tags cty.Value, tagsRaw map[string]interface{}) *terraform.InstanceState {
	if !existing {
		return &terraform.InstanceState{}
	}
	attributes := map[string]string{
		"id": "lb-test",
	}
	if tagsRaw != nil {
		attributes["tags.%"] = fmt.Sprintf("%d", len(tagsRaw))
		for key, value := range tagsRaw {
			attributes["tags."+key] = value.(string)
		}
	}
	return &terraform.InstanceState{
		ID:         "lb-test",
		Attributes: attributes,
		RawState:   slbLoadBalancerTagsRawValue(loadBalancerResource, tags),
	}
}

// slbLoadBalancerTagsCountError requires err to be the plan-time tags-count
// rejection for the given count, naming both the contract limit and the
// configured number of tags.
func slbLoadBalancerTagsCountError(t *testing.T, err error, count int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a tags-count error for %d tags, got nil", count)
	}
	message := err.Error()
	if !strings.Contains(message, fmt.Sprintf("maximum of %d tags", slbLoadBalancerTagsLimit)) {
		t.Fatalf("tags-count error for %d tags must name the limit, got: %v", count, err)
	}
	if !strings.Contains(message, fmt.Sprintf("got %d", count)) {
		t.Fatalf("tags-count error for %d tags must name the count, got: %v", count, err)
	}
}

// TestUnitSlbLoadBalancerTagsCount covers the plan-time guard on the tags
// count shared by both public resource names: configurations with more than
// slbLoadBalancerTagsLimit tags are rejected before any OpenAPI call, while
// the boundary value and omitted tags keep diffing cleanly, both on create
// and on update. An existing instance whose state carries the same
// over-limit tags keeps diffing cleanly, including when an unrelated field
// changes, but replacing fewer tags, a same-size key change or deleting one
// tag while still over the limit is rejected.
func TestUnitSlbLoadBalancerTagsCount(t *testing.T) {
	loadBalancerResource := slb.ResourceLoadBalancer()

	cases := []struct {
		name      string
		tagsCount int
		stateTags int
		expectErr bool
	}{
		{"no tags", -1, -1, false},
		{"under limit", 3, -1, false},
		{"boundary limit", slbLoadBalancerTagsLimit, -1, false},
		{"one over limit", slbLoadBalancerTagsLimit + 1, -1, true},
		{"customer scenario of 11 tags", 11, -1, false},
		{"over limit replacing fewer state tags", slbLoadBalancerTagsLimit + 1, 3, true},
		{"over limit with same count and changed keys", slbLoadBalancerTagsLimit + 1, -2, true},
		{"unchanged tags over limit", slbLoadBalancerTagsLimit + 1, -3, false},
		{"over-limit state reduced to boundary", slbLoadBalancerTagsLimit, slbLoadBalancerTagsLimit + 1, false},
	}

	for _, c := range cases {
		for _, existing := range []bool{false, true} {
			mode := "create"
			if existing {
				mode = "update"
			}
			tags, tagsRaw := slbLoadBalancerTagsMap("tag", c.tagsCount)
			rawConfig := slbLoadBalancerTagsRawValue(loadBalancerResource, tags)

			var stateTags cty.Value
			var stateTagsRaw map[string]interface{}
			switch c.stateTags {
			case -3:
				stateTags, stateTagsRaw = tags, tagsRaw
			case -2:
				stateTags, stateTagsRaw = slbLoadBalancerTagsMap("state", c.tagsCount)
			default:
				stateTags, stateTagsRaw = slbLoadBalancerTagsMap("state", c.stateTags)
			}

			expectErr := c.tagsCount > slbLoadBalancerTagsLimit
			if existing {
				expectErr = c.expectErr
			}

			state := slbLoadBalancerTagsState(existing, loadBalancerResource, stateTags, stateTagsRaw)
			state.RawConfig = rawConfig

			cfg := map[string]interface{}{}
			if tagsRaw != nil {
				cfg["tags"] = tagsRaw
			}
			_, err := loadBalancerResource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), nil)
			if expectErr {
				slbLoadBalancerTagsCountError(t, err, c.tagsCount)
			} else if err != nil {
				t.Fatalf("case %q (%s): unexpected diff error for %d tags: %v", c.name, mode, c.tagsCount, err)
			}
		}
	}

	// An existing instance whose state carries the same over-limit tags must
	// keep diffing cleanly when an unrelated field changes: once as a plain
	// update and once through the SDK's requires-new second CustomizeDiff
	// pass, which re-runs the guard with the state readers reset.
	for _, c := range []struct {
		name            string
		stateField      string
		stateValue      string
		configValue     interface{}
		wantRequiresNew bool
	}{
		{"unrelated non-ForceNew field change", "load_balancer_name", "tf-testAcc-old", "tf-testAcc-new", false},
		{"unrelated ForceNew field change", "resource_group_id", "rg-old", "rg-new", true},
	} {
		tags, tagsRaw := slbLoadBalancerTagsMap("tag", slbLoadBalancerTagsLimit+1)
		state := slbLoadBalancerTagsState(true, loadBalancerResource, tags, tagsRaw)
		state.Attributes[c.stateField] = c.stateValue
		state.RawConfig = slbLoadBalancerTagsRawValue(loadBalancerResource, tags)

		cfg := map[string]interface{}{
			"tags":       tagsRaw,
			c.stateField: c.configValue,
		}
		diff, err := loadBalancerResource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), nil)
		if err != nil {
			t.Fatalf("%s: unchanged over-limit tags must not fail the diff: %v", c.name, err)
		}
		if c.wantRequiresNew && (diff == nil || !diff.RequiresNew()) {
			t.Fatalf("%s: expected a requires-new diff to exercise the second CustomizeDiff pass", c.name)
		}
	}

	// Deleting one tag from an over-limit state still leaves the
	// configuration above the contract limit and must be rejected.
	{
		stateTags, stateTagsRaw := slbLoadBalancerTagsMap("tag", slbLoadBalancerTagsLimit+2)
		tags, tagsRaw := slbLoadBalancerTagsMap("tag", slbLoadBalancerTagsLimit+1)
		state := slbLoadBalancerTagsState(true, loadBalancerResource, stateTags, stateTagsRaw)
		state.RawConfig = slbLoadBalancerTagsRawValue(loadBalancerResource, tags)

		cfg := map[string]interface{}{"tags": tagsRaw}
		_, err := loadBalancerResource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), nil)
		slbLoadBalancerTagsCountError(t, err, slbLoadBalancerTagsLimit+1)
	}

	// Regression for the unknown-value path: a configuration whose tags carry
	// unknown element values over the limit (same key set as the state) must
	// fail with the explicit count error. Comparing the state tags against a
	// partially unknown configuration yields an unknown equality result, and
	// reading that result as a plain bool used to panic inside go-cty.
	{
		tags, tagsRaw := slbLoadBalancerTagsMap("tag", slbLoadBalancerTagsLimit+1)
		unknownTags := make(map[string]cty.Value, len(tagsRaw))
		for key := range tagsRaw {
			unknownTags[key] = cty.UnknownVal(cty.String)
		}
		rawConfig := slbLoadBalancerTagsRawValue(loadBalancerResource, cty.MapVal(unknownTags))
		state := slbLoadBalancerTagsState(true, loadBalancerResource, tags, tagsRaw)
		state.RawConfig = rawConfig

		cfg := map[string]interface{}{"tags": tagsRaw}
		_, err := loadBalancerResource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), nil)
		slbLoadBalancerTagsCountError(t, err, slbLoadBalancerTagsLimit+1)
	}

	// Tags that are wholly unknown cannot be counted at plan time; the guard
	// must defer validation instead of rejecting the configuration.
	{
		tags, tagsRaw := slbLoadBalancerTagsMap("tag", slbLoadBalancerTagsLimit+1)
		unknownTags := cty.UnknownVal(loadBalancerResource.CoreConfigSchema().ImpliedType().AttributeTypes()["tags"])
		state := slbLoadBalancerTagsState(true, loadBalancerResource, tags, tagsRaw)
		state.RawConfig = slbLoadBalancerTagsRawValue(loadBalancerResource, unknownTags)

		cfg := map[string]interface{}{"tags": tagsRaw}
		if _, err := loadBalancerResource.Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), nil); err != nil {
			t.Fatalf("wholly unknown tags must defer the tag-count validation, got: %v", err)
		}
	}
}
