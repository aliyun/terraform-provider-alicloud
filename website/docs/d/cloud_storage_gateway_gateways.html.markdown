---
subcategory: "Cloud Storage Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_storage_gateway_gateways"
sidebar_current: "docs-alicloud-datasource-cloud-storage-gateway-gateways"
description: |-
  Provides a list of Cloud Storage Gateway Gateways to the user.
---

# alicloud_cloud_storage_gateway_gateways

This data source provides the Cloud Storage Gateway Gateways of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.132.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_cloud_storage_gateway_storage_bundle" "example" {
  storage_bundle_name = "example_value"
}
data "alicloud_cloud_storage_gateway_gateways" "nameRegex" {
  storage_bundle_id = alicloud_cloud_storage_gateway_storage_bundle.example.id
  name_regex        = "^my-Gateway"
}
output "cloud_storage_gateway_gateway_id" {
  value = data.alicloud_cloud_storage_gateway_gateways.nameRegex.gateways.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Gateway IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Gateway name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) gateway status. Valid values: `Deactivated`, `Rebooting`, `Failed`, `Starting`, `Stopped`, `Unknown`, `Stopping`, `Activated`, `Deleting`, `Deploying`, `Initialized`, `Modifying`, `Running`, `Upgrading`.
* `storage_bundle_id` - (Required, String) storage bundle id.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Gateway names.
* `gateways` - A list of Cloud Storage Gateway Gateways.

---

### `gateways`

The gateways supports the following attributes:

* `activated_time` - (String) gateway .
* `buy_url` - (String) gateway buy url.
* `category` - (String) gateway category.
* `create_time` - (String) gateway created timestamp in second format.
* `description` - (String) gateway description.
* `ecs_instance_id` - (String) gateway ecs instance id.
* `expire_status` - (Int) gateway expiration status.
* `expired_time` - (String) gateway expiration timestamp in second format.
* `gateway_class` - (String) gateway class.
* `gateway_id` - (String) gateway id.
* `gateway_name` - (String) gateway name.
* `gateway_version` - (String) gateway version.
* `id` - (String) The ID of the Gateway.
* `inner_ip` - (String) gateway service ip.
* `ip` - (String) gateway public ip.
* `is_release_after_expiration` - (Bool) whether subscription gateway is released after expiration or not.
* `location` - (String) gateway location.
* `payment_type` - (String) gateway payment type. The Payment type of gateway. The valid value: `PayAsYouGo`, `Subscription`.
* `public_network_bandwidth` - (Int) gateway public network bandwidth.
* `renew_url` - (String) gateway renew url.
* `status` - (String) gateway status.
* `storage_bundle_id` - (String) storage bundle id.
* `task_id` - (String) gateway task id.
* `type` - (String) gateway type.
* `vpc_id` - (String) gateway vpc id.
* `vswitch_id` - (String) The vswitch id.
