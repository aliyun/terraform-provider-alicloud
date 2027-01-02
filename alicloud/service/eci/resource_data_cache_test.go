package eci_test

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	dataCacheResourceId   = "alicloud_eci_data_cache.default"
	dataCacheDataSourceId = "data.alicloud_eci_data_cache.default"
)

var dataCacheImportStateVerifyIgnore = []string{
	"timeouts",
	"security_group_id",
	"vswitch_id",
	"retention_days",
	"eip_instance_id",
	"data_source.0.options.accessToken",
}

func TestAccAliCloudEciDataCache_basic(t *testing.T) {
	suffix := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-eci-dc-%d", suffix)
	updatedName := fmt.Sprintf("tf-testacc-eci-dcu-%d", suffix)
	path := fmt.Sprintf("/eci/datacache/basic/%d", suffix)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEciDataCacheDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEciDataCacheBasic(name, "basic", path),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("bucket"), knownvalue.StringExact("default")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("size"), knownvalue.Int64Exact(20)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("URL")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.com")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("accessToken"), knownvalue.StringExact("tf-acc-dummy-token")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("tags"), knownvalue.Null()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("retention_days"), knownvalue.Null()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("resource_group_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheDataSourceId, tfjsonpath.New("ids"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(dataCacheDataSourceId, tfjsonpath.New("caches"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(dataCacheDataSourceId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheDataSourceId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(dataCacheDataSourceId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("data_source").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("URL")),
					statecheck.ExpectKnownValue(dataCacheDataSourceId, tfjsonpath.New("caches").AtSliceIndex(0).AtMapKey("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.com")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "id", dataCacheDataSourceId, "ids.0"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "id", dataCacheDataSourceId, "caches.0.id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "eip_instance_id", "alicloud_eip_address.default", "id"),
				),
			},
			{
				ResourceName: dataCacheResourceId,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[dataCacheResourceId]
					if !ok || rs.Primary.ID == "" {
						return "", fmt.Errorf("data cache id is missing from state")
					}
					return rs.Primary.ID + ":" + path, nil
				},
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheBasic(updatedName, "updated", path),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("retention_days"), knownvalue.Int64Exact(7)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"Created": knownvalue.StringExact("TF"),
						"Env":     knownvalue.StringExact("test"),
					})),
				},
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheBasic(updatedName, "cleared", path),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("retention_days"), knownvalue.Int64Exact(7)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("tags"), knownvalue.Null()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheBasic(updatedName, "trimmed", path),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("retention_days"), knownvalue.Int64Exact(7)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("size"), knownvalue.Int64Exact(20)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("URL")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.com")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("accessToken"), knownvalue.StringExact("tf-acc-dummy-token")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("tags"), knownvalue.Null()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "eip_instance_id", "alicloud_eip_address.default", "id"),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config:      testAccEciDataCacheInvalidDataSource(),
				ExpectError: regexp.MustCompile(`list must contain at least 1 elements`),
			},
			{
				Config:      testAccEciDataCacheEmptyDataSourceType(),
				ExpectError: regexp.MustCompile(`data_source.type must be a non-empty string`),
			},
			{
				Config:      testAccEciDataCacheEmptyDataSourceOptions(),
				ExpectError: regexp.MustCompile(`data_source.options must contain at least one key`),
			},
			{
				Config:      testAccEciDataCacheDuplicateDataSource(),
				ExpectError: regexp.MustCompile(`list must contain at most 1 elements`),
			},
			{
				Config:      testAccEciDataCacheTooManyTags(),
				ExpectError: regexp.MustCompile(`map must contain at most 20 elements`),
			},
			{
				Config: testAccEciDataCacheBasic(updatedName, "trimmed", path),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("path"), knownvalue.StringExact(path)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
		},
	})
}

func TestAccAliCloudEciDataCache_typeNormalization(t *testing.T) {
	suffix := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-eci-dcn-%d", suffix)
	path := fmt.Sprintf("/eci/datacache/type/%d", suffix)
	var dataCacheID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEciDataCacheDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEciDataCacheTypeNormalization(name, path, "URL", "https://www.example.com"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("URL")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.com")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value == "" {
							return fmt.Errorf("data cache id is empty")
						}
						dataCacheID = value
						return nil
					}),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheTypeNormalization(name, path, "url", "https://www.example.com"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("url")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.com")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value != dataCacheID {
							return fmt.Errorf("a case-normalized type update must retain the data cache id: got %q, want %q", value, dataCacheID)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: append(append([]string{}, dataCacheImportStateVerifyIgnore...), "data_source.0.type"),
			},
			{
				Config: testAccEciDataCacheTypeNormalization(name, path, "URL", "https://www.example.org"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("URL")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.org")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value != dataCacheID {
							return fmt.Errorf("a real data source update must retain the data cache id: got %q, want %q", value, dataCacheID)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
		},
	})
}

func TestAccAliCloudEciDataCache_zeroDefaults(t *testing.T) {
	suffix := tfacctest.RandIntRange(10000, 99999)
	path := fmt.Sprintf("/eci/datacache/zero/%d", suffix)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEciDataCacheDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testAccEciDataCacheZeroDefaults(path, "bucket"),
				ExpectError: regexp.MustCompile(`bucket must not be empty`),
			},
			{
				Config:      testAccEciDataCacheZeroDefaults(path, "size"),
				ExpectError: regexp.MustCompile(`size must be greater than 0`),
			},
		},
	})
}

func TestAccAliCloudEciDataCache_createRequired(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      testAccEciDataCacheMissingCreateArgument("data_source"),
				ExpectError: regexp.MustCompile(`data_source must be configured when creating a data cache`),
			},
			{
				Config:      testAccEciDataCacheMissingCreateArgument("security_group_id"),
				ExpectError: regexp.MustCompile(`security_group_id must be configured when creating a data cache`),
			},
			{
				Config:      testAccEciDataCacheMissingCreateArgument("vswitch_id"),
				ExpectError: regexp.MustCompile(`vswitch_id must be configured when creating a data cache`),
			},
		},
	})
}

func TestAccAliCloudEciDataCache_complete(t *testing.T) {
	suffix := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-eci-dcc-%d", suffix)
	bucket := fmt.Sprintf("tfaccbucket%d", suffix)
	updatedBucket := fmt.Sprintf("tfaccbucketu%d", suffix)
	path := fmt.Sprintf("/eci/datacache/complete/%d", suffix)
	replacedPath := fmt.Sprintf("/eci/datacache/complete2/%d", suffix)
	var initialID, replacedID, generalContainerGroupID, initialExpireDateTime string
	workingDir := t.TempDir()
	t.Cleanup(func() {
		testAccEciDataCacheCleanupOrphan(t, initialID, bucket, path)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEciDataCacheDestroy,
		WorkingDir:               workingDir,
		Steps: []resource.TestStep{
			{
				Config: testAccEciDataCacheComplete(name, false, bucket, updatedBucket, path),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("bucket"), knownvalue.StringExact(bucket)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("path"), knownvalue.StringExact(path)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("size"), knownvalue.Int64Exact(25)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("region_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("create_time"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("container_group_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("snapshot_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("retention_days"), knownvalue.Int64Exact(7)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("resource_group_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("type"), knownvalue.StringExact("URL")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.com")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("accessToken"), knownvalue.StringExact("tf-acc-dummy-token")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(testAccEciDataCacheExpectedTags(false))),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "security_group_id", "alicloud_security_group.default", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "vswitch_id", "alicloud_vswitch.default", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "eip_instance_id", "alicloud_eip_address.default", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default", "id"),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value == "" {
							return fmt.Errorf("data cache id is empty")
						}
						initialID = value
						return nil
					}),
					testAccCheckEciDataCacheRetentionEffect(dataCacheResourceId, "", &initialExpireDateTime),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStatePersist:      true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					rs, ok := state.RootModule().Resources[dataCacheResourceId]
					if !ok || rs.Primary == nil || rs.Primary.ID == "" {
						return "", fmt.Errorf("data cache %s is missing from the pre-import state", dataCacheResourceId)
					}
					initialID = rs.Primary.ID
					if err := testAccRemoveEciDataCacheFromState(workingDir); err != nil {
						return "", err
					}
					return initialID, nil
				},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					for _, state := range states {
						if state == nil || state.ID != initialID {
							continue
						}
						for _, key := range []string{"security_group_id", "vswitch_id", "eip_instance_id", "retention_days"} {
							if value := state.Attributes[key]; value != "" {
								return fmt.Errorf("fresh import unexpectedly restored %s=%q", key, value)
							}
						}
						if got := state.Attributes["path"]; got != path {
							return fmt.Errorf("fresh import path=%q, want %q", got, path)
						}
						return nil
					}
					return fmt.Errorf("fresh import state for %s was not found", initialID)
				},
			},
			{
				Config: testAccEciDataCacheComplete(name, false, bucket, updatedBucket, path),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("size"), knownvalue.Int64Exact(25)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("retention_days"), knownvalue.Int64Exact(7)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "security_group_id", "alicloud_security_group.default", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "vswitch_id", "alicloud_vswitch.default", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "eip_instance_id", "alicloud_eip_address.default", "id"),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value != initialID {
							return fmt.Errorf("reconfiguring equal write-only fields after import must retain the data cache id: got %q, want %q", value, initialID)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheComplete(name, true, bucket, updatedBucket, path),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("bucket"), knownvalue.StringExact(updatedBucket)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("path"), knownvalue.StringExact(path)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("size"), knownvalue.Int64Exact(30)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("retention_days"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.org")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("accessToken"), knownvalue.StringExact("tf-acc-dummy-token")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("tags"), knownvalue.MapExact(testAccEciDataCacheExpectedTags(true))),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "security_group_id", "alicloud_security_group.second", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "vswitch_id", "alicloud_vswitch.second", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "eip_instance_id", "alicloud_eip_address.second", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default", "id"),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value != initialID {
							return fmt.Errorf("general update must retain the data cache id: got %q, want %q", value, initialID)
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "container_group_id", func(value string) error {
						if value == "" {
							return fmt.Errorf("data cache container group id is empty")
						}
						generalContainerGroupID = value
						return nil
					}),
					testAccCheckEciDataCacheRetentionEffect(dataCacheResourceId, initialExpireDateTime, &initialExpireDateTime),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheCompleteWithToken(name, true, bucket, updatedBucket, path, "tf-acc-dummy-token-changed"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.org")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("accessToken"), knownvalue.StringExact("tf-acc-dummy-token-changed")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value != initialID {
							return fmt.Errorf("secret-only data source update must retain the data cache id: got %q, want %q", value, initialID)
						}
						return nil
					}),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "container_group_id", func(value string) error {
						if value == "" || value == generalContainerGroupID {
							return fmt.Errorf("secret-only data source update must replace the data-loading container group: got %q, previous %q", value, generalContainerGroupID)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheComplete(name, true, bucket, updatedBucket, replacedPath),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("path"), knownvalue.StringExact(replacedPath)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value == "" || value == initialID {
							return fmt.Errorf("expected a new data cache id after the path change, got %q (previous %q)", value, initialID)
						}
						replacedID = value
						return nil
					}),
					testAccCheckEciDataCacheReplacedIDDestroyed(&initialID),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheCompleteTrimmed(name, replacedPath),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("bucket"), knownvalue.StringExact(updatedBucket)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("path"), knownvalue.StringExact(replacedPath)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("size"), knownvalue.Int64Exact(35)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("retention_days"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("url"), knownvalue.StringExact("https://www.example.org")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("data_source").AtSliceIndex(0).AtMapKey("options").AtMapKey("accessToken"), knownvalue.StringExact("tf-acc-dummy-token")),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("tags"), knownvalue.Null()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "security_group_id", "alicloud_security_group.second", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "vswitch_id", "alicloud_vswitch.second", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "eip_instance_id", "alicloud_eip_address.second", "id"),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default", "id"),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value != replacedID {
							return fmt.Errorf("removing retained arguments must not replace the data cache: got %q, want %q", value, replacedID)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheCompleteResourceGroup(name, updatedBucket, replacedPath),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("path"), knownvalue.StringExact(replacedPath)),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("resource_group_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(dataCacheResourceId, tfjsonpath.New("status"), knownvalue.StringExact("Available")),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.second", "id"),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value == "" || value == replacedID {
							return fmt.Errorf("resource group replacement must create a new data cache id: got %q, previous %q", value, replacedID)
						}
						return nil
					}),
					testAccCheckEciDataCacheReplacedIDDestroyed(&replacedID),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
		},
	})
}

func TestAccAliCloudEciDataCache_privateDataSource(t *testing.T) {
	suffix := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-eci-ds-%d", suffix)
	ossBucket := fmt.Sprintf("tf-acc-eci-ds-%d", suffix)
	path := fmt.Sprintf("/eci/datacache/private/%d", suffix)
	var dataCacheID, initialLoader, invalidLoader string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEciDataCacheDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEciDataCachePrivateOSS(name, ossBucket, path, "valid-one"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						dataCacheID = value
						return nil
					}),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "container_group_id", func(value string) error {
						initialLoader = value
						return nil
					}),
					testAccCheckEciDataCachePrivateSource(t, &dataCacheID, "Available", ""),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: append(append([]string{}, dataCacheImportStateVerifyIgnore...), "data_source.0.options.akId", "data_source.0.options.akSecret", "data_source.0.options.path"),
				ImportStateCheck:        testAccEciDataCachePrivateOSSImport("one/"),
			},
			{
				Config:      testAccEciDataCachePrivateOSS(name, ossBucket, path, "invalid"),
				ExpectError: regexp.MustCompile(`(?s)UpdateFailed`),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				Check: func(s *terraform.State) error {
					object, err := testAccEciDataCacheDescribeForTest(dataCacheID)
					if err != nil {
						return err
					}
					if got := fmt.Sprint(object["Status"]); got != "UpdateFailed" {
						return fmt.Errorf("changed invalid OSS credential remote status = %q, want UpdateFailed", got)
					}
					invalidLoader = fmt.Sprint(object["ContainerGroupId"])
					if invalidLoader == "" || invalidLoader == initialLoader {
						return fmt.Errorf("invalid OSS credential did not drive an independent loader replacement")
					}
					return nil
				},
			},
			{
				Config: testAccEciDataCachePrivateOSS(name, ossBucket, path, "valid-two"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "container_group_id", func(value string) error {
						if value == "" || value == invalidLoader {
							return fmt.Errorf("valid OSS credential recovery did not replace the failed loader")
						}
						return nil
					}),
					testAccCheckEciDataCachePrivateSource(t, &dataCacheID, "Available", invalidLoader),
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: append(append([]string{}, dataCacheImportStateVerifyIgnore...), "data_source.0.options.akId", "data_source.0.options.akSecret", "data_source.0.options.path"),
				ImportStateCheck:        testAccEciDataCachePrivateOSSImport("two/"),
			},
			{
				Config: testAccEciDataCachePrivateOSS(name, ossBucket, path, "omitted"),
				Check:  testAccCheckEciDataCacheOmittedOption(&dataCacheID, "accessToken"),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
		},
	})
}

func TestUnitEciDataCachePrivateOSSOmittedDeclaresName(t *testing.T) {
	config := testAccEciDataCachePrivateOSS("tf-testacc-eci-ds-unit", "tf-acc-eci-ds-unit", "/eci/datacache/private/unit", "omitted")
	if !strings.Contains(config, `variable "name"`) || !strings.Contains(config, `default = "tf-testacc-eci-ds-unit"`) {
		t.Fatalf("omitted-option configuration must declare its referenced name variable")
	}
	if strings.Contains(config, "accessToken") {
		t.Fatalf("omitted-option configuration must not send an explicit empty accessToken")
	}
}

func testAccEciDataCachePrivateOSSImport(configuredPath string) func([]*terraform.InstanceState) error {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 || states[0] == nil || states[0].ID == "" {
			return fmt.Errorf("private OSS import must return exactly one identified DataCache")
		}
		attributes := states[0].Attributes
		if attributes["data_source.0.type"] != "OSS" {
			return fmt.Errorf("private OSS import returned data source type %q", attributes["data_source.0.type"])
		}
		importedPath := attributes["data_source.0.options.path"]
		if strings.Trim(configuredPath, "/") != strings.Trim(importedPath, "/") {
			return fmt.Errorf("private OSS import path %q is not equivalent to configured path %q", importedPath, configuredPath)
		}
		return nil
	}
}

func TestAccAliCloudEciDataCache_controlledRecovery(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("controlled cloud recovery requires TF_ACC")
	}
	suffix := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-eci-dcr-%d", suffix)
	bucket := fmt.Sprintf("tfaccbucket%d", suffix)
	updatedBucket := fmt.Sprintf("tfaccbucketu%d", suffix)
	path := fmt.Sprintf("/eci/datacache/recovery/%d", suffix)
	server, recorder := newDataCacheCloudProxy(t)
	var initialID, replacedID string
	t.Cleanup(func() {
		testAccEciDataCacheCleanupRecorded(t, recorder, []string{bucket, updatedBucket}, path, name)
	})

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			if err := testAccCheckEciDataCacheDestroy(s); err != nil {
				return err
			}
			for _, id := range []string{initialID, replacedID} {
				if id != "" {
					if err := testAccCheckEciDataCacheReplacedIDDestroyed(&id)(s); err != nil {
						return err
					}
				}
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config:      testAccEciDataCacheControlledRecovery(name, false, bucket, updatedBucket, path, strings.TrimPrefix(server.URL, "https://"), "30s"),
				ExpectError: regexp.MustCompile(`(?s)(context deadline exceeded|waiting for status Available)`),
			},
			{
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: resource.RefreshPlanChecks{
					PostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources[dataCacheResourceId]
					if !ok || rs.Primary.ID == "" {
						return fmt.Errorf("Terraform Core did not persist the recovered DataCache ID")
					}
					if !rs.Primary.Tainted {
						return fmt.Errorf("the failed Create with a recovered ID is not tainted")
					}
					initialID = rs.Primary.ID
					if err := testAccEciDataCacheValidateSameTokenReplay(recorder, initialID); err != nil {
						return err
					}
					if err := testAccEciDataCacheWaitRemoteAvailable(initialID, 10*time.Minute); err != nil {
						return err
					}
					t.Logf("uncertain Create recovered one remote ID with %d same-token wire requests; Core persisted the tainted ID", len(recorder.createGroupForID(initialID)))
					return nil
				},
			},
			{
				Config: testAccEciDataCacheControlledRecovery(name, false, bucket, updatedBucket, path, strings.TrimPrefix(server.URL, "https://"), "20m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataCacheResourceId, "path", path),
					resource.TestCheckResourceAttrPair(dataCacheResourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default", "id"),
					resource.TestCheckResourceAttrWith(dataCacheResourceId, "id", func(value string) error {
						if value == "" || value == initialID {
							return fmt.Errorf("replacement did not create a new DataCache ID")
						}
						replacedID = value
						return nil
					}),
					testAccCheckEciDataCacheReplacedIDDestroyed(&initialID),
					func(s *terraform.State) error {
						if err := testAccEciDataCacheValidatePathRetry(recorder, replacedID); err != nil {
							return err
						}
						t.Logf("real path-release conflict retried with a stable ClientToken and equivalent wire request across %d calls", len(recorder.createGroupForID(replacedID)))
						return nil
					},
				),
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
			{
				Config: testAccEciDataCacheControlledRecovery(name, true, bucket, updatedBucket, path, strings.TrimPrefix(server.URL, "https://"), "20m"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(dataCacheResourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: func(s *terraform.State) error {
					if err := testAccEciDataCacheValidateWireMatrix(recorder, replacedID, updatedBucket, s); err != nil {
						return err
					}
					if err := testAccEciDataCacheValidateLoaderEffects(recorder, initialID, replacedID, s); err != nil {
						return err
					}
					t.Log("final wire matrix passed for exact-ID Describe, DataSource options, mutable fields, TagResources and UntagResources")
					return nil
				},
			},
			{
				ResourceName:            dataCacheResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: dataCacheImportStateVerifyIgnore,
			},
		},
	})
}

func testAccEciDataCacheControlledRecovery(name string, updated bool, bucket, updatedBucket, path, endpoint, createTimeout string) string {
	config := testAccEciDataCacheComplete(name, updated, bucket, updatedBucket, path)
	config = strings.Replace(config, `resource "alicloud_eci_data_cache" "default" {`, fmt.Sprintf("resource \"alicloud_eci_data_cache\" \"default\" {\n  timeouts {\n    create = %q\n  }", createTimeout), 1)
	return fmt.Sprintf(`
provider "alicloud" {
  region   = "cn-hangzhou"
  protocol = "HTTPS"
  endpoints {
    eci = %q
  }
}
%s
`, endpoint, config)
}

func testAccEciDataCachePrivateOSS(name, ossBucket, path, variant string) string {
	if variant == "omitted" {
		return fmt.Sprintf(`
%s
variable "name" {
  default = %q
}

resource "alicloud_eip_address" "default" {
  address_name = %q
}

resource "alicloud_eci_data_cache" "default" {
  name              = %q
  path              = %q
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }]
}
`, EcsInstanceCommonTestCase, name, name, name, path)
	}
	credential := `akId     = alicloud_ram_access_key.default.id
      akSecret = alicloud_ram_access_key.default.secret`
	sourcePath := "one/"
	if variant == "invalid" {
		credential = `akId     = alicloud_ram_access_key.default.id
      akSecret = "invalid-secret"`
	}
	if variant == "valid-two" {
		sourcePath = "two/"
	}
	return fmt.Sprintf(`
%s
variable "name" {
  default = %q
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_oss_bucket" "default" {
  bucket = %q
}

resource "alicloud_oss_bucket_object" "one" {
  bucket  = alicloud_oss_bucket.default.bucket
  key     = "one/payload.txt"
  content = "private source one"
}

resource "alicloud_oss_bucket_object" "two" {
  bucket  = alicloud_oss_bucket.default.bucket
  key     = "two/payload.txt"
  content = "private source two"
}

resource "alicloud_ram_user" "default" {
  name = var.name
}

resource "alicloud_ram_access_key" "default" {
  user_name = alicloud_ram_user.default.name
}

resource "alicloud_ram_user_policy_attachment" "default" {
  user_name   = alicloud_ram_user.default.name
  policy_name = "AliyunOSSReadOnlyAccess"
  policy_type = "System"
}

resource "alicloud_eci_data_cache" "default" {
  name              = var.name
  path              = %q
  size              = 20
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  data_source = [{
    type = "OSS"
    options = {
      bucket    = alicloud_oss_bucket.default.bucket
      url       = "oss-cn-hangzhou.aliyuncs.com"
      path      = %q
      otherOpts = "-o max_stat_cache_size=0"
      %s
    }
  }]
  depends_on = [
    alicloud_ram_user_policy_attachment.default,
    alicloud_oss_bucket_object.one,
    alicloud_oss_bucket_object.two,
  ]
}
`, EcsInstanceCommonTestCase, name, ossBucket, path, sourcePath, credential)
}

func testAccEciDataCacheBasic(name, variant, path string) string {
	switch variant {
	case "updated":
		return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eci_data_cache" "default" {
  name              = var.name
  path              = "%s"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  retention_days    = 7
  data_source = [{
    type = "URL"
    options = {
      url         = "https://www.example.com"
      accessToken = "tf-acc-dummy-token"
    }
  }]
  tags = {
    Created = "TF"
    Env     = "test"
  }
}

data "alicloud_eci_data_cache" "default" {
  ids = [alicloud_eci_data_cache.default.id]
}
`, EcsInstanceCommonTestCase, name, path)
	case "cleared":
		return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eci_data_cache" "default" {
  name              = var.name
  path              = "%s"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  data_source = [{
    type = "URL"
    options = {
      url         = "https://www.example.com"
      accessToken = "tf-acc-dummy-token"
    }
  }]
}

data "alicloud_eci_data_cache" "default" {
  ids = [alicloud_eci_data_cache.default.id]
}
`, EcsInstanceCommonTestCase, name, path)
	}
	if variant == "trimmed" {
		return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eci_data_cache" "default" {
  path              = "%s"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  depends_on        = [alicloud_eip_address.default]
}
`, EcsInstanceCommonTestCase, name, path)
	}
	return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eci_data_cache" "default" {
  path              = "%s"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  data_source = [{
    type = "URL"
    options = {
      url         = "https://www.example.com"
      accessToken = "tf-acc-dummy-token"
    }
  }]
}

data "alicloud_eci_data_cache" "default" {
  ids = [alicloud_eci_data_cache.default.id]
}
`, EcsInstanceCommonTestCase, name, path)
}

func testAccEciDataCacheTypeNormalization(name, path, dsType, url string) string {
	return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eci_data_cache" "default" {
  name              = var.name
  path              = "%s"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  timeouts {
    create = "20m"
    update = "8m"
  }
  data_source = [{
    type = "%s"
    options = {
      url = "%s"
    }
  }]
}
`, EcsInstanceCommonTestCase, name, path, dsType, url)
}

func testAccEciDataCacheZeroDefaults(path, variant string) string {
	zeroValue := `bucket            = ""`
	if variant == "size" {
		zeroValue = `size              = 0`
	}
	return fmt.Sprintf(`
%s
variable "name" {
  default = "tf-testacc-eci-dcz"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eci_data_cache" "default" {
  %s
  path              = "%s"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }]
}
`, EcsInstanceCommonTestCase, zeroValue, path)
}

func testAccEciDataCacheTagValues(updated bool) map[string]string {
	values := make(map[string]string, 20)
	for i := 0; i < 20; i++ {
		key := fmt.Sprintf("key%02d", i)
		values[key] = fmt.Sprintf("value%02d", i)
	}
	if updated {
		values["key00"] = "changed"
		delete(values, "key19")
		values["key20"] = "value20"
	}
	return values
}

func testAccEciDataCacheTagsHCL(updated bool) string {
	values := testAccEciDataCacheTagValues(updated)
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	builder.WriteString("tags = {\n")
	for _, key := range keys {
		fmt.Fprintf(&builder, "    %s = %q\n", key, values[key])
	}
	builder.WriteString("  }")
	return builder.String()
}

func testAccEciDataCacheExpectedTags(updated bool) map[string]knownvalue.Check {
	values := testAccEciDataCacheTagValues(updated)
	checks := make(map[string]knownvalue.Check, len(values))
	for key, value := range values {
		checks[key] = knownvalue.StringExact(value)
	}
	return checks
}

func testAccRemoveEciDataCacheFromState(workingDir string) error {
	statePaths, err := filepath.Glob(filepath.Join(workingDir, "work*", "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("locate ECI DataCache test state: %w", err)
	}
	if len(statePaths) != 1 {
		return fmt.Errorf("expected one ECI DataCache test state, got %d", len(statePaths))
	}
	statePath := statePaths[0]
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		return fmt.Errorf("read ECI DataCache test state: %w", err)
	}
	var state map[string]json.RawMessage
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return fmt.Errorf("decode ECI DataCache test state: %w", err)
	}
	var resources []json.RawMessage
	if err := json.Unmarshal(state["resources"], &resources); err != nil {
		return fmt.Errorf("decode ECI DataCache test state resources: %w", err)
	}
	remaining := make([]json.RawMessage, 0, len(resources))
	removed := 0
	for _, rawResource := range resources {
		var resource struct {
			Mode string `json:"mode"`
			Type string `json:"type"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(rawResource, &resource); err != nil {
			return fmt.Errorf("decode ECI DataCache test state resource: %w", err)
		}
		if resource.Mode == "managed" && resource.Type == "alicloud_eci_data_cache" && resource.Name == "default" {
			removed++
			continue
		}
		remaining = append(remaining, rawResource)
	}
	if removed != 1 {
		return fmt.Errorf("expected one alicloud_eci_data_cache.default state entry, got %d", removed)
	}
	state["resources"], err = json.Marshal(remaining)
	if err != nil {
		return fmt.Errorf("encode ECI DataCache test state resources: %w", err)
	}
	updatedState, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode ECI DataCache test state: %w", err)
	}
	stateInfo, err := os.Stat(statePath)
	if err != nil {
		return fmt.Errorf("stat ECI DataCache test state: %w", err)
	}
	temporaryState, err := os.CreateTemp(filepath.Dir(statePath), ".terraform.tfstate-")
	if err != nil {
		return fmt.Errorf("create temporary ECI DataCache test state: %w", err)
	}
	temporaryStatePath := temporaryState.Name()
	defer os.Remove(temporaryStatePath)
	if _, err := temporaryState.Write(updatedState); err != nil {
		temporaryState.Close()
		return fmt.Errorf("write temporary ECI DataCache test state: %w", err)
	}
	if err := temporaryState.Chmod(stateInfo.Mode().Perm()); err != nil {
		temporaryState.Close()
		return fmt.Errorf("set temporary ECI DataCache test state permissions: %w", err)
	}
	if err := temporaryState.Close(); err != nil {
		return fmt.Errorf("close temporary ECI DataCache test state: %w", err)
	}
	return os.Rename(temporaryStatePath, statePath)
}

func testAccEciDataCacheCleanupOrphan(t *testing.T, id, bucket, path string) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" || id == "" {
		return
	}
	objects, err := testAccEciDataCacheListForTest(map[string]interface{}{"DataCacheId": []string{id}})
	if err != nil {
		t.Logf("checking orphaned ECI DataCache %s after test: %v", id, err)
		return
	}
	found := false
	for _, object := range objects {
		if fmt.Sprint(object["DataCacheId"]) == id {
			found = true
			break
		}
	}
	if !found {
		return
	}
	c, ok := acctest.Provider.Meta().(*client.AliyunClient)
	if !ok || c == nil {
		t.Errorf("cannot clean orphaned ECI DataCache %s without a configured provider", id)
		return
	}
	_, err = c.RpcPostWithEndpoint("Eci", "2018-08-08", "DeleteDataCache", nil, map[string]interface{}{
		"RegionId": c.RegionId, "DataCacheId": id, "Bucket": bucket, "Path": path,
		"ClientToken": fmt.Sprintf("tf-acc-eci-dc-cleanup-%d", time.Now().UnixNano()),
	}, false, "eci.cn-hangzhou.aliyuncs.com")
	if err != nil && !strings.Contains(fmt.Sprint(err), "NotFound") {
		t.Errorf("deleting orphaned ECI DataCache %s: %v", id, err)
	}
}

func testAccEciDataCacheComplete(name string, updated bool, bucket, updatedBucket, path string) string {
	return testAccEciDataCacheCompleteWithToken(name, updated, bucket, updatedBucket, path, "tf-acc-dummy-token")
}

func testAccEciDataCacheCompleteWithToken(name string, updated bool, bucket, updatedBucket, path, token string) string {
	if updated {
		return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eip_address" "second" {
  address_name = "${var.name}-second"
}

resource "alicloud_resource_manager_resource_group" "default" {
  resource_group_name = var.name
  display_name        = var.name
}

resource "alicloud_security_group" "second" {
  security_group_name = "${var.name}-second"
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_vswitch" "second" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = "${var.name}-second"
}

resource "alicloud_eci_data_cache" "default" {
  name              = var.name
  bucket            = "%s"
  path              = "%s"
  size              = 30
  retention_days    = 10
  security_group_id = alicloud_security_group.second.id
  vswitch_id        = alicloud_vswitch.second.id
  eip_instance_id   = alicloud_eip_address.second.id
  resource_group_id = alicloud_resource_manager_resource_group.default.id
  data_source = [{
    type = "URL"
    options = {
      url         = "https://www.example.org"
      accessToken = "%s"
    }
  }]
  %s
}
`, EcsInstanceCommonTestCase, name, updatedBucket, path, token, testAccEciDataCacheTagsHCL(true))
	}
	return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_resource_manager_resource_group" "default" {
  resource_group_name = var.name
  display_name        = var.name
}

resource "alicloud_eci_data_cache" "default" {
  name              = var.name
  bucket            = "%s"
  path              = "%s"
  size              = 25
  retention_days    = 7
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  resource_group_id = alicloud_resource_manager_resource_group.default.id
  data_source = [{
    type = "URL"
    options = {
      url         = "https://www.example.com"
      accessToken = "%s"
    }
  }]
  %s
}
`, EcsInstanceCommonTestCase, name, bucket, path, token, testAccEciDataCacheTagsHCL(false))
}

func testAccEciDataCacheCompleteResourceGroup(name, bucket, path string) string {
	return fmt.Sprintf(`
%s
variable "name" {
  default = "%s"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eip_address" "second" {
  address_name = "${var.name}-second"
}

resource "alicloud_resource_manager_resource_group" "default" {
  resource_group_name = var.name
  display_name        = var.name
}

resource "alicloud_resource_manager_resource_group" "second" {
  resource_group_name = "${var.name}-second"
  display_name        = "${var.name}-second"
}

resource "alicloud_security_group" "second" {
  security_group_name = "${var.name}-second"
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_vswitch" "second" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = "${var.name}-second"
}

resource "alicloud_eci_data_cache" "default" {
  name              = var.name
  bucket            = "%s"
  path              = "%s"
  size              = 30
  retention_days    = 10
  security_group_id = alicloud_security_group.second.id
  vswitch_id        = alicloud_vswitch.second.id
  eip_instance_id   = alicloud_eip_address.second.id
  resource_group_id = alicloud_resource_manager_resource_group.second.id
  data_source = [{
    type = "URL"
    options = {
      url         = "https://www.example.org"
      accessToken = "tf-acc-dummy-token"
    }
  }]
  %s
}
`, EcsInstanceCommonTestCase, name, bucket, path, testAccEciDataCacheTagsHCL(true))
}

func testAccEciDataCacheCompleteTrimmed(name, path string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_security_group_rule" "default" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "22/22"
  priority          = 1
  security_group_id = alicloud_security_group.default.id
  cidr_ip           = "172.16.0.0/24"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eip_address" "second" {
  address_name = "${var.name}-second"
}

resource "alicloud_resource_manager_resource_group" "default" {
  resource_group_name = var.name
  display_name        = var.name
}

resource "alicloud_security_group" "second" {
  security_group_name = "${var.name}-second"
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_vswitch" "second" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = "${var.name}-second"
}

resource "alicloud_eci_data_cache" "default" {
  name = var.name
  path = "%s"
  size = 35
  depends_on = [
    alicloud_vpc.default,
    alicloud_vswitch.default,
    alicloud_security_group.default,
    alicloud_security_group_rule.default,
    alicloud_eip_address.default,
    alicloud_eip_address.second,
    alicloud_resource_manager_resource_group.default,
    alicloud_security_group.second,
    alicloud_vswitch.second,
  ]
}
`, name, path)
}

type dataCacheCloudAttempt struct {
	Action          string
	Query           url.Values
	Form            url.Values
	StatusCode      int
	DataCacheID     string
	PathAlreadyUsed bool
	Err             string
}

type dataCacheLoaderEffect struct {
	DataCacheID      string
	ContainerGroupID string
	SecurityGroupID  string
	VSwitchID        string
	InternetIP       string
}

type dataCacheCloudRecorder struct {
	mu                   sync.Mutex
	loaderWait           sync.WaitGroup
	attempts             []dataCacheCloudAttempt
	loaderEffects        []dataCacheLoaderEffect
	loaderNotes          []string
	pathConflictInjected bool
}

func newDataCacheCloudProxy(t *testing.T) (*httptest.Server, *dataCacheCloudRecorder) {
	t.Helper()
	for _, key := range []string{"NO_PROXY", "no_proxy"} {
		value := "127.0.0.1,localhost"
		if current := os.Getenv(key); current != "" {
			value = current + "," + value
		}
		t.Setenv(key, value)
	}
	recorder := &dataCacheCloudRecorder{}
	upstream := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		postForm, err := url.ParseQuery(string(rawBody))
		if err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		action := postForm.Get("Action")
		if action == "" {
			action = r.URL.Query().Get("Action")
		}
		ordinal, index := recorder.begin(action, r.URL.Query(), postForm)
		upstreamURL := "https://eci.cn-hangzhou.aliyuncs.com"
		if r.URL.RawQuery != "" {
			upstreamURL += "?" + r.URL.RawQuery
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, upstreamURL, bytes.NewReader(rawBody))
		if err != nil {
			recorder.finish(index, 0, "", false, "building upstream request failed")
			panic(http.ErrAbortHandler)
		}
		req.Header.Set("Content-Type", r.Header.Get("Content-Type"))
		req.Header.Set("User-Agent", r.Header.Get("User-Agent"))
		blockerID := ""
		if action == "CreateDataCache" && recorder.shouldInjectPathConflict() {
			blockerID = recorder.injectPathConflict(postForm)
		}
		resp, err := upstream.Do(req)
		if err != nil {
			recorder.finish(index, 0, "", false, "upstream request failed")
			panic(http.ErrAbortHandler)
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			recorder.finish(index, resp.StatusCode, "", false, "reading upstream response failed")
			panic(http.ErrAbortHandler)
		}
		var payload map[string]interface{}
		_ = json.Unmarshal(body, &payload)
		dataCacheID, _ := payload["DataCacheId"].(string)
		code, _ := payload["Code"].(string)
		message, _ := payload["Message"].(string)
		pathAlreadyUsed := code == "InvalidParameter" && strings.Contains(strings.ToLower(message), "path already used")
		recorder.finish(index, resp.StatusCode, dataCacheID, pathAlreadyUsed, "")
		if action == "CreateDataCache" && dataCacheID != "" {
			recorder.loaderWait.Add(1)
			go func() {
				defer recorder.loaderWait.Done()
				recorder.captureCreatedLoader(dataCacheID)
			}()
		}
		if blockerID != "" {
			recorder.releasePathBlocker(blockerID, postForm)
		}
		if action == "DescribeDataCaches" {
			recorder.captureLoaderEffects(payload)
		}
		if action == "CreateDataCache" && ordinal == 1 {
			select {
			case <-r.Context().Done():
			case <-time.After(15 * time.Second):
			}
			panic(http.ErrAbortHandler)
		}
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(body)
	}))
	certificateFile := t.TempDir() + "/proxy-ca.pem"
	rootCAFile := os.Getenv("SSL_CERT_FILE")
	if rootCAFile == "" {
		rootCAFile = "/etc/ssl/certs/ca-certificates.crt"
	}
	rootCAs, err := os.ReadFile(rootCAFile)
	if err != nil {
		t.Fatalf("reading the system CA bundle: %v", err)
	}
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	certificate = append(rootCAs, certificate...)
	if err := os.WriteFile(certificateFile, certificate, 0600); err != nil {
		t.Fatalf("writing the local proxy CA: %v", err)
	}
	t.Setenv("SSL_CERT_FILE", certificateFile)
	t.Cleanup(func() { recorder.loaderWait.Wait() })
	t.Cleanup(server.Close)
	return server, recorder
}

func (r *dataCacheCloudRecorder) begin(action string, query, form url.Values) (int, int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ordinal := 1
	for _, attempt := range r.attempts {
		if attempt.Action == action {
			ordinal++
		}
	}
	index := len(r.attempts)
	r.attempts = append(r.attempts, dataCacheCloudAttempt{Action: action, Query: dataCacheCloneForm(query), Form: dataCacheCloneForm(form)})
	return ordinal, index
}

func (r *dataCacheCloudRecorder) finish(index, statusCode int, dataCacheID string, pathAlreadyUsed bool, errorMessage string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.attempts[index].StatusCode = statusCode
	r.attempts[index].DataCacheID = dataCacheID
	r.attempts[index].PathAlreadyUsed = pathAlreadyUsed
	r.attempts[index].Err = errorMessage
}

func (r *dataCacheCloudRecorder) snapshot() []dataCacheCloudAttempt {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]dataCacheCloudAttempt(nil), r.attempts...)
}

func (r *dataCacheCloudRecorder) shouldInjectPathConflict() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pathConflictInjected {
		return false
	}
	for _, attempt := range r.attempts {
		if attempt.Action == "DeleteDataCache" {
			r.pathConflictInjected = true
			return true
		}
	}
	return false
}

func (r *dataCacheCloudRecorder) injectPathConflict(form url.Values) string {
	c, ok := acctest.Provider.Meta().(*client.AliyunClient)
	if !ok || c == nil {
		return ""
	}
	blockerForm := dataCacheCloneForm(form)
	blockerForm.Set("ClientToken", fmt.Sprintf("tf-path-blocker-%d", time.Now().UnixNano()))
	blockerForm.Set("Name", form.Get("Name")+"-blocker")
	request := make(map[string]interface{}, len(blockerForm))
	for key, values := range blockerForm {
		if len(values) == 1 {
			request[key] = values[0]
		} else {
			request[key] = values
		}
	}
	var id string
	for attempt := 0; attempt < 2; attempt++ {
		response, err := c.RpcPostWithEndpoint("Eci", "2018-08-08", "CreateDataCache", nil, request, false, "eci.cn-hangzhou.aliyuncs.com")
		_, index := r.begin("CreateDataCache", nil, blockerForm)
		if err != nil {
			r.finish(index, 0, "", false, "blocker create failed")
			continue
		}
		id = fmt.Sprint(response["DataCacheId"])
		r.finish(index, http.StatusOK, id, false, "")
		if id != "" {
			break
		}
	}
	return id
}

func (r *dataCacheCloudRecorder) releasePathBlocker(id string, form url.Values) {
	if id == "" {
		return
	}
	c, ok := acctest.Provider.Meta().(*client.AliyunClient)
	if !ok || c == nil {
		return
	}
	_, _ = c.RpcPostWithEndpoint("Eci", "2018-08-08", "DeleteDataCache", nil, map[string]interface{}{
		"RegionId": c.RegionId, "DataCacheId": id, "Bucket": form.Get("Bucket"), "Path": form.Get("Path"),
		"ClientToken": fmt.Sprintf("tf-path-blocker-delete-%d", time.Now().UnixNano()),
	}, false, "eci.cn-hangzhou.aliyuncs.com")
}

func (r *dataCacheCloudRecorder) captureCreatedLoader(dataCacheID string) {
	c, ok := acctest.Provider.Meta().(*client.AliyunClient)
	if !ok || c == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	for {
		response, err := c.RpcPostWithContextAndEndpoint(ctx, "Eci", "2018-08-08", "DescribeDataCaches", nil, map[string]interface{}{
			"RegionId": c.RegionId, "DataCacheId": []string{dataCacheID},
		}, "eci.cn-hangzhou.aliyuncs.com")
		if err != nil {
			r.noteLoader(fmt.Sprintf("describe data cache %s for its loader failed: %v", dataCacheID, client.RedactLogValue(err)))
		} else {
			r.captureLoaderEffects(response)
			if r.hasLoaderEffectForDataCache(dataCacheID) {
				return
			}
		}
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func (r *dataCacheCloudRecorder) captureLoaderEffects(response map[string]interface{}) {
	items, _ := response["DataCaches"].([]interface{})
	for _, raw := range items {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		dataCacheID, _ := object["DataCacheId"].(string)
		containerGroupID, _ := object["ContainerGroupId"].(string)
		if dataCacheID == "" || containerGroupID == "" || r.hasLoaderEffect(dataCacheID, containerGroupID) {
			continue
		}
		c, ok := acctest.Provider.Meta().(*client.AliyunClient)
		if !ok || c == nil {
			continue
		}
		ids, _ := json.Marshal([]string{containerGroupID})
		groupResponse, err := c.RpcPostWithEndpoint("Eci", "2018-08-08", "DescribeContainerGroups", nil, map[string]interface{}{
			"RegionId": c.RegionId, "ContainerGroupIds": string(ids),
		}, false, "eci.cn-hangzhou.aliyuncs.com")
		if err != nil {
			r.noteLoader(fmt.Sprintf("describe loader container group %s for DataCache %s failed: %v", containerGroupID, dataCacheID, client.RedactLogValue(err)))
			continue
		}
		groups, _ := groupResponse["ContainerGroups"].([]interface{})
		matched := false
		for _, rawGroup := range groups {
			group, ok := rawGroup.(map[string]interface{})
			if !ok {
				continue
			}
			groupID, _ := group["ContainerGroupId"].(string)
			if groupID != containerGroupID {
				continue
			}
			matched = true
			effect, complete := dataCacheLoaderEffectFromGroup(dataCacheID, containerGroupID, group)
			if !complete {
				r.noteLoader(fmt.Sprintf("loader container group %s for DataCache %s has no complete network/EIP sample yet: security_group=%t vswitch=%t internet_ip=%t",
					containerGroupID, dataCacheID,
					dataCacheStringFieldPresent(group, "SecurityGroupId"),
					dataCacheStringFieldPresent(group, "VSwitchId"),
					dataCacheStringFieldPresent(group, "InternetIp")))
				continue
			}
			r.addLoaderEffect(effect)
		}
		if !matched {
			r.noteLoader(fmt.Sprintf("loader container group %s for DataCache %s was not returned by DescribeContainerGroups", containerGroupID, dataCacheID))
		}
	}
}

func dataCacheLoaderEffectFromGroup(dataCacheID, containerGroupID string, group map[string]interface{}) (dataCacheLoaderEffect, bool) {
	securityGroupID, _ := group["SecurityGroupId"].(string)
	vSwitchID, _ := group["VSwitchId"].(string)
	internetIP, _ := group["InternetIp"].(string)
	if dataCacheID == "" || containerGroupID == "" || securityGroupID == "" || vSwitchID == "" || internetIP == "" {
		return dataCacheLoaderEffect{}, false
	}
	return dataCacheLoaderEffect{
		DataCacheID:      dataCacheID,
		ContainerGroupID: containerGroupID,
		SecurityGroupID:  securityGroupID,
		VSwitchID:        vSwitchID,
		InternetIP:       internetIP,
	}, true
}

func dataCacheStringFieldPresent(object map[string]interface{}, key string) bool {
	value, ok := object[key].(string)
	return ok && value != ""
}

func (r *dataCacheCloudRecorder) noteLoader(message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.loaderNotes) < 64 {
		r.loaderNotes = append(r.loaderNotes, message)
	}
}

func (r *dataCacheCloudRecorder) loaderNoteSnapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.loaderNotes...)
}

func (r *dataCacheCloudRecorder) hasLoaderEffect(dataCacheID, containerGroupID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, effect := range r.loaderEffects {
		if effect.DataCacheID == dataCacheID && effect.ContainerGroupID == containerGroupID {
			return true
		}
	}
	return false
}

func (r *dataCacheCloudRecorder) hasLoaderEffectForDataCache(dataCacheID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, effect := range r.loaderEffects {
		if effect.DataCacheID == dataCacheID {
			return true
		}
	}
	return false
}

func (r *dataCacheCloudRecorder) addLoaderEffect(effect dataCacheLoaderEffect) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.loaderEffects = append(r.loaderEffects, effect)
}

func (r *dataCacheCloudRecorder) loaderSnapshot() []dataCacheLoaderEffect {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]dataCacheLoaderEffect(nil), r.loaderEffects...)
}

func (r *dataCacheCloudRecorder) createGroupForID(id string) []dataCacheCloudAttempt {
	attempts := r.snapshot()
	token := ""
	for _, attempt := range attempts {
		if attempt.Action == "CreateDataCache" && attempt.DataCacheID == id {
			token = dataCacheAttemptClientToken(attempt)
			break
		}
	}
	if token == "" {
		return nil
	}
	var group []dataCacheCloudAttempt
	for _, attempt := range attempts {
		if attempt.Action == "CreateDataCache" && dataCacheAttemptClientToken(attempt) == token {
			group = append(group, attempt)
		}
	}
	return group
}

func dataCacheCloneForm(form url.Values) url.Values {
	cloned := make(url.Values, len(form))
	for key, values := range form {
		cloned[key] = append([]string(nil), values...)
	}
	return cloned
}

func dataCacheBusinessForm(form url.Values) string {
	cloned := dataCacheCloneForm(form)
	for _, key := range []string{"AccessKeyId", "Signature", "SignatureNonce", "SecurityToken", "Timestamp"} {
		delete(cloned, key)
	}
	return cloned.Encode()
}

func dataCacheAttemptClientToken(attempt dataCacheCloudAttempt) string {
	if token := attempt.Form.Get("ClientToken"); token != "" {
		return token
	}
	return attempt.Query.Get("ClientToken")
}

func dataCacheBusinessAttempt(attempt dataCacheCloudAttempt) string {
	return dataCacheBusinessForm(attempt.Query) + "\n" + dataCacheBusinessForm(attempt.Form)
}

func testAccEciDataCacheValidateSameTokenReplay(recorder *dataCacheCloudRecorder, id string) error {
	group := recorder.createGroupForID(id)
	if len(group) < 2 {
		return fmt.Errorf("real uncertain Create recovery sent %d calls with the recovered ID, want at least 2", len(group))
	}
	for _, attempt := range group {
		if attempt.Err != "" || attempt.StatusCode != http.StatusOK || attempt.DataCacheID != id {
			return fmt.Errorf("real same-token Create replay did not consistently return the recovered ID")
		}
		if dataCacheBusinessAttempt(attempt) != dataCacheBusinessAttempt(group[0]) {
			return fmt.Errorf("same-token Create recovery changed the serialized business request")
		}
	}
	object, err := testAccEciDataCacheDescribeForTest(id)
	if err != nil {
		return err
	}
	objects, err := testAccEciDataCacheListForTest(map[string]interface{}{"Bucket": object["Bucket"], "Path": object["Path"]})
	if err != nil {
		return err
	}
	if len(objects) != 1 || fmt.Sprint(objects[0]["DataCacheId"]) != id {
		return fmt.Errorf("same-token Create recovery produced duplicate remote objects")
	}
	return nil
}

func testAccEciDataCacheValidatePathRetry(recorder *dataCacheCloudRecorder, id string) error {
	group := recorder.createGroupForID(id)
	if len(group) < 2 {
		return fmt.Errorf("replacement Create did not execute a path-release retry")
	}
	conflict := -1
	for index, attempt := range group {
		if attempt.PathAlreadyUsed {
			conflict = index
			break
		}
	}
	if conflict < 0 {
		return fmt.Errorf("replacement Create received no real InvalidParameter path already used response")
	}
	if group[conflict].StatusCode != http.StatusBadRequest {
		return fmt.Errorf("path-release conflict HTTP status = %d, want 400", group[conflict].StatusCode)
	}
	last := group[len(group)-1]
	if last.StatusCode != http.StatusOK || last.DataCacheID != id {
		return fmt.Errorf("path-release retry did not finish with the replacement DataCache ID")
	}
	for _, attempt := range group {
		if dataCacheBusinessAttempt(attempt) != dataCacheBusinessAttempt(group[0]) {
			return fmt.Errorf("path-release retry changed the serialized business request or ClientToken")
		}
	}
	object, err := testAccEciDataCacheDescribeForTest(id)
	if err != nil {
		return err
	}
	objects, err := testAccEciDataCacheListForTest(map[string]interface{}{"Bucket": object["Bucket"], "Path": object["Path"]})
	if err != nil {
		return err
	}
	if len(objects) != 1 || fmt.Sprint(objects[0]["DataCacheId"]) != id {
		return fmt.Errorf("path-release retry produced duplicate remote objects")
	}
	return nil
}

func testAccEciDataCacheValidateWireMatrix(recorder *dataCacheCloudRecorder, id, updatedBucket string, state *terraform.State) error {
	root := state.RootModule().Resources
	expectedUpdate := map[string]string{
		"DataCacheId":                        id,
		"RegionId":                           "cn-hangzhou",
		"Name":                               root[dataCacheResourceId].Primary.Attributes["name"],
		"Bucket":                             updatedBucket,
		"Size":                               "30",
		"RetentionDays":                      "10",
		"SecurityGroupId":                    root["alicloud_security_group.second"].Primary.Attributes["id"],
		"VSwitchId":                          root["alicloud_vswitch.second"].Primary.Attributes["id"],
		"EipInstanceId":                      root["alicloud_eip_address.second"].Primary.Attributes["id"],
		"DataSource.Type":                    "URL",
		"DataSource.Options.#3#url":          "https://www.example.org",
		"DataSource.Options.#11#accessToken": "tf-acc-dummy-token",
	}
	allowedQueryKeys := map[string]bool{
		"Action": true, "Format": true, "Timestamp": true, "Version": true,
		"SignatureNonce": true, "SourceIp": true, "SecureTransport": true, "SecurityToken": true,
		"SignatureMethod": true, "SignatureVersion": true, "AccessKeyId": true, "Signature": true,
	}
	var describeFound, updateFound, tagFound, untagFound bool
	for _, attempt := range recorder.snapshot() {
		switch attempt.Action {
		case "DescribeDataCaches":
			if attempt.Form.Get("DataCacheId.1") == id {
				describeFound = true
			}
		case "UpdateDataCache":
			if attempt.Form.Get("DataCacheId") != id {
				continue
			}
			for key, expected := range expectedUpdate {
				if expected == "" || attempt.Form.Get(key) != expected {
					return fmt.Errorf("UpdateDataCache final wire parameter %s does not match the configured value", key)
				}
			}
			if attempt.Form.Get("ClientToken") == "" {
				return fmt.Errorf("UpdateDataCache final wire request has an empty ClientToken")
			}
			if len(attempt.Form) != len(expectedUpdate)+1 {
				return fmt.Errorf("UpdateDataCache final wire body has %d keys, want exactly %d", len(attempt.Form), len(expectedUpdate)+1)
			}
			for key := range attempt.Form {
				if key != "ClientToken" {
					if _, ok := expectedUpdate[key]; !ok {
						return fmt.Errorf("UpdateDataCache final wire body contains unexpected parameter %s", key)
					}
				}
			}
			for key, values := range attempt.Query {
				if !allowedQueryKeys[key] || len(values) != 1 {
					return fmt.Errorf("UpdateDataCache final wire query contains an unexpected or duplicated parameter %s", key)
				}
			}
			updateFound = true
		case "TagResources":
			if attempt.Form.Get("ResourceId.1") != id {
				continue
			}
			expected := map[string]string{
				"ResourceType": "DataCache",
				"Tag.1.Key":    "key00",
				"Tag.1.Value":  "changed",
				"Tag.2.Key":    "key20",
				"Tag.2.Value":  "value20",
			}
			for key, value := range expected {
				if attempt.Form.Get(key) != value {
					return fmt.Errorf("TagResources final wire parameter %s does not match the exact delta", key)
				}
			}
			if attempt.Form.Get("Tag.3.Key") != "" {
				return fmt.Errorf("TagResources final wire request contains an unexpected third tag")
			}
			tagFound = true
		case "UntagResources":
			if attempt.Form.Get("ResourceId.1") != id {
				continue
			}
			if attempt.Form.Get("ResourceType") != "DataCache" || attempt.Form.Get("TagKey.1") != "key19" || attempt.Form.Get("TagKey.2") != "" {
				return fmt.Errorf("UntagResources final wire request does not contain exactly the removed key19")
			}
			untagFound = true
		}
	}
	if !describeFound || !updateFound || !tagFound || !untagFound {
		return fmt.Errorf("final wire matrix incomplete: exact-ID Describe=%v Update=%v Tag=%v Untag=%v", describeFound, updateFound, tagFound, untagFound)
	}
	return nil
}

func testAccEciDataCacheValidateLoaderEffects(recorder *dataCacheCloudRecorder, initialID, replacedID string, state *terraform.State) error {
	root := state.RootModule().Resources
	checks := []struct {
		dataCacheID string
		suffix      string
	}{
		{dataCacheID: initialID, suffix: "default"},
		{dataCacheID: replacedID, suffix: "default"},
		{dataCacheID: replacedID, suffix: "second"},
	}
	for _, check := range checks {
		securityGroupID := root["alicloud_security_group."+check.suffix].Primary.Attributes["id"]
		vSwitchID := root["alicloud_vswitch."+check.suffix].Primary.Attributes["id"]
		internetIP := root["alicloud_eip_address."+check.suffix].Primary.Attributes["ip_address"]
		if securityGroupID == "" || vSwitchID == "" || internetIP == "" {
			return fmt.Errorf("loader effect fixture %s is incomplete", check.suffix)
		}
		matched := false
		for _, effect := range recorder.loaderSnapshot() {
			if effect.DataCacheID == check.dataCacheID && effect.ContainerGroupID != "" && effect.SecurityGroupID == securityGroupID && effect.VSwitchID == vSwitchID && effect.InternetIP == internetIP {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("no independent active-loader evidence for DataCache %s with %s network/EIP resources; observed loader samples: %d; diagnostics: %s",
				check.dataCacheID, check.suffix, len(recorder.loaderSnapshot()), strings.Join(recorder.loaderNoteSnapshot(), " | "))
		}
	}
	return nil
}

func testAccEciDataCacheListForTest(request map[string]interface{}) ([]map[string]interface{}, error) {
	c := acctest.Provider.Meta().(*client.AliyunClient)
	request["RegionId"] = c.RegionId
	response, err := c.RpcPost("Eci", "2018-08-08", "DescribeDataCaches", nil, request, false)
	if err != nil {
		return nil, fmt.Errorf("describing ECI data caches: %v", client.RedactLogValue(err))
	}
	raw, _ := response["DataCaches"].([]interface{})
	objects := make([]map[string]interface{}, 0, len(raw))
	for _, item := range raw {
		if object, ok := item.(map[string]interface{}); ok {
			objects = append(objects, object)
		}
	}
	return objects, nil
}

func testAccEciDataCacheWaitRemoteAvailable(id string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		object, err := testAccEciDataCacheDescribeForTest(id)
		if err != nil {
			return err
		}
		status := fmt.Sprint(object["Status"])
		if status == "Available" {
			return nil
		}
		if status == "Failed" || status == "UpdateFailed" {
			return fmt.Errorf("recovered DataCache reached terminal status %s before replacement", status)
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("recovered DataCache did not become Available before replacement: status=%s", status)
		}
		time.Sleep(3 * time.Second)
	}
}

func testAccEciDataCacheDescribeForTest(id string) (map[string]interface{}, error) {
	if id == "" {
		return nil, fmt.Errorf("cannot describe an empty DataCache ID")
	}
	objects, err := testAccEciDataCacheListForTest(map[string]interface{}{"DataCacheId": []string{id}})
	if err != nil {
		return nil, err
	}
	for _, object := range objects {
		if fmt.Sprint(object["DataCacheId"]) == id {
			return object, nil
		}
	}
	return nil, fmt.Errorf("DataCache %s was not returned by exact-ID Describe", id)
}

func testAccCheckEciDataCachePrivateSource(t *testing.T, id *string, expectedStatus, priorFailedLoader string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		object, err := testAccEciDataCacheDescribeForTest(*id)
		if err != nil {
			return err
		}
		if got := fmt.Sprint(object["Status"]); got != expectedStatus {
			return fmt.Errorf("private OSS DataCache status = %q, want %q", got, expectedStatus)
		}
		loader := fmt.Sprint(object["ContainerGroupId"])
		if loader == "" || loader == priorFailedLoader {
			return fmt.Errorf("private OSS source did not produce a new usable loader")
		}
		dataSource, ok := object["DataSource"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("private OSS DataSource response is %T, not an object", object["DataSource"])
		}
		options := make(map[string]interface{})
		switch raw := dataSource["Options"].(type) {
		case string:
			if err := json.Unmarshal([]byte(raw), &options); err != nil {
				return fmt.Errorf("decoding private OSS DataSource options: %v", err)
			}
		case map[string]interface{}:
			options = raw
		default:
			return fmt.Errorf("private OSS DataSource options are %T", dataSource["Options"])
		}
		returned := make(map[string]interface{}, len(options))
		for key, item := range options {
			if strings.HasPrefix(key, "#") {
				if index := strings.Index(key[1:], "#"); index >= 0 {
					key = key[index+2:]
				}
			}
			returned[key] = item
		}
		if value, ok := returned["akSecret"]; !ok || value != "******" {
			return fmt.Errorf("private OSS credential was not returned with the documented mask")
		}
		t.Log("private OSS source is Available with masked credentials and a distinct usable loader")
		return nil
	}
}

func testAccCheckEciDataCacheOmittedOption(id *string, option string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		object, err := testAccEciDataCacheDescribeForTest(*id)
		if err != nil {
			return err
		}
		if got := fmt.Sprint(object["Status"]); got != "Available" {
			return fmt.Errorf("omitted-option DataCache status = %q, want Available", got)
		}
		dataSource, ok := object["DataSource"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("omitted-option DataSource response is %T", object["DataSource"])
		}
		options := make(map[string]interface{})
		switch raw := dataSource["Options"].(type) {
		case string:
			if err := json.Unmarshal([]byte(raw), &options); err != nil {
				return fmt.Errorf("decoding omitted-option DataSource options: %v", err)
			}
		case map[string]interface{}:
			options = raw
		default:
			return fmt.Errorf("omitted-option DataSource options are %T", dataSource["Options"])
		}
		for key := range options {
			if key == option || strings.HasSuffix(key, "#"+option) {
				return fmt.Errorf("planned option %s was not omitted by Describe", option)
			}
		}
		return nil
	}
}

func testAccEciDataCacheParseTime(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err == nil {
		return parsed, nil
	}
	return time.Parse("2006-01-02T15:04Z07:00", value)
}

func testAccCheckEciDataCacheRetentionEffect(resourceID, previousExpire string, currentExpire *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources[resourceID]
		if !ok {
			return fmt.Errorf("DataCache state is missing")
		}
		object, err := testAccEciDataCacheDescribeForTest(resourceState.Primary.ID)
		if err != nil {
			return err
		}
		expire := fmt.Sprint(object["ExpireDateTime"])
		current, err := testAccEciDataCacheParseTime(expire)
		if err != nil {
			return fmt.Errorf("parsing DataCache expiration %q: %v", expire, err)
		}
		if previousExpire != "" {
			previous, err := testAccEciDataCacheParseTime(previousExpire)
			if err != nil {
				return fmt.Errorf("parsing prior DataCache expiration %q: %v", previousExpire, err)
			}
			if delta := current.Sub(previous); delta < 72*time.Hour-time.Minute {
				return fmt.Errorf("retention update changed expiration by %s, want at least 72h", delta)
			}
		}
		*currentExpire = expire
		return nil
	}
}

func testAccEciDataCacheCleanupRecorded(t *testing.T, recorder *dataCacheCloudRecorder, buckets []string, path, name string) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" || len(recorder.snapshot()) == 0 {
		return
	}
	c, ok := acctest.Provider.Meta().(*client.AliyunClient)
	if !ok || c == nil {
		t.Errorf("cannot clean controlled DataCache objects without a configured provider")
		return
	}
	owned := make(map[string]bool)
	for _, attempt := range recorder.snapshot() {
		if attempt.Action == "CreateDataCache" && attempt.DataCacheID != "" {
			owned[attempt.DataCacheID] = true
		}
	}
	for id := range owned {
		if id == "" {
			continue
		}
		actualBucket, actualPath := buckets[0], path
		if object, err := testAccEciDataCacheDescribeForTest(id); err == nil {
			if value := fmt.Sprint(object["Bucket"]); value != "" {
				actualBucket = value
			}
			if value := fmt.Sprint(object["Path"]); value != "" {
				actualPath = value
			}
		}
		deadline := time.Now().Add(2 * time.Minute)
		for {
			if err := testAccCheckEciDataCacheReplacedIDDestroyed(&id)(nil); err == nil {
				break
			}
			if !time.Now().Before(deadline) {
				t.Errorf("controlled DataCache %s remains after bounded cleanup", id)
				break
			}
			_, err := c.RpcPost("Eci", "2018-08-08", "DeleteDataCache", nil, map[string]interface{}{
				"RegionId": c.RegionId, "DataCacheId": id, "Bucket": actualBucket, "Path": actualPath,
			}, false)
			if err != nil && !testAccEciDataCacheIsNotFound(err) {
				text := err.Error()
				if !strings.Contains(text, "IncorrectStatus") && !strings.Contains(text, "OperationConflict") {
					t.Errorf("cleaning controlled DataCache %s: %v", id, client.RedactLogValue(err))
					break
				}
			}
			time.Sleep(3 * time.Second)
		}
		if err := testAccCheckEciDataCacheReplacedIDDestroyed(&id)(nil); err != nil {
			t.Errorf("confirming controlled DataCache cleanup for %s: %v", id, client.RedactLogValue(err))
		}
	}
	for _, bucket := range buckets {
		objects, err := testAccEciDataCacheListForTest(map[string]interface{}{"Bucket": bucket, "Path": path})
		if err != nil {
			t.Errorf("confirming controlled DataCache path cleanup: %v", err)
			continue
		}
		for _, object := range objects {
			if (fmt.Sprint(object["Name"]) == name || fmt.Sprint(object["Name"]) == name+"-blocker") && fmt.Sprint(object["Path"]) == path {
				t.Errorf("controlled DataCache %s remains in the test path after cleanup", object["DataCacheId"])
			}
		}
	}
}

func testAccEciDataCacheIsNotFound(err error) bool {
	for err != nil {
		if errs.IsProviderNotFound(err) || errs.IsTypedNotFound(err) || errs.IsResponseCodeNotFound(err) {
			return true
		}
		var complex *errs.ComplexError
		if errors.As(err, &complex) && complex != nil && complex.Cause != nil {
			err = complex.Cause
			continue
		}
		return false
	}
	return false
}

func TestUnitEciDataCacheCleanupNotFoundClassification(t *testing.T) {
	forbidden := &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("related parameter NotFound is not allowed")}
	if testAccEciDataCacheIsNotFound(forbidden) {
		t.Fatalf("a permission error containing NotFound text must fail cleanup")
	}
	notFound := &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("NotFound"), Message: tea.String("gone")}
	if !testAccEciDataCacheIsNotFound(notFound) {
		t.Fatalf("a typed 404 must be accepted as an absent object")
	}
	wrapped := errs.WrapErrorf(notFound, errs.DefaultErrorMsg, "test", "DescribeDataCaches", errs.AlibabaCloudSdkGoERROR)
	if !testAccEciDataCacheIsNotFound(wrapped) {
		t.Fatalf("a wrapped typed 404 must remain classified as absent")
	}
}

func TestUnitEciDataCacheLoaderEffectRequiresCompleteNetworkSample(t *testing.T) {
	complete := map[string]interface{}{
		"ContainerGroupId": "eci-1",
		"SecurityGroupId":  "sg-1",
		"VSwitchId":        "vsw-1",
		"InternetIp":       "203.0.113.10",
	}
	effect, ok := dataCacheLoaderEffectFromGroup("edc-1", "eci-1", complete)
	if !ok || effect.DataCacheID != "edc-1" || effect.ContainerGroupID != "eci-1" || effect.SecurityGroupID != "sg-1" || effect.VSwitchID != "vsw-1" || effect.InternetIP != "203.0.113.10" {
		t.Fatalf("complete loader sample must be captured, got %+v ok=%t", effect, ok)
	}
	for _, test := range []struct {
		name  string
		group map[string]interface{}
	}{
		{name: "internet ip absent", group: map[string]interface{}{"SecurityGroupId": "sg-1", "VSwitchId": "vsw-1"}},
		{name: "internet ip nil", group: map[string]interface{}{"SecurityGroupId": "sg-1", "VSwitchId": "vsw-1", "InternetIp": nil}},
		{name: "internet ip empty", group: map[string]interface{}{"SecurityGroupId": "sg-1", "VSwitchId": "vsw-1", "InternetIp": ""}},
		{name: "security group absent", group: map[string]interface{}{"VSwitchId": "vsw-1", "InternetIp": "203.0.113.10"}},
		{name: "vswitch nil", group: map[string]interface{}{"SecurityGroupId": "sg-1", "VSwitchId": nil, "InternetIp": "203.0.113.10"}},
		{name: "non string internet ip", group: map[string]interface{}{"SecurityGroupId": "sg-1", "VSwitchId": "vsw-1", "InternetIp": 10}},
	} {
		if _, ok := dataCacheLoaderEffectFromGroup("edc-1", "eci-1", test.group); ok {
			t.Fatalf("incomplete sample %q must not be recorded", test.name)
		}
	}
	if _, ok := dataCacheLoaderEffectFromGroup("", "eci-1", complete); ok {
		t.Fatalf("a sample without a DataCache ID must not be recorded")
	}
	if _, ok := dataCacheLoaderEffectFromGroup("edc-1", "", complete); ok {
		t.Fatalf("a sample without a loader container group ID must not be recorded")
	}
}

func testAccCheckEciDataCacheReplacedIDDestroyed(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if id == nil || *id == "" {
			return fmt.Errorf("previous data cache id was not captured")
		}
		previousID := *id
		c := acctest.Provider.Meta().(*client.AliyunClient)
		request := map[string]interface{}{
			"RegionId":    c.RegionId,
			"DataCacheId": []string{previousID},
		}
		response, err := c.RpcPost("Eci", "2018-08-08", "DescribeDataCaches", nil, request, false)
		if err != nil {
			if testAccEciDataCacheIsNotFound(err) {
				return nil
			}
			return fmt.Errorf("checking the replaced ECI data cache %s: %v", previousID, err)
		}
		rawValue, exists := response["DataCaches"]
		if !exists || rawValue == nil {
			return nil
		}
		raw, ok := rawValue.([]interface{})
		if !ok {
			return fmt.Errorf("checking the replaced ECI data cache %s: unexpected DataCaches type %T", previousID, rawValue)
		}
		for _, item := range raw {
			object, ok := item.(map[string]interface{})
			if ok && fmt.Sprint(object["DataCacheId"]) == previousID {
				return fmt.Errorf("the replaced ECI data cache %s still exists", previousID)
			}
		}
		return nil
	}
}

func testAccCheckEciDataCacheDestroy(s *terraform.State) error {
	c := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_eci_data_cache" {
			continue
		}
		request := map[string]interface{}{
			"RegionId":    c.RegionId,
			"DataCacheId": []string{rs.Primary.ID},
		}
		response, err := c.RpcPost("Eci", "2018-08-08", "DescribeDataCaches", nil, request, false)
		if err != nil {
			if testAccEciDataCacheIsNotFound(err) {
				continue
			}
			return fmt.Errorf("checking the delete of the ECI data cache %s: %v", rs.Primary.ID, err)
		}
		rawValue, exists := response["DataCaches"]
		if !exists || rawValue == nil {
			continue
		}
		raw, ok := rawValue.([]interface{})
		if !ok {
			return fmt.Errorf("checking the delete of the ECI data cache %s: unexpected DataCaches type %T", rs.Primary.ID, rawValue)
		}
		for _, item := range raw {
			object, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if fmt.Sprint(object["DataCacheId"]) == rs.Primary.ID {
				return fmt.Errorf("the ECI data cache %s still exists", rs.Primary.ID)
			}
		}
	}
	return nil
}

func testAccEciDataCacheMissingCreateArgument(missing string) string {
	securityGroup := `security_group_id = "sg-create-required"`
	vSwitch := `vswitch_id = "vsw-create-required"`
	dataSource := `data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }]`
	switch missing {
	case "security_group_id":
		securityGroup = ""
	case "vswitch_id":
		vSwitch = ""
	case "data_source":
		dataSource = ""
	}
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_eci_data_cache" "default" {
  path = "/eci/datacache/create-required"
  %s
  %s
  %s
}
`, securityGroup, vSwitch, dataSource)
}

func testAccEciDataCacheInvalidDataSource() string {
	return fmt.Sprintf(`
%s
variable "name" {
  default = "tf-testacc-eci-dc-invalid"
}

resource "alicloud_eci_data_cache" "default" {
  name        = var.name
  path        = "/eci/datacache/invalid"
  data_source = []
}
`, EcsInstanceCommonTestCase)
}

func testAccEciDataCacheEmptyDataSourceType() string {
	return fmt.Sprintf(`
%s
variable "name" {
  default = "tf-testacc-eci-dc-invalid-type"
}

resource "alicloud_eci_data_cache" "default" {
  name = var.name
  path = "/eci/datacache/invalid"
  data_source = [{
    type = ""
    options = {
      url = "https://www.example.com"
    }
  }]
}
`, EcsInstanceCommonTestCase)
}

func testAccEciDataCacheEmptyDataSourceOptions() string {
	return fmt.Sprintf(`
%s
variable "name" {
  default = "tf-testacc-eci-dc-invalid-options"
}

resource "alicloud_eci_data_cache" "default" {
  name = var.name
  path = "/eci/datacache/invalid"
  data_source = [{
    type    = "URL"
    options = {}
  }]
}
`, EcsInstanceCommonTestCase)
}

func testAccEciDataCacheDuplicateDataSource() string {
	return fmt.Sprintf(`
%s
variable "name" {
  default = "tf-testacc-eci-dc-duplicate-ds"
}

resource "alicloud_eci_data_cache" "default" {
  name = var.name
  path = "/eci/datacache/invalid"
  data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }, {
    type = "URL"
    options = {
      url = "https://www.example.org"
    }
  }]
}
`, EcsInstanceCommonTestCase)
}

func testAccEciDataCacheTooManyTags() string {
	var builder strings.Builder
	builder.WriteString(EcsInstanceCommonTestCase)
	builder.WriteString(`
variable "name" {
  default = "tf-testacc-eci-dc-too-many-tags"
}

resource "alicloud_eci_data_cache" "default" {
  path = "/eci/datacache/tags-limit"
  data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }]
  tags = {
`)
	for i := 0; i < 21; i++ {
		fmt.Fprintf(&builder, "    key%02d = \"value%02d\"\n", i, i)
	}
	builder.WriteString("  }\n}\n")
	return builder.String()
}
