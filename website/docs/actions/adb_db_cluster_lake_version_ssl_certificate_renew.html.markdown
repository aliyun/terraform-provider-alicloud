---
subcategory: "AnalyticDB for MySQL (ADB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_adb_db_cluster_lake_version_ssl_certificate_renew"
description: |-
  Provides a Alicloud ADB DB Cluster Lake Version SSL certificate renew action.
---

# alicloud_adb_db_cluster_lake_version_ssl_certificate_renew

Provides a SSL certificate renew action for AnalyticDB for MySQL (ADB) Lake version clusters. Every invocation sends a `ModifyDBClusterSSL` request with `SSLEnabled = Update` against the given cluster, so the SSL certificate can be renewed repeatedly without touching the cluster configuration.

The action deliberately does not manage state: renewal is a repeatable operation, not a convergence target. Enabling and disabling SSL stays on the `enable_ssl` boolean of the `alicloud_adb_db_cluster_lake_version` resource, whose read-only `ssl_connection_string` and `ssl_expire_time` attributes report the currently bound endpoint and the expiry of the active certificate.

For information about ADB DB Cluster Lake Version SSL and how to use it, see [What is ModifyDBClusterSSL](https://www.alibabacloud.com/help/en/analyticdb-for-mysql/developer-reference/api-adb-2021-12-01-modifydbclusterssl).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Actions are imperative operations and require Terraform 1.14 or later. Each explicit invocation renews the certificate directly: the action sends `ModifyDBClusterSSL` with `SSLEnabled = Update` every time it runs, SSL stays enabled, and the bound endpoint stays the same. The renewal itself is asynchronous — after the action completes, the new expiry becomes visible on the cluster's `ssl_expire_time` attribute shortly after.

## Example Usage

### Invoke on demand

Declare the action block next to the cluster, then invoke it explicitly with the `-invoke` option whenever the certificate needs to be renewed. The same command can be run again for the next renewal — an ordinary `terraform apply` without `-invoke` never triggers a renewal.

```terraform
provider "alicloud" {
  region = "cn-beijing"
}

resource "alicloud_vpc" "default" {
  vpc_name   = "tf-example-lake-version"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id    = "cn-beijing-f"
}

resource "alicloud_adb_db_cluster_lake_version" "default" {
  db_cluster_version                 = "5.0"
  vpc_id                             = alicloud_vpc.default.id
  vswitch_id                         = alicloud_vswitch.default.id
  zone_id                            = "cn-beijing-f"
  payment_type                       = "PayAsYouGo"
  product_form                       = "IntegrationForm"
  product_version                    = "EnterpriseVersion"
  reserved_node_size                 = "8ACU"
  reserved_node_count                = 3
  routing_controller_node_size       = "4"
  routing_controller_node_count_paid = 2
  enable_ssl                         = true
}

action "alicloud_adb_db_cluster_lake_version_ssl_certificate_renew" "renew" {
  config {
    db_cluster_id = alicloud_adb_db_cluster_lake_version.default.id
  }
}
```

Renew the certificate by running `terraform apply -invoke=action.alicloud_adb_db_cluster_lake_version_ssl_certificate_renew.renew`; repeat the same command for each subsequent renewal.

### Invoke from configuration

Trigger the renewal automatically whenever the cluster resource is updated, while the SSL configuration itself stays unchanged. Because the action is triggered from the resource itself, its `config` block must access the triggering resource through the `caller` symbol — a direct resource reference here would form a reference cycle:

```terraform
provider "alicloud" {
  region = "cn-beijing"
}

resource "alicloud_vpc" "default" {
  vpc_name   = "tf-example-lake-version"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id    = "cn-beijing-f"
}

resource "alicloud_adb_db_cluster_lake_version" "default" {
  db_cluster_version                 = "5.0"
  vpc_id                             = alicloud_vpc.default.id
  vswitch_id                         = alicloud_vswitch.default.id
  zone_id                            = "cn-beijing-f"
  payment_type                       = "PayAsYouGo"
  product_form                       = "IntegrationForm"
  product_version                    = "EnterpriseVersion"
  reserved_node_size                 = "8ACU"
  reserved_node_count                = 3
  routing_controller_node_size       = "4"
  routing_controller_node_count_paid = 2
  enable_ssl                         = true

  lifecycle {
    action_trigger {
      events  = [after_update]
      actions = [action.alicloud_adb_db_cluster_lake_version_ssl_certificate_renew.renew]
    }
  }
}

action "alicloud_adb_db_cluster_lake_version_ssl_certificate_renew" "renew" {
  config {
    db_cluster_id = caller.id
  }
}
```

## Argument Reference

The following arguments are supported:

* `db_cluster_id` - (Required, String) The ID of the AnalyticDB for MySQL Lake version cluster whose SSL certificate is renewed.
