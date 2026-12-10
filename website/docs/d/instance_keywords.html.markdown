---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_instance_keywords"
sidebar_current: "docs-alicloud-datasource-instance-keywords"
description: |-
  Operation to query the reserved keywords of an ApsaraDB RDS instance. The reserved keywords cannot be used for the usernames of accounts or the names of databases.
---

# alicloud_instance_keywords

Operation to query the reserved keywords of an ApsaraDB RDS instance. The reserved keywords cannot be used for the usernames of accounts or the names of databases.

-> **NOTE:** Available since v1.196.0+

## Example Usage

```terraform
data "alicloud_instance_keywords" "resources" {
  key         = "account"
  output_file = "./classes.txt"
}

output "account_keywords" {
  value = "${data.alicloud_instance_keywords.resources.keywords.0}"
}
```

## Argument Reference

The following arguments are supported:

* `key` - (Required, String) The type of reserved keyword to query. Valid values: `account`, `database`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform apply`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of keywords.
* `keywords` - (List) An array that consists of reserved keywords.
