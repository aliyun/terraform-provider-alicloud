---
subcategory: "Cassandra"
layout: "alicloud"
page_title: "Alicloud: alicloud_cassandra_data_centers"
sidebar_current: "docs-alicloud-datasource-cassandra-data-centers"
description: |-
    Provides a collection of Cassandra Data Centers according to the specified filters.
---

# alicloud_cassandra_data_centers

The `alicloud_cassandra_data_centers` data source provides a collection of Cassandra Data Centers available in Alicloud account.
Filters support regular expression for the cluster name or ids.

-> **NOTE:** Available since v1.88.0.

-> **DEPRECATED:**  This data source has been [deprecated](https://www.alibabacloud.com/help/en/apsaradb-for-cassandra/latest/cassandra-delisting-notice) from version `1.220.0`.

## Example Usage

```terraform
data "alicloud_cassandra_data_centers" "cassandra" {
  name_regex = "tf_testAccCassandra_dc"
  cluster_id = "cds-xxxxx"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to apply to the cluster name.
* `ids` - (Optional, Computed, List) The list of Cassandra data center ids.
* `cluster_id` - (Required, String) The cluster id of dataCenters belongs to.
* `output_file` - (Optional, String) The name of file that can save the collection of data centers after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) The list of Cassandra data center ids.
* `names` - (List) The name list of Cassandra data centers.
* `centers` - A list of Cassandra data centers.

---

### `centers`

The centers supports the following attributes:

* `cluster_id` - (String) The ID of the Cassandra cluster.
* `commodity_instance` - (String) The commodity ID of the Cassandra dataCenter.
* `data_center_id` - (String) The id of the Cassandra dataCenter.
* `data_center_name` - (String) The name of the Cassandra dataCenter.
* `disk_size` - (Int) One node disk size, unit:GB.
* `disk_type` - (String) `cloud_ssd` or `cloud_efficiency`.
* `instance_type` - (String) The instance type of the Cassandra dataCenter, eg: cassandra.c.large.
* `lock_mode` - (String) The lock mode of the dataCenter.
* `node_count` - (Int) The node count of dataCenter.
* `status` - (String) Status of the dataCenter.
* `created_time` - (String) The created time of the dataCenter.
* `expire_time` - (String) The expire time of the dataCenter.
* `zone_id` - (String) Zone ID the dataCenter belongs to.
* `vpc_id` - (String) VPC ID the dataCenter belongs to.
* `vswitch_id` - (String) VSwitch ID the dataCenter belongs to.
* `pay_type` - (String) Billing method. Value options are `Subscription` for Pay-As-You-Go and `PayAsYouGo` for yearly or monthly subscription.
