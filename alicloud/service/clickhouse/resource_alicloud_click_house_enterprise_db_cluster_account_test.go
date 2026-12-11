package clickhouse_test

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/clickhouse"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass dml_auth_setting.allow_databases -- pre-existing stock attribute outside this change (this PR only adjusts DeleteAccount error handling); authorization names are semantically an unordered set, and the standard acceptance fixture (case 10563) authorizes at most one database, so convergent reorder coverage is deferred as stock debt.
// collection-order: bypass dml_auth_setting.allow_dictionaries -- pre-existing stock attribute outside this change (this PR only adjusts DeleteAccount error handling); authorization names are semantically an unordered set, and the standard acceptance fixture (case 10563) authorizes at most one dictionary, so convergent reorder coverage is deferred as stock debt.

// Test ClickHouse EnterpriseDBClusterAccount. >>> Resource test cases, automatically generated.
// Case CK企业版账号3-线上 10563
func TestAccAliCloudClickHouseEnterpriseDBClusterAccount_basic10563(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_click_house_enterprise_db_cluster_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudClickHouseEnterpriseDBClusterAccountMap10563)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeClickHouseEnterpriseDBClusterAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccclickhouse%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudClickHouseEnterpriseDBClusterAccountBasicDependence10563)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"account":        "abc",
					"description":    "test_desc",
					"db_instance_id": "${alicloud_click_house_enterprise_db_cluster.defaultWrovOd.id}",
					"account_type":   "NormalAccount",
					"password":       "abc123456!",
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority": "0",
							"ddl_authority": "true",
							"allow_dictionaries": []string{
								"*"},
							"allow_databases": []string{
								"*"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account":        "abc",
						"description":    "test_desc",
						"db_instance_id": acctest.CHECKSET,
						"account_type":   "NormalAccount",
						"password":       "abc123456!",
					}),
				),
			},
			{
				// ForceNew account rename: the old NormalAccount must be
				// deleted on its own (DeleteAccount succeeds), which keeps
				// the standalone deletion path of a non-SuperAccount covered.
				Config: testAccConfig(map[string]interface{}{
					"account": "abc2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account": "abc2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "test_desc_new",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test_desc_new",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "abc1234567!",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "abc1234567!",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority": "1",
							"ddl_authority": "true",
							"allow_dictionaries": []string{
								"*"},
							"allow_databases": []string{
								"*"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority": "1",
							"ddl_authority": "false",
							"allow_dictionaries": []string{
								"*"},
							"allow_databases": []string{
								"*"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority": "1",
							"ddl_authority": "false",
							"allow_databases": []string{
								"default"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority": "1",
							"ddl_authority": "false",
							"allow_dictionaries": []string{
								"system.test"},
							"allow_databases": []string{
								"default"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// deletion_policy is seeded with its schema default by the
				// importer and by Read, so the imported state carries the same
				// DELETE as the applied state and stays verified. Only the
				// password, which the API never returns, is ignored.
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

// TestAccAliCloudClickHouseEnterpriseDBClusterAccount_superAccountLifecycle
// covers the standalone delete contract of the governance case after the PD
// ruling (Aone 89713150): the cloud side rejects deleting a SuperAccount on
// its own (403 IncorrectAccountType) and only collects it together with its
// cluster, so a delete while the cluster is retained must fail explicitly
// and keep the resource in the state. Step 1 creates the cluster and its
// SuperAccount. Step 2 removes only the account from the configuration
// while the cluster is retained: the apply must fail, which is the
// standalone delete contract. Step 3 re-adds the account to the
// configuration: the account is still in the state and still exists on the
// cloud side, so the apply converges on the existing account instead of
// failing a same-name create with InvalidAccountName.Duplicate. Step 4
// removes the cluster from the configuration as well, the whole-stack
// destroy form: the account is destroyed before the cluster (reverse
// creation order, the cluster necessarily still exists) and the rejected
// account delete fails the apply, so the single-run whole-stack destroy is
// not supported and the cluster stays retained. Step 5 releases the
// cluster out of band (the provider's cluster delete is not reachable
// anymore because the destroy already failed) and applies the same
// network-only configuration: the refresh finds the account and the
// cluster gone on the cloud side and removes both from the state, so the
// apply finishes with exit 0 and no destroy left to run.
func TestAccAliCloudClickHouseEnterpriseDBClusterAccount_superAccountLifecycle(t *testing.T) {
	var v map[string]interface{}
	var superAccountClusterId string
	resourceId := "alicloud_click_house_enterprise_db_cluster_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudClickHouseEnterpriseDBClusterAccountMap10563)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeClickHouseEnterpriseDBClusterAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccclickhouse%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudClickHouseEnterpriseDBClusterAccountBasicDependence10563)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"account":        "super",
					"db_instance_id": "${alicloud_click_house_enterprise_db_cluster.defaultWrovOd.id}",
					"account_type":   "SuperAccount",
					"password":       "abc123456!",
					// The cloud side grants a SuperAccount full privileges by
					// default and the account read returns them, so the fixture
					// configures the same authorization to keep the post-apply
					// plan empty; the values are exactly what the read of a
					// freshly created SuperAccount returns.
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority":      "0",
							"ddl_authority":      "true",
							"allow_databases":    []string{"*"},
							"allow_dictionaries": []string{"*"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account":        "super",
						"db_instance_id": acctest.CHECKSET,
						"account_type":   "SuperAccount",
						"password":       "abc123456!",
					}),
					func(state *terraform.State) error {
						superAccountClusterId = state.RootModule().Resources[resourceId].Primary.Attributes["db_instance_id"]
						if superAccountClusterId == "" {
							return fmt.Errorf("SuperAccount has no db_instance_id")
						}
						return nil
					},
				),
			},
			{
				// Standalone delete, cluster retained: the configuration
				// keeps the network and the cluster, so the apply only
				// destroys the account. The cloud side rejects deleting a
				// SuperAccount on its own, so the apply must fail with the
				// explicit rejection; the account stays in the state and on
				// the cloud side, which step 3 verifies by converging on the
				// existing account.
				Config:      AlicloudClickHouseEnterpriseDBClusterAccountBasicDependence10563(name),
				ExpectError: regexp.MustCompile(`cannot be deleted on its own`),
			},
			{
				// Re-add the account: the state still holds it and the cloud
				// side still has it, so the apply converges on the existing
				// account instead of failing a same-name create with
				// InvalidAccountName.Duplicate.
				Config: testAccConfig(map[string]interface{}{
					"account":        "super",
					"db_instance_id": "${alicloud_click_house_enterprise_db_cluster.defaultWrovOd.id}",
					"account_type":   "SuperAccount",
					"password":       "abc123456!",
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority":      "0",
							"ddl_authority":      "true",
							"allow_databases":    []string{"*"},
							"allow_dictionaries": []string{"*"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account":        "super",
						"db_instance_id": acctest.CHECKSET,
						"account_type":   "SuperAccount",
						"password":       "abc123456!",
					}),
					func(state *terraform.State) error {
						dbInstanceId := state.RootModule().Resources[resourceId].Primary.Attributes["db_instance_id"]
						if dbInstanceId != superAccountClusterId {
							return fmt.Errorf("expected the SuperAccount to still belong to cluster %s after the failed standalone delete, got %q", superAccountClusterId, dbInstanceId)
						}
						return nil
					},
				),
			},
			{
				// Whole-stack destroy form: this configuration keeps only the
				// network dependencies, so the apply destroys the SuperAccount
				// first (reverse creation order, the cluster necessarily still
				// exists) and the cluster right after. The rejected account
				// delete fails the apply before the cluster delete runs: the
				// single-run whole-stack destroy is not supported, the
				// cluster stays retained and both resources stay in the state
				// and on the cloud side.
				Config:      AlicloudClickHouseEnterpriseDBClusterAccountNetworkDependence10563(name),
				ExpectError: regexp.MustCompile(`cannot be deleted on its own`),
			},
			{
				// Release the cluster out of band and refresh: the cloud side
				// collected the account together with the released cluster,
				// so the refresh removes the account and the cluster from the
				// state and the apply finishes with no destroy left to run.
				Config: AlicloudClickHouseEnterpriseDBClusterAccountNetworkDependence10563(name),
				PreConfig: func() {
					if err := releaseClickHouseEnterpriseCluster(superAccountClusterId); err != nil {
						t.Fatalf("releasing the cluster %s out of band failed: %v", superAccountClusterId, err)
					}
				},
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						if rs, ok := s.RootModule().Resources[resourceId]; ok && rs.Primary.ID != "" {
							return fmt.Errorf("expected the SuperAccount to be removed from the state by the refresh after the cluster release, got id %q", rs.Primary.ID)
						}
						if rs, ok := s.RootModule().Resources["alicloud_click_house_enterprise_db_cluster.defaultWrovOd"]; ok && rs.Primary.ID != "" {
							return fmt.Errorf("expected the cluster to be removed from the state by the refresh after its release, got id %q", rs.Primary.ID)
						}
						// The account itself is removed on the cloud side
						// together with the released cluster, so describing
						// it by its captured ID must report it as gone.
						clickHouseService := clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
						if _, err := clickHouseService.DescribeClickHouseEnterpriseDBClusterAccount(fmt.Sprintf("%s:super", superAccountClusterId)); err == nil || !errs.NotFoundError(err) {
							return fmt.Errorf("expected the SuperAccount to be collected together with the released cluster %s, got: %v", superAccountClusterId, err)
						}
						return nil
					},
				),
			},
		},
	})
}

// releaseClickHouseEnterpriseCluster releases the enterprise cluster out of
// band with the same DeleteDBInstance call the cluster resource delete
// issues, and waits for the release to finish. The lifecycle test uses it
// after the whole-stack destroy already failed on the rejected account
// delete: at that point only an out-of-band release can remove the cluster,
// and the subsequent step's refresh then removes the collected account and
// the cluster from the state through their regular not-found paths.
func releaseClickHouseEnterpriseCluster(dbInstanceId string) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	_, err := client.RpcPost("clickhouse", "2023-05-22", "DeleteDBInstance", make(map[string]interface{}), map[string]interface{}{
		"DBInstanceId": dbInstanceId,
		"RegionId":     client.RegionId,
	}, true)
	if err != nil {
		return fmt.Errorf("releasing the ClickHouse enterprise cluster %s failed: %v", dbInstanceId, err)
	}
	return waitForClickHouseEnterpriseClusterDeleted(dbInstanceId)
}

// waitForClickHouseEnterpriseClusterDeleted waits until the enterprise
// cluster is actually released on the cloud side. DeleteDBInstance returns
// as soon as the release is accepted, while the SuperAccount is only
// collected together with the released cluster once the release finished,
// so verifying the collected account has to wait for that as well.
func waitForClickHouseEnterpriseClusterDeleted(dbInstanceId string) error {
	clickHouseService := clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	deadline := time.Now().Add(30 * time.Minute)
	for {
		_, err := clickHouseService.DescribeClickHouseEnterpriseDbCluster(dbInstanceId)
		if err != nil && errs.NotFoundError(err) {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for ClickHouse enterprise cluster %s to be deleted, last error: %v", dbInstanceId, err)
		}
		time.Sleep(20 * time.Second)
	}
}

// TestAccAliCloudClickHouseEnterpriseDBClusterAccount_superAccountAbandonStandalone
// covers the ABANDON opt-in of the provider-local deletion_policy on an
// existing SuperAccount (Aone 89713150, MR review comment 265323673). Step 1
// creates the cluster and its SuperAccount with the deletion_policy unset,
// so the state stores the default DELETE. Step 2 applies
// deletion_policy = "ABANDON": the policy is provider-local, so the account
// is updated in place without any account mutation API. Step 3 removes only
// the account resource from the configuration while the cluster is
// retained: the prior state holds the explicit ABANDON, so Delete returns
// success before calling DeleteAccount, the apply succeeds, the state drops
// the account and a cloud read still finds it, live and untracked. Step 4 is
// the whole-stack destroy form on the remaining cluster: the account is not
// tracked anymore, the cluster is released and the cloud side collects the
// still-live SuperAccount together with it.
func TestAccAliCloudClickHouseEnterpriseDBClusterAccount_superAccountAbandonStandalone(t *testing.T) {
	var v map[string]interface{}
	var abandonStandaloneClusterId string
	resourceId := "alicloud_click_house_enterprise_db_cluster_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudClickHouseEnterpriseDBClusterAccountMap10563)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeClickHouseEnterpriseDBClusterAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccclickhouse%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudClickHouseEnterpriseDBClusterAccountBasicDependence10563)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The deletion_policy is unset, so the state must store the
				// default DELETE, which is also what a legacy state without
				// the field is treated as.
				Config: testAccConfig(map[string]interface{}{
					"account":        "super",
					"db_instance_id": "${alicloud_click_house_enterprise_db_cluster.defaultWrovOd.id}",
					"account_type":   "SuperAccount",
					"password":       "abc123456!",
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority":      "0",
							"ddl_authority":      "true",
							"allow_databases":    []string{"*"},
							"allow_dictionaries": []string{"*"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account":         "super",
						"db_instance_id":  acctest.CHECKSET,
						"account_type":    "SuperAccount",
						"password":        "abc123456!",
						"deletion_policy": "DELETE",
					}),
					func(state *terraform.State) error {
						abandonStandaloneClusterId = state.RootModule().Resources[resourceId].Primary.Attributes["db_instance_id"]
						if abandonStandaloneClusterId == "" {
							return fmt.Errorf("SuperAccount has no db_instance_id")
						}
						return nil
					},
				),
			},
			{
				// Apply ABANDON to the existing account: the change is
				// provider-local, so the state is updated in place without
				// any account mutation API, and the account stays on the
				// same cluster.
				Config: testAccConfig(map[string]interface{}{
					"account":         "super",
					"db_instance_id":  "${alicloud_click_house_enterprise_db_cluster.defaultWrovOd.id}",
					"account_type":    "SuperAccount",
					"password":        "abc123456!",
					"deletion_policy": "ABANDON",
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority":      "0",
							"ddl_authority":      "true",
							"allow_databases":    []string{"*"},
							"allow_dictionaries": []string{"*"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deletion_policy": "ABANDON",
					}),
					func(state *terraform.State) error {
						dbInstanceId := state.RootModule().Resources[resourceId].Primary.Attributes["db_instance_id"]
						if dbInstanceId != abandonStandaloneClusterId {
							return fmt.Errorf("expected the SuperAccount to stay on cluster %s after applying ABANDON, got %q", abandonStandaloneClusterId, dbInstanceId)
						}
						return nil
					},
				),
			},
			{
				// Remove only the account resource while the cluster is
				// retained: the prior state holds the explicit ABANDON, so
				// Delete skips DeleteAccount and returns success, the state
				// drops the account, and a cloud read still finds it.
				Config: AlicloudClickHouseEnterpriseDBClusterAccountBasicDependence10563(name),
				Check: resource.ComposeTestCheckFunc(
					func(state *terraform.State) error {
						if rs, ok := state.RootModule().Resources[resourceId]; ok && rs.Primary.ID != "" {
							return fmt.Errorf("expected the abandoned SuperAccount to be dropped from the state, got id %q", rs.Primary.ID)
						}
						// The account is untracked but still live on the
						// cloud side: describing it by its captured ID must
						// still find it while the cluster is retained.
						clickHouseService := clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
						if _, err := clickHouseService.DescribeClickHouseEnterpriseDBClusterAccount(fmt.Sprintf("%s:super", abandonStandaloneClusterId)); err != nil {
							return fmt.Errorf("expected the abandoned SuperAccount to still exist on the cloud side while its cluster %s is retained, got: %v", abandonStandaloneClusterId, err)
						}
						return nil
					},
				),
			},
			{
				// Whole-stack destroy form on the remaining cluster: the
				// account is not tracked anymore, so the apply only releases
				// the cluster, and the cloud side collects the still-live
				// SuperAccount together with the released cluster.
				Config: AlicloudClickHouseEnterpriseDBClusterAccountNetworkDependence10563(name),
				Check: resource.ComposeTestCheckFunc(
					func(state *terraform.State) error {
						if err := waitForClickHouseEnterpriseClusterDeleted(abandonStandaloneClusterId); err != nil {
							return fmt.Errorf("waiting for the cluster %s to be released failed: %v", abandonStandaloneClusterId, err)
						}
						if rs, ok := state.RootModule().Resources["alicloud_click_house_enterprise_db_cluster.defaultWrovOd"]; ok && rs.Primary.ID != "" {
							return fmt.Errorf("expected the cluster to be removed from the state by the whole-stack destroy, got id %q", rs.Primary.ID)
						}
						// The abandoned account was collected together with
						// the released cluster, so describing it by its
						// captured ID must report it as gone.
						clickHouseService := clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
						if _, err := clickHouseService.DescribeClickHouseEnterpriseDBClusterAccount(fmt.Sprintf("%s:super", abandonStandaloneClusterId)); err == nil || !errs.NotFoundError(err) {
							return fmt.Errorf("expected the abandoned SuperAccount to be collected together with the released cluster %s, got: %v", abandonStandaloneClusterId, err)
						}
						return nil
					},
				),
			},
		},
	})
}

// TestAccAliCloudClickHouseEnterpriseDBClusterAccount_superAccountAbandonWholeStackDestroy
// covers the single-run whole-stack destroy with the ABANDON opt-in (Aone
// 89713150, MR review comment 265323673). Step 1 creates the cluster and its
// SuperAccount with deletion_policy = "ABANDON" declared at creation. Step 2
// applies the network-only configuration, the whole-stack destroy form: the
// account is destroyed before the cluster (reverse creation order, the
// cluster necessarily still exists) and its prior state holds the explicit
// ABANDON, so Delete returns success before calling DeleteAccount and the
// destroy continues with the cluster release instead of failing on the
// rejected account delete (compare superAccountLifecycle step 4, which fails
// the same form under the default policy). The check waits for the actual
// release and verifies the cluster is released on the cloud side and the
// SuperAccount was collected together with it.
func TestAccAliCloudClickHouseEnterpriseDBClusterAccount_superAccountAbandonWholeStackDestroy(t *testing.T) {
	var v map[string]interface{}
	var abandonDestroyClusterId string
	resourceId := "alicloud_click_house_enterprise_db_cluster_account.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudClickHouseEnterpriseDBClusterAccountMap10563)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeClickHouseEnterpriseDBClusterAccount")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccclickhouse%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudClickHouseEnterpriseDBClusterAccountBasicDependence10563)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-beijing"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"account":         "super",
					"db_instance_id":  "${alicloud_click_house_enterprise_db_cluster.defaultWrovOd.id}",
					"account_type":    "SuperAccount",
					"password":        "abc123456!",
					"deletion_policy": "ABANDON",
					"dml_auth_setting": []map[string]interface{}{
						{
							"dml_authority":      "0",
							"ddl_authority":      "true",
							"allow_databases":    []string{"*"},
							"allow_dictionaries": []string{"*"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"account":         "super",
						"db_instance_id":  acctest.CHECKSET,
						"account_type":    "SuperAccount",
						"password":        "abc123456!",
						"deletion_policy": "ABANDON",
					}),
					func(state *terraform.State) error {
						abandonDestroyClusterId = state.RootModule().Resources[resourceId].Primary.Attributes["db_instance_id"]
						if abandonDestroyClusterId == "" {
							return fmt.Errorf("SuperAccount has no db_instance_id")
						}
						return nil
					},
				),
			},
			{
				// Whole-stack destroy form, no ExpectError: unlike the
				// default policy, the ABANDON account delete returns success
				// before DeleteAccount, so the single-run destroy continues
				// with the cluster release.
				Config: AlicloudClickHouseEnterpriseDBClusterAccountNetworkDependence10563(name),
				Check: resource.ComposeTestCheckFunc(
					func(state *terraform.State) error {
						if err := waitForClickHouseEnterpriseClusterDeleted(abandonDestroyClusterId); err != nil {
							return fmt.Errorf("waiting for the cluster %s to be released failed: %v", abandonDestroyClusterId, err)
						}
						if rs, ok := state.RootModule().Resources[resourceId]; ok && rs.Primary.ID != "" {
							return fmt.Errorf("expected the abandoned SuperAccount to be removed from the state by the whole-stack destroy, got id %q", rs.Primary.ID)
						}
						if rs, ok := state.RootModule().Resources["alicloud_click_house_enterprise_db_cluster.defaultWrovOd"]; ok && rs.Primary.ID != "" {
							return fmt.Errorf("expected the cluster to be removed from the state by the whole-stack destroy, got id %q", rs.Primary.ID)
						}
						// The abandoned account was collected together with
						// the released cluster, so describing it by its
						// captured ID must report it as gone.
						clickHouseService := clickhouse.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
						if _, err := clickHouseService.DescribeClickHouseEnterpriseDBClusterAccount(fmt.Sprintf("%s:super", abandonDestroyClusterId)); err == nil || !errs.NotFoundError(err) {
							return fmt.Errorf("expected the abandoned SuperAccount to be collected together with the released cluster %s, got: %v", abandonDestroyClusterId, err)
						}
						return nil
					},
				),
			},
		},
	})
}

var AlicloudClickHouseEnterpriseDBClusterAccountMap10563 = map[string]string{}

func AlicloudClickHouseEnterpriseDBClusterAccountBasicDependence10563(name string) string {
	return AlicloudClickHouseEnterpriseDBClusterAccountNetworkDependence10563(name) + fmt.Sprintf(`
resource "alicloud_click_house_enterprise_db_cluster" "defaultWrovOd" {
  zone_id    = var.zone_id_i
  vpc_id     = alicloud_vpc.defaultktKLuM.id
  scale_min  = "8"
  scale_max  = "16"
  vswitch_id = alicloud_vswitch.defaultTQWN3k.id

  multi_zones {
    zone_id     = var.zone_id_i
    vswitch_ids = [alicloud_vswitch.defaultTQWN3k.id]
  }
  multi_zones {
    zone_id     = var.zone_id_l
    vswitch_ids = [alicloud_vswitch.defaultylyLu8.id]
  }
  multi_zones {
    zone_id     = var.zone_id_k
    vswitch_ids = [alicloud_vswitch.defaultRNbPh8.id]
  }
}
`)
}

// AlicloudClickHouseEnterpriseDBClusterAccountNetworkDependence10563 keeps
// only the network dependencies of the acceptance fixture. Applying it after
// the cluster and its SuperAccount were created is the whole-stack destroy
// form: the account is destroyed before the cluster (reverse creation
// order), and the rejected account delete of a SuperAccount fails the apply
// before the cluster delete runs. Applying it again after the cluster was
// released out of band converges: the refresh removes the collected account
// and the cluster from the state, and the network itself is only cleaned up
// by the final destroy after the cluster release finished, because a vswitch
// is still occupied while the cluster it hosts is being released.
func AlicloudClickHouseEnterpriseDBClusterAccountNetworkDependence10563(name string) string {
	// The cluster fixture follows the stock multi-zone enterprise cluster
	// acceptance shape (cn-beijing i/l/k with scale 8/16): the single-zone
	// cn-hangzhou-j shape previously used here is currently rejected by the
	// commodity layer with COMMODITY.INVALID_COMPONENT (2026-12-03, e.g.
	// request id 01A239AB-BA72-5099-A777-FE63219A01D1), while the multi-zone
	// shape was verified purchasable with the same test account.
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "region_id" {
  default = "cn-beijing"
}

variable "vsw_ip_range_i" {
  default = "172.16.1.0/24"
}

variable "vsw_ip_range_l" {
  default = "172.16.2.0/24"
}

variable "vsw_ip_range_k" {
  default = "172.16.3.0/24"
}

variable "vpc_ip_range" {
  default = "172.16.0.0/12"
}

variable "zone_id_i" {
  default = "cn-beijing-i"
}

variable "zone_id_l" {
  default = "cn-beijing-l"
}

variable "zone_id_k" {
  default = "cn-beijing-k"
}

resource "alicloud_vpc" "defaultktKLuM" {
  cidr_block = var.vpc_ip_range
}

resource "alicloud_vswitch" "defaultTQWN3k" {
  vpc_id     = alicloud_vpc.defaultktKLuM.id
  zone_id    = var.zone_id_i
  cidr_block = var.vsw_ip_range_i
}

resource "alicloud_vswitch" "defaultylyLu8" {
  vpc_id     = alicloud_vpc.defaultktKLuM.id
  zone_id    = var.zone_id_l
  cidr_block = var.vsw_ip_range_l
}

resource "alicloud_vswitch" "defaultRNbPh8" {
  vpc_id     = alicloud_vpc.defaultktKLuM.id
  zone_id    = var.zone_id_k
  cidr_block = var.vsw_ip_range_k
}
`, name)
}

// Test ClickHouse EnterpriseDBClusterAccount. <<< Resource test cases, automatically generated.
