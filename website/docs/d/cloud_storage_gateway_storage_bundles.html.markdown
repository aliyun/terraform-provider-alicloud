---
subcategory: "Cloud Storage Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_storage_gateway_storage_bundles"
sidebar_current: "docs-alicloud-datasource-cloud-storage-gateway-storage-bundles"
description: |-
  Provides a list of Cloud Storage Gateway Storage Bundles to the user.
---

# alicloud_cloud_storage_gateway_storage_bundles

This data source provides the Cloud Storage Gateway Storage Bundles of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.132.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cloud_storage_gateway_storage_bundles" "example" {
  backend_bucket_region_id = "cn-hangzhou"
  name_regex               = "^my-StorageBundle"
}

output "storage_bundle_id" {
  value = data.alicloud_cloud_storage_gateway_storage_bundles.example.bundles.0.storage_bundle_id
}
```

## Argument Reference

The following arguments are supported:

* `backend_bucket_region_id` - (Required, String) The region id of the backend bucket.
* `ids` - (Optional, Computed, List) A list of Storage Bundle IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Storage Bundle name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `page_number` - (Optional) Page number.
* `page_size` - (Optional) Page size. Default to `50`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Storage Bundle IDs.
* `names` - (List) A list of Storage Bundle names.
* `total_count` - Total count of Storage Bundle.
* `bundles` - A list of Cloud Storage Gateway Storage Bundles.

---

### `bundles`

The bundles supports the following attributes:

* `description` - (String) Storage Bundle description.
* `location` - (String) Storage Bundle location.
* `id` - (String) The ID of the Storage Bundle.
* `storage_bundle_id` - (String) The ID of the Storage Bundle.
* `storage_bundle_name` - (String) The name of the Storage Bundle.
* `create_time` - (String) Storage Bundle created time.
