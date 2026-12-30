---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_user_waf_ruleset"
description: |-
  Provides a Alicloud ESA User Waf Ruleset resource.
---

# alicloud_esa_user_waf_ruleset

Provides a ESA User (account-level) Waf Ruleset resource.

The ruleset is the configuration unit: the `rules` block repeats one WafRuleConfig
entry per rule and the `shared` block carries the WafBatchRuleShared fields for the
whole batch. The provider encodes the configured blocks to the JSON payload the
ruleset-level Create/Update API accepts, so the configuration uses native Terraform
block syntax. Rule entries are a nested part of the ruleset, not a separate resource.

The Update API applies partial updates: only the keys that are sent are modified.
Because of that, the optional `description`, `rules` and `shared` attributes
distinguish removal from never-configured: removing an attribute that the
configuration previously set clears the corresponding field on the ruleset (the
removal is sent as an explicit empty value), while an attribute the configuration
never set is not sent at all, so an unrelated update never wipes remote values the
configuration does not manage.

`description` follows the server only while the configuration sets it: an out-of-band
change and a remote clear then surface as drift on the next plan. An unmanaged
description (never configured, or imported) stays null in the state and is not sent on
an unrelated update, so a remote value the configuration does not manage is preserved.
`rules` keeps the configured value while the server reports a non-empty array, because
the Get API returns it in a normalized, server-augmented form (server-assigned rule
ids/statuses and rewritten expressions) that cannot be compared with the configuration;
when a refresh reads no rules at all, the state is reset to null so an out-of-band clear
is visible instead of masked by a stale value. `shared` keeps the applied configuration:
the provider does not derive its state from the Get response, so out-of-band changes to
`shared` are not detected and a removed block is sent as an empty payload to clear the
batch-wide fields. The API read path offers no verification for that clearing: neither
GetUserWafRuleset nor ListUserWafRulesets returns the `Shared` field, so the remote
effect of a removal cannot be observed through the provider — the state drops the block
because the configuration no longer sets it, and the empty payload was accepted by the
Update call. An imported resource shows `rules` and `shared` as
unset until the configuration writes them.

For information about ESA User Waf Ruleset and how to use it, see
[What is User Waf Ruleset](https://next.api.alibabacloud.com/document/ESA/2024-09-10/CreateUserWafRuleset).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** `description` follows the API while the configuration manages it; an unmanaged description stays null in the state and is never cleared by an unrelated update. `rules` and `shared` are write-through for non-empty values, so an imported resource shows them as unset (null) in the state even when the remote ruleset carries values; the configuration starts managing them as soon as it sets them. An out-of-band clear of `rules` is reflected on refresh, while `shared` content is not compared with the API response.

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
  default = "tf-example"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

resource "alicloud_esa_user_waf_ruleset" "default" {
  instance_id = data.alicloud_esa_sites.default.sites.0.instance_id
  phase       = "http_custom"
  name        = var.name
  expression  = "http.request.method eq \"GET\""
  description = "example user-level waf ruleset"

  rules {
    name       = "block-office-ip"
    expression = "ip.src == 10.0.0.1"
    action     = "deny"
  }

  shared {
    target = "web"
    action = "deny"
  }
}
```

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The ruleset description. While the configuration sets it, the value is read back from the API: an out-of-band change surfaces as drift and a remote clear resets the state. Removing it from the configuration clears the remote field; never setting it leaves any remote value untouched (an imported or unmanaged description is not adopted).
* `expression` - (Required, String) The wirefilter match expression for the ruleset, e.g. `http.request.method eq "GET"`.
* `instance_id` - (Required, ForceNew, String) The ESA instance ID. Part of the resource identity; changing it replaces the resource.
* `name` - (Required, String) The ruleset name.
* `phase` - (Required, ForceNew, String) The runtime phase of the ruleset. Valid values: `http_whitelist`, `http_custom`, `http_managed`, `http_anti_scan`, `http_ratelimit`. Create-only: changing it replaces the resource.
* `position` - (Optional, Computed, Int) Ruleset ordering position. The Create API does not accept it, so it is applied through an Update right after creation when set. The value is bounded by the number of rulesets in the phase: a value past the end of the list is rejected with `Ruleset.Position.Value.OverQuota`. Removing it from the configuration does not reset the remote value — the API offers no way to clear an ordering position — so the attribute keeps whatever the ruleset currently holds and is re-read from the API.
* `rules` - (List) The rules of the ruleset. Each block is one WafRuleConfig entry. Removing the block clears the ruleset's rules; never setting it leaves any remote value untouched. An out-of-band clear resets the attribute on refresh, while out-of-band changes to a non-empty value are not surfaced as drift because the API returns a normalized form. See [`rules`](#rules) below.
* `shared` - (Object) The fields shared by every rule in the batch (WafBatchRuleShared), such as a batch-wide `action`, `target` or `expression`. Removing the block sends an empty `Shared` payload to the service to clear the batch-wide fields; never setting it leaves any remote value untouched. The state keeps the applied configuration and shared content is not compared with the Get response, so out-of-band changes to `shared` are not surfaced as drift. The remote clearing itself is not observable: neither GetUserWafRuleset nor ListUserWafRulesets returns the `Shared` field, so the effect can only be trusted from the accepted Update call. See [`shared`](#shared) below.
* `status` - (Optional, Computed, String) Ruleset status. Valid values: `on`, `off`. Defaults to `on`. The Create API requires a status, so a value is always sent.

---

### `rules`

The rules block supports the following:

* `action` - (Optional, String) The action applied when the rule matches. Valid values depend on the ruleset phase; common values are `deny`, `monitor`, `js` and `captcha` (the API documents these for custom rules).
* `actions` - (Object) Extended actions applied when the rule matches. See [`actions`](#rules-actions) below.
* `app_package` - (Object) The repackaging detection configuration. See [`app_package`](#rules-app_package) below.
* `app_sdk` - (Object) The APP SDK configuration. See [`app_sdk`](#rules-app_sdk) below.
* `expression` - (Optional, String) The wirefilter match expression of the rule, for example `ip.src == 10.0.0.1`.
* `id` - (Optional, Int) The WAF rule ID. Set it to update an existing rule; omit it to let the service assign one.
* `managed_group_id` - (Optional, Int) The managed rule group ID.
* `managed_list` - (Optional, String) The managed list name.
* `managed_rulesets` - (List) The managed rule groups. See [`managed_rulesets`](#rules-managed_rulesets) below.
* `name` - (Optional, String) The WAF rule name.
* `notes` - (Optional, String) The rule notes.
* `rate_limit` - (Object) The rate limiting configuration. See [`rate_limit`](#rules-rate_limit) below.
* `security_level` - (Object) The security level configuration. See [`security_level`](#rules-security_level) below.
* `sigchl` - (Optional, List) The token validation (signature challenge) settings.
* `status` - (Optional, String) The WAF rule status. Valid values: `on`, `off`.
* `timer` - (Object) The rule timer. See [`timer`](#rules-timer) below.
* `type` - (Optional, String) The WAF rule type, for example `http_custom`.
* `value` - (Optional, String) The IP access control value.

---

### `rules-actions`

* `bypass` - (Object) The modules skipped by a whitelist rule. See [`bypass`](#rules-actions-bypass) below.
* `response` - (Object) A custom response page. See [`response`](#rules-actions-response) below.

---

### `rules-actions-bypass`

* `custom_rules` - (Optional, List) The custom rule IDs to skip.
* `regular_rules` - (Optional, List) The managed rule IDs to skip.
* `regular_types` - (Optional, List) The managed rule types to skip, for example `sqli`.
* `skip` - (Optional, String) The skip mode, for example `part`.
* `tags` - (Optional, List) The module stages to skip, for example `http_custom`.

---

### `rules-actions-response`

* `code` - (Optional, Int) The custom response status code.
* `id` - (Optional, Int) The custom response page ID.

---

### `rules-app_package`

* `package_signs` - (List) The legal package names and signatures. See [`package_signs`](#rules-app_package-package_signs) below.

---

### `rules-app_package-package_signs`

* `name` - (Optional, String) The legal package name.
* `sign` - (Optional, String) The package signature.

---

### `rules-app_sdk`

* `custom_sign` - (Object) The custom signature field. See [`custom_sign`](#rules-app_sdk-custom_sign) below.
* `custom_sign_status` - (Optional, String) The custom signature switch status.
* `feature_abnormal` - (Optional, List) The abnormal APP features.

---

### `rules-app_sdk-custom_sign`

* `key` - (Optional, String) The field name.
* `value` - (Optional, String) The field value.

---

### `rules-managed_rulesets`

* `action` - (Optional, String) The action of the managed rule group.
* `attack_type` - (Optional, Int) The attack type.
* `managed_rules` - (List) The managed rules in the group. See [`managed_rules`](#rules-managed_rulesets-managed_rules) below.
* `number_enabled` - (Optional, Int) The enabled managed rule count.
* `number_total` - (Optional, Int) The total managed rule count.
* `protection_level` - (Optional, Int) The protection level.

---

### `rules-managed_rulesets-managed_rules`

* `action` - (Optional, String) The managed rule action.
* `id` - (Optional, Int) The managed rule ID.
* `status` - (Optional, String) The managed rule status.

---

### `rules-rate_limit`

* `characteristics` - (Object) The counting characteristics. See [`characteristics`](#rules-rate_limit-characteristics) below.
* `interval` - (Optional, Int) The counting interval in seconds.
* `on_hit` - (Optional, Bool) Whether the rule applies to requests served from cache.
* `threshold` - (Object) The counting thresholds. See [`threshold`](#rules-rate_limit-threshold) below.
* `ttl` - (Optional, Int) The counting TTL in seconds.

---

### `rules-rate_limit-characteristics`

* `criteria` - (List) The counting criteria. See [`criteria`](#rules-rate_limit-characteristics-criteria) below.
* `logic` - (Optional, String) The logical relation, for example `and`.

---

### `rules-rate_limit-characteristics-criteria`

* `criteria` - (List) The nested criteria. See [`criteria`](#rules-rate_limit-characteristics-criteria-criteria) below.
* `logic` - (Optional, String) The logical relation, for example `and`.
* `match_type` - (Optional, String) The match field, for example `ip.src`.

---

### `rules-rate_limit-characteristics-criteria-criteria`

* `criteria` - (List) The innermost criteria. See [`criteria`](#rules-rate_limit-characteristics-criteria-criteria-criteria) below.
* `logic` - (Optional, String) The logical relation, for example `and`.
* `match_type` - (Optional, String) The match field, for example `ip.src`.

---

### `rules-rate_limit-characteristics-criteria-criteria-criteria`

* `match_type` - (Optional, String) The match field, for example `ip.src`.

---

### `rules-rate_limit-threshold`

* `distinct_managed_rules` - (Optional, Int) The distinct managed-rule count threshold.
* `managed_rules_blocked` - (Optional, Int) The managed-rule hit count threshold.
* `request` - (Optional, Int) The request count threshold.
* `response_status` - (Object) The response status threshold. See [`response_status`](#rules-rate_limit-threshold-response_status) below.
* `traffic` - (Optional, String) The traffic threshold. Deprecated in the API: the field is accepted but not documented as a supported threshold anymore.

---

### `rules-rate_limit-threshold-response_status`

* `code` - (Optional, Int) The HTTP response status code.
* `count` - (Optional, Int) The response count threshold.
* `ratio` - (Optional, Int) The response percentage threshold.

---

### `rules-security_level`

* `value` - (Optional) The security level: `off`, `essentially_off`, `low`, `medium`, `high` or `under_attack`.

---

### `rules-timer`

* `periods` - (List) The active time periods. See [`periods`](#rules-timer-periods) below.
* `scopes` - (Optional, String) The timer scope. Valid values: `permanent`, `periods`, `weekly`.
* `weekly_periods` - (List) The weekly active time periods. See [`weekly_periods`](#rules-timer-weekly_periods) below.
* `zone` - (Optional, Int) The timezone offset, from -12 to 14.

---

### `rules-timer-periods`

* `end` - (Optional, String) The end time in RFC3339 format.
* `start` - (Optional, String) The start time in RFC3339 format.

---

### `rules-timer-weekly_periods`

* `daily_periods` - (List) The daily active time periods. See [`daily_periods`](#rules-timer-weekly_periods-daily_periods) below.
* `days` - (Optional, String) The week days, for example `1,3`.

---

### `rules-timer-weekly_periods-daily_periods`

* `end` - (Optional, String) The end time in `HH:mm:ss` format.
* `start` - (Optional, String) The start time in `HH:mm:ss` format.

---

### `shared`

The shared block supports the following:

* `action` - (Optional, String) The shared action, for example `deny`.
* `actions` - (Object) The shared extended actions. See [`actions`](#shared-actions) below.
* `cross_site_id` - (Optional, Int) The cross-site ID.
* `expression` - (Optional, String) The shared expression.
* `match` - (Object) The shared match engine. See [`match`](#shared-match) below.
* `mode` - (Optional, String) The web SDK integration mode. Valid values: `automatic`, `manual`.
* `name` - (Optional, String) The ruleset name.
* `target` - (Optional, String) The protection target type. Valid values: `web`, `app`.

---

### `shared-actions`

* `response` - (Object) A custom response page. See [`response`](#shared-actions-response) below.

---

### `shared-actions-response`

* `code` - (Optional, Int) The custom response status code.
* `id` - (Optional, Int) The custom response page ID.

---

### `shared-match`

* `convert_to_lower` - (Optional, Bool) Whether the match value is case-insensitive.
* `criteria` - (List) The shared match criteria. See [`criteria`](#shared-match-criteria) below.
* `logic` - (Optional, String) The logical relation, for example `and`.
* `match_operator` - (Optional, String) The match operator, for example `eq`.
* `match_type` - (Optional, String) The match field, for example `ip.src`.
* `match_value` - (Optional, String) The match value, for example `1.1.1.1`.
* `negate` - (Optional, Bool) Whether to negate the match result.

---

### `shared-match-criteria`

* `convert_to_lower` - (Optional, Bool) Whether the match value is case-insensitive.
* `criteria` - (List) The nested shared match criteria. See [`criteria`](#shared-match-criteria-criteria) below.
* `logic` - (Optional, String) The logical relation, for example `and`.
* `match_operator` - (Optional, String) The match operator.
* `match_type` - (Optional, String) The match field.
* `match_value` - (Optional, String) The match value.
* `negate` - (Optional, Bool) Whether to negate the match result.

---

### `shared-match-criteria-criteria`

* `convert_to_lower` - (Optional, Bool) Whether the match value is case-insensitive.
* `criteria` - (List) The innermost shared match criteria. See [`criteria`](#shared-match-criteria-criteria-criteria) below.
* `logic` - (Optional, String) The logical relation.
* `match_operator` - (Optional, String) The match operator.
* `match_type` - (Optional, String) The match field.
* `match_value` - (Optional, String) The match value.
* `negate` - (Optional, Bool) Whether to negate the match result.

---

### `shared-match-criteria-criteria-criteria`

* `convert_to_lower` - (Optional, Bool) Whether the match value is case-insensitive.
* `match_operator` - (Optional, String) The match operator.
* `match_type` - (Optional, String) The match field.
* `match_value` - (Optional, String) The match value.
* `negate` - (Optional, Bool) Whether to negate the match result.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource in `instance_id:ruleset_id` format.
* `ruleset_id` - The numeric ruleset ID returned by the API.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the User Waf Ruleset.
* `update` - (Defaults to 5 mins) Used when update the User Waf Ruleset.
* `delete` - (Defaults to 5 mins) Used when delete the User Waf Ruleset.

## Import

ESA User Waf Ruleset can be imported using the id, which consists of the ESA instance id and the ruleset id, e.g.

```shell
$ terraform import alicloud_esa_user_waf_ruleset.example <instance_id>:<ruleset_id>
```
