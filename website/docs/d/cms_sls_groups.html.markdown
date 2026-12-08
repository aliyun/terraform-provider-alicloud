---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_sls_groups"
sidebar_current: "docs-alicloud-datasource-cms-sls-groups"
description: |-
  Provides a list of Cms Sls Groups to the user.
---

# alicloud_cms_sls_groups

This data source provides the Cms Sls Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.171.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_sls_groups" "ids" {
  ids = ["example_id"]
}
output "cms_sls_group_id_1" {
  value = data.alicloud_cms_sls_groups.ids.groups.0.id
}

data "alicloud_cms_sls_groups" "nameRegex" {
  name_regex = "^my-SlsGroup"
}
output "cms_sls_group_id_2" {
  value = data.alicloud_cms_sls_groups.nameRegex.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Sls Group IDs. Its element value is same as Sls Group Name.
* `keyword` - (Optional, String)  The keywords of the `sls_group_name` or `sls_group_description` of the Sls Group.
* `name_regex` - (Optional, String) A regex string to filter results by Sls Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Sls Group names.
* `groups` - A list of Cms Sls Groups.

---

### `groups`

The groups supports the following attributes:

* `create_time` - (String) The creation time of the resource.
* `id` - (String) The ID of the Sls Group. Its value is same as Queue Name.
* `sls_group_config` - The Config of the Sls Group.
* `sls_group_description` - (String) The Description of the Sls Group.
* `sls_group_name` - (String) The name of the resource.

---

### `groups-sls_group_config`

The sls_group_config supports the following attributes:

* `sls_logstore` - (String) The name of the Log Store.
* `sls_project` - (String) The name of the Project.
* `sls_region` - (String) The Sls Region.
* `sls_user_id` - (String) The ID of the Sls User.
