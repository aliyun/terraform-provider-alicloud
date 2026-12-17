---
subcategory: "Certificate Management Service (Original SSL Certificate)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ssl_certificates_service_pca_certificate_private_key"
sidebar_current: "docs-alicloud-datasource-ssl-certificates-service-pca-certificate-private-key"
description: |-
  Provides the encrypted private key of a private CA client or server certificate, re-encrypted with the given password.
---

# alicloud_ssl_certificates_service_pca_certificate_private_key

This data source exports the private key of a private CA client or server certificate. The private key is returned as an encrypted PEM block (`-----BEGIN ENCRYPTED PRIVATE KEY-----`) protected by the password you supply in `encrypted_code`; it is decrypted on the service side and re-encrypted with that password before delivery.

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** `encrypted_code` and `encrypted_data` are sensitive and never rendered in plans or logs. The password can contain English letters, digits and special characters such as `` , . + - _ # ``, `!` and `@` (the API documents the character set with examples rather than a closed list) and is limited to 32 bytes. Values with leading or trailing whitespace — for example a password read from a secret system with a trailing newline — are rejected locally before the call, because the service does not trim them. If you forget the password, the encrypted private key cannot be decrypted; call the API again with a new password instead.

-> **NOTE:** `encrypted_code` is persisted in the Terraform state together with `encrypted_data`. Keep the state file as protected as the exported private key itself: anyone who can read the state and the password can recover the private key. If that does not fit your threat model, prefer a system-generated CSR (a certificate requested with a CSR keeps the private key on your side) or rotate the exported password after use.

-> **NOTE:** The API answers `NotFound` for certificates of the `END_ENTITY` type and `OperationDenied.NotSupport` for some certificates covered by the isolation policy; both surface as errors, because neither produces an exportable key. Certificates with a private key are `CLIENT` or `SERVER` certificates; filter them with `ListClientCertificate` by `CertificateType` when unsure.

## Example Usage

```terraform
variable "certificate_identifier" {
  type        = string
  description = "The identifier of an existing exportable CLIENT or SERVER certificate. The certificate is only read and is not managed by this example."
}

variable "encrypted_code" {
  type        = string
  sensitive   = true
  description = "The password used to encrypt the exported private key. Marked sensitive so it never lands in plan output or the example as plain text."
}

data "alicloud_ssl_certificates_service_pca_certificate_private_key" "default" {
  identifier     = var.certificate_identifier
  encrypted_code = var.encrypted_code
}
```

## Argument Reference

The following arguments are supported:

* `identifier` - (Required, String) The identifier of the client or server certificate whose private key is exported.
* `encrypted_code` - (Required, Sensitive, String) The password used to encrypt the private key. Up to 32 bytes of English letters, digits and special characters such as `` , . + - _ # ``, `!` and `@`.
* `resource_group_id` - (Optional, String) The resource group of the certificate. Only needed when the certificate belongs to a specific resource group.

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `id` - (String) The identifier of the certificate, same as `identifier`.
* `encrypted_data` - (Sensitive, String) The encrypted private key, in `-----BEGIN ENCRYPTED PRIVATE KEY-----` PEM format.
