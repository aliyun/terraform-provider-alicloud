package privatezone_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/privatezone"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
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
						"line":  "default",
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

func resourcePvtzZoneRecordConfigDependence(name string) string {
	return fmt.Sprintf(`
	resource "alicloud_pvtz_zone" "default" {
		name = "%s"
	}
	`, name)
}

// TestAccAliCloudPvtzZoneRecord_line covers the line argument: records without line stay on
// default, a record on a non-default line can coexist with a default-line record sharing
// rr/type/value, updates keep the record's current line, and changing line updates in place.
func TestAccAliCloudPvtzZoneRecord_line(t *testing.T) {
	acctest.PreCheckWithRegions(t, true, config.TestPvtzRegions)
	defaultId := "alicloud_pvtz_zone_record.default"
	lineId := "alicloud_pvtz_zone_record.line"
	switchId := "alicloud_pvtz_zone_record.switch"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testacc%d.test.com", rand)
	aliyunLine := "aliyun_r_cn-beijing-a"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckPrivateZoneZoneRecordDestroy,
		Steps: []resource.TestStep{
			{
				Config: resourcePvtzZoneRecordLineConfig(name, "60", "60", "2.2.2.2", aliyunLine, aliyunLine),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(defaultId, "rr", "app"),
					resource.TestCheckResourceAttr(defaultId, "type", "A"),
					resource.TestCheckResourceAttr(defaultId, "value", "2.2.2.2"),
					resource.TestCheckResourceAttr(defaultId, "line", "default"),
					resource.TestCheckResourceAttrSet(defaultId, "record_id"),
					resource.TestCheckResourceAttr(lineId, "rr", "app"),
					resource.TestCheckResourceAttr(lineId, "type", "A"),
					resource.TestCheckResourceAttr(lineId, "value", "2.2.2.2"),
					resource.TestCheckResourceAttr(lineId, "line", aliyunLine),
					resource.TestCheckResourceAttrSet(lineId, "record_id"),
					testAccCheckPvtzZoneRecordIdsDiffer(defaultId, lineId),
					resource.TestCheckResourceAttr(switchId, "line", aliyunLine),
				),
			},
			{
				ResourceName:      defaultId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      lineId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      switchId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing only ttl keeps each record on its current line: the default line stays
				// default, and the non-default line is sent with the update instead of being reset.
				Config: resourcePvtzZoneRecordLineConfig(name, "30", "3600", "2.2.2.2", aliyunLine, aliyunLine),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(defaultId, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(lineId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(defaultId, "ttl", "30"),
					resource.TestCheckResourceAttr(defaultId, "line", "default"),
					resource.TestCheckResourceAttr(lineId, "ttl", "3600"),
					resource.TestCheckResourceAttr(lineId, "line", aliyunLine),
				),
			},
			{
				ResourceName:      defaultId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      lineId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing value on the non-default line record keeps its line.
				Config: resourcePvtzZoneRecordLineConfig(name, "30", "3600", "2.2.2.10", aliyunLine, aliyunLine),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(lineId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(lineId, "value", "2.2.2.10"),
					resource.TestCheckResourceAttr(lineId, "line", aliyunLine),
				),
			},
			{
				ResourceName:      lineId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing line updates the record in place instead of replacing it.
				Config: resourcePvtzZoneRecordLineConfig(name, "30", "3600", "2.2.2.10", "default", aliyunLine),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(switchId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(switchId, "line", "default"),
					resource.TestCheckResourceAttr(switchId, "ttl", "3600"),
				),
			},
			{
				ResourceName:      switchId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Omitting line from the configuration while the record is on a non-default line
				// must keep the service value (Optional+Computed) and plan no change instead of
				// resetting the record back to default.
				Config: resourcePvtzZoneRecordLineConfig(name, "30", "3600", "2.2.2.10", "default", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(lineId, "line", aliyunLine),
					resource.TestCheckResourceAttr(lineId, "ttl", "3600"),
				),
			},
		},
	})
}

func testAccCheckPrivateZoneZoneRecordDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := privatezone.NewService(client)
	for _, rs := range s.RootModule().Resources {
		switch rs.Type {
		case "alicloud_pvtz_zone_record":
			_, err := service.DescribeZoneRecord(rs.Primary.ID)
			if err == nil {
				return fmt.Errorf("PrivateZone zone record %s still exists", rs.Primary.ID)
			}
			if !errs.IsProviderNotFound(err) && !errs.NotFoundError(err) {
				return fmt.Errorf("unexpected error describing zone record %s: %s", rs.Primary.ID, err)
			}
		case "alicloud_pvtz_zone":
			_, err := service.DescribeZoneBasic(rs.Primary.ID)
			if err == nil {
				return fmt.Errorf("PrivateZone zone %s still exists", rs.Primary.ID)
			}
			if !errs.IsProviderNotFound(err) && !errs.NotFoundError(err) {
				return fmt.Errorf("unexpected error describing zone %s: %s", rs.Primary.ID, err)
			}
		}
	}
	return nil
}

func testAccCheckPvtzZoneRecordIdsDiffer(firstId, secondId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		first, ok := s.RootModule().Resources[firstId]
		if !ok || first.Primary == nil {
			return fmt.Errorf("%s is absent from state", firstId)
		}
		second, ok := s.RootModule().Resources[secondId]
		if !ok || second.Primary == nil {
			return fmt.Errorf("%s is absent from state", secondId)
		}
		if first.Primary.Attributes["record_id"] == "" || second.Primary.Attributes["record_id"] == "" {
			return fmt.Errorf("record_id is empty: %s=%q %s=%q", firstId, first.Primary.Attributes["record_id"], secondId, second.Primary.Attributes["record_id"])
		}
		if first.Primary.Attributes["record_id"] == second.Primary.Attributes["record_id"] {
			return fmt.Errorf("%s and %s share record_id %q", firstId, secondId, first.Primary.Attributes["record_id"])
		}
		return nil
	}
}

func resourcePvtzZoneRecordLineConfig(name, defaultTtl, lineTtl, lineValue, switchLine, lineAttr string) string {
	lineBlock := ""
	if lineAttr != "" {
		lineBlock = fmt.Sprintf("  line    = %q\n", lineAttr)
	}
	return fmt.Sprintf(`
resource "alicloud_pvtz_zone" "default" {
  name      = %q
  dns_group = "FAST_ZONE"
}

resource "alicloud_pvtz_zone_record" "default" {
  zone_id = alicloud_pvtz_zone.default.id
  rr      = "app"
  type    = "A"
  value   = "2.2.2.2"
  ttl     = %s
}

resource "alicloud_pvtz_zone_record" "line" {
  zone_id = alicloud_pvtz_zone.default.id
  rr      = "app"
  type    = "A"
  value   = %q
  ttl     = %s
%s}

resource "alicloud_pvtz_zone_record" "switch" {
  zone_id = alicloud_pvtz_zone.default.id
  rr      = "web"
  type    = "A"
  value   = "2.2.2.3"
  ttl     = 3600
  line    = %q
}
`, name, defaultTtl, lineValue, lineTtl, lineBlock, switchLine)
}

var pvtzZoneRecordBasicMap = map[string]string{
	"rr":      "www",
	"type":    "A",
	"value":   acctest.CHECKSET,
	"zone_id": acctest.CHECKSET,
	"ttl":     "60",
	"line":    "default",
}
