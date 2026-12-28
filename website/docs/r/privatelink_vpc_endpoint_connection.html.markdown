---
subcategory: "PrivateLink"
layout: "alicloud"
page_title: "Alicloud: alicloud_privatelink_vpc_endpoint_connection"
description: |-
  Provides a Alicloud Private Link Vpc Endpoint Connection resource.
---

# alicloud_privatelink_vpc_endpoint_connection

Provides a Private Link Vpc Endpoint Connection resource.

vpc endpoint connection.

For information about Private Link Vpc Endpoint Connection and how to use it, see [What is Vpc Endpoint Connection](https://www.alibabacloud.com/help/en/privatelink/latest/api-privatelink-2020-04-15-enablevpcendpointzoneconnection).

-> **NOTE:** Available since v1.110.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_privatelink_vpc_endpoint_connection&exampleId=7e20e297-870e-96ec-95b7-916d8fc59ce53754ad57&activeTab=example&spm=docs.r.privatelink_vpc_endpoint_connection.0.7e20e29787&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf_example"
}

data "alicloud_nlb_zones" "example" {
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "10.0.0.0/8"
}

resource "alicloud_vswitch" "example" {
  vswitch_name = var.name
  cidr_block   = "10.1.0.0/16"
  vpc_id       = alicloud_vpc.example.id
  zone_id      = data.alicloud_nlb_zones.example.zones.0.id
}

resource "alicloud_security_group" "example" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.example.id
}

resource "alicloud_privatelink_vpc_endpoint_service" "example" {
  service_description    = var.name
  connect_bandwidth      = 3072
  auto_accept_connection = false
  service_resource_type  = "nlb"
}

resource "alicloud_vpc" "service" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "service_a" {
  vswitch_name = var.name
  cidr_block   = "172.16.1.0/24"
  vpc_id       = alicloud_vpc.service.id
  zone_id      = data.alicloud_nlb_zones.example.zones.0.id
}

resource "alicloud_vswitch" "service_b" {
  vswitch_name = var.name
  cidr_block   = "172.16.2.0/24"
  vpc_id       = alicloud_vpc.service.id
  zone_id      = data.alicloud_nlb_zones.example.zones.1.id
}

resource "alicloud_nlb_load_balancer" "example" {
  load_balancer_name = var.name
  vpc_id             = alicloud_vpc.service.id
  address_type       = "Intranet"

  zone_mappings {
    vswitch_id = alicloud_vswitch.service_a.id
    zone_id    = data.alicloud_nlb_zones.example.zones.0.id
  }

  zone_mappings {
    vswitch_id = alicloud_vswitch.service_b.id
    zone_id    = data.alicloud_nlb_zones.example.zones.1.id
  }
}

resource "alicloud_privatelink_vpc_endpoint_service_resource" "example" {
  service_id    = alicloud_privatelink_vpc_endpoint_service.example.id
  resource_id   = alicloud_nlb_load_balancer.example.id
  resource_type = "nlb"
  zone_id       = data.alicloud_nlb_zones.example.zones.0.id
}

resource "alicloud_privatelink_vpc_endpoint" "example" {
  service_id         = alicloud_privatelink_vpc_endpoint_service_resource.example.service_id
  security_group_ids = [alicloud_security_group.example.id]
  vpc_id             = alicloud_vpc.example.id
  vpc_endpoint_name  = var.name
}

resource "alicloud_privatelink_vpc_endpoint_connection" "example" {
  endpoint_id          = alicloud_privatelink_vpc_endpoint.example.id
  service_id           = alicloud_privatelink_vpc_endpoint.example.service_id
  bandwidth            = "1024"
  traffic_control_mode = "BandwidthLimit"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_privatelink_vpc_endpoint_connection&spm=docs.r.privatelink_vpc_endpoint_connection.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `bandwidth` - (Optional, Computed, Int) The bandwidth of the endpoint connection. Unit: Mbit/s. Valid values vary based on the service resource type:
  - `NLB`: `100` to `50000`.
  - `ALB`: `100` to `25000`.
  - `CLB`: `100` to `10240`; default `3072`.
  - `GWLB`: `100` to `25000`.
* `traffic_control_mode` - (Optional, Computed, String) The traffic control mode of the endpoint connection. Valid values: `Scalability` and `BandwidthLimit`. When the value is `BandwidthLimit`, the `bandwidth` parameter takes effect and specifies the bandwidth upper limit. When the value is `Scalability`, the bandwidth is auto-elastic and the `bandwidth` parameter is ignored.
  - When the service resource is NLB, `traffic_control_mode` defaults to `Scalability`. You can set it to `BandwidthLimit` and modify `bandwidth` to provide a bandwidth limit.
  - When the service resource is CLB, only `BandwidthLimit` is supported, which provides a default rate limit for each endpoint.
  - When the service resource is GWLB, only `Scalability` is supported.
* `dry_run` - (Optional, Bool) Specifies whether to perform only a dry run, without performing the actual request. Defaults to `false`. Valid values:
  - `true`: performs only a dry run. The system checks the request for potential issues, including missing parameter values, incorrect request syntax, and service limits. If the request fails the dry run, an error message is returned. If the request passes the dry run, the DryRunOperation error code is returned.
  - `false`: performs a dry run and performs the actual request. If the request passes the dry run, a 2xx HTTP status code is returned and the operation is performed.
* `endpoint_id` - (Required, ForceNew, String) The endpoint ID.
* `service_id` - (Required, ForceNew, String) The endpoint service ID.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<service_id>:<endpoint_id>`.
* `status` - (String) The state of the endpoint connection.
* `endpoint_owner_id` - (Int) The owner ID of the endpoint.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Vpc Endpoint Connection.
* `delete` - (Defaults to 5 mins) Used when delete the Vpc Endpoint Connection.
* `update` - (Defaults to 5 mins) Used when update the Vpc Endpoint Connection.

## Import

Private Link Vpc Endpoint Connection can be imported using the id, which consists of service_id and endpoint_id, e.g.

```shell
$ terraform import alicloud_privatelink_vpc_endpoint_connection.example <service_id>:<endpoint_id>
```
