---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_waiting_room"
description: |-
  Provides a Alicloud ESA Waiting Room resource.
---

# alicloud_esa_waiting_room

Provides a ESA Waiting Room resource.

For information about ESA Waiting Room and how to use it, see [What is Waiting Room](https://next.api.alibabacloud.com/document/ESA/2024-09-10/CreateWaitingRoom).

-> **NOTE:** Available since v1.244.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_esa_waiting_room&exampleId=a04eaebe-1739-0a22-5522-32ab1ae01dc72651f739&activeTab=example&spm=docs.r.esa_waiting_room.0.a04eaebe17&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "enterpriseplan"
}

resource "alicloud_esa_site" "resource_Site_example" {
  site_name   = "terraform.site"
  instance_id = data.alicloud_esa_sites.default.sites.0.instance_id
  coverage    = "overseas"
  access_type = "NS"
}

resource "alicloud_esa_waiting_room" "default" {
  queuing_method     = "fifo"
  session_duration   = "5"
  total_active_users = "300"
  host_name_and_path {
    domain    = "sub_domain.com"
    path      = "/example"
    subdomain = "example_sub_domain.com."
  }
  host_name_and_path {
    domain    = "sub_domain.com"
    path      = "/example"
    subdomain = "example_sub_domain1.com."
  }
  host_name_and_path {
    path      = "/example"
    subdomain = "example_sub_domain2.com."
    domain    = "sub_domain.com"
  }

  waiting_room_type              = "default"
  new_users_per_minute           = "200"
  custom_page_html               = ""
  language                       = "zhcn"
  queuing_status_code            = "200"
  waiting_room_name              = "waitingroom_example"
  status                         = "off"
  site_id                        = alicloud_esa_site.resource_Site_example.id
  queue_all_enable               = "off"
  disable_session_renewal_enable = "off"
  description                    = "example"
  json_response_enable           = "off"
  cookie_name                    = "__aliwaitingroom_example"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_esa_waiting_room&spm=docs.r.esa_waiting_room.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `cookie_name` - (Required, String) Custom Cookie name.
* `custom_page_html` - (Optional, String) User-defined waiting room page content, when the waiting room type is custom type, you need to enter. The incoming content needs to be base64 encoded.
* `description` - (Optional, String) Waiting room description.
* `disable_session_renewal_enable` - (Optional, String) Disable session renewal. Valid values:
  - `on`: open.
  - `off`: closed.
* `host_name_and_path` - (Required, List) Host name and path. See [`host_name_and_path`](#host_name_and_path) below.
* `json_response_enable` - (Optional, String) The JSON response. If the accept request header contains "application/json", JSON data is returned. Valid values:
  - `on`: open.
  - `off`: closed.
* `language` - (Optional, String) The language of the waiting room page. When the waiting room type is the default type, it needs to be passed in. The following types are supported:
  - `enus`: English.
  - `zhcn`: Simplified Chinese.
  - `zhhk`: Traditional Chinese.
* `new_users_per_minute` - (Required, String) Number of new users per minute.
* `queue_all_enable` - (Optional, String) All in line. Valid values:
  - `on`: open.
  - `off`: closed.
* `queuing_method` - (Required, String) Way of queuing. Valid values:
  - `random`: random.
  - `fifo`: first in, first out.
  - `Passthrough`: through.
  - `Reject-all`: reject all.
* `queuing_status_code` - (Required, String) Waiting room status code. Valid values:
  - `200`
  - `202`
  - `429`
* `session_duration` - (Required, String) Session duration in minutes.
* `site_id` - (Required, ForceNew, String) The site ID, which can be obtained by calling the [ListSites](https://help.aliyun.com/document_detail/2850189.html) interface.
* `status` - (Required, String) Waiting room enabled status. Valid values:
  - `on`: Enable waiting room
  - `off`: Disabled waiting room
* `total_active_users` - (Required, String) Total number of active users.
* `waiting_room_name` - (Required, String) The name of the waiting room.
* `waiting_room_type` - (Required, String) Waiting room type, support:
  - `default`: Indicates the default type.
  - `custom`: indicates a custom type.

---

### `host_name_and_path`

The host_name_and_path supports the following:

* `domain` - (Required, String) The domain name.
* `path` - (Required, String) The path.
* `subdomain` - (Required, String) The subdomain.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<site_id>:<waiting_room_id>`.
* `waiting_room_id` - (String) The waiting room ID, which can be obtained by calling the [ListWaitingRooms](https://help.aliyun.com/document_detail/2850279.html) API.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Waiting Room.
* `delete` - (Defaults to 5 mins) Used when delete the Waiting Room.
* `update` - (Defaults to 5 mins) Used when update the Waiting Room.

## Import

ESA Waiting Room can be imported using the id, which consists of site_id and waiting_room_id, e.g.

```shell
$ terraform import alicloud_esa_waiting_room.example <site_id>:<waiting_room_id>
```
