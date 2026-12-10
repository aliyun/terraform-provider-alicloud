---
subcategory: "Data Security Center (SDDP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sddp_configs"
sidebar_current: "docs-alicloud-datasource-sddp-configs"
description: |-
  Provides a list of Sddp Configs to the user.
---

# alicloud_sddp_configs

This data source provides the Sddp Configs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.133.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_sddp_config" "default" {
  code  = "access_failed_cnt"
  value = 10
}
data "alicloud_sddp_configs" "default" {
  ids         = [alicloud_sddp_config.default.id]
  output_file = "./t.json"
}
output "sddp_config_id" {
  value = data.alicloud_sddp_configs.default.ids
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Config IDs.
* `lang` - (Optional, String) The Request and Receive the Language of the Message Type. Valid values: `zh`, `en`. Default Value: `zh`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `configs` - A list of Sddp Configs.

---

### `configs`

The configs supports the following attributes:

* `code` - (String) Abnormal Alarm General Configuration Module by Using the Encoding.Valid values: `access_failed_cnt`, `access_permission_exprie_max_days`, `log_datasize_avg_days`.
* `config_id` - (String) Configure the Number.
* `default_value` - (String) Default Value.
* `description` - (String) Abnormal Alarm General Description of the Configuration Item.
* `id` - (String) The ID of the Config.
* `value` - (String) The Specified Exception Alarm Generic by Using the Value. Code Different Values for This Parameter the Specific Meaning of Different.
