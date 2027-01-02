---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_db_instance"
description: |-
  Provides an RDS instance resource.
---

# alicloud_db_instance

Provides an RDS instance resource. A DB instance is an isolated database environment in the cloud. A DB instance can contain multiple user-created databases.

For information about RDS and how to use it, see [What is ApsaraDB for RDS](https://www.alibabacloud.com/help/en/doc-detail/26092.htm).

-> **NOTE:** This resource has a fatal bug in the version v1.155.0. If you want to use new feature, please upgrade it to v1.156.0.

-> **NOTE:** Available since v1.155.0. The SQL Server Alibaba Cloud managed certificate mode (Available since v2.9.0) can be used by omitting all SQL Server certificate fields.

-> **NOTE:** Destroying a `PrePaid` instance fails with an error since v2.1.0. To destroy it, set `force_delete` to `true` to convert the instance to `PostPaid` before deletion, or convert it by setting `instance_charge_type` to `PostPaid` and re-applying. To remove the instance from the state only, run `terraform state rm`.

-> **NOTE:** The MySQL `cluster` example below is for new instances; it does not migrate or rename existing `Finance` instances.

-> **NOTE:** SQL Server Serverless with `2019_std_sl` is no longer available for new purchases. The SQL Server 2019 standard High Availability example below uses `Postpaid` billing and does not migrate an existing Serverless instance.

## Example Usage

### Create RDS MySQL instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_db_instance&exampleId=68a4ca14-6671-8348-6221-95a96e39e6d6cf8fb824&activeTab=example&spm=docs.r.db_instance.0.68a4ca1466&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "Basic"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "Basic"
  db_instance_class        = "mysql.n2.medium.1"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}
locals {
  available_instance_classes = [for class in data.alicloud_db_instance_classes.example.instance_classes : class if length(regexall("^mysql\\.", class.instance_class)) > 0]
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_db_zones.example.zones.0.id
  vswitch_name = "terraform-example"
}

resource "alicloud_security_group" "example" {
  security_group_name = "terraform-example"
  vpc_id              = alicloud_vpc.example.id
}

resource "alicloud_db_instance" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_type            = local.available_instance_classes.0.instance_class
  instance_storage         = local.available_instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  instance_name            = "terraform-example"
  vswitch_id               = alicloud_vswitch.example.id
  monitoring_period        = "60"
  db_instance_storage_type = "cloud_essd"
  security_group_ids       = [alicloud_security_group.example.id]
}

```

### Create a RDS MySQL instance with specific parameters

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_db_instance&exampleId=9778b08f-c1e9-2996-3ae6-309e2e5e9ee604feca12&activeTab=example&spm=docs.r.db_instance.1.9778b08fc1&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "Basic"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "Basic"
  db_instance_class        = "mysql.n2.medium.1"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}
locals {
  available_instance_classes = [for class in data.alicloud_db_instance_classes.example.instance_classes : class if length(regexall("^mysql\\.", class.instance_class)) > 0]
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_db_zones.example.zones.0.id
  vswitch_name = "terraform-example"
}

resource "alicloud_security_group" "example" {
  security_group_name = "terraform-example"
  vpc_id              = alicloud_vpc.example.id
}

resource "alicloud_db_instance" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_type            = local.available_instance_classes.0.instance_class
  instance_storage         = local.available_instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  instance_name            = "terraform-example"
  vswitch_id               = alicloud_vswitch.example.id
  monitoring_period        = "60"
  db_instance_storage_type = "cloud_essd"
  security_group_ids       = [alicloud_security_group.example.id]
  parameters {
    name  = "delayed_insert_timeout"
    value = "600"
  }
  parameters {
    name  = "max_length_for_sort_data"
    value = "2048"
  }
}
```

### Create a High Availability RDS MySQL Instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_db_instance&exampleId=4b50f5e4-5909-8ef5-5859-01c08c1355be7d668db8&activeTab=example&spm=docs.r.db_instance.2.4b50f5e459&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "HighAvailability"
  db_instance_class        = "mysql.n2.medium.2c"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}
locals {
  available_instance_classes = [for class in data.alicloud_db_instance_classes.example.instance_classes : class if length(regexall("^mysql\\.", class.instance_class)) > 0]
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  count        = 2
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = format("172.16.%d.0/24", count.index + 1)
  zone_id      = data.alicloud_db_zones.example.zones[count.index].id
  vswitch_name = format("terraform_example_%d", count.index + 1)
}

resource "alicloud_security_group" "example" {
  security_group_name = "terraform-example"
  vpc_id              = alicloud_vpc.example.id
}

resource "alicloud_db_instance" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "HighAvailability"
  instance_type            = data.alicloud_db_instance_classes.example.instance_classes.0.instance_class
  instance_storage         = data.alicloud_db_instance_classes.example.instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  instance_name            = "terraform-example"
  vswitch_id               = join(",", alicloud_vswitch.example.*.id)
  monitoring_period        = "60"
  db_instance_storage_type = "cloud_essd"
  security_group_ids       = [alicloud_security_group.example.id]
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  zone_id_slave_a          = data.alicloud_db_zones.example.zones.1.id
}

```

### Create a High Availability RDS MySQL Instance with multi zones

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_db_instance&exampleId=7f44ae17-f632-5f9a-3bcd-bf035cc7d477f677f388&activeTab=example&spm=docs.r.db_instance.3.7f44ae17f6&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "tf_example"
}

data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "HighAvailability"
  instance_charge_type     = "PostPaid"
  db_instance_storage_type = "cloud_essd"
}
locals {
  available_instance_classes = [for class in data.alicloud_db_instance_classes.example.instance_classes : class if length(regexall("^mysql\\.", class.instance_class)) > 0]
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  count        = 2
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = format("172.16.%d.0/24", count.index + 1)
  zone_id      = data.alicloud_db_zones.example.zones[count.index].id
  vswitch_name = format("%s_%d", var.name, count.index)
}

resource "alicloud_security_group" "example" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.example.id
}

resource "alicloud_db_instance" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "HighAvailability"
  instance_type            = local.available_instance_classes.0.instance_class
  instance_storage         = local.available_instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  instance_name            = var.name
  vswitch_id               = join(",", alicloud_vswitch.example.*.id)
  monitoring_period        = "60"
  db_instance_storage_type = "cloud_essd"
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  zone_id_slave_a          = data.alicloud_db_zones.example.zones.1.id
}
```

### Create a Cluster Edition RDS MySQL Instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_db_instance&exampleId=d6a43bad-8e5c-dc3e-ce0e-598136e9cdbb2315fbe8&activeTab=example&spm=docs.r.db_instance.4.d6a43bad8e&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "tf-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "cluster"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "cluster"
  db_instance_class        = "mysql.n2.medium.xc"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}
locals {
  available_instance_classes = [for class in data.alicloud_db_instance_classes.example.instance_classes : class if length(regexall("^mysql\\.", class.instance_class)) > 0]
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  count        = 2
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = format("172.16.%d.0/24", count.index + 1)
  zone_id      = data.alicloud_db_zones.example.zones[count.index].id
  vswitch_name = format("%s_%d", var.name, count.index)
}

resource "alicloud_security_group" "example" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.example.id
}

resource "alicloud_db_instance" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "cluster"
  instance_type            = data.alicloud_db_instance_classes.example.instance_classes.0.instance_class
  instance_storage         = data.alicloud_db_instance_classes.example.instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  instance_name            = var.name
  vswitch_id               = join(",", alicloud_vswitch.example.*.id)
  monitoring_period        = "60"
  db_instance_storage_type = "cloud_essd"
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  zone_id_slave_a          = data.alicloud_db_zones.example.zones.1.id
}
```

### Create a Serverless RDS MySQL Instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_db_instance&exampleId=f0cbdff6-c03a-c52b-383c-ae2dd1fd695361ab971c&activeTab=example&spm=docs.r.db_instance.5.f0cbdff6c0&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "tf-accdbinstance"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "Serverless"
  category                 = "serverless_basic"
  db_instance_storage_type = "cloud_essd"
}

locals {
  zone_id = coalesce(
    one([for id in data.alicloud_db_zones.example.ids : id if id == "cn-hangzhou-j"]),
    one([for id in data.alicloud_db_zones.example.ids : id if id == "cn-hangzhou-k"]),
    data.alicloud_db_zones.example.ids[0],
  )
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = local.zone_id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "serverless_basic"
  db_instance_class        = "mysql.n2.serverless.1c"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "Serverless"
  commodity_code           = "rds_serverless_public_cn"
}
locals {
  available_instance_classes = [for class in data.alicloud_db_instance_classes.example.instance_classes : class if length(regexall("^mysql\\.", class.instance_class)) > 0]
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = local.zone_id
  vswitch_name = var.name
}

resource "alicloud_db_instance" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_storage         = local.available_instance_classes.0.storage_range.0.min
  instance_type            = local.available_instance_classes.0.instance_class
  instance_charge_type     = "Serverless"
  instance_name            = var.name
  zone_id                  = local.zone_id
  vswitch_id               = alicloud_vswitch.example.id
  db_instance_storage_type = "cloud_essd"
  category                 = "serverless_basic"
  serverless_config {
    max_capacity = 8
    min_capacity = 0.5
    auto_pause   = false
    switch_force = false
  }
}

```

### Create a Serverless RDS PostgreSQL Instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_db_instance&exampleId=3457ee01-3106-7d9d-f1e0-f3690c8b9d53a4f97404&activeTab=example&spm=docs.r.db_instance.6.3457ee0131&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "tf-accdbinstance"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_db_zones" "example" {
  engine                   = "PostgreSQL"
  engine_version           = "14.0"
  instance_charge_type     = "Serverless"
  category                 = "serverless_basic"
  db_instance_storage_type = "cloud_essd"
}

locals {
  zone_id = coalesce(
    one([for id in data.alicloud_db_zones.example.ids : id if id == "cn-hangzhou-b"]),
    one([for id in data.alicloud_db_zones.example.ids : id if id == "cn-hangzhou-j"]),
    one([for id in data.alicloud_db_zones.example.ids : id if id == "cn-hangzhou-k"]),
    data.alicloud_db_zones.example.ids[0],
  )
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = local.zone_id
  engine                   = "PostgreSQL"
  engine_version           = "14.0"
  category                 = "serverless_basic"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "Serverless"
  commodity_code           = "rds_serverless_public_cn"
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.example.id
  zone_id      = local.zone_id
  cidr_block   = "172.16.0.0/24"
}

resource "alicloud_db_instance" "example" {
  engine                   = "PostgreSQL"
  engine_version           = "14.0"
  instance_storage         = data.alicloud_db_instance_classes.example.instance_classes.0.storage_range.0.min
  instance_type            = data.alicloud_db_instance_classes.example.instance_classes.0.instance_class
  instance_charge_type     = "Serverless"
  instance_name            = var.name
  zone_id                  = local.zone_id
  vswitch_id               = alicloud_vswitch.example.id
  db_instance_storage_type = "cloud_essd"
  category                 = "serverless_basic"
  serverless_config {
    max_capacity = 12
    min_capacity = 0.5
  }
}
```

### Create a High Availability RDS SQLServer Instance with auto upgrade minor version

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_db_instance&exampleId=1b056009-c0c0-8b06-5c28-a9f20c80f344d64f33d0&activeTab=example&spm=docs.r.db_instance.7.1b056009c0&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "tf-accdbinstance"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_db_zones" "example" {
  engine                   = "SQLServer"
  engine_version           = "2019_std_ha"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = data.alicloud_db_zones.example.ids.0
  engine                   = "SQLServer"
  engine_version           = "2019_std_ha"
  category                 = "HighAvailability"
  db_instance_class        = "mssql.x4.medium.s2"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  count        = 2
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = format("172.16.%d.0/24", count.index + 1)
  zone_id      = data.alicloud_db_zones.example.ids[count.index]
  vswitch_name = format("%s_%d", var.name, count.index)
}

resource "alicloud_db_instance" "example" {
  engine                     = "SQLServer"
  engine_version             = "2019_std_ha"
  instance_storage           = data.alicloud_db_instance_classes.example.instance_classes.0.storage_range.0.min
  instance_type              = data.alicloud_db_instance_classes.example.instance_classes.0.instance_class
  instance_charge_type       = "Postpaid"
  instance_name              = var.name
  zone_id                    = data.alicloud_db_zones.example.ids.0
  zone_id_slave_a            = data.alicloud_db_zones.example.ids.1
  vswitch_id                 = join(",", alicloud_vswitch.example.*.id)
  db_instance_storage_type   = "cloud_essd"
  category                   = "HighAvailability"
  auto_upgrade_minor_version = "Auto"
}

```

### Create a RDS MySQL instance with multiple whitelist groups

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "example" {
  zone_id                  = data.alicloud_db_zones.example.zones.0.id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}
locals {
  available_instance_classes = [for class in data.alicloud_db_instance_classes.example.instance_classes : class if length(regexall("^mysql\\.", class.instance_class)) > 0]
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.example.id
  zone_id      = data.alicloud_db_zones.example.zones.0.id
  cidr_block   = "172.16.0.0/24"
}

resource "alicloud_db_instance" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  db_instance_storage_type = "cloud_essd"
  instance_type            = local.available_instance_classes.0.instance_class
  instance_storage         = local.available_instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  instance_name            = var.name
  vswitch_id               = alicloud_vswitch.example.id
  security_ips             = ["10.0.0.1"]

  db_instance_ip_arrays {
    name         = "office"
    security_ips = ["10.10.10.0/24"]
  }

  db_instance_ip_arrays {
    name         = "partner"
    security_ips = ["172.16.0.0/24", "192.168.1.10"]
  }
}
```

### Deleting `alicloud_db_instance` or removing it from your configuration

By default, the `alicloud_db_instance` resource cannot destroy a `Prepaid` (Subscription) DB instance. Deleting the resource or removing it from your configuration will remove it from the state file and management, but will not destroy the DB Instance. You can resume managing the subscription db instance via the AlibabaCloud Console.

To destroy a Subscription DB instance, set `force_delete = true` on the resource. Terraform will first convert the instance from `PrePaid` to `PostPaid` (settling the remaining subscription period) and then delete it. This conversion has billing consequences, so it must be enabled explicitly.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_db_instance&spm=docs.r.db_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `engine` - (Required, ForceNew, String) Database type. Supported values:
  - `MySQL`: MySQL.
  - `SQLServer`: SQL Server.
  - `PostgreSQL`: PostgreSQL.
  - `MariaDB`: MariaDB.

  -> **NOTE:** When the `engine_version` changes, it can be used as the target database version for the large version upgrade of RDS for MySQL instance.
* `engine_version` - (Required, String) Database version. Value options can refer to the latest docs [CreateDBInstance](https://www.alibabacloud.com/help/doc-detail/26228.htm) `EngineVersion`.
  - `MySQL`: [ 5.5、5.6、5.7、8.0、8.4 ]
  - `SQLServer`: [ 2008r2、08r2_ent_ha、2012、2012_ent_ha、2012_std_ha、2012_web、2014_std_ha、2016_ent_ha、2016_std_ha、2016_web、2017_std_ha、2017_ent、2019_std_ha、2019_ent、2022_web、2022_std_ha、2022_ent、2025_std、2025_ent ]
  - `PostgreSQL`: [ 10.0、11.0、12.0、13.0、14.0、15.0 ]
  - `MariaDB`: [ 10.3 ]
  **Serverless**
  - `MySQL`: [ 5.7、8.0 ]
  - `SQLServer`: [ 2016_std_sl、2017_std_sl、2019_std_sl ]
  - `PostgreSQL`: [ 14.0 ]
  - MariaDB does not support creating serverless instances.
* `instance_type` - (Required, String) DB Instance type. For details, see [Instance type table](https://www.alibabacloud.com/help/doc-detail/26312.htm).
  - To create a serverless instance, please pass the following values:
  - MySQL basic: mysql.n2.serverless.1c
  - MySQL high availability: mysql.n2.serverless.2c
  - SQLServer high availability: mssql.mem2.serverless.s2
  - PostgreSQL basic: pg.n2.serverless.1c

  -> **NOTE:** When `storage_auto_scale="Enable"`, do not perform `instance_storage` check. when `storage_auto_scale="Disable"`, if the instance itself `instance_storage`has changed. You need to manually revise the `instance_storage` in the template value. When `payment_type="Serverless"` and when modifying, do not perform `instance_storage` check. Otherwise, check.
* `instance_storage` - (Required, Int) User-defined DB instance storage space. Value range:
  - [5, 2000] for MySQL/PostgreSQL HA dual node edition;
  - [20,1000] for MySQL 5.7 basic single node edition;
  - [10, 2000] for SQL Server 2008R2;
  - [20,2000] for SQL Server 2012 basic single node edition
    Increase progressively at a rate of 5 GB. For details, see [Instance type table](https://www.alibabacloud.com/help/doc-detail/26312.htm).
    Note: There is extra 5 GB storage for SQL Server Instance, and it is not in specified `instance_storage`.

* `db_instance_storage_type` - (Optional, Computed, String, Available since v1.68.0) The storage type of the instance. Serverless instance, only `cloud_essd` can be selected. Valid values:
  - `local_ssd`: specifies to use local SSDs. This value is recommended.
  - `cloud_ssd`: specifies to use standard SSDs.
  - `cloud_essd`: specifies to use enhanced SSDs (ESSDs).
  - `cloud_essd2`: specifies to use enhanced SSDs (ESSDs).
  - `cloud_essd3`: specifies to use enhanced SSDs (ESSDs).
  - `general_essd`: general essd.

* `template_id_list` - (Optional, List, Available since v1.254.0)  Whitelist Template ID List. It conflicts with `db_instance_ip_arrays`.

* `cold_data_enabled` - (Optional, Bool, Available since 1.254.0) High performance cloud disk data archiving function switch.Example value:
  - `true`: Enable high-performance cloud disk data archiving function.
  - `false`: Disable high-performance cloud disk data archiving function.

* `db_time_zone` - (Optional, ForceNew, Computed, String, Available since v1.136.0) The time zone of the instance. This parameter takes effect only when you set the `Engine` parameter to MySQL or PostgreSQL.
  - If you set the `Engine` parameter to MySQL.
    * This time zone of the instance is in UTC. Valid values: `-12:59` to +13:00.
    * You can specify this parameter when the instance is equipped with local SSDs. For example, you can specify the time zone to Asia/Hong_Kong. For more information about time zones, see [Time zones](https://www.alibabacloud.com/help/doc-detail/297356.htm).
  - If you set the `Engine` parameter to PostgreSQL.
    * This time zone of the instance is not in UTC. For more information about time zones, see [Time zones](https://www.alibabacloud.com/help/doc-detail/297356.htm).
    * You can specify this parameter only when the instance is equipped with standard SSDs or ESSDs.

  -> **NOTE:** You can specify the time zone when you create a primary instance. You cannot specify the time zone when you create a read-only instance. Read-only instances inherit the time zone of their primary instance. If you do not specify this parameter, the system assigns the default time zone of the region where the instance resides.
* `sql_collector_status` - (Optional, Computed, String, Available since v1.70.0) The sql collector status of the instance. Valid values are `Enabled`, `Disabled`, Default to `Disabled`.
* `sql_collector_config_value` - (Optional, Int, Available since v1.70.0) The sql collector keep time of the instance. Valid values are `30`, `180`, `365`, `1095`, `1825`, Default to `30`.

  -> **NOTE:** This parameter takes effect when sql_collector_status is set to Enabled and does not take effect when sql_collector_status is set to Disabled.

* `instance_name` - (Optional, String) The name of DB instance. It a string of 2 to 256 characters.
* `connection_string_prefix` - (Optional, Computed, String, Available since v1.126.0) The private connection string prefix. If you want to update public connection string prefix, please use resource `alicloud_db_connection` [`connection_prefix`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/db_connection#connection_prefix).

  -> **NOTE:** The prefix must be 8 to 64 characters in length and can contain letters, digits, and hyphens (-). It cannot contain Chinese characters and the special characters `~!#%^&*=+|{};:'",<>/?`
* `port` - (Optional, Computed, String, Available since v1.126.0) The private port of the database service. If you want to update public port, please use resource `alicloud_db_connection` [port](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/db_connection#port).
* `instance_charge_type` - (Optional, String) Valid values are `Prepaid`, `Postpaid`, `Serverless`, Default to `Postpaid`. Currently, the resource only supports PostPaid to PrePaid. For more information, see [Overview](https://www.alibabacloud.com/help/en/apsaradb-for-rds/latest/what-is-serverless?spm=a2c63.p38356.0.0.772a28cfTAGqIv).
* `resource_group_id` (Optional, Computed, String, Available since v1.86.0, Modifiable in 1.115.0) The ID of resource group which the DB instance belongs.
* `period` - (Optional, Int) The duration that you will buy DB instance (in month). It is valid when `instance_charge_type` is `PrePaid`. Valid values: `1~9`, 12, 24, 36.

  -> **NOTE:** The attribute `period` is only used to create Subscription instance or modify the PayAsYouGo instance to Subscription. Once effect, it will not be modified that means running `terraform apply` will not effect the resource.
* `force_delete` - (Optional, Bool) Used to forcibly delete a `PrePaid` (Subscription) RDS instance. When set to `true`, the instance is converted to `PostPaid` before deletion, which settles the remaining subscription period. Default to `false`. It only takes effect when `instance_charge_type` is `Prepaid`.
* `monitoring_period` - (Optional, Computed, Int) The monitoring frequency in seconds. Valid values are 5, 10, 60, 300. Defaults to `300`.
* `auto_renew` - (Optional, Bool, Available since v1.34.0) Whether to renewal a DB instance automatically or not. It is valid when `instance_charge_type` is `PrePaid`. Default to `false`.
* `auto_renew_period` - (Optional, Int, Available since v1.34.0) Auto-renewal period of an instance, in the unit of the month. It is valid when `instance_charge_type` is `PrePaid`. Valid values: `1` to `12`. The default value is `1`.
* `zone_id` - (ForceNew, Optional, Computed, String) The Zone to launch the DB instance. From version 1.8.1, it supports multiple zone.
  If it is a multi-zone and `vswitch_id` is specified, the vswitch must in the one of them.
  The multiple zone ID can be retrieved by setting `multi` to "true" in the data source `alicloud_zones`.
* `vswitch_id` - (ForceNew, Optional, String) The virtual switch ID to launch DB instances in one VPC. If there are multiple vswitches, separate them with commas.
* `private_ip_address` - (Optional, Computed, String, Available since v1.125.0) The private IP address of the instance. The private IP address must be within the Classless Inter-Domain Routing (CIDR) block of the vSwitch that is specified by the VSwitchId parameter.
* `security_ips` - (Optional, Computed, Set) List of IP addresses allowed to access all databases of an instance. The list contains up to 1,000 IP addresses, separated by commas. Supported formats include 0.0.0.0/0, 10.23.12.24 (IP), and 10.23.12.24/24 (Classless Inter-Domain Routing (CIDR) mode. /24 represents the length of the prefix in an IP address. The range of the prefix length is [1,32]). The provider retains the legacy serialization behavior for these entries; the API may reject malformed values. When `modify_mode` is `Cover` or unset (the API default), applying `security_ips = []` to an existing instance writes `127.0.0.1` to the selected whitelist group. Read returns that address, and subsequent plans treat the explicit empty list as converged with the `127.0.0.1` state without rewriting the whitelist. Explicit `Append` preserves existing addresses while adding `127.0.0.1`, and `Delete` requests removal of `127.0.0.1`; these modes follow their API semantics and do not guarantee a localhost-only state or the convergence behavior above. During instance creation, if `db_instance_ip_array_name` selects a non-default group that does not already exist, `security_ips = []` does not create or converge that named group: the create request uses `127.0.0.1` without selecting the group, and the legacy-group update is skipped for the new resource. Ensure that the named group exists before relying on the empty-list behavior in a subsequent update. Leaving `security_ips` unset preserves the cloud value.
* `db_instance_ip_array_name` - (Optional, String, Available since v1.125.0) The name of the IP address whitelist. Defaults to `Default`. The whitelist group is matched case-insensitively when the whitelist is read back, so a group whose name differs from this value only in letter case still reads back its addresses instead of appearing empty.

  -> **NOTE:** A maximum of 200 IP address whitelists can be configured for each instance.
* `db_instance_ip_array_attribute` - (Optional, String, Available since v1.125.0) The attribute of the IP address whitelist. By default, this parameter is empty.

  -> **NOTE:** The IP address whitelists that have the hidden attribute are not displayed in the ApsaraDB RDS console. These IP address whitelists are used to access Alibaba Cloud services, such as Data Transmission Service (DTS).
* `db_instance_ip_arrays` - (Optional, Set, Available since v2.4.0) A set of IP address whitelist group blocks for MySQL, PostgreSQL and SQL Server instances. Each block manages one whitelist group, and all configured groups are created, updated or deleted within a single apply. The ModifySecurityIps API contract documents a maximum of 200 whitelist groups per instance, subject to engine- and account-specific quotas. The undeletable `default` group always uses one group, and a `db_instance_ip_array_name` other than `default` uses a second one. The schema allows at most 199 blocks as a static upper bound, and the plan refuses a configuration beyond what this reserved-group occupancy leaves. See [`db_instance_ip_arrays`](#db_instance_ip_arrays) below. It conflicts with `template_id_list`.

  -> **NOTE:** The ModifySecurityIps API contract also covers MariaDB, but this resource does not support MariaDB groups. Engine- and account-specific quotas can be lower than the API contract's 200-group maximum; in particular, the SQL Server and PostgreSQL console documentation separately reports a limit of 50 whitelist groups per instance. The provider enforces the 199-block schema limit and the plan-time reserved-group check, but does not preflight engine- or account-specific quotas. Hidden system groups used by Alibaba Cloud services (such as DMS, DTS and DAS) and groups created outside Terraform also occupy the instance quota but cannot be counted during plan. The ModifySecurityIps call enforces the effective limit at apply time, so a plan that passes the provider's checks can still fail when the available quota is exhausted or lower than the static upper bound.

  -> **NOTE:** Group names must be unique and must differ from `db_instance_ip_array_name`. Group names are compared case-insensitively, so names that differ only in letter case (for example `office` and `Office`) name the same group: they are rejected as duplicates, and a case variant of `default` or of `db_instance_ip_array_name` is reserved. The ModifySecurityIps contract documents the default group as `Default` while its own examples and the console use `default`, and how the service treats names that differ only in case is not documented, so the provider refuses ambiguous case variants during plan instead of writing, adopting or deleting a group whose identity is uncertain. The group configured through `security_ips` is managed separately and is not managed by `db_instance_ip_arrays`. Removing a block removes that group from the instance and renaming a block removes the old group and creates the new one, except that a rename which differs only in letter case (for example `office` to `Office`) is rejected during the plan, because the service would treat it as a delete and re-create of the same group; remove the group and apply first, then re-add it with the new name. The ModifySecurityIps API has no documented delete-group operation: its `Delete` mode removes the specified IP addresses from a group and requires at least one address to remain, and no group-removal API is documented for any engine. Removal first tries `ModifyMode=Cover` with an empty IP list; if the group remains, the provider tries `ModifyMode=Delete` with the group's current IP list, then requires consistent absence read-backs. This fallback is not a deletion guarantee for every engine or combination. If the write or read-back fails, or absence is not confirmed, the apply returns the original error and the group must be checked outside Terraform. The `default` group and groups that are not managed by this resource are never deleted. Groups with a nonempty `DBInstanceIPArrayAttribute`, including system- or template-provided groups, are protected: they are not adopted, modified or deleted through `db_instance_ip_arrays`. If a previously managed group acquires a nonempty attribute, direct management stops with an error instead of removing its ownership record or changing the group.

  -> **NOTE:** This resource never takes over an existing whitelist group that was created outside Terraform. When a declared group already exists on the instance and is not present in `db_instance_ip_arrays_managed`, the plan fails before any change is made. Delete the group outside Terraform or choose another name. Ownership is recorded only after the API write and a read-back confirm the group, and a failed apply never grants ownership of the declared groups.

  -> **NOTE:** Import does not populate `db_instance_ip_arrays` or `db_instance_ip_arrays_managed`, so whitelist groups created outside Terraform are not adopted. A plan that declares an already existing group after import is refused; remove the group outside Terraform before declaring it.

  -> **NOTE:** The group name must be unique within the block and is validated by the API; it is limited to 1 to 64 characters, and names the API rejects (for example, names containing spaces) are not created. If the API rejects a group during apply, other field updates may already have taken effect. The provider attempts to remove groups created in the same apply and to restore confirmed changes and deletions of previously managed groups, so the recorded prior whitelist matches the cloud; other completed field changes are not restored, and any group whose write outcome is unknown must be checked outside Terraform. The original error is returned.

  -> **NOTE:** `db_instance_ip_arrays` and `template_id_list` are mutually exclusive. Remove all directly managed groups before attaching a whitelist template, and detach the template before declaring directly managed groups. Before creating, modifying or finally removing direct groups, the provider also checks for externally linked whitelist templates and rejects the change if any are linked, so direct writes cannot interfere with template-managed groups.
* `security_ip_type` - (Optional, String, Available since v1.125.0) The type of IP address in the IP address whitelist.
* `db_is_ignore_case` - (Optional, Computed, Bool, Available since v1.168.0) Specifies whether table names on the instance are case-sensitive. Valid values: `true`, `false`.
  - `true` - Table names are not case-sensitive. This is the default value.
  - `false` - Table names are case-sensitive.
* `whitelist_network_type` - (Optional, String, Available since v1.125.0) The network type of the IP address whitelist. Defaults to `MIX`. Valid values:
  - `Classic`: classic network in enhanced whitelist mode
  - `VPC`: virtual private cloud (VPC) in enhanced whitelist mode
  - `MIX`: standard whitelist mode

  -> **NOTE:** In standard whitelist mode, IP addresses and CIDR blocks can be added only to the default IP address whitelist. In enhanced whitelist mode, IP addresses and CIDR blocks can be added to both IP address whitelists of the classic network type and those of the VPC network type.
* `modify_mode` - (Optional, String, Available since v1.125.0) The method that is used to modify the IP address whitelist. Defaults to `Cover`. Valid values:
  - `Cover`: Use the value of the SecurityIps parameter to overwrite the existing entries in the IP address whitelist.
  - `Append`: Add the IP addresses and CIDR blocks that are specified in the SecurityIps parameter to the IP address whitelist.
  - `Delete`: Delete IP addresses and CIDR blocks that are specified in the SecurityIps parameter from the IP address whitelist. You must retain at least one IP address or CIDR block.
* `security_ip_mode` - (Optional, String, Available since v1.62.1)  Valid values are `normal`, `safety`, Default to `normal`. support `safety` switch to high security access mode.
* `fresh_white_list_readins` - (Optional, String, Available since v1.148.0) The read-only instances to which you want to synchronize the IP address whitelist.
  - If the instance is attached with a read-only instance, you can use this parameter to synchronize the IP address whitelist to the read-only instance. If the instance is attached with multiple read-only instances, the read-only instances must be separated by commas (,).
  - If the instance is not attached with a read-only instance, this parameter is empty.
* `parameters` - (Optional, Computed, List) Set of parameters needs to be set after DB instance was launched. Available parameters can refer to the latest docs [View database parameter templates](https://www.alibabacloud.com/help/doc-detail/26284.htm) . See [`parameters`](#parameters) below.

  -> **NOTE:** The system will use `520` or `532` connections from `max_connections` depending on your instance type.

* `force_restart` - (Optional, Bool, Available since v1.75.0) Set it to true to make some parameter efficient when modifying them. Default to `false`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
  - Key: It can be up to 64 characters in length. It cannot begin with `aliyun`, `acs:`, `aliyun`, or `https://`. It cannot be a null string.
  - Value: It can be up to 128 characters in length. It cannot begin with `aliyun`, `acs:`, `http://`, or `https://`. It can be a null string.

  -> **NOTE:** From 1.63.0, the tag key and value are case sensitive. Before that, they are not case sensitive.

* `security_group_id` - (Deprecated, String) It has been deprecated from 1.69.0 and use `security_group_ids` instead.
* `security_group_ids` - (Optional, Computed, List(string, Set) , Available since v1.69.0) The list IDs to join ECS Security Group. At most supports three security groups.
* `maintain_time` - (Optional, Computed, String, Available since v1.56.0) Maintainable time period format of the instance: HH:MMZ-HH:MMZ (UTC time)
* `auto_upgrade_minor_version` - (Optional, Computed, String, Available since v1.62.1) The upgrade method to use. This parameter is supported for ApsaraDB RDS MySQL, PostgreSQL and SQL Server instances. Valid values:
  - `Auto`: Instances are automatically upgraded to a higher minor version.
  - `Manual`: Instances are forcibly upgraded to a higher minor version when the current version is unpublished.

  If this argument is not set, it is not sent to the server and the server-side default applies. For PostgreSQL instances, only cloud disk instances support automatic minor engine version upgrades.

  See more [details and limitation](https://www.alibabacloud.com/help/doc-detail/123605.htm).
* `upgrade_db_instance_kernel_version` - (Deprecated from v1.198.0, Bool)  Whether to upgrade a minor version of the kernel. Valid values:
  - `true`: upgrade
  - `false`: not to upgrade

  -> **NOTE:** Database Engine and Version: Supports only MySQL `5.7` or `8.0` instances.

  -> **NOTE:** Storage Type: Supports only ESSD cloud disks and general-purpose cloud disks.

  -> **NOTE:** Activation Stage: Supports only during instance creation or when enabling write optimization features for existing  (high-availability/cluster series) instances.

* `optimized_writes` - (Optional, Computed, String, Available since v1.245.0) Write optimization function switch. supported engine type: `MySQL`. Valid values:
  - `optimized`: Enable
  - `none`: Disable
* `upgrade_time` - (Optional, String, Available since v1.126.0) The method to update the minor engine version. Defaults to `Immediate`. It is valid when an upgrade is planned for `target_minor_version`. Valid values:
  - `Immediate`: The minor engine version is immediately updated.
  - `MaintainTime`: The minor engine version is updated during the maintenance window. For more information about how to change the maintenance window, see ModifyDBInstanceMaintainTime.
  - `SpecifyTime`: The minor engine version is updated at the point in time you specify.
* `switch_time` - (Optional, String, Available since v1.126.0) The specific point in time when you want to perform the update. Specify the time in the ISO 8601 standard in the `yyyy-MM-ddTHH:mm:ssZ` format. It is valid when an upgrade is planned for `target_minor_version`. The time must be in UTC.

  -> **NOTE:** This parameter takes effect only when you set the UpgradeTime parameter to SpecifyTime.
* `target_minor_version` - (Optional, Computed, String, Available since v1.126.0) The minor engine version to which you want to update the instance. You must specify the minor engine version in one of the following formats:
  - `PostgreSQL`: `rds_postgres_<Major engine version>00_<Minor engine version>`. Example: `rds_postgres_1200_20200830`. Babelfish-enabled instances append `_babelfish`, for example `rds_postgres_1500_20200101_babelfish`.
  - `MySQL`: `<RDS edition>_<Minor engine version>`. Examples: `rds_20200229`, `xcluster_20200229`, and `xcluster80_20200229`. The following RDS editions are supported:
    * `rds`: The instance runs RDS Basic or High-availability Edition.
    * `xcluster`: The instance runs MySQL 5.7 on RDS Enterprise Edition.
    * `xcluster80`: The instance runs MySQL 8.0 on RDS Enterprise Edition.
  - `SQLServer`: `<Minor engine version>`. Example: `15.0.4073.23`.

  PostgreSQL minor version upgrades require a cloud-disk instance. SQL Server minor version upgrades are available only for SQL Server `2019` and are not supported for Serverless or shared instances, instances joined to Active Directory, instances using the simple recovery model, or instances with LinkedServer enabled. An upgrade can take an extended period and interrupt connections, and downgrades are not supported. Service-side eligibility errors are returned.

  SQL Server host migration deletes privileged accounts and SSIS, SSAS, and SSRS programs and files on the original host; migrate or back up required accounts, programs, and files before upgrading. Preparation and upgrade can affect SQL Server Agent job scheduling. With `MaintainTime`, scheduled backups are disabled during the operation window. See [SQL Server minor version upgrade precautions](https://www.alibabacloud.com/help/en/rds/apsaradb-rds-for-sql-server/update-the-minor-engine-version-of-an-apsaradb-rds-for-sql-server-instance).

  When explicitly configured, `target_minor_version` is the minimum acceptable minor version and is preserved across refresh. If `current_minor_version` is lower, the provider plans an in-place upgrade. If `current_minor_version` is equal to or higher than the target, the provider does not plan an upgrade or downgrade. When omitted, `target_minor_version` tracks the observed `current_minor_version` and does not request an upgrade on its own.

  -> **NOTE:** For more information about minor engine versions, see Release notes of minor AliPG versions, Release notes of minor AliSQL versions, and Release notes of minor engine versions of ApsaraDB RDS for SQL Server.
* `zone_id_slave_a` - (Optional, ForceNew, Computed, String, Available since v1.101.0) The region ID of the secondary instance if you create a secondary instance. If you set this parameter to the same value as the ZoneId parameter, the instance is deployed in a single zone. Otherwise, the instance is deployed in multiple zones.
* `zone_id_slave_b` - (Optional, ForceNew, Computed, String, Available since v1.232.0) RDS MySQL Cluster series instances support creating 1 to 2 secondary nodes at the same time when establishing a new instance. If you have this requirement, you can use this parameter to specify the availability zone for the second secondary node.
* `ssl_action` - (Optional, Computed, String, Available since v1.90.0) Actions performed on SSL functions. Valid values:
  `Open`: turn on SSL encryption;
  `Close`: turn off SSL encryption;
  `Update`: update SSL certificate.
  See more [engine and engineVersion limitation](https://www.alibabacloud.com/help/zh/doc-detail/26254.htm).

  -> **NOTE:** The attribute `ssl_action` will be ignored when setting `instance_charge_type = "Serverless"` for SQLServer, PostgreSQL or MariaDB.
* `ssl_connection_string` - (Optional, Computed, String, Available since v1.198.0) The internal or public endpoint for which the server certificate needs to be created or updated.
* `tde_status` - (Optional, Computed, String, Available since v1.90.0) The TDE(Transparent Data Encryption) status. MySQL and PostgreSQL TDE cannot be turned off after enablement. SQL Server TDE can be disabled per database by removing database names from `tde_db_name`, or by setting `tde_status = "Disabled"` and removing the database names in the same update. Explicitly setting `tde_status = "Enabled"` requires a nonempty `tde_db_name`; explicitly setting `tde_status = "Disabled"` while retaining database names is rejected before any write. See more [engine and engineVersion limitation](https://www.alibabacloud.com/help/zh/doc-detail/26256.htm). Valid values:
  - `Enabled`
  - `Disabled`

  -> **NOTE:** When creating an instance with a customer-managed disk-encryption key, set `encryption_key` to a Key ID and also set `role_arn`. To use a service-managed key at creation, set `role_arn` without `encryption_key`. After the instance is created, PostgreSQL disk encryption can use `ServiceKey`, a Key ID, or `disabled`.
* `encryption_key` - (Optional, Computed, String, Available since v1.109.0) The key id of the KMS. Used for encrypting a disk if not null. Only for PostgreSQL, MySQL and SQLServer.
  When the instance is PostgreSQL, this parameter can be used to enable, modify, and disable cloud disk encryption.Value range:
  - `ServiceKey`: Enable disk encryption using the service-managed key (Default Service CMK) automatically generated by Alibaba Cloud RDS.
  - <Key ID>: Use a custom key to enable cloud disk encryption or change the current key. For example: 494c98ce-f2b5-48ab-96ab-36c986b6****.
  - `disabled`: Turn off cloud disk encryption.

  -> **NOTE:** This parameter is available when the instance runs MySQL.
* `tde_encryption_key` - (Optional, Computed, String, Available since v1.240.0) The ID of the custom key. Only supported when the instance runs MySQL or PostgreSQL with `tde_status = "Enabled"`. SQL Server TDE is configured with `tde_certificate`, `tde_private_key` and `tde_password` (customer-managed certificate) or with none of them (Alibaba Cloud managed certificate).

  -> **NOTE:** MySQL and PostgreSQL TDE cannot be disabled after enablement. PostgreSQL TDE supports only custom keys in shared KMS and does not support KMS 3.0 dedicated-instance keys (`dkms_instance_id`). For PostgreSQL, replacing an existing nonempty key sends `IsRotate = true` and Update waits until the remote `UsedBy=TDE` key reaches the requested value. Removing a nonempty PostgreSQL key does not send a disable or rotation request: the remote instance continues using its existing key, and leaving the attribute omitted in subsequent configurations produces no diff. Changing this attribute for SQL Server likewise does not send a remote write request. For MySQL and PostgreSQL, Read backfills the key reported by `DescribeDBInstanceTDE`, so out-of-band changes and Import return the remote value. The attribute is Optional+Computed: removing it from the configuration retains the remote key without producing a diff. A MySQL key-only change does not trigger a rotation request.
* `ca_type` - (Optional, Computed, String, Available since v1.124.1) The type of the server certificate. This parameter is supported only when the instance runs PostgreSQL or MySQL with standard or enhanced SSDs. If you set the SSLEnabled parameter to 1, the default value of this parameter is aliyun.

  -> **NOTE:** From version 1.231.0, `ca_type` starts to support `MySQL` engine. Value range:

  - `aliyun`: a cloud certificate
  - `custom`: a custom certificate
* `collect_stat_mode` - (Optional, String, Available since v1.277.0) Specify the point in time at which the system collects the statistics of the instance. Valid values: `Before`, `After`.
  - `Before`: The system collects the statistics of the instance before the switchover to ensure service stability. If the instance contains a large amount of data, the upgrade may require a long period of time.
  - `After`: The system collects the statistics of the instance after the switchover to accelerate the upgrade. After the upgrade, if you access tables for which no statistics are generated, the query plans may be inaccurate, and your database service may be unavailable during peak hours.

  -> **NOTE:** This parameter is required when performing a major version upgrade (`engine_version` changes), because RDS for PostgreSQL only supports local upgrade. The value Before specifies that the system collects the statistics of the instance before the instance starts to process read and write requests, and the value After specifies that the system collects the statistics of the instance after the instance starts to process read and write requests.

* `collation` - (Optional, Computed, String, Available since v1.277.0) The character set collation of the instance. By default, the system does not modify the character set collation of the instance. Valid values:
  - `Chinese_PRC_CI_AS`
  - `Chinese_PRC_CS_AS`
  - `Chinese_PRC_BIN`
  - `Latin1_General_CI_AS`
  - `Latin1_General_CS_AS`
  - `SQL_Latin1_General_CP1_CI_AS`
  - `SQL_Latin1_General_CP1_CS_AS`
  - `Japanese_CI_AS`
  - `Japanese_CS_AS`
  - `Chinese_Taiwan_Stroke_CI_AS`
  - `Chinese_Taiwan_Stroke_CS_AS`

  -> **NOTE:** The default character set collation of the instance is Chinese_PRC_CI_AS. You must specify one of the Collation and Timezone parameters.

* `time_zone` - (Optional, Computed, String, Available since v1.277.0) The time zone of the instance. By default, the system does not modify the time zone.

  -> **NOTE:** The default time zone of the instance is China Standard Time. You must specify one of the Collation and Timezone parameters.

* `force_encryption` - (Optional, Computed, Int, Available since v1.277.0) Specifies whether to enable the forceful SSL encryption feature. This parameter is supported for ApsaraDB RDS for MySQL, PostgreSQL and SQL Server instances. Valid values:
  - `1`: enables the feature.
  - `0`: disables the feature.
* `ssl_certificate` - (Optional, Sensitive, String, Available in 1.277.0) The custom certificate.
  - Public endpoint: oss-<The ID of the region>.aliyuncs.com:<The name of the bucket>:<The name of the certificate file (The file name contains the extension.)>.
  - Internal endpoint: oss-<The ID of the region>-internal.aliyuncs.com:<The name of the bucket>:<The name of the certificate file (The file name contains the extension.)>.
* `ssl_password` - (Optional, Sensitive, String, Available in 1.277.0) The password of the certificate.
* `tde_private_key` - (Optional, Sensitive, String, Available in 1.277.0) The public or internal OSS location of the private key file, in the form `oss-<region>.aliyuncs.com:<bucket>:<key>` or `oss-<region>-internal.aliyuncs.com:<bucket>:<key>`.<a class="workbench-show-detail toggle-down">.
* `tde_certificate` - (Optional, Sensitive, String, Available in 1.277.0) The public or internal OSS location of the certificate file, in the form `oss-<region>.aliyuncs.com:<bucket>:<key>` or `oss-<region>-internal.aliyuncs.com:<bucket>:<key>`.<a class="workbench-show-detail toggle-down">.
* `tde_password` - (Optional, Sensitive, String, Available in 1.277.0) The password that matches the private key.

  -> **NOTE:** Configure `tde_certificate`, `tde_private_key` and `tde_password` together for a complete customer-managed certificate. Nonempty fields are also passed through independently to preserve previously accepted configurations. If all three are omitted when you enable TDE, the Alibaba Cloud managed certificate is used.
* `tde_db_name` - (Optional, String, Available in 1.277.0) The name of the database for which you want to enable TDE. You can specify up to 50 database names in a single request. If you specify multiple database names, separate the database names with commas (,). For compatibility, separator-only values are treated as an empty database set; use an empty value or remove this argument as the preferred explicit form.

  -> **NOTE:** This parameter is available and must be specified only when the instance runs SQL Server 2019 SE, 2022 SE, 2025 SE or an Enterprise Edition of SQL Server. The specified databases must already exist on the instance.

* `server_cert` - (Optional, Computed, Sensitive, String, Available since v1.124.1) The content of the server certificate. This parameter is supported only when the instance runs PostgreSQL or MySQL with standard or enhanced SSDs. If you set the CAType parameter to custom, you must also specify this parameter.

  -> **NOTE:** From version 1.231.0, `server_cert` start  support `MySQL` engine.
* `server_key` - (Optional, Computed, Sensitive, String, Available since v1.124.1) The private key of the server certificate. This parameter is supported only when the instance runs PostgreSQL or MySQL with standard or enhanced SSDs. If you set the CAType parameter to custom, you must also specify this parameter.

  -> **NOTE:** From version 1.231.0, `server_key` start support `MySQL` engine.
* `client_ca_enabled` - (Optional, Int, Available since v1.124.1) Specifies whether to enable the public key of the CA that issues client certificates. This parameter is supported only when the instance runs PostgreSQL with standard or enhanced SSDs. Valid values:
  - `1`: enables the public key
  - `0`: disables the public key
* `client_ca_cert` - (Optional, Sensitive, String, Available since v1.124.1) The public key of the CA that issues client certificates. This parameter is supported only when the instance runs PostgreSQL with standard or enhanced SSDs. If you set the ClientCAEbabled parameter to 1, you must also specify this parameter.
* `client_crl_enabled` - (Optional, Int, Available since v1.124.1) Specifies whether to enable a certificate revocation list (CRL) that contains revoked client certificates. This parameter is supported only when the instance runs PostgreSQL with standard or enhanced SSDs. In addition, this parameter is available only when the public key of the CA that issues client certificates is enabled. Valid values:
  - `1`: enables the CRL
  - `0`: disables the CRL
* `client_cert_revocation_list` - (Optional, String, Available since v1.124.1) The CRL that contains revoked client certificates. This parameter is supported only when the instance runs PostgreSQL with standard or enhanced SSDs. If you set the ClientCrlEnabled parameter to 1, you must also specify this parameter.
* `acl` - (Optional, Computed, String, Available since v1.124.1) The method that is used to verify the identities of clients. This parameter is supported only when the instance runs PostgreSQL with standard or enhanced SSDs. In addition, this parameter is available only when the public key of the CA that issues client certificates is enabled. Valid values:
  - cert
  - perfer
  - verify-ca
  - verify-full (supported only when the instance runs PostgreSQL 12 or later)
* `replication_acl` - (Optional, Computed, String, Available since v1.124.1) The method that is used to verify the replication permission. This parameter is supported only when the instance runs PostgreSQL with standard or enhanced SSDs. In addition, this parameter is available only when the public key of the CA that issues client certificates is enabled. Valid values:
  - cert
  - perfer
  - verify-ca
  - verify-full (supported only when the instance runs PostgreSQL 12 or later)
* `ha_config` - (Optional, Computed, String, Available since v1.128.0) The primary/secondary switchover mode of the instance. Defaults to `Auto`. Valid values:
  - `Auto`: The system automatically switches over services from the primary to secondary instances in the event of a fault.
  - `Manual`: You must manually switch over services from the primary to secondary instances in the event of a fault.
* `pg_bouncer_enabled`- (Optional, Bool, Available since v1.240.0) Modify the PgBouncer feature of the RDS PostgreSQL instance. Valid values:
  - `true`: enable.
  - `false`: disable.
* `recovery_model` - (Optional, Computed, String, Available since v1.240.0) Enable the Simple Recovery Model for an RDS SQL Server Instance.The Simple Recovery Model feature is only supported by the Basic Series of RDS SQL Server instances. Once this feature is enabled, it cannot be disabled.Valid values:
  - `simple`: Enable Simple Recovery.

  -> **NOTE:** If you set this parameter to Manual, you must specify the ManualHATime parameter.
* `manual_ha_time` - (Optional, String, Available since v1.128.0) The time after when you want to enable automatic primary/secondary switchover. At most, you can set this parameter to 23:59:59 seven days later. Specify the time in the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time must be in UTC.

  -> **NOTE:** This parameter only takes effect when the HAConfig parameter is set to Manual.
* `released_keep_policy` - (Optional, String, Available since v1.136.0) The policy based on which ApsaraDB RDS retains archived backup files after the instance is released. Valid values:
  - `None`: No archived backup files are retained.
  - `Lastest`: Only the last archived backup file is retained.
  - `All`: All the archived backup files are retained.

  -> **NOTE:** This parameter is supported only when the instance runs the MySQL database engine.
* `storage_auto_scale` - (Optional, String, Available since v1.129.0)Automatic storage space expansion switch. Valid values:
  - `Enable`
  - `Disable`

  -> **NOTE:** This parameter only takes effect when the StorageAutoScale parameter is set to Enable.
* `storage_threshold` - (Optional, Int, Available since v1.129.0)The threshold in percentage based on which an automatic storage expansion is triggered. If the available storage reaches the threshold, ApsaraDB RDS increases the storage capacity of the instance.
  Valid values: `10`, `20`, `30`, `40`, `50`.

  -> **NOTE:** This parameter only takes effect when the StorageAutoScale parameter is set to Enable. The value must be greater than or equal to the total size of the current storage space of the instance.
* `storage_upper_bound` - (Optional, Int, Available since v1.129.0) The upper limit of the total storage space for automatic expansion of the storage space, that is, automatic expansion will not cause the total storage space of the instance to exceed this value. Unit: GB. The value must be ≥0.

  -> **NOTE:** Because of data backup and migration, change DB instance type and storage would cost 15~20 minutes. Please make full preparation before changing them.
* `deletion_protection` - (Optional, Bool, Available since v1.165.0) The switch of delete protection. Defaults to `false`. Valid values:
  - `true`: delete protect.
  - `false`: no delete protect.

  -> **NOTE:** `deletion_protection` is valid only when attribute `instance_charge_type` is set to `Postpaid` or `Serverless`, supported engine type: `MySQL`, `PostgreSQL`, `MariaDB`, `MSSQL`.
* `tcp_connection_type` - (Optional, Computed, String, Available since v1.171.0) The availability check method of the instance. Valid values:
  - `SHORT`: Alibaba Cloud uses short-lived connections to check the availability of the instance.
  - `LONG`: Alibaba Cloud uses persistent connections to check the availability of the instance.

* `category` - (Optional, Computed, String, Available since v1.187.0) The RDS edition of the instance. If you want to create a serverless instance, you must use this value. Valid values:
  - `Basic`: Basic Edition.
  - `HighAvailability`: High-availability Edition.
  - `AlwaysOn`: Cluster Edition.
  - `Finance`: Enterprise Edition.
  - `cluster`: MySQL Cluster Edition. (Available since v1.202.0)
  - `serverless_basic`: RDS Serverless Basic Edition. This edition is available only for instances that run MySQL and PostgreSQL. (Available since v1.200.0)
  - `serverless_standard`: RDS Serverless Basic Edition. This edition is available only for instances that run MySQL and PostgreSQL. (Available since v1.204.0)
  - `serverless_ha`: RDS Serverless High-availability Edition for SQL Server. This value is retained for existing instances and is no longer available for new purchases. (Available since v1.204.0)

  -> **NOTE:** `zone_id_slave_a` and `zone_id_slave_b` can specify slave zone ids when creating the high-availability or enterprise edition instances. Meanwhile, `vswitch_id` needs to pass in the corresponding vswitch id to the slave zone by order (If the `vswitch_id` is not specified, the classic network version will be created). For example, `zone_id` = "zone-a" and `zone_id_slave_a` = "zone-c", `zone_id_slave_b` = "zone-b", then the `vswitch_id` must be "vsw-zone-a,vsw-zone-c,vsw-zone-b". Of course, you can also choose automatic allocation , for example, `zone_id` = "zone-a" and `zone_id_slave_a` = "Auto",`zone_id_slave_b` = "Auto", then the `vswitch_id` must be "vsw-zone-a,Auto,Auto". The list contains up to 2 slave zone ids , separated by commas.
* `pg_hba_conf` - (Optional, Computed, List, Available since v1.155.0) The configuration of [AD domain](https://www.alibabacloud.com/help/en/doc-detail/349288.htm) . See [`pg_hba_conf`](#pg_hba_conf) below.
* `babelfish_port` - (Optional, Computed, String, Available since v1.176.0) The TDS port of the instance for which Babelfish is enabled.

  -> **NOTE:** This parameter applies only to ApsaraDB RDS for PostgreSQL instances. For more information about Babelfish for ApsaraDB RDS for PostgreSQL, see [Introduction to Babelfish](https://www.alibabacloud.com/help/en/apsaradb-for-rds/latest/babelfish-for-pg).
* `babelfish_config` - (ForceNew, Optional, Computed, List, Available since v1.176.0) The configuration of an ApsaraDB RDS for PostgreSQL instance for which Babelfish is enabled. See [`babelfish_config`](#babelfish_config) below.

  -> **NOTE:** This parameter takes effect only when you create an ApsaraDB RDS for PostgreSQL instance. For more information, see [Introduction to Babelfish](https://www.alibabacloud.com/help/en/apsaradb-for-rds/latest/babelfish-for-pg).
* `vpc_id` - (Optional, ForceNew, Computed, String, Available since v1.185.0) The VPC ID of the instance.

  -> **NOTE:** This parameter applies only to ApsaraDB RDS for MySQL instances. For more information about Upgrade the major engine version of an ApsaraDB RDS for MySQL instance, see [Upgrade the major engine version of an RDS instance in the ApsaraDB RDS console](https://www.alibabacloud.com/help/en/apsaradb-for-rds/latest/upgrade-the-major-engine-version-of-an-apsaradb-rds-for-mysql-instance-1).
* `effective_time` - (Optional, String, Available since v1.191.0) The method to update the engine version and change. Defaults to `Immediate`. Valid values:
  - `Immediate`: The change immediately takes effect.
  - `MaintainTime`: The change takes effect during the specified maintenance window. For more information, see ModifyDBInstanceMaintainTime.

* `serverless_config` - (Optional, List, Available since v1.200.0) The settings of the serverless instance. This parameter is required when you create a serverless instance. This parameter takes effect only when you create an ApsaraDB RDS for Serverless instance. See [`serverless_config`](#serverless_config) below.
* `role_arn` - (Optional, Computed, String, Available since v1.208.0) The Alibaba Cloud Resource Name (ARN) of the RAM role.

  -> **NOTE:** This parameter is not required when creating an instance running MySQL, PostgreSQL, or SQL Server without cloud disk encryption. It is required when creating an instance with cloud disk encryption enabled, whether using a specified key ID or the service-managed key.
  You can configure RAM authorization to require a RAM user to enable cloud disk encryption when the RAM user is used to create an instance. If cloud disk encryption is disabled during the instance creation, the creation operation fails. To complete the configuration, you can attach the following policy to the RAM user: {"Version":"1","Statement":[{"Effect":"Deny","Action":"rds:CreateDBInstance","Resource":"*","Condition":{"StringEquals":{"rds:DiskEncryptionRequired":"false"}}}]}
* `direction` - (Optional, String, Available since v1.209.1) The instance configuration type. Valid values: `Up`, `Down`, `TempUpgrade`, `Serverless`
* `bursting_enabled` - (Optional, Bool, Available since v1.242.0) Specifies whether to enable the I/O burst feature of general
  ESSDs. Valid values:
  - true
  - false

* `node_id` - (Optional, Computed, String, Available since v1.213.1) The globally unique identifier (GUID) of the secondary instance. You can call the DescribeDBInstanceHAConfig operation to query the GUID of the secondary instance.
* `force` - (Optional, String, Available since v1.213.1) Specifies whether to enable forcible switching. Valid values:
  - `Yes`
  - `No`

* `db_param_group_id` - (Optional, String, Available since v1.222.0) Parameter template ID. Only MySQL and PostgreSQL support this parameter. If this parameter is not specified, the default parameter template is used. You can also customize a parameter template and use it here.

---

### `db_instance_ip_arrays`

The db_instance_ip_arrays mapping supports the following:

* `name` - (Optional, String, Available since v2.4.0) The name of the IP address whitelist group. When a `db_instance_ip_arrays` block is declared, `name` must be explicitly set to a non-empty string; omitting it or setting it to `""` fails during plan before any whitelist change. It must be 1 to 64 characters long, must be unique within this block set, and must differ from `db_instance_ip_array_name`. Group names are compared case-insensitively, so `Office` and `office` are the same group name and are rejected as a duplicate. The service also validates the group-name characters: on RDS MySQL, writing a group whose name contains uppercase letters is rejected by ModifySecurityIps with the `InvalidGroupName.Malformed` error, so use lowercase letters, digits and underscores. Renaming the group deletes the old group and creates the new one, except that a rename which differs only in letter case is rejected during the plan; remove the group and apply first, then re-add it with the new name.
* `security_ips` - (Optional, Set, Available since v2.4.0) A set of IP addresses or CIDR blocks in the group. At least one entry is required; a group without any entry is rejected during plan. Each element must contain exactly one IP address or CIDR block as a non-empty string without leading or trailing whitespace. Use separate set elements for multiple entries; a comma-separated list within one element is rejected. This restriction applies only to `db_instance_ip_arrays[*].security_ips`; the legacy top-level `security_ips` attribute continues to accept comma-separated entries.

---

### `parameters`

The parameters mapping supports the following:

* `name` - (Required, String) The parameter name.
* `value` - (Required, String) The parameter value.

---

### `pg_hba_conf`

The pg_hba_conf mapping supports the following:

* `type` - (Required, String) The type of connection to the instance. Valid values:
  - `host`: specifies to verify TCP/IP connections, including SSL connections and non-SSL connections.
  - `hostssl`: specifies to verify only TCP/IP connections that are established over SSL connections.
  - `hostnossl`: specifies to verify only TCP/IP connections that are established over non-SSL connections.

  -> **NOTE:** You can set this parameter to hostssl only when SSL encryption is enabled for the instance. For more information, see [Configure SSL encryption for an ApsaraDB RDS for PostgreSQL instance](https://www.alibabacloud.com/help/en/doc-detail/229518.htm).
* `mask` - (Optional, String) The mask of the instance. If the value of the `Address` parameter is an IP address, you can use this parameter to specify the mask of the IP address. Defaults to `""`.
* `database` - (Required, String) The name of the database that the specified users are allowed to access. If you set this parameter to all, the specified users are allowed to access all databases in the instance. If you specify multiple databases, separate the database names with commas (,).
* `priority_id` - (Required, Int) The priority of an AD domain. If you set this parameter to 0, the AD domain has the highest priority. Valid values: `0` to `10000`. This parameter is used to identify each AD domain. When you add an AD domain, the value of the PriorityId parameter of the new AD domain cannot be the same as the value of the PriorityId parameter for any existing AD domain. When you modify or delete an AD domain, you must also modify or delete the value of the PriorityId parameter for this AD domain.
* `address` - (Required, String) The IP addresses from which the specified users can access the specified databases. If you set this parameter to 0.0.0.0/0, the specified users are allowed to access the specified databases from all IP addresses.
* `user` - (Required, String) The user that is allowed to access the instance. If you specify multiple users, separate the usernames with commas (,).
* `method` - (Required, String) The authentication method of Lightweight Directory Access Protocol (LDAP). Valid values: `trust`, `reject`, `scram-sha-256`, `md5`, `password`, `gss`, `sspi`, `ldap`, `radius`, `cert`, `pam`.
* `option` - (Optional, String) Optional. The value of this parameter is based on the value of the HbaItem.N.Method parameter. In this topic, LDAP is used as an example. You must configure this parameter. For more information, see [Authentication Methods](https://www.postgresql.org/docs/11/auth-methods.html). Defaults to `""`.

---

### `babelfish_config`

The babelfish_config mapping supports the following:

* `babelfish_enabled` - (Required, ForceNew, String) specifies whether to enable the Babelfish for the instance. If you set this parameter to **true**, you enable Babelfish for the instance. If you leave this parameter empty, you disable Babelfish for the instance.
* `migration_mode` - (Required, ForceNew, String) The migration mode of the instance. Valid values: `multi-db`, `single-db`.
* `master_username` - (Required, ForceNew, String) The name of the administrator account. The name can contain lowercase letters, digits, and underscores (_). It must start with a letter and end with a letter or digit. It can be up to 63 characters in length and cannot start with pg.
* `master_user_password` - (Required, ForceNew, Sensitive, String) The password of the administrator account. The password must contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters. It must be 8 to 32 characters in length. The password can contain any of the following characters:! @ # $ % ^ & * () _ + - =

---

### `serverless_config`

The serverless_config mapping supports the following:

* `max_capacity` - (Required, Float, Available since v1.200.0) The maximum number of RDS Capacity Units (RCUs). The value of this parameter must be greater than or equal to `min_capacity` and only supports passing integers. Valid values:
  - `MySQL`: 1~8
  - `SQLServer`: 2~8
  - `PostgreSQL`: 1~12
* `min_capacity` - (Required, Float, Available since v1.200.0) The minimum number of RCUs. The value of this parameter must be less than or equal to `max_capacity`. Valid values:
  - `MySQL`: 0.5~8
  - `SQLServer`: 2~8 \(Supports integers only\).
  - `PostgreSQL`: 0.5~12

* `auto_pause` - (Optional, Bool, Available since v1.200.0) Specifies whether to enable the smart startup and stop feature for the serverless instance. Valid values:
  - `true`: enables the feature.
  - `false`: disables the feature. This is the default value.
  > - Only MySQL Serverless instances need to set this parameter. If there is no connection within 10 minutes, it will enter a paused state and automatically wake up when the connection enters.
  > - Terraform does not support automatic start and stop when creating serverless instances, because the instances will automatically become STOPPED after 10 minutes. As a result, the state of the instances will be checked when the apply and other operations are executed. So pass FALSE for the current argument.

* `switch_force` - (Optional, Bool, Available since v1.200.0) Specifies whether to enable the forced scaling feature for the serverless instance. Valid values:
  - `true`: enables the feature.
  - `false`: disables the feature. This is the default value.
  > - Only MySQL Serverless instances need to set this parameter. After enabling this parameter, there will be a flash break within 1 minute when the instance is forced to expand or shrink. Please use it with caution according to the actual situation.
  > - The elastic scaling of an instance RCU usually takes effect immediately, but in some special circumstances (such as during large transaction execution), it is not possible to complete scaling immediately. In this case, this parameter can be enabled to force scaling.

## Attributes Reference

The following attributes are exported:

* `id` - The RDS instance ID.
* `connection_string` - (String) RDS database connection string.
* `ssl_status` - (String) Status of the SSL feature. `Yes`: SSL is turned on; `No`: SSL is turned off.
* `db_instance_type` - (String, Available since v1.197.0) The type of db instance.
* `status` - (String, Available since v1.204.1) The status of db instance.
* `create_time` - (String, Available since v1.204.1) The creation time of db instance.
* `current_minor_version` - (Computed, String, Available since v2.9.0) The current minor engine version observed from the instance. It exposes drift from an explicitly configured `target_minor_version`; a higher observed version is not downgraded.
* `target_minor_version_configured` - (Computed, Bool, Available since v2.9.0) Whether `target_minor_version` is explicitly configured. This internal configuration-intent marker distinguishes a configured target from the running kernel version observed after import or when the argument is omitted.
* `templates` - (Computed, List, Available since v1.254.0) Whitelist Template Details.
* `db_instance_ip_arrays_managed` - (Map, Computed, Available since v2.4.0) The provider-maintained ownership record for directly managed whitelist groups and their last confirmed addresses. It is used to decide whether a declared group may be updated or removed. Its keys and values are internal state data and must not be configured or relied upon as a stable user-facing representation.

## Timeouts

-> **NOTE:** Available since v1.52.1.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 90 mins) Used when creating the db instance (until it reaches the initial `Running` status).
* `update` - (Defaults to 30 mins) Used when updating the db instance (until it reaches the initial `Running` status).
* `delete` - (Defaults to 30 mins) Used when terminating the db instance.

  -> **NOTE:** If the current instance is an instance of SqlServer _std_ha Standard Edition, you are advised to set the Timeouts time to 100 minutes when releasing the instance.

## Import

RDS instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_db_instance.example rm-abc12345678
```
