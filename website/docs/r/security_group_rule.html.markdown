---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_security_group_rule"
sidebar_current: "docs-alicloud-resource-security-group-rule"
description: |-
  Provides a Alicloud Security Group Rule resource.
---

# alicloud_security_group_rule

Provides a Security Group Rule resource.

For information about Security Group Rule and how to use it, see [What is Rule](https://www.alibabacloud.com/help/en/ecs/user-guide/security-group-rules).

-> **NOTE:** Available since v0.1.0.

Represents a single `ingress` or `egress` group rule, which can be added to external Security Groups.

-> **NOTE:**  `nic_type` should set to `intranet` when security group type is `vpc` or specifying the `source_security_group_id`. In this situation it does not distinguish between intranet and internet, the rule is effective on them both.

## Example Usage

Basic Usage

This example creates a VPC and allows inbound HTTPS from its private CIDR. To use an existing VPC, supply its ID and the source CIDR that should have access.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_security_group_rule&exampleId=826097b5-1e18-25b8-4202-c2c01604cc554a0810a6&activeTab=example&spm=docs.r.security_group_rule.0.826097b51e&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

resource "alicloud_vpc" "example" {
  vpc_name   = "example-https"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_security_group" "default" {
  security_group_name = "example-https"
  vpc_id              = alicloud_vpc.example.id
}

resource "alicloud_security_group_rule" "https" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "443/443"
  priority          = 1
  security_group_id = alicloud_security_group.default.id
  cidr_ip           = alicloud_vpc.example.cidr_block
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_security_group_rule&spm=docs.r.security_group_rule.example&intl_lang=EN_US)

## Module Support

You can use the existing [security-group module](https://registry.terraform.io/modules/alibaba/security-group/alicloud)
to create a security group and add several rules one-click.

## Argument Reference

The following arguments are supported:

* `security_group_id` - (Required, ForceNew, String) The ID of the Security Group.
* `type` - (Required, ForceNew, String) The type of the Security Group Rule. Valid values:
  - `ingress`: inbound.
  - `egress`: outbound.
* `ip_protocol` - (Required, ForceNew, String) The transport layer protocol of the Security Group Rule. Valid values: `tcp`, `udp`, `icmp`, `icmpv6`, `gre`, `all`.

  -> **NOTE:** From version 1.262.0, `ip_protocol` can be set to `icmpv6`.
* `policy` - (Optional, ForceNew, String) The action of the Security Group Rule that determines whether to allow inbound access. Default value: `accept`. Valid values: `accept`, `drop`.
* `priority` - (Optional, ForceNew, Int) The priority of the Security Group Rule. Default value: `1`. Valid values: `1` to `100`.
* `cidr_ip` - (Optional, ForceNew, String) The target IPv4 CIDR address range. Other supported formats include 10.159.6.18/12. Only IPv4 is supported. The value must be a single IPv4 address or CIDR block, without leading or trailing whitespace or a trailing comma; a comma or whitespace separated list of CIDRs is rejected by the provider during plan because one rule carries exactly one CIDR — define one `alicloud_security_group_rule` resource per CIDR instead. At least one of `cidr_ip`, `ipv6_cidr_ip`, `source_security_group_id` and `prefix_list_id` must be specified.

  -> **NOTE:** This field has no default value; leaving it empty does not open traffic to all sources but instead fails with `MissingParameter.Source` (ingress) or `MissingParameter.Dest` (egress). To allow all IPv4 traffic, set `cidr_ip = "0.0.0.0/0"` explicitly.
* `ipv6_cidr_ip`- (Optional, ForceNew, String, Available since v1.174.0) Source IPv6 CIDR address block that requires access. Supports IP address ranges in CIDR format and IPv6 format. It conflicts with `cidr_ip`.

  -> **NOTE:** This parameter cannot be set at the same time as the `cidr_ip` parameter.
* `source_security_group_id` - (Optional, ForceNew, String) The target security group ID within the same region. If this field is specified, the `nic_type` can only select `intranet`. It conflicts with `cidr_ip`.
* `source_group_owner_account` - (Optional, ForceNew, Deprecated, String) The Alibaba Cloud account of the target security group owner when security groups are authorized across accounts. This field may not take effect. Use `source_group_owner_id` instead. This parameter is invalid if `cidr_ip` has already been set.
* `source_group_owner_id` - (Optional, ForceNew, String) The Alibaba Cloud account ID of the target security group owner when security groups are authorized across accounts.
* `prefix_list_id`- (Optional, ForceNew, Computed, String) The ID of the source/destination prefix list to which you want to control access.

  -> **NOTE:** If you specify `cidr_ip`,`source_security_group_id`,`ipv6_cidr_ip` parameter, this parameter is ignored.
* `port_range` - (Optional, ForceNew, String) The range of port numbers relevant to the IP protocol. Defaults to `-1/-1`. When the protocol is tcp or udp, each side port number range from 1 to 65535 and `-1/-1` will be invalid.
  For example, `1/200` means that the range of the port numbers is 1-200. Other protocols' `port_range` can only be "-1/-1", and other values will be invalid.
* `nic_type` - (Optional, Computed, ForceNew, String) The network interface type. Valid values: `internet`, `intranet`. For a VPC security group, only `intranet` is supported and the service uses it when this argument is omitted. For a classic network security group, the service default is `internet`. Specify `intranet` when authorizing access from another security group.
* `description` - (Optional, String) The description of the security group rule. The description can be up to 1 to 512 characters in length. Defaults to `null`.

  -> **NOTE:**  You must specify one of the following field: `cidr_ip`,`source_security_group_id`,`prefix_list_id`,`ipv6_cidr_ip`.

## Attributes Reference

The following attributes are exported:

* `security_group_rule_id` - (String) The ID of the Security Group Rule.
* `id` - The resource ID in terraform, which is composed by terraform provider.

  -> **NOTE:** if `cidr_ip` is set, the `id` formats as `<security_group_id>:<type>:<ip_protocol>:<port_range>:<nic_type>:<cidr_ip>:<policy>:<priority>`.

  -> **NOTE:** if `ipv6_cidr_ip` is set, the `id` formats as `<security_group_id>:<type>:<ip_protocol>:<port_range>:<nic_type>:<ipv6_cidr_ip>:<policy>:<priority>`.

  -> **NOTE:** if `source_security_group_id` is set, the `id` formats as `<security_group_id>:<type>:<ip_protocol>:<port_range>:<nic_type>:<source_security_group_id>:<policy>:<priority>`.

  -> **NOTE:** if `prefix_list_id` is set, the `id` formats as `<security_group_id>:<type>:<ip_protocol>:<port_range>:<nic_type>:<prefix_list_id>:<policy>:<priority>`.

## Import

-> **NOTE:** Available since v1.224.0.

Security Group Rule can be imported using the ID in the format `<security_group_id>:<type>:<ip_protocol>:<port_range>:<nic_type>:<cidr_ip>:<policy>:<priority>`, e.g.

```shell
$ terraform import alicloud_security_group_rule.example sg-12345678:ingress:tcp:80/80:internet:10.0.0.0/8:accept:1
```

-> **NOTE:** The `<cidr_ip>` part is the source or destination of the rule: use `cidr_ip` for IPv4 rules, `source_security_group_id` when the rule references another security group, `prefix_list_id` for prefix list rules, or `ipv6_cidr_ip` for IPv6 rules — with every `:` in the IPv6 address replaced by `_`, e.g. `2408:4004:cc:400::/56` becomes `2408_4004_cc_400__/56`. Every part must match the rule exactly as shown in the console, including `nic_type` (`intranet` for security groups in a VPC). Otherwise the rule cannot be found and the import fails.
