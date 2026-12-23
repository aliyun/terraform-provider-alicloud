---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_error_pages_redirect_rules"
description: |-
  Provides a list of Esa Error Pages Redirect Rules to the user.
---

# alicloud_esa_error_pages_redirect_rules

This data source provides the Esa Error Pages Redirect Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.6.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

resource "alicloud_esa_error_pages_redirect_rule" "default" {
  site_id      = data.alicloud_esa_sites.default.sites.0.id
  site_version = 0
  rule_enable  = "on"
  rule_name    = var.name
  rule         = "true"
  sequence     = 1
  error_pages_redirect = [
    {
      target_url  = "https://example.com/foo/bar"
      status_code = "500"
    }
  ]
}

data "alicloud_esa_error_pages_redirect_rules" "ids" {
  ids     = [alicloud_esa_error_pages_redirect_rule.default.id]
  site_id = alicloud_esa_error_pages_redirect_rule.default.site_id
}

output "esa_error_pages_redirect_rules_id_0" {
  value = data.alicloud_esa_error_pages_redirect_rules.ids.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Error Pages Redirect Rule IDs. It formats as `<site_id>:<config_id>`.
* `name_regex` - (Optional, String) A regex string to filter results by Error Pages Redirect Rule name.
* `site_id` - (Required, String) The ID of the Site.
* `config_id` - (Optional, String) The ID of the Configuration.
* `config_type` - (Optional, String) The type of the Configuration. Valid values: `global`, `rule`.
* `rule_name` - (Optional, String) The name of the rule.
* `site_version` - (Optional, Int) The version of the site.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Error Pages Redirect Rule names.
* `rules` - A list of Error Pages Redirect Rules.

---

### `rules`

The rules supports the following attributes:

* `id` - (String) The ID of the Error Pages Redirect Rule. It formats as `<site_id>:<config_id>`.
* `config_id` - (String) The ID of the Configuration.
* `config_type` - (String) The type of the Configuration. `global` for a site-level global configuration, `rule` for a rule-based configuration.
* `site_version` - (Int) The version of the site.
* `rule_enable` - (String) Rule switch. `on` for enabled, `off` for disabled. This attribute is empty for a global configuration.
* `rule_name` - (String) Rule name. This attribute is empty for a global configuration.
* `rule` - (String) Rule content, which uses conditional expressions to match user requests. This attribute is empty for a global configuration.
* `sequence` - (Int) The rule execution order prioritizes lower numerical values.
* `error_pages_redirect` - (List) Error code redirection. See [`error_pages_redirect`](#rules-error_pages_redirect) below.

---

### `rules-error_pages_redirect`

The error_pages_redirect supports the following attributes:

* `status_code` - (String) The response status code used by the node when returning the redirection address to the client. Valid values: `400`, `403`, `404`, `405`, `414`, `416`, `500`, `501`, `502`, `503`, `504`.
* `target_url` - (String) The target URL after redirection.
