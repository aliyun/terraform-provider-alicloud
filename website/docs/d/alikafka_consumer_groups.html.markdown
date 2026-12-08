---
subcategory: "AliKafka"
layout: "alicloud"
page_title: "Alicloud: alicloud_alikafka_consumer_groups"
sidebar_current: "docs-alicloud-datasource-alikafka-consumer-groups"
description: |-
    Provides a list of alikafka consumer groups available to the user.
---

# alicloud_alikafka_consumer_groups

This data source provides a list of ALIKAFKA Consumer Groups in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.56.0.

## Example Usage

```terraform
data "alicloud_alikafka_consumer_groups" "consumer_groups_ds" {
  instance_id       = "xxx"
  consumer_id_regex = "CID-alikafkaGroupDatasourceName"
  output_file       = "consumerGroups.txt"
}

output "first_group_name" {
  value = "${data.alicloud_alikafka_consumer_groups.consumer_groups_ds.consumer_ids.0}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of ALIKAFKA Consumer Groups IDs, It is formatted to `<instance_id>:<consumer_id>`.
* `instance_id` - (Required, String) ID of the ALIKAFKA Instance that owns the consumer groups.
* `consumer_id_regex` - (Optional, String) A regex string to filter results by the consumer group id.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

---

### `groups`

* `tags` - (Optional, Map) A mapping of tags to assign to the consumer group.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of consumer group names.
* `consumer_ids` - (List) A list of consumer group ids.
* `groups` - A list of consumer group. Each element contains the following attributes. See [`groups`](#groups) for the optional argument block.

---

### `groups`

The groups supports the following attributes:

* `id` - (String) The ID of the consumer group, It is formatted to `<instance_id>:<consumer_id>`.
* `consumer_id` - (String) The name of the consumer group.
* `remark` - (String) The remark of the consumer group.
* `instance_id` - (String) The `instance_id` of the instance.
* `tags` - (Map) A mapping of tags to assign to the consumer group.
