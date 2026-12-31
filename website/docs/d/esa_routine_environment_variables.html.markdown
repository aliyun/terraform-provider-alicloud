---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_routine_environment_variables"
description: |-
  Provides the environment variables of an ESA Routine environment.
---

# alicloud_esa_routine_environment_variables

Provides the environment variables of an ESA Routine environment.

For information about ESA Routine Environment Variables and how to use it, see [What is Routine Environment Variables](https://next.api.alibabacloud.com/document/ESA/2024-09-10/ListRoutineEnvironmentVariables).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The underlying `ListRoutineEnvironmentVariables` API does not return secret values in cleartext; a `secret_text` variable is reported with the value returned by the service.

## Example Usage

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
  }
}

data "alicloud_esa_routine_environment_variables" "default" {
  routine_name = alicloud_esa_routine_environment_variables.default.routine_name
  env          = alicloud_esa_routine_environment_variables.default.env
}
```

## Argument Reference

The following arguments are supported:

* `routine_name` - (Required, String) The name of the Routine.
* `env` - (Required, String) The environment name. Valid values: `production` and `staging`.
* `keyword` - (Optional, String) A keyword to filter environment variables by name, case insensitive.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source. The value is formulated as `<routine_name>:<env>`.
* `environment_variable_count` - (Int) The number of environment variables returned.
* `environment_variables` - (Map) The environment variables. See [`environment_variables`](#environment_variables) below.

---

### `environment_variables`

The `environment_variables` supports the following:

* `type` - (String) The variable type. Valid values: `plain_text` and `secret_text`.
* `value` - (String) The variable value.
