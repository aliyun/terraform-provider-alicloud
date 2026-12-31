---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_source"
description: |-
  Provides a Alicloud APIG Source resource.
---

# alicloud_apig_source

Provides a APIG Source resource.

Service source of a cloud-native API gateway, such as an ACK cluster or an MSE Nacos instance.

For information about APIG Source and how to use it, see [What is Source](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateSource).

-> **NOTE:** Available since v1.292.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_apig_source&exampleId=c9019192-a8a1-ed82-cfba-527da927146bff88570a&activeTab=example&spm=docs.r.apig_source.0.c9019192a8&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.0.0.0/8"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-i"
  cidr_block   = "10.0.0.0/24"
}

resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_cs_managed_kubernetes" "default" {
  name                 = var.name
  cluster_spec         = "ack.pro.small"
  vswitch_ids          = [alicloud_vswitch.default.id]
  pod_cidr             = "172.16.0.0/16"
  service_cidr         = "172.23.0.0/16"
  slb_internet_enabled = true
  new_nat_gateway      = true
  deletion_protection  = false
}

resource "alicloud_apig_gateway" "default" {
  gateway_name    = var.name
  spec            = "apigw.small.x1"
  gateway_edition = "Professional"
  gateway_type    = "API"
  payment_type    = "PayAsYouGo"
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_apig_source" "default" {
  type       = "K8S"
  gateway_id = alicloud_apig_gateway.default.id
  k8s_source_info {
    cluster_id = alicloud_cs_managed_kubernetes.default.id
    authorize_security_group_rules {
      security_group_id = alicloud_security_group.default.id
      port_ranges       = ["8080/8082"]
      description       = "Allow gateway access"
    }
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_apig_source&spm=docs.r.apig_source.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, ForceNew, String) The ID of the gateway instance.
* `k8s_source_info` - (Optional, ForceNew, List) The ACK cluster source information. Required when `type` is `K8S`. See [`k8s_source_info`](#k8s_source_info) below.
* `nacos_source_info` - (Optional, ForceNew, List) The MSE Nacos source information. Required when `type` is `MSE_NACOS`. See [`nacos_source_info`](#nacos_source_info) below.
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group.
* `type` - (Required, ForceNew, String) The type of the source. Valid values: `K8S` (Container Service for Kubernetes), `MSE_NACOS` (MSE Nacos).

---

### `k8s_source_info`

The k8s_source_info supports the following:

* `cluster_id` - (Optional, ForceNew, String) The ID of the ACK cluster.
* `authorize_security_group_rules` - (Optional, ForceNew, Set, Available since v2.8.0) The gateway security group authorization rules. This parameter is only used during creation and is not returned by the API; it must be manually configured after import. Adding non-empty rules to an imported Source produces a `ForceNew` replacement plan. Review the plan and schedule a replacement window before applying it. Empty rules, empty strings and empty port ranges are rejected. See [`authorize_security_group_rules`](#k8s_source_info-authorize_security_group_rules) below.

---

### `k8s_source_info-authorize_security_group_rules`

The `authorize_security_group_rules` supports the following:

* `description` - (Optional, ForceNew, String, Available since v2.8.0) The description of the security group authorization rule.
* `port_ranges` - (Optional, ForceNew, Set, Available since v2.8.0) The port ranges to authorize, for example `8080/8082`.
* `security_group_id` - (Optional, ForceNew, String, Available since v2.8.0) The ID of the security group to authorize.

---

### `nacos_source_info`

The nacos_source_info supports the following:

* `instance_id` - (Optional, ForceNew, String) The ID of the MSE Nacos instance.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `association_reason` - (String) The reason for the association status.
* `association_status` - (String) The association status of the source.
* `create_time` - (Int) The creation timestamp of the source.
* `nacos_source_info` - The MSE Nacos source information.
* `source_name` - (String) The name of the source.
* `update_time` - (Int) The update timestamp of the source.

---

### `nacos_source_info`

The nacos_source_info supports the following attributes:

* `address` - (String) The access address of the Nacos instance.
* `cluster_id` - (String) The ID of the Nacos cluster.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Source.
* `delete` - (Defaults to 5 mins) Used when delete the Source.
* `update` - (Defaults to 6 mins) Used when update the Source.

## Import

APIG Source can be imported using the id, e.g.

GetSource does not return `authorize_security_group_rules`. If you add non-empty rules after import, the next plan proposes to destroy and replace the Source because the rules are `ForceNew`. Review the plan and arrange a replacement window before applying it.

```shell
$ terraform import alicloud_apig_source.example <source_id>
```
