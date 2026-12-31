---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_elasticity_assurance"
description: |-
  Provides a Alicloud ECS Elasticity Assurance resource.
---

# alicloud_ecs_elasticity_assurance

Provides a ECS Elasticity Assurance resource.

For information about ECS Elasticity Assurance and how to use it, see [What is Elasticity Assurance](https://www.alibabacloud.com/help/en/elastic-compute-service/latest/createelasticityassurance).

-> **NOTE:** Available since v1.196.0.

-> **NOTE:** Read and Update API calls in this resource use the shared bounded retry policy: throttling errors are retried until the operation timeout, transient infrastructure errors up to `3` times, and generic server errors up to `2` times for reads or `1` time for writes before the service error is returned. Create and Delete retain their existing lifecycle retry behavior.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_elasticity_assurance&exampleId=5d39c3e1-3c4d-7ecc-7023-7dff72405e335a5b4a41&activeTab=example&spm=docs.r.ecs_elasticity_assurance.0.5d39c3e13c&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_instance_types" "default" {
  instance_type_family = "ecs.c6"
  cpu_core_count       = 2
  memory_size          = 4
}

resource "alicloud_ecs_elasticity_assurance" "default" {
  instance_amount                     = 1
  description                         = "before"
  zone_ids                            = [data.alicloud_instance_types.default.instance_types.0.availability_zones.0]
  private_pool_options_name           = var.name
  period                              = 1
  private_pool_options_match_criteria = "Open"
  instance_type                       = [data.alicloud_instance_types.default.instance_types.0.id]
  period_unit                         = "Month"
  assurance_times                     = "Unlimited"
  resource_group_id                   = data.alicloud_resource_manager_resource_groups.default.ids.0
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_elasticity_assurance&spm=docs.r.ecs_elasticity_assurance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `assurance_times` - (Optional, ForceNew, Computed, String) The total number of times that the elasticity assurance can be applied. Set the value to Unlimited. This value indicates that the elasticity assurance can be applied an unlimited number of times within its effective duration. Defaults to `Unlimited`.
* `auto_renew` - (Optional, Bool, Available since v1.261.0) Specifies whether to enable auto-renewal for the elasticity assurance. Valid values:
  - true
  - false

Defaults to `false`.

* `auto_renew_period` - (Optional, Int, Available since v1.261.0) The auto-renewal duration.
  - During creation, the unit is month and valid values are `1`, `2`, `3`, `6`, `12`, `24`, and `36`. The default is `1` when `period_unit` is `Month` and `12` when `period_unit` is `Year`. This parameter is required when `auto_renew` is `true`.
  - When reading an elasticity assurance, interpret this value together with `auto_renew_period_unit`, which can be `Month` or `Year`.
  - When modifying auto-renew attributes, valid values are `1`, `3`, and `5` when `auto_renew_period_unit` is `Year`, and only `1` when `auto_renew_period_unit` is `Month`; the default is `1`.
* `auto_renew_period_unit` - (Optional, Computed, String, Available since v1.261.0) The unit of the auto-renewal duration. Valid values: `Month` and `Year`. If omitted, the value is computed from the auto-renew attribute response. The Modify and Describe auto-renew API contract uses `Month` as the default.

* `description` - (Optional, String) The description of the elasticity assurance. The description must be `2-256` characters in length. It cannot start with `http://` or `https://`. This parameter is empty by default.
* `instance_amount` - (Required, Int) The total number of instances of an instance type for which to reserve capacity. Valid values during creation: `1-1000`. When modifying an elasticity assurance, the valid range starts at the number of used instances and ends at `1000`.

  -> **NOTE:** From version 1.261.0, `instance_amount` can be modified. The ModifyElasticityAssurance API requires capacity changes to be requested separately from other attributes; the provider issues a separate request for this argument when necessary.
* `instance_type` - (Required, ForceNew, List) Instance type. Currently, only one instance type is supported.
* `period` - (Optional, Int) Length of purchase. The unit of duration is determined by the `period_unit` parameter. Defaults to `1`.
  - When the `period_unit` parameter is set to Month, the valid values are 1, 2, 3, 4, 5, 6, 7, 8, and 9.
  - When the `period_unit` parameter is set to Year, the valid values are 1, 2, 3, 4, and 5.
  - When creating a time-division assurance with `period_unit` set to `Day`, `period` is required and must be between `1` and `365` days.
  - When importing an existing time-division assurance, the provider derives `period` and `period_unit` from the remote start and end times and sets `period_derived` to `true`. Omitting `period` or `period_unit` from the post-import configuration retains the derived remote values; keep `recurrence_rules` in the configuration because the schedule of a time-division assurance cannot be omitted. If the remote interval cannot be represented as a valid purchase period (for example after a renewal extends it beyond `365` days), the provider keeps `period` unset instead of failing the import or refresh; the post-import plan still succeeds with `period` and `period_unit` omitted, and a configured `period` can be added.
  - A derived `period` is only a best-effort reconstruction of the current remote interval and can differ from the purchased period after a renewal. Configuring `period` records the purchased value in state once, replacing a derived value without recreating the assurance; it does not change the purchased duration on the service. Configuring `period` explicitly, even when it equals the derived value, clears `period_derived` and marks the period as configured. To change the purchased duration, recreate the assurance.
  - **NOTE:** The purchased period of an existing time-division assurance cannot be changed in place. A derived `period` (`period_derived` is `true`) can be replaced once by a configured value without recreating the assurance, including when the configured value is unknown during planning; the resolved value is adopted in state without changing the purchased duration on the service. Once a configured `period` is in state (`period_derived` is `false`), changing `period` plans a replacement that recreates the assurance with the new purchase duration. Changing `period_unit` for an existing time-division assurance also plans a replacement. Replacement decisions for an already configured period require `period` and `period_unit` to be known during planning. If either value is unknown and resolves to an in-place change, apply fails without changing the service; run plan again with known values to produce the replacement. When a replacement is planned for a time-division assurance, omitted `period` and `period_unit` values keep the current state values (including a derived `period`) for the replacement; keep `recurrence_rules` in the configuration and set `period` explicitly to purchase a different duration.
* `period_unit` - (Optional, String) Duration unit. Valid values: `Month`, `Year`, `Day`. Defaults to `Year` for a new assurance without a derived value. **NOTE:** The duration unit of an existing time-division assurance cannot be changed in place; recreate the assurance with the desired unit. Time-division elasticity assurances are prepaid and do not support refunds: destroying one releases it through the refund API without returning a refund, and if the service rejects the release the assurance remains in state and destroy fails.
* `private_pool_options_match_criteria` - (Optional, ForceNew, Computed, String) The matching mode of flexible guarantee service. Possible values:-Open: flexible guarantee service for Open mode.-Target: specifies the flexible guarantee service of the mode.
* `private_pool_options_name` - (Optional, Computed, String) The name of the flexible protection service.
* `recurrence_rules` - (Optional, Set, Available since v2.8.0) The list of recurrence rules for the time-division elasticity assurance. A maximum of `20` rules can be specified. When `period_unit` is set to `Day`, this parameter must be specified to create a time-division elasticity assurance. Start and end hours are interpreted in UTC. Each rule must span at least `4` hours, and the cumulative assured time across the rules must be at least `10%` of the total purchase period. The rules are stored as a set, so the order in which they are declared does not matter. **NOTE:** The rules can be updated in place and the modified schedule takes effect the next day. If the service rejects a schedule change that alters the total assured duration, replace the assurance instead. See [`recurrence_rules`](#recurrence_rules) below.
* `resource_group_id` - (Optional, ForceNew, Computed, String) The ID of the resource group.
* `start_time` - (Optional, ForceNew, Computed, String) The time when the elasticity assurance takes effect. The default value is the time when the CreateElasticityAssurance operation is called. Specify the time in the ISO 8601 `yyyy-MM-ddTHH:mm:ssZ` format. The time must be in UTC, within 180 calendar days of the current date, and specified to hour precision.
* `tags` - (Optional, Map) The tag key-value pair information bound by the elastic guarantee service.
* `zone_ids` - (Required, ForceNew, List) The zone ID of the region to which the elastic Protection Service belongs. Currently, only the creation of flexible protection services in one available area is supported.

---

### `recurrence_rules`

The `recurrence_rules` supports the following:

* `start_hour` - (Optional, Int, Available since v2.8.0) The time when the time-division elasticity assurance takes effect. The value must be on the hour. Valid values: `0-24`. **NOTE:** You must specify both `start_hour` and `end_hour`, and the difference between them must be at least `4` hours.
* `end_hour` - (Optional, Int, Available since v2.8.0) The time when the time-division elasticity assurance ends. The value must be on the hour. Valid values: `0-24`. **NOTE:** You must specify both `start_hour` and `end_hour`, and the difference between them must be at least `4` hours.
* `recurrence_type` - (Optional, String, Available since v2.8.0) The policy type of the recurrence rule. Valid values: `Daily`, `Weekly`, `Monthly`. **NOTE:** You must specify both `recurrence_type` and `recurrence_value`.
* `recurrence_value` - (Optional, String, Available since v2.8.0) The value on which the recurrence rule is executed.
  - When `recurrence_type` is set to `Daily`, only one value can be specified. Valid values: `1-31`. The value indicates the interval in days at which the rule is executed.
  - When `recurrence_type` is set to `Weekly`, multiple values can be specified and must be separated by commas (`,`). Valid values: `0`, `1`, `2`, `3`, `4`, `5`, `6`, which indicate Sunday, Monday, Tuesday, Wednesday, Thursday, Friday, and Saturday in sequence. For example, `1,2` indicates that the rule is executed on Monday and Tuesday.
  - When `recurrence_type` is set to `Monthly`, the format is `A-B`. Valid values of A and B: `1-31`, and B must be greater than or equal to A. For example, `1-5` indicates that the rule is executed from the 1st to the 5th day of each month. **NOTE:** You must specify both `recurrence_type` and `recurrence_value`.

## Attributes Reference

The following attributes are exported:

* `id` - The `key` of the resource supplied above.
* `elasticity_assurance_id` - (String) The unique ID of the elasticity assurance.
* `end_time` - (String) Flexible guarantee service failure time.
* `instance_charge_type` - (String) The billing method of the instance. Possible value: PostPaid. Currently, only pay-as-you-go is supported.
* `period_derived` - (Bool, Available since v2.8.0) Whether `period` was derived from the remote start and end times during import or refresh instead of being configured. A derived value can be replaced once by a configured `period` in state without recreating the assurance; the replacement does not change the purchased duration on the service. Explicitly configuring `period` (even to the derived value) clears this flag and marks the period as configured.
* `region_id` - (String, Available since v1.261.0) The region ID of the elasticity assurance.
* `start_time_type` - (String) Flexible guarantee effective way. Possible values:-Now: Effective immediately.-Later: the specified time takes effect.
* `status` - (String) The status of flexible guarantee services. Possible values:-Preparing: in preparation.-Prepared: to take effect.-Active: in effect.-Released: Released.
* `used_assurance_times` - (Int) This parameter is not yet available.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Elasticity Assurance.
* `delete` - (Defaults to 5 mins) Used when delete the Elasticity Assurance.
* `update` - (Defaults to 5 mins) Used when update the Elasticity Assurance.

## Import

ECS Elasticity Assurance can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_elasticity_assurance.example <id>
```
