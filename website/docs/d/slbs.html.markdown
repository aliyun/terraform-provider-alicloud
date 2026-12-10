---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slbs"
sidebar_current: "docs-alicloud-datasource-slbs"
description: |-
    Deprecated: use alicloud_slb_load_balancers instead. Provides a list of server load balancers to the user.
---

# alicloud_slbs

-> **DEPRECATED:** This datasource has been renamed to [alicloud_slb_load_balancers](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/slb_load_balancers) from version 1.123.1.

This data source provides the server load balancers of the current Alibaba Cloud user.

## Example Usage

```terraform
data "alicloud_slbs" "example" {
  name_regex = "sample_slb"
  tags = {
    tagKey1 = "tagValue1",
    tagKey2 = "tagValue2"
  }
}

output "first_slb_id" {
  value = data.alicloud_slbs.example.balancers[0].id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of SLBs IDs.
* `name_regex` - (Optional, String) A regex string to filter results by SLB name.
* `network_type` - (Optional, String) Network type of the SLBs. Valid values: `vpc` and `classic`.
* `vpc_id` - (Optional, String) ID of the VPC linked to the SLBs.
* `vswitch_id` - (Optional, String) ID of the vSwitch linked to the SLBs.
* `address` - (Optional, String) Service address of the SLBs.
* `tags` - (Optional, Map) A map of tags assigned to the SLB instances. The `tags` can have a maximum of 5 tag. It must be in the format:
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The Id of resource group which SLB belongs.
* `address_ip_version` - (Optional, String) The address ip version. Valid values `ipv4` and `ipv6`.
* `address_type` - (Optional, String) The address type of the SLB. Valid values `internet` and `intranet`.
* `internet_charge_type` - (Optional, String) The internet charge type. Valid values `PayByBandwidth` and `PayByTraffic`.
* `load_balancer_name` - (Optional, String) The name of the SLB.
* `payment_type` - (Optional, String) The payment type of SLB. Valid values `PayAsYouGo` and `Subscription`.
* `server_id` - (Optional, String) The server ID.
* `server_intranet_address` - (Optional, String) The server intranet address.
* `master_zone_id` - (Optional, String) The master zone id of the SLB.
* `slave_zone_id` - (Optional, String) The slave zone id of the SLB.
* `status` - (Optional, String) The status of the SLB. Valid values: `active`, `inactive` and `locked`.
* `enable_details` - (Optional, Bool) Whether to enable details of the SLB. Default to `false`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of slb IDs.
* `names` - (List) A list of slb names.
* `balancers` - A list of SLBs.
* `slbs` - (Deprecated) **Deprecated** It has been deprecated from v1.123.1 and replaced by `balancers`.

---

### `balancers`

The balancers supports the following attributes:

* `id` - (String) ID of the SLB.
* `address` - (String) The IP address that the SLB instance uses to provide services.
* `address_ip_version` - (String) The address ip version.
* `address_type` - (String) The address type.
* `auto_release_time` - (Int) The auto release time.
* `backend_servers` - The backend servers of the SLB.
* `bandwidth` - (Int) The bandwidth of the SLB.
* `create_time` - (String) The creation time of the SLB, mapped from the API `CreateTime` field.
* `create_time_stamp` - (Int) The create time stamp of the SLB.
* `delete_protection` - (String) Whether the SLB should delete protection.
* `end_time` - (String) The end time of the SLB.
* `end_time_stamp` - (Int) The end time stamp of the SLB.
* `internet_charge_type` - (String) The billing method of the Internet-facing SLB instance.
* `listener_ports_and_protocal` - The listener ports and protocol of the SLB.
* `listener_ports_and_protocol` - The listener ports and protocol of the SLB.
* `load_balancer_id` - (String) Thd ID of the SLB.
* `load_balancer_name` - (String) The name of the SLB.
* `master_zone_id` - (String) Master availability zone of the SLBs.
* `modification_protection_reason` - (String) The reason of modification protection.
* `modification_protection_status` - (String) The status of modification protection.
* `network_type` -  (String) Network type of the SLB. Possible values: `vpc` and `classic`.
* `payment_type` - (String) The payment type of the SLB.
* `region_id_alias` - (String) Region ID the SLB belongs to.
* `renewal_cyc_unit` - (String) The renewal cyc unit of the SLB.
* `renewal_duration` - (Int) The renewal duration of the SLB.
* `renewal_status` - (String) The renewal status of the SLB.
* `resource_group_id` - (String) The ID of the resource group.
* `slave_zone_id` - (String) Slave availability zone of the SLBs.
* `load_balancer_spec` - (String) The specification of the SLB.
* `status` - (String) SLB current status. Possible values: `inactive`, `active` and `locked`.
* `tags` - (Map) The tags of the SLB.
* `vswitch_id` - (String) ID of the vSwitch the SLB belongs to.
* `vpc_id` - (String) ID of the VPC the SLB belongs to.

---

### `balancers-backend_servers`

The backend_servers supports the following attributes:

* `description` - (String) The description of servers.
* `server_id` - (String) The ID of the Elastic Compute Service (ECS) instance that is specified as a backend server of the CLB instance.
* `type` - (String) The type of servers.
* `weight` - (Int) The weight of servers.

---

### `balancers-listener_ports_and_protocal`

The listener_ports_and_protocal supports the following attributes:

* `listener_port` - (Int) The listener port.
* `listener_protocal` - (String) The listener protocol.

---

### `balancers-listener_ports_and_protocol`

The listener_ports_and_protocol supports the following attributes:

* `description` - (String) The description of protocol.
* `forward_port` - (Int) The forward port.
* `listener_forward` - (String) The listener forward.
* `listener_port` - (Int) The listener port.
* `listener_protocol` - (String) The listener protocol.

---

### `slbs`

The slbs supports the following attributes:

* `id` - (String) ID of the SLB.
* `region_id` - (String) Region ID the SLB belongs to.
* `master_availability_zone` - (String) Master availability zone of the SLB.
* `slave_availability_zone` - (String) Slave availability zone of the SLB.
* `status` - (String) SLB current status. Possible values: `inactive`, `active` and `locked`.
* `name` - (String) The name of the SLB.
* `network_type` - (String) Network type of the SLB. Possible values: `vpc` and `classic`.
* `vpc_id` - (String) ID of the VPC the SLB belongs to.
* `vswitch_id` - (String) ID of the vSwitch the SLB belongs to.
* `address` - (String) The IP address that the SLB instance uses to provide services.
* `internet` - (Bool) Whether the SLB is internet-facing.
* `creation_time` - (String) The creation time of the SLB.
* `tags` - (Map) The tags of the SLB.
