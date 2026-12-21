---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_playbooks"
description: |-
  Provides a list of Threat Detection Playbooks to the user.
---

# alicloud_threat_detection_playbooks

This data source provides the Threat Detection Playbooks of the current Alibaba Cloud user.

For information about Threat Detection Playbook and how to use it, see [What is Playbook](https://next.api.alibabacloud.com/document/sophonsoar/2025-09-03/ListPlaybooks).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The `name_regex` filter and multi-value `ids` filters are applied on the provider side after all pages are read. A single `ids` entry and `param_types` are sent to the API and rechecked by the provider. The `total_count` attribute reports the number returned by the API for the server-filtered query before provider-side filtering.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

variable "name" {
  default = "terraform-example-playbooks"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name        = var.name
  playbook_description = "terraform example playbook"
  playbook_param_type  = "custom"

  playbook_input_configs {
    field_name        = "appName"
    field_type        = "String"
    default_value     = "test"
    required          = false
    arrayed           = false
    field_path        = "xx.appName"
    field_check_regex = "^[a-zA-Z0-9_-]{2,128}$"
    field_example     = "test"
    field_class       = "normal"
    field_description = "application name"
  }

  playbook_output_configs {
    field_name        = "ip"
    field_type        = "String"
    field_description = "Single IP"
    default_value     = "1.1.1.1"
    field_example     = "2.2.2.2"
  }
}

data "alicloud_threat_detection_playbooks" "ids" {
  ids = [alicloud_threat_detection_playbook.default.id]
}

output "threat_detection_playbook_id_1" {
  value = data.alicloud_threat_detection_playbooks.ids.playbooks.0.playbook_uuid
}

output "threat_detection_playbook_input_regex" {
  value = data.alicloud_threat_detection_playbooks.ids.playbooks.0.playbook_input_configs.0.field_check_regex
}

output "threat_detection_playbook_output_default" {
  value = data.alicloud_threat_detection_playbooks.ids.playbooks.0.playbook_output_configs.0.default_value
}
```

Filter by name regex and status

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

variable "filter_name" {
  default = "terraform-example-playbooks-filter"
}

resource "alicloud_threat_detection_playbook" "filtered" {
  playbook_name       = var.filter_name
  playbook_param_type = "custom"
}

data "alicloud_threat_detection_playbooks" "filtered" {
  ids           = [alicloud_threat_detection_playbook.filtered.id]
  name_regex    = "^${alicloud_threat_detection_playbook.filtered.playbook_name}$"
  status        = 0
  playbook_type = "user"
  param_types   = ["custom"]
}

output "threat_detection_playbook_names" {
  value = data.alicloud_threat_detection_playbooks.filtered.names
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of playbook UUIDs used to filter the results. When omitted or empty, no ID filter is applied. A single configured ID is sent to the API; all configured IDs are rechecked by the provider. The attribute is also an output holding the UUIDs of the matched playbooks.
* `name_regex` - (Optional, String) A regex string to filter results by playbook name. The filter is applied on the provider side after all pages are read.
* `status` - (Optional, Int) The publishing status used to filter the playbooks. Valid values: `0` (not published) and `1` (published).
* `playbook_type` - (Optional, String) The type of the playbooks used to filter the results. Valid values: `preset`, `user` and `component`.
* `param_types` - (Optional, List) A list of parameter types sent to the API and rechecked by the provider. Valid values: `template-ip`, `template-file`, `template-process`, `template-host`, `template-domain`, `template-container`, `template-incident`, `template-alert` and `custom`.
* `execution_start_time` - (Optional, Int) The start time of the latest playbook execution used to filter the results, as a millisecond timestamp.
* `execution_end_time` - (Optional, Int) The end time of the latest playbook execution used to filter the results, as a millisecond timestamp.
* `order` - (Optional, String) The sorting order. Valid values: `desc` and `asc`.
* `order_field` - (Optional, String) The field used for sorting. Valid values: `UpdateTime` and `ExecutionTime`.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the data source, derived from the configured filters and the matched playbook UUIDs.
* `ids` - (Computed, List) The UUIDs of the matched playbooks.
* `names` - (Computed, List) The names of the matched playbooks.
* `total_count` - (Computed, Int) The total number of playbooks reported by the API for the server-filtered query. Provider-side filters such as `name_regex` can reduce the returned `playbooks` further.
* `playbooks` - (Computed, List) A list of playbooks that match the configured filters. See [`playbooks`](#playbooks) below.

---

### `playbooks`

* `playbook_uuid` - (Computed, String) The UUID of the playbook.
* `playbook_name` - (Computed, String) The name of the playbook.
* `playbook_description` - (Computed, String) The description of the playbook.
* `playbook_type` - (Computed, String) The type of the playbook. Valid values: `preset`, `user` and `component`.
* `playbook_param_type` - (Computed, String) The parameter type of the playbook.
* `playbook_status` - (Computed, Int) The publishing status of the playbook. Valid values: `0` (not published) and `1` (published).
* `playbook_extension` - (Computed, String) The extension information of the playbook.
* `playbook_input_configs` - (Computed, List) The input parameter configuration list of the playbook. See [`playbook_input_configs`](#playbooks-playbook_input_configs) below.
* `playbook_output_configs` - (Computed, List) The output parameter configuration list of the playbook. See [`playbook_output_configs`](#playbooks-playbook_output_configs) below.
* `create_time` - (Computed, String) The time when the playbook was created, as a millisecond timestamp.
* `update_time` - (Computed, String) The time when the playbook was last updated, as a millisecond timestamp.

---

### `playbooks-playbook_input_configs`

* `field_name` - (Computed, String) The name of the input field.
* `field_type` - (Computed, String) The type of the input field.
* `default_value` - (Computed, String) The default value of the input field.
* `required` - (Computed, Bool) Whether the input field is required.
* `arrayed` - (Computed, Bool) Whether the input field is an array.
* `field_path` - (Computed, String) The path of the input field. The API can return an empty value for top-level input fields; this data source exposes the returned value without substituting a configured value.
* `field_check_regex` - (Computed, String) The regular expression used to validate the input field.
* `field_example` - (Computed, String) The example value of the input field.
* `field_class` - (Computed, String) The class of the input field. Valid values: `normal` and `custom`.
* `field_description` - (Computed, String) The description of the input field.

---

### `playbooks-playbook_output_configs`

* `field_name` - (Computed, String) The name of the output field.
* `field_type` - (Computed, String) The type of the output field.
* `field_description` - (Computed, String) The description of the output field.
* `default_value` - (Computed, String) The default value of the output field.
* `field_example` - (Computed, String) The example value of the output field.
