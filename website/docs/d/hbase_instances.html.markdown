---
subcategory: "HBase"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbase_instances"
sidebar_current: "docs-alicloud-datasource-hbase-instances"
description: |-
    Provides a collection of HBase instances according to the specified filters.
---

# alicloud_hbase_instances

The `alicloud_hbase_instances` data source provides a collection of HBase instances available in Alicloud account.
Filters support regular expression for the instance name, ids or availability_zone.

-> **NOTE:** Available since v1.67.0.

## Example Usage

```terraform
data "alicloud_hbase_instances" "hbase" {
  name_regex        = "tf_testAccHBase"
  availability_zone = "cn-shenzhen-b"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to apply to the instance name.
* `ids` - (Optional, Computed, List) The ids list of HBase instances
* `availability_zone` - (Optional, String) Instance availability zone.
* `tags` - (Optional, Map, Available in 1.73.0) A mapping of tags to assign to the resource.
* `output_file` - (Optional, String) The name of file that can save the collection of instances after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) The ids list of HBase instances
* `names` - (List) The names list of HBase instances
* `instances` - A list of HBase instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The ID of the HBase instance.
* `name` - (String) The name of the HBase instance.
* `region_id` - (String) Region ID the instance belongs to.
* `zone_id` - (String) Zone ID the instance belongs to.
* `engine` - (String) The engine of the instance.
* `engine_version` - (String) The `engine_version` of the instance.
* `network_type` - (String) Classic network or VPC.
* `master_instance_type` - (String) Like hbase.sn2.2xlarge, hbase.sn2.4xlarge, hbase.sn2.8xlarge and so on.
* `master_node_count` - (Int) The node count of master
* `core_instance_type` - (String) Like hbase.sn2.2xlarge, hbase.sn2.4xlarge, hbase.sn2.8xlarge and so on.
* `core_node_count` - (Int) Same with "`core_instance_quantity`"
* `core_disk_type` - (String) `cloud_ssd` or `cloud_efficiency`
* `core_disk_size` - (Int) Core node disk size, unit:GB.
* `vpc_id` - (String) VPC ID the instance belongs to.
* `vswitch_id` - (String) VSwitch ID the instance belongs to.
* `pay_type` - (String) Billing method. Value options are `PostPaid` for  Pay-As-You-Go and `PrePaid` for yearly or monthly subscription.
* `status` - (String) Status of the instance.
* `backup_status` - (String) The Backup Status of the instance.
* `created_time` - (String) The created time of the instance.
* `expire_time` - (String) The expire time of the instance.
* `deletion_protection` - (Bool) The switch of delete protection.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
