package bastionhost_test

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bastionhost"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

func TestAccAliCloudBastionhostUser_basic0(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_bastionhost_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudBastionhostUserMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return bastionhost.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeBastionhostUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sbastionhostuser%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudBastionhostUserBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
					"source":      "Local",
					"instance_id": "${local.instance_id}",
					"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
						"source":      "Local",
						"instance_id": acctest.CHECKSET,
						"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment": "tf-testAcc-mrPFCPi3MuIloLzTvVzQbUbs",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment": "tf-testAcc-mrPFCPi3MuIloLzTvVzQbUbs",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"email": "tf-testAcc-5V8AgQKKw389irWIePb47aOq@163.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"email": "tf-testAcc-5V8AgQKKw389irWIePb47aOq@163.com",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "tf-testAcc-RZEdvPXF9A3w3ArhFwuAfUoY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "tf-testAcc-RZEdvPXF9A3w3ArhFwuAfUoY",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "CN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "CN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "HK",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "HK",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "MO",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "MO",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "TW",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "TW",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "RU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "RU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "SG",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "SG",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "MY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "MY",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "ID",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "ID",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "DE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "DE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "AU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "AU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "US",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "US",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "AE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "AE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "JP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "JP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "GB",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "GB",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "IN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "IN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "KR",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "KR",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "PH",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "PH",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "CH",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "CH",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "SE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "SE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile": "702345672",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile": "702345672",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Frozen",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Frozen",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "tf-testAcc-Li6bvnYmD9ryuLUt2Wsdn4gy",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "tf-testAcc-Li6bvnYmD9ryuLUt2Wsdn4gy",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment":             "tf-testAcc-X23IfHiv8DnMoYChjEnb6X2h",
					"email":               "tf-testAcc-Rw5hfV8W1mkMO44chYBC07sq@163.com",
					"display_name":        "tf-testAcc-yAwB1akRJGW9RVMaTEdOHOHS",
					"mobile_country_code": "CN",
					"mobile":              "13312345678",
					"password":            "tf-testAcc-lBdrpSbUJ4Ddw9oSGCeI2u2p",
					"status":              "Normal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment":             "tf-testAcc-X23IfHiv8DnMoYChjEnb6X2h",
						"email":               "tf-testAcc-Rw5hfV8W1mkMO44chYBC07sq@163.com",
						"display_name":        "tf-testAcc-yAwB1akRJGW9RVMaTEdOHOHS",
						"mobile_country_code": "CN",
						"mobile":              "13312345678",
						"password":            "tf-testAcc-lBdrpSbUJ4Ddw9oSGCeI2u2p",
						"status":              "Normal",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func TestAccAliCloudBastionhostUser_statusNoDrift(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_bastionhost_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudBastionhostUserMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return bastionhost.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeBastionhostUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sbastionhostuser%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudBastionhostUserBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// status is configured as Normal from creation, mirroring the
			// customer configuration on AD/LDAP-synced users.
			{
				Config: testAccConfig(map[string]interface{}{
					"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
					"source":      "Local",
					"instance_id": "${local.instance_id}",
					"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
					"status":      "Normal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
						"source":      "Local",
						"instance_id": acctest.CHECKSET,
						"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
						"status":      "Normal",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"},
			},
			// Re-apply with an unrelated change while status stays Normal; the
			// step's empty follow-up plan asserts no perpetual status drift.
			{
				Config: testAccConfig(map[string]interface{}{
					"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
					"source":      "Local",
					"instance_id": "${local.instance_id}",
					"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
					"status":      "Normal",
					"comment":     "tf-testAccStatusNoDrift-comment",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
						"source":      "Local",
						"instance_id": acctest.CHECKSET,
						"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
						"status":      "Normal",
						"comment":     "tf-testAccStatusNoDrift-comment",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"},
			},
			// A legacy configuration that still pins the server-managed
			// RemoteDNChanged keeps validating (R-COMPAT-01) and must not
			// produce a diff nor leave the collapsed lock state: this step's
			// empty follow-up plan asserts the no-drift guarantee.
			{
				Config: testAccConfig(map[string]interface{}{
					"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
					"source":      "Local",
					"instance_id": "${local.instance_id}",
					"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
					"status":      "RemoteDNChanged",
					"comment":     "tf-testAccStatusNoDrift-comment",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
						"source":      "Local",
						"instance_id": acctest.CHECKSET,
						"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
						"status":      "Normal",
						"comment":     "tf-testAccStatusNoDrift-comment",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"},
			},
			// Unsetting an explicit Normal status must not produce a diff either.
			{
				Config: testAccConfig(map[string]interface{}{
					"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
					"source":      "Local",
					"instance_id": "${local.instance_id}",
					"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
					"comment":     "tf-testAccStatusNoDrift-comment",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_name":   fmt.Sprintf("tf-testAccLocal-%d", rand),
						"source":      "Local",
						"instance_id": acctest.CHECKSET,
						"password":    "tf-testAcc-oAupFqRaH24MdOSrsIKsu3qw",
						"comment":     "tf-testAccStatusNoDrift-comment",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func TestAccAliCloudBastionhostUser_basic1(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_bastionhost_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudBastionhostUserMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return bastionhost.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeBastionhostUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sbastionhostuser%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudBastionhostUserBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"user_name":      fmt.Sprintf("tf-testAccRam-%d", rand),
					"source":         "Ram",
					"instance_id":    "${local.instance_id}",
					"source_user_id": "247823888127488180",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_name":      fmt.Sprintf("tf-testAccRam-%d", rand),
						"source":         "Ram",
						"instance_id":    acctest.CHECKSET,
						"source_user_id": "247823888127488180",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment": "tf-testAccBastionhostUserRam-123456",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment": "tf-testAccBastionhostUserRam-123456",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"email": "tf-testAcc-LmwD6dS7fyO93I@163.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"email": "tf-testAcc-LmwD6dS7fyO93I@163.com",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "tf-testAccBastionhostUserRam-456789",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "tf-testAccBastionhostUserRam-456789",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "CN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "CN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "HK",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "HK",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "MO",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "MO",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "TW",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "TW",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "RU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "RU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "SG",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "SG",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "MY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "MY",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "ID",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "ID",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "DE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "DE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "AU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "AU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "US",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "US",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "AE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "AE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "JP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "JP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "GB",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "GB",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "IN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "IN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "KR",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "KR",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "PH",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "PH",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "CH",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "CH",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "SE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "SE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile": "702345672",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile": "702345672",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Frozen",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Frozen",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment":             "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"email":               "tf-testAcc-75MYawy06OnL4zTD4xdi6n4T@163.com",
					"display_name":        "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"mobile_country_code": "CN",
					"mobile":              "13312345678",
					"password":            "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"status":              "Normal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment":             "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"email":               "tf-testAcc-75MYawy06OnL4zTD4xdi6n4T@163.com",
						"display_name":        "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"mobile_country_code": "CN",
						"mobile":              "13312345678",
						"password":            "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"status":              "Normal",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func TestAccAliCloudBastionhostUser_basic2(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_bastionhost_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudBastionhostUserMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return bastionhost.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeBastionhostUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sbastionhostuser%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudBastionhostUserBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"user_name":      fmt.Sprintf("tf-testAccAD-%d", rand),
					"source":         "AD",
					"instance_id":    "${local.instance_id}",
					"source_user_id": "247823888127488180",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_name":      fmt.Sprintf("tf-testAccAD-%d", rand),
						"source":         "AD",
						"instance_id":    acctest.CHECKSET,
						"source_user_id": "247823888127488180",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment": "tf-testAccBastionhostUserRam-123456",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment": "tf-testAccBastionhostUserRam-123456",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"email": "tf-testAcc-LmwD6dS7fyO93I@163.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"email": "tf-testAcc-LmwD6dS7fyO93I@163.com",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "tf-testAccBastionhostUserRam-456789",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "tf-testAccBastionhostUserRam-456789",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "CN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "CN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "HK",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "HK",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "MO",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "MO",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "TW",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "TW",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "RU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "RU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "SG",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "SG",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "MY",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "MY",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "ID",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "ID",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "DE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "DE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "AU",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "AU",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "US",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "US",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "AE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "AE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "JP",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "JP",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "GB",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "GB",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "IN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "IN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "KR",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "KR",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "PH",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "PH",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "CH",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "CH",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "SE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "SE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile": "702345672",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile": "702345672",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"password": "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"password": "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Frozen",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Frozen",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment":             "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"email":               "tf-testAcc-75MYawy06OnL4zTD4xdi6n4T@163.com",
					"display_name":        "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"mobile_country_code": "CN",
					"mobile":              "13312345678",
					"password":            "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"status":              "Normal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment":             "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"email":               "tf-testAcc-75MYawy06OnL4zTD4xdi6n4T@163.com",
						"display_name":        "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"mobile_country_code": "CN",
						"mobile":              "13312345678",
						"password":            "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"status":              "Normal",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func TestAccAliCloudBastionhostUser_basic3(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	resourceId := "alicloud_bastionhost_user.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudBastionhostUserMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return bastionhost.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeBastionhostUser")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sbastionhostuser%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudBastionhostUserBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"user_name":      fmt.Sprintf("tf-testAccLDAP-%d", rand),
					"source":         "LDAP",
					"instance_id":    "${local.instance_id}",
					"source_user_id": "247823888127488180",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"user_name":      fmt.Sprintf("tf-testAccLDAP-%d", rand),
						"source":         "LDAP",
						"instance_id":    acctest.CHECKSET,
						"source_user_id": "247823888127488180",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment": "tf-testAccBastionhostUserRam-123456",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment": "tf-testAccBastionhostUserRam-123456",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"email": "tf-testAcc-LmwD6dS7fyO93I@163.com",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"email": "tf-testAcc-LmwD6dS7fyO93I@163.com",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"display_name": "tf-testAccBastionhostUserRam-456789",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"display_name": "tf-testAccBastionhostUserRam-456789",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "CN",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "CN",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile_country_code": "SE",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile_country_code": "SE",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"mobile": "702345672",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"mobile": "702345672",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Frozen",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Frozen",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"comment":             "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"email":               "tf-testAcc-75MYawy06OnL4zTD4xdi6n4T@163.com",
					"display_name":        "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"mobile_country_code": "CN",
					"mobile":              "13312345678",
					"password":            "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
					"status":              "Normal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"comment":             "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"email":               "tf-testAcc-75MYawy06OnL4zTD4xdi6n4T@163.com",
						"display_name":        "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"mobile_country_code": "CN",
						"mobile":              "13312345678",
						"password":            "tf-testAcc-2MeAHvjV3LvFsGfUSs73hXaI",
						"status":              "Normal",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true, ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

var AliCloudBastionhostUserMap0 = map[string]string{
	"instance_id":         acctest.CHECKSET,
	"user_id":             acctest.CHECKSET,
	"display_name":        acctest.CHECKSET,
	"mobile_country_code": "",
	"status":              acctest.CHECKSET,
}

func AliCloudBastionhostUserBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}

	data "alicloud_bastionhost_instances" "default" {
	}

	data "alicloud_vpcs" "default" {
  		name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
  		vpc_id = data.alicloud_vpcs.default.ids.0
	}

	resource "alicloud_security_group" "default" {
  		count  = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? 0 : 1
  		vpc_id = data.alicloud_vpcs.default.ids.0
	}

	resource "alicloud_bastionhost_instance" "default" {
  		count              = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? 0 : 1
  		description        = var.name
  		license_code       = "bhah_ent_50_asset"
  		plan_code          = "cloudbastion"
  		storage            = "5"
  		bandwidth          = "5"
  		period             = "1"
  		vswitch_id         = data.alicloud_vswitches.default.ids.0
  		security_group_ids = [alicloud_security_group.default.0.id]
	}

	locals {
  		instance_id = length(data.alicloud_bastionhost_instances.default.ids) > 0 ? data.alicloud_bastionhost_instances.default.ids.0 : alicloud_bastionhost_instance.default.0.id
	}
`, name)
}

func TestUnitAliCloudBastionhostUser(t *testing.T) {
	resourceSchema := bastionhost.ResourceUser()
	dInit, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
	dExisted, _ := schema.InternalMap(resourceSchema.Schema).Data(nil, nil)
	dInit.MarkNewResource()
	attributes := map[string]interface{}{
		"comment":             "CreateBastionhostUserValue",
		"display_name":        "CreateBastionhostUserValue",
		"email":               "CreateBastionhostUserValue",
		"instance_id":         "CreateBastionhostUserValue",
		"mobile_country_code": "CreateBastionhostUserValue",
		"mobile":              "CreateBastionhostUserValue",
		"password":            "CreateBastionhostUserValue",
		"source":              "CreateBastionhostUserValue",
		"user_name":           "CreateBastionhostUserValue",
		"source_user_id":      "CreateBastionhostUserValue",
	}
	for key, value := range attributes {
		err := dInit.Set(key, value)
		assert.Nil(t, err)
		err = dExisted.Set(key, value)
		assert.Nil(t, err)
		if err != nil {
			log.Printf("[ERROR] the field %s setting error", key)
		}
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		// GetUser
		"User": map[string]interface{}{
			"InstanceId":        "CreateBastionhostUserValue",
			"UserId":            "CreateBastionhostUserValue",
			"Comment":           "CreateBastionhostUserValue",
			"DisplayName":       "CreateBastionhostUserValue",
			"Email":             "CreateBastionhostUserValue",
			"Mobile":            "CreateBastionhostUserValue",
			"MobileCountryCode": "CreateBastionhostUserValue",
			"Source":            "CreateBastionhostUserValue",
			"SourceUserId":      "CreateBastionhostUserValue",
			"UserState": []interface{}{
				"CreateBastionhostUserValue",
			},
			"UserName": "CreateBastionhostUserValue",
		},
		"UserId": "CreateBastionhostUserValue",
	}
	CreateMockResponse := map[string]interface{}{
		// CreateUser
		"User": map[string]interface{}{
			"UserId": "CreateBastionhostUserValue",
		},
		"UserId": "CreateBastionhostUserValue",
	}
	ReadMockResponseDiff := map[string]interface{}{}
	failedResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String(errorCode),
			Data:       tea.String(errorCode),
			Message:    tea.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	notFoundResponseMock := func(errorCode string) (map[string]interface{}, error) {
		return nil, errs.GetNotFoundErrorFromString(errs.GetNotFoundMessage("alicloud_bastionhost_user", errorCode))
	}
	successResponseMock := func(operationMockResponse map[string]interface{}) (map[string]interface{}, error) {
		if len(operationMockResponse) > 0 {
			helper.MapMerge(ReadMockResponse, operationMockResponse)
		}
		return ReadMockResponse, nil
	}

	// Create
	t.Run("Create", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewBastionhostClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:    tea.String("loadEndpoint error"),
				Data:    tea.String("loadEndpoint error"),
				Message: tea.String("loadEndpoint error"),
			}
		})
		err := resourceSchema.Create(dInit, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		ReadMockResponseDiff = map[string]interface{}{
			// GetUser Response
			"User": map[string]interface{}{
				"UserId": "CreateBastionhostUserValue",
			},
		}
		errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1 // a counter used to cover retry scenario; the same below
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "CreateUser" {
					switch errorCode {
					case "NonRetryableError":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if retryIndex >= len(errorCodes)-1 {
							successResponseMock(ReadMockResponseDiff)
							return CreateMockResponse, nil
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceSchema.Create(dInit, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			default:
				assert.Nil(t, err)
				dCompare, _ := schema.InternalMap(resourceSchema.Schema).Data(dInit.State(), nil)
				for key, value := range attributes {
					_ = dCompare.Set(key, value)
				}
				assert.Equal(t, dCompare.State().Attributes, dInit.State().Attributes)
			}
			if retryIndex >= len(errorCodes)-1 {
				break
			}
		}
	})

	// Update
	t.Run("Update", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewBastionhostClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:    tea.String("loadEndpoint error"),
				Data:    tea.String("loadEndpoint error"),
				Message: tea.String("loadEndpoint error"),
			}
		})
		err := resourceSchema.Update(dExisted, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		// ModifyUser
		attributesDiff := map[string]interface{}{
			"comment":             "ModifyUserValue",
			"display_name":        "ModifyUserValue",
			"email":               "ModifyUserValue",
			"mobile":              "ModifyUserValue",
			"mobile_country_code": "ModifyUserValue",
			"password":            "ModifyUserValue",
			"source":              "ModifyUserValue",
		}
		diff, err := acctest.NewInstanceDiff("alicloud_bastionhost_user", attributes, attributesDiff, dInit.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(resourceSchema.Schema).Data(dInit.State(), diff)
		ReadMockResponseDiff = map[string]interface{}{
			// GetUser Response
			"User": map[string]interface{}{
				"Comment":           "ModifyUserValue",
				"DisplayName":       "ModifyUserValue",
				"Email":             "ModifyUserValue",
				"Mobile":            "ModifyUserValue",
				"MobileCountryCode": "ModifyUserValue",
				"Password":          "ModifyUserValue",
				"Source":            "ModifyUserValue",
			},
		}
		errorCodes := []string{"NonRetryableError", "Throttling", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "ModifyUser" {
					switch errorCode {
					case "NonRetryableError":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if retryIndex >= len(errorCodes)-1 {
							return successResponseMock(ReadMockResponseDiff)
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceSchema.Update(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			default:
				assert.Nil(t, err)
				dCompare, _ := schema.InternalMap(resourceSchema.Schema).Data(dExisted.State(), nil)
				for key, value := range attributes {
					_ = dCompare.Set(key, value)
				}
				assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
			}
			if retryIndex >= len(errorCodes)-1 {
				break
			}
		}

		// UnlockUsers
		attributesDiff = map[string]interface{}{
			"status": "Normal",
		}
		diff, err = acctest.NewInstanceDiff("alicloud_bastionhost_user", attributes, attributesDiff, dExisted.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(resourceSchema.Schema).Data(dExisted.State(), diff)
		ReadMockResponseDiff = map[string]interface{}{
			// GetUser Response
			"User": map[string]interface{}{
				"UserState": []interface{}{
					"Normal",
				},
			},
		}
		errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "UnlockUsers" {
					switch errorCode {
					case "NonRetryableError":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if retryIndex >= len(errorCodes)-1 {
							return successResponseMock(ReadMockResponseDiff)
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceSchema.Update(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			default:
				assert.Nil(t, err)
				dCompare, _ := schema.InternalMap(resourceSchema.Schema).Data(dExisted.State(), nil)
				for key, value := range attributes {
					_ = dCompare.Set(key, value)
				}
				assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
			}
			if retryIndex >= len(errorCodes)-1 {
				break
			}
		}

		// LockUsers
		attributesDiff = map[string]interface{}{
			"status": "Frozen",
		}
		diff, err = acctest.NewInstanceDiff("alicloud_bastionhost_user", attributes, attributesDiff, dExisted.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(resourceSchema.Schema).Data(dExisted.State(), diff)
		ReadMockResponseDiff = map[string]interface{}{
			// GetUser Response
			"User": map[string]interface{}{
				"UserState": []interface{}{
					"Frozen",
				},
			},
		}
		errorCodes = []string{"NonRetryableError", "Throttling", "nil"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "LockUsers" {
					switch errorCode {
					case "NonRetryableError":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if retryIndex >= len(errorCodes)-1 {
							return successResponseMock(ReadMockResponseDiff)
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceSchema.Update(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			default:
				assert.Nil(t, err)
				dCompare, _ := schema.InternalMap(resourceSchema.Schema).Data(dExisted.State(), nil)
				for key, value := range attributes {
					_ = dCompare.Set(key, value)
				}
				assert.Equal(t, dCompare.State().Attributes, dExisted.State().Attributes)
			}
			if retryIndex >= len(errorCodes)-1 {
				break
			}
		}
	})

	// Read
	t.Run("Read", func(t *testing.T) {
		errorCodes := []string{"NonRetryableError", "Throttling", "nil", "{}"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "GetUser" {
					switch errorCode {
					case "{}":
						return notFoundResponseMock(errorCode)
					case "NonRetryableError":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if errorCodes[retryIndex] == "nil" {
							return ReadMockResponse, nil
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceSchema.Read(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			case "{}":
				assert.Nil(t, err)
			}
		}
	})

	// Delete
	t.Run("Delete", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewBastionhostClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:    tea.String("loadEndpoint error"),
				Data:    tea.String("loadEndpoint error"),
				Message: tea.String("loadEndpoint error"),
			}
		})
		err := resourceSchema.Delete(dExisted, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		attributesDiff := map[string]interface{}{}
		diff, err := acctest.NewInstanceDiff("alicloud_bastionhost_user", attributes, attributesDiff, dInit.State())
		if err != nil {
			t.Error(err)
		}
		dExisted, _ = schema.InternalMap(resourceSchema.Schema).Data(dInit.State(), diff)
		errorCodes := []string{"NonRetryableError", "Throttling", "nil", "OBJECT_NOT_FOUND"}
		for index, errorCode := range errorCodes {
			retryIndex := index - 1
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, action *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
				if *action == "DeleteUser" {
					switch errorCode {
					case "NonRetryableError":
						return failedResponseMock(errorCode)
					default:
						retryIndex++
						if errorCodes[retryIndex] == "nil" {
							ReadMockResponse = map[string]interface{}{}
							return ReadMockResponse, nil
						}
						return failedResponseMock(errorCodes[retryIndex])
					}
				}
				return ReadMockResponse, nil
			})
			err := resourceSchema.Delete(dExisted, rawClient)
			patches.Reset()
			switch errorCode {
			case "NonRetryableError":
				assert.NotNil(t, err)
			case "OBJECT_NOT_FOUND":
				assert.Nil(t, err)
			}
		}
	})
}
