---
subcategory: "ROS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ros_change_set"
description: |-
  Provides a Alicloud ROS Change Set resource.
---

# alicloud_ros_change_set

Provides a ROS Change Set resource.

For information about ROS Change Set and how to use it, see [What is Change Set](https://www.alibabacloud.com/help/doc-detail/131051.htm).

-> **NOTE:** Available since v1.105.0.

-> **NOTE:** One of the input parameters `template_body`, `template_url` should be specified.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ros_change_set&exampleId=1c4bfc18-d876-86f4-2360-4f0b62444fa17265b398&activeTab=example&spm=docs.r.ros_change_set.0.1c4bfc18d8&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_ros_change_set" "example" {
  change_set_name = "example_value"
  stack_name      = "tf-example-${random_integer.default.result}"
  change_set_type = "CREATE"
  description     = "Test From Terraform"
  template_body   = "{\"ROSTemplateFormatVersion\":\"2015-09-01\"}"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ros_change_set&spm=docs.r.ros_change_set.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `change_set_name` - (Required, ForceNew, String) The name of the change set.  The name can be up to 255 characters in length and can contain digits, letters, hyphens (-), and underscores (_). It must start with a letter.
* `change_set_type` - (Optional, ForceNew, String) The type of the change set. Defaults to `UPDATE`. Valid values:  `CREATE`: creates a change set for a new stack. UPDATE: creates a change set for an existing stack. IMPORT: creates a change set for a new stack or an existing stack to import non-ROS-managed resources. If you create a change set for a new stack, ROS creates a stack that has a unique stack ID. The stack is in the REVIEW_IN_PROGRESS state until you execute the change set.  You cannot use the UPDATE type to create a change set for a new stack or the CREATE type to create a change set for an existing stack.
* `description` - (Optional, ForceNew, String) The description of the change set. The description can be up to 1,024 bytes in length.
* `disable_rollback` - (Optional, ForceNew, Bool) Specifies whether to disable rollback on stack creation failure. Defaults to `false`. Valid values:  `true`: disables rollback on stack creation failure. false: enables rollback on stack creation failure. Note This parameter takes effect only when ChangeSetType is set to CREATE or IMPORT.
* `notification_urls` - (Optional, ForceNew, Set) The notification urls.
* `parameters` - (Optional, ForceNew, Computed, Set) Parameters. See [`parameters`](#parameters) below. **Note: The parameter is immutable after resource creation; changing it forces a new resource.**
* `ram_role_name` - (Optional, ForceNew, String) The ram role name.
* `replacement_option` - (Optional, ForceNew, String) Specifies whether to allow replacement updates. Defaults to `Disabled`. Valid values: `Enabled`: allows replacement updates. `Disabled`: disallows replacement updates. Note Modification updates take precedence over replacement updates. This parameter takes effect only when ChangeSetType is set to UPDATE.
* `stack_id` - (Optional, ForceNew, Computed, String) The ID of the stack for which you want to create the change set. ROS generates the change set by comparing the stack information with the information that you submit, such as a modified template or different inputs.
* `stack_name` - (Optional, ForceNew, Computed, String) The name of the stack for which you want to create the change set.  The name can be up to 255 characters in length and can contain digits, letters, hyphens (-), and underscores (_). It must start with a letter.  Note This parameter takes effect only when ChangeSetType is set to CREATE or IMPORT.
* `stack_policy_body` - (Optional, ForceNew, String) The stack policy body, as a JSON string of 1 to 16,384 bytes. The policy contains a `Statement` array whose elements support `Effect` (for example `Allow`), `Action` (for example `Update:*`), `Resource` (logical resource IDs or `*`) and `Principal` (for example `*`). For example: `{"Statement":[{"Effect":"Allow","Action":"Update:*","Principal":"*","Resource":"*"}]}`.
* `stack_policy_during_update_body` - (Optional, ForceNew, String) The temporary stack policy that overrides the current stack policy during a stack update, as a JSON string of 1 to 16,384 bytes. It uses the same `Statement` structure as `stack_policy_body`, with `Effect`, `Action`, `Resource` and `Principal` fields. This parameter takes effect only when the change set type is `UPDATE`. For example: `{"Statement":[{"Effect":"Allow","Action":"Update:*","Principal":"*","Resource":"*"}]}`.
* `stack_policy_during_update_url` - (Optional, ForceNew, String) The stack policy during update url.
* `stack_policy_url` - (Optional, ForceNew, String) The stack policy url.
* `template_body` - (Optional, ForceNew, String) The structure that contains the template body. The template body must be 1 to 524,288 bytes in length.  If the length of the template body is longer than required, we recommend that you add parameters to the HTTP POST request body to avoid request failures due to excessive length of URLs.  You can specify one of TemplateBody or TemplateURL parameters, but you cannot specify both of them.
* `template_url` - (Optional, ForceNew, String) The template url.
* `timeout_in_minutes` - (Optional, ForceNew, Computed, Int) Timeout In Minutes.
* `use_previous_parameters` - (Optional, ForceNew, Bool) The use previous parameters.

---

### `parameters`

The parameters supports the following:

* `parameter_key` - (Required, String) The parameter key.
* `parameter_value` - (Required, Sensitive, String) The parameter value. This field is sensitive and is masked in debug logs.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Change Set. Value as `change_set_id`.
* `status` - (String) The status of the change set.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 11 mins) Used when creating the ROS ChangeSet (until it reaches the initial `CREATE_COMPLETE` status).

## Import

ROS Change Set can be imported using the id, e.g.

```shell
$ terraform import alicloud_ros_change_set.example <change_set_id>
```
