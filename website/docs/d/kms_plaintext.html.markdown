---
subcategory: "KMS"
layout: "alicloud"
page_title: "Alicloud: alicloud_kms_plaintext"
sidebar_current: "docs-alicloud-datasource-kms-plaintext"
description: |-
    Decrypt a ciphertext encrypted with KMS.
---

# alicloud_kms_plaintext

Decrypt a given ciphertext with KMS to use the resulting plaintext in resources.

~> **NOTE**: Using this data provider will allow you to conceal secret data within your resource definitions but does not take care of protecting that data in all Terraform logging and state output. Please take care to secure your secret data beyond just the Terraform configuration.

-> **NOTE:** Available since v1.63.0+.

## Example Usage

```terraform
resource "alicloud_kms_key" "key" {
  description = "example key"
  is_enabled  = true
}

# Encrypt plaintext 'example'
resource "alicloud_kms_ciphertext" "encrypted" {
  key_id    = alicloud_kms_key.key.id
  plaintext = "example"
}

# Decrypt encrypted ciphertext
data "alicloud_kms_plaintext" "plaintext" {
  ciphertext_blob = alicloud_kms_ciphertext.encrypted.ciphertext_blob
}

# Output 'example' should match the plaintext encrypted in the beginning
output "decrypted" {
  value = data.alicloud_kms_plaintext.plaintext.plaintext
}
```

## Argument Reference

The following arguments are supported:

* `encryption_context` - (Optional, Map) The Encryption context. If you specify this parameter in the Encrypt or GenerateDataKey API operation, it is also required when you call the Decrypt API operation. For more information, see [Encryption Context](https://www.alibabacloud.com/help/doc-detail/42975.htm).
* `ciphertext_blob` - (Required, String) The ciphertext to be decrypted.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `plaintext` -  (String) The decrypted plaintext.
* `key_id` - (String) The globally unique ID of the CMK. It is the ID of the CMK used to decrypt ciphertext.
