---
subcategory: "Container Service for Kubernetes (ACK)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cs_kubernetes_addon"
description: |-
  Lists installed Alicloud ACK cluster addons.
---

# alicloud_cs_kubernetes_addon

Lists addons installed in an ACK cluster through [terraform query](https://developer.hashicorp.com/terraform/cli/commands/query). To discover addons that are available but not installed, use the `alicloud_cs_kubernetes_addons` data source instead.

For information about ACK addons and how to manage them, see [What is kubernetes addon](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/developer-reference/api-install-a-component-in-an-ack-cluster).

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** Running `terraform query` requires Terraform CLI v1.14 or later.

## Example Usage

Basic Usage

```terraform
list "alicloud_cs_kubernetes_addon" "installed" {
  provider = alicloud

  config {
    cluster_id = "c-example"
    name_regex = "^metrics-"
  }
}
```

Including the full resource details in the results

```terraform
list "alicloud_cs_kubernetes_addon" "installed_with_resource_data" {
  provider = alicloud

  include_resource = true

  config {
    cluster_id = "c-example"
    name_regex = "^metrics-"
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `cluster_id` - (Required, String) The ID of the ACK cluster.
* `name_regex` - (Optional, String) A regex string to filter installed addons by name.

Each result carries the identity attributes `cluster_id` and `name`.

The built-in `include_resource` argument controls whether each result includes the full addon resource details. It defaults to `false`, which returns only the identity. Setting it to `true` makes an additional detail request for each listed addon and returns the resource attributes documented on the [alicloud_cs_kubernetes_addon resource page](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/cs_kubernetes_addon).

When generating configuration with `terraform query -generate-config-out`, Terraform requests the full resource data needed for configuration generation automatically; you do not need to set `include_resource = true` in the list block used for discovery.
