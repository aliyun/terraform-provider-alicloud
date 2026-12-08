---
subcategory: "Data Security Center (SDDP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sddp_instances"
sidebar_current: "docs-alicloud-datasource-sddp-instances"
description: |-
  Provides a list of Sddp Instances to the user.
---

# alicloud_sddp_instances

This data source provides the Sddp Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.136.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_sddp_instances" "default" {}
output "sddp_instance_id" {
  value = data.alicloud_sddp_instances.default.instances.0
}

```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `instances` - A list of Sddp Instances.

---

### `instances`

The instances supports the following attributes:

* `authed` - (Bool) Whether the required RAM authorization is configured.
* `id` - (String) The ID of the instance.
* `instance_id` - (String) The ID of the instance.
* `instance_num` - (String) The number of instances.
* `odps_set` - (Bool) Whether the authorized MaxCompute (ODPS) assets.
* `oss_bucket_set` - (Bool) Whether the authorized oss assets.
* `oss_size` - (String) The OSS size of the instance.
* `payment_type` - (String) The payment type of the resource. Valid values: `Subscription`.
* `rds_set` - (Bool) Whether the authorized rds assets.
* `status` - (String) The status of the resource.
