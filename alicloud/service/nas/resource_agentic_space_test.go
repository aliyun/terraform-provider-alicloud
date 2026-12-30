package nas_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/nas"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const agenticSpaceTestZoneId = "cn-hangzhou-k"

func TestAccAliCloudNasAgenticSpace_basic(t *testing.T) {
	resourceId := "alicloud_nas_agentic_space.default"
	name := fmt.Sprintf("tf-testacc-nas-agentic-%d", tfacctest.RandIntRange(100000, 999999))
	path := fmt.Sprintf("/%s/", name)
	replacedPath := fmt.Sprintf("/%s-new/", name)
	description := fmt.Sprintf("%s-desc", name)
	updatedDescription := fmt.Sprintf("%s-desc2", name)
	var previousSpaceId string
	// Agentic storage is accepted only in specific zones and DescribeZones does not report
	// that capability; cn-hangzhou-k is the probed Agentic zone in cn-hangzhou.
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Hangzhou})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAgenticSpaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAgenticSpaceConfig(path, "", 10000, 10737418240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "agentic_space_id"),
					resource.TestCheckResourceAttrPair(resourceId, "file_system_id", "alicloud_nas_file_system.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "azone", agenticSpaceTestZoneId),
					resource.TestCheckResourceAttr(resourceId, "file_system_path", path),
					testAccCheckAgenticSpaceDescriptionEmpty(resourceId),
					resource.TestCheckResourceAttr(resourceId, "status", "Running"),
					resource.TestCheckResourceAttr(resourceId, "quota.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "quota.0.file_count_limit", "10000"),
					resource.TestCheckResourceAttr(resourceId, "quota.0.size_limit", "10737418240"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
					resource.TestCheckResourceAttrSet(resourceId, "file_count_usage"),
					resource.TestCheckResourceAttrSet(resourceId, "space_usage"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAgenticSpaceConfig(path, description, 10000, 10737418240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", description),
					resource.TestCheckResourceAttr(resourceId, "quota.0.file_count_limit", "10000"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing description keeps the value currently stored on the server.
				Config: testAccAgenticSpaceConfig(path, "", 10000, 10737418240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", description),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAgenticSpaceConfig(path, "", 20000, 21474836480),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", description),
					resource.TestCheckResourceAttr(resourceId, "quota.0.file_count_limit", "20000"),
					resource.TestCheckResourceAttr(resourceId, "quota.0.size_limit", "21474836480"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAgenticSpaceConfig(path, updatedDescription, 20000, 21474836480),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", updatedDescription),
					testAccCaptureAgenticSpaceId(resourceId, &previousSpaceId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAgenticSpaceConfig(replacedPath, updatedDescription, 20000, 21474836480),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "file_system_path", replacedPath),
					resource.TestCheckResourceAttr(resourceId, "description", updatedDescription),
					resource.TestCheckResourceAttr(resourceId, "status", "Running"),
					testAccCheckAgenticSpaceIdChanged(resourceId, &previousSpaceId),
					testAccCheckCapturedAgenticSpaceRemoved(&previousSpaceId),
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

func TestAccAliCloudNasAgenticSpace_complete(t *testing.T) {
	resourceId := "alicloud_nas_agentic_space.default"
	name := fmt.Sprintf("tf-testacc-nas-agentic-complete-%d", tfacctest.RandIntRange(100000, 999999))
	path := fmt.Sprintf("/%s/", name)
	description := fmt.Sprintf("%s-desc", name)
	updatedDescription := fmt.Sprintf("%s-desc-updated", name)
	acctest.CheckoutSupportedRegions(t, true, []config.Region{config.Hangzhou})

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckAgenticSpaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAgenticSpaceConfig(path, description, 10000, 10737418240),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttrSet(resourceId, "agentic_space_id"),
					resource.TestCheckResourceAttrPair(resourceId, "file_system_id", "alicloud_nas_file_system.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "azone", agenticSpaceTestZoneId),
					resource.TestCheckResourceAttr(resourceId, "file_system_path", path),
					resource.TestCheckResourceAttr(resourceId, "description", description),
					resource.TestCheckResourceAttr(resourceId, "status", "Running"),
					resource.TestCheckResourceAttr(resourceId, "quota.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "quota.0.file_count_limit", "10000"),
					resource.TestCheckResourceAttr(resourceId, "quota.0.size_limit", "10737418240"),
					resource.TestCheckResourceAttrSet(resourceId, "create_time"),
					resource.TestCheckResourceAttrSet(resourceId, "update_time"),
					resource.TestCheckResourceAttrSet(resourceId, "file_count_usage"),
					resource.TestCheckResourceAttrSet(resourceId, "space_usage"),
					resource.TestCheckResourceAttrSet(resourceId, "region_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAgenticSpaceConfig(path, updatedDescription, 30000, 32212254720),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", updatedDescription),
					resource.TestCheckResourceAttr(resourceId, "quota.0.file_count_limit", "30000"),
					resource.TestCheckResourceAttr(resourceId, "quota.0.size_limit", "32212254720"),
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

func testAccCheckAgenticSpaceDescriptionEmpty(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if value := rs.Primary.Attributes["description"]; value != "" {
			return fmt.Errorf("%s description = %q, want empty", resourceId, value)
		}
		return nil
	}
}

func testAccAgenticSpaceConfig(path, description string, fileCountLimit int, sizeLimit int64) string {
	descriptionLine := ""
	if description != "" {
		descriptionLine = fmt.Sprintf("  description      = %q\n", description)
	}
	return fmt.Sprintf(`
variable "zone_id" {
  default = "cn-hangzhou-k"
}

resource "alicloud_nas_file_system" "default" {
  protocol_type    = "NFS"
  storage_type     = "Agentic"
  file_system_type = "standard"
  zone_id          = var.zone_id

  lifecycle {
    ignore_changes = [zone_id]
  }
}

resource "alicloud_nas_agentic_space" "default" {
  file_system_id   = alicloud_nas_file_system.default.id
  azone            = var.zone_id
  file_system_path = %[1]q
%[4]s
  quota {
    file_count_limit = %[2]d
    size_limit       = %[3]d
  }
}
`, path, fileCountLimit, sizeLimit, descriptionLine)
}

func testAccCaptureAgenticSpaceId(resourceId string, out *string) resource.TestCheckFunc {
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

func testAccCheckAgenticSpaceIdChanged(resourceId string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if previous != nil && *previous != "" && rs.Primary.ID == *previous {
			return fmt.Errorf("%s id %q did not change after replacement", resourceId, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckCapturedAgenticSpaceRemoved(previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if previous == nil || *previous == "" {
			return fmt.Errorf("no AgenticSpace id was captured before replacement")
		}
		parts := strings.Split(*previous, ":")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("unexpected AgenticSpace id %q", *previous)
		}
		aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
		return testAccCheckAgenticSpaceRemoved(aliyunClient, parts[0], parts[1], time.Now().Add(2*time.Minute))
	}
}

func testAccCheckAgenticSpaceDestroy(s *terraform.State) error {
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "alicloud_nas_agentic_space":
			parts := strings.Split(rs.Primary.ID, ":")
			if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
				return fmt.Errorf("unexpected AgenticSpace id %q", rs.Primary.ID)
			}
			if err := testAccCheckAgenticSpaceRemoved(aliyunClient, parts[0], parts[1], time.Now().Add(2*time.Minute)); err != nil {
				return err
			}
		case "alicloud_nas_file_system":
			if err := testAccCheckNasFileSystemRemoved(aliyunClient, rs.Primary.ID, time.Now().Add(2*time.Minute)); err != nil {
				return err
			}
		}
	}
	return nil
}

func testAccCheckAgenticSpaceRemoved(aliyunClient *client.AliyunClient, fileSystemId, agenticSpaceId string, deadline time.Time) error {
	request := map[string]interface{}{
		"FileSystemId":   fileSystemId,
		"AgenticSpaceId": agenticSpaceId,
	}
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return fmt.Errorf("AgenticSpace %s:%s still exists after destroy", fileSystemId, agenticSpaceId)
		}
		ctx, cancel := context.WithTimeout(context.Background(), remaining)
		response, err := helper.RetryWithPolicy(ctx, remaining, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return aliyunClient.RpcPostWithContext(ctx, "NAS", "2017-06-26", "GetAgenticSpace", nil, request)
		})
		cancel()
		if err == nil {
			if testAccAgenticSpaceGetResultRemoved(response) {
				return nil
			}
			time.Sleep(3 * time.Second)
			continue
		}
		if testAccAgenticSpaceRemovalNotFound(err) {
			return nil
		}
		return fmt.Errorf("checking AgenticSpace %s:%s removal failed: %s", fileSystemId, agenticSpaceId, err)
	}
}

func testAccAgenticSpaceRemovalNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsTypedNotFound(err) {
		return true
	}
	var sdkErr *tea.SDKError
	if !stderrors.As(err, &sdkErr) {
		return false
	}
	for _, code := range []string{"InvalidAgenticSpace.NotFound", "InvalidFileSystem.NotFound"} {
		if tea.StringValue(sdkErr.Code) == code {
			return true
		}
	}
	return false
}

func testAccAgenticSpaceGetResultRemoved(response map[string]interface{}) bool {
	if response == nil {
		return false
	}
	raw, ok := response["AgenticSpace"]
	if !ok || raw == nil {
		return false
	}
	object, ok := raw.(map[string]interface{})
	if !ok || object == nil {
		return false
	}
	status, _ := object["Status"].(string)
	return status == "Deleted"
}

func TestUnitAgenticSpaceGetResultRemoved(t *testing.T) {
	removed := []map[string]interface{}{
		{"AgenticSpace": map[string]interface{}{"Status": "Deleted"}},
	}
	for _, response := range removed {
		if !testAccAgenticSpaceGetResultRemoved(response) {
			t.Fatalf("testAccAgenticSpaceGetResultRemoved(%v) = false, want true", response)
		}
	}
	notRemoved := []map[string]interface{}{
		nil,
		{},
		{"AgenticSpace": nil},
		{"AgenticSpace": "invalid"},
		{"AgenticSpace": map[string]interface{}{"Status": "Running"}},
		{"AgenticSpace": map[string]interface{}{}},
	}
	for _, response := range notRemoved {
		if testAccAgenticSpaceGetResultRemoved(response) {
			t.Fatalf("testAccAgenticSpaceGetResultRemoved(%v) = true, want false", response)
		}
	}
}

func TestUnitAgenticSpaceRemovalNotFound(t *testing.T) {
	if testAccAgenticSpaceRemovalNotFound(nil) {
		t.Fatal("nil error must not be treated as removed")
	}
	if testAccAgenticSpaceRemovalNotFound(tea.NewSDKError(map[string]interface{}{"code": "InvalidParameter", "statusCode": 400, "message": "InvalidAgenticSpace.NotFound"})) {
		t.Fatal("a message substring must not be treated as removed")
	}
	if !testAccAgenticSpaceRemovalNotFound(tea.NewSDKError(map[string]interface{}{"code": "InvalidAgenticSpace.NotFound", "statusCode": 400, "message": "The specified AgenticSpace is not found."})) {
		t.Fatal("the exact InvalidAgenticSpace.NotFound code must be treated as removed")
	}
	if !testAccAgenticSpaceRemovalNotFound(tea.NewSDKError(map[string]interface{}{"statusCode": 404, "message": "not found"})) {
		t.Fatal("an HTTP 404 answer must be treated as removed")
	}
}

func testAccCheckNasFileSystemRemoved(aliyunClient *client.AliyunClient, fileSystemId string, deadline time.Time) error {
	service := nas.NewNasServiceV2(aliyunClient)
	for {
		_, err := service.DescribeNasFileSystem(fileSystemId)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil
			}
			return fmt.Errorf("checking file system %s removal failed: %s", fileSystemId, err)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("file system %s still exists after destroy", fileSystemId)
		}
		time.Sleep(3 * time.Second)
	}
}
