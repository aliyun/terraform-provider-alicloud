---
subcategory: "Data Transmission Service (DTS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dts_consumer_channels"
sidebar_current: "docs-alicloud-datasource-dts-consumer-channels"
description: |-
  Provides a list of Dts Consumer Channels to the user.
---

# alicloud_dts_consumer_channels

This data source provides the Dts Consumer Channels of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.146.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dts_consumer_channels" "ids" {}
output "dts_consumer_channel_id_1" {
  value = data.alicloud_dts_consumer_channels.ids.channels.0.id
}
```

## Argument Reference

The following arguments are supported:

* `dts_instance_id` - (Required, String) Subscription instance ID.
* `ids` - (Optional, Computed, List)  A list of Consumer Channel IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `channels` - A list of Dts Consumer Channels.

---

### `channels`

The channels supports the following attributes:

* `consumer_group_id` - (String) The ID of the consumer group.
* `consumer_group_name` - (String) The name of the consumer group.
* `consumer_group_user_name` - (String) The username of the consumer group.
* `consumption_checkpoint` - (String) The time point when the client consumed the last message in the subscription channel.
* `id` - (String) The ID of the Consumer Channel.
* `message_delay` - (Int) The message delay time, for the current time data subscription channel in the earliest time of unconsumed messages of the difference, in Unix timestamp format, which is measured in seconds.
* `unconsumed_data` - (Int) The total number of unconsumed messages.
