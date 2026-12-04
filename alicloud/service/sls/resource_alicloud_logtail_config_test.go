package sls_test

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"testing"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	slssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_logtail_config", &resource.Sweeper{
		Name: "alicloud_logtail_config",
		F:    testSweepLogConfigs,
	})
}

func testSweepLogConfigs(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting AliCloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
		return slsClient.ListProject()
	})
	if err != nil {
		log.Printf("[ERROR] Error retrieving Log Projects: %s", errs.WrapError(err))
	}
	names, _ := raw.([]string)

	for _, v := range names {
		name := v
		skip := true
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
				cfNameList, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
					cfNames, _, cfErr := slsClient.ListConfig(name, 0, 100)
					return cfNames, cfErr
				})
				if err != nil {
					log.Printf("[ERROR] Error retrieving Log config: %s", errs.WrapError(err))
				}
				for _, cfName := range cfNameList.([]string) {
					log.Printf("[INFO] Deleting Log config: %s", cfName)
					_, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
						return nil, slsClient.DeleteConfig(name, cfName)
					})
					if err != nil {
						log.Printf("[ERROR] Failed to delete Log Config (%s): %s", cfName, err)
					}
				}
				skip = false
				break
			}
		}
		if skip {
			log.Printf("[INFO] Skipping Log Project: %s", name)
			continue
		}
		log.Printf("[INFO] Deleting Log Project: %s", name)
		_, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			return nil, slsClient.DeleteProject(name)
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete Log Project (%s): %s", name, err)
		}
	}
	return nil
}

func TestAccAliCloudLogTail_basic(t *testing.T) {
	var v *sls.LogConfig
	resourceId := "alicloud_logtail_config.default"
	ra := acctest.ResourceAttrInit(resourceId, logTailMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogtailconfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogTailDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project":      "${alicloud_log_project.default.name}",
					"logstore":     "${alicloud_log_store.default.name}",
					"input_type":   "plugin",
					"name":         name,
					"output_type":  "LogService",
					"input_detail": `{\"plugin\":{\"inputs\":[{\"detail\":{\"ExcludeEnv\":null,\"ExcludeLabel\":null,\"IncludeEnv\":null,\"IncludeLabel\":null,\"Stderr\":true,\"Stdout\":true},\"type\":\"service_docker_stdout\"}]}}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":         name,
						"input_type":   "plugin",
						"input_detail": "{\"plugin\":{\"inputs\":[{\"detail\":{\"ExcludeEnv\":null,\"ExcludeLabel\":null,\"IncludeEnv\":null,\"IncludeLabel\":null,\"Stderr\":true,\"Stdout\":true},\"type\":\"service_docker_stdout\"}]}}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"project":      "${alicloud_log_project.default.name}",
					"logstore":     "${alicloud_log_store.default.name}",
					"input_type":   "file",
					"name":         name,
					"output_type":  "LogService",
					"input_detail": `{\"discardUnmatch\":false,\"enableRawLog\":true,\"fileEncoding\":\"gbk\",\"filePattern\":\"access.log\",\"logPath\":\"/logPath\",\"logType\":\"json_log\",\"maxDepth\":10,\"topicFormat\":\"default\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":         name,
						"input_type":   "file",
						"input_detail": "{\"discardUnmatch\":false,\"enableRawLog\":true,\"fileEncoding\":\"gbk\",\"filePattern\":\"access.log\",\"logPath\":\"/logPath\",\"logType\":\"json_log\",\"maxDepth\":10,\"topicFormat\":\"default\"}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_sample": "test-logtail-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_sample": "test-logtail-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"input_type":   "file",
					"input_detail": `{\"autoExtend\":true,\"discardUnmatch\":true,\"enableRawLog\":true,\"fileEncoding\":\"utf8\",\"filePattern\":\"*\",\"key\":[\"test\",\"test2\"],\"logPath\":\"/logPath\",\"logType\":\"delimiter_log\",\"maxDepth\":999,\"quote\":\"\\\"\",\"separator\":\",\",\"timeKey\":\"\",\"topicFormat\":\"default\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"input_type":   "file",
						"input_detail": "{\"autoExtend\":true,\"discardUnmatch\":true,\"enableRawLog\":true,\"fileEncoding\":\"utf8\",\"filePattern\":\"*\",\"key\":[\"test\",\"test2\"],\"logPath\":\"/logPath\",\"logType\":\"delimiter_log\",\"maxDepth\":999,\"quote\":\"\\\"\",\"separator\":\",\",\"timeKey\":\"\",\"topicFormat\":\"default\"}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"project":      "${alicloud_log_project.default.name}",
					"logstore":     "${alicloud_log_store.default.name}",
					"input_type":   "file",
					"name":         name,
					"output_type":  "LogService",
					"input_detail": `{\"discardUnmatch\":false,\"enableRawLog\":true,\"fileEncoding\":\"gbk\",\"filePattern\":\"access.log\",\"logPath\":\"/logPath\",\"logType\":\"json_log\",\"maxDepth\":10,\"topicFormat\":\"default\"}`,
					"log_sample":   acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"input_detail": "{\"discardUnmatch\":false,\"enableRawLog\":true,\"fileEncoding\":\"gbk\",\"filePattern\":\"access.log\",\"logPath\":\"/logPath\",\"logType\":\"json_log\",\"maxDepth\":10,\"topicFormat\":\"default\"}",
						"log_sample":   acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"input_detail"},
			},
		},
	})
}

func TestAccAliCloudLogTail_plugin(t *testing.T) {
	var v *sls.LogConfig
	resourceId := "alicloud_logtail_config.default"
	ra := acctest.ResourceAttrInit(resourceId, logTailMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogtailconfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogTailDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project":      "${alicloud_log_project.default.name}",
					"logstore":     "${alicloud_log_store.default.name}",
					"input_type":   "plugin",
					"name":         name,
					"output_type":  "LogService",
					"input_detail": `{\"plugin\":{\"inputs\":[{\"detail\":{\"ExcludeEnv\":null,\"ExcludeLabel\":null,\"IncludeEnv\":null,\"IncludeLabel\":null,\"Stderr\":true,\"Stdout\":true},\"type\":\"service_docker_stdout\"}]}}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":         name,
						"input_type":   "plugin",
						"input_detail": "{\"plugin\":{\"inputs\":[{\"detail\":{\"ExcludeEnv\":null,\"ExcludeLabel\":null,\"IncludeEnv\":null,\"IncludeLabel\":null,\"Stderr\":true,\"Stdout\":true},\"type\":\"service_docker_stdout\"}]}}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_sample": "test-logtail-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_sample": "test-logtail-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"project":      "${alicloud_log_project.default.name}",
					"logstore":     "${alicloud_log_store.default.name}",
					"input_type":   "plugin",
					"name":         name,
					"output_type":  "LogService",
					"input_detail": `{\"plugin\":{\"inputs\":[{\"detail\":{\"ExcludeEnv\":null,\"ExcludeLabel\":null,\"IncludeEnv\":null,\"IncludeLabel\":null,\"Stderr\":true,\"Stdout\":true},\"type\":\"service_docker_stdout\"}]}}`,
					"log_sample":   acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"input_detail": "{\"plugin\":{\"inputs\":[{\"detail\":{\"ExcludeEnv\":null,\"ExcludeLabel\":null,\"IncludeEnv\":null,\"IncludeLabel\":null,\"Stderr\":true,\"Stdout\":true},\"type\":\"service_docker_stdout\"}]}}",
						"log_sample":   acctest.REMOVEKEY,
						"input_type":   "plugin",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"input_detail"},
			},
		},
	})
}

func TestAccAliCloudLogTail_multi(t *testing.T) {
	var v *sls.LogConfig
	resourceId := "alicloud_logtail_config.default.4"
	ra := acctest.ResourceAttrInit(resourceId, logTailMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogtailconfig-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogTailDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project":      "${alicloud_log_project.default.name}",
					"logstore":     "${alicloud_log_store.default.name}",
					"input_type":   "file",
					"name":         name + "${count.index}",
					"output_type":  "LogService",
					"input_detail": `{\"discardUnmatch\":false,\"enableRawLog\":true,\"fileEncoding\":\"gbk\",\"filePattern\":\"access.log\",\"logPath\":\"/logPath\",\"logType\":\"json_log\",\"maxDepth\":10,\"topicFormat\":\"default\"}`,
					"count":        "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

// TestAccAliCloudLogTail_importPipelineConfigFailed verifies that importing a
// pipeline config with alicloud_logtail_config fails with an explicit guiding
// error instead of writing a placeholder input_detail into the state.
// The pipeline config uses aggregators, which have no legacy logtail
// representation, so the legacy GetConfig API reports it as unconvertable.
// The dependence also creates a real alicloud_logtail_config with a name
// distinct from the pipeline config: terraform import requires the target
// address to exist in the configuration, and both configs share the config
// name namespace of the project.
func TestAccAliCloudLogTail_importPipelineConfigFailed(t *testing.T) {
	var v *sls.LogConfig
	resourceId := "alicloud_logtail_config.default"
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogtailconfig-%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rc.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: resourceLogTailPipelineConfigDependence(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_sls_logtail_pipeline_config.default", "config_name", name),
					resource.TestCheckResourceAttr("alicloud_sls_logtail_pipeline_config.default", "inputs.#", "1"),
					resource.TestCheckResourceAttr("alicloud_sls_logtail_pipeline_config.default", "flushers.#", "1"),
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					pipeline, ok := s.RootModule().Resources["alicloud_sls_logtail_pipeline_config.default"]
					if !ok {
						return "", fmt.Errorf("cannot find alicloud_sls_logtail_pipeline_config.default in state")
					}
					store, ok := s.RootModule().Resources["alicloud_log_store.default"]
					if !ok {
						return "", fmt.Errorf("cannot find alicloud_log_store.default in state")
					}
					// The pipeline config ID is "<project>:<config_name>", while the
					// logtail config ID is "<project>:<logstore>:<config_name>".
					parts := strings.Split(pipeline.Primary.ID, ":")
					return fmt.Sprintf("%s:%s:%s", parts[0], store.Primary.Attributes["name"], parts[1]), nil
				},
				ExpectError: regexp.MustCompile(`unconvertable pipeline config.*alicloud_sls_logtail_pipeline_config`),
			},
		},
	})
}

func resourceLogTailPipelineConfigDependence(name string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "default" {
	name        = "%s"
	description = "create by terraform"
}

resource "alicloud_log_store" "default" {
	project               = alicloud_log_project.default.name
	name                  = "tf-test-logtail-pipeline-store"
	shard_count           = 1
	auto_split            = true
	max_split_shard_count = 60
}

resource "alicloud_sls_logtail_pipeline_config" "default" {
	project     = alicloud_log_project.default.name
	config_name = "%s"

	inputs = [{
		Type      = "input_file"
		FilePaths = "[\"/home/*.log\"]"
	}]

	processors = [{
		Type      = "processor_parse_regex_native"
		SourceKey = "content"
		Regex     = ".*"
		Keys      = "[\"key1\",\"key2\"]"
	}]

	aggregators = [{
		Type           = "aggregator_default"
		MaxSizeBytes   = 1048576
		MaxTimeSeconds = 3
	}]

	flushers = [{
		Type          = "flusher_sls"
		Logstore      = alicloud_log_store.default.name
		TelemetryType = "logs"
	}]
}

resource "alicloud_logtail_config" "default" {
	project      = alicloud_log_project.default.name
	logstore     = alicloud_log_store.default.name
	input_type   = "file"
	name         = "%s-placeholder"
	output_type  = "LogService"
	input_detail = "{\"discardUnmatch\":false,\"enableRawLog\":true,\"fileEncoding\":\"gbk\",\"filePattern\":\"access.log\",\"logPath\":\"/logPath\",\"logType\":\"json_log\",\"maxDepth\":10,\"topicFormat\":\"default\"}"
}
`, name, name, name)
}

func resourceLogTailDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
  		default = "%s"
	}

	resource "alicloud_log_project" "default" {
  		name        = var.name
  		description = "create by terraform"
	}

	resource "alicloud_log_store" "default" {
  		project               = alicloud_log_project.default.name
  		name                  = var.name
  		retention_period      = 3650
  		shard_count           = 3
  		auto_split            = true
  		max_split_shard_count = 60
  		append_meta           = true
	}
`, name)
}

var logTailMap = map[string]string{
	"name":         acctest.CHECKSET,
	"project":      acctest.CHECKSET,
	"logstore":     acctest.CHECKSET,
	"input_type":   acctest.CHECKSET,
	"output_type":  acctest.CHECKSET,
	"input_detail": acctest.CHECKSET,
}
