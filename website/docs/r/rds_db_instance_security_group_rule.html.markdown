---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_db_instance_security_group_rule"
sidebar_current: "docs-alicloud-resource-rds-db-instance-security-group-rule"
description: |-
  Provides a RDS DB Instance Security Group Rule.
---

# alicloud_rds_db_instance_security_group_rule

Provides a RDS DB Instance Security Group Rule. The rule is written into the security group that RDS manages for the instance.

For information about RDS DB Instance Security Group Rule and how to use it, see [What is DBInstanceSecurityGroupRule.](https://www.alibabacloud.com/help/en/rds/developer-reference/api-rds-2014-08-15-createdbinstancesecuritygrouprule).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** The security group rule APIs only apply to RDS SQL Server instances of the general-purpose or dedicated instance families (not the shared family). The rules take effect in the VPC security group that RDS manages for the instance; the security group itself is not managed by this resource.

-> **NOTE:** The create API returns no rule ID, so the created rule is located by reading back the rule list and matching the rule attributes, including the description. A rule that appeared with the create is preferred over a pre-existing one with equal attributes; when only a pre-existing rule matches, that rule is adopted after it stays the only match for a short grace period, so a duplicate the API created shortly after the write is still managed. If the created rule does not become visible within the create timeout, the rules this create added are deleted again. This rollback is best effort: the create API returns no rule ID, so a rule that stays invisible throughout the whole rollback window cannot be located and may be left behind for manual cleanup.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_db_zones" "default" {
  engine                   = "SQLServer"
  engine_version           = "2017_std_ha"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "default" {
  zone_id                  = data.alicloud_db_zones.default.zones.0.id
  engine                   = "SQLServer"
  engine_version           = "2017_std_ha"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
  db_instance_class        = "mssql.x4.medium.s2"
}

data "alicloud_vpcs" "default" {
  is_default = true
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

resource "alicloud_vswitch" "default" {
  count        = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vpc_id       = data.alicloud_vpcs.default.ids.0
  cidr_block   = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id      = data.alicloud_db_zones.default.ids.0
  vswitch_name = var.name
}

locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.default.*.id, [""])[0]
}

resource "alicloud_db_instance" "default" {
  engine                   = "SQLServer"
  engine_version           = "2017_std_ha"
  db_instance_storage_type = "cloud_essd"
  instance_type            = "mssql.x4.medium.s2"
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
  vswitch_id               = local.vswitch_id
  instance_name            = var.name
}

resource "alicloud_rds_db_instance_security_group_rule" "default" {
  instance_id    = alicloud_db_instance.default.id
  port_range     = "2383/2383"
  ip_protocol    = "TCP"
  source_cidr_ip = "0.0.0.0/0"
  description    = "SQL Server Analysis Services"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew) The ID of the RDS instance. Rules are bound to the instance's security group, so changing the instance requires a new rule.
* `port_range` - (Required, String) The range of ports the rule opens, in the format `startPort/endPort`, for example `1/200`. Each port must be between 1 and 65535 and the start port must not exceed the end port.
* `ip_protocol` - (Required, String) The transport layer protocol. Valid values: `TCP` and `UDP`. `ModifyDBInstanceSecurityGroupRule` requires the parameter, so the resource requires it up front to keep every later update expressible.
* `source_cidr_ip` - (Required, String) The source IP address range in IPv4 CIDR format (for example `10.0.0.0/8`); a single address is written as its `/32` CIDR form (for example `10.0.0.1/32`). The value must be the masked form of the block, so it is echoed back unchanged.
* `description` - (Optional, String) The description of the security group rule. The write APIs require the parameter, so an unset description is sent as an empty string. The API materializes an unset description as the literal string `null`; the provider normalizes that echo, so an unset description reads back empty. A description deliberately set to the literal `null` cannot be told apart from an unset one by these APIs.
* `timeouts` - (Optional, See [`<resource>/timeouts`](https://www.terraform.io/docs/configuration/blocks/resources/syntax.html#operation-timeouts)) The timeouts block lets you configure how long to wait for the create, update and delete of the rule. Defaults to 5 minutes each.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID of the security group rule. It is formatted as `<db_instance_id>:<security_group_rule_id>`.

## Import

RDS DB Instance Security Group Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_rds_db_instance_security_group_rule.default <db_instance_id>:<security_group_rule_id>
```
