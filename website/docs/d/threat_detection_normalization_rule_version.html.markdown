---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_normalization_rule_version"
description: |-
  Provides a list of Threat Detection normalization rule versions to the user.
---

# alicloud_threat_detection_normalization_rule_version

This data source provides the versions of Threat Detection normalization rules of the current Alibaba Cloud user.

A normalization rule version is a read-only snapshot of a normalization rule. Versions are created by the normalization rule itself (as the `NormalizationRuleVersion` argument of the create operation) and cannot be created, updated or deleted through this data source.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The service serves the China mainland data management center `cn-hangzhou` and the international data management center `ap-southeast-1`. The provider selects the management center from the provider region: a region starting with `cn-` uses `cn-hangzhou`, any other region uses `ap-southeast-1`.

-> **NOTE:** A normalization rule ID is required to query a specific rule's versions. The ID is the `id` attribute of the `alicloud_threat_detection_normalization_rule` resource, and it is also shown in the **Threat Detection** console under **Data Management Center** > **Normalization Rules** or returned by the `ListNormalizationRules` API.

## Example Usage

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

data "alicloud_threat_detection_normalization_rule_version" "default" {
  normalization_rule_id = alicloud_threat_detection_normalization_rule.default.id
  lang                  = "zh"
}

output "normalization_rule_version_ids" {
  value = data.alicloud_threat_detection_normalization_rule_version.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, List of String) A list of version IDs to filter results. Each ID is formatted as `<normalization_rule_id>:<version>`. An explicitly empty list applies no ID restriction and keeps `ids` empty in state. A configured list is kept as-is in state, including unmatched entries; when omitted, this attribute lists the matched version IDs. When `ids` is configured without `normalization_rule_id`, the provider reads the versions of every rule and applies the `ids` filter locally.
* `normalization_rule_id` - (Optional, String) The ID of the normalization rule whose versions are queried. The value is sent to the server as the `NormalizationRuleId` filter. When omitted, the versions of every normalization rule are returned.
* `lang` - (Optional, String) The language of the returned message. Valid values: `zh` and `en`. When omitted, `zh` is used for the request. The value is sent to the server as the `Lang` parameter, which the API requires.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source. It is a hash derived from the returned versions, so it stays stable while the result set is unchanged.
* `ids` - (List of String) When configured, the configured values, order, and unmatched entries are preserved in state. When omitted, this list contains the matched version IDs sorted by rule ID and then version.
* `versions` - (List) A list of normalization rule versions that match the configured filters, sorted by normalization rule ID and then version. See [`versions`](#versions) below.

---

### `versions`

The versions support the following:

* `create_time` - (Int) The creation time of the version, as a Unix timestamp in milliseconds.
* `update_time` - (Int) The update time of the version, as a Unix timestamp in milliseconds.
* `normalization_rule_id` - (String) The ID of the normalization rule that the version belongs to.
* `normalization_rule_version` - (Int) The version number of the normalization rule.
* `normalization_rule_expression` - (String) The expression of the normalization rule version.
