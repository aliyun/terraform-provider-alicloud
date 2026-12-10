---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_system_policys"
sidebar_current: "docs-alicloud-datasource-ram-system-policys"
description: |-
  Provides a list of Ram System Policy owned by an Alibaba Cloud account.
---

# alicloud_ram_system_policys

This data source provides Ram System Policy available to the user.[What is System Policy](https://next.api.alibabacloud.com/document/Ram/2015-05-01/GetPolicy)

-> **NOTE:** Available since v1.245.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_ram_system_policys" "default" {
  name_regex = "^AdministratorAccess$"
}

output "alicloud_ram_system_policy_example_id" {
  value = data.alicloud_ram_system_policys.default.policys.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of System Policy IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of System Policy IDs.
* `names` - (List) A list of name of System Policys.
* `policys` - A list of System Policy Entries.

---

### `policys`

The policys supports the following attributes:

* `attachment_count` - (Int) Number of references.
* `create_time` - (String) Creation time.
* `description` - (String) The permission policy description.
* `policy_name` - (String) The permission policy name.
* `policy_type` - (String) Permission policy type.
* `update_date` - (String) Modification time.
* `id` - (String) The ID of the resource supplied above.
