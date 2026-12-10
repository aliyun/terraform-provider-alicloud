---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_deployment_sets"
sidebar_current: "docs-alicloud-datasource-ecs-deployment-sets"
description: |-
  Provides a list of Ecs Deployment Sets to the user.
---

# alicloud_ecs_deployment_sets

This data source provides the Ecs Deployment Sets of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.140.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_deployment_sets" "ids" {
  ids = ["example_id"]
}
output "ecs_deployment_set_id_1" {
  value = data.alicloud_ecs_deployment_sets.ids.sets.0.id
}

data "alicloud_ecs_deployment_sets" "nameRegex" {
  name_regex = "^my-DeploymentSet"
}
output "ecs_deployment_set_id_2" {
  value = data.alicloud_ecs_deployment_sets.nameRegex.sets.0.id
}

```

## Argument Reference

The following arguments are supported:

* `deployment_set_name` - (Optional, String) The name of the deployment set.
* `ids` - (Optional, Computed, List)  A list of Deployment Set IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Deployment Set name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `strategy` - (Optional, String) The deployment strategy. Valid values: `Availability`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Deployment Set names.
* `sets` - A list of Ecs Deployment Sets.

---

### `sets`

The sets supports the following attributes:

* `create_time` - (String) The time when the deployment set was created.
* `deployment_set_id` - (String) The ID of the Deployment Set.
* `deployment_set_name` - (String) The name of the deployment set.
* `description` - (String) The description of the deployment set.
* `domain` - (String) The deployment domain.
* `granularity` - (String) The deployment granularity.
* `id` - (String) The ID of the Deployment Set.
* `instance_amount` - (Int) The number of instances in the deployment set.
* `instance_ids` - (List) The IDs of the instances in the deployment set.
* `strategy` - (String) The deployment strategy.
