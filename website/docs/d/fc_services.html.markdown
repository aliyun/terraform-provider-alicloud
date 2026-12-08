---
subcategory: "Function Compute Service (FC)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fc_services"
sidebar_current: "docs-alicloud-datasource-fc-services"
description: |-
    Provides a list of FC services to the user.
---

# alicloud_fc_services

This data source provides the Function Compute services of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.17.0+.

## Example Usage

```terraform
data "alicloud_fc_services" "fc_services_ds" {
  name_regex = "sample_fc_service"
}

output "first_fc_service_name" {
  value = "${data.alicloud_fc_services.fc_services_ds.services.0.name}"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter results by FC service name.
* `ids` (Optional, Computed, List, Available in 1.53.0+) - A list of FC services ids.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of FC services ids.
* `names` - (List) A list of FC services names.
* `services` - A list of FC services.

---

### `services`

The services supports the following attributes:

* `id` - (String) FC service ID.
* `name` - (String) FC service name.
* `description` - (String) FC service description.
* `role` - (String) FC service role ARN.
* `internet_access` - (Bool) Indicate whether the service can access to internet or not.
* `creation_time` - (String) FC service creation time.
* `last_modification_time` - (String) FC service last modification time.
* `log_config` - A list of one element containing information about the associated log store.
* `vpc_config` - A list of one element containing information about accessible VPC resources.
* `nas_config` - A list of one element about the nas configuration.

---

### `services-log_config`

The log_config supports the following attributes:

* `project` - (String) Log Service project name.
* `logstore` - (String) Log Service store name.

---

### `services-vpc_config`

The vpc_config supports the following attributes:

* `vpc_id` - (String) Associated VPC ID.
* `vswitch_ids` - (List) Associated vSwitch IDs.
* `security_group_id` - (String) Associated security group ID.

---

### `services-nas_config`

The nas_config supports the following attributes:

* `user_id` - (Int) The user id of the NAS file system.
* `group_id` - (Int) The group id of the NAS file system.
* `mount_points` - The mount points configuration.

---

### `services-nas_config-mount_points`

The mount_points supports the following attributes:

* `server_addr` - (String) The address of the remote NAS directory.
* `mount_dir` - (String) The local address where to mount your remote NAS directory.
