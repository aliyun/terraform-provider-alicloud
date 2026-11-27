---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_db_instance_security_group_rules"
sidebar_current: "docs-alicloud-datasource-rds-db-instance-security-group-rules"
description: |-
  Provides a list of security group rules of an ApsaraDB RDS instance.
---

# alicloud_rds_db_instance_security_group_rules

The `alicloud_rds_db_instance_security_group_rules` data source provides the collection of security group rules of an ApsaraDB RDS instance. The rule attributes are all filtered on the provider side after the whole rule list is read.

For information about RDS DB Instance Security Group Rule and how to use it, see [What is DBInstanceSecurityGroupRule.](https://www.alibabacloud.com/help/en/rds/developer-reference/api-rds-2014-08-15-describedbinstancesecuritygrouprule).

-> **NOTE:** Available since v2.4.0.

-> **NOTE:** The security group rule APIs only apply to RDS SQL Server instances. An instance without a security group attached returns an empty rule list. The rules are read from the VPC security group that RDS manages for the instance, so rules created on other instances of the same VPC may appear in the list while their instances exist; use the filters to select a specific rule.

## Example Usage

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
  instance_type            = data.alicloud_db_instance_classes.default.instance_classes.0.instance_class
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
  vswitch_id               = local.vswitch_id
  instance_name            = var.name
}

resource "alicloud_rds_db_instance_security_group_rule" "default" {
  instance_id    = alicloud_db_instance.default.id
  port_range     = "2383/2383"
  ip_protocol    = "TCP"
  source_cidr_ip = "10.0.0.0/8"
  description    = "terraform example rule"
}

data "alicloud_rds_db_instance_security_group_rules" "default" {
  instance_id = alicloud_rds_db_instance_security_group_rule.default.instance_id
}

output "rule_descriptions" {
  value = [for rule in data.alicloud_rds_db_instance_security_group_rules.default.rules : rule.description]
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The ID of the RDS instance whose security group rules are read.
* `ip_protocol` - (Optional, String) A transport layer protocol (`TCP` or `UDP`) used to filter the rules on the provider side. The comparison is case-insensitive.
* `port_range` - (Optional, String) A port range in the format `startPort/endPort` used to filter the rules on the provider side.
* `source_cidr_ip` - (Optional, String) A source IP address range used to filter the rules on the provider side.
* `name_regex` - (Optional, String) A regex string to filter rules by their description. The filter is applied on the provider side after the whole rule list is read. An invalid regular expression fails at plan time.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (Read-Only, String) The ID of the data source, derived from `instance_id` and the filters so that it stays stable across refreshes.
* `ids` - (Read-Only, List) A list of security group rule IDs that match the configured filters.
* `rules` - (Read-Only, List) A list of security group rules that match the configured filters.
* `security_group_id` - (Read-Only, String) The ID of the security group the rules belong to. It is empty when the instance has no security group attached.
* `security_group_name` - (Read-Only, String) The name of the security group the rules belong to.
* `region_id` - (Read-Only, String) The region of the security group.

---

### `rules`

The rules supports the following attributes:

* `security_group_rule_id` - (Read-Only, String) The ID of the security group rule, in the `sgr-xxx` format.
* `ip_protocol` - (Read-Only, String) The transport layer protocol of the rule.
* `port_range` - (Read-Only, String) The range of ports the rule opens.
* `source_cidr_ip` - (Read-Only, String) The source IP address range of the rule.
* `description` - (Read-Only, String) The description of the rule. The API materializes an unset description as the literal string `null`, which is reported as an empty string.
