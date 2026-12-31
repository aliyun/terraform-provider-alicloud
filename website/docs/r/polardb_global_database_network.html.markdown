---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_global_database_network"
description: |-
  Provides a Alicloud PolarDB Global Database Network resource.
---

# alicloud_polardb_global_database_network

Provides a PolarDB Global Database Network resource.

For information about PolarDB Global Database Network and how to use it, see [What is Global Database Network](https://www.alibabacloud.com/help/en/polardb/api-polardb-2017-08-01-createglobaldatabasenetwork).

-> **NOTE:** Available since v1.181.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_polardb_global_database_network&exampleId=0673154c-3963-3b2b-096d-ed036a8b01c2eaee75a3&activeTab=example&spm=docs.r.polardb_global_database_network.0.0673154c39&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

data "alicloud_polardb_node_classes" "default" {
  db_type    = "MySQL"
  db_version = "8.0"
  category   = "Normal"
  pay_type   = "PostPaid"
}

locals {
  gdn_node_class = "polar.mysql.x4.medium"
  gdn_node_class_zones = [
    for class in data.alicloud_polardb_node_classes.default.classes : class.zone_id if contains(
      flatten([
        for engine in class.supported_engines : [
          for node in engine.available_resources : node.db_node_class
        ]
      ]),
      local.gdn_node_class
    )
  ]
}

resource "alicloud_vpc" "default" {
  vpc_name   = "terraform-example"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = local.gdn_node_class_zones[0]
  vswitch_name = "terraform-example"
}

resource "alicloud_polardb_cluster" "default" {
  db_type       = "MySQL"
  db_version    = "8.0"
  db_node_class = local.gdn_node_class
  pay_type      = "PostPaid"
  vswitch_id    = alicloud_vswitch.default.id
  description   = "terraform-example"
}

resource "alicloud_polardb_global_database_network" "default" {
  db_cluster_id             = alicloud_polardb_cluster.default.id
  description               = "terraform-example"
  gdn_version               = "1.0"
  enable_global_domain_name = true
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_polardb_global_database_network&spm=docs.r.polardb_global_database_network.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `db_cluster_id` - (Required, ForceNew, String) The ID of the primary cluster.
* `description` - (Optional, Computed, String) The description of the Global Database Network.
* `enable_global_domain_name` - (Optional, Computed, Bool, Available since v2.8.0) Specifies whether to create a global domain name. The effective setting is read from the presence of `GlobalDomainName`, so import and refresh recover the current setting. When omitted, the current setting is preserved.
* `force` - (Optional, Bool, Available since v2.9.0) Specifies whether to forcibly remove the standby cluster from the Global Database Network when `target_db_cluster_id` is added or changed. It is sent as `Force` in the `RemoveDBClusterFromGDN` request; when omitted, `false` is sent. The value is not returned by the API, is not restored on import, and must be configured manually after import. Changing `force` alone does not trigger another removal.
* `gdn_version` - (Optional, Computed, ForceNew, String, Available since v2.8.0) The version of the Global Database Network. The value must not be empty. When omitted, the service uses `1.0`. Changing this value replaces the resource. If an imported resource's response omits `Labels.GDNVersion`, leave this argument unset until the version can be read; Terraform rejects setting an explicit version while the current version is unknown instead of replacing the resource.
* `target_db_cluster_id` - (Optional, String, Available since v2.9.0) The ID of the standby cluster to remove from the Global Database Network. Adding this argument or changing it to a different non-empty value on an existing resource calls `RemoveDBClusterFromGDN` with `GDNId` set to the Global Database Network ID, `DBClusterId` set to this standby cluster ID, and `Force` (`force`), and waits until the cluster is removed from the GDN and the GDN returns to `active`. The primary cluster specified by `db_cluster_id` cannot be removed; the value must differ from `db_cluster_id` and setting it to the primary cluster ID is rejected during plan. Removing a standby cluster takes about 5 minutes: after it is removed, the cluster stops synchronizing with the primary cluster, becomes read-write, remains usable as an independent cluster, and cannot be added back to the same Global Database Network. It cannot be set when creating a new Global Database Network. The value is not returned by the API, so it is not restored on import and must be configured manually after import; setting it again after import is treated as a new removal request. Removing this argument from the configuration clears it from the state without sending another removal request. The argument only triggers a removal during an in-place update; if another `ForceNew` argument replaces the resource, the configured value is stored in the new state without calling `RemoveDBClusterFromGDN`. While the GDN is already removing a member (`GDNStatus = removing_member`, for example when a removal was started earlier or removes another cluster), the provider waits until the GDN returns to `active` and re-checks the membership: if the standby cluster is still a member, `RemoveDBClusterFromGDN` is sent again in the same apply; if it is already gone, no request is sent. If `DBClusters` is missing or unreadable while the GDN is `active`, the membership cannot be determined: the pre-check and the removal wait fail with a diagnosable error instead of guessing membership or polling until the timeout, and refresh keeps the configured value in state instead of clearing it. If a removal attempt does not complete (for example the request fails or waiting times out), refresh clears this pending value from state only while the standby cluster is confirmed to still be a member of the GDN, so the next plan proposes the removal again and the next apply retries it. If the standby cluster is not a member of the GDN at apply time, no `RemoveDBClusterFromGDN` request is sent and the argument is kept in state as already completed.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Global Database Network.
* `status` - (String) The status of the Global Database Network.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the PolarDB Global Database Network.
* `update` - (Defaults to 10 mins) Used when update the PolarDB Global Database Network.
* `delete` - (Defaults to 10 mins) Used when delete the PolarDB Global Database Network.

## Import

PolarDB Global Database Network can be imported using the id, e.g.

```shell
$ terraform import alicloud_polardb_global_database_network.example <id>
```
