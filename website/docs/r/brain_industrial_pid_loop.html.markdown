---
subcategory: "Brain Industrial"
layout: "alicloud"
page_title: "Alicloud: alicloud_brain_industrial_pid_loop"
sidebar_current: "docs-alicloud-resource-brain-industrial-pid-loop"
description: |-
  Provides a Alicloud Brain Industrial Pid Loop resource.
---

# alicloud_brain_industrial_pid_loop

Provides a Brain Industrial Pid Loop resource.

-> **NOTE:** Available since v1.117.0.

-> **DEPRECATED:**  This resource has been deprecated from version `1.229.1`.

## Example Usage

Basic Usage

```terraform
resource "alicloud_brain_industrial_pid_loop" "example" {
  pid_loop_configuration = "YourLoopConfiguration"
  pid_loop_dcs_type      = "standard"
  pid_loop_is_crucial    = true
  pid_loop_name          = "tf-example"
  pid_loop_type          = "0"
  pid_project_id         = "856c6b8f-ca63-40a4-xxxx-xxxx"
}

```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_brain_industrial_pid_loop&spm=docs.r.brain_industrial_pid_loop.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:
* `pid_loop_configuration` - (Required, String) The configuration of the PID loop, in JSON format. The object contains the following keys:
  - `baseParam` - (Object) The basic controller parameters. The object includes fields such as `op`, `pv`, `sp`, `sampleTime`, `openLoopTime`, `suitCtrlTime`, `forwardController`, `integral`, `splitRangeControl`, `kp`, `kd`, `ti`, `td`, `opParam`, `pvRange` and `spOperate`.
  - `identParam` - (Object) The model identification parameters, including `delay` and `modelType`.
  - `resetParam` - (Object) The reset parameters, including `ctrlMode` and `ctrlStuc`.

  For example, `{"baseParam":{"op":"PIDBenchmark.FOPDT_OP","pv":"PIDBenchmark.FOPDT_PV","sp":"PIDBenchmark.FOPDT_SP","sampleTime":5,"openLoopTime":150,"suitCtrlTime":100,"forwardController":false,"integral":false,"splitRangeControl":false,"kp":{},"kd":{"tagValue":"20"},"ti":{},"td":{}},"identParam":{"delay":10,"modelType":3},"resetParam":{"ctrlMode":0,"ctrlStuc":1}}`.
* `pid_loop_dcs_type` - (Required, ForceNew, String) The dcs type of Pid Loop. Valid values: `standard`.
* `pid_loop_desc` - (Optional, String) The desc of Pid Loop.
* `pid_loop_is_crucial` - (Required, Bool) Whether is crucial Pid Loop.
* `pid_loop_name` - (Required, String) The name of Pid Loop.
* `pid_loop_type` - (Required, String) The type of Pid Loop. Valid values: `0`, `1`, `2`, `3`, `4`, `5`.
* `pid_project_id` - (Required, String) The pid project id.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Pid Loop.
* `status` - (String) The status of Pid Loop.

## Import

Brain Industrial Pid Loop can be imported using the id, e.g.

```shell
$ terraform import alicloud_brain_industrial_pid_loop.example <id>
```
