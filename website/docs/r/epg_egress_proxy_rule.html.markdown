---
subcategory: "Egress Proxy Gateway (EPG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_epg_egress_proxy_rule"
description: |-
  Provides an Alicloud Egress Proxy Rule resource.
---

# alicloud_epg_egress_proxy_rule

Provides an Egress Proxy Rule resource. An egress proxy rule belongs to an egress proxy rule group, takes effect in one phase, and allows or denies matching outbound traffic.

For information about Egress Proxy Gateway (EPG) and how to use it, see [What is Egress Proxy Gateway](https://www.alibabacloud.com/help/en/epg/what-is-epg).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The EPG API has no standalone read or list API for an individual rule. The provider reads the rule from its rule group, and the import ID must be `<egress_proxy_rule_group_id>:<egress_proxy_rule_id>`.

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

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
}

resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = var.name
  description                = "terraform-example-rule"
  priority                   = 1
  phase                      = "PreDns"
  action                     = "Allow"
  conditions = [
    {
      condition_key      = "request:DestinationDomain"
      condition_operator = "StringEquals"
      condition_values   = ["example.com"]
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `egress_proxy_rule_group_id` - (Required, ForceNew, String) The ID of the egress proxy rule group that owns the rule.
* `egress_proxy_rule_name` - (Required, String) The name of the egress proxy rule. It is 2 to 128 characters long, must start with a letter or a Chinese character, and may contain digits, periods (`.`), underscores (`_`) and hyphens (`-`).
* `description` - (Optional, Computed, String) The description of the egress proxy rule. It is 2 to 256 characters long and may contain Chinese characters, letters, digits, hyphens (`-`), forward slashes (`/`), periods (`.`) and underscores (`_`). When omitted, the existing description is kept.
* `priority` - (Required, Int) The priority of the rule within its phase. Valid values: `1` to `1000`. A smaller value means a higher priority; priorities must be unique within a phase of the same rule group.
* `phase` - (Required, ForceNew, String) The phase in which the rule takes effect. Valid values: `PreDns`, `PreRequest` and `PostResponse`.
* `action` - (Required, String) The action performed when the rule matches. Valid values: `Allow` and `Deny`.
* `conditions` - (Required, Set) The match conditions of the rule. A rule supports 1 to 20 conditions, and each `condition_key` and `condition_operator` pair may appear only once. See [`conditions`](#conditions) below.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `conditions`

The following arguments are supported:

* `condition_key` - (Required, String) The key of the match condition. The key must be compatible with the rule `phase`; a phase and key mismatch is rejected (`Mismatch.PhaseAndConditionKey`). Valid values:
  - `request:SourceIp`: the source IP of the request; pair with `IpAddress` or `NotIpAddress`. Supported in the `PreDns` and `PreRequest` phases; the API's `PostResponse` examples also use this key.
  - `request:DestinationDomain`: the destination domain of the request; pair with a string operator. Supported in the `PreDns` and `PreRequest` phases; the API's `PostResponse` examples also use this key.
  - `request:Http:Uri`, `request:Http:Method`, `request:Http:UserAgent` and `request:Http:ContentType`: the corresponding HTTP request attribute; pair with a string operator. Supported in the `PreRequest` phase.
  - `request:Http:Header/<HeaderName>`: the HTTP request header with the given name, for example `request:Http:Header/X-Forwarded-For`; pair with a string operator. Supported in the `PreRequest` phase.
  - `request:Protocol`: the request protocol; pair with a string operator. Supported in the `PreRequest` phase.
* `condition_operator` - (Required, String) The operator of the match condition. Valid values: `StringEquals`, `StringNotEquals`, `StringEqualsIgnoreCase`, `StringNotEqualsIgnoreCase`, `StringPrefixMatch`, `StringPrefixMatchIgnoreCase`, `StringPrefixNotMatch`, `StringPrefixNotMatchIgnoreCase`, `StringSuffixMatch`, `StringSuffixMatchIgnoreCase`, `StringSuffixNotMatch`, `StringSuffixNotMatchIgnoreCase`, `StringRegexMatch`, `StringRegexNotMatch`, `StringWildcardMatch`, `StringWildcardMatchIgnoreCase`, `StringWildcardNotMatch`, `StringWildcardNotMatchIgnoreCase`, `IpAddress` and `NotIpAddress`. `IpAddress` and `NotIpAddress` pair with `request:SourceIp`; all other operators are string operators and pair with the remaining condition keys.
* `condition_values` - (Required, Set) The values of the match condition. The values are unordered, and at least one value is required.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The resource ID of the egress proxy rule in the format `<egress_proxy_rule_group_id>:<egress_proxy_rule_id>`.
* `egress_proxy_rule_id` - (String) The ID of the egress proxy rule generated by the API.
* `create_time` - (String) The time the rule was created, in UTC.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Default `10m`) How long to wait for the rule creation and for the rule group to return to `Available`.
* `update` - (Default `10m`) How long to wait for the rule group to return to `Available` after an update.
* `delete` - (Default `10m`) How long to wait for the rule to be removed from the rule group.

## Import

Egress Proxy Rule can be imported using `<egress_proxy_rule_group_id>:<egress_proxy_rule_id>`, e.g.

```shell
$ terraform import alicloud_epg_egress_proxy_rule.example <egress_proxy_rule_group_id>:<egress_proxy_rule_id>
```
