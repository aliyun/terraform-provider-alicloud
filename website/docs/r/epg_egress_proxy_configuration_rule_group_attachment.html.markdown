---
subcategory: "Egress Proxy Gateway (EPG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_epg_egress_proxy_configuration_rule_group_attachment"
description: |-
  Provides an Alicloud Egress Proxy Configuration Rule Group Attachment resource.
---

# alicloud_epg_egress_proxy_configuration_rule_group_attachment

Provides an attachment between an Egress Proxy Configuration and an Egress Proxy Rule Group. The attachment is identified by the configuration ID and the rule group ID and carries the priority of the rule group inside the configuration.

For information about Egress Proxy Gateway (EPG) and how to use it, see [What is Egress Proxy Gateway](https://www.alibabacloud.com/help/product/2867393.html).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Changing `egress_proxy_configuration_id` or `egress_proxy_rule_group_id` replaces the attachment. Changing only `priority` updates the priority of the attachment in place: it waits for the configuration to become `Available`, then verifies that this attachment carries the planned `priority` and that the priority stays unique in the configuration's rule group mapping; the request carries only this attachment, so other attachments are not modified and several independent attachments of the same configuration can be updated together. The update is rejected when the rule group is no longer attached or the target `priority` is already used by another rule group of the same configuration. When the update fails or times out, the provider reads the configuration back instead of detaching and recreating the attachment, and two separate attachments are not swapped atomically: move the blocking attachment first. A configuration supports at most `10` attached rule groups.

-> **NOTE:** Do not manage the same configuration-to-rule-group binding both through the inline `egress_proxy_rule_groups` of `alicloud_epg_egress_proxy_configuration` and through this standalone attachment resource. Use one of the two for a given configuration.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
}

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
}

resource "alicloud_epg_egress_proxy_configuration_rule_group_attachment" "default" {
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  egress_proxy_rule_group_id    = alicloud_epg_egress_proxy_rule_group.default.id
  priority                      = 100
}
```

## Argument Reference

The following arguments are supported:

* `egress_proxy_configuration_id` - (Required, ForceNew, String) The ID of the egress proxy configuration to attach the rule group to.
* `egress_proxy_rule_group_id` - (Required, ForceNew, String) The ID of the egress proxy rule group to attach.
* `priority` - (Required, Int) The priority of the rule group in the configuration. Valid values: `1` to `1000`. A smaller value means a higher priority. Each rule group attached to the same configuration must use a unique `priority`; changing it updates the priority in place.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the attachment, formatted as `<egress_proxy_configuration_id>:<egress_proxy_rule_group_id>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Default `10m`) How long to wait for the rule group to become attached to the configuration.
* `update` - (Default `10m`) How long to wait for the priority update to complete.
* `delete` - (Default `10m`) How long to wait for the rule group to be detached from the configuration.

## Import

Egress Proxy Configuration Rule Group Attachment can be imported using `<egress_proxy_configuration_id>:<egress_proxy_rule_group_id>`, e.g.

```shell
$ terraform import alicloud_epg_egress_proxy_configuration_rule_group_attachment.example <egress_proxy_configuration_id>:<egress_proxy_rule_group_id>
```
