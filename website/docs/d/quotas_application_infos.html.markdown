---
subcategory: "Quotas"
layout: "alicloud"
page_title: "Alicloud: alicloud_quotas_application_infos"
sidebar_current: "docs-alicloud-datasource-quotas-application-infos"
description: |-
  Provides a list of Quotas Quota Applications to the user.
---

# alicloud_quotas_application_infos

This data source provides the Quotas Quota Applications of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.117.0.

This is an alias of [`alicloud_quotas_quota_applications`](./quotas_quota_applications.html.markdown).

## Example Usage

Basic Usage

```terraform
resource "alicloud_quotas_quota_application" "default" {
  product_code      = "vpc"
  notice_type       = "3"
  effective_time    = "2023-05-22T16:00:00Z"
  expire_time       = "2024-09-15T00:08:32Z"
  desire_value      = "1"
  reason            = ""
  quota_action_code = "vpc_whitelist/ha_vip_whitelist"
  audit_mode        = "Sync"
  env_language      = "zh"
  quota_category    = "WhiteListLabel"
}

data "alicloud_quotas_application_infos" "default" {
  product_code   = "vpc"
  enable_details = "true"
  quota_category = alicloud_quotas_quota_application.default.quota_category
  ids = [
    "${alicloud_quotas_quota_application.default.id}"
  ]
}
```

## Argument Reference

The following arguments are supported:

* `dimensions` - (Optional) The quota dimensions. See [`dimensions`](#dimensions) below.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List) A list of Application Info IDs.
* `key_word` - (Optional, String) The key word.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `product_code` - (Required, String) The product code.
* `quota_action_code` - (Optional, String) The ID of quota action.
* `quota_category` - (Optional, String) The quota category. Valid values: `CommonQuota`, `FlowControl`, `WhiteListLabel`.
* `status` - (Optional, String) The status of the quota application. Valid Values: `Agree`, `Disagree` and `Process`.

---

### `dimensions`

The dimensions supports the following:

* `key` - (Optional, String) The key of dimensions.
* `value` - (Optional, String) The value of dimensions.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `applications` - A list of Quotas Quota Applications. Each element contains the following attributes:

---

### `applications`

The applications supports the following attributes:

* `application_id` - (String) The first ID of the resource.
* `approve_value` - (String) The approve value.
* `audit_reason` - (String) The audit reason.
* `desire_value` - (Float) The desire value of the quota application.
* `dimensions` - The quota dimensions. See [`dimensions`](#applications-dimensions) below.
* `effective_time` - (String) The effective time.
* `expire_time` - (String) The expire time.
* `id` - (String) The ID of the Application Info.
* `notice_type` - (Int) The notice type.
* `product_code` - (String) The product code.
* `quota_action_code` - (String) The ID of quota action.
* `quota_description` - (String) The description of the quota.
* `quota_name` - (String) The name of the quota.
* `quota_unit` - (String) The quota unit.
* `reason` - (String) The reason of the quota application.
* `status` - (String) The status of the quota application.

---

### `applications-dimensions`

The dimensions supports the following:

* `key` - (String) The key of dimensions.
* `value` - (String) The value of dimensions.
