---
subcategory: "Time Series Database (TSDB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_tsdb_instances"
sidebar_current: "docs-alicloud-datasource-tsdb-instances"
description: |-
  Provides a list of Time Series Database (TSDB) Instances to the user.
---

# alicloud_tsdb_instances

This data source provides the Time Series Database (TSDB) Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.112.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_tsdb_instances" "example" {
  ids = ["example_value"]
}

output "first_tsdb_instance_id" {
  value = data.alicloud_tsdb_instances.example.instances.0.id
}
```

## Argument Reference

The following arguments are supported:

* `app_key` - (Optional, String) The app key.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `engine_type` - (Optional, String) The engine type of instance. Enumerative: `tsdb_tsdb` refers to TSDB, `tsdb_influxdb` refers to TSDB for InfluxDB️. Valid values: `tsdb_influxdb`, `tsdb_tsdb`.
* `ids` - (Optional, Computed, List)  A list of Instance IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `query_str` - (Optional, String) The query str.
* `status` - (Optional, String) Instance status, enumerative: `ACTIVATION`, `DELETED`, `CREATING`, `CLASS_CHANGING`, `LOCKED`. Valid values: `ACTIVATION`, `CLASS_CHANGING`, `CREATING`, `DELETED`, `LOCKED`.
* `status_list` - (Optional, String) The status list.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `instances` - A list of TSDB Instances.

---

### `instances`

The instances supports the following attributes:

* `auto_renew` - (String) Auto renew.
* `cpu_number` - (String) The cpu core number of instance.
* `disk_category` - (String) The disk type of instance. `cloud_ssd` refers to SSD disk, `cloud_efficiency` refers to efficiency disk,`cloud_essd` refers to ESSD PL1 disk.
* `engine_type` - (String) The engine type of instance. Enumerative: `tsdb_tsdb` refers to TSDB, `tsdb_influxdb` refers to TSDB for InfluxDB️.
* `expired_time` - (Int) Instance expiration time.
* `id` - (String) The ID of the Instance.
* `instance_alias` - (String) The alias of the instance.
* `instance_class` - (String) The specification of the instance.
* `instance_id` - (String) The ID of the instance.
* `instance_storage` - (String) The storage capacity of the instance. Unit: GB. For example, the value 50 indicates 50 GB.
* `memory_size` - (String) The memory size of instance.
* `network_type` - (String) Instance network type.
* `payment_type` - (String) The billing method. Valid values: `PayAsYouGo` and `Subscription`. The `PayAsYouGo` value indicates the pay-as-you-go method, and the `Subscription` value indicates the subscription method.
* `status` - (String) Instance status, enumerative: ACTIVATION,DELETED, CREATING,CLASS_CHANGING,LOCKED.
* `vpc_connection_address` - (String) The vpc connection address of instance.
* `vpc_id` - (String) The ID of the virtual private cloud (VPC) that is connected to the instance.
* `vswitch_id` - (String) The vswitch id.
* `zone_id` - (String) The zone ID of the instance.
