---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_monitor_group"
description: |-
  Provides a Alicloud Cloud Monitor Service Monitor Group resource.
---

# alicloud_cms_monitor_group

Provides a Cloud Monitor Service Monitor Group resource.

For information about Cloud Monitor Service Monitor Group and how to use it, see [What is Monitor Group](https://www.alibabacloud.com/help/en/cloudmonitor/latest/createmonitorgroup).

-> **NOTE:** Available since v1.113.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cms_monitor_group&exampleId=6fbe8f1f-da7d-050f-d49c-b036c8707a64af17a6e3&activeTab=example&spm=docs.r.cms_monitor_group.0.6fbe8f1fda&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
    random = {
      source = "hashicorp/random"
    }
  }
}

resource "random_id" "example" {
  byte_length = 4
}

resource "alicloud_cms_monitor_group" "example" {
  monitor_group_name = "tf-example-monitor-${random_id.example.hex}"
}

resource "alicloud_resource_manager_resource_group" "example" {
  resource_group_name = "tf-example-cms-${random_id.example.hex}"
  display_name        = "CMS example ${random_id.example.hex}"
}

resource "alicloud_cms_alarm_contact_group" "example" {
  alarm_contact_group_name = "tf-example-cms-${random_id.example.hex}"
}

resource "alicloud_cms_monitor_group" "resource_group" {
  contact_groups      = [alicloud_cms_alarm_contact_group.example.id]
  resource_group_id   = alicloud_resource_manager_resource_group.example.id
  resource_group_name = alicloud_resource_manager_resource_group.example.resource_group_name
  tags = {
    Created = "TF"
    For     = "Acceptance-example"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cms_monitor_group&spm=docs.r.cms_monitor_group.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `contact_groups` - (Optional, List) A list of alarm contact group names. Required when `resource_group_id` is set. Use a list even for one group, for example `contact_groups = [alicloud_cms_alarm_contact_group.default.id]`. On `alicloud_cms_group_metric_rule`, the argument with the same name takes a string.
* `monitor_group_name` - (Optional, Computed, String) The name of the application group.
* `resource_group_id` - (Optional, ForceNew, String, Available since v1.141.0) The ID of the resource group. This parameter can only be set when creating the monitor group, and changing it forces a new resource (the monitor group is destroyed and recreated in the new resource group). This parameter is not read back into the Terraform state, so after `terraform import` its value in the state is empty; setting it in the configuration then also forces a new resource. Removing it from the configuration has no effect on an existing monitor group (it stays in its resource group).
* `resource_group_name` - (Optional, ForceNew, String, Available since v1.141.0) The name of the resource group. It takes effect only when `resource_group_id` is set, and the API requires it when `resource_group_id` is set. This parameter can only be set when creating the monitor group, and changing it forces a new resource. This parameter is not returned by the API, so after `terraform import` its value in the state is empty; setting it in the configuration then also forces a new resource. Removing it from the configuration has no effect on an existing monitor group.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Monitor Group.

## Import

Cloud Monitor Service Monitor Group can be imported using the id, e.g.

```shell
$ terraform import alicloud_cms_monitor_group.example <id>
```
