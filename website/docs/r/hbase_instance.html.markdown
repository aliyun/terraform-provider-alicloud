---
subcategory: "HBase"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbase_instance"
sidebar_current: "docs-alicloud-resource-hbase-instance"
description: |-
  Provides a HBase instance resource.
---

# alicloud_hbase_instance

Provides a HBase instance resource supports replica set instances only. The HBase provides stable, reliable, and automatic scalable database services.
It offers a full range of database solutions, such as disaster recovery, backup, recovery, monitoring, and alarms.
You can see detail product introduction in [ApsaraDB for HBase documentation](https://www.alibabacloud.com/help/en/apsaradb-for-hbase/latest/createcluster)

-> **NOTE:** Available since v1.67.0.

-> **NOTE:**  The following regions don't support create Classic network HBase instance.
[`cn-hangzhou`,`cn-shanghai`,`cn-qingdao`,`cn-beijing`,`cn-shenzhen`,`ap-southeast-1a`,.....]
The official website mark  more regions. or you can call [DescribeRegions](https://www.alibabacloud.com/help/en/apsaradb-for-hbase/latest/describeregions)

-> **NOTE:**  Create HBase instance or change instance type and storage would cost 15 minutes. Please make full preparation

## Example Usage

### Create a hbase instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_hbase_instance&exampleId=3771916a-d79a-64d1-0710-57192fe23dd053cd92f2&activeTab=example&spm=docs.r.hbase_instance.0.3771916ad7&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example"
}
provider "alicloud" {
  region = "cn-hangzhou"
}
data "alicloud_hbase_zones" "default" {}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_hbase_zones.default.zones[1].id
}

resource "alicloud_hbase_instance" "default" {
  name                   = var.name
  zone_id                = data.alicloud_hbase_zones.default.zones[1].id
  vswitch_id             = data.alicloud_vswitches.default.ids.0
  vpc_id                 = data.alicloud_vpcs.default.ids.0
  engine                 = "hbaseue"
  engine_version         = "2.0"
  master_instance_type   = "hbase.sn2.2xlarge"
  core_instance_type     = "hbase.sn2.2xlarge"
  core_instance_quantity = 2
  core_disk_type         = "cloud_efficiency"
  core_disk_size         = 400
  pay_type               = "PostPaid"
  cold_storage_size      = 0
  deletion_protection    = "false"
}
```

this is a example for class netType instance. you can find more detail with the examples/hbase dir.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_hbase_instance&spm=docs.r.hbase_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) HBase instance name. Length must be 2-128 characters long. Only Chinese characters, English letters, numbers, period (.), underline (_), or dash (-) are permitted.
* `zone_id` - (Optional, ForceNew, Computed, String) The Zone to launch the HBase instance. If `vswitch_id` is not empty, this `zone_id` can be "" or consistent.
* `engine` - (Optional, ForceNew, String) Valid values are "hbase/hbaseue/bds". The following types are supported after v1.73.0: `hbaseue` and `bds`. Single hbase instance need to set engine=hbase, `core_instance_quantity`=1. Default Value: `hbase`.
* `engine_version` - (Required, ForceNew, String) HBase major version. hbase:1.1/2.0, hbaseue:2.0, bds:1.0, unsupport other engine temporarily. Value options can refer to the latest docs [CreateInstance](https://www.alibabacloud.com/help/en/data-lake-analytics/latest/createinstance).
* `master_instance_type` - (Required, String) Instance specification. See [Instance specifications](https://help.aliyun.com/document_detail/53532.html), or you can call describeInstanceType api.
* `core_instance_type` - (Required, String) Instance specification. See [Instance specifications](https://help.aliyun.com/document_detail/53532.html), or you can call describeInstanceType api.
* `core_instance_quantity`- (Optional, Int) Default=2, minimum 1, no fixed maximum: the upper limit is determined by the server side and can be raised by submitting a ticket. If `core_instance_quantity` > 1, this is cluster's instance. If `core_instance_quantity` = 1, this is a single instance.
* `core_disk_type`- (Optional, ForceNew, String) Valid values are `cloud_efficiency`, `cloud_essd_pl0`, `cloud_essd_pl1`, `cloud_ssd`, `local_hdd_pro`, `local_ssd_pro`. The size of a `local_disk` is fixed. When engine=bds, no need to set disk type(or empty string).
* `core_disk_size` - (Optional, Int) User-defined HBase instance one core node's storage. Valid when engine=hbase/hbaseue. Bds engine no need `core_disk_size`, space.Unit: GB. Default Value: `400`. Value range:
  - Custom storage space, value range: [20, 64000].
  - Cluster [400, 64000], step:40-GB increments.
  - Single [20-500GB], step:1-GB increments.
* `pay_type` - (Optional, String) Valid values are `PrePaid`, `PostPaid`, System default to `PostPaid`. You can also convert PostPaid to PrePaid. And support convert PrePaid to PostPaid from 1.115.0+.
* `duration` - (Optional, Computed, Int) 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36, valid when `pay_type` = PrePaid,  unit: month. 12, 24, 36 mean 1, 2, 3 years.
* `auto_renew` - (Optional, ForceNew, Computed, Bool) Valid values are `true`, `false`, system default to `false`, valid when `pay_type` = PrePaid.
* `vswitch_id` - (Optional, ForceNew, String) If `vswitch_id` is not empty, that mean `net_type` = vpc and has a same region. If `vswitch_id` is empty, `net_type`=classic. Intl site not support classic network.
* `cold_storage_size` - (Optional, Int) 0 or [800, 100000000], step:10-GB increments. 0 means `is_cold_storage` = false. [800, 100000000] means `is_cold_storage` = true. Default Value: `0`.
* `maintain_start_time` - (Optional, Computed, String, Available in 1.73.0) The start time of the operation and maintenance time period of the instance, in the format of HH:mmZ (UTC time), for example 02:00Z.
* `maintain_end_time` - (Optional, Computed, String, Available in 1.73.0) The end time of the operation and maintenance time period of the instance, in the format of HH:mmZ (UTC time), for example 04:00Z.
* `deletion_protection` - (Optional, Bool, Available in 1.73.0) The switch of delete protection. True: delete protect, False: no delete protect. You must set false when you want to delete cluster. Default Value: `true`.
* `immediate_delete_flag` - (Optional, Bool, Available in 1.109.0) The switch of delete immediate. True: delete immediate, False: delete delay. You will not found the cluster no matter set true or false. Default Value: `false`.
* `tags` - (Optional, Map, Available in 1.73.0) A mapping of tags to assign to the resource.
* `account` - (Optional, String, Available in 1.105.0+) The account of the cluster web ui. Size [0-128].
* `password` - (Optional, Sensitive, String, Available in 1.105.0+) The password of the cluster web ui account. Size [0-128].
* `ip_white` - (Optional, Computed, String, Available in 1.105.0+) The white ip list of the cluster.
* `security_groups` - (Optional, Computed, Set, Available in 1.105.0+) The security group resource of the cluster.
* `vpc_id` - (Optional, ForceNew, Computed, String, Available in v1.185.0+) The id of the VPC. If not specified, the VPC ID of the vswitch is used.
* `ip_whitelist` - (Optional, Set, Available since v2.5.0) The ip whitelist. See [`ip_whitelist`](#ip_whitelist) below.

  -> **NOTE:** Now only instance name can be change. The others(instance_type, disk_size, core_instance_quantity and so on) will be supported in the furture.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the HBase.
* `master_instance_quantity` - (Int) Count nodes of the master node.
* `ui_proxy_conn_addrs` - (Available in 1.105.0+) The Web UI proxy addresses of the cluster. See [`ui_proxy_conn_addrs`](#ui_proxy_conn_addrs) below.
* `zk_conn_addrs` - (Available in 1.105.0+) The zookeeper addresses of the cluster. See [`zk_conn_addrs`](#zk_conn_addrs) below.
* `slb_conn_addrs` - (Available in 1.105.0+) The slb service addresses of the cluster. See [`slb_conn_addrs`](#slb_conn_addrs) below.

---

### `ui_proxy_conn_addrs`

The ui_proxy_conn_addrs supports the following:

* `conn_addr_port` - (Computed, String) The number of the port over which Phoenix connects to the instance.
* `conn_addr` - (Computed, String) The Phoenix address.
* `net_type` - (Computed, String) The type of the network. Valid values:
  - `2`: The instance is connected over an internal network.
  - `0`: The instance is connected over the Internet.

---

### `zk_conn_addrs`

The zk_conn_addrs supports the following:

* `conn_addr_port` - (Computed, String) The number of the port over which Phoenix connects to the instance.
* `conn_addr` - (Computed, String) The Phoenix address.
* `net_type` - (Computed, String) The type of the network. Valid values:
  - `2`: The instance is connected over an internal network.
  - `0`: The instance is connected over the Internet.

---

### `slb_conn_addrs`

The slb_conn_addrs supports the following:

* `conn_addr_port` - (Computed, String) The number of the port over which Phoenix connects to the instance.
* `conn_addr` - (Computed, String) The Phoenix address.
* `net_type` - (Computed, String) The type of the network. Valid values:
  - `2`: The instance is connected over an internal network.
  - `0`: The instance is connected over the Internet.

---

### `ip_whitelist`

The `ip_whitelist` block supports the following:

* `group_name` - (Optional, String) The name of the whitelist group for the target instance. It must be configured for every block.
* `ip_version` - (Optional, String) The IP version of the group Valid values:
  - `4`: IPv4.
  - `6`: IPv6.
* `ip_list` - (Optional, Set) The IP addresses or CIDR blocks in this group. At least one value must be configured for every block. The order of values does not affect the plan.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 60 mins) Used when creating the HBase instance (until it reaches the initial `ACTIVATION` status).
* `update` - (Defaults to 120 mins) Used when updating the HBase instance (until it reaches the initial `ACTIVATION` status).
* `delete` - (Defaults to 30 mins) Used when terminating the HBase instance.

## Import

HBase can be imported using the id, e.g.

```shell
$ terraform import alicloud_hbase_instance.example hb-wz96815u13k659fvd
```
