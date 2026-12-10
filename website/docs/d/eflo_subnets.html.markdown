---
subcategory: "Eflo"
layout: "alicloud"
page_title: "Alicloud: alicloud_eflo_subnets"
sidebar_current: "docs-alicloud-datasource-eflo-subnets"
description: |-
  Provides a list of Eflo Subnet owned by an Alibaba Cloud account.
---

# alicloud_eflo_subnets

This data source provides Eflo Subnet available to the user.[What is Subnet](https://www.alibabacloud.com/help/doc-detail/604977.html)

-> **NOTE:** Available since v1.204.0

## Example Usage

```terraform
data "alicloud_eflo_subnets" "default" {
  name_regex  = alicloud_eflo_subnet.default.name
  subnet_name = "SubnetTestForTerraform"
  vpd_id      = var.vpdId
  zone_id     = var.zoneId
}

output "alicloud_eflo_subnet_example_id" {
  value = data.alicloud_eflo_subnets.default.subnets.0.id
}
```

## Argument Reference

The following arguments are supported:

* `resource_group_id` - (Optional, String) Resource Group ID.
* `status` - (Optional, String) The status of the resource. Valid values: `Available`, `Not Available`, `Executing`, `Deleting`.
* `subnet_id` - (Optional, String) Primary key ID.
* `subnet_name` - (Optional, String) The Subnet name.
* `type` - (Optional, String) Eflo subnet usage type, optional value:
  - General type is not filled in
  - `OOB`:OOB type
  - `LB`: LB type
* `vpd_id` - (Optional, String) The Eflo VPD ID.
* `zone_id` - (Optional, String) The zone ID of the resource.
* `ids` - (Optional, Computed, List) A list of Subnet IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Subnet IDs.
* `names` - (List) A list of name of Subnets.
* `subnets` - A list of Subnet Entries.

---

### `subnets`

The subnets supports the following attributes:

* `cidr` - (String) Network segment
* `create_time` - (String) The creation time of the resource
* `gmt_modified` - (String) Modification time
* `message` - (String) Error message
* `resource_group_id` - (String) Resource Group ID.
* `status` - (String) The status of the resource.
* `subnet_id` - (String) The Eflo subnet ID.
* `subnet_name` - (String) The Subnet name.
* `type` - (String) Eflo subnet usage type.
* `vpd_id` - (String) Eflo VPD ID.
* `id` - (String) The ID of the resource.
* `zone_id` - (String) The zone ID of the resource.
