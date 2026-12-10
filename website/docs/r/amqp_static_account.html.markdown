---
subcategory: "RabbitMQ (AMQP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_amqp_static_account"
sidebar_current: "docs-alicloud-resource-amqp-static-account"
description: |-
  Provides a Alicloud Amqp Static Account resource.
---

# alicloud_amqp_static_account

Provides a Amqp Static Account resource.

For information about Amqp Static Account and how to use it, see [What is Static Account](https://www.alibabacloud.com/help/en/message-queue-for-rabbitmq/latest/create-a-pair-of-static-username-and-password).

-> **NOTE:** Available since v1.195.0.

-> **NOTE:** By default the `password` attribute (returned by the API) and the configured `secret_key` are persisted to state (masked as sensitive; the state file itself stores the raw values). Set `remove_sensitive_from_state = true` to remove both secrets from state on every read: the `password` state slot is emptied and the `secret_key` slot is replaced with a non-reversible `tf-removed:` marker holding only the SHA-256 digest of the key, so neither secret can be recovered from the state file. For a resource **created by Terraform** that already exists in state — including one whose values were written by an older provider version before the argument was introduced — adding `remove_sensitive_from_state = true` to the configuration and applying removes those values from state in place: the resource has no server-side update, nothing is recreated. For a resource brought into state with **`terraform import`**, the first apply that sets `remove_sensitive_from_state = true` instead triggers one replacement (DeleteAccount followed by CreateOrGetAccount, so the `password` is regenerated and the previously imported password no longer works): the imported state holds no `secret_key` (the API never returns it), so the configured Required/ForceNew `secret_key` differs from the empty imported state slot — any first apply of the imported resource's configuration therefore plans that replacement, whether or not the switch is set in it. After the one replacement the account is managed in place like a created one, and the guarantees in this note and in the note below apply to it from then on. A bare `terraform refresh` only keeps the values absent after the argument value is already in state. Retrieve the password from the [console](https://www.alibabacloud.com/help/en/message-queue-for-rabbitmq/latest/create-a-pair-of-static-username-and-password) or the ListAccounts API if needed.

-> **NOTE:** Toggling `remove_sensitive_from_state` back to `false` does NOT recreate anything: the same apply re-persists the configured `secret_key` (and the API `password`) to state in place, so the old password keeps working. Rotating the credentials — configuring a different RAM key pair, `access_key` and `secret_key` together — recreates the account exactly once, whether from the steady `false` state or while the switch is on (a different key produces a different digest, so the change is never mistaken for the state removal). The server validates `access_key` and `secret_key` as one credential pair — a `secret_key` that does not belong to the configured `access_key` is rejected by the CreateOrGetAccount signature validation — and the resource ID is `<instance_id>:<access_key>`, so a rotated pair is necessarily a new account. A replacement triggered while the switch is on by another ForceNew attribute (`instance_id`) or by a `terraform taint`/replacement also completes normally: the create call recovers the configured `secret_key` from the configuration (never from state, which holds only the digest marker while the switch is on — or an empty slot for a freshly imported resource), so the new account is signed correctly even though the old one was just deleted in the same apply. The one-time replacement an imported resource performs on its first switch-on apply (see the note above) completes the same way, and the in-place guarantees in this note apply to the account from then on.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_amqp_static_account&exampleId=919dcffb-0ea4-f6df-823a-d8cfd79ddce79a715064&activeTab=example&spm=docs.r.amqp_static_account.0.919dcffb0e&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-shanghai"
}
variable "name" {
  default = "terraform-example"
}
variable "access_key" {
  default = "access_key"
}
variable "secret_key" {
  default = "secret_key"
}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}
resource "alicloud_vswitch" "default_e" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-shanghai-e"
  cidr_block = "192.168.0.0/24"
}
resource "alicloud_vswitch" "default_f" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-shanghai-f"
  cidr_block = "192.168.1.0/24"
}
resource "alicloud_security_group" "default" {
  vpc_id              = alicloud_vpc.default.id
  security_group_name = var.name
}
resource "alicloud_amqp_instance" "default" {
  instance_name          = var.name
  payment_type           = "PayAsYouGo"
  vpc_id                 = alicloud_vpc.default.id
  vswitch_ids            = [alicloud_vswitch.default_e.id, alicloud_vswitch.default_f.id]
  security_group_id      = alicloud_security_group.default.id
  serverless_charge_type = "onDemand"
}
resource "alicloud_amqp_static_account" "default" {
  instance_id = alicloud_amqp_instance.default.id
  access_key  = var.access_key
  secret_key  = var.secret_key
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_amqp_static_account&spm=docs.r.amqp_static_account.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew, String) Amqp instance ID.
* `access_key` - (Required, ForceNew, String) Access key.
* `secret_key` - (Required, ForceNew, Sensitive, String) Secret key. While `remove_sensitive_from_state = true` the state copy is replaced with the non-reversible `tf-removed:` digest marker on every read and the resulting plan difference is suppressed, so re-applying the same configuration produces no changes and no recreate; a genuinely changed credential pair still recreates the account exactly once (see the notes above: the server validates `access_key` and `secret_key` as one RAM credential pair). This parameter is not returned by the API and must be manually configured after import.
* `remove_sensitive_from_state` - (Optional, Bool, Available since v2.6.0) Whether to remove the sensitive values from the Terraform state. Defaults to `false` (the `password` returned by the API and the configured `secret_key` are persisted to state, masked as sensitive, backward compatible). When set to `true`, the provider empties the `password` and replaces the `secret_key` with the `tf-removed:` digest marker on every read, so neither secret is present in state after creation. For a resource that already exists in state and was **created by Terraform** (the argument unset or `false`), setting it to `true` and applying changes it in place — the resource has no server-side update and nothing is recreated — and removes any existing values, including ones written by an older provider version before upgrade; a bare `terraform refresh` takes effect only after the argument value is already in state. For a resource brought into state with `terraform import` (the argument unset), the first apply that sets it to `true` instead triggers one replacement (DeleteAccount + CreateOrGetAccount, so the `password` is regenerated): the imported state holds no `secret_key` (the API never returns it), so the configured Required/ForceNew `secret_key` differs from the empty slot and the first apply of the configuration plans a replacement, with or without the switch; after that one replacement the account is managed in place like a created one. Setting the argument back to `false` and applying is also an in-place change: the `password` is re-persisted from the API and the `secret_key` from the configuration within the same apply, so the account is not recreated and the old password keeps working. While `true`, changing the configured credentials (`access_key` and `secret_key` as one pair) still recreates the account exactly once, and so does any other ForceNew change (`instance_id`) or a tainted replacement — the create always signs with the `secret_key` from the configuration, never the state digest marker. This mirrors the parameter-controlled state behavior of `alicloud_rds_backup.remove_from_state`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Static Account. It formats as `<instance_id>:<access_key>`.
* `user_name` - (String) The static username.
* `password` - (Sensitive, String) The static password. It is marked as sensitive. By default it is persisted to state from the API; set `remove_sensitive_from_state = true` to empty it (together with the `secret_key`, which is replaced by a digest marker) on every read so it is absent from state, including any `password` value an older provider version left in state — apply the argument once in place on a resource created by Terraform to remove it (an imported resource's first switch-on apply instead performs the one-time replacement described above, after which the in-place behavior applies). Setting the argument back to `false` re-persists it in place without recreating the account.
* `master_uid` - (String) The ID of the user's primary account.
* `create_time` - (String) The time when the pair of static username and password was created. Unix timestamp, to millisecond level.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Static Account.
* `update` - (Defaults to 5 mins) Used when update the Static Account. Only the state behavior of `remove_sensitive_from_state` changes in place; the resource has no server-side update.
* `delete` - (Defaults to 5 mins) Used when delete the Static Account.

## Import

Amqp Static Account can be imported using the id, which consists of instance_id and access_key, e.g.

```shell
$terraform import alicloud_amqp_static_account.example <instance_id>:<access_key>
```

-> **NOTE:** The imported state carries no `secret_key` (the API never returns it), so the first apply of the resource's configuration — including the first apply that sets `remove_sensitive_from_state = true` — replaces the account once (DeleteAccount + CreateOrGetAccount, `password` regenerated) before the account is managed in place; see the notes above.
