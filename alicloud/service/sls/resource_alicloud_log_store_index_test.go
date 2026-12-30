package sls_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	slssvc "github.com/aliyun/terraform-provider-alicloud/alicloud/service/sls"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

func TestUnitAliCloudIndexTTLRead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /logstores/with-ttl/index":
			fmt.Fprint(w, `{"line":{"token":[","]},"ttl":30}`)
		case "GET /logstores/without-ttl/index":
			fmt.Fprint(w, `{"line":{"token":[","]}}`)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()
	client := newSLSMockClient(t, server.URL)
	for _, name := range []string{"alicloud_sls_index", "alicloud_log_store_index"} {
		t.Run(name, func(t *testing.T) {
			r := slsSDKResource(t, name)
			ttl := r.Schema["ttl"]
			require.NotNil(t, ttl)
			require.True(t, ttl.Computed)
			require.False(t, ttl.Optional || ttl.Required)
			d := r.Data(nil)
			d.SetId("test-project:with-ttl")
			require.NoError(t, r.Read(d, client))
			require.Equal(t, "test-project:with-ttl", d.Id())
			require.Equal(t, "30", d.State().Attributes["ttl"])
			d = r.Data(d.State())
			d.SetId("test-project:without-ttl")
			require.NoError(t, r.Read(d, client))
			require.Equal(t, "test-project:without-ttl", d.Id())
			require.Zero(t, d.Get("ttl"))
		})
	}
}

func TestAccAliCloudSlsProject_indexGovernance(t *testing.T) {
	const modernIndex = "alicloud_sls_index.governance"
	const legacyIndex = "alicloud_log_store_index.governance"
	name := tfacctest.RandomWithPrefix("tf-testacc-sls-governance")
	t.Logf("SLS governance test project: %s", name)
	indexConfig := fmt.Sprintf(`
resource "alicloud_log_project" "governance" {
  project_name = %q
  description  = "Terraform SLS Index TTL acceptance test"
}
`, name) + `
resource "alicloud_log_store" "modern" {
  project          = alicloud_log_project.governance.project_name
  name             = "modern"
  retention_period = 30
  shard_count      = 1
}

resource "alicloud_log_store" "legacy" {
  project          = alicloud_log_project.governance.project_name
  name             = "legacy"
  retention_period = 30
  shard_count      = 1
}

resource "alicloud_sls_index" "governance" {
  project_name  = alicloud_log_project.governance.project_name
  logstore_name = alicloud_log_store.modern.name
  line {
    chn            = false
    case_sensitive = false
    token          = [","]
  }
}

resource "alicloud_log_store_index" "governance" {
  project  = alicloud_log_project.governance.project_name
  logstore = alicloud_log_store.legacy.name
  full_text {
    case_sensitive  = false
    include_chinese = false
    token           = ","
  }
}
`
	checkTTL := func(state *terraform.State) error {
		resources := state.RootModule().Resources
		for _, address := range []string{modernIndex, legacyIndex} {
			if resources[address] == nil || resources[address].Primary == nil {
				return fmt.Errorf("%s is missing from state", address)
			}
		}
		service := slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		modern := resources[modernIndex].Primary
		legacy := resources[legacyIndex].Primary
		response, err := service.DescribeSlsIndex(modern.ID)
		if err != nil {
			return err
		}
		sdkIndex, err := service.DescribeLogStoreIndex(legacy.ID)
		if err != nil {
			return err
		}
		for _, check := range []struct {
			name, actual string
			apiValue     interface{}
		}{
			{modernIndex, modern.Attributes["ttl"], response["ttl"]},
			{legacyIndex, legacy.Attributes["ttl"], sdkIndex.Ttl},
		} {
			expected := fmt.Sprint(check.apiValue)
			if check.apiValue == nil || expected == "0" {
				t.Logf("%s: API did not provide a nonzero TTL", check.name)
				if check.actual == "" || check.actual == "0" {
					continue
				}
			} else if check.actual == expected {
				t.Logf("%s: TTL read back as %s days", check.name, expected)
				continue
			}
			return fmt.Errorf("%s: terraform TTL %q does not match API TTL %s", check.name, check.actual, expected)
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acctest.PreCheck(t) },
		ProviderFactories: acctest.SDKProviderFactories,
		Steps: []resource.TestStep{
			{Config: indexConfig, Check: checkTTL},
			{ResourceName: modernIndex, ImportState: true, ImportStateVerify: true},
			{ResourceName: legacyIndex, ImportState: true, ImportStateVerify: true},
		},
	})
}

func TestAccAliCloudLogStoreIndex_basic(t *testing.T) {
	var v *sls.Index
	resourceId := "alicloud_log_store_index.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreIndexMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogstoreindex-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreIndexConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project":               "${alicloud_log_project.default.name}",
					"logstore":              "${alicloud_log_store.default.name}",
					"log_reduce":            true,
					"log_reduce_black_list": []interface{}{"test"},
					"log_reduce_white_list": []interface{}{"name"},
					"max_text_len":          2048,
					"full_text": []map[string]interface{}{
						{
							"case_sensitive":  true,
							"token":           ` #$^*\r\n\t`,
							"include_chinese": true,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"project":                 name,
						"logstore":                name,
						"log_reduce":              "true",
						"log_reduce_black_list.#": "1",
						"log_reduce_black_list.0": "test",
						"log_reduce_white_list.#": "1",
						"log_reduce_white_list.0": "name",
						"max_text_len":            "2048",
						"full_text.#":             "1",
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
					"log_reduce":            false,
					"log_reduce_black_list": []interface{}{},
					"log_reduce_white_list": []interface{}{},
					"max_text_len":          1024,
					"full_text":             acctest.REMOVEKEY,
					"field_search": []map[string]interface{}{
						{
							"name":             "${var.name}",
							"enable_analytics": true,
							"token":            ` #$^*\r\n\t`,
							"type":             "text",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_reduce":              "false",
						"log_reduce_black_list.#": "0",
						"log_reduce_black_list.0": acctest.REMOVEKEY,
						"log_reduce_white_list.#": "0",
						"log_reduce_white_list.0": acctest.REMOVEKEY,
						"max_text_len":            "1024",
						"full_text.#":             acctest.REMOVEKEY,
						"field_search.#":          "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_reduce":            acctest.REMOVEKEY,
					"log_reduce_black_list": acctest.REMOVEKEY,
					"log_reduce_white_list": acctest.REMOVEKEY,
					"max_text_len":          acctest.REMOVEKEY,
					"full_text": []map[string]interface{}{
						{
							"case_sensitive":  "true",
							"token":           `,`,
							"include_chinese": "false",
						},
					},
					"field_search": []map[string]interface{}{
						{
							"name":             "${var.name}-1",
							"enable_analytics": "true",
							"token":            ` #$^*\r\n\t`,
							"type":             "json",
							"json_keys": []map[string]interface{}{
								{"name": "key2222", "alias": "alisa22222", "doc_value": true, "type": "long"},
								{"name": "key1111", "alias": "alisa1111", "doc_value": false, "type": "text"},
							},
						},
						{
							"name":            "${var.name}-2",
							"token":           ` #$^*\r\n\t`,
							"type":            "json",
							"case_sensitive":  true,
							"include_chinese": true,
							"alias":           "json_alias",
							"json_keys": []map[string]interface{}{
								{"name": "key3333", "alias": "alisa3333"},
								{"name": "key4444", "alias": "alisa4444"},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_reduce":              acctest.REMOVEKEY,
						"log_reduce_black_list.#": acctest.REMOVEKEY,
						"log_reduce_white_list.#": acctest.REMOVEKEY,
						"max_text_len":            acctest.REMOVEKEY,
						"full_text.#":             "1",
						"field_search.#":          "2",
					}),
				),
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAliCloudLogStoreIndex_logReduceListsReorder covers TypeListOrderCoverage
// for the top-level TypeList paths log_reduce_black_list and log_reduce_white_list.
// step0 applies the base config with both lists set to >=2 distinct members in
// order A (plus the Required attrs). Each following step is a delta that reorders
// exactly one list (a genuine permutation of order A); the builder inherits every
// other attribute unchanged, so each consecutive pair changes only one list and
// the post-apply plan converges on the reordered members.
func TestAccAliCloudLogStoreIndex_logReduceListsReorder(t *testing.T) {
	var v *sls.Index
	resourceId := "alicloud_log_store_index.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreIndexMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogstoreindex-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreIndexConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project":               "${alicloud_log_project.default.name}",
					"logstore":              "${alicloud_log_store.default.name}",
					"log_reduce":            true,
					"log_reduce_black_list": []interface{}{"b1", "b2", "b3"},
					"log_reduce_white_list": []interface{}{"w1", "w2", "w3"},
					"max_text_len":          2048,
					"full_text": []map[string]interface{}{
						{
							"case_sensitive":  true,
							"token":           ` #$^*\r\n\t`,
							"include_chinese": true,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_reduce":              "true",
						"log_reduce_black_list.#": "3",
						"log_reduce_white_list.#": "3",
						"max_text_len":            "2048",
						"full_text.#":             "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_reduce_black_list": []interface{}{"b3", "b2", "b1"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_reduce_black_list.#": "3",
						"log_reduce_white_list.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"log_reduce_white_list": []interface{}{"w3", "w2", "w1"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_reduce_black_list.#": "3",
						"log_reduce_white_list.#": "3",
					}),
				),
			},
		},
	})
}

// TestAccAliCloudLogStoreIndex_fieldSearchReorder covers the field_search
// token round-trip. The API may return the token characters in a permuted
// order, while persisting and echoing the configured token for every field
// type, long/double included. Read writes the remote value as-is and that
// read asymmetry is declared in the schema: element identity sorts the token
// characters (logStoreIndexElemHash), plus a token DiffSuppressFunc for pure
// reorderings that never suppresses an empty string (so element removals
// stay removals). step0 applies a mixed long/double/text field set including
// an element with no token, step1 reorders the blocks without value changes
// (no diff expected), step2 changes token character sets in place on a long
// and a text field: the updates must be detected by the element hash,
// applied through UpdateIndex, and the new token values must be present in
// state afterwards. step3 removes the element whose state token is empty:
// the deletion must be detected and applied, leaving no ghost element.
func TestAccAliCloudLogStoreIndex_fieldSearchReorder(t *testing.T) {
	var v *sls.Index
	resourceId := "alicloud_log_store_index.default"
	ra := acctest.ResourceAttrInit(resourceId, logStoreIndexMap)
	serviceFunc := func() interface{} {
		return slssvc.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacclogstoreindex-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceLogStoreIndexConfigDependence)

	fieldSearchOrderA := []map[string]interface{}{
		{
			"name":             "grpcCode",
			"enable_analytics": false,
			"type":             "long",
			"token":            `, '();=()[]{}?@&<>/:\n\t\r`,
		},
		{
			"name":  "memoryMB",
			"type":  "long",
			"token": `, '();=()[]{}?@&<>/:\n\t\r`,
		},
		{
			"name":  "latency",
			"type":  "double",
			"token": `, '();=()[]{}?@&<>/:\n\t\r`,
		},
		{
			"name":  "accountID",
			"type":  "text",
			"token": `, '();=()[]{}?@&<>/:\n\t\r`,
		},
		{
			"name":  "clusterName",
			"type":  "text",
			"token": `, '();=()[]{}?@&<>/:\n\t\r`,
		},
		{
			// The server echoes no token for this field, so its state
			// token stays empty: removing it in the last step must stay a
			// removal instead of being suppressed into a ghost element.
			"name": "noTokenLong",
			"type": "long",
		},
	}
	fieldSearchOrderB := []map[string]interface{}{
		fieldSearchOrderA[5],
		fieldSearchOrderA[4],
		fieldSearchOrderA[3],
		fieldSearchOrderA[2],
		fieldSearchOrderA[1],
		fieldSearchOrderA[0],
	}
	fieldSearchTokenChanged := []map[string]interface{}{
		{
			"name":             "grpcCode",
			"enable_analytics": false,
			"type":             "long",
			"token":            `,;=(){}?@&<>/`,
		},
		fieldSearchOrderA[1],
		fieldSearchOrderA[2],
		{
			"name":  "accountID",
			"type":  "text",
			"token": `,;=(){}?@&<>/`,
		},
		fieldSearchOrderA[4],
		fieldSearchOrderA[5],
	}
	fieldSearchElementRemoved := fieldSearchTokenChanged[:len(fieldSearchTokenChanged)-1]

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"project":      "${alicloud_log_project.default.name}",
					"logstore":     "${alicloud_log_store.default.name}",
					"field_search": fieldSearchOrderA,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"field_search.#": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"field_search": fieldSearchOrderB,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"field_search.#": "6",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"field_search": fieldSearchTokenChanged,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"field_search.#": "6",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "field_search.*", map[string]string{
						"name":  "grpcCode",
						"token": `,;=(){}?@&<>/`,
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceId, "field_search.*", map[string]string{
						"name":  "accountID",
						"token": `,;=(){}?@&<>/`,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"field_search": fieldSearchElementRemoved,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"field_search.#": "5",
					}),
				),
			},
		},
	})
}

func resourceLogStoreIndexConfigDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
resource "alicloud_log_project" "default" {
  name        = "${var.name}"
  description = "tf unit test"
}
resource "alicloud_log_store" "default" {
  project          = "${alicloud_log_project.default.name}"
  name             = "${var.name}"
  retention_period = "3000"
  shard_count      = 1
}
	`, name)
}

var logStoreIndexMap = map[string]string{
	"project":  acctest.CHECKSET,
	"logstore": acctest.CHECKSET,
}
