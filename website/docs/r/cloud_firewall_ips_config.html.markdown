---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_ips_config"
description: |-
  Provides a Alicloud Cloud Firewall IPS Config resource.
---

# alicloud_cloud_firewall_ips_config

Provides a Cloud Firewall IPS Config resource.

Support interception mode modification.

For information about Cloud Firewall IPS Config and how to use it, see [What is IPS Config](https://next.api.alibabacloud.com/document/Cloudfw/2017-12-07/DescribeDefaultIPSConfig).

-> **NOTE:** Available since v1.249.0.

## Example Usage

Basic Usage

Before applying this configuration, create a Cloud Firewall instance and wait until it is available.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cloud_firewall_ips_config&exampleId=61af145f-4343-578b-d051-3277508cdfbfdb33969d&activeTab=example&spm=docs.r.cloud_firewall_ips_config.0.61af145f43&intl_lang=EN_US" target="_blank">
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

resource "alicloud_cloud_firewall_ips_config" "default" {
  lang        = "zh"
  max_sdl     = "1000"
  basic_rules = "1"
  run_mode    = "1"
  cti_rules   = "0"
  patch_rules = "0"
  rule_class  = "1"
}
```

### Deleting `alicloud_cloud_firewall_ips_config` or removing it from your configuration

Terraform cannot destroy resource `alicloud_cloud_firewall_ips_config`. Terraform will remove this resource from the state file, however resources may remain.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cloud_firewall_ips_config&spm=docs.r.cloud_firewall_ips_config.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `basic_rules` - (Optional, Int) Basic rule switch. Defaults to `0`. Valid values:
  - `1`: Open.
  - `0`: Closed.
* `cti_rules` - (Optional, Int) Threat intelligence. Defaults to `0`. Valid values:
  - `1`: Open.
  - `0`: Closed.
* `lang` - (Optional, String) Language
* `max_sdl` - (Optional, Int) Sensitive data detection Daily detection traffic limit. Defaults to `0`.
* `patch_rules` - (Optional, Int) Virtual patch switch. Defaults to `0`. Valid values:
  - `1`: Open.
  - `0`: Closed.
* `rule_class` - (Optional, Int) The IPS rule group. Supported values:
  - `1`: Loose rule group.
  - `2`: Medium rule group.
  - `3`: Strict rule group.
* `run_mode` - (Optional, Int) The IPS defense mode. Defaults to `0`. Supported values:
  - `1`: Intercept mode.
  - `0`: Observation mode.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is formulated as `<Alibaba Cloud Account ID>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the IPS Config.
* `delete` - (Defaults to 5 mins) Used when delete the IPS Config.
* `update` - (Defaults to 5 mins) Used when update the IPS Config.

## Import

Cloud Firewall IPS Config can be imported using the id, e.g.

```shell
$ terraform import alicloud_cloud_firewall_ips_config.example
```
