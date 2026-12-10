---
subcategory: "Microservice Engine (MSE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_mse_nacos_configs"
sidebar_current: "docs-alicloud-datasource-mse-nacos-configs"
description: |-
  Provides a list of Mse Nacos Configs to the user.
---

# alicloud_mse_nacos_configs

This data source provides the Mse Nacos Configs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.233.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_zones" "example" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.17.3.0/24"
}

resource "alicloud_vswitch" "example" {
  vswitch_name = "terraform-example"
  cidr_block   = "172.17.3.0/24"
  vpc_id       = alicloud_vpc.example.id
  zone_id      = data.alicloud_zones.example.zones.0.id
}

resource "alicloud_mse_cluster" "example" {
  connection_type       = "slb"
  net_type              = "privatenet"
  vswitch_id            = alicloud_vswitch.example.id
  cluster_specification = "MSE_SC_1_2_60_c"
  cluster_version       = "NACOS_2_0_0"
  instance_count        = "3"
  pub_network_flow      = "1"
  cluster_alias_name    = "example"
  mse_version           = "mse_pro"
  cluster_type          = "Nacos-Ans"
}

resource "alicloud_mse_engine_namespace" "example" {
  instance_id         = alicloud_mse_cluster.example.id
  namespace_show_name = "example"
  namespace_id        = "example"
}

resource "alicloud_mse_nacos_config" "example" {
  instance_id  = alicloud_mse_cluster.example.id
  data_id      = "example"
  group        = "example"
  namespace_id = alicloud_mse_engine_namespace.example.namespace_id
  content      = "example"
  type         = "text"
  tags         = "example"
  app_name     = "example"
  desc         = "example"
}

data "alicloud_mse_nacos_configs" "example" {
  instance_id    = alicloud_mse_cluster.example.id
  enable_details = "true"
  namespace_id   = alicloud_mse_engine_namespace.example.namespace_id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of MSE Engine Configs ids. It is formatted to `<instance_id>:<namespace_id>:<data_id>:<group>`.
* `accept_language` - (Optional, String) The language type of the returned information. Valid values: `zh`, `en`.
* `instance_id` - (Required, String) The ID of the instance.
* `data_id` - (Optional, String) The ID of the data.
* `namespace_id` - (Optional, String) The id of Namespace.
* `group` - (Optional, String) The ID of the group.
* `app_name` - (Optional, String) The name of the application.
* `tags` - (Optional, String) The tags of the configuration.
* `request_pars` - (Optional, String) The extended request parameters. The JSON format is supported.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
*

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `configs` - A list of Mse Nacos Configs.

---

### `configs`

The configs supports the following attributes:

* `id` -  (String) The ID of the Nacos Config. It is formatted to `<instance_id>:<namespace_id>:<data_id>:<group>`.
* `data_id` -  (String) The ID of the data.
* `group` -  (String) The ID of the group.
* `app_name` -  (String) The name of the application.
* `tags` -  (String) The tags of the configuration.
* `content` -  (String) The content of the configuration.
* `md5` - (String) The message digest of the configuration.
* `beta_ips` - (String) The list of IP addresses where the beta release of the configuration is performed.
* `desc` - (String) The description of the configuration.
* `encrypted_data_key` - (String) The encryption key.
* `type` - (String) The format of the configuration. Supported formats include TEXT, JSON, and XML.
