---
subcategory: "Realtime Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_realtime_compute_policies"
description: |-
  Provides a list of Realtime Compute Policies to the user.
---

# alicloud_realtime_compute_policies

This data source provides the Realtime Compute Policies of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.6.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_oss_buckets" "default" {
}

resource "alicloud_vpc" "default" {
  is_default = false
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  is_default   = false
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-i"
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  vvp_instance_name = var.name
  storage {
    oss {
      bucket = data.alicloud_oss_buckets.default.buckets.0.name
    }
  }
  vpc_id      = alicloud_vpc.default.id
  vswitch_ids = [alicloud_vswitch.default.id]
  resource_spec {
    cpu       = "8"
    memory_gb = "32"
  }
  payment_type = "PayAsYouGo"
  zone_id      = alicloud_vswitch.default.zone_id
}

data "alicloud_realtime_compute_policies" "ids" {
  workspace = alicloud_realtime_compute_vvp_instance.default.resource_id
}

output "realtime_compute_policies_id_0" {
  value = data.alicloud_realtime_compute_policies.ids.policies.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Policy IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Policy name.
* `workspace` - (Required, String) The ID of the workspace.
* `status` - (Optional, String) The status of the Policy. Valid values: `ENABLE`, `DISABLE`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Policy names.
* `policies` - A list of Policies. See [`policies`](#policies) below.

---

### `policies`

The policies supports the following attributes:

* `id` - (String) The ID of the Policy.
* `workspace` - (String) The ID of the workspace that the policy belongs to.
* `policy_id` - (String) The ID of the Policy.
* `policy_name` - (String) The name of the Policy.
* `status` - (String) The status of the Policy.
* `sub_policies` - (List) The list of sub-policy names contained in this Policy.
