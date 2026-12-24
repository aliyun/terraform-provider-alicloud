package privatezone_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/privatezone"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudPvtzZoneRecord_basic(t *testing.T) {
	var v map[string]interface{}

	resourceId := "alicloud_pvtz_zone_record.default"
	ra := acctest.ResourceAttrInit(resourceId, pvtzZoneRecordBasicMap)

	serviceFunc := func() interface{} {
		return privatezone.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeZoneRecord")

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc%d.test.com", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePvtzZoneRecordConfigDependence)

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
					"user_client_ip": "172.16.0.0/16",
					"rr":             "www",
					"type":           "A",
					"value":          "2.2.2.2",
					"zone_id":        "${alicloud_pvtz_zone.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"value": "2.2.2.2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"user_client_ip"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"user_client_ip": "172.16.0.0/16-upd",
					"status":         "DISABLE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "DISABLE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rr": "aaa",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rr": "aaa",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"remark": "pvtz_zone_remark",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"remark": "pvtz_zone_remark",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"type": "TXT",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type": "TXT",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"value": "2.2.2.3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"value": "2.2.2.3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"lang": "en",
					"ttl":  "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ttl": "30",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"type":     "MX",
					"value":    "bbb.test.com",
					"priority": "2",
					"ttl":      acctest.REMOVEKEY,
					"remark":   "pvtz_zone_describe",
					"rr":       "www",
					"status":   "ENABLE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type":     "MX",
						"value":    "bbb.test.com",
						"priority": "2",
						"ttl":      "60",
						"remark":   "pvtz_zone_describe",
						"rr":       "www",
						"status":   "ENABLE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"type":     "A",
					"value":    "2.2.2.2",
					"priority": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type":     "A",
						"value":    "2.2.2.2",
						"priority": acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudPvtzZoneRecord_multi(t *testing.T) {
	var v map[string]interface{}

	resourceId := "alicloud_pvtz_zone_record.default.4"
	ra := acctest.ResourceAttrInit(resourceId, pvtzZoneRecordBasicMap)

	serviceFunc := func() interface{} {
		return privatezone.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeZoneRecord")

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc%d.test.com", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePvtzZoneRecordConfigDependence)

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
					"rr":      "www",
					"type":    "A",
					"value":   "2.2.2.${count.index}",
					"zone_id": "${alicloud_pvtz_zone.default.id}",
					"count":   "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(nil),
				),
			},
		},
	})
}

var pvtzZoneRecordAAAAMap = map[string]string{
	"rr":      "www",
	"type":    "AAAA",
	"value":   acctest.CHECKSET,
	"zone_id": acctest.CHECKSET,
	"ttl":     "60",
}

func TestAccAliCloudPvtzZoneRecord_aaaa(t *testing.T) {
	var v map[string]interface{}

	resourceId := "alicloud_pvtz_zone_record.default"
	ra := acctest.ResourceAttrInit(resourceId, pvtzZoneRecordAAAAMap)

	serviceFunc := func() interface{} {
		return privatezone.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeZoneRecord")

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc%d.test.com", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePvtzZoneRecordConfigDependence)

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
					"rr":      "www",
					"type":    "AAAA",
					"value":   "2001:db8::1",
					"zone_id": "${alicloud_pvtz_zone.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type":  "AAAA",
						"value": "2001:db8::1",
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
					"value": "2001:db8::2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"value": "2001:db8::2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"rr": "ipv6",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"rr": "ipv6",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudPvtzZoneRecord_line(t *testing.T) {
	var v map[string]interface{}

	resourceId := "alicloud_pvtz_zone_record.default"
	ra := acctest.ResourceAttrInit(resourceId, pvtzZoneRecordBasicMap)

	serviceFunc := func() interface{} {
		return privatezone.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, serviceFunc, "DescribeZoneRecord")

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourcePvtzZoneRecordLineConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"rr":      "www",
					"type":    "A",
					"value":   "2.2.2.2",
					"zone_id": "${alicloud_pvtz_zone.default.id}",
					"line":    "${alicloud_pvtz_custom_line.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"value": "2.2.2.2",
						"line":  acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "line", "alicloud_pvtz_custom_line.default", "id"),
					resource.TestCheckResourceAttr("alicloud_pvtz_zone_record.other", "line", "default"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An update of another argument keeps the record on its line.
				Config: testAccConfig(map[string]interface{}{
					"ttl": "30",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ttl": "30",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "line", "alicloud_pvtz_custom_line.default", "id"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"value": "2.2.2.3",
					"line":  "default",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"value": "2.2.2.3",
						"line":  "default",
					}),
				),
			},
		},
	})
}

func resourcePvtzZoneRecordLineConfigDependence(name string) string {
	return fmt.Sprintf(`
	resource "alicloud_pvtz_zone" "default" {
		zone_name = "%s.test.com"
		dns_group = "FAST_ZONE"
	}

	resource "alicloud_pvtz_custom_line" "default" {
		custom_line_name = "%s"
		ipv4s            = ["198.18.0.0-198.18.0.255"]
	}

	resource "alicloud_pvtz_zone_record" "other" {
		zone_id = alicloud_pvtz_zone.default.id
		rr      = "www"
		type    = "A"
		value   = "2.2.2.2"
	}
	`, name, name)
}

func resourcePvtzZoneRecordConfigDependence(name string) string {
	return fmt.Sprintf(`
	resource "alicloud_pvtz_zone" "default" {
		name = "%s"
	}
	`, name)
}

var pvtzZoneRecordBasicMap = map[string]string{
	"rr":      "www",
	"type":    "A",
	"value":   acctest.CHECKSET,
	"zone_id": acctest.CHECKSET,
	"ttl":     "60",
}

func pvtzRecordConfig(extra map[string]interface{}) map[string]interface{} {
	cfg := map[string]interface{}{"zone_id": "zone-1", "rr": "www", "type": "A", "value": "10.0.0.1"}
	for k, v := range extra {
		cfg[k] = v
	}
	return cfg
}

func TestUnitAliCloudPvtzZoneRecordLine(t *testing.T) {
	r := privatezone.ResourceZoneRecord()

	t.Run("CreateOnLine", func(t *testing.T) {
		m := newPvtzMock()
		meta := m.serve(t)
		state := applyOf(t, r, nil, pvtzRecordConfig(map[string]interface{}{"line": "custom-1"}), meta)
		if got := m.lastCall("AddZoneRecord").Params["Line"]; got != "custom-1" {
			t.Fatalf("AddZoneRecord Line = %q, want custom-1", got)
		}
		if got := state.Attributes["line"]; got != "custom-1" {
			t.Fatalf("state line = %q, want custom-1", got)
		}
		if planOf(t, r, state, pvtzRecordConfig(map[string]interface{}{"line": "custom-1"}), meta) != nil {
			t.Fatal("plan after create is not empty")
		}
	})

	t.Run("CreateWithoutLineSendsNoLine", func(t *testing.T) {
		m := newPvtzMock()
		meta := m.serve(t)
		if diff := planOf(t, r, nil, pvtzRecordConfig(nil), meta); diff == nil || diff.Attributes["line"] == nil || diff.Attributes["line"].New != "default" {
			t.Fatalf("create plan must carry line=default, got %+v", diff)
		}
		state := applyOf(t, r, nil, pvtzRecordConfig(nil), meta)
		if _, ok := m.lastCall("AddZoneRecord").Params["Line"]; ok {
			t.Fatal("AddZoneRecord carries Line although none is configured")
		}
		if got := state.Attributes["line"]; got != "default" {
			t.Fatalf("state line = %q, want default", got)
		}
	})

	t.Run("TtlUpdateKeepsLine", func(t *testing.T) {
		m := newPvtzMock()
		meta := m.serve(t)
		cfg := pvtzRecordConfig(map[string]interface{}{"line": "custom-1"})
		state := applyOf(t, r, nil, cfg, meta)
		cfg["ttl"] = 30
		state = applyOf(t, r, state, cfg, meta)
		up := m.lastCall("UpdateZoneRecord")
		if up == nil || up.Params["Line"] != "custom-1" || up.Params["Ttl"] != "30" {
			t.Fatalf("UpdateZoneRecord = %+v, want Line=custom-1 and Ttl=30", up)
		}
		for _, rec := range m.records {
			if rec["Line"] != "custom-1" {
				t.Fatalf("record moved to line %q", rec["Line"])
			}
		}
		if got := state.Attributes["line"]; got != "custom-1" {
			t.Fatalf("state line = %q, want custom-1", got)
		}
	})

	t.Run("RemovingLineReturnsToDefault", func(t *testing.T) {
		m := newPvtzMock()
		meta := m.serve(t)
		state := applyOf(t, r, nil, pvtzRecordConfig(map[string]interface{}{"line": "custom-1"}), meta)
		cfg := pvtzRecordConfig(nil)
		if planOf(t, r, state, cfg, meta) == nil {
			t.Fatal("removing line shows no diff")
		}
		state = applyOf(t, r, state, cfg, meta)
		if got := m.lastCall("UpdateZoneRecord").Params["Line"]; got != "default" {
			t.Fatalf("UpdateZoneRecord Line = %q, want default", got)
		}
		if got := state.Attributes["line"]; got != "default" {
			t.Fatalf("state line = %q, want default", got)
		}
	})

	t.Run("RecordFromBeforeThePatchHasNoDiff", func(t *testing.T) {
		m := newPvtzMock()
		meta := m.serve(t)
		cfg := pvtzRecordConfig(nil)
		state := applyOf(t, r, nil, cfg, meta)
		delete(state.Attributes, "line") // state written by a provider without `line`
		if planOf(t, r, state, cfg, meta) != nil {
			t.Fatal("diff on an old state without line, no refresh")
		}
		state = refreshOf(t, r, state, meta)
		if got := state.Attributes["line"]; got != "default" {
			t.Fatalf("line after refresh = %q, want default", got)
		}
		if planOf(t, r, state, cfg, meta) != nil {
			t.Fatal("diff on an old state without line, after refresh")
		}
	})

	t.Run("SameRecordOnTwoLines", func(t *testing.T) {
		m := newPvtzMock()
		meta := m.serve(t)
		a := applyOf(t, r, nil, pvtzRecordConfig(nil), meta)
		b := applyOf(t, r, nil, pvtzRecordConfig(map[string]interface{}{"line": "custom-1"}), meta)
		if a.ID == b.ID {
			t.Fatalf("both records got the ID %q", a.ID)
		}
		a, b = refreshOf(t, r, a, meta), refreshOf(t, r, b, meta)
		if a.Attributes["line"] != "default" || b.Attributes["line"] != "custom-1" {
			t.Fatalf("lines after refresh: %q and %q", a.Attributes["line"], b.Attributes["line"])
		}
		cfgB := pvtzRecordConfig(map[string]interface{}{"line": "custom-1", "ttl": 30})
		b = applyOf(t, r, b, cfgB, meta)
		if m.records[strings.Split(a.ID, ":")[0]]["Ttl"] != "60" || m.records[strings.Split(b.ID, ":")[0]]["Ttl"] != "30" {
			t.Fatal("an update touched the record on the other line")
		}
		d := r.TestResourceData()
		d.SetId(b.ID)
		if err := r.Delete(d, meta); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if len(m.records) != 1 || m.records[strings.Split(a.ID, ":")[0]] == nil {
			t.Fatalf("deleting the record on the custom line removed another record: %v", m.records)
		}
	})

	t.Run("ImportReadsLine", func(t *testing.T) {
		m := newPvtzMock()
		meta := m.serve(t)
		state := applyOf(t, r, nil, pvtzRecordConfig(map[string]interface{}{"line": "custom-1"}), meta)
		imported := refreshOf(t, r, &terraform.InstanceState{ID: state.ID, Attributes: map[string]string{"id": state.ID}}, meta)
		if got := imported.Attributes["line"]; got != "custom-1" {
			t.Fatalf("imported line = %q, want custom-1", got)
		}
	})
}
