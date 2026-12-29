---
subcategory: "Live"
layout: "alicloud"
page_title: "Alicloud: alicloud_live_live_a_i_subtitle"
description: |-
  Provides a Live AI subtitle template resource.
---

# alicloud_live_live_a_i_subtitle

Provides a Live AI subtitle template resource. A template describes the source and target language, the position, the layout and the style of the real-time AI subtitles of a live stream.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Real-time AI subtitles are supported only in the China (Beijing), China (Shanghai), Singapore, Indonesia (Jakarta) and Saudi Arabia (Riyadh) regions.

-> **NOTE:** A subtitle template only takes effect in a stream after it is attached to a subtitle rule. Attaching a rule and re-pushing the stream are separate operations that are outside the scope of this resource.

-> **NOTE:** `dst_language`, `font_color`, `font_name`, `bg_color`, `show_source_lan`, `max_lines`, `border_width_normalized`, `bg_width_normalized`, `description`, `width` and `height` are Optional and Computed. When one of them is omitted from the configuration, the provider keeps the value already stored for the template (the service default for a new template), so removing it from the configuration does not reset the remote value. When the service omits `show_source_lan` and nothing is stored yet, the provider stores `false`.

## Example Usage

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

variable "name" {
  default = "terraform-example"
}

resource "alicloud_live_live_a_i_subtitle" "default" {
  subtitle_name        = var.name
  src_language         = "zh-CN"
  position_normalized  = [0.32, 0.27]
  word_per_line        = 20
  font_size_normalized = 0.037
}
```

## Argument Reference

The following arguments are supported:

* `subtitle_name` - (Required, String) The name of the subtitle template. It supports only digits, upper- and lower-case letters and hyphens, and it must not start with a hyphen.
* `src_language` - (Required, String) The source language of the subtitle. Valid values: `en-US`, `zh-CN` and `ru-RU`.
* `position_normalized` - (Required, List) The position of the subtitle as a normalized `[x, y]` pair whose origin is the bottom-left corner of the screen. Each value is multiplied by the frame height to obtain the pixel position; for example `[0.1, 0.5]` on a 720P frame places the subtitle at `(72, 360)`.
* `word_per_line` - (Required, Int) The number of characters displayed per line. Valid values: `1` to `500`.
* `font_size_normalized` - (Required, Float) The normalized font size. Valid values: `0` to `1`.
* `dst_language` - (Optional, Computed, String) The target language that the source subtitle is translated into. Valid values: `en-US`, `zh-CN`, `es-ES` and `ru-RU`.
* `font_color` - (Optional, Computed, String) The font color as an RGBA value, for example `0xFFFFFF`.
* `font_name` - (Optional, Computed, String) The font of the subtitle. Valid values: `KaiTi`, `AlibabaPuHuiTi-Regular`, `AlibabaPuHuiTi-Bold`, `AlibabaPuHuiTi-Light`, `NotoSansHans-Regular`, `NotoSansHans-Bold` and `NotoSansHans-Light`.
* `bg_color` - (Optional, Computed, String) The subtitle background color as an RGBA value, for example `0xFF0000`.
* `show_source_lan` - (Optional, Computed, Bool) Whether to display the source language together with the translated subtitle. The service defaults it to `false` when omitted; an existing value is kept when the argument is not configured.
* `max_lines` - (Optional, Computed, Int) The maximum number of subtitle lines to display.
* `border_width_normalized` - (Optional, Computed, Float) The normalized font weight (stroke width). Valid values: `0` to `1`.
* `bg_width_normalized` - (Optional, Computed, Float) The normalized subtitle background width. Valid values: `0` to `1`.
* `description` - (Optional, Computed, String) The description of the subtitle template. It can contain Chinese and English characters, digits and symbols and is limited to 128 characters. It must not be an empty string; the service does not clear the description with an empty value.
* `width` - (Optional, Computed, String) The width of the preview frame in pixels. `width` and `height` must be used together as one of the supported frame size pairs: `640`/`360`, `360`/`640`, `854`/`480`, `480`/`854`, `1280`/`720`, `720`/`1280`, `1920`/`1080` or `1080`/`1920`.
* `height` - (Optional, Computed, String) The height of the preview frame in pixels. `width` and `height` must be used together as one of the supported frame size pairs: `640`/`360`, `360`/`640`, `854`/`480`, `480`/`854`, `1280`/`720`, `720`/`1280`, `1920`/`1080` or `1080`/`1920`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the subtitle template. It equals `subtitle_id`.
* `subtitle_id` - (String) The ID of the subtitle template, returned by the create operation.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the AI subtitle template.
* `read` - (Defaults to 5 mins) Used when reading the AI subtitle template.
* `update` - (Defaults to 5 mins) Used when updating the AI subtitle template.
* `delete` - (Defaults to 5 mins) Used when deleting the AI subtitle template.

## Import

Live AI Subtitle can be imported using the `SubtitleId` returned by the create operation, e.g.

```shell
$ terraform import alicloud_live_live_a_i_subtitle.example 445409ec-7eaa-461d-8f29-4bec2eb9****
```

The import ID is the `<subtitle_id>` of the template.

Optional arguments that the service answers as empty or zero are left unset on import because an empty answer cannot be distinguished from an unset argument; configure them explicitly after import if needed. `show_source_lan` is the exception: an omitted or zero answer is stored as `false`.
