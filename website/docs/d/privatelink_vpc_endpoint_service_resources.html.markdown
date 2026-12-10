---
subcategory: "Private Link"
layout: "alicloud"
page_title: "Alicloud: alicloud_privatelink_vpc_endpoint_service_resources"
sidebar_current: "docs-alicloud-datasource-privatelink-vpc-endpoint-service-resources"
description: |-
  Provides a list of Privatelink Vpc Endpoint Service Resources to the user.
---

# alicloud_privatelink_vpc_endpoint_service_resources

This data source provides the Privatelink Vpc Endpoint Service Resources of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.110.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_privatelink_vpc_endpoint_service_resources" "example" {
  service_id = "epsrv-gw8ii1xxxx"
}

output "first_privatelink_vpc_endpoint_service_resource_id" {
  value = data.alicloud_privatelink_vpc_endpoint_service_resources.example.resources.0.id
}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `service_id` - (Required, String) The ID of Vpc Endpoint Service.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Vpc Endpoint Service Resource IDs.
* `resources` - A list of Privatelink Vpc Endpoint Service Resources.

---

### `resources`

The resources supports the following attributes:

* `id` - (String) The ID of the Vpc Endpoint Service Resource.
* `resource_id` - (String) The ID of Resource.
* `resource_type` - (String) The type of Resource.
