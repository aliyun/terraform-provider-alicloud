---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_instances"
sidebar_current: "docs-alicloud-datasource-cen-instances"
description: |-
    Provides a list of CEN(Cloud Enterprise Network) instances owned by an Alibaba Cloud account.
---

# alicloud_cen_instances

This data source provides CEN instances available to the user.

-> **NOTE:** Available since v1.18.0.

## Example Usage

```terraform
data "alicloud_cen_instances" "cen_instances_ds" {
  ids        = ["cen-id1"]
  name_regex = "^foo"
}

output "first_cen_instance_id" {
  value = data.alicloud_cen_instances.cen_instances_ds.instances.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of CEN instances IDs.
* `name_regex` - (Optional, String) A regex string to filter CEN instances by name.
* `tags` - (Optional, Map, Available since v1.81.0) A mapping of tags to assign to the resource.
* `status` - (Optional, String, Available since v1.98.0) The status of CEN instance. Valid value: `Active`, `Creating` and `Deleting`. Valid values: `Active`, `Creating`, `Deleting`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of CEN instances IDs.
* `names` - (List) A list of CEN instances names.
* `instances` - A list of CEN instances.

---

### `instances`

The instances supports the following attributes:

* `cen_bandwidth_package_ids` - (List) List of CEN Bandwidth Package IDs in the specified CEN instance.
* `id` - (String) ID of the CEN instance.
* `cen_id` - (String) ID of the CEN instance.
* `description` - (String) Description of the CEN instance.
* `cen_instance_name` - (String) Name of the CEN instance.
* `name` - (String) Name of the CEN instance.
* `protection_level` - (String) Indicates the allowed level of CIDR block overlapping.
* `status` - (String) Status of the CEN instance, including "Creating", "Active" and "Deleting".
* `tags` - (Map) A map of tags assigned to the Cen Instance.
* `create_time` - (String) The creation time of the CEN Instance.
