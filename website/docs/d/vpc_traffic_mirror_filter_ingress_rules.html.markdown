---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_traffic_mirror_filter_ingress_rules"
sidebar_current: "docs-alicloud-datasource-vpc-traffic-mirror-filter-ingress-rules"
description: |-
  Provides a list of Vpc Traffic Mirror Filter Ingress Rules to the user.
---

# alicloud_vpc_traffic_mirror_filter_ingress_rules

This data source provides the Vpc Traffic Mirror Filter Ingress Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.141.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_vpc_traffic_mirror_filter_ingress_rules" "ids" {
  traffic_mirror_filter_id = "example_traffic_mirror_filter_id"
  ids                      = ["example_id"]
}
output "vpc_traffic_mirror_filter_ingress_rule_id_1" {
  value = data.alicloud_vpc_traffic_mirror_filter_ingress_rules.ids.rules.0.id
}

data "alicloud_vpc_traffic_mirror_filter_ingress_rules" "status" {
  traffic_mirror_filter_id = "example_traffic_mirror_filter_id"
  ids                      = ["example_id"]
  status                   = "Created"
}
output "vpc_traffic_mirror_filter_ingress_rule_id_2" {
  value = data.alicloud_vpc_traffic_mirror_filter_ingress_rules.status.rules.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Traffic Mirror Filter Ingress Rule IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values:`Creating`, `Created`, `Modifying` and `Deleting`.
* `traffic_mirror_filter_id` - (Required, String) The ID of the Traffic Mirror Filter.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `rules` - A list of Vpc Traffic Mirror Filter Egress Rules.

---

### `rules`

The rules supports the following attributes:

* `destination_cidr_block` - (String) The destination CIDR block of the inbound traffic.
* `destination_port_range` - (String) The destination port range of the inbound traffic.
* `id` - (String) The ID of the Traffic Mirror Filter Egress Rule.
* `priority` - (Int) The priority of the inbound rule. A smaller value indicates a higher priority. The maximum value is `10`, which indicates that you can configure at most 10 inbound rules for a filter.
* `rule_action` - (String) The collection policy of the inbound rule. Valid values: `accept` or `drop`. `accept`: collects network traffic. `drop`: does not collect network traffic.
* `protocol` - (String) The transport protocol used by inbound traffic that needs to be mirrored. Valid values: `ALL`, `ICMP`, `TCP`, `UDP`.
* `source_cidr_block` - (String) The source CIDR block of the inbound traffic.
* `source_port_range` - (String) The source port range of the inbound traffic.
* `status` - (String) The status of the resource. Valid values:`Creating`, `Created`, `Modifying` and `Deleting`.
* `traffic_mirror_filter_id` - (String) The ID of the filter associated with the inbound rule.
* `traffic_mirror_filter_rule_id` - (String) The first ID of the resource.
