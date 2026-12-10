---
subcategory: "ENS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ens_key_pairs"
sidebar_current: "docs-alicloud-datasource-ens-key-pairs"
description: |-
  Provides a list of Ens Key Pairs to the user.
---

# alicloud_ens_key_pairs

This data source provides the Ens Key Pairs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.133.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ens_key_pairs" "nameRegex" {
  version    = "example_value"
  name_regex = "^my-KeyPair"
}
output "ens_key_pair_id_1" {
  value = data.alicloud_ens_key_pairs.nameRegex.pairs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `key_pair_name` - (Optional, String) The name of the key pair.
* `name_regex` - (Optional, String) A regex string to filter results by Key Pair name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `version` - (Required, String) The version number.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Key Pair IDs.
* `names` - (List) A list of Key Pair names.
* `pairs` - A list of Ens Key Pairs.

---

### `pairs`

The pairs supports the following attributes:

* `create_time` - (String) The creation time of the key pair. The date format is in accordance with ISO8601 notation and uses UTC time. The format is yyyy-MM-ddTHH:mm:ssZ.
* `id` - (String) The ID of the Key Pair.
* `key_pair_finger_print` - (String) Fingerprint of the key pair.
* `key_pair_name` - (String) The name of the key pair.
* `version` - (String) The version number.
