---
subcategory: "Simple Application Server"
layout: "alicloud"
page_title: "Alicloud: alicloud_simple_application_server_firewall_rules"
sidebar_current: "docs-alicloud-datasource-simple-application-server-firewall-rules"
description: |-
  Provides a list of Simple Application Server Firewall Rules to the user.
---

# alicloud_simple_application_server_firewall_rules

This data source provides the Simple Application Server Firewall Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.143.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_simple_application_server_firewall_rules" "ids" {
  instance_id = "example_value"
  ids         = ["example_value-1", "example_value-2"]
}
output "simple_application_server_firewall_rule_id_1" {
  value = data.alicloud_simple_application_server_firewall_rules.ids.rules.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Firewall Rule IDs.
* `instance_id` - (Required, String) Alibaba Cloud simple application server instance ID.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `rules` - A list of Simple Application Server Firewall Rules.

---

### `rules`

The rules supports the following attributes:

* `firewall_rule_id` - (String) The ID of the firewall rule.
* `id` - (String) The ID of the Firewall Rule. The value formats as `<instance_id>:<firewall_rule_id>`.
* `instance_id` - (String) Alibaba Cloud simple application server instance ID.
* `port` - (String) The port range of the firewall rule.
* `remark` - (String) The remarks of the firewall rule.
* `rule_protocol` - (String) The transport layer protocol. Valid values: `Tcp`, `Udp`, `TcpAndUdp`.
