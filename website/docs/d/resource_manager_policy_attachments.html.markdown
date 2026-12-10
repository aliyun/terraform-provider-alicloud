---
subcategory: "Resource Manager"
layout: "alicloud"
page_title: "Alicloud: alicloud_resource_manager_policy_attachments"
sidebar_current: "docs-alicloud-datasource-resource-manager-policy-attachments"
description: |-
    Provides a list of Resource Manager Policy Attachments to the user.
---

# alicloud_resource_manager_policy_attachments

This data source provides the Resource Manager Policy Attachments of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.93.0+.

## Example Usage

```terraform
data "alicloud_resource_manager_policy_attachments" "example" {}

output "first_attachment_id" {
  value = "${data.alicloud_resource_manager_policy_attachments.example.attachments.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `policy_name` - (Optional, String) The name of the policy. The name must be 1 to 128 characters in length and can contain letters, digits, and hyphens (-).
* `policy_type` - (Optional, String) The type of the policy. Valid values: `Custom` and `System`.
* `principal_name` - (Optional, String) The name of the object to which the policy is attached.
* `principal_type` - (Optional, String) The type of the object to which the policy is attached. If you do not specify this parameter, the system lists all types of objects. Valid values: `IMSUser`: RAM user, `IMSGroup`: RAM user group, `ServiceRole`: RAM role.
* `resource_group_id` - (Optional, String) The ID of the resource group or the ID of the Alibaba Cloud account to which the resource group belongs. If you do not specify this parameter, the system lists all policy attachment records under the current account.
* `language` - (Optional, String) The language that is used to return the description of the system policy. Valid values:`en`: English, `zh-CN`: Chinese, `ja`: Japanese.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Resource Manager Policy Attachment IDs.
* `attachments` - A list of Resource Manager Policy Attachment.

---

### `attachments`

The attachments supports the following attributes:

* `id` - (String) The ID of the Resource Manager Policy Attachment.
* `policy_name`- (String) The name of the policy.
* `policy_type`- (String) The type of the policy.
* `principal_name`- (String) The name of the object to which the policy is attached.
* `principal_type`- (String) The type of the object to which the policy is attached.
* `description` - (String) The description of the policy.
* `attach_date` - (String) The time when the policy was attached.
* `resource_group_id` - (String) The ID of the resource group or the ID of the Alibaba Cloud account to which the resource group belongs.
