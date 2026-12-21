---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_client_file_protect"
description: |-
  Provides a Alicloud Threat Detection Client File Protect resource.
---

# alicloud_threat_detection_client_file_protect

Provides a Threat Detection Client File Protect resource. Client core file protection event monitoring, including file reading and writing, deletion, and permission change.

For information about Threat Detection Client File Protect and how to use it, see [What is Client File Protect](https://www.alibabacloud.com/help/zh/security-center/developer-reference/api-sas-2018-12-03-createfileprotectrule).

-> **NOTE:** Available since v1.212.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_threat_detection_client_file_protect&exampleId=fedd7882-afd0-ce64-6a0f-d39d984324634799f18c&activeTab=example&spm=docs.r.threat_detection_client_file_protect.0.fedd7882af&intl_lang=EN_US" target="_blank">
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


resource "alicloud_threat_detection_client_file_protect" "default" {
  status      = "0"
  file_paths  = ["/usr/local"]
  file_ops    = ["CREATE"]
  rule_action = "pass"
  proc_paths  = ["/usr/local"]
  alert_level = "0"
  switch_id   = "FILE_PROTECT_RULE_SWITCH_TYPE_1693474122929"
  rule_name   = "rule_example"
  platform    = "linux"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_threat_detection_client_file_protect&spm=docs.r.threat_detection_client_file_protect.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `alert_level` - (Optional, Int) The alert notification level. Supported values:
  - `0`: No alert.
  - `1`: Info.
  - `2`: Suspicious.
  - `3`: Critical.
* `file_ops` - (Required, List) file operation.
* `file_paths` - (Required, List) file path.
* `platform` - (Optional, Computed, ForceNew, String, Available since v2.8.0) The type of the operating system. Valid values: `windows`, `linux`. If you do not specify this parameter, the value assigned by the service is used. Removing this parameter from the configuration retains the existing value; explicitly changing this value forces a new resource to be created.
* `proc_paths` - (Required, List) process path.
* `rule_action` - (Required, String) rule action, pass or alert. Valid values: `pass`, `alert`.
* `rule_name` - (Required, String) ruleName.
* `status` - (Optional, Computed, Int) The rule status. Supported values:
  - `0`: Disabled.
  - `1`: Enabled.
* `switch_id` - (Optional, ForceNew, String) switch id.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Client File Protect.
* `delete` - (Defaults to 5 mins) Used when delete the Client File Protect.
* `update` - (Defaults to 5 mins) Used when update the Client File Protect.

## Import

Threat Detection Client File Protect can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_client_file_protect.example <id>
```
