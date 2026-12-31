---
subcategory: "Live"
layout: "alicloud"
page_title: "Alicloud: alicloud_live_playlist"
description: |-
  Provides a list of Alicloud Live Playlists to the user.
---

# alicloud_live_playlist

This data source provides the Live Playlists of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
variable "query_playlists" {
  type        = bool
  description = "Set to true to list all playlists of the current account. Keep it false to skip the query when the Live service is not enabled."
  default     = false
}

data "alicloud_live_playlist" "default" {
  count = var.query_playlists ? 1 : 0
}

output "playlist_ids" {
  value = length(data.alicloud_live_playlist.default) == 0 ? [] : data.alicloud_live_playlist.default[0].ids
}
```

Query a playlist by ID

```terraform
variable "program_id" {
  type        = string
  description = "The ID of a playlist to query."
  default     = ""
}

data "alicloud_live_playlist" "by_id" {
  count = var.program_id == "" ? 0 : 1

  program_id = var.program_id
}

output "playlist_names" {
  value = length(data.alicloud_live_playlist.by_id) == 0 ? [] : data.alicloud_live_playlist.by_id[0].playlists[*].program_name
}
```

## Argument Reference

The following arguments are supported:

* `program_id` - (Optional, String) The playlist ID to query, for example `alicloud_live_playlist.default.id` or an ID from the `ids` output of this data source. When set, it must be non-empty and only the playlist with this ID is returned; an empty page means no playlist matches and returns an empty result even if `total_count` is positive. When omitted, playlists of the account are listed page by page, up to 100 pages (2000 playlists with a page size of 20); if more playlists exist, reading fails with a pagination limit error, so query a specific `program_id` instead.

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `id` - (Computed, String) The ID of the data source, derived from `program_id` and the matched playlist IDs.
* `ids` - (Computed, List) A list of playlist IDs that match the query.
* `total_count` - (Computed, Int) The total number of playlists reported by `ListPlaylist` for the query.
* `playlists` - (Computed, List) A list of playlists that match the query. Playlists are de-duplicated across pages; when `program_id` is omitted and `ListPlaylist` stops returning new playlists before `total_count` is reached, reading fails instead of returning a truncated list. When `program_id` is set, an empty page is treated as no match and returns an empty list regardless of `total_count`. See [`playlists`](#playlists) below.

---

### `playlists`

* `program_id` - (Computed, String) The playlist ID.
* `program_name` - (Computed, String) The playlist name.
* `caster_id` - (Computed, String) The ID of the production studio that owns the playlist.
* `domain_name` - (Computed, String) The streaming domain name of the production studio.
* `repeat_number` - (Computed, Int) The number of times the playlist repeats after one full playback. Valid values: `0` (no repeat), `-1` (repeat indefinitely) and positive integers.
* `status` - (Computed, String) The playback status of the playlist. Valid values: `Running` and `Stopped`.
