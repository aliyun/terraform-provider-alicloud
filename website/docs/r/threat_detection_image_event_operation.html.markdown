---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_image_event_operation"
description: |-
  Provides a Alicloud Threat Detection Image Event Operation resource.
---

# alicloud_threat_detection_image_event_operation

Provides a Threat Detection Image Event Operation resource.

Image Event Operation.

For information about Threat Detection Image Event Operation and how to use it, see [What is Image Event Operation](https://www.alibabacloud.com/help/zh/security-center/developer-reference/api-sas-2018-12-03-addimageeventoperation).

-> **NOTE:** Available since v1.212.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_threat_detection_image_event_operation&exampleId=34e7f3c3-9c04-91ea-1293-d76f8a6d0e6c3bf6d0b8&activeTab=example&spm=docs.r.threat_detection_image_event_operation.0.34e7f3c39c&intl_lang=EN_US" target="_blank">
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

resource "alicloud_threat_detection_image_event_operation" "default" {
  event_type     = "maliciousFile"
  operation_code = "whitelist"
  event_key      = "alibabacloud_ak"
  scenarios      = <<EOF
{
  "type":"default",
  "value":""
}
EOF
  event_name     = "阿里云AK"
  conditions     = <<EOF
[
  {
      "condition":"MD5",
      "type":"equals",
      "value":"0083a31cc0083a31ccf7c10367a6e783e"
  }
]
EOF
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_threat_detection_image_event_operation&spm=docs.r.threat_detection_image_event_operation.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `conditions` - (Required, String) The rule conditions. The value is in the JSON format. For more information, see [How to use it](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-sas-2018-12-03-addimageeventoperation).

  -> **NOTE:** From version 1.255.0, `conditions` can be modified.
* `event_key` - (Optional, ForceNew, String) The keyword of the alert item.
* `event_name` - (Optional, ForceNew, String) The name of the alert item.
* `event_type` - (Required, ForceNew, String) The alert type. Valid values: `sensitiveFile`, `maliciousFile`, `buildRisk`.
* `note` - (Optional, String, Available since v1.255.0) The remarks.
* `operation_code` - (Required, ForceNew, String) The operation code. Valid values: `whitelist`.
* `resource_directory_account_id` - (Optional, ForceNew, String, Available since v2.9.0) The ID of the member account in the resource directory (Alibaba Cloud account), as a canonical decimal integer string. You can call `DescribeMonitorAccounts` to obtain this value. The API does not return this value, so it is not refreshed from the remote resource. It is sent as the `ResourceDirectoryAccountId` request parameter for the create, read, update and delete operations so that a member-account-scoped rule can be located. Setting or changing this argument forces replacement.
* `scenarios` - (Optional, Computed, String) The application scope of the rule.
* `source` - (Optional, ForceNew, Computed, String, Available since v1.255.0) The source of the whitelist. Valid values:

  - `default`: image.
  - `agentless`: agentless detection.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Image Event Operation.
* `delete` - (Defaults to 5 mins) Used when delete the Image Event Operation.
* `update` - (Defaults to 5 mins) Used when update the Image Event Operation.

## Import

Threat Detection Image Event Operation can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_image_event_operation.example <id>
```

For a resource created with `resource_directory_account_id`, append the member account ID to the resource ID separated by a colon:

```shell
$ terraform import alicloud_threat_detection_image_event_operation.example <id>:<resource_directory_account_id>
```

Keep the same `resource_directory_account_id` value in the configuration after importing; changing or removing it forces replacement.
