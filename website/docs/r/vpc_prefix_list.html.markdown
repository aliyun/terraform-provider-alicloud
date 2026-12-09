---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_prefix_list"
sidebar_current: "docs-alicloud-resource-vpc-prefix-list"
description: |-
  Provides a Alicloud Vpc Prefix List resource.
---

# alicloud_vpc_prefix_list

Provides a Vpc Prefix List resource. This resource is used to create a prefix list.

For information about Vpc Prefix List and how to use it, see [What is Prefix List](https://www.alibabacloud.com/help/zh/virtual-private-cloud/latest/creatvpcprefixlist).

-> **NOTE:** Available since v1.182.0.

~> NOTE: The `entrys` field of this resource cannot be used together with `alicloud_vpc_prefix_list_entry` resources on the same prefix list. This resource reconciles `entrys` as a full set: its read records every cloud entry of the list, so even without `entrys` in the configuration its plans will propose removing entries added by `alicloud_vpc_prefix_list_entry` or out-of-band, and applying them will remove those entries. When the entries of this prefix list are managed by `alicloud_vpc_prefix_list_entry` resources in other modules or states, declare `lifecycle { ignore_changes = [entrys] }` on this resource.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_vpc_prefix_list&exampleId=38895847-b21b-3749-8a7a-26005f216ae6ac29ede2&activeTab=example&spm=docs.r.vpc_prefix_list.0.38895847b2&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-prefixlist-example"
}

resource "alicloud_resource_manager_resource_group" "defaultRg" {
  display_name        = "tf-prefixlist-default-rg"
  resource_group_name = var.name
}

resource "alicloud_resource_manager_resource_group" "changeRg" {
  display_name        = "tf-prefixlist-change-rg"
  resource_group_name = "${var.name}1"
}


resource "alicloud_vpc_prefix_list" "default" {
  max_entries             = 50
  resource_group_id       = alicloud_resource_manager_resource_group.defaultRg.id
  prefix_list_description = "test"
  ip_version              = "IPV4"
  prefix_list_name        = var.name
  entrys {
    cidr        = "192.168.0.0/16"
    description = "test"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_vpc_prefix_list&spm=docs.r.vpc_prefix_list.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `entrys` - (Optional) The CIDR address block list of the prefix list. See [`entrys`](#entrys) below.
* `ip_version` - (Optional, ForceNew, Computed, String) The IP version of the prefix list. Value:-**IPV4**:IPv4 version.-**IPV6**:IPv6 version. Valid values: `IPV4`, `IPV6`.
* `max_entries` - (Optional, Computed, Int) The maximum number of entries for CIDR address blocks in the prefix list.
* `prefix_list_description` - (Optional, String) The description of the prefix list.It must be 2 to 256 characters in length and must start with a letter or Chinese, but cannot start with `http://` or `https://`.
* `prefix_list_name` - (Optional, String) The name of the prefix list. The name must be 2 to 128 characters in length, and must start with a letter. It can contain digits, periods (.), underscores (_), and hyphens (-).
* `resource_group_id` - (Optional, Computed, String, Available since v1.205.0) The ID of the resource group to which the PrefixList belongs.
* `tags` - (Optional, Map, Available since v1.205.0) The tags of PrefixList.

---

### `entrys`

The Entries supports the following:

* `cidr` - (Optional, String) The CIDR address block of the prefix list.
* `description` - (Optional, String) The description of the cidr entry. It must be 2 to 256 characters in length and must start with a letter or Chinese, but cannot start with `http://` or `https://`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The time when the prefix list was created.
* `prefix_list_association` - The association list information of the prefix list.
* `prefix_list_id` - (String) The ID of the query Prefix List.
* `share_type` - (String) The share type of the prefix list. Value:-**Shared**: indicates that the prefix list is a Shared prefix list.-Null: indicates that the prefix list is not a shared prefix list.
* `status` - (String) Resource attribute fields that represent the status of the resource.

---

### `prefix_list_association`

The prefix_list_association supports the following attributes:

* `owner_id` - (String) The ID of the Alibaba Cloud account (primary account) to which the prefix list belongs.
* `prefix_list_id` - (String) The instance ID of the prefix list.
* `reason` - (String) Reason when the association fails.
* `region_id` - (String) The region ID of the prefix list to be queried.
* `resource_id` - (String) The ID of the associated resource.
* `resource_type` - (String) The associated resource type. Value:-**vpcRouteTable**: The VPC route table.-**trRouteTable**: the routing table of the forwarding router.
* `resource_uid` - (String) The ID of the Alibaba Cloud account (primary account) to which the resource bound to the prefix list belongs.
* `status` - (String) The association status of the prefix list. Value:-**Created**: Success.-**ModifyFailed**: is not associated with the latest version.-**Creating**: Creating.-**Modifying**: Modifying.-**Deleting**: Deleting.-**Deleted**: Deleted.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Prefix List.
* `delete` - (Defaults to 5 mins) Used when delete the Prefix List.
* `update` - (Defaults to 5 mins) Used when update the Prefix List.

## Import

Vpc Prefix List can be imported using the id, e.g.

```shell
$ terraform import alicloud_vpc_prefix_list.example <id>
```
