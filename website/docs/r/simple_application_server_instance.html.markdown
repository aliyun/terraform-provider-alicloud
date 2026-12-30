---
subcategory: "Simple Application Server"
layout: "alicloud"
page_title: "Alicloud: alicloud_simple_application_server_instance"
description: |-
  Provides a Alicloud Simple Application Server Instance resource.
---

# alicloud_simple_application_server_instance

Provides a Simple Application Server Instance resource.

For information about Simple Application Server Instance and how to use it, see [What is Instance](https://www.alibabacloud.com/help/doc-detail/190440.htm).

-> **NOTE:** Available since v1.135.0.

-> **NOTE:** Destroying a `Subscription` instance fails with an error since v2.1.0. To destroy it, set `force_delete = true` to unsubscribe the instance automatically before deletion (available since v2.9.0), or unsubscribe it in the Alibaba Cloud console. To remove the instance from the state only, run `terraform state rm`.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_simple_application_server_instance&exampleId=e8653110-c705-9b88-ae31-9f257ba9092308ccdc5a&activeTab=example&spm=docs.r.simple_application_server_instance.0.e8653110c7&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "tf_example"
}

data "alicloud_simple_application_server_images" "default" {
  platform = "Linux"
}
data "alicloud_simple_application_server_plans" "default" {
  platform = "Linux"
}

resource "alicloud_simple_application_server_instance" "default" {
  payment_type   = "Subscription"
  plan_id        = data.alicloud_simple_application_server_plans.default.plans.0.id
  instance_name  = var.name
  image_id       = data.alicloud_simple_application_server_images.default.images.0.id
  period         = 1
  data_disk_size = 100
  force_delete   = true
}
```

### Deleting `alicloud_simple_application_server_instance` or removing it from your configuration

The `alicloud_simple_application_server_instance` resource allows you to manage `payment_type = "Subscription"` instance, but Terraform cannot destroy it unless `force_delete` is set to `true`.
When `force_delete` is `true`, destroying the resource unsubscribes the instance through the BSS refund API and releases it. The unsubscribe operation is irreversible and requires the account to have the BSS refund permission (it is only available to direct-sale accounts).

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_simple_application_server_instance&spm=docs.r.simple_application_server_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auto_renew` - (Optional, Bool) Specifies whether to enable auto-renewal. Unit: months. Valid values: `true` and `false`.
* `auto_renew_period` - (Optional, Int) The auto renew period. Valid values: `1`,`3`, `6`, `12`, `24`, `36`.

  -> **NOTE:** The attribute `auto_renew` is valid when the attribute is `true`.
* `data_disk_size` - (Optional, Int) The size of the data disk. Unit: GB. Valid values: `0` to `16380`.
* `force_delete` - (Optional, Bool, Available since v2.9.0) Used to forcibly delete a `Subscription` instance. When set to `true`, the instance is unsubscribed and released before deletion, which settles the remaining subscription period. Defaults to `false`.
* `image_id` - (Required, String) The ID of the image.  You can use the `alicloud_simple_application_server_images` to query the available images in the specified region. The value must be an integral multiple of 20.
* `instance_name` - (Optional, String) The name of the simple application server.
* `password` - (Optional, String) The password of the simple application server. The password must be 8 to 30 characters in length. It must contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters. Special characters include: `( ) ~ ! @ # $ % ^ & * - + = | { } [ ] : ; < > , . ? /`.
* `payment_type` - (Optional, ForceNew, Computed, String) The paymen type of the resource. Valid values: `Subscription`.
* `period` - (Required, Int) The period. Unit: months. Valid values: `1`,`3`, `6`, `12`, `24`, `36`. This parameter is not returned by the API and must be manually configured after import.
* `plan_id` - (Required, String) The ID of the plan. You can use the `alicloud_simple_application_server_plans`  to query all the plans provided by Simple Application Server in the specified region.
* `status` - (Optional, Computed, String) The status of the simple application server. Valid values: `Resetting`, `Running`, `Stopped`.

  -> **NOTE:** `Upgrading` is an intermediate state during a plan upgrade, not a configurable target value. Changing only `status` does not initiate an upgrade; change `plan_id` to upgrade the instance plan.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Instance.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Instance.
* `delete` - (Defaults to 5 mins) Used when delete the Instance.
* `update` - (Defaults to 5 mins) Used when update the Instance.

## Import

Simple Application Server Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_simple_application_server_instance.example <id>
```
