---
layout: "alicloud"
page_title: "Alicloud: Handling Timeout Errors"
sidebar_current: "docs-alicloud-guide-handling-timeouts"
description: |-
  Scenario-based guidance for diagnosing and preventing timeout errors when using the Alibaba Cloud Provider, including init timeouts, API request timeouts, retry and throttling, and resource-level timeouts.
---

# Handling Timeout Errors

This guide explains where timeouts come from when you manage Alibaba Cloud resources with Terraform, what each timeout knob actually controls, and how to configure your environment *before* large operations fail. It covers four scenarios:

- [`terraform init` is slow or fails while downloading the provider](#terraform-init-download-timeouts)
- [A single API call times out (`context deadline exceeded`, `Client.Timeout exceeded`)](#api-request-timeouts)
- [Retries, throttling and rate limiting (`Throttling`, `ServiceUnavailable`)](#retries-throttling-and-rate-limiting)
- [A `create`/`update`/`delete` operation exceeds its operation timeout](#resource-level-operation-timeouts)

Read [Proactive Best Practices](#proactive-best-practices) first if you are preparing a new environment — applying those settings up front avoids most of the failures described below.

## API Request Timeouts

The provider talks to Alibaba Cloud OpenAPIs over HTTPS. Two provider arguments control how long a single HTTP request may take:

```terraform
provider "alicloud" {
  region = "cn-hangzhou"

  # Maximum time in milliseconds to wait for a response after the request is sent.
  client_read_timeout = 120000

  # Maximum time in milliseconds to establish the TCP connection.
  client_connect_timeout = 60000
}
```

- `client_read_timeout` (default `60000`, in milliseconds, available since v1.125.0) — the maximum time to wait for a response body from an API endpoint. Can also be set with the `CLIENT_READ_TIMEOUT` environment variable.
- `client_connect_timeout` (default `60000`, in milliseconds, available since v1.125.0) — the maximum time to wait while establishing the connection. Can also be set with the `CLIENT_CONNECT_TIMEOUT` environment variable.

When a request exceeds these limits, Terraform reports errors such as:

```text
Error: context deadline exceeded (Client.Timeout exceeded while awaiting headers)
```

or

```text
ReadTimeout: ...
    status code: 0, request id: ...
```

Increase the values when:

- you operate from a network far away from the region's endpoint (for example, running Terraform outside mainland China against a China-site region);
- a product endpoint is temporarily slow, and single calls legitimately take longer than 60 seconds.

Do not raise these values to work around throttling — slow responses caused by rate limiting should be addressed with retries and reduced concurrency instead (see the next section).

## Retries, Throttling and Rate Limiting

When Alibaba Cloud throttles a request, the API returns errors such as `Throttling`, `Throttling.User`, `Rejected.Throttling` or `ServiceUnavailable`. The provider classifies these errors as retryable and retries them within the operation's retry window, so a short burst of throttling usually does not fail a run. Persistent throttling, however, exhausts the window and surfaces as an error — it is a rate-limit problem, not a timeout-parameter problem.

Two layers of retry behavior are relevant:

### The provider-level retry window

The `max_retry_timeout` argument (in **seconds**, default `0`, available since v1.183.0; can also be set with the `MAX_RETRY_TIMEOUT` environment variable) controls the total time budget of the provider's state-consistency retry loops — the loops that wait for a resource to reach the expected status after create, update or delete:

- When `max_retry_timeout` is `0` (the default), each resource uses its own operation timeout as the retry window (see [Resource-level Operation Timeouts](#resource-level-operation-timeouts)).
- When `max_retry_timeout` is non-zero, the state-consistency retry loops that honor this setting use it in place of their per-resource operation timeout. This is useful for large, slow-changing deployments where the default windows are repeatedly exhausted:

```terraform
provider "alicloud" {
  region = "cn-hangzhou"

  # Give state-consistency retry loops that honor this setting up to 1 hour in total.
  max_retry_timeout = 3600
}
```

Set a non-zero `max_retry_timeout` before batch operations that are known to be slow (for example, creating dozens of prepaid instances or multi-AZ clusters), rather than raising it only after a failure.

> **Note:** `max_retry_timeout` is not a global override for every resource. It takes effect only in the state-consistency wait loops that are wired to read it; the wait loops of other resources keep using their own operation timeouts — from the resource's `timeouts` block or its built-in defaults — regardless of this setting. If a resource still times out after setting `max_retry_timeout`, raise that resource's `timeouts` value instead (see [Resource-level Operation Timeouts](#resource-level-operation-timeouts)).

### Reducing concurrent calls

Rate limiting that persists across retries is best solved by reducing the number of concurrent API calls, not by waiting longer:

```shell
terraform apply -parallelism=5
```

The default parallelism is 10 concurrent operations. Lower it for accounts that share a small OpenAPI quota (QPS limit) or when a single run creates many resources of the same product. Raising `client_read_timeout` or `max_retry_timeout` cannot bypass a quota — if the quota itself is insufficient, request a quota increase through the Alibaba Cloud console.

## Resource-level Operation Timeouts

Long-running resources (ECS instances, databases, clusters, and so on) expose a `timeouts` block that bounds each operation:

```terraform
resource "alicloud_db_instance" "example" {
  # ... other configuration ...

  timeouts {
    create = "60m"
    update = "120m"
    delete = "30m"
  }
}
```

Each resource documents its own default timeouts; check the resource page in this documentation set. When an operation exceeds its timeout, Terraform reports an error such as:

```text
Error: timeout while waiting for state to become 'Running' (last error: ...)
```

If the underlying cloud resource is still progressing normally, increase the specific operation's timeout for that resource instead of raising global settings. Prefer the narrowest scope: a resource-level `timeouts` block affects only that resource and always takes effect, while `max_retry_timeout` changes the retry windows only of resources whose wait loops honor it (see [The provider-level retry window](#the-provider-level-retry-window)).

## `terraform init` Download Timeouts

`terraform init` downloads the provider binary from the Terraform Registry. From networks with slow access to `registry.terraform.io`, the download may fail with:

```text
Error: Failed to query available provider packages

Could not retrieve the list of available versions for provider aliyun/alicloud: ... net/http: request canceled (Client.Timeout
exceeded while awaiting headers)
```

Alibaba Cloud provides a network mirror for this case. Configuring the mirror *before* the first `terraform init` makes provider downloads fast and reliable — see [Setting a Network Mirror](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/guides/setting-alicloud-mirror) for the full `provider_installation` configuration, which routes `aliyun/alicloud` and `hashicorp/alicloud` through `https://mirrors.aliyun.com/terraform/`.

## Proactive Best Practices

Apply the following settings when setting up a new environment or before a large batch operation; they prevent most timeout failures described in this guide:

1. **Configure the provider mirror before the first `terraform init`** — see [Setting a Network Mirror](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/guides/setting-alicloud-mirror). This is the equivalent of pre-configuring a regional download cache and removes init timeouts entirely.
2. **Raise `client_read_timeout` / `client_connect_timeout` when your runner is far from the region endpoint.** Cross-border network paths commonly need more than the default 60 seconds.
3. **Set `max_retry_timeout` before large batches** of slow resources, so state-consistency waits are not cut short by per-resource defaults — noting that it applies only where the resource's wait loops honor it (see [The provider-level retry window](#the-provider-level-retry-window)).
4. **Lower `terraform apply -parallelism` for quota-constrained accounts.** A lower concurrency avoids `Throttling` errors instead of retrying through them.
5. **Size resource-level `timeouts` to the real provisioning time** of each resource class (for example, multi-AZ database instances take longer to create than single-AZ ones).
6. **For long applies that run longer than one STS session** (large state, or `session_expiration` below the apply duration), use credential sources that refresh automatically — `assume_role` with rotating STS, `credentials_uri` sidecars, or `oidc_token_file` (see the [Provider Configuration](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs#argument-reference) reference). A run that fails with `InvalidSecurityToken.Expired` is a credential-lifetime timeout, not an API timeout, and is fixed by the credential source, not by the timeout arguments in this guide.

## Troubleshooting Summary

| Symptom | Typical error | Where to look | First fix |
| --- | --- | --- | --- |
| Provider binary download fails | `Failed to query available provider packages` | `terraform init` | Configure the [network mirror](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/guides/setting-alicloud-mirror) |
| Single API call is slow or hangs | `context deadline exceeded`, `ReadTimeout` | `client_read_timeout`, `client_connect_timeout` | Raise the two client timeouts |
| Frequent `Throttling` / `Throttling.User` errors | `Error: ... code: Throttling` | Concurrency vs. OpenAPI QPS quota | Lower `-parallelism`; request a quota increase |
| Resource never reaches target state in time | `timeout while waiting for state to become ...` | Resource `timeouts` block, `max_retry_timeout` | Increase the specific operation timeout, or set `max_retry_timeout` |
| Long apply fails near a fixed interval | `InvalidSecurityToken.Expired` | STS / OIDC credential lifetime | Use a refreshing credential source (`assume_role`, `credentials_uri`, `oidc_token_file`) |

If a timeout persists after applying the matching fix above, collect the request ID from the error output (`request id: ...`) and open a case with Alibaba Cloud support, attaching the Terraform version, provider version, region and the failing resource address.
