---
subcategory: "Threat Detection"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_attack_path_whitelists"
sidebar_current: "docs-alicloud-datasource-threat-detection-attack-path-whitelists"
description: |-
  Provides a list of Threat Detection Attack Path Whitelist owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_attack_path_whitelists

This data source provides Threat Detection Attack Path Whitelist available to the user.[What is Attack Path Whitelist](https://next.api.alibabacloud.com/document/Sas/2018-12-03/CreateAttackPathWhitelist)

-> **NOTE:** Available since v1.292.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_threat_detection_attack_path_whitelist" "default" {
  path_type      = "role_escalation"
  whitelist_type = "PART_ASSET"
  whitelist_name = var.name
  path_name      = "ecs_get_credential_by_create_login_profile"
  remark         = var.name
  attack_path_asset_list {
    instance_id    = "AliyunYundunSASReadOnlyAccess::System"
    region_id      = "cn-hangzhou"
    vendor         = 0
    asset_type     = 15
    asset_sub_type = 2
    node_type      = "end"
  }
}

data "alicloud_threat_detection_attack_path_whitelists" "default" {
  ids            = ["${alicloud_threat_detection_attack_path_whitelist.default.id}"]
  path_type      = "role_escalation"
  whitelist_name = var.name
}

output "alicloud_threat_detection_attack_path_whitelist_example_id" {
  value = data.alicloud_threat_detection_attack_path_whitelists.default.whitelists.0.id
}
```

## Argument Reference

The following arguments are supported:

* `lang` - (Optional, String) The language of the request and response. Valid values: `zh` (Chinese, default), `en` (English).
* `path_name_desc` - (Optional, String) The description of the path name. You can call [ListAvailableAttackPath](https://next.api.alibabacloud.com/document/Sas/2018-12-03/ListAvailableAttackPath) to query the path name descriptions.
* `path_type` - (Optional, String) The path type of the whitelist. You can call [ListAvailableAttackPath](https://next.api.alibabacloud.com/document/Sas/2018-12-03/ListAvailableAttackPath) to query the available path types.
* `whitelist_name` - (Optional, String) The name of the whitelist.
* `ids` - (Optional, Computed, List) A list of Attack Path Whitelist IDs.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Attack Path Whitelist IDs.
* `whitelists` - A list of Attack Path Whitelist Entries.

---

### `whitelists`

The whitelists supports the following attributes:

* `attack_path_asset_list` - The list of attack path cloud product assets.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `attack_path_whitelist_id` - (String) The ID of the attack path whitelist.
* `path_name` - (String) The path name of the whitelist.
* `path_type` - (String) The path type of the whitelist.
* `remark` - (String) The remarks of the whitelist.
* `whitelist_name` - (String) The name of the whitelist.
* `whitelist_type` - (String) The type of the whitelist.
* `id` - (String) The ID of the resource supplied above.

---

### `whitelists-attack_path_asset_list`

The attack_path_asset_list supports the following attributes:

* `asset_sub_type` - (Int) The subtype of the cloud product asset.
* `asset_type` - (Int) The type of the cloud product asset.
* `instance_id` - (String) The instance ID of the cloud product asset.
* `node_type` - (String) The type of the whitelist node.
* `region_id` - (String) The region ID of the cloud product asset instance.
* `vendor` - (Int) The vendor of the cloud product asset.
