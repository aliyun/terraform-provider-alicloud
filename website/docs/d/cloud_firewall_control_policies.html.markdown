---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_control_policies"
sidebar_current: "docs-alicloud-datasource-cloud-firewall-control-policies"
description: |-
  Provides a list of Cloud Firewall Control Policies to the user.
---

# alicloud_cloud_firewall_control_policies

This data source provides the Cloud Firewall Control Policies of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.129.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cloud_firewall_control_policies" "example" {
  direction = "in"
}
```

## Argument Reference

The following arguments are supported:

* `direction` - (Required, String) The direction of the traffic to which the access control policy applies. Valid values: `in`, `out`.
* `acl_uuid` - (Optional, String) The unique ID of the access control policy.
* `acl_action` - (Optional, String) The action that Cloud Firewall performs on the traffic. Valid values: `accept`, `drop`, `log`.
* `destination` - (Optional, String) The destination address defined in the access control policy.
* `ip_version` - (Optional, String) The IP version of the address in the access control policy.
* `proto` - (Optional, String) The type of the protocol in the access control policy. Valid values: `ANY`, `ICMP`, `TCP`, `UDP`.
* `source` - (Optional, String) The source address in the access control policy.
* `description` - (Optional, String) The description of the access control policy.
* `lang` - (Optional, String) The language of the content within the response. Valid values: `en`, `zh`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Control Policy IDs.
* `policies` - A list of Cloud Firewall Control Policies.

---

### `policies`

The policies supports the following attributes:

* `id` - (String) The ID of the Control Policy. It formats as `<acl_uuid>:<direction>`.
* `acl_uuid` - (String) The unique ID of the access control policy.
* `direction` - (String) The direction of the traffic to which the access control policy applies.
* `acl_action` - (String) The action that Cloud Firewall performs on the traffic.
* `application_id` - (String) The application ID in the access control policy.
* `application_name` - (String) The type of the application that the access control policy supports.
* `description` - (String) The description of the access control policy.
* `dest_port` - (String) The destination port in the access control policy.
* `dest_port_group` - (String) The name of the destination port address book in the access control policy.
* `dest_port_group_ports` - (List) The ports in the destination port address book.
* `dest_port_type` - (String) The type of the destination port in the access control policy.
* `destination` - (String) The destination address in the access control policy.
* `destination_group_cidrs` - (List) The CIDR blocks in the destination address book.
* `destination_group_type` - (String) The type of the destination address book in the access control policy.
* `destination_type` - (String) The type of the destination address in the access control policy.
* `dns_result` - (String) The DNS resolution result.
* `dns_result_time` - (String) The timestamp of the DNS resolution result.
* `hit_times` - (String) The number of hits for the access control policy.
* `order` - (Int) The priority of the access control policy.
* `proto` - (String) The type of the protocol in the access control policy.
* `release` - (Bool) Indicates whether the access control policy is enabled.
* `source` - (String) The source address in the access control policy.
* `source_group_cidrs` - (List) The CIDR blocks in the source address book.
* `source_group_type` - (String) The type of the source address book in the access control policy.
* `source_type` - (String) The type of the source address in the access control policy.
