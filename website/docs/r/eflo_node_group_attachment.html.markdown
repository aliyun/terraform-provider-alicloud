---
subcategory: "Eflo"
layout: "alicloud"
page_title: "Alicloud: alicloud_eflo_node_group_attachment"
description: |-
  Provides a Alicloud Eflo Node Group Attachment resource.
---

# alicloud_eflo_node_group_attachment

Provides a Eflo Node Group Attachment resource.

Node Association Node Group Resources.

For information about Eflo Node Group Attachment and how to use it, see [What is Node Group Attachment](https://next.api.alibabacloud.com/document/eflo-controller/2022-12-15/ExtendCluster).

-> **NOTE:** Available since v1.255.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_eflo_node_group_attachment&exampleId=a1e5cf03-c0c8-71a4-27bb-f267258771d4b1637688&activeTab=example&spm=docs.r.eflo_node_group_attachment.0.a1e5cf03c0&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_eflo_node_group_attachment" "default" {
  vswitch_id     = "vsw-uf63gbmvwgreao66opmie"
  hostname       = "attachment-example-e01-cn-smw4d1bzd0a"
  login_password = "G7f$2kL9@vQx3Zp5*"
  cluster_id     = "i118976621753269898628"
  node_group_id  = "i127582271753269898630"
  node_id        = "e01-cn-smw4d1bzd0a"
  vpc_id         = "vpc-uf6t73bb01dfprb2qvpqa"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_eflo_node_group_attachment&spm=docs.r.eflo_node_group_attachment.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Optional, ForceNew, Computed, String) Cluster ID
* `data_disk` - (Optional, List) The data disk of the cloud disk to be attached to the node. See [`data_disk`](#data_disk) below.
* `hostname` - (Required, ForceNew, String) Node hostname
* `login_password` - (Optional, String) Node login password
* `node_group_id` - (Optional, ForceNew, Computed, String) Node group ID
* `node_id` - (Optional, ForceNew, Computed, String) Node ID
* `user_data` - (Optional, String) The custom executable shell script of the attached node. It must be Base64-encoded, and the original data cannot exceed 16 KB. For example, `ZWNobyBoZWxsbyBlY3Mh` is the Base64 encoding of `echo hello ecs!`.
* `vswitch_id` - (Required, ForceNew, String) vswitch id
* `vpc_id` - (Required, ForceNew, String) Vpc id

---

### `data_disk`

The data_disk supports the following:

* `category` - (Optional, String) Type
* `delete_with_node` - (Optional, Bool) Indicate whether the data disk is released with the node. true indicates that the data disk will be released together when the node unsubscribes.
* `performance_level` - (Optional, String) Performance level
* `size` - (Optional, Int) Data disk size

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<cluster_id>:<node_group_id>:<node_id>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 3605 mins) Used when create the Node Group Attachment.
* `delete` - (Defaults to 3605 mins) Used when delete the Node Group Attachment.
* `update` - (Defaults to 5 mins) Used when update the Node Group Attachment.

## Import

Eflo Node Group Attachment can be imported using the id, which consists of cluster_id, node_group_id and node_id, e.g.

```shell
$ terraform import alicloud_eflo_node_group_attachment.example <cluster_id>:<node_group_id>:<node_id>
```
