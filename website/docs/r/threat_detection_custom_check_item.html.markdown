---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_custom_check_item"
description: |-
  Provides a Threat Detection Custom Check Item resource.
---

# alicloud_threat_detection_custom_check_item

Provides a Threat Detection custom check item resource. The resource manages the custom check item rule, its cloud asset scope and its policy sections.

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** `section_ids` is required. ListCheckItems does not return it as a top-level attribute, so the provider reconciles the state with `CheckPolicies[].SectionId`. When the remote membership matches the state, the configured order is kept; when the remote membership differs (or the state carries no value, for example after an import), the unique remote section IDs are stored in ascending order so remote drift is visible.

-> **NOTE:** UpdateCheckItem only accepts changes while the custom check item is in `EDIT` status. Modifying a `RELEASE` item while keeping `status = "RELEASE"` is rejected by the service (`CspmUpdateCheckCustomItemStatusError`); the provider reports an explicit error before calling the API. Set `status = "EDIT"` in the configuration (switching from `RELEASE` to `EDIT` clears all check history), apply, and then set `status = "RELEASE"` again. Changes that only affect the `timeouts` block are applied without calling UpdateCheckItem.

-> **NOTE:** Updating a custom check item validates `check_rule` against the cloud asset data registered in Cloud Security Posture Management (CSPM) for the account. If the account has no matching asset data, UpdateCheckItem fails with a rule verification error.

-> **NOTE:** `resource_directory_account_id` is a member-account scope selector that is sent on create, update, read and delete requests but is not returned by `ListCheckItems`. The configured value is kept in state; changing or removing it forces a new resource. Importing a member-account-scoped custom check item requires the composite ID `<id>:<resource_directory_account_id>`.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_threat_detection_custom_check_item" "default" {
  section_ids       = [740]
  vendor            = "ALIYUN"
  instance_type     = "ECS"
  instance_sub_type = "DISK"
  check_show_name   = var.name
  risk_level        = "HIGH"
  status            = "EDIT"
  remark            = "terraform-example"
  check_rule = jsonencode({
    AssociatedData = {
      ToDataList = [
        {
          DataName         = "ACS_ECS_Instance"
          PropertyPath     = "InstanceId"
          FromPropertyPath = "InstanceId"
        }
      ]
    }
    MatchProperty = {
      Operator = "AND"
      MatchProperties = [
        {
          DataName           = "ACS_ECS_Disk"
          PropertyPath       = "InstanceId"
          MatchOperator      = "EQ"
          MatchPropertyValue = "testId"
        },
        {
          DataName           = "ACS_ECS_Instance"
          PropertyPath       = "InstanceId"
          MatchOperator      = "EQ"
          MatchPropertyValue = "testInstanceId"
        }
      ]
    }
  })
  description {
    type  = "text"
    value = "Custom check item description"
  }
}
```

## Argument Reference

The following arguments are supported:

* `section_ids` - (Required, List) The policy section IDs the custom check item belongs to. Provide 1 to 100 section IDs obtained from `ListCheckPolicies` with `PolicyType` set to `SECTION`; for example, section ID `740` is the access control system section in the default policy set. ListCheckItems does not return this field as a top-level attribute; the provider reconciles the state with `CheckPolicies[].SectionId`: matching membership keeps the configured order, while a different remote membership (or a state without `section_ids`, for example after an import) stores the unique remote section IDs in ascending order so drift is visible.
* `vendor` - (Required, String) The cloud asset vendor, for example `ALIYUN`. Obtain valid values from `ListCloudAssetSchemas`.
* `instance_type` - (Required, String) The asset type of the cloud product, for example `ECS`. Obtain valid values from `ListCloudAssetSchemas`.
* `instance_sub_type` - (Required, String) The asset subtype of the cloud product, for example `DISK`. Obtain valid values from `ListCloudAssetSchemas`.
* `check_show_name` - (Required, String) The display name of the custom check item.
* `risk_level` - (Required, String) The risk level of the custom check item. Valid values: `HIGH`, `MEDIUM`, `LOW`.
* `status` - (Required, String) The status of the custom check item. Valid values: `EDIT`, `RELEASE`. UpdateCheckItem only accepts changes while the current status is `EDIT`, so modifying a released item requires setting `status = "EDIT"` first; changing the status from `RELEASE` to `EDIT` clears all check history of the custom check item.
* `remark` - (Optional, String) The remark of the custom check item. Removing this argument clears the remark.
* `check_rule` - (Required, String) The rule definition of the custom check item as a JSON string, for example `{"MatchProperty":{"Operator":"AND","MatchProperties":[]}}`. Whitespace and key-order differences are compared semantically, so a formatted JSON rule converges to the compact form stored by the service.
* `resource_directory_account_id` - (Optional, ForceNew, String, Available since v2.9.0) The ID of the member account in the resource directory (Alibaba Cloud account), for example `1276085894171234`. When configured, the provider sends this value as `ResourceDirectoryAccountId` on `CreateCheckItem`, `UpdateCheckItem`, `ListCheckItems`, and `DeleteCheckItem` requests so the custom check item is created and managed in the monitored member account scope; `DescribeMonitorAccounts` returns the monitored member accounts. `ListCheckItems` does not return this value, so the configured value is kept in state and no diff is produced on refresh; changing or removing this argument forces a new resource. When omitted, the requests run in the current account without the `ResourceDirectoryAccountId` parameter.
* `description` - (List) The description text block. At most one block is supported. See [`description`](#description) below.
* `assist_info` - (List) The help information text block. At most one block is supported. See [`assist_info`](#assist_info) below.
* `solution` - (List) The solution text block. At most one block is supported. See [`solution`](#solution) below.

---

### `description`

* `type` - (Optional, Computed, String) The text type. Only `text` is supported. Defaults to `text`.
* `value` - (Required, String) The description content.

---

### `assist_info`

* `type` - (Optional, Computed, String) The text type. Only `text` is supported. Defaults to `text`.
* `value` - (Required, String) The help information content.

---

### `solution`

* `type` - (Optional, Computed, String) The text type. Only `text` is supported. Defaults to `text`.
* `value` - (Required, String) The solution content.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the custom check item. It equals the `CheckId` returned by the service.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the custom check item.
* `update` - (Defaults to 5 mins) Used when updating the custom check item.
* `delete` - (Defaults to 5 mins) Used when deleting the custom check item.

## Import

Threat Detection custom check items can be imported using the ID, e.g.

```shell
$ terraform import alicloud_threat_detection_custom_check_item.example <id>
```

When the imported state carries no `section_ids`, the provider derives the unique section IDs from `CheckPolicies[].SectionId` in ascending order. Configure `section_ids` in the desired order if you want a different ordering.

A custom check item created in a member account scope cannot be located without the account scope, so import it using the composite ID `<id>:<resource_directory_account_id>`, e.g.

```shell
$ terraform import alicloud_threat_detection_custom_check_item.example 1000000002284:1276085894171234
```

Both segments must be non-empty; the first segment must be a decimal `CheckId` and the second segment must be a positive canonical decimal 64-bit integer. Malformed IDs are rejected. Importing with the plain ID leaves `resource_directory_account_id` unset in state, which targets the current account only.
