---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_traffic_mirror_filter"
sidebar_current: "docs-alicloud-resource-vpc-traffic-mirror-filter"
description: |-
  Provides a Alicloud VPC Traffic Mirror Filter resource.
---

# alicloud_vpc_traffic_mirror_filter

Provides a VPC Traffic Mirror Filter resource. Traffic mirror filter criteria.

For information about VPC Traffic Mirror Filter and how to use it, see [What is Traffic Mirror Filter](https://www.alibabacloud.com/help/doc-detail/207513.htm).

-> **NOTE:** Available since v1.140.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_vpc_traffic_mirror_filter&exampleId=dd42e6d1-ade4-f818-54a9-6dca15850ff72b9baa0c&activeTab=example&spm=docs.r.vpc_traffic_mirror_filter.0.dd42e6d1ad&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_resource_manager_resource_groups" "default" {
}

resource "alicloud_vpc_traffic_mirror_filter" "default" {
  traffic_mirror_filter_name        = var.name
  traffic_mirror_filter_description = var.name
  resource_group_id                 = data.alicloud_resource_manager_resource_groups.default.ids.1
  ingress_rules {
    priority               = 1
    protocol               = "TCP"
    action                 = "accept"
    destination_cidr_block = "10.64.0.0/10"
    destination_port_range = "80/80"
    source_cidr_block      = "10.0.0.0/8"
    source_port_range      = "80/80"
  }
  egress_rules {
    priority               = 1
    protocol               = "TCP"
    action                 = "accept"
    destination_cidr_block = "32.0.0.0/4"
    destination_port_range = "80/80"
    source_cidr_block      = "16.0.0.0/4"
    source_port_range      = "80/80"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_vpc_traffic_mirror_filter&spm=docs.r.vpc_traffic_mirror_filter.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `traffic_mirror_filter_name` - (Optional, String) The name of the TrafficMirrorFilter.
* `traffic_mirror_filter_description` - (Optional, String) The description of the TrafficMirrorFilter.
* `resource_group_id` - (Optional, Computed, String, Available since v1.206.0) The ID of the resource group to which the VPC belongs.
* `tags` - (Optional, Map, Available since v1.206.0) A mapping of tags to assign to the resource.
* `ingress_rules` - (Optional, ForceNew, Computed, Available since v1.206.0) The information about the inbound rules. See [`ingress_rules`](#ingress_rules) below.
* `egress_rules` - (Optional, ForceNew, Computed, Available since v1.206.0) The information about the outbound rules. See [`egress_rules`](#egress_rules) below.
* `dry_run` - (Optional, Bool) Specifies whether to only perform a dry run for this request. Valid values:
  - `true`: The check request is sent without creating traffic Image filter conditions. Check items include whether required parameters, request format, and business restrictions are filled in. If the check does not pass, the corresponding error is returned. If the check passes, the error code `DryRunOperation` is returned.
  - `false`: Sends a normal request, returns a 2xx HTTP status code after passing the check, and directly creates a filter condition.

---

### `ingress_rules`

The ingress_rules supports the following:

* `action` - (Required, ForceNew, String) The collection policy of the inbound rule. Valid values:
  - `accept`: collects network traffic.
  - `drop`: does not collect network traffic.
* `protocol` - (Required, ForceNew, String) The protocol type of the network traffic to be mirrored for the inbound rule. Valid values:
  - `ALL`: All protocols.
  - `ICMP`: Internet Control Message Protocol.
  - `TCP`: Transmission Control Protocol.
  - `UDP`: User Datagram Protocol.

  -> **NOTE:**  You can also use [IANA protocol numbers](https://www.iana.org/assignments/protocol-numbers).

* `ip_version` - (Optional, ForceNew, Available since v2.8.0) The IP version of the instance. Valid values:
  - `IPv4`: IPv4 version.
  - `IPv6`: IPv6 version.
* `source_cidr_block` - (Optional, ForceNew, String) The source CIDR block of the network traffic for the inbound rule.
* `destination_cidr_block` - (Optional, ForceNew, String) The destination CIDR block of the network traffic for the inbound rule.
* `source_port_range` - (Optional, ForceNew, Computed, String) The source port range of the network traffic for the inbound rule. Valid values: `1` to `65535`. Separate the start port and the end port with a forward slash (/). Examples: `1/200` and `80/80`.
* `destination_port_range` - (Optional, ForceNew, Computed, String) The destination port range of the network traffic for the inbound rule. Valid values: `1` to `65535`. Separate the start port and the end port with a forward slash (/). Examples: `1/200` and `80/80`.

  -> **NOTE:**  If `protocol` is set to `ALL` or `ICMP`, you do not need to specify `source_port_range`, `destination_port_range`, which indicates that all ports are allowed.

* `priority` - (Optional, ForceNew, Int) The priority of the inbound rule. A smaller value indicates a higher priority. The maximum value of N is 10, which means that you can configure up to 10 inbound rules for a filter.
* `traffic_mirror_filter_rule_status` - (Computed, String) The status of the inbound rule.

---

### `egress_rules`

The egress_rules supports the following:

* `action` - (Required, ForceNew, String) The collection policy of the outbound rule. Valid values:
  - `accept`: collects network traffic.
  - `drop`: does not collect network traffic.
* `protocol` - (Required, ForceNew, String) The protocol type of the network traffic to be mirrored for the outbound rule. Valid values:
  - `ALL`: All protocols.
  - `ICMP`: Internet Control Message Protocol.
  - `TCP`: Transmission Control Protocol.
  - `UDP`: User Datagram Protocol.

  -> **NOTE:**  You can also use [IANA protocol numbers](https://www.iana.org/assignments/protocol-numbers).

* `ip_version` - (Optional, ForceNew, Available since v2.8.0) The IP version of the instance. Valid values:
  - `IPv4`: IPv4 version.
  - `IPv6`: IPv6 version.
* `source_cidr_block` - (Optional, ForceNew, String) The source CIDR block of the network traffic for the outbound rule.
* `destination_cidr_block` - (Optional, ForceNew, String) The destination CIDR block of the network traffic for the outbound rule.
* `source_port_range` - (Optional, ForceNew, Computed, String) The source port range of the network traffic for the outbound rule. Valid values: `1` to `65535`. Separate the start port and the end port with a forward slash (/). Examples: `1/200` and `80/80`.
* `destination_port_range` - (Optional, ForceNew, Computed, String) The destination port range of the network traffic for the outbound rule. Valid values: `1` to `65535`. Separate the start port and the end port with a forward slash (/). Examples: `1/200` and `80/80`.

  -> **NOTE:**  If `protocol` is set to `ALL` or `ICMP`, you do not need to specify `source_port_range`, `destination_port_range`, which indicates that all ports are allowed.

* `priority` - (Optional, ForceNew, Int) The priority of the outbound rule. A smaller value indicates a higher priority. The maximum value of N is 10, which means that you can configure up to 10 outbound rules for a filter.
* `traffic_mirror_filter_rule_status` - (Computed, String) The status of the outbound rule.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Traffic Mirror Filter.
* `status` - (String) The status of the Traffic Mirror Filter.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Traffic Mirror Filter.
* `update` - (Defaults to 5 mins) Used when update the Traffic Mirror Filter.
* `delete` - (Defaults to 5 mins) Used when delete the Traffic Mirror Filter.

## Import

VPC Traffic Mirror Filter can be imported using the id, e.g.

```shell
$ terraform import alicloud_vpc_traffic_mirror_filter.example <id>
```
