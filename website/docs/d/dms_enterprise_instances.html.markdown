---
subcategory: "DMS Enterprise"
layout: "alicloud"
page_title: "Alicloud: alicloud_dms_enterprise_instances"
sidebar_current: "docs-alicloud-datasource-dms-enterprise-instances"
description: |-
    Provides a list of available DMS Enterprise Instances.
---

# alicloud_dms_enterprise_instances

This data source provides a list of DMS Enterprise Instances in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.88.0.

## Example Usage

```terraform
# Declare the data source
data "alicloud_dms_enterprise_instances" "dms_enterprise_instances_ds" {
  net_type      = "CLASSIC"
  instance_type = "mysql"
  env_type      = "test"
  name_regex    = "tf_testAcc"
  output_file   = "dms_enterprise_instances.json"
}

output "first_database_instance_id" {
  value = "${data.alicloud_dms_enterprise_instances.dms_enterprise_instances_ds.instances.0.instance_id}"
}
```

## Argument Reference

The following arguments are supported:

* `status` - (Optional, String) Filter the results by status of the DMS Enterprise Instances. Valid values: `NORMAL`, `UNAVAILABLE`, `DELETED`, `DISABLE`.
* `env_type` - (Optional, String) The type of the environment to which the database instance belongs.
* `instance_source` - (Optional, String) The source of the database instance.
* `instance_type` - (Optional, String) The type of the database instance.
* `net_type` - (Optional, String) The network type of the database instance. Valid values: `CLASSIC` and `VPC`. For more information about the valid values, see the description of the RegisterInstance operation.
* `search_key` - (Optional, String) The keyword used to query database instances.
* `tid` - (Optional, Int) The ID of the tenant in Data Management (DMS) Enterprise.
* `name_regex` - (Optional, String, Available since v1.100.0) A regex string to filter the results by the DMS Enterprise Instance `instance_alias`. It conflicts with `instance_alias_regex`.
* `instance_alias_regex` - (Optional, String) A regex string to filter the results by the DMS Enterprise Instance `instance_alias`. It conflicts with `name_regex`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `ids` - (List) A list of DMS Enterprise IDs (Each of them consists of host:port).
* `names` - (List) A list of DMS Enterprise names.
* `instances` - A list of KMS keys.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The ID of the DMS Enterprise Instance.
* `data_link_name` - (String) The name of the data link for the database instance.
* `database_password` - (String) The logon password of the database instance.
* `database_user` - (String) The logon username of the database instance.
* `dba_id` - (String) The ID of the database administrator (DBA) of the database instance.
* `dba_nick_name` - (String) The nickname of the DBA.
* `ddl_online` - (Int) Indicates whether the online data description language (DDL) service was enabled for the database instance.
* `ecs_instance_id` - (String) The ID of the Elastic Compute Service (ECS) instance to which the database instance belongs.
* `ecs_region` - (String) The region where the database instance resides.
* `env_type` - (String) The type of the environment to which the database instance belongs..
* `export_timeout` - (Int) The timeout period for exporting the database instance.
* `host` - (String) The endpoint of the database instance.
* `instance_alias` - (String) The alias of the database instance.
* `instance_id` - (String) The ID of the database instance.
* `instance_name` - (String) The name of the database instance.
* `instance_source` - (String) The ID of the database instance.
* `instance_type` - (String) The ID of the database instance.
* `port` - (Int) The connection port of the database instance.
* `query_timeout` - (Int) The timeout period for querying the database instance.
* `safe_rule_id` - (String) The ID of the security rule for the database instance.
* `sid` - (String) The system ID (SID) of the database instance.
* `status` - (String) The status of the database instance.
* `use_dsql` - (Int) Indicates whether cross-database query was enabled for the database instance.
* `vpc_id` - (String) The ID of the Virtual Private Cloud (VPC) to which the database instance belongs.
