---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_bundles"
sidebar_current: "docs-alicloud-datasource-ecd-bundles"
description: |-
  Provides a list of Ecd bundles to the user.
---

# alicloud_ecd_bundles

This data source provides the Ecd bundles of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.143.0.

## Example Usage

Basic Usage

```terraform

data "alicloud_ecd_bundles" "default" {
  bundle_type = "SYSTEM"
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Bundle IDs.
* `bundle_id` - (Optional, Computed, List) A list of bundle IDs used to filter the results.
* `name_regex` - (Optional, String) A regex string to filter results by Bundle name.
* `bundle_type` - (Optional, String) The bundle type of  the bundle. Valid values: `SYSTEM`,`CUSTOM`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Bundle names.
* `bundles` - A list of Ecd Bundle.

---

### `bundles`

The bundles supports the following attributes:

* `bundle_type` - (String) The bundle type of  the bundle. Valid values: `SYSTEM`,`CUSTOM`.
* `desktop_type` - (String) The desktop type of the bundle.
* `description` - (String) The description of the bundle.
* `bundle_id` - (String) The bundle id of the bundle.
* `desktop_type_attribute` - The desktop type attribute of the bundle.
* `disks` - The disks of the bundle.
* `id` - (String) The ID of the bundle.
* `image_id` - (String) The image id attribute of the bundle.
* `os_type` - (String) The os type attribute of the bundle.
* `bundle_name` - (String) The name of the bundle.

---

### `bundles-desktop_type_attribute`

The desktop_type_attribute supports the following attributes:

* `cpu_count` - (Int) The cpu count attribute of the bundle.
* `gpu_count` - (String) The gpu count attribute of the bundle.
* `gpu_spec` - (String) The gpu spec attribute of the bundle.
* `memory_size` - (String) The memory size attribute of the bundle.

---

### `bundles-disks`

The disks supports the following attributes:

* `disk_size` - (String) The disk size attribute of the bundle.
* `disk_type` - (String) The disk type attribute of the bundle.
