---
subcategory: "Tair (Redis OSS-Compatible) and Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_kvstore_parameter_group"
description: |-
  Provides a KVStore (Redis) parameter group resource.
---

# alicloud_kvstore_parameter_group

Provides a KVStore (Redis) parameter group resource. A parameter group holds a named set of engine parameters that can be applied to KVStore instances.

For information about KVStore parameter groups and how to use them, see [What is Parameter Group](https://www.alibabacloud.com/help/en/redis/developer-reference/api-r-kvstore-2015-01-01-createparametergroup).

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_kvstore_parameter_group" "example" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_example"
  parameter_group_desc = "Managed by Terraform"
  parameters = {
    hz = "15"
  }
}
```

## Argument Reference

The following arguments are supported:

* `category` - (Required, ForceNew, String) The category of the parameter group. Valid values: `standard` (Redis open source edition) and `enterprise` (Tair enterprise edition). The API reports the category back as an integer, which the provider maps onto these values. The category cannot be changed on an existing parameter group, so changing this argument forces a new resource.
* `engine_type` - (Required, ForceNew, String) The engine type of the parameter group. Valid values: `redis` (Redis open source edition or Tair memory edition), `tair_pena` (Tair persistent memory edition) and `tair_pdb` (Tair disk edition, ESSD/SSD).
* `engine_version` - (Required, ForceNew, String) The engine version of the parameter group. Valid values: `5.0`, `6.0`, `7.0` for `redis` (and Tair memory edition); `1.0` for `tair_pena`; `1.0` for `tair_pdb` ESSD and `2.0` for `tair_pdb` SSD.
* `parameter_group_name` - (Required, String) The name of the parameter group. The name must be 8 to 64 characters in length, can contain only letters, digits and underscores (`_`), and must start with a letter.
* `parameter_group_desc` - (Optional, String) The description of the parameter group. The description can be 0 to 200 characters in length. Removing it clears the description on the API side.
* `parameters` - (Required, Map) The parameter names and values of the parameter group. The API receives them as one JSON document, and an update overwrites the previous parameter set. For example, `hz = "15"` sets the `hz` parameter to `15`. Refer to the parameter management page of the Redis console for the parameters available to each engine version.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the parameter group.
* `created` - (String) The creation time of the parameter group.
* `modified` - (String) The most recent modification time of the parameter group.

## Timeouts

The [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) block allows you to specify timeouts for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the parameter group.
* `update` - (Defaults to 5 mins) Used when updating the parameter group.

## Import

KVStore parameter group can be imported using the id, e.g.

```shell
$ terraform import alicloud_kvstore_parameter_group.example <parameter_group_id>
```
