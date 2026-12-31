package rkvstore_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudKvstoreParameterGroup_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(1000000, 9999999)
	resourceName := "alicloud_kvstore_parameter_group.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.KvStoreSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckKvstoreParameterGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccKvstoreParameterGroupConfig_basic(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "category", "standard"),
					resource.TestCheckResourceAttr(resourceName, "engine_type", "redis"),
					resource.TestCheckResourceAttr(resourceName, "engine_version", "5.0"),
					resource.TestCheckResourceAttr(resourceName, "parameter_group_name", fmt.Sprintf("tf_testacc_pg_%d", rand)),
					resource.TestCheckResourceAttr(resourceName, "parameters.hz", "15"),
					resource.TestCheckResourceAttrSet(resourceName, "created"),
					resource.TestCheckResourceAttrSet(resourceName, "modified"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccKvstoreParameterGroupConfig_basicUpdate(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "parameter_group_name", fmt.Sprintf("tf_testacc_pg_%d_upd", rand)),
					resource.TestCheckResourceAttr(resourceName, "parameters.hz", "12"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the optional description clears it on the API side.
				Config: testAccKvstoreParameterGroupConfig_basicUpdateNoDesc(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "parameter_group_name", fmt.Sprintf("tf_testacc_pg_%d_upd", rand)),
					resource.TestCheckResourceAttr(resourceName, "parameters.hz", "12"),
					resource.TestCheckNoResourceAttr(resourceName, "parameter_group_desc"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudKvstoreParameterGroup_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(1000000, 9999999)
	resourceName := "alicloud_kvstore_parameter_group.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.KvStoreSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckKvstoreParameterGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccKvstoreParameterGroupConfig_complete(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "category", "standard"),
					resource.TestCheckResourceAttr(resourceName, "engine_type", "redis"),
					resource.TestCheckResourceAttr(resourceName, "engine_version", "5.0"),
					resource.TestCheckResourceAttr(resourceName, "parameter_group_name", fmt.Sprintf("tf_testacc_pg_%d", rand)),
					resource.TestCheckResourceAttr(resourceName, "parameter_group_desc", fmt.Sprintf("tf_testacc_pg_%d_desc", rand)),
					resource.TestCheckResourceAttr(resourceName, "parameters.hz", "15"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccKvstoreParameterGroupConfig_completeUpdate(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "parameter_group_name", fmt.Sprintf("tf_testacc_pg_%d_upd", rand)),
					resource.TestCheckResourceAttr(resourceName, "parameter_group_desc", fmt.Sprintf("tf_testacc_pg_%d_desc2", rand)),
					resource.TestCheckResourceAttr(resourceName, "parameters.hz", "12"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// testAccCheckKvstoreParameterGroupDestroy verifies that every parameter group created by
// the test is actually gone after destroy, instead of only trusting the destroy exit code.
// DeleteParameterGroup is eventually consistent, so the read-back is polled for a bounded
// period until DescribeParameterGroup reports ParamGroupsNotExist.
func testAccCheckKvstoreParameterGroupDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	deadline := time.Now().Add(1 * time.Minute)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_kvstore_parameter_group" {
			continue
		}
		for {
			_, err := client.RpcPostWithContext(ctx, "R-kvstore", "2015-01-01", "DescribeParameterGroup", nil, map[string]interface{}{
				"RegionId":         client.RegionId,
				"ParameterGroupId": rs.Primary.ID,
			})
			if err == nil {
				if time.Now().After(deadline) {
					return fmt.Errorf("KVStore parameter group %s still exists", rs.Primary.ID)
				}
				select {
				case <-ctx.Done():
					return fmt.Errorf("KVStore parameter group %s still exists: %w", rs.Primary.ID, ctx.Err())
				case <-time.After(3 * time.Second):
				}
				continue
			}
			if errs.IsExpectedErrors(err, []string{"ParamGroupsNotExist"}) {
				break
			}
			return fmt.Errorf("describing KVStore parameter group %s failed: %s", rs.Primary.ID, err)
		}
	}
	return nil
}

func testAccKvstoreParameterGroupConfig_basic(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_kvstore_parameter_group" "default" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_testacc_pg_%[1]d"
  parameters = {
    hz = "15"
  }
}
`, rand)
}

func testAccKvstoreParameterGroupConfig_basicUpdate(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_kvstore_parameter_group" "default" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_testacc_pg_%[1]d_upd"
  parameter_group_desc = "tf_testacc_pg_%[1]d_desc"
  parameters = {
    hz = "12"
  }
}
`, rand)
}

func testAccKvstoreParameterGroupConfig_basicUpdateNoDesc(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_kvstore_parameter_group" "default" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_testacc_pg_%[1]d_upd"
  parameters = {
    hz = "12"
  }
}
`, rand)
}

func testAccKvstoreParameterGroupConfig_complete(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_kvstore_parameter_group" "default" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_testacc_pg_%[1]d"
  parameter_group_desc = "tf_testacc_pg_%[1]d_desc"
  parameters = {
    hz = "15"
  }
}
`, rand)
}

func testAccKvstoreParameterGroupConfig_completeUpdate(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_kvstore_parameter_group" "default" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_testacc_pg_%[1]d_upd"
  parameter_group_desc = "tf_testacc_pg_%[1]d_desc2"
  parameters = {
    hz = "12"
  }
}
`, rand)
}
