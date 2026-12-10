---
subcategory: "Data Transmission Service (DTS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dts_subscription_jobs"
sidebar_current: "docs-alicloud-datasource-dts-subscription-jobs"
description: |-
  Provides a list of Dts Subscription Jobs to the user.
---

# alicloud_dts_subscription_jobs

This data source provides the Dts Subscription Jobs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.138.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dts_subscription_jobs" "ids" {}
output "dts_subscription_job_id_1" {
  value = data.alicloud_dts_subscription_jobs.ids.jobs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Subscription Job IDs.
* `name_regex` - (Optional, String) A regex string to filter results by subscription job name.
* `status` - (Optional, String) The status of the task. Valid values: `Abnormal`, `Downgrade`, `Locked`, `Normal`, `NotConfigured`, `NotStarted`, `PreCheckPass`, `PrecheckFailed`, `Prechecking`, `Retrying`, `Starting`, `Upgrade`.
* `tags` - (Optional, Map) A mapping of tags to filter results.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` to fetch detailed attributes for each subscription job, including `source_endpoint_owner_id`, `source_endpoint_role`, `subscription_data_type_ddl` and `subscription_data_type_dml`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Subscription Job IDs.
* `names` - (List) A list of Subscription Job names.
* `jobs` - A list of Dts Subscription Jobs.

---

### `jobs`

The jobs supports the following attributes:

* `id` - (String) The ID of the Subscription Job.
* `dts_instance_id` - (String) The ID of subscription job instance.
* `dts_job_id` - (String) The ID of subscription job instance.
* `dts_job_name` - (String) The name of subscription job instance.
* `create_time` - (String) The creation time of subscription job instance.
* `checkpoint` - (String) Subscription start time in Unix timestamp format.
* `db_list` - (String) Subscription object, in the format of JSON strings.
* `expire_time` -  (String) The Expiration Time. Formatting with yyyy-MM-ddTHH:mm:ssZ(UTC time).
* `payment_type` - (String) The payment type of the resource. Valid values: `Subscription`, `PayAsYouGo`.
* `source_endpoint_database_name` - (String) To subscribe to the name of the database.
* `source_endpoint_engine_name` - (String) The source database type value is MySQL or Oracle.
* `source_endpoint_user_name` - (String) The username of source database instance account.
* `source_endpoint_instance_id` - (String) The ID of source instance. Only when the type of source database instance was RDS MySQL, PolarDB-X 1.0, PolarDB MySQL, this parameter can be available and must be set.
* `source_endpoint_instance_type` - (String) The type of source instance. Valid values: `RDS`, `PolarDB`, `DRDS`, `LocalInstance`, `ECS`, `Express`, `CEN`, `dg`.
* `source_endpoint_ip` - (String) The IP of source endpoint.
* `source_endpoint_oracle_sid` - (String) The SID of Oracle Database. When the source database is self-built Oracle and the Oracle database is a non-RAC instance, this parameter is available and must be passed in.
* `source_endpoint_owner_id` - (String) The Alibaba Cloud account ID to which the source instance belongs. This parameter is only available when configuring data subscriptions across Alibaba Cloud accounts and must be passed in.
* `source_endpoint_port` - (String) The  port of source database.
* `source_endpoint_region` - (String) The region of source database.
* `source_endpoint_role` - (String) Both the authorization roles. When the source instance and configure subscriptions task of the Alibaba Cloud account is not the same as the need to pass the parameter, to specify the source of the authorization roles, to allow configuration subscription task of the Alibaba Cloud account to access the source of the source instance information.
* `status` - (String) The status of the task. Valid values: `NotStarted`, `Normal`, `Abnormal`. When a task created, it is in this state of `NotStarted`. You can specify this state of `Normal` to start the job, and specify this state of `Abnormal` to stop the job.
* `subscription_data_type_ddl` - (Bool) Whether to subscribe the DDL type of data. Valid values: `true`, `false`.
* `subscription_data_type_dml` - (Bool) Whether to subscribe the DML type of data. Valid values: `true`, `false`.
* `subscription_host` - Network information.
* `subscription_instance_network_type` - (String) The type of subscription instance network. Valid value: `classic`, `vpc`.
* `subscription_instance_vpc_id` - (String) The ID of subscription instance vpc.
* `subscription_instance_vswitch_id` - (String) The ID of subscription instance vswitch.
* `tags` - (Map) The tag of the resource.

---

### `jobs-subscription_host`

The subscription_host supports the following attributes:

* `private_host` - (String) Classic network address.
* `public_host` - (String) Public network address.
* `vpc_host` - (String) VPC network address.
