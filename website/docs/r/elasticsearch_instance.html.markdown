---
subcategory: "Elasticsearch"
layout: "alicloud"
page_title: "Alicloud: alicloud_elasticsearch_instance"
description: |-
  Provides a Alicloud Elasticsearch Instance resource.
---

# alicloud_elasticsearch_instance

Provides a Elasticsearch Instance resource.

For information about Elasticsearch Instance and how to use it, see [What is Instance](https://next.api.alibabacloud.com/document/elasticsearch/2017-06-13/createInstance).

-> **NOTE:** Available since v1.30.0.

-> **NOTE:** A `PayAsYouGo` instance is released through the Elasticsearch `DeleteInstance` API with the default protected release window: the instance stays in the instance list for 24 hours and can be restored during that window, while the Terraform state is removed once the release is accepted. An unexpired `Subscription` instance is unsubscribed through the BSS `RefundInstance` API with immediate release requested, so the unused part of the subscription is refunded according to the [unsubscription rules](https://www.alibabacloud.com/help/en/user-center/cancel-subscription/), and the instance is released after the request is accepted; transient failures of the Elasticsearch `DescribeInstance` API or the BSS APIs while the release is being confirmed are retried within the remaining `delete` timeout instead of failing the destroy. Destroying an unexpired `Subscription` instance requires permission to call the BSS `RefundInstance` API (see the [API reference](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2017-12-14-refundinstance)). An expired `Subscription` instance cannot be released through the `DeleteInstance` API: the release guard of that API only accepts pay-as-you-go instances, so `terraform destroy` on an expired `Subscription` instance fails with `ReleasePrepaidInstancePermissionDenied` and keeps the instance and the state. Release such an instance in the console as described in [Release an instance](https://www.alibabacloud.com/help/en/es/user-guide/release-a-cluster-1), or contact support, and run `terraform destroy` again after the instance is gone. Instance data cannot be recovered after the protected window ends or after an immediate release. If the refund is rejected, for example because the instance is not eligible for a refund, the refund quota is exhausted or the instance has an unsettled order, `terraform destroy` fails and the instance is kept so that the state still matches the cloud.

-> **NOTE:** The instance specifications (`spec` of each node configuration) supported by an Elasticsearch instance vary by region. Before you create or update an instance, check the specifications that are supported in the target region. For more information, see [Elasticsearch node specifications](https://www.alibabacloud.com/help/es/product-overview/node-specifications). In the China (Beijing), China (Shanghai), China (Hangzhou), and China (Shenzhen) regions, when you create an instance whose data nodes use the new-generation cloud disk type, the data node `spec` must be specified as a specification family with the `.new` suffix, such as `elasticsearch.sn1ne.large.new`. The `.new` suffix marks the new-generation cloud disk specification families.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_elasticsearch_instance&exampleId=ff9aa1ff-143b-55d0-84a7-5f970be0be6c0f659aa5&activeTab=example&spm=docs.r.elasticsearch_instance.0.ff9aa1ff14&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example"
}

data "alicloud_elasticsearch_zones" "default" {}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.0.0.0/8"
}
resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "10.1.0.0/16"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_elasticsearch_zones.default.zones.0.id
}

resource "alicloud_elasticsearch_instance" "default" {
  description  = var.name
  vswitch_id   = alicloud_vswitch.default.id
  password     = "Examplw1234"
  version      = "7.10_with_X-Pack"
  payment_type = "PayAsYouGo"
  data_node_configuration {
    amount            = 2
    spec              = "elasticsearch.sn2ne.large"
    disk              = 20
    disk_type         = "cloud_essd"
    performance_level = "PL1"
  }
  kibana_configuration {
    spec = "elasticsearch.sn2ne.large"
  }
  tags = {
    Created = "TF"
    For     = "example"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_elasticsearch_instance&spm=docs.r.elasticsearch_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `vswitch_id` - (Required, ForceNew, String) The ID of VSwitch.
* `kms_encrypted_password` - (Optional, String, Available since v1.57.1) An KMS encrypts password used to an instance. If the `password` is filled in, this field will be ignored. You have to specify one of `password`, `kms_encrypted_password` and `password_wo` fields when creating the instance. An in-place update does not require a password source unless you want to change the password, and removing `password` or `kms_encrypted_password` from the configuration does not reset the instance password.
* `kms_encryption_context` - (Optional, MapString, Available since v1.57.1) An KMS encryption context used to decrypt `kms_encrypted_password` before creating or updating instance with `kms_encrypted_password`. See [Encryption Context](https://www.alibabacloud.com/help/doc-detail/42975.htm). It is valid when `kms_encrypted_password` is set.
* `period` - (Optional, Computed, Int) The duration that you will buy Elasticsearch instance (in month). It is valid when PaymentType is `Subscription`. Valid values: `1~9`, 12, 24, 36. Default to `1`. From version 1.69.2, when to modify this value, the resource can renewal a `PrePaid` instance.
* `auto_renew_duration` - (Optional, Int) Number of auto-renewal periods.
* `client_node_configuration` - (Optional, Computed, Set, Available since v1.267.0) Configuration of dedicated coordinating nodes in the Elasticsearch cluster.   See [`client_node_configuration`](#client_node_configuration) below.
* `data_node_configuration` - (Optional, Computed, Set, Available since v1.267.0) Elasticsearch data node information. See [`data_node_configuration`](#data_node_configuration) below.
* `description` - (Optional, Computed, String) Instance name, which supports fuzzy search. For example, searching for all instances containing `abc` may return instances named `abc`, `abcde`, `xyabc`, or `xabcy`.
* `enable_kibana_private_network` - (Optional, Computed, Bool, Available since v1.87.0) Indicates whether private network access to Kibana is enabled. Valid values:
  - `true`: Enabled
  - `false`: Disabled
* `enable_kibana_public_network` - (Optional, Computed, Bool, Available since v1.87.0) Specifies whether to enable public access to Kibana. Valid values:
  - `true`: Enables public access.
  - `false`: Disables public access.
* `enable_public` - (Optional, Computed, Bool, Available since v1.87.0) Specifies whether to enable a public endpoint for the instance. Valid values:
  - `true`: Enables the public endpoint.
  - `false`: Disables the public endpoint.
* `force` - (Optional, Bool, Available since v1.267.0) Whether to force a restart. Defaults to `false`.
  - `true`: Yes
  - `false`: No.

  -> **NOTE:** This parameter only takes effect when other resource properties are also modified. Changing this parameter alone will not trigger a resource update.

* `instance_category` - (Optional, ForceNew, Computed, String, Available since v1.267.0) Edition type:
  - `x-pack`: Creates a commercial edition instance, or a kernel-enhanced edition instance without Indexing Service or OpenStore enabled.
  - `IS`: Creates a kernel-enhanced edition instance with Indexing Service or OpenStore enabled.
* `index_node_configuration` - (Optional, Computed, Set, Available since v1.295.0) Configuration of index nodes for the Elasticsearch cluster. Search (query) and index nodes are supported only on Elasticsearch `9.99` instances and cannot coexist with data nodes, cold nodes, or coordinator nodes; a `9.99` instance is composed of these node roles and they are set at creation. **Note: The `spec` parameter is immutable after resource creation.** See [`index_node_configuration`](#index_node_configuration) below.
* `kibana_configuration` - (Optional, Computed, Set, Available since v1.267.0) The configuration of Elasticsearch Kibana nodes. See [`kibana_configuration`](#kibana_configuration) below.
* `kibana_private_security_group_id` - (Optional, String) List of security groups.
* `kibana_private_whitelist` - (Optional, Computed, Set, Available since v1.87.0) List of IP addresses in the whitelist. This parameter is available when whiteIpGroup is empty and is used to modify the default group's whitelist.
* `kibana_whitelist` - (Optional, Computed, Set) The list of IP addresses in the whitelist. This parameter is available when whiteIpGroup is empty and modifies the default group's whitelist.
* `master_configuration` - (Optional, Computed, Set, Available since v1.267.0) Configuration information for Elasticsearch dedicated master nodes. See [`master_configuration`](#master_configuration) below.
* `order_action_type` - (Optional, String, Available since v1.267.0) Configuration change type. Defaults to `UPGRADE`. Supported values:
  - `UPGRADE`: Upgrade configuration
  - `DOWNGRADE`: Downgrade configuration.

  -> **NOTE:** This parameter only takes effect when other resource properties are also modified. Changing this parameter alone will not trigger a resource update.

* `password` - (Optional, Sensitive, String) The access password for the instance. It must be 8 to 32 characters in length and contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@#$%^&*()_+-=). One of `password`, `kms_encrypted_password` and `password_wo` is required when creating the instance. Removing `password` from the configuration does not reset the instance password on later in-place updates.
* `password_wo` - (Optional, WriteOnly, String, Available since v2.2.0) The write-only password of the account. It is only sent to the server when the resource is created or the `password_wo_version` changes and is never stored in the state or plan. This parameter conflicts with `password`, `kms_encrypted_password`. This parameter must be specified together with `password_wo_version`.
* `password_wo_version` - (Optional, Int, Available since v2.2.0) The version of the write-only password. The write-only password is re-sent to the server only when this argument changes, so it must be changed whenever `password_wo` changes. This parameter must be specified together with `password_wo`.
* `payment_type` - (Optional, Computed, String, Available since v1.267.0) The billing method of the instance. Supported values:
  - `PayAsYouGo`: Pay-as-you-go
  - `Subscription`: Subscription

  -> **NOTE:** The billing method of the instance can be converted in both directions between `PayAsYouGo` and `Subscription`. When you convert the instance to `Subscription`, the `period` attribute is required.

* `private_whitelist` - (Optional, Computed, Set) The list of IP addresses in the whitelist. This parameter is available when whiteIpGroup is empty and modifies the default group's whitelist.
* `protocol` - (Optional, Computed, String, Available since v1.101.0) The access protocol. Supported protocols: HTTP and HTTPS. Valid values: `HTTP`, `HTTPS`.

  -> **NOTE:** For instances of version 7.10 and earlier (region-dependent for 7.10), setting `protocol` to `HTTPS` requires dedicated coordinating nodes. Without them, the creation fails with the `HttpsNeedClientNode` error, and coordinating nodes purchased on these versions cannot be disabled or removed afterwards. Set `client_node_configuration` (or the deprecated `client_node_spec` and `client_node_amount`) together with `protocol` on affected versions. Instances of version 7.16 and later do not require coordinating nodes for `HTTPS`. For more information, see [FAQ about Alibaba Cloud Elasticsearch clusters](https://www.alibabacloud.com/help/en/es/support/faq-about-alibaba-cloud-elasticsearch-clusters).
* `public_whitelist` - (Optional, Computed, Set) The IP address whitelist. This parameter is available when whiteIpGroup is empty and is used to modify the default group's whitelist.
* `renew_status` - (Optional, Computed, String) The renewal status. Valid values:
  - `AutoRenewal`: Auto-renewal.
  - `ManualRenewal`: Manual renewal.
  - `NotRenewal`: No renewal.
* `renewal_duration_unit` - (Optional, Computed, String) The unit of the auto-renewal period. Valid values:
  - `M`: Month.
  - `Y`: Year.

  -> **NOTE:**  This parameter is required when RenewalStatus is set to AutoRenewal.

* `resource_group_id` - (Optional, Computed, String, Available since v1.86.0) The ID of the resource group to which the instance belongs. Updating this field moves the instance to the target resource group via ResourceManager MoveResources.
* `search_node_configuration` - (Optional, Computed, Set, Available since v1.295.0) Configuration of search (query) nodes for the Elasticsearch cluster. Search (query) and index nodes are supported only on Elasticsearch `9.99` instances and cannot coexist with data nodes, cold nodes, or coordinator nodes; a `9.99` instance is composed of these node roles and they are set at creation. **Note: The `spec` parameter is immutable after resource creation.** See [`search_node_configuration`](#search_node_configuration) below.
* `setting_config` - (Optional, Computed, Map, Available since v1.125.0) YML configuration file settings for the instance.
* `tags` - (Optional, Map, Available since v1.73.0) Instance tag group.
* `update_strategy` - (Optional, String, Available since v1.267.0) Elasticsearch update strategy (for example, index updates, cluster upgrades, or service deployments). Valid values:
  - `blue_green`: Blue-green deployment, which enables seamless switching by running two identical environments (blue and green) in parallel.
  - `normal`: In-place update, which applies changes directly in the current environment (for example, upgrades or scaling) without requiring additional resources.
  - `intelligent`: Intelligent update, where the system automatically analyzes the update type and environment status to dynamically select the optimal strategy (either blue-green or in-place).

  -> **NOTE:** This parameter only takes effect when other resource properties are also modified. Changing this parameter alone will not trigger a resource update.

* `version` - (Required, ForceNew, String) The instance version. Valid values:
  - 8.5.1_with_X-Pack
  - 7.10_with_X-Pack
  - 6.7_with_X-Pack
  - 7.7_with_X-Pack
  - 6.8_with_X-Pack
  - 6.3_with_X-Pack
  - 5.6_with_X-Pack
  - 5.5.3_with_X-Pack

  -> **NOTE:**  The versions listed above might not include all versions supported by Elasticsearch instances. You can call the [GetRegionConfiguration](https://help.aliyun.com/document_detail/254099.html) operation to view the actual supported versions.

* `warm_node_configuration` - (Optional, Computed, Set, Available since v1.267.0) Cold data node configuration for the Elasticsearch cluster. See [`warm_node_configuration`](#warm_node_configuration) below.
* `zone_count` - (Optional, ForceNew, Computed, Int) The number of zones for the instance. Defaults to `1`. Valid values: `1`, `2`, and `3`.

The following arguments will be discarded. Please use new fields as soon as possible:

* `instance_charge_type` - (Optional, Deprecated since v1.262.0, String) Valid values are `PrePaid`, `PostPaid`. Default to `PostPaid`. From version 1.69.0, the Elasticsearch cluster allows you to update your `instance_charge_type` between `PostPaid` and `PrePaid` in both directions. When you convert the instance to `PrePaid`, the following attribute is required: `period`. Use `payment_type` instead with values `PayAsYouGo` or `Subscription`.
* `client_node_spec` - (Optional, Deprecated since v1.261.0, String) The client node spec. If specified, client node will be created.
* `client_node_amount` - (Optional, Deprecated since v1.261.0, Int) The Elasticsearch cluster's client node quantity, between 2 and 25.
* `master_node_spec` - (Optional, Deprecated since v1.261.0, String) The dedicated master node spec. If specified, dedicated master node will be created.
* `master_node_disk_type` - (Optional, Deprecated since v1.261.0, String) The single master node storage space. Valid values are `cloud_ssd`, `cloud_essd`.
* `warm_node_spec` - (Optional, Deprecated since v.1.261.0, String) The warm node specifications of the Elasticsearch instance.
* `warm_node_amount` - (Optional, Deprecated since v1.261.0, Int) The Elasticsearch cluster's warm node quantity, between 3 and 50.
* `warm_node_disk_encrypted` - (Optional, Deprecated since v1.261.0, Bool) If encrypt the warm node disk. Valid values are `true`, `false`. Default to `false`.
* `warm_node_disk_size` - (Optional, Deprecated since v.1.261.0, Int) The single warm node storage space, should between 500 and 20480
* `warm_node_disk_type` - (Optional, Deprecated since v.1.261.0, String) The warm node disk type. Supported values:  `cloud_efficiency`.
* `kibana_node_spec` - (Optional, Deprecated since v1.261.0, String) The kibana node specifications of the Elasticsearch instance. Default is `elasticsearch.n4.small`.
* `data_node_spec` - (Optional, Deprecated since v1.261.0, String) The data node specifications of the Elasticsearch instance.
* `data_node_amount` - (Optional, Deprecated since v1.261.0, Int) The Elasticsearch cluster's data node quantity, between 2 and 50.
* `data_node_disk_performance_level` - (Optional, Deprecated since v1.261.0, String) Cloud disk performance level. Valid values are `PL0`, `PL1`, `PL2`, `PL3`. The `data_node_disk_type` muse be `cloud_essd`.
* `data_node_disk_encrypted` - (Optional, Deprecated since v1.261.0, Bool) If encrypt the data node disk. Valid values are `true`, `false`. Default to `false`.
* `data_node_disk_type` - (Optional, ForceNew, Deprecated since v1.261.0, String) The data node disk type. Supported values: `cloud_ssd`, `cloud_efficiency`.
* `data_node_disk_size` - (Optional, Deprecated since v1.261.0, Int) The single data node storage space.
  - `cloud_ssd`: An SSD disk, supports a maximum of 2048 GiB (2 TB).
  - `cloud_efficiency` An ultra disk, supports a maximum of 5120 GiB (5 TB). If the data to be stored is larger than 2048 GiB, an ultra disk can only support the following data sizes (GiB): [`2560`, `3072`, `3584`, `4096`, `4608`, `5120`].

---

### `client_node_configuration`

The client_node_configuration supports the following:

* `amount` - (Optional, Int, Available since v1.267.0) Number of nodes.
* `disk` - (Optional, ForceNew, Computed, Int, Available since v1.267.0) Node storage capacity, in GB.
* `disk_type` - (Optional, ForceNew, String, Available since v1.267.0) Storage type of the node. Only ultra disk (`cloud_efficiency`) is supported. Valid values: `cloud_efficiency`.
* `spec` - (Optional, String) Node specification. You can view specification details in [Product Specifications](https://help.aliyun.com/document_detail/271718.html).

---

### `data_node_configuration`

The data_node_configuration supports the following:

* `amount` - (Optional, Computed, Int, Available since v1.267.0) Number of data nodes. Valid values: `2` to `50`.
* `disk` - (Optional, Int, Available since v1.267.0) Storage capacity per node, in GB.
* `disk_encryption` - (Optional, ForceNew, Computed, Bool, Available since v1.267.0) Whether to enable cloud disk encryption:
  - `true`: Enabled
  - `false`: Disabled.
* `disk_type` - (Optional, ForceNew, Computed, String, Available since v1.267.0) Node disk type. Supported types:
  - `cloud_ssd`: SSD cloud disk
  - `cloud_efficiency`: Ultra cloud disk.
* `performance_level` - (Optional, Computed, String, Available since v1.267.0) Performance level of ESSD cloud disks. This parameter is required when diskType is set to `cloud_essd`. Supported values: PL1, PL2, PL3.
* `spec` - (Required, String, Available since v1.267.0) Node specification. The specifications supported vary by region. In the China (Beijing), China (Shanghai), China (Hangzhou), and China (Shenzhen) regions, data nodes that use the new-generation cloud disk type require a specification family with the `.new` suffix, such as `elasticsearch.sn1ne.large.new`. The `.new` suffix marks the new-generation cloud disk specification families. For more information, see [Elasticsearch node specifications](https://help.aliyun.com/zh/es/product-overview/node-specifications).

---

### `index_node_configuration`

The index_node_configuration supports the following:

* `amount` - (Optional, Computed, Int, Available since v1.295.0) Number of index nodes.
* `disk` - (Optional, Computed, Int, Available since v1.295.0) Storage capacity per node, in GB.
* `disk_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Storage type of the node. ESSD (`cloud_essd`) is supported. Changing this forces recreation.
* `performance_level` - (Optional, Computed, String, Available since v1.295.0) Performance level of ESSD cloud disks. This parameter is required when diskType is set to `cloud_essd`. Supported values: PL1, PL2, PL3.
* `spec` - (Required, String, Available since v1.295.0) Node specification. **Note: The parameter is immutable after resource creation.** For more information about specifications, see [Product Specifications](https://help.aliyun.com/document_detail/271718.html).

---

### `kibana_configuration`

The kibana_configuration supports the following:

* `amount` - (Optional, ForceNew, Computed, Int, Available since v1.267.0) The number of nodes.
* `disk` - (Optional, ForceNew, Computed, Int, Available since v1.267.0) Storage capacity per node, in GB.
* `spec` - (Required, String, Available since v1.267.0) Node specification. For specification details, see [Product Specifications](https://help.aliyun.com/document_detail/271718.html).

---

### `master_configuration`

The master_configuration supports the following:

* `amount` - (Optional, ForceNew, Int, Available since v1.267.0) Number of nodes.
* `disk` - (Optional, ForceNew, Int, Available since v1.267.0) Node storage capacity, in GB.
* `disk_type` - (Optional, ForceNew, String, Available since v1.267.0) Node storage type. Only `cloud_ssd` (SSD cloud disk) is supported.
* `spec` - (Optional, String, Available since v1.267.0) Node specification. For specifications, see [Product Specifications](https://help.aliyun.com/document_detail/271718.html).

---

### `search_node_configuration`

The search_node_configuration supports the following:

* `amount` - (Optional, Computed, Int, Available since v1.295.0) Number of search (query) nodes.
* `disk` - (Optional, Computed, Int, Available since v1.295.0) Storage capacity per node, in GB.
* `disk_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Storage type of the node. ESSD (`cloud_essd`) is supported. Changing this forces recreation.
* `performance_level` - (Optional, Computed, String, Available since v1.295.0) Performance level of ESSD cloud disks. This parameter is required when diskType is set to `cloud_essd`. Supported values: PL1, PL2, PL3.
* `spec` - (Required, String, Available since v1.295.0) Node specification. **Note: The parameter is immutable after resource creation.** For more information about specifications, see [Product Specifications](https://help.aliyun.com/document_detail/271718.html).

---

### `warm_node_configuration`

The warm_node_configuration supports the following:

* `amount` - (Optional, Int, Available since v1.267.0) Number of nodes.
* `disk` - (Optional, Int, Available since v1.267.0) Storage capacity per node, in GB.
* `disk_encryption` - (Optional, ForceNew, Bool, Available since v1.267.0) Whether to enable disk encryption. The values are as follows:
  - `true`: Enabled.
  - `false`: Disabled.
* `disk_type` - (Optional, ForceNew, String, Available since v1.267.0) Storage type for the node. Only `cloud_efficiency` (ultra disk) is supported.
* `spec` - (Optional, String, Available since v1.267.0) Node specification. For specifications, see [Product Specifications](https://help.aliyun.com/document_detail/271718.html).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `arch_type` - (String) The deployment mode or architecture type:.
* `create_time` - (String) The time when the instance was created.
* `domain` - (String) The internal network address of the instance.
* `kibana_domain` - (String) Kibana endpoint.
* `kibana_port` - (Int) The access port for Kibana.
* `kibana_private_domain` - (String) The private endpoint of Kibana.
* `public_domain` - (String) The public endpoint of the instance.
* `public_port` - (Int) The public access port of the instance.
* `port` - (Int) Instance connection port.
* `status` - (String) The status of the instance.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 61 mins) Used when create the Instance.
* `delete` - (Defaults to 20 mins) Used when delete the Instance.
* `update` - (Defaults to 360 mins) Used when update the Instance.

## Import

Elasticsearch Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_elasticsearch_instance.example <instance_id>
```
