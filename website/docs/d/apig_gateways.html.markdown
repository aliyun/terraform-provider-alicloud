---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_gateways"
sidebar_current: "docs-alicloud-datasource-apig-gateways"
description: |-
  Provides a list of Apig Gateway owned by an Alibaba Cloud account.
---

# alicloud_apig_gateways

This data source provides Apig Gateway available to the user.[What is Gateway](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateGateway)

-> **NOTE:** Available since v1.284.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Intranet"
  }
  log_config {
    sls {
      enable = "false"
    }
  }
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.1
  spec              = "apigw.small.x1"
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  zone_config {
    select_option = "Auto"
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  payment_type = "PayAsYouGo"
  gateway_name = var.name
}

data "alicloud_apig_gateways" "default" {
  ids          = [alicloud_apig_gateway.default.id]
  name_regex   = alicloud_apig_gateway.default.gateway_name
  gateway_name = var.name
}

output "alicloud_apig_gateway_example_id" {
  value = data.alicloud_apig_gateways.default.gateways.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Gateway IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Gateway name.
* `gateway_id` - (Optional, String) Cloud-native API gateway ID.
* `gateway_name` - (Optional, String) The name of the gateway.
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `tags` - (Optional, Map) The tag of the resource.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Gateway IDs.
* `names` - (List) A list of name of Gateways.
* `gateways` - A list of Gateway Entries.

---

### `gateways`

The gateways supports the following attributes:

* `create_from` - (String) The source from which the gateway was created.
* `create_time` - (Int) Creation timestamp.
* `environments` - The list of environments associated with the gateway.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `expire_time` - (Int) Timestamp indicating when the subscription expires.
* `gateway_edition` - (String) Gateway instance edition:.
* `gateway_id` - (String) Cloud-native API gateway ID.
* `gateway_name` - (String) Query by exact match of the gateway name.
* `gateway_type` - (String) The gateway type.
* `load_balancers` - The list of Gateway ingress addresses.
* `payment_type` - (String) Payment type:.
* `resource_group_id` - (String) The ID of the destination resource group.
* `security_group` - Security group of the gateway.
* `spec` - (String) Gateway specification:.
* `status` - (String) Gateway status:.
* `sub_domain_infos` - List of second-level domain names.
* `tags` - (Map) The tag of the resource.
* `target_version` - (String) The target version of the gateway instance.
* `update_time` - (Int) The timestamp when the resource was last updated.
* `vswitch` - The vSwitch associated with the gateway.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `version` - (String) The current running version of the gateway instance.
* `vpc` - The Virtual Private Cloud (VPC) associated with the gateway.
* `zones` - The list of zones associated with the gateway.
* `id` - (String) The ID of the resource supplied above.

---

### `gateways-environments`

The environments supports the following attributes:

* `alias` - (String) The alias of the environment.
* `environment_id` - (String) The ID of the environment.
* `name` - (String) The name of the environment.

---

### `gateways-load_balancers`

The load_balancers supports the following attributes:

* `address` - (String) The address of the load balancer for the gateway.
* `address_ip_version` - (String) IP version:.
* `address_type` - (String) Load balancer address type:.
* `gateway_default` - (Bool) Indicates whether this is the default ingress address of the gateway.
* `ipv4_addresses` - (List) The list of IPv4 addresses.
* `ipv6_addresses` - (List) The list of IPv6 addresses.
* `load_balancer_id` - (String) The ID of the load balancer associated with the gateway.
* `mode` - (String) Load balancing provisioning mode for the gateway:.
* `ports` - The list of listening ports.
* `status` - (String) Load balancer status:.
* `type` - (String) Load balancer type:.

---

### `gateways-load_balancers-ports`

The ports supports the following attributes:

* `port` - (Int) The port number of the load balancer listener.
* `protocol` - (String) Protocol:.

---

### `gateways-security_group`

The security_group supports the following attributes:

* `name` - (String) The name of the security group.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `security_group_id` - (String) The ID of the security group.

---

### `gateways-sub_domain_infos`

The sub_domain_infos supports the following attributes:

* `domain_id` - (String) The ID of the secondary domain name for the gateway.
* `name` - (String) The name of the secondary domain associated with the gateway.
* `network_type` - (String) Network type:.
* `protocol` - (String) The protocol used by the secondary domain name.

---

### `gateways-vswitch`

The vswitch supports the following attributes:

* `name` - (String) The name of the virtual switch associated with the gateway.
* `vswitch_id` - (String) The ID of the virtual switch.

---

### `gateways-vpc`

The vpc supports the following attributes:

* `name` - (String) The name of the VPC gateway.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `vpc_id` - (String) The ID of the VPC network associated with the gateway.

---

### `gateways-zones`

The zones supports the following attributes:

* `name` - (String) The name of the availability zone for the gateway.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `vswitch_id` - (String) The ID of the virtual switch in the availability zone.
* `zone_id` - (String) The ID of the availability zone for the gateway.
