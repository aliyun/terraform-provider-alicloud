---
subcategory: "Operation Orchestration Service (OOS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_oos_templates"
sidebar_current: "docs-alicloud-datasource-oos-templates"
description: |-
    Provides a list of OOS Templates.
---

# alicloud_oos_templates

This data source provides a list of OOS Templates in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.92.0.

## Example Usage

```terraform
# Declare the data source

data "alicloud_oos_templates" "example" {
  name_regex = "test"
  tags = {
    "Created" = "TF",
    "For"     = "template Test"
  }
  share_type  = "Private"
  has_trigger = false
}


output "first_template_name" {
  value = "${data.alicloud_oos_templates.example.templates.0.template_name}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of OOS Template ids. Each element in the list is same as `template_name`.
* `name_regex` - (Optional, String) A regex string to filter the results by the `template_name`.
* `category` - (Optional, String) The category of template. Supported values:
  - `TimerTrigger`: Timer trigger template.
  - `EventTrigger`: Event trigger template.
  - `AlarmTrigger`: Alarm trigger template.
  - `Other`: Other template.

  -> **NOTE:** The API description lists these categories with "etc."; additional categories may be supported.
* `created_by` - (Optional, String) The creator of the template.
* `created_date` - (Optional, String) The template whose creation time is less than or equal to the specified time. The format is: YYYY-MM-DDThh:mm::ssZ.
* `has_trigger` - (Optional, Bool) Is it triggered successfully.
* `share_type` - (Optional, String) The sharing type of the template. Valid values: `Private`, `Public`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `template_format` - (Optional, String) The format of the template. Valid values: `JSON`, `YAML`.
* `template_type` - (Optional, String) The type of OOS template. Supported values:
  - `Automation`: Automation template.
  - `State`: Configuration list (State) template.
  - `Package`: Package template.
* `sort_field` - (Optional, String) Sort field. Valid values: `TotalExecutionCount`, `Popularity`, `TemplateName` and `CreatedDate`. Default to `TotalExecutionCount`.
* `sort_order` - (Optional, String) Sort order. Valid values: `Ascending`, `Descending`. Default to `Descending`
* `created_date_after` - (Optional, String) Create a template whose time is greater than or equal to the specified time. The format is: YYYY-MM-DDThh:mm:ssZ.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` -  (List) A list of OOS Template ids. Each element in the list is same as `template_name`.
* `names` -  (List, Available in v1.114.0+) A list of OOS Template names.
* `templates` - A list of OOS Templates.

---

### `templates`

The templates supports the following attributes:

* `id` - (String) ID of the OOS Template. The value is same as `template_name`.
* `template_name` - (String) Name of the OOS Template.
* `description` - (String) Description of the OOS Template.
* `template_id` - (String) ID of the OOS Template resource.
* `template_version` - (String) Version of the OOS Template.
* `updated_by` - (String) The user who updated the template.
* `updated_date` - (String) The time when the template was updated.
* `category` - (String) The category of the template.
* `created_by` - (String) The user who created the template.
* `created_date` - (String) The time when the template was created.
* `has_trigger` - (Bool) Whether the template has a trigger.
* `share_type` - (String) The sharing type of the template.
* `tags` - (Map) The tag of the resource.
* `template_format` - (String) The format of the template.
* `template_type` - (String) The type of the OOS Template.
