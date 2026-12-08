---
subcategory: "Api Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_api_gateway_backends"
sidebar_current: "docs-alicloud-datasource-api-gateway-backends"
description: |-
  Provides a list of Api Gateway Backends to the user.
---

# alicloud_api_gateway_backends

This data source provides the Api Gateway Backends of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.181.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_api_gateway_backends" "ids" {}
output "api_gateway_backend_id_1" {
  value = data.alicloud_api_gateway_backends.ids.backends.0.id
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter Api Gateway Backends by name.
* `ids` - (Optional, Computed, List) A list of Backends IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Backend names.
* `backends` - A list of Api Gateway Backends.

---

### `backends`

The backends supports the following attributes:

* `id` - (String) The resource ID in terraform of Backend.
* `backend_id` -  (String) The id of the Backend.
* `backend_type` - (String) The type of the Backend.
* `backend_name` - (String) The name of the Backend.
* `create_time` - (String) The created time of the Backend.
* `description` - (String) The description of the Backend.
* `modified_time` - (String) The modified time of the Backend.
