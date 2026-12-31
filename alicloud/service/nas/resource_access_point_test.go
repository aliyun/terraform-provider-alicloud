package nas_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

// Test Nas AccessPoint. >>> Resource test cases, automatically generated.
// Case 通用型接入点不传入 RootDirectory 6611
func TestAccAliCloudNasAccessPoint_basic6611(t *testing.T) {
	var v map[string]interface{}
	var previousAccessPointID string
	resourceId := "alicloud_nas_access_point.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNasAccessPointMap6611)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNasAccessPoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snasaccesspoint%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNasAccessPointBasicDependence6611)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":         "${alicloud_vpc.defaultkyVC70.id}",
					"access_group":   "${alicloud_nas_access_group.defaultBbc7ev.access_group_name}",
					"vswitch_id":     "${alicloud_vswitch.defaultoZAPmO.id}",
					"file_system_id": "${alicloud_nas_file_system.defaultVtUpDh.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":         acctest.CHECKSET,
						"access_group":   acctest.CHECKSET,
						"vswitch_id":     acctest.CHECKSET,
						"file_system_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_group": "${alicloud_nas_access_group.default6mnIjY.access_group_name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_group": acctest.CHECKSET,
					}),
					testAccCaptureNasAccessPointID(resourceId, &previousAccessPointID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_group":      acctest.REMOVEKEY,
					"access_point_name": name + "-removed",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_group":      name + "-update",
						"access_point_name": name + "-removed",
					}),
					testAccCheckNasAccessPointIDUnchanged(resourceId, &previousAccessPointID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enabled_ram": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enabled_ram": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"enabled_ram": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"enabled_ram": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_point_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_point_name": name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_group": "${alicloud_nas_access_group.defaultBbc7ev.access_group_name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_group": name,
					}),
					testAccCheckNasAccessPointIDUnchanged(resourceId, &previousAccessPointID),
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

var AliCloudNasAccessPointMap6611 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"access_point_id":  acctest.CHECKSET,
	"region_id":        acctest.CHECKSET,
	"arn":              acctest.CHECKSET,
	"domain_name":      acctest.CHECKSET,
	"modify_time":      acctest.CHECKSET,
	"root_path_status": acctest.CHECKSET,
}

func AliCloudNasAccessPointBasicDependence6611(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "region_id" {
  default = "cn-hangzhou"
}

variable "azone" {
  default = "cn-hangzhou-g"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultkyVC70" {
  cidr_block  = "172.16.0.0/12"
  description = "接入点测试noRootDirectory"
}

resource "alicloud_vswitch" "defaultoZAPmO" {
  vpc_id     = alicloud_vpc.defaultkyVC70.id
  zone_id    = data.alicloud_zones.default.zones.0.id
  cidr_block = "172.16.0.0/24"
}

resource "alicloud_nas_access_group" "defaultBbc7ev" {
  access_group_type = "Vpc"
  access_group_name = var.name
  file_system_type  = "standard"
}

resource "alicloud_nas_access_group" "default6mnIjY" {
  access_group_type = "Vpc"
  access_group_name = "${var.name}-update"
  file_system_type  = "standard"
}

resource "alicloud_nas_file_system" "defaultVtUpDh" {
  storage_type     = "Performance"
  zone_id          = var.azone
  encrypt_type     = "0"
  protocol_type    = "NFS"
  file_system_type = "standard"
  description      = "AccessPointnoRootDirectory"
}


`, name)
}

// Case 通用型接入点 6611  twin
func TestAccAliCloudNasAccessPoint_basic6611_twin(t *testing.T) {
	var v map[string]interface{}
	var initialAccessPointID string
	resourceId := "alicloud_nas_access_point.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNasAccessPointMap6611)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNasAccessPoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%snasaccesspoint%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNasAccessPointBasicDependence6611)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":            "${alicloud_vpc.defaultkyVC70.id}",
					"access_group":      "${alicloud_nas_access_group.defaultBbc7ev.access_group_name}",
					"vswitch_id":        "${alicloud_vswitch.defaultoZAPmO.id}",
					"enabled_ram":       "true",
					"file_system_id":    "${alicloud_nas_file_system.defaultVtUpDh.id}",
					"root_path":         "/terraform",
					"access_point_name": name,
					"posix_user": []map[string]interface{}{
						{
							"posix_group_id":            "123",
							"posix_user_id":             "123",
							"posix_secondary_group_ids": []interface{}{123, 345},
						},
					},
					"root_path_permission": []map[string]interface{}{
						{
							"owner_group_id": "1",
							"owner_user_id":  "1",
							"permission":     "0777",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":            acctest.CHECKSET,
						"access_group":      acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"enabled_ram":       "true",
						"file_system_id":    acctest.CHECKSET,
						"root_path":         "/terraform",
						"access_point_name": name,
						"posix_user.#":      "1",
						"posix_user.0.posix_secondary_group_ids.#": "2",
						"posix_user.0.posix_secondary_group_ids.0": "123",
						"posix_user.0.posix_secondary_group_ids.1": "345",
						"root_path_permission.#":                   "1",
					}),
					testAccCaptureNasAccessPointID(resourceId, &initialAccessPointID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"posix_user": []map[string]interface{}{
						{
							"posix_group_id":            "123",
							"posix_user_id":             "123",
							"posix_secondary_group_ids": []interface{}{345, 123},
						},
					},
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_point_name": name + "-renamed",
					"posix_user": []map[string]interface{}{
						{
							"posix_group_id": "123",
							"posix_user_id":  "123",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_point_name":                        name + "-renamed",
						"posix_user.0.posix_secondary_group_ids.#": "2",
						"posix_user.0.posix_secondary_group_ids.0": "123",
						"posix_user.0.posix_secondary_group_ids.1": "345",
					}),
					testAccCheckNasAccessPointIDUnchanged(resourceId, &initialAccessPointID),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"posix_user": []map[string]interface{}{
						{
							"posix_group_id":            "123",
							"posix_user_id":             "123",
							"posix_secondary_group_ids": []interface{}{},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"posix_user.0.posix_secondary_group_ids.#": "0",
						"posix_user.0.posix_secondary_group_ids.0": acctest.REMOVEKEY,
						"posix_user.0.posix_secondary_group_ids.1": acctest.REMOVEKEY,
					}),
					testAccCheckNasAccessPointIDChanged(resourceId, &initialAccessPointID),
					testAccCheckNasAccessPointRemoved(&initialAccessPointID),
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

// Test Nas AccessPoint. <<< Resource test cases, automatically generated.

const nasAccessPointAgenticZoneID = "cn-hangzhou-k"

// Case Agentic access point bound to an Agentic file system and AgenticSpace.
func TestAccAliCloudNasAccessPoint_complete_agentic(t *testing.T) {
	var v map[string]interface{}
	var fileSystemID, agenticSpaceID, agenticSpaceID2, previousAccessPointID string
	resourceId := "alicloud_nas_access_point.default"
	rand := tfacctest.RandIntRange(100000, 999999)
	name := fmt.Sprintf("tf-testacc-nas-ap-agentic-%d", rand)
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNasAccessPointAgenticMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeNasAccessPoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccNasAccessPointAgenticDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
			aliyunClient := nasAccessPointAgenticClient(t)
			fileSystemID = testAccCreateNasAccessPointAgenticFileSystem(t, aliyunClient, name)
			agenticSpaceID = testAccCreateNasAccessPointAgenticSpace(t, aliyunClient, fileSystemID, name)
			agenticSpaceID2 = testAccCreateNasAccessPointAgenticSpace(t, aliyunClient, fileSystemID, name+"-2")
			t.Setenv("TF_VAR_file_system_id", fileSystemID)
			t.Setenv("TF_VAR_agentic_space_id", agenticSpaceID)
			t.Setenv("TF_VAR_agentic_space_id_2", agenticSpaceID2)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"file_system_id":    "${var.file_system_id}",
					"agentic_space_id":  "${var.agentic_space_id}",
					"vpc_id":            "${alicloud_vpc.default.id}",
					"vswitch_id":        "${alicloud_vswitch.default.id}",
					"access_point_name": name,
					"enabled_ram":       "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"file_system_id":    acctest.CHECKSET,
						"agentic_space_id":  acctest.CHECKSET,
						"vpc_id":            acctest.CHECKSET,
						"vswitch_id":        acctest.CHECKSET,
						"access_point_name": name,
						"enabled_ram":       "true",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "file_system_id", func(value string) error {
						if value != fileSystemID {
							return fmt.Errorf("%s file_system_id = %q, want %q", resourceId, value, fileSystemID)
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith(resourceId, "agentic_space_id", func(value string) error {
						if value != agenticSpaceID {
							return fmt.Errorf("%s agentic_space_id = %q, want %q", resourceId, value, agenticSpaceID)
						}
						return nil
					}),
					testAccCaptureNasAccessPointID(resourceId, &previousAccessPointID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"agentic_space_id": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"agentic_space_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrWith(resourceId, "agentic_space_id", func(value string) error {
						if value != agenticSpaceID {
							return fmt.Errorf("%s agentic_space_id = %q after removing the argument, want %q", resourceId, value, agenticSpaceID)
						}
						return nil
					}),
					testAccCheckNasAccessPointIDUnchanged(resourceId, &previousAccessPointID),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"agentic_space_id": "${var.agentic_space_id_2}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"agentic_space_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrWith(resourceId, "agentic_space_id", func(value string) error {
						if value != agenticSpaceID2 {
							return fmt.Errorf("%s agentic_space_id = %q, want %q", resourceId, value, agenticSpaceID2)
						}
						return nil
					}),
					testAccCheckNasAccessPointIDChanged(resourceId, &previousAccessPointID),
					testAccCheckNasAccessPointRemoved(&previousAccessPointID),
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

var AliCloudNasAccessPointAgenticMap = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"access_point_id":  acctest.CHECKSET,
	"region_id":        acctest.CHECKSET,
	"arn":              acctest.CHECKSET,
	"domain_name":      acctest.CHECKSET,
	"modify_time":      acctest.CHECKSET,
	"root_path_status": acctest.CHECKSET,
}

func testAccNasAccessPointAgenticDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "file_system_id" {}

variable "agentic_space_id" {}

variable "agentic_space_id_2" {}

resource "alicloud_vpc" "default" {
  cidr_block  = "172.16.0.0/12"
  description = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "%s"
  cidr_block = "172.16.0.0/24"
}
`, name, nasAccessPointAgenticZoneID)
}

func nasAccessPointAgenticClient(t *testing.T) *client.AliyunClient {
	t.Helper()
	rawClient, err := nasTestClientForRegion(string(config.Hangzhou))
	if err != nil {
		t.Fatalf("building NAS client in %s: %s", config.Hangzhou, err)
	}
	aliyunClient, ok := rawClient.(*client.AliyunClient)
	if !ok {
		t.Fatalf("unexpected NAS client type %T", rawClient)
	}
	return aliyunClient
}

func testAccCreateNasAccessPointAgenticFileSystem(t *testing.T, aliyunClient *client.AliyunClient, name string) string {
	t.Helper()
	action := "CreateFileSystem"
	request := map[string]interface{}{
		"FileSystemType": "standard",
		"ProtocolType":   "NFS",
		"StorageType":    "Agentic",
		"ZoneId":         nasAccessPointAgenticZoneID,
		"Description":    name,
		"ClientToken":    helper.BuildClientToken(action),
	}
	response, err := aliyunClient.RpcPost("NAS", "2017-06-26", action, nil, request, false)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidAzone.NotSupport"}) {
			t.Skipf("Agentic storage is not enabled for this account or zone %s: %s", nasAccessPointAgenticZoneID, err)
		}
		t.Fatalf("creating Agentic file system: %s", err)
	}
	fileSystemID, _ := response["FileSystemId"].(string)
	if fileSystemID == "" {
		t.Fatalf("CreateFileSystem returned an empty FileSystemId: %v", response)
	}
	t.Cleanup(func() {
		testAccDeleteNasAccessPointAgenticFileSystem(t, aliyunClient, fileSystemID)
	})
	service := nas.NewNasServiceV2(aliyunClient)
	deadline := time.Now().Add(15 * time.Minute)
	for {
		object, err := service.DescribeNasFileSystem(fileSystemID)
		if err == nil && fmt.Sprint(object["Status"]) == "Running" {
			return fileSystemID
		}
		if time.Now().After(deadline) {
			t.Fatalf("waiting for Agentic file system %s to reach Running: %v", fileSystemID, err)
		}
		time.Sleep(5 * time.Second)
	}
}

func testAccDeleteNasAccessPointAgenticFileSystem(t *testing.T, aliyunClient *client.AliyunClient, fileSystemID string) {
	if fileSystemID == "" {
		return
	}
	action := "DeleteFileSystem"
	request := map[string]interface{}{
		"FileSystemId": fileSystemID,
	}
	if _, err := aliyunClient.RpcPost("NAS", "2017-06-26", action, nil, request, false); err != nil && !errs.NotFoundError(err) && !errs.IsExpectedErrors(err, []string{"InvalidFileSystem.NotFound", "Resource.NotFound"}) {
		t.Errorf("deleting Agentic file system %s: %s", fileSystemID, err)
		return
	}
	service := nas.NewNasServiceV2(aliyunClient)
	deadline := time.Now().Add(15 * time.Minute)
	for {
		_, err := service.DescribeNasFileSystem(fileSystemID)
		if err != nil {
			if errs.NotFoundError(err) {
				return
			}
			t.Errorf("checking Agentic file system %s removal: %s", fileSystemID, err)
			return
		}
		if time.Now().After(deadline) {
			t.Errorf("Agentic file system %s still exists after deletion", fileSystemID)
			return
		}
		time.Sleep(5 * time.Second)
	}
}

func testAccCreateNasAccessPointAgenticSpace(t *testing.T, aliyunClient *client.AliyunClient, fileSystemID, name string) string {
	t.Helper()
	action := "CreateAgenticSpace"
	request := map[string]interface{}{
		"FileSystemId":   fileSystemID,
		"Azone":          nasAccessPointAgenticZoneID,
		"FileSystemPath": fmt.Sprintf("/%s/", name),
		"Quota": map[string]interface{}{
			"FileCountLimit": 10000,
			"SizeLimit":      int64(10737418240),
		},
		"ClientToken": helper.BuildClientToken(action),
	}
	response, err := aliyunClient.RpcPost("NAS", "2017-06-26", action, nil, request, false)
	if err != nil {
		t.Fatalf("creating AgenticSpace: %s", err)
	}
	agenticSpaceID, _ := response["AgenticSpaceId"].(string)
	if agenticSpaceID == "" {
		t.Fatalf("CreateAgenticSpace returned an empty AgenticSpaceId: %v", response)
	}
	t.Cleanup(func() {
		testAccDeleteNasAccessPointAgenticSpace(t, aliyunClient, fileSystemID, agenticSpaceID)
	})
	deadline := time.Now().Add(20 * time.Minute)
	for {
		space, err := testAccDescribeNasAccessPointAgenticSpace(aliyunClient, fileSystemID, agenticSpaceID)
		if err == nil && fmt.Sprint(space["Status"]) == "Running" {
			return agenticSpaceID
		}
		if time.Now().After(deadline) {
			t.Fatalf("waiting for AgenticSpace %s to reach Running: %v", agenticSpaceID, err)
		}
		time.Sleep(5 * time.Second)
	}
}

func testAccDescribeNasAccessPointAgenticSpace(aliyunClient *client.AliyunClient, fileSystemID, agenticSpaceID string) (map[string]interface{}, error) {
	response, err := aliyunClient.RpcPost("NAS", "2017-06-26", "GetAgenticSpace", nil, map[string]interface{}{
		"FileSystemId":   fileSystemID,
		"AgenticSpaceId": agenticSpaceID,
	}, false)
	if err != nil {
		return nil, err
	}
	space, _ := response["AgenticSpace"].(map[string]interface{})
	if space == nil {
		space = map[string]interface{}{}
	}
	return space, nil
}

func testAccDeleteNasAccessPointAgenticSpace(t *testing.T, aliyunClient *client.AliyunClient, fileSystemID, agenticSpaceID string) {
	if fileSystemID == "" || agenticSpaceID == "" {
		return
	}
	action := "DeleteAgenticSpace"
	request := map[string]interface{}{
		"FileSystemId":   fileSystemID,
		"AgenticSpaceId": agenticSpaceID,
		"ClientToken":    helper.BuildClientToken(action),
	}
	if _, err := aliyunClient.RpcPost("NAS", "2017-06-26", action, nil, request, false); err != nil && !errs.NotFoundError(err) && !errs.IsExpectedErrors(err, []string{"InvalidAgenticSpace.NotFound", "InvalidFileSystem.NotFound", "Resource.NotFound"}) {
		t.Errorf("deleting AgenticSpace %s: %s", agenticSpaceID, err)
		return
	}
	deadline := time.Now().Add(20 * time.Minute)
	for {
		space, err := testAccDescribeNasAccessPointAgenticSpace(aliyunClient, fileSystemID, agenticSpaceID)
		if err != nil {
			if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidAgenticSpace.NotFound", "InvalidFileSystem.NotFound", "Resource.NotFound"}) {
				return
			}
			t.Errorf("checking AgenticSpace %s removal: %s", agenticSpaceID, err)
			return
		}
		if fmt.Sprint(space["Status"]) == "Deleted" {
			return
		}
		if time.Now().After(deadline) {
			t.Errorf("AgenticSpace %s still exists after deletion", agenticSpaceID)
			return
		}
		time.Sleep(5 * time.Second)
	}
}

func testAccCaptureNasAccessPointID(resourceId string, out *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty id", resourceId)
		}
		*out = rs.Primary.ID
		return nil
	}
}

func testAccCheckNasAccessPointIDUnchanged(resourceId string, expected *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if expected == nil || *expected == "" {
			return fmt.Errorf("expected id for %s was not captured", resourceId)
		}
		if rs.Primary.ID != *expected {
			return fmt.Errorf("%s id = %q, want unchanged %q", resourceId, rs.Primary.ID, *expected)
		}
		return nil
	}
}

func testAccCheckNasAccessPointIDChanged(resourceId string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if previous == nil || *previous == "" {
			return fmt.Errorf("previous id for %s was not captured", resourceId)
		}
		if rs.Primary.ID == *previous {
			return fmt.Errorf("%s id %q did not change after replacement", resourceId, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckNasAccessPointRemoved(previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if previous == nil || *previous == "" {
			return fmt.Errorf("previous access point id was not captured")
		}
		service := nas.NewNasServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
		_, err := service.DescribeNasAccessPoint(*previous)
		if err == nil {
			return fmt.Errorf("previous access point %s still exists after replacement", *previous)
		}
		if !errs.NotFoundError(err) {
			return fmt.Errorf("checking previous access point %s removal failed: %s", *previous, err)
		}
		return nil
	}
}

func nasAccessPointTestResource() *schema.Resource {
	return acctest.Provider.ResourcesMap["alicloud_nas_access_point"]
}

func TestUnitAliCloudNasAccessPointSchema(t *testing.T) {
	resourceSchema := nasAccessPointTestResource().Schema

	accessGroup := resourceSchema["access_group"]
	assert.NotNil(t, accessGroup)
	assert.False(t, accessGroup.Required)
	assert.True(t, accessGroup.Optional)
	assert.True(t, accessGroup.Computed)

	agenticSpaceID := resourceSchema["agentic_space_id"]
	assert.NotNil(t, agenticSpaceID)
	assert.Equal(t, schema.TypeString, agenticSpaceID.Type)
	assert.True(t, agenticSpaceID.Optional)
	assert.True(t, agenticSpaceID.Computed)
	assert.True(t, agenticSpaceID.ForceNew)

	for _, name := range []string{"arn", "domain_name", "modify_time", "root_path_status"} {
		attribute := resourceSchema[name]
		assert.NotNil(t, attribute, name)
		assert.Equal(t, schema.TypeString, attribute.Type, name)
		assert.True(t, attribute.Computed, name)
		assert.False(t, attribute.Optional, name)
		assert.False(t, attribute.Required, name)
	}

	posixUser := resourceSchema["posix_user"]
	assert.NotNil(t, posixUser)
	posixUserElem, ok := posixUser.Elem.(*schema.Resource)
	assert.True(t, ok)
	secondaryGroupIDs := posixUserElem.Schema["posix_secondary_group_ids"]
	assert.NotNil(t, secondaryGroupIDs)
	assert.Equal(t, schema.TypeList, secondaryGroupIDs.Type)
	assert.True(t, secondaryGroupIDs.Optional)
	assert.True(t, secondaryGroupIDs.Computed)
	assert.True(t, secondaryGroupIDs.ForceNew)
	secondaryGroupIDElement, ok := secondaryGroupIDs.Elem.(*schema.Schema)
	assert.True(t, ok)
	assert.Equal(t, schema.TypeInt, secondaryGroupIDElement.Type)
}

func TestUnitAliCloudNasAccessPointCreateAgenticSpace(t *testing.T) {
	testResource := nasAccessPointTestResource()
	data := schema.TestResourceDataRaw(t, testResource.Schema, map[string]interface{}{
		"file_system_id":   "fs-agentic",
		"vpc_id":           "vpc-123",
		"vswitch_id":       "vsw-123",
		"agentic_space_id": "agentic-space-123",
		"enabled_ram":      true,
		"posix_user": []interface{}{
			map[string]interface{}{
				"posix_group_id":            10,
				"posix_user_id":             20,
				"posix_secondary_group_ids": []interface{}{123, 345},
			},
		},
	})
	data.MarkNewResource()

	var createRequest map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost",
		func(_ *client.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch action {
			case "CreateAccessPoint":
				createRequest = body
				return map[string]interface{}{
					"AccessPoint": map[string]interface{}{
						"AccessPointId": "ap-123",
					},
				}, nil
			case "DescribeAccessPoint":
				return map[string]interface{}{
					"AccessPoint": map[string]interface{}{
						"AccessGroup":    "group-1",
						"AccessPointId":  "ap-123",
						"AgenticSpaceId": "agentic-space-123",
						"ARN":            "acs:nas:cn-hangzhou:1234567890:accesspoint/ap-123",
						"FileSystemId":   "fs-agentic",
						"DomainName":     "ap-123.example.com",
						"ModifyTime":     "1709619668276167",
						"RootPath":       "/",
						"RootPathStatus": "2",
						"Status":         "active",
						"VSwitchId":      "vsw-123",
						"VpcId":          "vpc-123",
					},
				}, nil
			}
			return nil, fmt.Errorf("unexpected action %s", action)
		})
	defer patches.Reset()

	aliyunClient := &client.AliyunClient{Region: "cn-hangzhou"}
	err := testResource.Create(data, aliyunClient)
	assert.Nil(t, err)
	assert.NotNil(t, createRequest)
	assert.Equal(t, "agentic-space-123", createRequest["AgenticSpaceId"])
	assert.Equal(t, "123,345", createRequest["PosixSecondaryGroupIds"])
	assert.NotContains(t, createRequest, "AccessGroup")
	assert.Equal(t, "fs-agentic:ap-123", data.Id())
	assert.Equal(t, "agentic-space-123", data.Get("agentic_space_id"))
	assert.Equal(t, "acs:nas:cn-hangzhou:1234567890:accesspoint/ap-123", data.Get("arn"))
	assert.Equal(t, "ap-123.example.com", data.Get("domain_name"))
	assert.Equal(t, "1709619668276167", data.Get("modify_time"))
	assert.Equal(t, "2", data.Get("root_path_status"))
	assert.Equal(t, "cn-hangzhou", data.Get("region_id"))
}

func TestUnitAliCloudNasAccessPointCreateGeneral(t *testing.T) {
	testResource := nasAccessPointTestResource()
	data := schema.TestResourceDataRaw(t, testResource.Schema, map[string]interface{}{
		"file_system_id": "fs-general",
		"vpc_id":         "vpc-123",
		"vswitch_id":     "vsw-123",
		"access_group":   "group-1",
	})
	data.MarkNewResource()

	var createRequest map[string]interface{}
	patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.AliyunClient{}), "RpcPost",
		func(_ *client.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, body map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch action {
			case "CreateAccessPoint":
				createRequest = body
				return map[string]interface{}{
					"AccessPoint": map[string]interface{}{
						"AccessPointId": "ap-456",
					},
				}, nil
			case "DescribeAccessPoint":
				return map[string]interface{}{
					"AccessPoint": map[string]interface{}{
						"AccessGroup":   "group-1",
						"AccessPointId": "ap-456",
						"FileSystemId":  "fs-general",
						"RootPath":      "/",
						"Status":        "active",
						"VSwitchId":     "vsw-123",
						"VpcId":         "vpc-123",
					},
				}, nil
			}
			return nil, fmt.Errorf("unexpected action %s", action)
		})
	defer patches.Reset()

	err := testResource.Create(data, &client.AliyunClient{})
	assert.Nil(t, err)
	assert.NotNil(t, createRequest)
	assert.Equal(t, "group-1", createRequest["AccessGroup"])
	assert.NotContains(t, createRequest, "AgenticSpaceId")
	assert.NotContains(t, createRequest, "PosixSecondaryGroupIds")
	assert.Equal(t, "fs-general:ap-456", data.Id())
}
