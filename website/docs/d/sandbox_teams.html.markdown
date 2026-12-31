---
subcategory: "Agent Sandbox"
layout: "alicloud"
page_title: "Alicloud: alicloud_sandbox_teams"
description: |-
  This data source provides the Agent Sandbox Teams available to the current Alibaba Cloud user.
---

# alicloud_sandbox_teams

This data source provides a list of Agent Sandbox teams in the current region, filtered by team name, resource group or plan.

-> **NOTE:** Available since v2.7.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-beijing"
}

data "alicloud_sandbox_teams" "default" {
  plan = "std"
}

output "team_ids" {
  value = data.alicloud_sandbox_teams.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `team_name` - (Optional, String) Filter by exact team name.
* `resource_group_id` - (Optional, String) Filter by resource group ID.
* `plan` - (Optional, String) Filter by plan. Valid values: `eco`, `std`, `pro`, `ent`.
* `page_number` - (Optional, Int) The page number. Defaults to `1`. When unset, the data source auto-paginates all results.
* `page_size` - (Optional, Int) The page size. Valid values: `1` to `100`. Defaults to `100`.
* `output_file` - (Optional, String) Save the result to a file in JSON.

## Attributes Reference

The following attributes are exported:

* `id` - The data source ID, derived from the filter conditions.
* `ids` - A list of team IDs.
* `total` - The total number of teams matching the filters.
* `teams` - A list of Sandbox teams. Each element contains:
  - `team_id` - UUID of the team.
  - `team_name` - Name of the team.
  - `description` - Description of the team.
  - `plan` - Plan of the team.
  - `resource_group_id` - Resource group ID.
  - `status` - Status of the team.
  - `created_time` - Creation time in RFC 3339 format.
  - `user_id` - UUID of the creator.
  - `read_only` - Whether the caller has read-only access.
  - `allow_update_team_name` - Whether the team name can be updated.
