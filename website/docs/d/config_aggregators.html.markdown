---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_aggregators"
sidebar_current: "docs-alicloud-datasource-config-aggregators"
description: |-
  Provides a list of Config Aggregators to the user.
---

# alicloud_config_aggregators

This data source provides the Config Aggregators of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.124.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_config_aggregators" "example" {
  ids        = ["ca-3ce2626622af0005****"]
  name_regex = "the_resource_name"
}

output "first_config_aggregator_id" {
  value = data.alicloud_config_aggregators.example.aggregators.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of aggregator ids.
* `name_regex` - (Optional, String) A regex string to filter results by aggregator name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values: `Creating`, `Deleting`, `Normal`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Aggregator names.
* `aggregators` - A list of config aggregators.

---

### `aggregators`

The aggregators supports the following attributes:

* `account_id` - (String) The Aliyun Uid.
* `aggregator_accounts` - Account information in aggregator.
* `aggregator_id` - (String) The id of aggregator.
* `aggregator_name` - (String) The name of aggregator.
* `aggregator_type` - (String) The type of aggregator.
* `description` - (String) The description of aggregator.
* `id` - (String) The id of the aggregator.
* `status` - (String) The status of the resource.

---

### `aggregators-aggregator_accounts`

The aggregator_accounts supports the following attributes:

* `account_id` - (String) Aggregator account uid.
* `account_name` - (String) Aggregator account name.
* `account_type` - (String) Aggregator account source type.
