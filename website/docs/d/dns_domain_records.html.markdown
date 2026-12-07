---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_dns_domain_records"
sidebar_current: "docs-alicloud-datasource-dns-domain-records"
description: |-
    Provides a list of records available to the domain.
---

# alicloud_dns_domain_records

-> **DEPRECATED:** This data source has been deprecated from [v1.3.2](https://github.com/alibaba/terraform-provider/releases/tag/V1.3.2). Please use the data source `alicloud_dns_records` instead.

## Argument Reference

The following arguments are supported:

* `domain_name` - (Required, String) The domain name associated with the records.
* `host_record_regex` - (Optional, String) A regex string to filter results by host record.
* `value_regex` - (Optional, String) A regex string to filter results by record value.
* `type` - (Optional, String) The type of the domain record. Valid values: `A`, `NS`, `MX`, `TXT`, `CNAME`, `SRV`, `AAAA`, `CAA`, `REDIRECT_URL` and `FORWORD_URL`.
* `line` - (Optional, String) The ISP line of the record.
* `status` - (Optional, String) The status of the record. Valid values: `enable` and `disable`.
* `is_locked` - (Optional, Bool) Whether the record is locked.
* `ids` - (Optional, Computed, List) A list of record IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `urls` - (List) A list of record URLs.
* `records` - A list of records.

---

### `records`

The records supports the following attributes:

* `record_id` - (String) The ID of the record.
* `domain_name` - (String) The domain name associated with the record.
* `host_record` - (String) The host record.
* `type` - (String) The type of the record.
* `value` - (String) The value of the record.
* `ttl` - (Float) The TTL of the record.
* `priority` - (Int) The priority of the MX record.
* `line` - (String) The ISP line of the record.
* `status` - (String) The status of the record.
* `locked` - (Bool) Whether the record is locked.
