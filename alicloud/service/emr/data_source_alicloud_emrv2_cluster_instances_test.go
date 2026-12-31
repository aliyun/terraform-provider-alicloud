package emr_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	emr "github.com/aliyun/terraform-provider-alicloud/alicloud/service/emr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAlicloudEmrV2ClusterInstancesDataSource(t *testing.T) {
	rand := tfacctest.RandInt()
	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudEmrV2ClusterInstancesDataSourceName(rand, map[string]string{
			"cluster_id":       `"${alicloud_emrv2_cluster.default.id}"`,
			"node_group_names": `["${alicloud_emrv2_cluster.default.node_groups.0.node_group_name}"]`,
		}),
		FakeConfig: testAccCheckAlicloudEmrV2ClusterInstancesDataSourceName(rand, map[string]string{
			"cluster_id":       `"${alicloud_emrv2_cluster.default.id}_fake"`,
			"node_group_names": `["${alicloud_emrv2_cluster.default.node_groups.0.node_group_name}_fake"]`,
		}),
	}

	clusterStatesConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudEmrV2ClusterInstancesDataSourceName(rand, map[string]string{
			"cluster_id":      `"${alicloud_emrv2_cluster.default.id}"`,
			"instance_states": `["Running"]`,
		}),
		FakeConfig: testAccCheckAlicloudEmrV2ClusterInstancesDataSourceName(rand, map[string]string{
			"cluster_id":      `"${alicloud_emrv2_cluster.default.id}_fake"`,
			"instance_states": `["Stopped"]`,
		}),
	}

	var existAlicloudEmrClustersDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                       "1",
			"instances.#":                 "1",
			"names.#":                     "1",
			"total_count":                 "1",
			"instances.0.instance_state":  "Running",
			"instances.0.create_time":     acctest.CHECKSET,
			"instances.0.instance_id":     acctest.CHECKSET,
			"instances.0.instance_name":   acctest.CHECKSET,
			"instances.0.node_group_id":   acctest.CHECKSET,
			"instances.0.node_group_type": "MASTER",
		}
	}
	var fakeAlicloudEmrClustersDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":       "0",
			"names.#":     "0",
			"instances.#": "0",
			"total_count": "0",
		}
	}
	var alicloudEmrClustersCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_emrv2_cluster_instances.default",
		ExistMapFunc: existAlicloudEmrClustersDataSourceNameMapFunc,
		FakeMapFunc:  fakeAlicloudEmrClustersDataSourceNameMapFunc,
	}
	noMatchConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudEmrV2ClusterInstancesDataSourceName(rand, map[string]string{
			"cluster_id":       `"${alicloud_emrv2_cluster.default.id}"`,
			"node_group_names": `["${alicloud_emrv2_cluster.default.node_groups.0.node_group_name}-nomatch"]`,
		}),
		ExistChangMap: map[string]string{
			"ids.#":                       "0",
			"names.#":                     "0",
			"instances.#":                 "0",
			"total_count":                 "0",
			"instances.0.instance_state":  acctest.REMOVEKEY,
			"instances.0.create_time":     acctest.REMOVEKEY,
			"instances.0.instance_id":     acctest.REMOVEKEY,
			"instances.0.instance_name":   acctest.REMOVEKEY,
			"instances.0.node_group_id":   acctest.REMOVEKEY,
			"instances.0.node_group_type": acctest.REMOVEKEY,
		},
	}
	alicloudEmrClustersCheckInfo.DataSourceTestCheck(t, rand, nameRegexConf, clusterStatesConf, noMatchConf)
}

func testAccCheckAlicloudEmrV2ClusterInstancesDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`

variable "name" {  
   default = "tf-testAccClusters-%d"
}

data "alicloud_resource_manager_resource_groups" "default" {
	status = "OK"
}

data "alicloud_zones" "default" {
	available_instance_type = "ecs.g7.xlarge"
}

resource "alicloud_vpc" "default" {
  vpc_name = "${var.name}"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id = "${alicloud_vpc.default.id}"
  cidr_block = "172.16.0.0/21"
  zone_id = "${data.alicloud_zones.default.zones.0.id}"
  vswitch_name = "${var.name}"
}

resource "alicloud_ecs_key_pair" "default" {
  key_pair_name = "${var.name}"
}

resource "alicloud_security_group" "default" {
    name = "${var.name}"
    vpc_id = "${alicloud_vpc.default.id}"
}

resource "alicloud_ram_role" "default" {
  name        = var.name
  document    = <<EOF
    {
        "Statement": [
        {
            "Action": "sts:AssumeRole",
            "Effect": "Allow",
            "Principal": {
            "Service": [
                "emr.aliyuncs.com",
                "ecs.aliyuncs.com"
            ]
            }
        }
        ],
        "Version": "1"
    }
    EOF
  description = "this is a role test."
  force       = true
}

resource "alicloud_emrv2_cluster" "default" {
  cluster_name = var.name
  cluster_type = "OLAP"
  release_version = "EMR-5.10.0"
  payment_type = "PayAsYouGo"
  deploy_mode = "NORMAL"
  security_mode = "NORMAL"
  resource_group_id = "${data.alicloud_resource_manager_resource_groups.default.ids.0}"
  applications = ["ZOOKEEPER"]

  node_attributes {
    ram_role = "${alicloud_ram_role.default.name}"
    security_group_id = "${alicloud_security_group.default.id}"
    vpc_id = "${alicloud_vpc.default.id}"
    zone_id = "${data.alicloud_zones.default.zones.0.id}"
    key_pair_name = "${alicloud_ecs_key_pair.default.id}"
  }
  
  node_groups {
    node_group_type = "MASTER"
    node_group_name = "emr-master"
    payment_type = "PayAsYouGo"
    vswitch_ids = ["${alicloud_vswitch.default.id}"]
    with_public_ip = false
    instance_types = ["ecs.g7.xlarge"]
    node_count = 1
    system_disk {
      category = "cloud_essd"
      size = 80
      count = 1
    }
    data_disks {
      category = "cloud_essd"
      size = 80
      count = 1
    }
  }

  tags = {
      Created = "TF"
  }
}

data "alicloud_emrv2_cluster_instances" "default" {   
   %s
}
`, rand, strings.Join(pairs, " \n "))
	return config
}

func emrV2ClusterInstancesMockClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-access-key-id").
		SetAccessKeySecret("test-access-key-secret"))
	if err != nil {
		t.Fatalf("build credential failed: %v", err)
	}
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	endpoints := new(sync.Map)
	clientConfig := &clientconfig.Config{
		AccessKey:            "test-access-key-id",
		SecretKey:            "test-access-key-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	aliyunClient, err := client.NewClient(clientConfig)
	if err != nil {
		t.Fatalf("build client failed: %v", err)
	}
	endpoints.Store("emr", endpoint)
	return aliyunClient
}

func emrV2ClusterInstancesMockNode(id, name, nodeGroupID string) map[string]interface{} {
	return map[string]interface{}{
		"NodeId":                id,
		"NodeName":              name,
		"InstanceType":          "ecs.g7.xlarge",
		"NodeState":             "Running",
		"NodeGroupId":           nodeGroupID,
		"NodeGroupType":         "CORE",
		"ZoneId":                "cn-hangzhou-k",
		"PublicIp":              "",
		"PrivateIp":             "172.16.0.1",
		"AutoRenew":             false,
		"AutoRenewDurationUnit": "Month",
		"AutoRenewDuration":     1,
		"CreateTime":            "2026-12-14T00:00:00Z",
		"ExpireTime":            "2026-12-15T00:00:00Z",
	}
}

func emrV2ClusterInstancesMockNodeGroup(id, name, state string) map[string]interface{} {
	return map[string]interface{}{
		"NodeGroupId":    id,
		"NodeGroupName":  name,
		"NodeGroupState": state,
	}
}

func emrV2ClusterInstancesListNodesGroupIds(r *http.Request) []string {
	var groupIds []string
	for i := 1; ; i++ {
		value := r.Form.Get(fmt.Sprintf("NodeGroupIds.%d", i))
		if value == "" {
			return groupIds
		}
		groupIds = append(groupIds, value)
	}
}

func TestUnitEmrV2ClusterInstancesNodeGroupNamesPagination(t *testing.T) {
	var nodeGroupTokens []string
	var nodeGroupMaxResults []string
	listNodesRequests := 0
	var listNodesGroupIds []string
	client := emrV2ClusterInstancesMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ListNodeGroups":
			if got := r.Form.Get("ClusterId"); got != "c-123" {
				t.Errorf("ListNodeGroups ClusterId = %q, want c-123", got)
			}
			if got := r.Form.Get("NodeGroupStates.1"); got != "RUNNING" {
				t.Errorf("ListNodeGroups NodeGroupStates.1 = %q, want RUNNING", got)
			}
			token := r.Form.Get("NextToken")
			nodeGroupTokens = append(nodeGroupTokens, token)
			nodeGroupMaxResults = append(nodeGroupMaxResults, r.Form.Get("MaxResults"))
			switch token {
			case "":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"RequestId": "stub-node-groups-page-1",
					"NextToken": "ng-token-2",
					"NodeGroups": []interface{}{
						emrV2ClusterInstancesMockNodeGroup("ng-master", "emr-master", "RUNNING"),
						emrV2ClusterInstancesMockNodeGroup("ng-stopped-core", "emr-core", "TERMINATED"),
					},
				})
			case "ng-token-2":
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"RequestId": "stub-node-groups-page-2",
					"NodeGroups": []interface{}{
						emrV2ClusterInstancesMockNodeGroup("ng-core", "emr-core", "RUNNING"),
						emrV2ClusterInstancesMockNodeGroup("ng-core-2", "emr-core", "RUNNING"),
					},
				})
			default:
				t.Errorf("unexpected ListNodeGroups NextToken %q", token)
				w.WriteHeader(http.StatusBadRequest)
			}
		case "ListNodes":
			listNodesRequests++
			listNodesGroupIds = emrV2ClusterInstancesListNodesGroupIds(r)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId":  "stub-list-nodes",
				"TotalCount": 1,
				"Nodes": []interface{}{
					emrV2ClusterInstancesMockNode("node-core-1", "core-1", "ng-core"),
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	ds := emr.DataSourceEmrV2ClusterInstances()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"cluster_id":       "c-123",
		"node_group_names": []interface{}{"emr-core"},
	})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if len(nodeGroupTokens) != 2 || nodeGroupTokens[0] != "" || nodeGroupTokens[1] != "ng-token-2" {
		t.Fatalf("ListNodeGroups NextTokens = %v, want [\"\" ng-token-2]", nodeGroupTokens)
	}
	for i, got := range nodeGroupMaxResults {
		if got != "100" {
			t.Errorf("ListNodeGroups request %d MaxResults = %q, want 100", i, got)
		}
	}
	if listNodesRequests != 1 {
		t.Fatalf("ListNodes requests = %d, want 1", listNodesRequests)
	}
	if len(listNodesGroupIds) != 2 || listNodesGroupIds[0] != "ng-core" || listNodesGroupIds[1] != "ng-core-2" {
		t.Errorf("ListNodes NodeGroupIds = %v, want [ng-core ng-core-2]", listNodesGroupIds)
	}
	ids := d.Get("ids").([]interface{})
	if len(ids) != 1 || ids[0] != "node-core-1" {
		t.Errorf("ids = %v, want [node-core-1]", ids)
	}
	instances := d.Get("instances").([]interface{})
	if len(instances) != 1 {
		t.Fatalf("instances count = %d, want 1", len(instances))
	}
	instance := instances[0].(map[string]interface{})
	if got := instance["node_group_id"]; got != "ng-core" {
		t.Errorf("instances[0].node_group_id = %v, want ng-core", got)
	}
	if got := d.Get("total_count").(int); got != 1 {
		t.Errorf("total_count = %d, want 1", got)
	}
}

func TestUnitEmrV2ClusterInstancesNodeGroupNamesNoMatch(t *testing.T) {
	listNodesRequests := 0
	client := emrV2ClusterInstancesMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ListNodeGroups":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "stub-node-groups",
				"NodeGroups": []interface{}{
					emrV2ClusterInstancesMockNodeGroup("ng-master", "emr-master", "RUNNING"),
				},
			})
		case "ListNodes":
			listNodesRequests++
			t.Errorf("ListNodes must not be called when node_group_names matched nothing and no node_group_ids were given")
			w.WriteHeader(http.StatusBadRequest)
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	ds := emr.DataSourceEmrV2ClusterInstances()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"cluster_id":       "c-123",
		"node_group_names": []interface{}{"emr-core"},
	})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if listNodesRequests != 0 {
		t.Errorf("ListNodes requests = %d, want 0", listNodesRequests)
	}
	if ids := d.Get("ids").([]interface{}); len(ids) != 0 {
		t.Errorf("ids = %v, want empty", ids)
	}
	if names := d.Get("names").([]interface{}); len(names) != 0 {
		t.Errorf("names = %v, want empty", names)
	}
	if instances := d.Get("instances").([]interface{}); len(instances) != 0 {
		t.Errorf("instances = %v, want empty", instances)
	}
	if got := d.Get("total_count").(int); got != 0 {
		t.Errorf("total_count = %d, want 0", got)
	}
	if d.Id() != "c-123" {
		t.Errorf("id = %q, want cluster_id fallback c-123", d.Id())
	}
}

func TestUnitEmrV2ClusterInstancesNodeGroupNamesNoMatchKeepsExplicitIds(t *testing.T) {
	var listNodesGroupIds []string
	client := emrV2ClusterInstancesMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ListNodeGroups":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "stub-node-groups",
				"NodeGroups": []interface{}{
					emrV2ClusterInstancesMockNodeGroup("ng-master", "emr-master", "RUNNING"),
				},
			})
		case "ListNodes":
			listNodesGroupIds = emrV2ClusterInstancesListNodesGroupIds(r)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId":  "stub-list-nodes",
				"TotalCount": 1,
				"Nodes": []interface{}{
					emrV2ClusterInstancesMockNode("node-explicit-1", "explicit-1", "ng-explicit"),
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	ds := emr.DataSourceEmrV2ClusterInstances()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"cluster_id":       "c-123",
		"node_group_ids":   []interface{}{"ng-explicit"},
		"node_group_names": []interface{}{"emr-core"},
	})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if len(listNodesGroupIds) != 1 || listNodesGroupIds[0] != "ng-explicit" {
		t.Errorf("ListNodes NodeGroupIds = %v, want [ng-explicit]", listNodesGroupIds)
	}
	ids := d.Get("ids").([]interface{})
	if len(ids) != 1 || ids[0] != "node-explicit-1" {
		t.Errorf("ids = %v, want [node-explicit-1]", ids)
	}
}

func TestUnitEmrV2ClusterInstancesNodeGroupNamesMatchOverridesExplicitIds(t *testing.T) {
	var listNodesGroupIds []string
	client := emrV2ClusterInstancesMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ListNodeGroups":
			if token := r.Form.Get("NextToken"); token == "" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"RequestId": "stub-node-groups-page-1",
					"NextToken": "ng-token-2",
					"NodeGroups": []interface{}{
						emrV2ClusterInstancesMockNodeGroup("ng-master", "emr-master", "RUNNING"),
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "stub-node-groups-page-2",
				"NodeGroups": []interface{}{
					emrV2ClusterInstancesMockNodeGroup("ng-core", "emr-core", "RUNNING"),
				},
			})
		case "ListNodes":
			listNodesGroupIds = emrV2ClusterInstancesListNodesGroupIds(r)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId":  "stub-list-nodes",
				"TotalCount": 1,
				"Nodes": []interface{}{
					emrV2ClusterInstancesMockNode("node-core-1", "core-1", "ng-core"),
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	ds := emr.DataSourceEmrV2ClusterInstances()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"cluster_id":       "c-123",
		"node_group_ids":   []interface{}{"ng-explicit"},
		"node_group_names": []interface{}{"emr-core"},
	})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if len(listNodesGroupIds) != 1 || listNodesGroupIds[0] != "ng-core" {
		t.Errorf("ListNodes NodeGroupIds = %v, want [ng-core]", listNodesGroupIds)
	}
	instances := d.Get("instances").([]interface{})
	if len(instances) != 1 {
		t.Fatalf("instances count = %d, want 1", len(instances))
	}
	instance := instances[0].(map[string]interface{})
	if got := instance["instance_id"]; got != "node-core-1" {
		t.Errorf("instances[0].instance_id = %v, want node-core-1", got)
	}
}

func TestUnitEmrV2ClusterInstancesNodeGroupNamesInvalidClusterFirstPage(t *testing.T) {
	listNodesRequests := 0
	client := emrV2ClusterInstancesMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ListNodeGroups":
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":      "InvalidParameter",
				"Message":   "The specified parameter ClusterId is not valid.",
				"RequestId": "stub-invalid-node-groups",
			})
		case "ListNodes":
			listNodesRequests++
			t.Errorf("ListNodes must not be called after an invalid ClusterId on the first ListNodeGroups page")
			w.WriteHeader(http.StatusBadRequest)
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	ds := emr.DataSourceEmrV2ClusterInstances()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"cluster_id":       "c-not-found",
		"node_group_names": []interface{}{"emr-core"},
	})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if listNodesRequests != 0 {
		t.Errorf("ListNodes requests = %d, want 0", listNodesRequests)
	}
	if instances := d.Get("instances").([]interface{}); len(instances) != 0 {
		t.Errorf("instances = %v, want empty", instances)
	}
	if got := d.Get("total_count").(int); got != 0 {
		t.Errorf("total_count = %d, want 0", got)
	}
	if d.Id() != "c-not-found" {
		t.Errorf("id = %q, want cluster_id fallback c-not-found", d.Id())
	}
}

func TestUnitEmrV2ClusterInstancesNodeGroupNamesInvalidClusterLaterPage(t *testing.T) {
	nodeGroupRequests := 0
	listNodesRequests := 0
	client := emrV2ClusterInstancesMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ListNodeGroups":
			nodeGroupRequests++
			if r.Form.Get("NextToken") == "" {
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"RequestId": "stub-node-groups-page-1",
					"NextToken": "ng-token-2",
					"NodeGroups": []interface{}{
						emrV2ClusterInstancesMockNodeGroup("ng-master", "emr-master", "RUNNING"),
					},
				})
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Code":      "InvalidParameter",
				"Message":   "The specified parameter ClusterId is not valid.",
				"RequestId": "stub-invalid-node-groups-later-page",
			})
		case "ListNodes":
			listNodesRequests++
			t.Errorf("ListNodes must not be called after a later ListNodeGroups page failed")
			w.WriteHeader(http.StatusBadRequest)
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	ds := emr.DataSourceEmrV2ClusterInstances()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"cluster_id":       "c-123",
		"node_group_names": []interface{}{"emr-core"},
	})
	if err := ds.Read(d, client); err == nil {
		t.Fatal("Read succeeded although a later ListNodeGroups page reported an invalid ClusterId")
	}
	if nodeGroupRequests != 2 {
		t.Errorf("ListNodeGroups requests = %d, want 2", nodeGroupRequests)
	}
	if listNodesRequests != 0 {
		t.Errorf("ListNodes requests = %d, want 0", listNodesRequests)
	}
}

func TestUnitEmrV2ClusterInstancesNodeGroupNamesRepeatedToken(t *testing.T) {
	nodeGroupRequests := 0
	client := emrV2ClusterInstancesMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if got := r.Form.Get("Action"); got != "ListNodeGroups" {
			t.Errorf("Action = %q, want ListNodeGroups only", got)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		nodeGroupRequests++
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"RequestId": fmt.Sprintf("stub-node-groups-stuck-%d", nodeGroupRequests),
			"NextToken": "stuck-token",
			"NodeGroups": []interface{}{
				emrV2ClusterInstancesMockNodeGroup("ng-master", "emr-master", "RUNNING"),
			},
		})
	})

	ds := emr.DataSourceEmrV2ClusterInstances()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"cluster_id":       "c-123",
		"node_group_names": []interface{}{"emr-core"},
	})
	if err := ds.Read(d, client); err == nil {
		t.Fatal("Read succeeded although ListNodeGroups repeated the same NextToken")
	}
	if nodeGroupRequests != 2 {
		t.Errorf("ListNodeGroups requests = %d, want 2", nodeGroupRequests)
	}
}

func TestUnitEmrV2ClusterInstancesNodeGroupNamesWithFilters(t *testing.T) {
	client := emrV2ClusterInstancesMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Form.Get("Action") {
		case "ListNodeGroups":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId": "stub-node-groups",
				"NodeGroups": []interface{}{
					emrV2ClusterInstancesMockNodeGroup("ng-core", "emr-core", "RUNNING"),
				},
			})
		case "ListNodes":
			if got := r.Form.Get("MaxResults"); got != "20" {
				t.Errorf("MaxResults = %q, want 20", got)
			}
			if got := r.Form.Get("NodeIds.1"); got != "node-1" {
				t.Errorf("NodeIds.1 = %q, want node-1", got)
			}
			if got := r.Form.Get("NodeStates.1"); got != "Running" {
				t.Errorf("NodeStates.1 = %q, want Running", got)
			}
			if got := r.Form.Get("Tags.1.Key"); got != "env" {
				t.Errorf("Tags.1.Key = %q, want env", got)
			}
			if got := r.Form.Get("Tags.1.Value"); got != "test" {
				t.Errorf("Tags.1.Value = %q, want test", got)
			}
			if groupIds := emrV2ClusterInstancesListNodesGroupIds(r); len(groupIds) != 1 || groupIds[0] != "ng-core" {
				t.Errorf("NodeGroupIds = %v, want [ng-core]", groupIds)
			}
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"RequestId":  "stub-list-nodes",
				"TotalCount": 1,
				"Nodes": []interface{}{
					emrV2ClusterInstancesMockNode("node-1", "name-1", "ng-core"),
				},
			})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	ds := emr.DataSourceEmrV2ClusterInstances()
	d := schema.TestResourceDataRaw(t, ds.Schema, map[string]interface{}{
		"cluster_id":       "c-123",
		"max_results":      20,
		"ids":              []interface{}{"node-1"},
		"instance_states":  []interface{}{"Running"},
		"tags":             map[string]interface{}{"env": "test"},
		"node_group_names": []interface{}{"emr-core"},
	})
	if err := ds.Read(d, client); err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	instances := d.Get("instances").([]interface{})
	if len(instances) != 1 {
		t.Fatalf("instances count = %d, want 1", len(instances))
	}
	instance := instances[0].(map[string]interface{})
	if got := instance["instance_id"]; got != "node-1" {
		t.Errorf("instances[0].instance_id = %v, want node-1", got)
	}
	if got := instance["node_group_type"]; got != "CORE" {
		t.Errorf("instances[0].node_group_type = %v, want CORE", got)
	}
}
