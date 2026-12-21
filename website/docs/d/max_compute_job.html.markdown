---
subcategory: "MaxCompute"
layout: "alicloud"
page_title: "Alicloud: alicloud_max_compute_job"
description: |-
  Provides information about an Alibaba Cloud MaxCompute job.
---

# alicloud_max_compute_job

The `alicloud_max_compute_job` data source reads an existing MaxCompute job by its instance ID. MaxCompute jobs are transient runtime entities, so this data source does not create, update, or delete jobs.

For information on the API and its fields, see [GetJobInfo](https://www.alibabacloud.com/help/en/maxcompute/developer-reference/api-maxcompute-2022-01-04-getjobinfo).

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "instance_id" {
  description = "The instance ID of an existing MaxCompute job in the provider region."
  type        = string
  nullable    = false
}

data "alicloud_max_compute_job" "example" {
  instance_id = var.instance_id
}

output "job_status" {
  value = data.alicloud_max_compute_job.example.status
}

output "job_type" {
  value = data.alicloud_max_compute_job.example.job_type
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The instance ID of the MaxCompute job. This is the `instanceId` path parameter of the GetJobInfo API.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (Read-Only, String) The ID of the data source, set to the job instance ID.
* `tenant_id` - (Read-Only, String) The ID of the tenant to which the job belongs.
* `region` - (Read-Only, String) The region where the job runs.
* `job_owner` - (Read-Only, String) The owner of the job.
* `project` - (Read-Only, String) The name of the MaxCompute project to which the job belongs.
* `job_type` - (Read-Only, String) The type of the job.
* `priority` - (Read-Only, Int) The priority of the job.
* `status` - (Read-Only, String) The status of the job.
* `quota_nickname` - (Read-Only, String) The nickname of the compute quota used by the job.
* `quota_type` - (Read-Only, String) The type of the compute quota used by the job.
* `cu_usage` - (Read-Only, Int) The CU-hours consumed by the job. Only available for finished jobs.
* `memory_usage` - (Read-Only, Int) The memory-hours consumed by the job. Only available for finished jobs.
* `submitted_at_time` - (Read-Only, Int) The job submission time as a Unix timestamp in seconds.
* `waiting_time` - (Read-Only, Int) The waiting duration from job submission to job start, in seconds.
* `running_at_time` - (Read-Only, Int) The time when the job started running, as a Unix timestamp in seconds.
* `running_time` - (Read-Only, Int) The running duration from job start to job end, in seconds.
* `end_at_time` - (Read-Only, Int) The job end time as a Unix timestamp in seconds.
* `total_time` - (Read-Only, Int) The total duration from job submission to job end, in seconds.
* `signature` - (Read-Only, String) The SQL job signature.
* `ext_plant_from` - (Read-Only, String) The upstream platform from which the job was submitted.
* `ext_node_id` - (Read-Only, String) The upstream node ID associated with the job.
* `ext_node_on_duty` - (Read-Only, String) The account ID of the task owner.
* `input_bytes` - (Read-Only, Float) The amount of data scanned by the job.
* `scene_results` - (Read-Only, List) The intelligent diagnosis results of the job. See [`scene_results`](#scene_results) below.
* `job_sub_status_list` - (Read-Only, List) The list of sub-statuses in the job lifecycle. See [`job_sub_status_list`](#job_sub_status_list) below.

---

### `scene_results`

Each `scene_results` element exports the following attributes:

* `scene_tag` - (Read-Only, String) The intelligent diagnosis result tag.
* `scene` - (Read-Only, String) The intelligent diagnosis scene.
* `type` - (Read-Only, String) The intelligent diagnosis result type.
* `summary` - (Read-Only, String) The brief description of the intelligent diagnosis result.
* `description` - (Read-Only, String) The detailed description of the intelligent diagnosis result.
* `params` - (Read-Only, Map) The diagnosis parameters. This is returned only for applicable diagnosis scenes.

---

### `job_sub_status_list`

Each `job_sub_status_list` element exports the following attributes:

* `code` - (Read-Only, Int) The code of the job sub-status.
* `start_time` - (Read-Only, String) The start time of the job sub-status.
* `description` - (Read-Only, String) The description of the job sub-status.
