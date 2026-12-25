package fcv3_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/fcv3"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var AlicloudFcv3TriggerMap6980 = map[string]string{

	"create_time":  acctest.CHECKSET,
	"trigger_name": acctest.CHECKSET,
}

func AlicloudFcv3TriggerBasicDependence6980(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "function_name" {
  default = "TestTriggerResourceAPI"
}

variable "trigger_name" {
  default = "TestTrigger_HTTP"
}

resource "alicloud_fcv3_function" "function" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}
`, name)
}

var AlicloudFcv3TriggerMap6982 = map[string]string{

	"create_time":  acctest.CHECKSET,
	"trigger_name": acctest.CHECKSET,
}

func AlicloudFcv3TriggerBasicDependence6982(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "function_name" {
  default = "TestTriggerResourceAPI"
}

variable "trigger_name" {
  default = "TestTrigger_Timer"
}

resource "alicloud_fcv3_function" "function" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}

`, name)
}

var AlicloudFcv3TriggerMap6981 = map[string]string{
	"create_time":  acctest.CHECKSET,
	"trigger_name": acctest.CHECKSET,
}

func AlicloudFcv3TriggerBasicDependence6981(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "function_name" {
  default = "TestTriggerResourceAPI"
}

variable "trigger_name" {
  default = "TestTrigger_OSS"
}

resource "alicloud_oss_bucket" "default" {
  bucket = var.name
}

resource "alicloud_oss_bucket_object" "default" {
  bucket  = alicloud_oss_bucket.default.bucket
  key     = "fc3Py39.zip"
  content = "print('hello')"
}

resource "alicloud_fcv3_function" "function" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}

`, name)
}

var AlicloudFcv3TriggerMap6983 = map[string]string{

	"create_time":  acctest.CHECKSET,
	"trigger_name": acctest.CHECKSET,
}

func AlicloudFcv3TriggerBasicDependence6983(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "function_name" {
  default = "TestTriggerResourceAPI"
}

variable "trigger_name" {
  default = "TestTrigger_Log"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
  description  = var.name
}

resource "alicloud_log_store" "default" {
  project_name          = alicloud_log_project.default.name
  logstore_name         = var.name
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

# Separate logstore used as the trigger's *source*. FC rejects the trigger
# when sourceConfig.logstore == logConfig.logstore ("logstoreName in
# logConfig should not same with logstoreName in sourceConfig").
resource "alicloud_log_store" "source" {
  project_name          = alicloud_log_project.default.name
  logstore_name         = format("%%ssource", var.name)
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

resource "alicloud_fcv3_function" "function" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}

`, name)
}

var AlicloudFcv3TriggerMap6985 = map[string]string{
	"create_time":  acctest.CHECKSET,
	"trigger_name": acctest.CHECKSET,
}

func AlicloudFcv3TriggerBasicDependence6985(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "function_name" {
  default = "TestTriggerResourceAPI"
}

variable "trigger_name" {
  default = "TestTrigger_CDN"
}

resource "alicloud_fcv3_function" "function" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}


`, name)
}

// Case TestTrigger_HTTP 6980  raw
func TestAccAliCloudFcv3Trigger_basic6980_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_fcv3_trigger.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudFcv3TriggerMap6980)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return fcv3.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTrigger")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sfcv3trigger%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudFcv3TriggerBasicDependence6980)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"function_name":  "${alicloud_fcv3_function.function.function_name}",
					"trigger_type":   "http",
					"trigger_name":   name,
					"description":    "create",
					"qualifier":      "LATEST",
					"trigger_config": "{\\\"methods\\\":[\\\"GET\\\",\\\"POST\\\",\\\"PUT\\\",\\\"DELETE\\\"],\\\"authType\\\":\\\"anonymous\\\",\\\"disableURLInternet\\\":false}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"function_name":  acctest.CHECKSET,
						"trigger_type":   "http",
						"trigger_name":   name,
						"description":    "create",
						"qualifier":      "LATEST",
						"trigger_config": "{\"methods\":[\"GET\",\"POST\",\"PUT\",\"DELETE\"],\"authType\":\"anonymous\",\"disableURLInternet\":false}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":    "update1",
					"trigger_config": "{\\\"methods\\\":[\\\"GET\\\",\\\"POST\\\",\\\"PUT\\\",\\\"DELETE\\\"],\\\"authType\\\":\\\"function\\\",\\\"disableURLInternet\\\":false}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":    "update1",
						"trigger_config": "{\"methods\":[\"GET\",\"POST\",\"PUT\",\"DELETE\"],\"authType\":\"function\",\"disableURLInternet\":false}",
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

// Case TestTrigger_Timer 6982  raw
func TestAccAliCloudFcv3Trigger_basic6982_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_fcv3_trigger.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudFcv3TriggerMap6982)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return fcv3.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTrigger")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sfcv3trigger%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudFcv3TriggerBasicDependence6982)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"function_name":  "${alicloud_fcv3_function.function.function_name}",
					"trigger_type":   "timer",
					"trigger_name":   name,
					"description":    "create",
					"qualifier":      "LATEST",
					"trigger_config": "{\\\"payload\\\":\\\"hello\\\",\\\"cronExpression\\\":\\\"@every 1m\\\",\\\"enable\\\":true}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"function_name":  acctest.CHECKSET,
						"trigger_type":   "timer",
						"trigger_name":   name,
						"description":    "create",
						"qualifier":      "LATEST",
						"trigger_config": "{\"payload\":\"hello\",\"cronExpression\":\"@every 1m\",\"enable\":true}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":    "update",
					"trigger_config": "{\\\"payload\\\":\\\"hello1\\\",\\\"cronExpression\\\":\\\"@every 1m\\\",\\\"enable\\\":true}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":    "update",
						"trigger_config": "{\"payload\":\"hello1\",\"cronExpression\":\"@every 1m\",\"enable\":true}",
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

// Case TestTrigger_OSS 6981  raw
func TestAccAliCloudFcv3Trigger_basic6981_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_fcv3_trigger.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudFcv3TriggerMap6981)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return fcv3.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTrigger")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sfcv3trigger%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudFcv3TriggerBasicDependence6981)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"function_name":   "${alicloud_fcv3_function.function.function_name}",
					"trigger_type":    "oss",
					"trigger_name":    name,
					"description":     "create",
					"qualifier":       "LATEST",
					"trigger_config":  "{\\\"events\\\":[\\\"oss:ObjectCreated:PutObject\\\",\\\"oss:ObjectCreated:PostObject\\\",\\\"oss:ObjectCreated:CompleteMultipartUpload\\\",\\\"oss:ObjectCreated:PutSymlink\\\"],\\\"filter\\\":{\\\"key\\\":{\\\"prefix\\\":\\\"fc_oss_trigger_api_test\\\",\\\"suffix\\\":\\\".zip1\\\"}}}",
					"source_arn":      "acs:oss:cn-shanghai:1511928242963727:${alicloud_oss_bucket.default.bucket}",
					"invocation_role": "acs:ram::1511928242963727:role/aliyunosseventnotificationrole",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"function_name":   acctest.CHECKSET,
						"trigger_type":    "oss",
						"trigger_name":    name,
						"description":     "create",
						"qualifier":       "LATEST",
						"trigger_config":  "{\"events\":[\"oss:ObjectCreated:PutObject\",\"oss:ObjectCreated:PostObject\",\"oss:ObjectCreated:CompleteMultipartUpload\",\"oss:ObjectCreated:PutSymlink\"],\"filter\":{\"key\":{\"prefix\":\"fc_oss_trigger_api_test\",\"suffix\":\".zip1\"}}}",
						"source_arn":      acctest.CHECKSET,
						"invocation_role": "acs:ram::1511928242963727:role/aliyunosseventnotificationrole",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":     "update",
					"trigger_config":  "{\\\"events\\\":[\\\"oss:ObjectCreated:PutObject\\\",\\\"oss:ObjectCreated:PostObject\\\",\\\"oss:ObjectCreated:CompleteMultipartUpload\\\",\\\"oss:ObjectCreated:PutSymlink\\\"],\\\"filter\\\":{\\\"key\\\":{\\\"prefix\\\":\\\"fc_oss_trigger_api_test\\\",\\\"suffix\\\":\\\".text1\\\"}}}",
					"invocation_role": "acs:ram::1511928242963727:role/aliyunosseventnotificationrole2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":     "update",
						"trigger_config":  "{\"events\":[\"oss:ObjectCreated:PutObject\",\"oss:ObjectCreated:PostObject\",\"oss:ObjectCreated:CompleteMultipartUpload\",\"oss:ObjectCreated:PutSymlink\"],\"filter\":{\"key\":{\"prefix\":\"fc_oss_trigger_api_test\",\"suffix\":\".text1\"}}}",
						"invocation_role": "acs:ram::1511928242963727:role/aliyunosseventnotificationrole2",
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

// Case TestTrigger_Log 6983  raw
func TestAccAliCloudFcv3Trigger_basic6983_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_fcv3_trigger.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudFcv3TriggerMap6983)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return fcv3.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTrigger")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sfcv3trigger%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudFcv3TriggerBasicDependence6983)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"function_name": "${alicloud_fcv3_function.function.function_name}",
					"trigger_type":  "log",
					"trigger_name":  name,
					"description":   "create",
					"qualifier":     "LATEST",
					// Use one project with TWO logstores: alicloud_log_store.source
					// is the event source, alicloud_log_store.default is where
					// the trigger's invocation log lands. FC requires
					// sourceConfig.logstore != logConfig.logstore.
					"trigger_config":  "{\\\"sourceConfig\\\":{\\\"logstore\\\":\\\"${alicloud_log_store.source.logstore_name}\\\",\\\"startTime\\\":null},\\\"jobConfig\\\":{\\\"maxRetryTime\\\":3,\\\"triggerInterval\\\":60},\\\"functionParameter\\\":{},\\\"logConfig\\\":{\\\"project\\\":\\\"${alicloud_log_project.default.project_name}\\\",\\\"logstore\\\":\\\"${alicloud_log_store.default.logstore_name}\\\"},\\\"enable\\\":true}",
					"source_arn":      "acs:log:cn-shanghai:1511928242963727:project/${alicloud_log_project.default.project_name}",
					"invocation_role": "acs:ram::1511928242963727:role/aliyunlogetlrole",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"function_name":   acctest.CHECKSET,
						"trigger_type":    "log",
						"trigger_name":    name,
						"description":     "create",
						"qualifier":       "LATEST",
						"trigger_config":  acctest.CHECKSET,
						"source_arn":      acctest.CHECKSET,
						"invocation_role": "acs:ram::1511928242963727:role/aliyunlogetlrole",
					}),
				),
			},
			{
				// Step 1 keeps the original sourceConfig and only varies the
				// mutable parts (description, jobConfig.triggerInterval). FC
				// treats sourceConfig.logstore as immutable for log triggers —
				// the API silently keeps the original value even if the
				// update payload contains a different one, which made the
				// previous test compare expected "function-log" against the
				// real (unchanged) source logstore.
				Config: testAccConfig(map[string]interface{}{
					"description":    "update",
					"trigger_config": "{\\\"sourceConfig\\\":{\\\"logstore\\\":\\\"${alicloud_log_store.source.logstore_name}\\\",\\\"startTime\\\":null},\\\"jobConfig\\\":{\\\"maxRetryTime\\\":3,\\\"triggerInterval\\\":120},\\\"functionParameter\\\":{},\\\"logConfig\\\":{\\\"project\\\":\\\"${alicloud_log_project.default.project_name}\\\",\\\"logstore\\\":\\\"${alicloud_log_store.default.logstore_name}\\\"},\\\"enable\\\":true}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":    "update",
						"trigger_config": acctest.CHECKSET,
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

// Case TestTrigger_CDN 6985  raw
func TestAccAliCloudFcv3Trigger_basic6985_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_fcv3_trigger.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudFcv3TriggerMap6985)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return fcv3.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTrigger")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sfcv3trigger%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudFcv3TriggerBasicDependence6985)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"function_name":   "${alicloud_fcv3_function.function.function_name}",
					"trigger_type":    "cdn_events",
					"trigger_name":    name,
					"description":     "create",
					"qualifier":       "LATEST",
					"trigger_config":  "{\\\"eventName\\\":\\\"CachedObjectsPushed\\\",\\\"eventVersion\\\":\\\"1.0.0\\\",\\\"notes\\\":\\\"test\\\",\\\"filter\\\":{\\\"domain\\\":[\\\"example.com\\\"]}}",
					"source_arn":      "acs:cdn:*:1511928242963727",
					"invocation_role": "acs:ram::1511928242963727:role/aliyuncdneventnotificationrole",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"function_name":   acctest.CHECKSET,
						"trigger_type":    "cdn_events",
						"trigger_name":    name,
						"description":     "create",
						"qualifier":       "LATEST",
						"trigger_config":  "{\"eventName\":\"CachedObjectsPushed\",\"eventVersion\":\"1.0.0\",\"notes\":\"test\",\"filter\":{\"domain\":[\"example.com\"]}}",
						"source_arn":      "acs:cdn:*:1511928242963727",
						"invocation_role": "acs:ram::1511928242963727:role/aliyuncdneventnotificationrole",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":    "update",
					"trigger_config": "{\\\"eventName\\\":\\\"CachedObjectsPushed\\\",\\\"eventVersion\\\":\\\"1.0.0\\\",\\\"notes\\\":\\\"test\\\",\\\"filter\\\":{\\\"domain\\\":[\\\"example1.com\\\"]}}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":    "update",
						"trigger_config": "{\"eventName\":\"CachedObjectsPushed\",\"eventVersion\":\"1.0.0\",\"notes\":\"test\",\"filter\":{\"domain\":[\"example1.com\"]}}",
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

// Test Fcv3 Trigger. <<< Resource test cases, automatically generated.

const (
	// eventBridgeTriggerConfig is the declared EventBridge trigger configuration. Function Compute
	// enriches it with its own default keys in the response, which must not produce a plan diff.
	eventBridgeTriggerConfig = `{"eventSourceConfig":{"eventSourceType":"Default"},"eventRuleFilterPattern":"{\"source\":[\"acs.ecs\"],\"type\":[\"ecs:Disk:ConvertToPostpaidCompleted\"]}"}`
	// eventBridgeTriggerConfigReordered carries the same members in a different order.
	eventBridgeTriggerConfigReordered = `{"eventRuleFilterPattern":"{\"source\":[\"acs.ecs\"],\"type\":[\"ecs:Disk:ConvertToPostpaidCompleted\"]}","eventSourceConfig":{"eventSourceType":"Default"}}`
	// eventBridgeTriggerConfigExtended declares an additional key that the service also reports.
	eventBridgeTriggerConfigExtended = `{"eventSourceConfig":{"eventSourceType":"Default"},"eventRuleFilterPattern":"{\"source\":[\"acs.ecs\"],\"type\":[\"ecs:Disk:ConvertToPostpaidCompleted\"]}","triggerEnable":false}`
)

func AlicloudFcv3TriggerBasicDependenceEventBridge(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_fcv3_function" "function" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}
`, name)
}

// fcv3TriggerHclString escapes a JSON document for use as an HCL quoted string attribute.
func fcv3TriggerHclString(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

// Case TestTrigger_EventBridge: the service backfills trigger_config with its own default keys.
// The second plan must stay empty, a reordered declaration must be a no-op, and adding or
// removing a declared key from the declaration still triggers an in-place update.
func TestAccAliCloudFcv3Trigger_eventbridge(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_fcv3_trigger.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"create_time":  acctest.CHECKSET,
		"trigger_name": acctest.CHECKSET,
	})
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return fcv3.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeTrigger")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sfcv3trigger%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudFcv3TriggerBasicDependenceEventBridge)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"function_name":  "${alicloud_fcv3_function.function.function_name}",
					"trigger_type":   "eventbridge",
					"trigger_name":   name,
					"description":    "create",
					"qualifier":      "LATEST",
					"trigger_config": fcv3TriggerHclString(eventBridgeTriggerConfig),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"function_name":  acctest.CHECKSET,
						"trigger_type":   "eventbridge",
						"trigger_name":   name,
						"description":    "create",
						"qualifier":      "LATEST",
						"trigger_config": eventBridgeTriggerConfig,
					}),
				),
			},
			{
				// AC1: the second plan is empty although the service added its own keys, and a
				// declaration with reordered members is a no-op.
				Config: testAccConfig(map[string]interface{}{
					"trigger_config": fcv3TriggerHclString(eventBridgeTriggerConfigReordered),
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// AC2: adding a declared key updates the trigger in place.
				Config: testAccConfig(map[string]interface{}{
					"trigger_config": fcv3TriggerHclString(eventBridgeTriggerConfigExtended),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"trigger_config": eventBridgeTriggerConfigExtended,
					}),
				),
			},
			{
				// AC2: removing a declared key from the configuration triggers an in-place update.
				// The service merges triggerConfig and keeps the previously set value.
				Config: testAccConfig(map[string]interface{}{
					"trigger_config": fcv3TriggerHclString(eventBridgeTriggerConfig),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"trigger_config": eventBridgeTriggerConfig,
					}),
				),
			},
			{
				// AC3: import. The service value contains its own default keys, which cannot be
				// reconstructed without the declared configuration, so trigger_config is ignored.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"trigger_config"},
			},
			{
				// AC2: the configuration converges after the updates.
				Config:             testAccConfig(nil),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}
