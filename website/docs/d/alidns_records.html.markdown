---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_alidns_records"
sidebar_current: "docs-alicloud-datasource-alidns-records"
description: |-
    Provides a list of domain records available to the Alidns.
---

# alicloud_alidns_records

This data source provides a list of Alidns Domain Records in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.86.0.

## Example Usage

```terraform
data "alicloud_alidns_records" "records_ds" {
  domain_name = "xiaozhu.top"
  ids         = ["1978593525779****"]
  type        = "A"
  output_file = "records.txt"
}

output "first_record_id" {
  value = "${data.alicloud_alidns_records.records_ds.records.0.record_id}"
}
```

## Argument Reference

The following arguments are supported:

* `domain_name` - (Required, String) The domain name associated to the records.
* `type` - (Optional, String) Record type. Valid values: `A`, `NS`, `MX`, `TXT`, `CNAME`, `SRV`, `AAAA`, `CAA`, `REDIRECT_URL`, `FORWORD_URL`.
* `line` - (Optional, String) ISP line. For checking all resolution lines enumeration please visit [Alibaba Cloud DNS doc](https://www.alibabacloud.com/help/en/dns/resolve-line-enumeration) Default Value: `default`.
* `status` - (Optional, String) Record status. Valid values: `ENABLE` and `DISABLE`. Default Value: `ENABLE`.
* `ids` - (Optional, Computed, List) A list of record IDs.
* `direction` - (Optional, String) Sorting direction. Valid values: `DESC`,`ASC`. Default to `AESC`.
* `group_id` - (Optional, Int) Domain name group ID.
* `key_word` - (Optional, String) Keywords.
* `lang` - (Optional, String) User language.
* `order_by` - (Optional, String) Sort by. Sort from newest to oldest according to the time added by resolution.
* `rr_key_word` - (Optional, String) The keywords recorded by the host are searched according to the `%RRKeyWord%` mode, and are not case sensitive.
* `search_mode` - (Optional, String) Search mode, Valid values: `LIKE`, `EXACT`, `ADVANCED`, `LIKE` (fuzzy), `EXACT` (accurate) search supports KeyWord field, `ADVANCED` (advanced) mode supports other fields.
* `type_key_word` - (Optional, String) Analyze type keywords, search by full match, not case sensitive.
* `value_key_word` - (Optional, String) The keywords of the recorded value are searched according to the `%ValueKeyWord%` mode, and are not case sensitive.
* `rr_regex` - (Optional, String) Host record regex.
* `value_regex` - (Optional, String) Host record value regex.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of record IDs.
* `records` - A list of records.

---

### `records`

The records supports the following attributes:

* `id` - (String) ID of the resource.
* `record_id` - (String) ID of the record.
* `domain_name` - (String) Name of the domain record belongs to.
* `rr` - (String) Host record of the domain.
* `value` - (String) Host record value of the domain.
* `type` - (String) Type of the record.
* `ttl` - (Int) TTL of the record.
* `priority` - (Int) Priority of the `MX` record.
* `line` - (String) ISP line of the record.
* `status` - (String) Status of the record.
* `locked` - (Bool) Indicates whether the record is locked.
* `remark` - (String) The remark of the domain record.

  -> **NOTE:** Available in 1.144.0+.
