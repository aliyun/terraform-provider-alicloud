---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_instance_type_families"
sidebar_current: "docs-alicloud-datasource-instance-type-families"
description: |-
    Provides a list of ECS Instance Type Families to be used by the alicloud_instance resource.
---

# alicloud_instance_type_families

This data source provides the ECS instance type families of Alibaba Cloud.

-> **NOTE:** Available since v1.54.0

## Example Usage

```terraform
data "alicloud_instance_type_families" "default" {
  instance_charge_type = "PrePaid"
}

output "first_instance_type_family_id" {
  value = "${data.alicloud_instance_type_families.default.families.0.id}"
}

output "instance_ids" {
  value = "${data.alicloud_instance_type_families.default.ids}"
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Optional, String) The Zone to launch the instance.
* `generation` - (Optional, String) The generation of the instance type family, Valid values: `ecs-1`, `ecs-2`, `ecs-3`, `ecs-4`, `ecs-5`, `ecs-6`. For more information, see [Instance type families](https://www.alibabacloud.com/help/doc-detail/25378.htm).
* `instance_charge_type` - (Optional, String) Valid values are `PrePaid`, `PostPaid`, Default to `PostPaid`.
* `spot_strategy` - (Optional, String) Filter the results by ECS spot type. Valid values: `NoSpot`, `SpotWithPriceLimit` and `SpotAsPriceGo`. Default to `NoSpot`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of instance type family IDs.
* `families` - A list of instance type families.

---

### `families`

The families supports the following attributes:

* `id` - (String) ID of the instance type family.
* `generation` - (String) The generation of the instance type family.
* `zone_ids` - (List) A list of Zone to launch the instance.
