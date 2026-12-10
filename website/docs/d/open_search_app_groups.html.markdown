---
subcategory: "Open Search"
layout: "alicloud"
page_title: "Alicloud: alicloud_open_search_app_groups"
sidebar_current: "docs-alicloud-datasource-open-search-app-groups"
description: |-
  Provides a list of Open Search App Groups to the user.
---

# alicloud_open_search_app_groups

This data source provides the Open Search App Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.136.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tf_acc"
}
resource "alicloud_open_search_app_group" "default" {
  app_group_name = var.name
  payment_type   = "PayAsYouGo"
  type           = "standard"
  quota {
    doc_size         = 1
    compute_resource = 20
    spec             = "opensearch.share.common"
  }
}
data "alicloud_open_search_app_groups" "default" {
  ids = [alicloud_open_search_app_group.default.id]
}
output "app_groups" {
  value = data.alicloud_open_search_app_groups.default.groups
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of App Group IDs. Its element value is same as App Group Name.
* `name_regex` - (Optional, String) A regex string to filter results by App Group name.
* `instance_id` - (Optional, String) Instance ID.
* `resource_group_id` - (Optional, String) Resource Group Id.
* `type` - (Optional, String) The Type of AppGroup. Valid values: `standard`,`enhanced`.
* `name` - (Optional, String) The name of AppGroup.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of App Group names.
* `groups` - A list of App Groups.

---

### `groups`

The groups supports the following attributes:

* `app_group_id` - (String) The ID of the App Group.
* `id` - (String) The resource ID in terraform of App Group. It is the same as `app_group_name`.
* `app_group_name` - (String) Application Group Name.
* `payment_type` - (String) The billing method of the resource. Valid values: `Subscription` and `PayAsYouGo`.
* `charge_way` - (Int) Billing model. Valid values:`compute_resource` and `qps`.
* `commodity_code` - (String) The commodity code.
* `create_time` - (Int) The time of creation.
* `current_version` - (String) The version of Application Group Name.
* `description` - (String) The description of the resource.
* `domain` - (String) Domain name.
* `expire_on` - (String) Expiration Time.
* `first_rank_algo_deployment_id` - (Int) Coarse deployment ID.
* `has_pending_quota_review_task` - (Int) Whether the quota status is under approval. Valid values: `0` (normal), `1` (Approving).
* `instance_id` - (String) The Instance ID.
* `lock_mode` - (String) Locked state. Valid status: `Unlock`,`LockByExpiration`,`ManualLock`.
* `locked_by_expiration` - (Int) Instance is automatically locked after expiration.
* `pending_second_rank_algo_deployment_id` - (Int) Refine deployment ID in deployment.
* `processing_order_id` - (String) Unfinished order number.
* `produced` - (Int) Whether the production is completed. Valid values: `0` (producing), `1` (completed).
* `project_id` - (String) The Project ID.
* `quota` - Quota information.
* `resource_group_id` - (String) The Resource Group ID.
* `second_rank_algo_deployment_id` - (Int) Refine deployment ID.
* `status` - (String) The status of the resource. Valid values: `producing`,`review_pending`,`config_pending`,`normal`,`frozen`.
* `switched_time` - (Int) The Switched time.
* `type` - (String) Application type. Valid Values: `standard`, `enhanced`.

---

### `groups-quota`

The quota supports the following:

* `doc_size` - (String) Storage Size. Unit: GB.
* `compute_resource` - (String) Computing resources. Unit: LCU.
* `spec` - (String) Specification.
