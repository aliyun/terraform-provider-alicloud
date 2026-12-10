---
subcategory: "Distributed Relational Database Service (DRDS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_drds_polardbx_instances"
description: |-
  Provides a list of Alicloud Distributed Relational Database Service (DRDS) Polardbx Instances to the user.
---

# alicloud_drds_polardbx_instances

This data source provides the Distributed Relational Database Service (DRDS) PolarDB-X Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.285.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_drds_polardbx_instances" "ids" {
  ids = ["pxc-xxxxxxxx"]
}

output "first_polardbx_instance_id" {
  value = data.alicloud_drds_polardbx_instances.ids.instances.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of PolarDB-X Instance IDs.
* `description_regex` - (Optional, String) A regex string to filter results by instance description.
* `resource_group_id` - (Optional, String) The ID of the resource group used to filter instances.
* `status` - (Optional, String) Filter results by instance status. Valid values: `Creating`, `Running`, `MinorVersionUpgrading`, `ClassChanging`, `NodeCreating`, `NodeDeleting`, `Deleting`.
* `page_number` - (Optional) Number of the returned page. Valid values: `1` to `10000`. Default: `1`.
* `page_size` - (Optional) Number of entries per page. Valid values: `1` to `1000`. Default: `100`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `descriptions` - (List) A list of PolarDB-X instance descriptions.
* `total_count` - Total number of PolarDB-X instances returned by the API.
* `instances` - A list of PolarDB-X instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The ID of the PolarDB-X instance.
* `polardbx_instance_id` - (String) The ID of the PolarDB-X instance. Same as `id`.
* `cn_class` - (String) Compute node specifications of the instance.
* `cn_node_count` - (Int) The number of compute nodes.
* `create_time` - (String) The creation time of the instance.
* `description` - (String) Instance remarks.
* `dn_class` - (String) Storage node specifications of the instance.
* `dn_node_count` - (Int) The number of storage nodes.
* `engine_version` - (String) Engine version of the instance.
* `network_type` - (String) The network type of the instance.
* `payment_type` - (String) The billing method of the instance. Valid values: `Postpaid`, `Prepaid`.
* `primary_zone` - (String) Primary availability zone.
* `region_id` - (String) Region ID of the instance.
* `resource_group_id` - (String) The ID of the resource group the instance belongs to.
* `secondary_zone` - (String) Secondary availability zone.
* `status` - (String) Status of the instance.
* `storage_type` - (String) Storage type of the instance. Valid values: `custom_local_ssd`, `cloud_auto`.
* `tertiary_zone` - (String) Third availability zone.
* `topology_type` - (String) Topology type of the instance. Valid values: `1azone`, `3azones`.
* `vpc_id` - (String) VPC ID of the instance.
* `zone_id` - (String) Availability zone of the instance.
