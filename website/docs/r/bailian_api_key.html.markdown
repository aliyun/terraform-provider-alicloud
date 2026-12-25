---
subcategory: "Bailian (Model Studio)"
layout: "alicloud"
page_title: "Alicloud: alicloud_bailian_api_key"
description: |-
  Provides a Bailian (Model Studio) API key resource.
---

# alicloud_bailian_api_key

Provides a Bailian (Model Studio) API key resource. The plaintext `api_key_value` is sensitive: it is captured at create and reset time and preserved across refresh, because GetApiKey and ListApiKeys only return a masked value.

For information about Model Studio API key and how to use it, see [Manage API keys](https://www.alibabacloud.com/help/en/model-studio/developer-reference/api-modelstudio-2026-02-10-createapikey).

-> **NOTE:** Available since v2.7.0. The Model Studio control-plane APIs are available in `cn-beijing` and `ap-southeast-1`.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-beijing"
}

variable "name" {
  default = "terraform-example-apikey"
}

resource "alicloud_bailian_workspace" "default" {
  workspace_name = var.name
  service_site   = "global"
}

resource "alicloud_bailian_api_key" "default" {
  workspace_id      = alicloud_bailian_workspace.default.id
  description       = var.name
  auth_type         = "Custom"
  access_ips        = ["10.0.0.0/8"]
  allow_all_models  = false
  accessible_models = ["qwen-plus"]
}
```

## Argument Reference

The following arguments are supported:

* `workspace_id` - (Optional, ForceNew, String) The workspace id. If omitted, the key belongs to the default workspace and the effective workspace id is exported in the state. Changing this creates a new key; removing it from the configuration keeps the current workspace.
* `description` - (Optional, String) The description of the API key. Up to 200 characters. Clear it by removing the attribute from the configuration; an explicitly empty string is rejected at plan time because the read-back maps a cleared description to null, so it could never converge.
* `auth_type` - (Optional, String) The auth scope. Defaults to `All`. Valid values: `All` (all permissions) and `Custom` (custom permissions).
* `access_ips` - (Optional, List of String) The IP access whitelist. Each entry is an IPv4, IPv6 or CIDR. When `auth_type` is `Custom` and this is omitted, the service defaults to `0.0.0.0/0` and `::/0` (all open). An explicitly empty list is rejected at plan time: the wire format drops empty entries (indistinguishable from omitting the attribute), and the service's full-replace semantics would then open the whitelist to the all-open default. There is no deny-all representation; to restore the default, remove the attribute.
* `accessible_models` - (Optional, List of String) The list of accessible models. Only effective when `allow_all_models` is false. An explicitly empty list is rejected at plan time (the wire format drops empty entries and the service also rejects an empty list with a 400); keep `allow_all_models` at its default true to grant no specific models, or list at least one model.
* `allow_all_models` - (Optional, Bool) Whether to allow access to all models with inference permission in the workspace. Default true. When false, `accessible_models` takes effect.
* `disabled` - (Optional, Bool) Whether the API key is disabled. Default false (enabled). Setting this to true disables the key; false enables it. The service rejects description, auth, and rotation updates on a disabled key, so an apply that keeps the key disabled while changing those fields temporarily enables it for the duration of the update and re-disables it afterwards; the key is usable only inside that apply window.
* `force_reset` - (Optional, Bool) Set to true to reset (rotate) the `api_key_value`. A change from false/absent to true triggers exactly one rotation during the update; keeping it true does not rotate again. Set it back to false and then true again for another rotation. The service rejects a reset on a disabled key, so rotating a disabled key temporarily enables it for the duration of the update. The applied value always matches the planned value. If a later step of the same update fails after the rotation, the new plaintext is still persisted (partial state), so a retry continues the remaining steps without rotating the key again.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of the API key. It is the API key id.
* `api_key_value` - The plaintext API key value. Sensitive. Captured at create and reset; GetApiKey returns a masked value so refresh keeps the captured plaintext. Rotating via `force_reset` changes the value, so the plan shows it as known-after-apply on every update.
* `created_by` - The creator of the API key.
* `gmt_create` - The creation time of the API key (Unix timestamp in milliseconds).
* `workspace_name` - The name of the workspace the key belongs to.

## Import

Bailian API key can be imported using the id, e.g.

```shell
terraform import alicloud_bailian_api_key.example <api_key_id>
```
