---
subcategory: "Certificate Management Service (Original SSL Certificate)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ssl_certificates_service_pca_server_certificate"
description: |-
  Provides a private CA server certificate of the SSL Certificates Service, by its identifier.
---

# alicloud_ssl_certificates_service_pca_server_certificate

This data source provides a private CA server certificate of the SSL Certificates Service by its identifier, including the certificate content, the certificate chain, the subject details and the revocation status. Use [`alicloud_ssl_certificates_service_pca_server_certificate`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/ssl_certificates_service_pca_server_certificate) to issue a server certificate, or [`alicloud_ssl_certificates_service_pca_certificate`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/ssl_certificates_service_pca_certificate) to build the issuing CA hierarchy.

This data source is also registered under the legacy `alicloud_cas_server_certificate` alias; the schema is identical.

-> **NOTE:** Available since v2.7.0.

## Example Usage

```terraform
# The identifier of an existing server certificate, issued for example by the
# alicloud_ssl_certificates_service_pca_server_certificate resource of the same family.
variable "server_certificate_id" {
  type = string
}

data "alicloud_ssl_certificates_service_pca_server_certificate" "default" {
  identifier = var.server_certificate_id
}
```

## Argument Reference

The following arguments are supported:

* `identifier` - (Required, String) The identifier of the server certificate. This data source only reads certificates whose type is `SERVER`; a `CLIENT` certificate fails the read with an explicit error.

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `id` - (String) The identifier of the server certificate, same as `identifier`.
* `parent_identifier` - (String) The identifier of the private sub CA that issued the certificate.
* `common_name` - (String) The common name of the certificate.
* `status` - (String) The status of the certificate: `ISSUE` for normally issued, `REVOKE` for revoked.
* `certificate_status` - (String) The revocation status reported by `DescribeClientCertificateStatus`: `good`, `revoked`, or `unknown`. The attribute is unset only when the supplementary status record is not found or its list is empty; any other status query or response parsing failure fails the read.
* `serial_number` - (String) The serial number of the certificate.
* `certificate` - (String) The content of the certificate, in PEM format.
* `certificate_chain` - (String) The certificate chain, in PEM format.
* `subject_dn` - (String) The distinguished name of the certificate subject.
* `sans` - (String) The SAN extensions of the certificate, as the JSON array string reported by the API.
* `algorithm` - (String) The key algorithm of the certificate, in `<algorithm>_<key size>` format, e.g. `RSA_2048`.
* `key_size` - (Int) The key size of the certificate, in bits.
* `sign_algorithm` - (String) The signature algorithm of the certificate, e.g. `SHA256WITHRSA`.
* `before_date` - (Int) The issue date of the certificate, as a unix timestamp in milliseconds.
* `after_date` - (Int) The expiry date of the certificate, as a unix timestamp in milliseconds.
* `days` - (Int) The validity of the certificate, in days.
* `certificate_type` - (String) The type of the certificate; `SERVER` for this family.
* `organization` - (String) The organization name of the certificate subject.
* `organization_unit` - (String) The organization unit name of the certificate subject.
* `country_code` - (String) The country code of the certificate subject.
* `state` - (String) The province or state of the certificate subject.
* `locality` - (String) The city of the certificate subject.
* `sha2` - (String) The SHA256 fingerprint of the certificate.
* `md5` - (String) The MD5 fingerprint of the certificate.
* `custom_identifier` - (String) The custom identifier of the certificate.
* `resource_group_id` - (String) The resource group the certificate belongs to.
* `tags` - (Map) The tags of the certificate.
