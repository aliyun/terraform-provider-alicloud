---
subcategory: "Operation Orchestration Service (OOS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_oos_parameter"
description: |-
  Provides a Alicloud OOS Parameter resource.
---

# alicloud_oos_parameter

Provides a OOS Parameter resource.

For information about OOS Parameter and how to use it, see [What is Parameter](https://www.alibabacloud.com/help/en/doc-detail/183408.html).

-> **NOTE:** Available since v1.147.0.

-> **NOTE:** The `value_wo` and `value_wo_version` arguments require Terraform v1.11.0 or later. When `value_wo` is in use, `value` reads back empty because it is not stored in the state or plan.

-> **NOTE:** The `value` and `constraints` arguments use different encodings. `value` is a plain string; when `type` is `StringList`, separate the elements with commas (for example, `cn-hangzhou,cn-beijing` contains two elements) instead of encoding them as a JSON array string. `constraints` is a JSON-encoded string object, which can be built with `jsonencode({...})` in HCL.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_oos_parameter&exampleId=3aea8481-9b29-fa6a-4e8f-661e97dee31f8a427d9c&activeTab=example&spm=docs.r.oos_parameter.0.3aea84819b&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_oos_parameter" "example" {
  parameter_name = "my-Parameter"
  type           = "String"
  value          = "example_value"
  description    = "example_value"
  tags = {
    Created = "TF"
    For     = "OosParameter"
  }
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.groups.0.id
}

```

### StringList Usage With Constraints

The following example creates a `StringList` parameter whose value contains two regions and sets `constraints` as a JSON-encoded string object.

```terraform
resource "alicloud_oos_parameter" "string_list" {
  parameter_name = "my-RegionList"
  type           = "StringList"
  value          = "cn-hangzhou,cn-beijing"
  constraints = jsonencode({
    AllowedValues  = ["cn-hangzhou", "cn-beijing"]
    AllowedPattern = "^cn-[a-z-]+(,cn-[a-z-]+)*$"
  })
}
```

In this example, `value` is the comma-separated string `cn-hangzhou,cn-beijing` (two elements), and `constraints` is a JSON string object validated by the OOS service. An invalid value is `value = "cn-hangzhou,invalid-region"`, which does not satisfy the configured `constraints`. Do not use `value = jsonencode(["cn-hangzhou", "cn-beijing"])`: `jsonencode` produces a JSON array string such as `["cn-hangzhou","cn-beijing"]`, which is not the comma-separated `StringList` encoding.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_oos_parameter&spm=docs.r.oos_parameter.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `constraints` - (Optional, Computed, ForceNew, String) The constraints of the common parameter, as a JSON-encoded string object (for example, use `jsonencode({...})` in HCL). If omitted, the value returned by the service is used: a parameter created without `constraints` has no constraints, while a parameter imported with constraints, or with `constraints` removed from the configuration, keeps its existing `constraints`. Changing this argument forces a new resource to be created. Valid values:
  - `AllowedValues`: The value that is allowed for the common parameter. It must be an array string.
  - `AllowedPattern`: The pattern that is allowed for the common parameter. It must be a regular expression.
  - `MinLength`: The minimum length of the common parameter.
  - `MaxLength`: The maximum length of the common parameter.
* `description` - (Optional, Computed, String) The description of the common parameter. The description must be `1` to `200` characters in length.
* `parameter_name` - (Required, ForceNew, String) The name of the common parameter. The name must be `2` to `180` characters in length, and can contain letters, digits, hyphens (-), forward slashes (/) and underscores (_). It cannot start with `ALIYUN`, `ACS`, `ALIBABA`, `ALICLOUD`, or `OOS`.
* `resource_group_id` - (Optional, Computed, String) The ID of the Resource Group.
* `type` - (Required, ForceNew, String) The data type of the common parameter. Valid values: `String` and `StringList`.
* `value` - (Optional, Computed, String) The value of the common parameter. The value must be `1` to `4096` characters in length. For `type = "StringList"`, specify elements separated by commas, for example `value1,value2`; do not use a JSON array string. Exactly one of `value` and `value_wo` can be set.
* `value_wo` - (Optional, WriteOnly, String, Available since v2.0.0-beta5) The write-only value of the common parameter. It is only sent to the server when the resource is created or updated and is never stored in the state or plan. The value must be `1` to `4096` characters in length. It requires Terraform v1.11.0 or later and must be used together with `value_wo_version`. Exactly one of `value` and `value_wo` can be set.
* `value_wo_version` - (Optional, Int, Available since v2.0.0-beta5) The version of the write-only value. The write-only value is re-sent to the server only when this argument changes, so it must be changed whenever `value_wo` changes. This parameter must be specified together with `value_wo`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Parameter. Its value is same as `parameter_name`.

## Import

OOS Parameter can be imported using the id, e.g.

```shell
$ terraform import alicloud_oos_parameter.example <parameter_name>
```
