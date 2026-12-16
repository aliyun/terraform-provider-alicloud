---
layout: "alicloud"
page_title: "Alibaba Cloud Service Activation Guide"
sidebar_current: "docs-alicloud-guide-alicloud-activation-guide"
description: |-
  Understand Alibaba Cloud service activation and enable services before running Terraform sample code.
---

# Activating Alibaba Cloud Services

On Alibaba Cloud, most services must be **activated** (also called *enabled* or *开通* on the China site)
for your account before you can create resources in them. This is an Alibaba Cloud-specific concept:
other cloud providers generally provision accounts with access to all services up front, so customers
new to Alibaba Cloud often run the sample code of a resource directly, only to receive an error that
does not obviously point to activation.

This guide explains what activation is, how to activate a service before running Terraform sample code,
and how to identify the errors caused by an inactive service.

## What Is Service Activation

Service activation is a one-time, account-level, and normally free action that switches on a product
for your account. It is separate from:

* **Registering an account** - activation happens after you sign up. If you have no account yet, see
  [Getting an Alibaba Cloud Account](/docs/providers/alicloud/guides/getting-account.html).
* **Authorization** - activation does not grant permissions. If the account that runs Terraform is a
  RAM user, it still needs RAM policies for the product. An authorization failure (typically `Forbidden`
  or `NoPermission`) is a different problem from a missing activation.
* **Billing** - activating a service does not automatically purchase anything, but it is not always
  free of charge. For most services, activation itself is free and billing starts only when resources
  are created. Some products, however, charge a base fee or require you to purchase a specification
  when you activate the service or initialize the first instance, for example WAF 3.0 (see the WAF
  entry in the table below) and some subscription- or package-based products. Check the billing
  information shown on the activation confirmation page of the specific product before you confirm.

Most services are activated automatically the first time you use them, but a number of services require
an explicit activation step, in which you read and agree to the terms of service in the console before
any resource or API call succeeds.

## Services That May Require Activation

There is no fixed list, and it changes as products evolve. The reliable way to tell is to open the
product page in the console: if the service has not been activated, the page shows an
**Activate Now** (China site: **立即开通** or **开通服务**) button instead of the product console.

Products that commonly require explicit activation include, for example:

| Product | Terraform resources |
| --- | --- |
| [Hologres](https://www.alibabacloud.com/product/hologres) | `alicloud_hologram_instance` and related |
| [Global Accelerator](https://www.alibabacloud.com/product/ga) | `alicloud_ga_*` |
| [Web Application Firewall (WAF)](https://www.alibabacloud.com/product/waf) | `alicloud_waf_*`, `alicloud_wafv3_*` |
| [PolarDB](https://www.alibabacloud.com/product/polardb) | `alicloud_polardb_*` |
| [Edge Security Acceleration (ESA)](https://www.alibabacloud.com/product/esa) | `alicloud_esa_*` |

-> **NOTE:** The table lists typical examples, not an exhaustive or guaranteed list. Always check the
product page of the service you are about to use.

## Activating a Service Before Running Sample Code

Before running the sample code of a resource, confirm that its service is activated:

1. Sign in to the [Alibaba Cloud console](https://home.console.alibabacloud.com/) with the same account
   (or the owner account of the RAM user) that Terraform authenticates as.
2. Open the product page, either from the console navigation or from the
   [product directory](https://www.alibabacloud.com/product).
3. If the page shows an activation button, click it, read the terms of service, and confirm.
   Activation of most services is free of charge, but some products, for example WAF 3.0 and some
   subscription- or package-based products, charge a base fee or require you to purchase a
   specification at activation. Review the billing details on the activation confirmation page before
   you confirm.
4. Re-run `terraform plan` or `terraform apply`.

-> **Warning:** China-site accounts and International-site accounts are separate accounts with separate
activation states. Activating a service on one site does not activate it on the other, and a few
products behave differently between sites. See
[Getting an Alibaba Cloud Account](/docs/providers/alicloud/guides/getting-account.html).

Activation is usually account-wide, but some services must be activated separately per region. If the
console asks you to select a region while activating, activate the regions you plan to deploy to.

## Identifying Activation Errors

If a service is not activated, the API calls that Terraform makes fail, and the error is surfaced by
Terraform during `terraform plan` or `terraform apply`. The exact error code and message differ from
product to product. Many of them explicitly state that the service has not been activated or purchased,
similar to:

```text
Error: Alibaba Cloud API Error
Code: <product-specific code>
Message: You have not activated the service. Please activate it in the console first.
```

On the China site the message may be in Chinese and contain the word `开通`. Not every product reports
a missing activation this clearly: some products return generic error codes that can also indicate
other account states. For example, OSS may return `UserDisable` when the service is not activated, but
also when the account is in arrears or the service has been disabled for the account. If the message
mentions activation, follow the steps in the previous section, then re-run the apply. If it does not,
do not judge from the message alone: open the product console to verify the activation status of the
service, confirm that Terraform authenticates as the intended account on the intended site, and check
that the region used by the sample code is supported. Then check for the more common causes:

* **Authorization errors** (`Forbidden`, `NoPermission`, `AccessDenied`) - the RAM identity lacks
  permissions for the API. Grant the required RAM policy instead of activating again.
* **Region or zone not available** (`InvalidRegionId`, `InvalidZoneId`) - the product is not available
  in the region of the sample code. Switch to a supported region.
* **Quota or limits** - the account is activated but has run out of quota. Request a quota increase.

For product-specific error codes, search the message and code in the
[Alibaba Cloud documentation](https://www.alibabacloud.com/help); on the China site, search the
documentation from the [China-site website](https://www.aliyun.com/). If the console for the product
opens normally and shows no activation prompt, the service is already activated, and the error has
another cause.
