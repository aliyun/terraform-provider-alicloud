package esa_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	esa "github.com/aliyun/terraform-provider-alicloud/alicloud/service/esa"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test ESA OriginProtection. >>> Resource test cases, automatically generated.
// Case resource_OriginProtection_test
func TestAccAliCloudESAOriginProtectionresource_OriginProtection_test(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_esa_origin_protection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESAOriginProtectionresource_OriginProtection_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaOriginProtection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAOriginProtection%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESAOriginProtectionresource_OriginProtection_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckESAOriginProtectionDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":              "${alicloud_esa_site.resource_Site_OriginClientCertificate_test.id}",
					"auto_confirm_ip_list": acctest.REMOVEKEY,
					"origin_converge":      acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "off",
						"origin_converge":      "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":              "${alicloud_esa_site.resource_Site_OriginClientCertificate_test.id}",
					"auto_confirm_ip_list": "on",
					"origin_converge":      "on",
				}),
				ExpectError: regexp.MustCompile(`auto_confirm_ip_list and origin_converge cannot both be on`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_confirm_ip_list": acctest.REMOVEKEY,
					"origin_converge":      "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "off",
						"origin_converge":      "on",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"origin_converge": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"origin_converge": "on",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_confirm_ip_list": "on",
					"origin_converge":      "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "on",
						"origin_converge":      "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"origin_converge": "on",
				}),
				ExpectError: regexp.MustCompile(`auto_confirm_ip_list and origin_converge cannot both be on`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"origin_converge": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "on",
						"origin_converge":      "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_confirm_ip_list": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "off",
						"origin_converge":      "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"origin_converge": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"origin_converge": "on",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_confirm_ip_list": "on",
					"origin_converge":      "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "on",
						"origin_converge":      "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_confirm_ip_list": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "on",
						"origin_converge":      "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_confirm_ip_list": "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "off",
						"origin_converge":      "off",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"origin_converge": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "off",
						"origin_converge":      "on",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

// TestAccAliCloudESAOriginProtectionresource_OriginProtection_complete_createExplicit
// covers the create path with an explicitly configured auto_confirm_ip_list so
// the value is exercised on Create (the main test asserts the default is exactly
// "off"). A precise read-back assertion plus Import proves the value round-trips.
func TestAccAliCloudESAOriginProtectionresource_OriginProtection_complete_createExplicit(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_esa_origin_protection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESAOriginProtectionresource_OriginProtection_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaOriginProtection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAOriginProtectionCreate%d", acctest.DefaultRegionToTest, rand)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESAOriginProtectionresource_OriginProtection_testBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckESAOriginProtectionDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":              "${alicloud_esa_site.resource_Site_OriginClientCertificate_test.id}",
					"auto_confirm_ip_list": "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "on",
						"origin_converge":      acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func TestAccAliCloudESAOriginProtectionresource_OriginProtection_complete_staleRemotePreservation(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_esa_origin_protection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESAOriginProtectionresource_OriginProtection_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaOriginProtection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAOriginProtectionStale%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudESAOriginProtectionresource_OriginProtection_testBasicDependence)
	siteID := ""

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		AdditionalCLIOptions: &resource.AdditionalCLIOptions{
			Plan: resource.PlanOptions{NoRefresh: true},
		},
		CheckDestroy: testAccCheckESAOriginProtectionDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"site_id":              "${alicloud_esa_site.resource_Site_OriginClientCertificate_test.id}",
					"auto_confirm_ip_list": "on",
					"origin_converge":      "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"auto_confirm_ip_list": "on", "origin_converge": "off"}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil || rs.Primary.ID == "" {
							return fmt.Errorf("%s is missing from state", resourceId)
						}
						siteID = rs.Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				PreConfig: func() {
					if siteID == "" {
						t.Fatal("SiteId was not captured before the out-of-band update")
					}
					testAccESAOriginProtectionUpdateRemote(t, siteID, "on", "off")
					object, err := esa.NewService(acctest.Provider.Meta().(*client.AliyunClient)).DescribeEsaOriginProtection(siteID)
					if err != nil {
						t.Fatalf("read back out-of-band OriginProtection update: %v", err)
					}
					if fmt.Sprint(object["OriginConverge"]) != "on" || fmt.Sprint(object["AutoConfirmIPList"]) != "off" {
						t.Fatalf("out-of-band snapshot = %#v, want origin=on and auto=off", object)
					}
				},
				Config: testAccConfig(map[string]interface{}{
					"site_id":              "${alicloud_esa_site.resource_Site_OriginClientCertificate_test.id}",
					"auto_confirm_ip_list": "off",
					"origin_converge":      acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"auto_confirm_ip_list": "off", "origin_converge": "on"}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				PreConfig: func() {
					testAccESAOriginProtectionUpdateRemote(t, siteID, "off", "on")
					object, err := esa.NewService(acctest.Provider.Meta().(*client.AliyunClient)).DescribeEsaOriginProtection(siteID)
					if err != nil {
						t.Fatalf("read back explicit-field stale-state setup: %v", err)
					}
					if fmt.Sprint(object["OriginConverge"]) != "off" || fmt.Sprint(object["AutoConfirmIPList"]) != "on" {
						t.Fatalf("out-of-band snapshot = %#v, want origin=off and auto=on", object)
					}
				},
				Config: testAccConfig(map[string]interface{}{
					"site_id":              "${alicloud_esa_site.resource_Site_OriginClientCertificate_test.id}",
					"auto_confirm_ip_list": "off",
					"origin_converge":      "off",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"auto_confirm_ip_list": "off", "origin_converge": "off"}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				PreConfig: func() {
					testAccESAOriginProtectionUpdateRemote(t, siteID, "off", "on")
					object, err := esa.NewService(acctest.Provider.Meta().(*client.AliyunClient)).DescribeEsaOriginProtection(siteID)
					if err != nil {
						t.Fatalf("read back explicit-field stale-state setup: %v", err)
					}
					if fmt.Sprint(object["OriginConverge"]) != "off" || fmt.Sprint(object["AutoConfirmIPList"]) != "on" {
						t.Fatalf("out-of-band snapshot = %#v, want origin=off and auto=on", object)
					}
				},
				Config: testAccConfig(map[string]interface{}{
					"site_id":              "${alicloud_esa_site.resource_Site_OriginClientCertificate_test.id}",
					"auto_confirm_ip_list": "off",
					"origin_converge":      "on",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{"auto_confirm_ip_list": "off", "origin_converge": "on"}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func TestAccAliCloudESAOriginProtectionresource_OriginProtection_complete_unknownConflict(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	var v map[string]interface{}
	resourceId := "alicloud_esa_origin_protection.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudESAOriginProtectionresource_OriginProtection_testMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return esa.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEsaOriginProtection")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sESAOriginProtectionUnknown%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckESAOriginProtectionDestroy(),
		Steps: []resource.TestStep{
			{
				Config:      AliCloudESAOriginProtectionresource_OriginProtection_unknownConflictConfig(name, "create-unknown"),
				ExpectError: regexp.MustCompile(`auto_confirm_ip_list and origin_converge cannot both be on`),
			},
			{
				Config: AliCloudESAOriginProtectionresource_OriginProtection_unknownConflictConfig(name, "valid"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "off",
						"origin_converge":      "on",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				Config:      AliCloudESAOriginProtectionresource_OriginProtection_unknownConflictConfig(name, "update-unknown"),
				ExpectError: regexp.MustCompile(`auto_confirm_ip_list and origin_converge cannot both be on`),
			},
			{
				Config: AliCloudESAOriginProtectionresource_OriginProtection_unknownConflictConfig(name, "valid"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_confirm_ip_list": "off",
						"origin_converge":      "on",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func AliCloudESAOriginProtectionresource_OriginProtection_unknownConflictConfig(name, mode string) string {
	autoConfirm := `"off"`
	var unknownSource string
	switch mode {
	case "create-unknown":
		unknownSource = "initial"
		autoConfirm = "terraform_data.initial.output"
	case "update-unknown":
		unknownSource = "update"
		autoConfirm = "terraform_data.update.output"
	}
	unknownConfig := ""
	if unknownSource != "" {
		unknownConfig = fmt.Sprintf(`
resource "terraform_data" "%s" {
  input = "on"
}
`, unknownSource)
	}
	return fmt.Sprintf(`
%s
%s
resource "alicloud_esa_origin_protection" "default" {
  site_id              = alicloud_esa_site.resource_Site_OriginClientCertificate_test.id
  auto_confirm_ip_list = %s
  origin_converge      = "on"
}
`, AliCloudESAOriginProtectionresource_OriginProtection_testBasicDependence(name), unknownConfig, autoConfirm)
}

func testAccESAOriginProtectionUpdateRemote(t *testing.T, siteID, originConverge, autoConfirmIPList string) {
	t.Helper()
	client := acctest.Provider.Meta().(*client.AliyunClient)
	request := map[string]interface{}{
		"SiteId":            siteID,
		"OriginConverge":    originConverge,
		"AutoConfirmIPList": autoConfirmIPList,
	}
	if _, err := client.RpcPost("ESA", "2024-09-10", "UpdateOriginProtection", nil, request, false); err != nil {
		t.Fatalf("update OriginProtection out of band: %v", err)
	}
}

func testAccCheckESAOriginProtectionDestroy() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "alicloud_esa_origin_protection" {
				continue
			}
			object, err := esa.NewService(acctest.Provider.Meta().(*client.AliyunClient)).DescribeEsaOriginProtection(rs.Primary.ID)
			if esaOriginProtectionAbsentForAcceptance(object, err) {
				continue
			}
			if err != nil {
				return errs.WrapError(err)
			}
			return fmt.Errorf("alicloud_esa_origin_protection %s was not destroyed", rs.Primary.ID)
		}
		return nil
	}
}

func esaOriginProtectionAbsentForAcceptance(object map[string]interface{}, err error) bool {
	if err != nil {
		return errs.NotFoundError(err) || errs.IsExpectedErrors(err, []string{"OriginProtectionNotExist"})
	}
	value, ok := object["OriginProtection"]
	return !ok || value == nil || fmt.Sprint(value) == "" || fmt.Sprint(value) == "off"
}

func TestUnitAliCloudESAOriginProtectionDestroyAbsence(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		object map[string]interface{}
		err    error
		want   bool
	}{
		{name: "not-exist", err: &tea.SDKError{Code: tea.String("OriginProtectionNotExist"), Message: tea.String("not configured"), StatusCode: tea.Int(400)}, want: true},
		{name: "empty", object: map[string]interface{}{}, want: true},
		{name: "nil", object: map[string]interface{}{"OriginProtection": nil}, want: true},
		{name: "off", object: map[string]interface{}{"OriginProtection": "off"}, want: true},
		{name: "on", object: map[string]interface{}{"OriginProtection": "on"}, want: false},
		{name: "permission", err: &tea.SDKError{Code: tea.String("Forbidden"), Message: tea.String("permission denied"), StatusCode: tea.Int(403)}, want: false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if got := esaOriginProtectionAbsentForAcceptance(testCase.object, testCase.err); got != testCase.want {
				t.Fatalf("absence = %v, want %v", got, testCase.want)
			}
		})
	}
}

var AliCloudESAOriginProtectionresource_OriginProtection_testMap = map[string]string{
	"id": acctest.CHECKSET,
}

func AliCloudESAOriginProtectionresource_OriginProtection_testBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

resource "alicloud_esa_site" "resource_Site_OriginClientCertificate_test" {
  site_name    = "${lower(var.name)}.com"
  instance_id  = data.alicloud_esa_sites.default.sites.0.instance_id
  coverage     = "overseas"
  access_type  = "NS"
  flatten_mode = "flatten_at_root"
}
`, name)
}

// Test ESA OriginProtection. <<< Resource test cases, automatically generated.
