---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_vpc_firewalls"
sidebar_current: "docs-alicloud-datasource-cloud-firewall-vpc-firewalls"
description: |-
  Provides a list of Cloud Firewall Vpc Firewalls to the user.
---

# alicloud_cloud_firewall_vpc_firewalls

This data source provides Cloud Firewall Vpc Firewall available to the user.[What is Vpc Firewall](https://www.alibabacloud.com/help/doc-detail/342932.htm)

-> **NOTE:** Available since v1.194.0.

## Example Usage

```terraform
data "alicloud_cloud_firewall_vpc_firewalls" "default" {
  ids               = ["id-example"]
  member_uid        = "1415189284827022"
  status            = "closed"
  vpc_firewall_name = "tf-example"
}

output "alicloud_cfw_vpc_firewall_example_id" {
  value = data.alicloud_cloud_firewall_vpc_firewalls.default.firewalls.0.id
}
```

## Argument Reference

The following arguments are supported:

* `lang` - (Optional, String) The language type of the requested and received messages. Value:-**zh** (default): Chinese.-**en**: English.
* `member_uid` - (Optional, String) The UID of the Alibaba Cloud member account.
* `region_no` - (Optional, String) The region ID.
* `status` - (Optional, String) The status of the VPC firewall. Supported values:
  - `opened`: The VPC firewall is enabled.
  - `closed`: The VPC firewall is disabled.
  - `notconfigured`: The VPC firewall is not configured.
  - `configured`: The VPC firewall is configured.
* `vpc_firewall_id` - (Optional, String) The ID of the VPC firewall instance.
* `vpc_firewall_name` - (Optional, String) The name of the VPC firewall instance.
* `vpc_id` - (Optional, String) The ID of the VPC instance.
* `ids` - (Optional, Computed, List) A list of Vpc Firewall IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Vpc Firewall IDs.
* `names` - (List) A list of name of Vpc Firewalls.
* `firewalls` - A list of Vpc Firewall Entries.

---

### `firewalls`

The firewalls supports the following attributes:

* `bandwidth` - (Int) Bandwidth specifications for high-speed channels. Unit: Mbps.
* `connect_type` - (String) The communication type of the VPC firewall. Valid value: `expressconnect`, which indicates Express Connect.
* `local_vpc` - The details of the local VPC.
* `peer_vpc` - The details of the peer VPC.
* `region_status` - (String) The region is open. Value:-**enable**: is enabled, indicating that VPC firewall can be configured in this region.-**disable**: indicates that VPC firewall cannot be configured in this region.
* `status` - (String) The status of the resource
* `vpc_firewall_id` - (String) The ID of the VPC firewall instance.
* `vpc_firewall_name` - (String) The name of the VPC firewall instance.
* `id` - (String) The name of the VPC firewall instance and the value same as `vpc_firewall_id`.

---

### `firewalls-local_vpc`

The local_vpc supports the following attributes:

* `eni_id` - (String) The ID of the ENI.
* `eni_private_ip_address` - (String) The private IP address of the ENI.
* `local_vpc_cidr_table_list` - The network segment list of the local VPC.
* `region_no` - (String) The region ID of the local VPC.
* `router_interface_id` - (String) The ID of the router interface.
* `vpc_id` - (String) The ID of the local VPC instance.
* `vpc_name` - (String) The instance name of the local VPC.

---

### `firewalls-local_vpc-local_vpc_cidr_table_list`

The local_vpc_cidr_table_list supports the following attributes:

* `local_route_entry_list` - The list of route entries of the local VPC.
* `local_route_table_id` - (String) The ID of the route table of the local VPC.

---

### `firewalls-local_vpc-local_vpc_cidr_table_list-local_route_entry_list`

The local_route_entry_list supports the following attributes:

* `local_destination_cidr` - (String) The target network segment of the local VPC.
* `local_next_hop_instance_id` - (String) The ID of the next-hop instance in the local VPC.

---

### `firewalls-peer_vpc`

The peer_vpc supports the following attributes:

* `eni_id` - (String) The ID of the ENI.
* `eni_private_ip_address` - (String) The private IP address of the ENI.
* `peer_vpc_cidr_table_list` - The network segment list of the peer VPC.
* `region_no` - (String) The region ID of the peer VPC.
* `router_interface_id` - (String) The ID of the router interface.
* `vpc_id` - (String) The ID of the peer VPC instance.
* `vpc_name` - (String) The instance name of the peer VPC.

---

### `firewalls-peer_vpc-peer_vpc_cidr_table_list`

The peer_vpc_cidr_table_list supports the following attributes:

* `peer_route_entry_list` - Peer VPC route entry list information.
* `peer_route_table_id` - (String) The ID of the route table of the peer VPC.

---

### `firewalls-peer_vpc-peer_vpc_cidr_table_list-peer_route_entry_list`

The peer_route_entry_list supports the following attributes:

* `peer_destination_cidr` - (String) The target network segment of the peer VPC.
* `peer_next_hop_instance_id` - (String) The ID of the next-hop instance in the peer VPC.
