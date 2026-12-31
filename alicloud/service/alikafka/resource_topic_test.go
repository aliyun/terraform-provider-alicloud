package alikafka_test

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"testing"
	"time"

	alikafkasdk "github.com/aliyun/alibaba-cloud-sdk-go/services/alikafka"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	alikafka "github.com/aliyun/terraform-provider-alicloud/alicloud/service/alikafka"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func init() {
	resource.AddTestSweepers("alicloud_alikafka_topic", &resource.Sweeper{
		Name: "alicloud_alikafka_topic",
		F:    testSweepAlikafkaTopic,
	})
}

func testSweepAlikafkaTopic(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return errs.WrapErrorf(err, "error getting AliCloud client.")
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testacc",
	}

	instanceListReq := alikafkasdk.CreateGetInstanceListRequest()
	instanceListReq.RegionId = region

	raw, err := client.WithAlikafkaClient(func(alikafkaClient *alikafkasdk.Client) (interface{}, error) {
		return alikafkaClient.GetInstanceList(instanceListReq)
	})
	if err != nil {
		log.Printf("[ERROR] Failed to retrieve alikafka instance in service list: %s", err)
	}

	instanceListResp, _ := raw.(*alikafkasdk.GetInstanceListResponse)

	var instanceIds []string
	for _, v := range instanceListResp.InstanceList.InstanceVO {
		instanceIds = append(instanceIds, v.InstanceId)
	}

	for _, instanceId := range instanceIds {

		// Control the topic list request rate.
		time.Sleep(time.Duration(400) * time.Millisecond)

		request := alikafkasdk.CreateGetTopicListRequest()
		request.InstanceId = instanceId
		request.RegionId = acctest.DefaultRegionToTest
		raw, err = client.WithAlikafkaClient(func(alikafkaClient *alikafkasdk.Client) (interface{}, error) {
			return alikafkaClient.GetTopicList(request)
		})

		if err != nil {
			log.Printf("[ERROR] Failed to retrieve alikafka topics on instance (%s): %s", instanceId, err)
			continue
		}

		topicListResp, _ := raw.(*alikafkasdk.GetTopicListResponse)
		topics := topicListResp.TopicList.TopicVO

		for _, v := range topics {
			name := v.Topic
			skip := true
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping alikafka topic: %s ", name)
				continue
			}
			log.Printf("[INFO] delete alikafka topic: %s ", name)

			// Control the topic delete rate
			time.Sleep(time.Duration(400) * time.Millisecond)

			request := alikafkasdk.CreateDeleteTopicRequest()
			request.InstanceId = instanceId
			request.Topic = v.Topic
			request.RegionId = acctest.DefaultRegionToTest

			_, err := client.WithAlikafkaClient(func(alikafkaClient *alikafkasdk.Client) (interface{}, error) {
				return alikafkaClient.DeleteTopic(request)
			})
			if err != nil {
				log.Printf("[ERROR] Failed to delete alikafka topic (%s): %s", name, err)
			}
		}
	}

	return nil
}

// Test Alikafka Topic. >>> Resource test cases, automatically generated.
// Case topic全生命周期 10065
func TestAccAliCloudAlikafkaTopic_basic10065(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alikafka_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlikafkaTopicMap10065)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alikafka.NewAlikafkaServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlikafkaTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccalikafka%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlikafkaTopicBasicDependence10065)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": "${alicloud_alikafka_instance.default.id}",
					"topic":       name,
					"remark":      name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						"topic":       name,
						"remark":      name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": name + "-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"partition_num": "18",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"partition_num": "18",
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
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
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

func TestAccAliCloudAlikafkaTopic_basic10065_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alikafka_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlikafkaTopicMap10065)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alikafka.NewAlikafkaServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlikafkaTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccalikafka%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlikafkaTopicBasicDependence10065)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":   "${alicloud_alikafka_instance.default.id}",
					"topic":         name,
					"remark":        name,
					"local_topic":   "false",
					"compact_topic": "false",
					"partition_num": "6",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":   acctest.CHECKSET,
						"topic":         name,
						"remark":        name,
						"local_topic":   "false",
						"compact_topic": "false",
						"partition_num": "6",
						"tags.%":        "2",
						"tags.Created":  "TF",
						"tags.For":      "Test",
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

func TestAccAliCloudAlikafkaTopic_basic10066(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alikafka_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlikafkaTopicMap10065)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alikafka.NewAlikafkaServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlikafkaTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccalikafka%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlikafkaTopicBasicDependence10065)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": "${alicloud_alikafka_instance.default.id}",
					"topic":       name,
					"remark":      name,
					"local_topic": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						"topic":       name,
						"remark":      name,
						"local_topic": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": name + "-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"partition_num": "18",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"partition_num": "18",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"configs": `{\"message.format.version\":\"2.2.0\",\"max.message.bytes\":\"10485760\",\"min.insync.replicas\":\"1\",\"replication-factor\":\"3\",\"retention.ms\":\"3600000\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configs": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"configs": `{\"message.format.version\":\"2.0\",\"max.message.bytes\":\"10485760\",\"min.insync.replicas\":\"2\",\"replication-factor\":\"3\",\"retention.ms\":\"10800000\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configs": acctest.CHECKSET,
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
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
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

func TestAccAliCloudAlikafkaTopic_basic10066_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alikafka_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlikafkaTopicMap10065)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alikafka.NewAlikafkaServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlikafkaTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccalikafka%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlikafkaTopicBasicDependence10065)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":   "${alicloud_alikafka_instance.default.id}",
					"topic":         name,
					"remark":        name,
					"local_topic":   "true",
					"compact_topic": "true",
					"configs":       `{\"message.format.version\":\"2.2.0\",\"max.message.bytes\":\"10485760\",\"min.insync.replicas\":\"1\",\"replication-factor\":\"2\",\"retention.ms\":\"3600000\"}`,
					"partition_num": "18",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":   acctest.CHECKSET,
						"topic":         name,
						"remark":        name,
						"local_topic":   "true",
						"compact_topic": "true",
						"configs":       acctest.CHECKSET,
						"partition_num": "18",
						"tags.%":        "2",
						"tags.Created":  "TF",
						"tags.For":      "Test",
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

func TestAccAliCloudAlikafkaTopic_multi(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alikafka_topic.default.5"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlikafkaTopicMap10065)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alikafka.NewAlikafkaServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlikafkaTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccalikafka%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlikafkaTopicBasicDependence10065)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"count":         "6",
					"instance_id":   "${alicloud_alikafka_instance.default.id}",
					"topic":         name + "-${count.index}",
					"remark":        name + "-${count.index}",
					"local_topic":   "true",
					"compact_topic": "true",
					"configs":       `{\"message.format.version\":\"2.2.0\",\"max.message.bytes\":\"10485760\",\"min.insync.replicas\":\"1\",\"replication-factor\":\"2\",\"retention.ms\":\"3600000\"}`,
					"partition_num": "18",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":   acctest.CHECKSET,
						"topic":         name + fmt.Sprint(-5),
						"remark":        name + fmt.Sprint(-5),
						"local_topic":   "true",
						"compact_topic": "true",
						"configs":       acctest.CHECKSET,
						"partition_num": "18",
						"tags.%":        "2",
						"tags.Created":  "TF",
						"tags.For":      "Test",
					}),
				),
			},
		},
	})
}

var AliCloudAlikafkaTopicMap10065 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"region_id":   acctest.CHECKSET,
}

// TestAccAliCloudAlikafkaTopic_replicationFactorAndConfig covers the create-only
// replication_factor/min_insync_replicas and the paired config/value update. The
// service reports replication_factor/min_insync_replicas inside configs and the
// provider reads them back, while the config/value key is reported only inside
// configs, so only config and value are ignored on import.
func TestAccAliCloudAlikafkaTopic_replicationFactorAndConfig(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alikafka_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlikafkaTopicMap10065)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alikafka.NewAlikafkaServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlikafkaTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-alikafka%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlikafkaTopicBasicDependence10065)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":         "${alicloud_alikafka_instance.default.id}",
					"topic":               name,
					"remark":              name,
					"local_topic":         "true",
					"replication_factor":  "3",
					"min_insync_replicas": "1",
					"config":              "retention.ms",
					"value":               "3600000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id":         acctest.CHECKSET,
						"topic":               name,
						"local_topic":         "true",
						"replication_factor":  "3",
						"min_insync_replicas": "1",
						"config":              "retention.ms",
						"value":               "3600000",
					}),
					// config/value are write-only inputs, so the reported configuration is the only
					// observable proof that the pair reached the service.
					resource.TestMatchResourceAttr(resourceId, "configs", regexp.MustCompile(`"retention\.ms":\s*"?3600000"?`)),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config", "value"},
			},
			{
				// The import state is not persisted, so this plan runs against the state left by
				// the previous apply: declaring the same replica values again must not plan a replacement.
				Config: testAccConfig(map[string]interface{}{
					"replication_factor":  "3",
					"min_insync_replicas": "1",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"value": "10800000",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"value": "10800000",
					}),
					resource.TestMatchResourceAttr(resourceId, "configs", regexp.MustCompile(`"retention\.ms":\s*"?10800000"?`)),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config", "value"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": "max.message.bytes",
					"value":  "10485760",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config": "max.message.bytes",
						"value":  "10485760",
					}),
					resource.TestMatchResourceAttr(resourceId, "configs", regexp.MustCompile(`"max\.message\.bytes":\s*"?10485760"?`)),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config", "value"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replication_factor": "2",
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"replication_factor": "2",
					}),
					resource.TestMatchResourceAttr(resourceId, "configs", regexp.MustCompile(`"max\.message\.bytes":\s*"?10485760"?`)),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config", "value"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"replication_factor":  "2",
					"min_insync_replicas": "2",
				}),
				ExpectError: regexp.MustCompile(`min_insync_replicas \(2\) must be less than replication_factor \(2\)`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config":              "",
					"value":               "10485760",
					"min_insync_replicas": "1",
				}),
				ExpectError: regexp.MustCompile(`not be an empty string`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": "retention.ms",
					"value":  "",
				}),
				ExpectError: regexp.MustCompile(`not be an empty string`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": "retention.ms",
					"value":  "1000",
				}),
				ExpectError: regexp.MustCompile(`value for config "retention\.ms" must be an integer between 3600000 and 31536000000`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": "message.timestamp.type",
					"value":  "InvalidType",
				}),
				ExpectError: regexp.MustCompile(`value for config "message\.timestamp\.type" must be CreateTime or LogAppendTime`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": "retention.hours",
					"value":  "72",
				}),
				ExpectError: regexp.MustCompile(`config "retention\.hours" is available only for a serverless instance`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"local_topic": "false",
					"config":      "retention.ms",
					"value":       "3600000",
				}),
				ExpectError: regexp.MustCompile(`config "retention\.ms" is available only for a topic that uses Local storage`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config":              acctest.REMOVEKEY,
					"value":               acctest.REMOVEKEY,
					"configs":             `{\"min.insync.replicas\":\"1\",\"retention.ms\":\"3600000\"}`,
					"replication_factor":  "3",
					"min_insync_replicas": "2",
				}),
				ExpectError: regexp.MustCompile(`min_insync_replicas \(2\) conflicts with the min\.insync\.replicas value \(1\) declared in configs`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"configs":             acctest.REMOVEKEY,
					"config":              "min.insync.replicas",
					"value":               "1",
					"replication_factor":  "3",
					"min_insync_replicas": "2",
				}),
				ExpectError: regexp.MustCompile(`managed by the "min_insync_replicas" argument`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"config": "message.timestamp.difference.max.ms",
					"value":  "-1",
				}),
				ExpectError: regexp.MustCompile(`value for config "message\.timestamp\.difference\.max\.ms" must be an integer between 1 and 9223372036854775807`),
			},
		},
	})
}

func AliCloudAlikafkaTopicBasicDependence10065(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	data "alicloud_zones" "default" {
  		available_resource_creation = "VSwitch"
	}

	resource "alicloud_vpc" "default" {
  		vpc_name   = var.name
  		cidr_block = "172.16.0.0/12"
	}

	resource "alicloud_vswitch" "default" {
  		vswitch_name = var.name
  		vpc_id       = alicloud_vpc.default.id
  		cidr_block   = "172.16.0.0/24"
  		zone_id      = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
  		vpc_id = alicloud_vpc.default.id
	}

	resource "alicloud_alikafka_instance" "default" {
  		name            = var.name
  		partition_num   = 50
  		disk_type       = "1"
  		disk_size       = "500"
  		deploy_type     = "5"
  		io_max          = "20"
  		spec_type       = "professional"
  		service_version = "2.2.0"
  		vswitch_id      = alicloud_vswitch.default.id
  		security_group  = alicloud_security_group.default.id
  		config          = "{\"enable.acl\":\"true\"}"
	}
`, name)
}

// Test Alikafka Topic. <<< Resource test cases, automatically generated.

// TestUnitAlikafkaTopicConfigsSchemaDiffSuppress drives the comparison through the resource
// schema so that the configs attribute is proven to stay wired to the subset comparator.
func TestUnitAlikafkaTopicConfigsSchemaDiffSuppress(t *testing.T) {
	configsSchema := alikafka.ResourceTopic().Schema["configs"]
	if configsSchema.DiffSuppressFunc == nil {
		t.Fatal("configs has no DiffSuppressFunc")
	}

	// The service reports the whole effective configuration, which on a serverless instance
	// contains keys that the configuration never declares.
	serverReported := `{"cloud.native.topic.type":"true","replication-factor":"3","retention.hours":"72","max.message.bytes":"1048576"}`

	testCases := []struct {
		name        string
		old         string
		new         string
		expected    bool
		description string
	}{
		{
			name:        "ServerInjectedKeysIgnored",
			old:         serverReported,
			new:         `{"retention.hours":"72","max.message.bytes":"1048576"}`,
			expected:    true,
			description: "keys injected by the service must not produce a diff",
		},
		{
			name:        "DeclaredKeyChanged",
			old:         serverReported,
			new:         `{"retention.hours":"72","max.message.bytes":"10485760"}`,
			expected:    false,
			description: "a change on a declared key must still be planned",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, map[string]*schema.Schema{"configs": configsSchema}, map[string]interface{}{
				"configs": tc.old,
			})
			if result := configsSchema.DiffSuppressFunc("configs", tc.old, tc.new, d); result != tc.expected {
				t.Errorf("%s: expected %v got %v", tc.description, tc.expected, result)
			}
		})
	}
}

var AliCloudAlikafkaTopicServerlessConfigsMap = map[string]string{
	"instance_id": acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
	"status":      acctest.CHECKSET,
}

func AliCloudAlikafkaTopicServerlessConfigsDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_zones" "default" {
		available_resource_creation = "VSwitch"
	}

	data "alicloud_vswitches" "default" {
		zone_id = data.alicloud_zones.default.zones.0.id
	}

	resource "alicloud_security_group" "default" {
		vpc_id = data.alicloud_vswitches.default.vswitches.0.vpc_id
	}

	resource "alicloud_alikafka_instance" "default" {
		name            = var.name
		deploy_type     = "4"
		instance_type   = "alikafka_serverless"
		vswitch_id      = data.alicloud_vswitches.default.vswitches.0.id
		spec_type       = "normal"
		service_version = "3.3.1"
		security_group  = alicloud_security_group.default.id
		serverless_config {
			reserved_publish_capacity   = 60
			reserved_subscribe_capacity = 60
		}
	}

	resource "alicloud_alikafka_topic" "no_configs" {
		instance_id = alicloud_alikafka_instance.default.id
		topic       = "${var.name}2"
		remark      = "${var.name}2"
	}
`, name)
}

// TestAccAliCloudAlikafkaTopic_serverlessConfigs covers the configs attribute of a topic on a
// serverless instance, where the service reports configuration keys that were never declared
// (cloud.native.topic.type and replication-factor). The defect guarded against is a plan that
// never converges rather than an apply that fails, so every applied configuration is followed by
// a plan-only step: those steps refresh from the service first and then require an empty plan.
func TestAccAliCloudAlikafkaTopic_serverlessConfigs(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_alikafka_topic.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudAlikafkaTopicServerlessConfigsMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return alikafka.NewAlikafkaServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeAlikafkaTopic")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-alikafka%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudAlikafkaTopicServerlessConfigsDependence)

	// Only keys accepted by a serverless instance are declared: retention.hours allows 24-8760
	// and max.message.bytes allows 1048576-10485760.
	declaredConfigs := `{\"retention.hours\":\"72\",\"max.message.bytes\":\"1048576\"}`
	updatedConfigs := `{\"retention.hours\":\"72\",\"max.message.bytes\":\"10485760\"}`
	// The same configuration with a numeric value, which is what jsonencode produces for a number
	// while the service keeps reporting the value as a string.
	updatedConfigsAsNumber := `{\"retention.hours\":\"72\",\"max.message.bytes\":10485760}`
	// A topic that declares no configs at all: importing it must not produce a plan on its own,
	// which is the reported symptom when a topic is imported instead of created by Terraform.
	noConfigsTopicId := "alicloud_alikafka_topic.no_configs"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id": "${alicloud_alikafka_instance.default.id}",
					"topic":       name,
					"remark":      name,
					"configs":     declaredConfigs,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_id": acctest.CHECKSET,
						"topic":       name,
						"remark":      name,
						"configs":     acctest.REGEXMATCH + `"max\.message\.bytes":\s*"?1048576"?[,}]`,
					}),
					// The service reports keys that were never declared, which is the
					// precondition that makes the following empty-plan step discriminate
					// this fix from the whole-document comparison it replaces.
					resource.TestMatchResourceAttr(resourceId, "configs", regexp.MustCompile(`"(cloud\.native\.topic\.type|replication-factor)"`)),
				),
			},
			{
				// The reported configuration is a superset of the declared one, so planning the
				// configuration that was just applied must still produce an empty plan.
				Config: testAccConfig(map[string]interface{}{
					"configs": declaredConfigs,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// A real change on a declared key must still be planned and applied.
				Config: testAccConfig(map[string]interface{}{
					"configs": updatedConfigs,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"configs": acctest.REGEXMATCH + `"max\.message\.bytes":\s*"?10485760"?[,}]`,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"configs": updatedConfigs,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// Values are compared through their literal text, so declaring the same value as a
				// number must not produce a diff either.
				Config: testAccConfig(map[string]interface{}{
					"configs": updatedConfigsAsNumber,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				// The import state is not persisted, so this plan runs against the state left by
				// the previous apply and must still be empty.
				Config: testAccConfig(map[string]interface{}{
					"configs": updatedConfigs,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// A topic that never declared configs is imported as well: the service reports its
				// whole effective configuration into the state, and the import comparison must match.
				ResourceName:      noConfigsTopicId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"configs": updatedConfigs,
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}
