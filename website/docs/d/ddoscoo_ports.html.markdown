---
subcategory: "Anti-DDoS Pro (DdosCoo)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ddoscoo_ports"
sidebar_current: "docs-alicloud-datasource-ddoscoo-ports"
description: |-
  Provides a list of Ddoscoo Ports to the user.
---

# alicloud_ddoscoo_ports

This data source provides the Ddoscoo Ports of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.123.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ddoscoo_ports" "example" {
  instance_id = "ddoscoo-cn-6ja1rl4j****"
  ids         = ["ddoscoo-cn-6ja1rl4j****:7001:tcp"]
}

output "first_ddoscoo_port_id" {
  value = data.alicloud_ddoscoo_ports.example.ports.0.id
}
```

## Argument Reference

The following arguments are supported:

* `frontend_port` - (Optional, String) The forwarding port.
* `frontend_protocol` - (Optional, String) The forwarding protocol. Valid values `tcp` and `udp`.
* `ids` - (Optional, Computed, List)  A list of Port IDs.
* `instance_id` - (Required, String) The DdosCoo instance ID.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ports` - A list of DdosCoo Ports.

---

### `ports`

The ports supports the following attributes:

* `backend_port` - (String) The source station port.
* `frontend_port` - (String) The forwarding port.
* `frontend_protocol` - (String) The forwarding protocol.
* `instance_id` - (String) The Ddoscoo instance ID.
* `id` - (String) The ID of the Port.
* `real_servers` - (List) List of source IP addresses.
