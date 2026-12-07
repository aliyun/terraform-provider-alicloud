---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slb_ca_certificate"
sidebar_current: "docs-alicloud-resource-slb-ca-certificate"
description: |-
  Provides a Load Banlancer CA Certificate resource.
---

# alicloud_slb_ca_certificate

-> **NOTE:** Available since v1.21.0.

A Load Balancer CA Certificate is used by the listener of the protocol https.

For information about slb and how to use it, see [What is Server Load Balancer](https://www.alibabacloud.com/help/doc-detail/27539.htm).

For information about CA Certificate and how to use it, see [Configure CA Certificate](https://www.alibabacloud.com/help/doc-detail/85968.htm).

## Example Usage

* using CA certificate content

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_slb_ca_certificate&exampleId=ecd8639f-0e20-6099-1e2c-21fa2aeea4c507872863&activeTab=example&spm=docs.r.slb_ca_certificate.0.ecd8639f0e&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_slb_ca_certificate" "foo" {
  ca_certificate_name = "tf-exampleSlbCACertificate"
  ca_certificate      = "-----BEGIN CERTIFICATE-----\nMIIDqjCCApKgAwIBAgIUVb/BVEMwkWhkXYtaaiBwgbEN0HwwDQYJKoZIhvcNAQEL\nBQAwdTELMAkGA1UEBhMCQ04xEDAOBgNVBAgMB0JlaWppbmcxEDAOBgNVBAcMB0Jl\naWppbmcxEDAOBgNVBAoMB0V4YW1wbGUxEjAQBgNVBAsMCVRlcnJhZm9ybTEcMBoG\nA1UEAwwTc2xiLWNhLWV4YW1wbGUudGVzdDAeFw0yNjEyMDEwODIzMTRaFw0zNjEx\nMjgwODIzMTRaMHUxCzAJBgNVBAYTAkNOMRAwDgYDVQQIDAdCZWlqaW5nMRAwDgYD\nVQQHDAdCZWlqaW5nMRAwDgYDVQQKDAdFeGFtcGxlMRIwEAYDVQQLDAlUZXJyYWZv\ncm0xHDAaBgNVBAMME3NsYi1jYS1leGFtcGxlLnRlc3QwggEiMA0GCSqGSIb3DQEB\nAQUAA4IBDwAwggEKAoIBAQCj9ihos8jS1sidCihZO6DZHTPWbwp+vtrwCUA6nQZC\nSyuWhex1k/eCnpP2Z/LCoMy/+/RNWi7R4WH+sCLPs+bf9v1kLwXRxfCshzHjVzh9\n0LVfvFnGJ5Jx6eVZVtzojB+ux2NgsoT5CkXqwj+jGs0Le8v+nVk7fAl7VR+yqVaC\nuPhSJ/DPHX0D67Nt4B5DLk2uFcrRBPoAILZI9qIvRh1OFk8OjBt3lBuEX6abpOmD\njJ4+ZJPp6fWl0J239nPwz0jYywQQRSH4FLQItCYRi5kGnVdelhHwk7XBczFBlGAM\nsHAJbRIjAGsfUwMOsY9OOhG7OuS6Tebceu3Pyafzv4DtAgMBAAGjMjAwMB0GA1Ud\nDgQWBBQC5OzNL9oZz1H1cZGvyvHwYt6qxjAPBgNVHRMBAf8EBTADAQH/MA0GCSqG\nSIb3DQEBCwUAA4IBAQADaY9caDA6ya8LfHbQkTwDD4U3n0upxkRYQNNEQQuhHgr+\nMDJAudHfCCsotIRA8R4MPDqUYH2FDwp+dKH2V80/T1JkuKRAVXGYy1ZPLjaz3YPC\nskWtkSNMcUmfOfYHDNuczFhlwHSmVRX7EqyFxW7QcXr75MTxiNyxXOxZIhBxjx/y\nQ1moU5tk+xfxZHJA5p3cL/W00JW7sYSFCyIXes57g45lhiF9/1FoJWwcHdashqSO\nvRJJG9qwaOp++CKkC2ps0wG5rOh6Am2tfLXczwtxc96m1b3PBWFneJqklugIzkq6\n2GTBVOwcxJxxDV89MCOKumR650Z3LQNRwZgHYPZQ\n-----END CERTIFICATE-----"
}
```

* using CA certificate content with a heredoc

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_slb_ca_certificate&exampleId=1b9fd772-bb42-b2aa-fb8e-348f5bc67501d884a63d&activeTab=example&spm=docs.r.slb_ca_certificate.1.1b9fd772bb&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_slb_ca_certificate" "foo-heredoc" {
  ca_certificate_name = "tf-exampleSlbCACertificate"
  ca_certificate      = <<-EOF
    -----BEGIN CERTIFICATE-----
    MIIDqjCCApKgAwIBAgIUVb/BVEMwkWhkXYtaaiBwgbEN0HwwDQYJKoZIhvcNAQEL
    BQAwdTELMAkGA1UEBhMCQ04xEDAOBgNVBAgMB0JlaWppbmcxEDAOBgNVBAcMB0Jl
    aWppbmcxEDAOBgNVBAoMB0V4YW1wbGUxEjAQBgNVBAsMCVRlcnJhZm9ybTEcMBoG
    A1UEAwwTc2xiLWNhLWV4YW1wbGUudGVzdDAeFw0yNjEyMDEwODIzMTRaFw0zNjEx
    MjgwODIzMTRaMHUxCzAJBgNVBAYTAkNOMRAwDgYDVQQIDAdCZWlqaW5nMRAwDgYD
    VQQHDAdCZWlqaW5nMRAwDgYDVQQKDAdFeGFtcGxlMRIwEAYDVQQLDAlUZXJyYWZv
    cm0xHDAaBgNVBAMME3NsYi1jYS1leGFtcGxlLnRlc3QwggEiMA0GCSqGSIb3DQEB
    AQUAA4IBDwAwggEKAoIBAQCj9ihos8jS1sidCihZO6DZHTPWbwp+vtrwCUA6nQZC
    SyuWhex1k/eCnpP2Z/LCoMy/+/RNWi7R4WH+sCLPs+bf9v1kLwXRxfCshzHjVzh9
    0LVfvFnGJ5Jx6eVZVtzojB+ux2NgsoT5CkXqwj+jGs0Le8v+nVk7fAl7VR+yqVaC
    uPhSJ/DPHX0D67Nt4B5DLk2uFcrRBPoAILZI9qIvRh1OFk8OjBt3lBuEX6abpOmD
    jJ4+ZJPp6fWl0J239nPwz0jYywQQRSH4FLQItCYRi5kGnVdelhHwk7XBczFBlGAM
    sHAJbRIjAGsfUwMOsY9OOhG7OuS6Tebceu3Pyafzv4DtAgMBAAGjMjAwMB0GA1Ud
    DgQWBBQC5OzNL9oZz1H1cZGvyvHwYt6qxjAPBgNVHRMBAf8EBTADAQH/MA0GCSqG
    SIb3DQEBCwUAA4IBAQADaY9caDA6ya8LfHbQkTwDD4U3n0upxkRYQNNEQQuhHgr+
    MDJAudHfCCsotIRA8R4MPDqUYH2FDwp+dKH2V80/T1JkuKRAVXGYy1ZPLjaz3YPC
    skWtkSNMcUmfOfYHDNuczFhlwHSmVRX7EqyFxW7QcXr75MTxiNyxXOxZIhBxjx/y
    Q1moU5tk+xfxZHJA5p3cL/W00JW7sYSFCyIXes57g45lhiF9/1FoJWwcHdashqSO
    vRJJG9qwaOp++CKkC2ps0wG5rOh6Am2tfLXczwtxc96m1b3PBWFneJqklugIzkq6
    2GTBVOwcxJxxDV89MCOKumR650Z3LQNRwZgHYPZQ
    -----END CERTIFICATE-----
  EOF
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_slb_ca_certificate&spm=docs.r.slb_ca_certificate.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `ca_certificate_name` - (Optional, Computed, String, Available since v1.123.1) Name of the CA Certificate.
* `ca_certificate` - (Required, ForceNew, String) the content of the CA certificate.
* `resource_group_id` - (Optional, ForceNew, Computed, String, Available since v1.58.0) The Id of resource group which the `slb_ca` certificate belongs.
* `tags` - (Optional, Map, Available since v1.66.0) A mapping of tags to assign to the resource.
* `name` - (Deprecated, String) Field `name` has been deprecated from provider version 1.123.1. New field `ca_certificate_name` instead

## Attributes Reference

The following attributes are exported:

* `id` - The Id of CA Certificate .

## Timeouts

-> **NOTE:** Available since v1.123.1

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `delete` - (Defaults to 5 mins) Used when delete the SLB CA Certificate.

## Import

Server Load balancer CA Certificate can be imported using the id, e.g.

```shell
$ terraform import alicloud_slb_ca_certificate.example abc123456
```
