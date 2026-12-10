---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_basic_endpoints"
sidebar_current: "docs-alicloud-datasource-ga-basic-endpoints"
description: |-
  Provides a list of Global Accelerator (GA) Basic Endpoints to the user.
---

# alicloud_ga_basic_endpoints

This data source provides the Global Accelerator (GA) Basic Endpoints of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.194.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ga_basic_endpoints" "ids" {
  ids               = ["example_id"]
  endpoint_group_id = "example_id"
}

output "ga_basic_endpoints_id_1" {
  value = data.alicloud_ga_basic_endpoints.ids.endpoints.0.id
}

data "alicloud_ga_basic_endpoints" "nameRegex" {
  name_regex        = "tf-example"
  endpoint_group_id = "example_id"
}

output "ga_basic_endpoints_id_2" {
  value = data.alicloud_ga_basic_endpoints.nameRegex.endpoints.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Global Accelerator Basic Endpoints IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Global Accelerator Basic Endpoints name.
* `endpoint_group_id` - (Required, String) The ID of the Basic Endpoint Group.
* `endpoint_id` - (Optional, String) The ID of the Basic Endpoint.
* `endpoint_type` - (Optional, String) The type of the Basic Endpoint. Valid values: `ENI`, `SLB`, `ECS` and `NLB`.
* `name` - (Optional, String) The name of the Basic Endpoint.
* `status` - (Optional, String) The status of the Global Accelerator Basic Endpoint. Valid Value: `init`, `active`, `updating`, `binding`, `unbinding`, `deleting`, `bound`. Valid values: `init`, `active`, `updating`, `binding`, `unbinding`, `deleting`, `bound`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Global Accelerator Basic Endpoint names.
* `endpoints` - A list of Global Accelerator Basic Endpoints.

---

### `endpoints`

The endpoints supports the following attributes:

* `id` - (String) The id of the Global Accelerator Basic Endpoint. It formats as `<endpoint_group_id>:<endpoint_id>`.
* `endpoint_group_id` - (String) The ID of the Basic Endpoint Group.
* `endpoint_id` - (String) The ID of the Basic Endpoint.
* `accelerator_id` - (String) The ID of the Global Accelerator Basic Accelerator instance.
* `endpoint_type` - (String) The type of the Basic Endpoint.
* `endpoint_address` - (String) The address of the Basic Endpoint.
* `endpoint_sub_address_type` - (String) The sub address type of the Basic Endpoint.
* `endpoint_sub_address` - (String) The sub address of the Basic Endpoint.
* `endpoint_zone_id` - (String) The zone id of the Basic Endpoint.
* `basic_endpoint_name` - (String) The name of the Basic Endpoint.
* `status` - (String) The status of the Basic Endpoint.
