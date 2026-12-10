---
subcategory: "Serverless App Engine (SAE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sae_grey_tag_routes"
sidebar_current: "docs-alicloud-datasource-sae-grey-tag-routes"
description: |-
  Provides a list of Sae GreyTagRoutes to the user.
---

# alicloud_sae_grey_tag_routes

This data source provides the Sae GreyTagRoutes of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.160.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_sae_grey_tag_routes" "nameRegex" {
  app_id     = "example_id"
  name_regex = "^my-GreyTagRoute"
}
output "sae_grey_tag_routes_id" {
  value = data.alicloud_sae_grey_tag_routes.nameRegex.routes.0.id
}
```

## Argument Reference

The following arguments are supported:

* `app_id` - (Required, String) The ID  of the SAE Application.
* `ids` - (Optional, Computed, List)  A list of GreyTagRoute IDs.
* `name_regex` - (Optional, String) A regex string to filter results by GreyTagRoute name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of GreyTagRoute names.
* `routes` - A list of Sae GreyTagRoutes. Each element contains the following attributes:

---

### `routes`

* `id` - (String) The ID of the GreyTagRoute.
* `dubbo_rules` - The grayscale rule created for Dubbo Application.
* `description` - (String) The description of GreyTagRoute.
* `grey_tag_route_name` - (String) The name of GreyTagRoute.
* `sc_rules` - The grayscale rule created for SpringCloud Application.

---

### `routes-dubbo_rules`

* `method_name` - (String) The method name
* `service_name` - (String) The service name.
* `version` - (String) The service version.
* `condition` - (String) The conditional Patterns for Grayscale Rules.
* `group` - (String) The service group.
* `items` - A list of conditions items.

---

### `routes-dubbo_rules-items`

* `index` - (Int) The parameter number.
* `expr` - (String) The parameter value gets the expression.
* `cond` - (String) The comparison operator.
* `value` - (String) The value of the parameter.
* `operator` - (String) The operator.

---

### `routes-sc_rules`

* `path` - (String) The path corresponding to the grayscale rule.
* `condition` - (String) The Conditional Patterns for Grayscale Rules.
* `items` - A list of conditions items.

---

### `routes-sc_rules-items`

* `name` - (String) The name of the parameter.
* `cond` - (String) The comparison operator.
* `type` - (String) The Compare types.
* `value` - (String) The value of the parameter.
* `operator` - (String) The operator.
