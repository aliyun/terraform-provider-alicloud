---
subcategory: "Cloud Storage Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_storage_gateway_express_syncs"
sidebar_current: "docs-alicloud-datasource-cloud-storage-gateway-express-syncs"
description: |-
  Provides a list of Cloud Storage Gateway Express Syncs to the user.
---

# alicloud_cloud_storage_gateway_express_syncs

This data source provides the Cloud Storage Gateway Express Syncs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.144.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cloud_storage_gateway_express_syncs" "ids" {}
output "cloud_storage_gateway_express_sync_id_1" {
  value = data.alicloud_cloud_storage_gateway_express_syncs.ids.syncs.0.id
}

data "alicloud_cloud_storage_gateway_express_syncs" "nameRegex" {
  name_regex = "^my-ExpressSync"
}
output "cloud_storage_gateway_express_sync_id_2" {
  value = data.alicloud_cloud_storage_gateway_express_syncs.nameRegex.syncs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Express Sync IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Express Sync name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Express Sync names.
* `syncs` - A list of Cloud Storage Gateway Express Syncs.

---

### `syncs`

The syncs supports the following attributes:

* `bucket_name` - (String) The name of the OSS Bucket.
* `bucket_prefix` - (String) The prefix of the OSS Bucket.
* `bucket_region` - (String) The region of the OSS Bucket.
* `description` - (String) The description of the Express Sync.
* `express_sync_id` - (String) The ID of the Express Sync.
* `express_sync_name` - (String) The name of the Express Sync.
* `id` - (String) The resource ID in terraform of Express Sync. The value is formate as `<express_sync_id>`.
* `mns_topic` - (String) The name of the message topic (Topic) corresponding to the Express Sync in the Alibaba Cloud Message Service MNS.
