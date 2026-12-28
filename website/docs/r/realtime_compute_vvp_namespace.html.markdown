---
subcategory: "Realtime Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_realtime_compute_vvp_namespace"
description: |-
  Provides an Alicloud Realtime Compute Vvp Namespace resource.
---

# alicloud_realtime_compute_vvp_namespace

Provides a Realtime Compute Vvp Namespace resource.

For information about Realtime Compute Vvp Namespace and how to use it, see [What is Vvp Namespace](https://next.api.alibabacloud.com/document/foasconsole/2021-10-28/CreateNamespace).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** A namespace belongs to one Realtime Compute instance. `instance_id` and `namespace` are the composite identifier (`<instance_id>:<namespace>`) and cannot be changed in place; changing either one replaces the resource.

-> **NOTE:** `ha` is only accepted while the namespace is created. Changing it afterwards forces a new namespace.

-> **NOTE:** `tags` is exported from the API and cannot be managed through this resource: `CreateNamespace` does not accept tags.

-> **NOTE:** `resource_spec` consumes the capacity purchased on the parent instance. A workspace created with a `resource_spec` also gets a default namespace, named `<workspace_name>-default` for a single-availability-zone workspace and `<workspace_name>-default-ha` for a multi-availability-zone one. Unless the workspace explicitly sets `default_namespace_resource_spec`, that namespace takes the whole spec; with an explicit `default_namespace_resource_spec`, it takes that configured allocation instead. Adding another namespace requires enough unused workspace capacity: scale the workspace up in the console or by calling `ModifyInstanceSpec` first when necessary. A namespace that needs more capacity than the workspace has left fails with error code `903040`.

-> **NOTE:** A namespace requires at least 1 CU. `resource_spec.cpu` must be at least 1 and `resource_spec.memory_gb` must be exactly 4 times `resource_spec.cpu` (for example `2/8`, `3/12` or `4/16`). The provider rejects other values while planning, instead of letting the request fail at the API.

-> **NOTE:** Although `resource_spec` is optional in the schema, the API rejects a namespace without an allocated spec (`903038`), so set it in practice.

-> **NOTE:** A namespace that is the last valid one in its workspace cannot be deleted on its own: the API rejects `DeleteNamespace` with `903054`. `terraform destroy` or removing such a namespace from the configuration therefore fails with that error and keeps the resource in state — the namespace still exists. To remove it, delete the parent workspace (the namespace disappears with it) and then drop the resource from state with `terraform state rm`, or create another namespace in the workspace first so this one is no longer the last.

-> **NOTE:** `resource_spec` can be adjusted after the namespace is created, in either direction. The target must not be smaller than the total already used by the namespace's resource queues; otherwise `ModifyNamespaceSpecV2` rejects it with `903099`. Those queues are not managed by this resource.

-> **NOTE:** Capacity changes are applied through `ModifyNamespaceSpecV2`. A namespace on a pay-as-you-go workspace reports its allocation as `elastic_resource_spec`, and one on a subscription workspace reports it as `guaranteed_resource_spec`. Before resizing, the provider reads the namespace's current remote billing allocation. If that read reports a hybrid namespace with both sides allocated, or if the allocated side differs from the side recorded in Terraform state, the provider rejects the update without calling `ModifyNamespaceSpecV2` and asks you to run `terraform refresh` and review the billing drift. For a valid single-sided update, the provider resizes the side the namespace currently uses; the request always carries both specifications, and the actually unallocated side is sent as `0/0`. To resize a hybrid namespace, change it in the Realtime Compute console or API, then run `terraform refresh`.

## Example Usage

Basic Usage

The namespace is created inside an existing workspace that still owns spare compute capacity, see the note above.

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "vvp_instance_id" {
  description = "ID of a Realtime Compute workspace that owns spare compute capacity"
}

resource "alicloud_realtime_compute_vvp_namespace" "default" {
  instance_id = var.vvp_instance_id
  namespace   = "terraform-example-ns"
  ha          = false

  resource_spec = [
    {
      cpu       = 2
      memory_gb = 8
    }
  ]
}
```

A workspace prepared for additional namespaces looks like this. Its `resource_spec` is `4/16` and its `default_namespace_resource_spec` is explicitly limited to `1/4`, so the default namespace takes `1/4` and enough workspace capacity remains for a `2/8` namespace. To use this workspace with the namespace example above, set `vvp_instance_id` to this workspace's ID. Without the explicit limit, the default namespace consumes the whole `resource_spec`; scale the workspace up before adding another namespace.

```terraform
variable "name" {
  default = "terraform-example"
}

variable "bucket_suffix" {
  description = "A globally unique suffix for the OSS bucket"
}

variable "zone_id" {
  default = "cn-hangzhou-i"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/21"
  zone_id      = var.zone_id
  vswitch_name = var.name
}

resource "alicloud_oss_bucket" "default" {
  bucket = "${var.name}-${var.bucket_suffix}"
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  storage {
    oss {
      bucket = alicloud_oss_bucket.default.bucket
    }
  }
  vvp_instance_name = var.name
  vpc_id            = alicloud_vpc.default.id
  vswitch_ids       = [alicloud_vswitch.default.id]
  payment_type      = "PayAsYouGo"

  default_namespace_resource_spec {
    cpu       = 1
    memory_gb = 4
  }

  resource_spec {
    cpu       = 4
    memory_gb = 16
  }
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew, String) The ID of the Realtime Compute instance that owns the namespace. Leading or trailing whitespace is rejected and is not silently trimmed.
* `namespace` - (Required, ForceNew, String) The name of the namespace. It must start with a lowercase letter, contain only lowercase letters, digits and hyphens, and cannot end with a hyphen. The name must be unique within the workspace and cannot be changed after creation; changing it forces replacement. Leading or trailing whitespace is rejected and is not silently trimmed. A workspace gets its default namespace automatically, named `<workspace_name>-default` (or `<workspace_name>-default-ha` when the workspace is multi-availability-zone).
* `ha` - (Optional, ForceNew, Computed, Bool) Whether the namespace is highly available. It can only be set when the namespace is created, and changing a configured value forces a new namespace; removing the argument keeps the value already in state. When it is omitted, the service decides, and a namespace created on a single-availability-zone workspace reports `false`. An HA namespace also needs HA capacity on the parent workspace: a workspace without it refuses the create with `903100`.
* `resource_spec` - (Optional, Computed, List) The resource specification (CU) of the namespace. A namespace requires at least 1 CU: `cpu` must be at least 1 and `memory_gb` must be exactly 4 times `cpu`. Removing it from an existing configuration keeps the specification already in state and does not resize the namespace; to change the specification, keep the block and change `cpu` and `memory_gb`. See [`resource_spec`](#resource_spec) below.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `resource_spec`

When configuring `resource_spec`, provide both of the following fields:

* `cpu` - (Optional, Computed, Int) The number of CPU cores. It must be at least 1, because a namespace requires at least 1 CU.
* `memory_gb` - (Optional, Computed, Int) The memory size in GB. It must be exactly 4 times `cpu`: the product rejects any other ratio, so the provider rejects it at plan time.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource supplied above. The value is formulated as `<instance_id>:<namespace>`.
* `gmt_create` - (Computed, Int) The creation time reported by the service, as a Unix epoch timestamp in milliseconds.
* `gmt_modified` - (Computed, Int) The last modification time reported by the service, as a Unix epoch timestamp in milliseconds.
* `guaranteed_resource_spec` - (Computed, List) The subscription (prepaid) capacity allocated to the namespace; empty for a pay-as-you-go namespace. See [`guaranteed_resource_spec`](#guaranteed_resource_spec) below.
* `elastic_resource_spec` - (Computed, List) The pay-as-you-go capacity ceiling of the namespace; empty for a subscription namespace. See [`elastic_resource_spec`](#elastic_resource_spec) below.
* `resource_used` - (Computed, List) The resource usage of the namespace. See [`resource_used`](#resource_used) below.
* `status` - (Computed, String) The lifecycle state reported by the service, for example `CREATING` (being created), `DELETING` (being deleted), `MODIFYING` (its resource specification is being changed), `SUCCESS` (the last operation succeeded) or `FAILED` (the last operation failed). The provider itself only depends on `SUCCESS`, which it waits for after create and update, and `FAILED`, which it reports as a failure.
* `tags` - (Computed, Map) The tags of the namespace.

---

### `guaranteed_resource_spec`

The `guaranteed_resource_spec` element supports the following:

* `cpu` - (Computed, Int) The number of CPU cores.
* `memory_gb` - (Computed, Int) The memory size in GB.

---

### `elastic_resource_spec`

The `elastic_resource_spec` element supports the following:

* `cpu` - (Computed, Int) The number of CPU cores.
* `memory_gb` - (Computed, Int) The memory size in GB.

---

### `resource_used`

The `resource_used` element supports the following:

* `cpu` - (Computed, Float) The used CPU cores.
* `cu` - (Computed, Float) The used compute units.
* `memory_gb` - (Computed, Float) The used memory size in GB.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Values use the Go duration syntax, for example `10m` or `1h`; an operation that is not set uses the default shown below:

* `create` - (String, Defaults to `5 mins`) Used when create the Vvp Namespace.
* `delete` - (String, Defaults to `5 mins`) Used when delete the Vvp Namespace.
* `update` - (String, Defaults to `5 mins`) Used when update the Vvp Namespace.

## Import

Realtime Compute Vvp Namespace can be imported using the id, e.g.

```shell
$ terraform import alicloud_realtime_compute_vvp_namespace.example <instance_id>:<namespace>
```
