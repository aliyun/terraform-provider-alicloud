---
subcategory: "Container Registry (CR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cr_ee_instance"
description: |-
  Provides a Alicloud CR Instance resource.
---

# alicloud_cr_ee_instance

Provides a CR Instance resource.

For information about Container Registry Instance and how to use it, see [What is Container Registry](https://www.alibabacloud.com/help/en/acr/product-overview/what-is-container-registry).

For information about CR Instance and how to use it, see [What is Instance](https://www.alibabacloud.com/help/en/doc-detail/208144.htm).

-> **NOTE:** Available since v1.124.0.

-> **NOTE:** International site only support `Basic` and `Advance` instance types.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cr_ee_instance&exampleId=7a94e38d-39e7-a9e3-cd8f-db1c63e7641008f432f8&activeTab=example&spm=docs.r.cr_ee_instance.0.7a94e38d39&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

resource "random_integer" "default" {
  min = 10000000
  max = 99999999
}

resource "alicloud_cr_ee_instance" "default" {
  payment_type   = "Subscription"
  period         = 1
  renew_period   = 1
  renewal_status = "AutoRenewal"
  instance_type  = "Advanced"
  instance_name  = "${var.name}-${random_integer.default.result}"
  tags = {
    Created = "TF"
    For     = "Test"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cr_ee_instance&spm=docs.r.cr_ee_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `custom_oss_bucket` - (Optional, String) Custom OSS Bucket name

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `default_oss_bucket` - (Optional, String, Available since v1.235.0) Whether to use the default OSS Bucket. Valid values:
  - `true`: Use the default OSS Bucket.
  - `false`: Use a custom OSS Bucket.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `image_scanner` - (Optional, String, Available since v1.235.0) The security scan engine used by the Enterprise Edition of Container Image Service. Valid values:
  - `ACR`: Uses the Trivy scan engine provided by default.
  - `SAS`: uses the enhanced cloud security scan engine.
  - `DISABLE`: Disables the image security scan engine.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `instance_name` - (Required, ForceNew, String) InstanceName
* `instance_type` - (Required, String) The Value configuration of the Group 1 attribute of Container Mirror Service Enterprise Edition. Valid values:
  - `Basic`: Basic instance
  - `Standard`: Standard instance
  - `Advanced`: Advanced Edition Instance
  - `Economy`: Economy instance

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `namespace_quota` - (Optional, Int, Available since v1.268.0) The number of additional namespaces to purchase. The value is an integral multiple of `5`.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `password` - (Optional, Sensitive, String) Login password, 8-32 digits, must contain at least two letters, symbols, or numbers
* `payment_type` - (Required, ForceNew, String) Payment type, value:
  - `Subscription`: Prepaid.
  - `PayAsYouGo`
* `period` - (Optional, Int) Prepaid cycle. The unit is Monthly, please enter an integer multiple of 12 for annual paid products.

  -> **NOTE:**  must be set when creating a prepaid instance.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `renew_period` - (Optional, Int) Automatic renewal cycle, in months. Updating it in place calls SetRenewal when `renewal_status` is `AutoRenewal`; it is ignored for `ManualRenewal`.

  -> **NOTE:**  When `RenewalStatus` is set to `AutoRenewal`, it must be set.

  -> **NOTE:**  The value is also Computed: when omitted from the configuration, the observed renewal cycle is kept as-is (no renewal change is planned), instead of being treated as zero.

* `renewal_status` - (Optional, Computed, String) Automatic renewal status, updated in place via SetRenewal. Valid values:
  - `AutoRenewal`: automatic renewal.
  - `ManualRenewal`: manual renewal.

  Default ManualRenewal.
* `repo_quota` - (Optional, Int, Available since v1.268.0) The number of additional repositories to purchase. The value is an integral multiple of `1000`.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `resource_group_id` - (Optional, Computed, String, Available since v1.235.0) The ID of the resource group
* `tags` - (Optional, Map, Available since v1.288.0) A mapping of tags to assign to the resource.
* `vpc_quota` - (Optional, Int, Available since v1.268.0) The number of VPC access controls.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

The following arguments will be discarded. Please use new fields as soon as possible:

* `created_time` - (Deprecated since v1.235.0, String). Field `created_time` has been deprecated from provider version 1.235.0. New field `create_time` instead.
* `kms_encrypted_password` - (Optional, String, Available since v1.132.0) An KMS encrypts password used to an instance. If the `password` is filled in, this field will be ignored.
* `kms_encryption_context` - (Optional, MapString, Available since v1.132.0) An KMS encryption context used to decrypt `kms_encrypted_password` before creating or updating instance with `kms_encrypted_password`. See [Encryption Context](https://www.alibabacloud.com/help/doc-detail/42975.htm). It is valid when `kms_encrypted_password` is set.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the resource
* `end_time` - (String) Expiration Time
* `instance_endpoints` - (Available since v1.240.0) Instance Network Access Endpoint List
* `region_id` - (String) RegionId
* `status` - (String) Instance Status

---

### `instance_endpoints`

The instance_endpoints supports the following attributes:

* `acl_enable` - (Bool, Available since v2.3.0) Whether ACL is enabled for the endpoint. It is only returned for the `internet` endpoint type.
* `acl_entries` - (List, Available since v2.3.0) The ACL entries of the endpoint. It is only returned after the ACL is configured.
* `domains` - Domain List
* `enable` - (Bool) enable
* `endpoint_type` - (String) Network Access Endpoint Type
* `linked_vpcs` - (List, Available since v2.3.0) The VPCs linked to the endpoint.
* `status` - (String, Available since v2.3.0) The status of the endpoint, e.g. `RUNNING`. It may be empty for newly created instances.

---

### `instance_endpoints-acl_entries`

The acl_entries supports the following attributes:

* `entry` - (String) The ACL entry, e.g. an IP address or CIDR block.

---

### `instance_endpoints-domains`

The domains supports the following attributes:

* `domain` - (String) Domain
* `type` - (String) Domain Type

---

### `instance_endpoints-linked_vpcs`

The linked_vpcs supports the following attributes:

* `vpc_id` - (String) The ID of the linked VPC.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 6 mins) Used when create the Instance.
* `delete` - (Defaults to 5 mins) Used when delete the Instance.
* `update` - (Defaults to 5 mins) Used when update the Instance.

## Import

CR Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_cr_ee_instance.example <id>
```
