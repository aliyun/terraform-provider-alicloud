---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_private_link_endpoint_services"
description: |-
  Provides a list of CR PrivateLink Endpoint Services to the user.
---

# alicloud_cr_private_link_endpoint_services

This data source provides the CR PrivateLink Endpoint Services of the specified CR Enterprise Edition instance.

-> **NOTE:** Available since v2.9.0.

## Example Usage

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

data "alicloud_cr_private_link_endpoint_services" "default" {
  instance_id = alicloud_cr_ee_instance.default.id
  ids         = [alicloud_cr_private_link_endpoint_service.default.service_id]
}

output "service_ids" {
  value = data.alicloud_cr_private_link_endpoint_services.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The ID of the CR Enterprise Edition instance.
* `module_name` - (Optional, String) The module to filter by. Valid value: `Registry`.
* `ids` - (Optional, Computed, List) A list of endpoint service IDs to filter by. When set, only the services whose service ID is in the list are returned; the returned value lists the matched endpoint service IDs. An explicitly empty list matches nothing.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from the matched service IDs.
* `services` - (List) A list of endpoint services that match the configured filters. See [`services`](#services) below.

---

### `services`

The `services` supports the following attributes:

* `id` - (String) The resource ID of the endpoint service, in the form `<instance_id>:<service_id>`. Components escape colons and backslashes with a leading backslash.
* `instance_id` - (String) The ID of the CR Enterprise Edition instance.
* `service_id` - (String) The ID of the PrivateLink endpoint service.
* `module_name` - (String) The module that the endpoint service exposes.
* `status` - (String) The status of the endpoint service. Valid values: `PENDING`, `CREATING`, `VERIFYING`, `RUNNING`, `DELETING`, `FAILED`.
* `create_time` - (Int) The creation time of the endpoint service, in milliseconds.
* `modify_time` - (Int) The last modification time of the endpoint service, in milliseconds.
