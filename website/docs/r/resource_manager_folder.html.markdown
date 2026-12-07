---
subcategory: "Resource Manager"
layout: "alicloud"
page_title: "Alicloud: alicloud_resource_manager_folder"
description: |-
  Provides a Alicloud Resource Manager Folder resource.
---

# alicloud_resource_manager_folder

Provides a Resource Manager Folder resource.

The management unit of the organization account in the resource directory.

For information about Resource Manager Folder and how to use it, see [What is Folder](https://www.alibabacloud.com/help/en/resource-management/resource-directory/developer-reference/api-resourcedirectorymaster-2022-04-19-createfolder).

-> **NOTE:** Available since v1.82.0.

-> **NOTE:** Before deleting or replacing a folder, move out its member accounts and move or delete its child folders. This resource does not recursively clean up or move these objects. See [DeleteFolder](https://www.alibabacloud.com/help/en/resource-management/resource-directory/developer-reference/api-resourcemanager-2020-03-31-deletefolder).

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_resource_manager_folder&exampleId=49222d8e-d93a-d8ca-b8a3-e11383f5be41f5781973&activeTab=example&spm=docs.r.resource_manager_folder.0.49222d8ed9&intl_lang=EN_US" target="_blank">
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

variable "name" {
  default = "terraform-example"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_resource_manager_folder" "example" {
  folder_name = "${var.name}-${random_integer.default.result}"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_resource_manager_folder&spm=docs.r.resource_manager_folder.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `folder_name` - (Required, String) The name of the folder. It must be 1 to 24 characters in length and can contain Chinese characters, letters, digits, underscores (_), periods (.), and hyphens (-). The name must be unique within the parent folder. Updating this argument renames the folder in place.
* `parent_folder_id` - (Optional, Computed, ForceNew, String) The ID of the parent folder. For a parent managed by Terraform, use `alicloud_resource_manager_folder.parent.id`; otherwise obtain the folder ID from Resource Management. When omitted, Terraform records the parent ID returned by Resource Directory; set this argument explicitly to select a specific parent. Changing this argument replaces the folder; it does not move the existing folder or its contents.
* `tags` - (Optional, Map, Available since v1.259.0) The tag of the resource.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String, Available since v1.259.0) The time when the folder was created.

## Timeouts

-> **NOTE:** Available since v1.259.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Folder.
* `delete` - (Defaults to 5 mins) Used when delete the Folder.
* `update` - (Defaults to 5 mins) Used when update the Folder.

## Import

Resource Manager Folder can be imported using the id, e.g.

```shell
$ terraform import alicloud_resource_manager_folder.example <id>
```
