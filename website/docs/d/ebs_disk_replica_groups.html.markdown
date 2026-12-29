---
subcategory: "Elastic Block Storage (EBS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ebs_disk_replica_groups"
description: |-
  Provides a list of Ebs Disk Replica Groups to the user.
---

# alicloud_ebs_disk_replica_groups

This data source provides the Ebs Disk Replica Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.187.0.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_regions" "default" {
  current = true
}

data "alicloud_ebs_regions" "default" {
  region_id = data.alicloud_regions.default.regions.0.id
}

resource "alicloud_ebs_disk_replica_group" "default" {
  source_region_id        = data.alicloud_regions.default.regions.0.id
  source_zone_id          = data.alicloud_ebs_regions.default.regions[0].zones[0].zone_id
  destination_region_id   = data.alicloud_regions.default.regions.0.id
  destination_zone_id     = data.alicloud_ebs_regions.default.regions[0].zones[1].zone_id
  disk_replica_group_name = "tf-example"
  description             = "tf-example"
  rpo                     = 900
}

data "alicloud_ebs_disk_replica_groups" "ids" {
  ids = [alicloud_ebs_disk_replica_group.default.id]
}

output "ebs_disk_replica_group_id_1" {
  value = data.alicloud_ebs_disk_replica_groups.ids.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Disk Replica Group IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `groups` - A list of Ebs Disk Replica Groups.

---

### `groups`

The groups supports the following attributes:

* `description` - (String) The description of the consistent replication group.
* `destination_region_id` - (String) The ID of the region to which the disaster recovery site belongs.
* `destination_zone_id` - (String) The ID of the zone to which the disaster recovery site belongs.
* `enable_rtc` - (Bool, Available since v2.9.0) Whether to enable replication time control.
* `group_name` - (String) Consistent replication group name.
* `id` - (String) The ID of the Disk Replica Group.
* `last_recover_point` - (String) The most recent recovery point time of the replication pair-consistent group.
* `primary_region` - (String) The initial source region of the replication group.
* `primary_zone` - (String) The initial source available area of the replication group.
* `replica_group_id` - (String) The ID of the consistent replication group.
* `rpo` - (Int) The recovery point objective (RPO) of the replication pair-consistent group.
* `site` - (String) Site information sources for replication pairs and consistent replication groups.
* `source_region_id` - (String) The ID of the region to which the production site belongs.
* `source_zone_id` - (String) The ID of the zone to which the production site belongs.
* `standby_region` - (String) The initial destination region of the replication group.
* `standby_zone` - (String) The initial destination zone of the replication group.
* `status` - (String) The status of the consistent replication group. Possible values:
