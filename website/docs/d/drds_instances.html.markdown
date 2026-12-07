---
subcategory: "Distributed Relational Database Service (DRDS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_drds_instances"
sidebar_current: "docs-alicloud-drds-instances"
description: |-
  Provides a collection of DRDS instances according to the specified filters.
---

# alicloud_drds_instances

 The `alicloud_drds_instances` data source provides a collection of DRDS instances available in Alibaba Cloud account.
Filters support regular expression for the instance name, searches by tags, and other filters which are listed below.

-> **NOTE:** Available since v1.35.0+.

## Example Usage

```terraform
data "alicloud_drds_instances" "drds_instances_ds" {
  name_regex = "drds-\\d+"
  ids        = ["drdsabc123456"]
}
output "first_db_instance_id" {
  value = "${data.alicloud_drds_instances.drds_instances_ds.instances.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, Deprecated, String) A regex string to filter results by instance description. It is deprecated since v1.91.0 and will be removed in a future release, please use `description_regex` instead.
* `description_regex` - (Optional, String, Available in 1.91.0+) A regex string to filter results by instance description.
* `ids` - (Optional, Computed, List) A list of DRDS instance IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of DRDS instance IDs.
* `descriptions` - (List) A list of DRDS descriptions.
* `instances` - A list of DRDS instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The ID of the DRDS instance.
* `description` - (String) The DRDS instance description.
* `status` - (String) Status of the instance.
* `type` - (String) The DRDS Instance type.
* `create_time` - (Int) Creation time of the instance.
* `network_type` - (String) `Classic` for public classic network or `VPC` for private network.
* `zone_id` - (String) Zone ID the instance belongs to.
* `version` - (Int) The DRDS Instance version.
* `connection_string` - (String, Available in 1.196.0+) The connection string of the DRDS instance.
* `port` - (String, Available in 1.196.0+) The connection port of the DRDS instance.
