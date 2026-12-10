---
subcategory: "Eflo"
layout: "alicloud"
page_title: "Alicloud: alicloud_eflo_vpds"
sidebar_current: "docs-alicloud-datasource-eflo-vpds"
description: |-
  Provides a list of Eflo Vpd owned by an Alibaba Cloud account.
---

# alicloud_eflo_vpds

This data source provides Eflo Vpd available to the user.[What is Vpd](https://next.api.alibabacloud.com/document/eflo/2022-05-30/CreateVpd)

-> **NOTE:** Available since v1.201.0.

## Example Usage

```terraform
data "alicloud_eflo_vpds" "default" {
  ids        = ["${alicloud_eflo_vpd.default.id}"]
  name_regex = alicloud_eflo_vpd.default.name
  vpd_name   = "RMC-Terraform-Test"
}

output "alicloud_eflo_vpd_example_id" {
  value = data.alicloud_eflo_vpds.default.vpds.0.id
}
```

## Argument Reference

The following arguments are supported:
* `resource_group_id` - (Optional, String) The Resource group id
* `status` - (Optional, String) The Vpd status. Valid values: `Available`, `Not Available`, `Executing`, `Deleting`,
* `vpd_id` - (Optional, String) The id of the vpd.
* `vpd_name` - (Optional, String) The Name of the VPD.
* `ids` - (Optional, Computed, List) A list of Vpd IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `ids` - (List) A list of Vpd IDs.
* `names` - (List) A list of name of Vpds.
* `vpds` - A list of Vpd Entries.

---

### `vpds`

The vpds supports the following attributes:

* `cidr` - (String) CIDR network segment
* `create_time` - (String) The creation time of the resource
* `gmt_modified` - (String) Modification time
* `id` - (String) The id of the vpd.
* `resource_group_id` - (String) Resource group id
* `status` - (String) The Vpd status.
* `vpd_id` - (String) The id of the vpd.
* `vpd_name` - (String) The Name of the VPD.
