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

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** The NLB instance must be deployed in the same VPC and vSwitch zones as the application. A private network (`Intranet`) NLB instance is recommended for application access.

-> **NOTE:** An application can be bound to more than one NLB instance. Use `<application_id>:<nlb_id>` to import a specific binding without ambiguity. Importing with only the application ID remains available when exactly one NLB instance is bound.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "tfsaenlbdocres"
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
      cert_ids    = ""
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `app_id` - (Required, ForceNew, String) The ID of the SAE application.
* `nlb_id` - (Required, ForceNew, String) The ID of the NLB instance bound to the application.
* `listeners` - (Required, Set) The listeners of the NLB instance. It must contain at least one item. See [`listeners`](#listeners) below.
* `address_type` - (Optional, ForceNew, Computed, String) The address type of the NLB instance. Valid values: `Internet`, `Intranet`. It defaults to the address type of the NLB instance when it is not specified. Omitting it after a value already exists in state preserves the current value instead of re-deriving it.
* `zone_mappings` - (Optional, ForceNew, Computed, Set) The zone and vSwitch mappings used by the NLB instance. See [`zone_mappings`](#zone_mappings) below. It defaults to the zone mappings of the NLB instance when it is not specified. When the region supports two or more zones, `BindNlb` requires at least two mappings; one mapping is valid only for a single-zone region. The Provider checks an explicitly configured single mapping against the NLB instance and rejects it when the instance has multiple mappings. Omitting this argument after a value already exists in state preserves the current value. An explicitly empty set (`zone_mappings = []`) is invalid; configure the required mappings or omit the argument.

---

### `listeners`

The listeners support the following:

* `protocol` - (Required, String) The protocol of the listener. Valid values: `TCP`, `UDP`, `TCPSSL`.
* `port` - (Required, Number) The frontend port of the listener. Valid values: `0` to `65535`.
* `target_port` - (Required, Number) The backend port of the listener. Valid values: `0` to `65535`.
* `cert_ids` - (Required, String) The IDs of the server certificates. Multiple certificate IDs are separated by commas (`,`). It must be set to an empty string (`""`) when `protocol` is not `TCPSSL`. For `TCPSSL`, upload a certificate with `alicloud_ssl_certificates_service_certificate` and reference its exported global identifier, for example `cert_ids = alicloud_ssl_certificates_service_certificate.default.cert_identifier`. The `cert_identifier` value has the `<certificate_id>-<region_id>` format.

  -> **NOTE:** Changing `protocol` or `port` unbinds the old listener and binds the new one. Changing `target_port` or `cert_ids` unbinds the listener and binds it again with the new value, so the listener is briefly unavailable.

---

### `zone_mappings`

The zone mappings support the following:

* `zone_id` - (Required, String) The ID of the zone.
* `vswitch_id` - (Required, String) The ID of the vSwitch in the zone.

  -> **NOTE:** The maximum number of zone mappings is not validated by this resource; keep it within the zone limit supported by the NLB instance.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The binding ID in `<application_id>:<nlb_id>` format.
* `dns_name` - (String) The DNS name of the NLB instance.
* `created_by_sae` - (Boolean) Whether the NLB instance is created by SAE.

## Import

The resource can be imported using `<application_id>:<nlb_id>`, e.g.

```shell
$ terraform import alicloud_sae_load_balancer_nlb.example <application_id>:<nlb_id>
```

When exactly one NLB instance is bound to the application, the application ID alone can also be used.
