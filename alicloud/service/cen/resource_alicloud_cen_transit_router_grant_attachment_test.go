package cen_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cen"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudCENTransitRouterGrantAttachment_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router_grant_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCenTransitRouterGrantAttachmentMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenTransitRouterGrantAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%scentransitroutergrantattachment%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCenTransitRouterGrantAttachmentBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			testAccCENTransitRouterGrantAttachmentUnsetEnv(t, "ALICLOUD_ACCOUNT_ID", "ALIBABA_CLOUD_ACCOUNT_ID")
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"order_type":    "PayByCenOwner",
					"instance_id":   "${data.alicloud_vpcs.default.ids.0}",
					"cen_owner_id":  "${data.alicloud_account.default.id}",
					"cen_id":        "${alicloud_cen_instance.default.id}",
					"instance_type": "VPC",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_type":    "PayByCenOwner",
						"instance_id":   acctest.CHECKSET,
						"cen_owner_id":  acctest.CHECKSET,
						"cen_id":        acctest.CHECKSET,
						"instance_type": "VPC",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "child_instance_owner_id", "data.alicloud_account.default", "id"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"order_type": "PayByResourceOwner",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_type": "PayByResourceOwner",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "child_instance_owner_id", "data.alicloud_account.default", "id"),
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

// TestAccAliCloudCENTransitRouterGrantAttachment_crossAccountOrderType covers
// the cross-account variant where the Grant is owned by account B (the VPC
// owner) and authorizes account A's CEN. It exercises order_type updates on
// the Grant itself — the authorizing account's knob that the consuming
// attachment inherits.
func TestAccAliCloudCENTransitRouterGrantAttachment_crossAccountOrderType(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC is not set")
	}
	testAccPreCheckCENTransitRouterGrantAttachmentCrossAccount(t)
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router_grant_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCenTransitRouterGrantAttachmentMap0)
	providerFactories, factoryProviders := cenGrantAttachmentCrossAccountProviderFactories()
	// The Grant resource lives in account B (TerraformTest): describe with B.
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		client := cenCrossAccountClientByAK(*factoryProviders, sharedCENCrossAccountCreds.testAK)
		if client == nil {
			return cen.NewCbnService(nil)
		}
		return cen.NewCbnService(client)
	}, "DescribeCenTransitRouterGrantAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%scentrgrantx%d", acctest.DefaultRegionToTest, rand)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() {},
		ProviderFactories: providerFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCENTransitRouterGrantAttachmentCrossAccountConfig(name, "PayByCenOwner"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_type":    "PayByCenOwner",
						"instance_type": "VPC",
					}),
					resource.TestCheckResourceAttr(resourceId, "child_instance_owner_id", sharedCENCrossAccountCreds.testAccountId),
					testAccCheckCENTransitRouterGrantAttachmentChildInstanceOwner(resourceId),
				),
			},
			{
				Config: testAccCENTransitRouterGrantAttachmentCrossAccountConfig(name, "PayByResourceOwner"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_type": "PayByResourceOwner",
					}),
					resource.TestCheckResourceAttr(resourceId, "child_instance_owner_id", sharedCENCrossAccountCreds.testAccountId),
					testAccCheckCENTransitRouterGrantAttachmentChildInstanceOwner(resourceId),
				),
			},
			// ImportState intentionally omitted (see VPN cross-account test).
		},
	})
}

// TestAccAliCloudCENTransitRouterGrantAttachment_accountIdOverride covers the
// case where provider account_id is set to a value that does not match the
// credentials: child_instance_owner_id must follow the caller identity of the
// credentials instead of the configured value.
func TestAccAliCloudCENTransitRouterGrantAttachment_accountIdOverride(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC is not set")
	}
	callerAccountId := testAccPreCheckCENTransitRouterGrantAttachmentCallerAccount(t)
	var v map[string]interface{}
	resourceId := "alicloud_cen_transit_router_grant_attachment.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCenTransitRouterGrantAttachmentMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cen.NewCbnService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCenTransitRouterGrantAttachment")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	name := fmt.Sprintf("tf-testacc%scentrgrantaccid%d", acctest.DefaultRegionToTest, rand)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() {},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccCENTransitRouterGrantAttachmentAccountIdOverrideConfig(name, callerAccountId),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"order_type":    "PayByCenOwner",
						"instance_type": "VPC",
					}),
					resource.TestCheckResourceAttr("data.alicloud_account.configured", "id", cenGrantAttachmentConfiguredAccountId),
					resource.TestCheckResourceAttr(resourceId, "child_instance_owner_id", callerAccountId),
				),
			},
		},
	})
}

const cenGrantAttachmentConfiguredAccountId = "1234567890123456"

func testAccPreCheckCENTransitRouterGrantAttachmentCallerAccount(t *testing.T) string {
	t.Helper()
	region := testAccCENTransitRouterGrantAttachmentRegion(t)
	testAccCENTransitRouterGrantAttachmentUnsetEnv(t, "ALICLOUD_ACCOUNT_ID", "ALIBABA_CLOUD_ACCOUNT_ID")
	ak := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY"))
	sk := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY"))
	if ak == "" || sk == "" {
		t.Fatal("ALICLOUD_ACCESS_KEY and ALICLOUD_SECRET_KEY must be set to resolve the caller account")
	}
	return testAccCENCrossAccountAccountId(t, region, ak, sk)
}

func testAccCENTransitRouterGrantAttachmentAccountIdOverrideConfig(name, callerAccountId string) string {
	return fmt.Sprintf(`
variable "name" {
  default = %q
}

provider "alicloud" {
  account_id = %q
}

data "alicloud_account" "configured" {
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
  description       = "account id override regression test"
}

resource "alicloud_cen_transit_router_grant_attachment" "default" {
  instance_type = "VPC"
  instance_id   = alicloud_vpc.default.id
  cen_owner_id  = %q
  cen_id        = alicloud_cen_instance.default.id
  order_type    = "PayByCenOwner"
}
`, name, cenGrantAttachmentConfiguredAccountId, callerAccountId)
}

func testAccCENTransitRouterGrantAttachmentCrossAccountConfig(name, orderType string) string {
	return fmt.Sprintf(`
variable "name" {
  default = %q
}
%s

# --- Account B: VPC to be granted ---
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

# --- Account A: CEN instance receiving the grant ---
resource "alicloud_cen_instance" "default" {
  provider          = alicloudalt
  cen_instance_name = var.name
  description       = "cross-account grant attachment test"
}

# --- Account B: the grant itself (resource under test) ---
resource "alicloud_cen_transit_router_grant_attachment" "default" {
  instance_type = "VPC"
  instance_id   = alicloud_vpc.default.id
  cen_owner_id  = %q
  cen_id        = alicloud_cen_instance.default.id
  order_type    = %q
}
`, name, cenGrantAttachmentCrossAccountProviderBlocks(), sharedCENCrossAccountCreds.utAccountId, orderType)
}

func cenGrantAttachmentCrossAccountProviderBlocks() string {
	creds := sharedCENCrossAccountCreds
	return fmt.Sprintf(`
provider "alicloud" {
  access_key = %q
  secret_key = %q
}

provider "%s" {
  access_key = %q
  secret_key = %q
}
`, creds.testAK, creds.testSK, acctest.ProviderNameAlicloudAlt, creds.utAK, creds.utSK)
}

func cenGrantAttachmentCrossAccountProviderFactories() (map[string]func() (*schema.Provider, error), *[]*schema.Provider) {
	var providers []*schema.Provider
	factories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			providers = append(providers, acctest.Provider)
			return acctest.Provider, nil
		},
		acctest.ProviderNameAlicloudAlt: func() (*schema.Provider, error) {
			p := sdkv2.Provider()
			providers = append(providers, p)
			return p, nil
		},
	}
	return factories, &providers
}

var AlicloudCenTransitRouterGrantAttachmentMap0 = map[string]string{}

func testAccPreCheckCENTransitRouterGrantAttachmentCrossAccount(t *testing.T) {
	t.Helper()
	cenOwnerAK := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_1"))
	cenOwnerSK := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_1"))
	resourceOwnerAK := strings.TrimSpace(os.Getenv("ALICLOUD_ACCESS_KEY_2"))
	resourceOwnerSK := strings.TrimSpace(os.Getenv("ALICLOUD_SECRET_KEY_2"))
	if cenOwnerAK == "" || cenOwnerSK == "" || resourceOwnerAK == "" || resourceOwnerSK == "" {
		testAccPreCheckCENCrossAccount(t)
	} else {
		sharedCENCrossAccountCreds = cenCrossAccountCreds{
			utAK: cenOwnerAK, utSK: cenOwnerSK,
			testAK: resourceOwnerAK, testSK: resourceOwnerSK,
		}
	}
	region := testAccCENTransitRouterGrantAttachmentRegion(t)
	testAccCENTransitRouterGrantAttachmentUnsetEnv(t,
		"ALICLOUD_ACCESS_KEY", "ALICLOUD_SECRET_KEY",
		"ALIBABA_CLOUD_ACCESS_KEY_ID", "ALIBABA_CLOUD_ACCESS_KEY_SECRET",
		"ALICLOUD_CLI_ACCESS_KEY", "ALICLOUD_CLI_SECRET_KEY",
		"ALICLOUD_ACCOUNT_ID", "ALIBABA_CLOUD_ACCOUNT_ID",
	)
	cenOwnerAccountId := testAccCENCrossAccountAccountId(t, region, sharedCENCrossAccountCreds.utAK, sharedCENCrossAccountCreds.utSK)
	resourceOwnerAccountId := testAccCENCrossAccountAccountId(t, region, sharedCENCrossAccountCreds.testAK, sharedCENCrossAccountCreds.testSK)
	if cenOwnerAccountId == resourceOwnerAccountId {
		t.Fatalf("the CEN owner and the resource owner credentials must belong to different accounts, both resolve to %s", cenOwnerAccountId)
	}
	sharedCENCrossAccountCreds.utAccountId = cenOwnerAccountId
	sharedCENCrossAccountCreds.testAccountId = resourceOwnerAccountId
}

func testAccCENTransitRouterGrantAttachmentRegion(t *testing.T) string {
	t.Helper()
	region := strings.TrimSpace(os.Getenv("ALICLOUD_REGION"))
	if region == "" {
		region = "cn-beijing"
		os.Setenv("ALICLOUD_REGION", region)
		t.Cleanup(func() {
			_ = os.Unsetenv("ALICLOUD_REGION")
		})
	}
	previous := acctest.DefaultRegionToTest
	acctest.DefaultRegionToTest = region
	t.Cleanup(func() {
		acctest.DefaultRegionToTest = previous
	})
	return region
}

func testAccCENTransitRouterGrantAttachmentUnsetEnv(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		name := name
		original, present := os.LookupEnv(name)
		if !present {
			continue
		}
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("unset %s: %s", name, err)
		}
		t.Cleanup(func() {
			_ = os.Setenv(name, original)
		})
	}
}

func testAccCENCrossAccountAccountId(t *testing.T, region, ak, sk string) string {
	t.Helper()
	stsClient, err := sdk.NewClientWithAccessKey(region, ak, sk)
	if err != nil {
		t.Fatalf("failed to build STS client: %s", err)
	}
	request := requests.NewCommonRequest()
	request.Method = requests.POST
	request.Scheme = "https"
	request.Domain = "sts.aliyuncs.com"
	request.Version = "2015-04-01"
	request.Product = "Sts"
	request.ApiName = "GetCallerIdentity"
	response, err := stsClient.ProcessCommonRequest(request)
	if err != nil {
		t.Fatalf("failed to derive account id via STS GetCallerIdentity: %s", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(response.GetHttpContentString()), &result); err != nil {
		t.Fatalf("failed to parse STS GetCallerIdentity response: %s", err)
	}
	accountId := strings.TrimSpace(fmt.Sprint(result["AccountId"]))
	if accountId == "" || accountId == "<nil>" {
		t.Fatal("STS GetCallerIdentity returned an empty AccountId")
	}
	return accountId
}

func testAccCheckCENTransitRouterGrantAttachmentChildInstanceOwner(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		childInstanceOwnerId := rs.Primary.Attributes["child_instance_owner_id"]
		cenOwnerId := rs.Primary.Attributes["cen_owner_id"]
		if childInstanceOwnerId == "" {
			return fmt.Errorf("%s: child_instance_owner_id is not set", resourceId)
		}
		if childInstanceOwnerId == cenOwnerId {
			return fmt.Errorf("%s: child_instance_owner_id (%s) must be the network instance owner account and differ from cen_owner_id (%s)", resourceId, childInstanceOwnerId, cenOwnerId)
		}
		return nil
	}
}

func AlicloudCenTransitRouterGrantAttachmentBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_account" "default" {
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
  description       = "test for transit router grant attachment"
}

`, name)
}
