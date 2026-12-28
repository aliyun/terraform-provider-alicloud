---
subcategory: "Eflo"
layout: "alicloud"
page_title: "Alicloud: alicloud_eflo_vcc_grant_rule"
description: |-
  Provides an Alicloud Eflo Vcc Grant Rule resource.
---

# alicloud_eflo_vcc_grant_rule

Provides an Eflo Vcc Grant Rule resource.

Lingjun Connect (VCC) cross-account authorization information. The rule authorizes a VCC instance to a Lingjun HUB (ER) instance of the granted account.

For information about Eflo Vcc Grant Rule and how to use it, see [What is Vcc Grant Rule](https://next.api.alibabacloud.com/document/eflo/2022-05-30/CreateVccGrantRule).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The rule requires an existing Lingjun Connect (VCC) instance in the same region; the Provider does not manage VCC instances. Provide the `instance_id` of a VCC instance that already exists in the account.

## Example Usage

Basic Usage

```terraform
variable "vcc_id" {
  description = "The ID of an existing Lingjun Connect (VCC) instance in the target region."
  default     = "vcc-xxxxxxxx"
}

provider "alicloud" {
  region = "cn-wulanchabu"
}

data "alicloud_account" "default" {
}

resource "alicloud_eflo_er" "default" {
  er_name        = "terraform-example"
  master_zone_id = "cn-wulanchabu-b"
}

resource "alicloud_eflo_vcc_grant_rule" "default" {
  instance_id     = var.vcc_id
  er_id           = alicloud_eflo_er.default.id
  grant_tenant_id = data.alicloud_account.default.id
}
```

## Argument Reference

The following arguments are supported:

* `er_id` - (Required, ForceNew, String) The ID of the Lingjun HUB (ER) instance in the granted account. Changing this parameter creates a new resource.
* `grant_tenant_id` - (Required, ForceNew, String) The ID of the Alibaba Cloud account (tenant) to be authorized. Changing this parameter creates a new resource.
* `instance_id` - (Required, ForceNew, String) The ID of the Lingjun Connect (VCC) instance to authorize. Only a VCC instance ID is accepted; query existing VCC instances with the Eflo `ListVccs` API. Changing this parameter creates a new resource.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource supplied above, in the form `<instance_id>:<grant_rule_id>`.
* `create_time` - (String) The creation time of the grant rule, in milliseconds since the Unix epoch.
* `grant_rule_id` - (String) The ID of the grant rule assigned by the service.
* `instance_name` - (String) The name of the authorized VCC instance.
* `product` - (String) The authorized network instance type. The value is `VCC` for a VCC grant rule.
* `region_id` - (String) The ID of the region where the grant rule is created.
* `tenant_id` - (String) The ID of the Alibaba Cloud account (tenant) that owns the VCC instance.
* `used` - (Boolean) Whether the cross-account authorization is currently used by the granted account.

## Import

Eflo Vcc Grant Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_eflo_vcc_grant_rule.example <instance_id>:<grant_rule_id>
```
