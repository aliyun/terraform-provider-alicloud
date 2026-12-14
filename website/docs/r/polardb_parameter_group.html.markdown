---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_parameter_group"
description: |-
  Provides a Alicloud Polar Db Parameter Group resource.
---

# alicloud_polardb_parameter_group

Provides a Polar Db Parameter Group resource.

For information about Polar Db Parameter Group and how to use it, see [What is Parameter Group](https://www.alibabacloud.com/help/en/polardb/polardb-for-mysql/user-guide/apply-a-parameter-template).

-> **NOTE:** Available since v1.183.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_polardb_parameter_group&exampleId=913a6c26-912e-966d-761a-0dc09e1eb18070b69337&activeTab=example&spm=docs.r.polardb_parameter_group.0.913a6c2691&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

resource "alicloud_polardb_parameter_group" "example" {
  parameter_group_name = "example_value"
  db_type              = "MySQL"
  db_version           = "8.0"
  parameters {
    param_name  = "wait_timeout"
    param_value = "86400"
  }
  description = "example_value"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_polardb_parameter_group&spm=docs.r.polardb_parameter_group.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `db_type` - (Required, ForceNew, String) The type of the database engine. Supported values:
  - `MySQL`: PolarDB for MySQL.
* `db_version` - (Required, ForceNew, String) The version of the database engine. Supported values:
  - `5.6`: Version 5.6.
  - `5.7`: Version 5.7.
  - `8.0`: Version 8.0.
* `description` - (Optional, ForceNew, String) The description of the parameter template.
* `parameter_group_name` - (Optional, ForceNew, Computed, String, Available since v1.263.0) The name of the parameter template. The name must meet the following requirements:

  - It must start with a letter and can contain letters, digits, and underscores (_). It cannot contain Chinese characters or end with an underscore (_).

  - It must be 8 to 64 characters in length.
* `parameters` - (Required, ForceNew, Set) Details about the parameters. See [`parameters`](#parameters) below.

  -> **NOTE:**  You can view all parameter details for the target database engine version database cluster through the [DescribeParameterTemplates](https://next.api.alibabacloud.com/document/polardb/2017-08-01/DescribeParameterTemplates), including parameter name, value.

* `resource_group_id` - (Optional, ForceNew, String, Available since v2.3.0) The ID of the resource group in which to create the parameter template. You can use the ID of an `alicloud_resource_manager_resource_group` resource, for example, `alicloud_resource_manager_resource_group.example.id`. This argument is only used when creating the parameter template. The PolarDB API does not return it, so it cannot be read back or used to detect drift, and importing an existing parameter template does not restore it. Configuring it for an imported parameter template forces a replacement.

The following arguments will be discarded. Please use new fields as soon as possible:

* `name` - (Deprecated since v1.263.0, String). Field `name` has been deprecated from provider version 1.263.0. New field `parameter_group_name` instead.

---

### `parameters`

The parameters supports the following, you can view all parameter details for the target database engine version database cluster through the [DescribeParameterTemplates](https://next.api.alibabacloud.com/document/polardb/2017-08-01/DescribeParameterTemplates), including parameter name, value.

* `param_value` - (Optional, ForceNew, String) The value of the parameter.
* `param_name` - (Optional, ForceNew, String) The name of the parameter.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The time when the parameter template was created. The time is in the yyyy-MM-ddTHH:mm:ssZ format. The time is displayed in UTC.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Parameter Group.
* `delete` - (Defaults to 5 mins) Used when delete the Parameter Group.

## Import

Polar Db Parameter Group can be imported using the id, e.g.

```shell
$ terraform import alicloud_polardb_parameter_group.example <id>
```
