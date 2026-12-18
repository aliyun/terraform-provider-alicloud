---
subcategory: "Data Lake Formation (DLF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dlf_next_vpc_configs"
sidebar_current: "docs-alicloud-datasource-dlf-next-vpc-configs"
description: |-
  This data source provides the Dlf Next VpcConfigs of the current Alicloud account.
---

# alicloud_dlf_next_vpc_configs

This data source provides the DLF Next trusted VPCs (VPC configurations) of the current Alicloud account: the account/region-level list returned by the GetVpcConfig API, optionally filtered by VPC ID.

For information about DLF Next and how to use it, see [What is DLF Next](https://www.alibabacloud.com/help/en/dlf/).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The list is account/region level and shared: it contains every trusted VPC of the account, not only the ones managed by Terraform. Filter with `ids` when a specific entry is needed.

-> **NOTE:** The provider does not auto-grant the RAM permissions listed below; the caller needs them to call the GetVpcConfig API.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

resource "alicloud_vpc" "default" {
  vpc_name   = "tf-dlf-vpc"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_dlf_next_vpc_config" "default" {
  vpc_id = alicloud_vpc.default.id
}

data "alicloud_dlf_next_vpc_configs" "default" {
  ids = [alicloud_dlf_next_vpc_config.default.vpc_id]
}

output "trusted_options" {
  value = try(data.alicloud_dlf_next_vpc_configs.default.vpc_configs[0].extended_options, {})
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, List) A list of VPC IDs to filter the results by; the matched VPC IDs are also returned here. Without it, every trusted VPC of the account is returned.
* `output_file` - (Optional, String) File path where the Provider saves the trusted VPC list in JSON after filtering.

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `id` - (String) The data source id, a hash of the sorted matched VPC IDs.
* `vpc_configs` - (List) The matched trusted VPC entries. Each element contains:
  * `vpc_id` - The ID of the trusted VPC.
  * `created_at` - The creation time of the entry, a Unix timestamp in milliseconds.
  * `extended_options` - The extended options map of the entry.

## RAM Permissions

The following RAM actions (operate level) are required to read this data source:

* `dlf:GetVpcConfig` - read the trusted VPC set.
