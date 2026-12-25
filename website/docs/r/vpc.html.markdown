---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc"
description: |-
  Provides a Alicloud VPC VPC resource.
---

# alicloud_vpc

Provides a VPC VPC resource.

A VPC instance creates a VPC. You can fully control your own VPC, such as selecting IP address ranges, configuring routing tables, and gateways. You can use Alibaba cloud resources such as cloud servers, apsaradb for RDS, and load balancer in your own VPC.

-> **NOTE:** This resource will auto build a router and a route table while it uses `alicloud_vpc` to build a vpc resource.

-> **NOTE:** Available since v1.0.0.

## Module Support

You can use the existing [vpc module](https://registry.terraform.io/modules/alibaba/vpc/alicloud)
to create a VPC and several VSwitches one-click.

For information about VPC VPC and how to use it, see [What is VPC](https://www.alibabacloud.com/help/en/virtual-private-cloud/latest/what-is-a-vpc).

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_vpc&exampleId=247e539a-c7d6-e6c1-1df2-d0d46196e457950e5da4&activeTab=example&spm=docs.r.vpc.0.247e539ac7&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}


resource "alicloud_vpc" "default" {
  description = "example description"
  cidr_block  = "10.0.0.0/8"
  vpc_name    = var.name
  enable_ipv6 = true
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_vpc&spm=docs.r.vpc.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `is_default` - (Optional, ForceNew, Computed, Bool) Specifies whether to create the default VPC in the specified region. Defaults to `false`. Valid values:
  - `true`
  - `false`

  -> **NOTE:** When `is_default` is `true`, a region can contain only one default VPC and concurrent default VPC creation in the same region is not supported. After a default VPC is created, its CIDR block cannot be modified, but secondary IPv4 CIDR blocks can be added. A default VPC provides 300,000 private IP addresses for cloud resources and this quota cannot be increased. A router and route table are automatically created with the default VPC. Each default VPC supports up to three user CIDR blocks; if multiple user CIDR blocks overlap, the CIDR block with the shorter mask takes effect.

* `cidr_block` - (Optional, Computed, String) The CIDR block of the VPC.

  - You can specify one of the following CIDR blocks or their subsets as the primary IPv4 CIDR block of the VPC: 192.168.0.0/16, 172.16.0.0/12, and 10.0.0.0/8. These CIDR blocks are standard private CIDR blocks as defined by Request for Comments (RFC) documents. The subnet mask must be 8 to 28 bits in length.
  - You can also use a custom CIDR block other than 100.64.0.0/10, 224.0.0.0/4, 127.0.0.0/8, 169.254.0.0/16, and their subnets as the primary IPv4 CIDR block of the VPC.
* `classic_link_enabled` - (Optional, Deprecated since v1.286.0, Bool) The status of ClassicLink function. Field `classic_link_enabled` has been deprecated from provider version 1.286.0. The underlying ClassicLink feature has been deprecated by Alibaba Cloud and this field will be removed in a future version. For more information, see the deprecated API references [EnableVpcClassicLink](https://www.alibabacloud.com/help/en/vpc/developer-reference/api-vpc-2016-04-28-enablevpcclassiclink) and [DisableVpcClassicLink](https://www.alibabacloud.com/help/en/vpc/developer-reference/api-vpc-2016-04-28-disablevpcclassiclink).
* `description` - (Optional, String) The new description of the VPC.
The description must be 1 to 256 characters in length, and cannot start with `http://` or `https://`.
* `dns_hostname_status` - (Optional, Computed, String, Available since v1.240.0) Whether to enable the DNS hostname feature. Valid values: `ENABLED`, `DISABLED`.
* `dry_run` - (Optional, Bool, Available since v1.119.0) Whether to PreCheck only this request. Defaults to `false`. Valid values:
  - `true`: The check request is sent without creating a VPC. Check items include whether required parameters, request format, and business restrictions are filled in. If the check does not pass, the corresponding error is returned. If the check passes, the error code `DryRunOperation` is returned.
  - `false`: Sends a normal request, returns an HTTP 2xx status code and directly creates a VPC.
* `enable_ipv6` - (Optional, Computed, Bool, Available since v1.119.0) Whether to enable the IPv6 network segment. Defaults to `false`. Valid values:
  - `false`: Not enabled.
  - `true`: enabled.

  -> **NOTE:** If you use the `alicloud_vpc_ipv6_cidr_block` resource to add an IPv6 CIDR block to the VPC, you do not need to set `enable_ipv6`.

  -> **NOTE:** Before you set `enable_ipv6` to `false`, make sure IPv6 is already disabled on all vSwitches in the VPC. Alibaba Cloud rejects disabling the IPv6 function of a VPC while any of its vSwitches still has IPv6 enabled. Because `alicloud_vswitch` depends on `alicloud_vpc` through `vpc_id`, Terraform updates the VPC first, so setting `enable_ipv6` to `false` on both the VPC and its vSwitches in a single `apply` fails. Depending on the error code returned by Alibaba Cloud, the VPC update may be retried until the update timeout before the final error is reported. Disable IPv6 in two separate applies: first set `enable_ipv6` to `false` on the `alicloud_vswitch` resources and apply, then set `enable_ipv6` to `false` on the `alicloud_vpc` resource and apply.

* `force_delete` - (Optional, Bool, Available since v1.248.0) Force delete vpc or not.
* `ipv4_cidr_mask` - (Optional, Int, Available since v1.240.0) Allocate VPC from The IPAM address pool by entering a mask.

  -> **NOTE:**  when you specify the IPAM address pool to create a VPC, enter at least one of the CidrBlock or Ipv4CidrMask parameters.

* `ipv4_ipam_pool_id` - (Optional, String) The ID of the IP Address Manager (IPAM) pool that contains IPv4 addresses.
* `ipv6_cidr_block` - (Optional, ForceNew, Computed, Deprecated since v1.280.0, String) The IPv6 CIDR block of the default VPC. Please use the new resource `alicloud_vpc_ipv6_cidr_block`.

  -> **NOTE:**  When `EnableIpv6` is set to `true`, this parameter is required.

* `ipv6_isp` - (Optional, Computed, Deprecated since v1.280.0, String) The IPv6 address segment type of the VPC. Please use the new resource `alicloud_vpc_ipv6_cidr_block`. Defaults to `BGP`. Valid values:
  - `BGP`: Alibaba Cloud BGP IPv6.
  - `ChinaMobile`: China Mobile (single line).
  - `ChinaUnicom`: China Unicom (single line).
  - `ChinaTelecom`: China Telecom (single line).

  -> **NOTE:**  If a single-line bandwidth whitelist is enabled, this field can be set to `ChinaTelecom` (China Telecom), `ChinaUnicom` (China Unicom), or `ChinaMobile` (China Mobile).

* `resource_group_id` - (Optional, Computed, String, Available since v1.115) The ID of the resource group to which you want to move the resource.

  -> **NOTE:**   You can use resource groups to facilitate resource grouping and permission management for an Alibaba Cloud. For more information, see [What is resource management?](https://www.alibabacloud.com/help/en/doc-detail/94475.html)

* `secondary_cidr_blocks` - (Optional, Computed, List, Deprecated since v1.185.0) Field `secondary_cidr_blocks` has been deprecated from provider version 1.185.0 and it will be removed in the future version. Please use the new resource `alicloud_vpc_ipv4_cidr_block`. `secondary_cidr_blocks` attributes and `alicloud_vpc_ipv4_cidr_block` resource cannot be used at the same time.
* `system_route_table_description` - (Optional, Computed, String) The description of the route table.
The description must be 1 to 256 characters in length, and cannot start with `http://` or `https://`.
* `system_route_table_name` - (Optional, Computed, String) The name of the route table.
The name must be 1 to 128 characters in length and cannot start with `http://` or `https://`.

  -> **NOTE:** Because these fields are `Computed`, removing them from your configuration does not clear the remote route table description or name. Terraform simply accepts the existing service value, preventing a persistent diff when the attribute is omitted from HCL.
* `system_route_table_route_propagation_enable` - (Optional, Computed, Bool, Available since v1.248.0) Whether the system route table receives propagation routes.
* `tags` - (Optional, Map, Available since v1.55.3) The tags of Vpc.
* `user_cidrs` - (Optional, ForceNew, Computed, List, Available since v1.119.0) A list of user CIDRs. Up to `3` CIDR blocks can be specified.
* `vpc_name` - (Optional, Computed, String, Available since v1.119.0) The new name of the VPC.
The name must be 1 to 128 characters in length and cannot start with `http://` or `https://`.

The following arguments will be discarded. Please use new fields as soon as possible:

* `name` - (Deprecated since v1.119.0, String). Field `name` has been deprecated from provider version 1.119.0. New field `vpc_name` instead.
* `router_table_id` - (Deprecated since v1.227.1, String). Field `router_table_id` has been deprecated from provider version 1.227.1. New field `route_table_id` instead.
* `secondary_cidr_blocks` - (Deprecated since v1.185.0, List of String) Field `secondary_cidr_blocks` has been deprecated from provider version 1.185.0 and it will be removed in the future version. Please use the new resource `alicloud_vpc_ipv4_cidr_block`. `secondary_cidr_blocks` attributes and `alicloud_vpc_ipv4_cidr_block` resource cannot be used at the same time.
* `secondary_cidr_mask` - (Deprecated since v1.248.0, Int) Field `secondary_cidr_mask` has been deprecated from provider version 1.248.0. New resource `alicloud_vpc_ipv4_cidr_block` instead.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the VPC.
* `ipv6_cidr_blocks` - The IPv6 CIDR block information of the VPC.
* `is_default` - (Bool) Specifies whether to create the default VPC in the specified region.
* `region_id` - (String) The ID of the region where the VPC is located.
* `route_table_id` - (String) The ID of the system route table.
* `router_id` - (String) The ID of the VRouter.
* `status` - (String) The status of the VPC.   `Pending`: The VPC is being configured. `Available`: The VPC is available.

---

### `ipv6_cidr_blocks`

The ipv6_cidr_blocks supports the following attributes:

* `ipv6_cidr_block` - (String) The IPv6 CIDR block of the VPC.
* `ipv6_isp` - (String) Defaults to `BGP`. Valid values: `BGP`: Alibaba Cloud BGP IPv6.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the VPC.
* `delete` - (Defaults to 5 mins) Used when delete the VPC.
* `update` - (Defaults to 5 mins) Used when update the VPC.

## Import

VPC VPC can be imported using the id, e.g.

```shell
$ terraform import alicloud_vpc.example <id>
```
