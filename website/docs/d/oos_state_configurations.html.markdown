---
subcategory: "Operation Orchestration Service (OOS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_oos_state_configurations"
sidebar_current: "docs-alicloud-datasource-oos-state-configurations"
description: |-
  Provides a list of Oos State Configurations to the user.
---

# alicloud_oos_state_configurations

This data source provides the Oos State Configurations of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.147.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_oos_state_configurations" "ids" {}
output "oos_state_configuration_id_1" {
  value = data.alicloud_oos_state_configurations.ids.configurations.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of State Configuration IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `tags` - (Optional, Map) The tag of the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `configurations` - A list of Oos State Configurations.

---

### `configurations`

The configurations supports the following attributes:

* `configure_mode` - (String) The configuration mode.
* `create_time` - (String) The creation time.
* `update_time` - (String) The time when the configuration is updated.
* `description` - (String) The description.
* `id` - (String) The ID of the State Configuration.
* `parameters` - (String) The parameters.
* `resource_group_id` - (String) The ID of the resource group.
* `schedule_expression` - (String) The schedule expression.
* `schedule_type` - (String) The schedule type.
* `state_configuration_id` - (String) The ID of the final state configuration.
* `tags` - (Map) The tag of the resource.
* `targets` - (String) The target resource.
* `template_id` - (String) The ID of the template.
* `template_name` - (String) The name of the template.
* `template_version` - (String) The version of the template.
