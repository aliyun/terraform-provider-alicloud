---
subcategory: "Serverless App Engine (SAE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sae_load_balancer_nlb"
sidebar_current: "docs-alicloud-datasource-sae-load-balancer-nlb"
description: |-
  Provides a data source to query the NLB (Network Load Balancer) bindings of a Serverless App Engine (SAE) application.
---

# alicloud_sae_load_balancer_nlb

This data source provides the NLB (Network Load Balancer) bindings of a Serverless App Engine (SAE) application.

-> **NOTE:** Available since vTBD (to be confirmed).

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
  default = "tfsaenlbdocds"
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

data "alicloud_sae_load_balancer_nlb" "default" {
  app_id = alicloud_sae_load_balancer_nlb.default.app_id
}

output "first_nlb_id" {
  value = data.alicloud_sae_load_balancer_nlb.default.instances.0.nlb_id
}
```

## Argument Reference

The following arguments are supported:

* `app_id` - (Required, String) The ID of the SAE application. The query fails when the application does not exist.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The data source ID. The value is the same as `app_id`.
* `instances` - (List) The NLB instances bound to the application. The list is empty when the application exists but no NLB instance is bound to it. See [`instances`](#instances) below.

---

### `instances`

The instances support the following:

* `nlb_id` - (String) The ID of the NLB instance.
* `dns_name` - (String) The DNS name of the NLB instance.
* `created_by_sae` - (Boolean) Whether the NLB instance is created by SAE.
* `listeners` - (List) The listeners of the NLB instance. See [`listeners`](#instances-listeners) below.

---

### `instances-listeners`

The listeners support the following:

* `protocol` - (String) The protocol of the listener. Valid values: `TCP`, `UDP`, `TCPSSL`.
* `port` - (Number) The frontend port of the listener.
* `target_port` - (Number) The backend port of the listener.
* `status` - (String) The status of the listener. Valid values: `Creating`, `Configuring`, `Bounded`, `Unbinding`, `Failed`.
* `cert_ids` - (String) The IDs of the server certificates, separated by commas (`,`).
