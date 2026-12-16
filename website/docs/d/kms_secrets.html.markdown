---
subcategory: "KMS"
layout: "alicloud"
page_title: "Alicloud: alicloud_kms_secrets"
sidebar_current: "docs-alicloud-datasource-kms-secrets"
description: |-
  Provides a list of available KMS Secrets.
---

# alicloud_kms_secrets

This data source provides a list of KMS Secrets in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.86.0.

## Example Usage

```terraform
# Declare the data source
data "alicloud_kms_secrets" "kms_secrets_ds" {
  fetch_tags = true
  name_regex = "name_regex"
  tags = {
    "k-aa" = "v-aa",
    "k-bb" = "v-bb"
  }
}

output "first_secret_id" {
  value = try(data.alicloud_kms_secrets.kms_secrets_ds.secrets[0].id, null)
}
```

## Argument Reference

The following arguments are supported:

* `fetch_tags` - (Optional, Bool) Whether to include the predetermined resource tag in the return value. Default to `false`.
* `ids` - (Optional, Computed, List) A list of KMS Secret ids. The value is same as KMS `secret_name`.
* `name_regex` - (Optional, String) A regex string to filter the results by the KMS `secret_name`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `tags` - (Optional, Map) A mapping of tags to assign to the resource, and can be used to filter secrets.
* `dkms_instance_id` - (Optional, String, Available since v2.7.0) Filter the results by the ID of the KMS instance (dedicated KMS). It is sent as the `DKMSInstanceId` filter key of the API [ListSecrets](https://www.alibabacloud.com/help/en/key-management-service/latest/listsecrets).
* `secret_type` - (Optional, String, Available since v2.7.0) Filter the results by the type of the secret. It is sent as the `SecretType` filter key of the API [ListSecrets](https://www.alibabacloud.com/help/en/key-management-service/latest/listsecrets). Valid values: `Generic`, `Rds`, `Redis`, `RAMCredentials`, `ECS`, `PolarDB`.
* `filters` - (Optional, String, Available since v1.124.0) The secret filter. The filter consists of one or more key-value pairs.
  More details see API [ListSecrets](https://www.alibabacloud.com/help/en/key-management-service/latest/listsecrets).
  A `filters` entry whose `Key` is `DKMSInstanceId` or `SecretType` is replaced by the `dkms_instance_id` or `secret_type` argument, so the merged filter never carries two entries for one key; the merged filter is limited to 10 entries and an error is returned otherwise.
* `enable_details` - (Optional, Bool, Available since v1.124.0) Default to `false`. Set it to true can output more details.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` -  (List) A list of Kms Secret ids. The value is same as KMS `secret_name`.
* `names` -  (List) A list of KMS Secret names.
* `secrets` - A list of KMS Secrets.

---

### `secrets`

The secrets supports the following attributes:

* `id` - (String) ID of the Kms Secret. The value is same as KMS `secret_name`.
* `secret_name` - (String) Name of the KMS Secret.
* `planned_delete_time` - (String) Schedule deletion time.
* `arn` - (String, Available since v1.124.0) A mapping of tags to assign to the resource.
* `description` - (String, Available since v1.124.0)  The description of the secret.
* `encryption_key_id` - (String, Available since v1.124.0)  The ID of the KMS CMK that is used to encrypt the secret value.
* `secret_data` - (String, Available since v1.124.0)  The value of the secret that you want to create.
* `secret_data_type` - (String, Available since v1.124.0)  The type of the secret data value.
* `secret_type` - (String, Available since v1.124.0)  The type of the secret.
* `version_id` - (String, Available since v1.124.0)  The version number of the initial version.
* `version_stages` - (List, Available since v1.124.0)  The stage labels that mark the new secret version.
* `tags` - (Map) A mapping of tags to assign to the resource.
