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

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** The security group rule APIs only apply to RDS SQL Server instances of the general-purpose or dedicated instance families (not the shared family). The rules take effect in the VPC security group that RDS manages for the instance; the security group itself is not managed by this resource.

-> **NOTE:** The create API returns no rule ID, so the created rule is located by reading back the rule list and matching the rule attributes, including the description. Only a rule whose ID is new since before the create is bound, so a pre-existing rule with equal attributes is never taken over; if no new rule becomes visible within the create timeout, the create fails and the rules it added are deleted again. This rollback is best effort: the create API returns no rule ID, so a rule that stays invisible throughout the whole rollback window cannot be located and may be left behind for manual cleanup. To manage a rule that already exists, use `terraform import` instead of creating it.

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

resource "alicloud_vswitch" "default" {
  vpc_id       = data.alicloud_vpcs.default.ids.0
  cidr_block   = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id      = data.alicloud_db_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_db_instance" "default" {
  engine                   = "SQLServer"
  engine_version           = "2017_std_ha"
  db_instance_storage_type = "cloud_essd"
  instance_type            = "mssql.x4.medium.s2"
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
  vswitch_id               = alicloud_vswitch.default.id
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
* `port_range` - (Required, String) The range of ports the rule opens, in the format `startPort/endPort`, for example `1/200`. Each port must be between 1 and 65535 and written in canonical decimal form (a leading zero such as `02383` is rejected), and the start port must not exceed the end port.
* `ip_protocol` - (Required, String) The transport layer protocol. Valid values: `TCP` and `UDP`. `ModifyDBInstanceSecurityGroupRule` requires the parameter, so the resource requires it up front to keep every later update expressible.
* `source_cidr_ip` - (Required, String) The source IP address range in IPv4 CIDR format (for example `10.0.0.0/8`); a single address is written as its `/32` CIDR form (for example `10.0.0.1/32`). The value must be the masked form of the block, so it is echoed back unchanged.
* `description` - (Optional, String) The description of the security group rule. `CreateDBInstanceSecurityGroupRule` accepts an omitted description, but the provider always sends the configured value (an unset one as an empty string) because `ModifyDBInstanceSecurityGroupRule` requires the parameter. The API stores an empty description as the literal string `null` and echoes it back, so the provider reads it as empty; a description deliberately set to the literal `null` is therefore read back as empty too. On import an empty description cannot be restored to the literal `null`.
* `timeouts` - (Optional, See [`<resource>/timeouts`](https://www.terraform.io/docs/configuration/blocks/resources/syntax.html#operation-timeouts)) The timeouts block lets you configure how long to wait for the create, update and delete of the rule. Defaults to `5` minutes each.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID of the security group rule. It is formatted as `<db_instance_id>:<security_group_rule_id>`.

## Import

RDS DB Instance Security Group Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_rds_db_instance_security_group_rule.default <db_instance_id>:<security_group_rule_id>
```
