---
subcategory: "DAS"
layout: "alicloud"
page_title: "Alicloud: alicloud_das_switch_das_pro"
sidebar_current: "docs-alicloud-resource-das-switch-das-pro"
description: |-
  Provides a Alicloud DAS Switch Das Pro resource.
---

# alicloud_das_switch_das_pro

Provides a DAS Switch Das Pro resource.

For information about DAS Switch Das Pro and how to use it, see [What is Switch Das Pro](https://www.alibabacloud.com/help/en/database-autonomy-service/latest/enabledaspro).

-> **DEPRECATED:** Deprecated since v1.249.0.

-> **DEPRECATED:**  This resource has been deprecated from version `1.249.0`.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tfexample"
}

data "alicloud_account" "default" {}
data "alicloud_polardb_node_classes" "default" {
  db_type    = "MySQL"
  db_version = "8.0"
  pay_type   = "PostPaid"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_polardb_node_classes.default.classes[0].zone_id
  vswitch_name = var.name
}

resource "alicloud_polardb_cluster" "default" {
  db_type       = "MySQL"
  db_version    = "8.0"
  db_node_class = "polar.mysql.x4.large"
  pay_type      = "PostPaid"
  vswitch_id    = alicloud_vswitch.default.id
  description   = var.name
  db_cluster_ip_array {
    db_cluster_ip_array_name = "default"
    security_ips             = ["1.2.3.4", "1.2.3.5"]
  }
}

resource "alicloud_das_switch_das_pro" "default" {
  instance_id   = alicloud_polardb_cluster.default.id
  sql_retention = 30
  user_id       = data.alicloud_account.default.id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_das_switch_das_pro&spm=docs.r.das_switch_das_pro.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew, String) The ID of the database instance.
* `sql_retention` - (Optional, ForceNew, Computed, Int) The storage duration of SQL Explorer data. Valid values: `30`, `180`, `365`, `1095`, `1825`. Unit: days. Default value: `30`.
* `user_id` - (Optional, ForceNew, Computed, String) The ID of the Alibaba Cloud account that is used to create the database instance.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Switch Das Pro. Its value is same as `instance_id`.
* `status` - (Bool) Whether the database instance has DAS professional.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 3 mins) Used when create the resource.
* `delete` - (Defaults to 10 mins) Used when delete the resource.

## Import

DAS Switch Das Pro can be imported using the id, e.g.

```shell
$ terraform import alicloud_das_switch_das_pro.example <id>
```
