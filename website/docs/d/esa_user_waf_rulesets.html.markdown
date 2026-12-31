---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_user_waf_rulesets"
description: |-
  This data source provides the list of ESA User Waf Rulesets.
---

# alicloud_esa_user_waf_rulesets

This data source provides the ESA User (account-level) Waf Rulesets available to
the current Alibaba Cloud user.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The data source reads every page of the ListUserWafRulesets API (50 rulesets per page): pagination stops at the first page shorter than the page size and the accumulated count is cross-checked against the response TotalCount, so a server-capped or otherwise truncated list surfaces as an error instead of silently returning partial results. `name_regex`, `status` and `ids` filter on the provider side after all pages are read.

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
}

data "alicloud_esa_user_waf_rulesets" "default" {
  instance_id = alicloud_esa_user_waf_ruleset.default.instance_id
  phase       = alicloud_esa_user_waf_ruleset.default.phase
  status      = "on"
  ids         = [alicloud_esa_user_waf_ruleset.default.id]
}

output "first_ruleset_id" {
  value = data.alicloud_esa_user_waf_rulesets.default.sets.0.ruleset_id
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The ESA instance ID.
* `phase` - (Optional, String) Filter by the ruleset phase. Sent to the server. Valid values: `http_whitelist`, `http_custom`, `http_managed`, `http_anti_scan`, `http_ratelimit`.
* `ids` - (Optional, List) A list of ruleset IDs in `instance_id:ruleset_id` format. As input it filters; as output it lists the matches.
* `name_regex` - (Optional, String) A regex string to filter results by ruleset name. Applied on the provider side after all pages are read.
* `status` - (Optional, String) Filter results by ruleset status. Valid values: `on`, `off`. Applied case-insensitively on the provider side.
* `query_name_like` - (Optional, String) Server-side NameLike query argument, packed into QueryArgs.
* `query_order_by` - (Optional, String) Server-side OrderBy query argument, packed into QueryArgs and forwarded to the service.
* `query_desc` - (Optional, Bool) Server-side Desc query argument (boolean), packed into QueryArgs and forwarded to the service. The current service accepts the argument but does not reorder the returned list.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The data source ID, derived from the instance and the matched ruleset ids.
* `names` - (List of String) A list of ruleset names that match the configured filters.
* `sets` - (List of Object) A list of User Waf Rulesets. Each element contains the following attributes:
  - `id` - (String) The ID of the ruleset in `instance_id:ruleset_id` format.
  - `ruleset_id` - (String) The ruleset ID as a decimal string (the API returns a numeric ID).
  - `phase` - (String) The ruleset phase.
  - `name` - (String) The ruleset name.
  - `description` - (String) The ruleset description.
  - `status` - (String) The ruleset status.
  - `position` - (String) The ruleset ordering position, read from the API as a decimal string.
