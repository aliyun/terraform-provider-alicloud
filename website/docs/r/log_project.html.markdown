---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_project"
description: |-
  Provides a Alicloud SLS Project resource.
---

# alicloud_log_project

Provides a SLS Project resource.

For information about SLS Project and how to use it, see [What is Project](https://www.alibabacloud.com/help/en/sls/developer-reference/api-createproject).

-> **NOTE:** Available since v1.9.5.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_log_project&exampleId=d02177bc-72d8-c195-ee67-bd69bfce5817db868e4f&activeTab=example&spm=docs.r.log_project.0.d02177bc72&intl_lang=EN_US" target="_blank">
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

resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "example" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
  tags = {
    Created = "TF",
    For     = "example",
  }
}
```

Project With Policy Usage

Terraform compares the JSON content of `policy` when planning. If you delete the policy outside Terraform while it is still configured, the next plan proposes restoring it. To clear a configured policy, remove the argument or set it to `"{}"`, then apply.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_log_project&exampleId=5fd3dbc6-77b2-82a8-4d99-137bffbadcb2c329105b&activeTab=example&spm=docs.r.log_project.1.5fd3dbc677&intl_lang=EN_US" target="_blank">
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

resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "example_policy" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
  policy       = <<EOF
{
  "Statement": [
    {
      "Action": [
        "log:PostLogStoreLogs"
      ],
      "Condition": {
        "StringNotLike": {
          "acs:SourceVpc": [
            "vpc-*"
          ]
        }
      },
      "Effect": "Deny",
      "Resource": "acs:log:*:*:project/tf-log/*"
    }
  ],
  "Version": "1"
}
EOF
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_log_project&spm=docs.r.log_project.example&intl_lang=EN_US)

## Module Support

You can use the existing [sls module](https://registry.terraform.io/modules/terraform-alicloud-modules/sls/alicloud)
to create SLS project, store and store index one-click, like ECS instances.

## Argument Reference

The following arguments are supported:

* `policy` - (Optional, String, Available since v1.197.0) The project's access policy as a JSON string. Use `jsonencode` to encode a Terraform object or provide a JSON heredoc. Terraform checks the JSON syntax during planning.
* `data_redundancy_type` - (Optional, ForceNew, Computed, String, Available since v2.7.0) The data redundancy type of the project. Valid values: `LRS` and `ZRS`. If not specified, the project is created with the region default and the applied value is read back. In regions with multiple availability zones, the service applies `ZRS` by default and also when `LRS` is requested explicitly; regions with a single availability zone only support `LRS`. The applied value is read back after creation. **WARNING**: do not set this argument to `LRS` in a region with multiple availability zones: the service still creates the project as `ZRS`, so the read-back value never matches the configuration, every `apply` destroys and recreates the whole project (including all of its Logstores and data), and the plan never converges. Omit the argument, or set it to `ZRS`. Changing this value forces the project to be replaced (destroyed and recreated). Before specifying `ZRS`, see [Storage redundancy](https://www.alibabacloud.com/help/sls/storage-redundancy) to confirm that the region supports ZRS.
* `description` - (Optional, String) Description.
* `project_name` - (Optional, Computed, ForceNew, String, Available since v1.212.0) The globally unique project name. Specify exactly one of `project_name` and the deprecated `name`; use `project_name` for new configurations. Changing the name replaces the project. The naming rules are as follows:
  - The project name must be globally unique.
  - The name can contain only lowercase letters, digits, and hyphens (-).
  - It must start and end with a lowercase letter or number.
  - The value contains 3 to 63 characters.
* `recycle_bin_enabled` - (Optional, Computed, Bool, Available since v2.8.0) Whether to enable the recycle bin of the project. If not specified, the value returned by the service is used and read back. Set `true` to enable the recycle bin or `false` to disable it. Removing this argument keeps the current value. Changing this value updates the project in place.
* `resource_group_id` - (Optional, Computed, String, Available since v1.212.0) The ID of the resource group.
* `tags` - (Optional, Map) Tag.

The following arguments will be discarded. Please use new fields as soon as possible:

* `name` - (Deprecated since v1.223.0, String). Field `name` has been deprecated from provider version 1.223.0. New field `project_name` instead.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) CreateTime.
* `status` - (String) The status of the resource.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Project.
* `delete` - (Defaults to 5 mins) Used when delete the Project.
* `update` - (Defaults to 5 mins) Used when update the Project.

## Import

SLS Project can be imported using the id, e.g.

```shell
$ terraform import alicloud_log_project.example <id>
```
