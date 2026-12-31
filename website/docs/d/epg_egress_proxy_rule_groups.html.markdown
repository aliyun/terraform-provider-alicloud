---
subcategory: "Egress Proxy Gateway (EPG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_epg_egress_proxy_rule_groups"
description: |-
  Provides a list of Alicloud Egress Proxy Rule Groups.
---

# alicloud_epg_egress_proxy_rule_groups

This data source provides the Egress Proxy Rule Groups of the current Alibaba Cloud account.

For information about Egress Proxy Gateway (EPG) and how to use it, see [What is Egress Proxy Gateway](https://www.alibabacloud.com/help/en/epg/what-is-epg).

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

data "alicloud_epg_egress_proxy_rule_groups" "default" {
  ids = ["example_id"]
}

output "rule_group_ids" {
  value = data.alicloud_epg_egress_proxy_rule_groups.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, List of String) A list of rule group IDs used to filter the results. The filter is sent to the service API.
* `name` - (Optional, String) The rule group name, matched exactly. The filter is sent to the service API.
* `name_regex` - (Optional, String) A regular expression matched against the rule group names. The filter is applied on the provider side after all pages are read.
* `status` - (Optional, String) The rule group status to filter. Valid values: `Provisioning`, `Available`, `Configuring`, `Attaching` and `Detaching`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from the returned rule group IDs so that it stays stable while the result set is unchanged.
* `ids` - (List of String) A list of rule group IDs.
* `rule_groups` - (List) A list of rule groups that match the configured filters. See [`rule_groups`](#rule_groups) below.

---

### `rule_groups`

* `id` - (String) The ID of the rule group.
* `egress_proxy_rule_group_id` - (String) The ID of the rule group.
* `egress_proxy_rule_group_name` - (String) The name of the rule group.
* `description` - (String) The description of the rule group.
* `egress_proxy_ip_pool_id` - (String) The ID of the egress proxy IP pool associated with the rule group.
* `status` - (String) The status of the rule group. Valid values: `Provisioning`, `Available`, `Configuring`, `Attaching` and `Detaching`.
* `create_time` - (String) The time the rule group was created, in UTC.
* `resource_group_id` - (String) The ID of the resource group.
* `tags` - (Map of String) The tags of the rule group.
