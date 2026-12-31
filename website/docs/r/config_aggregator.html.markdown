---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_aggregator"
description: |-
  Provides a Alicloud Cloud Config (Config) Aggregator resource.
---

# alicloud_config_aggregator

Provides a Cloud Config (Config) Aggregator resource.

For information about Cloud Config (Config) Aggregator and how to use it, see [What is Aggregator](https://www.alibabacloud.com/help/en/cloud-config/latest/api-config-2020-09-07-createaggregator).

-> **NOTE:** Available since v1.124.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_config_aggregator&exampleId=649b656e-4929-2258-a2fd-fccccad863e8f43eefd3&activeTab=example&spm=docs.r.config_aggregator.0.649b656e49&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf_example"
}
data "alicloud_resource_manager_accounts" "default" {
  status = "CreateSuccess"
}

locals {
  oldest_account = [
    for join_time in sort([for account in data.alicloud_resource_manager_accounts.default.accounts : account.join_time]) :
    [for account in data.alicloud_resource_manager_accounts.default.accounts : account if account.join_time == join_time][0]
  ][0]
}

resource "alicloud_config_aggregator" "default" {
  aggregator_accounts {
    account_id   = local.oldest_account.account_id
    account_name = local.oldest_account.display_name
    account_type = "ResourceDirectory"
  }
  aggregator_name = var.name
  description     = var.name
  aggregator_type = "CUSTOM"
  tags = {
    Created = "TF"
    For     = "acceptance-test"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_config_aggregator&spm=docs.r.config_aggregator.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `aggregator_accounts` - (Optional, Computed, Set) The member accounts of the account group. See [`aggregator_accounts`](#aggregator_accounts) below.

  -> **NOTE:** If `aggregator_type` is set to `CUSTOM`, `aggregator_accounts` is required.
* `aggregator_name` - (Required, String) The name of the account group.
* `aggregator_type` - (Optional, ForceNew, Computed, String) The type of the account group. Defaults to `CUSTOM`. Valid values:
  - `RD`: Global account group.
  - `FOLDER`: Folder account group.
  - `CUSTOM`: Custom account group.
* `description` - (Required, String) The description of the account group.
* `folder_id` - (Optional, String, Available since v1.262.0) The ID of the attached folder. You can specify multiple folder IDs. Separate the IDs with commas (,).

  -> **NOTE:** If `aggregator_type` is set to `FOLDER`, `folder_id` is required.
* `tags` - (Optional, Map, Available since v2.9.0) A mapping of tags to assign to the resource. Up to 20 tags are supported. Each tag key can be up to 128 characters in length and cannot be empty, start with `aliyun` or `acs:`, or contain `http://` or `https://`. Each tag value can be up to 128 characters in length (an empty value is allowed) and cannot start with `aliyun` or `acs:`, or contain `http://` or `https://`.

---

### `aggregator_accounts`

The aggregator_accounts supports the following:

* `account_id` - (Optional, String) The member ID.
* `account_name` - (Optional, String) The member name.
* `account_type` - (Optional, String) The affiliation of the member. Valid values: `ResourceDirectory`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (Int, Available since v1.262.0) The timestamp when the account group was created.
* `status` - (String) The status of the account group.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Aggregator.
* `delete` - (Defaults to 5 mins) Used when delete the Aggregator.
* `update` - (Defaults to 5 mins) Used when update the Aggregator.

## Import

Cloud Config (Config) Aggregator can be imported using the id, e.g.

```shell
$ terraform import alicloud_config_aggregator.example <id>
```
