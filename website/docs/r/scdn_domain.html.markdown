---
subcategory: "SCDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_scdn_domain"
sidebar_current: "docs-alicloud-resource-scdn-domain"
description: |-
  Provides a Alicloud SCDN Domain resource.
---

# alicloud_scdn_domain

Provides a SCDN Domain resource.

For information about SCDN Domain and how to use it, see [What is Domain](https://www.alibabacloud.com/help/doc-detail/63672.html).

-> **NOTE:** Available since v1.131.0.

-> **NOTE:** Alibaba Cloud SCDN has stopped new customer purchases from January 26, 2023, and you can choose to buy Alibaba Cloud DCDN products with more comprehensive acceleration and protection capabilities. If you are already a SCDN customer, you can submit a work order at any time to apply for a smooth migration to Alibaba Cloud DCDN products. In the future, we will provide better acceleration and security protection services in Alibaba Cloud DCDN, thank you for your understanding and cooperation.

-> **DEPRECATED:**  This resource has been [deprecated](https://www.aliyun.com/product/scdn) from version `1.219.0`.

## Example Usage

Basic Usage

```terraform
resource "alicloud_scdn_domain" "example" {
  domain_name = "my-Domain"
  sources {
    content  = "xxx.aliyuncs.com"
    enabled  = "online"
    port     = 80
    priority = "20"
    type     = "oss"
  }
}

```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_scdn_domain&spm=docs.r.scdn_domain.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `biz_name` - (Optional, Deprecated, String) Attribute perm has been deprecated and suggest removing it from your template. Valid values: `download`, `image`, `scdn`, `video`.
* `cert_infos` - (Optional) Certificate Information. See [`cert_infos`](#cert_infos) below for details.
* `check_url` - (Optional, String) The health check url.
* `domain_name` - (Required, ForceNew, String) The name of domain.
* `force_set` - (Optional, String) Whether to set certificate forcibly.
* `resource_group_id` - (Optional, Computed, String) The resource group id.
* `sources` - (Required) The Origin Server Information. See [`sources`](#sources) below for details.
* `status` - (Optional, Computed, String) The status of the resource. Valid values: `offline`, `online`.

---

### `sources`

The `sources` block supports the following:

* `content` - (Required, String) The Back-to-Source Address.
* `enabled` - (Optional, Computed, String) The source status. Valid values: `online`, `offline`.
* `port` - (Required, Int) Port.
* `priority` - (Required, String) Priority.
* `type` - (Required, String) The Origin Server Type. Valid values:
  * `ipaddr`: IP Source Station.
  * `domain`: the Domain Name.
  * `oss`: OSS Bucket as a Source Station.

---

### `cert_infos`

The `cert_infos` block supports the following:

* `cert_name` - (Optional, String) The certificate name when HTTPS is enabled.
* `cert_type` - (Optional, String) Certificate Type. Valid values:
  * `upload`: Certificate.
  * `cas`: Certificate Authority Certificate.
  * `free`: Free Certificate.
* `ssl_pri` - (Optional, Sensitive, String) Private Key. Required when uploading a certificate.
* `ssl_protocol` - (Optional, String) Whether to enable SSL certificate. Valid values: `on`, `off`.
* `ssl_pub` - (Optional, String) The public key when HTTPS is enabled.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Domain. Its value is same as `domain_name`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 11 mins) Used when create the Domain.
* `delete` - (Defaults to 1 mins) Used when delete the Domain.
* `update` - (Defaults to 11 mins) Used when update the Domain.

## Import

SCDN Domain can be imported using the id, e.g.

```shell
$ terraform import alicloud_scdn_domain.example <domain_name>
```
