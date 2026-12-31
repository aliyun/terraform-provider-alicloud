package hbr_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/hbr"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass path -- pre-existing attribute outside this change

func TestAccAliCloudHbrNasBackupPlan_basic0(t *testing.T) {
	acctest.CheckoutAccount(t, true)
	defer acctest.CheckoutAccount(t, false)
	var v map[string]interface{}
	resourceId := "alicloud_hbr_nas_backup_plan.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRNasBackupPlanMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrNasBackupPlan")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%shbrnasbackupplan%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudHBRNasBackupPlanBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backup_type":             "COMPLETE",
					"vault_id":                "${alicloud_hbr_vault.default.id}",
					"file_system_id":          "${alicloud_nas_file_system.default.id}",
					"schedule":                "I|1602673264|PT2H",
					"nas_backup_plan_name":    "tf-testAccCase",
					"retention":               "1",
					"cross_account_type":      "SELF_ACCOUNT",
					"cross_account_user_id":   "${data.alicloud_account.default.id}",
					"cross_account_role_name": "${alicloud_ram_role.default.id}",
					"path":                    []string{"/"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_type":             "COMPLETE",
						"schedule":                "I|1602673264|PT2H",
						"nas_backup_plan_name":    "tf-testAccCase",
						"retention":               "1",
						"cross_account_type":      "SELF_ACCOUNT",
						"cross_account_user_id":   acctest.CHECKSET,
						"cross_account_role_name": acctest.CHECKSET,
						"path.#":                  "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nas_backup_plan_name": "tf-testAccCase2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nas_backup_plan_name": "tf-testAccCase2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"disabled": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "false",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule": "I|1602673264|P1D",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"schedule": "I|1602673264|P1D",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"path": []string{"/home/test"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"path.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"retention": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"retention": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"options": "{\\\"UseVSS\\\":false}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"options": "{\"UseVSS\":false}",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nas_backup_plan_name": "tf-testAccCase3",
					"schedule":             "I|1602673264|PT2H",
					"retention":            "4",
					"path":                 []string{"/home/test2", "/home/test2"},
					"options":              "{\\\"UseVSS\\\":true}",
					"disabled":             "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nas_backup_plan_name": "tf-testAccCase3",
						"schedule":             "I|1602673264|PT2H",
						"retention":            "4",
						"path.#":               "2",
						"options":              "{\"UseVSS\":true}",
						"disabled":             "true",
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

var AlicloudHBRNasBackupPlanMap0 = map[string]string{
	"path.#":                              acctest.NOSET,
	"retention":                           "",
	"disk_id":                             acctest.NOSET,
	"options":                             "",
	"exclude":                             acctest.NOSET,
	"resource":                            acctest.NOSET,
	"rule":                                acctest.NOSET,
	"udm_region_id":                       acctest.NOSET,
	"speed_limit":                         acctest.NOSET,
	"include":                             acctest.NOSET,
	"detail":                              acctest.NOSET,
	"prefix":                              acctest.NOSET,
	"update_paths":                        acctest.NOSET,
	"bucket":                              acctest.NOSET,
	"instance_id":                         acctest.NOSET,
	"auto_remove_file_system_mount_point": acctest.NOSET,
	"file_system_id":                      acctest.CHECKSET,
	"create_time":                         acctest.CHECKSET,
	"vault_id":                            acctest.CHECKSET,
	"schedule":                            "I|1602673264|PT2H",
	"nas_backup_plan_name":                "tf-testAccCase",
	"backup_type":                         "COMPLETE",
}

func AlicloudHBRNasBackupPlanBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}

	data "alicloud_account" "default" {
	}

	resource "alicloud_hbr_vault" "default" {
  		vault_name = var.name
	}

	resource "alicloud_nas_file_system" "default" {
  		protocol_type = "NFS"
  		storage_type  = "Performance"
  		description   = var.name
  		encrypt_type  = "1"
	}

	data "alicloud_nas_file_systems" "default" {
  		protocol_type     = "NFS"
  		description_regex = alicloud_nas_file_system.default.description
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

// TestAccAliCloudHbrNasBackupPlan_deleteKeepSharedMountPoint covers the formal
// review stock F-05: destroying a legacy NAS backup plan while a policy binding
// still protects the same file system must keep the Cloud Backup mount point,
// otherwise the remaining protection loses its mount point.
func TestAccAliCloudHbrNasBackupPlan_deleteKeepSharedMountPoint(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_nas_backup_plan.first"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRNasBackupPlanMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrNasBackupPlan")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrnasshared%d", acctest.DefaultRegionToTest, rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			rac.CheckResourceDestroy(),
			testAccCheckHbrNasBackupPlanNasFileSystemDestroyed("alicloud_nas_file_system.default"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccHbrNasBackupPlanMountPointConfig(name, true, false, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_type":          "COMPLETE",
						"file_system_id":       acctest.CHECKSET,
						"nas_backup_plan_name": name + "-first",
						"retention":            "1",
						"path.#":               "1",
					}),
					testAccWaitHbrNasBackupPlanNasMountTargets("alicloud_nas_file_system.default", true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing the plan while the binding stays: the shared mount
				// point must be kept because the binding still protects it.
				Config: testAccHbrNasBackupPlanMountPointConfig(name, false, false, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_hbr_policy_binding.default", "source_type", "NAS"),
					testAccCheckHbrNasBackupPlanNasFileSystemExists("alicloud_nas_file_system.default"),
					testAccCheckHbrNasBackupPlanNasMountTargetsStable("alicloud_nas_file_system.default"),
				),
			},
			{
				// The policy binding cleanup belongs to the binding change, so
				// the leftover mount point is removed out of band here to let
				// the file system be destroyed.
				Config: testAccHbrNasBackupPlanMountPointConfig(name, false, false, false),
				Check: resource.ComposeTestCheckFunc(
					testAccHbrNasBackupPlanRemoveNasMountTargets("alicloud_nas_file_system.default"),
					testAccWaitHbrNasBackupPlanNasMountTargets("alicloud_nas_file_system.default", false),
				),
			},
		},
	})
}

// TestAccAliCloudHbrNasBackupPlan_deleteLastPlanDetaches covers the shared
// legacy plan case: deleting one of two plans keeps the mount point, deleting
// the last plan detaches it so the file system can be destroyed without
// OperationDenied.MountTargetNotEmpty.
func TestAccAliCloudHbrNasBackupPlan_deleteLastPlanDetaches(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_nas_backup_plan.first"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRNasBackupPlanMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrNasBackupPlan")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrnaslast%d", acctest.DefaultRegionToTest, rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			rac.CheckResourceDestroy(),
			testAccCheckHbrNasBackupPlanNasFileSystemDestroyed("alicloud_nas_file_system.default"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccHbrNasBackupPlanMountPointConfig(name, true, true, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_type":          "COMPLETE",
						"file_system_id":       acctest.CHECKSET,
						"nas_backup_plan_name": name + "-first",
						"retention":            "1",
						"path.#":               "1",
					}),
					resource.TestCheckResourceAttr("alicloud_hbr_nas_backup_plan.second", "nas_backup_plan_name", name+"-second"),
					testAccWaitHbrNasBackupPlanNasMountTargets("alicloud_nas_file_system.default", true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "alicloud_hbr_nas_backup_plan.second",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The second plan still protects the file system.
				Config: testAccHbrNasBackupPlanMountPointConfig(name, false, true, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_hbr_nas_backup_plan.second", "nas_backup_plan_name", name+"-second"),
					testAccCheckHbrNasBackupPlanNasMountTargetsStable("alicloud_nas_file_system.default"),
				),
			},
			{
				// Last protection removed: the mount point is detached, which
				// is also proven by the file system destroy in CheckDestroy.
				Config: testAccHbrNasBackupPlanMountPointConfig(name, false, false, false),
				Check: resource.ComposeTestCheckFunc(
					testAccWaitHbrNasBackupPlanNasMountTargets("alicloud_nas_file_system.default", false),
				),
			},
		},
	})
}

// TestAccAliCloudHbrNasBackupPlan_deleteWhenFileSystemGone covers a file system
// deleted out of band: the destroy probe cannot find it and the destroy stays
// idempotently successful.
func TestAccAliCloudHbrNasBackupPlan_deleteWhenFileSystemGone(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_nas_backup_plan.first"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRNasBackupPlanMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrNasBackupPlan")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrnasgone%d", acctest.DefaultRegionToTest, rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			rac.CheckResourceDestroy(),
			testAccCheckHbrNasBackupPlanNasFileSystemDestroyed("alicloud_nas_file_system.default"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccHbrNasBackupPlanMountPointConfig(name, true, false, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_type":          "COMPLETE",
						"file_system_id":       acctest.CHECKSET,
						"nas_backup_plan_name": name + "-first",
						"retention":            "1",
						"path.#":               "1",
					}),
					testAccWaitHbrNasBackupPlanNasMountTargets("alicloud_nas_file_system.default", true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Delete the mount point and the file system outside of
				// Terraform while the plan is still tracked in the state.
				Config:             testAccHbrNasBackupPlanMountPointConfig(name, true, false, false),
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					testAccHbrNasBackupPlanDeleteFileSystemOutband("alicloud_nas_file_system.default"),
				),
			},
			{
				Config: testAccHbrNasBackupPlanEmptyConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckHbrNasBackupPlanNasFileSystemDestroyed("alicloud_nas_file_system.default"),
				),
			},
		},
	})
}

// TestAccAliCloudHbrNasBackupPlan_deleteRetryAfterPlanGone covers the F-02
// re-entrant destroy: a previous failed destroy has already deleted the
// backup plan but the shared mount point is still present. The retried
// destroy must continue the mount point cleanup and detach it before the NAS
// file system is destroyed.
func TestAccAliCloudHbrNasBackupPlan_deleteRetryAfterPlanGone(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_hbr_nas_backup_plan.first"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudHBRNasBackupPlanMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return hbr.NewHbrService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeHbrNasBackupPlan")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%shbrnasretry%d", acctest.DefaultRegionToTest, rand)
	var planId, vaultId, fileSystemId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.HbrSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			rac.CheckResourceDestroy(),
			testAccCheckHbrNasBackupPlanNasFileSystemDestroyed("alicloud_nas_file_system.default"),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccHbrNasBackupPlanMountPointConfig(name, true, false, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backup_type":          "COMPLETE",
						"file_system_id":       acctest.CHECKSET,
						"nas_backup_plan_name": name + "-first",
						"retention":            "1",
						"path.#":               "1",
					}),
					testAccWaitHbrNasBackupPlanNasMountTargets("alicloud_nas_file_system.default", true),
					testAccCaptureHbrNasBackupPlanIdentity(resourceId, &planId, &vaultId, &fileSystemId),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Simulate the state left by a failed destroy: the plan is
				// already gone but the shared mount point is still present.
				// The retried destroy must clean it up instead of skipping.
				PreConfig: func() {
					if err := testAccHbrNasBackupPlanDeletePlanOutband(planId, vaultId); err != nil {
						t.Fatalf("delete backup plan out of band failed: %s", err)
					}
					count, err := testAccHbrNasBackupPlanNasMountTargetCount(fileSystemId)
					if err != nil {
						t.Fatalf("read NAS mount targets after out-of-band plan delete failed: %s", err)
					}
					if count == 0 {
						t.Fatalf("NAS file system %s lost its shared mount point before the retried destroy", fileSystemId)
					}
				},
				Config: testAccHbrNasBackupPlanEmptyConfig(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckHbrNasBackupPlanNasFileSystemDestroyed("alicloud_nas_file_system.default"),
				),
			},
		},
	})
}

func testAccCaptureHbrNasBackupPlanIdentity(resourceName string, planId, vaultId, fileSystemId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s is not tracked in state", resourceName)
		}
		*planId = rs.Primary.ID
		*vaultId = rs.Primary.Attributes["vault_id"]
		*fileSystemId = rs.Primary.Attributes["file_system_id"]
		return nil
	}
}

func testAccHbrNasBackupPlanDeletePlanOutband(planId, vaultId string) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	request := map[string]interface{}{
		"PlanId":     planId,
		"SourceType": "NAS",
	}
	if vaultId != "" {
		request["VaultId"] = vaultId
	}
	if _, err := client.RpcPost("hbr", "2017-09-08", "DeleteBackupPlan", nil, request, false); err != nil &&
		!errs.NotFoundError(err) &&
		!errs.IsExpectedErrors(err, []string{"InvalidPlanId.NotFound"}) {
		return fmt.Errorf("delete backup plan %s out of band: %w", planId, err)
	}
	deadline := time.Now().Add(3 * time.Minute)
	for {
		_, err := hbr.NewHbrService(client).DescribeHbrNasBackupPlan(planId)
		if err != nil && errs.NotFoundError(err) {
			return nil
		}
		if time.Now().After(deadline) {
			if err != nil {
				return fmt.Errorf("waiting for backup plan %s to disappear: %w", planId, err)
			}
			return fmt.Errorf("backup plan %s still exists after out-of-band delete", planId)
		}
		time.Sleep(5 * time.Second)
	}
}

func testAccHbrNasBackupPlanEmptyConfig(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
`, name)
}

// testAccHbrNasBackupPlanMountPointConfig builds the shared NAS file system
// fixture. withBinding adds an HBR policy binding that protects the same file
// system through the policy API, the equivalent of the F-05 reproduction.
func testAccHbrNasBackupPlanMountPointConfig(name string, withFirst, withSecond, withBinding bool) string {
	blocks := ""
	if withBinding {
		blocks += fmt.Sprintf(`
resource "alicloud_hbr_policy" "default" {
  policy_name = "%s-binding"
  rules {
    rule_type             = "BACKUP"
    backup_type           = "COMPLETE"
    schedule              = "I|1893456000|P1D"
    retention             = "7"
    archive_days          = "0"
    keep_latest_snapshots = 1
    vault_id              = alicloud_hbr_vault.default.id
  }
}

resource "alicloud_hbr_policy_binding" "default" {
  source_type    = "NAS"
  policy_id      = alicloud_hbr_policy.default.id
  data_source_id = alicloud_nas_file_system.default.id
}
`, name)
	}
	if withFirst {
		dependsOn := ""
		if withBinding {
			// HBR rejects concurrent mount point creation, so serialize the
			// plan behind the binding.
			dependsOn = "\n  depends_on           = [alicloud_hbr_policy_binding.default]"
		}
		blocks += fmt.Sprintf(`
resource "alicloud_hbr_nas_backup_plan" "first" {
  backup_type          = "COMPLETE"
  vault_id             = alicloud_hbr_vault.default.id
  file_system_id       = alicloud_nas_file_system.default.id
  schedule             = "I|1602673264|PT2H"
  nas_backup_plan_name = "%s-first"
  retention            = "1"
  path                 = ["/"]%s
}
`, name, dependsOn)
	}
	if withSecond {
		dependsOn := ""
		if withFirst {
			dependsOn = "\n  depends_on           = [alicloud_hbr_nas_backup_plan.first]"
		}
		blocks += fmt.Sprintf(`
resource "alicloud_hbr_nas_backup_plan" "second" {
  backup_type          = "COMPLETE"
  vault_id             = alicloud_hbr_vault.default.id
  file_system_id       = alicloud_nas_file_system.default.id
  schedule             = "I|1602673264|P1D"
  nas_backup_plan_name = "%s-second"
  retention            = "1"
  path                 = ["/"]%s
}
`, name, dependsOn)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_hbr_vault" "default" {
  vault_type = "STANDARD"
  vault_name = var.name
}

data "alicloud_nas_zones" "default" {
  file_system_type = "standard"
}

resource "alicloud_nas_file_system" "default" {
  protocol_type    = "NFS"
  storage_type     = "Capacity"
  file_system_type = "standard"
  zone_id          = data.alicloud_nas_zones.default.zones.0.zone_id
}
%s`, name, blocks)
}

func testAccWaitHbrNasBackupPlanNasMountTargets(resourceName string, wantTargets bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s is not tracked in state", resourceName)
		}
		deadline := time.Now().Add(3 * time.Minute)
		lastCount := 0
		for {
			count, err := testAccHbrNasBackupPlanNasMountTargetCount(rs.Primary.ID)
			if err != nil {
				return err
			}
			lastCount = count
			if wantTargets == (count > 0) {
				return nil
			}
			if time.Now().After(deadline) {
				break
			}
			time.Sleep(5 * time.Second)
		}
		if wantTargets {
			return fmt.Errorf("NAS file system %s has no mount target", rs.Primary.ID)
		}
		return fmt.Errorf("NAS file system %s still has %d mount target(s)", rs.Primary.ID, lastCount)
	}
}

// testAccCheckHbrNasBackupPlanNasMountTargetsStable verifies that the mount
// point stays present for a full observation window. DetachNasFileSystem removes
// the mount point asynchronously, so a single successful sample could pass even
// if the destroy had already removed it; the window makes the "keep the shared
// mount point" assertion discriminate the fixed behavior from the old one.
func testAccCheckHbrNasBackupPlanNasMountTargetsStable(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s is not tracked in state", resourceName)
		}
		deadline := time.Now().Add(90 * time.Second)
		for {
			count, err := testAccHbrNasBackupPlanNasMountTargetCount(rs.Primary.ID)
			if err != nil {
				return err
			}
			if count == 0 {
				return fmt.Errorf("NAS file system %s lost its mount point while another HBR protection still exists", rs.Primary.ID)
			}
			if time.Now().After(deadline) {
				return nil
			}
			time.Sleep(5 * time.Second)
		}
	}
}

func testAccHbrNasBackupPlanNasMountTargetCount(fileSystemId string) (int, error) {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	request := map[string]interface{}{
		"FileSystemId": fileSystemId,
	}
	response, err := client.RpcPost("NAS", "2017-06-26", "DescribeFileSystems", nil, request, false)
	if err != nil {
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidFileSystem.NotFound"}) {
			return 0, nil
		}
		return 0, err
	}
	fileSystems, _ := response["FileSystems"].(map[string]interface{})
	items, _ := fileSystems["FileSystem"].([]interface{})
	for _, item := range items {
		m, _ := item.(map[string]interface{})
		if m == nil || fmt.Sprint(m["FileSystemId"]) != fileSystemId {
			continue
		}
		targets, _ := m["MountTargets"].(map[string]interface{})
		list, _ := targets["MountTarget"].([]interface{})
		return len(list), nil
	}
	return 0, nil
}

func testAccHbrNasBackupPlanNasMountTargetDomains(fileSystemId string) ([]string, error) {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	request := map[string]interface{}{
		"FileSystemId": fileSystemId,
	}
	response, err := client.RpcPost("NAS", "2017-06-26", "DescribeFileSystems", nil, request, false)
	if err != nil {
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidFileSystem.NotFound"}) {
			return nil, nil
		}
		return nil, err
	}
	fileSystems, _ := response["FileSystems"].(map[string]interface{})
	items, _ := fileSystems["FileSystem"].([]interface{})
	domains := make([]string, 0)
	for _, item := range items {
		m, _ := item.(map[string]interface{})
		if m == nil || fmt.Sprint(m["FileSystemId"]) != fileSystemId {
			continue
		}
		targets, _ := m["MountTargets"].(map[string]interface{})
		list, _ := targets["MountTarget"].([]interface{})
		for _, target := range list {
			tm, _ := target.(map[string]interface{})
			if tm != nil {
				domains = append(domains, fmt.Sprint(tm["MountTargetDomain"]))
			}
		}
	}
	return domains, nil
}

// testAccHbrNasBackupPlanRemoveNasMountTargets removes the mount targets left
// on the file system. The policy binding cleanup belongs to the binding change,
// so this test removes the leftover mount point out of band before the file
// system is destroyed.
func testAccHbrNasBackupPlanRemoveNasMountTargets(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s is not tracked in state", resourceName)
		}
		return testAccHbrNasBackupPlanRemoveNasMountTargetsByID(rs.Primary.ID)
	}
}

func testAccHbrNasBackupPlanRemoveNasMountTargetsByID(fileSystemId string) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	deadline := time.Now().Add(5 * time.Minute)
	for {
		domains, err := testAccHbrNasBackupPlanNasMountTargetDomains(fileSystemId)
		if err != nil {
			return err
		}
		if len(domains) == 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("NAS file system %s still has mount target(s) %v", fileSystemId, domains)
		}
		for _, domain := range domains {
			request := map[string]interface{}{
				"FileSystemId":      fileSystemId,
				"MountTargetDomain": domain,
			}
			if _, err := client.RpcPost("NAS", "2017-06-26", "DeleteMountTarget", nil, request, false); err != nil &&
				!errs.NotFoundError(err) &&
				// The mount point rejects deletion while it is still creating
				// or hibernating; the next round retries after the wait.
				!errs.IsExpectedErrors(err, []string{"VolumeStatusForbidOperation"}) {
				return fmt.Errorf("delete mount target %s: %w", domain, err)
			}
		}
		time.Sleep(10 * time.Second)
	}
}

// testAccHbrNasBackupPlanDeleteFileSystemOutband removes the mount point and
// the file system outside of Terraform to simulate a remote deletion that
// happens after the plan was applied.
func testAccHbrNasBackupPlanDeleteFileSystemOutband(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s is not tracked in state", resourceName)
		}
		fileSystemId := rs.Primary.ID
		if err := testAccHbrNasBackupPlanRemoveNasMountTargetsByID(fileSystemId); err != nil {
			return err
		}
		client := acctest.Provider.Meta().(*tfclient.AliyunClient)
		request := map[string]interface{}{
			"FileSystemId": fileSystemId,
		}
		deadline := time.Now().Add(3 * time.Minute)
		for {
			_, err := client.RpcPost("NAS", "2017-06-26", "DeleteFileSystem", nil, request, false)
			if err == nil || errs.NotFoundError(err) {
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("delete file system %s: %w", fileSystemId, err)
			}
			time.Sleep(5 * time.Second)
		}
		deadline = time.Now().Add(3 * time.Minute)
		for {
			exists, err := testAccHbrNasBackupPlanNasFileSystemExistsInCloud(fileSystemId)
			if err != nil {
				return err
			}
			if !exists {
				return nil
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("NAS file system %s still exists", fileSystemId)
			}
			time.Sleep(5 * time.Second)
		}
	}
}

func testAccCheckHbrNasBackupPlanNasFileSystemExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s is not tracked in state", resourceName)
		}
		exists, err := testAccHbrNasBackupPlanNasFileSystemExistsInCloud(rs.Primary.ID)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("NAS file system %s does not exist", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckHbrNasBackupPlanNasFileSystemDestroyed(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return nil
		}
		exists, err := testAccHbrNasBackupPlanNasFileSystemExistsInCloud(rs.Primary.ID)
		if err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("NAS file system %s still exists, the Cloud Backup mount point was not cleaned up", rs.Primary.ID)
		}
		return nil
	}
}

func testAccHbrNasBackupPlanNasFileSystemExistsInCloud(fileSystemId string) (bool, error) {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	request := map[string]interface{}{
		"FileSystemId": fileSystemId,
	}
	response, err := client.RpcPost("NAS", "2017-06-26", "DescribeFileSystems", nil, request, false)
	if err != nil {
		if errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"InvalidFileSystem.NotFound"}) {
			return false, nil
		}
		return false, err
	}
	fileSystems, _ := response["FileSystems"].(map[string]interface{})
	items, _ := fileSystems["FileSystem"].([]interface{})
	for _, item := range items {
		m, _ := item.(map[string]interface{})
		if m != nil && fmt.Sprint(m["FileSystemId"]) == fileSystemId {
			return true, nil
		}
	}
	return false, nil
}
