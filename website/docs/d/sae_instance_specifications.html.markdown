---
subcategory: "Serverless App Engine (SAE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sae_instance_specifications"
sidebar_current: "docs-alicloud-datasource-sae-instance-specifications"
description: |-
  Provides a list of Sae Instance Specifications to the user.
---

# alicloud_sae_instance_specifications

This data source provides the Sae Instance Specifications of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.139.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_sae_instance_specifications" "ids" {}
output "sae_instance_specification_id_1" {
  value = data.alicloud_sae_instance_specifications.ids.specifications.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Instance Specification IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `specifications` - A list of Sae Instance Specifications.

---

### `specifications`

The specifications supports the following attributes:

* `cpu` - (Int) CPU Size, Specifications for Micronucleus.
* `enable` - (Bool) Whether the instance is available. `true` indicates that it is available, and `false` means unavailable.
* `id` - (String) The ID of the Instance Specification.
* `instance_specification_id` - (String) The first ID of the resource.
* `memory` - (Int) The Memory specifications for the MB.
* `spec_info` - (String) The specification configuration name.
* `version` - (Int) The specification configuration version.
