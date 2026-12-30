---
subcategory: "Elastic IP Address (EIP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eip"
description: |-
  Provides a ECS EIP resource.
---

# alicloud_eip

Provides an elastic IP resource.

-> **DEPRECATED:**  This resource  has been deprecated from version `1.126.0`. Please use new resource [alicloud_eip_address](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/eip_address).

-> **NOTE:** The resource only supports to create `PostPaid PayByTraffic`  or `PrePaid PayByBandwidth` elastic IP for international account. Otherwise, you will happened error `COMMODITY.INVALID_COMPONENT`.
Your account is international if you can use it to login in [International Web Console](https://account.alibabacloud.com/login/login.htm).

-> **NOTE:** From version 1.10.1, this resource supports creating "PrePaid" EIP. In addition, it supports setting EIP name and description.

## Example Usage

```terraform
# Create a new EIP.
resource "alicloud_eip" "example" {
  bandwidth            = "10"
  internet_charge_type = "PayByBandwidth"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_eip&spm=docs.r.eip.example&intl_lang=EN_US)

## Module Support

You can use the existing [eip module](https://registry.terraform.io/modules/terraform-alicloud-modules/eip/alicloud)
to create several EIP instances and associate them with other resources one-click, like ECS instances, SLB, Nat Gateway and so on.

## Argument Reference

The following arguments are supported:

* `activity_id` - (Optional, String) The promotion code. This parameter is not required.
* `address_name` - (Optional, Computed, String) The EIP name.

  The name must be 1 to 128 characters in length and start with a letter, and can contain letters, digits, periods (.), underscores (\_), and hyphens (-).

* `allocation_id` - (Optional, ForceNew, Computed, String, Available since v1.225.1) The ID of the EIP instance.
* `auto_pay` - (Optional, Bool) Specifies whether to enable automatic payment. Defaults to `false`. Valid values:
  - `false`: The automatic payment is disabled. If you select this option, you must go to the Order Center to complete the payment after an order is generated.
  - `true`: The automatic payment is enabled. Payments are automatically complete after an order is generated.

* `bandwidth` - (Optional, Computed, String) The maximum bandwidth of the specified EIP. Unit: Mbit/s.
* `deletion_protection` - (Optional, Computed, Bool) Specifies whether to enable deletion protection. Valid values:
  - `true`: yes
  - `false`: no

* `description` - (Optional, Computed, String) The description of the EIP.

* `force_delete` - (Optional, Bool, Available since v2.9.0) Used to forcibly delete a `Subscription` instance. When set to `true`, the instance is converted to `PayAsYouGo` before deletion, which settles the remaining subscription period. Defaults to `false`.

* `high_definition_monitor_log_status` - (Optional, ForceNew, Computed, String) The status of fine-grained monitoring. Valid values:
  - `ON`
  - `OFF`

* `internet_charge_type` - (Optional, ForceNew, Computed, String) The metering method of the EIP. Defaults to `PayByBandwidth`. Valid values:
  - `PayByBandwidth`: pay-by-bandwidth.
  - `PayByTraffic`: pay-by-data-transfer.

* `ip_address` - (Optional, ForceNew, Computed, String) The IP address of the EIP. Supports a maximum of 50 EIPs.
* `isp` - (Optional, ForceNew, Computed, String) The line type. Defaults to `BGP`. Valid values: `BGP`, `BGP_PRO`, `ChinaTelecom`, `ChinaUnicom`, `ChinaMobile`, `ChinaTelecom_L2`, `ChinaUnicom_L2`, `ChinaMobile_L2`, `BGP_FinanceCloud`, `BGP_International`.
  - `BGP`: BGP (Multi-ISP) line
  - `BGP_PRO`: BGP (Multi-ISP) Pro line

* `log_project` - (Optional, String) The name of the Simple Log Service (SLS) project.
* `log_store` - (Optional, String) The name of the Logstore.
* `mode` - (Optional, Computed, String, Available since v1.225.1) The association mode. Defaults to `NAT`. Valid values:
  - `NAT`: NAT mode
  - `MULTI_BINDED`: multi-EIP-to-ENI mode
  - `BINDED`: cut-network interface controller mode

* `netmode` - (Optional, ForceNew, Computed, String) The network type. By default, this value is set to `public`, which specifies the public network type. Valid values: `public`.
* `payment_type` - (Optional, ForceNew, Computed, String) The billing method of the EIP. This parameter conflicts with `instance_charge_type`. Defaults to `PayAsYouGo`. Valid values: `Subscription`, `PayAsYouGo`, `PrePaid`, `PostPaid`.
  - `Subscription`: subscription
  - `PayAsYouGo`: pay-as-you-go

* `period` - (Optional, Int) Duration of purchase. When the value of `pricing_cycle` is `Month`, the value range of `period` is `1` to `9`. When the value of `pricing_cycle` is `Year`, the value range of `period` is `1` to `5`. If the value of the `payment_type` parameter is `Subscription`, this parameter is required. If the value of the `payment_type` parameter is `PayAsYouGo`, this parameter is left blank.
* `pricing_cycle` - (Optional, String) The billing cycle of the subscription EIP. Defaults to `Month`. Valid values:
  - `Month`
  - `Year`

* `public_ip_address_pool_id` - (Optional, ForceNew, String) The ID of the IP address pool. The EIP is allocated from the IP address pool.
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group to which you want to move the resource.
* `security_protection_types` - (Optional, ForceNew, List) Security protection level.
  - When the return is empty, the basic DDoS protection is specified.
  - When `antidos_enhanced` is returned, it indicates DDoS protection (enhanced version).
* `tags` - (Optional, Map) The tag of the resource
* `zone` - (Optional, ForceNew, Computed, String) The zone of the EIP.

The following arguments will be discarded. Please use new fields as soon as possible:

* `name` - (Deprecated since v1.126.0, String). Field `name` has been deprecated from provider version 1.126.0. New field `address_name` instead.
* `instance_charge_type` - (Deprecated since v1.126.0, String). Field `instance_charge_type` has been deprecated from provider version 1.126.0. New field `payment_type` instead. Valid values: `Subscription`, `PayAsYouGo`, `PrePaid`, `PostPaid`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The time when the EIP was created.
* `status` - (String) The state of the EIP.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 9 mins) Used when create the resource.
* `delete` - (Defaults to 9 mins) Used when delete the resource.
* `update` - (Defaults to 9 mins) Used when update the resource.

## Import

Elastic IP address can be imported using the id, e.g.

```shell
$ terraform import alicloud_eip_address.example eip-abc12345678
```
