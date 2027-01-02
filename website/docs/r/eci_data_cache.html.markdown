---
subcategory: "Elastic Container Instance (ECI)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eci_data_cache"
description: |-
  Provides an Alicloud ECI Data Cache resource.
---

# alicloud_eci_data_cache

Provides an Elastic Container Instance (ECI) Data Cache resource. A data cache prefetches data from a data source into a cache that ECI instances can mount. Creating a data cache automatically creates an ECI instance and an ESSD disk to transfer the data; do not delete them while the data cache is being created.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** A data cache is backed by a snapshot and snapshot storage is billed until the data cache is deleted. Delete data caches that are no longer needed, especially those created without `retention_days`.

-> **NOTE:** The resource binds an existing EIP through `eip_instance_id`; automatically creating an EIP through the `EipCreateParam` API parameter is not supported.

-> **NOTE:** An update waits for the data cache to return to `Available`, which is the completion signal reported by `UpdateDataCache`. `security_group_id`, `vswitch_id`, `eip_instance_id` and `retention_days` are not returned by the API, so they are written from the configuration to the state and are not verified against the service during the update wait.

-> **NOTE:** `data_source` is marked sensitive, so its value is masked in Terraform plans and CLI output; `data_source[*].options` may contain credentials such as `accessToken`, `akId` and `akSecret`, which are stored in plaintext in the Terraform state.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}

resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
}

resource "alicloud_eci_data_cache" "default" {
  name              = var.name
  bucket            = "default"
  path              = "/demo/url"
  size              = 20
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }]
  tags = {
    Created = "TF"
  }
}
```

## Argument Reference

The following arguments are supported:

* `security_group_id` - (Optional, Computed, String) The ID of the security group that the automatically created ECI instance joins while the data cache is created. It must be configured when creating a data cache. DescribeDataCaches does not return the value, so it is kept from the configuration. On import the provider backfills it best-effort from the loader container group through `DescribeContainerGroups` while that group is still visible (Creating/Loading); after the data cache is `Available` the loader group may be gone, so the value must then be configured again.
* `vswitch_id` - (Optional, Computed, String) The ID of the vSwitch that the automatically created ECI instance joins while the data cache is created. It must be configured when creating a data cache. DescribeDataCaches does not return the value, so it is kept from the configuration. On import the provider backfills it best-effort from the loader container group through `DescribeContainerGroups` while that group is still visible (Creating/Loading); after the data cache is `Available` the loader group may be gone, so the value must then be configured again.
* `name` - (Optional, Computed, String) The name of the data cache. Removing the argument keeps the last known name; the provider does not reset the stored name.
* `bucket` - (Optional, Computed, String) The bucket that stores the data cache. It defaults to `default` on the server. `eci-system` is reserved by ECI and cannot be used. An empty string is rejected: omit the argument to use the server default. Removing the argument keeps the last known bucket; the provider does not reset the stored bucket.
* `path` - (Required, ForceNew, String) The storage path of the data cache inside the bucket. The ECI service requires a path to create the data cache. Changing the argument creates a new data cache, because `UpdateDataCache` has no `Path` parameter.
* `size` - (Optional, Computed, Int) The size of the data cache in GiB. Defaults to `20`. A zero or negative value is rejected: omit the argument to use the server default. Removing the argument keeps the last known size; the provider does not reset the stored size.
* `data_source` - (Optional, Computed, List) The data source pulled into the data cache, as a list with exactly one element when configured. It must be configured when creating a data cache; for an existing object, omitting the argument keeps the last known data source and the provider does not reset it. Read preserves previously configured option keys that the API omits or masks, and update sends `DataSource` only when its configured value changes. Each element must set both `type` and `options`: `type` is one of `URL`, `NAS`, `OSS` and `SNAPSHOT`, and `options` maps the configuration keys of that type to their values. See [`data_source`](#data_source) below.
* `retention_days` - (Optional, Computed, Int) The number of days the data cache is retained before it expires and is cleaned up. By default the data cache never expires. The API does not return this value, so it is kept from the configuration; removing the argument keeps the last known value.
* `eip_instance_id` - (Optional, Computed, String) The ID of an existing elastic IP address (EIP) bound to the automatically created ECI instance, so it can pull data from the public network when the vSwitch has no SNAT gateway. The API does not return this value, so it is kept from the configuration; removing the argument keeps the last known value.
* `resource_group_id` - (Optional, Computed, ForceNew, String) The ID of the resource group that the data cache belongs to. When omitted, the server assigns the default resource group and the assigned ID is reported back in the state. Changing the argument creates a new data cache. Removing the argument keeps the last known resource group.
* `tags` - (Optional, Map of String) A map of tags assigned to the data cache. This provider supports at most 20 tags when creating or updating a data cache through `TagResources`. Updating the map adds or changes tags through `TagResources` and removes tags through `UntagResources`. Removing the argument removes all tags from the data cache.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `data_source`

The `data_source` list element describes where the data cache pulls its data from:

* `type` - (String) The type of the data source. Valid values: `URL`, `NAS`, `OSS` and `SNAPSHOT`.
* `options` - (Map of String) The configuration parameters of the data source. The keys depend on `type`:
  - `URL` pulling from a download address: `url` is the download address and `accessToken` is optional for private data.
  - `URL` pulling from HuggingFace or ModelScope: `repoSource` is one of `ModelScope/Model`, `ModelScope/DataSet`, `HuggingFace/Model` and `HuggingFace/DataSet`, `repoId` is the model or dataset ID, `revision` is the version (defaults to `main` or `master`), and `accessToken` is optional for private data.
  - `NAS`: `server` is the mount target of the NAS file system, `path` is the mounted subdirectory (an extreme NAS path must start with `/share`), `vers` is the NFS protocol version (`3` is recommended) and `options` is the mount option list such as `nolock,tcp,noresvport`.
  - `OSS`: `bucket` is the OSS bucket name, `url` is the OSS endpoint, `path` is the subdirectory relative to the bucket root (defaults to `/`), `otherOpts` holds extra mount options such as `-o max_stat_cache_size=0 -o allow_other`, and either `ramRole` or the `akId` and `akSecret` pair authorizes access to the bucket.
  - `SNAPSHOT`: `snapshotId` is the ID of the snapshot.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data cache.
* `region_id` - (String) The ID of the region that hosts the data cache.
* `status` - (String) The status of the data cache. Valid values: `Loading`, `Creating`, `Available`, `Failed`, `Updating` and `UpdateFailed`. When the status is `Available`, the data cache can be used.
* `progress` - (String) The creation progress of the data cache, such as `100%`.
* `create_time` - (String) The time the data cache was created, in RFC 3339 format.
* `expire_date_time` - (String) The time the data cache expires, in RFC 3339 format.
* `last_matched_time` - (String) The time the data cache last matched its data source, in RFC 3339 format.
* `container_group_id` - (String) The ID of the ECI instance created while the data cache was created.
* `snapshot_id` - (String) The ID of the snapshot that backs the data cache.
* `flash_snapshot_id` - (String) The ID of the local flash snapshot that backs the data cache.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Default `20m`) How long to wait for the data cache to become `Available` after creation.
* `update` - (Default `20m`) How long to wait for the data cache to return to `Available` after an update.
* `delete` - (Default `10m`) How long to wait for the data cache to be deleted.

## Import

ECI Data Cache can be imported using the id, e.g.

```shell
$ terraform import alicloud_eci_data_cache.example <id>
```

When `DescribeDataCaches` does not return `path`, append `:<path>` to the import ID to supply the value explicitly and avoid an unintended replacement plan, e.g.

```shell
$ terraform import alicloud_eci_data_cache.example <id>:/demo/url
```

The supplied path is retained only when the API omits it; a path returned by a later read is authoritative. `DescribeDataCaches` does not return `security_group_id`, `vswitch_id`, `retention_days` and `eip_instance_id`. On import, `security_group_id` and `vswitch_id` are backfilled best-effort from the loader container group through `DescribeContainerGroups` while that group is still visible (Creating/Loading); once the data cache is `Available` the loader group may be gone and those values, like `retention_days` and `eip_instance_id`, are not recovered, so configure them again after import when they are part of the managed configuration. Credential values in `data_source[*].options` may be omitted or masked by the API and cannot be recovered faithfully by import; configure the original values again after import.
