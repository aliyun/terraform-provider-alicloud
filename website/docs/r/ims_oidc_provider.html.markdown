---
subcategory: "IMS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ims_oidc_provider"
description: |-
  Provides a Alicloud IMS Oidc Provider resource.
---

# alicloud_ims_oidc_provider

Provides a IMS Oidc Provider resource.

OpenID Connect Provider.

For information about IMS Oidc Provider and how to use it, see [What is Oidc Provider](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ims-2019-08-15-createoidcprovider).

-> **NOTE:** Available since v1.210.0.

-> **NOTE:** The `fingerprints` value in the example below is a historical sample and does not match the current certificate of `https://oauth.aliyun.com`. `fingerprints` is the SHA-1 verification fingerprint of a CA certificate in the issuer's current HTTPS certificate chain, and the value changes whenever the issuer rotates its certificate. Replace it with the fingerprint of the issuer's current certificate before running `terraform apply`; otherwise the OIDC identity provider is not created and the API returns `EntityNotExist.OIDCDiscovery.Fingerprint`.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ims_oidc_provider&exampleId=abc2abcb-cdd3-2451-c9f0-58155748ebecc4587a83&activeTab=example&spm=docs.r.ims_oidc_provider.0.abc2abcbcd&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

variable "oidc_provider_name" {
  default = "amp-resource-example-oidc-provider"
}

resource "alicloud_ims_oidc_provider" "default" {
  fingerprints = [
    "0BBFAB97059595E8D1EC48E89EB8657C0E5AAE71"
  ]
  issuance_limit_time = "12"
  oidc_provider_name  = "tfaccims89018"
  client_ids = [
    "123",
    "456"
  ]
  description = var.oidc_provider_name
  issuer_url  = "https://oauth.aliyun.com"
}
```

The `fingerprints` value in this example is a historical sample. Before you run `terraform apply`, replace it with the SHA-1 fingerprint of a CA certificate in the issuer's current HTTPS certificate chain; otherwise the OIDC identity provider is not created and the API returns `EntityNotExist.OIDCDiscovery.Fingerprint`. See the note at the top of this page and the `fingerprints` argument reference below for how to obtain and rotate the fingerprint.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ims_oidc_provider&spm=docs.r.ims_oidc_provider.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `client_ids` - (Optional, Set) Client ID.
* `description` - (Optional, String) Description of OIDC identity provider.
* `fingerprints` - (Optional, Set) The authentication fingerprint of the HTTPS CA certificate. Each fingerprint is the SHA-1 digest of a CA certificate in the issuer's current HTTPS certificate chain (for example, the trust anchor). An OIDC identity provider can have at most 5 fingerprints, and the last remaining fingerprint cannot be deleted. Obtain a fingerprint by inspecting the issuer endpoint: run `openssl s_client -connect <issuer-host>:443 -servername <issuer-host> -showcerts` to print the certificate chain; if it prints multiple certificate blocks, take the last block, save it as a certificate file (for example `certificate.crt`), and compute its fingerprint with `openssl x509 -in certificate.crt -fingerprint -sha1 -noout`; then remove the colons and convert the result to upper case (the API accepts only letters and digits). The RAM console can also calculate the fingerprint automatically; compare its result with the locally computed value. To rotate the issuer certificate, add the new certificate's fingerprint first and keep the old fingerprint for at least one day; then rotate the IdP certificate, confirm that STS tokens can still be obtained with the new certificate, and finally remove the old fingerprint.
* `issuance_limit_time` - (Optional, Computed, Int) The earliest time when an external IdP is allowed to issue an ID Token. If the iat field in the ID Token is greater than the current time, the request is rejected.
Unit: hours. Value range: 1~168.
* `issuer_url` - (Required, ForceNew, String) The issuer URL of the OIDC identity provider.
* `oidc_provider_name` - (Required, ForceNew, String) The name of the OIDC identity provider.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `arn` - (String) ARN of OIDC identity provider.
* `create_time` - (String) Creation Time (UTC time).

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Oidc Provider.
* `delete` - (Defaults to 5 mins) Used when delete the Oidc Provider.
* `update` - (Defaults to 5 mins) Used when update the Oidc Provider.

## Import

IMS Oidc Provider can be imported using the id, e.g.

```shell
$ terraform import alicloud_ims_oidc_provider.example <id>
```
