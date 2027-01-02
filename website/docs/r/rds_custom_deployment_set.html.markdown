---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_custom_deployment_set"
description: |-
  Provides a Alicloud RDS Custom Deployment Set resource.
---

# alicloud_rds_custom_deployment_set

Provides a RDS Custom Deployment Set resource.

Custom Deployment set.

For information about RDS Custom Deployment Set and how to use it, see [What is Custom Deployment Set](https://www.alibabacloud.com/help/en/).

-> **NOTE:** Available since v1.235.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_rds_custom_deployment_set&exampleId=b629c950-ef86-3b30-c341-a7bfda7554adb23efa76&activeTab=example&spm=docs.r.rds_custom_deployment_set.0.b629c950ef&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shanghai"
}


resource "alicloud_rds_custom_deployment_set" "default" {
  on_unable_to_redeploy_failed_instance = "CancelMembershipAndStart"
  custom_deployment_set_name            = var.name
  description                           = "2024:11:19 1010:1111:0808"
  group_count                           = "3"
  strategy                              = "Availability"
}
```

Manage the RDS Custom instances of the deployment set

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-beijing"
}

variable "instance_type" {
  default = "mysql.x2.large.9cm"
}

# RDS Custom instance availability varies by zone; pin a zone that currently
# supports the example instance type.
variable "zone_id" {
  default = "cn-beijing-i"
}

# Reuse the pre-existing network of the account instead of creating a new
# one: after an RDS Custom instance is released, its network interface stays
# attached to the vswitch and the instance stays registered in the security
# group for a while, so a self-created vswitch or security group often fails
# to be destroyed right after the member instance is released. Pick a vswitch
# whose VPC also has a security group, because not every VPC of an account has
# one.
data "alicloud_security_groups" "default" {}

data "alicloud_vswitches" "default" {
  status  = "Available"
  zone_id = var.zone_id
}

locals {
  security_group_vpcs = toset(data.alicloud_security_groups.default.groups[*].vpc_id)
  vswitch             = [for v in data.alicloud_vswitches.default.vswitches : v if contains(local.security_group_vpcs, v.vpc_id)][0]
  security_group      = [for g in data.alicloud_security_groups.default.groups : g.id if g.vpc_id == local.vswitch.vpc_id][0]
}

resource "alicloud_rds_custom_deployment_set" "default" {
  custom_deployment_set_name = var.name
  description                = var.name
  strategy                   = "Availability"
  force                      = true

  # Instances added to the list are added to the deployment set, and
  # instances removed from the list are removed from the deployment set.
  rc_instance_ids = [alicloud_rds_custom.member.id]

  timeouts {
    delete = "10m"
  }
}

resource "alicloud_rds_custom" "member" {
  instance_charge_type = "PostPaid"
  amount               = 1
  zone_id              = var.zone_id
  vswitch_id           = local.vswitch.id
  auto_pay             = true
  security_group_ids   = [local.security_group]

  system_disk {
    category = "cloud_essd"
    size     = 40
  }

  data_disk {
    category          = "cloud_essd"
    performance_level = "PL0"
    size              = 40
  }

  create_mode   = "0"
  instance_type = var.instance_type
  spot_strategy = "NoSpot"
  period_unit   = "Month"
  password      = "Example@123"

  # Membership is managed only by rc_instance_ids on the deployment set.
  # Ignore the member's asynchronously backfilled deployment_set_id to avoid replacement.
  lifecycle {
    ignore_changes = [deployment_set_id]
  }

  # The deployment set is destroyed before the member instance: the member is
  # first removed from the deployment set, which is an async task that keeps
  # the instance busy for a while. Release the running instance forcibly and
  # allow enough time to cover both the slow instance provisioning and that
  # window.
  force = true
  timeouts {
    create = "60m"
    delete = "60m"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_rds_custom_deployment_set&spm=docs.r.rds_custom_deployment_set.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `custom_deployment_set_name` - (Optional, ForceNew, String) The name of the resource
* `description` - (Optional, ForceNew, String) Deployment set description information. It must be 2 to 256 characters in length and cannot start with http:// or https.
* `deployment_set_group_no` - (Optional, String, Available since v2.9.0) The group number of the instances in the deployment set. Value range: `1-7`. It takes effect only when the strategy of the deployment set is `AvailabilityGroup` and is passed to the API only when new RC instances are added through `rc_instance_ids`; changing it while `rc_instance_ids` is unchanged is rejected. Deployment sets created by this resource use the `Availability` strategy, so this argument only takes effect on imported deployment sets whose `strategy` is `AvailabilityGroup`.
* `force` - (Optional, Bool, Available since v2.9.0) Specifies whether to forcibly release running instances when they are added to the deployment set. Defaults to `false`. Valid values: `true`, `false`. Forcefully adding a running instance may restart it; instances with local disks require whitelisting, otherwise the API returns `UNSUPPORTED_DBINSTANCE_OPERATEION`. It is passed to the API only when new RC instances are added through `rc_instance_ids`; changing it while `rc_instance_ids` is unchanged is rejected.
* `group_count` - (Optional, Int) Set the number of groups for the deployment set group high availability policy. Value range: 1~7.

  Defaults to `3`.

  -> **NOTE:**  This parameter takes effect only when `Strategy = AvailabilityGroup`.

* `on_unable_to_redeploy_failed_instance` - (Optional, String) After the instance in the deployment set is down and migrated, there is no emergency solution for the scattered instance inventory. Value range:
  - `CancelMembershipAndStart`: removes the instance from the deployment set and starts the instance immediately after the instance is down and migrated.
  - `KeepStopped`: The deployment set of the instance is maintained. The instance remains in the stopped state.

  Defaults to `CancelMembershipAndStart`.
* `rc_instance_ids` - (Optional, Computed, Set, Available since v2.9.0) The IDs of the RDS Custom instances in the deployment set. The instances that are added to the list are added to the deployment set, and the instances that are removed from the list are removed from the deployment set. Read and Import populate this attribute with all instances that the deployment set currently holds, including instances added outside of this resource. After a successful membership write, Create and Update poll the exact remote membership within the configured operation timeout and refresh state from each observed Describe response. They return success only after the observed membership converges to the requested set; timeout or non-convergence returns an error. A later refresh reveals any subsequent external divergence from the remote membership. If this argument is not set, no membership changes are made during updates. Set it to an empty list `[]` to remove all instances from the deployment set. When the resource is destroyed, the instances currently tracked in this attribute — including instances added outside of this resource, since the raw configuration is not available during destroy — are removed from the deployment set before the deployment set itself is deleted; instances whose membership in the deployment set is managed through `alicloud_rds_custom.deployment_set_id` are refreshed afterwards and may need to be recreated. When this argument manages membership and the member resource omits `deployment_set_id`, configure `lifecycle.ignore_changes = [deployment_set_id]` on the member as shown in the example: the service may backfill that member attribute asynchronously, and its ForceNew semantics can otherwise replace the member. Do not configure `alicloud_rds_custom.deployment_set_id` for the same membership because both resources would then manage the same relationship.
* `strategy` - (Optional, ForceNew, Computed, String) Deployment strategy. Value range:
  - `Availability`: High Availability policy.
  - `AvailabilityGroup`: the high availability policy of the deployment set group.
  - `LowLatency`: Network low latency policy.

  Defaults to `Availability`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `status` - (String) The status of the resource

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Custom Deployment Set.
* `update` - (Defaults to 5 mins) Used when update the Custom Deployment Set, including adding or removing RDS Custom instances.
* `delete` - (Defaults to 5 mins) Used when delete the Custom Deployment Set. Before the deployment set is deleted, the RDS Custom instances tracked in `rc_instance_ids` are removed from the deployment set; membership removal is an async task, and removing a member puts the instance into a task state, so the instances' own delete timeouts must cover that window.

## Import

RDS Custom Deployment Set can be imported using the id, e.g.

```shell
$ terraform import alicloud_rds_custom_deployment_set.example <id>
```
