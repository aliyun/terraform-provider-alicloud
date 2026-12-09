---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_havips"
sidebar_current: "docs-alicloud-datasource-havips"
description: |-
  Provides a list of Havips to the user.
---

# alicloud_havips

This data source provides the Havips of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.120.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_havips" "example" {
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_havip_id" {
  value = data.alicloud_havips.example.havips.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Ha Vip IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Ha Vip name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of HaVip instance. Valid value: `Available`, `InUse` and `Pending`. Valid values: `Available`, `InUse`, `Pending`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Ha Vip names.
* `havips` - A list of Havips.

---

### `havips`

The havips supports the following attributes:

* `associated_eip_addresses` - (List) EIP bound to HaVip.
* `associated_instances` - (List) An ECS instance that is bound to HaVip.
* `description` - (String) Dependence of a HaVip instance.
* `havip_id` - (String) The  ID of the resource.
* `havip_name` - (String) The name of the HaVip instance.
* `id` - (String) The ID of the Ha Vip.
* `ip_address` - (String) IP address of private network.
* `master_instance_id` - (String) The primary instance ID bound to HaVip.
* `status` - (String) The status.
* `vpc_id` - (String) The VPC ID to which the HaVip instance belongs.
* `vswitch_id` - (String) The vswitch id.
