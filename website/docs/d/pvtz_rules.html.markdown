---
subcategory: "Private Zone"
layout: "alicloud"
page_title: "Alicloud: alicloud_pvtz_rules"
sidebar_current: "docs-alicloud-datasource-pvtz-rules"
description: |-
  Provides a list of PrivateZone Rules to the user.
---

# alicloud_pvtz_rules

This data source provides the PrivateZone Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.143.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_pvtz_rules" "ids" {}

output "pvtz_rule_id_1" {
  value = data.alicloud_pvtz_rules.ids.rules.0.id
}

data "alicloud_pvtz_rules" "nameRegex" {
  name_regex = "^my-Rule"
}

output "pvtz_rule_id_2" {
  value = data.alicloud_pvtz_rules.nameRegex.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `endpoint_id` - (Optional, String) The ID of the Endpoint.
* `ids` - (Optional, Computed, List)  A list of Rule IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Rule names.
* `rules` - A list of PrivateZone Rules.

---

### `rules`

The rules supports the following attributes:

* `create_time` - (String) The creation time of the resource.
* `endpoint_id` - (String) The ID of the Endpoint.
* `endpoint_name` - (String) The Name of the Endpoint.
* `forward_ips` - Forwarding targets.
* `id` - (String) The ID of the Rule.
* `rule_id` - (String) The first ID of the resource.
* `rule_name` - (String) The name of the resource.
* `type` - (String) The type of the rule.
* `zone_name` - (String) The name of the forwarding zone.
* `bind_vpcs` - The List of the VPC.

---

### `rules-forward_ips`

The forward_ips supports the following attributes:

* `ip` - (String) The ip of the forwarding destination.
* `port` - (Int) The port of the forwarding destination.

---

### `rules-bind_vpcs`

The bind_vpcs supports the following attributes:

* `vpc_id` - (String) The ID of the VPC.
* `region_id` - (String) The region ID of the vpc.
* `vpc_name` - (String) The Name of the VPC.
* `region_name` - (String) The Region Name of the vpc.
