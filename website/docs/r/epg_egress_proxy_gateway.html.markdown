---
subcategory: "Egress Proxy Gateway (EPG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_epg_egress_proxy_gateway"
description: |-
  Provides an Alicloud Egress Proxy Gateway resource.
---

# alicloud_epg_egress_proxy_gateway

Provides an Egress Proxy Gateway resource. An egress proxy gateway is deployed in a VPC and provides listeners through which outbound traffic is forwarded according to the referenced egress proxy configuration.

For information about Egress Proxy Gateway (EPG) and how to use it, see [What is Egress Proxy Gateway](https://www.alibabacloud.com/help/en/epg/what-is-epg).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** If the region supports two or more availability zones, at least two zone mappings are required. The availability zones in `zone_mappings` must be enabled for EPG in the target region; use the EPG `DescribeZones` API to list the enabled zones.

-> **NOTE:** When a create request ends without a readable gateway ID (for example a timeout, a server error or a response without `EgressProxyGatewayId`), the provider replays the identical create request with the same `ClientToken` for a bounded number of attempts. If the gateway ID is still unavailable, it performs a read-only lookup of gateways with the requested name, VPC and configuration and reports the candidates in the error. The provider never automatically adopts, updates, or deletes a matching gateway; verify the candidates through the EPG API and import the matching gateway with `terraform import` before retrying.

-> **NOTE:** When an argument change replaces the gateway, `egress_proxy_gateway_name`, `zone_mappings`, `listener_properties` and `tls_intercept_properties` must be known at plan time. The old gateway is destroyed before the replacement is created, so values resolved only at apply time are rejected during plan instead of failing after the destroy.

## Example Usage

Basic Usage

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
  default = "terraform-example"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.0.0/24"
  zone_id      = "cn-hangzhou-f"
  vswitch_name = var.name
}

resource "alicloud_vswitch" "second" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.1.0/24"
  zone_id      = "cn-hangzhou-k"
  vswitch_name = "${var.name}-2"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
}

resource "alicloud_epg_egress_proxy_gateway" "default" {
  egress_proxy_gateway_name     = var.name
  vpc_id                        = alicloud_vpc.default.id
  egress_proxy_configuration_id = alicloud_epg_egress_proxy_configuration.default.id
  zone_mappings = [
    {
      zone_id    = alicloud_vswitch.default.zone_id
      vswitch_id = alicloud_vswitch.default.id
    },
    {
      zone_id    = alicloud_vswitch.second.zone_id
      vswitch_id = alicloud_vswitch.second.id
    }
  ]
  listener_properties = [
    {
      port     = 8080
      protocol = "HTTP"
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `egress_proxy_gateway_name` - (Required, String) The name of the egress proxy gateway. It is 2 to 128 characters long, must start with a letter or a Chinese character, and may contain digits, periods (`.`), underscores (`_`) and hyphens (`-`).
* `vpc_id` - (Required, ForceNew, String) The ID of the VPC the gateway belongs to. The VSwitches in `zone_mappings` must belong to this VPC. Changing the VPC replaces the gateway.
* `egress_proxy_configuration_id` - (Required, ForceNew, String) The ID of the egress proxy configuration the gateway uses. Changing the configuration replaces the gateway.
* `zone_mappings` - (Required, ForceNew, Set) The availability zone and VSwitch mappings. At least one mapping is required. If the region supports two or more zones, at least two mappings are required. A gateway supports at most 20 zone mappings. See [`zone_mappings`](#zone_mappings) below.
* `listener_properties` - (Required, Set) The listeners of the gateway. At least one listener is required when creating or replacing the gateway, and the same port cannot be used by more than one listener on the same gateway. The provider sends listeners in batches of at most 20 per request: when creating a gateway with more than 20 listeners, it creates the gateway with the first 20 listeners and adds the remaining listeners in batches of at most 20 through the update API; listener updates are also applied in batches of at most 20. An existing gateway can be updated to an empty set to remove all listeners. Adding or removing a listener updates the gateway in place. See [`listener_properties`](#listener_properties) below.
* `tls_intercept_properties` - (Optional, Object) The TLS interception properties. Omitting the argument keeps the existing TLS interception setting. See [`tls_intercept_properties`](#tls_intercept_properties) below.
* `default_egress_proxy_ip_pool_id` - (Optional, String) The ID of the default egress proxy IP pool. Traffic that matches no egress rule uses this pool. It can be configured at creation and the provider applies it through the gateway update API after creation. Removing the argument from the configuration keeps the stored value.
* `description` - (Optional, String) The description of the gateway. It is 2 to 256 characters long and may contain Chinese characters, ASCII letters, digits, commas (`,`), periods (`.`), semicolons (`;`), forward slashes (`/`), at signs (`@`), underscores (`_`) and hyphens (`-`). Removing the argument from the configuration keeps the stored description.
* `resource_group_id` - (Optional, String) The ID of the resource group. Changing the resource group moves the gateway to the target resource group. Removing the argument from the configuration keeps the stored value.
* `tags` - (Optional, Map of String) A map of tags assigned to the gateway. Updating the map adds, changes or removes tags through the EPG tag APIs.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `zone_mappings`

The following arguments are supported:

* `zone_id` - (Required, String) The availability zone ID. It must be an availability zone enabled for EPG in the target region; use the EPG `DescribeZones` API to list the enabled zones. Each entry in `zone_mappings` must use a distinct `zone_id`.
* `vswitch_id` - (Required, String) The ID of the VSwitch in the availability zone. It must belong to `vpc_id`. Each entry in `zone_mappings` must use a distinct `vswitch_id`.

---

### `listener_properties`

The following arguments are supported:

* `port` - (Required, Int) The listener port. Valid values: `1` to `65535`. Each listener on the gateway must use a distinct port.
* `protocol` - (Required, String) The listener protocol. Valid values: `HTTP` and `HTTPS`.

  -> **NOTE:** Changing the protocol of an existing listener on the same port is not atomic: the provider removes the old listener and waits for the gateway to become `Active` before adding the new listener, which may interrupt traffic on that port, so schedule a maintenance window for the change. If adding the new listener fails, the old listener may already have been removed while the Terraform state still shows the previous listener; the provider does not roll the change back automatically. On failure, first call `GetEgressProxyGatewayAttribute` to verify the actual listeners and the gateway status, fix the cause of the failure, then run `terraform plan` to review the change and `terraform apply` to add the target listener. To restore the original protocol, change the configuration back to its original value, run `terraform plan` and `terraform apply` again, and verify the gateway in the cloud.

---

### `tls_intercept_properties`

The following arguments are supported:

* `tls_intercept_mode` - (Required, String) The TLS interception mode. Valid values: `enable` and `disable`.
* `private_ca_certificate_id` - (Required, String) The ID of the private CA certificate. Both keys must be written when `tls_intercept_properties` is configured. It must not be empty when `tls_intercept_mode` is `enable`; when `tls_intercept_mode` is `disable`, set it to `null` or an empty string.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The resource ID of the egress proxy gateway. It equals `egress_proxy_gateway_id`.
* `egress_proxy_gateway_id` - (String) The ID of the egress proxy gateway generated by the API.
* `status` - (String) The status of the gateway. Valid values: `Provisioning`, `Active`, `Configuring` and `Inactive`.
* `dns_name` - (String) The DNS name of the gateway.
* `create_time` - (String) The time the gateway was created, in UTC.
* `resource_group_id` - (String) The ID of the resource group returned by the API.
* `region_id` - (String) The ID of the region.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 15 mins) Used when creating the Egress Proxy Gateway.
* `update` - (Defaults to 15 mins) Used when updating the Egress Proxy Gateway.
* `delete` - (Defaults to 15 mins) Used when deleting the Egress Proxy Gateway.

## Import

Egress Proxy Gateway can be imported using the id, e.g.

```shell
$ terraform import alicloud_epg_egress_proxy_gateway.example <id>
```
