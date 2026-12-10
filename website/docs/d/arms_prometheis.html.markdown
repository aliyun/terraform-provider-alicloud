---
subcategory: "Application Real-Time Monitoring Service (ARMS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_arms_prometheis"
sidebar_current: "docs-alicloud-datasource-arms-prometheis"
description: |-
  Provides a list of Arms Prometheis to the user.
---

# alicloud_arms_prometheis

This data source provides the Arms Prometheis of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.203.0.

-> **DEPRECATED:** This data source has been renamed to [alicloud_arms_prometheus](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/arms_prometheus) from version 1.214.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tf-example"
}

data "alicloud_vpcs" "default" {
  name_regex = "default-NODELETING"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_resource_manager_resource_groups" "default" {
}

resource "alicloud_security_group" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_arms_prometheus" "default" {
  cluster_type        = "ecs"
  grafana_instance_id = "free"
  vpc_id              = data.alicloud_vpcs.default.ids.0
  vswitch_id          = data.alicloud_vswitches.default.ids.0
  security_group_id   = alicloud_security_group.default.id
  cluster_name        = "${var.name}-${data.alicloud_vpcs.default.ids.0}"
  resource_group_id   = data.alicloud_resource_manager_resource_groups.default.groups.1.id
  tags = {
    Created = "TF"
    For     = "Prometheus"
  }
}

data "alicloud_arms_prometheis" "nameRegex" {
  name_regex = "${alicloud_arms_prometheus.default.cluster_name}"
}

output "arms_prometheis_id" {
  value = data.alicloud_arms_prometheis.nameRegex.prometheis.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Prometheus IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Prometheus name.
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `tags` - (Optional, ForceNew, Map) A mapping of tags to assign to the resource.
* `enable_details` - (Optional, Bool) Whether to query details about the instance. Default Value: `false`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Prometheus names.
* `prometheis` - A list of Prometheus.

---

### `prometheis`

The prometheis supports the following attributes:

* `id` - (String) The ID of the Prometheus.
* `cluster_id` - (String) The ID of the cluster.
* `cluster_type` - (String) The type of the cluster.
* `cluster_name` - (String) The name of the cluster.
* `vpc_id` - (String) The ID of the VPC.
* `vswitch_id` - (String) The ID of the vSwitch.
* `security_group_id` - (String) The ID of the security group.
* `sub_clusters_json` - (String) The child instance json string of the globalView instance.
* `grafana_instance_id` - (String) The ID of the Grafana workspace.
* `resource_group_id` - (String) The ID of the resource group.
* `remote_read_intra_url` - (String) RemoteRead intranet Url.
* `remote_read_inter_url` - (String) Public Url of remoteRead.
* `remote_write_intra_url` - (String) RemoteWrite Intranet Url.
* `remote_write_inter_url` - (String) RemoteWrite public Url.
* `push_gate_way_intra_url` - (String) PushGateway intranet Url.
* `push_gate_way_inter_url` - (String) PushGateway public network Url.
* `http_api_intra_url` - (String) Http api intranet address.
* `http_api_inter_url` - (String) Http api public network address.
* `auth_token` - (String) The token used to access the data source.
* `tags` - (Map) The tag of the Prometheus.
