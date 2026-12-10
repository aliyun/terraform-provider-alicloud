---
subcategory: "Schedulerx"
layout: "alicloud"
page_title: "Alicloud: alicloud_schedulerx_namespaces"
sidebar_current: "docs-alicloud-datasource-schedulerx-namespaces"
description: |-
  Provides a list of Schedulerx Namespaces to the user.
---

# alicloud_schedulerx_namespaces

This data source provides the Schedulerx Namespaces of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.173.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_schedulerx_namespaces" "ids" {}
output "schedulerx_namespace_id_1" {
  value = data.alicloud_schedulerx_namespaces.ids.namespaces.0.id
}

data "alicloud_schedulerx_namespaces" "nameRegex" {
  name_regex = "^my-Namespace"
}
output "schedulerx_namespace_id_2" {
  value = data.alicloud_schedulerx_namespaces.nameRegex.namespaces.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Namespace IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Namespace name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Namespace names.
* `namespaces` - A list of Schedulerx Namespaces.

---

### `namespaces`

The namespaces supports the following attributes:

* `description` - (String) The description of the resource.
* `id` - (String) The ID of the resource.
* `namespace_id` - (String) The ID of the Namespace.
* `namespace_name` - (String) The name of the resource.
