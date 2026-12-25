---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_search"
description: |-
  Provides a PolarDB Search AutoETL resource.
---

# alicloud_polardb_search

Provides a PolarDB Search AutoETL resource. The resource enables the Search engine AutoETL of one cluster database, reports its status and upgrades the cluster Search version.

-> **NOTE:** Available since v2.4.0.

-> **NOTE:** The Search APIs of PolarDB are released group by group. The AutoETL lifecycle (EnableSearchAutoETL, DescribeSearchAutoETLStatus, DisableSearchAutoETL and UpgradeSearchVersion) requires the Search group approval of the target cluster; the resource reports API errors verbatim while the group is not approved for the account.

## Example Usage

Declare the cluster database whose Search engine AutoETL is managed by setting `db_cluster_id` and `db_name`; the cluster must have the Search engine available for the account. Set `upgrade_policy` only when the Search version should be upgraded with the resource.

## Argument Reference

The following arguments are supported:

* `db_cluster_id` - (Required, ForceNew, String) The ID of the PolarDB cluster the Search engine belongs to.
* `db_name` - (Required, ForceNew, String) The database on the cluster whose Search AutoETL is managed.
* `upgrade_policy` - (Optional, String) The Search version upgrade policy sent to UpgradeSearchVersion when the resource is created with a policy set or the attribute changes. The state records the last policy that was sent; removing the attribute from the configuration does not downgrade the version. For example, `Auto`; refer to the `UpgradePolicy` parameter of `UpgradeSearchVersion` for the accepted values.
* `timeouts` - (Optional, Available since v2.4.0) See [timeouts](https://www.terraform.io/docs/configuration/blocks/resources/syntax.html#operation-timeouts).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - The ID of the Search AutoETL resource, in the format `<db_cluster_id>:<db_name>`.
* `region_id` - The region of the PolarDB cluster.
* `enabled` - Whether the Search AutoETL is enabled on the database.
* `enabled_at` - The time the Search AutoETL was enabled.
* `current_cluster` - The current PolarDB cluster information reported by the AutoETL status.
* `search_cluster` - The associated PolarSearch node information reported by the AutoETL status.
* `flink_cluster` - The Flink deployment information reported by the AutoETL status.
* `gdn` - The GDN information reported by the AutoETL status.
* `link_summary` - The AutoETL link summary reported by the status query.

## Import

PolarDB Search AutoETL can be imported using the id, in the format `<db_cluster_id>:<db_name>`, e.g.

```shell
$ terraform import alicloud_polardb_search.default pc-xxxxxxxxx:db_search
```

`upgrade_policy` is write-only: no Describe API returns the policy, so an import does not restore it and the attribute stays null in the imported state. The first apply after an import that sets `upgrade_policy` sends `UpgradeSearchVersion` again, because the update runs as soon as the planned value differs from the null state.
