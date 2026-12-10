---
subcategory: "Cloudauth"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloudauth_face_configs"
sidebar_current: "docs-alicloud-datasource-cloudauth-face-configs"
description: |-
  Provides a list of Cloudauth Face Configs to the user.
---

# alicloud_cloudauth_face_configs

This data source provides the Cloudauth Face Configs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.137.0+.

## Example Usage

Basic Usage

```terraform
resource "alicloud_cloudauth_face_config" "default" {
  biz_name = "example-value"
  biz_type = "example-value"
}

data "alicloud_cloudauth_face_configs" "default" {
  ids        = [alicloud_cloudauth_face_config.default.id]
  name_regex = alicloud_cloudauth_face_config.default.biz_name
}

output "face_config" {
  value = data.alicloud_cloudauth_face_configs.default.configs.0
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Face Config IDs.
* `name_regex` - (Optional, String) A regex string to filter results by `biz_name`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Face Config names.

* `configs` - A list of Cloudauth Face Configs.

---

### `configs`

The configs supports the following attributes:

* `biz_name` - (String) Scene name.
* `biz_type` - (String) Scene type.

  -> **NOTE:** The biz_type cannot exceed 32 characters and can only use English letters, numbers and dashes (-).
* `gmt_updated` - (String) The Update Time.
