---
subcategory: "Max Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_max_compute_quotas"
sidebar_current: "docs-alicloud-datasource-max-compute-quotas"
description: |-
  Provides a collection of MaxCompute compute quotas in the current region.
---

# alicloud_max_compute_quotas

The `alicloud_max_compute_quotas` data source provides a collection of MaxCompute compute quotas in the current region.

For information about the API and its fields, see [ListQuotas](https://next.api.alibabacloud.com/document/MaxCompute/2022-01-04/ListQuotas).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** When `payment_type` is omitted, the data source queries both `Subscription` and `PayAsYouGo` quotas and merges the results. The `ListQuotas` API defaults to `Subscription` quotas when the billing type is not specified, so the explicit double query is required to return pay-as-you-go quotas.

-> **NOTE:** The data source reads every page returned by `ListQuotas` before applying `ids` and `name_regex` on the provider side, so the result is complete regardless of the number of quotas. The returned `quotas` are sorted by nick name.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-shenzhen"
}

data "alicloud_max_compute_quotas" "all" {}

data "alicloud_max_compute_quotas" "pay_as_you_go" {
  payment_type = "PayAsYouGo"
}

output "all_quota_nick_names" {
  value = data.alicloud_max_compute_quotas.all.names
}

output "pay_as_you_go_quota_ids" {
  value = data.alicloud_max_compute_quotas.pay_as_you_go.ids
}

output "first_sub_quota_max_cu" {
  description = "parameter is a single object, so its attributes are referenced without a list index; try keeps the output null when the first quota has no sub quotas."
  value       = try(data.alicloud_max_compute_quotas.all.quotas[0].sub_quota_info_list[0].parameter.max_cu, null)
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of quota nick names to filter results. The nick name of a quota is the ID of the `alicloud_max_compute_quota` resource. When set to `[]`, no nick name restriction is applied, every quota that matches the other filters is returned, and `ids` remains `[]` in state. When omitted, every matching quota is returned and `ids` contains the matched nick names.
* `name_regex` - (Optional, String) A regex string to filter results by quota nick name. The filter is applied on the provider side after all pages are read.
* `payment_type` - (Optional, String) The billing method of the quotas. Valid values: `Subscription` and `PayAsYouGo`. When omitted, quotas of both billing methods are returned.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source. It is a fingerprint of the configured filters and the sorted set of matched quota nick names, so it changes whenever quotas enter or leave the matched set.
* `ids` - (List) When configured, the configured values, order, and unmatched entries are preserved in state. When omitted, this list contains the matched quota nick names sorted by nick name.
* `names` - (List) A list of quota nick names that match the configured filters.
* `quotas` - (List) A list of quotas that match the configured filters.

---

### `quotas`

The quotas supports the following attributes:

* `nick_name` - (String) The nick name of the quota. It is the ID of the `alicloud_max_compute_quota` resource.
* `name` - (String) The name of the quota.
* `id` - (String) The ID of the quota.
* `type` - (String) The type of the quota.
* `status` - (String) The status of the quota.
* `region_id` - (String) The region ID of the quota.
* `tenant_id` - (String) The ID of the tenant that owns the quota.
* `cluster` - (String) The cluster of the quota.
* `version` - (String) The version of the quota.
* `payment_type` - (String) The billing method of the quota. Valid values: `Subscription` and `PayAsYouGo`.
* `create_time` - (Int) The timestamp when the quota was created, in milliseconds.
* `sub_quota_info_list` - (List) A list of sub quotas contained in the quota.

---

### `quotas-sub_quota_info_list`

The sub_quota_info_list supports the following attributes:

* `nick_name` - (String) The nick name of the sub quota.
* `type` - (String) The type of the sub quota.
* `status` - (String) The status of the sub quota.
* `parameter` - (Object) The scheduling parameters of the sub quota, returned as a single nested object. The `parameter` block of the `alicloud_max_compute_quota` resource wraps the same scheduling parameters in a list with at most one element for configuration, while this data source returns the object as the API reports it, so its attributes are referenced directly without a list index, for example `data.alicloud_max_compute_quotas.default.quotas[0].sub_quota_info_list[0].parameter.max_cu`. Keys the API omits are reported as `null`.

---

### `quotas-sub_quota_info_list-parameter`

The parameter supports the following attributes:

* `enable_priority` - (Bool) Whether the sub quota priority is enabled.
* `force_reserved_min` - (Bool) Whether to force the reserved minimum compute units.
* `max_cu` - (Int) The maximum number of compute units of the sub quota.
* `min_cu` - (Int) The minimum number of compute units of the sub quota.
* `scheduler_type` - (String) The scheduler type of the sub quota.
* `single_job_cu_limit` - (Int) The compute unit limit of a single job in the sub quota.
