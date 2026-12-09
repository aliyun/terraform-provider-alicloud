---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_dns_records"
sidebar_current: "docs-alicloud-datasource-dns-records"
description: |-
    Provides a list of records available to the dns.
---

# alicloud_dns_records

This data source provides a list of DNS Domain Records in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.0.0.

## Example Usage

```terraform
data "alicloud_dns_records" "records_ds" {
  domain_name       = "xiaozhu.top"
  is_locked         = false
  type              = "A"
  host_record_regex = "^@"
  output_file       = "records.txt"
}

output "first_record_id" {
  value = "${data.alicloud_dns_records.records_ds.records.0.record_id}"
}
```

## Argument Reference

The following arguments are supported:

* `domain_name` - (Required, String) The domain name associated to the records.
* `host_record_regex` - (Optional, String) Host record regex.
* `value_regex` - (Optional, String) Host record value regex.
* `type` - (Optional, String) Record type. Valid items are `A`, `NS`, `MX`, `TXT`, `CNAME`, `SRV`, `AAAA`, `REDIRECT_URL`, `FORWORD_URL` . Valid values: `A`, `NS`, `MX`, `TXT`, `CNAME`, `SRV`, `AAAA`, `CAA`, `REDIRECT_URL`, `FORWORD_URL`.
* `line` - (Optional, String) ISP line. Valid items are `default`, `telecom`, `unicom`, `mobile`, `oversea`, `edu`, `drpeng`, `btvn`, .etc. For checking all resolution lines enumeration please visit [Alibaba Cloud DNS doc](https://www.alibabacloud.com/help/en/doc-detail/29807.htm)
* `status` - (Optional, String) Record status. Valid items are `ENABLE` and `DISABLE`. Valid values: `enable`, `disable`.
* `is_locked` - (Optional, type: bool, Bool) Whether the record is locked or not.
* `ids` - (Optional, Computed, List, Available 1.52.2+) A list of record IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of record IDs.
* `urls` - (List) A list of entire URLs. Each item format as `<host_record>.<domain_name>`.
* `records` - A list of records.

---

### `records`

The records supports the following attributes:

* `record_id` - (String) ID of the record.
* `domain_name` - (String) Name of the domain the record belongs to.
* `host_record` - (String) Host record of the domain.
* `value` - (String) Host record value of the domain.
* `type` - (String) Type of the record.
* `ttl` - (Float) TTL of the record.
* `priority` - (Int) Priority of the `MX` record.
* `line` - (String) ISP line of the record.
* `status` - (String) Status of the record.
* `locked` - (Bool) Indicates whether the record is locked.
