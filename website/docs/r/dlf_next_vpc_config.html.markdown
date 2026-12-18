---
subcategory: "Data Lake Formation (DLF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dlf_next_vpc_config"
sidebar_current: "docs-alicloud-resource-dlf-next-vpc-config"
description: |-
  Provides a DLF Next VpcConfig (trusted VPC) resource.
---

# alicloud_dlf_next_vpc_config

Provides a DLF Next Vpc Config (trusted VPC) resource. DLF trusts the VPCs of the current account and region listed in this account-level configuration; a `alicloud_dlf_next_vpc_config` resource manages the entry of exactly one VPC: it makes the VPC trusted and holds that entry's extended options.

For information about DLF Next and how to use it, see [What is DLF Next](https://www.alibabacloud.com/help/en/dlf/).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The DlfNext OpenAPI exposes no dedicated create or delete API for a single VPC entry: GetVpcConfig lists the whole account/region-level set and UpdateVpcConfig upserts or removes entries. This resource is therefore modeled per VPC entry (create = update with `vpc_id`, delete = removal of `vpc_id`). Modeling the full set as one singleton resource would make Terraform remove every trusted VPC it does not manage — including entries shared with other users of the account — so the per-entry shape is used instead.

-> **NOTE:** `extended_options` is replaced wholesale on every update: the new map becomes the complete options set of the entry, and every key not listed in it is dropped. Updating the options also resets `created_at`.

-> **NOTE:** The VPC must exist in the account when the entry is created; the API rejects unknown VPC IDs.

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

resource "alicloud_vpc" "default" {
  vpc_name   = "tf-dlf-vpc"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_dlf_next_vpc_config" "default" {
  vpc_id = alicloud_vpc.default.id

  extended_options = {
    key1 = "value1"
  }

  timeouts {
    create = "5m"
    read   = "1m"
    update = "5m"
    delete = "5m"
  }
}
```

## Argument Reference

The following arguments are supported:

* `vpc_id` - (Required, String, ForceNew) The ID of the VPC to trust, in the `vpc-...` format. The VPC must exist in the account. Changing this field forces the resource to be recreated (the old entry is removed and the new one created).
* `extended_options` - (Optional, Map) The extended options of the trusted VPC entry. The API replaces the whole map on every update: a new value drops every key not present in it, and omitting the attribute leaves the entry with no options. An explicit empty map (`{}`) clears all options and is kept as an empty map in the state.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource, same as `vpc_id`.
* `created_at` - (String) The creation time of the entry, a Unix timestamp in milliseconds. Every update of `extended_options` resets it.

## Timeouts

The `timeouts` block supports `create`, `read`, `update` and `delete`. Each value uses Go duration format, such as `30s`, `5m` or `2h45m`. Defaults are `5m` for create, update and delete, and `1m` for read.

## Import

DLF Next Vpc Config can be imported using the id (`vpc_id`), e.g.

```shell
$ terraform import alicloud_dlf_next_vpc_config.example vpc-bp1xxxxx
```

## RAM Permissions

The following RAM actions (operate level) are required to manage this resource:

* `dlf:GetVpcConfig` - read the trusted VPC set (used for the pre-existence check and verification).
* `dlf:UpdateVpcConfig` - upsert or remove trusted VPC entries.
