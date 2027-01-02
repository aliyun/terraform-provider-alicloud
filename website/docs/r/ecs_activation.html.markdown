---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_activation"
description: |-
  Provides a Alicloud ECS Activation resource.
---

# alicloud_ecs_activation

Provides a ECS Activation resource.

For information about ECS Activation and how to use it, see [What is Activation](https://www.alibabacloud.com/help/en/elastic-compute-service/latest/createactivation#doc-api-Ecs-CreateActivation).

-> **NOTE:** Available since v1.177.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_activation&exampleId=20310eee-6f63-468b-f405-e97c0d076bc22dff9d7b&activeTab=example&spm=docs.r.ecs_activation.0.20310eee6f&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_ecs_activation" "example" {
  description           = "terraform-example"
  instance_count        = 10
  instance_name         = "terraform-example"
  ip_address_range      = "0.0.0.0/0"
  time_to_live_in_hours = 4
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_activation&spm=docs.r.ecs_activation.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, ForceNew, String) The description of the activation code. The description can be 1 to 100 characters in length and cannot start with `http://` or `https://`.
* `disabled` - (Optional, Computed, Bool, Available since v2.9.0) Specifies whether to disable the activation code. The ECS API only supports disabling an activation code, so changing this value from `true` to `false` in place is rejected with an error; replacing the resource creates a new activation code with the requested state. Removing this configuration keeps the current value instead of enabling the activation code again.
* `instance_count` - (Optional, ForceNew, Computed, Int) The maximum number of times that the activation code can be used to register managed instances. Defaults to `10`. Valid values: `1` to `1000`.
* `instance_name` - (Optional, ForceNew, String) The default instance name prefix. The instance name prefix must be 2 to 50 characters in length. It must start with a letter and cannot start with `http://` or `https://`. The instance name prefix can contain only letters, digits, periods (.), underscores (_), hyphens (-), and colons (:).
  - If you use the activation code created by the CreateActivation operation to register managed instances, the instances are assigned sequential names that are prefixed by the value of this parameter. You can also specify a new instance name to override the assigned sequential name when you register a managed instance.
  - If you specify InstanceName when you register a managed instance, an instance name in the format of `<InstanceName>-<Number>` is generated. The number of digits in the <Number> value is determined by that in the InstanceCount value. Example: 001. If you do not specify InstanceName, the hostname (Hostname) is used as the instance name.
* `ip_address_range` - (Optional, ForceNew, Computed, String) The IP addresses of hosts that are allowed to use the activation code. The value can be IPv4 addresses, IPv6 addresses, or CIDR blocks.
* `resource_group_id` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The ID of the resource group to which the activation code belongs. The ID must reference an existing resource group of the same account; while that resource group is still being created or deleted, ECS rejects the request with `InvalidStatus.ResourceGroup` and the provider retries the create with a bounded number of attempts inside the create timeout, reusing the same `ClientToken`. If you do not specify this parameter, no resource group is sent in the create request and the value returned by the API is kept in the state. Changing this value forces a replacement: a new activation code is created and the previous activation is deleted, so the previous code can no longer be used to register instances.
* `time_to_live_in_hours` - (Optional, ForceNew, Computed, Int) The validity period of the activation code. The activation code cannot be used to register new instances after the validity period expires. Unit: hours. Defaults to `4`. Valid values: `1` to `24`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Activation.
* `activation_code` - (Computed, Sensitive, String, Available since v2.9.0) The activation code. The code is returned only once when the activation is created and cannot be queried later, so it is not refreshed from the API and cannot be recovered by `terraform import`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 1 mins) Used when create the Activation.
* `update` - (Defaults to 1 mins) Used when update the Activation.
* `delete` - (Defaults to 1 mins) Used when delete the Activation.

## Import

ECS Activation can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_activation.example <id>
```
