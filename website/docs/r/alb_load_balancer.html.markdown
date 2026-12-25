---
subcategory: "Application Load Balancer (ALB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_alb_load_balancer"
description: |-
  Provides a Alicloud Application Load Balancer (ALB) Load Balancer resource.
---

# alicloud_alb_load_balancer

Provides a Application Load Balancer (ALB) Load Balancer resource.

Load Balancer Instance.

For information about Application Load Balancer (ALB) Load Balancer and how to use it, see [What is Load Balancer](https://www.alibabacloud.com/help/en/slb/application-load-balancer/developer-reference/api-alb-2020-06-16-createloadbalancer).

-> **NOTE:** Available since v1.132.0.

-> **NOTE:** Since February 25, 2025, new ALB instances are created as upgraded instances regardless of the mode specified, and upgraded instances no longer differ by IP mode.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_alb_load_balancer&exampleId=c88e36db-96df-d3d6-0f56-5bc5c6df1616e2256fd1&activeTab=example&spm=docs.r.alb_load_balancer.0.c88e36db96&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  type    = string
  default = "terraform-example"
}
data "alicloud_resource_manager_resource_groups" "default" {
}

data "alicloud_alb_zones" "default" {
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "10.4.1.0/24"
  zone_id      = data.alicloud_alb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}

resource "alicloud_vswitch" "default2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "10.4.2.0/24"
  zone_id      = data.alicloud_alb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}

resource "alicloud_alb_load_balancer" "default" {
  load_balancer_edition  = "Basic"
  address_type           = "Internet"
  vpc_id                 = alicloud_vpc.default.id
  address_allocated_mode = "Fixed"
  resource_group_id      = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  load_balancer_name     = var.name
  load_balancer_billing_config {
    pay_type = "PayAsYouGo"
  }
  modification_protection_config {
    status = "NonProtection"
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.default1.id
    zone_id    = data.alicloud_alb_zones.default.zones.0.id
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.default2.id
    zone_id    = data.alicloud_alb_zones.default.zones.1.id
  }
  tags = {
    Created = "TF"
  }
}
```

Enable WAF Protection

Create an ALB instance with the WAF-enhanced edition, or upgrade an existing `Basic`/`Standard` instance to `StandardWithWaf`:

```terraform
variable "name" {
  type    = string
  default = "terraform-example"
}
data "alicloud_resource_manager_resource_groups" "default" {
}

data "alicloud_alb_zones" "default" {
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "10.4.1.0/24"
  zone_id      = data.alicloud_alb_zones.default.zones.0.id
  vswitch_name = "${var.name}_1"
}

resource "alicloud_vswitch" "default2" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "10.4.2.0/24"
  zone_id      = data.alicloud_alb_zones.default.zones.1.id
  vswitch_name = "${var.name}_2"
}

resource "alicloud_alb_load_balancer" "default" {
  load_balancer_edition  = "StandardWithWaf"
  address_type           = "Internet"
  vpc_id                 = alicloud_vpc.default.id
  address_allocated_mode = "Fixed"
  resource_group_id      = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  load_balancer_name     = var.name
  load_balancer_billing_config {
    pay_type = "PayAsYouGo"
  }
  modification_protection_config {
    status = "NonProtection"
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.default1.id
    zone_id    = data.alicloud_alb_zones.default.zones.0.id
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.default2.id
    zone_id    = data.alicloud_alb_zones.default.zones.1.id
  }
  tags = {
    Created = "TF"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_alb_load_balancer&spm=docs.r.alb_load_balancer.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `address_allocated_mode` - (Optional, ForceNew, String) The method in which IP addresses are assigned. Valid values: `Fixed`, `Dynamic`. `Fixed`: A fixed IP address is allocated to each zone of the ALB instance. `Dynamic`: An IP address is dynamically assigned to each zone of the ALB instance. If you do not specify this parameter, the API default value `Fixed` is used and the provider records the returned value in state; set this parameter explicitly to `Fixed` or `Dynamic` because omitting or removing it can force a replacement of the ALB instance on subsequent plans. Changing this parameter also forces the creation of a new ALB instance.
* `address_ip_version` - (Optional, ForceNew, Computed, String) The protocol version. Valid values:
  - `IPv4`:IPv4 type.
  - `DualStack`: the dual-stack type.
* `address_type` - (Required, String) The type of IP address that the SLB instance uses to provide services. Valid values: `Internet`, `Intranet`.
* `bandwidth_package_id` - (Optional, ForceNew, Computed, String, Available since v1.211.2) The ID of the EIP bandwidth plan which is associated with an ALB instance that uses a public IP address. If you do not specify this parameter, the value is read back from the instance, including a bandwidth package attached by `alicloud_alb_load_balancer_common_bandwidth_package_attachment`. Changing this parameter forces a new ALB instance to be created. Removing this parameter from the configuration keeps the current binding and does not detach the bandwidth package; to detach it, destroy the `alicloud_alb_load_balancer_common_bandwidth_package_attachment` resource (which calls `DetachCommonBandwidthPackageFromLoadBalancer`) or detach it in the ALB console.
* `deletion_protection_config` - (Optional, Computed, List, Available since v1.242.0) The Protection Configuration See [`deletion_protection_config`](#deletion_protection_config) below.
* `dry_run` - (Optional, Bool) Whether to PreCheck only this request. Defaults to `false`. Valid values:
  - `true`: sends a check request and does not create a resource. Check items include whether required parameters are filled in, request format, and business restrictions. If the check fails, the corresponding error is returned. If the check passes, the error code DryRunOperation is returned.
  - `false`: Sends a normal request, returns the HTTP_2xx status code after the check, and directly performs the operation.
* `ipv6_address_type` - (Optional, Computed, String, Available since v1.211.2) The address type of Ipv6
* `load_balancer_billing_config` - (Required, ForceNew, List) The configuration of the billing method. See [`load_balancer_billing_config`](#load_balancer_billing_config) below.
* `load_balancer_edition` - (Required, String) The edition of the ALB instance. Valid values:
  - `Basic`: the basic edition.
  - `Standard`: the standard edition.
  - `StandardWithWaf`: the WAF-enhanced edition, which enables the built-in WAF 3.0 protection for the ALB instance. You can upgrade an existing `Basic` or `Standard` instance to `StandardWithWaf` by changing this field.
* `load_balancer_name` - (Optional, String) The name of the resource
* `modification_protection_config` - (Optional, Computed, List) Modify the Protection Configuration See [`modification_protection_config`](#modification_protection_config) below.
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group
* `retain_resource_type` - (Optional, Set, Available since v2.8.0) The types of ALB-created resources to retain when updating `zone_mappings` or `address_type`. Valid values: `eip`. When a zone is removed from an Internet-facing ALB or the address type is changed, the value is sent with the `UpdateLoadBalancerZones` or `UpdateLoadBalancerAddressTypeConfig` request so that an EIP created and bound by ALB is retained; Anycast EIPs cannot be retained and EIPs that you bound yourself are retained automatically. This argument is a request option and is not returned by the query API. Omitting this argument or setting it to an empty set does not request retention.
* `security_group_ids` - (Optional, ForceNew, Computed, Set, Available since v2.8.0) The IDs of the security groups associated with the ALB instance. If you do not specify this parameter, the value is read back from the instance, including security groups attached by `alicloud_alb_load_balancer_security_group_attachment`. Changing this parameter forces a new ALB instance to be created and sends `SecurityGroupIds` on `CreateLoadBalancer`; as a safety guard, a non-empty configuration that is a strict subset of the current state (for example after security groups were bound through `alicloud_alb_load_balancer_security_group_attachment`) is rejected at plan time instead of scheduling a replacement, so set this parameter to an empty list first and then to the desired list to replace the instance with fewer security groups. Removing this parameter from the configuration keeps the current bindings and does not detach the security groups; to bind or detach security groups without replacing the ALB instance, use `alicloud_alb_load_balancer_security_group_attachment` instead. Do not combine this parameter with `alicloud_alb_load_balancer_security_group_attachment` on the same ALB instance.
* `tags` - (Optional, Map) The tag of the resource
* `vpc_id` - (Required, ForceNew, String) The ID of the virtual private cloud (VPC) where the SLB instance is deployed.
* `zone_mappings` - (Optional, Computed, Set) The zones and vSwitches. You must specify at least one zone when creating the load balancer; if the region supports two or more zones, specify at least two zones. For an existing load balancer, this argument can be omitted to keep the current zones. See [`zone_mappings`](#zone_mappings) below.
* `access_log_config` - (Optional, Set) The configuration of the access log. See [`access_log_config`](#access_log_config) below.
* `deletion_protection_enabled` - (Optional, Computed, Bool) Specifies whether to enable deletion protection. Defaults to `false`. Valid values:
  - `true`: Enables deletion protection.
  - `false`: Disables deletion protection.

---

### `access_log_config`

The access_log_config supports the following:

* `log_project` - (Optional, Computed, String) The project to which the access log is shipped.
* `log_store` - (Optional, Computed, String) The Logstore to which the access log is shipped.

---

### `deletion_protection_config`

The deletion_protection_config supports the following:

* `enabled` - (Optional, Bool) Remove the Protection Status

---

### `load_balancer_billing_config`

The load_balancer_billing_config supports the following:

* `pay_type` - (Required, ForceNew, String) Pay Type. Valid values: `PayAsYouGo`.

---

### `modification_protection_config`

The modification_protection_config supports the following:

* `reason` - (Optional, String) Managed Instance
* `status` - (Optional, String) Load Balancing Modify the Protection Status

---

### `zone_mappings`

The zone_mappings supports the following:

* `allocation_id` - (Optional, Computed, String, Available since v1.243.0) The ID of the EIP instance.
* `eip_type` - (Optional, Computed, String, Available since v1.243.0) The type of the EIP instance. Valid values: `Common`, `Anycast`. When omitted during creation, the API default `Common` is used. For an existing or imported load balancer, omitting this field keeps the current state value; the provider populates the attribute from the API response during read, and the value can be empty when the response omits the EIP type (for example, an Intranet load balancer).
* `intranet_address` - (Optional, Computed, String, Available since v1.243.0) IPv4 private network address.
* `vswitch_id` - (Required, String) The ID of the vSwitch that corresponds to the zone. Each zone can use only one vSwitch and subnet.
* `zone_id` - (Required, String) The ID of the zone to which the SLB instance belongs.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the resource
* `deletion_protection_config` - Remove the Protection Configuration
* `dns_name` - (String) DNS Domain Name
* `region_id` - (String) The region ID of the resource
* `status` - (String) The status of the instance. An `Inactive` instance no longer forwards traffic through its listeners.
* `zone_mappings` - The zones and vSwitches. Specify at least one zone when creating the load balancer; if the region supports two or more zones, specify at least two zones.

---

### `deletion_protection_config`

The deletion_protection_config supports the following attributes:

* `enabled_time` - (String) Deletion Protection Turn-on Time Use Greenwich Mean Time, in the Format of Yyyy-MM-ddTHH: mm: SSZ

---

### `zone_mappings`

The zone_mappings supports the following attributes:

* `address` - (String) IP Address. The Public IP Address, and Private IP Address from the Address Type
* `ipv6_address` - (String) Ipv6 address
* `load_balancer_addresses` - The instance address.

---

### `zone_mappings-load_balancer_addresses`

The load_balancer_addresses supports the following attributes:

* `address` - (String) An IP address of the IPv4 type.
* `allocation_id` - (String) The elastic IP identifier.
* `eip_type` - (String) The type of the public EIP. Valid values: `Common`, `Anycast`. The value is empty when the API response omits the EIP type, including for an Intranet load balancer.
* `intranet_address` - (String) IPv4 private network address.
* `intranet_address_hc_status` - (String) The private network IPv4 address detection status of the application-oriented load balancing instance.
* `ipv4_local_addresses` - (List) IPv4 Local address list. The list of addresses used by ALB to interact with the backend service.
* `ipv6_address` - (String) An IP address of the IPv6 type.
* `ipv6_address_hc_status` - (String) The IPv6 address detection status of the application-based load balancing instance.
* `ipv6_local_addresses` - (List) IPv6 Local address list. The list of addresses used by ALB to interact with the backend service.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Load Balancer.
* `delete` - (Defaults to 5 mins) Used when delete the Load Balancer.
* `update` - (Defaults to 5 mins) Used when update the Load Balancer.

## Import

Application Load Balancer (ALB) Load Balancer can be imported using the id, e.g.

```shell
$ terraform import alicloud_alb_load_balancer.example <id>
```
