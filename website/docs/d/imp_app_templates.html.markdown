---
subcategory: "Apsara Agile Live (IMP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_imp_app_templates"
sidebar_current: "docs-alicloud-datasource-imp-app-templates"
description: |-
  Provides a list of Imp App Templates to the user.
---

# alicloud_imp_app_templates

This data source provides the Imp App Templates of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.137.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_imp_app_templates" "ids" {}
output "imp_app_template_id_1" {
  value = data.alicloud_imp_app_templates.ids.templates.0.id
}

data "alicloud_imp_app_templates" "nameRegex" {
  name_regex = "^my_AppTemplate"
}
output "imp_app_template_id_2" {
  value = data.alicloud_imp_app_templates.nameRegex.templates.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of App Template IDs.
* `name_regex` - (Optional, String) A regex string to filter results by App Template name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) Application template usage status. Valid values: `attached`, `unattached`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of App Template names.
* `templates` - A list of Imp App Templates.

---

### `templates`

The templates supports the following attributes:

* `app_template_creator` - (String) Apply template creator.
* `app_template_id` - (String) The first ID of the resource.
* `app_template_name` - (String) The name of the resource.
* `component_list` - (List) List of components.
* `config_list` - List of config.
* `create_time` - (String) Creation time.
* `id` - (String) The ID of the App Template.
* `integration_mode` - (String) Integration mode (Integrated SDK:paasSDK, Model Room: standardRoom).
* `scene` - (String) Application Template scenario, e-commerce business, classroom classroom.
* `sdk_info` - (String) SDK information.
* `standard_room_info` - (String) Model room information.
* `status` - (String) Application template usage status.

---

### `templates-config_list`

The config_list supports the following attributes:

* `key` - (String) Config key.
* `value` - (String) Config Value.
