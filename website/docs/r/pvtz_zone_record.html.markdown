---
subcategory: "PrivateZone"
layout: "alicloud"
page_title: "Alicloud: alicloud_pvtz_zone_record"
description: |-
  Provides a Alicloud Private Zone Record resource.
---

# alicloud_pvtz_zone_record

Provides a Private Zone Record resource.

-> **NOTE:** Terraform will auto Create a Private Zone Record while it uses `alicloud_pvtz_zone_record` to build a Private Zone Record resource.

-> **NOTE:** Available since v1.13.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_pvtz_zone_record&exampleId=1fbd4f2b-0596-6f50-2480-be3283dbcbd9321e666e&activeTab=example&spm=docs.r.pvtz_zone_record.0.1fbd4f2b05&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_pvtz_zone" "zone" {
  zone_name = "terraform-example.com"
}

resource "alicloud_pvtz_zone_record" "foo" {
  zone_id = alicloud_pvtz_zone.zone.id
  rr      = "www"
  type    = "CNAME"
  value   = "bbb.test.com"
  ttl     = 60
  line    = "default"
}

```

AAAA (IPv6) Record

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_pvtz_zone_record&exampleId=7115d7c8-ae5e-a2df-d6c4-ddcf9ab999ba75a7ef03&activeTab=example&spm=docs.r.pvtz_zone_record.1.7115d7c8ae&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_pvtz_zone" "zone" {
  zone_name = "terraform-example-aaaa.com"
}

resource "alicloud_pvtz_zone_record" "foo" {
  zone_id = alicloud_pvtz_zone.zone.id
  rr      = "www"
  type    = "AAAA"
  value   = "2001:db8::1"
  ttl     = 60
}

```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_pvtz_zone_record&spm=docs.r.pvtz_zone_record.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `zone_id` - (Required, ForceNew, String) The name of the Private Zone Record.
* `lang` - (Optional, String, Available since v1.109.0) User language.
* `line` - (Optional, Computed, String, Available since v2.9.0) The resolution line of the Private Zone Record. When a record is created without this argument the service assigns `default`, which answers queries that do not match another line; for an existing or imported record with a non-default line, omitting the argument keeps the value returned by the service and plans no change. Non-default lines are supported only for an acceleration zone (`dns_group = "FAST_ZONE"` on `alicloud_pvtz_zone`): for a custom line, set this argument to the `line_id` of an `alicloud_pvtz_custom_line` resource; Alibaba Cloud lines use their line code. Changing this argument updates the record in place. Every call to `UpdateZoneRecord` sends the record's current `line` (including updates that change only `ttl`), so the record stays on its current line.
* `resource_record` - (Optional, Deprecated since v1.109.0, String) The resource record of the Private Zone Record. This parameter conflicts with `rr`.
* `rr` - (Optional, Computed, String) The rr of the Private Zone Record. This parameter conflicts with `resource_record`.
* `type` - (Required, String) The type of the Private Zone Record. Valid values: `A`, `AAAA`, `CNAME`, `MX`, `PTR`, `SRV`, `TXT`.
* `value` - (Required, String) The value of the Private Zone Record.
* `ttl` - (Optional, Int) The ttl of the Private Zone Record. Default to `60`.
* `priority` - (Optional, Int) The priority of the Private Zone Record. At present, only can "MX" record support it. Valid values: `0-99`; the service requires `1-99` for `MX` records and returns `0` for other record types. Default to `1`.
* `remark` - (Optional, String, Available since v1.103.2) The remark of the Private Zone Record.
* `status` - (Optional, String, Available since v1.109.0) Resolve record status. Defaults to `ENABLE`. Supported values:
  - `ENABLE`: enable resolution.
  - `DISABLE`: pause parsing.
* `user_client_ip` - (Optional, String, Available since v1.109.0) The user client ip of the Private Zone Record.

## Attributes Reference

The following attributes are exported:

* `id` - This ID of this resource. The value is formate as `<record_id>:<zone_id>`.
* `record_id` - (String) The Private Zone Record ID.

## Timeouts

-> **NOTE:** Available since v1.109.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 1 mins) Used when creating the Private Zone Record.
* `update` - (Defaults to 1 mins) Used when updating the Private Zone Record.
* `delete` - (Defaults to 1 mins) Used when terminating the Private Zone Record.

## Import

Private Zone Record can be imported using the id, e.g.

```shell
$ terraform import alicloud_pvtz_zone_record.example abc123456
```
