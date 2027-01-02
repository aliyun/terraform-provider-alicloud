---
subcategory: "Elastic Container Instance (ECI)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eci_data_cache"
description: |-
  Provides a list of Alicloud ECI Data Caches.
---

# alicloud_eci_data_cache

This data source provides the ECI Data Caches of the current Alibaba Cloud account in the region configured for the provider.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** `caches` is marked sensitive, so its value is masked in Terraform plans and CLI output; `caches[*].data_source.options` may contain credentials such as `accessToken`, `akId` and `akSecret`, which are stored in plaintext in the Terraform state.

## Example Usage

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
  path              = "/demo/url"
  security_group_id = alicloud_security_group.default.id
  vswitch_id        = alicloud_vswitch.default.id
  eip_instance_id   = alicloud_eip_address.default.id
  data_source = [{
    type = "URL"
    options = {
      url = "https://www.example.com"
    }
  }]
}

data "alicloud_eci_data_cache" "default" {
  ids = [alicloud_eci_data_cache.default.id]
}

output "data_cache_ids" {
  value = data.alicloud_eci_data_cache.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List of String) A list of data cache IDs used to filter the results. The filter is sent to the service API through `DataCacheId`. When set to an empty list, no data cache is returned. When omitted, all data caches in the region are returned.
* `bucket` - (Optional, String) The bucket that stores the data caches to query. Matching ignores letter case but otherwise uses the configured value literally. It must be a non-empty string when configured; omit it to disable the filter.
* `path` - (Optional, String) The storage path of the data caches to query. Matching ignores letter case but otherwise uses the configured value literally; leading and trailing slashes are significant. It must be a non-empty string when configured; omit it to disable the filter.
* `name_regex` - (Optional, String) A regular expression matched against the data cache names. The filter is applied on the provider side after all pages are read.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from the returned data cache IDs so that it stays stable while the result set is unchanged.
* `ids` - (List of String) A list of data cache IDs.
* `caches` - (List) A list of data caches that match the configured filters. See [`caches`](#caches) below.

---

### `caches`

* `id` - (String) The ID of the data cache.
* `name` - (String) The name of the data cache.
* `bucket` - (String) The bucket that stores the data cache.
* `path` - (String) The storage path of the data cache inside the bucket.
* `size` - (Int) The size of the data cache in GiB.
* `status` - (String) The status of the data cache. Valid values: `Loading`, `Creating`, `Available`, `Failed`, `Updating` and `UpdateFailed`.
* `progress` - (String) The creation progress of the data cache, such as `100%`.
* `creation_time` - (String) The time the data cache was created, in RFC 3339 format.
* `expire_date_time` - (String) The time the data cache expires, in RFC 3339 format.
* `last_matched_time` - (String) The time the data cache last matched its data source, in RFC 3339 format.
* `container_group_id` - (String) The ID of the ECI instance created while the data cache was created.
* `snapshot_id` - (String) The ID of the snapshot that backs the data cache.
* `flash_snapshot_id` - (String) The ID of the local flash snapshot that backs the data cache.
* `resource_group_id` - (String) The ID of the resource group that the data cache belongs to.
* `region_id` - (String) The ID of the region that hosts the data cache.
* `data_source` - (List) The data source of the data cache, as a list with one element object. See [`caches-data_source`](#caches-data_source) below.
* `tags` - (Map of String) The tags of the data cache.

---

### `caches-data_source`

* `type` - (String) The type of the data source. Valid values: `URL`, `NAS`, `OSS` and `SNAPSHOT`.
* `options` - (Map of String) The configuration parameters of the data source. The keys depend on `type`:
  - `URL` pulling from a download address: `url` is the download address and `accessToken` is optional for private data.
  - `URL` pulling from HuggingFace or ModelScope: `repoSource` is one of `ModelScope/Model`, `ModelScope/DataSet`, `HuggingFace/Model` and `HuggingFace/DataSet`, `repoId` is the model or dataset ID, `revision` is the version (defaults to `main` or `master`), and `accessToken` is optional for private data.
  - `NAS`: `server` is the mount target of the NAS file system, `path` is the mounted subdirectory (an extreme NAS path must start with `/share`), `vers` is the NFS protocol version (`3` is recommended) and `options` is the mount option list such as `nolock,tcp,noresvport`.
  - `OSS`: `bucket` is the OSS bucket name, `url` is the OSS endpoint, `path` is the subdirectory relative to the bucket root (defaults to `/`), `otherOpts` holds extra mount options such as `-o max_stat_cache_size=0 -o allow_other`, and either `ramRole` or the `akId` and `akSecret` pair authorizes access to the bucket.
  - `SNAPSHOT`: `snapshotId` is the ID of the snapshot.
