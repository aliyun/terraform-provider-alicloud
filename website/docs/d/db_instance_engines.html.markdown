---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_db_instance_engines"
sidebar_current: "docs-alicloud-datasource-db-instance-engines"
description: |-
    Provides a list of RDS instacne engines resource info.
---

# alicloud_db_instance_engines

This data source provides the RDS instance engines resource available info of Alibaba Cloud.

-> **NOTE:** Available since v1.46.0+

## Example Usage

```terraform
data "alicloud_db_instance_engines" "resources" {
  instance_charge_type = "PostPaid"
  engine               = "MySQL"
  engine_version       = "5.6"
  output_file          = "./engines.txt"
}

output "first_db_category" {
  value = "${data.alicloud_db_instance_engines.resources.instance_engines.0.category}"
}
```

## Argument Reference

The following arguments are supported:

* `zone_id` - (Optional, String) The Zone to launch the DB instance.
* `instance_charge_type` - (Optional, String) Filter the results by charge type. Valid values: `PrePaid` and `PostPaid`. Default to `PostPaid`.
* `engine` - (Optional, String) Database type. Valid values: `MariaDB`, `MySQL`, `PPAS`, `PostgreSQL`, `SQLServer`. If not set, it will match all of engines.
* `engine_version` - (Optional, String) Database version required by the user. Value options can refer to the latest docs [detail info](https://www.alibabacloud.com/help/doc-detail/26228.htm) `EngineVersion`.
* `category` - (Optional, String, Available in 1.134.0+) DB Instance category. the value like [`Basic`, `HighAvailability`, `Finance`, `AlwaysOn`], [detail info](https://www.alibabacloud.com/help/doc-detail/69795.htm). Valid values: `Basic`, `HighAvailability`, `AlwaysOn`, `Finance`.
* `db_instance_storage_type` - (Optional, String, Available in 1.134.0+) The DB instance storage space required by the user. Valid values: `cloud_ssd`, `local_ssd`, `cloud_essd`, `cloud_essd2`, `cloud_essd3`.
* `multi_zone` - (Optional, Bool, Available in v1.48.0+) Whether to show multi available zone. Default false to not show multi availability zone.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform apply`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of engines.
* `instance_engines` - A list of Rds available resource.

---

### `instance_engines`

The instance_engines supports the following attributes:

* `zone_ids` - A list of Zone to launch the DB instance.
* `engine` - (String) Database type.
* `engine_version` - (String) DB Instance version.
* `category` - (String) DB Instance category.

---

### `instance_engines-zone_ids`

The zone_ids supports the following attributes:

* `id` - (String) The Zone to launch the DB instance
* `sub_zone_ids` - (List) A list of sub zone ids which in the id - e.g If `id` is `cn-beijing-MAZ5(a,b)`, `sub_zone_ids` will be `["cn-beijing-a", "cn-beijing-b"]`.
