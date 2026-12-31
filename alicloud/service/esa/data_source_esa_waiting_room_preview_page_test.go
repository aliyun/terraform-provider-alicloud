package esa_test

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudEsaWaitingRoomPreviewPageDataSource_basic(t *testing.T) {
	resourceId := "data.alicloud_esa_waiting_room_preview_page.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	pageHtml := fmt.Sprintf("<html><body>tf-testacc-waiting-room-preview-%d</body></html>", rand)
	otherPageHtml := fmt.Sprintf("<html><body>tf-testacc-waiting-room-preview-%d-alt</body></html>", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "alicloud_esa_waiting_room_preview_page" "default" {
  custom_page_html = base64encode("%s")
}
`, pageHtml),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttr(resourceId, "custom_page_html", base64.StdEncoding.EncodeToString([]byte(pageHtml))),
					resource.TestCheckResourceAttrSet(resourceId, "page_url"),
					resource.TestMatchResourceAttr(resourceId, "page_url", regexp.MustCompile(`^https?://`)),
				),
			},
			{
				Config: fmt.Sprintf(`
data "alicloud_esa_waiting_room_preview_page" "default" {
  custom_page_html = base64encode("%s")
}
`, otherPageHtml),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttr(resourceId, "custom_page_html", base64.StdEncoding.EncodeToString([]byte(otherPageHtml))),
					resource.TestCheckResourceAttrSet(resourceId, "page_url"),
					resource.TestMatchResourceAttr(resourceId, "page_url", regexp.MustCompile(`^https?://`)),
				),
			},
			{
				Config: `
data "alicloud_esa_waiting_room_preview_page" "default" {
  custom_page_html = "not-base64!!!"
}
`,
				ExpectError: regexp.MustCompile(`InvalidParameter|The specified parameter is invalid`),
			},
		},
	})
}
