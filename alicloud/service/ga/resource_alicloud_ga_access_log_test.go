package ga_test

import (
	"context"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ga"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestUnitAliCloudGaAccessLogDelete(t *testing.T) {
	clientImpl := &client.AliyunClient{RegionId: "cn-hangzhou"}
	accessLog := ga.ResourceAlicloudGaAccessLog()

	newResourceData := func() *schema.ResourceData {
		d, _ := schema.InternalMap(accessLog.Schema).Data(nil, nil)
		d.MarkNewResource()
		d.SetId("ga-test-accesslog:lsn-test-accesslog:epg-test-accesslog")
		return d
	}

	patchRpcPost := func(f func(apiName string) (map[string]interface{}, error)) *gomonkey.Patches {
		return gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost", func(_ *client.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			return f(apiName)
		})
	}

	t.Run("off read-back completes the delete", func(t *testing.T) {
		var describeCalls int32
		patches := patchRpcPost(func(apiName string) (map[string]interface{}, error) {
			if apiName == "DescribeLogStoreOfEndpointGroup" {
				atomic.AddInt32(&describeCalls, 1)
				return map[string]interface{}{"Status": "off"}, nil
			}
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()

		start := time.Now()
		err := accessLog.Delete(newResourceData(), clientImpl)
		assert.Nil(t, err)
		assert.GreaterOrEqual(t, atomic.LoadInt32(&describeCalls), int32(1), "delete should poll the describe API at least once")
		assert.Less(t, time.Since(start), time.Minute, "delete should complete on off instead of waiting for the 3 minute timeout")
	})

	t.Run("not found read-back keeps completing the delete", func(t *testing.T) {
		patches := patchRpcPost(func(apiName string) (map[string]interface{}, error) {
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()

		err := accessLog.Delete(newResourceData(), clientImpl)
		assert.Nil(t, err)
	})

	t.Run("describe error is still propagated", func(t *testing.T) {
		patches := patchRpcPost(func(apiName string) (map[string]interface{}, error) {
			if apiName == "DescribeLogStoreOfEndpointGroup" {
				return nil, &tea.SDKError{
					Code:       tea.String("Forbidden.RAM"),
					Data:       tea.String("Forbidden.RAM"),
					Message:    tea.String("Forbidden.RAM"),
					StatusCode: tea.Int(403),
				}
			}
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()

		err := accessLog.Delete(newResourceData(), clientImpl)
		assert.NotNil(t, err)
	})

	t.Run("detach error is still propagated", func(t *testing.T) {
		patches := patchRpcPost(func(apiName string) (map[string]interface{}, error) {
			if apiName == "DetachLogStoreFromEndpointGroup" {
				return nil, &tea.SDKError{
					Code:       tea.String("Forbidden.RAM"),
					Data:       tea.String("Forbidden.RAM"),
					Message:    tea.String("Forbidden.RAM"),
					StatusCode: tea.Int(403),
				}
			}
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()

		err := accessLog.Delete(newResourceData(), clientImpl)
		assert.NotNil(t, err)
	})

	t.Run("on keeps the waiter running until its timeout", func(t *testing.T) {
		patches := patchRpcPost(func(apiName string) (map[string]interface{}, error) {
			if apiName == "DescribeLogStoreOfEndpointGroup" {
				return map[string]interface{}{"Status": "on"}, nil
			}
			return map[string]interface{}{}, nil
		})
		defer patches.Reset()

		conf := &retry.StateChangeConf{
			Target:     []string{},
			Pending:    []string{},
			Refresh:    ga.NewService(clientImpl).GaAccessLogDeleteStateRefreshFunc("ga-test-accesslog:lsn-test-accesslog:epg-test-accesslog"),
			Timeout:    2 * time.Second,
			MinTimeout: 100 * time.Millisecond,
		}
		_, err := conf.WaitForStateContext(context.Background())
		assert.NotNil(t, err, "an attached log store must not be reported as detached")
	})
}

func TestAccAliCloudGaAccessLog_basic0(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.GaSupportRegions)
	resourceId := "alicloud_ga_access_log.default"
	ra := acctest.ResourceAttrInit(resourceId, resourceAlicloudGaAccessLogMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ga.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeGaAccessLog")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(100, 999)
	name := fmt.Sprintf("tf-testacc%s-name%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudGaAccessLogBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"accelerator_id":     "${data.alicloud_ga_accelerators.default.accelerators.0.id}",
					"listener_id":        "${alicloud_ga_listener.default.id}",
					"endpoint_group_id":  "${alicloud_ga_endpoint_group.default.id}",
					"sls_project_name":   "${alicloud_log_project.default.name}",
					"sls_log_store_name": "${alicloud_log_store.default.name}",
					"sls_region_id":      acctest.DefaultRegionToTest,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"accelerator_id":     acctest.CHECKSET,
						"listener_id":        acctest.CHECKSET,
						"endpoint_group_id":  acctest.CHECKSET,
						"sls_project_name":   name,
						"sls_log_store_name": name,
						"sls_region_id":      acctest.DefaultRegionToTest,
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

var resourceAlicloudGaAccessLogMap = map[string]string{
	"status":             acctest.CHECKSET,
	"accelerator_id":     acctest.CHECKSET,
	"listener_id":        acctest.CHECKSET,
	"endpoint_group_id":  acctest.CHECKSET,
	"sls_project_name":   acctest.CHECKSET,
	"sls_log_store_name": acctest.CHECKSET,
	"sls_region_id":      acctest.CHECKSET,
}

func AlicloudGaAccessLogBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_ga_accelerators" "default" {
  		status = "active"
		bandwidth_billing_type = "BandwidthPackage"
	}

	resource "alicloud_log_project" "default" {
  		name = var.name
	}

	resource "alicloud_log_store" "default" {
  		project = alicloud_log_project.default.name
  		name    = var.name
	}

	resource "alicloud_ga_bandwidth_package" "default" {
		bandwidth      = 100
  		type           = "Basic"
  		bandwidth_type = "Basic"
  		payment_type   = "PayAsYouGo"
  		billing_type   = "PayBy95"
  		ratio          = 30
	}

	resource "alicloud_ga_bandwidth_package_attachment" "default" {
  		accelerator_id       = data.alicloud_ga_accelerators.default.accelerators.0.id
  		bandwidth_package_id = alicloud_ga_bandwidth_package.default.id
	}

	resource "alicloud_ga_listener" "default" {
  		accelerator_id = alicloud_ga_bandwidth_package_attachment.default.accelerator_id
  		port_ranges {
    		from_port = 80
    		to_port   = 80
  		}
	}

	resource "alicloud_eip_address" "default" {
  		payment_type = "PayAsYouGo"
	}

	resource "alicloud_ga_endpoint_group" "default" {
  		accelerator_id = alicloud_ga_listener.default.accelerator_id
		endpoint_configurations {
			endpoint = alicloud_eip_address.default.ip_address
			type     = "PublicIp"
			weight   = 20
		}
  		endpoint_group_region = "%s"
  		listener_id           = alicloud_ga_listener.default.id
}
`, name, acctest.DefaultRegionToTest)
}
