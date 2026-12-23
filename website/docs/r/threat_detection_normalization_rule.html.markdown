---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_normalization_rule"
description: |-
  Provides a Threat Detection Normalization Rule resource.
---

# alicloud_threat_detection_normalization_rule

Provides a Threat Detection normalization rule resource. A normalization rule transforms raw logs into a normalized schema.

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The service serves the China mainland data management center `cn-hangzhou` and the international data management center `ap-southeast-1`. The provider selects the management center from the provider region: a region starting with `cn-` uses `cn-hangzhou`, any other region uses `ap-southeast-1`.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name        = var.name
  normalization_rule_description = "Normalize web access logs"
  normalization_rule_format      = "spl"
  normalization_rule_expression  = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id      = "NETWORK_CATEGORY"
  normalization_schema_id        = "HTTP_ACTIVITY"
  vendor_id                      = "general"
  product_id                     = "general"
  normalization_rule_mode        = "both"
}
```

## Argument Reference

The following arguments are supported:

* `normalization_rule_name` - (Required, String) The name of the normalization rule.
* `normalization_rule_description` - (Optional, String) The description of the normalization rule. It must be non-empty when configured. Removing this argument clears the description.
* `normalization_rule_format` - (Required, String) The format of the normalization rule expression, for example `spl`. The service stores the value in lower case; the provider accepts the configured value, compares it case-insensitively and keeps the configured value when it matches the stored value.
* `normalization_rule_expression` - (Required, String) The expression of the normalization rule.
* `normalization_category_id` - (Required, String) The ID of the normalization category the rule belongs to, for example `NETWORK_CATEGORY`.
* `normalization_schema_id` - (Required, String) The ID of the normalization schema the rule belongs to, for example `HTTP_ACTIVITY`.
* `vendor_id` - (Required, String) The ID of the vendor corresponding to the normalization rule, for example `general`.
* `product_id` - (Required, String) The ID of the product corresponding to the normalization rule, for example `general`.
* `normalization_rule_mode` - (Required, String) The mode of the normalization rule. Valid values: `both`, `scan`, `realtime`. The service currently rejects `scan` in `UpdateNormalizationRule` requests, and the provider surfaces the service error when an update uses this value.
* `normalization_security_domain_id` - (Optional, Computed, String) The ID of the normalization security domain, for example `NETWORK_AND_WEB_SECURITY`. When omitted on create, the service derives the value; on update, omitting this argument retains the current value.
* `extend_content_packed` - (Optional, Computed, String) Specifies whether non-standard fields are packed into the `extend_content` field. Valid values: `enabled`, `disabled`. The service default is `disabled`. Removing this argument retains the current value.
* `extend_field_store_mode` - (Optional, Computed, String) The storage mode of extended fields. Valid values: `flat` (ingest as is), `pack` (pack into `extend_content`), `reject` (do not ingest). Removing this argument retains the current value.
* `normalization_rule_version` - (Optional, Computed, Int) The default version of the normalization rule. Valid values: `1` through `2147483647`. The service creates a new version with its own content snapshot when the rule content is updated and makes it the new default. Setting this argument to a different value switches the default version through `SetDefaultNormalizationRuleVersion`; omit it to follow the version reported by the service. Because each version keeps its own content, configure the content of the target version together with this argument.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the normalization rule.
* `order_field` - (String) The field used to order normalization rules in list queries, returned by the service when present.
* `normalization_rule_type` - (String) The type of the normalization rule. User-created rules are `custom`; service-provided preset rules are returned as `preset`.
* `normalization_rule_ids` - (List) The IDs of the normalization rules associated with the rule.
* `normalization_rule_status` - (String) The status of the normalization rule.
* `normalization_field_source` - (String) The field source of the normalization rule. Valid values: `native` (raw log) and `normalized` (normalized log).
* `create_time` - (String) The creation time of the normalization rule, in epoch milliseconds.
* `update_time` - (String) The update time of the normalization rule, in epoch milliseconds.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the normalization rule.
* `update` - (Defaults to 5 mins) Used when updating the normalization rule.
* `delete` - (Defaults to 5 mins) Used when deleting the normalization rule.

## Import

Threat Detection normalization rules can be imported using the ID, e.g.

```shell
$ terraform import alicloud_threat_detection_normalization_rule.example <id>
```
