---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_dns_resolution_lines"
sidebar_current: "docs-alicloud-datasource-dns-domains"
description: |-
    Provides a list of domains available to the user.
---

# alicloud_dns_resolution_lines

This data source provides a list of DNS Resolution Lines in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.60.0+.

## Example Usage

```terraform
data "alicloud_dns_resolution_lines" "resolution_lines_ds" {
  line_codes  = ["cn_unicom_shanxi"]
  output_file = "support_lines.txt"
}

output "first_line_code" {
  value = "${data.alicloud_dns_resolution_lines.resolution_lines_ds.lines.0.line_code}"
}
```

## Argument Reference

The following arguments are supported:

* `domain_name` - (Optional, String) Domain Name.
* `line_codes` - (Optional, Computed, List) A list of lines codes.
* `line_display_names` - (Optional, Computed, List) A list of line display names.
* `line_names` - (Optional, List) A list of line names.
* `user_client_ip` - (Optional, String) The ip of user client.
* `lang` - (Optional, String) language.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `line_codes` - (List) A list of lines codes.
* `line_display_names` - (List) A list of line display names.
* `lines` - A list of cloud resolution line.

---

### `lines`

The lines supports the following attributes:

* `line_code` - (String) Line code.
* `line_display_name` - (String) Line display name.
* `line_name` - (String) Line name.
