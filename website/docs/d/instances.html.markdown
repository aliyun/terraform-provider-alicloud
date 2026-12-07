---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_instances"
sidebar_current: "docs-alicloud-datasource-instances"
description: |-
  Provides a list of ECS instances to the user.
---

# alicloud_instances

The Instances data source list ECS instance resources according to their ID, name regex, image id, status and other fields.

-> **NOTE:** Available since v1.7.0.

## Example Usage

```terraform
data "alicloud_instances" "instances_ds" {
  name_regex = "web_server"
  status     = "Running"
}

output "first_instance_id" {
  value = "${data.alicloud_instances.instances_ds.instances.0.id}"
}

output "instance_ids" {
  value = "${data.alicloud_instances.instances_ds.ids}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of ECS instance IDs.
* `name_regex` - (Optional, String) A regex string to filter results by instance name.
* `image_id` - (Optional, String) The image ID of some ECS instance used.
* `status` - (Optional, String) Instance status. Valid values: `Disabled`, `Pending`, `Resetting`, `Running`, `Starting`, `Stopped`, `Stopping`, `Upgrading`. If undefined, all statuses are considered.
* `vpc_id` - (Optional, String) ID of the VPC linked to the instances.
* `vswitch_id` - (Optional, String) ID of the vSwitch linked to the instances.
* `availability_zone` - (Optional, String) Availability zone where instances are located.
* `resource_group_id` - (Optional, String, Available since v1.57.0) The ID of resource group which the instance belongs.
* `ram_role_name` - (Optional, String, Available since v1.69.0) The RAM role name which the instance attaches.
* `instance_name` - (Optional, String, Available since v1.203.0) The name of the instance. Fuzzy search with the asterisk (*) wildcard characters is supported.
* `tags` - (Optional, ForceNew, Map) A map of tags assigned to the ECS instances. It must be in the format:

  ```terraform
  data "alicloud_instances" "taggedInstances" {
    tags = {
      tagKey1 = "tagValue1",
      tagKey2 = "tagValue2"
    }
  }
  ```

* `enable_details` - (Optional, Bool, Available since v1.204.0) Default to `true`. If false, the attributes `ram_role_name` and `disk_device_mappings` will not be fetched and output.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of instances names.
* `instances` - A list of instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) ID of the instance.
* `region_id` - (String) Region ID the instance belongs to.
* `availability_zone` - (String) Availability zone the instance belongs to.
* `status` - (String) Instance current status.
* `name` - (String) Instance name.
* `description` - (String) Instance description.
* `instance_type` - (String) Instance type.
* `vpc_id` - (String) ID of the VPC the instance belongs to.
* `vswitch_id` - (String) ID of the vSwitch the instance belongs to.
* `image_id` - (String) Image ID the instance is using.
* `private_ip` - (String) Instance private IP address.
* `public_ip` - (String) Instance public IP address.
* `eip` - (String) EIP address the VPC instance is using.
* `security_groups` - (List) List of security group IDs the instance belongs to.
* `key_name` - (String) Key pair the instance is using.
* `creation_time` - (String) Instance creation time.
* `instance_charge_type` - (String) Instance charge type.
* `internet_charge_type` - (String) Instance network charge type.
* `internet_max_bandwidth_out` - (Int) Max output bandwidth for internet.
* `spot_strategy` - (String) Spot strategy the instance is using.
* `disk_device_mappings` - Description of the attached disks.
* `tags` - (Map) A map of tags assigned to the ECS instance.
* `resource_group_id` - (String) The Id of resource group.
* `ram_role_name` - (String) The Ram role name.

---

### `instances-disk_device_mappings`

The disk_device_mappings supports the following attributes:

* `device` - (String) Device information of the created disk: such as /dev/xvdb.
* `size` - (Int) Size of the created disk.
* `category` - (String) Cloud disk category.
* `type` - (String) Cloud disk type: system disk or data disk.
* `disk_id` - (String) The ID of the Disk.
* `disk_name` - (String) The name of the Disk.
