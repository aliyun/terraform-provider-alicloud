---
subcategory: "Egress Proxy Gateway (EPG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_epg_egress_proxy_configuration"
description: |-
  Provides an Alicloud Egress Proxy Configuration resource.
---

# alicloud_epg_egress_proxy_configuration

Provides an Egress Proxy Configuration resource. An egress proxy configuration groups egress rules and defines the default action of every rule phase; egress gateways reference a configuration to decide how outbound traffic is handled.

For information about Egress Proxy Gateway (EPG) and how to use it, see [What is Egress Proxy Gateway](https://www.alibabacloud.com/help/en/epg/what-is-epg).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The Egress Proxy Configuration is a free resource. Its name is 2 to 128 characters long and must start with a letter or a Chinese character.

-> **NOTE:** `post_response = "Deny"` requires a service version that supports `PostResponse=Deny`. The product has confirmed preproduction support, but the Hangzhou online service previously rejected Create and Update requests with `IllegalParam.PostResponse`. The Provider passes explicit `Deny` unchanged and preserves service errors; it does not substitute `Allow`. Verify the target service version before using this value.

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
  description                     = "terraform-example-configuration"
  default_rule_phase_actions = {
    pre_dns     = "Allow"
    pre_request = "Deny"
    # Deny requires a service version that supports PostResponse=Deny.
    post_response = "Allow"
  }
  tags = {
    Created = "TF"
  }
}
```

## Argument Reference

The following arguments are supported:

* `egress_proxy_configuration_name` - (Required, String) The name of the egress proxy configuration. It is 2 to 128 characters long, must start with an ASCII letter or a Chinese character, and may contain ASCII letters, Chinese characters, digits, periods (`.`), underscores (`_`) and hyphens (`-`).
* `description` - (Optional, String) The description of the egress proxy configuration. A non-empty value is 2 to 256 characters long and may contain Chinese characters, ASCII letters, digits, hyphens (`-`), forward slashes (`/`), periods (`.`) and underscores (`_`). Removing the argument sends an empty string to clear the description; an unchanged description is omitted from Update requests.
* `default_rule_phase_actions` - (Optional, Object) The default action executed by each rule phase when traffic matches no rule. On create, an omitted or `null` phase uses the service default `Allow`. On update, omitting the whole object preserves all current values. Within a configured object, a `null` phase remains unmanaged and preserves its latest remote value; only explicitly changed non-null phases are overwritten. The Provider reads the latest object and sends all three phases in one Update request, and returns an error if a value required for preservation is unavailable. See [`default_rule_phase_actions`](#default_rule_phase_actions) below.
* `egress_proxy_rule_groups` - (Optional, Set) The rule groups referenced by the configuration. At most 10 rule groups can be bound to one configuration, and priorities must be unique within the configuration. Each batch request contains 1 to 20 entries. Priority changes on retained groups use an incremental Update without detaching or reattaching them; only actual additions and removals use Attach and Detach. Removing the argument preserves the current attachments. An explicit empty set `[]` reads the latest bindings, skips an already-empty configuration, and otherwise detaches all current groups in one request. See [`egress_proxy_rule_groups`](#egress_proxy_rule_groups) below.
* `resource_group_id` - (Optional, String) The ID of the resource group. It must not be an empty string. When omitted on create, the service assigns the default resource group; removing the argument keeps the current resource group. Changing it moves the configuration to the target resource group in place.
* `tags` - (Optional, Map of String) A map of tags assigned to the configuration. Tag keys can contain at most 128 characters, cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`. Tag values can contain at most 256 characters and cannot contain `http://` or `https://`. Updating the map adds, changes or removes tags through the EPG tag APIs. Removing the argument or setting it to an empty map `{}` deletes all tags managed by this configuration.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `default_rule_phase_actions`

The following arguments are supported:

* `pre_dns` - (Required, String) The default action of the PreDns phase. Valid values: `Allow` and `Deny`. Every key of `default_rule_phase_actions` must be written. Set `pre_dns` to `null` to leave it unmanaged: Create uses the service default `Allow`; Update preserves the latest remote value while the phase remains unmanaged in configuration.
* `pre_request` - (Required, String) The default action of the PreRequest phase. Valid values: `Allow` and `Deny`. Set `pre_request` to `null` to leave it unmanaged: Create uses the service default `Allow`; Update preserves the latest remote value while the phase remains unmanaged in configuration.
* `post_response` - (Required, String) The default action of the PostResponse phase. Valid values: `Allow` and `Deny`, subject to the service-version restriction in the resource-level note. Set `post_response` to `null` to leave it unmanaged: Create uses the service default `Allow`; Update preserves the latest remote value while the phase remains unmanaged in configuration. Explicit `Deny` is sent unchanged, and a service rejection is returned without an `Allow` fallback.

---

### `egress_proxy_rule_groups`

The following arguments are supported:

* `egress_proxy_rule_group_id` - (Required, String) The ID of the egress proxy rule group, for example an `EgressProxyRuleGroupId` returned by `CreateEgressProxyRuleGroup` or listed in the Egress Proxy Gateway console. A rule group that is already attached to the configuration cannot be attached again.
* `priority` - (Required, Int) The priority of the rule group in the configuration. Valid values: `1` to `1000`. A smaller value means a higher priority. Priorities must be unique within the configuration.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The resource ID of the egress proxy configuration. It equals `egress_proxy_configuration_id`.
* `egress_proxy_configuration_id` - (String) The ID of the egress proxy configuration generated by the API.
* `status` - (String) The status of the configuration. Valid values: `Provisioning`, `Available` and `Configuring`.
* `create_time` - (String) The time the configuration was created, in UTC.
* `resource_group_id` - (String) The ID of the resource group returned by the API.
* `region_id` - (String) The ID of the region.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Default `10m`) How long to wait for the configuration to become `Available` after creation.
* `update` - (Default `10m`) How long to wait for the configuration to return to `Available` after an update.
* `delete` - (Default `10m`) How long to wait for the configuration to be deleted.

## Import

Egress Proxy Configuration can be imported using the id, e.g. Import reads the current phase actions. For an imported phase configured as `null`, the plan preserves its prior remote value so an unchanged import produces no diff. Setting an explicit phase value takes management ownership. Returning that phase to `null` leaves it unmanaged and preserves its latest remote value during a subsequent partial update.

```shell
$ terraform import alicloud_epg_egress_proxy_configuration.example <id>
```
