---
subcategory: "AliKafka"
layout: "alicloud"
page_title: "Alicloud: alicloud_alikafka_instances"
sidebar_current: "docs-alicloud-datasource-alikafka-instances"
description: |-
    Provides a list of alikafka instances available to the user.
---

# alicloud_alikafka_instances

This data source provides a list of ALIKAFKA Instances in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.59.0.

## Example Usage

```terraform
variable "instance_name" {
  default = "alikafkaInstanceName"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = "172.16.0.0/24"
  zone_id    = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_alikafka_instance" "default" {
  name          = var.instance_name
  partition_num = "50"
  disk_type     = "1"
  disk_size     = "500"
  deploy_type   = "4"
  io_max        = "20"
  vswitch_id    = alicloud_vswitch.default.id
}

data "alicloud_alikafka_instances" "instances_ds" {
  name_regex  = "alikafkaInstanceName"
  output_file = "instances.txt"
}

output "first_instance_name" {
  value = data.alicloud_alikafka_instances.instances_ds.instances.0.name
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of instance IDs to filter results.
* `name_regex` - (Optional, String) A regex string to filter results by the instance name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.

---

### `instances`

* `tags` - (Optional, Map) A mapping of tags to assign to the instance.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of instance IDs.
* `names` - (List) A list of instance names.
* `instances` - A list of instances. Each element contains the following attributes. See [`instances`](#instances) for the optional argument block.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) ID of the instance.
* `name` - (String) Name of the instance.
* `create_time` - (String) The create time of the instance.
* `service_status` - (Int) The current status of the instance. -1: unknown status, 0: wait deploy, 1: initializing, 2: preparing, 3 starting, 5: in service, 7: wait upgrade, 8: upgrading, 10: released, 15: freeze, 101: deploy error, 102: upgrade error.
* `deploy_type` - (Int) The deploy type of the instance. 0: sharing instance, 1: vpc instance, 2: vpc instance(support ip mapping), 3: eip instance, 4: eip/vpc instance, 5: vpc instance.
* `vpc_id` - (String) The ID of attaching VPC to instance.
* `vswitch_id` - (String) The ID of attaching vswitch to instance.
* `io_max` - (Int) The peak value of io of the instance.
* `eip_max` - (Int) The peak bandwidth of the instance.
* `disk_type` - (Int) The disk type of the instance. 0: efficient cloud disk , 1: SSD.
* `disk_size` - (Int) The disk size of the instance.
* `partition_num` - (Int, Available in 1.194.0+) The number of partitions.
* `topic_quota` - (Int) The max num of topic can be create of the instance.
* `zone_id` - (String) The ID of attaching zone to instance.
* `end_point` - (String) The endPoint to access the instance.
* `paid_type` - (String) The paid type of the instance.
* `spec_type` - (String) The spec type of the instance.
* `security_group` - (String) The security group of the instance.
* `service_version` - (String) The kafka openSource version of the instance.
* `config` - (String) The config the instance.
* `expired_time` - (Int) The expired time  of the instance.
* `msg_retain` - (Int) The msg retain of the instance.
* `ssl_end_point` - (String) The SSL end point of the instance.
* `upgrade_service_detail_info` - The UpgradeServiceDetailInfo List.
* `domain_endpoint` - (String) The domain point of the instance.
* `ssl_domain_endpoint` - (String) The SSL domain point of the instance.
* `sasl_domain_endpoint` - (String) The SASL domain point of the instance.
* `tags` - (Map) A mapping of tags to assign to the instance.
* `allowed_list` - The allowed list of the instance.

---

### `instances-upgrade_service_detail_info`

The upgrade_service_detail_info supports the following attributes:

* `current2_open_source_version` - (String) The Current2OpenSourceVersion of the instance.

---

### `instances-allowed_list`

The allowed_list supports the following attributes:

* `deploy_type` - (String) The deployed type of the instance.
* `vpc_list` - The vpc list of the instance.
* `internet_list` - The internet list of the instance.

---

### `instances-allowed_list-vpc_list`

The vpc_list supports the following attributes:

* `allowed_ip_list` - (List) The allowed ip list of the `vpc_list`.
* `port_range` - (String) The port range of the `vpc_list`.

---

### `instances-allowed_list-internet_list`

The internet_list supports the following attributes:

* `allowed_ip_list` - (List) The allowed ip list of the `internet_list`.
* `port_range` - (String) The port range of the `internet_list`.
