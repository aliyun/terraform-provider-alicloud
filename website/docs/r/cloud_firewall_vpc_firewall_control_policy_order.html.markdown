---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_vpc_firewall_control_policy_order"
description: |-
  Provides a Alicloud Cloud Firewall Vpc Firewall Control Policy Order resource.
---

# alicloud_cloud_firewall_vpc_firewall_control_policy_order

Provides a Cloud Firewall Vpc Firewall Control Policy Order resource.

ACL priority of the VPC border firewall.

For information about Cloud Firewall Vpc Firewall Control Policy Order and how to use it, see [What is Vpc Firewall Control Policy Order](https://next.api.alibabacloud.com/document/Cloudfw/2017-12-07/ModifyVpcFirewallControlPolicyPosition).

-> **NOTE:** Available since v1.276.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cloud_firewall_vpc_firewall_control_policy_order&exampleId=1d7fea9f-1658-b079-a96c-077faf875b17d987a475&activeTab=example&spm=docs.r.cloud_firewall_vpc_firewall_control_policy_order.0.1d7fea9f16&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy" "default" {
  order            = "-1"
  destination      = "127.0.0.2/32"
  application_name = "ANY"
  description      = "example_value"
  source_type      = "net"
  dest_port        = "80/88"
  acl_action       = "accept"
  lang             = "zh"
  destination_type = "net"
  source           = "127.0.0.1/32"
  dest_port_type   = "port"
  proto            = "TCP"
  release          = true
  vpc_firewall_id  = alicloud_cen_instance.default.id
  lifecycle {
    ignore_changes = [order]
  }
}

resource "alicloud_cloud_firewall_vpc_firewall_control_policy_order" "default" {
  order           = "1"
  vpc_firewall_id = alicloud_cen_instance.default.id
  lang            = "zh"
  acl_uuid        = split(":", alicloud_cloud_firewall_vpc_firewall_control_policy.default.id)[1]
}
```

### Deleting `alicloud_cloud_firewall_vpc_firewall_control_policy_order` or removing it from your configuration

Terraform cannot destroy resource `alicloud_cloud_firewall_vpc_firewall_control_policy_order`. Terraform will remove this resource from the state file, however resources may remain.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cloud_firewall_vpc_firewall_control_policy_order&spm=docs.r.cloud_firewall_vpc_firewall_control_policy_order.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `acl_uuid` - (Optional, ForceNew, Computed, String) The unique identifier ID of the access control policy.
  When modifying an access control policy, you must provide its unique identifier ID. You can obtain this ID by calling the [DescribeVpcFirewallControlPolicy](https://help.aliyun.com/document_detail/159758.html) API. This argument must be specified when creating the resource, and it is required when `old_order` is specified.
* `lang` - (Optional, String) The language type used for requests and responses.

  Valid values:
  - `zh`: Chinese
  - `en`: English

  -> **NOTE:** This parameter is only evaluated during resource creation and update. Modifying it in isolation will not trigger any action. It is not read back into the resource state, so `terraform import` does not restore it; keep it in your configuration.

* `old_order` - (Optional, Deprecated, String) The original priority of the access control policy before modification. This argument is sent as the `OldOrder` request parameter. Available since v2.9.0.

  -> **NOTE:** `old_order` is deprecated. Use `acl_uuid` to identify the target access control policy. This argument is sent during resource creation and when `order` changes; modifying or removing `old_order` alone does not trigger any request. It is not read back into the resource state, so `terraform import` does not restore it and it must remain in the configuration.

* `order` - (Required, String) The new priority of the access control policy after modification.

  -> **NOTE:**  For the valid range of the new priority, see the [API for querying the effective priority range](https://help.aliyun.com/document_detail/474145.html).

* `vpc_firewall_id` - (Required, ForceNew, String) The ID of the access control policy group for the VPC border firewall. You can obtain this ID by calling the [DescribeVpcFirewallAclGroupList](https://help.aliyun.com/document_detail/159760.html) API.

    Valid values:
  - When the VPC border firewall protects Cloud Enterprise Network (CEN), the policy group ID is the CEN instance ID.

  Example: cen-ervw0g12b5jbw*\*\*\*
  - When the VPC border firewall protects Express Connect, the policy group ID is the VPC border firewall instance ID.

  Example: vfw-a42bbb7b887148c9*\*\*\*.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is formulated as `<vpc_firewall_id>:<acl_uuid>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Vpc Firewall Control Policy Order.
* `delete` - (Defaults to 5 mins) Used when delete the Vpc Firewall Control Policy Order.
* `update` - (Defaults to 5 mins) Used when update the Vpc Firewall Control Policy Order.

## Import

Cloud Firewall Vpc Firewall Control Policy Order can be imported using the id, which consists of vpc_firewall_id and acl_uuid, e.g.

```shell
$ terraform import alicloud_cloud_firewall_vpc_firewall_control_policy_order.example <vpc_firewall_id>:<acl_uuid>
```
