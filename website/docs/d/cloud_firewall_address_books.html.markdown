---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_address_books"
sidebar_current: "docs-alicloud-datasource-cloud-firewall-address-books"
description: |-
  Provides a list of Cloud Firewall Address Books to the user.
---

# alicloud_cloud_firewall_address_books

This data source provides the Cloud Firewall Address Books of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.178.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tf-example"
}

resource "alicloud_cloud_firewall_address_book" "default" {
  group_name       = var.name
  group_type       = "ip"
  description      = "tf-description"
  auto_add_tag_ecs = 0
  address_list     = ["10.21.0.0/16", "10.168.0.0/16"]
}

data "alicloud_cloud_firewall_address_books" "ids" {
  ids = [alicloud_cloud_firewall_address_book.default.id]
}

output "cloud_firewall_address_book_id_1" {
  value = data.alicloud_cloud_firewall_address_books.ids.books.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Address Book IDs.
* `name_regex` - (Optional, String) A regex string to filter results Address Book name.
* `group_type` - (Optional, String) The type of the Address Book. Valid values: `ip`, `ipv6`, `domain`, `port`, `tag`, `asset`, `assetIpv6`.

  -> **NOTE:** From version 1.213.1, `group_type` can be set to `ipv6`, `domain`, `port`. From version 1.286.0, `group_type` can be set to `asset`, `assetIpv6`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Address Book names.
* `books` - A list of Cloud Firewall Address Books.

---

### `books`

The books supports the following attributes:

* `id` - (String) The ID of the Address Book.
* `group_uuid` - (String) The ID of the Address Book.
* `group_name` - (String) The name of the Address Book.
* `group_type` - (String) The type of the Address Book.
* `description` - (String) The description of the Address Book.
* `auto_add_tag_ecs` - (Int) Whether you want to automatically add new matching tags of the ECS IP address to the Address Book.
* `tag_relation` - (String) One or more tags for the relationship between.
* `address_list` - (List) The addresses in the Address Book.
* `address_list_count` - (Int, Available since v1.286.0) The number of addresses in the Address Book.
* `reference_count` - (Int, Available since v1.286.0) The number of times that the Address Book is referenced.
* `asset_member_uids` - (List, Available since v1.286.0) The list of member account UIDs of the asset Address Book.
* `asset_region_resource_types` - (Available since v1.286.0) The list of regions and asset types of the asset Address Book.
* `ecs_tags` - The logical relation among the ECS tags that to be matched.

---

### `books-asset_region_resource_types`

The asset_region_resource_types supports the following attributes:

* `asset_region_id` - (String) The region ID of the assets.
* `resource_type` - The types of the assets.

---

### `books-asset_region_resource_types-resource_type`

The resource_type supports the following attributes:

* `ipv4` - The IPv4 asset types.
* `ipv6` - The IPv6 asset types.

---

### `books-asset_region_resource_types-resource_type-ipv4`

The ipv4 supports the following attributes:

* `eip` - (Bool) Whether the assets of the type EIP are included.
* `ecs_eip` - (Bool) Whether the assets of the type EcsEIP are included.
* `ecs_public_ip` - (Bool) Whether the assets of the type EcsPublicIP are included.
* `slb_eip` - (Bool) Whether the assets of the type SlbEIP are included.
* `slb_public_ip` - (Bool) Whether the assets of the type SlbPublicIP are included.
* `nlb_eip` - (Bool) Whether the assets of the type NlbEIP are included.
* `alb_eip` - (Bool) Whether the assets of the type AlbEIP are included.
* `nat_eip` - (Bool) Whether the assets of the type NatEIP are included.
* `nat_public_ip` - (Bool) Whether the assets of the type NatPublicIP are included.
* `eni_eip` - (Bool) Whether the assets of the type EniEIP are included.
* `ga_eip` - (Bool) Whether the assets of the type GaEIP are included.
* `api_gateway_eip` - (Bool) Whether the assets of the type ApiGatewayEIP are included.
* `ai_gateway_eip` - (Bool) Whether the assets of the type AiGatewayEIP are included.
* `bastion_host_ip` - (Bool) Whether the assets of the type BastionHostIP are included.
* `bastion_host_ingress_ip` - (Bool) Whether the assets of the type BastionHostIngressIP are included.
* `bastion_host_egress_ip` - (Bool) Whether the assets of the type BastionHostEgressIP are included.
* `havip` - (Bool) Whether the assets of the type HAVIP are included.

---

### `books-asset_region_resource_types-resource_type-ipv6`

The ipv6 supports the following attributes:

* `ecs_ipv6` - (Bool) Whether the assets of the type EcsIPv6 are included.
* `slb_ipv6` - (Bool) Whether the assets of the type SlbIPv6 are included.
* `nlb_ipv6` - (Bool) Whether the assets of the type NlbIPv6 are included.
* `alb_ipv6` - (Bool) Whether the assets of the type AlbIPv6 are included.
* `eni_eipv6` - (Bool) Whether the assets of the type EniEIPv6 are included.
* `ga_eipv6` - (Bool) Whether the assets of the type GaEIPv6 are included.
* `api_gateway_eipv6` - (Bool) Whether the assets of the type ApiGatewayEIPv6 are included.
* `ai_gateway_eipv6` - (Bool) Whether the assets of the type AiGatewayEIPv6 are included.

---

### `books-ecs_tags`

The ecs_tags supports the following attributes:

* `tag_key` - (String) The key of ECS tag that to be matched.
* `tag_value` - (String) The value of ECS tag that to be matched.
