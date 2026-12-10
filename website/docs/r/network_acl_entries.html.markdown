---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_network_acl_entries"
sidebar_current: "docs-alicloud-resource-network-acl-entries"
description: |-
  Provides a Alicloud Network Acl Entries resource.
---

# alicloud_network_acl_entries

Provides a network acl entries resource to create ingress and egress entries.

-> **NOTE:** Available in 1.45.0+.

-> **NOTE:** It doesn't support concurrency and the order of the ingress and egress entries determines the priority.

-> **DEPRECATED:**  This resource  has been deprecated from version `1.122.0`. Replace by `ingress_acl_entries` and `egress_acl_entries` with the resource [alicloud_network_acl](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/network_acl).

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "NetworkAclEntries"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  name       = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_network_acl" "default" {
  vpc_id = alicloud_vpc.default.id
  name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = "172.16.0.0/21"
  zone_id    = data.alicloud_zones.default.zones[0].id
  name       = var.name
}

resource "alicloud_network_acl_attachment" "default" {
  network_acl_id = alicloud_network_acl.default.id
  resources {
    resource_id   = alicloud_vswitch.default.id
    resource_type = "VSwitch"
  }
}

resource "alicloud_network_acl_entries" "default" {
  network_acl_id = alicloud_network_acl.default.id
  ingress {
    protocol       = "all"
    port           = "-1/-1"
    source_cidr_ip = "0.0.0.0/32"
    name           = var.name
    entry_type     = "custom"
    policy         = "accept"
    description    = var.name
  }
  egress {
    protocol            = "all"
    port                = "-1/-1"
    destination_cidr_ip = "0.0.0.0/32"
    name                = var.name
    entry_type          = "custom"
    policy              = "accept"
    description         = var.name
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_network_acl_entries&spm=docs.r.network_acl_entries.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `network_acl_id` - (Required, ForceNew, String) The id of the network acl, the field can't be changed.
* `ingress` - (Optional) List of the ingress entries of the network acl. The order of the ingress entries determines the priority. See [`ingress`](#ingress) below.
* `egress` - (Optional) List of the egress entries of the network acl. The order of the egress entries determines the priority. See [`egress`](#egress) below.

---

### `ingress`

The resources mapping supports the following:

* `description` - (Optional, Computed, String) The description of the ingress entry.
* `source_cidr_ip` - (Optional, Computed, String) The source ip of the ingress entry.
* `entry_type` - (Optional, Computed, String) The entry type of the ingress entry. It must be `custom` or `system`. Default value is `custom`.
* `name` - (Optional, Computed, String) The name of the ingress entry.
* `policy` - (Optional, Computed, String) The policy of the ingress entry. It must be `accept` or `drop`.
* `port` - (Optional, Computed, String) The port of the ingress entry.
* `protocol` - (Optional, Computed, String) The protocol of the ingress entry.

---

### `egress`

The resources mapping supports the following:

* `description` - (Optional, Computed, String) The description of the egress entry.
* `destination_cidr_ip` - (Optional, Computed, String) The destination ip of the egress entry.
* `entry_type` - (Optional, Computed, String) The entry type of the egress entry. It must be `custom` or `system`. Default value is `custom`.
* `name` - (Optional, Computed, String) The name of the egress entry.
* `policy` - (Optional, Computed, String) The policy of the egress entry. It must be `accept` or `drop`.
* `port` - (Optional, Computed, String) The port of the egress entry.
* `protocol` - (Optional, Computed, String) The protocol of the egress entry.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the network acl entries. It is formatted as `<network_acl_id>:<a unique id>`.

## Import

Network Acl Entries can be imported using the id, e.g.

```shell
$ terraform import alicloud_network_acl_entries.example <id>
```
