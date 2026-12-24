package privatezone_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/privatezone"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudPvtzCustomLine_basic(t *testing.T) {
	var v map[string]interface{}

	resourceId := "alicloud_pvtz_custom_line.default"
	ra := acctest.ResourceAttrInit(resourceId, pvtzCustomLineBasicMap)

	serviceFunc := func() interface{} {
		return privatezone.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeCustomLine")

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, func(name string) string { return "" })

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"custom_line_name": name,
					"ipv4s":            []string{"192.0.2.10", "198.51.100.0-198.51.100.255"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"custom_line_name": name,
						"ipv4s.#":          "2",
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
					"custom_line_name": name + "new",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"custom_line_name": name + "new",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ipv4s": []string{"203.0.113.1-203.0.113.9"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ipv4s.#": "1",
					}),
				),
			},
		},
	})
}

var pvtzCustomLineBasicMap = map[string]string{
	"custom_line_name": acctest.CHECKSET,
	"ipv4s.#":          acctest.CHECKSET,
}

func pvtzCustomLineConfig(name string, ranges ...interface{}) map[string]interface{} {
	return map[string]interface{}{"custom_line_name": name, "ipv4s": ranges}
}

func TestUnitAliCloudPvtzCustomLine(t *testing.T) {
	r := privatezone.ResourceCustomLine()

	t.Run("Lifecycle", func(t *testing.T) {
		m := newPvtzMock()
		meta := m.serve(t)
		cfg := pvtzCustomLineConfig("office", "192.0.2.10", "198.51.100.0-198.51.100.255")
		state := applyOf(t, r, nil, cfg, meta)
		add := m.lastCall("AddCustomLine")
		if add.Params["Name"] != "office" || len(ipv4sFromParams(add.Params)) != 2 {
			t.Fatalf("AddCustomLine = %+v", add)
		}
		for _, k := range []string{"DnsCategory", "ShareScope"} {
			if _, ok := add.Params[k]; ok {
				t.Fatalf("AddCustomLine sends %s", k)
			}
		}
		if state.ID == "" || state.Attributes["ipv4s.#"] != "2" || state.Attributes["custom_line_name"] != "office" {
			t.Fatalf("state after create: %+v", state)
		}
		if planOf(t, r, state, cfg, meta) != nil {
			t.Fatal("plan after create is not empty")
		}

		// Only the name changes: UpdateCustomLine still needs the ranges.
		cfg = pvtzCustomLineConfig("office2", "192.0.2.10", "198.51.100.0-198.51.100.255")
		state = applyOf(t, r, state, cfg, meta)
		up := m.lastCall("UpdateCustomLine")
		if up.Params["Name"] != "office2" || len(ipv4sFromParams(up.Params)) != 2 || up.Params["LineId"] != state.ID {
			t.Fatalf("UpdateCustomLine = %+v", up)
		}

		// Only the ranges change: the name goes out too.
		cfg = pvtzCustomLineConfig("office2", "203.0.113.1-203.0.113.9")
		state = applyOf(t, r, state, cfg, meta)
		up = m.lastCall("UpdateCustomLine")
		if up.Params["Name"] != "office2" || up.Params["Ipv4s.1"] != "203.0.113.1-203.0.113.9" || state.Attributes["ipv4s.#"] != "1" {
			t.Fatalf("UpdateCustomLine = %+v, state %+v", up, state.Attributes)
		}

		// Import: only the ID is known.
		imported := refreshOf(t, r, &terraform.InstanceState{ID: state.ID, Attributes: map[string]string{"id": state.ID}}, meta)
		if imported.Attributes["custom_line_name"] != "office2" || imported.Attributes["ipv4s.#"] != "1" {
			t.Fatalf("imported state: %+v", imported.Attributes)
		}
		if planOf(t, r, imported, cfg, meta) != nil {
			t.Fatal("plan after import is not empty")
		}

		// Delete, then the line is gone on refresh.
		d := r.TestResourceData()
		d.SetId(state.ID)
		if err := r.Delete(d, meta); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if len(m.lines) != 0 || m.countCalls("DeleteCustomLine") != 1 {
			t.Fatalf("delete did not reach the API: %d lines left", len(m.lines))
		}
		if gone := refreshOf(t, r, state, meta); gone != nil && gone.ID != "" {
			t.Fatalf("line still in state after delete: %+v", gone)
		}
	})

	t.Run("RangeFormsDoNotCauseADiff", func(t *testing.T) {
		for _, singleAsRange := range []bool{false, true} {
			t.Run(fmt.Sprintf("apiReturnsSingleAsRange=%v", singleAsRange), func(t *testing.T) {
				m := newPvtzMock()
				m.singleAsRng = singleAsRange
				meta := m.serve(t)
				cfg := pvtzCustomLineConfig("office", "192.0.2.10", "198.51.100.0-198.51.100.255")
				state := applyOf(t, r, nil, cfg, meta)
				state = refreshOf(t, r, state, meta)
				for name, c := range map[string]map[string]interface{}{
					"as written":      cfg,
					"reordered":       pvtzCustomLineConfig("office", "198.51.100.0-198.51.100.255", "192.0.2.10"),
					"single as range": pvtzCustomLineConfig("office", "192.0.2.10-192.0.2.10", "198.51.100.0-198.51.100.255"),
					"spaces":          pvtzCustomLineConfig("office", " 192.0.2.10 ", "198.51.100.0 - 198.51.100.255"),
				} {
					if planOf(t, r, state, c, meta) != nil {
						t.Fatalf("diff for %s", name)
					}
				}
				if planOf(t, r, state, pvtzCustomLineConfig("office", "192.0.2.11", "198.51.100.0-198.51.100.255"), meta) == nil {
					t.Fatal("a real change shows no diff")
				}
			})
		}
	})

	t.Run("InvalidRanges", func(t *testing.T) {
		for _, bad := range []string{"", "192.0.2.300", "192.0.2.5-192.0.2.1", "192.0.2.1-192.0.2.2-192.0.2.3", "2001:db8::1", "192.0.2.0/24"} {
			diags := r.Validate(terraform.NewResourceConfigRaw(pvtzCustomLineConfig("office", bad)))
			if !diags.HasError() {
				t.Fatalf("%q passed validation", bad)
			}
		}
		if diags := r.Validate(terraform.NewResourceConfigRaw(pvtzCustomLineConfig("office", "192.0.2.1", "192.0.2.1-192.0.2.9"))); diags.HasError() {
			t.Fatalf("valid ranges rejected: %v", diags)
		}
	})
}
