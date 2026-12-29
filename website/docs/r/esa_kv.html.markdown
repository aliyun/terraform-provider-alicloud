---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_kv"
description: |-
  Provides a Alicloud ESA Kv resource.
---

# alicloud_esa_kv

Provides a ESA Kv resource.

For information about ESA Kv and how to use it, see [What is Kv](https://next.api.alibabacloud.com/document/ESA/2024-09-10/PutKv).

-> **NOTE:** Available since v1.251.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_esa_kv&exampleId=cb271c28-3f51-69f5-a8dd-586c35fb7afd83436251&activeTab=example&spm=docs.r.esa_kv.0.cb271c283f&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_esa_kv_namespace" "default" {
  description  = "this is a example namespace."
  kv_namespace = "esa_kv_example_ns"
}

resource "alicloud_esa_kv" "default" {
  isbase         = "false"
  expiration_ttl = "360"
  value          = "example_value"
  expiration     = "1690"
  namespace      = alicloud_esa_kv_namespace.default.id
  key            = "example_key"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_esa_kv&spm=docs.r.esa_kv.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `expiration` - (Optional, Int) The time when the key-value pair expires, specified as a timestamp in seconds. The time cannot be earlier than the current time. If you specify both `expiration` and `expiration_ttl`, only `expiration_ttl` takes effect.
* `expiration_ttl` - (Optional, Int) The relative expiration time of the key-value pair. Unit: seconds. If you specify both `expiration` and `expiration_ttl`, only `expiration_ttl` takes effect.
* `isbase` - (Optional, Bool) Specifies whether `value` is Base64 encoded. Set this parameter to `true` when you store binary values, and Base64-encode `value`.
* `key` - (Required, ForceNew, String) kv
* `namespace` - (Required, ForceNew, String) The name specified when calling [CreatevNamespace](https://help.aliyun.com/document_detail/2850317.html).
* `url` - (Optional, String) The publicly accessible HTTP(S) URL of a JSON file that contains the key-value pair to store. Use this argument instead of `value` when the content exceeds 2 MB. Do not specify both `value` and `url`; if both are specified, the resource fails to create. When you specify `url`, the resource writes the data by calling [PutKvWithHighCapacity](https://www.alibabacloud.com/help/en/doc-detail/2850486.html), and the server downloads the file from the URL. In this mode, `expiration`, `expiration_ttl`, and `isbase` do not take effect. The JSON file must contain the `Namespace`, `Key`, and `Value` fields, for example, `{"Namespace":"<namespace>","Key":"<key>","Value":"<value>"}`.
* `value` - (Optional, Computed, Sensitive, String) The content of the key. This field is marked as sensitive and its value is masked in debug logs. If the content has more than 256 characters in length, the system displays the first 100 and the last 100 characters, and omits the middle part.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<namespace>:<key>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Kv.
* `delete` - (Defaults to 5 mins) Used when delete the Kv.
* `update` - (Defaults to 5 mins) Used when update the Kv.

## Import

ESA Kv can be imported using the id, which consists of namespace and key, e.g.

```shell
$ terraform import alicloud_esa_kv.example <namespace>:<key>
```
