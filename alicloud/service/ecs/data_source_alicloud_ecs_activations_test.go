package ecs_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudECSActivationsDataSource(t *testing.T) {
	rand := tfacctest.RandInt()
	acctest.CheckoutSupportedRegions(t, true, config.EcsActivationsSupportRegions)
	idsConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudEcsActivationsDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_ecs_activation.default.id}"]`,
		}),
		fakeConfig: testAccCheckAlicloudEcsActivationsDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_ecs_activation.default.id}_fake"]`,
		}),
	}
	instanceNameConf := dataSourceTestAccConfig{
		existConfig: testAccCheckAlicloudEcsActivationsDataSourceName(rand, map[string]string{
			"ids":           `["${alicloud_ecs_activation.default.id}"]`,
			"instance_name": `"${alicloud_ecs_activation.default.instance_name}"`,
		}),
		fakeConfig: testAccCheckAlicloudEcsActivationsDataSourceName(rand, map[string]string{
			"ids":           `["${alicloud_ecs_activation.default.id}"]`,
			"instance_name": `"${alicloud_ecs_activation.default.instance_name}_fake"`,
		}),
	}
	var existAlicloudEcsActivationsDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                               "1",
			"total_count":                         "1",
			"activations.#":                       "1",
			"activations.0.description":           fmt.Sprintf("tf-testAccActivation-%d", rand),
			"activations.0.instance_count":        "10",
			"activations.0.instance_name":         fmt.Sprintf("tf-testAccActivation-%d", rand),
			"activations.0.ip_address_range":      "0.0.0.0/0",
			"activations.0.time_to_live_in_hours": "4",
			"activations.0.id":                    CHECKSET,
			"activations.0.activation_id":         CHECKSET,
			"activations.0.create_time":           CHECKSET,
			"activations.0.deregistered_count":    CHECKSET,
			"activations.0.disabled":              CHECKSET,
			"activations.0.registered_count":      CHECKSET,
		}
	}
	var fakeAlicloudEcsActivationsDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":         "0",
			"activations.#": "0",
			"total_count":   "0",
		}
	}
	var alicloudEcsActivationsCheckInfo = dataSourceAttr{
		resourceId:   "data.alicloud_ecs_activations.default",
		existMapFunc: existAlicloudEcsActivationsDataSourceNameMapFunc,
		fakeMapFunc:  fakeAlicloudEcsActivationsDataSourceNameMapFunc,
	}

	preCheck := func() {
		acctest.PreCheck(t)
	}
	alicloudEcsActivationsCheckInfo.dataSourceTestCheckWithPreCheck(t, rand, preCheck, idsConf, instanceNameConf)
}

func TestAccAliCloudECSActivationsDataSource_totalCount(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, config.EcsActivationsSupportRegions)
	rand := tfacctest.RandIntRange(10000, 59999)
	name := fmt.Sprintf("tf-testacc-act-total-%d", rand)
	ds := "data.alicloud_ecs_activations.default"

	var v map[string]interface{}
	rc := resourceCheckInitWithDescribeMethod("alicloud_ecs_activation.default", &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeEcsActivation")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rc.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCheckAlicloudEcsActivationsTotalCountConfig(name, `
  instance_name = var.name
  ids           = [alicloud_ecs_activation.first.id, alicloud_ecs_activation.second.id, alicloud_ecs_activation.third.id]
  page_size     = 2`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds, "activations.#", "3"),
					resource.TestCheckResourceAttr(ds, "ids.#", "3"),
					resource.TestCheckResourceAttr(ds, "total_count", "3"),
					resource.TestCheckResourceAttr(ds, "activations.0.instance_name", name),
					resource.TestCheckResourceAttr(ds, "activations.0.ip_address_range", "0.0.0.0/0"),
					checkEcsActivationsExportedIDs(ds, 3,
						"alicloud_ecs_activation.first",
						"alicloud_ecs_activation.second",
						"alicloud_ecs_activation.third"),
				),
			},
			{
				Config: testAccCheckAlicloudEcsActivationsTotalCountConfig(name, `
  instance_name = var.name
  ids           = [alicloud_ecs_activation.first.id, alicloud_ecs_activation.second.id, alicloud_ecs_activation.third.id]
  page_size     = 2
  page_number   = 2`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds, "activations.#", "1"),
					resource.TestCheckResourceAttr(ds, "ids.#", "1"),
					resource.TestCheckResourceAttr(ds, "total_count", "1"),
					checkEcsActivationsExportedIDs(ds, 1,
						"alicloud_ecs_activation.first",
						"alicloud_ecs_activation.second",
						"alicloud_ecs_activation.third"),
				),
			},
			{
				Config: testAccCheckAlicloudEcsActivationsTotalCountConfig(name, `
  instance_name = var.name
  ids           = [alicloud_ecs_activation.first.id]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds, "activations.#", "1"),
					resource.TestCheckResourceAttr(ds, "ids.#", "1"),
					resource.TestCheckResourceAttr(ds, "total_count", "1"),
					checkEcsActivationsExportedIDs(ds, 1, "alicloud_ecs_activation.first"),
				),
			},
			{
				Config: testAccCheckAlicloudEcsActivationsTotalCountConfig(name, `
  instance_name = var.name
  ids           = ["${alicloud_ecs_activation.first.id}_fake"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(ds, "activations.#", "0"),
					resource.TestCheckResourceAttr(ds, "ids.#", "0"),
					resource.TestCheckResourceAttr(ds, "total_count", "0"),
					checkEcsActivationsExportedIDs(ds, 0),
				),
			},
		},
	})
}

func TestUnitAliCloudEcsActivationsDataSourceTotalCount(t *testing.T) {
	dataSource := unitEcsActivationsDataSource(t)

	read := func(t *testing.T, handler func(w http.ResponseWriter, r *http.Request), config map[string]interface{}) *schema.ResourceData {
		t.Helper()
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			handler(w, r)
		}))
		t.Cleanup(server.Close)
		client, _ := newLoopbackClient(t, server.URL)
		if config == nil {
			config = map[string]interface{}{}
		}
		d := schema.TestResourceDataRaw(t, dataSource.Schema, config)
		if err := dataSource.Read(d, client); err != nil {
			t.Fatalf("data source read failed: %v", err)
		}
		return d
	}
	writeResponse := func(t *testing.T, w http.ResponseWriter, response map[string]interface{}) {
		t.Helper()
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("encode stub response: %v", err)
		}
	}

	t.Run("counts the exported rows when TotalCount is absent", func(t *testing.T) {
		d := read(t, func(w http.ResponseWriter, r *http.Request) {
			writeResponse(t, w, map[string]interface{}{
				"RequestId": "mock-request-id",
				"ActivationList": []interface{}{
					map[string]interface{}{"ActivationId": "act-unit-1"},
					map[string]interface{}{"ActivationId": "act-unit-2"},
				},
			})
		}, nil)
		if got := d.Get("total_count").(int); got != 2 {
			t.Fatalf("total_count = %d, want 2", got)
		}
		if got := d.Get("ids.#").(int); got != 2 {
			t.Fatalf("ids.# = %d, want 2", got)
		}
		if got := d.Get("activations.#").(int); got != 2 {
			t.Fatalf("activations.# = %d, want 2", got)
		}
	})

	t.Run("ignores the server TotalCount", func(t *testing.T) {
		d := read(t, func(w http.ResponseWriter, r *http.Request) {
			writeResponse(t, w, map[string]interface{}{
				"RequestId":  "mock-request-id",
				"TotalCount": 7,
				"ActivationList": []interface{}{
					map[string]interface{}{"ActivationId": "act-unit-1"},
					map[string]interface{}{"ActivationId": "act-unit-2"},
				},
			})
		}, map[string]interface{}{"ids": []interface{}{"act-unit-1"}})
		if got := d.Get("total_count").(int); got != 1 {
			t.Fatalf("total_count = %d, want 1", got)
		}
		if got := d.Get("ids.#").(int); got != 1 {
			t.Fatalf("ids.# = %d, want 1", got)
		}
		if got := d.Get("activations.#").(int); got != 1 {
			t.Fatalf("activations.# = %d, want 1", got)
		}
	})

	t.Run("reports zero when the query matches nothing", func(t *testing.T) {
		d := read(t, func(w http.ResponseWriter, r *http.Request) {
			writeResponse(t, w, map[string]interface{}{
				"RequestId":      "mock-request-id",
				"ActivationList": []interface{}{},
			})
		}, nil)
		if got := d.Get("total_count").(int); got != 0 {
			t.Fatalf("total_count = %d, want 0", got)
		}
		if got := d.Get("ids.#").(int); got != 0 {
			t.Fatalf("ids.# = %d, want 0", got)
		}
		if got := d.Get("activations.#").(int); got != 0 {
			t.Fatalf("activations.# = %d, want 0", got)
		}
	})

	t.Run("counts the rows read from page_number across pages", func(t *testing.T) {
		pages := 0
		d := read(t, func(w http.ResponseWriter, r *http.Request) {
			pages++
			switch r.FormValue("PageNumber") {
			case "2":
				if got := r.FormValue("PageSize"); got != "1" {
					t.Errorf("PageSize = %q, want 1", got)
				}
				writeResponse(t, w, map[string]interface{}{
					"RequestId":  "mock-request-id",
					"TotalCount": 5,
					"ActivationList": []interface{}{
						map[string]interface{}{"ActivationId": "act-unit-2"},
					},
				})
			case "3":
				writeResponse(t, w, map[string]interface{}{
					"RequestId":      "mock-request-id",
					"ActivationList": []interface{}{},
				})
			default:
				t.Errorf("unexpected PageNumber %q", r.FormValue("PageNumber"))
			}
		}, map[string]interface{}{"page_number": 2, "page_size": 1})
		if pages != 2 {
			t.Fatalf("requests = %d, want 2", pages)
		}
		if got := d.Get("total_count").(int); got != 1 {
			t.Fatalf("total_count = %d, want 1", got)
		}
		if got := d.Get("ids.0").(string); got != "act-unit-2" {
			t.Fatalf("ids.0 = %q, want act-unit-2", got)
		}
	})
}

func unitEcsActivationsDataSource(t *testing.T) *schema.Resource {
	t.Helper()
	for _, dataSource := range ecs.ServicePackage().SDKDataSources {
		if dataSource.TypeName == "alicloud_ecs_activations" {
			return dataSource.Factory()
		}
	}
	t.Fatal("alicloud_ecs_activations data source is not registered in the ECS service package")
	return nil
}

func checkEcsActivationsExportedIDs(ds string, expected int, candidates ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[ds]
		if !ok {
			return fmt.Errorf("can't find data source %s in state", ds)
		}
		attributes := rs.Primary.Attributes
		for attribute, want := range map[string]int{
			"ids.#":         expected,
			"activations.#": expected,
			"total_count":   expected,
		} {
			if got, _ := strconv.Atoi(attributes[attribute]); got != want {
				return fmt.Errorf("%s.%s = %q, want %d", ds, attribute, attributes[attribute], want)
			}
		}
		allowed := make(map[string]struct{}, len(candidates))
		for _, name := range candidates {
			resourceState, ok := s.RootModule().Resources[name]
			if !ok {
				return fmt.Errorf("can't find resource %s in state", name)
			}
			allowed[resourceState.Primary.ID] = struct{}{}
		}
		exported := make(map[string]struct{}, expected)
		for i := 0; i < expected; i++ {
			id := attributes[fmt.Sprintf("ids.%d", i)]
			if id == "" {
				return fmt.Errorf("%s.ids.%d is empty", ds, i)
			}
			if _, ok := allowed[id]; !ok {
				return fmt.Errorf("%s exports id %q which is not one of the created activations", ds, id)
			}
			exported[id] = struct{}{}
		}
		if len(exported) != expected {
			return fmt.Errorf("%s exported %d distinct ids, want %d", ds, len(exported), expected)
		}
		if expected == len(candidates) && len(exported) != len(allowed) {
			return fmt.Errorf("%s exported %d of %d created activations", ds, len(exported), len(allowed))
		}
		return nil
	}
}

func testAccCheckAlicloudEcsActivationsDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`

variable "name" {	
	default = "tf-testAccActivation-%d"
}

resource "alicloud_ecs_activation" "default" {
	description = var.name
	instance_count = "10"
	instance_name = var.name
	ip_address_range = "0.0.0.0/0"
	time_to_live_in_hours = "4"
}

data "alicloud_ecs_activations" "default" {	
	%s
}
`, rand, strings.Join(pairs, " \n "))
	return config
}

func testAccCheckAlicloudEcsActivationsTotalCountConfig(name, arguments string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ecs_activation" "first" {
  description           = "${var.name}-first"
  instance_count        = "10"
  instance_name         = var.name
  ip_address_range      = "0.0.0.0/0"
  time_to_live_in_hours = "4"
}

resource "alicloud_ecs_activation" "second" {
  description           = "${var.name}-second"
  instance_count        = "10"
  instance_name         = var.name
  ip_address_range      = "0.0.0.0/0"
  time_to_live_in_hours = "4"
}

resource "alicloud_ecs_activation" "third" {
  description           = "${var.name}-third"
  instance_count        = "10"
  instance_name         = var.name
  ip_address_range      = "0.0.0.0/0"
  time_to_live_in_hours = "4"
}

data "alicloud_ecs_activations" "default" {
%s
}
`, name, arguments)
}
