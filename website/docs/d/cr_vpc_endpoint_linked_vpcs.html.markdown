---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_vpc_endpoint_linked_vpcs"
sidebar_current: "docs-alicloud-datasource-cr-vpc-endpoint-linked-vpcs"
description: |-
  Provides a list of CR Vpc Endpoint Linked Vpcs to the user.
---

# alicloud_cr_vpc_endpoint_linked_vpcs

This data source provides the CR Vpc Endpoint Linked Vpcs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.199.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_cr_vpc_endpoint_linked_vpcs" "ids" {
  ids         = ["example_id"]
  instance_id = "your_cr_instance_id"
  module_name = "Registry"
}

output "alicloud_cr_vpc_endpoint_linked_vpcs_id_1" {
  value = data.alicloud_cr_vpc_endpoint_linked_vpcs.ids.vpc_endpoint_linked_vpcs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of CR Vpc Endpoint Linked Vpc IDs.
* `instance_id` - (Required, String) The ID of the instance.
* `module_name` - (Required, String) The name of the module that you want to access. Valid Values:
  - `Registry`: the image repository.
  - `Chart`: a Helm chart.
* `status` - (Optional, String) The status of the Vpc Endpoint Linked Vpc. Valid Values: `CREATING`, `RUNNING`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `vpc_endpoint_linked_vpcs` - A list of CR Vpc Endpoint Linked Vpcs.

---

### `vpc_endpoint_linked_vpcs`

The vpc_endpoint_linked_vpcs supports the following attributes:

* `id` - (String) The ID of the Vpc Endpoint Linked Vpc. It formats as `<instance_id>:<vpc_id>:<vswitch_id>:<module_name>`.
* `instance_id` - (String) The ID of the instance.
* `vpc_id` - (String) The ID of the VPC.
* `vswitch_id` - (String) The ID of the vSwitch.
* `module_name` - (String) The name of the module that you want to access.
* `ip` - (String) IP address.
* `default_access` - (Bool) Indicates whether the default policy is used to access the instance.
* `status` - (String) The status of the Vpc Endpoint Linked Vpc.
