---
subcategory: "Threat Detection"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_sca_details"
description: |-
  Provides a list of Threat Detection Sca Details to the user.
---

# alicloud_threat_detection_sca_details

This data source provides the Threat Detection Sca Details of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.3.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_threat_detection_sca_details" "default" {
}

output "sca_details" {
  value = data.alicloud_threat_detection_sca_details.default.details
}
```

## Argument Reference

The following arguments are supported:

* `search_item` - (Optional, String) The type of the search condition. Valid values: `name` and `type`. It must be configured together with `search_info`.
* `search_info` - (Optional, String) The content of the search condition. It must be configured together with `search_item`.
* `search_item_sub` - (Optional, String) The type of the sub-condition. Valid values: `port`, `pid`, `version` and `user`. It must be configured together with `search_info_sub`.
* `search_info_sub` - (Optional, String) The content of the sub-condition. It must be configured together with `search_item_sub`.
* `biz` - (Optional, String) The type of asset fingerprint that you want to query. Default value: `sca`. Valid values:
  - `sca`: middleware.
  - `sca_database`: database.
  - `sca_web`: web service.
* `lang` - (Optional, String) The language of the content within the request and response. Default value: `zh`. Valid values:
  - `zh`: Chinese.
  - `en`: English.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported:

* `details` - A list of the asset fingerprint details.

---

### `details`

The details supports the following attributes:

* `type` - (String) The type of the middleware, database or web service.
* `biz_type_dispaly` - (String) The display name of the type. The attribute name keeps the original spelling of the API.
* `process_started` - (Int) The timestamp when the process started, in seconds.
* `internet_ip` - (String) The public IP address of the server.
* `config_path` - (String) The path of the configuration file.
* `pid` - (String) The ID of the process.
* `port` - (String) The listening port of the process.
* `cmdline` - (String) The command line of the process.
* `biz_type` - (String) The type of the asset fingerprint.
* `listen_ip` - (String) The IP address that the process listens on.
* `version` - (String) The version of the middleware, database or web service.
* `instance_name` - (String) The name of the instance.
* `listen_status` - (String) The listening status of the process.
* `name` - (String) The name of the middleware, database or web service.
* `ip` - (String) The IP address of the server.
* `process_user` - (String) The user that runs the process.
* `instance_id` - (String) The ID of the instance.
* `web_path` - (String) The path of the web service.
* `ppid` - (String) The ID of the parent process.
* `intranet_ip` - (String) The private IP address of the server.
* `uuid` - (String) The UUID of the server.
* `listen_protocol` - (String) The protocol that the process listens on.
* `image_name` - (String) The name of the image.
* `path` - (String) The path of the process.
* `container_name` - (String) The name of the container.
* `proof` - (String) The evidence of the asset fingerprint.
* `create_timestamp` - (Int) The timestamp when the asset fingerprint was last scanned, in milliseconds.
* `runtime_env_version` - (String) The version of the runtime environment.
* `pod_name` - (String) The name of the pod.
