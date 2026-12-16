---
subcategory: "Eflo"
layout: "alicloud"
page_title: "Alicloud: alicloud_eflo_node"
description: |-
  Provides a Alicloud Eflo Node resource.
---

# alicloud_eflo_node

Provides a Eflo Node resource.

Large computing node.

For information about Eflo Node and how to use it, see [What is Node](https://next.api.alibabacloud.com/document/BssOpenApi/2017-12-14/CreateInstance).

-> **NOTE:** Available since v1.246.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_eflo_node&exampleId=d6e955f9-0d71-9455-eab8-db13de440d08b01ee2b6&activeTab=example&spm=docs.r.eflo_node.0.d6e955f90d&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
# Before executing this example, you need to confirm with the product team whether the resources are sufficient or you will get an error message with "Failure to check order before create instance"
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_eflo_node" "default" {
  period         = "36"
  discount_level = "36"
  billing_cycle  = "1month"
  classify       = "gpuserver"
  zone           = "cn-hangzhou-b"
  product_form   = "instance"
  payment_ratio  = "0"
  hpn_zone       = "B1"
  server_arch    = "bmserver"
  machine_type   = "efg1.nvga1n"
  stage_num      = "36"
  renewal_status = "AutoRenewal"
  renew_period   = "36"
  status         = "Unused"
}
```

Creating a PayAsYouGo eflo node
<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_eflo_node&exampleId=c7a78e81-3b3b-8b48-df8c-216206f8d1f9fe457282&activeTab=example&spm=docs.r.eflo_node.1.c7a78e813b&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_eflo_node" "payasyougo" {
  machine_type   = "efg1.nvga8n"
  payment_type   = "PayAsYouGo"
  hpn_zone       = "A1"
  product_form   = "instance"
  renewal_status = "ManualRenewal"
  zone           = "cn-wulanchabu-a"
  tags = {
    From = "Terraform"
  }
  # status = "Unused"
  cluster_id     = "i11922307xxxxxxx"
  node_group_id  = "i1254705xxxxxxxx"
  hostname       = "terraform-example"
  login_password = "xxxxxxxx"
  data_disk {
    size              = 120
    category          = "cloud_essd"
    performance_level = "PL0"
  }
  data_disk {
    size              = 120
    category          = "cloud_essd"
    performance_level = "PL1"
  }

  ip_allocation_policy {
    machine_type_policy {
      machine_type = "efg1.nvga8n"

      bonds {
        subnet = "subnet-x1xxx"
        name   = "example01"
      }
      bonds {
        subnet = "subnet-xxxx"
        name   = "example02"
      }
      bonds {
        subnet = "subnet-xxxx"
        name   = "example03"
      }
      bonds {
        subnet = "subnet-xxxx"
        name   = "example04"
      }
      bonds {
        subnet = "subnet-xxxx"
        name   = "example05"
      }
    }
  }
}
```

### Deleting `alicloud_eflo_node` or removing it from your configuration

The `alicloud_eflo_node` resource allows you to manage  `payment_type = "Subscription"`  instance, but Terraform cannot destroy it.
Deleting the subscription resource or removing it from your configuration will remove it from your state file and management, but will not destroy the Instance.
You can resume managing the subscription instance via the AlibabaCloud Console.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_eflo_node&spm=docs.r.eflo_node.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `install_pai` - (Optional, Bool) Whether to buy PAI. default value `false`.
* `billing_cycle` - (Optional, String) Billing cycle

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `classify` - (Optional, String) Classification

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `cluster_id` - (Optional, Computed, String, Available since v1.265.0) Cluster id
* `computing_server` - (Optional, ForceNew, Computed, Deprecated since v1.265.0, String) Node Model. This parameter conflicts with `machine_type`.
* `discount_level` - (Optional, String) Offer Information

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `hostname` - (Optional, Computed, String, Available since v1.265.0) Host name
* `hpn_zone` - (Optional, ForceNew, String) Cluster Number
* `ip_allocation_policy` - (Optional, List, Available since v1.265.0) IP address combination policy: only one policy type can be selected for each policy, and multiple policies can be combined. See [`ip_allocation_policy`](#ip_allocation_policy) below.
* `login_password` - (Optional, Sensitive, String, Available since v1.265.0) Login Password
* `machine_type` - (Optional, ForceNew, Computed, String, Available since v1.261.0) Model
* `node_group_id` - (Optional, Computed, String, Available since v1.265.0) node group id
* `node_type` - (Optional, Computed, String, Available since v1.265.0) The node type. Supported values:
  - `zeroLeni-ebs`: EBS node specification `zeroLeni-ebs`.
  - `ebs-enhanced`: Enhanced EBS node specification.
  - `cpfs-enhanced`: Enhanced CPFS node specification.
  - `zeroLeni-cpfs`: CPFS node specification `zeroLeni-cpfs`.
* `payment_ratio` - (Optional, String) Down payment ratio

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `payment_type` - (Optional, ForceNew, Computed, String, Available since v1.261.0) The payment method of the node. Value range: Subscription: fixed fee installment; PayAsYouGo: pay by volume. Valid values: `Subscription`, `PayAsYouGo`.
The default is Subscription.
* `period` - (Optional, Int) Prepaid cycle. The unit is Month, please enter an integer multiple of 12 for the annual payment product.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `product_form` - (Optional, String) Form

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `renew_period` - (Optional, Int) Automatic renewal period, in months. Valid values: `1`, `2`, `3`, `6`, `12`.

  -> **NOTE:**  When setting `RenewalStatus` to `AutoRenewal`, it must be set.
* `renewal_status` - (Optional, String) Automatic renewal status, value:
  - `AutoRenewal`: automatic renewal.
  - `ManualRenewal`: manual renewal.

The default ManualRenewal.

* `resource_group_id` - (Optional, Computed, String) The ID of the resource group
* `server_arch` - (Optional, String) Architecture

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `stage_num` - (Optional, String) Number of stages

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `status` - (Optional, Computed, String) The status of the resource. Valid values: `Unused`, `Using`.
* `tags` - (Optional, Map) The tag of the resource
* `user_data` - (Optional, Computed, String, Available since v1.265.0) The custom executable shell script of the node. It must be Base64-encoded, and the original data cannot exceed 16 KB. For example, `ZWNobyBoZWxsbyBlY3Mh` is the Base64 encoding of `echo hello ecs!`.
* `vswitch_id` - (Optional, Computed, String, Available since v1.265.0) Switch ID
* `vpc_id` - (Optional, Computed, String, Available since v1.265.0) VPC ID
* `zone` - (Optional, ForceNew, String) Availability Zone
* `data_disk` - (Optional, Computed, List, Available since v1.265.0) The data disk of the cloud disk to be attached to the node. See [`data_disk`](#data_disk) below.

---

### `data_disk`

The data_disk supports the following:

* `category` - (Optional, String) Data disk type
* `performance_level` - (Optional, String) Performance level
* `size` - (Optional, Int) Data disk size

---

### `ip_allocation_policy`

The ip_allocation_policy supports the following:

* `bond_policy` - (Optional, List, Available since v1.265.0) Specify the cluster subnet ID based on the bond name See [`bond_policy`](#ip_allocation_policy-bond_policy) below.
* `machine_type_policy` - (Optional, List, Available since v1.265.0) Model Assignment Policy See [`machine_type_policy`](#ip_allocation_policy-machine_type_policy) below.
* `node_policy` - (Optional, List, Available since v1.265.0) Node allocation policy See [`node_policy`](#ip_allocation_policy-node_policy) below.

---

### `ip_allocation_policy-bond_policy`

The ip_allocation_policy-bond_policy supports the following:

* `bond_default_subnet` - (Optional, String, Available since v1.265.0) Default bond cluster subnet
* `bonds` - (Optional, List, Available since v1.265.0) Bond information See [`bonds`](#ip_allocation_policy-bond_policy-bonds) below.

---

### `ip_allocation_policy-machine_type_policy`

The ip_allocation_policy-machine_type_policy supports the following:

* `bonds` - (Optional, List, Available since v1.265.0) Bond information See [`bonds`](#ip_allocation_policy-machine_type_policy-bonds) below.
* `machine_type` - (Optional, String, Available since v1.265.0) Model

---

### `ip_allocation_policy-node_policy`

The ip_allocation_policy-node_policy supports the following:

* `bonds` - (Optional, List, Available since v1.265.0) Bond information See [`bonds`](#ip_allocation_policy-node_policy-bonds) below.
* `hostname` - (Optional, String, Available since v1.265.0) Host name
* `node_id` - (Optional, String, Available since v1.265.0) Node ID

---

### `ip_allocation_policy-node_policy-bonds`

The ip_allocation_policy-node_policy-bonds supports the following:

* `name` - (Optional, String, Available since v1.265.0) Bond Name
* `subnet` - (Optional, String, Available since v1.265.0) IP source cluster subnet

---

### `ip_allocation_policy-machine_type_policy-bonds`

The ip_allocation_policy-machine_type_policy-bonds supports the following:

* `name` - (Optional, String, Available since v1.265.0) Bond Name
* `subnet` - (Optional, String, Available since v1.265.0) IP source cluster subnet

---

### `ip_allocation_policy-bond_policy-bonds`

The ip_allocation_policy-bond_policy-bonds supports the following:

* `name` - (Optional, String, Available since v1.265.0) Bond Name
* `subnet` - (Optional, String, Available since v1.265.0) IP source cluster subnet

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the resource
* `region_id` - (String) The region ID of the resource

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when create the Node.
* `delete` - (Defaults to 5 mins) Used when delete the Node.
* `update` - (Defaults to 30 mins) Used when update the Node.

## Import

Eflo Node can be imported using the id, e.g.

```shell
$ terraform import alicloud_eflo_node.example <id>
```
