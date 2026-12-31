---
subcategory: "PAI Workspace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_workspace_config"
description: |-
  Provides a Alicloud PAI Workspace Config resource.
---

# alicloud_pai_workspace_config

Provides a PAI Workspace Config resource.

A workspace configuration is a key/value entry scoped to a PAI workspace and grouped under a category. PAI has no dedicated create API: the `UpdateConfig` operation upserts the entry, so this resource creates and updates through the same operation. Creating a configuration that already exists is rejected; import it instead. A soft-deleted configuration counts as absent. Read keeps the addressed identity from the resource ID; a GetConfig response that reports a different identity fails the refresh and keeps the addressed state instead of rewriting the resource identity. Destroying a configuration reads the addressed entry back after `DeleteConfig` on an independent bounded verification window: the destroy succeeds only when that read confirms the entry is gone; a still-readable entry fails the destroy, and an unconfirmed read (budget exhausted or a read error) also fails it and keeps the resource in state. A configuration with the same `config_key` under another category is a separate identity and does not block the destroy; when one survives, a warning reports it.

For information about PAI Workspace Config and how to use it, see [UpdateConfig](https://www.alibabacloud.com/help/en/pai/developer-reference/api-aiworkspace-2021-02-04-updateconfig) and [GetConfig](https://www.alibabacloud.com/help/en/pai/developer-reference/api-aiworkspace-2021-02-04-getconfig).

-> **NOTE:** Available since v2.8.0.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_pai_workspace_workspace" "default" {
  # PAI keeps a deleted workspace name reserved in the recycle bin for 14 days,
  # so the example generates a unique valid name (3-23 letters/underscores/numbers).
  workspace_name = "pai${substr(uuid(), 0, 8)}"
  description    = "workspace for the config resource"
  env_types      = ["prod"]

  lifecycle {
    ignore_changes = [workspace_name]
  }
}

resource "alicloud_pai_workspace_config" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  category_name = "CommonResourceConfig"
  config_key    = "tempStoragePath"
  config_value  = "oss://bucket-name.oss-cn-hangzhou.aliyuncs.com/example/"
}
```

## Argument Reference

The following arguments are supported:

* `workspace_id` - (Required, ForceNew, String) The ID of the PAI workspace that owns the configuration. Changing this creates a new resource.
* `category_name` - (Required, ForceNew, String) The category of the configuration. Valid values: `CommonResourceConfig`, `DLCAutoRecycle`, `DLCPriorityConfig`, `DSWPriorityConfig`, `QuotaMaximumDuration` and `CommonTagConfig`. Each `config_key` is accepted only under its matching category, for example `tempStoragePath` under `CommonResourceConfig` or `isAutoRecycle` under `DLCAutoRecycle`. Changing this creates a new resource.
* `config_key` - (Required, ForceNew, String) The key of the configuration. Documented keys are `tempStoragePath` (category `CommonResourceConfig`), `isAutoRecycle` (`DLCAutoRecycle`), `priorityConfig` (`DLCPriorityConfig` or `DSWPriorityConfig`), `quotaMaximumDuration` (`QuotaMaximumDuration`) and `predefinedTags` (predefined tags applied to resources created in the workspace). The key must not contain `:` or `/`. Changing this creates a new resource.
* `config_value` - (Required, String) The value of the configuration. The accepted format depends on `config_key` and is defined by the workspace capability that the key configures; PAI stores the value verbatim, so configure exactly the format that capability expects. For `tempStoragePath` the documented value is an OSS URI such as `oss://bucket-name.oss-cn-hangzhou.aliyuncs.com/example/`. Refer to the [UpdateConfig](https://www.alibabacloud.com/help/en/pai/developer-reference/api-aiworkspace-2021-02-04-updateconfig) reference for the current key set.
* `labels` - (Optional, Computed, Set) The labels of the configuration, each with a `key` and a `value`. PAI returns labels in a server-determined order, so labels are modeled as an unordered set: adding or changing a label is detected as a change, and reordering alone is not. Any key is accepted, including keys that use the `system.` prefix, except `system.categoryName`: PAI adds that label to GetConfig responses itself and UpdateConfig rejects a request that carries both `category_name` and that label. PAI keeps labels that are absent from an in-place update and merges labels from an existing entry, so an in-place update that removes a tracked label or clears all labels is rejected; labels merged on the remote entry outside the configured set are reported as a warning and are not recorded in state, so later plans stay convergent. Replacing the resource with a different identity creates a new entry with the configured labels. Omitting the attribute keeps the current labels unchanged. See [`labels`](#labels) below.

---

### `labels`

The `labels` supports the following:

* `key` - (Required, String) The key of the label, unique within the set. Any key is accepted, including keys that use the `system.` prefix, except `system.categoryName`, which PAI manages itself.
* `value` - (Required, String) The value of the label.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource. The value is formulated as `<workspace_id>:<category_name>:<config_key>`.
* `gmt_create_time` - (String) The time the configuration was created, in UTC.
* `gmt_modified_time` - (String) The time the configuration was last modified, in UTC.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each value uses the Go duration format, such as `30s`, `5m` or `1h`:

* `create` - (Defaults to 5 mins) Used when creating the configuration.
* `read` - (Defaults to 5 mins) Used when refreshing or importing the configuration.
* `update` - (Defaults to 5 mins) Used when updating the configuration.
* `delete` - (Defaults to 5 mins) Used when deleting the configuration.

## Import

PAI Workspace Config can be imported using the id, which consists of workspace_id, category_name and config_key, e.g.

```shell
$ terraform import alicloud_pai_workspace_config.example <workspace_id>:<category_name>:<config_key>
```
