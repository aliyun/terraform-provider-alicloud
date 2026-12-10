package apig_test

import (
	"fmt"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudApigPolicyAttachmentsDataSource is the companion coverage of
// data_source_apig_policy_attachments.go: the AccTest that reads the
// alicloud_apig_policy_attachments data source lives next to the data source
// file, like the other APIG data sources in this package. The data-source
// steps of TestAccAliCloudApigPolicyAttachment_dataSource stay in the resource
// test file (removing a TestAcc from a file that still exists is a separate
// AccTest relocation), so this test keeps the read-side coverage the
// registration checker attributes to the data source itself.
func TestAccAliCloudApigPolicyAttachmentsDataSource(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-policy-attachments-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigPolicyAttachmentResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigPolicyAttachmentDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigPolicyAttachmentDataSourceConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.default", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "ids.0", apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.id", apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.policy_id", "alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.gateway_id", "alicloud_apig_gateway.default", "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.environment_id", "alicloud_apig_gateway.default", "environments.0.environment_id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.default", "attachments.0.attach_resource_id", "alicloud_apig_http_api.attachment", "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.default", "attachments.0.attach_resource_type", "HttpApi"),
				),
			},
			{
				Config: testAccApigPolicyAttachmentsDataSourceIdsConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.byIds", "ids.#", "1"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.byIds", "ids.0", apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.byIds", "attachments.0.id", apigPolicyAttachmentResourceId, "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_apig_policy_attachments.byIds", "attachments.0.policy_id", "alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttr("data.alicloud_apig_policy_attachments.byIds", "attachments.0.attach_resource_type", "HttpApi"),
				),
			},
		},
	})
}

// testAccApigPolicyAttachmentsDataSourceIdsConfig keeps the shared dependence
// chain and selects the single attachment through the gateway-scoped read and
// an exact ids filter, complementing the multi-filter step of the resource
// test file with an ids-only selection.
func testAccApigPolicyAttachmentsDataSourceIdsConfig(name string) string {
	return fmt.Sprintf(`
%s

data "alicloud_apig_policy_attachments" "byIds" {
  gateway_id = alicloud_apig_gateway.default.id
  ids        = [alicloud_apig_policy_attachment.default.id]
}
`, testAccApigPolicyAttachmentDependence(name))
}
