---
subcategory: "Threat Detection"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_honeypot_nodes"
sidebar_current: "docs-alicloud-datasource-threat_detection-honeypot-nodes"
description: |-
  Provides a list of Threat Detection Honeypot Node owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_honeypot_nodes

This data source provides Threat Detection Honeypot Node available to the user.[What is Honeypot Node](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-sas-2018-12-03-createhoneypotnode)

-> **NOTE:** Available since v1.195.0.

## Example Usage

```terraform
data "alicloud_threat_detection_honeypot_nodes" "default" {
  ids = ["${alicloud_threat_detection_honeypot_node.default.id}"]
}

output "alicloud_threat_detection_honeypot_node_example_id" {
  value = data.alicloud_threat_detection_honeypot_nodes.default.nodes.0.id
}
```

## Argument Reference

The following arguments are supported:

* `node_id` - (Optional, String) Honeypot management node id.
* `name_regex` - (Optional, String)  A regex string to filter results by Honeypot Node name.
* `node_name` - (Optional, String) The name of the management node.
* `ids` - (Optional, Computed, List) A list of Honeypot Node IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Honeypot Node IDs.
* `names` - (List) A list of Honeypot Node names.
* `nodes` - A list of Honeypot Node Entries.

---

### `nodes`

The nodes supports the following attributes:

* `allow_honeypot_access_internet` - (Bool) Whether to allow honeypot access to the external network. Value:-**true**: Allow-**false**: Disabled
* `available_probe_num` - (Int) Number of probes available.
* `node_id` - (String) Honeypot management node id.
* `id` - (String) The ID of the Honeypot management node.
* `node_name` - (String) Management node name.
* `create_time` - (String) The creation time of the honeypot management node.
* `security_group_probe_ip_list` - (List) Release the collection of network segments.
* `status` - (Int) The status of the honeypot management node.
