---
subcategory: "Live"
layout: "alicloud"
page_title: "Alicloud: alicloud_live_live_a_i_studio"
description: |-
  Provides a Alicloud Live AI Studio resource.
---

# alicloud_live_live_a_i_studio

Provides a Live AI Studio (lightweight virtual studio template) resource.

A virtual studio template defines the preview size, the background and media materials, and the matting configuration used by the Live AI Studio feature.

For information about Live AI Studio and how to use it, see [What is Live AI Studio](https://www.alibabacloud.com/help/en/live/developer-reference/api-live-2016-11-01-createliveaistudio).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** `studio_name` must be unique within the account. The update API locates the template by name and cannot rename it, so changing `studio_name` destroys and recreates the template. Import the template with its `StudioId` (the `id`).

-> **NOTE:** A template that still has bound rules cannot be deleted. Unbind the rules first, otherwise destroy fails with `IncorrectStudioStatus.Inuse`. The bound rule IDs are available in `rule_ids`.

-> **NOTE:** Backgrounds and media materials are managed through VOD resource IDs (`background_resource_id` and `media_resource_id`), which you obtain from the VOD console. The API also accepts a public material URL (`BackgroundResourceUrl`/`MediaResourceUrl`) as an alternative to a resource ID and echoes that URL in `background_resource_url` and `media_resource_url`. This resource manages materials through resource IDs only, so the read-only URL outputs are empty unless a template created with URL inputs is imported; an update from this resource does not send URL inputs. The API requires a background material (`background_resource_id`, or a background URL already present on the template) when `background_type` is set, and a media material (`media_resource_id`, or a media URL already present on the template) when `media_type` is set; the provider validates both dependencies at plan time. A template imported with URL-only background or media materials keeps those URL outputs on read and can be refreshed without changes, but any update requires configuring the matching resource ID, otherwise the provider rejects the update plan with `Missing background_resource_id for background_type` or `Missing media_resource_id for media_type`.

-> **NOTE:** `matting_layout` is a required list holding exactly one layout object, and `media_layout` is an optional list holding exactly one layout object when set; each object sets `position_x`, `position_y` and `height_normalized`, each a number from `0` to `1`. The provider converts the layout to the JSON object the Live API expects on writes and parses the JSON text returned by `DescribeLiveAIStudio` on reads. A non-empty layout returned by the API replaces the stored value, so remote changes to a non-empty layout are detected. When the API omits `media_layout`, the prior value is kept; an empty layout object (`{}`), which the API returns for an unset or cleared media layout, clears a previously stored `media_layout`, and the provider handles an empty layout string the same way. A missing, empty or empty-object `matting_layout` is treated as an invalid API response. Removing `media_layout` from the configuration keeps the current value. The API requires `media_type` to be set when `media_layout` is configured, rejects a non-empty `media_type` without a non-empty `media_layout`, and requires a media material (`media_resource_id`, or a material URL already present on the resource) when `media_type` is set. The provider validates these media dependencies at plan time. A template imported with URL-only materials keeps those URL outputs on read and can be refreshed without changes, but this resource never sends URL inputs: configure `media_resource_id` before updating such a template, otherwise the provider rejects the update plan with `Missing media_resource_id for media_type`.

-> **NOTE:** When the API omits `description`, `background_type`, `background_resource_id`, `media_type` or `media_resource_id` from a read response, the provider keeps the prior value. For the string arguments, an empty string returned by the API is stored as an empty string. For `width` and `height`, an omitted field or an empty string returned by the API clears the stored value (state becomes null), so an out-of-band removal is visible as drift and the next plan shows the configured pair again.

-> **NOTE:** `width` and `height` must be configured together and the effective pair (including a side retained from prior state) must be one of `640`x`360`, `360`x`640`, `854`x`480`, `480`x`854`, `1280`x`720`, `720`x`1280`, `1920`x`1080` or `1080`x`1920`; unsupported or incomplete pairs are rejected at plan time. Removing both arguments keeps the current pair.

-> **NOTE:** Create, read, update and delete each use one operation budget, configurable through the `timeouts` block and defaulting to 5 minutes. Within a create or update, the provider waits up to 60 seconds, clipped to the remaining operation budget, for the new or modified template to appear in `DescribeLiveAIStudio`.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_live_live_a_i_studio" "default" {
  studio_name  = var.name
  matting_type = "green"
  matting_layout = [
    {
      position_x        = 0.3
      position_y        = 0.3
      height_normalized = 0.5
    }
  ]
}
```

Full Preview Configuration

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_live_live_a_i_studio" "default" {
  studio_name = "${var.name}-hd"
  description = "created by terraform"
  width       = 1920
  height      = 1080

  matting_type = "complex"
  matting_layout = [
    {
      position_x        = 0.3
      position_y        = 0.3
      height_normalized = 0.5
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `studio_name` - (Required, ForceNew, String) The name of the virtual studio template. The name must be unique within the account. Changing this value destroys and recreates the template.
* `matting_type` - (Required, String) The matting type applied to the input stream. Valid values: `green`, `blue` and `complex`.
* `matting_layout` - (Required, List) The layout of the matted portrait. Must contain exactly one element; each element sets `position_x`, `position_y` and `height_normalized`. See [`matting_layout`](#matting_layout) below.
* `description` - (Optional, String) The description of the virtual studio template. Removing this argument keeps the current value.
* `width` - (Optional, Int) The width of the preview in pixels. Supported width and height pairs are `640`x`360`, `360`x`640`, `854`x`480`, `480`x`854`, `1280`x`720`, `720`x`1280`, `1920`x`1080` and `1080`x`1920`. Both `width` and `height` must be configured together as a supported pair; the provider validates the effective pair at plan time. Removing this argument keeps the current value. If the API omits the field or returns an empty string, the stored value is cleared to null so an out-of-band removal appears as drift.
* `height` - (Optional, Int) The height of the preview in pixels. See `width` for the supported width and height pairs; both `width` and `height` must be configured together as a supported pair. Removing this argument keeps the current value. If the API omits the field or returns an empty string, the stored value is cleared to null so an out-of-band removal appears as drift.
* `background_type` - (Optional, String) The background material type. Valid values: `VOD`, `LIVE` and `PIC`. Removing this argument keeps the current value. When set, the API requires a background material (`background_resource_id`, or a background URL already present on the template) as well; updating a URL-only template requires configuring `background_resource_id`.
* `background_resource_id` - (Optional, String) The ID of the VOD resource used as the background. Obtain it from the VOD console. Removing this argument keeps the current value. Required when `background_type` is set unless an existing background URL is kept unchanged; updating a URL-only template requires configuring `background_resource_id`.
* `media_type` - (Optional, String) The media material type. Valid values: `VOD`, `LIVE` and `PIC`. Removing this argument keeps the current value. When set, the API requires a non-empty `media_layout` and a media material (`media_resource_id`, or a material URL already present on the template) as well; updating a URL-only template requires configuring `media_resource_id`.
* `media_resource_id` - (Optional, String) The ID of the VOD resource used as the media material. Obtain it from the VOD console. Removing this argument keeps the current value. Required when `media_type` is set unless an existing material URL is kept unchanged; updating a URL-only template requires configuring `media_resource_id`.
* `media_layout` - (Optional, List) The layout of the media material. Must contain exactly one element when set; requires `media_type` to be configured as well, and `media_type` cannot be set without a non-empty `media_layout`. Removing this argument keeps the current value. See [`media_layout`](#media_layout) below.
* `timeouts` - (Optional, Block) Custom operation timeouts. Each operation defaults to `5m` when omitted. See [`timeouts`](#timeouts) below.

---

### `matting_layout`

The `matting_layout` supports the following:

* `position_x` - (Required, Float) The horizontal position of the material as a value from `0` to `1`, relative to the top-left corner of the background.
* `position_y` - (Required, Float) The vertical position of the material as a value from `0` to `1`, relative to the top-left corner of the background.
* `height_normalized` - (Required, Float) The normalized height of the material, that is, the ratio of the material height to the background height, as a value from `0` to `1`.

---

### `media_layout`

The `media_layout` supports the following:

* `position_x` - (Required, Float) The horizontal position of the media material as a value from `0` to `1`, relative to the top-left corner of the background.
* `position_y` - (Required, Float) The vertical position of the media material as a value from `0` to `1`, relative to the top-left corner of the background.
* `height_normalized` - (Required, Float) The normalized height of the media material, that is, the ratio of the material height to the background height, as a value from `0` to `1`.

---

### `timeouts`

The `timeouts` block supports the following duration strings, parsed with Go duration syntax such as `30s`, `5m` or `1h`:

* `create` - (Optional, String) Timeout for template creation and the subsequent read-back. Default `5m`.
* `read` - (Optional, String) Timeout for each refresh/read operation. Default `5m`.
* `update` - (Optional, String) Timeout for template modification and the subsequent read-back. Default `5m`.
* `delete` - (Optional, String) Timeout for template deletion and the disappearance check. Default `5m`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the virtual studio template (`StudioId`).
* `background_resource_url` - (String) The public URL of the background material returned by the API.
* `media_resource_url` - (String) The public URL of the media material returned by the API.
* `rule_ids` - (List) The IDs of the rules bound to the virtual studio template.

## Import

Live AI Studio can be imported using the StudioId, e.g.

```shell
$ terraform import alicloud_live_live_a_i_studio.example <studio_id>
```
