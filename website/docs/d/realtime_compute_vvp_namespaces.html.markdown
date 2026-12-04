---
subcategory: "Realtime Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_realtime_compute_vvp_namespaces"
sidebar_current: "docs-alicloud-datasource-realtime-compute-vvp-namespaces"
description: |-
  Provides a list of namespaces of a Realtime Compute workspace.
---

# alicloud_realtime_compute_vvp_namespaces

The `alicloud_realtime_compute_vvp_namespaces` data source provides a collection of namespaces of one Realtime Compute (VVP) workspace. You can narrow the result by a regular expression on the provider side.

For information about the API and its fields, see [DescribeNamespaces](https://next.api.alibabacloud.com/document/foasconsole/2021-10-28/DescribeNamespaces).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** The data source reads every page returned by `DescribeNamespaces` before applying `name_regex`, so the result is complete regardless of how many namespaces the workspace holds.

-> **NOTE:** A workspace created with a `resource_spec` also gets a default namespace, named `<workspace_name>-default` for a single-availability-zone workspace and `<workspace_name>-default-ha` for a multi-availability-zone one. Unless the workspace explicitly sets `default_namespace_resource_spec`, that namespace takes the whole spec; with an explicit `default_namespace_resource_spec`, it takes that configured allocation and the remaining workspace capacity can be used by other namespaces. The default namespace therefore appears in the result together with the namespaces you manage.

-> **NOTE:** A namespace on a pay-as-you-go workspace reports its allocation as `elastic_resource_spec`, and one on a subscription workspace reports it as `guaranteed_resource_spec`; the other side is empty. `resource_spec` reports the side the namespace currently uses. The fields and their meanings are the same as the computed attributes of `alicloud_realtime_compute_vvp_namespace`.

-> **NOTE:** `tags` is exported from the API; it cannot be managed through the corresponding resource, because `CreateNamespace` does not accept tags.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "vvp_instance_id" {
  description = "ID of a Realtime Compute workspace"
}

data "alicloud_realtime_compute_vvp_namespaces" "default" {
  instance_id = var.vvp_instance_id
}

output "namespace_names" {
  value = data.alicloud_realtime_compute_vvp_namespaces.default.names
}
```

Filter the collection by a namespace-name prefix, for example `^terraform-`; this is a naming convention, not a query for Terraform management ownership:

```terraform
data "alicloud_realtime_compute_vvp_namespaces" "managed" {
  instance_id = var.vvp_instance_id
  name_regex  = "^terraform-"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The ID of the Realtime Compute workspace (VVP instance) that owns the namespaces. Leading or trailing whitespace is rejected and is not silently trimmed.
* `name_regex` - (Optional, String) A regex string to filter results by namespace name. The filter is applied on the provider side after all pages are read. An invalid regular expression fails at plan time.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from `instance_id` and the filters so that it stays stable across refreshes.
* `names` - (List) A list of namespace names that match the configured filters.
* `namespaces` - (List) A list of namespaces that match the configured filters. See [`namespaces`](#namespaces) below.

---

### `namespaces`

The `namespaces` element supports the following:
* `instance_id` - (String) The ID of the workspace that owns the namespace.
* `namespace` - (String) The name of the namespace.
* `status` - (String) The lifecycle state reported by the service, for example `CREATING`, `DELETING`, `MODIFYING`, `SUCCESS` or `FAILED`.
* `ha` - (Bool) Whether the namespace is highly available.
* `gmt_create` - (Int) The creation time reported by the service, as a Unix epoch timestamp in milliseconds.
* `gmt_modified` - (Int) The last modification time reported by the service, as a Unix epoch timestamp in milliseconds.
* `resource_spec` - (List) The resource specification (CU) the namespace currently reports. See [`resource_spec`](#namespaces-resource_spec) below.
* `guaranteed_resource_spec` - (List) The subscription (prepaid) capacity allocated to the namespace; empty for a pay-as-you-go namespace. See [`guaranteed_resource_spec`](#namespaces-guaranteed_resource_spec) below.
* `elastic_resource_spec` - (List) The pay-as-you-go capacity ceiling of the namespace; empty for a subscription namespace. See [`elastic_resource_spec`](#namespaces-elastic_resource_spec) below.
* `resource_used` - (List) The resource usage of the namespace. See [`resource_used`](#namespaces-resource_used) below.
* `tags` - (Map) The tags of the namespace.

---

### `namespaces-resource_spec`

The `resource_spec` element supports the following:
* `cpu` - (Int) The number of CPU cores.
* `memory_gb` - (Int) The memory size in GB.

---

### `namespaces-guaranteed_resource_spec`

The `guaranteed_resource_spec` element supports the following:
* `cpu` - (Int) The number of CPU cores.
* `memory_gb` - (Int) The memory size in GB.

---

### `namespaces-elastic_resource_spec`

The `elastic_resource_spec` element supports the following:
* `cpu` - (Int) The number of CPU cores.
* `memory_gb` - (Int) The memory size in GB.

---

### `namespaces-resource_used`

The `resource_used` element supports the following:
* `cpu` - (Float) The used CPU cores.
* `cu` - (Float) The used compute units.
* `memory_gb` - (Float) The used memory size in GB.
