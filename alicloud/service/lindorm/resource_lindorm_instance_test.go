package lindorm_test

import (
	"fmt"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/lindorm"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// lindormTestClientForRegion delegates the package-level sweeper client to the
// shared sweep.SharedClientForRegion, which isolates the per-region endpoint
// cache and keeps signVersion, AK/STS, AccountId and AccountType.
func lindormTestClientForRegion(region string) (*connectivity.AliyunClient, error) {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return nil, err
	}
	return rawClient.(*connectivity.AliyunClient), nil
}

func init() {
	resource.AddTestSweepers("alicloud_lindorm_instance", &resource.Sweeper{
		Name: "alicloud_lindorm_instance",
		F:    testSweepLindormInstances,
	})
}

func testSweepLindormInstances(region string) error {
	rawClient, err := lindormTestClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient
	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}
	action := "GetLindormInstanceList"
	request := make(map[string]interface{})
	request["PageSize"] = helper.PageSizeLarge
	request["PageNumber"] = 1
	var response map[string]interface{}
	lindormInstanceIds := make([]string, 0)
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("hitsdb", "2020-06-15", action, nil, request, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_lindorm_instances", action, errs.AlibabaCloudSdkGoERROR)
		}
		resp, err := jsonpath.Get("$.InstanceList", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.InstanceList", response)
		}
		result, _ := resp.([]interface{})
		for _, v := range result {
			skip := true
			item := v.(map[string]interface{})
			if os.Getenv("ALICLOUD_SWEEP_ALL_RESOURCES") != "true" {
				for _, prefix := range prefixes {
					if strings.HasPrefix(strings.ToLower(fmt.Sprint(item["InstanceAlias"])), strings.ToLower(prefix)) {
						skip = false
						break
					}
				}
				if skip {
					log.Printf("[INFO] Skipping Lindorm Instance: %v (%v)", item["InstanceAlias"], item["InstanceId"])
					continue
				}
			}
			lindormInstanceIds = append(lindormInstanceIds, fmt.Sprint(item["InstanceId"]))
		}
		if len(result) < helper.PageSizeLarge {
			break
		}
		request["PageNumber"] = request["PageNumber"].(int) + 1
	}

	for _, id := range lindormInstanceIds {
		log.Printf("[INFO] Deleting Lindorm Instance: %s", id)
		action := "ReleaseLindormInstance"
		request := map[string]interface{}{
			"InstanceId": id,
		}
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			_, err = client.RpcPost("hitsdb", "2020-06-15", action, nil, request, false)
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
			log.Printf("[ERROR] Failed to delete lindorm Instance (%s): %s", id, err)
		}
	}
	return nil
}

func TestAccAliCloudLindormInstance_basic0(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []connectivity.Region{"eu-central-1"})
	resourceId := "alicloud_lindorm_instance.default_0"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudLindormInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return lindorm.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeLindormInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccLindorminstance%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudLindormInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"disk_category":             "cloud_efficiency",
					"payment_type":              "PayAsYouGo",
					"zone_id":                   "${data.alicloud_zones.default.zones.0.id}",
					"vswitch_id":                "${data.alicloud_vswitches.default.ids[0]}",
					"instance_name":             "${var.name}",
					"file_engine_specification": "lindorm.c.xlarge",
					"file_engine_node_count":    "2",
					"instance_storage":          "80",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disk_category":             "cloud_efficiency",
						"payment_type":              "PayAsYouGo",
						"instance_name":             name,
						"file_engine_specification": "lindorm.c.xlarge",
						"file_engine_node_count":    "2",
						"instance_storage":          "80",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"file_engine_specification": "lindorm.c.xlarge-upd",
					"file_engine_node_count":    "3",
					"instance_storage":          "160",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_engine_node_count": "3",
						"instance_storage":       "160",
					}),
				),
			},
			// Field `file_engine_specification` only support lindorm.c.xlarge, so disable this upgrade test case
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"file_engine_specification": "lindorm.c.2xlarge",
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"file_engine_specification": "lindorm.c.2xlarge",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_series_engine_specification": "lindorm.g.2xlarge",
					"time_series_engine_node_count":    "2",
					"instance_storage":                 "320",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_series_engine_specification": "lindorm.g.2xlarge",
						"time_series_engine_node_count":    "2",
						"instance_storage":                 "320",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_series_engine_specification": "lindorm.g.4xlarge",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_series_engine_specification": "lindorm.g.4xlarge",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_series_engine_node_count": "3",
					"instance_storage":              "400",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_series_engine_node_count": "3",
						"instance_storage":              "400",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"table_engine_specification": "lindorm.g.4xlarge",
					"table_engine_node_count":    "2",
					"instance_storage":           "560",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"table_engine_specification": "lindorm.g.4xlarge",
						"table_engine_node_count":    "2",
						"instance_storage":           "560",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"table_engine_specification": "lindorm.c.8xlarge",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"table_engine_specification": "lindorm.c.8xlarge",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"table_engine_node_count": "3",
					"instance_storage":        "640",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"table_engine_node_count": "3",
						"instance_storage":        "640",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"search_engine_specification": "lindorm.g.2xlarge",
					"search_engine_node_count":    "2",
					"instance_storage":            "800",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"search_engine_specification": "lindorm.g.2xlarge",
						"search_engine_node_count":    "2",
						"instance_storage":            "800",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"search_engine_specification": "lindorm.g.4xlarge",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"search_engine_specification": "lindorm.g.4xlarge",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"search_engine_node_count": "3",
					"instance_storage":         "880",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"search_engine_node_count": "3",
						"instance_storage":         "880",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lts_node_specification": "lindorm.g.xlarge",
					"lts_node_count":         "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lts_node_specification": "lindorm.g.xlarge",
						"lts_node_count":         "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lts_node_specification": "lindorm.g.2xlarge",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lts_node_specification": "lindorm.g.2xlarge",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lts_node_count": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"lts_node_count": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_engine_specification": "lindorm.g.xlarge",
					"stream_engine_node_count":    "2",
					"instance_storage":            "1040",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stream_engine_specification": "lindorm.g.xlarge",
						"stream_engine_node_count":    "2",
						"instance_storage":            "1040",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_engine_specification": "lindorm.c.2xlarge",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stream_engine_specification": "lindorm.c.2xlarge",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_engine_node_count": "3",
					"instance_storage":         "1120",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stream_engine_node_count": "3",
						"instance_storage":         "1120",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cold_storage": "800",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cold_storage": "800",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_white_list": []string{"118.118.118.118"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_white_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_white_list": []string{"117.117.117.117", "116.116.116.116"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_white_list.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": name + "Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "Update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_storage": "1200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_storage": "1200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_proection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_proection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":      name,
					"deletion_proection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":      name,
						"deletion_proection": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF_Update",
						"For":     "HITS Update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF_Update",
						"tags.For":     "HITS Update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"pricing_cycle", "duration", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

func TestAccAliCloudLindormInstance_basic1(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []connectivity.Region{"eu-central-1"})
	resourceId := "alicloud_lindorm_instance.default_1"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudLindormInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return lindorm.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeLindormInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccLindorminstance%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudLindormInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"disk_category":             "cloud_efficiency",
					"payment_type":              "PayAsYouGo",
					"zone_id":                   "${data.alicloud_zones.default.zones.0.id}",
					"vswitch_id":                "${data.alicloud_vswitches.default.ids[0]}",
					"instance_name":             "${var.name}",
					"file_engine_specification": "lindorm.c.xlarge",
					"file_engine_node_count":    "2",
					"instance_storage":          "1920",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disk_category":             "cloud_efficiency",
						"payment_type":              "PayAsYouGo",
						"instance_name":             name,
						"file_engine_specification": "lindorm.c.xlarge",
						"file_engine_node_count":    "2",
						"instance_storage":          "1920",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_serires_engine_specification": "lindorm.g.2xlarge",
					"time_series_engine_node_count":     "2",
					"instance_storage":                  "4320",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_serires_engine_specification": "lindorm.g.2xlarge",
						"time_series_engine_node_count":     "2",
						"instance_storage":                  "4320",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_serires_engine_specification": "lindorm.g.4xlarge",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_serires_engine_specification": "lindorm.g.4xlarge",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_series_engine_node_count": "3",
					"instance_storage":              "5440",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_series_engine_node_count": "3",
						"instance_storage":              "5440",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"pricing_cycle", "duration", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

func TestAccAliCloudLindormInstance_basic2(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, connectivity.LindormInstanceRegions)
	resourceId := "alicloud_lindorm_instance.default_1"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudLindormInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return lindorm.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeLindormInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccLindorminstance%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudLindormInstanceBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"arch_version":               "2.0",
					"disk_category":              "cloud_efficiency",
					"payment_type":               "PayAsYouGo",
					"zone_id":                    "${data.alicloud_zones.default.zones.0.id}",
					"vswitch_id":                 "${data.alicloud_vswitches.default.ids[0]}",
					"primary_zone_id":            "${data.alicloud_zones.default.zones.0.id}",
					"primary_vswitch_id":         "${data.alicloud_vswitches.default.ids[0]}",
					"instance_name":              name,
					"table_engine_node_count":    "4",
					"table_engine_specification": "lindorm.g.2xlarge",
					//"core_spec":               "lindorm.i2.xlarge",
					"log_num":                "4",
					"log_single_storage":     "400",
					"arbiter_zone_id":        "${data.alicloud_zones.default.zones.1.id}",
					"arbiter_vswitch_id":     "${data.alicloud_vswitches.arbitervswitchid.ids[0]}",
					"standby_zone_id":        "${data.alicloud_zones.default.zones.2.id}",
					"log_spec":               "lindorm.sn1.large",
					"log_disk_category":      "cloud_efficiency",
					"core_single_storage":    "400",
					"standby_vswitch_id":     "${data.alicloud_vswitches.standbyvswitchid.ids[0]}",
					"multi_zone_combination": "ap-southeast-1-abc-aliyun",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disk_category":           "cloud_efficiency",
						"payment_type":            "PayAsYouGo",
						"zone_id":                 acctest.CHECKSET,
						"vswitch_id":              acctest.CHECKSET,
						"primary_zone_id":         acctest.CHECKSET,
						"primary_vswitch_id":      acctest.CHECKSET,
						"instance_name":           name,
						"table_engine_node_count": "4",
						"instance_storage":        acctest.CHECKSET,
						"core_spec":               acctest.CHECKSET,
						"log_num":                 "4",
						"log_single_storage":      "400",
						"arbiter_zone_id":         acctest.CHECKSET,
						"multi_zone_combination":  "ap-southeast-1-abc-aliyun",
						"arbiter_vswitch_id":      acctest.CHECKSET,
						"standby_zone_id":         acctest.CHECKSET,
						"log_spec":                "lindorm.sn1.large",
						"log_disk_category":       "cloud_efficiency",
						"core_single_storage":     "400",
						"standby_vswitch_id":      acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"core_single_storage": "440",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"core_single_storage": "440",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_single_storage": "440",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_single_storage": "440",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"table_engine_node_count": "8",
					"log_num":                 "8",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"table_engine_node_count": "8",
						"log_num":                 "8",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_spec": "lindorm.sn1.2xlarge",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_spec": "lindorm.sn1.2xlarge",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"pricing_cycle", "duration", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

func TestAccAliCloudLindormInstance_basic3(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []connectivity.Region{"eu-central-1"})
	resourceId := "alicloud_lindorm_instance.default_0"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudLindormInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return lindorm.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeLindormInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccLindorminstance%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudLindormInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"disk_category":           "local_ssd_pro",
					"payment_type":            "PayAsYouGo",
					"zone_id":                 "${data.alicloud_zones.default.zones.0.id}",
					"vswitch_id":              "${data.alicloud_vswitches.default.ids[0]}",
					"instance_name":           "${var.name}",
					"core_spec":               "lindorm.i2.4xlarge",
					"table_engine_node_count": "40",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disk_category":    "local_ssd_pro",
						"payment_type":     "PayAsYouGo",
						"instance_name":    name,
						"core_spec":        "lindorm.i2.4xlarge",
						"instance_storage": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_white_list": []string{"10.0.0.0/8", "11.0.0.0/8", "33.0.0.0/8"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_white_list.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_white_list": []string{"117.117.117.117", "116.116.116.116"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_white_list.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": name + "Update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": name + "Update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deletion_proection": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_proection": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":      name,
					"deletion_proection": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":      name,
						"deletion_proection": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"pricing_cycle", "duration", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

func TestAccAliCloudLindormInstance_twin(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []connectivity.Region{"eu-central-1"})
	resourceId := "alicloud_lindorm_instance.default_1"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudLindormInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return lindorm.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeLindormInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccLindorminstance%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudLindormInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id":                       "${data.alicloud_vswitches.default.ids[0]}",
					"disk_category":                    "cloud_efficiency",
					"payment_type":                     "Subscription",
					"cold_storage":                     "800",
					"deletion_proection":               "false",
					"duration":                         "1",
					"file_engine_node_count":           "2",
					"file_engine_specification":        "lindorm.c.xlarge",
					"instance_name":                    "${var.name}",
					"instance_storage":                 "800",
					"ip_white_list":                    []string{"10.0.0.0/8", "11.0.0.0/8", "33.0.0.0/8"},
					"lts_node_count":                   "2",
					"lts_node_specification":           "lindorm.g.xlarge",
					"pricing_cycle":                    "Month",
					"search_engine_node_count":         "2",
					"search_engine_specification":      "lindorm.g.xlarge",
					"table_engine_node_count":          "2",
					"table_engine_specification":       "lindorm.g.4xlarge",
					"time_series_engine_node_count":    "2",
					"time_series_engine_specification": "lindorm.g.2xlarge",
					"stream_engine_node_count":         "2",
					"stream_engine_specification":      "lindorm.g.xlarge",
					"vpc_id":                           "${data.alicloud_vpcs.default.ids.0}",
					"zone_id":                          "${data.alicloud_zones.default.zones.0.id}",
					"resource_group_id":                "${data.alicloud_resource_manager_resource_groups.default.groups.0.id}",
					"auto_renew":                       "true",
					"auto_renew_period":                "1",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "HITS",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch_id":                       acctest.CHECKSET,
						"disk_category":                    "cloud_efficiency",
						"payment_type":                     "Subscription",
						"cold_storage":                     "800",
						"deletion_proection":               "false",
						"file_engine_node_count":           "2",
						"file_engine_specification":        "lindorm.c.xlarge",
						"instance_name":                    name,
						"instance_storage":                 "800",
						"ip_white_list.#":                  "3",
						"lts_node_count":                   "2",
						"lts_node_specification":           "lindorm.g.xlarge",
						"pricing_cycle":                    "Month",
						"search_engine_node_count":         "2",
						"search_engine_specification":      "lindorm.g.xlarge",
						"table_engine_node_count":          "2",
						"table_engine_specification":       "lindorm.g.4xlarge",
						"time_series_engine_node_count":    "2",
						"time_series_engine_specification": "lindorm.g.2xlarge",
						"stream_engine_node_count":         "2",
						"stream_engine_specification":      "lindorm.g.xlarge",
						"vpc_id":                           acctest.CHECKSET,
						"resource_group_id":                acctest.CHECKSET,
						"tags.%":                           "2",
						"tags.Created":                     "TF",
						"tags.For":                         "HITS",
					}),
				),
			},
			{
				// Renewal changes are applied through the BSS SetRenewal API on
				// the update path; the hitsdb create API only takes the initial
				// values.
				Config: testAccConfig(map[string]interface{}{
					"auto_renew": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":        "true",
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":        "true",
						"auto_renew_period": "2",
					}),
				),
			},
			{
				// A subscription instance survives the destroy (no
				// CheckDestroy), so turn the renewal switch off before the
				// case ends: otherwise the case leaves an instance that keeps
				// auto-renewing every period indefinitely.
				Config: testAccConfig(map[string]interface{}{
					"auto_renew": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"pricing_cycle", "duration", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

func TestAccAliCloudLindormInstance_autoRenew(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []connectivity.Region{"cn-hangzhou"})
	resourceId := "alicloud_lindorm_instance.default_1"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudLindormInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return lindorm.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeLindormInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccLindorminstance%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudLindormInstanceAutoRenewDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		// A subscription instance cannot be released: destroy removes it from
		// the state only, so the resource still exists afterwards. Follow the
		// existing subscription case and skip the destroy check.
		CheckDestroy: nil,
		Steps: []resource.TestStep{
			{
				// A single-engine subscription instance, so the case also runs
				// on accounts where the Lindorm stream engine is not
				// purchasable. The lindorm.g.4xlarge module combination passes
				// the cn-hangzhou sale validation only in the cn-hangzhou-j
				// zone (the first data-source zone cn-hangzhou-b rejects the
				// purchase with SALE_VALIDATE_NO_SPECIFIC_CODE_FAILED), so pin
				// the zone where the combination was verified purchasable.
				Config: testAccConfig(map[string]interface{}{
					"vswitch_id":                 "${data.alicloud_vswitches.default.ids[0]}",
					"zone_id":                    "cn-hangzhou-j",
					"disk_category":              "cloud_efficiency",
					"payment_type":               "Subscription",
					"duration":                   "1",
					"pricing_cycle":              "Month",
					"instance_name":              "${var.name}",
					"table_engine_node_count":    "2",
					"table_engine_specification": "lindorm.g.4xlarge",
					"instance_storage":           "560",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disk_category":              "cloud_efficiency",
						"payment_type":               "Subscription",
						"instance_name":              name,
						"table_engine_node_count":    "2",
						"table_engine_specification": "lindorm.g.4xlarge",
					}),
				),
			},
			{
				// Renewal changes are applied through the BSS SetRenewal API on
				// the update path; the hitsdb create API only takes the initial
				// values.
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":        "true",
					"auto_renew_period": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":        "true",
						"auto_renew_period": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew": "false",
					}),
				),
			},
			{
				// Case variants of auto_renew keep planning and applying
				// successfully: the schema validation is case-insensitive and
				// the update renewal branch compares the value
				// case-insensitively, so "True" enables renewal just like
				// "true".
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":        "True",
					"auto_renew_period": "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":        "True",
						"auto_renew_period": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_renew":        "true",
					"auto_renew_period": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew":        "true",
						"auto_renew_period": "2",
					}),
				),
			},
			{
				// A subscription instance survives the destroy (no
				// CheckDestroy), so turn the renewal switch off before the
				// case ends: otherwise the case leaves an instance that keeps
				// auto-renewing every period indefinitely.
				Config: testAccConfig(map[string]interface{}{
					"auto_renew": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_renew": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"pricing_cycle", "duration", "auto_renew", "auto_renew_period"},
			},
		},
	})
}

var AliCloudLindormInstanceMap0 = map[string]string{
	"cold_storage":                  acctest.CHECKSET,
	"deletion_proection":            acctest.CHECKSET,
	"status":                        acctest.CHECKSET,
	"time_series_engine_node_count": acctest.CHECKSET,
	"file_engine_node_count":        acctest.CHECKSET,
	"lts_node_count":                acctest.CHECKSET,
	"search_engine_node_count":      acctest.CHECKSET,
	"core_spec":                     "",
	"table_engine_node_count":       acctest.CHECKSET,
	"instance_storage":              acctest.CHECKSET,
	"zone_id":                       acctest.CHECKSET,
	"disk_category":                 "cloud_efficiency",
	"payment_type":                  "PayAsYouGo",
	"vswitch_id":                    acctest.CHECKSET,
	"instance_name":                 acctest.CHECKSET,
	//"lts_node_specification":        acctest.CHECKSET,
	//"stream_engine_specification":   acctest.CHECKSET,
	//"file_engine_specification":     acctest.CHECKSET,
	//"search_engine_specification":   acctest.CHECKSET,
	//"table_engine_specification":    acctest.CHECKSET,
	"stream_engine_node_count":    acctest.CHECKSET,
	"service_type":                acctest.CHECKSET,
	"enabled_file_engine":         acctest.CHECKSET,
	"enabled_time_serires_engine": acctest.CHECKSET,
	"enabled_table_engine":        acctest.CHECKSET,
	"enabled_search_engine":       acctest.CHECKSET,
	"enabled_lts_engine":          acctest.CHECKSET,
	"enabled_stream_engine":       acctest.CHECKSET,
	"arch_version":                acctest.CHECKSET,
}

func AliCloudLindormInstanceBasicDependence0(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_zones" "default" {
		available_resource_creation = "VSwitch"
	}

	data "alicloud_vpcs" "default" {
		name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
		vpc_id = data.alicloud_vpcs.default.ids.0
		zone_id = data.alicloud_zones.default.zones.0.id
	}

	data "alicloud_resource_manager_resource_groups" "default" {
	}
`, name)
}

// AliCloudLindormInstanceAutoRenewDependence pins the subscription purchase
// to the cn-hangzhou-j zone: the data-source-driven first zone
// (cn-hangzhou-b) rejects the module combination used by the auto-renew
// case with SALE_VALIDATE_NO_SPECIFIC_CODE_FAILED.
func AliCloudLindormInstanceAutoRenewDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_vpcs" "default" {
		name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
		vpc_id = data.alicloud_vpcs.default.ids.0
		zone_id = "cn-hangzhou-j"
	}
`, name)
}

func AliCloudLindormInstanceBasicDependence1(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}
	
	data "alicloud_zones" "default" {
		available_resource_creation = "VSwitch"
	}

	data "alicloud_vpcs" "default" {
		name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
		vpc_id = data.alicloud_vpcs.default.ids.0
		zone_id = data.alicloud_zones.default.zones.0.id
	}

    data "alicloud_vswitches" "arbitervswitchid" {
		vpc_id = data.alicloud_vpcs.default.ids.0
		zone_id = data.alicloud_zones.default.zones.1.id
	}

    data "alicloud_vswitches" "standbyvswitchid" {
		vpc_id = data.alicloud_vpcs.default.ids.0
		zone_id = data.alicloud_zones.default.zones.2.id
	}
	
	data "alicloud_resource_manager_resource_groups" "default" {
	}
`, name)
}
