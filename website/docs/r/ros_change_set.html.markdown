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

-> **NOTE:** Creating or replacing a change set requires exactly one non-empty template source among `template_body`, `template_url`, `template_id` and `template_scratch_id`. The source-count check runs when a change set is created; for an existing change set it also runs at plan time because a replacement destroys the existing change set before it is recreated, while imported or legacy resources that still only carry minimal configuration (no configuration-only attribute recorded yet) keep refreshing, destroying and planning no changes without a template source (a plan that replaces them requires a template source like any other replacement). Template source values for an existing resource must be known at plan time so an unresolved second source cannot cause a delete before validation; an initial create can defer source validation until apply. Explicitly configured empty source strings count as unset for the source-count check; an explicitly configured `template_body = ""` is rejected at plan time when no other non-empty template source is configured, so omit `template_body` instead of setting it to an empty string. `template_version` can be specified only together with a non-empty `template_id`.

-> **NOTE:** `GetChangeSet` does not return the configuration-only attributes `notification_urls`, `parallelism`, `ram_role_name`, `replacement_option`, `resources_to_import`, `stack_policy_body`, `stack_policy_during_update_body`, `stack_policy_during_update_url`, `stack_policy_url`, `taint_resources`, `template_id`, `template_scratch_id`, `template_url`, `template_version` and `use_previous_parameters`. These parameters are not returned by the API and must be manually configured after import. Because the provider cannot verify those remote values, imported state is empty for them and declaring any of them plans a replacement on the first plan, including explicit `0` and `false` values. This recreation is required to apply the declared configuration rather than silently accepting potentially different values. After creation, later additions, changes or removals follow the normal ForceNew lifecycle. Changes made outside Terraform are not detected.

-> **NOTE:** `GetChangeSet` returns `parameters`, `resource_group_id` and `tags` when they are set, and `read` clears each of them in state when the response omits or returns an empty value; a configured ForceNew value that the service no longer returns therefore plans a replacement. The provider forwards tag keys without additional reserved-prefix filtering and records all tags returned by the API; service-side validation errors are returned unchanged.

-> **NOTE:** `disable_rollback` keeps the schema-based ForceNew behavior: removing it from the configuration plans a replacement to `false`, as in earlier provider versions. `stack_name` is Optional+Computed: `GetChangeSet` returns the stack name when the change set type is not `UPDATE`, and the provider records that response value for an unconfigured `stack_name`, so removing the argument from an existing configuration keeps the recorded value without planning a replacement; for `UPDATE` change sets a configured `stack_name` wins over the response echo. `template_body` is Optional+Computed because `GetChangeSet` returns the template body; because a replacement destroys the existing change set before it is recreated, an existing change set that has recorded its configuration-only state requires exactly one configured template source at plan time: removing `template_body` without configuring another source (`template_url`, `template_id` or `template_scratch_id`) then fails at plan time, configuring more than one source fails at plan time, and a template body read back for another configured template source is kept in state without a diff when `template_body` is omitted (an explicitly configured `template_body = ""` is rejected at plan time when no other non-empty template source is configured). For legacy or imported state that carries no configuration-only state record yet, omitting or removing `template_body` without another template source keeps the template body recorded in state and plans no replacement; configure another template source explicitly or recreate the change set to change the template. `tags` and `resource_group_id` are Optional+Computed read-back values: removing one of them from the configuration keeps the value recorded in state without planning a replacement; set the argument explicitly or recreate the change set to change it. For `UPDATE` change sets `GetChangeSet` returns the name of the referenced stack; when `stack_name` is not configured that response value is recorded as the computed value, so an `UPDATE` configuration that omits `stack_name` stays stable, and state written by earlier provider versions that recorded this response value is cleared by the provider state upgrade so an existing `UPDATE` change set without a configured `stack_name` also keeps planning no changes after upgrading.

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
* `change_set_type` - (Optional, ForceNew, String) The type of the change set. Defaults to `UPDATE`. Valid values: `CREATE` creates a change set for a new stack, `UPDATE` creates one for an existing stack, and `IMPORT` creates one for a new or existing stack to import non-ROS-managed resources. For `CREATE`, ROS creates a stack that remains in `REVIEW_IN_PROGRESS` until the change set is executed. `UPDATE` cannot create a change set for a new stack, and `CREATE` cannot create one for an existing stack.
* `description` - (Optional, ForceNew, String) The description of the change set. The description can be up to 1,024 bytes in length.
* `disable_rollback` - (Optional, ForceNew, Bool) Specifies whether to disable rollback on stack creation failure. Defaults to `false`.  Valid values:  `true`: disables rollback on stack creation failure. `false`: enables rollback on stack creation failure. Note This parameter takes effect only when `ChangeSetType` is set to `CREATE` or `IMPORT`. Removing this argument from the configuration plans a replacement to `false` (see the NOTE above).
* `notification_urls` - (Optional, ForceNew, Set) The notification URLs. Maximum number of URLs: 5. Each entry can be an HTTP POST URL of up to 1,024 bytes or `eventbridge`, which sends resource stack status change events to EventBridge. `eventbridge` is supported only in the `cn-hangzhou`, `cn-shanghai`, `cn-beijing`, `cn-hongkong` and `cn-zhangjiakou` regions. This parameter is not returned by the API and must be manually configured after import.
* `parallelism` - (Optional, ForceNew, Int, Available since v2.9.0) The maximum number of concurrent resources of the resource stack. The default value is empty and the valid values are integers greater than or equal to zero. This parameter takes effect only when `change_set_type` is set to `CREATE` or `UPDATE`. For the `CREATE` type, `0` or an omitted value does not limit ROS stacks and uses the Terraform default (usually `10`) for Terraform stacks. For the `UPDATE` type, `0` does not limit ROS stacks and uses the Terraform default (usually `10`) for Terraform stacks, while an omitted value uses the value set in the previous operation (if no value was set, ROS stacks are not limited and Terraform stacks use the Terraform default). This parameter is not returned by the API and must be manually configured after import.
* `parameters` - (Optional, ForceNew, Computed, Set) Parameters. Maximum number of parameters: 200. See [`parameters`](#parameters) below. **Note: The parameter is immutable after resource creation; changing it forces a new resource.**
* `ram_role_name` - (Optional, ForceNew, String) The name of the RAM role that ROS assumes to create the stack and call APIs with the role's credentials. ROS uses this role for stack operations, so grant it only the required permissions. If omitted, ROS assumes the stack's existing role, or uses temporary credentials generated from the current user's credentials when no role is available. The name can be up to 64 characters. This parameter is not returned by the API and must be manually configured after import.
* `replacement_option` - (Optional, ForceNew, String) Specifies whether to allow replacement updates. Defaults to `Disabled`. Valid values: `Enabled`: allows replacement updates. `Disabled`: disallows replacement updates. Note Modification updates take precedence over replacement updates. This parameter takes effect only when `change_set_type` is set to `UPDATE`. This parameter is not returned by the API and must be manually configured after import.
* `resource_group_id` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The ID of the resource group. If you do not specify this parameter, the stack corresponding to the change set joins the default resource group. Because `GetChangeSet` returns this value, removing the argument from the configuration keeps the value recorded in state without planning a replacement (see the NOTE above).
* `resources_to_import` - (Optional, ForceNew, Set, Available since v2.9.0) The list of resources to be imported. Maximum number of resources: 300. If you specify `resources_to_import`, `resource_identifier`, `logical_resource_id` and `resource_type` are required for each entry. This parameter takes effect only when `change_set_type` is set to `IMPORT`. See [`resources_to_import`](#resources_to_import) below. This parameter is not returned by the API and must be manually configured after import.
* `stack_id` - (Optional, ForceNew, Computed, String) The ID of the stack for which you want to create the change set. This parameter takes effect only when `change_set_type` is `UPDATE` or `IMPORT`. ROS generates the change set by comparing the stack information with the information that you submit, such as a modified template or different inputs.
* `stack_name` - (Optional, ForceNew, Computed, String) The name of the stack for which you want to create the change set. The name can be up to 255 characters in length and can contain digits, letters, hyphens (-), and underscores (_). It must start with a letter. Note This parameter takes effect only when ChangeSetType is set to CREATE or IMPORT. Because `GetChangeSet` returns the stack name, removing this argument from an existing configuration keeps the recorded value in state without planning a replacement (see the NOTE above).
* `stack_policy_body` - (Optional, ForceNew, String) The stack policy body, as a JSON string of 1 to 16,384 bytes. The policy contains a `Statement` array whose elements support `Effect` (for example `Allow`), `Action` (for example `Update:*`), `Resource` (logical resource IDs or `*`) and `Principal` (for example `*`). For example: `{"Statement":[{"Effect":"Allow","Action":"Update:*","Principal":"*","Resource":"*"}]}`. For `CREATE`, specify only `stack_policy_body` or `stack_policy_url`; for `UPDATE`, specify at most one of `stack_policy_body`, `stack_policy_url`, `stack_policy_during_update_body` and `stack_policy_during_update_url`. Stack policies are not supported for `IMPORT`. This parameter is not returned by the API and must be manually configured after import.
* `stack_policy_during_update_body` - (Optional, ForceNew, String) The temporary stack policy that overrides the current stack policy during a stack update, as a JSON string of 1 to 16,384 bytes. It uses the same `Statement` structure as `stack_policy_body`, with `Effect`, `Action`, `Resource` and `Principal` fields. This parameter takes effect only for `UPDATE`, and at most one of the four stack policy arguments can be specified. For example: `{"Statement":[{"Effect":"Allow","Action":"Update:*","Principal":"*","Resource":"*"}]}`. This parameter is not returned by the API and must be manually configured after import.
* `stack_policy_during_update_url` - (Optional, ForceNew, String) The URL of the temporary overriding stack policy for `UPDATE`. The URL can be up to 1,350 bytes and must use HTTP, HTTPS or OSS, such as `oss://ros/stack-policy/demo` or `oss://ros/stack-policy/demo?RegionId=cn-hangzhou`; when the OSS region is omitted, `RegionId` is used. The referenced policy body can be up to 16,384 bytes. At most one of the four stack policy arguments can be specified. This parameter is not returned by the API and must be manually configured after import.
* `stack_policy_url` - (Optional, ForceNew, String) The URL of the stack policy. The URL can be up to 1,350 bytes and must use HTTP, HTTPS or OSS, such as `oss://ros/stack-policy/demo` or `oss://ros/stack-policy/demo?RegionId=cn-hangzhou`; when the OSS region is omitted, `RegionId` is used. The referenced policy body can be up to 16,384 bytes. For `CREATE`, specify only `stack_policy_body` or `stack_policy_url`; for `UPDATE`, specify at most one of the four stack policy arguments. Stack policies are not supported for `IMPORT`. This parameter is not returned by the API and must be manually configured after import.
* `tags` - (Optional, ForceNew, Computed, Map, Available since v2.9.0) The tags of the change set. The tags are passed to each resource that supports tags in the stack. Maximum number of tags: 20. The provider does not apply additional reserved-prefix filtering; all returned tags are recorded, and service-side validation errors are returned unchanged. Because `GetChangeSet` returns this value, removing the argument from the configuration keeps the value recorded in state without planning a replacement (see the NOTE above).
* `taint_resources` - (Optional, ForceNew, Set, Available since v2.9.0) The list of tainted resources. Maximum number of resources: 100. For ROS stacks, configure this parameter as the resource name, such as `my_vpc`. For Terraform stacks, configure this parameter as the resource type and resource name, such as `alicloud_vpc.my_vpc`. This parameter is not returned by the API and must be manually configured after import.
* `template_body` - (Optional, ForceNew, Computed, String) The structure that contains the template body. The template body must be 1 to 524,288 bytes in length.  If the length of the template body is longer than required, we recommend that you add parameters to the HTTP POST request body to avoid request failures due to excessive length of URLs.  You can specify only one of `template_body`, `template_url`, `template_id` or `template_scratch_id`. Removing this argument from the configuration without configuring another template source fails at plan time for an existing change set that has recorded its configuration-only state (a replacement must supply a template source); for legacy or imported state without that record, removing this argument plans no replacement and keeps the template body recorded in state (see the NOTE above); when another template source is configured and this argument is omitted, the template body read back from `GetChangeSet` is kept without a diff; an explicitly configured empty `template_body = ""` is rejected at plan time when no other non-empty template source is configured (see the NOTE above).
* `template_id` - (Optional, ForceNew, String, Available since v2.9.0) The ID of the template. Shared templates and private templates are supported. You can specify only one of `template_body`, `template_url`, `template_id` or `template_scratch_id`. This parameter is not returned by the API and must be manually configured after import.
* `template_scratch_id` - (Optional, ForceNew, String, Available since v2.9.0) The ID of the resource scenario (template scratch). Set only this parameter instead of the template-related parameters. You can specify only one of `template_body`, `template_url`, `template_id` or `template_scratch_id`. This parameter takes effect only when `change_set_type` is set to `IMPORT`. This parameter is not returned by the API and must be manually configured after import.
* `template_url` - (Optional, ForceNew, String) The URL of the template. The URL can be up to 1,024 bytes and must point to a template on an HTTP or HTTPS web server or in an Alibaba Cloud OSS bucket, such as `oss://ros/template/demo`. If the OSS region is not specified, the request `RegionId` is used. You can specify only one of `template_body`, `template_url`, `template_id` or `template_scratch_id`. This parameter is not returned by the API and must be manually configured after import.
* `template_version` - (Optional, ForceNew, String, Available since v2.9.0) The version of the template. This parameter takes effect only when `template_id` is specified and can be specified only together with `template_id`. This parameter is not returned by the API and must be manually configured after import.
* `timeout_in_minutes` - (Optional, ForceNew, Computed, Int) Timeout In Minutes.
* `use_previous_parameters` - (Optional, ForceNew, Bool) Specifies whether to use the values that were passed last time for the parameters that you do not specify in the current request. Defaults to `false`. Valid values: `true` and `false`. This parameter takes effect only when `change_set_type` is set to `UPDATE` or `IMPORT`. This parameter is not returned by the API and must be manually configured after import.

---

### `parameters`

The parameters supports the following:

-> **NOTE:** `GetChangeSet` returns effective parameters, including template defaults resolved by ROS and, for `UPDATE` or `IMPORT` with `use_previous_parameters = true`, values inherited from the previous operation. The resource stores this full set, but Create sends only entries explicitly declared in the current configuration. An unconfigured entry is retained without a replacement only when its value matches a default derived from the actual JSON or YAML template body (including a body returned for `template_url`, `template_id` or `template_scratch_id`), or when inheritance is known to apply for `UPDATE` or `IMPORT`. A `CREATE` change set never inherits previous values. Configured values always win, including values equal to the template default. Removing a non-default entry plans a replacement when inheritance does not apply, allowing the new Create request to re-resolve template defaults instead of silently reviving the old value. Unknown template defaults or an unknown `use_previous_parameters` value do not by themselves preserve old entries; conservative replacement may therefore be planned until those values become known.

* `parameter_key` - (Required, ForceNew, String) The key of parameter N defined in the template. At most 200 parameters are supported, and every configured entry must include `parameter_key`. Parameters not explicitly configured use the defaults defined in the template.
* `parameter_value` - (Required, Sensitive, ForceNew, String) The value of parameter N defined in the template. At most 200 parameters are supported, and every configured entry must include `parameter_value`. Parameters not explicitly configured use the default names and values defined in the template. This field is sensitive and is masked in debug logs.

---

### `resources_to_import`

The resources_to_import supports the following:

* `resource_identifier` - (Optional, ForceNew, Map, Available since v2.9.0) The key-value mapping in JSON format that identifies the resource to be imported. The key is the identifier attribute of the resource, and the value is the value of the attribute. This member is required for each `resources_to_import` entry and takes effect only when `change_set_type` is set to `IMPORT`.
* `logical_resource_id` - (Optional, ForceNew, String, Available since v2.9.0) The logical ID of the resource in the template. This member is required for each `resources_to_import` entry and takes effect only when `change_set_type` is set to `IMPORT`.
* `resource_type` - (Optional, ForceNew, String, Available since v2.9.0) The type of the resource, which must be consistent with the type defined in the template. This member is required for each `resources_to_import` entry and takes effect only when `change_set_type` is set to `IMPORT`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Change Set. Value as `change_set_id`.
* `recreate_config_only_state` - (Optional, ForceNew, Bool, Available since v2.9.0) Provider-internal marker that forces recreation when configuration-only values are present but missing from prior state, including explicit `0` and `false`. It returns to `false` after creation. Users must not configure this argument; explicit configuration is rejected before Create or Delete.
* `status` - (String) The status of the change set.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 11 mins) Used when creating the ROS ChangeSet. One operation budget covers the `CreateChangeSet` API call, retries and the wait for `CREATE_COMPLETE`; cancellation and the parent deadline propagate to the wait. When the operation deadline or cancellation leaves a single dispatched attempt unaccounted for, or a retryable non-timeout outcome is unknown, a separate bounded 30-second same-token reconciliation may recover the change set ID; if only the retry budget expires while the operation deadline is still active, the in-flight request is canceled at the budget and the error is returned without another write.
* `delete` - (Defaults to 20 mins) Used when deleting the ROS ChangeSet.

## Import

ROS Change Set can be imported using the id, e.g.

```shell
$ terraform import alicloud_ros_change_set.example <change_set_id>
```
