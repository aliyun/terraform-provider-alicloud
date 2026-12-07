---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_dns_instance"
sidebar_current: "docs-alicloud-resource-dns-instance"
description: |-
  Provides a Alicloud DNS Instance resource.
---

# alicloud_dns_instance

Create an DNS Instance resource.

-> **DEPRECATED:** This resource has been renamed to [alicloud_alidns_instance](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/alidns_instance) from version 1.95.0.

-> **NOTE:** Available since v1.80.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_dns_instance" "this" {
  dns_security   = "no"
  domain_numbers = "2"
  period         = 1
  renew_period   = 1
  renewal_status = "ManualRenewal"
  version_code   = "version_personal"
}

```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_dns_instance&spm=docs.r.dns_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `payment_type` - (Optional, ForceNew, String) The billing method of the DNS instance. Valid values: `Subscription`. Default value: `Subscription`.
* `dns_security` - (Required, ForceNew, String) DNS security level. Valid values: `no`, `basic`, `advanced`.
* `domain_numbers` - (Required, ForceNew, String) Number of domain names bound.
* `period` - (Optional, Int) Creating a pre-paid instance, it must be set, the unit is month, please enter an integer multiple of 12 for annually paid products.
* `renew_period` - (Optional, ForceNew, Int) Automatic renewal period, the unit is month. When setting RenewalStatus to AutoRenewal, it must be set.
* `renewal_status` - (Optional, ForceNew, Computed, String) Automatic renewal status. Valid values: `AutoRenewal`, `ManualRenewal`, default to `ManualRenewal`.
* `version_code` - (Required, ForceNew, String) Paid package version. Valid values: `version_personal`, `version_enterprise_basic`, `version_enterprise_advanced`.

## Attributes Reference

* `id` - ID of the DNS instance.
* `version_name` - (String) Paid package version name.

## Import

DNS instance be imported using the id, e.g.

```shell
$ terraform import alicloud_dns_instance.example dns-cn-v0h1ldjhfff
```
