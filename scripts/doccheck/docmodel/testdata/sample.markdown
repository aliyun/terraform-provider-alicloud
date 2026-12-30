---
subcategory: "Sample"
layout: "alicloud"
page_title: "Alicloud: alicloud_sample_thing"
description: |-
  Provides a sample thing resource.
---

# alicloud_sample_thing

Provides a sample resource used to pin the docmodel golden.

-> **NOTE:** Available since v1.0.0.

~> **WARNING:** Use with care.

> **NOTE:** Blockquoted note style.

`NOTE`: Inline codespan note style.

## Example Usage

```terraform
resource "alicloud_sample_thing" "example" {
  name = "demo"
}

-> **NOTE:** This marker lives inside a fenced block and is not a note.
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) The name of the thing.
  It must be unique within a region.
* `type` - (Optional, String) The type of the thing. Default value: `basic`.
  Valid values: `basic`, `advanced`.
  * `rule` - (Optional, List) Nested rule entry:
    - `mode` - (Optional, String) The rule mode.
* `tags` - (Optional, Map) A mapping of tags.

### `target`

* `target_id` - (Required, String) The identifier of the target.
* `target_kind` - (Optional, String) The kind of target.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) configuration:

| Operation | Description |
|-----------|-------------|
| `create`  | Defaults to 5 minutes. |
| `delete`  | Defaults to 5 minutes. |

See [provider](https://example.com/provider) or <https://example.com/auto> for details.

![sample](https://example.com/image.png)

    indented code block line

```go
fmt.Println("hi")
```
