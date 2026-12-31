---
subcategory: "Live"
layout: "alicloud"
page_title: "Alicloud: alicloud_live_playlist"
description: |-
  Provides an Alicloud Live Playlist resource.
---

# alicloud_live_playlist

Provides a Live Playlist resource. A playlist arranges video items in playback order for a lightweight carousel production studio.

For information about Live Playlist and how to use it, see [What is Playlist](https://www.alibabacloud.com/help/en/live/developer-reference/api-live-2016-11-01-addplaylistitems).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The production studio named by `caster_id` must be a lightweight carousel studio (`NormType` `3`) with `programEffect` set to `1`, `channelEnable` set to `0` and the `lp_noTranscode` caster template. A production studio has at most one playlist: `AddPlaylistItems` requires the existing `ProgramId` when the studio already has a playlist, so a second resource for the same `caster_id` cannot create another playlist; import the existing playlist with `terraform import alicloud_live_playlist.<name> <program_id>` instead. If creating the playlist reports an error after the request was sent, check whether the playlist already exists for the `caster_id` and import it instead of retrying creation. The playlist name, repeat number and status are read back from `ListPlaylist`.

-> **NOTE:** The `program_items` block is always sent as a whole: `EditPlaylist` replaces the complete item list, so changing, adding or removing an item replaces every playlist item and assigns new `program_item_id` values. The order of `program_items` blocks is the playback order sent to the service, and the items are read back from `ListPlaylistItems` sorted by their service-assigned `index`. The `EditPlaylist` API currently documents the `vod` resource type only, so updating a playlist whose items use `url` can be rejected by the service.

-> **NOTE:** A `Running` playlist cannot be edited or deleted. The provider stops the playlist before updating its items or configuration and before deleting it, and starts it again after the update when the planned status is still `Running` (including a value carried over from the previous state).

## Example Usage

Basic Usage

```terraform
variable "caster_id" {
  type        = string
  description = "The ID of a lightweight carousel production studio (NormType 3, programEffect 1, channelEnable 0, caster template lp_noTranscode). Leave it empty to skip creating the playlist."
  default     = ""
}

variable "vod_media_id" {
  type        = string
  description = "The ID of an existing ApsaraVideo VOD media asset in the account. Leave it empty to skip creating the playlist."
  default     = ""
}

resource "alicloud_live_playlist" "default" {
  count = var.caster_id == "" || var.vod_media_id == "" ? 0 : 1

  caster_id     = var.caster_id
  program_name  = "example-playlist"
  repeat_number = 0
  status        = "Stopped"

  program_items {
    item_name      = "item1"
    resource_type  = "vod"
    resource_value = var.vod_media_id
  }
}
```

Set `caster_id` to a compatible production studio and `vod_media_id` to a VOD media asset of the account to create the playlist; the empty defaults keep the configuration valid when those resources are not available.

## Argument Reference

The following arguments are supported:

* `caster_id` - (Required, ForceNew, String) The ID of the production studio that owns the playlist, for example `alicloud_live_caster.default.id`. The studio must be a lightweight carousel studio (`NormType` `3`) with `programEffect` set to `1`, `channelEnable` set to `0` and the `lp_noTranscode` caster template. A production studio has at most one playlist: `AddPlaylistItems` requires the existing `ProgramId` when the studio already has a playlist, so a second resource for the same `caster_id` cannot create another playlist; import the existing playlist instead. Changing it forces a new resource.
* `program_items` - (Required, List) The playlist items in playback order; the order of the blocks is the playback order sent to the service, and the items are read back from `ListPlaylistItems` sorted by their service-assigned `index`. The whole list is sent on every update. See [`program_items`](#program_items) below.
* `program_name` - (Optional, Computed, String) The playlist name. Removing the argument keeps the value stored in the service.
* `repeat_number` - (Optional, Computed, Int) The number of times the playlist repeats after one full playback. Valid values: `0` (no repeat, the service default), `-1` (repeat indefinitely) and positive integers. Removing the argument keeps the value stored in the service.
* `status` - (Optional, Computed, String) The playback status of the playlist. Valid values: `Running` (started with `StartPlaylist`) and `Stopped` (stopped with `StopPlaylist`). When omitted, the provider leaves the playback state to the service and reports the status read back from `ListPlaylist`; an existing playlist keeps its current status. Removing the argument keeps the value stored in the service.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `program_items`

* `item_name` - (Required, String) The name of the playlist item.
* `resource_type` - (Required, String) The type of the media resource. Valid values: `vod` (an ApsaraVideo VOD media asset) and `url` (a third-party video URL). The `EditPlaylist` API currently documents `vod` only, so updating an existing playlist with a `url` item can be rejected by the service.
* `resource_value` - (Required, Sensitive, String) The media resource identifier: the media asset ID of an ApsaraVideo VOD media asset in the account when `resource_type` is `vod`, or the third-party video URL when `resource_type` is `url`. Marked sensitive because a `url` value can contain access credentials.
* `program_item_id` - (Computed, String) The ID of the playlist item assigned by the service.
* `index` - (Computed, Int) The playback index of the playlist item assigned by the service.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the resource. It is the playlist ID returned by the service.

## Timeouts

The `timeouts` block allows you to specify [operation timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each value uses the Go duration format, such as `30s`, `5m` or `1h`:

* `create` - (Optional, String) Used for the `AddPlaylistItems` call, the optional `StartPlaylist` call and the read-back. Defaults to `5m`.
* `read` - (Optional, String) Used for the refresh reads (`ListPlaylist` and `ListPlaylistItems`). Defaults to `5m`.
* `update` - (Optional, String) Used for the `StopPlaylist`, `EditPlaylist`, `StartPlaylist` and read-back calls. Defaults to `5m`.
* `delete` - (Optional, String) Used for the `StopPlaylist` and `DeletePlaylist` calls. Defaults to `5m`.

## Import

Live Playlist can be imported using the playlist ID, e.g.

```shell
$ terraform import alicloud_live_playlist.example <program_id>
```
