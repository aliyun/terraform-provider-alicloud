---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_normalization_rules"
description: |-
  Provides a list of Threat Detection Normalization Rules to the user.
---

# alicloud_threat_detection_normalization_rules

This data source provides the Threat Detection normalization rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The service serves the China mainland data management center `cn-hangzhou` and the international data management center `ap-southeast-1`. The provider selects the management center from the provider region: a region starting with `cn-` uses `cn-hangzhou`, any other region uses `ap-southeast-1`.

-> **NOTE:** Every configured filter is sent to the service and also applied locally as an exact string match, so a listed rule whose value differs from the filter is excluded.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_threat_detection_normalization_rule" "default" {
  normalization_rule_name       = var.name
  normalization_rule_format     = "spl"
  normalization_rule_expression = "* | pack-fields -include='[\\s\\S]+' as extend_content"
  normalization_category_id     = "NETWORK_CATEGORY"
  normalization_schema_id       = "HTTP_ACTIVITY"
  vendor_id                     = "general"
  product_id                    = "general"
  normalization_rule_mode       = "both"
}

data "alicloud_threat_detection_normalization_rules" "default" {
  normalization_rule_name = alicloud_threat_detection_normalization_rule.default.normalization_rule_name
  ids                     = [alicloud_threat_detection_normalization_rule.default.id]
}

output "first_normalization_rule_id" {
  value = data.alicloud_threat_detection_normalization_rules.default.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of non-empty normalization rule IDs to filter. When omitted, the matched rule IDs are returned in `ids`; when configured, the configured list is preserved in state. An empty list matches no rules and requires no list request; empty-string elements are invalid.
* `normalization_rule_name` - (Optional, String) The name of the normalization rule to filter.
* `normalization_rule_type` - (Optional, String) The type of the normalization rules to filter. Valid values: `custom`, `preset`.
* `normalization_category_id` - (Optional, String) The ID of the normalization category to filter, for example `NETWORK_CATEGORY`.
* `normalization_schema_id` - (Optional, String) The ID of the normalization schema to filter, for example `HTTP_ACTIVITY`.
* `vendor_id` - (Optional, String) The ID of the vendor to filter, for example `general`.
* `product_id` - (Optional, String) The ID of the product to filter, for example `general`.
* `normalization_security_domain_id` - (Optional, String) The ID of the normalization security domain to filter, for example `NETWORK_AND_WEB_SECURITY`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The data source ID derived from the matched rule IDs.
* `ids` - (List) A list of matched normalization rule IDs when `ids` is omitted; when `ids` is configured, the configured list is preserved.
* `rules` - (List) A list of normalization rules. See [`rules`](#rules) below.

---

### `rules`

The rules supports the following attributes:

* `id` - (String) The ID of the normalization rule.
* `normalization_rule_name` - (String) The name of the normalization rule.
* `normalization_rule_description` - (String) The description of the normalization rule.
* `normalization_rule_type` - (String) The type of the normalization rule. User-created rules are `custom`; service-provided preset rules are returned as `preset`.
* `normalization_rule_format` - (String) The format of the normalization rule expression.
* `normalization_rule_expression` - (String) The expression of the normalization rule.
* `normalization_rule_version` - (String) The current version of the normalization rule, as returned by the list API.
* `normalization_rule_status` - (String) The status of the normalization rule.
* `normalization_category_id` - (String) The ID of the normalization category the rule belongs to.
* `normalization_schema_id` - (String) The ID of the normalization schema the rule belongs to.
* `vendor_id` - (String) The ID of the vendor corresponding to the normalization rule.
* `product_id` - (String) The ID of the product corresponding to the normalization rule.
* `normalization_rule_mode` - (String) The mode of the normalization rule. Valid values: `both`, `scan`, `realtime`.
* `normalization_security_domain_id` - (String) The ID of the normalization security domain.
* `normalization_field_source` - (String) The field source of the normalization rule. Valid values: `native` (raw log) and `normalized` (normalized log).
* `extend_content_packed` - (String) Whether non-standard fields are packed into `extend_content`. Valid values: `enabled`, `disabled`.
* `extend_field_store_mode` - (String) The storage mode of extended fields. Valid values: `flat`, `pack`, `reject`.
* `create_time` - (String) The creation time of the normalization rule, in epoch milliseconds.
* `update_time` - (String) The update time of the normalization rule, in epoch milliseconds.
