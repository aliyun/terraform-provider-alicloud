---
subcategory: "App Streaming"
layout: "alicloud"
page_title: "Alicloud: alicloud_app_streaming_apps"
description: |-
  Provides a list of App Streaming published applications to the user.
---

# alicloud_app_streaming_apps

This data source provides the published applications of App Streaming (WUYING Cloud App) under the current Alibaba Cloud account.

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** Using a RAM user or STS credential requires the `appstreaming:ListPublishedApps` permission.

-> **NOTE:** The `appstream-center` API is served only from `cn-shanghai` and `ap-southeast-1`. Configure the provider `region` to one of them.

-> **NOTE:** The endpoint can be overridden with the `ALIBABA_CLOUD_ENDPOINT_APPSTREAM_CENTER` environment variable.

-> **NOTE:** The result is counted per delivery group and application combination. An application deployed in several published delivery groups is returned once per group and appears once in `ids`. Records are sorted by `app_instance_group_id` and then `app_id`, and repeated delivery group and application records are collapsed, so the result stays stable across refreshes.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

data "alicloud_app_streaming_apps" "default" {
  product_type = "CloudApp"
}

output "app_streaming_app_ids" {
  value = data.alicloud_app_streaming_apps.default.ids
}
```

Filter by application and delivery group

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

data "alicloud_app_streaming_apps" "filtered" {
  product_type            = "CloudApp"
  app_name                = "office"
  app_instance_group_name = "office-group"
}
```

## Argument Reference

The following arguments are supported:

* `product_type` - (Optional, String) The product type whose published delivery groups are queried. Defaults to `CloudApp`. Valid values: `CloudApp`, `CloudBrowser`, `WuyingServer`, `WuyingWorkstation`, `WuyingWorkstationTeam`, `WuyingWorkstationBusiness`, `AndroidCloud`, `AIAgent`. The value is case-insensitive and is normalized to its canonical spelling.
* `app_id` - (Optional, String) The application ID used to filter results, for example the `app_id` returned in `ids`. Substring matching is supported. If not set or set to an empty string, results are not filtered by application ID.
* `app_name` - (Optional, String) The application name used to filter results. Substring matching is supported. If not set or set to an empty string, results are not filtered by application name.
* `app_instance_group_id` - (Optional, String) The ID of the delivery group used to filter results, for example the `app_instance_group_id` returned in `apps`. Substring matching is supported. If not set or set to an empty string, results are not filtered by delivery group ID.
* `app_instance_group_name` - (Optional, String) The name of the delivery group used to filter results. Substring matching is supported. If not set or set to an empty string, results are not filtered by delivery group name.
* `exclude_user_id` - (Optional, String) The username for which applications already authorized through the per-application authorization are excluded from the result. Exact username match is used. Access granted through delivery-group-level authorization or user groups is not evaluated by this filter. If not set or set to an empty string, results are not filtered by user authorization.
* `page_size` - (Optional, Int) The number of records requested per page from the server. Defaults to `100`. Valid values: `1` to `100`. The server may return fewer records than requested on a page; pages are requested until the API reports all matching records have been collected.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the filters so that it stays stable across refreshes.
* `ids` - (List) A list of application IDs derived from the returned applications. An application deployed in several delivery groups appears once. The order follows the stable order of `apps`.
* `apps` - (List) A list of published applications. Each element corresponds to one application deployed in one published delivery group. Sorted by `app_instance_group_id` and then `app_id`; repeated delivery group and application records are collapsed. See [`apps`](#apps) below.
* `total_count` - (Int) The number of published application records returned. Records are counted per delivery group and application combination and equal the number of elements in `apps`.

---

### `apps`

The `apps` attribute supports the following attributes:

* `app_id` - (String) The ID of the application, for example `ca-i87mycyn419nu****`.
* `app_name` - (String) The name of the application.
* `app_icon` - (String) The URL of the application icon.
* `app_version` - (String) The version number of the application.
* `app_version_name` - (String) The version name that was set when the application version was published.
* `app_instance_group_id` - (String) The ID of the published delivery group to which the application belongs.
* `app_instance_group_name` - (String) The name of the published delivery group to which the application belongs.
* `authorized_user_count` - (Int) The number of users authorized for the application in its delivery group through the per-application authorization. The value is `0` when no user is authorized per application.

## Timeouts

The `timeouts` block supports `read`. Its value uses Go duration format, such as `30s`, `1m` or `2h45m`, and defaults to `5m`. The configured budget covers the entire read operation, including retries and every `ListPublishedApps` page. Each page uses only the remaining budget rather than restarting it.
