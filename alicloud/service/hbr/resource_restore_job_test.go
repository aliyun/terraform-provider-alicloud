package hbr_test

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudHBRRestoreJob_basic0(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	acctest.CheckoutAccount(t, true)
	defer acctest.CheckoutAccount(t, false)
	var v map[string]interface{}
	resourceId := "alicloud_hbr_restore_job.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRRestoreJobMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrRestoreJob")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrrestorejob%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHBRRestoreJobBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"snapshot_hash":           "${data.alicloud_hbr_snapshots.nas_snapshots.snapshots.0.snapshot_hash}",
					"vault_id":                "${data.alicloud_hbr_nas_backup_plans.default.plans.0.vault_id}",
					"source_type":             "NAS",
					"restore_type":            "NAS",
					"snapshot_id":             "${data.alicloud_hbr_snapshots.nas_snapshots.snapshots.0.snapshot_id}",
					"target_file_system_id":   "${data.alicloud_hbr_nas_backup_plans.default.plans.0.file_system_id}",
					"target_create_time":      "${data.alicloud_hbr_nas_backup_plans.default.plans.0.create_time}",
					"target_path":             "/",
					"options":                 "{\\\"includes\\\":[],\\\"excludes\\\":[]}",
					"include":                 "[\\\"/proc\\\"]",
					"exclude":                 "[\\\"/home\\\", \\\"/var/\\\"]",
					"cross_account_type":      "SELF_ACCOUNT",
					"cross_account_user_id":   "${data.alicloud_account.default.id}",
					"cross_account_role_name": "${alicloud_ram_role.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":             "NAS",
						"restore_type":            "NAS",
						"target_path":             "/",
						"options":                 "{\"includes\":[],\"excludes\":[]}",
						"include":                 "[\"/proc\"]",
						"exclude":                 "[\"/home\", \"/var/\"]",
						"cross_account_type":      "SELF_ACCOUNT",
						"cross_account_user_id":   acctest.CHECKSET,
						"cross_account_role_name": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"target_client_id":      "cl-tfacc-placeholder",
					"target_data_source_id": "ds-tfacc-placeholder",
					"udm_detail":            "{}",
					"vault_id":              acctest.REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("Missing required argument"),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"include", "exclude"},
			},
		},
	})
}

func TestAccAliCloudHBRRestoreJob_basic1(t *testing.T) {
	acctest.CheckoutAccount(t, true)
	defer acctest.CheckoutAccount(t, false)
	var v map[string]interface{}
	resourceId := "alicloud_hbr_restore_job.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRRestoreJobMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrRestoreJob")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrrestorejob%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHBRRestoreJobBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"snapshot_hash": "${data.alicloud_hbr_snapshots.oss_snapshots.snapshots.0.snapshot_hash}",
					"vault_id":      "${data.alicloud_hbr_oss_backup_plans.default.plans.0.vault_id}",
					"source_type":   "OSS",
					"restore_type":  "OSS",
					"snapshot_id":   "${data.alicloud_hbr_snapshots.oss_snapshots.snapshots.0.snapshot_id}",
					"target_bucket": "${data.alicloud_hbr_oss_backup_plans.default.plans.0.bucket}",
					"target_prefix": "",
					"options":       "{\\\"includes\\\":[],\\\"excludes\\\":[]}",
					"include":       "[\\\"/proc\\\"]",
					"exclude":       "[\\\"/home\\\", \\\"/var/\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":   "OSS",
						"restore_type":  "OSS",
						"target_prefix": "",
						"options":       "{\"includes\":[],\"excludes\":[]}",
						"include":       "[\"/proc\"]",
						"exclude":       "[\"/home\", \"/var/\"]",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"include", "exclude"},
			},
		},
	})
}

func TestAccAliCloudHBRRestoreJob_basic2(t *testing.T) {
	acctest.CheckoutAccount(t, true)
	defer acctest.CheckoutAccount(t, false)
	var v map[string]interface{}
	resourceId := "alicloud_hbr_restore_job.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRRestoreJobMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrRestoreJob")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrrestorejob%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHBRRestoreJobBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"snapshot_hash":      "${data.alicloud_hbr_snapshots.ecs_snapshots.snapshots.0.snapshot_hash}",
					"vault_id":           "${data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id}",
					"source_type":        "ECS_FILE",
					"restore_type":       "ECS_FILE",
					"snapshot_id":        "${data.alicloud_hbr_snapshots.ecs_snapshots.snapshots.0.snapshot_id}",
					"target_instance_id": "${data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id}",
					"target_path":        "/",
					"include":            "[\\\"/proc\\\"]",
					"exclude":            "[\\\"/home\\\", \\\"/var/\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_type":  "ECS_FILE",
						"restore_type": "ECS_FILE",
						"target_path":  "/",
						"include":      "[\"/proc\"]",
						"exclude":      "[\"/home\", \"/var/\"]",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"include", "exclude"},
			},
		},
	})
}

func TestAccAliCloudHBRRestoreJob_basic3(t *testing.T) {
	acctest.CheckoutAccount(t, true)
	defer acctest.CheckoutAccount(t, false)
	var v map[string]interface{}
	resourceId := "alicloud_hbr_restore_job.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRRestoreJobMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrRestoreJob")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrrestorejob%d", acctest.DefaultRegionToTest, rand)
	ecsId := fmt.Sprintf("tf-testacc%d", rand+3)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHBRRestoreJobBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"restore_job_id":     ecsId,
					"snapshot_hash":      "${data.alicloud_hbr_snapshots.ecs_snapshots.snapshots.0.snapshot_hash}",
					"vault_id":           "${data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id}",
					"source_type":        "ECS_FILE",
					"restore_type":       "ECS_FILE",
					"snapshot_id":        "${data.alicloud_hbr_snapshots.ecs_snapshots.snapshots.0.snapshot_id}",
					"target_instance_id": "${data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id}",
					"target_path":        "/",
					"include":            "[\\\"/proc\\\"]",
					"exclude":            "[\\\"/home\\\", \\\"/var/\\\"]",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"restore_job_id": ecsId,
						"source_type":    "ECS_FILE",
						"restore_type":   "ECS_FILE",
						"target_path":    "/",
						"include":        "[\"/proc\"]",
						"exclude":        "[\"/home\", \"/var/\"]",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"include", "exclude"},
			},
		},
	})
}

func TestAccAliCloudHBRRestoreJob_basic4(t *testing.T) {
	acctest.CheckoutAccount(t, true)
	defer acctest.CheckoutAccount(t, false)
	var v map[string]interface{}
	resourceId := "alicloud_hbr_restore_job.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRRestoreJobMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrRestoreJob")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrrestorejob%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHBRRestoreJobBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vault_id":             "${data.alicloud_hbr_ots_snapshots.default.snapshots.0.vault_id}",
					"snapshot_hash":        "${data.alicloud_hbr_ots_snapshots.default.snapshots.0.snapshot_hash}",
					"snapshot_id":          "${data.alicloud_hbr_ots_snapshots.default.snapshots.0.snapshot_id}",
					"source_type":          "OTS_TABLE",
					"restore_type":         "OTS_TABLE",
					"include":              "${data.alicloud_hbr_ots_snapshots.default.snapshots.0.table_name}",
					"target_time":          "${data.alicloud_hbr_ots_snapshots.default.snapshots.0.start_time}",
					"target_instance_name": "${data.alicloud_hbr_ots_snapshots.default.snapshots.0.instance_name}",
					"target_table_name":    "${data.alicloud_hbr_ots_snapshots.default.snapshots.0.table_name}",
					"ots_detail": []map[string]interface{}{
						{
							"overwrite_existing": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vault_id":             acctest.CHECKSET,
						"snapshot_hash":        acctest.CHECKSET,
						"snapshot_id":          acctest.CHECKSET,
						"source_type":          "OTS_TABLE",
						"restore_type":         "OTS_TABLE",
						"target_time":          acctest.CHECKSET,
						"target_instance_name": acctest.CHECKSET,
						"target_table_name":    acctest.CHECKSET,
						"ots_detail.#":         "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ots_detail": []map[string]interface{}{
						{
							"overwrite_existing": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ots_detail.#": "1",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"include", "exclude"},
			},
		},
	})
}

var AlicloudHBRRestoreJobMap0 = map[string]string{
	"status":        acctest.CHECKSET,
	"exclude":       acctest.NOSET,
	"udm_region_id": acctest.NOSET,
}

func AlicloudHBRRestoreJobBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}

	data "alicloud_account" "default" {
	}

	data "alicloud_hbr_ecs_backup_plans" "default" {
    	name_regex = "plan-tf-used-dont-delete"
	}

	data "alicloud_hbr_oss_backup_plans" "default" {
		name_regex = "plan-tf-used-dont-delete"
	}

	data "alicloud_hbr_nas_backup_plans" "default" {
		name_regex = "plan-tf-used-dont-delete"
	}

	data "alicloud_hbr_snapshots" "ecs_snapshots" {
    	source_type  = "ECS_FILE"
		vault_id     =  data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id
		instance_id  =  data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id
	}

	data "alicloud_hbr_snapshots" "oss_snapshots" {
    	source_type  = "OSS"
		vault_id     =  data.alicloud_hbr_oss_backup_plans.default.plans.0.vault_id
		bucket       =  data.alicloud_hbr_oss_backup_plans.default.plans.0.bucket
	}

	data "alicloud_hbr_snapshots" "nas_snapshots" {
    	source_type     = "NAS"
		vault_id        =  data.alicloud_hbr_nas_backup_plans.default.plans.0.vault_id
		file_system_id  =  data.alicloud_hbr_nas_backup_plans.default.plans.0.file_system_id
    	create_time     =  data.alicloud_hbr_nas_backup_plans.default.plans.0.create_time	
	}

	resource "alicloud_ram_role" "default" {
  		name     = var.name
  		document = <<EOF
		{
			"Statement": [
			{
				"Action": "sts:AssumeRole",
				"Effect": "Allow",
				"Principal": {
					"Service": [
						"crossbackup.hbr.aliyuncs.com"
					]
				}
			}
			],
  			"Version": "1"
		}
  		EOF
  		force    = true
	}
`, name)
}

func AlicloudHBRRestoreJobBasicDependence1(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}

	data "alicloud_hbr_ots_snapshots" "default" {
	}
`, name)
}

func TestUnitAlicloudHBRRestoreJob(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	dInit, _ := schema.InternalMap(p["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(p["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"snapshot_hash":         "CreateRestoreJobValue",
		"vault_id":              "CreateRestoreJobValue",
		"source_type":           "NAS",
		"restore_type":          "NAS",
		"snapshot_id":           "CreateRestoreJobValue",
		"target_file_system_id": "CreateRestoreJobValue",
		"target_create_time":    "2019-04-04T11:08:33CST",
		"target_path":           "/",
		"options":               "CreateRestoreJobValue",
		"include":               "CreateRestoreJobValue",
		"exclude":               "CreateRestoreJobValue",
		"restore_job_id":        "CreateRestoreJobValue",
		"target_bucket":         "CreateRestoreJobValue",
		"target_client_id":      "CreateRestoreJobValue",
		"target_data_source_id": "CreateRestoreJobValue",
		"target_instance_id":    "CreateRestoreJobValue",
		"target_prefix":         "CreateRestoreJobValue",
		"target_instance_name":  "CreateRestoreJobValue",
		"target_table_name":     "CreateRestoreJobValue",
		"target_time":           "1",
		"udm_detail":            "CreateRestoreJobValue",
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
	rawClient, err := hbrTestClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// DescribeRestoreJobs2
		"RestoreJobs": map[string]interface{}{
			"RestoreJob": []interface{}{
				map[string]interface{}{
					"RestoreId":          "CreateRestoreJobValue",
					"RestoreType":        "NAS",
					"Options":            "CreateRestoreJobValue",
					"SnapshotHash":       "CreateRestoreJobValue",
					"SnapshotId":         "CreateRestoreJobValue",
					"Schedule":           "CreateRestoreJobValue",
					"SourceType":         "NAS",
					"Status":             "COMPLETE",
					"TargetBucket":       "CreateRestoreJobValue",
					"TargetClientId":     "CreateRestoreJobValue",
					"TargetCreateTime":   "1554347313",
					"TargetDataSourceId": "CreateRestoreJobValue",
					"TargetFileSystemId": "CreateRestoreJobValue",
					"TargetInstanceId":   "CreateRestoreJobValue",
					"TargetPath":         "/",
					"TargetPrefix":       "CreateRestoreJobValue",
					"VaultId":            "CreateRestoreJobValue",
					"TargetInstanceName": "CreateRestoreJobValue",
					"TargetTableName":    "CreateRestoreJobValue",
					"TargetTime":         "1",
					"UdmDetail":          "CreateRestoreJobValue",
				},
			},
		},
		"RestoreId": "CreateRestoreJobValue",
		"Success":   "true",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateRestoreJob
		"RestoreJobs": map[string]interface{}{
			"RestoreJob": []interface{}{
				map[string]interface{}{
					"RestoreId": "CreateRestoreJobValue",
				},
			},
		},
		"RestoreId": "CreateRestoreJobValue",
		"Success":   "true",
	}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       helper.String(errorCode),
			Data:       helper.String(errorCode),
			Message:    helper.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_hbr_restore_job", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewHbrClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
		return nil, &tea.SDKError{
			Code:       helper.String("loadEndpoint error"),
			Data:       helper.String("loadEndpoint error"),
			Message:    helper.String("loadEndpoint error"),
			StatusCode: tea.Int(400),
		}
	})
	err = hbr.ResourceRestoreJobCreate(dInit, rawClient)
	patches.Reset()
	assert.NotNil(t, err)
	ReadMockResponseDiff := map[string]interface{}{
		// DescribeRestoreJobs2 Response
		"RestoreJobs": map[string]interface{}{
			"RestoreJob": []interface{}{
				map[string]interface{}{
					"RestoreId": "CreateRestoreJobValue",
				},
			},
		},
		"RestoreId": "CreateRestoreJobValue",
		"Success":   "true",
	}
	errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1 // a counter used to cover retry scenario; the same below
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "CreateRestoreJob" {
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
		err := hbr.ResourceRestoreJobCreate(dInit, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.NotNil(t, err)
		default:
			assert.Nil(t, err)
			dCompare, _ := schema.InternalMap(p["alicloud_hbr_restore_job"].Schema).Data(dInit.State(), nil)
			for key, value := range attributes {
				_ = dCompare.Set(key, value)
			}
			assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
		}
		if retryIndex >= len(errorCodes)-1 {
			break
		}
	}

	// Read
	attributesDiff := map[string]interface{}{}
	diff, err := acctest.NewInstanceDiff("alicloud_hbr_restore_job", attributes, attributesDiff, dInit.State())
	if err != nil {
		t.Error(err)
	}
	dExisted, _ = schema.InternalMap(p["alicloud_hbr_restore_job"].Schema).Data(dInit.State(), diff)
	errorCodes = []string{"NonRetryableError", "Throttling", "nil", "{}"}
	for index, errorCode := range errorCodes {
		retryIndex := index - 1
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if *action == "DescribeRestoreJobs2`" {
				switch errorCode {
				case "{}":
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
		err := hbr.ResourceRestoreJobRead(dExisted, rawClient)
		patches.Reset()
		switch errorCode {
		case "NonRetryableError":
			assert.Nil(t, err)
		case "{}":
			assert.Nil(t, err)
		}
	}

	// Delete
	err = hbr.ResourceRestoreJobDelete(dExisted, rawClient)
	assert.Nil(t, err)
}

func TestUnitAlicloudHBRRestoreJobCreateCpfsRequiresTargetFileSystem(t *testing.T) {
	requestCount := 0
	client := newHbrRestoreJobReadTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		t.Errorf("unexpected HTTP request: %s %s", r.Method, r.URL.String())
	})

	d, _ := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
	for key, value := range map[string]interface{}{
		"vault_id":      "v-cpfs",
		"snapshot_id":   "s-cpfs",
		"snapshot_hash": "hash-cpfs",
		"source_type":   "CPFS",
		"restore_type":  "CPFS",
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}

	err := hbr.ResourceRestoreJobCreate(d, client)
	if err == nil || !strings.Contains(err.Error(), "target_file_system_id must be set and non-empty when restore_type is CPFS") {
		t.Fatalf("Create error = %v, want missing target_file_system_id diagnostic", err)
	}
	if requestCount != 0 {
		t.Fatalf("HTTP request count = %d, want 0", requestCount)
	}
}

func TestUnitAlicloudHBRRestoreJobReadCpfsOptionalReadback(t *testing.T) {
	client := newHbrRestoreJobReadTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
		}
		if got := r.Form.Get("Action"); got != "DescribeRestoreJobs2" {
			t.Errorf("Action = %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Success": true,
			"RestoreJobs": map[string]interface{}{
				"RestoreJob": []interface{}{map[string]interface{}{
					"RestoreId":          "r-cpfs",
					"RestoreType":        "CPFS",
					"SourceType":         "CPFS",
					"SnapshotId":         "s-cpfs",
					"SnapshotHash":       "hash-cpfs",
					"VaultId":            "v-cpfs",
					"TargetFileSystemId": "bmcpfs-target",
					"TargetCreateTime":   "1700000000",
					"CrossAccountType":   "SELF_ACCOUNT",
					"CrossAccountUserId": 0,
				}},
			},
		})
	})

	d, _ := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
	d.SetId("r-cpfs:CPFS")
	if err := hbr.ResourceRestoreJobRead(d, client); err != nil {
		t.Fatal(err)
	}
	if got := d.Get("source_type"); got != "CPFS" {
		t.Fatalf("source_type = %v", got)
	}
	wantTargetCreateTime := hbr.ConvertNasFileSystemUnixToString("", 1700000000)
	if got := d.Get("target_create_time"); got != wantTargetCreateTime {
		t.Fatalf("target_create_time = %q, want %q backfilled for CPFS", got, wantTargetCreateTime)
	}
	if got := d.Get("cross_account_user_id"); got != 0 {
		t.Fatalf("cross_account_user_id = %v, want 0", got)
	}
}

func TestUnitAlicloudHBRRestoreJobReadBackfillAndClearSemantics(t *testing.T) {
	clientFor := func(restoreJob map[string]interface{}) *tfclient.AliyunClient {
		return newHbrRestoreJobReadTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewEncoder(w).Encode(map[string]interface{}{
				"Success": true,
				"RestoreJobs": map[string]interface{}{
					"RestoreJob": []interface{}{restoreJob},
				},
			}); err != nil {
				t.Errorf("encoding response: %v", err)
			}
		})
	}

	t.Run("non-NAS backfills target_create_time and clears prior cross_account_user_id", func(t *testing.T) {
		client := clientFor(map[string]interface{}{
			"RestoreId":          "r-ecs",
			"RestoreType":        "ECS_FILE",
			"SourceType":         "ECS_FILE",
			"TargetCreateTime":   "1700000000",
			"CrossAccountType":   "SELF_ACCOUNT",
			"CrossAccountUserId": 0,
		})
		d, _ := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
		d.SetId("r-ecs:ECS_FILE")
		if err := d.Set("target_create_time", "2020-01-01T00:00:00CST"); err != nil {
			t.Fatal(err)
		}
		if err := d.Set("cross_account_user_id", 123456789); err != nil {
			t.Fatal(err)
		}
		if err := hbr.ResourceRestoreJobRead(d, client); err != nil {
			t.Fatal(err)
		}
		want := hbr.ConvertNasFileSystemUnixToString("2020-01-01T00:00:00CST", 1700000000)
		if got := d.Get("target_create_time"); got != want {
			t.Fatalf("target_create_time = %q, want %q", got, want)
		}
		if got := d.Get("cross_account_user_id"); got != 0 {
			t.Fatalf("cross_account_user_id = %v, want 0", got)
		}
	})

	t.Run("missing cross_account_user_id clears prior value", func(t *testing.T) {
		client := clientFor(map[string]interface{}{
			"RestoreId":   "r-cpfs-missing",
			"RestoreType": "CPFS",
			"SourceType":  "CPFS",
		})
		d, _ := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
		d.SetId("r-cpfs-missing:CPFS")
		if err := d.Set("cross_account_user_id", 987654321); err != nil {
			t.Fatal(err)
		}
		if err := hbr.ResourceRestoreJobRead(d, client); err != nil {
			t.Fatal(err)
		}
		if got := d.Get("cross_account_user_id"); got != 0 {
			t.Fatalf("cross_account_user_id = %v, want 0", got)
		}
	})

	t.Run("ots_detail without overwrite_existing preserves prior value", func(t *testing.T) {
		client := clientFor(map[string]interface{}{
			"RestoreId":   "r-ots-partial",
			"RestoreType": "OTS_TABLE",
			"SourceType":  "OTS_TABLE",
			"OtsDetail": map[string]interface{}{
				"BatchChannelCount": 2,
			},
		})
		d, _ := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
		d.SetId("r-ots-partial:OTS_TABLE")
		if err := d.Set("ots_detail", []interface{}{map[string]interface{}{"overwrite_existing": true}}); err != nil {
			t.Fatal(err)
		}
		if err := hbr.ResourceRestoreJobRead(d, client); err != nil {
			t.Fatal(err)
		}
		if got := d.Get("ots_detail.#").(int); got != 1 {
			t.Fatalf("ots_detail.# = %d, want 1", got)
		}
		if got := d.Get("ots_detail.0.overwrite_existing"); got != true {
			t.Fatalf("ots_detail.0.overwrite_existing = %v, want true", got)
		}
	})

	t.Run("ots_detail with overwrite_existing updates value", func(t *testing.T) {
		client := clientFor(map[string]interface{}{
			"RestoreId":   "r-ots-present",
			"RestoreType": "OTS_TABLE",
			"SourceType":  "OTS_TABLE",
			"OtsDetail": map[string]interface{}{
				"OverwriteExisting": false,
			},
		})
		d, _ := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
		d.SetId("r-ots-present:OTS_TABLE")
		if err := d.Set("ots_detail", []interface{}{map[string]interface{}{"overwrite_existing": true}}); err != nil {
			t.Fatal(err)
		}
		if err := hbr.ResourceRestoreJobRead(d, client); err != nil {
			t.Fatal(err)
		}
		if got := d.Get("ots_detail.#").(int); got != 1 {
			t.Fatalf("ots_detail.# = %d, want 1", got)
		}
		if got := d.Get("ots_detail.0.overwrite_existing"); got != false {
			t.Fatalf("ots_detail.0.overwrite_existing = %v, want false", got)
		}
	})
}

func TestUnitAlicloudHBRRestoreJobCreateFailsOnFailedStatus(t *testing.T) {
	describeCalls := 0
	client := newHbrRestoreJobReadTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
			return
		}
		switch r.Form.Get("Action") {
		case "CreateRestoreJob":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Success":   true,
				"RestoreId": "r-failed",
			})
		case "DescribeRestoreJobs2":
			describeCalls++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Success": true,
				"RestoreJobs": map[string]interface{}{
					"RestoreJob": []interface{}{map[string]interface{}{
						"RestoreId":   "r-failed",
						"RestoreType": "CPFS",
						"SourceType":  "CPFS",
						"Status":      "FAILED",
					}},
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})

	d, _ := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
	for key, value := range map[string]interface{}{
		"vault_id":              "v-failed",
		"snapshot_id":           "s-failed",
		"snapshot_hash":         "hash-failed",
		"source_type":           "CPFS",
		"restore_type":          "CPFS",
		"target_file_system_id": "bmcpfs-target",
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}

	err := hbr.ResourceRestoreJobCreate(d, client)
	if err == nil {
		t.Fatal("expected Create to fail when the restore job reaches FAILED")
	}
	if !strings.Contains(err.Error(), "Failed to reach target status") || !strings.Contains(err.Error(), "FAILED") {
		t.Fatalf("Create error = %v, want fail-state diagnostic for FAILED", err)
	}
	if describeCalls == 0 {
		t.Fatal("expected DescribeRestoreJobs2 to be polled")
	}
}

func TestUnitAlicloudHBRRestoreJobRefreshFuncStatuses(t *testing.T) {
	testCases := []struct {
		status  string
		wantErr bool
	}{
		{status: "QUEUED"},
		{status: "CREATED"},
		{status: "RUNNING"},
		{status: "COMPLETE"},
		{status: "PARTIAL_COMPLETE", wantErr: true},
		{status: "FAILED", wantErr: true},
		{status: "CANCELED", wantErr: true},
		{status: "EXPIRED", wantErr: true},
	}
	for _, tc := range testCases {
		t.Run(tc.status, func(t *testing.T) {
			client := newHbrRestoreJobReadTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"Success": true,
					"RestoreJobs": map[string]interface{}{
						"RestoreJob": []interface{}{map[string]interface{}{
							"RestoreId":   "r-status",
							"RestoreType": "CPFS",
							"SourceType":  "CPFS",
							"Status":      tc.status,
						}},
					},
				})
			})
			refresh := hbr.NewHbrService(client).HbrRestoreJobStateRefreshFunc("r-status:CPFS", []string{"PARTIAL_COMPLETE", "FAILED", "CANCELED", "EXPIRED"})
			_, state, err := refresh()
			if state != tc.status {
				t.Fatalf("state = %q, want %q", state, tc.status)
			}
			if tc.wantErr && err == nil {
				t.Fatalf("expected refresh error for terminal failure status %q", tc.status)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected refresh error for status %q: %v", tc.status, err)
			}
		})
	}
}

func newHbrRestoreJobCreateTestData(t *testing.T) *schema.ResourceData {
	t.Helper()
	d, _ := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_hbr_restore_job"].Schema).Data(nil, nil)
	for key, value := range map[string]interface{}{
		"vault_id":              "v-create",
		"snapshot_id":           "s-create",
		"snapshot_hash":         "hash-create",
		"source_type":           "CPFS",
		"restore_type":          "CPFS",
		"target_file_system_id": "bmcpfs-target",
	} {
		if err := d.Set(key, value); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}
	return d
}

func TestUnitAlicloudHBRRestoreJobCreateAcceptsRunningStatus(t *testing.T) {
	statuses := []string{"QUEUED", "CREATED", "RUNNING"}
	describeCalls := 0
	client := newHbrRestoreJobReadTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %v", err)
			return
		}
		switch r.Form.Get("Action") {
		case "CreateRestoreJob":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Success":   true,
				"RestoreId": "r-running",
			})
		case "DescribeRestoreJobs2":
			status := statuses[len(statuses)-1]
			if describeCalls < len(statuses) {
				status = statuses[describeCalls]
			}
			describeCalls++
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Success": true,
				"RestoreJobs": map[string]interface{}{
					"RestoreJob": []interface{}{map[string]interface{}{
						"RestoreId":   "r-running",
						"RestoreType": "CPFS",
						"SourceType":  "CPFS",
						"Status":      status,
					}},
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
		}
	})

	d := newHbrRestoreJobCreateTestData(t)
	if err := hbr.ResourceRestoreJobCreate(d, client); err != nil {
		t.Fatalf("Create() error = %v, want success once the restore job reaches RUNNING", err)
	}
	if describeCalls != len(statuses)+1 {
		t.Fatalf("DescribeRestoreJobs2 calls = %d, want %d (QUEUED/CREATED pending, stop at RUNNING, then Read)", describeCalls, len(statuses)+1)
	}
	if got := d.Get("status"); got != "RUNNING" {
		t.Fatalf("status = %v, want RUNNING", got)
	}
}

func TestUnitAlicloudHBRRestoreJobCreateFailsOnTerminalFailureStatuses(t *testing.T) {
	for _, status := range []string{"PARTIAL_COMPLETE", "FAILED", "CANCELED", "EXPIRED"} {
		t.Run(status, func(t *testing.T) {
			describeCalls := 0
			client := newHbrRestoreJobReadTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse request: %v", err)
					return
				}
				switch r.Form.Get("Action") {
				case "CreateRestoreJob":
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"Success":   true,
						"RestoreId": "r-terminal",
					})
				case "DescribeRestoreJobs2":
					describeCalls++
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"Success": true,
						"RestoreJobs": map[string]interface{}{
							"RestoreJob": []interface{}{map[string]interface{}{
								"RestoreId":   "r-terminal",
								"RestoreType": "CPFS",
								"SourceType":  "CPFS",
								"Status":      status,
							}},
						},
					})
				default:
					t.Errorf("unexpected Action %q", r.Form.Get("Action"))
				}
			})

			d := newHbrRestoreJobCreateTestData(t)
			err := hbr.ResourceRestoreJobCreate(d, client)
			if err == nil {
				t.Fatalf("expected Create to fail when the restore job reaches %s", status)
			}
			if !strings.Contains(err.Error(), "Failed to reach target status") || !strings.Contains(err.Error(), status) {
				t.Fatalf("Create error = %v, want fail-state diagnostic for %s", err, status)
			}
			if describeCalls == 0 {
				t.Fatal("expected DescribeRestoreJobs2 to be polled")
			}
		})
	}
}
