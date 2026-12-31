---
subcategory: "Container Service for Kubernetes (ACK)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cs_kubernetes_node_pool_components"
description: |-
  Provides a list of available node components for an ACK node pool.
---

# alicloud_cs_kubernetes_node_pool_components

This data source queries node components that can be installed in an ACK node pool using `ListNodePoolComponents`.

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_instance_types" "default" {
  availability_zone    = data.alicloud_zones.default.zones.0.id
  kubernetes_node_role = "Worker"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = "10.4.0.0/24"
  zone_id    = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_cs_managed_kubernetes" "default" {
  name                 = var.name
  cluster_spec         = "ack.pro.small"
  vswitch_ids          = [alicloud_vswitch.default.id]
  new_nat_gateway      = true
  pod_cidr             = cidrsubnet("10.0.0.0/8", 8, 36)
  service_cidr         = cidrsubnet("172.16.0.0/16", 4, 7)
  slb_internet_enabled = true
}

resource "alicloud_cs_kubernetes_node_pool" "default" {
  node_pool_name       = var.name
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.default.instance_types.0.id]
  system_disk_category = "cloud_essd"
  system_disk_size     = 40
}

# Query components for an existing node pool.
data "alicloud_cs_kubernetes_node_pool_components" "default" {
  cluster_id  = alicloud_cs_managed_kubernetes.default.id
  nodepool_id = alicloud_cs_kubernetes_node_pool.default.node_pool_id
}

output "first_component_version" {
  value = data.alicloud_cs_kubernetes_node_pool_components.default.components.0.version
}
```

Query available components before creating a node pool:

```terraform
data "alicloud_cs_kubernetes_node_pool_components" "pre_create" {
  cluster_id     = alicloud_cs_managed_kubernetes.default.id
  nodepool_type  = "ess"
  instance_types = [data.alicloud_instance_types.default.instance_types.0.id]
  image_type     = "AliyunLinux4ContainerOptimized"
}
```

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Required) The ID of the ACK cluster.
* `nodepool_id` - (Optional) The ID of an existing node pool. When specified, only `nodepool_id` and paging parameters are sent, and the other context arguments are ignored.
* `nodepool_type` - (Optional) The node pool type used when querying components before node pool creation. Valid values: `ess`, `hybrid`, `edge`, `lingjun`. Required when `nodepool_id` is not specified.
* `instance_types` - (Optional, List) The instance types used to filter available components when `nodepool_id` is not specified, for example `ecs.c7.large`; see [Instance types](https://www.alibabacloud.com/help/ecs/user-guide/instance-types) for valid values. Required in pre-creation mode; encoded as a JSON array in the request.
* `image_id` - (Optional) The image ID used to filter available components. Exactly one of `image_id` and `image_type` must be specified when `nodepool_id` is not specified.
* `image_type` - (Optional) The image type used to filter available components, for example `AliyunLinux3`. Exactly one of `image_id` and `image_type` must be specified when `nodepool_id` is not specified.

  -> **NOTE:** When `nodepool_id` is not specified, `nodepool_type`, non-empty `instance_types`, and exactly one of `image_id` or `image_type` are required.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - A stable hash generated from the query conditions and returned components.
* `components` - A list of available node components, sorted by `(name, version)`. All pages are fetched automatically and an empty list is returned when no components match.

---

### `components`

The components supports the following attributes:

* `name` - The name of the node component.
* `version` - The version of the node component.
* `config_schema` - The JSON schema describing the component's custom configuration, returned as-is.
