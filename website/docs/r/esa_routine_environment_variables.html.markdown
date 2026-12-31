---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_routine_environment_variables"
description: |-
  Provides a Alicloud ESA Routine Environment Variables resource.
---

# alicloud_esa_routine_environment_variables

Provides a ESA Routine Environment Variables resource. It manages the environment variables of one Routine environment (`production` or `staging`).

For information about ESA Routine Environment Variables and how to use it, see [What is Routine Environment Variables](https://next.api.alibabacloud.com/document/ESA/2024-09-10/SetRoutineEnvironmentVariables).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The underlying `ListRoutineEnvironmentVariables` API does not return secret values in cleartext. For a `secret_text` variable that is already managed in state, the provider keeps the previously known value during refresh; when the variable is only known from the API (for example right after an import), the value returned by the service is stored. Out-of-band changes to a `secret_text` value are therefore not detected as drift. `plain_text` values are refreshed from the service.

Omitting `environment_variables` or setting it to `null` adopts the current live variables without clearing them during Create or Update. With an explicit map, this resource exclusively manages the entire Routine environment: Create deletes pre-existing variables absent from the map, and Update removes variables no longer present. Use an explicit map only when Terraform should exclusively own the complete variable set.

Destroying this resource always deletes all variables in the Routine environment, including variables adopted through an omitted or `null` map.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_esa_routine" "default" {
  name        = var.name
  description = var.name
}

resource "alicloud_esa_routine_environment_variables" "default" {
  routine_name = alicloud_esa_routine.default.name
  env          = "production"
  environment_variables = {
    LOG_LEVEL = {
      type  = "plain_text"
      value = "info"
    }
    API_TOKEN = {
      type  = "secret_text"
      value = "example-secret-value"
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `routine_name` - (Required, String, ForceNew) The name of the Routine.
* `env` - (Required, String, ForceNew) The environment name. Valid values: `production` and `staging`.
* `environment_variables` - (Optional, Computed, Map) The environment variables. See [`environment_variables`](#environment_variables) below.

---

### `environment_variables`

The `environment_variables` supports the following:

* `type` - (Required, String) The variable type. Valid values: `plain_text` and `secret_text`.
* `value` - (Required, String) The variable value.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource supplied above. The value is formulated as `<routine_name>:<env>`.
* `environment_variable_count` - (Int) The number of environment variables.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the Routine Environment Variables.
* `update` - (Defaults to 10 mins) Used when update the Routine Environment Variables.
* `delete` - (Defaults to 10 mins) Used when delete the Routine Environment Variables.

## Import

ESA Routine Environment Variables can be imported using the id, e.g.

```shell
$ terraform import alicloud_esa_routine_environment_variables.example <routine_name>:<env>
```
