---
subcategory: "Internet of Things (Iot)"
layout: "alicloud"
page_title: "Alicloud: alicloud_iot_device_groups"
sidebar_current: "docs-alicloud-datasource-iot-device-groups"
description: |-
  Provides a list of Iot Device Groups to the user.
---

# alicloud_iot_device_groups

This data source provides the Iot Device Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.134.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_iot_device_groups" "ids" {}
output "iot_device_group_id_1" {
  value = data.alicloud_iot_device_groups.ids.groups.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `group_name` - (Optional, String) The GroupName of the device group.
* `ids` - (Optional, Computed, List)  A list of device group IDs.
* `name_regex` - (Optional, String) A regex string to filter CEN instances by name.
* `iot_instance_id` - (Optional, String) The id of the Iot Instance.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `super_group_id` - (Optional, String) The id of the SuperGroup.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `groups` - A list of Iot Device Groups.

---

### `groups`

The groups supports the following attributes:

* `create_time` - (String) The Group CreateTime.
* `device_active` - (String) The Group Number of activated devices.
* `device_count` - (String) The Group Total number of devices.
* `device_online` - (String) The Group Number of online devices.
* `error_message` - (String) The `error_message` of the device group.
* `group_desc` - (String) The GroupDesc of the device group.
* `group_id` - (String) The GroupId of the device group.
* `group_name` - (String) The GroupName of the device group.
* `id` - (String) The ID of the device group.
* `success` - (Bool) Whether the call is successful.
