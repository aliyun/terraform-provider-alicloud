---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_consumer_group"
description: |-
  Provides a Log Service (SLS) consumer group resource.
---

# alicloud_sls_consumer_group

Provides a Log Service (SLS) consumer group resource. A consumer group consumes the logs of one logstore and must be unique in the project.

For information about Log Service consumer groups and how to use them, see [CreateConsumerGroup](https://next.api.alibabacloud.com/document/Sls/2020-12-30/CreateConsumerGroup).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** A logstore supports up to 30 consumer groups. The consumer group name must be unique in the project.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example-sls-consumer-group"
}

resource "alicloud_log_project" "example" {
  project_name = var.name
  description  = "terraform-example"
}

resource "alicloud_log_store" "example" {
  project_name  = alicloud_log_project.example.project_name
  logstore_name = var.name
  shard_count   = 3
}

resource "alicloud_sls_consumer_group" "example" {
  project  = alicloud_log_project.example.project_name
  logstore = alicloud_log_store.example.logstore_name
  name     = var.name
  timeout  = 300
  order    = false
}
```

## Argument Reference

The following arguments are supported:

* `project` - (Required, ForceNew, String) The name of the Log Service project that the logstore belongs to.
* `logstore` - (Required, ForceNew, String) The name of the logstore that the consumer group belongs to.
* `name` - (Required, ForceNew, String) The name of the consumer group. The name must be unique in the project.
* `timeout` - (Required, Int) The consume timeout in seconds. A consumer is removed when no heartbeat is received within the timeout.
* `order` - (Required, Bool) Whether the logstore shards are consumed in order. Valid values:
  - `true`: Consumes the shards in order.
  - `false`: Consumes all shards concurrently.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the consumer group. It is formatted as `<project>:<logstore>:<consumer_group_name>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the consumer group.
* `update` - (Defaults to 5 mins) Used when updating the consumer group.
* `delete` - (Defaults to 5 mins) Used when deleting the consumer group.

## Import

Log Service consumer groups can be imported using the ID, e.g.

`CreateConsumerGroup` has no idempotency token. If the create timeout expires while the request is still in flight, the provider waits up to 30 seconds for that exact request's own result and records a confirmed success. It never adopts a same-name consumer group found only through `ListConsumerGroup`. If the dispatched request remains unresolved after this recovery window, inspect the consumer group with `ListConsumerGroup` and import it only after confirming that it is the intended object.

```shell
$ terraform import alicloud_sls_consumer_group.example tf-log-project:tf-logstore:tf-consumer-group
```
