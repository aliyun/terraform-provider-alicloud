---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_activations"
description: |-
  Provides a list of Ecs Activations to the user.
---

# alicloud_ecs_activations

This data source provides the Ecs Activations of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.177.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_ecs_activation" "example" {
  description           = "terraform-example"
  instance_count        = 10
  instance_name         = "terraform-example"
  ip_address_range      = "0.0.0.0/0"
  time_to_live_in_hours = 4
}

data "alicloud_ecs_activations" "ids" {
  ids = [alicloud_ecs_activation.example.id]
}

output "ecs_activation_id_1" {
  value = data.alicloud_ecs_activations.ids.activations.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Activation IDs.
* `instance_name` - (Optional, String) The default prefix of the instance name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `activations` - A list of Ecs Activations.
* `total_count` - (Int) The number of Ecs Activations returned by this query. It equals the number of exported `activations` and `ids` after the `ids` filter and the `page_number`/`page_size` pagination are applied.

  -> **NOTE:** `total_count` previously reported the server-side `TotalCount` of the `DescribeActivations` response, which counts every activation matching the query regardless of the client-side `ids` filter and the `page_number` start page. Configurations that set `ids` or `page_number` now receive the exported row count instead. For example, when the region has `10` activations and `ids` matches `1` of them, `total_count` changes from `10` to `1`; with `page_number = 2` and `page_size = 2` over `3` matching activations it changes from `3` to `1`; when `page_number` is past the last page it changes from the total to `0`. Update expressions that rely on the previous server-side total before upgrading.

---

### `activations`

The activations supports the following attributes:

* `activation_id` - (String) The ID of the activation code.
* `create_time` - (String) The time when the activation code was created.
* `deregistered_count` - (Int) The number of instances that have been logged out.
* `description` - (String) Description of the corresponding activation code.
* `disabled` - (Bool) Indicates whether the activation code is disabled.
* `id` - (String) The ID of the Activation.
* `instance_count` - (Int) The maximum number of times the activation code is used to register a managed instance.
* `instance_name` - (String) The default prefix of the instance name.
* `ip_address_range` - (String) The IP address of the host that allows the activation code to be used.
* `registered_count` - (Int) The number of instances that were registered.
* `time_to_live_in_hours` - (Int) The validity period of the activation code. Unit: hours.
