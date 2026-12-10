---
subcategory: "Table Store (OTS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ots_instances"
sidebar_current: "docs-alicloud-datasource-ots-instances"
description: |-
    Provides a list of ots instances to the user.
---

# alicloud_ots_instances

This data source provides the ots instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.40.0.

## Example Usage

```terraform
data "alicloud_ots_instances" "instances_ds" {
  output_file = "instances.txt"
}

output "first_instance_id" {
  value = "${data.alicloud_ots_instances.instances_ds.instances.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of instance IDs.
* `name_regex` - (Optional, String) A regex string to filter results by instance name.
* `tags` - (Optional, Map) A map of tags assigned to the instance. It must be in the format:

  ```terraform
  data "alicloud_ots_instances" "instances_ds" {
    tags = {
      tagKey1 = "tagValue1",
      tagKey2 = "tagValue2"
    }
  }
  ```

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of instance IDs.
* `names` - (List) A list of instance names.
* `instances` - A list of instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) ID of the instance.
* `name` - (String) Instance name.
* `status` - (String) Instance status. Possible values: `Running`, `Disabled`, `Deleting`.
* `cluster_type` - (String) The cluster type of the instance. Possible values: `SSD`, `HYBRID`.
* `create_time` - (String) The create time of the instance.
* `user_id` - (String) The user id of the instance.
* `resource_group_id` - (String, Available since v1.221.0) The resource group the instance belongs to.
* `network_type_acl` - (Set, Available since v1.221.0) The set of network types that are allowed access. Possible values: `CLASSIC`, `VPC`, `INTERNET`.
* `network_source_acl` - (Set, Available since v1.221.0) The set of request sources that are allowed access. Possible values: `TRUST_PROXY`.
* `policy` - (String, Available since v1.221.0) instance policy, json string.
* `policy_version` - (Int, Available since v1.221.0) instance policy version.
* `description` - (String) The description of the instance.
* `table_quota` - (Int, Available since v1.221.0) The instance quota which indicating the maximum number of tables.
* `tags` - (Map) The tags of the instance.
