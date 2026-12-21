---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_playbook"
description: |-
  Provides a Alicloud Threat Detection Playbook resource.
---

# alicloud_threat_detection_playbook

Provides a Threat Detection Playbook resource.

For information about Threat Detection Playbook and how to use it, see [What is Playbook](https://next.api.alibabacloud.com/document/sophonsoar/2025-09-03/CreatePlaybook).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** A playbook is created as an unpublished draft. Set `playbook_status` to `1` to publish it. The API has no unpublish operation, so a published playbook cannot be changed back to `0`; delete and recreate it to manage an unpublished playbook again.

-> **NOTE:** `playbook_task_flow` is the workflow of the playbook as a non-empty JSON string when configured. Use the output of the playbook designer as the value; the provider sends it unchanged.

-> **NOTE:** Reads use the draft version for an unpublished playbook and the online version after `playbook_status` is set to `1`, so the state reflects the configuration of the version selected by the publishing status.

-> **NOTE:** The publish call records `playbook_description` as the release note. The API limits that note to 128 characters, so a longer description is truncated to 128 characters for the publish request; the stored playbook description itself is not changed.

-> **NOTE:** `field_class` defaults to `normal`, while `required` and `arrayed` default to `false`. Values returned by the API for these fields are preserved on read and import.

-> **NOTE:** The API does not return `field_path` for top-level input fields. The provider retains the configured value in state and does not treat an empty response for this field as a read failure. `field_check_regex` and `playbook_output_configs` are still checked against the API response.

-> **NOTE:** `playbook_input_configs` and `playbook_output_configs` are replaced as a whole on update, and the provider reads the playbook back to verify that the server reported the configured members. The comparison ignores the order of the items. The API also supports nested `field_configs` for `field_class = "custom"`; those nested configurations are not managed by this resource and are not preserved when the parameter configurations are updated.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

variable "name" {
  default = "terraform-example-playbook"
}

resource "alicloud_threat_detection_playbook" "default" {
  playbook_name        = var.name
  playbook_description = "terraform example playbook"
  playbook_param_type  = "custom"
  playbook_status      = 1
  playbook_task_flow = jsonencode([
    {
      id     = "58d87b7d-28d9-4f0e-b135-4adc4f1a70e4"
      zIndex = 1
      data = {
        nodeType    = "startEvent"
        appType     = "basic"
        nodeName    = "start"
        icon        = "icon-circle"
        description = "start"
      }
      position = { x = -440, y = -170 }
    },
    {
      id     = "5293c3f9-e1c9-4a49-b0eb-635067dc67e8"
      zIndex = 1
      data = {
        nodeType   = "sequenceFlow"
        appType    = "basic"
        icon       = "icon-upper-right-arrow"
        isRequired = true
      }
      source   = { cell = "58d87b7d-28d9-4f0e-b135-4adc4f1a70e4" }
      target   = { cell = "317dd1be-2d20-460e-977e-1fc936ffb583" }
      vertices = []
    },
    {
      id     = "317dd1be-2d20-460e-977e-1fc936ffb583"
      zIndex = 1
      data = {
        nodeType    = "endEvent"
        appType     = "basic"
        nodeName    = "end"
        icon        = "icon-radio-off-full"
        description = "end"
      }
      position = { x = -140, y = -170 }
    }
  ])

  playbook_input_configs {
    field_name        = "appName"
    field_type        = "String"
    default_value     = "test"
    required          = true
    arrayed           = false
    field_path        = "xx.appName"
    field_check_regex = "[a-zA-Z0-9_-]{2,128}"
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
```

## Argument Reference

The following arguments are supported:

* `playbook_name` - (Required, String) The name of the playbook. The name must be 2 to 128 characters long and can contain only letters, digits, underscores (_), and hyphens (-).
* `playbook_description` - (Optional, Computed, String) The description of the playbook. It must contain 1 to 512 characters when configured; an empty string is rejected. When omitted at creation, no description is sent to the API. When omitted during an update, the current description is retained rather than cleared. When the playbook is published, this value is also used as the release note, truncated to the 128-character limit of the publish API.
* `playbook_param_type` - (Optional, Computed, String) The parameter type of the playbook. Valid values: `template-ip`, `template-file`, `template-process`, `template-host`, `template-domain`, `template-container`, `template-incident`, `template-alert` and `custom`. Defaults to `custom` at creation. When omitted during an update, the current parameter type is retained rather than reset to the default.
* `playbook_status` - (Optional, Computed, Int) The publishing status of the playbook. Valid values: `0` (not published) and `1` (published). Set it to `1` to publish the playbook. When omitted, the status reported by the API is used. The API has no unpublish operation, so a published playbook cannot be changed back to `0`.
* `playbook_task_flow` - (Optional, Computed, String) The workflow of the playbook, as a JSON string. It must be non-empty when configured. Use the playbook designer output for this value. When omitted at creation, the API-provided workflow is used; when omitted during an update, the current workflow is retained rather than reset to an API-provided default.
* `playbook_input_configs` - (List) The input parameter configuration list of the playbook. The complete list is sent on every write, and the provider reads the playbook back to verify it was applied. See [`playbook_input_configs`](#playbook_input_configs) below.
* `playbook_output_configs` - (List) The output parameter configuration list of the playbook. The complete list is sent on every write, and the provider reads the playbook back to verify it was applied. See [`playbook_output_configs`](#playbook_output_configs) below.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `playbook_input_configs`

* `field_name` - (Optional, String) The name of the input field.
* `field_type` - (Optional, String) The type of the input field. Valid values: `String`, `Long`, `Integer`, `Double`, `Boolean`, `ip`, `file`, `process`, `incident`, `alert`, `host`, `domain` and `container`.
* `default_value` - (Optional, String) The default value of the input field.
* `required` - (Optional, Computed, Bool) Whether the input field is required. Defaults to `false`.
* `arrayed` - (Optional, Computed, Bool) Whether the input field is an array. Defaults to `false`.
* `field_path` - (Optional, String) The path of the input field. The API does not return this value for top-level input fields; the provider retains the configured value in state. After importing a playbook, restore this value in configuration because it cannot be recovered from the API.
* `field_check_regex` - (Optional, String) The regular expression used to validate the input field.
* `field_example` - (Optional, String) The example value of the input field.
* `field_class` - (Optional, Computed, String) The class of the input field. Valid values: `normal` and `custom`. Defaults to `normal`. When set to `custom`, the API supports nested `field_configs`, which are not managed by this resource.
* `field_description` - (Optional, String) The description of the input field.

---

### `playbook_output_configs`

* `field_name` - (Optional, String) The name of the output field.
* `field_type` - (Optional, String) The type of the output field. Valid values: `String`, `Long`, `Integer`, `Double` and `Boolean`.
* `field_description` - (Optional, String) The description of the output field.
* `default_value` - (Optional, String) The default value of the output field.
* `field_example` - (Optional, String) The example value of the output field.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the playbook. It is the `PlaybookUuid` returned by the API.
* `playbook_type` - (Computed, String) The type of the playbook. Valid values: `preset`, `user` and `component`.
* `playbook_version` - (Computed, String) The version number of the playbook.
* `playbook_task_flow_uuid` - (Computed, String) The UUID of the playbook workflow.
* `playbook_params_example` - (Computed, String) The input example of the playbook.
* `playbook_extension` - (Computed, String) The extension information of the playbook.
* `create_time` - (Computed, String) The time when the playbook was created, as a millisecond timestamp.
* `update_time` - (Computed, String) The time when the playbook was last updated, as a millisecond timestamp.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Optional, String) Used when creating the Playbook. Defaults to `10m`.
* `update` - (Optional, String) Used when updating the Playbook. Defaults to `10m`.
* `delete` - (Optional, String) Used when deleting the Playbook. Defaults to `10m`.

## Import

Threat Detection Playbook can be imported using the id. Only playbooks with `playbook_type = "user"` can be imported and managed. Imports of `preset` or `component` playbooks are rejected because the API does not permit their deletion, e.g.

```shell
$ terraform import alicloud_threat_detection_playbook.example <PlaybookUuid>
```
