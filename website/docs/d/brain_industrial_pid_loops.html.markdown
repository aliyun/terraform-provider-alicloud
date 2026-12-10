---
subcategory: "Brain Industrial"
layout: "alicloud"
page_title: "Alicloud: alicloud_brain_industrial_pid_loops"
sidebar_current: "docs-alicloud-datasource-brain-industrial-pid-loops"
description: |-
  Provides a list of Brain Industrial Pid Loops to the user.
---

# alicloud_brain_industrial_pid_loops

This data source provides the Brain Industrial Pid Loops of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.117.0.

-> **DEPRECATED:**  This data source has been deprecated from version `1.229.1`.

## Example Usage

Basic Usage

```terraform
data "alicloud_brain_industrial_pid_loops" "example" {
  pid_project_id = "856c6b8f-ca63-40a4-xxxx-xxxx"
  ids            = ["742a3d4e-d8b0-47c8-xxxx-xxxx"]
  name_regex     = "tf-testACC"
}

output "first_brain_industrial_pid_loop_id" {
  value = data.alicloud_brain_industrial_pid_loops.example.loops.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Whether to detail the Pid Loops. Default to `false`. When it is set to `true`, the data source will query the Pid Loop details by `GetLoop`.
* `ids` - (Optional, Computed, List)  A list of Pid Loop IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Pid Loop name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `pid_loop_name` - (Optional, String) The name of Pid Loop.
* `pid_project_id` - (Required, String) The pid project id.
* `status` - (Optional, String) The status of Pid Loop. Valid values: `0`, `1`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Pid Loop names.
* `loops` - A list of Brain Industrial Pid Loops.

---

### `loops`

The loops supports the following attributes:

* `id` - (String) The ID of the Pid Loop.
* `pid_loop_configuration` - (String) The configuration of Pid Loop.
* `pid_loop_dcs_type` - (String) The dcs type of Pid Loop.
* `pid_loop_desc` - (String) The description of Pid Loop.
* `pid_loop_id` - (String) The ID of the Pid Loop.
* `pid_loop_is_crucial` - (Bool) Whether is crucial Pid Loop.
* `pid_loop_name` - (String) The name of Pid Loop.
* `pid_loop_type` - (String) The type of Pid Loop.
* `pid_project_id` - (String) The pid project id of Pid Loop.
* `status` - (String) The status of Pid Loop.
