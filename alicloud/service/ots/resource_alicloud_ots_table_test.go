// collection-order: bypass defined_column -- pre-existing attribute outside this change
package ots_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore/otsprotocol"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ots"
	"github.com/golang/protobuf/proto"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudOtsTable_basic(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, otsTableBasicMap)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"allow_update": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": "tf-" + name,
						"table_name":    name,
						"allow_update":  "false",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"allow_update": "false",
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"defined_column": []map[string]interface{}{
						{
							"name": "col1",
							"type": "Integer",
						},
						{
							"name": "col2",
							"type": "String",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"defined_column.#":      "2",
						"defined_column.0.name": "col1",
						"defined_column.0.type": "Integer",
						"defined_column.1.name": "col2",
						"defined_column.1.type": "String",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"deviation_cell_version_in_sec": "86401",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deviation_cell_version_in_sec": "86401",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_to_live": "86401",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_to_live": "86401",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_version": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_version": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_update": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_update": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_to_live":                  "-1",
					"max_version":                   "1",
					"deviation_cell_version_in_sec": "86400",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_to_live":                  "-1",
						"max_version":                   "1",
						"deviation_cell_version_in_sec": "86400",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOtsTable_stream(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, otsTableBasicMap)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 24,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stream_specification.#":                 "1",
						"stream_specification.0.enable_stream":   "true",
						"stream_specification.0.expiration_time": "24",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 24,
						},
					},
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 168,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stream_specification.0.expiration_time": "168",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 168,
						},
					},
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stream_specification.0.enable_stream":   acctest.REMOVEKEY,
						"stream_specification.0.expiration_time": acctest.REMOVEKEY,
						"stream_specification.#":                 "0",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": acctest.REMOVEKEY,
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 12,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stream_specification.#":                 "1",
						"stream_specification.0.enable_stream":   "true",
						"stream_specification.0.expiration_time": "12",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 12,
						},
					},
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream": true,
						},
					},
				}),
				ExpectError: regexp.MustCompile("must be set to a value between 1 and 168 when `enable_stream` is true"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 169,
						},
					},
				}),
				ExpectError: regexp.MustCompile(`expected stream_specification\.0\.expiration_time to be in the range \(1 - 168\), got 169`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 0,
						},
					},
				}),
				ExpectError: regexp.MustCompile(`expected stream_specification\.0\.expiration_time to be in the range \(1 - 168\), got 0`),
			},
			{
				// A declared block stays in the state after an explicit disable: the apply
				// disables the Stream, and the refresh materializes the declared block with
				// its resolved values instead of dropping it, so a later plan is clean.
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream": false,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stream_specification.#":                 "1",
						"stream_specification.0.enable_stream":   "false",
						"stream_specification.0.expiration_time": "0",
						"stream_specification_managed":           "true",
					}),
				),
			},
			{
				// The import reads the stream-disabled table without the marker, while the
				// configuration still declares the block, so CustomizeDiff adopts the marker
				// and the import plans an Update whose apply sends no UpdateTable call (the
				// Stream is already disabled). The final state keeps the declared block.
				// The imported value mapping is pinned by TestUnitTableStreamImportWithoutStream.
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: true,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func TestAccAliCloudOtsTable_streamEnabledOutsideConfig(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, otsTableBasicMap)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceTableConfigDependenceWithTunnel)

	tableConfig := map[string]interface{}{
		"instance_name": "${alicloud_ots_instance.default.name}",
		"table_name":    "${var.name}",
		"primary_key": []map[string]interface{}{
			{
				"name": "pk1",
				"type": "Integer",
			},
		},
		"time_to_live": "-1",
		"max_version":  "1",
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// The tunnel enables Stream on the table even though the table never declares it.
				Config: testAccConfig(tableConfig),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_ots_tunnel.default", "tunnel_type", "BaseAndStream"),
					resource.TestCheckResourceAttr(resourceId, "stream_specification_managed", "false"),
					rac.CheckResourceExists(),
					func(state *terraform.State) error {
						tableState, ok := state.RootModule().Resources[resourceId]
						if !ok || tableState.Primary == nil {
							return fmt.Errorf("table state %s was not found", resourceId)
						}
						parts, err := helper.ParseResourceId(tableState.Primary.ID, 2)
						if err != nil {
							return err
						}
						ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
						defer cancel()
						client := acctest.Provider.Meta().(*connectivity.AliyunClient)
						if err := retry.RetryContext(ctx, 2*time.Minute, func() *retry.RetryError {
							raw, err := client.WithTableStoreClientContext(ctx, parts[0], func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
								return tableStoreClient.DescribeTable(&tablestore.DescribeTableRequest{TableName: parts[1]})
							})
							if err != nil {
								return retry.NonRetryableError(err)
							}
							table, ok := raw.(*tablestore.DescribeTableResponse)
							if !ok || table == nil {
								return retry.NonRetryableError(fmt.Errorf("DescribeTable returned %T, want *tablestore.DescribeTableResponse", raw))
							}
							if table.StreamDetails == nil || !table.StreamDetails.EnableStream {
								return retry.RetryableError(fmt.Errorf("table Stream was not enabled by the tunnel"))
							}
							v = table
							return nil
						}); err != nil {
							return fmt.Errorf("waiting for tunnel-enabled Stream: %w", err)
						}
						return nil
					},
				),
			},
			{
				// The import reads the tunnel-enabled Stream into the state and adopts it
				// (the marker turns true), which drifts from the blockless configuration,
				// so the import plans an Update whose apply disables the Stream: that is
				// the documented adoption semantics for an imported table. The imported
				// values are pinned by TestUnitTableStreamImport.
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: true,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

// otsTableTestTarget resolves the instance name, table name and client for a table created
// by the test from its resource state.
func otsTableTestTarget(state *terraform.State, resourceId string) (string, string, *connectivity.AliyunClient, error) {
	tableState, ok := state.RootModule().Resources[resourceId]
	if !ok || tableState.Primary == nil {
		return "", "", nil, fmt.Errorf("table state %s was not found", resourceId)
	}
	parts, err := helper.ParseResourceId(tableState.Primary.ID, 2)
	if err != nil {
		return "", "", nil, err
	}
	client, ok := acctest.Provider.Meta().(*connectivity.AliyunClient)
	if !ok || client == nil {
		return "", "", nil, fmt.Errorf("provider meta is %T, want *connectivity.AliyunClient", acctest.Provider.Meta())
	}
	return parts[0], parts[1], client, nil
}

// enableOtsTableStreamExternally enables Stream on the table outside Terraform with a direct
// UpdateTable call, following enableOtsTableStreamForAcc in the tunnel tests: the table
// resource under test must not be the enabler. The known expiration lets a following step
// declare a block whose values already match the external Stream, which is the adoption path
// the stream_specification_managed marker must cover.
func enableOtsTableStreamExternally(resourceId string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		instanceName, tableName, client, err := otsTableTestTarget(state, resourceId)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		request := new(tablestore.UpdateTableRequest)
		request.TableName = tableName
		request.StreamSpec = &tablestore.StreamSpecification{
			EnableStream:   true,
			ExpirationTime: 24,
		}
		if err := retry.RetryContext(ctx, 2*time.Minute, func() *retry.RetryError {
			_, err := client.WithTableStoreClientContext(ctx, instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
				return tableStoreClient.UpdateTable(request)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		}); err != nil {
			return err
		}
		describe := &tablestore.DescribeTableRequest{TableName: tableName}
		return retry.RetryContext(ctx, 2*time.Minute, func() *retry.RetryError {
			raw, err := client.WithTableStoreClientContext(ctx, instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
				return tableStoreClient.DescribeTable(describe)
			})
			if err != nil {
				return retry.NonRetryableError(err)
			}
			resp, ok := raw.(*tablestore.DescribeTableResponse)
			if !ok || resp == nil || resp.StreamDetails == nil || !resp.StreamDetails.EnableStream {
				return retry.RetryableError(fmt.Errorf("stream not yet enabled on table %q", tableName))
			}
			if got := resp.StreamDetails.ExpirationTime; got != 24 {
				return retry.NonRetryableError(fmt.Errorf("external stream expiration = %d, want 24 so the next step can declare a matching block", got))
			}
			return nil
		})
	}
}

// checkOtsTableStreamDisabled polls DescribeTable until the table reports no enabled Stream.
func checkOtsTableStreamDisabled(resourceId string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		instanceName, tableName, client, err := otsTableTestTarget(state, resourceId)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		describe := &tablestore.DescribeTableRequest{TableName: tableName}
		return retry.RetryContext(ctx, 2*time.Minute, func() *retry.RetryError {
			raw, err := client.WithTableStoreClientContext(ctx, instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
				return tableStoreClient.DescribeTable(describe)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			resp, ok := raw.(*tablestore.DescribeTableResponse)
			if !ok || resp == nil {
				return retry.NonRetryableError(fmt.Errorf("DescribeTable returned %T, want *tablestore.DescribeTableResponse", raw))
			}
			if resp.StreamDetails != nil && resp.StreamDetails.EnableStream {
				return retry.RetryableError(fmt.Errorf("stream is still enabled on table %q, want disabled after the block was removed", tableName))
			}
			return nil
		})
	}
}

func TestAccAliCloudOtsTable_streamAdoptedByConfig(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, otsTableBasicMap)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	tableConfig := map[string]interface{}{
		"instance_name": "${alicloud_ots_instance.default.name}",
		"table_name":    "${var.name}",
		"primary_key": []map[string]interface{}{
			{
				"name": "pk1",
				"type": "Integer",
			},
		},
		"time_to_live": "-1",
		"max_version":  "1",
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				// Stream is enabled outside Terraform with the exact values the next step
				// declares, so adopting the block changes only the management marker.
				Config: testAccConfig(tableConfig),
				Check: resource.ComposeTestCheckFunc(
					rac.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceId, "stream_specification_managed", "false"),
					enableOtsTableStreamExternally(resourceId),
				),
			},
			{
				// Declaring a matching block must adopt the Stream instead of leaving it
				// unmanaged, otherwise removing the block later is suppressed.
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": []map[string]interface{}{
						{
							"enable_stream":   true,
							"expiration_time": 24,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					rac.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceId, "stream_specification_managed", "true"),
					resource.TestCheckResourceAttr(resourceId, "stream_specification.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "stream_specification.0.enable_stream", "true"),
					resource.TestCheckResourceAttr(resourceId, "stream_specification.0.expiration_time", "24"),
				),
			},
			{
				// Removing the adopted block disables the Stream instead of preserving it.
				Config: testAccConfig(map[string]interface{}{
					"stream_specification": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					rac.CheckResourceExists(),
					resource.TestCheckResourceAttr(resourceId, "stream_specification_managed", "false"),
					resource.TestCheckResourceAttr(resourceId, "stream_specification.#", "0"),
					checkOtsTableStreamDisabled(resourceId),
				),
			},
		},
	})
}

func TestAccAliCloudOtsTable_highPerformance(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, otsTableBasicMap)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependenceHighperformance)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsHighPerformanceNoSupportedRegions)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"defined_column": []map[string]interface{}{
						{
							"name": "col1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": "tf-" + name,
						"table_name":    name,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"defined_column": []map[string]interface{}{
						{
							"name": "col1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
				}),
				PlanOnly: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deviation_cell_version_in_sec": "86401",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deviation_cell_version_in_sec": "86401",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_to_live": "86401",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_to_live": "86401",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_version": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_version": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_to_live":                  "-1",
					"max_version":                   "1",
					"deviation_cell_version_in_sec": "86400",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_to_live":                  "-1",
						"max_version":                   "1",
						"deviation_cell_version_in_sec": "86400",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudOtsTable_multi(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default.4"
	ra := acctest.ResourceAttrInit(resourceId, otsTableBasicMap)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}${count.index}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"defined_column": []map[string]interface{}{
						{
							"name": "col1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"count":        "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

func TestAccAliCloudOtsTable_withTableEncryption(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, otsTableBasicMap)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"defined_column": []map[string]interface{}{
						{
							"name": "col1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"enable_sse":   "true",
					"sse_key_type": "SSE_KMS_SERVICE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": "tf-" + name,
						"table_name":    name,
						"time_to_live":  "-1",
						"max_version":   "1",
						"enable_sse":    "true",
						"sse_key_type":  "SSE_KMS_SERVICE",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"defined_column": []map[string]interface{}{
						{
							"name": "col1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"enable_sse":   "true",
					"sse_key_type": "SSE_KMS_SERVICE",
				}),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudOtsTable_withTableByOKEncryption(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, otsTableBasicMap)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependenceSseByOK)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		// module name
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"defined_column": []map[string]interface{}{
						{
							"name": "col1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"enable_sse":   "true",
					"sse_key_type": "SSE_BYOK",
					"sse_key_id":   "${alicloud_kms_key.default.id}",
					"sse_role_arn": "${alicloud_ram_role.default.arn}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name": "tf-" + name,
						"table_name":    name,
						"time_to_live":  "-1",
						"max_version":   "1",
						"enable_sse":    "true",
						"sse_key_type":  "SSE_BYOK",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"defined_column": []map[string]interface{}{
						{
							"name": "col1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"enable_sse":   "true",
					"sse_key_type": "SSE_BYOK",
					"sse_key_id":   "${alicloud_kms_key.default.id}",
					"sse_role_arn": "${alicloud_ram_role.default.arn}",
				}),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudOtsTable_withAutoIncrementPrimaryKey(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"primary_key.#":                "2",
		"primary_key.0.name":           "pk1",
		"primary_key.0.type":           "Integer",
		"primary_key.0.auto_increment": "false",
		"primary_key.1.name":           "pk2",
		"primary_key.1.type":           "Integer",
		"primary_key.1.auto_increment": "true",
		"time_to_live":                 "-1",
		"max_version":                  "1",
	})
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "tf_${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
						{
							"name":           "pk2",
							"type":           "Integer",
							"auto_increment": "true",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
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

func TestAccAliCloudOtsTable_withLocalTxn(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"primary_key.#":      "1",
		"primary_key.0.name": "pk1",
		"primary_key.0.type": "Integer",
		"time_to_live":       "-1",
		"max_version":        "1",
		"enable_local_txn":   "true",
	})
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "tf_${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"time_to_live":     "-1",
					"max_version":      "1",
					"enable_local_txn": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_local_txn"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"time_to_live": "86401",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"time_to_live":     "86401",
						"enable_local_txn": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"enable_local_txn"},
			},
		},
	})
}

func TestAccAliCloudOtsTable_withAllowUpdate(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"primary_key.#":      "1",
		"primary_key.0.name": "pk1",
		"primary_key.0.type": "Integer",
		"time_to_live":       "-1",
		"max_version":        "1",
		"allow_update":       "false",
	})
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "tf_${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
					"allow_update": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"allow_update": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"allow_update": "true",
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

func TestAccAliCloudOtsTable_primaryKeyOrder(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{
		"primary_key.#":      "2",
		"primary_key.0.name": "pk1",
		"primary_key.0.type": "Integer",
		"primary_key.1.name": "pk2",
		"primary_key.1.type": "String",
		"time_to_live":       "-1",
		"max_version":        "1",
	})
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "tf_${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
						{
							"name": "pk2",
							"type": "String",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Re-apply the imported configuration so the reordered apply below
				// stays consecutive; an import step between two applies resets the
				// collection-order snapshot.
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "tf_${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
						{
							"name": "pk2",
							"type": "String",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
				}),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"primary_key": []map[string]interface{}{
						{
							"name": "pk2",
							"type": "String",
						},
						{
							"name": "pk1",
							"type": "Integer",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"primary_key.0.name": "pk2",
						"primary_key.0.type": "String",
						"primary_key.1.name": "pk1",
						"primary_key.1.type": "Integer",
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

func TestAccAliCloudOtsTable_autoIncrementValidation(t *testing.T) {
	var v *tablestore.DescribeTableResponse

	resourceId := "alicloud_ots_table.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	serviceFunc := func() interface{} {
		return ots.NewService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("testAcc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceOtsTableConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, false, connectivity.OtsCapacityNoSupportedRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name": "${alicloud_ots_instance.default.name}",
					"table_name":    "tf_${var.name}",
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "String",
						},
						{
							"name":           "pk2",
							"type":           "String",
							"auto_increment": "true",
						},
					},
					"time_to_live": "-1",
					"max_version":  "1",
				}),
				ExpectError: regexp.MustCompile("`auto_increment` can only be enabled for a primary key of type"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"primary_key": []map[string]interface{}{
						{
							"name":           "pk1",
							"type":           "Integer",
							"auto_increment": "true",
						},
					},
				}),
				ExpectError: regexp.MustCompile("`auto_increment` cannot be enabled for the first primary key"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
						{
							"name":           "pk2",
							"type":           "Integer",
							"auto_increment": "true",
						},
						{
							"name":           "pk3",
							"type":           "Integer",
							"auto_increment": "true",
						},
					},
				}),
				ExpectError: regexp.MustCompile("only one primary key can enable `auto_increment`"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"primary_key": []map[string]interface{}{
						{
							"name": "pk1",
							"type": "Integer",
						},
						{
							"name":           "pk2",
							"type":           "Integer",
							"auto_increment": "true",
						},
					},
					"enable_local_txn": "true",
				}),
				ExpectError: regexp.MustCompile("`enable_local_txn` cannot be enabled when a primary key enables `auto_increment`"),
			},
		},
	})
}

func resourceOtsTableConfigDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
	  default = "%s"
	}
	resource "alicloud_ots_instance" "default" {
	  name = "tf-${var.name}"
	  description = "${var.name}"
	  accessed_by = "Any"
	  instance_type = "%s"
	  tags = {
	    Created = "TF"
	    For = "acceptance test"
	  }
	}
	`, name, string(ots.OtsCapacity))
}

func resourceTableConfigDependenceWithTunnel(name string) string {
	return fmt.Sprintf(`
	variable "name" {
	  default = "%s"
	}
	resource "alicloud_ots_instance" "default" {
	  name = "tf-${var.name}"
	  description = "${var.name}"
	  accessed_by = "Any"
	  instance_type = "%s"
	  tags = {
	    Created = "TF"
	    For = "acceptance test"
	  }
	}
	resource "alicloud_ots_tunnel" "default" {
	  instance_name = "${alicloud_ots_instance.default.name}"
	  table_name = "${alicloud_ots_table.default.table_name}"
	  tunnel_name = "${var.name}"
	  tunnel_type = "BaseAndStream"
	}
	`, name, string(ots.OtsCapacity))
}

func resourceOtsTableConfigDependenceSseByOK(name string) string {
	return fmt.Sprintf(`
	resource "alicloud_ram_role" "default" {
		name        = "tf-${var.name}"
		document    = <<EOF
		  {
			"Statement": [
			  {
				"Action": "sts:AssumeRole",
				"Effect": "Allow",
				"Principal": {
				  "Service": [
					  "ots.aliyuncs.com"
	  
				  ]
				}
			  }
			],
			"Version": "1"
		  }
		  EOF
		description = "this is TfOtsAccessKMS role."
	  }
	  resource "alicloud_ram_policy" "default" {
		policy_name     = "tf-${var.name}"
		policy_document = <<EOF
		{
		  "Statement": [
			{
			  "Effect": "Allow",
			  "Action": [
					  "kms:Decrypt",
					  "kms:GenerateDataKey"
				  ],
				  "Resource": [
					  "*"
				  ]
			}
		  ],
			"Version": "1"
		}
		EOF
		description     = "this is a policy"
	  }
	  
	  resource "alicloud_ram_role_policy_attachment" "default" {
		policy_name = alicloud_ram_policy.default.policy_name
		policy_type = alicloud_ram_policy.default.type
		role_name   = alicloud_ram_role.default.name
	  }
	  
	  resource "alicloud_kms_key" "default" {
		description            = "Hello KMS"
		pending_window_in_days = "7"
		status                 = "Enabled"
	  }


	variable "name" {
	  default = "%s"
	}
	resource "alicloud_ots_instance" "default" {
	  name = "tf-${var.name}"
	  description = "${var.name}"
	  accessed_by = "Any"
	  instance_type = "%s"
	  tags = {
	    Created = "TF"
	    For = "acceptance test"
	  }
	}
	`, name, string(ots.OtsCapacity))
}

func resourceOtsTableConfigDependenceHighperformance(name string) string {
	return fmt.Sprintf(`
	variable "name" {
	  default = "%s"
	}
	resource "alicloud_ots_instance" "default" {
	  name = "tf-${var.name}"
	  description = "${var.name}"
	  accessed_by = "Any"
	  instance_type = "%s"
	  tags = {
	    Created = "TF"
	    For = "acceptance test"
	  }
	}
	`, name, string(ots.OtsHighPerformance))
}

var otsTableBasicMap = map[string]string{
	"primary_key.#":                 "1",
	"primary_key.0.name":            "pk1",
	"primary_key.0.type":            "Integer",
	"time_to_live":                  "-1",
	"max_version":                   "1",
	"deviation_cell_version_in_sec": "86400",
}

func testAccCheckOtsTableExist(n string, table *tablestore.DescribeTableResponse) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found OTS table: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("no OTS table ID is set")
		}

		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		otsService := ots.NewService(client)

		response, err := otsService.DescribeOtsTable(rs.Primary.ID)

		if err != nil {
			return fmt.Errorf("Error finding OTS table %s: %#v", rs.Primary.ID, err)
		}

		table = response
		return nil
	}
}

func testAccCheckOtsTableDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ots_table" {
			continue
		}

		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		otsService := ots.NewService(client)

		if _, err := otsService.DescribeOtsTable(rs.Primary.ID); err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		}
		return fmt.Errorf("error! Ots table still exists")
	}

	return nil
}

const (
	unitInstanceName = "terraform-ex"
	unitTableName    = "terraform_example"
	unitResourceId   = "terraform-ex:terraform_example"
	// This is the SDK's hcl2shim.UnknownVariableValue sentinel for legacy ResourceConfig fixtures.
	unitUnknownVariableValue = "74D93920-ED26-11E3-AC10-0800200C9A66"
)

type unitCall struct {
	path string
	body []byte
}

type unitStream struct {
	enabled    bool
	expiration int32
}

type unitFailure struct {
	path       string
	code       string
	message    string
	times      int
	disconnect bool
	trailerEOF bool
}

// unitGateway replays the OTS REST and Tablestore endpoints so the resource entry points can be
// exercised without a cloud account and every serialized request can be asserted.
type unitGateway struct {
	mu                      sync.Mutex
	stream                  unitStream
	calls                   []unitCall
	failures                []*unitFailure
	onCall                  func(path string)
	waitForCancellationPath string
	requestCanceled         chan struct{}
}

func (g *unitGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	g.mu.Lock()
	g.calls = append(g.calls, unitCall{path: r.URL.Path, body: body})
	stream := g.stream
	failure := g.takeFailureLocked(r.URL.Path)
	onCall := g.onCall
	g.mu.Unlock()

	if onCall != nil {
		onCall(r.URL.Path)
	}
	if r.URL.Path == g.waitForCancellationPath {
		select {
		case <-r.Context().Done():
			select {
			case g.requestCanceled <- struct{}{}:
			default:
			}
			return
		case <-time.After(2 * time.Second):
		}
	}

	if failure != nil {
		if failure.trailerEOF {
			conn, rw, hijackErr := w.(http.Hijacker).Hijack()
			if hijackErr != nil {
				return
			}
			payload, marshalErr := proto.Marshal(unitUpdateResponse(stream))
			if marshalErr == nil {
				_, _ = fmt.Fprintf(rw, "HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\n\r\n%x\r\n", len(payload))
				_, _ = rw.Write(payload)
				_, _ = fmt.Fprint(rw, "\r\n0\r\nX")
				_ = rw.Flush()
			}
			_ = conn.Close()
			return
		}
		if failure.disconnect {
			conn, _, hijackErr := w.(http.Hijacker).Hijack()
			if hijackErr == nil {
				_ = conn.Close()
			}
			return
		}
		writeUnitError(w, failure.code, failure.message)
		return
	}

	switch r.URL.Path {
	case "/v2/openapi/getinstance":
		payload, err := json.Marshal(map[string]interface{}{
			"InstanceName": r.URL.Query().Get("InstanceName"),
		})
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	case "/CreateTable":
		w.WriteHeader(http.StatusOK)
	case "/DescribeTable":
		request := new(otsprotocol.DescribeTableRequest)
		if err := proto.Unmarshal(body, request); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		writeUnitProto(w, unitDescribeResponse(request.GetTableName(), stream))
	case "/UpdateTable":
		request := new(otsprotocol.UpdateTableRequest)
		if err := proto.Unmarshal(body, request); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if spec := request.GetStreamSpec(); spec != nil {
			stream.enabled = spec.GetEnableStream()
			if stream.enabled {
				stream.expiration = spec.GetExpirationTime()
			}
			g.mu.Lock()
			g.stream = stream
			g.mu.Unlock()
		}
		writeUnitProto(w, unitUpdateResponse(stream))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (g *unitGateway) takeFailureLocked(path string) *unitFailure {
	for _, failure := range g.failures {
		if failure.path == path && failure.times > 0 {
			failure.times--
			return failure
		}
	}
	return nil
}

func (g *unitGateway) bodies(path string) [][]byte {
	g.mu.Lock()
	defer g.mu.Unlock()
	var result [][]byte
	for _, call := range g.calls {
		if call.path == path {
			result = append(result, call.body)
		}
	}
	return result
}

func (g *unitGateway) count(path string) int {
	return len(g.bodies(path))
}

func (g *unitGateway) paths() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	paths := make([]string, 0, len(g.calls))
	for _, call := range g.calls {
		paths = append(paths, call.path)
	}
	return paths
}

func writeUnitError(w http.ResponseWriter, code, message string) {
	payload, err := proto.Marshal(&otsprotocol.Error{Code: proto.String(code), Message: proto.String(message)})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusForbidden)
	_, _ = w.Write(payload)
}

func writeUnitProto(w http.ResponseWriter, message proto.Message) {
	payload, err := proto.Marshal(message)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func unitTableOptions() *otsprotocol.TableOptions {
	return &otsprotocol.TableOptions{
		TimeToLive:                proto.Int32(-1),
		MaxVersions:               proto.Int32(1),
		DeviationCellVersionInSec: proto.Int64(86400),
	}
}

func unitReservedThroughput() *otsprotocol.ReservedThroughputDetails {
	return &otsprotocol.ReservedThroughputDetails{
		CapacityUnit:     &otsprotocol.CapacityUnit{Read: proto.Int32(0), Write: proto.Int32(0)},
		LastIncreaseTime: proto.Int64(0),
	}
}

func unitStreamDetails(stream unitStream) *otsprotocol.StreamDetails {
	details := &otsprotocol.StreamDetails{EnableStream: proto.Bool(stream.enabled)}
	if stream.enabled {
		details.StreamId = proto.String("unit-stream-id")
		details.ExpirationTime = proto.Int32(stream.expiration)
		details.LastEnableTime = proto.Int64(1700000000)
	}
	return details
}

func unitDescribeResponse(tableName string, stream unitStream) *otsprotocol.DescribeTableResponse {
	primaryKeyType := otsprotocol.PrimaryKeyType_INTEGER
	return &otsprotocol.DescribeTableResponse{
		TableMeta: &otsprotocol.TableMeta{
			TableName:  proto.String(tableName),
			PrimaryKey: []*otsprotocol.PrimaryKeySchema{{Name: proto.String("pk1"), Type: &primaryKeyType}},
		},
		ReservedThroughputDetails: unitReservedThroughput(),
		TableOptions:              unitTableOptions(),
		TableStatus:               otsprotocol.TableStatus_ACTIVE.Enum(),
		StreamDetails:             unitStreamDetails(stream),
	}
}

func unitUpdateResponse(stream unitStream) *otsprotocol.UpdateTableResponse {
	return &otsprotocol.UpdateTableResponse{
		ReservedThroughputDetails: unitReservedThroughput(),
		TableOptions:              unitTableOptions(),
		StreamDetails:             unitStreamDetails(stream),
	}
}

func newUnitClient(t *testing.T, server *httptest.Server) *connectivity.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("unit-access-key").
		SetAccessKeySecret("unit-secret-key"))
	if err != nil {
		t.Fatalf("create unit credential: %s", err)
	}
	endpoints := &sync.Map{}
	// The ROA client appends the path to this value directly, so it must stay a bare host.
	endpoints.Store("tablestore", server.Listener.Addr().String())
	config := &connectivity.Config{
		Region:               connectivity.Hangzhou,
		RegionId:             "cn-hangzhou",
		AccessKey:            "unit-access-key",
		SecretKey:            "unit-secret-key",
		AccountType:          "Domestic",
		Protocol:             "HTTP",
		Endpoints:            endpoints,
		OtsEndpoint:          server.URL,
		SkipRegionValidation: true,
		Credential:           credential,
	}
	client, err := connectivity.NewClient(config)
	if err != nil {
		t.Fatalf("create unit client: %s", err)
	}
	return client
}

func unitRaw(streamSpec []interface{}) map[string]interface{} {
	raw := map[string]interface{}{
		"instance_name": unitInstanceName,
		"table_name":    unitTableName,
		"primary_key": []interface{}{
			map[string]interface{}{"name": "pk1", "type": "Integer"},
		},
		"time_to_live": -1,
		"max_version":  1,
	}
	if streamSpec != nil {
		raw["stream_specification"] = streamSpec
	}
	return raw
}

func unitStreamConfig(enableStream bool, expirationTime int) []interface{} {
	spec := map[string]interface{}{"enable_stream": enableStream}
	if enableStream {
		spec["expiration_time"] = expirationTime
	}
	return []interface{}{spec}
}

func unitRawWithDefinedColumns(columns []interface{}) map[string]interface{} {
	raw := unitRaw(nil)
	raw["defined_column"] = columns
	return raw
}

// unitStreamRawConfig builds the raw (cty) configuration CustomizeDiff reads for a stream spec.
func unitStreamRawConfig(spec []interface{}) cty.Value {
	streamType := cty.Object(map[string]cty.Type{"enable_stream": cty.Bool, "expiration_time": cty.Number})
	if len(spec) == 0 || spec[0] == nil {
		return cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.NullVal(cty.List(streamType))})
	}
	specMap, _ := spec[0].(map[string]interface{})
	enableStream := cty.NullVal(cty.Bool)
	switch value := specMap["enable_stream"].(type) {
	case bool:
		enableStream = cty.BoolVal(value)
	case string:
		if value == unitUnknownVariableValue {
			enableStream = cty.UnknownVal(cty.Bool)
		}
	}
	expirationTime := cty.NullVal(cty.Number)
	switch value := specMap["expiration_time"].(type) {
	case int:
		expirationTime = cty.NumberIntVal(int64(value))
	case string:
		if value == unitUnknownVariableValue {
			expirationTime = cty.UnknownVal(cty.Number)
		}
	}
	return cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
		"enable_stream":   enableStream,
		"expiration_time": expirationTime,
	})})})
}

func unitUnknownStreamConfig() []interface{} {
	return []interface{}{map[string]interface{}{
		"enable_stream":   unitUnknownVariableValue,
		"expiration_time": 24,
	}}
}

func unitStateStream(t *testing.T, d *schema.ResourceData) unitStream {
	t.Helper()
	specs, _ := d.Get("stream_specification").([]interface{})
	if len(specs) == 0 || specs[0] == nil {
		return unitStream{}
	}
	spec := specs[0].(map[string]interface{})
	stream := unitStream{}
	stream.enabled, _ = spec["enable_stream"].(bool)
	expirationTime, _ := spec["expiration_time"].(int)
	stream.expiration = int32(expirationTime)
	return stream
}

func unitDiffResource(unitResource *schema.Resource, ctx context.Context, state *sdkterraform.InstanceState, config cty.Value, raw map[string]interface{}, meta interface{}) (*sdkterraform.InstanceDiff, error) {
	diff, err := unitResource.Diff(ctx, state, sdkterraform.NewResourceConfigRaw(raw), meta)
	if diff != nil {
		diff.RawConfig = config
	}
	return diff, err
}

func unitApplyResource(unitResource *schema.Resource, ctx context.Context, state *sdkterraform.InstanceState, diff *sdkterraform.InstanceDiff, meta interface{}) (*schema.ResourceData, error) {
	appliedState, diags := unitResource.Apply(ctx, state, diff, meta)
	if diags.HasError() {
		return nil, fmt.Errorf("%s: %s", diags[0].Summary, diags[0].Detail)
	}
	if appliedState == nil {
		return nil, nil
	}
	d, err := schema.InternalMap(unitResource.Schema).Data(appliedState, nil)
	if err != nil {
		return nil, fmt.Errorf("build applied resource data: %w", err)
	}
	return d, nil
}

func unitCreateResource(t *testing.T, ctx context.Context, spec []interface{}, client *connectivity.AliyunClient) (*schema.ResourceData, error) {
	t.Helper()
	unitResource := ots.ResourceOtsTable()
	diff, err := unitDiffResource(unitResource, ctx, nil, unitStreamRawConfig(spec), unitRaw(spec), client)
	if err != nil {
		return nil, err
	}
	if diff == nil {
		t.Fatal("create plan is empty")
	}
	return unitApplyResource(unitResource, ctx, nil, diff, client)
}

func unitTableState(t *testing.T, unitResource *schema.Resource, spec []interface{}, managed, setManaged bool) *sdkterraform.InstanceState {
	t.Helper()
	data := schema.TestResourceDataRaw(t, unitResource.Schema, unitRaw(spec))
	data.SetId(unitResourceId)
	if setManaged {
		if err := data.Set("stream_specification_managed", managed); err != nil {
			t.Fatalf("set stream_specification_managed: %s", err)
		}
	}
	return data.State()
}

func unitUpdateResource(t *testing.T, ctx context.Context, unitResource *schema.Resource, oldState *sdkterraform.InstanceState, spec []interface{}, client *connectivity.AliyunClient) (*schema.ResourceData, error) {
	t.Helper()
	oldState.RawConfig = unitStreamRawConfig(spec)
	diff, err := unitDiffResource(unitResource, ctx, oldState, unitStreamRawConfig(spec), unitRaw(spec), client)
	if err != nil {
		return nil, err
	}
	return unitApplyResource(unitResource, ctx, oldState, diff, client)
}

func TestUnitTableStreamCreate(t *testing.T) {
	t.Run("enabled stream is sent and response is read back", func(t *testing.T) {
		gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 48}}
		server := httptest.NewServer(gateway)
		defer server.Close()

		d, err := unitCreateResource(t, context.Background(), unitStreamConfig(true, 24), newUnitClient(t, server))
		if err != nil {
			t.Fatalf("Create with stream: %s (requests: %v)", err, gateway.paths())
		}

		payload := unitCreateTablePayload(t, gateway)
		if payload.GetStreamSpec() == nil {
			t.Fatalf("CreateTable payload has no stream_spec")
		}
		if !payload.GetStreamSpec().GetEnableStream() {
			t.Fatalf("CreateTable payload enable_stream = false, want true")
		}
		if got := payload.GetStreamSpec().GetExpirationTime(); got != 24 {
			t.Fatalf("CreateTable payload expiration_time = %d, want 24", got)
		}

		stream := unitStateStream(t, d)
		if !stream.enabled {
			t.Fatalf("state enable_stream = false, want true")
		}
		if stream.expiration != 48 {
			t.Fatalf("state expiration_time = %d, want the DescribeTable value 48", stream.expiration)
		}
	})

	t.Run("absent block sends no stream specification", func(t *testing.T) {
		gateway := &unitGateway{}
		server := httptest.NewServer(gateway)
		defer server.Close()

		_, err := unitCreateResource(t, context.Background(), nil, newUnitClient(t, server))
		if err != nil {
			t.Fatalf("Create without stream: %s (requests: %v)", err, gateway.paths())
		}

		payload := unitCreateTablePayload(t, gateway)
		if payload.GetStreamSpec() != nil {
			t.Fatalf("CreateTable payload stream_spec = %#v, want omitted", payload.GetStreamSpec())
		}
	})

	t.Run("explicit false block sends no stream specification", func(t *testing.T) {
		gateway := &unitGateway{}
		server := httptest.NewServer(gateway)
		defer server.Close()

		_, err := unitCreateResource(t, context.Background(), unitStreamConfig(false, 0), newUnitClient(t, server))
		if err != nil {
			t.Fatalf("Create with disabled stream: %s (requests: %v)", err, gateway.paths())
		}

		payload := unitCreateTablePayload(t, gateway)
		if payload.GetStreamSpec() != nil {
			t.Fatalf("CreateTable payload stream_spec = %#v, want omitted", payload.GetStreamSpec())
		}
	})

	t.Run("transient quota exhaustion is retried", func(t *testing.T) {
		gateway := &unitGateway{
			stream: unitStream{enabled: true, expiration: 24},
			failures: []*unitFailure{{
				path:    "/CreateTable",
				code:    "OTSQuotaExhausted",
				message: "Too frequent table operations.",
				times:   1,
			}},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		d, err := unitCreateResource(t, context.Background(), unitStreamConfig(true, 24), newUnitClient(t, server))
		if err != nil {
			t.Fatalf("Create with a transient quota error: %s (requests: %v)", err, gateway.paths())
		}
		if calls := gateway.count("/CreateTable"); calls != 2 {
			t.Fatalf("CreateTable calls = %d, want 2 so the transient error is retried", calls)
		}
		if stream := unitStateStream(t, d); !stream.enabled || stream.expiration != 24 {
			t.Fatalf("state stream = %#v, want enabled with 24", stream)
		}
	})

	t.Run("permanent quota exhaustion fails fast", func(t *testing.T) {
		gateway := &unitGateway{
			stream: unitStream{enabled: true, expiration: 24},
			failures: []*unitFailure{{
				path:    "/CreateTable",
				code:    "OTSQuotaExhausted",
				message: "Number of tables exceeds the upper limit.",
				times:   1,
			}},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		if _, err := unitCreateResource(t, context.Background(), unitStreamConfig(true, 24), newUnitClient(t, server)); err == nil {
			t.Fatalf("Create with a permanent quota error succeeded, want failure")
		}
		if calls := gateway.count("/CreateTable"); calls != 1 {
			t.Fatalf("CreateTable calls = %d, want 1 so the permanent error is not retried", calls)
		}
	})
}

func unitCreateTablePayload(t *testing.T, gateway *unitGateway) *otsprotocol.CreateTableRequest {
	t.Helper()
	bodies := gateway.bodies("/CreateTable")
	if len(bodies) != 1 {
		t.Fatalf("CreateTable calls = %d, want exactly 1 (requests: %v)", len(bodies), gateway.paths())
	}
	payload := new(otsprotocol.CreateTableRequest)
	if err := proto.Unmarshal(bodies[0], payload); err != nil {
		t.Fatalf("decode CreateTable payload: %s", err)
	}
	return payload
}

func unitUpdateTablePayloads(t *testing.T, gateway *unitGateway) []*otsprotocol.UpdateTableRequest {
	t.Helper()
	bodies := gateway.bodies("/UpdateTable")
	if len(bodies) == 0 {
		t.Fatalf("UpdateTable was not called (requests: %v)", gateway.paths())
	}
	payloads := make([]*otsprotocol.UpdateTableRequest, 0, len(bodies))
	for i, body := range bodies {
		payload := new(otsprotocol.UpdateTableRequest)
		if err := proto.Unmarshal(body, payload); err != nil {
			t.Fatalf("decode UpdateTable payload %d: %s", i, err)
		}
		payloads = append(payloads, payload)
	}
	return payloads
}

func TestUnitTableStreamUpdate(t *testing.T) {
	unitResource := ots.ResourceOtsTable()

	update := func(t *testing.T, gateway *unitGateway, server *httptest.Server, oldStream, newSpec []interface{}) (*schema.ResourceData, error) {
		t.Helper()
		oldState := unitTableState(t, unitResource, oldStream, true, oldStream != nil)
		return unitUpdateResource(t, context.Background(), unitResource, oldState, newSpec, newUnitClient(t, server))
	}

	t.Run("retention update sends the new value only", func(t *testing.T) {
		gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 24}}
		server := httptest.NewServer(gateway)
		defer server.Close()

		d, err := update(t, gateway, server, unitStreamConfig(true, 24), unitStreamConfig(true, 168))
		if err != nil {
			t.Fatalf("Update: %s (requests: %v)", err, gateway.paths())
		}

		payloads := unitUpdateTablePayloads(t, gateway)
		if len(payloads) != 1 {
			t.Fatalf("UpdateTable calls = %d, want exactly 1", len(payloads))
		}
		for i, payload := range payloads {
			if payload.GetTableOptions() != nil {
				t.Fatalf("UpdateTable call %d must not send table_options", i)
			}
		}
		payload := payloads[len(payloads)-1]
		if payload.GetStreamSpec() == nil {
			t.Fatalf("UpdateTable payload has no stream_spec")
		}
		if !payload.GetStreamSpec().GetEnableStream() {
			t.Fatalf("UpdateTable payload enable_stream = false, want true")
		}
		if got := payload.GetStreamSpec().GetExpirationTime(); got != 168 {
			t.Fatalf("UpdateTable payload expiration_time = %d, want 168", got)
		}

		stream := unitStateStream(t, d)
		if !stream.enabled || stream.expiration != 168 {
			t.Fatalf("state stream = %#v, want enabled with 168", stream)
		}
	})

	t.Run("transient quota exhaustion is retried", func(t *testing.T) {
		gateway := &unitGateway{
			stream: unitStream{enabled: true, expiration: 24},
			failures: []*unitFailure{{
				path:    "/UpdateTable",
				code:    "OTSQuotaExhausted",
				message: "Too frequent table operations.",
				times:   1,
			}},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		d, err := update(t, gateway, server, unitStreamConfig(true, 24), unitStreamConfig(true, 168))
		if err != nil {
			t.Fatalf("Update with a transient quota error: %s (requests: %v)", err, gateway.paths())
		}
		if calls := gateway.count("/UpdateTable"); calls != 2 {
			t.Fatalf("UpdateTable calls = %d, want 2 so the transient error is retried", calls)
		}
		if stream := unitStateStream(t, d); !stream.enabled || stream.expiration != 168 {
			t.Fatalf("state stream = %#v, want enabled with 168", stream)
		}
	})

	for _, tc := range []struct {
		name    string
		failure *unitFailure
	}{
		{name: "storage server busy is retried", failure: &unitFailure{path: "/UpdateTable", code: "OTSStorageServerBusy", message: "Storage server is busy.", times: 1}},
		{name: "connection EOF is retried", failure: &unitFailure{path: "/UpdateTable", times: 1, disconnect: true}},
		{name: "error text containing EOF is retried", failure: &unitFailure{path: "/UpdateTable", times: 1, trailerEOF: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gateway := &unitGateway{
				stream:   unitStream{enabled: true, expiration: 24},
				failures: []*unitFailure{tc.failure},
			}
			server := httptest.NewServer(gateway)
			defer server.Close()

			d, err := update(t, gateway, server, unitStreamConfig(true, 24), unitStreamConfig(true, 168))
			if err != nil {
				t.Fatalf("Update with a temporary failure: %s (requests: %v)", err, gateway.paths())
			}
			if calls := gateway.count("/UpdateTable"); calls != 2 {
				t.Fatalf("UpdateTable calls = %d, want 2 so the temporary failure is retried", calls)
			}
			if stream := unitStateStream(t, d); !stream.enabled || stream.expiration != 168 {
				t.Fatalf("state stream = %#v, want enabled with 168", stream)
			}
		})
	}

	t.Run("permanent quota exhaustion fails fast", func(t *testing.T) {
		gateway := &unitGateway{
			stream: unitStream{enabled: true, expiration: 24},
			failures: []*unitFailure{{
				path:    "/UpdateTable",
				code:    "OTSQuotaExhausted",
				message: "Number of tables exceeds the upper limit.",
				times:   1,
			}},
		}
		server := httptest.NewServer(gateway)
		defer server.Close()

		if _, err := update(t, gateway, server, unitStreamConfig(true, 24), unitStreamConfig(true, 168)); err == nil {
			t.Fatalf("Update with a permanent quota error succeeded, want failure")
		}
		if calls := gateway.count("/UpdateTable"); calls != 1 {
			t.Fatalf("UpdateTable calls = %d, want 1 so the permanent error is not retried", calls)
		}
	})

	t.Run("removing the block disables stream", func(t *testing.T) {
		gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 12}}
		server := httptest.NewServer(gateway)
		defer server.Close()

		d, err := update(t, gateway, server, unitStreamConfig(true, 12), nil)
		if err != nil {
			t.Fatalf("Update: %s (requests: %v)", err, gateway.paths())
		}

		payloads := unitUpdateTablePayloads(t, gateway)
		for i, payload := range payloads {
			if payload.GetTableOptions() != nil {
				t.Fatalf("UpdateTable call %d must not send table_options", i)
			}
			if payload.GetStreamSpec() == nil {
				t.Fatalf("UpdateTable call %d has no stream_spec", i)
			}
			if payload.GetStreamSpec().GetEnableStream() {
				t.Fatalf("UpdateTable call %d enable_stream = true, want false", i)
			}
			if payload.GetStreamSpec().ExpirationTime != nil {
				t.Fatalf("UpdateTable call %d expiration_time = %d, want omitted", i, payload.GetStreamSpec().GetExpirationTime())
			}
		}

		if stream := unitStateStream(t, d); stream.enabled {
			t.Fatalf("state stream = %#v, want disabled", stream)
		}
	})

	t.Run("omitting enable_stream converges like an explicit false", func(t *testing.T) {
		gateway := &unitGateway{}
		server := httptest.NewServer(gateway)
		defer server.Close()

		// The table has no Stream and the state carries no block while it stays managed:
		// a declared block that omits enable_stream resolves to the default false, so the
		// plan must stay convergent instead of re-sending a disable request forever.
		omittedSpec := []interface{}{map[string]interface{}{}}
		d, err := update(t, gateway, server, nil, omittedSpec)
		if err != nil {
			t.Fatalf("Update with an omitted enable_stream: %s (requests: %v)", err, gateway.paths())
		}
		if calls := gateway.count("/UpdateTable"); calls != 0 {
			t.Fatalf("UpdateTable calls = %d, want 0 so the omitted default converges", calls)
		}
		if stream := unitStateStream(t, d); stream.enabled {
			t.Fatalf("state stream = %#v, want disabled", stream)
		}
		if managed, _ := d.Get("stream_specification_managed").(bool); !managed {
			t.Fatalf("state stream_specification_managed = %v, want true for a declared block", managed)
		}
	})

	t.Run("omitting enable_stream disables an existing stream like an explicit false", func(t *testing.T) {
		gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 12}}
		server := httptest.NewServer(gateway)
		defer server.Close()

		omittedSpec := []interface{}{map[string]interface{}{}}
		d, err := update(t, gateway, server, unitStreamConfig(true, 12), omittedSpec)
		if err != nil {
			t.Fatalf("Update with an omitted enable_stream: %s (requests: %v)", err, gateway.paths())
		}
		payloads := unitUpdateTablePayloads(t, gateway)
		if len(payloads) != 1 {
			t.Fatalf("UpdateTable calls = %d, want exactly 1 to disable the stream", len(payloads))
		}
		if spec := payloads[0].GetStreamSpec(); spec == nil || spec.GetEnableStream() {
			t.Fatalf("UpdateTable stream_spec = %#v, want disabled", spec)
		}
		if stream := unitStateStream(t, d); stream.enabled {
			t.Fatalf("state stream = %#v, want disabled", stream)
		}
	})

	t.Run("a matching block adopts an external stream and its removal disables it", func(t *testing.T) {
		gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 24}}
		server := httptest.NewServer(gateway)
		defer server.Close()

		client := newUnitClient(t, server)
		ctx := context.Background()
		// The gateway reports an externally enabled Stream whose values already match the
		// declared block, so the only plan entry is the management marker adoption.
		externalState := unitTableState(t, unitResource, unitStreamConfig(true, 24), false, true)
		d, err := unitUpdateResource(t, ctx, unitResource, externalState, unitStreamConfig(true, 24), client)
		if err != nil {
			t.Fatalf("adopt: %s (requests: %v)", err, gateway.paths())
		}
		if calls := gateway.count("/UpdateTable"); calls != 0 {
			t.Fatalf("adoption sent %d UpdateTable requests, want none while the values match", calls)
		}
		if managed, _ := d.Get("stream_specification_managed").(bool); !managed {
			t.Fatalf("state stream_specification_managed = %v, want true after adoption", managed)
		}
		if stream := unitStateStream(t, d); !stream.enabled || stream.expiration != 24 {
			t.Fatalf("state stream = %#v, want enabled with 24 after adoption", stream)
		}

		d, err = unitUpdateResource(t, ctx, unitResource, d.State(), nil, client)
		if err != nil {
			t.Fatalf("remove: %s (requests: %v)", err, gateway.paths())
		}
		payloads := unitUpdateTablePayloads(t, gateway)
		if len(payloads) != 1 {
			t.Fatalf("UpdateTable calls = %d, want exactly 1 to disable the adopted stream", len(payloads))
		}
		if spec := payloads[0].GetStreamSpec(); spec == nil || spec.GetEnableStream() {
			t.Fatalf("UpdateTable stream_spec = %#v, want disabled", spec)
		}
		if stream := unitStateStream(t, d); stream.enabled {
			t.Fatalf("state stream = %#v, want disabled after removal", stream)
		}
		if managed, _ := d.Get("stream_specification_managed").(bool); managed {
			t.Fatalf("state stream_specification_managed = %v, want false after the block is gone", managed)
		}
	})

	t.Run("unknown switch resolves to true and sends an enable request", func(t *testing.T) {
		gateway := &unitGateway{}
		server := httptest.NewServer(gateway)
		defer server.Close()

		oldState := unitTableState(t, unitResource, nil, false, false)
		unknownSpec := unitUnknownStreamConfig()
		client := newUnitClient(t, server)
		unknownDiff, err := unitDiffResource(unitResource, context.Background(), oldState, unitStreamRawConfig(unknownSpec), unitRaw(unknownSpec), client)
		if err != nil {
			t.Fatalf("plan with an unknown switch: %s", err)
		}
		if unknownDiff == nil {
			t.Fatal("unknown switch produced an empty plan")
		}
		enableDiff := unknownDiff.Attributes["stream_specification.0.enable_stream"]
		if enableDiff == nil || !enableDiff.NewComputed {
			t.Fatalf("unknown enable_stream plan = %#v, want NewComputed=true", enableDiff)
		}
		expirationDiff := unknownDiff.Attributes["stream_specification.0.expiration_time"]
		if expirationDiff == nil || expirationDiff.New != "24" || expirationDiff.NewComputed {
			t.Fatalf("known expiration_time plan = %#v, want New=24 and NewComputed=false", expirationDiff)
		}
		if calls := gateway.count("/UpdateTable"); calls != 0 {
			t.Fatalf("planning sent %d UpdateTable requests, want none", calls)
		}

		enableDiff.New = "true"
		enableDiff.NewComputed = false
		unknownDiff.RawConfig = unitStreamRawConfig(unitStreamConfig(true, 24))
		d, err := unitApplyResource(unitResource, context.Background(), oldState, unknownDiff, client)
		if err != nil {
			t.Fatalf("Update after the switch resolved to true: %s (requests: %v)", err, gateway.paths())
		}
		payloads := unitUpdateTablePayloads(t, gateway)
		if len(payloads) != 1 {
			t.Fatalf("UpdateTable calls = %d, want exactly 1", len(payloads))
		}
		spec := payloads[0].GetStreamSpec()
		if spec == nil || !spec.GetEnableStream() || spec.GetExpirationTime() != 24 {
			t.Fatalf("UpdateTable stream_spec = %#v, want enabled with expiration 24", spec)
		}
		if stream := unitStateStream(t, d); !stream.enabled || stream.expiration != 24 {
			t.Fatalf("state stream = %#v, want enabled with 24", stream)
		}
	})
}

func TestUnitTableStreamResolvedValidation(t *testing.T) {
	cases := []struct {
		name            string
		resolvedValue   string
		resolvedRaw     int
		wantErrorDetail string
	}{
		{name: "missing retention", resolvedValue: "", resolvedRaw: 0, wantErrorDetail: "got 0"},
		{name: "zero retention", resolvedValue: "0", resolvedRaw: 0, wantErrorDetail: "got 0"},
		{name: "retention above range", resolvedValue: "169", resolvedRaw: 169, wantErrorDetail: "got 169"},
	}
	for _, lifecycle := range []string{"create", "update"} {
		for _, tc := range cases {
			t.Run(lifecycle+" with unknown expiration resolving to "+tc.name, func(t *testing.T) {
				gateway := &unitGateway{}
				server := httptest.NewServer(gateway)
				defer server.Close()
				unitResource := ots.ResourceOtsTable()
				client := newUnitClient(t, server)
				unknownSpec := []interface{}{map[string]interface{}{
					"enable_stream":   true,
					"expiration_time": unitUnknownVariableValue,
				}}
				var oldState *sdkterraform.InstanceState
				if lifecycle == "update" {
					oldState = unitTableState(t, unitResource, nil, false, false)
				}
				diff, err := unitDiffResource(unitResource, context.Background(), oldState, unitStreamRawConfig(unknownSpec), unitRaw(unknownSpec), client)
				if err != nil {
					t.Fatalf("plan with unknown expiration_time: %s", err)
				}
				if diff == nil {
					t.Fatal("unknown expiration_time produced an empty plan")
				}
				expirationDiff := diff.Attributes["stream_specification.0.expiration_time"]
				if expirationDiff == nil || !expirationDiff.NewComputed {
					t.Fatalf("unknown expiration_time plan = %#v, want NewComputed=true", expirationDiff)
				}
				if calls := gateway.count("/CreateTable") + gateway.count("/UpdateTable"); calls != 0 {
					t.Fatalf("planning sent %d table write requests, want none", calls)
				}

				expirationDiff.New = tc.resolvedValue
				expirationDiff.NewComputed = false
				expirationDiff.NewRemoved = tc.resolvedValue == ""
				resolvedSpec := []interface{}{map[string]interface{}{"enable_stream": true}}
				if tc.resolvedValue != "" {
					resolvedSpec[0].(map[string]interface{})["expiration_time"] = tc.resolvedRaw
				}
				diff.RawConfig = unitStreamRawConfig(resolvedSpec)
				_, err = unitApplyResource(unitResource, context.Background(), oldState, diff, client)
				if err == nil {
					t.Fatal("Apply with invalid resolved expiration_time succeeded, want local validation")
				}
				if !strings.Contains(err.Error(), "`expiration_time` must be set to a value between 1 and 168") || !strings.Contains(err.Error(), tc.wantErrorDetail) {
					t.Fatalf("resolved validation error = %q, want range and %q", err, tc.wantErrorDetail)
				}
				if calls := gateway.count("/CreateTable"); calls != 0 {
					t.Fatalf("CreateTable calls = %d, want zero after invalid resolution", calls)
				}
				if calls := gateway.count("/UpdateTable"); calls != 0 {
					t.Fatalf("UpdateTable calls = %d, want zero after invalid resolution", calls)
				}
			})
		}
	}

	t.Run("unknown switch resolving to false is accepted", func(t *testing.T) {
		// Regression for the formal-review finding: a resolved disable against a state that
		// carries no enabled Stream must not send a disable the service would reject; the next
		// plan converges instead.
		gateway := &unitGateway{}
		server := httptest.NewServer(gateway)
		defer server.Close()
		unitResource := ots.ResourceOtsTable()
		client := newUnitClient(t, server)
		oldState := unitTableState(t, unitResource, nil, false, false)
		unknownSpec := unitUnknownStreamConfig()
		diff, err := unitDiffResource(unitResource, context.Background(), oldState, unitStreamRawConfig(unknownSpec), unitRaw(unknownSpec), client)
		if err != nil {
			t.Fatalf("plan with unknown enable_stream: %s", err)
		}
		enableDiff := diff.Attributes["stream_specification.0.enable_stream"]
		enableDiff.New = "false"
		enableDiff.NewComputed = false
		diff.RawConfig = unitStreamRawConfig(unitStreamConfig(false, 0))
		if _, err := unitApplyResource(unitResource, context.Background(), oldState, diff, client); err != nil {
			t.Fatalf("Apply after enable_stream resolved to false: %s (requests: %v)", err, gateway.paths())
		}
		if calls := gateway.count("/UpdateTable"); calls != 0 {
			t.Fatalf("UpdateTable calls = %d, want none for a state without an enabled stream", calls)
		}
	})

	t.Run("unknown switch resolving to false still disables an existing stream", func(t *testing.T) {
		gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 12}}
		server := httptest.NewServer(gateway)
		defer server.Close()
		unitResource := ots.ResourceOtsTable()
		client := newUnitClient(t, server)
		oldState := unitTableState(t, unitResource, unitStreamConfig(true, 12), true, true)
		unknownSpec := unitUnknownStreamConfig()
		diff, err := unitDiffResource(unitResource, context.Background(), oldState, unitStreamRawConfig(unknownSpec), unitRaw(unknownSpec), client)
		if err != nil {
			t.Fatalf("plan with unknown enable_stream: %s", err)
		}
		enableDiff := diff.Attributes["stream_specification.0.enable_stream"]
		enableDiff.New = "false"
		enableDiff.NewComputed = false
		diff.RawConfig = unitStreamRawConfig(unitStreamConfig(false, 0))
		d, err := unitApplyResource(unitResource, context.Background(), oldState, diff, client)
		if err != nil {
			t.Fatalf("Apply after enable_stream resolved to false: %s (requests: %v)", err, gateway.paths())
		}
		payloads := unitUpdateTablePayloads(t, gateway)
		if len(payloads) != 1 || payloads[0].GetStreamSpec() == nil || payloads[0].GetStreamSpec().GetEnableStream() {
			t.Fatalf("UpdateTable payloads = %#v, want one disable request", payloads)
		}
		if payloads[0].GetStreamSpec().ExpirationTime != nil {
			t.Fatalf("disable request expiration_time = %d, want omitted", payloads[0].GetStreamSpec().GetExpirationTime())
		}
		if stream := unitStateStream(t, d); stream.enabled {
			t.Fatalf("state stream = %#v, want disabled", stream)
		}
	})
}

func TestUnitTableStreamCustomizeDiff(t *testing.T) {
	unitResource := ots.ResourceOtsTable()
	priorState := func(t *testing.T, spec []interface{}, managed, setManaged bool) *sdkterraform.InstanceState {
		t.Helper()
		return unitTableState(t, unitResource, spec, managed, setManaged)
	}
	hasStreamDiff := func(diff *sdkterraform.InstanceDiff) bool {
		if diff == nil {
			return false
		}
		for key := range diff.Attributes {
			if key == "stream_specification.#" || strings.HasPrefix(key, "stream_specification.") {
				return true
			}
		}
		return false
	}
	removesStream := func(diff *sdkterraform.InstanceDiff) bool {
		if diff == nil {
			return false
		}
		attr, ok := diff.Attributes["stream_specification.#"]
		return ok && attr != nil && attr.New == "0"
	}

	cases := []struct {
		name           string
		prior          *sdkterraform.InstanceState
		spec           []interface{}
		wantError      string
		wantAttributes map[string]string
		wantComputed   []string
		wantRemoval    bool
		wantNoDiff     bool
	}{
		{
			name:           "known valid retention 24 is planned exactly",
			prior:          priorState(t, unitStreamConfig(true, 12), true, true),
			spec:           unitStreamConfig(true, 24),
			wantAttributes: map[string]string{"stream_specification.0.expiration_time": "24"},
		},
		{
			name:           "known valid retention 168 is planned exactly",
			prior:          priorState(t, unitStreamConfig(true, 24), true, true),
			spec:           unitStreamConfig(true, 168),
			wantAttributes: map[string]string{"stream_specification.0.expiration_time": "168"},
		},
		{
			name:      "enabled stream without retention is rejected",
			prior:     priorState(t, unitStreamConfig(true, 24), true, true),
			spec:      []interface{}{map[string]interface{}{"enable_stream": true}},
			wantError: "`expiration_time` must be set to a value between 1 and 168 when `enable_stream` is true",
		},
		{
			name:      "known zero retention is rejected with its value and range",
			prior:     priorState(t, unitStreamConfig(true, 24), true, true),
			spec:      unitStreamConfig(true, 0),
			wantError: "`expiration_time` must be set to a value between 1 and 168 when `enable_stream` is true, got 0",
		},
		{
			name:      "known retention 169 is rejected with its value and range",
			prior:     priorState(t, unitStreamConfig(true, 24), true, true),
			spec:      unitStreamConfig(true, 169),
			wantError: "`expiration_time` must be set to a value between 1 and 168 when `enable_stream` is true, got 169",
		},
		{
			name:           "unknown switch stays computed and known retention stays exact",
			prior:          priorState(t, unitStreamConfig(true, 12), true, true),
			spec:           unitUnknownStreamConfig(),
			wantAttributes: map[string]string{"stream_specification.0.expiration_time": "24"},
			wantComputed:   []string{"stream_specification.0.enable_stream"},
		},
		{
			name:       "unmanaged stream survives a plan without the block",
			prior:      priorState(t, unitStreamConfig(true, 24), false, true),
			spec:       nil,
			wantNoDiff: true,
		},
		{
			name:       "legacy state without the management marker keeps the stream",
			prior:      priorState(t, unitStreamConfig(true, 24), false, false),
			spec:       nil,
			wantNoDiff: true,
		},
		{
			// Regression for the formal-review finding: declaring a block whose values match
			// an unmanaged Stream must adopt management, otherwise the matching values produce
			// no diff and a later block removal is suppressed as an unmanaged Stream.
			name:           "declaring a matching block adopts an external stream",
			prior:          priorState(t, unitStreamConfig(true, 24), false, true),
			spec:           unitStreamConfig(true, 24),
			wantAttributes: map[string]string{"stream_specification_managed": "true"},
		},
		{
			name:           "declaring a changed block also adopts management",
			prior:          priorState(t, unitStreamConfig(true, 24), false, true),
			spec:           unitStreamConfig(true, 48),
			wantAttributes: map[string]string{"stream_specification.0.expiration_time": "48", "stream_specification_managed": "true"},
		},
		{
			// Adoption depends only on the block being declared, so it also runs while values
			// referenced from another resource are still unknown.
			name:           "unknown values still adopt a declared block",
			prior:          priorState(t, unitStreamConfig(true, 24), false, true),
			spec:           unitUnknownStreamConfig(),
			wantAttributes: map[string]string{"stream_specification_managed": "true"},
			wantComputed:   []string{"stream_specification.0.enable_stream"},
		},
		{
			name:        "removing a managed block disables stream",
			prior:       priorState(t, unitStreamConfig(true, 24), true, true),
			spec:        nil,
			wantRemoval: true,
		},
		{
			// Regression for the formal-review finding: a stale-true marker in a state whose
			// Stream block is gone must reset once the configuration declares no block, so a
			// Stream enabled later outside Terraform stays suppressed as unmanaged instead of
			// being disabled like a configured removal.
			name:           "a blockless configuration resets a stale management marker",
			prior:          priorState(t, nil, true, true),
			spec:           nil,
			wantAttributes: map[string]string{"stream_specification_managed": "false"},
		},
		{
			// A declared block is never planned away by its inner converged values: the count
			// diff stays visible so the planned state keeps the block and adopts management.
			name:  "explicit false on a disabled table plans the block",
			prior: priorState(t, nil, false, true),
			spec:  unitStreamConfig(false, 0),
			wantAttributes: map[string]string{
				"stream_specification.#":       "1",
				"stream_specification_managed": "true",
			},
		},
		{
			name:           "explicit false on an enabled table is planned exactly",
			prior:          priorState(t, unitStreamConfig(true, 24), true, true),
			spec:           unitStreamConfig(false, 0),
			wantAttributes: map[string]string{"stream_specification.0.enable_stream": "false"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.prior.RawConfig = unitStreamRawConfig(tc.spec)
			config := unitRaw(tc.spec)
			diff, err := unitDiffResource(unitResource, context.Background(), tc.prior, unitStreamRawConfig(tc.spec), config, nil)
			if tc.wantError != "" {
				if err == nil {
					t.Fatalf("expected a plan-time rejection containing %q", tc.wantError)
				}
				if !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("plan-time rejection = %q, want it to contain %q", err.Error(), tc.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected plan-time rejection: %s", err)
			}
			if tc.wantRemoval {
				if !removesStream(diff) {
					t.Fatalf("plan does not remove stream_specification: %#v", diff.Attributes)
				}
				return
			}
			if tc.wantNoDiff && hasStreamDiff(diff) {
				t.Fatalf("plan changes stream_specification unexpectedly: %#v", diff.Attributes)
			}
			if diff == nil && (len(tc.wantAttributes) > 0 || len(tc.wantComputed) > 0) {
				t.Fatal("plan is empty, want exact Stream attributes")
			}
			for name, want := range tc.wantAttributes {
				attr, ok := diff.Attributes[name]
				if !ok || attr == nil {
					t.Fatalf("plan has no attribute %s: %#v", name, diff.Attributes)
				}
				if attr.New != want || attr.NewComputed {
					t.Fatalf("plan attribute %s = %#v, want New=%q and NewComputed=false", name, attr, want)
				}
			}
			for _, name := range tc.wantComputed {
				attr, ok := diff.Attributes[name]
				if !ok || attr == nil || !attr.NewComputed {
					t.Fatalf("plan attribute %s = %#v, want NewComputed=true", name, attr)
				}
			}
		})
	}
}

func TestUnitTableStreamSuppress(t *testing.T) {
	unitResource := ots.ResourceOtsTable()
	schemaMap := schema.InternalMap(unitResource.Schema)
	streamType := cty.Object(map[string]cty.Type{"enable_stream": cty.Bool, "expiration_time": cty.Number})
	suppress := unitResource.Schema["stream_specification"].DiffSuppressFunc

	cases := []struct {
		name    string
		config  cty.Value
		managed string
		// key and new default to the count key and "1"; inner attribute keys set them explicitly.
		key  string
		new  string
		old  string
		want bool
	}{
		{
			// A declared block is never planned away by its converged inner values: the count key
			// stays visible so the planned state keeps the block.
			name: "a declared block's count is never suppressed",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.False, "expiration_time": cty.NullVal(cty.Number),
			})})}),
			old:  "0",
			want: false,
		},
		{
			name: "an omitted enable_stream block keeps its count visible",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.NullVal(cty.Bool), "expiration_time": cty.NullVal(cty.Number),
			})})}),
			old:  "0",
			want: false,
		},
		{
			name: "omitted enable_stream keeps an existing block visible",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.NullVal(cty.Bool), "expiration_time": cty.NullVal(cty.Number),
			})})}),
			old:  "1",
			want: false,
		},
		{
			name: "unknown switch value is never suppressed",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.UnknownVal(cty.Bool), "expiration_time": cty.UnknownVal(cty.Number),
			})})}),
			old:  "0",
			want: false,
		},
		{
			name: "enabled block is never suppressed",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.True, "expiration_time": cty.NumberIntVal(24),
			})})}),
			old:  "0",
			want: false,
		},
		{
			name:   "absent block keeps an unmanaged stream",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.NullVal(cty.List(streamType))}),
			old:    "1",
			want:   true,
		},
		{
			name:    "absent block still removes a managed stream",
			config:  cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.NullVal(cty.List(streamType))}),
			managed: "true",
			old:     "1",
			want:    false,
		},
		{
			// Regression for the formal-review finding: a list whose single element is null must
			// behave like an absent block; reading enable_stream off a known null would panic.
			name:   "null element behaves like an absent block",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.NullVal(streamType)})}),
			old:    "1",
			want:   true,
		},
		{
			name:    "null element still removes a managed stream",
			config:  cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.NullVal(streamType)})}),
			managed: "true",
			old:     "1",
			want:    false,
		},
		{
			name: "explicit false keeps an existing block visible",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.False, "expiration_time": cty.NullVal(cty.Number),
			})})}),
			old:  "1",
			want: false,
		},
		{
			// The inner enable_stream of a declared disabled block still converges: a state
			// without the block reports old="" so the zero-value diff is suppressed.
			name: "the inner enable_stream converges from an absent block",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.False, "expiration_time": cty.NullVal(cty.Number),
			})})}),
			key:  "stream_specification.0.enable_stream",
			new:  "false",
			old:  "",
			want: true,
		},
		{
			// A disable against an enabled state keeps the inner diff visible so the update runs.
			name: "the inner enable_stream stays visible against an enabled state",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.False, "expiration_time": cty.NullVal(cty.Number),
			})})}),
			key:  "stream_specification.0.enable_stream",
			new:  "false",
			old:  "true",
			want: false,
		},
		{
			name: "the inner expiration_time converges from an absent block",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.False, "expiration_time": cty.NullVal(cty.Number),
			})})}),
			key:  "stream_specification.0.expiration_time",
			new:  "0",
			old:  "",
			want: true,
		},
		{
			name: "the inner expiration_time stays visible against a set value",
			config: cty.ObjectVal(map[string]cty.Value{"stream_specification": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
				"enable_stream": cty.False, "expiration_time": cty.NullVal(cty.Number),
			})})}),
			key:  "stream_specification.0.expiration_time",
			new:  "0",
			old:  "12",
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := &sdkterraform.InstanceState{ID: unitResourceId, RawConfig: tc.config,
				Attributes: map[string]string{"id": unitResourceId}}
			if tc.managed != "" {
				state.Attributes["stream_specification_managed"] = tc.managed
			}
			d, err := schemaMap.Data(state, nil)
			if err != nil {
				t.Fatalf("build resource data: %s", err)
			}
			key := tc.key
			if key == "" {
				key = "stream_specification.#"
			}
			newValue := tc.new
			if newValue == "" {
				newValue = "1"
			}
			if got := suppress(key, tc.old, newValue, d); got != tc.want {
				t.Fatalf("suppress = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitTableStreamApplyRebuild(t *testing.T) {
	unitResource := ots.ResourceOtsTable()

	// The gRPC apply path rebuilds the instance diff from the prior state and the planned values
	// before walking it, so DiffSuppressFunc runs a second time with the planned values in the
	// config layer. The prior state marker must decide that second run exactly like it decided
	// the plan, otherwise a removal planned as a disable is suppressed at apply and the refresh
	// resurrects the block, ending in a "block count changed" apply error.
	t.Run("removing a managed block survives the apply-time rebuild", func(t *testing.T) {
		gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 24}}
		server := httptest.NewServer(gateway)
		defer server.Close()

		client := newUnitClient(t, server)
		ctx := context.Background()
		prior := unitTableState(t, unitResource, unitStreamConfig(true, 24), true, true)
		// diffFromValues pins the real configuration on the prior state before rebuilding, so the
		// suppress callback reaches the block decisions through it instead of short-circuiting.
		prior.RawConfig = unitStreamRawConfig(nil)
		// The planned values a removal produces: a blockless state with the marker reset. This is
		// what diffFromValues consumes as the diff target at apply, while the original blockless
		// configuration stays the RawConfig.
		plannedRaw := unitRaw(nil)
		plannedRaw["stream_specification_managed"] = false
		rebuilt, err := unitDiffResource(unitResource, ctx, prior, unitStreamRawConfig(nil), plannedRaw, client)
		if err != nil {
			t.Fatalf("rebuild the apply diff: %s", err)
		}
		if attr, ok := rebuilt.Attributes["stream_specification.#"]; !ok || attr == nil || attr.New != "0" {
			t.Fatalf("apply-time rebuild lost the stream removal: %#v", rebuilt.Attributes)
		}

		d, err := unitApplyResource(unitResource, ctx, prior, rebuilt, client)
		if err != nil {
			t.Fatalf("apply the rebuilt diff: %s (requests: %v)", err, gateway.paths())
		}
		payloads := unitUpdateTablePayloads(t, gateway)
		if len(payloads) != 1 {
			t.Fatalf("UpdateTable calls = %d, want exactly 1 to disable the stream", len(payloads))
		}
		if spec := payloads[0].GetStreamSpec(); spec == nil || spec.GetEnableStream() {
			t.Fatalf("UpdateTable stream_spec = %#v, want disabled", spec)
		}
		if stream := unitStateStream(t, d); stream.enabled {
			t.Fatalf("state stream = %#v, want disabled", stream)
		}
		if managed, _ := d.Get("stream_specification_managed").(bool); managed {
			t.Fatalf("state stream_specification_managed = %v, want false", managed)
		}
	})

	t.Run("a resolved false block skips the disable and keeps the block", func(t *testing.T) {
		gateway := &unitGateway{}
		server := httptest.NewServer(gateway)
		defer server.Close()

		client := newUnitClient(t, server)
		ctx := context.Background()
		// An unknown enable_stream that resolved to false against a streamless table: the planned
		// values adopt the declared block and the management marker, and no disable may run.
		prior := unitTableState(t, unitResource, nil, false, true)
		prior.RawConfig = unitStreamRawConfig(unitStreamConfig(false, 0))
		plannedRaw := unitRaw(unitStreamConfig(false, 0))
		plannedRaw["stream_specification_managed"] = true
		rebuilt, err := unitDiffResource(unitResource, ctx, prior, unitStreamRawConfig(unitStreamConfig(false, 0)), plannedRaw, client)
		if err != nil {
			t.Fatalf("rebuild the apply diff: %s", err)
		}
		if attr, ok := rebuilt.Attributes["stream_specification.#"]; !ok || attr == nil || attr.New != "1" {
			// The count entry is expected: the planned state keeps the declared block, and
			// suppressing it would plan a removal the refresh reverts.
			t.Fatalf("apply-time rebuild count = %#v, want the planned block count 1", attr)
		}

		d, err := unitApplyResource(unitResource, ctx, prior, rebuilt, client)
		if err != nil {
			t.Fatalf("apply the rebuilt diff: %s (requests: %v)", err, gateway.paths())
		}
		if calls := gateway.count("/UpdateTable"); calls != 0 {
			t.Fatalf("UpdateTable calls = %d, want 0 so no bogus disable is sent", calls)
		}
		specs, _ := d.Get("stream_specification").([]interface{})
		if len(specs) != 1 {
			t.Fatalf("stream_specification count = %d, want 1 so the planned block materializes", len(specs))
		}
		if stream := unitStateStream(t, d); stream.enabled {
			t.Fatalf("state stream = %#v, want disabled", stream)
		}
		if managed, _ := d.Get("stream_specification_managed").(bool); !managed {
			t.Fatalf("state stream_specification_managed = %v, want true", managed)
		}
	})
}

func TestUnitTableStreamUpdateCancellation(t *testing.T) {
	unitResource := ots.ResourceOtsTable()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gateway := &unitGateway{
		stream: unitStream{enabled: true, expiration: 24},
		failures: []*unitFailure{{
			path:    "/UpdateTable",
			code:    "OTSQuotaExhausted",
			message: "Too frequent table operations.",
			times:   100,
		}},
		onCall: func(path string) {
			if path == "/UpdateTable" {
				cancel()
			}
		},
		waitForCancellationPath: "/UpdateTable",
		requestCanceled:         make(chan struct{}, 1),
	}
	server := httptest.NewServer(gateway)
	defer server.Close()

	oldState := unitTableState(t, unitResource, unitStreamConfig(true, 24), true, true)
	newSpec := unitStreamConfig(true, 168)
	client := newUnitClient(t, server)
	diff, err := unitDiffResource(unitResource, context.Background(), oldState, unitStreamRawConfig(newSpec), unitRaw(newSpec), client)
	if err != nil {
		t.Fatalf("plan diff: %s", err)
	}
	if _, err := unitApplyResource(unitResource, ctx, oldState, diff, client); err == nil {
		t.Fatalf("Update after cancellation succeeded, want a cancellation error")
	}
	select {
	case <-gateway.requestCanceled:
	case <-time.After(time.Second):
		t.Fatal("the Tablestore HTTP request did not observe cancellation")
	}
	if calls := gateway.count("/UpdateTable"); calls != 1 {
		t.Fatalf("UpdateTable calls = %d, want 1 so cancellation stops the resend", calls)
	}
	time.Sleep(600 * time.Millisecond)
	if calls := gateway.count("/UpdateTable"); calls != 1 {
		t.Fatalf("UpdateTable calls after Apply returned = %d, want no background retry", calls)
	}
}

func TestUnitTableOptionsUpdateCancellation(t *testing.T) {
	unitResource := ots.ResourceOtsTable()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gateway := &unitGateway{
		failures: []*unitFailure{{
			path:    "/UpdateTable",
			code:    "OTSServerBusy",
			message: "The server is busy.",
			times:   100,
		}},
		onCall: func(path string) {
			if path == "/UpdateTable" {
				cancel()
			}
		},
		waitForCancellationPath: "/UpdateTable",
		requestCanceled:         make(chan struct{}, 1),
	}
	server := httptest.NewServer(gateway)
	defer server.Close()

	oldData := schema.TestResourceDataRaw(t, unitResource.Schema, unitRaw(nil))
	oldData.SetId(unitResourceId)
	oldState := oldData.State()
	newRaw := unitRaw(nil)
	newRaw["max_version"] = 2
	client := newUnitClient(t, server)
	diff, err := unitDiffResource(unitResource, context.Background(), oldState, unitStreamRawConfig(nil), newRaw, client)
	if err != nil {
		t.Fatalf("plan table-options diff: %s", err)
	}
	if _, err := unitApplyResource(unitResource, ctx, oldState, diff, client); err == nil {
		t.Fatal("Update after cancellation succeeded, want a cancellation error")
	}
	select {
	case <-gateway.requestCanceled:
	case <-time.After(time.Second):
		t.Fatal("the Tablestore HTTP request did not observe cancellation")
	}
	if calls := gateway.count("/UpdateTable"); calls != 1 {
		t.Fatalf("UpdateTable calls = %d, want 1 so cancellation stops the resend", calls)
	}
	time.Sleep(600 * time.Millisecond)
	if calls := gateway.count("/UpdateTable"); calls != 1 {
		t.Fatalf("UpdateTable calls after Apply returned = %d, want no background retry", calls)
	}
}

func TestUnitTableDefinedColumnUpdateCancellation(t *testing.T) {
	unitResource := ots.ResourceOtsTable()
	column := []interface{}{map[string]interface{}{"name": "col1", "type": "Integer"}}
	cases := []struct {
		name       string
		path       string
		oldColumns []interface{}
		newColumns []interface{}
	}{
		{name: "add defined column", path: "/AddDefinedColumn", oldColumns: nil, newColumns: column},
		{name: "delete defined column", path: "/DeleteDefinedColumn", oldColumns: column, newColumns: []interface{}{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			gateway := &unitGateway{
				failures: []*unitFailure{{
					path:    tc.path,
					code:    "OTSServerBusy",
					message: "The server is busy.",
					times:   100,
				}},
				onCall: func(path string) {
					if path == tc.path {
						cancel()
					}
				},
				waitForCancellationPath: tc.path,
				requestCanceled:         make(chan struct{}, 1),
			}
			server := httptest.NewServer(gateway)
			defer server.Close()

			oldData := schema.TestResourceDataRaw(t, unitResource.Schema, unitRawWithDefinedColumns(tc.oldColumns))
			oldData.SetId(unitResourceId)
			oldState := oldData.State()
			client := newUnitClient(t, server)
			diff, err := unitDiffResource(unitResource, context.Background(), oldState, unitStreamRawConfig(nil), unitRawWithDefinedColumns(tc.newColumns), client)
			if err != nil {
				t.Fatalf("plan defined-column diff: %s", err)
			}
			if _, err := unitApplyResource(unitResource, ctx, oldState, diff, client); err == nil {
				t.Fatal("Update after cancellation succeeded, want a cancellation error")
			}
			select {
			case <-gateway.requestCanceled:
			case <-time.After(time.Second):
				t.Fatal("the Tablestore HTTP request did not observe cancellation")
			}
			if calls := gateway.count(tc.path); calls != 1 {
				t.Fatalf("%s calls = %d, want 1 so cancellation stops the resend", tc.path, calls)
			}
			time.Sleep(600 * time.Millisecond)
			if calls := gateway.count(tc.path); calls != 1 {
				t.Fatalf("%s calls after Apply returned = %d, want no background retry", tc.path, calls)
			}
		})
	}
}

func TestUnitTableStreamImport(t *testing.T) {
	gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 24}}
	server := httptest.NewServer(gateway)
	defer server.Close()

	unitResource := ots.ResourceOtsTable()
	client := newUnitClient(t, server)
	d := schema.TestResourceDataRaw(t, unitResource.Schema, map[string]interface{}{})
	d.SetId(unitResourceId)
	if err := unitResource.Read(d, client); err != nil {
		t.Fatalf("Read during import: %s (requests: %v)", err, gateway.paths())
	}
	if stream := unitStateStream(t, d); !stream.enabled || stream.expiration != 24 {
		t.Fatalf("imported state stream = %#v, want enabled with 24", stream)
	}
	if managed, _ := d.Get("stream_specification_managed").(bool); !managed {
		t.Fatalf("imported stream_specification_managed = false, want true")
	}

	importedState := d.State()
	importedState.RawConfig = unitStreamRawConfig(unitStreamConfig(true, 24))
	diff, err := unitDiffResource(unitResource, context.Background(), importedState, unitStreamRawConfig(unitStreamConfig(true, 24)), unitRaw(unitStreamConfig(true, 24)), client)
	if err != nil {
		t.Fatalf("plan after importing an enabled Stream: %s", err)
	}
	if diff != nil {
		for key := range diff.Attributes {
			if key == "stream_specification.#" || strings.HasPrefix(key, "stream_specification.") {
				t.Fatalf("plan after import changes Stream unexpectedly: %#v", diff.Attributes)
			}
		}
	}

	externalState := d.State()
	externalState.RawConfig = unitStreamRawConfig(nil)
	diff, err = unitDiffResource(unitResource, context.Background(), externalState, unitStreamRawConfig(nil), unitRaw(nil), client)
	if err != nil {
		t.Fatalf("plan to remove an imported managed Stream: %s", err)
	}
	if diff == nil || diff.Attributes["stream_specification.#"] == nil || diff.Attributes["stream_specification.#"].New != "0" {
		t.Fatalf("blockless plan after import = %#v, want stream_specification.# New=0", diff)
	}
}

func TestUnitTableStreamImportWithoutStream(t *testing.T) {
	gateway := &unitGateway{stream: unitStream{enabled: false}}
	server := httptest.NewServer(gateway)
	defer server.Close()

	unitResource := ots.ResourceOtsTable()
	d := schema.TestResourceDataRaw(t, unitResource.Schema, map[string]interface{}{})
	d.SetId(unitResourceId)
	if err := unitResource.Read(d, newUnitClient(t, server)); err != nil {
		t.Fatalf("Read during import: %s (requests: %v)", err, gateway.paths())
	}
	if stream := unitStateStream(t, d); stream.enabled {
		t.Fatalf("imported state stream = %#v, want disabled", stream)
	}
	managed, ok := d.State().Attributes["stream_specification_managed"]
	if !ok || managed != "false" {
		t.Fatalf("imported stream_specification_managed = %q, present=%t, want explicit false", managed, ok)
	}

	importedState := d.State()
	importedState.RawConfig = unitStreamRawConfig(nil)
	diff, err := unitDiffResource(unitResource, context.Background(), importedState, unitStreamRawConfig(nil), unitRaw(nil), newUnitClient(t, server))
	if err != nil {
		t.Fatalf("plan after importing a table without Stream: %s", err)
	}
	if diff != nil && !diff.Empty() {
		t.Fatalf("plan after importing a table without Stream = %#v, want no changes", diff.Attributes)
	}
}

func TestUnitTableStreamRefreshKeepsUnmanagedState(t *testing.T) {
	gateway := &unitGateway{stream: unitStream{enabled: true, expiration: 24}}
	server := httptest.NewServer(gateway)
	defer server.Close()

	unitResource := ots.ResourceOtsTable()
	d := schema.TestResourceDataRaw(t, unitResource.Schema, unitRaw(nil))
	d.SetId(unitResourceId)
	if err := d.Set("stream_specification_managed", false); err != nil {
		t.Fatalf("set stream_specification_managed: %s", err)
	}
	if err := unitResource.Read(d, newUnitClient(t, server)); err != nil {
		t.Fatalf("Read during refresh: %s (requests: %v)", err, gateway.paths())
	}
	if stream := unitStateStream(t, d); !stream.enabled || stream.expiration != 24 {
		t.Fatalf("refreshed state stream = %#v, want the server value enabled with 24", stream)
	}
	if managed, _ := d.Get("stream_specification_managed").(bool); managed {
		t.Fatalf("refreshed stream_specification_managed = true, want false so the unmanaged Stream is preserved")
	}
}

// The create request is asserted from the bytes the real Tablestore client
// sends to an isolated endpoint, driven through the public resource apply path.
func TestUnitTableCreateRequestOptions(t *testing.T) {
	baseConfig := func() map[string]interface{} {
		return map[string]interface{}{
			"instance_name": "test-instance",
			"table_name":    "test_table",
			"primary_key": []interface{}{
				map[string]interface{}{
					"name": "pk1",
					"type": "Integer",
				},
			},
			"time_to_live": -1,
			"max_version":  1,
		}
	}

	t.Run("LocalTransactionTrue", func(t *testing.T) {
		config := baseConfig()
		config["enable_local_txn"] = true
		request, err := createTableThroughFixture(t, config)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if request.EnableLocalTxn == nil || !*request.EnableLocalTxn {
			t.Fatalf("expected EnableLocalTxn=true in the serialized CreateTable request, got %v", request.EnableLocalTxn)
		}
		for _, pk := range request.TableMeta.PrimaryKey {
			if pk.Option != nil && *pk.Option == otsprotocol.PrimaryKeyOption_AUTO_INCREMENT {
				t.Fatalf("expected primary key %s not to be auto-incremented", pk.GetName())
			}
		}
	})

	t.Run("LocalTransactionFalse", func(t *testing.T) {
		config := baseConfig()
		config["enable_local_txn"] = false
		request, err := createTableThroughFixture(t, config)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if request.EnableLocalTxn == nil || *request.EnableLocalTxn {
			t.Fatalf("expected an explicit EnableLocalTxn=false in the serialized CreateTable request, got %v", request.EnableLocalTxn)
		}
	})

	t.Run("LocalTransactionOmitted", func(t *testing.T) {
		request, err := createTableThroughFixture(t, baseConfig())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if request.EnableLocalTxn != nil {
			t.Fatalf("expected EnableLocalTxn to stay unset when the argument is omitted, got %v", *request.EnableLocalTxn)
		}
	})

	t.Run("AutoIncrementPrimaryKey", func(t *testing.T) {
		config := baseConfig()
		config["primary_key"] = []interface{}{
			map[string]interface{}{
				"name": "pk1",
				"type": "Integer",
			},
			map[string]interface{}{
				"name":           "pk2",
				"type":           "Integer",
				"auto_increment": true,
			},
		}
		request, err := createTableThroughFixture(t, config)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if request.EnableLocalTxn != nil {
			t.Fatalf("expected EnableLocalTxn to stay unset when the argument is omitted, got %v", *request.EnableLocalTxn)
		}
		if len(request.TableMeta.PrimaryKey) != 2 {
			t.Fatalf("expected 2 primary keys, got %d", len(request.TableMeta.PrimaryKey))
		}
		if pk := request.TableMeta.PrimaryKey[0]; pk.Option != nil && *pk.Option == otsprotocol.PrimaryKeyOption_AUTO_INCREMENT {
			t.Fatalf("expected the first primary key not to be auto-incremented")
		}
		if pk := request.TableMeta.PrimaryKey[1]; pk.Option == nil || *pk.Option != otsprotocol.PrimaryKeyOption_AUTO_INCREMENT {
			t.Fatalf("expected the second primary key to be auto-incremented")
		}
	})
}

// createTableThroughFixture runs the public resource create path against a local
// endpoint and returns the decoded CreateTable request the SDK actually sent.
func createTableThroughFixture(t *testing.T, config map[string]interface{}) (*otsprotocol.CreateTableRequest, error) {
	t.Helper()
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")

	var mutex sync.Mutex
	var createTableBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/openapi/getinstance":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"InstanceName":"test-instance","InstanceStatus":"Normal"}`)
		case "/CreateTable":
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			mutex.Lock()
			createTableBody = body
			mutex.Unlock()
			w.WriteHeader(http.StatusOK)
		case "/DescribeTable":
			body, err := describeTableFixtureResponse(config).XXX_Marshal(nil, false)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/x-protobuf")
			_, _ = w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-access-key").
		SetAccessKeySecret("test-secret-key"))
	if err != nil {
		t.Fatalf("failed to build the test credential: %v", err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("tablestore", strings.TrimPrefix(server.URL, "http://"))
	client, err := connectivity.NewClient(&connectivity.Config{
		AccessKey:            "test-access-key",
		SecretKey:            "test-secret-key",
		Region:               connectivity.Region("cn-beijing"),
		RegionId:             "cn-beijing",
		AccountType:          "Domestic",
		Protocol:             "HTTP",
		ClientReadTimeout:    5000,
		ClientConnectTimeout: 5000,
		SkipRegionValidation: true,
		OtsEndpoint:          server.URL,
		Endpoints:            endpoints,
		Credential:           credential,
	})
	if err != nil {
		t.Fatalf("failed to build the test client: %v", err)
	}

	resourceOtsTable := ots.ResourceOtsTable()
	resourceConfig := sdkterraform.NewResourceConfigRaw(config)
	diff, err := resourceOtsTable.Diff(context.Background(), nil, resourceConfig, client)
	if err != nil {
		return nil, err
	}
	if diff == nil {
		return nil, fmt.Errorf("no diff produced for the test configuration")
	}
	// Resource.Diff does not carry the raw configuration into the diff, so the
	// create path would read an empty raw config without this.
	diff.RawConfig = rawConfigValue(t, resourceOtsTable.CoreConfigSchema().ImpliedType(), config)
	if _, diags := resourceOtsTable.Apply(context.Background(), nil, diff, client); diags.HasError() {
		return nil, fmt.Errorf("failed to apply the test configuration: %v", diags)
	}

	mutex.Lock()
	body := createTableBody
	mutex.Unlock()
	if len(body) == 0 {
		return nil, fmt.Errorf("no CreateTable request reached the endpoint")
	}
	request := new(otsprotocol.CreateTableRequest)
	if err := request.XXX_Unmarshal(body); err != nil {
		return nil, err
	}
	return request, nil
}

// rawConfigValue builds the raw configuration a real plan produces: every schema
// attribute is present and an omitted argument is a typed null, not a missing key.
func rawConfigValue(t *testing.T, impliedType cty.Type, config map[string]interface{}) cty.Value {
	t.Helper()

	return rawConfigTypedValue(t, impliedType, config)
}

func rawConfigTypedValue(t *testing.T, typ cty.Type, value interface{}) cty.Value {
	t.Helper()

	switch {
	case typ.IsObjectType():
		attributes := make(map[string]cty.Value, len(typ.AttributeTypes()))
		configured, ok := value.(map[string]interface{})
		if !ok {
			t.Fatalf("expected an object value for %s, got %T", typ.FriendlyName(), value)
		}
		for name, attributeType := range typ.AttributeTypes() {
			attributeValue, present := configured[name]
			if !present {
				attributes[name] = cty.NullVal(attributeType)
				continue
			}
			attributes[name] = rawConfigTypedValue(t, attributeType, attributeValue)
		}
		return cty.ObjectVal(attributes)
	case typ.IsListType() || typ.IsSetType():
		items, ok := value.([]interface{})
		if !ok {
			t.Fatalf("expected a collection value for %s, got %T", typ.FriendlyName(), value)
		}
		elementType := typ.ElementType()
		elements := make([]cty.Value, 0, len(items))
		for _, item := range items {
			elements = append(elements, rawConfigTypedValue(t, elementType, item))
		}
		switch {
		case typ.IsSetType() && len(elements) == 0:
			return cty.SetValEmpty(elementType)
		case typ.IsSetType():
			return cty.SetVal(elements)
		case len(elements) == 0:
			return cty.ListValEmpty(elementType)
		default:
			return cty.ListVal(elements)
		}
	case typ.Equals(cty.String):
		stringValue, ok := value.(string)
		if !ok {
			t.Fatalf("expected a string value for %s, got %T", typ.FriendlyName(), value)
		}
		return cty.StringVal(stringValue)
	case typ.Equals(cty.Bool):
		boolValue, ok := value.(bool)
		if !ok {
			t.Fatalf("expected a bool value for %s, got %T", typ.FriendlyName(), value)
		}
		return cty.BoolVal(boolValue)
	case typ.Equals(cty.Number):
		intValue, ok := value.(int)
		if !ok {
			t.Fatalf("expected an int value for %s, got %T", typ.FriendlyName(), value)
		}
		return cty.NumberIntVal(int64(intValue))
	default:
		t.Fatalf("unsupported raw config type %s", typ.FriendlyName())
		return cty.NilVal
	}
}

func describeTableFixtureResponse(config map[string]interface{}) *otsprotocol.DescribeTableResponse {
	tableName := config["table_name"].(string)
	timeToLive := int32(config["time_to_live"].(int))
	maxVersion := int32(config["max_version"].(int))
	allowUpdate := true
	deviation := int64(0)

	primaryKeys := make([]*otsprotocol.PrimaryKeySchema, 0)
	for _, item := range config["primary_key"].([]interface{}) {
		member := item.(map[string]interface{})
		keyType := otsprotocol.PrimaryKeyType_INTEGER
		if member["type"] == "String" {
			keyType = otsprotocol.PrimaryKeyType_STRING
		} else if member["type"] == "Binary" {
			keyType = otsprotocol.PrimaryKeyType_BINARY
		}
		key := &otsprotocol.PrimaryKeySchema{
			Name: primaryKeyStringPointer(member["name"].(string)),
			Type: &keyType,
		}
		if autoIncrement, ok := member["auto_increment"].(bool); ok && autoIncrement {
			option := otsprotocol.PrimaryKeyOption_AUTO_INCREMENT
			key.Option = &option
		}
		primaryKeys = append(primaryKeys, key)
	}

	return &otsprotocol.DescribeTableResponse{
		TableMeta: &otsprotocol.TableMeta{
			TableName:  primaryKeyStringPointer(tableName),
			PrimaryKey: primaryKeys,
		},
		ReservedThroughputDetails: &otsprotocol.ReservedThroughputDetails{
			CapacityUnit: &otsprotocol.CapacityUnit{
				Read:  primaryKeyInt32Pointer(0),
				Write: primaryKeyInt32Pointer(0),
			},
			LastIncreaseTime: primaryKeyInt64Pointer(0),
		},
		TableOptions: &otsprotocol.TableOptions{
			TimeToLive:                &timeToLive,
			MaxVersions:               &maxVersion,
			DeviationCellVersionInSec: &deviation,
			AllowUpdate:               &allowUpdate,
		},
		TableStatus: tableStatusPointer(otsprotocol.TableStatus_ACTIVE),
	}
}

func tableStatusPointer(value otsprotocol.TableStatus) *otsprotocol.TableStatus {
	return &value
}

func primaryKeyStringPointer(value string) *string {
	return &value
}

func primaryKeyInt32Pointer(value int32) *int32 {
	return &value
}

func primaryKeyInt64Pointer(value int64) *int64 {
	return &value
}
