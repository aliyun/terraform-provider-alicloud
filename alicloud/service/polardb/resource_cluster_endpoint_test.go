package polardb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	sdkpolardb "github.com/aliyun/alibaba-cloud-sdk-go/services/polardb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	polardb "github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudPolarDBClusterEndpointConfigUpdate(t *testing.T) {
	var v *sdkpolardb.DBEndpoint
	rand := tfacctest.RandStringFromCharSet(10, tfacctest.CharSetAlphaNum)
	name := fmt.Sprintf("tf-testAccPolarDBClusterEndpoint-%s", rand)
	var basicMap = map[string]string{
		"db_cluster_id": CHECKSET,
	}
	resourceId := "alicloud_polardb_cluster_endpoint.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribePolarDBClusterEndpoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePolarDBClusterEndpointConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_polardb_cluster.cluster.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_type": "Cluster",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_add_new_nodes": "Enable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_add_new_nodes": "Enable",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"read_write_mode": "ReadWrite",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"read_write_mode": "ReadWrite",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"endpoint_config": map[string]string{
						"ConsistLevel": "1",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_config.ConsistLevel": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"read_write_mode": "ReadWrite",
					"endpoint_config": map[string]string{
						"ConsistLevel": "0",
					},
					"scc_mode": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_config.ConsistLevel": "0",
						"scc_mode":                     "on",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scc_mode": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scc_mode": "off",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nodes": []string{"${data.alicloud_polardb_clusters.default.clusters.0.db_nodes.0.db_node_id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nodes.#": "1",
					}),
				),
			},
			//todo: After resource polardb_node is supported, it is necessary to add a modification check on the “nodes” parameter
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_enabled":     "Enable",
					"net_type":        "Private",
					"ssl_auto_rotate": "Enable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_enabled":           "Enable",
						"net_type":              "Private",
						"ssl_connection_string": REGEXMATCH + privateConnectionStringRegexp,
						"ssl_auto_rotate":       "Enable",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"db_endpoint_description": "polar_db_endpoint_test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_endpoint_description": "polar_db_endpoint_test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_prefix": "tf-privatetestacc-1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_prefix": "tf-privatetestacc-1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"port": "3307",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"port": "3307",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config", "ssl_expire_time"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSslExpiry,
			},
		},
	})
}

func TestAccAliCloudPolarDBClusterEndpointConfigUpdate_SslConnectionStringAndConnectionPrefix(t *testing.T) {
	var v *sdkpolardb.DBEndpoint
	rand := tfacctest.RandStringFromCharSet(10, tfacctest.CharSetAlphaNum)
	name := fmt.Sprintf("tf-testAccPolarDBClusterEndpoint-%s", rand)
	var basicMap = map[string]string{
		"db_cluster_id": CHECKSET,
	}
	resourceId := "alicloud_polardb_cluster_endpoint.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribePolarDBClusterEndpoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePolarDBClusterEndpointConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_polardb_cluster.cluster.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_type": "Cluster",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_add_new_nodes": "Enable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_add_new_nodes": "Enable",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nodes": []string{"${data.alicloud_polardb_clusters.default.clusters.0.db_nodes.0.db_node_id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nodes.#": "1",
					}),
				),
			},
			//todo: After resource polardb_node is supported, it is necessary to add a modification check on the “nodes” parameter
			{
				Config: testAccConfig(map[string]interface{}{
					"connection_prefix": "tf-privatetestacc-2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_prefix": "tf-privatetestacc-2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ssl_enabled":     "Enable",
					"net_type":        "Private",
					"ssl_auto_rotate": "Enable",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ssl_enabled":           "Enable",
						"net_type":              "Private",
						"ssl_connection_string": REGEXMATCH + privateConnectionStringRegexp,
						"ssl_auto_rotate":       "Enable",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config", "ssl_expire_time"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSslExpiry,
			},
		},
	})
}

func TestUnitPolarDBClusterEndpointSccMode(t *testing.T) {
	sccModeSchema := polardb.ResourceClusterEndpoint().Schema["scc_mode"]
	for _, input := range []string{"on", "off"} {
		if _, errors := sccModeSchema.ValidateFunc(input, "scc_mode"); len(errors) > 0 {
			t.Fatalf("expected %q to be valid, got: %v", input, errors)
		}
	}
	for _, input := range []string{"ON", "OFF", "INVALID"} {
		if _, errors := sccModeSchema.ValidateFunc(input, "scc_mode"); len(errors) == 0 {
			t.Fatalf("expected %q to be rejected", input)
		}
	}
}

func TestUnitPolarDBClusterEndpointNestedNumericConfigUpdate(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
	fixture.created.Store(true)
	fixture.endpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"10\"}"}`
	fixture.targetEndpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"20\"}"}`
	fixture.applyTargetAfterReads = 2
	client := newSccModeTestClient(t, fixture.URL)
	res := polardb.ResourceClusterEndpoint()
	prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"scc_mode":        "on",
		"endpoint_config": map[string]interface{}{"NodesWeight": `{"pi-node-a":10}`},
	})
	prior.SetId("pc-unit-test:pe-existing")
	if err := res.Read(prior, client); err != nil {
		t.Fatalf("read prior ClusterEndpoint state: %v", err)
	}
	changed := map[string]interface{}{"NodesWeight": `{"pi-node-a":20}`}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"scc_mode":        "on",
		"endpoint_config": changed,
	})
	diff, err := res.Diff(context.Background(), prior.State(), config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil {
		t.Fatal("expected a numeric NodesWeight update")
	}
	if _, diags := res.Apply(context.Background(), prior.State(), diff, client); diags.HasError() {
		t.Fatalf("numeric NodesWeight update failed after Modify: %v", diags)
	}
	_, _, modifyCalls, modifyForm := fixture.requests()
	if modifyCalls != 1 {
		t.Fatalf("ModifyDBClusterEndpoint calls = %d, want 1", modifyCalls)
	}
	var sent map[string]interface{}
	if err := json.Unmarshal([]byte(modifyForm["EndpointConfig"][0]), &sent); err != nil {
		t.Fatal(err)
	}
	nodesWeight, ok := sent["NodesWeight"].(map[string]interface{})
	if !ok || nodesWeight["pi-node-a"] != float64(20) {
		t.Fatalf("ClusterEndpoint NodesWeight = %#v, want a nested object with numeric weight 20", sent["NodesWeight"])
	}
	if fixture.readsAfterModify < 2 {
		t.Fatalf("ClusterEndpoint did not wait for the normalized response, reads=%d", fixture.readsAfterModify)
	}
}

func TestUnitPolarDBClusterEndpointConfigValueCompatibility(t *testing.T) {
	for index, value := range []string{"[1,2]", "10", "true", "null", "pi-a:10", "abc"} {
		t.Run(fmt.Sprintf("value_%d", index), func(t *testing.T) {
			fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
			fixture.created.Store(true)
			fixture.endpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"10\"}"}`
			target, err := json.Marshal(map[string]interface{}{"NodesWeight": value})
			if err != nil {
				t.Fatal(err)
			}
			fixture.targetEndpointConfig = string(target)
			fixture.applyTargetAfterReads = 2
			client := newSccModeTestClient(t, fixture.URL)
			res := polardb.ResourceClusterEndpoint()
			prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"scc_mode":        "on",
				"endpoint_config": map[string]interface{}{"NodesWeight": `{"pi-node-a":10}`},
			})
			prior.SetId("pc-unit-test:pe-existing")
			if err := res.Read(prior, client); err != nil {
				t.Fatalf("read prior ClusterEndpoint state: %v", err)
			}
			changed := map[string]interface{}{"NodesWeight": value}
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"scc_mode":        "on",
				"endpoint_config": changed,
			})
			diff, err := res.Diff(context.Background(), prior.State(), config, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil {
				t.Fatal("expected a NodesWeight update")
			}
			if _, diags := res.Apply(context.Background(), prior.State(), diff, client); diags.HasError() {
				t.Fatalf("ClusterEndpoint rejected the previously forwarded value %q: %v", value, diags)
			}
			createCalls, _, modifyCalls, modifyForm := fixture.requests()
			if createCalls != 0 || modifyCalls != 1 {
				t.Fatalf("Create/Modify calls = %d/%d, want 0/1", createCalls, modifyCalls)
			}
			var sent map[string]interface{}
			if err := json.Unmarshal([]byte(modifyForm["EndpointConfig"][0]), &sent); err != nil {
				t.Fatal(err)
			}
			if sent["NodesWeight"] != value {
				t.Fatalf("ClusterEndpoint NodesWeight = %#v, want original string %q", sent["NodesWeight"], value)
			}
		})
	}
}

func resourcePolarDBClusterEndpointConfigDependence(name string) string {
	return fmt.Sprintf(`
        variable "name" {
			default = "%s"
        }

		data "alicloud_polardb_node_classes" "default" {
			pay_type   = "PostPaid"
			db_type    = "MySQL"
			db_version = "8.0"
			category   = "Normal"
		}

		resource "alicloud_vpc" "default" {
			vpc_name   = var.name
			cidr_block = "172.16.0.0/16"
		}

		resource "alicloud_vswitch" "default" {
			vpc_id       = alicloud_vpc.default.id
			cidr_block   = "172.16.0.0/24"
			zone_id      = data.alicloud_polardb_node_classes.default.classes.0.zone_id
			vswitch_name = var.name
		}

		resource "alicloud_polardb_cluster" "cluster" {
				db_type = "MySQL"
				db_version = "8.0"
				pay_type = "PostPaid"
				db_node_class = "polar.mysql.x4.medium"
				encrypt_new_tables = "OFF"
				vswitch_id = alicloud_vswitch.default.id
				description = "${var.name}"
				lifecycle {
					ignore_changes = [encrypt_new_tables]
				}
		}

		data "alicloud_polardb_clusters" "default" {
		  	ids = [alicloud_polardb_cluster.cluster.id]
		}
        `, name)
}
