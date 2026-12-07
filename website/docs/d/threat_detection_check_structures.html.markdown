---
subcategory: "Threat Detection"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_check_structures"
sidebar_current: "docs-alicloud-datasource-threat-detection-check-structures"
description: |-
  Provides a list of Threat Detection Check Structure owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_check_structures

This data source provides Threat Detection Check Structure available to the user.[What is Check Structure](https://next.api.alibabacloud.com/document/Sas/2018-12-03/GetCheckStructure)

-> **NOTE:** Available since v1.267.0.

## Example Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_check_structures" "default" {
  lang         = "zh"
  current_page = 1
  page_size    = 10
}

output "alicloud_threat_detection_check_structure_example_standard_type" {
  value = data.alicloud_threat_detection_check_structures.default.structures.0.standard_type
}
```

## Argument Reference

The following arguments are supported:

* `lang` - (Optional, String) The language of the content within the request and response. Default value: `zh`. Valid values: `zh` (Chinese), `en` (English).
* `current_page` - (Optional, Int) The page number. Must be greater than 0.
* `page_size` - (Optional) Number of records per page. Must be greater than 0.
* `task_sources` - (Optional, List) List of task sources.
* `ids` - (Optional, Computed, List) A list of standard IDs (matches `structures.*.standards.*.id`). When set, only structures containing at least one matching standard are returned.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Check Structure IDs.
* `structures` - A list of Check Structure Entries.

---

### `structures`

The structures supports the following attributes:

* `standard_type` - (String) The type of the check item. Valid values: `RISK` (security risk), `IDENTITY_PERMISSION` (Cloud Infrastructure Entitlement Management, CIEM), `COMPLIANCE` (security compliance).
* `standards` - The structure information about the check items of the business type.

---

### `structures-standards`

The standards supports the following attributes:

* `id` - (Int) The standard ID of the check item.
* `show_name` - (String) The display name of the standard for the check item.
* `type` - (String) The standard type of the check item. Valid values: `RISK` (security risk), `IDENTITY_PERMISSION` (CIEM), `COMPLIANCE` (security compliance).
* `requirements` - The standards of the check items.

---

### `structures-standards-requirements`

The requirements supports the following attributes:

* `id` - (Int) The ID of the requirement item for the check item.
* `show_name` - (String) The display name of the requirement item for the check item.
* `total_check_count` - (Int) The total number of check items for the requirement.
* `sections` - The information about the sections of check items.

---

### `structures-standards-requirements-sections`

The sections supports the following attributes:

* `id` - (Int) The ID of the section for the check item.
* `show_name` - (String) The display name of the section for the check item.
