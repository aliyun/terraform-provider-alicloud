---
subcategory: "Network Load Balancer (NLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nlb_security_policies"
sidebar_current: "docs-alicloud-datasource-nlb-security-policies"
description: |-
  Provides a list of Nlb Security Policies to the user.
---

# alicloud_nlb_security_policies

This data source provides the Nlb Security Policies of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.187.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_nlb_security_policies" "ids" {}
output "nlb_security_policy_id_1" {
  value = data.alicloud_nlb_security_policies.ids.policies.0.id
}

data "alicloud_nlb_security_policies" "nameRegex" {
  name_regex = "^my-SecurityPolicy"
}
output "nlb_security_policy_id_2" {
  value = data.alicloud_nlb_security_policies.nameRegex.policies.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Security Policy IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Security Policy name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `security_policy_names` - (Optional, List) The names of the TLS security policies.
* `status` - (Optional, String) The status of the resource. Valid values: `Available`, `Configuring`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Security Policy names.
* `policies` - A list of Nlb Security Policies.

---

### `policies`

The policies supports the following attributes:

* `ciphers` - (List) The supported cipher suites, which are determined by the TLS protocol version.
* `status` - (String) The status of the resource.
* `tls_versions` - (List) The TLS protocol versions that are supported.
* `resource_group_id` - (String) The ID of the resource group.
* `security_policy_name` - (String) The name of the TLS security policy.
* `tags` - (Map) A mapping of tags to assign to the resource.
* `id` - (String) The id of the TLS security policy.
