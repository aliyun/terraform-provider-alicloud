---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_ee_namespaces"
sidebar_current: "docs-alicloud-datasource-cr-ee-namespaces"
description: |-
  Provides a list of Container Registry Enterprise Edition namespaces.
---

# alicloud_cr_ee_namespaces

This data source provides a list Container Registry Enterprise Edition namespaces on Alibaba Cloud.

-> **NOTE:** Available since v1.86.0+

## Example Usage

```terraform
# Declare the data source
data "alicloud_cr_ee_namespaces" "my_namespaces" {
  instance_id = "cri-xxx"
  name_regex  = "my-namespace"
  output_file = "my-namespace-json"
}

output "output" {
  value = "${data.alicloud_cr_ee_namespaces.my_namespaces.namespaces}"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) ID of Container Registry Enterprise Edition instance.
* `ids` - (Optional, Computed, List) A list of ids to filter results by namespace id. Each item formats as `<instance_id>:<namespace_name>`.
* `name_regex` - (Optional, String) A regex string to filter results by namespace name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of matched Container Registry Enterprise Edition namespaces. Each item formats as `<instance_id>:<namespace_name>`. Before 1.161.0, its element is a namespace uuid.
* `names` - (List) A list of namespace names.
* `namespaces` - A list of matched Container Registry Enterprise Edition namespaces.

---

### `namespaces`

The namespaces supports the following attributes:

* `instance_id` - (String) ID of Container Registry Enterprise Edition instance.
* `id` - (String) ID of Container Registry Enterprise Edition namespace. It formats as `<instance_id>:<namespace_name>`. Before 1.161.0, it is a namespace uuid.
* `name` - (String) Name of Container Registry Enterprise Edition namespace.
* `namespace_name` - (String) Name of Container Registry Enterprise Edition namespace.
* `namespace_id` - (String) Container Registry Enterprise Edition namespace id. It is a uuid.
* `auto_create` - (Bool) Boolean, when it set to true, repositories are automatically created when pushing new images. If it set to false, you create repository for images before pushing.
* `default_visibility` - (String) `PUBLIC` or `PRIVATE`, default repository visibility in this namespace.
