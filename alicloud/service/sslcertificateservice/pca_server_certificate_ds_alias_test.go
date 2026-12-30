package sslcertificateservice_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	config "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Covers the legacy alicloud_cas_server_certificate alias: the alias shares the schema and
// read path with the canonical data source. This companion file gives the alias factory its
// own discoverable TestAcc, while the shared config helper stays in the canonical test file.
func TestAccAliCloudSslCertificatesServicePcaServerCertificateDataSource_alias(t *testing.T) {
	resourceId := "alicloud_ssl_certificates_service_pca_server_certificate.default"
	dataSourceId := "data.alicloud_cas_server_certificate.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccsslservercertds%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
			testAccSkipServerCertificateDataSourceWithoutResource(t)
			parentIdentifier := testAccPcaServerDataSourceAvailableSubCA(t)
			testAccPcaServerDataSourceSetParentIdentifier(t, parentIdentifier)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudSslCertificatesServicePcaServerCertificateDataSourceConfig(name, "alicloud_cas_server_certificate"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceId, "identifier", resourceId, "id"),
					resource.TestCheckResourceAttrPair(dataSourceId, "common_name", resourceId, "common_name"),
					resource.TestCheckResourceAttr(dataSourceId, "certificate_type", "SERVER"),
					resource.TestCheckResourceAttr(dataSourceId, "status", "ISSUE"),
					resource.TestCheckResourceAttrSet(dataSourceId, "certificate"),
				),
			},
		},
	})
}
