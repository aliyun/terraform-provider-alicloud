---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_policy_class"
description: |-
  Provides a list of APIG Policy Classes owned by an Alibaba Cloud account.
---

# alicloud_apig_policy_class

This data source provides the APIG Policy Classes of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_apig_policy_class" "flow_control" {
  type = "FlowControl"
}

output "apig_policy_class_ids" {
  value = data.alicloud_apig_policy_class.flow_control.ids
}

data "alicloud_apig_policy_class" "gateway" {
  attach_resource_type = "Gateway"
  direction            = "InBound"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Policy Class IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Policy Class name.
* `type` - (Optional, String) The type of the policy class used to filter results. Example: `FlowControl`. The public API does not define a complete enum.
* `direction` - (Optional, String) The traffic direction of the policy class used to filter results. Valid values: `InBound`, `OutBound`, `Both`.
* `attach_resource_type` - (Optional, String) The type of the resource that the policy class can be attached to. Valid values documented by the API: `HttpApi`, `Operation`, `GatewayRoute`, `GatewayService`, `GatewayServicePort`, `Domain`, `Gateway`.
* `page_size` - (Optional, Int) The number of entries per page. Defaults to `50`. Valid values: `1` to `100`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, which is derived from the query condition.
* `names` - (List) A list of Policy Class names.
* `classes` - (List) A list of Policy Classes. See [`classes`](#classes) below.

---

### `classes`

The `classes` supports the following attributes:

* `id` - (String) The ID of the Policy Class. It is the same as `policy_class_id`.
* `policy_class_id` - (String) The ID of the policy class.
* `policy_class_name` - (String) The name of the policy class.
* `region_id` - (String) The region ID configured in the current provider.
* `alias` - (String) The alias of the policy class.
* `version` - (String) The version of the policy class.
* `description` - (String) The description of the policy class.
* `type` - (String) The type of the policy class.
* `direction` - (String) The traffic direction of the policy class. Valid values: `InBound`, `OutBound`, `Both`.
* `attachable_resource_types` - (List) The types of the resources that the policy class can be attached to.
* `execute_stage` - (String) The stage at which the policy is executed. The public API provides `POST` as an example and does not define a complete enum.
* `execute_priority` - (String) The priority of the policy execution.
* `enable_log` - (Bool) Indicates whether logging is enabled for the policy.
* `config_example` - (String) The configuration example of the policy.
* `deprecated` - (Bool) Indicates whether the policy class is deprecated.
