---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slb_load_balancer"
description: |-
  Provides an Application Load Balancer resource.
---

# alicloud_slb_load_balancer

Provides an Application Load Balancer resource.

-> **NOTE:** Available since v1.123.1.

-> **NOTE:** Destroying a `Subscription` instance fails with an error since v2.0.0-beta5. To destroy it, convert the instance to `PayAsYouGo` by setting `payment_type = "PayAsYouGo"` and re-applying, set `force_delete = true` to convert it automatically before deletion (available since v2.8.0), or unsubscribe it in the Alibaba Cloud console or wait for it to expire. To remove the instance from the state only, run `terraform state rm`.

-> **NOTE:** At present, to avoid some unnecessary regulation confusion, SLB can not support alicloud international account to create `PayByBandwidth` instance.

-> **NOTE:** The supported specifications vary by region. Currently, not all regions support guaranteed-performance instances.
For more details about guaranteed-performance instance, see [Guaranteed-performance instances](https://www.alibabacloud.com/help/en/server-load-balancer/latest/createloadbalancer-2#t4182.html).

## Example Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_slb_load_balancer&exampleId=d3db5e79-78d0-fbc5-20d4-cb5cf51ed710a7863d05&activeTab=example&spm=docs.r.slb_load_balancer.0.d3db5e7978&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

# Create a intranet SLB instance
variable "slb_load_balancer_name" {
  default = "forSlbLoadBalancer"
}

data "alicloud_zones" "load_balancer" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "load_balancer" {
  vpc_name = var.slb_load_balancer_name
}

resource "alicloud_vswitch" "load_balancer" {
  vpc_id       = alicloud_vpc.load_balancer.id
  cidr_block   = "172.16.0.0/21"
  zone_id      = data.alicloud_zones.load_balancer.zones[0].id
  vswitch_name = var.slb_load_balancer_name
}

resource "alicloud_slb_load_balancer" "load_balancer" {
  load_balancer_name = var.slb_load_balancer_name
  address_type       = "intranet"
  load_balancer_spec = "slb.s2.small"
  vpc_id             = alicloud_vpc.load_balancer.id
  vswitch_id         = alicloud_vswitch.load_balancer.id
  tags = {
    info = "create for internet"
  }
  instance_charge_type = "PayBySpec"
}
```

### Deleting `alicloud_slb_load_balancer` or removing it from your configuration

The `alicloud_slb_load_balancer` resource can manage a `payment_type = "Subscription"` load balancer, but Terraform cannot destroy it. Running `terraform destroy` fails with an error and the instance remains in the state. To release the instance, convert it to `PayAsYouGo` by setting `payment_type = "PayAsYouGo"` and re-applying, or set `force_delete = true` to convert it automatically before deletion (available since v2.8.0). You can also unsubscribe it in the Alibaba Cloud console or wait for it to expire; to remove it from the state only, run `terraform state rm`.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_slb_load_balancer&spm=docs.r.slb_load_balancer.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `load_balancer_name` - (Optional, Computed, String) The name of the SLB. This name must be unique within your AliCloud account, can have a maximum of 80 characters,
must contain only alphanumeric characters or hyphens, such as "-","/",".","_", and must not begin or end with a hyphen. If not specified,
Terraform will autogenerate a name beginning with `tf-lb`.
* `address_type` - (Optional, ForceNew, Computed, String) The network type of the SLB instance. Valid values: `internet`, `intranet`. If load balancer launched in VPC, this value must be `intranet`.
  - `internet`: After an Internet SLB instance is created, the system allocates a public IP address so that the instance can forward requests from the Internet.
  - `intranet`: After an intranet SLB instance is created, the system allocates an intranet IP address so that the instance can only forward intranet requests.
* `internet_charge_type` - (Optional, String) Valid values are `PayByBandwidth`, `PayByTraffic`. If this value is `PayByBandwidth`, then argument `address_type` must be `internet`. Default is `PayByTraffic`. If load balancer launched in VPC, this value must be `PayByTraffic`. Before version 1.10.1, the valid values are `paybybandwidth` and `paybytraffic`.
* `bandwidth` - (Optional, Int) Valid value is between 1 and 5120, If argument `internet_charge_type` is `PayByTraffic`, then this value will be ignored. Defaults to `1`.
* `vswitch_id` - (Optional, ForceNew, String) The VSwitch ID to launch in.

  -> **NOTE:** Required for a VPC SLB. If `address_type` is internet, it will be ignored.
* `vpc_id` - (Optional, ForceNew, Computed, String, Available since v2.4.0) The ID of the VPC to which the SLB instance belongs. If specified, it must be the VPC that `vswitch_id` belongs to. If not specified, Terraform uses the VPC of `vswitch_id` for a VPC SLB instance. This value is read back from the API and is empty for classic network instances.
* `load_balancer_spec` - (Optional, Computed, String) The specification of the Server Load Balancer instance. If it is left empty, the instance is a Shared-Performance instance.
 Launching "Performance-guaranteed" instance, it must be specified. Valid values: `slb.s1.small`, `slb.s2.small`, `slb.s2.medium`, `slb.lcu.elastic`,
 `slb.s3.small`, `slb.s3.medium` and `slb.s3.large`. It will be ignored when `instance_charge_type = "PayByCLCU"`. This parameter conflicts with `specification`.

  -> **NOTE:** `slb.s4.large` is not a valid value in the SLB API contract and is not available in any region. In addition, pay-by-specification CLB instances have been unavailable for purchase since June 1, 2025; use `slb.lcu.elastic` with `instance_charge_type = "PayByCLCU"` instead.
* `tags` - (Optional, Computed, Map) A mapping of tags to assign to the resource. The `tags` can have a maximum of 20 tags for every load balancer instance. This filed mark as `Computed` since v1.217.1.
* `payment_type` - (Optional, Computed, String) The billing method of the load balancer. Valid values are `PayAsYouGo` and `Subscription`. Default to `PayAsYouGo`.
* `force_delete` - (Optional, Bool, Available since v2.8.0) Used to forcibly delete a `Subscription` instance. When set to `true`, the instance is converted to `PayAsYouGo` before deletion, which settles the remaining subscription period. Defaults to `false`.
* `period` - (Optional, Int) The duration that you will buy the resource, in month. It is valid when `payment_type` is `Subscription`. Default to `1`. Valid values: `1-9`, `12`, `24`, `36`. This attribute applies only to existing `Subscription` instances. New `Subscription` purchases and conversions from `PayAsYouGo` to `Subscription` are no longer available for CLB, because annual and monthly subscriptions stopped being sold on 2024-12-01; see [the announcement](https://help.aliyun.com/slb/product-overview/announcement-of-suspension-of-traditional-load-balancing-clb-package-year-and-month). Once in effect, `period` is not modified, which means running `terraform apply` will not affect the resource.
* `master_zone_id` - (Optional, ForceNew, Computed, String) The primary zone ID of the SLB instance. If not specified, the system will be randomly assigned. You can query the primary and standby zones in a region by calling the [DescribeZone](https://help.aliyun.com/document_detail/27585.htm) API.
* `slave_zone_id` - (Optional, ForceNew, Computed, String) The standby zone ID of the SLB instance. If not specified, the system will be randomly assigned. You can query the primary and standby zones in a region by calling the DescribeZone API.
* `delete_protection` - (Optional, String) Whether enable the deletion protection or not. `on`: Enable deletion protection. `off`: Disable deletion protection. Default to `off`. Only `PayAsYouGo` (pay-as-you-go) instances support this function. Valid values: `off`, `on`.
* `address_ip_version` - (Optional, ForceNew, String) The IP version of the SLB instance to be created, which can be set to `ipv4` or `ipv6` . Default to `ipv4`. Now, only internet instance support `ipv6` address. Valid values: `ipv4`, `ipv6`.
* `address` - (Optional, ForceNew, Computed, String) Specify the IP address of the private network for the SLB instance, which must be in the destination CIDR block of the corresponding switch.
* `resource_group_id` - (Optional, ForceNew, Computed, String) The id of resource group which the SLB belongs.
* `modification_protection_reason` - (Optional, String) The reason of modification protection. It's effective when `modification_protection_status` is `ConsoleProtection`.
* `modification_protection_status` - (Optional, Computed, String) The status of modification protection. Valid values: `ConsoleProtection` and `NonProtection`. Default value is `NonProtection`.
* `status` - (Optional, Computed, String) The status of slb load balancer. Valid values: `active`, `inactive`, and `locked`. The system default value is `active`.
* `name` - (Optional, Deprecated from v1.123.1, String) Field `name` has been deprecated from provider version 1.123.1 New field `load_balancer_name` instead.
* `instance_charge_type` - (Optional, Computed, String, V1.193.0+) Support `PayBySpec` and `PayByCLCU`. This parameter takes effect when the value of `payment_type` (instance payment mode) is `PayAsYouGo` (pay-as-you-go). Valid values: `PayBySpec`, `PayByCLCU`.

  -> **NOTE:** This parameter `instance_charge_type` takes effect only if the `payment_type` value is `PayAsYouGo`. Only `PayByCLCU` is available on international sites. `PayBySpec` instances have been discontinued for purchase (since 2026-01-01 in the China site and since 2025-06-01 on international sites); see [the end-of-sale announcement for pay-by-specification CLB instances](https://help.aliyun.com/document_detail/2872003.html).

* `specification` - (Optional, Deprecated from v1.123.1, String) Field `specification` has been deprecated from provider version 1.123.1 New field `load_balancer_spec` instead. Valid values: `slb.s1.small`, `slb.s2.medium`, `slb.s2.small`, `slb.s3.large`, `slb.s3.medium`, `slb.s3.small`, `slb.lcu.elastic`. This parameter conflicts with `load_balancer_spec`.

  -> **NOTE:** `slb.s4.large` is not a valid value in the SLB API contract and is not available in any region. In addition, pay-by-specification CLB instances have been unavailable for purchase since June 1, 2025; use `slb.lcu.elastic` with `instance_charge_type = "PayByCLCU"` instead.

  -> **NOTE:** A "Shared-Performance" instance can be changed to "Performance-guaranteed", but the change is irreversible.

  -> **NOTE:** To change a "Shared-Performance" instance to a "Performance-guaranteed" instance, the SLB will have a short probability of business interruption (10 seconds-30 seconds). Advise to change it during the business downturn, or migrate business to other SLB Instances by using GSLB before changing.

  -> **NOTE:** Currently, the alibaba cloud international account does not support creating a `Subscription` SLB instance.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the load balancer.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the SLB load balancer.(until it reaches the initial `active` status).
* `delete` - (Defaults to 9 mins) Used when terminating the SLB load balancer.

## Import

Load balancer can be imported using the id, e.g.

```shell
$ terraform import alicloud_slb_load_balancer.example lb-abc123456
```
