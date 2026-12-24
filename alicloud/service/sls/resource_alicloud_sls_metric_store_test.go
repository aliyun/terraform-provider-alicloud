package sls_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

func TestUnitAliCloudSlsMetricStoreDoesNotExposeMeteringMode(t *testing.T) {
	require.NotContains(t, slsSDKResource(t, "alicloud_sls_metric_store").Schema, "metering_mode")
}

func TestUnitAliCloudSlsMetricStoreCreateWaitsForProcessor(t *testing.T) {
	const processor = "delayed-processor"
	var mu sync.Mutex
	creates, binds, processorReads := 0, 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "POST /metricstores":
			creates++
			fmt.Fprint(w, `{}`)
		case "POST /metricstores/test-store/processor":
			binds++
			var binding struct {
				ProcessorName string `json:"processorName"`
			}
			if err := json.NewDecoder(req.Body).Decode(&binding); err != nil || binding.ProcessorName != processor {
				t.Errorf("unexpected binding: %+v, %v", binding, err)
				http.Error(w, "invalid processor", http.StatusBadRequest)
				return
			}
			fmt.Fprint(w, `{}`)
		case "GET /logstores/test-store":
			fmt.Fprint(w, `{"logstoreName":"test-store","ttl":30,"shardCount":2}`)
		case "GET /metricstores/test-store":
			if binds == 0 {
				t.Error("processor read before binding")
			}
			processorReads++
			if processorReads == 1 {
				fmt.Fprint(w, `{}`)
			} else {
				fmt.Fprintf(w, `{"processorId":%q}`, processor)
			}
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := newSLSMockClient(t, server.URL)
	r := slsSDKResource(t, "alicloud_sls_metric_store")
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"project_name": "test-project", "metric_store_name": "test-store", "ttl": 30, "shard_count": 2,
		"ingest_processor": []interface{}{map[string]interface{}{"processor_id": processor}},
	})
	require.NoError(t, r.Create(d, client))
	require.Equal(t, "test-project:test-store", d.Id())
	require.Equal(t, processor, d.Get("ingest_processor.0.processor_id"))
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 1, creates)
	require.Equal(t, 1, binds)
	require.GreaterOrEqual(t, processorReads, 2)
}

func TestUnitAliCloudSlsMetricStoreIgnoresProcessorDuringTTLUpdate(t *testing.T) {
	r := slsSDKResource(t, "alicloud_sls_metric_store")
	var mu sync.Mutex
	ttl, processor := 30, "attached-processor"
	var processorWrites int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /logstores/test-store", "GET /metricstores/test-store":
			fmt.Fprintf(w, `{"logstoreName":"test-store","ttl":%d,"shardCount":2,"processorId":%q}`, ttl, processor)
		case "PUT /metricstores/test-store":
			var body struct {
				TTL int `json:"ttl"`
			}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			ttl = body.TTL
			fmt.Fprint(w, `{}`)
		case "POST /metricstores/test-store/processor":
			processorWrites++
			processor = ""
			fmt.Fprint(w, `{}`)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := newSLSMockClient(t, server.URL)
	state := r.Data(nil)
	state.SetId("test-project:test-store")
	attrs := map[string]interface{}{
		"project_name": "test-project", "metric_store_name": "test-store", "shard_count": 2,
		"ttl": 30, "ingest_processor": []interface{}{map[string]interface{}{"processor_id": "attached-processor"}},
	}
	for key, val := range attrs {
		require.NoError(t, state.Set(key, val))
	}
	attrs["ttl"] = 31
	ctx := context.Background()
	diff, err := r.Diff(ctx, state.State(), sdkterraform.NewResourceConfigRaw(attrs), client)
	require.NoError(t, err)
	require.NotNil(t, diff)
	require.False(t, diff.RequiresNew())
	processorValue := func(id string) cty.Value {
		return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"processor_id": cty.StringVal(id)})})
	}
	diff.RawState = cty.ObjectVal(map[string]cty.Value{"ingest_processor": processorValue("attached-processor"), "ttl": cty.NumberIntVal(30)})
	diff.RawPlan = cty.ObjectVal(map[string]cty.Value{"ingest_processor": processorValue("attached-processor"), "ttl": cty.NumberIntVal(31)})
	diff.RawConfig = cty.ObjectVal(map[string]cty.Value{"ingest_processor": processorValue(""), "ttl": cty.NumberIntVal(31)})
	updated, diags := r.Apply(ctx, state.State(), diff, client)
	require.False(t, diags.HasError(), "%v", diags)
	require.Equal(t, state.Id(), updated.ID)
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, 31, ttl)
	require.Equal(t, "attached-processor", processor)
	require.Zero(t, processorWrites)
}

// Test Sls MetricStore.
func TestAccAliCloudSlsMetricStore_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_sls_metric_store.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudSlsMetricStoreMap)
	serviceFunc := func() interface{} {
		return sls.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeSlsLogStore")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sslsms%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudSlsMetricStoreBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.SlsTestRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project_name":          "${alicloud_log_project.default.project_name}",
					"metric_store_name":     name,
					"ttl":                   "30",
					"shard_count":           "2",
					"auto_split":            "true",
					"max_split_shard_count": "64",
					"append_meta":           "false",
					"hot_ttl":               "7",
					"mode":                  "standard",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project_name":          acctest.CHECKSET,
						"metric_store_name":     name,
						"ttl":                   "30",
						"shard_count":           "2",
						"auto_split":            "true",
						"max_split_shard_count": "64",
						"append_meta":           "false",
						"hot_ttl":               "7",
						"mode":                  "standard",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ttl":                   "180",
					"max_split_shard_count": "128",
					"append_meta":           "true",
					"hot_ttl":               "14",
					"infrequent_access_ttl": "90",
					"encrypt_conf": []map[string]interface{}{
						{
							"enable":       "true",
							"encrypt_type": "default",
							"user_cmk_info": []map[string]string{
								{
									"cmk_key_id": "${alicloud_kms_key.key.id}",
									"arn":        "acs:ram::${data.alicloud_account.default.id}:role/aliyunlogdefaultrole",
									"region_id":  "${data.alicloud_regions.default.regions.0.id}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ttl":                   "180",
						"max_split_shard_count": "128",
						"append_meta":           "true",
						"hot_ttl":               "14",
						"infrequent_access_ttl": "90",
						"encrypt_conf.#":        "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_split": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_split":            "false",
						"max_split_shard_count": acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"encrypt_conf",
				},
			},
		},
	})
}

func TestAccAliCloudSlsMetricStore_ingestProcessor(t *testing.T) {
	const resourceID = "alicloud_sls_metric_store.default"
	config, base, create, check, remove := storeProcessorAccConfig(t, resourceID, "metricstores", "GetMetricStore")
	update := storeShardingPolicyAccUpdate(resourceID)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { storeShardingPolicyAccPreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{Config: base, Check: create},
			{
				Config: config(map[string]interface{}{
					"project_name":      "${alicloud_log_project.default.project_name}",
					"metric_store_name": processorAccStore,
					"ttl":               30,
					"shard_count":       2,
					"ingest_processor": []map[string]interface{}{
						{
							"processor_id": processorAccFirst,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ingest_processor.0.processor_id", processorAccFirst), check(processorAccFirst)),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"ttl": 31,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ttl", "31"), check(processorAccFirst)),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"ingest_processor": []map[string]interface{}{
						{
							"processor_id": processorAccSecond,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ingest_processor.0.processor_id", processorAccSecond), check(processorAccSecond)),
			},
			{
				Config: config(map[string]interface{}{
					"ingest_processor": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ingest_processor.#", "0"), check(processorAccSecond)),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"ingest_processor": []map[string]interface{}{
						{
							"processor_id": "",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ingest_processor.#", "1"), check(""), remove),
			},
		},
	})
}

func TestAccAliCloudSlsMetricStore_shardingPolicy(t *testing.T) {
	resourceID := "alicloud_sls_metric_store.default"
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	config := acctest.ResourceTestAccConfig(resourceID, name, func(name string) string {
		return logStoreGovernanceProjectConfig(name, "Terraform SLS sharding policy acceptance test")
	})
	checkCloud := checkStoreShardingPolicyEnabled(resourceID, name, "GetMetricStore", "/metricstores/")
	update := storeShardingPolicyAccUpdate(resourceID)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { storeShardingPolicyAccPreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(map[string]interface{}{
					"project_name":      "${alicloud_log_project.default.project_name}",
					"metric_store_name": shardingPolicyAccStoreName,
					"ttl":               30,
					"shard_count":       8,
					"sharding_policy": []map[string]interface{}{
						{
							"enabled":           true,
							"shard_group_keys":  []string{"tenant", "zone"},
							"shard_group_count": 2,
							"shard_hash_keys":   []string{"instance", "host"},
							"max_hash_count":    1,
						},
					},
				}),
				Check: checkStoreShardingPolicy(resourceID, "tenant", "zone", "2", []string{"instance", "host"}, "1"),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"ttl": 31,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "ttl", "31"), checkStoreShardingPolicy(resourceID, "tenant", "zone", "2", []string{"instance", "host"}, "1")),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"sharding_policy": []map[string]interface{}{
						{
							"enabled":           true,
							"shard_group_keys":  []string{"zone", "tenant"},
							"shard_group_count": 2,
							"shard_hash_keys":   []string{"instance", "host"},
							"max_hash_count":    1,
						},
					},
				}),
				Check: checkStoreShardingPolicy(resourceID, "zone", "tenant", "2", []string{"instance", "host"}, "1"),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"sharding_policy": []map[string]interface{}{
						{
							"enabled":           true,
							"shard_group_keys":  []string{"zone", "tenant"},
							"shard_group_count": 2,
							"shard_hash_keys":   []string{"host", "instance"},
							"max_hash_count":    1,
						},
					},
				}),
				Check: checkStoreShardingPolicy(resourceID, "zone", "tenant", "2", []string{"host", "instance"}, "1"),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"sharding_policy": []map[string]interface{}{
						{
							"enabled":           true,
							"shard_group_keys":  []string{"zone", "tenant"},
							"shard_group_count": 4,
							"shard_hash_keys":   []string{"series"},
							"max_hash_count":    2,
						},
					},
				}),
				Check: checkStoreShardingPolicy(resourceID, "zone", "tenant", "4", []string{"series"}, "2"),
			},
			{
				Config: config(map[string]interface{}{
					"sharding_policy": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "sharding_policy.#", "0"), checkCloud(true)),
			},
			{
				ConfigPlanChecks: update,
				Config: config(map[string]interface{}{
					"sharding_policy": []map[string]interface{}{
						{
							"enabled": false,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.enabled", "false"), checkCloud(false)),
			},
		},
	})
}

const shardingPolicyAccStoreName = "sharding-policy-test"

func checkStoreShardingPolicyEnabled(resourceID, name, getAction, getPath string) func(bool) resource.TestCheckFunc {
	return func(enabled bool) resource.TestCheckFunc {
		return func(state *terraform.State) error {
			entry := state.RootModule().Resources[resourceID]
			if entry == nil || entry.Primary == nil || entry.Primary.ID != name+":"+shardingPolicyAccStoreName {
				return fmt.Errorf("unexpected identity for %s", resourceID)
			}
			client := acctest.Provider.Meta().(*client.AliyunClient)
			params := helper.RoaParam("GET", "2020-12-30", getAction, getPath+shardingPolicyAccStoreName)
			host := map[string]*string{"project": helper.StringPointer(name)}
			response, err := client.Do("Sls", params, nil, nil, nil, host, false)
			if err != nil {
				return err
			}
			actual, _ := response["shardingPolicy"].(map[string]interface{})
			if active := len(actual) > 0 && actual["enabled"] != false; active != enabled {
				return fmt.Errorf("%s returned shardingPolicy=%v, expected enabled=%t", getAction, actual, enabled)
			}
			return nil
		}
	}
}

func storeShardingPolicyAccPreCheck(t *testing.T) {
	t.Helper()
	acctest.PreCheckWithRegions(t, true, []config.Region{config.Hangzhou})
	acctest.PreCheck(t)
}

func storeShardingPolicyAccUpdate(resourceID string) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceID, plancheck.ResourceActionUpdate)},
	}
}

func checkStoreShardingPolicy(resourceID, first, second, groupCount string, hashKeys []string, maxHashCount string) resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.enabled", "true"),
		resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.shard_group_keys.#", "2"),
		resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.shard_group_keys.0", first),
		resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.shard_group_keys.1", second),
		resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.shard_group_count", groupCount),
		resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.shard_hash_keys.#", fmt.Sprint(len(hashKeys))),
		resource.TestCheckResourceAttr(resourceID, "sharding_policy.0.max_hash_count", maxHashCount),
	}
	for i, key := range hashKeys {
		checks = append(checks, resource.TestCheckResourceAttr(resourceID, fmt.Sprintf("sharding_policy.0.shard_hash_keys.%d", i), key))
	}
	return resource.ComposeTestCheckFunc(checks...)
}

var AlicloudSlsMetricStoreMap = map[string]string{
	"project_name":          acctest.CHECKSET,
	"metric_store_name":     acctest.CHECKSET,
	"ttl":                   acctest.CHECKSET,
	"shard_count":           acctest.CHECKSET,
	"auto_split":            acctest.CHECKSET,
	"max_split_shard_count": acctest.CHECKSET,
	"append_meta":           acctest.CHECKSET,
	"hot_ttl":               acctest.CHECKSET,
	"mode":                  acctest.CHECKSET,
	"create_time":           acctest.CHECKSET,
	"last_modify_time":      acctest.CHECKSET,
}

func AlicloudSlsMetricStoreBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_account" "default" {}

data "alicloud_regions" "default" {
  current = true
}

resource "alicloud_log_project" "default" {
  project_name = var.name
  description  = "terraform test project for metric store"
}

resource "alicloud_kms_key" "key" {
  description            = "${var.name}-kms"
  pending_window_in_days = "7"
  status                 = "Enabled"
}
`, name)
}
