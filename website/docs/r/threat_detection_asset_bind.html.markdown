---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_asset_bind"
description: |-
  Provides a Alicloud Threat Detection Asset Bind resource.
---

# alicloud_threat_detection_asset_bind

Provides a Threat Detection Asset Bind resource.

Asset Binding Information.

For information about Threat Detection Asset Bind and how to use it, see [What is Asset Bind](https://next.api.alibabacloud.com/document/Sas/2018-12-03/UpdatePostPaidBindRel).

-> **NOTE:** Available since v1.247.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_threat_detection_asset_bind&exampleId=c4693264-7d1a-a90c-b23a-da27fc117fd786c79cba&activeTab=example&spm=docs.r.threat_detection_asset_bind.0.c46932647d&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_assets" "default" {
  machine_types = "ecs"
}

resource "alicloud_threat_detection_asset_bind" "default" {
  uuid         = data.alicloud_threat_detection_assets.default.assets.0.uuid
  auth_version = "5"
}
```

### Deleting `alicloud_threat_detection_asset_bind` or removing it from your configuration

Terraform cannot destroy resource `alicloud_threat_detection_asset_bind`. Terraform will remove this resource from the state file, however resources may remain.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_threat_detection_asset_bind&spm=docs.r.threat_detection_asset_bind.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auth_version` - (Optional, Int) Bind version.
* `update_if_necessary` - (Optional, Bool) Whether to forcibly upgrade the protection version of the bound asset. Defaults to `false`. When it is omitted at creation, the parameter is not sent and the API default (`false`) applies. For a flag-only update, where `update_if_necessary` changes but `auth_version` does not, setting it to `false` or removing it after it was set to `true` sends `false`; `Version` is sent only when `auth_version` is present in the raw configuration and is omitted otherwise. If only `auth_version` changes, a configured `true` is still sent; an unchanged `false` or an omitted argument does not send `true`. This parameter is not returned by the API, so after `terraform import` it has no configured value and is treated as `false` until it is configured again. Available since v2.9.0.
* `uuid` - (Optional, ForceNew, Computed, String) The first ID of the resource

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Asset Bind.
* `delete` - (Defaults to 5 mins) Used when delete the Asset Bind.
* `update` - (Defaults to 5 mins) Used when update the Asset Bind.

## Import

Threat Detection Asset Bind can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_asset_bind.example <id>
```
