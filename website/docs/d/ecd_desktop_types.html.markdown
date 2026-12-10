---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_desktop_types"
sidebar_current: "docs-alicloud-datasource-ecd-desktop-types"
description: |-
  Provides a list of Ecd Desktop Types to the user.
---

# alicloud_ecd_desktop_types

This data source provides the Ecd Desktop Types of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.170.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecd_desktop_types" "ids" {
  instance_type_family = "eds.hf"
}
output "ecd_desktop_type_id_1" {
  value = data.alicloud_ecd_desktop_types.ids.types.0.id
}
```

## Argument Reference

The following arguments are supported:

* `cpu_count` - (Optional, Int) The CPU cores.
* `gpu_count` - (Optional, Float) The GPU cores.
* `ids` - (Optional, Computed, List)  A list of Desktop Type IDs.
* `instance_type_family` - (Optional, String) The Specification family. Valid values: `eds.graphics`, `eds.hf`, `eds.general`, `ecd.graphics`, `ecd.performance`, `ecd.advanced`, `ecd.basic`.
* `memory_size` - (Optional, Int) The Memory size. Unit: MiB.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values: `SUFFICIENT`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Desktop Type IDs.
* `types` - A list of Ecd Desktop Types.

---

### `types`

The types supports the following attributes:

* `cpu_count` - (String) The CPU cores.
* `data_disk_size` - (String) The size of the data disk. Unit: GiB.
* `desktop_type_id` - (String) Specification ID.
* `gpu_count` - (Float) The GPU cores.
* `gpu_spec` - (String) The GPU video memory.
* `id` - (String) The ID of the Desktop Type.
* `instance_type_family` - (String) The Specification family.
* `memory_size` - (String) The Memory size. Unit: MiB.
* `status` - (String) The status of the resource.
* `system_disk_size` - (String) The size of the system disk. Unit: GiB.
