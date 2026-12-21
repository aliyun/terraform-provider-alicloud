---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_data_storages"
description: |-
  Provides the Threat Detection Data Storage configurations of the current Alibaba Cloud account.
---

# alicloud_threat_detection_data_storages

Provides the Threat Detection Data Storage configurations of the current Alibaba Cloud account.

The log storage configuration is account-level and singleton, so the data source returns exactly one entry when the account has configured log storage. The data source calls `GetDataStorage` and is read-only. It returns an empty `data_storages` list both when a successful response has an empty `DataStorageRegionId` and when the API reports `InvalidDataStorage.NotFound`; other API errors are returned.

For information about Threat Detection Data Storage and how to use it, see [What is Data Storage](https://next.api.aliyun.com/document/cloud-siem/2024-12-12/GetDataStorage).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** Threat Detection (Security Center) must be activated for the account before the log storage configuration can be read. Configure the provider region as the Threat Detection data management center: `cn-hangzhou` for assets in mainland China or `ap-southeast-1` for overseas assets. This is distinct from the `data_storage_region_id` where logs are stored.

-> **NOTE:** The multi-account delivery attributes (`multi_account_delivery_enabled`, `configuration_version`, `target_project`) are null when `GetDataStorage` does not return the `DeliverySettings` block; the remaining log storage attributes are still returned in that case.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_data_storages" "default" {}

output "data_storage_region_id" {
  value = data.alicloud_threat_detection_data_storages.default.data_storages.0.data_storage_region_id
}
```

## Argument Reference

The following arguments are supported:

This data source has no configurable arguments.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source. It equals the Threat Detection data management center region of the provider configuration: `cn-hangzhou` for mainland China assets or `ap-southeast-1` for overseas assets.
* `data_storages` - (List) A list of log storage configurations of the current account. It is empty when the account has not configured log storage. See [`data_storages`](#data_storages) below.

---

### `data_storages`

* `data_storage_region_id` - (String) The region where logs are stored, returned by `GetDataStorage`.
* `log_project` - (String) The Log Service project that stores the logs, returned by `GetDataStorage`.
* `multi_account_delivery_enabled` - (Bool) Whether centralized delivery from member accounts to the current account is enabled, returned from the `Enabled` field of `GetDataStorage` `DeliverySettings`. It is null when the settings are not returned.
* `configuration_version` - (Int) The configuration version of the multi-account delivery settings, returned from `GetDataStorage` `DeliverySettings`.
* `target_project` - (String) The target Log Service project of the multi-account delivery settings, returned from `GetDataStorage` `DeliverySettings`.
