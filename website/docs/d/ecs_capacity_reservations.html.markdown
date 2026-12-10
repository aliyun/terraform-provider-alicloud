---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_capacity_reservations"
sidebar_current: "docs-alicloud-datasource-ecs-capacity-reservations"
description: |-
  Provides a list of Ecs Capacity Reservation owned by an Alibaba Cloud account.
---

# alicloud_ecs_capacity_reservations

This data source provides Ecs Capacity Reservation available to the user.

-> **NOTE:** Available since v1.195.0

## Example Usage

```terraform
data "alicloud_ecs_capacity_reservations" "default" {
  ids           = ["${alicloud_ecs_capacity_reservation.default.id}"]
  name_regex    = alicloud_ecs_capacity_reservation.default.name
  instance_type = "ecs.c6.large"
  platform      = "linux"
}

output "alicloud_ecs_capacity_reservation_example_id" {
  value = data.alicloud_ecs_capacity_reservations.default.reservations.0.id
}
```

## Argument Reference

The following arguments are supported:

* `instance_type` - (Optional, String) Instance type. Currently, you can only set the capacity reservation service for one instance type.
* `payment_type` - (Optional, String) The payment type of the resource. value range `PostPaid`, `PrePaid`. Valid values: `PostPaid`, `PrePaid`.
* `platform` - (Optional, String) platform of the capacity reservation , value range `windows`, `linux`, `all`. Valid values: `windows`, `linux`, `all`.
* `resource_group_id` - (Optional, String) The resource group id.
* `status` - (Optional, String) The status of the capacity reservation. value range `All`, `Pending`, `Preparing`, `Prepared`, `Active`, `Released`. Valid values: `All`, `Pending`, `Preparing`, `Prepared`, `Active`, `Released`.
* `tags` - (Optional, Map) The tag of the resource.
* `ids` - (Optional, Computed, List) A list of Capacity Reservation IDs.
* `capacity_reservation_ids` - (Optional, List) A list of Capacity Reservation IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Capacity Reservation IDs.
* `names` - (List) A list of name of Capacity Reservations.
* `reservations` - A list of Capacity Reservation Entries.

---

### `reservations`

The reservations supports the following attributes:

* `capacity_reservation_id` - (String) Capacity Reservation id
* `capacity_reservation_name` - (String) Capacity reservation service name.
* `description` - (String) description of the capacity reservation instance
* `end_time` - (String) end time of the capacity reservation. the capacity reservation will be  released at the end time automatically if set. otherwise it will last until manually released
* `end_time_type` - (String) Release mode of capacity reservation service. Value range:Limited: release at specified time. The EndTime parameter must be specified at the same time.Unlimited: manual release. No time limit.
* `instance_amount` - (String) The total number of instances that need to be reserved within the capacity reservation
* `instance_type` - (String) Instance type. Currently, you can only set the capacity reservation service for one instance type.
* `match_criteria` - (String) The type of private resource pool generated after the capacity reservation service takes effect. Value range:Open: Open mode.Target: dedicated mode.Default value: `Open`
* `payment_type` - (String) The payment type of the resource
* `platform` - (String) platform of the capacity reservation.
* `resource_group_id` - (String) The resource group id
* `start_time` -  (String) time of the capacity reservation which become active
* `start_time_type` - (String) The capacity is scheduled to take effect. Possible values:-Now: Effective immediately.-Later: the specified time takes effect.
* `status` - (String) The status of the capacity reservation.
* `tags` - (Optional, Map) A mapping of tags to assign to the Capacity Reservation.
* `time_slot` - (String) This parameter is under test and is not yet open for use.
* `zone_ids` - (List) The ID of the zone in the region to which the capacity reservation service belongs. Currently, it is only supported to create a capacity reservation service in one zone.
* `id` - (String) The ID of the Capacity Reservation.
