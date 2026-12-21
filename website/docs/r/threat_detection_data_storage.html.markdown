---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_data_storage"
description: |-
  Provides a Alicloud Threat Detection Data Storage resource.
---

# alicloud_threat_detection_data_storage

Provides a Threat Detection Data Storage resource.

Manages the log storage configuration of the current account. The configuration is a singleton: creating the resource writes the storage region when it differs from the current configuration, and reading it calls `GetDataStorage` to return the storage region and the Log Service project that stores the logs.

For information about Threat Detection Data Storage and how to use it, see [What is Data Storage](https://next.api.aliyun.com/document/cloud-siem/2024-12-12/UpdateDataStorage).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The log storage configuration is account-level and singleton: use a single instance per account and do not manage the same configuration with multiple configurations at the same time. Destroying this resource only removes it from the Terraform state, because the service offers no delete operation for the log storage configuration; the cloud configuration is left untouched.

-> **NOTE:** Changing `data_storage_region_id` moves the storage region in place. The move is applied asynchronously; the provider waits until `GetDataStorage` reports the requested region. If the service rejects the move or the requested region does not appear, the error is returned to Terraform instead of being ignored.

-> **NOTE:** The resource ID is the Threat Detection data management center region of the provider configuration. Use `cn-hangzhou` for assets in mainland China or `ap-southeast-1` for overseas assets. This provider region is distinct from `data_storage_region_id`, which names the region where logs are stored, and from the fixed API endpoint. Point the provider, or the provider alias applied to this resource, at the same data management center for every plan and apply. Switching it while the resource is in state is rejected; destroy the resource with the original provider configuration before switching.

-> **NOTE:** Threat Detection (Security Center) must be activated for the account before the log storage can be managed. The current storage region is available from the `alicloud_threat_detection_data_storages` data source. `InvalidDataStorage.NotFound` means the singleton record does not exist: Read removes the stale resource from state, while Create or Update returns a diagnostic because `UpdateDataStorage` cannot initialize a missing record. A successful `GetDataStorage` response with an empty `DataStorageRegionId` is different: Read retains the resource identity, clears `data_storage_region_id` and `log_project`, and emits a warning so the next plan can restore the configured region. Other API errors are returned.

-> **NOTE:** `multi_account_delivery_enabled` controls the centralized delivery from member accounts to the current account. The service requires the storage region change and the multi-account delivery change to be submitted separately: when the resource already exists, an apply that changes both `data_storage_region_id` and `multi_account_delivery_enabled` is rejected during planning, so submit the two changes in separate applies. The service also requires the current `configuration_version` and `target_project`, which the provider reads from `GetDataStorage` and passes back automatically; if the configuration version changes between the read and the write, the provider reads the settings again and retries the write once. While the service reports that another request is processing, the provider retries within the operation timeout.

-> **NOTE:** When `GetDataStorage` does not return the `DeliverySettings` block (for example when the API reports `DeliverySettingsError`), `multi_account_delivery_enabled`, `configuration_version` and `target_project` keep their prior state instead of being overwritten; when the response reports `DeliverySettingsError`, a refresh (Read) and the data source emit a warning. An Update that does not change the switch skips the switch write while these settings are unreadable. An explicit switch change still requires readable `configuration_version` and `target_project` and returns an error if they remain unavailable.

-> **NOTE:** `delivery_status` is the legacy global delivery switch. The V2 API does not support setting it, so the attribute is read-only and configuring it is rejected. Use `multi_account_delivery_enabled` or the per-log-store delivery settings instead.

## Example Usage

The example below manages the storage region that is already configured for the account, so applying it does not move existing log storage:

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_data_storages" "default" {}

resource "alicloud_threat_detection_data_storage" "default" {
  data_storage_region_id = data.alicloud_threat_detection_data_storages.default.data_storages[0].data_storage_region_id
}
```

To manage the multi-account centralized delivery switch, set `multi_account_delivery_enabled`; to move the storage region, set `data_storage_region_id` to the target region ID. The service requires these two kinds of change to be submitted in separate applies, and applies them only on an account whose permissions allow the change (`GetDataStorage` returns `DataStorageRegionPermission` and the `DeliverySettings` capabilities), so they are not included in the runnable example above.

## Argument Reference

The following arguments are supported:

* `data_storage_region_id` - (Required, String) The region where logs are stored. Use a region ID accepted by the Threat Detection log storage service, such as `cn-shanghai`; whitespace is not allowed. This value is distinct from the provider's data management center region (`cn-hangzhou` or `ap-southeast-1`). The region already configured for the account is returned by the `alicloud_threat_detection_data_storages` data source. The value is written with `UpdateDataStorage` and read back from `GetDataStorage`. Changing it updates the configuration in place; the service may reject the change when the storage region cannot be moved for the account, and existing log storage may be affected.
* `multi_account_delivery_enabled` - (Optional, Bool) Whether centralized delivery from member accounts to the current account is enabled. `true` enables it, and `false` disables it. The value is read back from the `Enabled` field of `GetDataStorage` `DeliverySettings`. It cannot be changed in the same apply as `data_storage_region_id`; the service requires the two kinds of change to be submitted separately. Because the attribute also reports the current value, removing it from the configuration keeps the last applied value instead of changing the switch.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It equals the Threat Detection data management center region of the provider configuration: `cn-hangzhou` for mainland China assets or `ap-southeast-1` for overseas assets.
* `log_project` - (String) The Log Service project that stores the logs. It is assigned by the service.
* `configuration_version` - (Int) The configuration version of the multi-account delivery settings, returned by `GetDataStorage`. It is passed back automatically when `multi_account_delivery_enabled` is updated.
* `target_project` - (String) The target Log Service project of the multi-account delivery settings, returned by `GetDataStorage`. It is passed back automatically when `multi_account_delivery_enabled` is updated.
* `delivery_status` - (String, Deprecated) The legacy global delivery switch. The V2 API does not support setting it, so the attribute is read-only and stays empty. Use `multi_account_delivery_enabled` or the per-log-store delivery settings instead.

## Timeouts

The `timeouts` block allows you to specify [operation timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts). Each value is a Go duration string such as `30m` or `1h`. The budget covers the entire operation, including API retries, configuration-version refreshes and asynchronous convergence:

* `create` - (Optional, String) Used when creating the Data Storage resource. Defaults to `20m`.
* `update` - (Optional, String) Used when updating the Data Storage resource. Defaults to `20m`.

## Import

Threat Detection Data Storage can be imported using the region of the provider configuration, e.g.

```shell
$ terraform import alicloud_threat_detection_data_storage.example cn-hangzhou
```

The import ID is the Threat Detection data management center region (`cn-hangzhou` for mainland China assets or `ap-southeast-1` for overseas assets), not `data_storage_region_id`. The provider, or the provider alias applied to this resource, must be configured with that same region.
