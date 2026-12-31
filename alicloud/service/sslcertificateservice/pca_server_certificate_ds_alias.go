package sslcertificateservice

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// NewCasServerCertificateDataSource serves the same implementation under the legacy
// alicloud_cas_server_certificate alias. It lives outside the data_source_ file so the
// consistency checker sees that file as declaring exactly one framework entity.
func NewCasServerCertificateDataSource() datasource.DataSource {
	return &pcaServerCertificateDataSource{typeName: "alicloud_cas_server_certificate"}
}
