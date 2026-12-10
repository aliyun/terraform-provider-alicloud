---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_simple_office_sites"
sidebar_current: "docs-alicloud-datasource-ecd-simple-office-sites"
description: |-
  Provides a list of Ecd Simple Office Sites to the user.
---

# alicloud_ecd_simple_office_sites

This data source provides the Ecd Simple Office Sites of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.140.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecd_simple_office_sites" "default" {
  ids    = ["example_id"]
  status = "REGISTERED"
}
output "desktop_access_type" {
  value = data.alicloud_ecd_simple_office_sites.default.sites.0.desktop_access_type
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Simple Office Site IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Simple Office Site name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) Workspace State. Valid values: `REGISTERED`,`REGISTERING`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Simple Office Site names.
* `sites` - A list of Ecd Simple Office Sites.

---

### `sites`

The sites supports the following attributes:

* `bandwidth` - (Deprecated from 1.142.0, Int) The Internet Bandwidth Peak. It has been deprecated from version 1.142.0 and can be found in the new datasource `alicloud_ecd_network_packages`.
* `cen_id` - (String) Cloud Enterprise Network Instance Id.
* `cidr_block` - (String) Workspace Corresponds to the Security Office Network of IPv4 Segment.
* `create_time` - (String) Workspace Creation Time.
* `custom_security_group_id` - (String) Security Group ID.
* `desktop_access_type` - (String) Connect to the Cloud Desktop Allows the Use of the Access Mode of. Possible Values: the Internet: Only Allows the Client to Public Cloud Desktop. Virtual Private Cloud (VPC): Only Allows in the Virtual Private Cloud (VPC) in the Client to Connect to the Cloud Desktop. Any: Not by Way of Limitation. Use Client to Connect to the Cloud Desktop When It Is Possible to Choose the Connection.
* `desktop_vpc_endpoint` - (String) The Desktop Vpc Endpoint.
* `dns_address` - (List) Enterprise Ad Corresponding DNS Address.
* `dns_user_name` - (String) Easy-to-Use DNS Name.
* `domain_name` - (String) Enterprise of Ad Domain Name.
* `domain_password` - (String) Domain of the User Who Will Administer This Target Application Password.
* `domain_user_name` - (String) The Domain Administrator's Username.
* `enable_admin_access` - (Bool) Whether to Use Cloud Desktop User Empowerment of Local Administrator Permissions.
* `enable_cross_desktop_access` - (Bool) Enable Cross-Desktop Access.
* `enable_internet_access` - (Deprecated from 1.142.0, Bool) Whether the Open Internet Access Function.
* `file_system_ids` - (List) NAS File System ID.
* `id` - (String) The ID of the Simple Office Site.
* `mfa_enabled` - (Bool) Whether to Enable Multi-Factor Authentication MFA.
* `network_package_id` - (String) Internet Access ID.
* `office_site_id` - (String) The Workspace ID.
* `office_site_type` - (String) Workspace Account System Type. Possible Values: Simple: Convenient Account. AD_CONNECTOR: Enterprise Ad Account.
* `simple_office_site_name` - (String) The simple office site name.
* `sso_enabled` - (Bool) Whether to Enable Single Sign-on (SSO) for User-Based SSO.
* `sso_status` - (Bool) Whether to Enable Single Sign-on (SSO) for User-Based SSO.
* `status` - (String) Workspace State. Possible Values: Registering: Registered in the Registered: Registered.
* `sub_dns_address` - (List) AD Subdomain of the DNS Address.
* `sub_domain_name` - (String) AD Domain DNS Name.
* `trust_password` - (String) AD Trust Password.
* `vpc_id` - (String) Security Office VPC ID.
* `vswitch_ids` - (List) The vswitch ids.
