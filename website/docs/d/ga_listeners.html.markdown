---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_listeners"
sidebar_current: "docs-alicloud-datasource-ga-listeners"
description: |-
  Provides a list of Global Accelerator (GA) Listeners to the user.
---

# alicloud_ga_listeners

This data source provides the Global Accelerator (GA) Listeners of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.111.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ga_listeners" "example" {
  accelerator_id = "example_value"
  ids            = ["example_value"]
  name_regex     = "the_resource_name"
}

output "first_ga_listener_id" {
  value = data.alicloud_ga_listeners.example.listeners.0.id
}
```

## Argument Reference

The following arguments are supported:

* `accelerator_id` - (Required, String) The accelerator id.
* `ids` - (Optional, Computed, List)  A list of Listener IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Listener name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the listener. Valid values: `active`, `configuring`, `creating`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Listener names.
* `listeners` - A list of Ga Listeners.

---

### `listeners`

The listeners supports the following attributes:

* `certificates` - The certificates of the listener.
* `client_affinity` - (String) The clientAffinity of the listener.
* `description` - (String) The description of the listener.
* `id` - (String) The ID of the Listener.
* `listener_id` - (String) The listenerId of the listener.
* `name` - (String) The name of the listener. The length of the name is 2-128 characters. It starts with uppercase and lowercase letters or Chinese characters. It can contain numbers and underscores and dashes.
* `port_ranges` - The portRanges of the listener.
* `protocol` - (String) Type of network transport protocol monitored.
* `status` - (String) The status of the listener.

---

### `listeners-certificates`

The certificates supports the following attributes:

* `id` - (String) The id of the certificate.
* `type` - (String) The type of the certificate.

---

### `listeners-port_ranges`

The port_ranges supports the following attributes:

* `from_port` - (Int) The initial listening port used to receive requests and forward them to terminal nodes.
* `to_port` - (Int) The end listening port used to receive requests and forward them to terminal nodes.
