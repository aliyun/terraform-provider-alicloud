---
subcategory: "Application Load Balancer (ALB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_alb_load_balancers"
sidebar_current: "docs-alicloud-datasource-alb-load-balancers"
description: |-
  Provides a list of Alb Load Balancers to the user.
---

# alicloud_alb_load_balancers

This data source provides the Alb Load Balancers of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.132.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_resource_manager_resource_groups" "default" {
}

data "alicloud_alb_zones" "default" {
}

resource "alicloud_vpc" "default" {
  vpc_name    = var.name
  cidr_block  = "192.168.0.0/16"
  enable_ipv6 = "true"
}

resource "alicloud_eip" "zone_a" {
  bandwidth            = "10"
  internet_charge_type = "PayByTraffic"
}

resource "alicloud_vswitch" "zone_a" {
  vswitch_name         = var.name
  vpc_id               = alicloud_vpc.default.id
  cidr_block           = "192.168.0.0/18"
  zone_id              = data.alicloud_alb_zones.default.zones.0.id
  ipv6_cidr_block_mask = "6"
}

resource "alicloud_vswitch" "zone_b" {
  vswitch_name         = var.name
  vpc_id               = alicloud_vpc.default.id
  cidr_block           = "192.168.128.0/18"
  zone_id              = data.alicloud_alb_zones.default.zones.1.id
  ipv6_cidr_block_mask = "8"
}

resource "alicloud_vpc_ipv6_gateway" "default" {
  ipv6_gateway_name = var.name
  vpc_id            = alicloud_vpc.default.id
}

resource "alicloud_common_bandwidth_package" "default" {
  bandwidth            = 1000
  internet_charge_type = "PayByBandwidth"
}

resource "alicloud_alb_load_balancer" "default" {
  load_balancer_edition       = "Basic"
  address_type                = "Internet"
  vpc_id                      = alicloud_vpc_ipv6_gateway.default.vpc_id
  address_allocated_mode      = "Fixed"
  address_ip_version          = "DualStack"
  ipv6_address_type           = "Internet"
  bandwidth_package_id        = alicloud_common_bandwidth_package.default.id
  resource_group_id           = data.alicloud_resource_manager_resource_groups.default.groups.1.id
  load_balancer_name          = var.name
  deletion_protection_enabled = false
  load_balancer_billing_config {
    pay_type = "PayAsYouGo"
  }
  zone_mappings {
    vswitch_id       = alicloud_vswitch.zone_a.id
    zone_id          = alicloud_vswitch.zone_a.zone_id
    eip_type         = "Common"
    allocation_id    = alicloud_eip.zone_a.id
    intranet_address = "192.168.10.1"
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.zone_b.id
    zone_id    = alicloud_vswitch.zone_b.zone_id
  }
  tags = {
    Created = "TF"
  }
}

data "alicloud_alb_load_balancers" "ids" {
  ids = [alicloud_alb_load_balancer.default.id]
}

output "alb_load_balancers_id_0" {
  value = data.alicloud_alb_load_balancers.ids.balancers.0.id
}
```

## Argument Reference

The following arguments are supported:

* `address_type` - (Optional, String) The type of IP address that the ALB instance uses to provide services. Valid values: `Intranet`, `Internet`.
* `enable_details` - (Optional, Bool) Whether to query the detailed list of resource attributes. Default value: `false`.
* `ids` - (Optional, Computed, List)  A list of Load Balancer IDs.
* `load_balancer_business_status` - (Optional, String, Available since v1.142.0) Load Balancing of the Service Status. Valid Values: `Abnormal`and `Normal`.
* `load_balancer_ids` - (Optional, List) The load balancer ids.
* `load_balancer_name` - (Optional, String) The name of the resource.
* `status` - (Optional, String) The load balancer status. Valid values: `Active`, `Configuring`, `CreateFailed`, `Inactive` and `Provisioning`.
* `name_regex` - (Optional, String) A regex string to filter results by Load Balancer name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `vpc_id` - (Optional, String) The ID of the virtual private cloud (VPC) where the ALB instance is deployed.
* `vpc_ids` - (Optional, List) The vpc ids.
* `zone_id` - (Optional, String) The zone ID of the resource.
* `load_balancer_bussiness_status` - (Deprecated since v1.142.0, String) Field `load_balancer_bussiness_status` has been deprecated from provider version 1.142.0. New field `load_balancer_business_status` instead. Valid values: `Abnormal`, `Normal`.
* `tags` - (Optional, ForceNew, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Load Balancer names.
* `balancers` - A list of Alb Load Balancers.

---

### `balancers`

The balancers supports the following attributes:

* `access_log_config` - The Access Logging Configuration Structure.
* `address_allocated_mode` - (String) The method in which IP addresses are assigned.
* `address_type` - (String) The type of IP address that the ALB instance uses to provide services.
* `bandwidth_package_id` - (String) The ID of the EIP bandwidth plan which is associated with an ALB instance that uses a
  public IP address.
* `create_time` - (String) The creation time of the resource.
* `deletion_protection_config` - Remove the Protection Configuration.
* `dns_name` - (String) DNS Domain Name.
* `id` - (String) The ID of the Load Balancer.
* `load_balancer_billing_config` - The configuration of the billing method.
* `load_balancer_bussiness_status` - (Deprecated since v1.142.0, String) Load Balancing of the Service Status.

  -> **NOTE:** Field `load_balancer_bussiness_status` has been deprecated from provider version 1.142.0. New field `load_balancer_business_status` instead.
* `load_balancer_business_status` - (String, Available since v1.142.0) Load Balancing of the Service Status.
* `load_balancer_edition` - (String) The edition of the ALB instance.
* `load_balancer_id` - (String) The first ID of the resource.
* `load_balancer_name` - (String) The name of the resource.
* `load_balancer_operation_locks` - The Load Balancing Operations Lock Configuration.
* `modification_protection_config` - Modify the Protection Configuration.
* `resource_group_id` - (String) The ID of the resource group.
* `status` - (String) The The load balancer status.
* `tags` - (Map) The tag of the resource.
* `vpc_id` - (String) The ID of the virtual private cloud (VPC) where the ALB instance is deployed.
* `zone_mappings` - The zones and vSwitches.

---

### `balancers-access_log_config`

The access_log_config supports the following attributes:

* `log_project` -  (String) The log service that access logs are shipped to.
* `log_store` - (String) The logstore that access logs are shipped to.

---

### `balancers-deletion_protection_config`

The deletion_protection_config supports the following attributes:

* `enabled` - (Bool) Remove the Protection Status.
* `enabled_time` - (String) Deletion Protection Turn-on Time Use Greenwich Mean Time, in the Format of Yyyy-MM-ddTHH: mm:SSZ.

---

### `balancers-load_balancer_billing_config`

The load_balancer_billing_config supports the following attributes:

* `pay_type` - (String) The billing method of the ALB instance.

---

### `balancers-load_balancer_operation_locks`

The load_balancer_operation_locks supports the following attributes:

* `lock_reason` - (String) The Locking of the Reasons.
* `lock_type` - (String) The Locking of the Type.

---

### `balancers-modification_protection_config`

The modification_protection_config supports the following attributes:

* `status` - (String) Specifies whether to enable the configuration read-only mode for the ALB instance.
* `reason` - (String) The reason for modification protection.

---

### `balancers-zone_mappings`

The zone_mappings supports the following attributes:

* `vswitch_id` - (String) The ID of the vSwitch that corresponds to the zone.
* `zone_id` - (String) The ID of the zone to which the ALB instance belongs.
* `status` - (String, Available since v1.250.0) The zone status.
* `load_balancer_addresses` - (Available since v1.250.0) The address of the ALB instance.

---

### `balancers-zone_mappings-load_balancer_addresses`

The load_balancer_addresses supports the following attributes:

* `allocation_id` - (String) The elastic IP address (EIP).
* `eip_type` - (String) The type of EIP.
* `address` - (String) IPv4 address.
* `intranet_address` - (String) The private IPv4 address.
* `intranet_address_hc_status` - (String) The health status of the private IPv4 address of the ALB instance.
* `ipv6_address` - (String) IPv6 address.
* `ipv6_address_hc_status` - (String) The health status of the private IPv6 address of the ALB instance.
* `ipv4_local_addresses` - (List) The IPv4 link-local addresses.
* `ipv6_local_addresses` - (List) The IPv6 link-local addresses.
