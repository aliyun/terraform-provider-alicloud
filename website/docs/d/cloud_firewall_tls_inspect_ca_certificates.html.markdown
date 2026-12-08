---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_tls_inspect_ca_certificates"
sidebar_current: "docs-alicloud-datasource-cloud-firewall-tls-inspect-ca-certificates"
description: |-
  Provides a list of Cloud Firewall Tls Inspect Ca Certificate owned by an Alibaba Cloud account.
---

# alicloud_cloud_firewall_tls_inspect_ca_certificates

This data source provides Cloud Firewall Tls Inspect Ca Certificate available to the user.[What is Tls Inspect Ca Certificate](https://next.api.alibabacloud.com/document/Cloudfw/2017-12-07/GetTlsInspectCertificateDownloadUrl)

-> **NOTE:** Available since v1.262.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_cloud_firewall_tls_inspect_ca_certificate" "default" {
}

data "alicloud_cloud_firewall_tls_inspect_ca_certificates" "default" {
  ids = ["${alicloud_cloud_firewall_tls_inspect_ca_certificate.default.id}"]
}

output "alicloud_cloud_firewall_tls_inspect_ca_certificate_example_id" {
  value = data.alicloud_cloud_firewall_tls_inspect_ca_certificates.default.certificates.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ca_cert_id` - (Optional, String) CA certificate ID
* `page_number` - (Optional) Current page number.
* `page_size` - (Optional) Number of records per page.
* `ids` - (Optional, Computed, List) A list of Tls Inspect Ca Certificate IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Tls Inspect Ca Certificate IDs.
* `certificates` - A list of Tls Inspect Ca Certificate Entries.

---

### `certificates`

The certificates supports the following attributes:

* `ca_cert_id` - (String) CA certificate ID
* `id` - (String) The ID of the resource supplied above.
