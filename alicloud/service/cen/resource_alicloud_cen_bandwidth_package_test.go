package cen_test

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cbn"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cen"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_cen_bandwidth_package", &resource.Sweeper{
		Name: "alicloud_cen_bandwidth_package",
		F:    testSweepCenBandwidthPackage,
		Dependencies: []string{
			"alicloud_cen_bandwidth_limit",
		},
	})
}

func testSweepCenBandwidthPackage(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	var insts []cbn.CenBandwidthPackage
	request := cbn.CreateDescribeCenBandwidthPackagesRequest()
	request.RegionId = client.RegionId
	request.PageSize = requests.NewInteger(helper.PageSizeLarge)
	request.PageNumber = requests.NewInteger(1)

	for {
		var raw interface{}
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			raw, err = client.WithCbnClient(func(cbnClient *cbn.Client) (interface{}, error) {
				return cbnClient.DescribeCenBandwidthPackages(request)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{errs.ThrottlingUser}) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] Failed to retrieving CEN Bandwidth Package: %s", err)
			break
		}
		response, _ := raw.(*cbn.DescribeCenBandwidthPackagesResponse)
		if len(response.CenBandwidthPackages.CenBandwidthPackage) < 1 {
			break
		}
		insts = append(insts, response.CenBandwidthPackages.CenBandwidthPackage...)

		if len(response.CenBandwidthPackages.CenBandwidthPackage) < helper.PageSizeLarge {
			break
		}

		if page, err := helper.GetNextpageNumber(request.PageNumber); err != nil {
			return err
		} else {
			request.PageNumber = page
		}
	}

	sweeped := false
	for _, v := range insts {
		name := v.Name
		id := v.CenBandwidthPackageId
		skip := true
		if !sweep.SweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping CEN bandwidth package: %s (%s)", name, id)
				continue
			}
		}
		sweeped = true
		if v.Status == string(cen.InUse) {
			log.Printf("[INFO] Deleting CEN bandwidth package attachment: %s (%s)", name, id)
			request := cbn.CreateUnassociateCenBandwidthPackageRequest()
			request.CenId = v.CenIds.CenId[0]
			request.CenBandwidthPackageId = id
			_, err := client.WithCbnClient(func(cbnClient *cbn.Client) (interface{}, error) {
				return cbnClient.UnassociateCenBandwidthPackage(request)
			})
			if err != nil {
				log.Printf("[ERROR] Failed to Unassociate CEN bandwidth package (%s (%s)): %s", name, id, err)
			}
		}
		log.Printf("[INFO] Deleting CEN bandwidth package: %s (%s)", name, id)
		request := cbn.CreateDeleteCenBandwidthPackageRequest()
		request.CenBandwidthPackageId = id
		_, err := client.WithCbnClient(func(cbnClient *cbn.Client) (interface{}, error) {
			return cbnClient.DeleteCenBandwidthPackage(request)
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete CEN bandwidth package (%s (%s)): %s", name, id, err)
		}
	}
	if sweeped {
		// Waiting 5 seconds to eusure these instances have been deleted.
		time.Sleep(5 * time.Second)
	}
	return nil
}

// Skip this testcase because of the account cannot purchase non-internal products.
func SkipTestAccAlicloudCenBandwidthPackage_basic(t *testing.T) {
	var cenBwp cbn.CenBandwidthPackage

	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, cenBandwidthPackageBasicMap)

	serviceFunc := func() interface{} {
		return cen.NewCenService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &cenBwp, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, config.CenNoSkipRegions)
		},
		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":             "5",
					"geographic_region_ids": []string{"China", "China"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":               "5",
						"geographic_region_ids.#": "1",
					}),
					testAccCheckCenBandwidthPackageRegionId(&cenBwp, "China", "China"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand),
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth": "10",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": "10",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"geographic_region_ids": []string{"China", "Asia-Pacific"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"geographic_region_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":             "5",
					"geographic_region_ids": []string{"China", "Asia-Pacific"},
					"name":                  fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(cenBandwidthPackageBasicMap),
				),
			},
		},
	})
}

// Skip this testcase because of the account cannot purchase non-internal products.
func SkipTestAccAliCloudCenBandwidthPackage_multi(t *testing.T) {
	var cenBwp cbn.CenBandwidthPackage

	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, cenBandwidthPackageBasicMap)

	serviceFunc := func() interface{} {
		return cen.NewCenService(acctest.Provider.Meta().(*client.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &cenBwp, serviceFunc)

	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_multi)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, config.CenNoSkipRegions)
		},
		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":             "5",
					"geographic_region_ids": []string{"China", "Asia-Pacific"},
					"name":                  fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(cenBandwidthPackageBasicMap),
				),
			},
		},
	})
}

func TestAccAliCloudCenBandwidthPackage_upgrade(t *testing.T) {
	var v cbn.CenBandwidthPackage
	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenBandwidthPackage")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_upgrade)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":              "5",
					"geographic_region_a_id": "China",
					"geographic_region_b_id": "China",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":              "5",
						"geographic_region_a_id": "China",
						"geographic_region_b_id": "China",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_renew", "auto_renew_duration"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth": "2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cen_bandwidth_package_name": "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cen_bandwidth_package_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "${var.name}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":              "5",
					"geographic_region_a_id": "China",
					"geographic_region_b_id": "China",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":              "5",
						"geographic_region_a_id": "China",
						"geographic_region_b_id": "China",
					}),
				),
			},
		},
	})
}

func TestAccAliCloudCenBandwidthPackage_southAmerica(t *testing.T) {
	var v cbn.CenBandwidthPackage
	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenBandwidthPackage")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_upgrade)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			// Cross-continent CEN bandwidth packages (e.g. South-America<->China) can only be
			// purchased on International accounts; Domestic accounts return ParameterIllegal.BandwidthPackage.
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
		},

		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":              "2",
					"geographic_region_a_id": "South-America",
					"geographic_region_b_id": "China",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":              "2",
						"geographic_region_a_id": "South-America",
						"geographic_region_b_id": "China",
					}),
					testAccCheckCenBandwidthPackageRegionId(&v, "South-America", "China"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_renew", "auto_renew_duration"},
			},
		},
	})
}

func TestAccAliCloudCenBandwidthPackage_basic1(t *testing.T) {
	var v cbn.CenBandwidthPackage
	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenBandwidthPackage")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_upgrade)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":                  "5",
					"geographic_region_ids":      []string{"China", "China"},
					"cen_bandwidth_package_name": "${var.name}",
					"payment_type":               "PrePaid",
					"period":                     "1",
					"auto_renew":                 "true",
					"auto_renew_duration":        "3",
					"tags": map[string]interface{}{
						"Created": "Tf",
						"For":     "TestAcc",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":                  "5",
						"geographic_region_ids.#":    "1",
						"cen_bandwidth_package_name": name,
						"payment_type":               "PrePaid",
						"period":                     "1",
						"auto_renew":                 "true",
						"auto_renew_duration":        "3",
						"tags.Created":               "Tf",
						"tags.For":                   "TestAcc",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_renew", "auto_renew_duration"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]interface{}{
						"Created": "Tf",
						"Name":    "TestAccUpdate",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.Created": "Tf",
						"tags.Name":    "TestAccUpdate",
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
		},
	})
}

func TestAccAliCloudCenBandwidthPackage_basic2(t *testing.T) {
	var v cbn.CenBandwidthPackage
	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenBandwidthPackage")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_upgrade)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":             "5",
					"geographic_region_ids": []string{"China", "China"},
					"name":                  "${var.name}",
					"charge_type":           "PrePaid",
					"period":                "1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":               "5",
						"geographic_region_ids.#": "1",
						"name":                    name,
						"charge_type":             "PrePaid",
						"period":                  "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_renew", "auto_renew_duration"},
			},
		},
	})
}

func TestAccAliCloudCenBandwidthPackage_basic3(t *testing.T) {
	var v cbn.CenBandwidthPackage
	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenBandwidthPackage")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_upgrade)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":                  "5",
					"geographic_region_ids":      []string{"China", "China"},
					"cen_bandwidth_package_name": "${var.name}",
					"payment_type":               "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":                  "5",
						"geographic_region_ids.#":    "1",
						"cen_bandwidth_package_name": name,
						"payment_type":               "PostPaid",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_renew", "auto_renew_duration"},
			},
		},
	})
}

func TestAccAliCloudCenBandwidthPackage_basic4(t *testing.T) {
	var v cbn.CenBandwidthPackage
	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenBandwidthPackage")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_upgrade)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":             "5",
					"geographic_region_ids": []string{"China", "China"},
					"name":                  "${var.name}",
					"charge_type":           "PostPaid",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":               "5",
						"geographic_region_ids.#": "1",
						"name":                    name,
						"charge_type":             "PostPaid",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_renew", "auto_renew_duration"},
			},
		},
	})
}

func TestAccAliCloudCenBandwidthPackage_basic5(t *testing.T) {
	var v cbn.CenBandwidthPackage
	resourceId := "alicloud_cen_bandwidth_package.default"
	ra := acctest.ResourceAttrInit(resourceId, nil)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenBandwidthPackage")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_upgrade)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":                  "5",
					"geographic_region_ids":      []string{"China", "China"},
					"cen_bandwidth_package_name": "${var.name}",
					"payment_type":               "PrePaid",
					"period":                     "1",
					"auto_renew":                 "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"bandwidth":                  "5",
						"geographic_region_ids.#":    "1",
						"cen_bandwidth_package_name": name,
						"payment_type":               "PrePaid",
						"period":                     "1",
						"auto_renew":                 "true",
						"auto_renew_duration":        "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_renew", "auto_renew_duration"},
			},
		},
	})
}

func TestAccAliCloudCenBandwidthPackage_autoRenewDurationInvalid(t *testing.T) {
	resourceId := "alicloud_cen_bandwidth_package.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCen%sBandwidthPackage-%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, resourceCenBandwidthPackageConfigDependence_upgrade)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth":              "5",
					"geographic_region_a_id": "China",
					"geographic_region_b_id": "China",
					"payment_type":           "PrePaid",
					"period":                 "1",
					"auto_renew":             "true",
					"auto_renew_duration":    "0",
				}),
				ExpectError: regexp.MustCompile(`expected auto_renew_duration to be in the range \(1 - 12\), got 0`),
			},
		},
	})
}

var cenBandwidthPackageBasicMap = map[string]string{
	"bandwidth": "5",
}

func resourceCenBandwidthPackageConfigDependence(name string) string {
	return ""
}

func resourceCenBandwidthPackageConfigDependence_multi(name string) string {
	return fmt.Sprintf(`
resource "alicloud_cen_bandwidth_package" "default1" {
    name = "%s-multi"
    bandwidth = 5
    geographic_region_ids = [
		"China",
		"China"]
}
`, name)
}

func testAccCheckCenBandwidthPackageRegionId(cenBwp *cbn.CenBandwidthPackage, regionAId string, regionBId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		responseRegionAId := cen.ConvertGeographicRegionAIdResponse(cenBwp.GeographicRegionAId)
		responseRegionBId := cen.ConvertGeographicRegionBIdResponse(cenBwp.GeographicRegionBId)
		if (responseRegionAId == regionAId && responseRegionBId == regionBId) ||
			(responseRegionAId == regionBId && responseRegionBId == regionAId) {
			return nil
		} else {
			return fmt.Errorf("CEN Bandwidth Package %s geographic region ID error", cenBwp.CenBandwidthPackageId)
		}
	}
}

func resourceCenBandwidthPackageConfigDependence_upgrade(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}`, name)
}
