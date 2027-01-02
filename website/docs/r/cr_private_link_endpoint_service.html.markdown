---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_private_link_endpoint_service"
description: |-
  Provides a Alicloud CR PrivateLink Endpoint Service resource.
---

# alicloud_cr_private_link_endpoint_service

Provides a CR PrivateLink endpoint service resource. A PrivateLink endpoint service exposes one module of a CR Enterprise Edition instance to PrivateLink endpoints.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** There is no cloud update API. Changing `instance_id` or `module_name` replaces the endpoint service. The `timeouts` block only changes local operation budgets; changing it alone does not call an update API or replace the service.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tf-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "random_integer" "default" {
  min = 100000
  max = 999999
}

resource "alicloud_cr_ee_instance" "default" {
  payment_type   = "Subscription"
  period         = 1
  renewal_status = "ManualRenewal"
  instance_type  = "Advanced"
  instance_name  = "${var.name}-${random_integer.default.result}"
}

resource "alicloud_cr_private_link_endpoint_service" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  module_name = "Registry"
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew, String) The ID of the CR Enterprise Edition instance.
* `module_name` - (Required, ForceNew, String) The module that the endpoint service exposes. Valid value: `Registry`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The resource ID, in the form `<instance_id>:<service_id>`. Components escape colons and backslashes with a leading backslash.
* `service_id` - (String) The ID of the PrivateLink endpoint service.
* `status` - (String) The status of the endpoint service. Valid values: `PENDING`, `CREATING`, `VERIFYING`, `RUNNING`, `DELETING`, `FAILED`.
* `region_id` - (String) The region ID of the provider where the endpoint service is created.
* `zones` - (List) The availability zones of the endpoint service. Each element is a JSON object string mapping a zone to its vSwitch, for example `{"cn-hangzhou-h":"vsw-xxx"}`.
* `create_time` - (Int) The creation time of the endpoint service, in milliseconds.
* `modify_time` - (Int) The last modification time of the endpoint service, in milliseconds.

## Timeouts

The `timeouts` block allows you to specify operation timeouts:

* `create` - (Optional, String) The timeout for creating the endpoint service. Defaults to `15m`.
* `read` - (Optional, String) The timeout for reading the endpoint service. Defaults to `15m`.
* `delete` - (Optional, String) The timeout for deleting the endpoint service. Defaults to `15m`.

## Import

CR PrivateLink Endpoint Service can be imported using the id, which consists of `instance_id` and `service_id`. If either component contains a colon or backslash, prefix that character with a backslash, e.g.

```shell
$ terraform import alicloud_cr_private_link_endpoint_service.example <instance_id>:<service_id>
```
