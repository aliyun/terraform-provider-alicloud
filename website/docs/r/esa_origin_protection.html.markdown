---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_origin_protection"
description: |-
  Provides a Alicloud ESA Origin Protection resource.
---

# alicloud_esa_origin_protection

Provides a ESA Origin Protection resource.

For information about ESA Origin Protection and how to use it, see [What is Origin Protection](https://next.api.alibabacloud.com/document/ESA/2024-09-10/CreateOriginProtection).

-> **NOTE:** Available since v1.256.0.

-> **NOTE:** `auto_confirm_ip_list` and `origin_converge` cannot both be set to `on`. The Provider rejects this combination with a `FunctionArgConflict.OriginProtection` diagnostic during planning when both values are known, and again before Create or Update requests when final values are available.

-> **NOTE:** After an ambiguous Create failure, the Provider reconciles the remote protection and adopts the SiteId when it observes `on`; an ambiguous 5xx or transport outcome is not replayed. An already dispatched Create request and any ambiguous outcome are reconciled for up to 30 seconds beyond the create deadline. If a delayed response or recovery read confirms the protection within that window, the Provider uses the remaining settlement budget to finish the configured trailing Update and Read before returning; it never starts another Create for the same ambiguous outcome. The API does not provide an operation token, so if another actor concurrently changes the Site to `on` during this window, that change is indistinguishable from the Provider's own request and the SiteId is also adopted. Manage each Site with only one Terraform configuration, or use `terraform import` to take ownership explicitly.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_esa_origin_protection&exampleId=19722de5-6c6f-2c8f-a4f8-d985bd346a7c59875725&activeTab=example&spm=docs.r.esa_origin_protection.0.19722de56c&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example"
}

resource "alicloud_esa_rate_plan_instance" "example" {
  type         = "NS"
  auto_renew   = false
  period       = 1
  payment_type = "Subscription"
  coverage     = "overseas"
  plan_name    = "basic"
  auto_pay     = true
}

resource "alicloud_esa_site" "default" {
  site_name    = "tf-example-${alicloud_esa_rate_plan_instance.example.id}.com"
  instance_id  = alicloud_esa_rate_plan_instance.example.id
  coverage     = "overseas"
  access_type  = "NS"
  flatten_mode = "flatten_at_root"
}


resource "alicloud_esa_origin_protection" "default" {
  origin_converge      = "off"
  auto_confirm_ip_list = "on"
  site_id              = alicloud_esa_site.default.id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_esa_origin_protection&spm=docs.r.esa_origin_protection.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auto_confirm_ip_list` - (Optional, Computed, String, Available since v2.8.0) Specifies whether to automatically enable the latest origin IP list. Defaults to `off`. Valid values:

  - `on`
  - `off`

  If you remove this attribute from the configuration, the last value returned by the API is retained.
* `origin_converge` - (Optional, Computed, String) The IP convergence status. Valid values:

  - `on`
  - `off`

  If you remove this attribute from the configuration, the last value returned by the API is retained.
* `site_id` - (Required, ForceNew, String) Site Id. Must be a positive integer (`>= 1`).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Origin Protection.
* `delete` - (Defaults to 5 mins) Used when delete the Origin Protection.
* `read` - (Defaults to 5 mins, Available since v2.9.0) Used when read the Origin Protection.
* `update` - (Defaults to 5 mins) Used when update the Origin Protection.

## Import

ESA Origin Protection can be imported using the id, e.g.

```shell
$ terraform import alicloud_esa_origin_protection.example <id>
```
