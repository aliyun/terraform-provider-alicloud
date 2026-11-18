---
subcategory: "Serverless App Engine (SAE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sae_load_balancer_nlb"
sidebar_current: "docs-alicloud-resource-sae-load-balancer-nlb"
description: |-
  Provides an Alicloud Serverless App Engine (SAE) Application NLB (Network Load Balancer) Attachment resource.
---

# alicloud_sae_load_balancer_nlb

Provides an Alicloud Serverless App Engine (SAE) Application NLB (Network Load Balancer) Attachment resource.

For information about Serverless App Engine (SAE) NLB Attachment and how to use it, see [BindNlb](https://www.alibabacloud.com/help/en/sae/latest/bindnlb).

-> **NOTE:** Available since v2.3.0.

-> **NOTE:** The NLB instance must be a private network NLB instance that is deployed in the same VPC and vSwitch zones as the application.

## Example Usage

```terraform
variable "name" {
  default = "tf-example"
}

data "alicloud_regions" "default" {
  current = true
}

data "alicloud_nlb_zones" "default" {
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  count        = 2
  vswitch_name = "${var.name}-${count.index}"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, count.index)
  zone_id      = data.alicloud_nlb_zones.default.zones[count.index].id
}

resource "alicloud_nlb_load_balancer" "default" {
  load_balancer_name = var.name
  address_type       = "Intranet"
  vpc_id             = alicloud_vpc.default.id

  zone_mappings {
    vswitch_id = alicloud_vswitch.default.0.id
    zone_id    = data.alicloud_nlb_zones.default.zones.0.id
  }

  zone_mappings {
    vswitch_id = alicloud_vswitch.default.1.id
    zone_id    = data.alicloud_nlb_zones.default.zones.1.id
  }
}

resource "alicloud_sae_namespace" "default" {
  namespace_id          = "${data.alicloud_regions.default.regions.0.id}:${var.name}"
  namespace_name        = var.name
  namespace_description = var.name
}

resource "alicloud_sae_application" "default" {
  app_name        = var.name
  app_description = var.name
  namespace_id    = alicloud_sae_namespace.default.namespace_id
  image_url       = "registry-vpc.${data.alicloud_regions.default.regions.0.id}.aliyuncs.com/lxepoo/apache-php5"
  package_type    = "Image"
  jdk             = "Open JDK 8"
  vpc_id          = alicloud_vpc.default.id
  vswitch_id      = alicloud_vswitch.default.0.id
  timezone        = "Asia/Shanghai"
  replicas        = 1
  cpu             = 500
  memory          = 2048
}

resource "alicloud_sae_load_balancer_nlb" "default" {
  app_id       = alicloud_sae_application.default.id
  nlb_id       = alicloud_nlb_load_balancer.default.id
  address_type = "Intranet"

  zone_mappings = [
    {
      vswitch_id = alicloud_vswitch.default.0.id
      zone_id    = data.alicloud_nlb_zones.default.zones.0.id
    },
    {
      vswitch_id = alicloud_vswitch.default.1.id
      zone_id    = data.alicloud_nlb_zones.default.zones.1.id
    },
  ]

  listeners = [
    {
      protocol    = "TCP"
      port        = 80
      target_port = 8080
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `app_id` - (Required, ForceNew) The ID of the SAE application.
* `nlb_id` - (Required, ForceNew) The ID of the NLB instance bound to the application.
* `listeners` - (Required) The listeners of the NLB instance. See [`listeners`](#listeners) below.
* `address_type` - (Optional, ForceNew, Computed) The address type of the NLB instance. Valid values: `Internet`, `Intranet`. It defaults to the address type of the NLB instance when it is not specified.
* `zone_mappings` - (Optional, ForceNew, Computed) The zone and vSwitch mappings used by the NLB instance. See [`zone_mappings`](#zone_mappings) below. It defaults to the zone mappings of the NLB instance when it is not specified. At least two zone mappings are required when the region supports two or more zones.

### `listeners`

The listeners support the following:

* `protocol` - (Required) The protocol of the listener. Valid values: `TCP`, `UDP`, `TCPSSL`.
* `port` - (Required) The frontend port of the listener. Valid values: `0` to `65535`.
* `target_port` - (Required) The backend port of the listener. Valid values: `0` to `65535`.
* `cert_ids` - (Optional) The IDs of the server certificates. It is required when `protocol` is `TCPSSL`. Multiple certificate IDs are separated by commas (`,`).

-> **NOTE:** Changing `protocol` or `port` replaces the listener. Changing `target_port` or `cert_ids` rebinds the listener with the new value.

### `zone_mappings`

The zone mappings support the following:

* `zone_id` - (Required) The ID of the zone.
* `vswitch_id` - (Required) The ID of the vSwitch in the zone.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID. The value is the same as the application ID.
* `dns_name` - The DNS name of the NLB instance.
* `created_by_sae` - Whether the NLB instance is created by SAE.

## Import

The resource can be imported using the application ID, e.g.

```shell
$ terraform import alicloud_sae_load_balancer_nlb.example <app_id>
```

-> **NOTE:** An application can be bound to more than one NLB instance, but the resource identity is the application ID. Import succeeds only when exactly one NLB instance is bound to the application. When multiple NLB instances are bound, import it while only one instance is bound, or manage the bindings outside of this resource.
