---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_prometheus_instance"
description: |-
  Provides a Alicloud Cms Prometheus Instance resource.
---

# alicloud_cms_prometheus_instance

Provides a Cms Prometheus Instance resource.

For information about Cms Prometheus Instance and how to use it, see [What is Prometheus Instance](https://next.api.alibabacloud.com/document/Cms/2024-03-30/CreatePrometheusInstance).

-> **NOTE:** Available since v1.277.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cms_prometheus_instance&exampleId=e97efa4a-6f3e-a0b9-4fdb-68c9063422d4de165827&activeTab=example&spm=docs.r.cms_prometheus_instance.0.e97efa4a6f&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_log_project" "default" {
  project_name = "${var.name}-${random_integer.default.result}"
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_prometheus_instance" "default" {
  prometheus_instance_name = var.name
  workspace                = alicloud_cms_workspace.default.id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cms_prometheus_instance&spm=docs.r.cms_prometheus_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `archive_duration` - (Optional, Int) The number of days that data is automatically archived after the storage duration expires. Valid values: `60` to `3650`.
* `auth_free_read_policy` - (Optional, String) The policy for password-free read access, as a JSON string. For example: `{"SourceIp":["192.168.1.0/24","172.168.2.22"],"SourceVpc":["vpc-xx1","vpc-xx2"]}`.
  - `SourceIp`: A list of IP addresses or CIDR blocks allowed for password-free read access.
  - `SourceVpc`: A list of VPC IDs allowed for password-free read access.
* `auth_free_write_policy` - (Optional, String) The policy for password-free write access, as a JSON string. For example: `{"SourceIp":["192.168.1.0/24","172.168.2.22"],"SourceVpc":["vpc-xx1","vpc-xx2"]}`.
  - `SourceIp`: A list of IP addresses or CIDR blocks allowed for password-free write access.
  - `SourceVpc`: A list of VPC IDs allowed for password-free write access.
* `enable_auth_free_read` - (Optional, Bool) Specifies whether to enable password-free read access. Valid values: `true`, `false`.
* `enable_auth_free_write` - (Optional, Bool) Specifies whether to enable password-free write access. Valid values: `true`, `false`.
* `prometheus_instance_name` - (Required, String) The name of the instance.
* `storage_duration` - (Optional, Computed, Int) The storage duration of the instance in days.
* `workspace` - (Required, ForceNew, String) The workspace to which the instance belongs.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) Instance creation time, using UTC +0 time, in the format of yyyy-MM-ddTHH:mmZ.
* `payment_type` - (String) Payment Type.
* `region_id` - (String) The region ID of the resource.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Prometheus Instance.
* `delete` - (Defaults to 5 mins) Used when delete the Prometheus Instance.
* `update` - (Defaults to 5 mins) Used when update the Prometheus Instance.

## Import

Cms Prometheus Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_cms_prometheus_instance.example <id>
```
