---
subcategory: "HBase"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbase_instance_types"
sidebar_current: "docs-alicloud-datasource-hbase-instance-types"
description: |-
    Provides a list of availability instance_types for HBase that can be used by an Alibaba Cloud account.
---

# alicloud_hbase_instance_types

This data source provides availability instance_types for HBase that can be accessed by an Alibaba Cloud account within the region configured in the provider.

-> **NOTE:** Available since v1.106.0.

## Example Usage

```terraform
data "alicloud_hbase_instance_types" "default" {
  charge_type   = "Postpaid"
  region_id     = "cn-shanghai"
  zone_id       = "cn-shanghai-g"
  engine        = "hbaseue"
  version       = "2.0"
  instance_type = "hbase.sn2.large"
  disk_type     = "cloud_ssd"
}

resource "alicloud_hbase_instance" "hbase" {
  core_instance_type = data.alicloud_hbase_instance_types.default.types[0].id

  # Other properties...
}
```

## Argument Reference

The following arguments are supported:

* `instance_type` - (Optional, String) The hbase instance type of create hbase cluster instance.
* `charge_type` - (Optional, String, Available in 1.115.0+) The charge type of create hbase cluster instance, `PrePaid` or `PostPaid`. Default Value: `PostPaid`.
* `region_id` - (Optional, String, Available in 1.115.0+) The dest region id, default client region.
* `zone_id` - (Optional, String, Available in 1.115.0+) The zone id, belong to regionId.
* `engine` - (Optional, String, Available in 1.115.0+) The engine name, `singlehbase`, `hbase`, `hbaseue`, `bds`. Valid values: `singlehbase`, `hbase`, `hbaseue`, `bds`.
* `version` - (Optional, String, Available in 1.115.0+) The engine version, singlehbase/hbase=1.1/2.0, bds=1.0.
* `disk_type` - (Optional, String, Available in 1.115.0+) The disk type, `cloud_ssd`, `cloud_essd_pl1`, `cloud_efficiency`, `local_hdd_pro`, `local_ssd_pro`. Valid values: `cloud_ssd`, `cloud_essd_pl1`, `cloud_efficiency`, `local_hdd_pro`, `local_ssd_pro`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of instance types type IDs.
* `types` - A list of instance types.
* `master_instance_types` - (Available in 1.115.0+) A list of master instance types.
* `core_instance_types` - (Available in 1.115.0+) A list of core instance types.

---

### `types`

The types supports the following attributes:

* `value` - (String) Name of the instance type.
* `cpu_size` - (Int) Cpu size of the instance type.
* `mem_size` - (Int) Mem size of the instance type.

---

### `master_instance_types`

The master_instance_types supports the following attributes:

* `instance_type` - (String) Name of the instance type.
* `cpu_size` - (Int) Cpu size of the instance type.
* `mem_size` - (Int) Mem size of the instance type.

---

### `core_instance_types`

The core_instance_types supports the following attributes:

* `zone` - (String) Name of zone id.
* `engine` - (String) Name of the engine.
* `version` - (String) The version of the engine.
* `category` - (String) Name of the category, single or cluster.
* `storage_type` - (String) Name of the storage type.
* `instance_type` - (String) Name of the instance type.
* `cpu_size` - (Int) Cpu size of the instance type.
* `mem_size` - (Int) Mem size of the instance type.
* `max_core_count` - (Int) Max count of the core instance nodes.
