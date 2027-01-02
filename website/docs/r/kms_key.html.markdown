---
subcategory: "KMS"
layout: "alicloud"
page_title: "Alicloud: alicloud_kms_key"
description: |-
  Provides a Alicloud KMS Key resource.
---

# alicloud_kms_key

Provides a KMS Key resource.

-> **NOTE:** Destroying this resource schedules key deletion; it does not wait for permanent deletion after the waiting period. Before destroying or replacing a key, configure `pending_window_in_days` (or the deprecated `deletion_window_in_days`). If deletion protection is enabled, first apply `deletion_protection = "Disabled"`. For details, see [ScheduleKeyDeletion](https://www.alibabacloud.com/help/en/kms/key-management-service/developer-reference/api-kms-2016-01-20-schedulekeydeletion).

For information about KMS Key and how to use it, see [What is Key](https://www.alibabacloud.com/help/en/kms/developer-reference/api-createkey).

-> **NOTE:** Available since v1.85.0.

## Example Usage

Basic Usage

This example requires an available default customer-managed key slot in the provider region. Each account can have one default customer-managed key per region. To create a key in an existing KMS instance, set `dkms_instance_id` and check that the instance has available key quota. See [Manage keys](https://www.alibabacloud.com/help/en/kms/key-management-service/user-guide/manage-keys-2).

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_kms_key&exampleId=88de40bc-6464-f764-767b-2c8f68796a3c60b3415b&activeTab=example&spm=docs.r.kms_key.0.88de40bc64&intl_lang=EN_US" target="_blank">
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

resource "alicloud_kms_key" "default" {
  description            = "Hello KMS"
  status                 = "Enabled"
  pending_window_in_days = 7
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_kms_key&spm=docs.r.kms_key.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `automatic_rotation` - (Optional, Computed, String) Specifies whether to enable automatic key rotation. Defaults to `Disabled`. Valid values: `Enabled`, `Disabled`. When both rotation aliases are configured, their values must be consistent: `Enabled` with `enable_automatic_rotation = true`, or `Disabled` with `enable_automatic_rotation = false`. While a key is disabled, the API can return `Suspended` or `Disabled`; the operational value is retained in state without producing a perpetual configuration difference, and the configured rotation policy is applied when the key is re-enabled.
* `enable_automatic_rotation` - (Optional, Computed, Bool, Available since v2.9.0) Specifies whether to enable automatic key rotation. Defaults to `false` when omitted during creation. When omitted for an existing key, the Provider preserves the current remote rotation setting and refresh populates state from the API. This boolean argument is sent as `EnableAutomaticRotation` to `CreateKey` and `UpdateRotationPolicy`. When both rotation aliases are configured, their values must be consistent. While the key is `Enabled`, `Enabled` produces `true` and `Disabled` produces `false`. While the key is `Disabled`, the Provider preserves the configured or previous boolean value so that disabling a key or deferring a rotation change does not clear its desired policy, while `automatic_rotation` retains the API value, including `Suspended` or `Disabled`. Rotation updates are deferred while the key is `Disabled`; they are sent only while at least one rotation argument remains declared in the configuration. On import without prior Boolean state, `Suspended` maps to `true` because it represents a paused enabled policy, while `Disabled` maps to `false`; set this argument explicitly after import when a different deferred policy is required.
* `deletion_protection` - (Optional, Computed, String, Available since v1.240.0) Specifies whether to enable deletion protection. Defaults to `Disabled`. Valid values: `Enabled`, `Disabled`.
* `deletion_protection_description` - (Optional, String, Available since v1.240.0) The description of deletion protection.

  -> **NOTE:** `deletion_protection_description` takes effect only if `deletion_protection` is set to `Enabled`.
* `description` - (Optional, String) The description of the key.
* `dkms_instance_id` - (Optional, ForceNew, Computed, String, Available since v1.183.0) The ID of the KMS instance. If specified, the key is created in the specified KMS instance; if omitted, a default key (master key) is created in the current region.

  -> **NOTE:** The two types of keys differ in capability: only keys in KMS instances support key policies (`policy`), and the valid values of `key_spec` and `rotation_interval` are determined by the key management type. For more information, see [CreateKey](https://www.alibabacloud.com/help/en/kms/developer-reference/api-createkey).
* `key_spec` - (Optional, ForceNew, Computed, String) The specification of the key. Defaults to `Aliyun_AES_256`. Valid values: `Aliyun_AES_256`, `Aliyun_AES_128`, `Aliyun_AES_192`, `Aliyun_SM4`, `RSA_2048`, `RSA_3072`, `EC_P256`, `EC_P256K`, `EC_SM2`.

  -> **NOTE:** The valid values vary based on the key management type. For keys in KMS instances, the supported specifications are determined by the instance type.
* `key_usage` - (Optional, Computed, ForceNew, String) The usage of the key. If omitted, KMS selects the default based on `key_spec`: `SIGN/VERIFY` for specifications that support signing, and `ENCRYPT/DECRYPT` otherwise. Valid values:
  - `ENCRYPT/DECRYPT`: Encrypts or decrypts data.
  - `SIGN/VERIFY`: Generates or verifies a digital signature.
* `key_storage_mechanism` - (Optional, ForceNew, String, Available since v2.9.0) The storage mechanism of a key created in a hardware KMS instance. Valid values: `HsmInternal`, `HsmEncryptedDatabase`. Defaults to `HsmInternal` for keys in hardware KMS instances. `HsmInternal` stores the key in the hardware security module and does not support rotation. With `HsmEncryptedDatabase`, symmetric keys support rotation and asymmetric keys do not. This argument takes effect only when `dkms_instance_id` identifies a hardware KMS instance and is sent only during creation. The Key APIs do not return this value.
* `origin` - (Optional, Computed, ForceNew, String) The key material origin. Defaults to `Aliyun_KMS`. This default is selected by KMS when the argument is omitted. Valid values: `Aliyun_KMS`, `EXTERNAL`. For `EXTERNAL`, separately import key material before using the key; the key initially has the `PendingImport` state. Importing key material is different from using `terraform import` to manage an existing key.
* `pending_window_in_days` - (Optional, Int) The waiting period before permanent key deletion, in days. Valid values: `7` to `366`. Configure this argument or the deprecated `deletion_window_in_days` before destroying or replacing the key; they conflict with each other and have no Provider default. This is a local deletion setting and is not recovered by import. During the waiting period, the key is in `PendingDeletion` and deletion can be cancelled through KMS. After permanent deletion, the key cannot be recovered.

  -> **NOTE:** From version 1.184.0, `pending_window_in_days` can be set to `366`.
* `policy` - (Optional, Computed, String, Available since v1.224.0) The content of the key policy. The value is in the JSON format. The value can be up to 32,768 bytes in length. For more details, see [How to use it](https://www.alibabacloud.com/help/en/kms/developer-reference/api-setkeypolicy).

  -> **NOTE:** This parameter takes effect only on keys in KMS instances (`dkms_instance_id` specified). Default keys do not support key policies, and this parameter does not take effect on them.
* `protection_level` - (Optional, ForceNew, String) The protection level of the key. Defaults to `SOFTWARE`. Valid values: `SOFTWARE`, `HSM`.

  -> **NOTE:** The default value does not take effect when `dkms_instance_id` is specified. In this case, this parameter is ignored and the instance type determines the protection level: keys in a software key management instance are `SOFTWARE`, and keys in a hardware key management instance are `HSM`. For keys whose actual protection level is `HSM` (such as hardware instance keys), explicitly set `protection_level` to `HSM`. Otherwise, the configuration (default `SOFTWARE`) never matches the actual level and Terraform forces key recreation on every apply.
* `rotation_interval` - (Optional, String) The period of automatic key rotation. The following units are supported: `d` (day), `h` (hour), `m` (minute), and `s` (second). For example, you can use either `7d` or `604800s` to specify a seven-day interval. While the key or automatic rotation is `Disabled`, interval changes and removal are deferred, and state retains only the interval returned by the API; the latest configured policy is applied when the key and automatic rotation are enabled. When `enable_automatic_rotation`, `automatic_rotation`, and `rotation_interval` are all omitted for an existing key, the Provider preserves the remote rotation policy and the interval returned by the API, and no removal difference is planned for them.

  -> **NOTE:** This parameter is required if `automatic_rotation` is set to `Enabled` or `enable_automatic_rotation` is set to `true`. Default keys support only a fixed period of 365 days. KMS-generated symmetric keys support a period of 7 to 365 days when stored in software or in an encrypted database for a hardware KMS instance. Automatic rotation is not supported for asymmetric keys, imported key material, or keys stored with `HsmInternal`.
* `status` - (Optional, Computed, String, Available since v1.123.1) The key status. Use `Enabled` or `Disabled` to enable or disable a key. If omitted, KMS determines the initial state: `Enabled` for KMS-generated key material, or `PendingImport` for `origin = "EXTERNAL"` until key material is imported.

  -> **NOTE:** Although the Provider accepts `PendingDeletion` as a configuration value, setting it does not schedule deletion. Use resource destruction with a configured deletion waiting period instead. The Provider treats a key already in `PendingDeletion` as absent. To manage it again, cancel deletion in KMS and re-import the key. `PendingImport` is a returned state, not a configurable `status` value; setting `Enabled` does not import key material.
* `tags` - (Optional, Map, Available since v1.207.0) A mapping of tags to assign to the resource.
* `deletion_window_in_days` - (Optional, Int, Deprecated since v1.85.0) Field `deletion_window_in_days` has been deprecated from provider version 1.85.0. Use `pending_window_in_days` instead. This argument conflicts with `pending_window_in_days`; one of them must be configured before destroying or replacing the key.
* `key_state` - (Deprecated since v1.123.1, String) Field `key_state` has been deprecated from provider version 1.123.1. New field `status` instead.
* `is_enabled` - (Optional, Bool, Deprecated since v1.85.0) Field `is_enabled` has been deprecated from provider version 1.85.0. New field `status` instead.

  -> **NOTE:** If you set the origin parameter to EXTERNAL or the key_spec parameter to an asymmetric CMK type, automatic key rotation is unavailable.

  -> **NOTE:** The default type of the CMK is `Aliyun_AES_256`. Only keys in KMS instances support `Aliyun_AES_128` and `Aliyun_AES_192`.

  -> **NOTE:** When the pre-deletion days elapses, the key is permanently deleted and cannot be recovered.

## Attributes Reference

* `id` - The resource ID in terraform of Key.
* `arn` - (String) The ARN of the key.
* `primary_key_version` - (String) The ID of the current primary key version of the symmetric CMK.
* `last_rotation_date` - (String) The time when the last rotation was performed.
* `next_rotation_date` - (String) The time when the next rotation will be performed.
* `material_expire_time` - (String) The time when the key material expires.
* `creator` - (String) The creator of the CMK.
* `creation_date` - (String) The time when the CMK was created.
* `delete_date` - (String) The time at which the CMK is scheduled for deletion.
* `payment_type` - (String, Available since v2.9.0) The payment type declared by the KMS Key CloudSpec resource. The current value is `PayAsYouGo`. No Key API accepts or returns this attribute; the Provider sets it from the resource-level `paidType` declaration rather than claiming an API readback.

## Timeouts

-> **NOTE:** Available since v1.224.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Key.
* `update` - (Defaults to 5 mins) Used when update the Key.
* `delete` - (Defaults to 5 mins) Used when delete the Key.

## Import

KMS Key can be imported using the id, e.g.

```shell
$ terraform import alicloud_kms_key.example <id>
```

Import does not populate `pending_window_in_days`, `deletion_window_in_days`, or `key_storage_mechanism`. Before destroying or replacing an imported key, set one of the deletion-window arguments in the configuration and apply it. Because `key_storage_mechanism` is a create-only `ForceNew` argument that the API does not return, adding it to the configuration of an imported key plans replacement; leave it unset when adopting an existing key without recreation.
