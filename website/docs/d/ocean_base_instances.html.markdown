---
subcategory: "Ocean Base"
layout: "alicloud"
page_title: "Alicloud: alicloud_ocean_base_instances"
sidebar_current: "docs-alicloud-datasource-ocean-base-instances"
description: |-
  Provides a list of Ocean Base Instances to the user.
---

# alicloud_ocean_base_instances

This data source provides the Ocean Base Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.203.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_ocean_base_instances" "ids" {}
output "ocean_base_instance_id_1" {
  value = data.alicloud_ocean_base_instances.ids.instances.0.id
}

data "alicloud_ocean_base_instances" "nameRegex" {
  name_regex = "^my-Instance"
}
output "ocean_base_instance_id_2" {
  value = data.alicloud_ocean_base_instances.nameRegex.instances.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Instance IDs.
* `instance_id` - (Optional, String) OceanBase cluster ID.
* `resource_group_id` - (Optional, String) The ID of the enterprise resource group to which the instance resides.
* `search_key` - (Optional, String) The filter keyword for the query list.
* `instance_name` - (Optional, String) OceanBase cluster name. The length is 1 to 20 English or Chinese characters. If this parameter is not specified, the default value is the InstanceId of the cluster.
* `name_regex` - (Optional, String) A regex string to filter results by Instance name.
* `status` - (Optional, String) The status of the Instance. Value range: `PENDING_CREATE`, `ONLINE`, `TENANT_CREATING`, `TENANT_SPEC_MODIFYING`, `EXPANDING`, `REDUCING`, `SPEC_UPGRADING`, `DISK_UPGRADING`, `WHITE_LIST_MODIFYING`, `PARAMETER_MODIFYING`, `SSL_MODIFYING`, `PREPAID_EXPIRE_CLOSED`, `ARREARS_CLOSED`, `PENDING_DELETE`. Valid values: `PENDING_CREATE`, `ONLINE`, `TENANT_CREATING`, `TENANT_SPEC_MODIFYING`, `EXPANDING`, `REDUCING`, `SPEC_UPGRADING`, `DISK_UPGRADING`, `WHITE_LIST_MODIFYING`, `PARAMETER_MODIFYING`, `SSL_MODIFYING`, `PREPAID_EXPIRE_CLOSED`, `ARREARS_CLOSED`, `PENDING_DELETE`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Instance names.
* `instances` - A list of Ocean Base Instances.

---

### `instances`

The instances supports the following attributes:

* `commodity_code` - (String) The product code of the OceanBase cluster.
* `cpu` - (Int) The number of CPU cores of the cluster.
* `node_num` - (String) The number of nodes in the cluster.
* `create_time` - (String) The creation time of the resource.
* `disk_size` - (String) The size of the storage space, in GB.
* `id` - (String) The ID of the Instance.
* `instance_class` - (String) Cluster specification information.
* `instance_id` - (String) OceanBase cluster ID.
* `instance_name` - (String) OceanBase cluster name.
* `payment_type` - (String) The payment method of the instance.
* `resource_group_id` - (String) The ID of the enterprise resource group to which the instance resides.
* `series` - (String) Series of OceanBase clusters.
* `status` - (String) The status of the resource.
* `zones` - (List) Information about the zone where the cluster is deployed.
