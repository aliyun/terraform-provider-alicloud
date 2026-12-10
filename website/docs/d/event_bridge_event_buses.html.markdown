---
subcategory: "Event Bridge"
layout: "alicloud"
page_title: "Alicloud: alicloud_event_bridge_event_buses"
sidebar_current: "docs-alicloud-datasource-event-bridge-event-buses"
description: |-
  Provides a list of Event Bridge Event Buses to the user.
---

# alicloud_event_bridge_event_buses

This data source provides the Event Bridge Event Buses of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.129.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_event_bridge_event_buses" "ids" {}
output "event_bridge_event_bus_id_1" {
  value = data.alicloud_event_bridge_event_buses.ids.buses.0.id
}

data "alicloud_event_bridge_event_buses" "nameRegex" {
  name_regex = "^my-EventBus"
}
output "event_bridge_event_bus_id_2" {
  value = data.alicloud_event_bridge_event_buses.nameRegex.buses.0.id
}

```

## Argument Reference

The following arguments are supported:

* `event_bus_type` - (Optional, String) The event bus type.
* `ids` - (Optional, Computed, List)  A list of Event Bus IDs. Its element value is same as Event Bus Name.
* `name_prefix` - (Optional, String) The name prefix.
* `name_regex` - (Optional, String) A regex string to filter results by Event Bus name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Event Bus names.
* `buses` - A list of Event Bridge Event Buses.

---

### `buses`

The buses supports the following attributes:

* `create_time` - (String) The time of this bus was created.
* `description` - (String) The description of event bus.
* `event_bus_name` - (String) The name of event bus.
* `id` - (String) The ID of the Event Bus. Its value is same as Queue Name.
