---
subcategory: "HSM"
layout: "alicloud"
page_title: "Alicloud: alicloud_hsm_cluster"
description: |-
  Provides an HSM cluster resource.
---

# alicloud_hsm_cluster

Provides an HSM (Hardware Security Module, also known as CipherHub / 数据加密服务) cluster resource. Creation submits an asynchronous `QuickDeployCluster` job that deploys the given purchased HSM instances into a new cluster; the cluster itself is free, and only the HSM instances are billed.

-> **NOTE:** Available since v2.7.0. The HSM control-plane APIs use API version 2023-11-13.

-> **NOTE:** The HSM instances must be **purchased before** the cluster is created; purchasing instances is out of the scope of this resource. The instance membership and the vSwitch membership are fixed at deployment time, so changing the members of `instance_id_list` or `vswitch_id_list` forces a replacement of the cluster; reordering the same members does not.

-> **NOTE:** Deleting a cluster requires all of its HSM instances to be released or unbound first; deleting a non-empty cluster fails with a `DeleteCluster.IncorrectState` error.

## Example Usage

### Basic Usage

```terraform
variable "name" {
  default = "tf-example"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default-a" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/21"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = "${var.name}-a"
}

resource "alicloud_vswitch" "default-b" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.8.0/21"
  zone_id      = data.alicloud_zones.default.zones.1.id
  vswitch_name = "${var.name}-b"
}

resource "alicloud_hsm_cluster" "default" {
  cluster_name     = var.name
  vpc_id           = alicloud_vpc.default.id
  vswitch_id_list  = [alicloud_vswitch.default-a.id, alicloud_vswitch.default-b.id]
  instance_id_list = ["hsm-instance-id-1", "hsm-instance-id-2"]
  whitelist        = ["10.0.0.1", "10.0.0.2"]
}
```

## Argument Reference

The following arguments are supported:

* `cluster_name` - (Required, String) The name of the cluster. It must be unique within the region. Renaming is supported in place; leading and trailing whitespace is not trimmed.
* `instance_id_list` - (Required, ForceNew, List) The ids of at least two purchased HSM instances deployed into the cluster. The ids must exist before creation, and the membership is fixed at deployment time, so changing a member id forces a replacement; reordering the same ids is an in-place no-op.
* `vpc_id` - (Required, ForceNew, String) The id of the VPC the cluster is deployed in.
* `vswitch_id_list` - (Required, ForceNew, List) The ids of at least two vSwitches in different availability zones of the VPC. The subnet membership is fixed at deployment time, so changing a member id forces a replacement; reordering the same ids is an in-place no-op.
* `whitelist` - (Optional, List) The IP whitelist of the cluster. The create API takes a list, while the update API and the `GetCluster` response use a comma-separated string; the provider joins and splits the values accordingly. An update that sets the list to empty clears the whitelist, and a refresh that reads no whitelist field reports an empty whitelist, so a whitelist emptied outside Terraform shows up as drift.
* `cert_managed` - (Optional, ForceNew, Bool) Whether the cluster certificates are managed by KMS. This is a deployment-time setting.
* `timeouts` - (Optional, Block) The timeouts block. See [timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - The ID of the cluster.
* `status` - The status of the cluster. Valid values: `NEW`, `INITIALIZED`, `DELETED`, `SYNCHRONIZING`, `TO_DELETE`.
* `create_time` - The creation time of the cluster in milliseconds since the epoch.
* `region_id` - The region the cluster belongs to.
* `device_type` - The device type of the cluster's instances.
* `cluster_csr` - (Sensitive) The certificate signing request of the cluster.
* `cluster_certificate` - (Sensitive) The certificate of the cluster.
* `cluster_owner_certificate` - (Sensitive) The owner certificate of the cluster.
* `size` - The size of the cluster.
* `cluster_mode` - The mode of the cluster.
* `entity_cert_expire_time` - The expiry time of the entity certificate.
* `kms_instance_id` - The id of the KMS instance the cluster is bound to.
* `zones` - The vSwitches and availability zones of the cluster. See [`zones`](#zones) below.
* `instances` - The HSM instances deployed in the cluster. See [`instances`](#instances) below.

---

### `zones`

The `zones` supports the following:

* `vswitch_id` - The id of the vSwitch.
* `zone_id` - The id of the availability zone.

---

### `instances`

The `instances` supports the following:

* `instance_id` - The id of the HSM instance.
* `node_id` - The node id of the HSM instance in the cluster.
* `master` - Whether the instance is the master node of the cluster.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration-0-11/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when creating the cluster (including waiting for the deployment job to complete).
* `update` - (Defaults to 10 mins) Used when updating the cluster.
* `delete` - (Defaults to 10 mins) Used when deleting the cluster.

## Import

HSM cluster can be imported using the id, e.g.

```shell
$ terraform import alicloud_hsm_cluster.example <cluster_id>
```
