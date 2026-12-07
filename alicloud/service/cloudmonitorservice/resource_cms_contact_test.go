package cloudmonitorservice_test

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const cmsContactResourceId = "alicloud_cms_contact.default"

func init() {
	resource.AddTestSweepers("alicloud_cms_contact", &resource.Sweeper{
		Name: "alicloud_cms_contact",
		F:    testSweepCmsContact,
	})
}

func testSweepCmsContact(region string) error {
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)
	service := cloudmonitorservice.NewCmsServiceV2(client)

	prefixes := []string{
		"tf-testacc",
		"tf_testacc",
		"terraform-example",
	}

	contacts, err := service.DescribeCmsContacts(context.Background())
	if err != nil {
		return fmt.Errorf("describing CMS contacts failed: %s", err)
	}
	for _, object := range contacts {
		name, _ := object["name"].(string)
		id, _ := object["contactId"].(string)
		skip := true
		if !sweep.SweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping CMS contact: %s ", name)
				continue
			}
		}
		log.Printf("[INFO] delete CMS contact: %s ", name)
		if err := service.DeleteCmsContactWithId(context.Background(), id); err != nil {
			log.Printf("[ERROR] Failed to delete CMS contact (%s): %s", name, err)
		}
	}
	return nil
}

// TestAccAliCloudCmsContact_basic covers the create, update, import and
// data-source read lifecycles of a CMS 2.0 contact. The first step configures
// every writable attribute; the PlanOnly steps after each apply prove the
// read-back converges, in particular that the workspace ListContacts reports
// for the unconfigured attribute is adopted into the state without forcing a
// replacement. The later update steps clear the IM bindings and the phone
// channel while the email channel remains, so the contact always keeps at
// least one notification channel. The tail steps set the phone channel out of
// band while the state does not track it, then prove a subsequent update keeps
// the stored channel instead of silently clearing it.
func TestAccAliCloudCmsContact_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccCmsContact%d", rand)
	updatedName := fmt.Sprintf("%s-updated", name)
	email := fmt.Sprintf("tf-testacc-cms-contact-%d@example.com", rand)
	updatedEmail := fmt.Sprintf("tf-testacc-cms-contact-%d-updated@example.com", rand)
	phone := fmt.Sprintf("138%08d", rand)
	outOfBandPhone := fmt.Sprintf("139%08d", rand)
	keptName := fmt.Sprintf("%s-kept", updatedName)
	dingIM := `{
  DING = "tf-testacc-ding"
}`
	weixinIM := `{
  WEIXIN = "tf-testacc-weixin"
}`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// IDRefreshName is intentionally omitted: the tail steps write the
		// phone channel out of band inside a step's Check, so the ID-only
		// refresh equivalence probe IDRefreshName triggers after the step
		// would report that intentional server-side change as drift. The
		// read-back convergence is covered by the PlanOnly steps and the
		// ID-only read by the import steps.
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsContactDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccCmsContactConfig(name, email, phone, "0086", "en_US", dingIM),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactResourceId, "name", name),
					resource.TestCheckResourceAttr(cmsContactResourceId, "email", email),
					resource.TestCheckResourceAttr(cmsContactResourceId, "phone", phone),
					resource.TestCheckResourceAttr(cmsContactResourceId, "phone_code", "0086"),
					resource.TestCheckResourceAttr(cmsContactResourceId, "lang", "en_US"),
					resource.TestCheckResourceAttr(cmsContactResourceId, "im_user_ids.%", "1"),
					resource.TestCheckResourceAttr(cmsContactResourceId, "im_user_ids.DING", "tf-testacc-ding"),
					resource.TestCheckResourceAttrSet(cmsContactResourceId, "id"),
					resource.TestCheckResourceAttrSet(cmsContactResourceId, "contact_id"),
				),
			},
			{
				// Convergence: the plan must stay empty after the read-back, so
				// the workspace the API echoes is adopted into the state without
				// forcing a replacement when the attribute is not configured.
				Config:   testAccCmsContactConfig(name, email, phone, "0086", "en_US", dingIM),
				PlanOnly: true,
			},
			{
				ResourceName:      cmsContactResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The sensitive contact channels are not reconciled from the
				// API — the configured value is authoritative — so the
				// imported state keeps them null and the verify comparison
				// skips them.
				ImportStateVerifyIgnore: []string{"email", "im_user_ids", "phone", "phone_code"},
			},
			{
				Config: testAccCmsContactConfig(updatedName, updatedEmail, phone, "0086", "zh_CN", "{}"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactResourceId, "name", updatedName),
					resource.TestCheckResourceAttr(cmsContactResourceId, "email", updatedEmail),
					resource.TestCheckResourceAttr(cmsContactResourceId, "phone", phone),
					resource.TestCheckResourceAttr(cmsContactResourceId, "lang", "zh_CN"),
					resource.TestCheckResourceAttr(cmsContactResourceId, "im_user_ids.%", "0"),
				),
			},
			{
				// The renamed contact with cleared IM bindings is importable in
				// that state too; the sensitive channels stay null in the
				// imported state because they are not reconciled from the API.
				ResourceName:            cmsContactResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"email", "im_user_ids", "phone", "phone_code"},
			},
			{
				// Convergence: clearing the IM bindings with an empty map must
				// not leave a permanent diff.
				Config:   testAccCmsContactConfig(updatedName, updatedEmail, phone, "0086", "zh_CN", "{}"),
				PlanOnly: true,
			},
			{
				// phone and phone_code are omitted from the config, so the
				// update sends an explicit empty string to clear both channels
				// and the read-back keeps the planned null.
				Config: testAccCmsContactConfig(updatedName, updatedEmail, "", "", "zh_CN", weixinIM),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(cmsContactResourceId, "phone"),
					resource.TestCheckNoResourceAttr(cmsContactResourceId, "phone_code"),
					resource.TestCheckResourceAttr(cmsContactResourceId, "im_user_ids.%", "1"),
					resource.TestCheckResourceAttr(cmsContactResourceId, "im_user_ids.WEIXIN", "tf-testacc-weixin"),
				),
			},
			{
				// Convergence: removing the phone channel must not leave a
				// permanent diff.
				Config:   testAccCmsContactConfig(updatedName, updatedEmail, "", "", "zh_CN", weixinIM),
				PlanOnly: true,
			},
			{
				// The phone channel is set out of band, the way a console edit
				// or an imported contact looks: the state keeps the channel
				// null while the server carries a value.
				Config: testAccCmsContactConfig(updatedName, updatedEmail, "", "", "zh_CN", weixinIM),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCmsContactSetServerPhone(outOfBandPhone),
				),
			},
			{
				// The update must keep the out-of-band phone: the state never
				// tracked the channel, so the request omits it instead of
				// clearing it. Renaming the contact gives the update another
				// member to send, so the request is not empty.
				Config: testAccCmsContactConfig(keptName, updatedEmail, "", "", "zh_CN", weixinIM),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactResourceId, "name", keptName),
					testAccCheckCmsContactServerChannel("phone", outOfBandPhone),
				),
			},
			{
				ResourceName:      cmsContactResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// The channels cleared and rebound by the previous steps stay
				// null in the imported state because the sensitive channels
				// are not reconciled from the API.
				ImportStateVerifyIgnore: []string{"email", "im_user_ids", "phone", "phone_code"},
			},
		},
	})
}

// TestAccAliCloudCmsContact_disappear checks the plan stays empty after the
// contact is removed outside of Terraform.
func TestAccAliCloudCmsContact_disappear(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccCmsContactDisp%d", rand)
	email := fmt.Sprintf("tf-testacc-cms-contact-disp-%d@example.com", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// IDRefreshName is intentionally omitted: the step's Check deletes
		// the contact out of band, so the ID-only refresh probe that
		// IDRefreshName triggers after the steps would fail with "Resource
		// gone!" before the next step can validate the replacement plan.
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckCmsContactDestroy,
		Steps: []resource.TestStep{
			{
				// The Check deletes the contact out of band, so the refresh
				// after the step already sees it gone and the plan reports a
				// replacement.
				Config:             testAccCmsContactConfig(name, email, "", "", "en_US", ""),
				ExpectNonEmptyPlan: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(cmsContactResourceId, "name", name),
					testAccCmsContactDisappearTestHelper,
				),
			},
			{
				Config:             testAccCmsContactConfig(name, email, "", "", "en_US", ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// testAccCmsContactDisappearTestHelper deletes the contact out of band so the
// next plan must report a replacement.
func testAccCmsContactDisappearTestHelper(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cms_contact" {
			continue
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		if err := cloudmonitorservice.NewCmsServiceV2(client).DeleteCmsContactWithId(context.Background(), rs.Primary.ID); err != nil {
			return err
		}
	}
	return nil
}

// testAccCheckCmsContactSetServerPhone writes the phone channel directly
// through UpdateContact, the way the console or any out-of-band editor would,
// so the Terraform state does not track the value.
func testAccCheckCmsContactSetServerPhone(phone string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[cmsContactResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", cmsContactResourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		body := map[string]interface{}{
			"name":  rs.Primary.Attributes["name"],
			"phone": phone,
		}
		path := fmt.Sprintf("/contact/%s", url.PathEscape(rs.Primary.ID))
		if _, err := client.RoaPatch("Cms", "2024-03-30", path, nil, nil, body, false); err != nil {
			return fmt.Errorf("setting the server-side phone of contact %s failed: %s", rs.Primary.ID, err)
		}
		return nil
	}
}

// testAccCheckCmsContactServerChannel asserts the channel the API reports for
// the contact, so a step can prove an update kept a stored channel the state
// does not track.
func testAccCheckCmsContactServerChannel(key, expected string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[cmsContactResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", cmsContactResourceId)
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		object, err := cloudmonitorservice.NewCmsServiceV2(client).DescribeCmsContactWithId(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("describing CMS contact %s failed: %s", rs.Primary.ID, err)
		}
		actual, _ := object[key].(string)
		if actual != expected {
			return fmt.Errorf("server-side %s of contact %s is %q, expected %q", key, rs.Primary.ID, actual, expected)
		}
		return nil
	}
}

func testAccCheckCmsContactDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	service := cloudmonitorservice.NewCmsServiceV2(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_cms_contact" {
			continue
		}
		object, err := service.DescribeCmsContactWithId(context.Background(), rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("describing CMS contact %s failed: %s", rs.Primary.ID, err)
		}
		if object != nil {
			return fmt.Errorf("CMS contact %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func testAccCmsContactConfig(name, email, phone, phoneCode, lang, imUserIds string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_cms_contact" "default" {
  name  = var.name
  email = "%s"
%s%s%s%s}
`, name, email,
		testAccCmsContactOptionalAttr("phone", phone),
		testAccCmsContactOptionalAttr("phone_code", phoneCode),
		testAccCmsContactOptionalAttr("lang", lang),
		testAccCmsContactImUserIdsAttr(imUserIds),
	)
}

func testAccCmsContactImUserIdsAttr(imUserIds string) string {
	if strings.TrimSpace(imUserIds) == "" {
		return ""
	}
	return fmt.Sprintf("  im_user_ids = %s\n", imUserIds)
}

func testAccCmsContactOptionalAttr(key, value string) string {
	if value == "" {
		return ""
	}
	return fmt.Sprintf("  %s = \"%s\"\n", key, value)
}
