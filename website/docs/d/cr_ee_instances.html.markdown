---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_ee_instances"
sidebar_current: "docs-alicloud-datasource-cr-ee-instances"
description: |-
  Provides a list of Container Registry Enterprise Edition instances.
---

# alicloud_cr_ee_instances

This data source provides a list Container Registry Enterprise Edition instances on Alibaba Cloud.

-> **NOTE:** Available since v1.86.0

## Example Usage

```terraform
# Declare the data source
data "alicloud_cr_ee_instances" "my_instances" {
  name_regex  = "my-instances"
  output_file = "my-instances-json"
}

output "output" {
  value = "${data.alicloud_cr_ee_instances.my_instances.instances}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of ids to filter results by instance id.
* `name_regex` - (Optional, String) A regex string to filter results by instance name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool, Available in 1.132.0+) Default to `false`. Set it to true can output instance authorization token.
* `tags` - (Optional, Map, Available since v1.288.0) A mapping of tags to filter results by. An instance is returned only when it carries every tag listed here with the same value.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of matched Container Registry Enterprise Edition instances. Its element is an instance uuid.
* `names` - (List) A list of instance names.
* `instances` - A list of matched Container Registry Enterprise Editioninstances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) ID of Container Registry Enterprise Edition instance.
* `name` - (String) Name of Container Registry Enterprise Edition instance.
* `region` - (String) Region of Container Registry Enterprise Edition instance.
* `specification` - (String) Specification of Container Registry Enterprise Edition instance.
* `namespace_quota` - (String) The max number of namespaces that an instance can create.
* `namespace_usage` - (String) The number of namespaces already created.
* `repo_quota` - (String) The max number of repos that an instance can create.
* `repo_usage` - (String) The number of repos already created.
* `vpc_endpoints` - (List) A list of domains for access on vpc network.
* `public_endpoints` - (List) A list of domains for access on internet network.
* `authorization_token` - (String) The password that was used to log on to the registry.
* `temp_username` - (String) The username that was used to log on to the registry.
* `tags` - (Map, Available since v1.288.0) A mapping of tags assigned to the instance.
