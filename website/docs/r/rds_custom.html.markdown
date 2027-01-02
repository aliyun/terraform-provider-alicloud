---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_custom"
description: |-
  Provides a Alicloud RDS Custom resource.
---

# alicloud_rds_custom

Provides a RDS Custom resource.

RDS dedicated host for users.

For information about RDS Custom and how to use it, see [What is Custom](https://next.api.alibabacloud.com/document/Rds/2014-08-15/RunRCInstances).

-> **NOTE:** Available since v1.247.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_rds_custom&exampleId=7388d26a-1040-3267-d420-d727119fb608686878c5&activeTab=example&spm=docs.r.rds_custom.0.7388d26a10&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-beijing"
}

variable "vswtich-id" {
  default = "example_vswitch"
}

variable "vpc_name" {
  default = "beijing111"
}

variable "securitygroup_name" {
  default = "rds_custom_init_sg_cn_beijing"
}

variable "example_region_id" {
  default = "cn-beijing"
}

variable "description" {
  default = "ran_1-08_rccreatenodepool_api"
}

variable "example_zone_id" {
  default = "cn-beijing-h"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "vpcId" {
  vpc_name = var.vpc_name
}

resource "alicloud_vswitch" "vSwitchId" {
  vpc_id       = alicloud_vpc.vpcId.id
  zone_id      = var.example_zone_id
  vswitch_name = var.vswtich-id
  cidr_block   = "172.16.5.0/24"
}

resource "alicloud_security_group" "default" {
  vpc_id              = alicloud_vpc.vpcId.id
  security_group_name = var.securitygroup_name
}

resource "alicloud_ecs_key_pair" "KeyPairName" {
  key_pair_name = alicloud_vswitch.vSwitchId.id
}


resource "alicloud_rds_custom" "default" {
  amount              = "1"
  auto_renew          = false
  auto_use_coupon     = false
  period              = "1"
  auto_pay            = true
  instance_type       = "mysql.x2.large.9cm"
  user_data           = "#!/bin/sh\necho Hello Terraform"
  user_data_in_base64 = false
  data_disk {
    category          = "cloud_essd"
    size              = "50"
    performance_level = "PL1"
    encrypted         = true
  }
  status                        = "Running"
  security_group_ids            = ["${alicloud_security_group.default.id}"]
  io_optimized                  = "optimized"
  description                   = var.description
  key_pair_name                 = alicloud_ecs_key_pair.KeyPairName.id
  zone_id                       = var.example_zone_id
  instance_charge_type          = "Prepaid"
  internet_max_bandwidth_out    = "0"
  enable_jumbo_frame            = true
  deletion_protection           = false
  security_enhancement_strategy = "Active"
  period_unit                   = "Month"
  password                      = "jingyiTEST@123"
  system_disk {
    size              = "40"
    category          = "cloud_essd"
    performance_level = "PL1"
  }
  host_name     = "1743386110"
  create_mode   = "0"
  spot_strategy = "NoSpot"
  vswitch_id    = alicloud_vswitch.vSwitchId.id
  support_case  = "eni"
  dry_run       = false

  timeouts {
    create = "30m"
    delete = "60m"
  }
}
```

PostPaid Usage with Base64 user data

```terraform
variable "name" {
  default = "terraform-example-postpaid"
}

provider "alicloud" {
  region = "cn-beijing"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.128.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-beijing-i"
  vswitch_name = var.name
  cidr_block   = "10.128.1.0/24"
}

resource "alicloud_security_group" "default" {
  vpc_id              = alicloud_vpc.default.id
  security_group_name = var.name
}

resource "alicloud_rds_custom" "postpaid" {
  description          = var.name
  instance_charge_type = "PostPaid"
  instance_type        = "mysql.x2.large.9cm"
  instance_name        = var.name
  vswitch_id           = alicloud_vswitch.default.id
  security_group_ids   = [alicloud_security_group.default.id]
  zone_id              = "cn-beijing-i"
  auto_pay             = true
  auto_use_coupon      = false
  amount               = 1
  create_mode          = "0"
  host_name            = "tf-example-rds-custom"
  password             = "jingyiTEST@123"
  period_unit          = "Month"
  spot_strategy        = "NoSpot"
  enable_jumbo_frame   = true
  deletion_protection  = false
  user_data            = "IyEvYmluL3NoCmVjaG8gSGVsbG8gVGVycmFmb3Jt"
  user_data_in_base64  = true
  reboot               = false
  reboot_when_finished = true

  system_disk {
    category          = "cloud_essd"
    size              = "40"
    performance_level = "PL1"
  }

  data_disk {
    category          = "cloud_essd"
    performance_level = "PL0"
    size              = 20
    device            = "/dev/xvdb"
    encrypted         = false
  }

  data_disk {
    category          = "cloud_essd"
    performance_level = "PL0"
    size              = 50
    device            = "/dev/xvdc"
    encrypted         = true
  }

  timeouts {
    create = "60m"
    update = "30m"
    delete = "60m"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_rds_custom&spm=docs.r.rds_custom.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `amount` - (Optional, Int) Specifies the number of RDS Custom instances to create. This parameter applies only when creating multiple RDS Custom instances at once.
Defaults to `1`. Valid values: `1` to `5`.

-> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `auto_pay` - (Optional, Bool) Specifies whether to enable automatic payment. Defaults to `true`. Valid values:
  - `true`: Enable automatic payment. You must ensure that your account balance is sufficient.
  - `false`: Generate an order without charging your account.

  -> **NOTE:**  If your payment method has insufficient funds, you can set the AutoPay parameter to false. In this case, an unpaid order is generated, and you can log on to the RDS console to complete the payment manually.

  -> **NOTE:** This parameter only takes effect when other resource properties are also modified. Changing this parameter alone will not trigger a resource update.

* `auto_renew` - (Optional, Bool) Specifies whether the instance is automatically renewed. This parameter applies only when you create a subscription instance. Valid values:
  - `true`: Enable auto-renewal.
  - `false`: Disable auto-renewal.

  -> **NOTE:**  * If you purchase the instance on a monthly basis, the auto-renewal period is one month.

  -> **NOTE:**  * If you purchase the instance on an annual basis, the auto-renewal period is one year.

  -> **NOTE:** This parameter is only evaluated during resource creation and update. Modifying it in isolation will not trigger any action.

* `auto_use_coupon` - (Optional, Bool, Available since v2.9.0) Specifies whether to automatically use a coupon. Valid values: `true` (default) and `false`. This parameter is used when creating an instance or changing its specification. Changing it alone does not trigger an update, and it is not returned by the read API.
* `create_mode` - (Optional, String) Specifies whether the instance can be added to an ACK cluster. When this parameter is set to `1`, the created instance can be added to an ACK cluster by using the `AttachRCInstances` API operation, enabling efficient management of containerized applications. Defaults to `0`.
  - `1`: Yes.
  - `0`: No.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `deletion_protection` - (Optional, Computed, Bool, Available since v2.9.0) Specifies whether to enable deletion protection. Valid values: `true` and `false` (default). It can be changed in place. Delete automatically disables protection before releasing the instance; the same behavior also applies during replacement.
* `data_disk` - (Optional, ForceNew, Computed, List) List of data disks.   See [`data_disk`](#data_disk) below.
* `deployment_set_id` - (Optional, ForceNew, String) Deployment set ID.
* `description` - (Optional, Computed, String) The instance description. It must be 2 to 256 characters in length and cannot start with http:// or https://.
* `direction` - (Optional, String) The instance specification change type. Defaults to `Up`. Valid values:

  -> **NOTE:**  You do not need to specify this parameter because the system can automatically determine whether to upgrade or downgrade the instance. If you choose to specify it, follow the rules below:
  - `Up`: Upgrade the instance specification. Ensure that your account has sufficient balance.
  - `Down`: Downgrade the instance specification. Set Direction=Down when the instance type specified by InstanceType is lower than the current instance type.

  -> **NOTE:** This parameter only takes effect when other resource properties are also modified. Changing this parameter alone will not trigger a resource update.

* `dry_run` - (Optional, Bool) Specifies whether to perform a dry run of the instance creation request. Defaults to `false`. Valid values:
  - `true`: performs a dry run without creating the instance. The system checks the request parameters, request format, service limits, and available inventory.
  - `false`: sends the actual request and creates the instance if all checks pass.

  -> **NOTE:** This parameter only takes effect when other resource properties are also modified. Changing this parameter alone will not trigger a resource update.

* `enable_jumbo_frame` - (Optional, Computed, Bool, Available since v2.9.0) Specifies whether to enable Jumbo Frame. Valid values: `true` and `false` (default). It can be changed in place on supported instance types in `Running` or `Stopped` status.
* `force` - (Optional, Bool) Specifies whether to forcibly release a running PostPaid instance. Defaults to `false`. Valid values:
  - `true`: Force release.
  - `false`: Do not force release.

  -> **NOTE:** This parameter configures deletion behavior and is only evaluated when Terraform attempts to destroy the resource. PostPaid instances are released through `DeleteRCInstances`; PrePaid instances are instead refunded through BssOpenApi `RefundInstance` with immediate release. Changes to this parameter during updates are stored but have no immediate effect.

* `force_stop` - (Optional, Bool) Specifies whether to force shut down the instance. Defaults to `false`. Valid values:
  - `true`: Force shut down.
  - `false`: Shut down normally.

  -> **NOTE:** This parameter only takes effect when other resource properties are also modified. Changing this parameter alone will not trigger a resource update.

* `host_name` - (Optional, String) The hostname of the instance.

  -> **NOTE:** This parameter is only evaluated during resource creation and update. Modifying it in isolation will not trigger any action.

* `image_id` - (Optional, String) The ID of the image used by the instance.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `instance_charge_type` - (Optional, String) The billing method. Valid values:
  - `Prepaid`: subscription.
  - `Postpaid`: pay-as-you-go.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `instance_name` - (Optional, Computed, String, Available since v1.279.0) The name must be 2 to 128 characters in length, start with a letter or Chinese character, and can contain letters, Chinese characters, digits, periods (.), underscores (_), colons (:), or hyphens (-). By default, the instance name is the same as the InstanceId. When creating multiple RdsCustom instances, you can specify sequential instance names in batches by using square brackets ([]) and commas (,). For more information, see [Create an RDS Custom instance](https://help.aliyun.com/zh/rds/apsaradb-rds-for-mysql/create-an-rds-custom-instance?spm=a2c4g.11186623.0.0.36ef7288jg7aZD#00481f9ba381u).
* `instance_type` - (Required, String) The target instance type for configuration changes. For the list of instance types supported by RDS Custom instances, see [RDS Custom Instance Types](https://help.aliyun.com/document_detail/2844823.html).
* `internet_charge_type` - (Optional, String) Reserved parameter. Not supported currently.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `internet_max_bandwidth_out` - (Optional, Int) The maximum outbound public bandwidth for Custom for SQL Server, measured in Mbit/s.
Defaults to `0`. Valid values: `0` to `1024`.

-> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `io_optimized` - (Optional, String) This parameter is reserved and currently unsupported.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `key_pair_name` - (Optional, String) The name of the key pair. Only a single key pair name is supported.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `password` - (Optional, String) The account password for the instance. It must be 8 to 30 characters in length and contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters. Supported special characters include: `()~!@#$%^&*-_+=|{}[]:;',.?/`.

  -> **NOTE:** This parameter is only evaluated during resource creation and update. Modifying it in isolation will not trigger any action.

* `period` - (Optional, Int) The subscription duration of the resource. Defaults to `1`.

  -> **NOTE:** This parameter is only evaluated during resource creation and update. Modifying it in isolation will not trigger any action.

* `period_unit` - (Optional, String) The unit of subscription duration for the subscription billing method. Defaults to `Month`. Valid values:
  - `Year`: Year
  - `Month`: Month

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `private_ip_address` - (Optional, ForceNew, Computed, String, Available since v1.279.0) The private IP address of the instance. When assigning a private IP address to an ECS instance in a Virtual Private Cloud (VPC), you must select an available IP address from the CIDR block of the specified vSwitch (VSwitchId).
* `promotion_code` - (Optional, String, Available since v2.9.0) The coupon code. It is used when creating an instance or changing its specification. Changing it alone does not trigger an update, and it is not returned by the read API.
* `reboot` - (Optional, Bool, Available since v2.9.0) Specifies whether to reboot the instance through `ModifyRCInstanceAttribute`. Valid values: `true` and `false` (default). Set it to `true` to trigger an in-place reboot; it is not returned by the read API.
* `reboot_time` - (Optional, String, Available since v2.9.0) The scheduled reboot time in UTC, formatted as `yyyy-MM-ddTHH:mmZ`. When `reboot_when_finished` is `false` and the instance is `Running`, this parameter is required and must be within the next 48 hours. It is used only when changing the instance specification and is not returned by the read API. After the modification is accepted, the provider does not wait for the old specification to change immediately. Until the scheduled reboot, state retains the target `instance_type` so that the accepted schedule is not submitted again; the new specification takes effect at the scheduled reboot.
* `reboot_when_finished` - (Optional, Bool, Available since v2.9.0) Specifies whether to reboot immediately after the specification change. Valid values: `true` (default) and `false`. It is used only when changing the instance specification and is not returned by the read API.
* `resource_group_id` - (Optional, Computed, String) The resource group ID. You can call ListResourceGroups to obtain it.
* `security_enhancement_strategy` - (Optional, String) This is a reserved parameter and is not currently supported.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `security_group_ids` - (Optional, ForceNew, List) The ID of the security group to which the instance belongs. Instances in the same security group can access each other. The maximum number of instances that a security group can contain depends on the security group type. For more information, see the "Security groups" section in [Limits](https://help.aliyun.com/document_detail/25412.html).

  -> **NOTE:**  The SecurityGroupId determines the network type of the instance. For example, if the specified security group uses the Virtual Private Cloud (VPC) network type, the instance is of the VPC type and you must also specify the VSwitchId parameter.

* `spot_strategy` - (Optional, String, Available since v1.252.0) The spot strategy for pay-as-you-go instances. This parameter takes effect only when `InstanceChargeType` is set to `PostPaid`. Valid values:
  - `NoSpot`: A regular pay-as-you-go instance.
  - `SpotAsPriceGo`: The system automatically bids based on the current market price.

Defaults to `NoSpot`.

-> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `status` - (Optional, Computed, String) The status of the instance. Valid values:
  - `Pending`: The instance is being created.
  - `Running`: The instance is running.
  - `Starting`: The instance is starting.
  - `Stopping`: The instance is stopping.
  - `Stopped`: The instance is stopped.
* `support_case` - (Optional, String, Available since v1.252.0) The deployment type of RDS Custom. Valid values:
  - `eni`: Dual ENI.
  - `edge`: Edge node pool.
  - `share`: VPC.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `system_disk` - (Optional, ForceNew, List) The system disk specification. See [`system_disk`](#system_disk) below.

  -> **NOTE:** Since v1.279.0, `system_disk` is treated as a ForceNew field. Any change to this field, including its nested `category` and `size` values, will force replacement of the `alicloud_rds_custom` resource.

* `tags` - (Optional, Map) Details of the queried instances and their tags.
* `user_data` - (Optional, Computed, ForceNew, Sensitive, String, Available since v2.9.0) The instance user data. By default, provide plain text; when `user_data_in_base64` is `true`, provide a Base64-encoded string. Changing the decoded content replaces the instance. The read API always returns Base64. State retains the decoded plain text when `user_data_in_base64` is `false`, or the Base64 value when it is `true`. Configuration and state are compared by their decoded content, so equivalent values do not produce a diff while real content changes remain visible. Do not include passwords, private keys or other secrets in plain text.
* `user_data_in_base64` - (Optional, Bool, Available since v2.9.0) Specifies whether `user_data` is already Base64-encoded. Valid values: `true` and `false` (default). This flag is not returned by the read API. Changing only the input mode while preserving the decoded content does not replace the instance. Keeping the same literal value while changing its meaning does produce a content diff. Import verification ignores this flag because the API cannot preserve the original input mode; a following plan may update the local flag without forcing replacement when the decoded content is equivalent.
* `vswitch_id` - (Required, ForceNew, String) The virtual switch ID of the target instance. If you are creating a VPC-type RDS Custom instance, you must specify the virtual switch ID, and the security group and virtual switch must belong to the same Virtual Private Cloud (VPC).

  -> **NOTE:**  If you specify the VSwitchId parameter, the ZoneId parameter you set must match the zone where the virtual switch is located. Alternatively, you can omit the ZoneId parameter, and the system will automatically select the zone of the specified virtual switch.

* `zone_id` - (Optional, ForceNew, Computed, String) The zone ID of the instance. You can call DescribeZones to obtain the list of available zones.

  -> **NOTE:**  If you specify the VSwitchId parameter, the specified ZoneId must match the zone where the vSwitch is located. Alternatively, you can omit ZoneId, and the system will automatically select the zone of the specified vSwitch.

* `create_extra_param` - (Optional, String, Available since v1.252.0) Reserved parameters are not supported.

---

### `data_disk`

The data_disk supports the following:

* `category` - (Optional, ForceNew, String) The type of data disk. Defaults to `cloud_essd`. Valid values:
  - `cloud_efficiency`: Ultra disk.
  - `cloud_ssd`: SSD cloud disk.
  - `cloud_essd`: ESSD cloud disk.
  - `cloud_auto`: High-performance cloud disk.
* `performance_level` - (Optional, ForceNew, String) The performance level for an ESSD cloud disk. For information about performance differences among ESSD cloud disks, see [ESSD cloud disks](https://help.aliyun.com/document_detail/2859916.html). Defaults to `PL1`. Valid values:
  - `PL0`
  - `PL1`
  - `PL2`
  - `PL3`.
* `size` - (Optional, Computed, ForceNew, Int) The size of the data disk, in GiB. When `snapshot_id` is set and the service expands the disk to the snapshot-derived size, Read preserves the configured size to avoid a spurious replacement. Any subsequent configured size change, including a decrease, forces replacement. Valid values:
  - `cloud_efficiency`: 20 to 32,768.
  - `cloud_ssd`: 20 to 32,768.
  - `cloud_auto`: 1 to 65,536.
  - `cloud_essd`: The valid range depends on the value of **DataDisk.PerformanceLevel**.
  - `PL0`: 1 to 65,536.
  - `PL1`: 20 to 65,536.
  - `PL2`: 461 to 65,536.
  - `PL3`: 1,261 to 65,536.
* `device` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The data disk mount point, such as `/dev/xvdb`. This parameter is used only for full-machine images.
* `encrypted` - (Optional, ForceNew, Computed, Bool, Available since v2.9.0) Specifies whether to encrypt the data disk. Valid values: `true` and `false` (default).
* `snapshot_id` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The snapshot used to create the data disk. If the snapshot is larger than `size`, the created disk uses the snapshot size; otherwise, it uses `size`.

---

### `system_disk`

The system_disk supports the following:

* `category` - (Optional, ForceNew, Computed, String) The system disk category. Defaults to `cloud_essd`. Valid values:
  - `cloud_efficiency`: ultra disk.
  - `cloud_ssd`: standard SSD.
  - `cloud_essd`: ESSD.
  - `cloud_auto`: high-performance cloud disk.
* `performance_level` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The performance level for an ESSD system disk. Valid values: `PL0`, `PL1` (default), `PL2` and `PL3`.
* `size` - (Optional, ForceNew, String) The size of the system disk, in GiB. The value must be greater than or equal to the size of the image specified by the `ImageId` parameter.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `region_id` - (String) The region ID.
* `system_disk_id` - (String) The ID of the system disk attached to the Custom instance.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Custom.
* `delete` - (Defaults to 5 mins) Used when delete the Custom.
* `update` - (Defaults to 7 mins) Used when update the Custom.

## Import

RDS Custom can be imported using the id, e.g.

```shell
$ terraform import alicloud_rds_custom.example <instance_id>
```
