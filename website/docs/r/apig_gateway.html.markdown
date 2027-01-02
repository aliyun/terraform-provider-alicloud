---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_gateway"
description: |-
  Provides a Alicloud APIG Gateway resource.
---

# alicloud_apig_gateway

Provides a APIG Gateway resource.

Gateway instance  .

For information about APIG Gateway and how to use it, see [What is Gateway](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateGateway).

-> **NOTE:** Available since v1.240.0.

-> **NOTE:** For `Subscription` gateways, refreshing or importing this resource queries the BSS OpenAPI `QueryAvailableInstances` operation to read the renewal settings, so the identity used by Terraform also needs the read-only RAM permission `bss:DescribeInstances` in addition to the APIG permissions. Changing `renew_period`, `renewal_period_unit` or `renewal_status` calls the BSS OpenAPI `SetRenewal` operation, which also needs the RAM permission `bss:ModifyPrepaidInstanceAutoRenew`.

-> **NOTE:** The `QueryAvailableInstances` call is part of reading a `Subscription` gateway, not an optional enhancement. When the billing view itself cannot be queried — for example because `bss:DescribeInstances` is missing, the caller is refused (`Forbidden.*`, `NoPermission`, `NotAuthorized`, `InvalidOwner` or a transport 401/403), the billing view is not applicable to this caller (`NotApplicable`, an endpoint/account-level unavailability such as an international account answering the domestic endpoint, also after the endpoint failover), or the BSS OpenAPI stays unreachable until the read budget gives up — the Read fails with that error: refresh, Import and the read performed at the end of apply report the failure, so a billing-view problem is never hidden behind renewal values that Terraform could not actually refresh. The renewal values already in state are kept untouched on that failure, so retrying after the permission or endpoint problem is fixed does not lose the known configuration. Applying a change to `renewal_status`, `renew_period` or `renewal_period_unit` also fails when its post-write confirmation cannot query the billing view. Two outcomes keep their strict meaning: a query that fully walks the billing records without the gateway being visible is reported as an absence of the renewal attributes (the values already known to Terraform are kept and the read continues), and a query that is cut short by an exhausted read budget returns an error instead, so a partial view of the billing records is never reported as "no record exists". During an update, the write phases leave an explicit reserve of the update timeout for the final read, so a slow convergence cannot starve the read that persists the applied result. Within that final read, the renewal lookup itself is bounded to a share of the read budget — capped like the one-minute standalone refresh — and the rest of the read keeps a reserve, so a billing record that stays invisible cannot starve the remaining queries of the read either.

-> **NOTE:** `renew_period`, `renewal_period_unit` and `renewal_status` are `Optional` and `Computed`. Omitting them, or removing them from your configuration, neither stops auto renewal nor sends a reset or disable request: the values last read from the BSS OpenAPI stay in the Terraform state and are used for later refreshes and updates. To stop auto renewal, set `renewal_status` explicitly, for example `renewal_status = "NotRenewal"`.

-> **NOTE:** Reading or importing a gateway requires the `apig:ListGatewayFeatures` permission. Changing `log_config` additionally requires the `apig:UpdateGatewayFeature` permission. Changing `network_access_config` calls `UpdateNetworkAccess`, which additionally requires the `apig:UpdateNetworkAccess` permission.

-> **NOTE:** `network_access_config` changes are applied in place through `UpdateNetworkAccess` on gateways that report the network access state, such as a `gateway_edition = "MultiTenantServerless"` gateway with `networkAccessMutationEnabled = true`. The request only accepts the change: the gateway reports the progress asynchronously through `networkAccessOperation`, so a multi-tenant gateway waits until that operation reports `Succeeded` with the requested entry type (and the requested security group when one was sent), while a gateway that does not report the operation summary waits until the entry configuration reports the requested target. When the operation fails on the gateway, the provider returns the error code and message reported by the service instead of reporting success; a failed operation that is retryable is resubmitted with its original `expectedOperationId`, while a non-retryable failed operation returns the original error without another request. A matching processing operation is waited on instead of submitting a new request. `networkAccessMutationEnabled = true` is only required for a new network access change: an already accepted operation can still be waited on or retried with its original identity when the gateway reports `false`. When the gateway reports neither the operation summary nor the entry configuration after the change was submitted, the provider also reports an error instead of reporting success. Switching `type` from `Internet` to `Intranet` or `InternetAndIntranet` adds a private entry and sends `endpoint_security_group_id`; other directions do not change the security group. `endpoint_security_group_id` can only be set when adding a private entry: to replace the security group of an existing private entry, first set `type = "Internet"` and then add the private entry again with the new security group. Setting `endpoint_security_group_id` to an explicit empty string for `Intranet` or `InternetAndIntranet`, or to a non-empty value for `Internet`, is rejected before any change is sent; setting it while `type` cannot be resolved is also rejected. Removing the `network_access_config` block or omitting it does not send an entry change; the values read from the gateway stay in the state. When an update of the network access configuration fails or is rejected, the provider keeps the previous network access configuration in the state so the requested change is planned again instead of being lost on gateways that do not report the configuration.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_apig_gateway&exampleId=6a041ca8-aa0e-8c55-950d-af10c2df89b01a30ef4f&activeTab=example&spm=docs.r.apig_gateway.0.6a041ca8aa&intl_lang=EN_US" target="_blank">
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
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "default" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = var.name
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Intranet"
  }

  log_config {
    sls {
      enable       = "true"
      project_name = alicloud_log_project.default.project_name
    }
  }

  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.1
  spec              = "apigw.small.x1"
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  payment_type = "PayAsYouGo"
  gateway_name = var.name
}
```

### Deleting `alicloud_apig_gateway` or removing it from your configuration

The `alicloud_apig_gateway` resource allows you to manage  `payment_type = "Subscription"`  instance, but Terraform cannot destroy it.
Deleting the subscription resource or removing it from your configuration will remove it from your state file and management, but will not destroy the Instance.
You can resume managing the subscription instance via the AlibabaCloud Console.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_apig_gateway&spm=docs.r.apig_gateway.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `gateway_edition` - (Optional, ForceNew, Computed, String, Available since v1.284.0) Gateway instance edition. Valid values:
  - `Professional`: Standard instance.
  - `Serverless`: Serverless instance.
  - `MultiTenantServerless`: Multi-tenant Serverless instance.
* `gateway_name` - (Optional, String) Query by exact match of the gateway name.
* `gateway_type` - (Optional, ForceNew, Computed, String, Available since v1.260.1) The gateway type. Valid values:
  - `API`: API Gateway
  - `AI`: AI Gateway
* `log_config` - (Optional, List) The log configuration for the gateway instance. See [`log_config`](#log_config) below. Removing this block disables SLS logging and clears the SLS project configured on the gateway.
* `network_access_config` - (Optional, Computed, List) The network access configuration of the gateway instance, including the access type and the endpoint security group used by the private endpoint. Gateway editions that do not report the network access configuration do not backfill this block on import, and their entry can only be set when the gateway is created: omit this block when managing such a gateway after import, because a configured change is rejected with an error. See [`network_access_config`](#network_access_config) below.

* `payment_type` - (Required, ForceNew, String) Payment type. Valid values:
  - `PayAsYouGo`: Pay-as-you-go.
  - `Subscription`: Subscription.
* `renew_period` - (Optional, Int, Computed, Available since v2.9.0) The auto renewal period of the instance. The unit is specified by `renewal_period_unit`. Valid values: `1`, `2`, `3`, `6`, `12`. It can only be set when `payment_type` is `Subscription`; configuring it for another payment type fails the plan. It is required when `renewal_status` is `AutoRenewal`, and it must be configured together with `renewal_status`. A value is only accepted in the configuration while `renewal_status` is `AutoRenewal`; configuring it while `renewal_status` is `ManualRenewal` or `NotRenewal` fails the plan, whether the value is first set, changed, or carried unchanged across a status switch — when switching `renewal_status` away from `AutoRenewal`, remove the period attributes from the configuration in the same change. This holds because the renewal period is only applied for `AutoRenewal`. When omitted, the value last read from the BSS OpenAPI is kept and no renewal change is requested. While `renewal_status` is `ManualRenewal` or `NotRenewal`, the BSS OpenAPI reports a renewal period only while it still has one; once it reports none, `renew_period` becomes `0` in the Terraform state, so remove the period from the configuration while auto renewal is off — re-enabling `AutoRenewal` requires configuring the period again.
* `renewal_period_unit` - (Optional, String, Computed, Available since v2.9.0) The unit of the auto renewal period. Valid values: `M` (month), `Y` (year). It can only be set when `payment_type` is `Subscription`; configuring it for another payment type fails the plan. It is required when `renewal_status` is `AutoRenewal`, and it must be configured together with `renewal_status`. A value is only accepted in the configuration while `renewal_status` is `AutoRenewal`; configuring it while `renewal_status` is `ManualRenewal` or `NotRenewal` fails the plan, whether the value is first set, changed, or carried unchanged across a status switch — when switching `renewal_status` away from `AutoRenewal`, remove the period attributes from the configuration in the same change. This holds because the renewal period is only applied for `AutoRenewal`. When omitted, the value last read from the BSS OpenAPI is kept and no renewal change is requested. While `renewal_status` is `ManualRenewal` or `NotRenewal` and the BSS OpenAPI no longer reports a renewal period, `renewal_period_unit` becomes empty in the Terraform state together with `renew_period`.
* `renewal_status` - (Optional, String, Computed, Available since v2.9.0) The auto renewal status of the instance. Valid values: `AutoRenewal` (auto renewal), `ManualRenewal` (manual renewal), `NotRenewal` (no renewal). It can only be set when `payment_type` is `Subscription`; configuring it for another payment type fails the plan. When omitted, the value last read from the BSS OpenAPI is kept and no renewal change is requested.
* `resource_group_id` - (Optional, Computed, String) The ID of the destination resource group.
* `spec` - (Optional, ForceNew, String) Gateway specification. Supported values:
  - `apigw.small.x1`: Small specification.
  - `apigw.small.x2`: Small specification 2.
  - `apigw.small.x4`: Small specification 4.
  - `apigw.medium.x1`: Medium specification.
  - `apigw.medium.x2`: Medium specification 2.
  - `apigw.medium.x3`: Medium specification 3.
  - `apigw.large.x1`: Large specification.
  - `apigw.large.x2`: Large specification 2.
  - `apigw.large.x3`: Large specification 3.
  - `apigw.large.x4`: Large specification 4.
  - `apigw.dev.x1`: Developer specification.
  - `apigw.serverless.v2`: API multi-tenant Serverless V2 specification.
  - `aigw.serverless.v2`: General V2 transition specification for AI Serverless.
  - `aigw.serverless.v2.standard`: AI multi-tenant V2 standard specification.
  - `aigw.serverless.v2.enterprise`: AI multi-tenant V2 enterprise specification.

  -> **NOTE:** `spec` is required when `gateway_edition` is `Serverless` or `MultiTenantServerless`. `apigw.serverless.v2` is allowed only with the API `gateway_type`; `aigw.serverless.v2` is a transitional V2 input that must be normalized by `gatewayMode` or the request is rejected.
* `tags` - (Optional, Map) The tag of the resource
* `vswitch` - (Optional, ForceNew, Computed, List) The vSwitch associated with the gateway. When omitted, the value read from the API is kept in the state; explicitly changing `vswitch` or `vswitch_id` still forces a new resource. See [`vswitch`](#vswitch) below.
* `vpc` - (Optional, ForceNew, Set) The Virtual Private Cloud (VPC) associated with the gateway. See [`vpc`](#vpc) below.
* `zone_config` - (Required, Set) The availability zone selection option for the gateway. See [`zone_config`](#zone_config) below. **Note: The parameter is immutable after resource creation. This parameter is not returned by the API and must be manually configured after import.**

* `zones` - (Optional, ForceNew, Computed, List) The list of zones associated with the gateway. See [`zones`](#zones) below.

---

### `log_config`

The log_config supports the following:

* `sls` - (Optional, Set) The Simple Log Service configuration for the gateway. See [`sls`](#log_config-sls) below.

---

### `log_config-sls`

The log_config-sls supports the following:

* `enable` - (Optional, Computed, Bool) Whether to enable Simple Log Service for the gateway. If omitted, the current setting on the gateway is preserved instead of being planned back to `false`.
* `project_name` - (Optional, String, Available since v2.5.0) The name of an existing SLS project. When `enable` is `true`, the gateway delivers access logs to this project. When `enable` is `false`, the project name is retained but delivery stays disabled. If omitted, the configured project is preserved. Set `project_name` to `""` to use the default managed project when enabled or clear the project when disabled.

  -> **NOTE:** `log_config.sls` manages the gateway's `log-config` feature, which delivers access logs to the `apig-access-log` Logstore in the target project. It does not manage `log-request-response`. Switching projects while delivery is enabled briefly disables delivery before re-enabling it in the new project. When upgrading from a provider version that manages `log-request-response` instead of `log-config`, the first plan may disable existing access log delivery if `log_config` is absent from the Terraform configuration. Review the plan and explicitly declare `log_config` to preserve delivery.

---

### `network_access_config`

The network_access_config supports the following:

* `type` - (Optional, Computed, String) The network access type of the gateway instance. Valid values: `Internet` (public entry), `Intranet` (private entry), and `InternetAndIntranet` (both public and private entries). On a gateway that reports the network access state, such as a `gateway_edition = "MultiTenantServerless"` gateway, the type can be changed in place; the change switches the gateway entry through `UpdateNetworkAccess`. When omitted, the state keeps the access type reported for the gateway: the persisted or effective access type, or `Internet` when a multi-tenant gateway has no private entry; other gateway editions keep the configured block when the API omits the field.
* `endpoint_security_group_id` - (Optional, Computed, String, Available since v2.9.0) The ID of the endpoint security group used by the private endpoint. It must be an unmanaged security group created in the VPC of the gateway. Required for a multi-tenant API gateway or a multi-tenant AI gateway Enterprise Edition that selects `Intranet` or `InternetAndIntranet`; do not set it for `Internet` access. It is required when adding a private entry and can only be set in that direction; other directions do not change the security group. When omitted, the security group read for a private entry stays in the state.

---

### `vswitch`

The vswitch supports the following:

* `vswitch_id` - (Optional, ForceNew, String) The ID of the virtual switch.

---

### `vpc`

The vpc supports the following:

* `vpc_id` - (Required, ForceNew, String) The ID of the VPC network associated with the gateway.

---

### `zone_config`

The zone_config supports the following:

* `select_option` - (Required, String) Zone selection option. Valid values: `Auto`, `Manual`.

---

### `zones`

The zones supports the following:

* `vswitch_id` - (Optional, ForceNew, String) The ID of the virtual switch in the availability zone.
* `zone_id` - (Optional, ForceNew, String) The ID of the availability zone for the gateway.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_from` - (String) The source from which the gateway was created.
* `create_time` - (Int) The creation timestamp. Unit: milliseconds.
* `environments` - The list of environments associated with the gateway.
* `expire_time` - (Int) Timestamp indicating when the subscription expires. Unit: milliseconds.
* `load_balancers` - The list of Gateway ingress addresses.
* `security_group` - The security group of the gateway.
* `status` - (String) The status of the gateway.
* `target_version` - (String) The target version of the gateway instance.
* `update_time` - (Int) The timestamp when the gateway was last updated. Unit: milliseconds.
* `vswitch` - The vSwitch associated with the gateway.
* `version` - (String) The current running version of the gateway instance.
* `vpc` - The Virtual Private Cloud (VPC) associated with the gateway.
* `zones` - The list of zones associated with the gateway.

---

### `environments`

The environments supports the following attributes:

* `alias` - (String) The alias of the environment.
* `environment_id` - (String) The ID of the environment.
* `name` - (String) The name of the environment.

---

### `load_balancers`

The load_balancers supports the following attributes:

* `address` - (String) The address of the load balancer for the gateway.
* `address_ip_version` - (String) The IP version of the load balancer.
* `address_type` - (String) The load balancer address type.
* `gateway_default` - (Bool) Indicates whether this is the default ingress address of the gateway.
* `ipv4_addresses` - (List) The list of IPv4 addresses.
* `ipv6_addresses` - (List) The list of IPv6 addresses.
* `load_balancer_id` - (String) The ID of the load balancer associated with the gateway.
* `mode` - (String) The load balancing provisioning mode for the gateway.
* `ports` - The list of listening ports.
* `status` - (String) The status of the load balancer.
* `type` - (String) The type of the load balancer.

---

### `load_balancers-ports`

The ports supports the following attributes:

* `port` - (Int) The port number of the load balancer listener.
* `protocol` - (String) The protocol of the load balancer listener.

---

### `security_group`

The security_group supports the following attributes:

* `name` - (String) The name of the security group.
* `security_group_id` - (String) The ID of the security group.

---

### `vswitch`

The vswitch supports the following attributes:

* `name` - (String) The name of the virtual switch associated with the gateway.

---

### `vpc`

The vpc supports the following attributes:

* `name` - (String) The name of the VPC gateway.

---

### `zones`

The zones supports the following attributes:

* `name` - (String) The name of the availability zone for the gateway.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 11 mins) Used when create the Gateway.
* `delete` - (Defaults to 5 mins) Used when delete the Gateway.
* `update` - (Defaults to 10 mins) Used when update the Gateway.

## Import

APIG Gateway can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_gateway.example <gateway_id>
```
