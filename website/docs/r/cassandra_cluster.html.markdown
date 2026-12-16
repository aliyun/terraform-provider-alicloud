---
subcategory: "Cassandra"
layout: "alicloud"
page_title: "Alicloud: alicloud_cassandra_cluster"
sidebar_current: "docs-alicloud-resource-cassandra-cluster"
description: |-
  Provides a Cassandra cluster resource.
---

# alicloud_cassandra_cluster

Provides a Cassandra cluster resource supports replica set clusters only. The Cassandra provides stable, reliable, and automatic scalable database services.
It offers a full range of database solutions, such as disaster recovery, backup, recovery, monitoring, and alarms.
You can see detail product introduction in the [Cassandra product documentation](https://www.alibabacloud.com/help/product/49055.htm).

-> **NOTE:** Available since v1.88.0.

-> **NOTE:**  The following regions support create Vpc network Cassandra cluster.
The official website mark more regions. Or you can call [DescribeRegions](https://www.alibabacloud.com/help/en/doc-detail/157540.html).

-> **NOTE:**  Create Cassandra cluster or change cluster type and storage would cost 30 minutes. Please make full preparation.

-> **DEPRECATED:**  This resource has been [deprecated](https://www.alibabacloud.com/help/en/apsaradb-for-cassandra/latest/cassandra-delisting-notice) from version `1.220.0`.

## Example Usage

### Create a cassandra cluster

```terraform
resource "alicloud_cassandra_cluster" "default" {
  cluster_name        = "cassandra-cluster-name-tf"
  data_center_name    = "dc-1"
  auto_renew          = "false"
  instance_type       = "cassandra.c.large"
  major_version       = "3.11"
  node_count          = "2"
  pay_type            = "PayAsYouGo"
  vswitch_id          = "vsw-xxxx"
  disk_size           = "160"
  disk_type           = "cloud_ssd"
  maintain_start_time = "18:00Z"
  maintain_end_time   = "20:00Z"
  ip_white            = "127.0.0.1"
}
```

This is a example for class netType cluster. You can find more detail with the examples/cassandra_cluster dir.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cassandra_cluster&spm=docs.r.cassandra_cluster.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `cluster_name` - (Optional, String) Cassandra cluster name. Length must be 2~128 characters long. Only Chinese characters, English letters, numbers, period `.`, underline `_`, or dash `-` are permitted.
* `data_center_name` - (Optional, String) Cassandra dataCenter-1 name. Length must be 2~128 characters long. Only Chinese characters, English letters, numbers, period `.`, underline `_`, or dash `-` are permitted.
* `zone_id` - (Optional, ForceNew, Computed, String) The Zone to launch the Cassandra cluster. If `vswitch_id` is not empty, this `zone_id` can be "" or consistent.
* `major_version` - (Required, ForceNew, String) Cassandra major version. Now only support version `3.11`.
* `instance_type` - (Required, String) Instance specification. See [Instance specifications](https://help.aliyun.com/document_detail/157445.html). Or you can call describeInstanceType api.
* `node_count` - (Required, Int) The node count of Cassandra dataCenter-1 default to `2`.
* `disk_type` - (Optional, ForceNew, String) The disk type of Cassandra dataCenter-1. Valid values are `cloud_ssd`, `cloud_efficiency`, `local_hdd_pro`, `local_ssd_pro`, `local_disk` size is fixed.
* `disk_size` - (Optional, Int) User-defined Cassandra dataCenter-1 one node's storage space.Unit: GB. Value range:
  - Custom storage space; value range: [160, 2000].
  - 80-GB increments.
* `pay_type` - (Required, ForceNew, String) The pay type of Cassandra dataCenter-1. Valid values are `Subscription`, `PayAsYouGo`,System default to `PayAsYouGo`.
* `auto_renew` - (Optional, ForceNew, Bool) Auto renew of dataCenter-1,`true` or `false`. System default to `false`, valid when `pay_type` = PrePaid.
* `auto_renew_period` - (Optional, ForceNew, Int) Period of dataCenter-1 auto renew, if auto renew is `true`, one of `1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36, 60`, valid when `pay_type` = Subscription. Unit: month.
* `vswitch_id` - (Required, ForceNew, String) The `vswitch_id` of dataCenter-1, can not empty.
* `password` - (Optional, Sensitive, String) The password of the cluster account.
* `period` - (Optional, Int) The purchase period of the cluster, in months. Valid when `pay_type` is `Subscription`. Valid values: `1`, `2`, `3`, `4`, `5`, `6`, `7`, `8`, `9`, `12`, `24`, `36`.
* `period_unit` - (Optional, ForceNew, String) The unit of the purchase period. Valid values are `Month`, `Year`. Valid when `pay_type` = Subscription.
* `enable_public` - (Optional, Bool) Whether to enable public access. System default to `false`.
* `maintain_start_time` - (Optional, String) The start time of the operation and maintenance time period of the cluster, in the format of HH:mmZ (UTC time).
* `maintain_end_time` - (Optional, String) The end time of the operation and maintenance time period of the cluster, in the format of HH:mmZ (UTC time).
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `ip_white` - (Optional, Computed, String) Set the instance's IP whitelist in VPC network.
* `security_groups` - (Optional, Computed, List)  A list of security group ids to associate with.

  -> **NOTE:** Now cluster_name,data_center_name,instance_type,node_count,disk_type,disk_size,maintain_start_time,maintain_end_time,tags,ip_white,security_groups can be change. The others(auto_renew, auto_renew_period and so on) will be supported in the furture.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the Cassandra.
* `status` - (String) The status of the Cassandra cluster.
* `public_points` - (List) The public access points of the Cassandra cluster.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when creating the Cassandra cluster (until it reaches the initial `Running` status).
* `update` - (Defaults to 30 mins) Used when updating the Cassandra cluster (until it reaches the initial `Running` status).
* `delete` - (Defaults to 5 mins) Used when terminating the Cassandra cluster.

## Import

Cassandra cluster can be imported using the id, e.g.

```shell
$ terraform import alicloud_cassandra_cluster.example cds-wz9sr400dd7xxxxx
```
