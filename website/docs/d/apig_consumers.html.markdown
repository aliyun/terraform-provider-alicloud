---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumers"
description: |-
  Provides a list of Apig Consumers owned by an Alibaba Cloud account.
---

# alicloud_apig_consumers

This data source provides Apig Consumer available to the user.[What is Consumer](https://next.api.alibabacloud.com/document/APIG/2024-03-27/ListConsumers)

-> **NOTE:** Available since v2.7.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example-consumer-ds"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

# CreateConsumer rejects a request without any identity config
# ("Parameter identityConfig should not be empty"), so the example
# declares one before querying it through the data source.
resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "consumer for terraform example"
  gateway_type = "API"

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

data "alicloud_apig_consumers" "default" {
  ids        = [alicloud_apig_consumer.default.consumer_id]
  name_regex = "^${var.name}$"
}

output "first_consumer_id" {
  value = data.alicloud_apig_consumers.default.consumers.0.consumer_id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List of String) A list of Consumer IDs.
* `name_regex` - (Optional, String) A regex string to filter results by consumer name.
* `name_like` - (Optional, String) The fuzzy name of the consumer to query.
* `gateway_type` - (Optional, String) The type of the gateway. Valid values: `API`, `AI`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - A list of consumer names.
* `consumers` - A list of Consumer Entries. Each element contains the following attributes:
  - `id` - The ID of the Consumer.
  - `consumer_id` - The consumer ID.
  - `name` - The consumer name.
  - `description` - The consumer description.
  - `enable` - Whether the consumer is enabled.
  - `deploy_status` - The deploy status of the consumer.
  - `create_timestamp` - The creation timestamp of the consumer.
  - `update_timestamp` - The update timestamp of the consumer.
