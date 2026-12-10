---
subcategory: "Quotas"
layout: "alicloud"
page_title: "Alicloud: alicloud_quotas_quotas"
sidebar_current: "docs-alicloud-datasource-quotas-quotas"
description: |-
  Provides a list of Quotas Quotas to the user.
---

# alicloud_quotas_quotas

This data source provides the Quotas Quotas of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.115.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_quotas_quotas" "example" {
  product_code = "ecs"
  name_regex   = "专有宿主机总数量上限"
}

output "first_quotas_quota_id" {
  value = data.alicloud_quotas_quotas.example.quotas.0.id
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter results by Quota name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `product_code` - (Required, String) The product code.
* `quota_action_code` - (Optional, String) The quota action code.
* `group_code` - (Optional, String) The group code.
* `key_word` - (Optional, String) The key word.
* `quota_category` - (Optional, String) The category of quota. Valid Values: `FlowControl` and `CommonQuota`, `WhiteListLabel`.
* `sort_field` - (Optional, String) Cloud service ECS specification quota supports setting sorting fields. Valid Values: `TIME`, `TOTAL` and `RESERVED`.
* `sort_order` - (Optional, String) Ranking of cloud service ECS specification quota support. Valid Values: `Ascending` and `Descending`.
* `dimensions` - (Optional) The dimensions. See [`dimensions`](#dimensions) below.

---

### `dimensions`

The dimensions supports the following:

* `key` - (Optional, String) The key of dimensions.
* `value` - (Optional, String) The value of dimensions.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Quota IDs.
* `names` - (List) A list of Quota names.
* `quotas` - A list of Quotas Quotas. Each element contains the following attributes:

---

### `quotas`

The quotas supports the following attributes:

* `adjustable` - (Bool) Is the quota adjustable.
* `applicable_range` - (List) The range of quota adjustment.
* `applicable_type` - (String) The type of quota.
* `consumable` - (Bool) Show used quota.
* `id` - (String) The ID of the Quota.
* `quota_action_code` - (String) The quota action code.
* `quota_description` - (String) The quota description.
* `quota_name` - (String) The quota name.
* `quota_type` - (String) The quota type.
* `quota_unit` - (String) The quota unit.
* `total_quota` - (Float) TotalQuota.
* `total_usage` - (Float) The total of usage.
* `unadjustable_detail` - (String) The unadjustable detail.
