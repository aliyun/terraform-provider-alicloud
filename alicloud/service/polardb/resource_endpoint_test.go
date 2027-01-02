package polardb_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	sdkpolardb "github.com/aliyun/alibaba-cloud-sdk-go/services/polardb"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	polardb "github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	testingterraform "github.com/hashicorp/terraform-plugin-testing/terraform"
)

var privateConnectionStringRegexp = "^[a-z-A-Z-0-9]+.rwlb.([a-z-A-Z-0-9]+.){0,1}rds.aliyuncs.com"

func TestAccAliCloudPolarDBEndpointConfigUpdate(t *testing.T) {
	var v *sdkpolardb.DBEndpoint
	rand := tfacctest.RandStringFromCharSet(10, tfacctest.CharSetAlphaNum)
	name := fmt.Sprintf("tf-testAccPolarDBendpoint-%s", rand)
	connectionPrefix := fmt.Sprintf("tf-privatetestacc-%s", strings.ToLower(rand))
	var basicMap = map[string]string{
		"db_cluster_id": CHECKSET,
	}
	resourceId := "alicloud_polardb_endpoint.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribePolarDBClusterEndpoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePolarDBEndpointConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},

		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_polardb_cluster.cluster.id}",
					"endpoint_type": "Custom",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_type": "Custom",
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
					"connection_prefix": connectionPrefix,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_prefix": connectionPrefix,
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
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config", "ssl_expire_time"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSslExpiry,
			},
		},
	})
}

func TestAccAliCloudPolarDBEndpointConfigUpdate_SslConnectionStringAndConnectionPrefix(t *testing.T) {
	var v *sdkpolardb.DBEndpoint
	rand := tfacctest.RandStringFromCharSet(10, tfacctest.CharSetAlphaNum)
	name := fmt.Sprintf("tf-testAccPolarDBendpoint-%s", rand)
	connectionPrefix := fmt.Sprintf("tf-privatetestacc-%s", strings.ToLower(rand))
	var basicMap = map[string]string{
		"db_cluster_id": CHECKSET,
	}
	resourceId := "alicloud_polardb_endpoint.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribePolarDBClusterEndpoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePolarDBEndpointConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},

		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_polardb_cluster.cluster.id}",
					"endpoint_type": "Custom",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_type": "Custom",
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
					"connection_prefix": connectionPrefix,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"connection_prefix": connectionPrefix,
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

func TestAccAliCloudPolarDBEndpointSccModeCreate(t *testing.T) {
	var v *sdkpolardb.DBEndpoint
	rand := tfacctest.RandStringFromCharSet(10, tfacctest.CharSetAlphaNum)
	name := fmt.Sprintf("tf-testAccPolarDBendpoint-scc-%s", rand)
	expectedNodeIDs := make(map[string]bool)
	var basicMap = map[string]string{
		"db_cluster_id": CHECKSET,
	}
	resourceId := "alicloud_polardb_endpoint.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribePolarDBClusterEndpoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePolarDBEndpointConfigDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id":   "${alicloud_polardb_cluster.cluster.id}",
					"endpoint_type":   "Custom",
					"read_write_mode": "ReadWrite",
					"nodes":           []string{"${data.alicloud_polardb_clusters.default.clusters.0.db_nodes.0.db_node_id}", "${data.alicloud_polardb_clusters.default.clusters.0.db_nodes.1.db_node_id}"},
					"endpoint_config": map[string]string{
						"ConsistLevel":      "0",
						"CausalConsistRead": "0",
						"NodesWeight":       "${local.endpoint_nodes_weight_10}",
					},
					"scc_mode": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_type":                     "Custom",
						"read_write_mode":                   "ReadWrite",
						"nodes.#":                           "2",
						"endpoint_config.ConsistLevel":      "0",
						"endpoint_config.CausalConsistRead": "0",
						"scc_mode":                          "on",
					}),
					testAccCheckPolarDBEndpointNodesWeight(resourceId, "10", expectedNodeIDs),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSccModeImportConfig("10", expectedNodeIDs),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"endpoint_config": map[string]string{
						"ConsistLevel":      "0",
						"CausalConsistRead": "0",
						"NodesWeight":       "${local.endpoint_nodes_weight_20}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"endpoint_config.ConsistLevel":      "0",
						"endpoint_config.CausalConsistRead": "0",
					}),
					testAccCheckPolarDBEndpointNodesWeight(resourceId, "20", expectedNodeIDs),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSccModeImportConfig("20", expectedNodeIDs),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"read_write_mode": "ReadOnly",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"read_write_mode":                   "ReadOnly",
						"endpoint_config.CausalConsistRead": "0",
						"scc_mode":                          "on",
					}),
					testAccCheckPolarDBEndpointNodesWeight(resourceId, "20", expectedNodeIDs),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSccModeImportConfig("20", expectedNodeIDs),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"read_write_mode": "ReadWrite",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"read_write_mode":                   "ReadWrite",
						"endpoint_config.CausalConsistRead": "0",
						"scc_mode":                          "on",
					}),
					testAccCheckPolarDBEndpointNodesWeight(resourceId, "20", expectedNodeIDs),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSccModeImportConfig("20", expectedNodeIDs),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scc_mode": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scc_mode": "on",
					}),
					testAccCheckPolarDBEndpointNodesWeight(resourceId, "20", expectedNodeIDs),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSccModeImportConfig("20", expectedNodeIDs),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"scc_mode": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"scc_mode": "off",
					}),
					testAccCheckPolarDBEndpointNodesWeight(resourceId, "20", expectedNodeIDs),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"net_type", "endpoint_config"},
				ImportStateCheck:        testAccCheckPolarDBEndpointSccModeImportConfig("20", expectedNodeIDs),
			},
		},
	})
}

func TestUnitPolarDBEndpointSccMode(t *testing.T) {
	sccModeSchema := polardb.ResourceEndpoint().Schema["scc_mode"]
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

func resourcePolarDBEndpointConfigDependence(name string) string {
	return fmt.Sprintf(`
        variable "name" {
                default = "%s"
        }

		data "alicloud_vpcs" "default" {
			name_regex = "^default-NODELETING$"
		}

		resource "alicloud_vpc" "default" {
			vpc_name = var.name
		}
	
		resource "alicloud_vswitch" "default" {
			zone_id = data.alicloud_polardb_node_classes.default.classes.0.zone_id
			vpc_id = alicloud_vpc.default.id
			cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)
		}

		data "alicloud_polardb_node_classes" "default" {
			pay_type      = "PostPaid"
			db_type       = "MySQL"
			db_version    = "8.0"
			db_node_class = "polar.mysql.x4.medium"
			category      = "Normal"
		}

        resource "alicloud_polardb_cluster" "cluster" {
                db_type = "MySQL"
                db_version = "8.0"
                pay_type = "PostPaid"
                db_node_class = "polar.mysql.x4.medium"
                vswitch_id = alicloud_vswitch.default.id
                description = "${var.name}"
                lifecycle {
                        ignore_changes = [encrypt_new_tables]
                }
        }

		data "alicloud_polardb_clusters" "default" {
		  	ids = [alicloud_polardb_cluster.cluster.id]
		}

		locals {
			endpoint_nodes_weight_10 = jsonencode({
				(data.alicloud_polardb_clusters.default.clusters.0.db_nodes.0.db_node_id) = "10"
				(data.alicloud_polardb_clusters.default.clusters.0.db_nodes.1.db_node_id) = "10"
			})
			endpoint_nodes_weight_20 = jsonencode({
				(data.alicloud_polardb_clusters.default.clusters.0.db_nodes.0.db_node_id) = 20
				(data.alicloud_polardb_clusters.default.clusters.0.db_nodes.1.db_node_id) = 20
			})
		}
        `, name)
}

// Test PolarDB Endpoint DynamoDB type
func TestAccAliCloudPolarDBEndpoint_dynamoDB(t *testing.T) {
	var v *sdkpolardb.DBEndpoint
	rand := tfacctest.RandStringFromCharSet(10, tfacctest.CharSetAlphaNum)
	name := fmt.Sprintf("tf-testAccPolarDBendpoint-dynamodb-%s", rand)
	var basicMap = map[string]string{
		"db_cluster_id": CHECKSET,
	}
	resourceId := "alicloud_polardb_endpoint.default"
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	serviceFunc := func() interface{} {
		return polardb.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribePolarDBClusterEndpoint")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePolarDBEndpointDynamoDBDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"db_cluster_id": "${alicloud_polardb_cluster.default.id}",
					"endpoint_type": "DynamoDB",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"db_cluster_id": CHECKSET,
						"endpoint_type": "DynamoDB",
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

func resourcePolarDBEndpointDynamoDBDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_polardb_node_classes" "default" {
  pay_type      = "PostPaid"
  db_type       = "PostgreSQL"
  db_version    = "14"
  db_node_class = "polar.pg.x4.medium"
  category      = "Normal"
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

resource "alicloud_polardb_cluster" "default" {
  db_type         = "PostgreSQL"
  db_version      = "14"
  db_node_class   = "polar.pg.x4.medium"
  pay_type        = "PostPaid"
  vswitch_id      = alicloud_vswitch.default.id
  enable_dynamodb = true
  lifecycle {
    ignore_changes = [encrypt_new_tables]
  }
}
`, name)
}

type sccModeEndpointFixture struct {
	*httptest.Server
	mu                    sync.Mutex
	endpointID            string
	sccMode               string
	readWriteMode         string
	endpointConfig        string
	targetEndpointConfig  string
	applyTargetAfterReads int
	readsAfterModify      int
	dbEndpointDescription string
	created               atomic.Bool
	createForm            map[string][]string
	modifyForm            map[string][]string
	createCalls           int
	modifyCalls           int
}

func newSccModeEndpointFixture(t *testing.T, endpointID, sccMode, readWriteMode string) *sccModeEndpointFixture {
	t.Helper()
	fixture := &sccModeEndpointFixture{
		endpointID:     endpointID,
		sccMode:        sccMode,
		readWriteMode:  readWriteMode,
		endpointConfig: `{"ConsistLevel":"0"}`,
	}
	fixture.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse request: %s", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch action := r.Form.Get("Action"); action {
		case "DescribeDBClusterEndpoints":
			fixture.mu.Lock()
			if fixture.targetEndpointConfig != "" {
				fixture.readsAfterModify++
				if fixture.readsAfterModify >= fixture.applyTargetAfterReads {
					fixture.endpointConfig = fixture.targetEndpointConfig
					fixture.targetEndpointConfig = ""
				}
			}
			endpointConfig := fixture.endpointConfig
			fixture.mu.Unlock()
			primary := map[string]interface{}{"DBEndpointId": "pe-primary", "EndpointType": "Primary"}
			endpoint := map[string]interface{}{
				"DBEndpointId":          fixture.endpointID,
				"EndpointType":          "Custom",
				"ReadWriteMode":         fixture.readWriteMode,
				"SccMode":               fixture.sccMode,
				"EndpointConfig":        endpointConfig,
				"DBEndpointDescription": fixture.dbEndpointDescription,
				"Nodes":                 "",
				"AutoAddNewNodes":       "",
				"AddressItems": []map[string]string{
					{"NetType": "Private", "ConnectionString": fixture.endpointID + ".rwlb.rds.aliyuncs.com", "Port": "3306"},
				},
			}
			var items []map[string]interface{}
			switch requested := r.Form.Get("DBEndpointId"); {
			case requested == fixture.endpointID:
				items = []map[string]interface{}{endpoint}
			case requested != "":
				items = []map[string]interface{}{primary}
			case fixture.created.Load():
				items = []map[string]interface{}{endpoint, primary}
			default:
				items = []map[string]interface{}{primary}
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"Items": items})
		case "DescribeDBClusterSSL":
			_, _ = w.Write([]byte(`{"Items":[]}`))
		case "CreateDBClusterEndpoint":
			fixture.mu.Lock()
			fixture.createCalls++
			fixture.createForm = copySccModeForm(r.Form)
			fixture.mu.Unlock()
			fixture.created.Store(true)
			_ = json.NewEncoder(w).Encode(map[string]string{"DBEndpointId": fixture.endpointID})
		case "ModifyDBClusterEndpoint":
			fixture.mu.Lock()
			fixture.modifyCalls++
			fixture.modifyForm = copySccModeForm(r.Form)
			if values := r.Form["DBEndpointDescription"]; len(values) == 1 {
				fixture.dbEndpointDescription = values[0]
			}
			fixture.mu.Unlock()
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected action: %q", action)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidParameter","Message":"unexpected action"}`))
		}
	}))
	t.Cleanup(fixture.Server.Close)
	return fixture
}

func (f *sccModeEndpointFixture) requests() (int, map[string][]string, int, map[string][]string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.createCalls, f.createForm, f.modifyCalls, f.modifyForm
}

func copySccModeForm(form map[string][]string) map[string][]string {
	result := make(map[string][]string, len(form))
	for key, values := range form {
		result[key] = append([]string(nil), values...)
	}
	return result
}

func newSccModeTestClient(t *testing.T, serverURL string) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoint := strings.TrimPrefix(serverURL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("polardb", endpoint)
	return client
}

func assertSccModeParam(t *testing.T, action string, form map[string][]string, want string, configured bool) {
	t.Helper()
	got, present := form["SccMode"]
	if !configured {
		if present {
			t.Fatalf("%s sent SccMode %v without configuration", action, got)
		}
		return
	}
	if !present {
		t.Fatalf("%s did not send SccMode, want %q", action, want)
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("%s SccMode = %v, want %q", action, got, want)
	}
}

func polarDBEndpointTestRawConfig(endpointConfig map[string]interface{}) cty.Value {
	values := map[string]cty.Value{
		"db_cluster_id":   cty.StringVal("pc-unit-test"),
		"endpoint_type":   cty.StringVal("Custom"),
		"read_write_mode": cty.StringVal("ReadWrite"),
		"scc_mode":        cty.StringVal("on"),
	}
	if len(endpointConfig) == 0 {
		values["endpoint_config"] = cty.MapValEmpty(cty.String)
	} else {
		config := make(map[string]cty.Value, len(endpointConfig))
		for key, value := range endpointConfig {
			config[key] = cty.StringVal(value.(string))
		}
		values["endpoint_config"] = cty.MapVal(config)
	}
	return cty.ObjectVal(values)
}

// Automatic certificate rotation can change expiry between apply and import; require a valid timestamp instead of exact equality.
func testAccCheckPolarDBEndpointSslExpiry(states []*testingterraform.InstanceState) error {
	for _, state := range states {
		if state == nil || state.Attributes["ssl_enabled"] == "" {
			continue
		}
		value, ok := state.Attributes["ssl_expire_time"]
		if !ok || value == "" {
			return fmt.Errorf("imported ssl_expire_time is missing")
		}
		if _, err := time.Parse(time.RFC3339, value); err != nil {
			return fmt.Errorf("imported ssl_expire_time %q is not RFC3339: %w", value, err)
		}
		return nil
	}
	return fmt.Errorf("SSL endpoint import state not found")
}

func testAccCheckPolarDBEndpointNodesWeight(resourceId, wantWeight string, expectedNodeIDs map[string]bool) resource.TestCheckFunc {
	return func(state *testingterraform.State) error {
		endpoint := state.RootModule().Resources[resourceId]
		if endpoint == nil || endpoint.Primary == nil {
			return fmt.Errorf("%s state not found", resourceId)
		}
		clusters := state.RootModule().Resources["data.alicloud_polardb_clusters.default"]
		if clusters == nil || clusters.Primary == nil {
			return fmt.Errorf("PolarDB clusters data source state not found")
		}
		weights := make(map[string]string)
		if err := json.Unmarshal([]byte(endpoint.Primary.Attributes["endpoint_config.NodesWeight"]), &weights); err != nil {
			return fmt.Errorf("decode endpoint_config.NodesWeight: %w", err)
		}
		if len(weights) != 2 {
			return fmt.Errorf("endpoint_config.NodesWeight = %#v, want two nodes", weights)
		}
		for index := 0; index < 2; index++ {
			attribute := fmt.Sprintf("clusters.0.db_nodes.%d.db_node_id", index)
			nodeID := clusters.Primary.Attributes[attribute]
			if nodeID == "" {
				return fmt.Errorf("PolarDB node ID is empty at %s", attribute)
			}
			if weight, ok := weights[nodeID]; !ok || weight != wantWeight {
				return fmt.Errorf("endpoint_config.NodesWeight[%q] = %q (present=%t), want %q", nodeID, weight, ok, wantWeight)
			}
			expectedNodeIDs[nodeID] = true
		}
		if len(expectedNodeIDs) != 2 {
			return fmt.Errorf("configured PolarDB node IDs changed: %#v", expectedNodeIDs)
		}
		return nil
	}
}

func testAccCheckPolarDBEndpointSccModeImportConfig(wantWeight string, expectedNodeIDs map[string]bool) func([]*testingterraform.InstanceState) error {
	return func(states []*testingterraform.InstanceState) error {
		for _, state := range states {
			if state == nil || state.Attributes["db_cluster_id"] == "" || state.Attributes["endpoint_type"] == "" {
				continue
			}
			for key, want := range map[string]string{"ConsistLevel": "0", "CausalConsistRead": "0"} {
				attribute := "endpoint_config." + key
				if got, ok := state.Attributes[attribute]; !ok || got != want {
					return fmt.Errorf("imported %s = %q (present=%t), want %q", attribute, got, ok, want)
				}
			}
			weights := make(map[string]string)
			if err := json.Unmarshal([]byte(state.Attributes["endpoint_config.NodesWeight"]), &weights); err != nil {
				return fmt.Errorf("decode imported endpoint_config.NodesWeight: %w", err)
			}
			if len(weights) != 2 {
				return fmt.Errorf("imported endpoint_config.NodesWeight = %#v, want two nodes", weights)
			}
			nodeIDs := make(map[string]struct{})
			for attribute, value := range state.Attributes {
				if strings.HasPrefix(attribute, "nodes.") && attribute != "nodes.#" {
					nodeIDs[value] = struct{}{}
				}
			}
			if len(expectedNodeIDs) != 2 {
				return fmt.Errorf("configured PolarDB node IDs were not captured before import: %#v", expectedNodeIDs)
			}
			for nodeID, weight := range weights {
				if _, ok := nodeIDs[nodeID]; !ok {
					return fmt.Errorf("imported NodesWeight node %q is not in endpoint nodes %#v", nodeID, nodeIDs)
				}
				if !expectedNodeIDs[nodeID] {
					return fmt.Errorf("imported NodesWeight node = %q, want configured nodes %#v", nodeID, expectedNodeIDs)
				}
				if weight != wantWeight {
					return fmt.Errorf("imported NodesWeight[%q] = %q, want %q", nodeID, weight, wantWeight)
				}
			}
			return nil
		}
		return fmt.Errorf("alicloud_polardb_endpoint import state not found")
	}
}

func TestUnitPolarDBEndpointSccModeReadEndpointConfig(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-import", "on", "ReadWrite")
	fixture.created.Store(true)
	fixture.endpointConfig = `{"ConsistLevel":"0","CausalConsistRead":"0","ConsistTimeout":"20"}`
	res := polardb.ResourceEndpoint()
	for _, tc := range []struct {
		name        string
		documented  map[string]interface{}
		wantKeys    int
		wantTimeout bool
	}{
		{name: "import_empty_state", wantKeys: 3, wantTimeout: true},
		{name: "configured_state_uses_remote", documented: map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "session"}, wantKeys: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := res.TestResourceData()
			d.SetId("pc-unit-test:pe-import")
			if tc.documented != nil {
				if err := d.Set("endpoint_config", tc.documented); err != nil {
					t.Fatal(err)
				}
			}
			if err := res.Read(d, newSccModeTestClient(t, fixture.URL)); err != nil {
				t.Fatal(err)
			}
			value, ok := d.GetOk("endpoint_config")
			if !ok {
				t.Fatal("endpoint_config was not populated from DescribeDBClusterEndpoints")
			}
			config := value.(map[string]interface{})
			if len(config) != tc.wantKeys {
				t.Fatalf("endpoint_config = %#v, want %d keys", config, tc.wantKeys)
			}
			for key, want := range map[string]string{"ConsistLevel": "0", "CausalConsistRead": "0"} {
				if config[key] != want {
					t.Fatalf("endpoint_config[%q] = %#v, want %q", key, config[key], want)
				}
			}
			_, hasTimeout := config["ConsistTimeout"]
			if hasTimeout != tc.wantTimeout {
				t.Fatalf("endpoint_config ConsistTimeout presence = %t, want %t", hasTimeout, tc.wantTimeout)
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeReadMalformedRemoteConfig(t *testing.T) {
	for _, tc := range []struct {
		name           string
		explicitEmpty  bool
		importResource bool
	}{
		{name: "unmanaged_config"},
		{name: "import", importResource: true},
		{name: "explicit_empty_config", explicitEmpty: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newSccModeEndpointFixture(t, "pe-import", "on", "ReadWrite")
			fixture.created.Store(true)
			fixture.endpointConfig = `{"NodesWeight":`
			res := polardb.ResourceEndpoint()
			var d *schema.ResourceData
			switch {
			case tc.explicitEmpty:
				d = res.Data(&terraform.InstanceState{
					ID:         "pc-unit-test:pe-import",
					Attributes: map[string]string{"id": "pc-unit-test:pe-import"},
					RawConfig:  polarDBEndpointTestRawConfig(map[string]interface{}{}),
				})
			case tc.importResource:
				d = res.TestResourceData()
			default:
				d = schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
					"db_cluster_id": "pc-unit-test",
					"endpoint_type": "Custom",
				})
			}
			d.SetId("pc-unit-test:pe-import")
			if err := res.Read(d, newSccModeTestClient(t, fixture.URL)); err != nil {
				t.Fatalf("Read returned an error for a transient malformed remote config: %v", err)
			}
			if config := d.Get("endpoint_config").(map[string]interface{}); len(config) != 0 {
				t.Fatalf("endpoint_config = %#v, want an empty map after a malformed unmanaged sample", config)
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeReadMalformedRemoteConfigWithPriorState(t *testing.T) {
	for _, tc := range []struct {
		name          string
		explicitEmpty bool
	}{
		{name: "import_then_unmanaged_refresh"},
		{name: "explicit_empty_with_prior_state", explicitEmpty: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newSccModeEndpointFixture(t, "pe-import", "on", "ReadWrite")
			fixture.created.Store(true)
			fixture.endpointConfig = `{"ConsistLevel":"0","CausalConsistRead":"0"}`
			res := polardb.ResourceEndpoint()
			var d *schema.ResourceData
			if tc.explicitEmpty {
				d = res.Data(&terraform.InstanceState{
					ID:         "pc-unit-test:pe-import",
					Attributes: map[string]string{"id": "pc-unit-test:pe-import"},
					RawConfig:  polarDBEndpointTestRawConfig(map[string]interface{}{}),
				})
			} else {
				d = res.TestResourceData()
			}
			d.SetId("pc-unit-test:pe-import")
			client := newSccModeTestClient(t, fixture.URL)
			if err := res.Read(d, client); err != nil {
				t.Fatalf("initial Read failed: %v", err)
			}
			initial := d.Get("endpoint_config").(map[string]interface{})
			if len(initial) != 2 || initial["ConsistLevel"] != "0" {
				t.Fatalf("initial endpoint_config = %#v, want the two adopted remote keys", initial)
			}

			fixture.endpointConfig = `{"NodesWeight":`
			if err := res.Read(d, client); err != nil {
				t.Fatalf("second Read turned a transient malformed sample into an error with prior state: %v", err)
			}
			preserved := d.Get("endpoint_config").(map[string]interface{})
			if len(preserved) != 2 || preserved["ConsistLevel"] != "0" || preserved["CausalConsistRead"] != "0" {
				t.Fatalf("endpoint_config after malformed sample = %#v, want the prior state preserved", preserved)
			}

			fixture.endpointConfig = `{"ConsistLevel":"1","CausalConsistRead":"session"}`
			if err := res.Read(d, client); err != nil {
				t.Fatalf("Read did not recover with a valid remote sample: %v", err)
			}
			recovered := d.Get("endpoint_config").(map[string]interface{})
			if len(recovered) != 2 || recovered["ConsistLevel"] != "1" || recovered["CausalConsistRead"] != "session" {
				t.Fatalf("endpoint_config after recovery = %#v, want the new remote values", recovered)
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeEndpointConfigConvergence(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
	fixture.created.Store(true)
	fixture.endpointConfig = `{"ConsistLevel":"0","CausalConsistRead":"0","ConsistTimeout":"20"}`
	client := newSccModeTestClient(t, fixture.URL)
	res := polardb.ResourceEndpoint()
	configured := map[string]interface{}{"ConsistLevel": "0", "CausalConsistRead": "0"}
	prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": configured,
	})
	prior.SetId("pc-unit-test:pe-existing")
	if err := res.Read(prior, client); err != nil {
		t.Fatal(err)
	}
	state := prior.State()
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": configured,
	})
	config.CtyValue = polarDBEndpointTestRawConfig(configured)
	diff, err := res.Diff(context.Background(), state, config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff != nil {
		t.Fatalf("partial endpoint_config produced a plan with unmanaged remote keys: %#v", diff)
	}

	desired := map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "0"}
	desiredConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": desired,
	})
	desiredConfig.CtyValue = polarDBEndpointTestRawConfig(desired)
	diff, err = res.Diff(context.Background(), state, desiredConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil {
		t.Fatal("expected a managed endpoint_config update")
	}
	fixture.endpointConfig = `{"ConsistLevel":"1","CausalConsistRead":"0","ConsistTimeout":"20"}`
	diff.RawConfig = desiredConfig.CtyValue
	nextState, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("managed endpoint_config update failed: %v", diags)
	}
	_, _, modifyCalls, modifyForm := fixture.requests()
	if modifyCalls != 1 {
		t.Fatalf("ModifyDBClusterEndpoint calls = %d, want 1", modifyCalls)
	}
	var sent map[string]interface{}
	if err := json.Unmarshal([]byte(modifyForm["EndpointConfig"][0]), &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 2 || sent["ConsistLevel"] != "1" || sent["CausalConsistRead"] != "0" {
		t.Fatalf("ModifyDBClusterEndpoint EndpointConfig = %#v, want only the two managed keys", sent)
	}
	secondDiff, err := res.Diff(context.Background(), nextState, desiredConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if secondDiff != nil {
		t.Fatalf("endpoint_config did not converge after update: %#v", secondDiff)
	}

	removed := map[string]interface{}{}
	removalConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": removed,
	})
	removalConfig.CtyValue = polarDBEndpointTestRawConfig(removed)
	removalDiff, err := res.Diff(context.Background(), nextState, removalConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if removalDiff != nil {
		t.Fatalf("clearing managed endpoint_config must preserve remote values: %#v", removalDiff)
	}
	_, _, modifyCalls, _ = fixture.requests()
	if modifyCalls != 1 {
		t.Fatalf("clearing managed endpoint_config triggered an unexpected ModifyDBClusterEndpoint call")
	}

	unrelatedConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":           "pc-unit-test",
		"endpoint_type":           "Custom",
		"read_write_mode":         "ReadWrite",
		"scc_mode":                "on",
		"endpoint_config":         removed,
		"db_endpoint_description": "after-removal",
	})
	unrelatedConfig.CtyValue = polarDBEndpointTestRawConfig(removed)
	unrelatedDiff, err := res.Diff(context.Background(), nextState, unrelatedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if unrelatedDiff == nil {
		t.Fatal("expected a description-only diff after clearing endpoint_config")
	}
	unrelatedDiff.RawConfig = unrelatedConfig.CtyValue
	nextState, diags = res.Apply(context.Background(), nextState, unrelatedDiff, client)
	if diags.HasError() {
		t.Fatalf("unrelated update after clearing endpoint_config failed: %v", diags)
	}
	_, _, modifyCalls, modifyForm = fixture.requests()
	if modifyCalls != 2 {
		t.Fatalf("ModifyDBClusterEndpoint calls after unrelated update = %d, want 2", modifyCalls)
	}
	if _, present := modifyForm["EndpointConfig"]; present {
		t.Fatalf("unrelated update unexpectedly sent EndpointConfig: %v", modifyForm["EndpointConfig"])
	}
	if got := nextState.Attributes["endpoint_config.%"]; got != "2" {
		t.Fatalf("managed endpoint_config count after unrelated update = %q, want 2 preserved keys", got)
	}
	if got := nextState.Attributes["endpoint_config.ConsistLevel"]; got != "1" {
		t.Fatalf("state ConsistLevel after unrelated update = %q, want preserved value 1", got)
	}
	if !strings.Contains(fixture.endpointConfig, `"ConsistLevel":"1"`) {
		t.Fatalf("remote ConsistLevel was not preserved after clearing and unrelated update: %s", fixture.endpointConfig)
	}
	refreshedState, refreshDiags := res.RefreshWithoutUpgrade(context.Background(), nextState, client)
	if refreshDiags.HasError() {
		t.Fatalf("state-only refresh after clearing failed: %v", refreshDiags)
	}
	if got := refreshedState.Attributes["endpoint_config.ConsistLevel"]; got != "1" {
		t.Fatalf("state-only refresh ConsistLevel = %q, want preserved value 1", got)
	}
	refreshDiff, err := res.Diff(context.Background(), refreshedState, unrelatedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if refreshDiff != nil {
		t.Fatalf("state-only refresh oscillated after clearing endpoint_config: %#v", refreshDiff)
	}
	unrelatedSecondDiff, err := res.Diff(context.Background(), nextState, unrelatedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if unrelatedSecondDiff != nil {
		t.Fatalf("unrelated update after clearing did not converge: %#v", unrelatedSecondDiff)
	}

	explicitB := map[string]interface{}{"ConsistLevel": "0", "CausalConsistRead": "0"}
	explicitBConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":           "pc-unit-test",
		"endpoint_type":           "Custom",
		"read_write_mode":         "ReadWrite",
		"scc_mode":                "on",
		"endpoint_config":         explicitB,
		"db_endpoint_description": "after-removal",
	})
	explicitBConfig.CtyValue = polarDBEndpointTestRawConfig(explicitB)
	explicitBDiff, err := res.Diff(context.Background(), nextState, explicitBConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if explicitBDiff == nil {
		t.Fatal("expected explicitly restored endpoint_config keys to produce a diff")
	}
	fixture.endpointConfig = `{"ConsistLevel":"0","CausalConsistRead":"0","ConsistTimeout":"20"}`
	explicitBDiff.RawConfig = explicitBConfig.CtyValue
	nextState, diags = res.Apply(context.Background(), nextState, explicitBDiff, client)
	if diags.HasError() {
		t.Fatalf("explicitly restoring endpoint_config failed: %v", diags)
	}
	_, _, modifyCalls, modifyForm = fixture.requests()
	if modifyCalls != 3 {
		t.Fatalf("ModifyDBClusterEndpoint calls after explicit restore = %d, want 3", modifyCalls)
	}
	sent = nil
	if err := json.Unmarshal([]byte(modifyForm["EndpointConfig"][0]), &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 2 || sent["ConsistLevel"] != "0" || sent["CausalConsistRead"] != "0" {
		t.Fatalf("explicit restore EndpointConfig = %#v, want only the two managed keys", sent)
	}
	finalDiff, err := res.Diff(context.Background(), nextState, explicitBConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if finalDiff != nil {
		t.Fatalf("explicitly restored endpoint_config did not converge: %#v", finalDiff)
	}
	refreshedState, refreshDiags = res.RefreshWithoutUpgrade(context.Background(), nextState, client)
	if refreshDiags.HasError() {
		t.Fatalf("state-only refresh after explicit restore failed: %v", refreshDiags)
	}
	if got := refreshedState.Attributes["endpoint_config.ConsistLevel"]; got != "0" {
		t.Fatalf("state-only refresh after explicit restore ConsistLevel = %q, want 0", got)
	}
	refreshDiff, err = res.Diff(context.Background(), refreshedState, explicitBConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if refreshDiff != nil {
		t.Fatalf("state-only refresh after explicit restore did not converge: %#v", refreshDiff)
	}

	partial := map[string]interface{}{"CausalConsistRead": "0"}
	partialConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":           "pc-unit-test",
		"endpoint_type":           "Custom",
		"read_write_mode":         "ReadWrite",
		"scc_mode":                "on",
		"endpoint_config":         partial,
		"db_endpoint_description": "after-removal",
	})
	partialConfig.CtyValue = polarDBEndpointTestRawConfig(partial)
	partialDiff, err := res.Diff(context.Background(), nextState, partialConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if partialDiff != nil {
		t.Fatalf("partial key removal must preserve the remote value without a plan: %#v", partialDiff)
	}
	partialUnrelatedConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":           "pc-unit-test",
		"endpoint_type":           "Custom",
		"read_write_mode":         "ReadWrite",
		"scc_mode":                "on",
		"endpoint_config":         partial,
		"db_endpoint_description": "after-partial-removal",
	})
	partialUnrelatedConfig.CtyValue = polarDBEndpointTestRawConfig(partial)
	partialUnrelatedDiff, err := res.Diff(context.Background(), nextState, partialUnrelatedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if partialUnrelatedDiff == nil {
		t.Fatal("expected a description-only diff after partial key removal")
	}
	partialUnrelatedDiff.RawConfig = partialUnrelatedConfig.CtyValue
	nextState, diags = res.Apply(context.Background(), nextState, partialUnrelatedDiff, client)
	if diags.HasError() {
		t.Fatalf("unrelated update after partial key removal failed: %v", diags)
	}
	_, _, modifyCalls, modifyForm = fixture.requests()
	if modifyCalls != 4 {
		t.Fatalf("ModifyDBClusterEndpoint calls after partial removal = %d, want 4", modifyCalls)
	}
	if _, present := modifyForm["EndpointConfig"]; present {
		t.Fatalf("partial removal unrelated update unexpectedly sent EndpointConfig: %v", modifyForm["EndpointConfig"])
	}
	if got := nextState.Attributes["endpoint_config.ConsistLevel"]; got != "0" {
		t.Fatalf("partial removal state ConsistLevel = %q, want preserved value 0", got)
	}
	refreshedState, refreshDiags = res.RefreshWithoutUpgrade(context.Background(), nextState, client)
	if refreshDiags.HasError() {
		t.Fatalf("state-only refresh after partial removal failed: %v", refreshDiags)
	}
	if got := refreshedState.Attributes["endpoint_config.ConsistLevel"]; got != "0" {
		t.Fatalf("partial removal refreshed ConsistLevel = %q, want preserved value 0", got)
	}
	partialFinalDiff, err := res.Diff(context.Background(), refreshedState, partialUnrelatedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if partialFinalDiff != nil {
		t.Fatalf("partial removal and unrelated update did not converge: %#v", partialFinalDiff)
	}
}

func TestUnitPolarDBEndpointSccModeImportConfigAdoption(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-import", "on", "ReadWrite")
	fixture.created.Store(true)
	fixture.endpointConfig = `{"ConsistLevel":"0","CausalConsistRead":"0","ConsistTimeout":"20","NodesWeight":{"pi-node-a":"10","pi-node-b":"20"}}`
	res := polardb.ResourceEndpoint()
	imported := res.TestResourceData()
	imported.SetId("pc-unit-test:pe-import")
	if err := res.Read(imported, newSccModeTestClient(t, fixture.URL)); err != nil {
		t.Fatal(err)
	}
	state := imported.State()
	if got := state.Attributes["endpoint_config.%"]; got != "4" {
		t.Fatalf("imported endpoint_config count = %q, want 4", got)
	}
	if got := state.Attributes["endpoint_config.NodesWeight"]; got != `{"pi-node-a":"10","pi-node-b":"20"}` {
		t.Fatalf("imported NodesWeight = %q, want a stable JSON object string", got)
	}
	for _, tc := range []struct {
		name   string
		config map[string]interface{}
	}{
		{name: "partial_config", config: map[string]interface{}{"ConsistLevel": "0", "CausalConsistRead": "0"}},
		{name: "equivalent_nested_config", config: map[string]interface{}{"ConsistLevel": "0", "CausalConsistRead": "0", "NodesWeight": `{ "pi-node-b": "20", "pi-node-a": "10" }`}},
		{name: "explicit_empty_config", config: map[string]interface{}{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": "ReadWrite",
				"scc_mode":        "on",
				"endpoint_config": tc.config,
			})
			config.CtyValue = polarDBEndpointTestRawConfig(tc.config)
			diff, err := res.Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff != nil {
				t.Fatalf("imported endpoint_config did not converge with adopted configuration: %#v", diff)
			}
		})
	}

	emptyState := &terraform.InstanceState{
		ID:         "pc-unit-test:pe-import",
		Attributes: map[string]string{"id": "pc-unit-test:pe-import"},
		RawConfig:  polarDBEndpointTestRawConfig(map[string]interface{}{}),
	}
	emptyData := res.Data(emptyState)
	if err := res.Read(emptyData, newSccModeTestClient(t, fixture.URL)); err != nil {
		t.Fatal(err)
	}
	if got := emptyData.State().Attributes["endpoint_config.%"]; got != "4" {
		t.Fatalf("empty prior state with explicit empty config has endpoint_config count %q, want 4", got)
	}
	emptyRefreshed, emptyDiags := res.RefreshWithoutUpgrade(context.Background(), emptyData.State(), newSccModeTestClient(t, fixture.URL))
	if emptyDiags.HasError() {
		t.Fatalf("refresh after explicit empty config failed: %v", emptyDiags)
	}
	if got := emptyRefreshed.Attributes["endpoint_config.%"]; got != "4" {
		t.Fatalf("explicit empty config oscillated after refresh, endpoint_config count %q", got)
	}

	changed := map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "0"}
	changedConfig := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": changed,
	})
	changedConfig.CtyValue = polarDBEndpointTestRawConfig(changed)
	changedDiff, err := res.Diff(context.Background(), state, changedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if changedDiff == nil {
		t.Fatal("expected a managed value change after import")
	}
	fixture.endpointConfig = `{"ConsistLevel":"1","CausalConsistRead":"0","ConsistTimeout":"20","NodesWeight":{"pi-node-a":"10","pi-node-b":"20"}}`
	changedDiff.RawConfig = changedConfig.CtyValue
	nextState, diags := res.Apply(context.Background(), state, changedDiff, newSccModeTestClient(t, fixture.URL))
	if diags.HasError() {
		t.Fatalf("managed update after import failed: %v", diags)
	}
	_, _, modifyCalls, modifyForm := fixture.requests()
	if modifyCalls != 1 {
		t.Fatalf("ModifyDBClusterEndpoint calls after import = %d, want 1", modifyCalls)
	}
	var sent map[string]interface{}
	if err := json.Unmarshal([]byte(modifyForm["EndpointConfig"][0]), &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 2 || sent["ConsistLevel"] != "1" || sent["CausalConsistRead"] != "0" {
		t.Fatalf("EndpointConfig after import = %#v, want only the two managed keys", sent)
	}
	secondDiff, err := res.Diff(context.Background(), nextState, changedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if secondDiff != nil {
		t.Fatalf("managed update after import did not converge: %#v", secondDiff)
	}
}

func TestUnitPolarDBEndpointSccModeNestedConfigRequest(t *testing.T) {
	for _, tc := range []struct {
		name       string
		weightJSON string
		wantWeight interface{}
	}{
		{name: "string_weight", weightJSON: `{"pi-node-a":"10"}`, wantWeight: "10"},
		{name: "numeric_weight", weightJSON: `{"pi-node-a":10}`, wantWeight: float64(10)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newSccModeEndpointFixture(t, "pe-new", "on", "ReadWrite")
			fixture.endpointConfig = `{"NodesWeight":{"pi-node-a":"10"}}`
			res := polardb.ResourceEndpoint()
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": "ReadWrite",
				"endpoint_config": map[string]interface{}{"NodesWeight": tc.weightJSON},
			})
			d.MarkNewResource()
			if err := res.Create(d, newSccModeTestClient(t, fixture.URL)); err != nil {
				t.Fatalf("create with NodesWeight failed: %s", err)
			}
			createCalls, createForm, modifyCalls, modifyForm := fixture.requests()
			if createCalls != 1 || modifyCalls != 1 {
				t.Fatalf("Create/Modify calls = %d/%d, want 1/1", createCalls, modifyCalls)
			}
			for action, form := range map[string]map[string][]string{"create": createForm, "modify": modifyForm} {
				encoded := form["EndpointConfig"]
				if len(encoded) != 1 {
					t.Fatalf("%s EndpointConfig = %v, want one JSON payload", action, encoded)
				}
				var sent map[string]interface{}
				if err := json.Unmarshal([]byte(encoded[0]), &sent); err != nil {
					t.Fatal(err)
				}
				nodesWeight, ok := sent["NodesWeight"].(map[string]interface{})
				if len(sent) != 1 || !ok || len(nodesWeight) != 1 || nodesWeight["pi-node-a"] != tc.wantWeight {
					t.Fatalf("%s EndpointConfig = %#v, want NodesWeight as an object", action, sent)
				}
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeConfigValueCompatibility(t *testing.T) {
	for index, value := range []string{"", "[1,2]", "10", "true", "null", "pi-a:10", "abc"} {
		t.Run(fmt.Sprintf("value_%d", index), func(t *testing.T) {
			operations := []string{"create", "update"}
			if value == "" {
				// SDKv2 treats an empty computed-map value as unset during update diffs.
				operations = []string{"create"}
			}
			for _, operation := range operations {
				t.Run(operation, func(t *testing.T) {
					fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
					fixture.created.Store(true)
					remoteConfig, err := json.Marshal(map[string]interface{}{"NodesWeight": value})
					if err != nil {
						t.Fatal(err)
					}
					res := polardb.ResourceEndpoint()
					assertForwarded := func(action string, form map[string][]string) {
						t.Helper()
						encoded := form["EndpointConfig"]
						if len(encoded) != 1 {
							t.Fatalf("%s EndpointConfig = %v, want one JSON payload", action, encoded)
						}
						var sent map[string]interface{}
						if err := json.Unmarshal([]byte(encoded[0]), &sent); err != nil {
							t.Fatal(err)
						}
						if sent["NodesWeight"] != value {
							t.Fatalf("%s NodesWeight = %#v, want original string %q", action, sent["NodesWeight"], value)
						}
					}
					if operation == "create" {
						fixture.created.Store(false)
						fixture.endpointConfig = string(remoteConfig)
						d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
							"db_cluster_id":   "pc-unit-test",
							"endpoint_type":   "Custom",
							"read_write_mode": "ReadWrite",
							"endpoint_config": map[string]interface{}{"NodesWeight": value},
						})
						d.MarkNewResource()
						if err := res.Create(d, newSccModeTestClient(t, fixture.URL)); err != nil {
							t.Fatalf("Create rejected the previously forwarded value %q: %v", value, err)
						}
						createCalls, createForm, modifyCalls, modifyForm := fixture.requests()
						if createCalls != 1 || modifyCalls != 1 {
							t.Fatalf("Create/Modify calls = %d/%d, want 1/1", createCalls, modifyCalls)
						}
						assertForwarded("Create", createForm)
						assertForwarded("Modify", modifyForm)
						return
					}

					fixture.endpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"10\"}"}`
					fixture.targetEndpointConfig = string(remoteConfig)
					fixture.applyTargetAfterReads = 2
					prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
						"db_cluster_id":   "pc-unit-test",
						"endpoint_type":   "Custom",
						"read_write_mode": "ReadWrite",
						"scc_mode":        "on",
						"endpoint_config": map[string]interface{}{"NodesWeight": `{"pi-node-a":10}`},
					})
					prior.SetId("pc-unit-test:pe-existing")
					changed := map[string]interface{}{"NodesWeight": value}
					config := terraform.NewResourceConfigRaw(map[string]interface{}{
						"db_cluster_id":   "pc-unit-test",
						"endpoint_type":   "Custom",
						"read_write_mode": "ReadWrite",
						"scc_mode":        "on",
						"endpoint_config": changed,
					})
					config.CtyValue = polarDBEndpointTestRawConfig(changed)
					diff, err := res.Diff(context.Background(), prior.State(), config, nil)
					if err != nil {
						t.Fatal(err)
					}
					if diff == nil {
						t.Fatal("expected a NodesWeight update")
					}
					diff.RawConfig = config.CtyValue
					if _, diags := res.Apply(context.Background(), prior.State(), diff, newSccModeTestClient(t, fixture.URL)); diags.HasError() {
						t.Fatalf("Update rejected the previously forwarded value %q: %v", value, diags)
					}
					createCalls, _, modifyCalls, modifyForm := fixture.requests()
					if createCalls != 0 || modifyCalls != 1 {
						t.Fatalf("Create/Modify calls = %d/%d, want 0/1", createCalls, modifyCalls)
					}
					assertForwarded("Modify", modifyForm)
				})
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeNonObjectConfigUpdateNotSuppressed(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
	fixture.created.Store(true)
	fixture.endpointConfig = `{"NodesWeight":"10"}`
	fixture.targetEndpointConfig = `{"NodesWeight":"10.0"}`
	fixture.applyTargetAfterReads = 2
	res := polardb.ResourceEndpoint()
	prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": map[string]interface{}{"NodesWeight": "10"},
	})
	prior.SetId("pc-unit-test:pe-existing")
	changed := map[string]interface{}{"NodesWeight": "10.0"}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": changed,
	})
	config.CtyValue = polarDBEndpointTestRawConfig(changed)
	diff, err := res.Diff(context.Background(), prior.State(), config, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil {
		t.Fatal("non-object NodesWeight change from 10 to 10.0 was incorrectly suppressed")
	}
	diff.RawConfig = config.CtyValue
	if _, diags := res.Apply(context.Background(), prior.State(), diff, newSccModeTestClient(t, fixture.URL)); diags.HasError() {
		t.Fatalf("non-object NodesWeight update failed: %v", diags)
	}
	createCalls, _, modifyCalls, modifyForm := fixture.requests()
	if createCalls != 0 || modifyCalls != 1 {
		t.Fatalf("Create/Modify calls = %d/%d, want 0/1", createCalls, modifyCalls)
	}
	var sent map[string]interface{}
	if err := json.Unmarshal([]byte(modifyForm["EndpointConfig"][0]), &sent); err != nil {
		t.Fatal(err)
	}
	if sent["NodesWeight"] != "10.0" {
		t.Fatalf("Modify NodesWeight = %#v, want the exact new string 10.0", sent["NodesWeight"])
	}
}

func TestUnitPolarDBEndpointSccModeNestedConfigUpdate(t *testing.T) {
	for _, tc := range []struct {
		name              string
		priorWeight       string
		changedWeight     string
		wantRequestWeight interface{}
	}{
		{name: "string_weights", priorWeight: `{"pi-node-a":"10","pi-node-b":"20"}`, changedWeight: `{ "pi-node-b": "30", "pi-node-a": "10" }`, wantRequestWeight: "30"},
		{name: "numeric_weights", priorWeight: `{"pi-node-a":10,"pi-node-b":20}`, changedWeight: `{ "pi-node-b": 30, "pi-node-a": 10 }`, wantRequestWeight: float64(30)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
			fixture.created.Store(true)
			fixture.endpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"10\",\"pi-node-b\":\"20\"}"}`
			fixture.targetEndpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"10\",\"pi-node-b\":\"30\"}"}`
			fixture.applyTargetAfterReads = 3
			res := polardb.ResourceEndpoint()
			prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": "ReadWrite",
				"scc_mode":        "on",
				"endpoint_config": map[string]interface{}{"NodesWeight": tc.priorWeight},
			})
			prior.SetId("pc-unit-test:pe-existing")
			changed := map[string]interface{}{"NodesWeight": tc.changedWeight}
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": "ReadWrite",
				"scc_mode":        "on",
				"endpoint_config": changed,
			})
			config.CtyValue = polarDBEndpointTestRawConfig(changed)
			diff, err := res.Diff(context.Background(), prior.State(), config, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff == nil {
				t.Fatal("expected a real NodesWeight change to produce a diff")
			}
			diff.RawConfig = config.CtyValue
			nextState, diags := res.Apply(context.Background(), prior.State(), diff, newSccModeTestClient(t, fixture.URL))
			if diags.HasError() {
				t.Fatalf("NodesWeight update failed: %v", diags)
			}
			if fixture.readsAfterModify < 3 {
				t.Fatalf("NodesWeight target became visible after %d reads, want the waiter to continue through at least 3", fixture.readsAfterModify)
			}
			if got := nextState.Attributes["endpoint_config.NodesWeight"]; got != `{"pi-node-a":"10","pi-node-b":"30"}` {
				t.Fatalf("updated NodesWeight = %q, want the target object", got)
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
			if !ok || nodesWeight["pi-node-b"] != tc.wantRequestWeight {
				t.Fatalf("Modify EndpointConfig = %#v, want the changed NodesWeight object", sent)
			}
			secondDiff, err := res.Diff(context.Background(), nextState, config, nil)
			if err != nil {
				t.Fatal(err)
			}
			if secondDiff != nil {
				t.Fatalf("NodesWeight update did not converge: %#v", secondDiff)
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeFlatConfigEmptyRemoteWait(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
	fixture.created.Store(true)
	fixture.endpointConfig = ""
	fixture.targetEndpointConfig = `{"ConsistLevel":"0"}`
	fixture.applyTargetAfterReads = 2
	service := polardb.NewService(newSccModeTestClient(t, fixture.URL))
	if err := service.WaitPolardbEndpointConfigEffect("pc-unit-test:pe-existing", map[string]string{
		"EndpointConfig": `{"ConsistLevel":"0"}`,
	}, 10); err != nil {
		t.Fatalf("empty remote config should keep polling until the target appears: %v", err)
	}
	if fixture.readsAfterModify != 2 {
		t.Fatalf("flat config reads = %d, want 2", fixture.readsAfterModify)
	}
}

func TestUnitPolarDBEndpointSccModeTransientMalformedRemoteWait(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
	fixture.created.Store(true)
	fixture.endpointConfig = `{"NodesWeight":`
	fixture.targetEndpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"10\"}"}`
	fixture.applyTargetAfterReads = 2
	service := polardb.NewService(newSccModeTestClient(t, fixture.URL))
	if err := service.WaitPolardbEndpointConfigEffect("pc-unit-test:pe-existing", map[string]string{
		"EndpointConfig": `{"NodesWeight":{"pi-node-a":"10"}}`,
	}, 10); err != nil {
		t.Fatalf("transient malformed remote JSON should keep polling until the target appears: %v", err)
	}
	if fixture.readsAfterModify != 2 {
		t.Fatalf("malformed remote config reads = %d, want 2", fixture.readsAfterModify)
	}
}

func TestUnitPolarDBEndpointSccModeNestedNumericConfigEquivalentForms(t *testing.T) {
	for _, requested := range []string{
		`{"pi-node-a":10}`,
		`{"pi-node-a":10.0}`,
		`{"pi-node-a":1e1}`,
		`{"pi-node-a":"10.0"}`,
		`{"pi-node-a":"1e1"}`,
	} {
		t.Run(requested, func(t *testing.T) {
			res := polardb.ResourceEndpoint()
			prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": "ReadWrite",
				"scc_mode":        "on",
				"endpoint_config": map[string]interface{}{"NodesWeight": `{"pi-node-a":10}`},
			})
			prior.SetId("pc-unit-test:pe-existing")
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": "ReadWrite",
				"scc_mode":        "on",
				"endpoint_config": map[string]interface{}{"NodesWeight": requested},
			})
			config.CtyValue = polarDBEndpointTestRawConfig(map[string]interface{}{"NodesWeight": requested})
			diff, err := res.Diff(context.Background(), prior.State(), config, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff != nil {
				t.Fatalf("equivalent numeric NodesWeight encoding produced a diff: %#v", diff)
			}

			fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
			fixture.created.Store(true)
			fixture.endpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"10\"}"}`
			service := polardb.NewService(newSccModeTestClient(t, fixture.URL))
			if err := service.WaitPolardbEndpointConfigEffect("pc-unit-test:pe-existing", map[string]string{
				"EndpointConfig": `{"NodesWeight":` + requested + `}`,
			}, 5); err != nil {
				t.Fatalf("equivalent numeric requested weight and string response weight should satisfy the waiter: %v", err)
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeNestedNumericConfigPrecisionWait(t *testing.T) {
	for _, tc := range []struct {
		name      string
		initial   string
		target    string
		requested string
	}{
		{name: "distinct_large_integers", initial: "9007199254740992", target: "9007199254740993", requested: "9007199254740993"},
		{name: "large_exponents", initial: "1e400", target: "1e401", requested: "1e401"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
			fixture.created.Store(true)
			fixture.endpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"` + tc.initial + `\"}"}`
			fixture.targetEndpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"` + tc.target + `\"}"}`
			fixture.applyTargetAfterReads = 2
			service := polardb.NewService(newSccModeTestClient(t, fixture.URL))
			if err := service.WaitPolardbEndpointConfigEffect("pc-unit-test:pe-existing", map[string]string{
				"EndpointConfig": `{"NodesWeight":{"pi-node-a":` + tc.requested + `}}`,
			}, 5); err != nil {
				t.Fatalf("exact numeric waiter failed: %v", err)
			}
			if fixture.readsAfterModify != 2 {
				t.Fatalf("numeric waiter reads = %d, want the old value to be rejected before the target appears", fixture.readsAfterModify)
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeNestedNumericConfigReadPrecision(t *testing.T) {
	for _, tc := range []struct {
		name       string
		remote     string
		configured string
	}{
		{name: "large_integer", remote: "9007199254740993", configured: "9.007199254740993e15"},
		{name: "large_exponent", remote: "1e400", configured: "10e399"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
			fixture.created.Store(true)
			fixture.endpointConfig = `{"NodesWeight":{"pi-node-a":` + tc.remote + `}}`
			res := polardb.ResourceEndpoint()
			data := res.TestResourceData()
			data.SetId("pc-unit-test:pe-existing")
			if err := res.Read(data, newSccModeTestClient(t, fixture.URL)); err != nil {
				t.Fatal(err)
			}
			state := data.State()
			if got := state.Attributes["endpoint_config.NodesWeight"]; got != `{"pi-node-a":`+tc.remote+`}` {
				t.Fatalf("read NodesWeight = %q, want exact remote number %s", got, tc.remote)
			}
			changed := map[string]interface{}{"NodesWeight": `{"pi-node-a":` + tc.configured + `}`}
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": "ReadWrite",
				"scc_mode":        "on",
				"endpoint_config": changed,
			})
			config.CtyValue = polarDBEndpointTestRawConfig(changed)
			diff, err := res.Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff != nil {
				t.Fatalf("equivalent large numeric NodesWeight produced a diff: %#v", diff)
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeNestedConfigStringRoundTrip(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
	fixture.created.Store(true)
	fixture.endpointConfig = `{"NodesWeight":"{\"pi-node-a\":\"10\"}"}`
	service := polardb.NewService(newSccModeTestClient(t, fixture.URL))
	if err := service.WaitPolardbEndpointConfigEffect("pc-unit-test:pe-existing", map[string]string{
		"EndpointConfig": `{"NodesWeight":"{\"pi-node-a\":\"10\"}"}`,
	}, 5); err != nil {
		t.Fatalf("equivalent nested JSON strings should satisfy the waiter: %v", err)
	}
}

func TestUnitPolarDBEndpointSccModeCreateRequest(t *testing.T) {
	res := polardb.ResourceEndpoint()
	for _, tc := range []struct {
		name           string
		sccMode        string
		configured     bool
		endpointConfig map[string]interface{}
	}{
		{name: "configured_on", sccMode: "on", configured: true},
		{name: "configured_on_with_session", sccMode: "on", configured: true, endpointConfig: map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "session"}},
		{name: "configured_off", sccMode: "off", configured: true},
		{name: "unconfigured"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newSccModeEndpointFixture(t, "pe-new", tc.sccMode, "ReadWrite")
			client := newSccModeTestClient(t, fixture.URL)
			var expectedEndpointConfig string
			if tc.endpointConfig != nil {
				encoded, err := json.Marshal(tc.endpointConfig)
				if err != nil {
					t.Fatalf("marshal expected endpoint config: %v", err)
				}
				expectedEndpointConfig = string(encoded)
				fixture.endpointConfig = expectedEndpointConfig
			}
			raw := map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": "ReadWrite",
				"endpoint_config": map[string]interface{}{"ConsistLevel": "0"},
			}
			if tc.endpointConfig != nil {
				raw["endpoint_config"] = tc.endpointConfig
			}
			if tc.configured {
				raw["scc_mode"] = tc.sccMode
			}
			d := schema.TestResourceDataRaw(t, res.Schema, raw)
			d.MarkNewResource()
			if err := res.Create(d, client); err != nil {
				t.Fatalf("create failed: %s", err)
			}
			createCalls, createForm, modifyCalls, modifyForm := fixture.requests()
			if createCalls < 1 {
				t.Fatal("CreateDBClusterEndpoint was not called")
			}
			assertSccModeParam(t, "create", createForm, tc.sccMode, tc.configured)
			if tc.configured && modifyCalls < 1 {
				t.Fatal("ModifyDBClusterEndpoint was not called after the configured create")
			}
			if modifyCalls > 0 {
				assertSccModeParam(t, "modify", modifyForm, tc.sccMode, tc.configured)
			}
			if tc.endpointConfig != nil {
				for action, form := range map[string]map[string][]string{"create": createForm, "modify": modifyForm} {
					got, present := form["EndpointConfig"]
					if !present || len(got) != 1 || got[0] != expectedEndpointConfig {
						t.Fatalf("%s EndpointConfig = %v, want %q", action, got, expectedEndpointConfig)
					}
				}
			}
		})
	}
}

func TestUnitPolarDBEndpointSccModeCreateCausalConsistReadZero(t *testing.T) {
	endpointConfig := map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "0"}
	expectedEndpointConfig, err := json.Marshal(endpointConfig)
	if err != nil {
		t.Fatalf("marshal expected endpoint config: %v", err)
	}
	fixture := newSccModeEndpointFixture(t, "pe-new", "on", "ReadWrite")
	fixture.endpointConfig = string(expectedEndpointConfig)
	client := newSccModeTestClient(t, fixture.URL)
	res := polardb.ResourceEndpoint()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": endpointConfig,
	})
	d.MarkNewResource()
	if err := res.Create(d, client); err != nil {
		t.Fatalf("create with CausalConsistRead=0 failed: %v", err)
	}
	createCalls, createForm, modifyCalls, modifyForm := fixture.requests()
	if createCalls != 1 || modifyCalls != 1 {
		t.Fatalf("unexpected API calls: create=%d modify=%d", createCalls, modifyCalls)
	}
	for action, form := range map[string]map[string][]string{"create": createForm, "modify": modifyForm} {
		assertSccModeParam(t, action, form, "on", true)
		if got := form["EndpointConfig"]; len(got) != 1 || got[0] != string(expectedEndpointConfig) {
			t.Fatalf("%s EndpointConfig = %v, want %q", action, got, expectedEndpointConfig)
		}
		if got := form["ReadWriteMode"]; len(got) != 1 || got[0] != "ReadWrite" {
			t.Fatalf("%s ReadWriteMode = %v, want ReadWrite", action, got)
		}
	}
}

func TestUnitPolarDBEndpointSccModeUpdateCausalConsistReadZero(t *testing.T) {
	endpointConfig := map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "0"}
	expectedEndpointConfig, err := json.Marshal(endpointConfig)
	if err != nil {
		t.Fatalf("marshal expected endpoint config: %v", err)
	}
	fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
	fixture.endpointConfig = string(expectedEndpointConfig)
	fixture.created.Store(true)
	client := newSccModeTestClient(t, fixture.URL)
	res := polardb.ResourceEndpoint()
	prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "off",
		"endpoint_config": map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "session"},
	})
	prior.SetId("pc-unit-test:pe-existing")
	state := prior.State()
	if state == nil {
		t.Fatal("expected an initial state for the update scenario")
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":   "pc-unit-test",
		"endpoint_type":   "Custom",
		"read_write_mode": "ReadWrite",
		"scc_mode":        "on",
		"endpoint_config": endpointConfig,
	})
	diff, err := res.Diff(context.Background(), state, config, nil)
	if err != nil {
		t.Fatalf("diff failed: %s", err)
	}
	if diff == nil {
		t.Fatal("expected an off-to-on diff with CausalConsistRead=0")
	}
	_, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("update with CausalConsistRead=0 failed: %v", diags)
	}
	createCalls, _, modifyCalls, modifyForm := fixture.requests()
	if createCalls != 0 || modifyCalls != 1 {
		t.Fatalf("unexpected API calls: create=%d modify=%d", createCalls, modifyCalls)
	}
	assertSccModeParam(t, "modify", modifyForm, "on", true)
	if got := modifyForm["EndpointConfig"]; len(got) != 1 || got[0] != string(expectedEndpointConfig) {
		t.Fatalf("modify EndpointConfig = %v, want %q", got, expectedEndpointConfig)
	}
}

func TestUnitPolarDBEndpointSccModeUnrelatedUpdate(t *testing.T) {
	fixture := newSccModeEndpointFixture(t, "pe-existing", "on", "ReadWrite")
	fixture.created.Store(true)
	client := newSccModeTestClient(t, fixture.URL)
	res := polardb.ResourceEndpoint()
	prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"db_cluster_id":           "pc-unit-test",
		"endpoint_type":           "Custom",
		"read_write_mode":         "ReadWrite",
		"scc_mode":                "on",
		"endpoint_config":         map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "0"},
		"db_endpoint_description": "before",
	})
	prior.SetId("pc-unit-test:pe-existing")
	state := prior.State()
	if state == nil {
		t.Fatal("expected an initial state for the unrelated update scenario")
	}
	config := terraform.NewResourceConfigRaw(map[string]interface{}{
		"db_cluster_id":           "pc-unit-test",
		"endpoint_type":           "Custom",
		"read_write_mode":         "ReadWrite",
		"scc_mode":                "on",
		"endpoint_config":         map[string]interface{}{"ConsistLevel": "1", "CausalConsistRead": "0"},
		"db_endpoint_description": "after",
	})
	diff, err := res.Diff(context.Background(), state, config, nil)
	if err != nil {
		t.Fatalf("diff failed: %s", err)
	}
	if diff == nil {
		t.Fatal("expected a description-only diff")
	}
	_, diags := res.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("unrelated update was rejected: %v", diags)
	}
	createCalls, _, modifyCalls, modifyForm := fixture.requests()
	if createCalls != 0 || modifyCalls != 1 {
		t.Fatalf("unexpected API calls: create=%d modify=%d", createCalls, modifyCalls)
	}
	if got := modifyForm["DBEndpointDescription"]; len(got) != 1 || got[0] != "after" {
		t.Fatalf("modify DBEndpointDescription = %v, want after", got)
	}
	for _, key := range []string{"SccMode", "EndpointConfig"} {
		if got, present := modifyForm[key]; present {
			t.Fatalf("unrelated update unexpectedly sent %s=%v", key, got)
		}
	}
}

func TestUnitPolarDBEndpointSccModeUpdateRequest(t *testing.T) {
	for _, tc := range []struct {
		name          string
		priorSccMode  string
		nextSccMode   string
		priorRW       string
		nextRW        string
		serverSccMode string
		serverRW      string
		wantSccMode   string
	}{
		{name: "update_off", priorSccMode: "on", nextSccMode: "off", priorRW: "ReadWrite", nextRW: "ReadWrite", serverSccMode: "off", serverRW: "ReadWrite", wantSccMode: "off"},
		{name: "unchanged_scc_mode", priorSccMode: "on", nextSccMode: "on", priorRW: "ReadWrite", nextRW: "ReadOnly", serverSccMode: "on", serverRW: "ReadOnly"},
		{name: "update_scc_mode_and_read_write_mode", priorSccMode: "off", nextSccMode: "on", priorRW: "ReadWrite", nextRW: "ReadOnly", serverSccMode: "on", serverRW: "ReadOnly", wantSccMode: "on"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			endpointConfig := map[string]interface{}{"ConsistLevel": "0", "CausalConsistRead": "0"}
			expectedEndpointConfig, err := json.Marshal(endpointConfig)
			if err != nil {
				t.Fatalf("marshal expected endpoint config: %v", err)
			}
			fixture := newSccModeEndpointFixture(t, "pe-existing", tc.serverSccMode, tc.serverRW)
			fixture.endpointConfig = string(expectedEndpointConfig)
			fixture.created.Store(true)
			client := newSccModeTestClient(t, fixture.URL)
			res := polardb.ResourceEndpoint()
			prior := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": tc.priorRW,
				"scc_mode":        tc.priorSccMode,
				"endpoint_config": endpointConfig,
			})
			prior.SetId("pc-unit-test:pe-existing")
			state := prior.State()
			if state == nil {
				t.Fatal("expected an initial state for the update scenario")
			}
			config := terraform.NewResourceConfigRaw(map[string]interface{}{
				"db_cluster_id":   "pc-unit-test",
				"endpoint_type":   "Custom",
				"read_write_mode": tc.nextRW,
				"scc_mode":        tc.nextSccMode,
				"endpoint_config": endpointConfig,
			})
			diff, err := res.Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatalf("diff failed: %s", err)
			}
			if diff == nil {
				t.Fatal("expected a diff for the update scenario")
			}
			if _, diags := res.Apply(context.Background(), state, diff, client); diags.HasError() {
				t.Fatalf("apply failed: %v", diags)
			}
			createCalls, _, modifyCalls, modifyForm := fixture.requests()
			if createCalls != 0 {
				t.Fatalf("CreateDBClusterEndpoint was called %d times during the update", createCalls)
			}
			if modifyCalls < 1 {
				t.Fatal("ModifyDBClusterEndpoint was not called")
			}
			got, present := modifyForm["SccMode"]
			if tc.wantSccMode == "" {
				if present {
					t.Fatalf("modify sent SccMode %v although it did not change", got)
				}
			} else if !present || len(got) != 1 || got[0] != tc.wantSccMode {
				t.Fatalf("modify SccMode = %v (present=%v), want %q", got, present, tc.wantSccMode)
			}
			if tc.priorRW != tc.nextRW {
				if rw := modifyForm["ReadWriteMode"]; len(rw) != 1 || rw[0] != tc.nextRW {
					t.Fatalf("modify ReadWriteMode = %v, want %q", rw, tc.nextRW)
				}
			}
		})
	}
}
