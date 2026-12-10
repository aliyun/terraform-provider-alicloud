---
subcategory: "Event Bridge"
layout: "alicloud"
page_title: "Alicloud: alicloud_event_bridge_event_sources"
sidebar_current: "docs-alicloud-datasource-event-bridge-event-sources"
description: |-
  Provides a list of Event Bridge Event Sources to the user.
---

# alicloud_event_bridge_event_sources

This data source provides the Event Bridge Event Sources of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.130.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_event_bridge_event_sources" "example" {
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_event_bridge_event_source_id" {
  value = data.alicloud_event_bridge_event_sources.example.sources.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Event Source IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Event Source name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Event Source names.
* `sources` - A list of Event Bridge Event Sources.

---

### `sources`

The sources supports the following attributes:

* `description` - (String) The detail describe of event source.
* `event_source_name` - (String) The code name of event source.
* `external_source_config` - (Map) The config of external data source.
* `external_source_type` - (String) The type of external data source.
* `id` - (String) The ID of the Event Source.
* `linked_external_source` - (Bool) Whether to connect to an external data source.
* `type` - (String) The type of the event source.
