---
subcategory: "Serverless App Engine (SAE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sae_config_maps"
sidebar_current: "docs-alicloud-datasource-sae-config-maps"
description: |-
  Provides a list of Sae Config Maps to the user.
---

# alicloud_sae_config_maps

This data source provides the Sae Config Maps of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.130.0.

## Example Usage

Basic Usage

```terraform
variable "ConfigMapName" {
  default = "examplename"
}
resource "alicloud_sae_namespace" "example" {
  namespace_id          = "cn-hangzhou:yourname"
  namespace_name        = "example_value"
  namespace_description = "your_description"
}
resource "alicloud_sae_config_map" "example" {
  data         = jsonencode({ "env.home" : "/root", "env.shell" : "/bin/sh" })
  name         = var.ConfigMapName
  namespace_id = alicloud_sae_namespace.example.namespace_id
}
data "alicloud_sae_config_maps" "nameRegex" {
  namespace_id = alicloud_sae_namespace.example.namespace_id
  name_regex   = "^example"
}
output "sae_config_map_id" {
  value = data.alicloud_sae_config_maps.nameRegex.maps.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Config Map IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Config Map name.
* `namespace_id` - (Required, String) The NamespaceId of Config Maps. The Id of Namespace.It can contain 2 to 32 characters.The value is in format {RegionId}:{namespace}.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Config Map names.
* `maps` - A list of Sae Config Maps.

---

### `maps`

The maps supports the following attributes:

* `config_map_id` - (String) The first ID of the resource.
* `create_time` - (String) The Creation Time of the ConfigMap.
* `data` - (String) ConfigMap instance data. The value's format is a `json` string
* `description` - (String) The Description of Config Map.
* `id` - (String) The ID of the Config Map.
* `name` - (String) ConfigMap instance name.
* `namespace_id` - (String) The NamespaceId of Config Maps.
