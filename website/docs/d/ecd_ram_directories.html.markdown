---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_ram_directories"
sidebar_current: "docs-alicloud-datasource-ecd-ram-directories"
description: |-
  Provides a list of Ecd Ram Directories to the user.
---

# alicloud_ecd_ram_directories

This data source provides the Ecd Ram Directories of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.174.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecd_ram_directories" "ids" {
  ids = ["example_id"]
}
output "ecd_ram_directory_id_1" {
  value = data.alicloud_ecd_ram_directories.ids.directories.0.id
}

data "alicloud_ecd_ram_directories" "nameRegex" {
  name_regex = "^my-RamDirectory"
}
output "ecd_ram_directory_id_2" {
  value = data.alicloud_ecd_ram_directories.nameRegex.directories.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Ram Directory IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Ram Directory name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of directory. Valid values: `REGISTERING`, `REGISTERED`, `DEREGISTERING`, `NEEDCONFIGTRUST`, `CONFIGTRUSTFAILED`, `DEREGISTERED`, `ERROR`, `CONFIGTRUSTING`, `NEEDCONFIGUSER`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Ram Directory names.
* `directories` - A list of Ecd Ram Directories.

---

### `directories`

The directories supports the following attributes:

* `ad_connectors` - The AD connectors.
* `create_time` - (String) The CreateTime of resource.
* `custom_security_group_id` - (String) The id of the custom security group.
* `desktop_access_type` - (String) The desktop access type.
* `desktop_vpc_endpoint` - (String) The desktop vpc endpoint.
* `directory_type` - (String) The directory type.
* `dns_address` - (List) The address of DNSAddress.
* `dns_user_name` - (String) The username of DNS.
* `domain_name` - (String) The name of the domain.
* `domain_password` - (String) The domain password.
* `domain_user_name` - (String) The username of the domain.
* `enable_admin_access` - (Bool) Whether to enable admin access.
* `enable_cross_desktop_access` - (Bool) Whether to enable cross desktop access.
* `enable_internet_access` - (Bool) Whether enable internet access.
* `file_system_ids` - (List) The ids of filesystem.
* `id` - (String) The ID of the Ram Directory.
* `logs` - The register log information.
* `mfa_enabled` - (Bool) Whether to enable MFA.
* `ram_directory_id` - (String) The ID of ram directory.
* `ram_directory_name` - (String) The name of directory.
* `sso_enabled` - (Bool) Whether to enable SSO.
* `status` - (String) The status of directory.
* `sub_dns_address` - (List) The address of sub DNS.
* `sub_domain_name` - (String) The Name of the sub-domain.
* `trust_password` - (String) The trust password.
* `vpc_id` - (String) The ID of the vpc.
* `vswitch_ids` - (List) List of vSwitch IDs in the directory.

---

### `directories-ad_connectors`

The ad_connectors supports the following attributes:

* `ad_connector_address` - (String) The address of AD connector.
* `connector_status` - (String) The status of connector.
* `network_interface_id` - (String) The ID of the network interface.
* `vswitch_id` - (String) The ID of vSwitch.

---

### `directories-logs`

The logs supports the following attributes:

* `level` - (String) The level of log.
* `message` - (String) The message of log.
* `step` - (String) The step of log.
* `time_stamp` - (String) The time stamp of log.
