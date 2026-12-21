---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_deployment_set"
description: |-
  Provides a Alicloud ECS Deployment Set resource.
---

# alicloud_ecs_deployment_set

Provides a ECS Deployment Set resource.

For information about ECS Deployment Set and how to use it, see [What is Deployment Set](https://www.alibabacloud.com/help/en/doc-detail/91269.htm).

-> **NOTE:** Available since v1.140.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_deployment_set&exampleId=5b5ba64a-e1ff-f74d-440c-7c1f978fab531355361d&activeTab=example&spm=docs.r.ecs_deployment_set.0.5b5ba64ae1&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_ecs_deployment_set" "default" {
  strategy            = "Availability"
  deployment_set_name = var.name
  description         = var.name
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_deployment_set&spm=docs.r.ecs_deployment_set.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `strategy` - (Optional, ForceNew, Computed, String) The deployment strategy. Default value: `Availability`. Valid values: `Availability`, `AvailabilityGroup`, `LowLatency`.
* `deployment_set_name` - (Optional, String) The name of the deployment set. The name must be `2` to `128` characters in length and can contain letters, digits, colons (:), underscores (_), and hyphens (-). It must start with a letter and cannot start with `http://` or `https://`.
* `description` - (Optional, String) The description of the deployment set. The description must be `2` to `256` characters in length and cannot start with `http://` or `https://`.
* `on_unable_to_redeploy_failed_instance` - (Optional, String) The emergency solution to use in the situation where instances in the deployment set cannot be evenly distributed to different zones due to resource insufficiency after the instances failover. Valid values:
  - `CancelMembershipAndStart` - Removes the instances from the deployment set and starts the instances immediately after they are failed over.
  - `KeepStopped`- Leaves the instances in the Stopped state and starts them after resources are replenished.
* `domain` - (Deprecated since v1.243.0, String) Field `domain` has been deprecated from provider version 1.243.0. Valid values: `Default`.
* `granularity` - (Deprecated since v1.243.0, String) Field `granularity` has been deprecated from provider version 1.243.0. Valid values: `Host`, `Sw`, `Rack`. Values read from the API are normalized to this legacy capitalization.
* `group_count` - (Optional, Int, ForceNew, Available since v2.8.0) The number of groups for the deployment set group high availability policy. Valid values: `1` to `7`. Defaults to `3`. **NOTE:** This parameter takes effect only when `strategy` is set to `AvailabilityGroup`.
* `type` - (Optional, String, ForceNew, Available since v2.8.0) The deployment type. Defaults to `host`. Valid values: `host` (physical machine), `sw` (switch), and `rack` (rack). **NOTE:** This parameter can be set only when `strategy` is `Availability`.
* `affinity` - (Optional, Int, Available since v2.8.0) The affinity level of the deployment set. Instances in the deployment set are distributed according to this affinity. Valid values: `1` to `10`. Defaults to `1` when omitted during creation. Removing this argument after creation retains the current remote value instead of resetting it to `1`. **NOTE:** This parameter can be set only when `strategy` is `Availability`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Deployment Set.

## Import

ECS Deployment Set can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_deployment_set.example <id>
```
