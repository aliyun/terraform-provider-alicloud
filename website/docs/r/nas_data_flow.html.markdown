---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_data_flow"
description: |-
  Provides a Alicloud File Storage (NAS) Data Flow resource.
---

# alicloud_nas_data_flow

Provides a File Storage (NAS) Data Flow resource.

For information about File Storage (NAS) Data Flow and how to use it, see [What is Data Flow](https://www.alibabacloud.com/help/en/doc-detail/27530.html).

-> **NOTE:** Available since v1.153.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_nas_data_flow&exampleId=6ff8d26a-7906-f0c9-065c-7bfc0d61b9d2412e48cb&activeTab=example&spm=docs.r.nas_data_flow.0.6ff8d26a79&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_nas_zones" "example" {
  file_system_type = "cpfs"
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.17.3.0/24"
}

resource "alicloud_vswitch" "example" {
  vswitch_name = "terraform-example"
  cidr_block   = "172.17.3.0/24"
  vpc_id       = alicloud_vpc.example.id
  zone_id      = data.alicloud_nas_zones.example.zones[0].zone_id
}

resource "alicloud_nas_file_system" "example" {
  protocol_type    = "cpfs"
  storage_type     = "advance_200"
  file_system_type = "cpfs"
  capacity         = 3600
  description      = "terraform-example"
  zone_id          = data.alicloud_nas_zones.example.zones[0].zone_id
  vpc_id           = alicloud_vpc.example.id
  vswitch_id       = alicloud_vswitch.example.id
}

resource "alicloud_nas_mount_target" "example" {
  file_system_id = alicloud_nas_file_system.example.id
  vswitch_id     = alicloud_vswitch.example.id
}
resource "random_integer" "example" {
  max = 99999
  min = 10000
}
resource "alicloud_oss_bucket" "example" {
  bucket = "example-value-${random_integer.example.result}"
  tags = {
    cpfs-dataflow = "true"
  }
}

resource "alicloud_nas_fileset" "example" {
  file_system_id   = alicloud_nas_mount_target.example.file_system_id
  description      = "terraform-example"
  file_system_path = "/example_path/"
}

resource "alicloud_nas_data_flow" "example" {
  fset_id              = alicloud_nas_fileset.example.fileset_id
  description          = "terraform-example"
  file_system_id       = alicloud_nas_file_system.example.id
  source_security_type = "SSL"
  source_storage       = join("", ["oss://", alicloud_oss_bucket.example.bucket])
  throughput           = 600
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_nas_data_flow&spm=docs.r.nas_data_flow.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The Description of the data flow. Restrictions:
  - `2` ~ `128` English or Chinese characters in length.
  - Must start with uppercase or lowercase letters or Chinese, and cannot start with `http://` and `https://`.
  - Can contain numbers, semicolons (:), underscores (_), or dashes (-).
* `auto_refresh` - (Optional, Computed, Set, Available since v2.9.0) The auto refresh configuration of the data flow. Only takes effect for CPFS (`cpfs-`) file systems. See [`auto_refresh`](#auto_refresh) below. `CreateDataFlow` accepts up to `10` directories; `ApplyDataFlowAutoRefresh` accepts at most `5` paths per request, so larger additions are sent in batches.

  -> **NOTE:** When `auto_refresh` is omitted, the provider keeps the auto refresh directories that already exist on the server instead of removing them. Set `auto_refresh = []` to remove all existing auto refresh directories.
* `auto_refresh_interval` - (Optional, Computed, Int, Available since v2.9.0) The interval of the auto refresh. Unit: minutes. Valid values: `5` to `525600`. Default value: `10`.

  -> **NOTE:** The service applies this parameter only for CPFS (`cpfs-`) file systems while `auto_refresh` directories exist. A non-default value without any `auto_refresh` directory is rejected when known at plan time, otherwise when the configuration is resolved at apply time.
* `auto_refresh_policy` - (Optional, Computed, String, Available since v2.9.0) The auto refresh policy. Valid values: `None` (source updates are not imported automatically; use a data flow task to import them) and `ImportChanged` (source updates are imported automatically). Default value: `None`.

  -> **NOTE:** The service applies this parameter only for CPFS (`cpfs-`) file systems while `auto_refresh` directories exist. A non-default value without any `auto_refresh` directory is rejected when known at plan time, otherwise when the configuration is resolved at apply time.
* `dry_run` - (Optional, Bool) Specifies whether to perform a dry run. Only `false` is supported. Setting this parameter to `true` fails at apply time before any API request is sent, because a dry-run precheck cannot be represented as a Terraform-managed lifecycle operation. Default value: `false`.

  -> **NOTE:** Previous provider versions sent the `DryRun` parameter for `dry_run = true`, which could not create a usable Terraform resource. Set `dry_run` to `false` or remove it.
* `file_system_id` - (Required, ForceNew, String) The ID of the file system.
  - The IDs of CPFS file systems must start with `cpfs-`. Example: `cpfs-125487****`.
  - The IDs of CPFS for LINGJUN file systems must start with `bmcpfs-`. Example: `bmcpfs-0015****`.

  -> **NOTE:** CPFS is not supported on the international site.
* `file_system_path` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The path in the CPFS file system. The path must start and end with `/` and be an existing directory. The value ranges from `1` to `1023` characters in length.

  -> **NOTE:** This parameter is required for CPFS for LINGJUN file systems.
* `fset_id` - (Optional, ForceNew, String) The ID of the Fileset.

  -> **NOTE:** This parameter is required for CPFS file systems and is omitted for CPFS for LINGJUN (`bmcpfs-`) file systems unless explicitly configured.
* `source_security_type` - (Optional, ForceNew, Computed, String) The security protection type of the source storage. If the source storage must be accessed through security protection, specify the security protection type of the source storage. Defaults to `NONE`. Valid values:
  - `NONE`: Indicates that the source storage does not need to be accessed through security protection.
  - `SSL`: Protects access through SSL certificates.
* `source_storage` - (Required, ForceNew, String) The access path of the source store. Format: `<storage type>://[<account id>:]<path>`. Among them:
  - storage type: currently only OSS is supported.
  - account id: optional. The UID of the account to which the source storage belongs. This parameter is required when you use OSS buckets across accounts.
  - `path`: the bucket name of OSS.
    * Only lowercase letters, numbers, and dashes (-) are supported and must start and end with lowercase letters or numbers.
    * `8` to `128` English characters in length.
    * Use UTF-8 coding.
    * Cannot start with `http://` and `https://`.

  -> **NOTE:** The OSS Bucket must be an existing Bucket in the current region.

  -> **NOTE:** Only CPFS for LINGJUN v2.6.0 and later support the `account id` parameter.
* `source_storage_path` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The access path in the source storage. The path must start and end with `/` and the value ranges from `1` to `1023` characters in length.

  -> **NOTE:** This parameter is only supported for CPFS for LINGJUN (`bmcpfs-`) file systems, where it is required.
* `status` - (Optional, Computed, String) The status of the Data flow. Valid values: `Running`, `Stopped`.
* `throughput` - (Optional, Computed, Int) The maximum transmission bandwidth of data flow, unit: `MB/s`. Valid values: `1200`, `1500`, `600`.

  -> **NOTE:** This parameter is required for CPFS file systems and is omitted for CPFS for LINGJUN (`bmcpfs-`) file systems unless explicitly configured. For CPFS for LINGJUN, removing `throughput` after explicitly configuring it preserves the current remote value instead of sending `0`; set another valid value to change it.

  -> **NOTE:** The transmission bandwidth of data flow must be less than the IO bandwidth of the file system.

---

### `auto_refresh`

The `auto_refresh` block supports the following:

-> **NOTE:** Auto refresh changes (adding or removing directories, or changing the policy or interval) require a `Running` data flow; the provider temporarily starts a `Stopped` data flow, applies the changes (adding paths sends `ApplyDataFlowAutoRefresh` in batches of at most `5` paths) and stops it again afterwards. Each API call typically takes 2 to 5 minutes, so changing a `Stopped` data flow can take about 15 minutes (the default `update` timeout is 20 minutes).

* `refresh_path` - (Optional, String, Available since v2.9.0) The auto refresh directory. The directory must start and end with `/`, be an existing directory on CPFS and be located in the Fileset directory of the data flow. The value ranges from `1` to `1023` characters in length. Each configured `auto_refresh` element must set a non-empty `refresh_path`; use `auto_refresh = []` to remove all existing directories.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID of Data Flow. The value formats as `<file_system_id>:<data_flow_id>`.
* `data_flow_id` - (String) The ID of the Data flow.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the Data Flow.
* `update` - (Defaults to 20 mins) Used when update the Data Flow. Updates that combine several data flow operations (for example modifying the data flow, starting or stopping it, and applying several auto refresh directories) may need a larger `timeouts.update` value.
* `delete` - (Defaults to 10 mins) Used when delete the Data Flow.

## Import

File Storage (NAS) Data Flow can be imported using the id, which consists of file_system_id and data_flow_id, e.g.

```shell
$ terraform import alicloud_nas_data_flow.example <file_system_id>:<data_flow_id>
```
