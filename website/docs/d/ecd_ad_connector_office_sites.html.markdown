---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_ad_connector_office_sites"
sidebar_current: "docs-alicloud-datasource-ecd-ad-connector-office-sites"
description: |-
  Provides a list of Ecd Ad Connector Office Sites to the user.
---

# alicloud_ecd_ad_connector_office_sites

This data source provides the Ecd Ad Connector Office Sites of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.176.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecd_ad_connector_office_sites" "ids" {}
output "ecd_ad_connector_office_site_id_1" {
  value = data.alicloud_ecd_ad_connector_office_sites.ids.sites.0.id
}

data "alicloud_ecd_ad_connector_office_sites" "nameRegex" {
  name_regex = "^my-AdConnectorOfficeSite"
}
output "ecd_ad_connector_office_site_id_2" {
  value = data.alicloud_ecd_ad_connector_office_sites.nameRegex.sites.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Ad Connector Office Site IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Ad Connector Office Site name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The workspace status. Valid values:
  - `REGISTERING`: The workspace is being registered.
  - `REGISTERED`: The workspace is registered.
  - `DEREGISTERING`: The workspace is being deregistered.
  - `DEREGISTERED`: The workspace is deregistered.
  - `ERROR`: The configurations of the workspace are invalid.
  - `NEEDCONFIGTRUST`: The trust relationship needs to be configured.
  - `NEEDCONFIGUSER`: Users need to be configured.
  - `CONFIGTRUSTING`: The trust relationship is being configured.
  - `CONFIGTRUSTFAILED`: The trust relationship fails to be configured.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Ad Connector Office Site names.
* `sites` - A list of Ecd Ad Connector Office Sites.

---

### `sites`

The sites supports the following attributes:

* `ad_connector_office_site_name` - (String) The Name of the ad connector office site.
* `ad_connectors` - AD Connector Collection of Information.
* `bandwidth` - (Int) The Internet Bandwidth Peak. Possible Values: 0~200. If This Field Is Set to 0, Indicates That There Is No Open Internet Access.
* `cen_id` - (String) Cloud Enterprise Network Instance Id.
* `cidr_block` - (String) Workspace Corresponds to the Security Office Network of IPv4 Segment.
* `create_time` - (String) Workspace Creation Time.
* `custom_security_group_id` - (String) Security Group ID.
* `desktop_access_type` - (String) The method that is used to connect the client to cloud desktops.
* `desktop_vpc_endpoint` - (String) The endpoint that is used to connect to cloud desktops over a VPC.
* `dns_address` - (List) Enterprise Ad Corresponding DNS Address.
* `dns_user_name` - (String) The Easy-to-Use DNS Name.
* `domain_name` - (String) Enterprise of Ad Domain Name.
* `domain_user_name` - (String) The Domain Administrator's Username.
* `enable_admin_access` - (Bool) Whether to Use Cloud Desktop User Empowerment of Local Administrator Permissions.
* `enable_cross_desktop_access` - (Bool) Indicates whether the desktop communication feature is enabled for cloud desktops in the same workspace. After the feature is enabled, the cloud desktops in the same workspace can access each other.
* `enable_internet_access` - (Bool) Whether the Open Internet Access Function.
* `file_system_ids` - (List) NAS File System ID.
* `id` - (String) The ID of the Ad Connector Office Site.
* `logs` - Registered Log Information.
* `mfa_enabled` - (Bool) Whether to Enable Multi-Factor Authentication MFA.
* `network_package_id` - (String) The ID of the Internet Access.
* `office_site_id` - (String) The ID of the Workspace.
* `office_site_type` - (String) Workspace Account System Type. Possible Values: Simple: Convenient Account. AD_CONNECTOR: Enterprise Ad Account.
* `sso_enabled` - (Bool) Whether to Enable Single Sign-on (SSO) for User-Based SSO.
* `status` - (String) The workspace status.
* `sub_domain_dns_address` - (List) Sub-Domain DNS Address.
* `sub_domain_name` - (String) The AD Domain DNS Name.
* `trust_password` - (String) The AD Trust Password.
* `vpc_id` - (String) Security Office VPC ID.
* `vswitch_ids` - (List) The vswitch ids.

---

### `sites-ad_connectors`

The ad_connectors supports the following attributes:

* `ad_connector_address` - (String) AD Connector across Zones, Its Connection Addresses.
* `connector_status` - (String) AD Connector of the State. Possible Values: Creating: in the Creation of. Connecting: Connection. Requires the User to Your Own Ad Configured on the Domain to Which. Running: Run. Expired: If You Are out-of-Date. CONNECT_ERROR: Connection Error.
* `network_interface_id` - (String) AD Connector Mount of the Card ID.
* `vswitch_id` - (String) AD Connector in the Network Corresponding to the ID of the vSwitch in.

---

### `sites-logs`

The logs supports the following attributes:

* `level` - (String) Log Level. Possible Values: Info: Information Error: Error Warn: Warning.
* `message` - (String) The Log Details.
* `step` - (String) Log Information Corresponding to the Step.
* `time_stamp` - (String) Log Print Time.
