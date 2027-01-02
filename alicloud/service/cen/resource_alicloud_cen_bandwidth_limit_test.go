package cen_test

import (
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cbn"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cen"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
)

func init() {
	resource.AddTestSweepers("alicloud_cen_bandwidth_limit", &resource.Sweeper{
		Name: "alicloud_cen_bandwidth_limit",
		F:    testSweepCenBandwidthLimit,
	})
}

func testSweepCenBandwidthLimit(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*client.AliyunClient)
	cbnService := cen.NewCbnService(client)
	cenService := cen.NewCenService(client)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
	}

	var insts []cbn.CenInterRegionBandwidthLimit
	request := cbn.CreateDescribeCenInterRegionBandwidthLimitsRequest()
	request.RegionId = client.RegionId
	request.PageSize = requests.NewInteger(helper.PageSizeLarge)
	request.PageNumber = requests.NewInteger(1)
	for {
		raw, err := client.WithCbnClient(func(cenClient *cbn.Client) (interface{}, error) {
			return cenClient.DescribeCenInterRegionBandwidthLimits(request)
		})
		if err != nil {
			return fmt.Errorf("Error retrieving CEN InterRegionBandwidthLimits: %s", err)
		}
		response, _ := raw.(*cbn.DescribeCenInterRegionBandwidthLimitsResponse)
		if len(response.CenInterRegionBandwidthLimits.CenInterRegionBandwidthLimit) < 1 {
			break
		}
		insts = append(insts, response.CenInterRegionBandwidthLimits.CenInterRegionBandwidthLimit...)

		if len(response.CenInterRegionBandwidthLimits.CenInterRegionBandwidthLimit) < helper.PageSizeLarge {
			break
		}

		page, err := helper.GetNextpageNumber(request.PageNumber)
		if err != nil {
			return err
		}
		request.PageNumber = page
	}

	for _, v := range insts {
		cen, err := cbnService.DescribeCenInstance(v.CenId)
		if err != nil {
			log.Printf("[ERROR] Failed to describe cen instance, error: %#v", err)
			continue
		}
		name := fmt.Sprint(cen["Name"])
		id := fmt.Sprint(cen["CenId"])
		skip := true
		if !sweep.SweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping CEN bandwidth limit: %s (%s)", name, id)
				continue
			}
		}
		err = retry.Retry(1*time.Minute, func() *retry.RetryError {
			err := cenService.SetCenInterRegionBandwidthLimit(id, v.LocalRegionId, v.OppositeRegionId, 0)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"InvalidOperation.CenInstanceStatus"}) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			log.Printf("[ERROR] Failed to SetCenInterRegionBandwidthLimit (%s (%s)): %s", name, id, err)
		}
	}
	return nil
}

func SkipTestAccAlicloudCenBandwidthLimit_basic(t *testing.T) {
	var v cbn.CenInterRegionBandwidthLimit
	resourceId := "alicloud_cen_bandwidth_limit.default"
	var providers []*schema.Provider
	providerFactories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			p := acctest.Provider
			providers = append(providers, p)
			return p, nil
		},
	}
	ra := acctest.ResourceAttrInit(resourceId, cenBandwidthLimitMap)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, config.CenNoSkipRegions)
		},

		// module name
		ProviderFactories: providerFactories,
		CheckDestroy:      testAccCheckCenBandwidthLimitDestroyWithProviders(&providers),
		Steps: []resource.TestStep{
			{
				Config: testAccCenBandwidthLimitCreateConfig(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenBandwidthLimitExistsWithProviders(resourceId, &v, &providers),
					testAccCheck(nil),
				),
			},
			{
				Config: testAccCenBandwidthLimitNumberConfig(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenBandwidthLimitExistsWithProviders(resourceId, &v, &providers),
					testAccCheck(map[string]string{
						"bandwidth_limit": "3",
					}),
				),
			},
		},
	})
}

// Skip this testcase because of the account cannot purchase non-internal products.
func SkipTestAccAlicloudCenBandwidthLimit_multi(t *testing.T) {
	var v cbn.CenInterRegionBandwidthLimit
	resourceId := "alicloud_cen_bandwidth_limit.default"
	var providers []*schema.Provider
	providerFactories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			p := acctest.Provider
			providers = append(providers, p)
			return p, nil
		},
	}
	ra := acctest.ResourceAttrInit(resourceId, cenBandwidthLimitMultiMap)
	rand := tfacctest.RandIntRange(1000000, 9999999)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			acctest.PreCheckWithRegions(t, true, config.CenNoSkipRegions)
		},

		// module name
		ProviderFactories: providerFactories,
		CheckDestroy:      testAccCheckCenBandwidthLimitDestroyWithProviders(&providers),
		Steps: []resource.TestStep{
			{
				Config: testAccCenBandwidthLimitMultiConfig(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenBandwidthLimitExistsWithProviders(resourceId, &v, &providers),
					testAccCheck(nil),
				),
			},
		},
	})
}

var cenBandwidthLimitMap = map[string]string{
	"instance_id":     acctest.CHECKSET,
	"region_ids.#":    "2",
	"bandwidth_limit": "5",
}

var cenBandwidthLimitMultiMap = map[string]string{
	"instance_id":     acctest.CHECKSET,
	"region_ids.#":    "2",
	"bandwidth_limit": "2",
}

func testAccCenBandwidthLimitCreateConfig(rand int) string {
	return fmt.Sprintf(`
variable "name"{
    default = "tf-testAcc%sCenBandwidthLimitConfig-%d"
}

provider "alicloud" {
    alias = "fra"
    region = "eu-central-1"
}

provider "alicloud" {
    alias = "sh"
    region = "cn-shanghai"
}

data "alicloud_vpcs" "default" {
	provider = "alicloud.fra"
	name_regex = "^default-NODELETING$"
}

data "alicloud_vpcs" "default1" {
	provider = "alicloud.sh"
	name_regex = "^default-NODELETING$"
}

resource "alicloud_cen_instance" "default" {
     name = "${var.name}"
     description = "tf-testAccCenBandwidthLimitConfigDescription"
}

resource "alicloud_cen_bandwidth_package" "default" {
	name = "${var.name}"
    bandwidth = 5
    geographic_region_ids = [
		"Europe",
		"China"]
}

resource "alicloud_cen_bandwidth_package_attachment" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    bandwidth_package_id = "${alicloud_cen_bandwidth_package.default.id}"
}

resource "alicloud_cen_instance_attachment" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = "${data.alicloud_vpcs.default.ids.0}"
    child_instance_type = "VPC"
    child_instance_region_id = "eu-central-1"
}

resource "alicloud_cen_instance_attachment" "default1" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = "${data.alicloud_vpcs.default1.ids.0}"
    child_instance_type = "VPC"
    child_instance_region_id = "cn-shanghai"
}

resource "alicloud_cen_bandwidth_limit" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    region_ids = [
        "eu-central-1",
        "cn-shanghai"]
     bandwidth_limit = 5
     depends_on = [
        "alicloud_cen_bandwidth_package_attachment.default",
        "alicloud_cen_instance_attachment.default",
        "alicloud_cen_instance_attachment.default1"]
}
`, acctest.DefaultRegionToTest, rand)
}

func testAccCenBandwidthLimitNumberConfig(rand int) string {
	return fmt.Sprintf(`
variable "name"{
    default = "tf-testAcc%sCenBandwidthLimitConfig-%d"
}

provider "alicloud" {
    alias = "fra"
    region = "eu-central-1"
}

provider "alicloud" {
    alias = "sh"
    region = "cn-shanghai"
}

data "alicloud_vpcs" "default" {
	provider = "alicloud.fra"
	name_regex = "^default-NODELETING$"
}

data "alicloud_vpcs" "default1" {
	provider = "alicloud.sh"
	name_regex = "^default-NODELETING$"
}

resource "alicloud_cen_instance" "default" {
     name = "${var.name}"
     description = "tf-testAccCenBandwidthLimitConfigDescription"
}

resource "alicloud_cen_bandwidth_package" "default" {
	name = "${var.name}"
    bandwidth = 5
    geographic_region_ids = [
		"Europe",
		"China"]
}

resource "alicloud_cen_bandwidth_package_attachment" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    bandwidth_package_id = "${alicloud_cen_bandwidth_package.default.id}"
}

resource "alicloud_cen_instance_attachment" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = "${data.alicloud_vpcs.default.ids.0}"
    child_instance_type = "VPC"
    child_instance_region_id = "eu-central-1"
}

resource "alicloud_cen_instance_attachment" "default1" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = "${data.alicloud_vpcs.default1.ids.0}"
    child_instance_type = "VPC"
    child_instance_region_id = "cn-shanghai"
}

resource "alicloud_cen_bandwidth_limit" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    region_ids = [
        "eu-central-1",
        "cn-shanghai"]
     bandwidth_limit = 3
     depends_on = [
        "alicloud_cen_bandwidth_package_attachment.default",
        "alicloud_cen_instance_attachment.default",
        "alicloud_cen_instance_attachment.default1"]
}
`, acctest.DefaultRegionToTest, rand)
}

func testAccCenBandwidthLimitMultiConfig(rand int) string {
	return fmt.Sprintf(`
variable "name"{
    default = "tf-testAcc%sCenBandwidthLimitMulti-%d"
}

provider "alicloud" {
    alias = "fra"
    region = "eu-central-1"
}

provider "alicloud" {
  alias = "sh"
  region = "cn-shanghai"
}

provider "alicloud" {
  alias = "hz"
  region = "cn-hangzhou"
}


data "alicloud_vpcs" "default" {
	provider = "alicloud.fra"
	name_regex = "^default-NODELETING$"
}

data "alicloud_vpcs" "default1" {
	provider = "alicloud.sh"
	name_regex = "^default-NODELETING$"
}

data "alicloud_vpcs" "default2" {
	provider = "alicloud.hz"
	name_regex = "default-NODELETING"
}



resource "alicloud_cen_instance" "default" {
    name = "${var.name}"
}

resource "alicloud_cen_bandwidth_package" "default" {
    name = "${var.name}"
    bandwidth = 5
    geographic_region_ids = [
		"Europe",
		"China"]
}

resource "alicloud_cen_bandwidth_package_attachment" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    bandwidth_package_id = "${alicloud_cen_bandwidth_package.default.id}"
}

resource "alicloud_cen_instance_attachment" "default" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = "${data.alicloud_vpcs.default.ids.0}"
    child_instance_type = "VPC"
    child_instance_region_id = "eu-central-1"
}

resource "alicloud_cen_instance_attachment" "default1" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = "${data.alicloud_vpcs.default1.ids.0}"
    child_instance_type = "VPC"
    child_instance_region_id = "cn-shanghai"
}

resource "alicloud_cen_instance_attachment" "default2" {
    instance_id = "${alicloud_cen_instance.default.id}"
    child_instance_id = "${data.alicloud_vpcs.default2.ids.0}"
    child_instance_type = "VPC"
    child_instance_region_id = "cn-hangzhou"
}

resource "alicloud_cen_bandwidth_limit" "default" {
	provider = "alicloud.fra"
    instance_id = "${alicloud_cen_instance.default.id}"
    region_ids = [
        "eu-central-1",
        "cn-shanghai"]
     bandwidth_limit = 2
     depends_on = [
        "alicloud_cen_bandwidth_package_attachment.default",
        "alicloud_cen_instance_attachment.default",
        "alicloud_cen_instance_attachment.default1"]
}

resource "alicloud_cen_bandwidth_limit" "default1" {
	provider = "alicloud.fra"
    instance_id = "${alicloud_cen_instance.default.id}"
    region_ids = [
        "eu-central-1",
        "cn-hangzhou"]
     bandwidth_limit = 3
     depends_on = [
        "alicloud_cen_bandwidth_package_attachment.default",
        "alicloud_cen_instance_attachment.default",
        "alicloud_cen_instance_attachment.default2"]
}
`, acctest.DefaultRegionToTest, rand)
}

func testAccCheckCenBandwidthLimitExistsWithProviders(n string, cenBwpLimit *cbn.CenInterRegionBandwidthLimit, providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No CEN bandwidth limit ID is set")
		}
		for _, provider := range *providers {
			// Ignore if Meta is empty, this can happen for validation providers
			if provider.Meta() == nil {
				continue
			}

			client := provider.Meta().(*client.AliyunClient)
			cenService := cen.NewCenService(client)

			instance, err := cenService.DescribeCenBandwidthLimit(rs.Primary.ID)
			if err != nil {
				return err
			}

			*cenBwpLimit = instance
			return nil
		}
		return fmt.Errorf("Cen bandwidth not found")
	}
}

func testAccCheckCenBandwidthLimitDestroyWithProviders(providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, provider := range *providers {
			if provider.Meta() == nil {
				continue
			}
			if err := testAccCheckCenBandwidthLimitDestroyWithProvider(s, provider); err != nil {
				return err
			}
		}
		return nil
	}
}

func testAccCheckCenBandwidthLimitDestroyWithProvider(s *terraform.State, provider *schema.Provider) error {
	client := provider.Meta().(*client.AliyunClient)
	cenService := cen.NewCenService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cen_bandwidth_limit" {
			continue
		}

		instance, err := cenService.DescribeCenBandwidthLimit(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return err
		} else {
			return fmt.Errorf("CEN Bandwidth Limit still exist, CEN ID %s localRegionId %s oppositeRegionId %s",
				instance.CenId, instance.LocalRegionId, instance.OppositeRegionId)
		}
	}

	return nil
}

var cenBandwidthLimitBasicMap = map[string]string{
	"instance_id":        acctest.CHECKSET,
	"region_ids.#":       "2",
	"bandwidth_limit":    "4",
	"local_region_id":    acctest.CHECKSET,
	"opposite_region_id": acctest.CHECKSET,
}

func TestAccAliCloudCenBandwidthLimit_basic(t *testing.T) {
	acctest.CheckoutSupportedRegions(t, true, config.TestSalveRegions)
	var v cbn.CenInterRegionBandwidthLimit
	resourceId := "alicloud_cen_bandwidth_limit.default"
	var providers []*schema.Provider
	alternateFactories := acctest.SDKProviderFactoriesAlternate()
	providerFactories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			p := acctest.Provider
			providers = append(providers, p)
			return p, nil
		},
		acctest.ProviderNameAlicloudAlt: alternateFactories[acctest.ProviderNameAlicloudAlt],
	}
	ra := acctest.ResourceAttrInit(resourceId, cenBandwidthLimitBasicMap)
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccCenBandwidthLimit-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccCenBandwidthLimitDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
		},

		ProviderFactories: providerFactories,
		CheckDestroy:      testAccCheckCenBandwidthLimitDestroyWithProviders(&providers),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_id":     "${alicloud_cen_bandwidth_package_attachment.default.instance_id}",
					"region_ids":      []string{"${alicloud_cen_instance_attachment.hz.child_instance_region_id}", "${alicloud_cen_instance_attachment.bj.child_instance_region_id}"},
					"bandwidth_limit": "4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenBandwidthLimitExistsWithProviders(resourceId, &v, &providers),
					testAccCheck(nil),
					testAccCheckCenBandwidthLimitAttributes(resourceId, &v),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateIdFunc: testAccCenBandwidthLimitReversedId(resourceId),
				ImportStateCheck:  testAccCheckCenBandwidthLimitImportState("4"),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: testAccCenBandwidthLimitReversedId(resourceId),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"bandwidth_limit": "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCenBandwidthLimitExistsWithProviders(resourceId, &v, &providers),
					testAccCheck(map[string]string{
						"bandwidth_limit": "3",
					}),
					testAccCheckCenBandwidthLimitAttributes(resourceId, &v),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_ids": []string{"cn-hangzhou", "cn-shanghai"},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func testAccCenBandwidthLimitDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

%s

data "alicloud_vpcs" "hz" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vpcs" "bj" {
  provider   = alicloudalt
  name_regex = "^default-NODELETING$"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
}

resource "alicloud_cen_bandwidth_package" "default" {
  bandwidth                  = 5
  cen_bandwidth_package_name = var.name
  geographic_region_a_id     = "China"
  geographic_region_b_id     = "China"
  payment_type               = "PostPaid"
}

resource "alicloud_cen_bandwidth_package_attachment" "default" {
  instance_id          = alicloud_cen_instance.default.id
  bandwidth_package_id = alicloud_cen_bandwidth_package.default.id
}

resource "alicloud_cen_instance_attachment" "hz" {
  instance_id              = alicloud_cen_instance.default.id
  child_instance_id        = data.alicloud_vpcs.hz.ids.0
  child_instance_type      = "VPC"
  child_instance_region_id = "cn-hangzhou"
}

resource "alicloud_cen_instance_attachment" "bj" {
  instance_id              = alicloud_cen_instance.default.id
  child_instance_id        = data.alicloud_vpcs.bj.ids.0
  child_instance_type      = "VPC"
  child_instance_region_id = "cn-beijing"
}
`, name, acctest.ConfigAlternateRegionProvider("cn-beijing"))
}

func testAccCheckCenBandwidthLimitAttributes(n string, v *cbn.CenInterRegionBandwidthLimit) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}
		attrs := rs.Primary.Attributes
		local := attrs["local_region_id"]
		opposite := attrs["opposite_region_id"]
		if local == "" || opposite == "" {
			return fmt.Errorf("expected non-empty local_region_id and opposite_region_id, got %q and %q", local, opposite)
		}
		if local != v.LocalRegionId || opposite != v.OppositeRegionId {
			return fmt.Errorf("state local_region_id/opposite_region_id (%s/%s) do not match Describe result (%s/%s)", local, opposite, v.LocalRegionId, v.OppositeRegionId)
		}
		regionIds := map[string]bool{}
		for key, value := range attrs {
			if strings.HasPrefix(key, "region_ids.") && key != "region_ids.#" {
				regionIds[value] = true
			}
		}
		if len(regionIds) != 2 || !regionIds[local] || !regionIds[opposite] {
			return fmt.Errorf("region_ids %v does not equal the local/opposite region pair %s/%s", regionIds, local, opposite)
		}
		return nil
	}
}

func testAccCenBandwidthLimitReversedId(resourceId string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceId)
		}
		parts := strings.Split(rs.Primary.ID, ":")
		if len(parts) != 3 {
			return "", fmt.Errorf("unexpected cen bandwidth limit id: %s", rs.Primary.ID)
		}
		return fmt.Sprintf("%s:%s:%s", parts[0], parts[2], parts[1]), nil
	}
}

func testAccCheckCenBandwidthLimitImportState(expectedBandwidthLimit string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected 1 imported resource state, got %d", len(states))
		}
		attrs := states[0].Attributes
		local := attrs["local_region_id"]
		opposite := attrs["opposite_region_id"]
		if local == "" || opposite == "" {
			return fmt.Errorf("expected local_region_id and opposite_region_id to be backfilled after import, got %q and %q", local, opposite)
		}
		if !((local == "cn-hangzhou" && opposite == "cn-beijing") || (local == "cn-beijing" && opposite == "cn-hangzhou")) {
			return fmt.Errorf("unexpected imported local_region_id/opposite_region_id %q/%q", local, opposite)
		}
		if attrs["instance_id"] == "" || attrs["bandwidth_limit"] != expectedBandwidthLimit {
			return fmt.Errorf("unexpected imported instance_id=%q bandwidth_limit=%q", attrs["instance_id"], attrs["bandwidth_limit"])
		}
		if !strings.HasSuffix(states[0].ID, ":cn-hangzhou:cn-beijing") {
			return fmt.Errorf("expected import to carry the reversed region order, got id %q", states[0].ID)
		}
		return nil
	}
}
