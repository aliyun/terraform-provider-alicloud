package esa_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test ESA CacheReserveInstance. >>> Resource test cases, automatically generated.
// Test ESA CacheReserveInstance. <<< Resource test cases, automatically generated.// Test Esa CacheReserveInstance. >>> Resource test cases, automatically generated.
// Case CacheReserveInstance_test 10493
func TestAccAliCloudEsaCacheReserveInstance_basic10493(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_esa_cache_reserve_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudEsaCacheReserveInstanceMap10493)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaCacheReserveInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccesa%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudEsaCacheReserveInstanceBasicDependence10493)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"quota_gb":     "10240",
					"cr_region":    "CN-beijing",
					"auto_renew":   "true",
					"period":       "1",
					"payment_type": "Subscription",
					"auto_pay":     "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"quota_gb":     "10240",
						"cr_region":    "CN-beijing",
						"auto_renew":   "true",
						"period":       "1",
						"payment_type": "Subscription",
						"auto_pay":     "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"quota_gb": "51200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"quota_gb": "51200",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auto_pay", "auto_renew"},
			},
		},
	})
}

func TestUnitEsaCacheReserveInstanceReadRetriesTooManyRequests(t *testing.T) {
	for _, tc := range []struct {
		name         string
		code         string
		message      string
		wantRequests int32
		wantErr      bool
	}{
		{name: "retry_then_success", code: "TooManyRequests", message: "code: 400, Too many requests.Please try again later.", wantRequests: 2},
		{name: "same_code_unrelated_message", code: "TooManyRequests", message: "invalid parameter", wantRequests: 1, wantErr: true},
		{name: "same_message_other_code", code: "InvalidParameter", message: "too many requests", wantRequests: 1, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
				}
				if got := r.Form.Get("Action"); got != "ListCacheReserveInstances" {
					t.Errorf("Action = %q, want ListCacheReserveInstances", got)
				}
				if got := r.Form.Get("InstanceId"); got != "cr-unit-test" {
					t.Errorf("InstanceId = %q, want cr-unit-test", got)
				}
				requestNumber := atomic.AddInt32(&requests, 1)
				w.Header().Set("Content-Type", "application/json")
				if requestNumber == 1 {
					w.WriteHeader(http.StatusBadRequest)
					if err := json.NewEncoder(w).Encode(map[string]string{
						"Code": tc.code, "Message": tc.message,
					}); err != nil {
						t.Errorf("encode error response: %v", err)
					}
					return
				}
				if err := json.NewEncoder(w).Encode(map[string]interface{}{
					"InstanceInfo": []map[string]interface{}{{"InstanceId": "cr-unit-test", "Status": "online"}},
				}); err != nil {
					t.Errorf("encode success response: %v", err)
				}
			}))
			t.Cleanup(server.Close)

			credential, err := credentials.NewCredential(new(credentials.Config).
				SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
			if err != nil {
				t.Fatal(err)
			}
			endpoint := strings.TrimPrefix(server.URL, "http://")
			t.Setenv("NO_PROXY", endpoint)
			endpoints := new(sync.Map)
			client, err := client.NewClient(&config.Config{
				AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
				RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
				Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			endpoints.Store("esa", endpoint)

			object, err := esa.NewService(client).DescribeEsaCacheReserveInstance("cr-unit-test")
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected terminal API error")
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if got := object["InstanceId"]; got != "cr-unit-test" {
					t.Errorf("InstanceId = %#v, want cr-unit-test", got)
				}
			}
			if got := atomic.LoadInt32(&requests); got != tc.wantRequests {
				t.Errorf("requests = %d, want %d", got, tc.wantRequests)
			}
		})
	}
}

var AlicloudEsaCacheReserveInstanceMap10493 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudEsaCacheReserveInstanceBasicDependence10493(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}


`, name)
}

// Test Esa CacheReserveInstance. <<< Resource test cases, automatically generated.
