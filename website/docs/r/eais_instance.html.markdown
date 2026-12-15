---
subcategory: "Elastic Accelerated Computing Instances (EAIS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eais_instance"
description: |-
  Provides a Alicloud EAIS Instance resource.
---

# alicloud_eais_instance

Provides a EAIS Instance resource.

Instance resource definition.

For information about EAIS Instance and how to use it, see [What is Instance](https://www.alibabacloud.com/help/en/resource-orchestration-service/latest/aliyun-eais-instance).

-> **NOTE:** Available since v1.137.0.

-> **DEPRECATED:** This resource has been deprecated since v1.278.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

locals {
  zone_id = "cn-hangzhou-h"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/24"
  zone_id      = local.zone_id
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_eais_instance" "default" {
  instance_type     = "eais.ei-a6.2xlarge"
  vswitch_id        = alicloud_vswitch.default.id
  security_group_id = alicloud_security_group.default.id
  instance_name     = var.name
}
```

### Deleting `alicloud_eais_instance` or removing it from your configuration

The `alicloud_eais_instance` resource allows you to manage  `category = "ei"`  instance, but Terraform cannot destroy it.
Deleting the subscription resource or removing it from your configuration will remove it from your state file and management, but will not destroy the Instance.
You can resume managing the subscription instance via the AlibabaCloud Console.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_eais_instance&spm=docs.r.eais_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `category` - (Optional, Computed, String) EAIS instance category, valid values: `eais`, `jupyter`, `ei`, default is `eais`.
* `environment_var` - (Optional, List, Available since v1.246.0) Setting environment variables in eais instance on Initialization See [`environment_var`](#environment_var) below.
* `force` - (Optional, Deprecated since v1.246.0, Bool) Whether to force the deletion when the instance status does not meet the deletion conditions.
* `image` - (Optional, String, Available since v1.246.0) EAIS instance image.
* `instance_name` - (Optional, ForceNew, Computed, String) Name of the instance
* `instance_type` - (Required, ForceNew, String) EAIS instance type. Valid values: `eais.ei-a6.2xlarge`, `eais.ei-a6.medium`.
* `resource_group_id` - (Optional, Computed, String, Available since v1.246.0) The ID of the resource group
* `security_group_id` - (Required, ForceNew, String) Security group ID
* `status` - (Optional, Computed, String) The status of the EAIS instance. Supported values:
  - `Attaching`: The instance is being attached.
  - `Available`: The instance is available.
  - `Bindable`: The instance is ready to be bound.
  - `Bound`: The instance is bound.
  - `Detaching`: The instance is being detached.
  - `InUse`: The instance is in use.
  - `Starting`: The instance is starting.
  - `Stopped`: The instance is stopped.
  - `Unavailable`: The instance is unavailable.

  -> **NOTE:** The status reached after creation depends on `category`: when `category` is `eais` (the default) or not set the instance reaches `Available`; when `category` is `jupyter` it reaches `InUse`; when `category` is `ei` it reaches `Bindable`. For a `jupyter` instance, set `status` to `InUse` to start it or to `Stopped` to stop it.
* `tags` - (Optional, Map, Available since v1.246.0) The tags.
* `vswitch_id` - (Required, ForceNew, String) Switch ID.

---

### `environment_var`

The environment_var supports the following:

* `key` - (Optional, String, Available since v1.246.0) Keys for environment variables
* `value` - (Optional, String, Available since v1.246.0) Values of environment variables

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the resource
* `region_id` - (String) Region ID

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Instance.
* `delete` - (Defaults to 5 mins) Used when delete the Instance.
* `update` - (Defaults to 5 mins) Used when update the Instance.

## Import

EAIS Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_eais_instance.example <id>
```
