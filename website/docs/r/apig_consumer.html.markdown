---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumer"
description: |-
  Provides a Alicloud APIG Consumer resource.
---

# alicloud_apig_consumer

Provides a APIG Consumer resource.

Consumer.

For information about APIG Consumer and how to use it, see [What is Consumer](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateConsumer).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** Import limitation: GetConsumer does not return `gateway_type`, and it echoes the configured `apikey_sources` without their `source`. A bare-id import therefore does not carry `gateway_type` nor the `apikey_sources` entries of the resource — re-applying a configuration that declares them restores them. Importing with the `gateway_type:consumer_id` form seeds `gateway_type` from the import id itself, so a configuration that declares it plans no replacement right after the import.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example-consumer-basic"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "consumer for terraform example"
  gateway_type = "API"

  # CreateConsumer rejects a request without any identity config
  # ("Parameter identityConfig should not be empty").
  ak_sk_identity_configs {
    generate_mode = "System"
  }

  apikey_identity_config {
    type = "Apikey"

    # At least one credential source is required once the API key identity
    # config is set; each entry must carry a non-empty `source`.
    apikey_sources {
      source = "Default"
    }
    credentials {
      generate_mode = "System"
    }
  }
}
```

Consumer with identity configs (the identity configs are nested blocks):

```terraform
variable "name" {
  default = "terraform-example-consumer-jwt"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  gateway_type = "API"

  jwt_identity_config {
    type        = "Jwt"
    secret_type = "Symmetry"
    # A non-empty JWK set is required: the service rejects
    # jwks.keys = [] with InvalidParameter.IsEmpty.
    jwks = "{\"keys\":[{\"kty\":\"oct\",\"k\":\"dGZhLXRlc3Qtc3ltbWV0cmljLWtleQ==\",\"alg\":\"HS256\",\"use\":\"sig\"}]}"
    jwt_token_config {
      position = "HEADER"
      key      = "Authorization"
      prefix   = "Bearer "
      pass     = false
    }
    jwt_payload_config {
      payload_key_name  = "sub"
      payload_key_value = "consumer"
    }
    claims_to_headers_configs {
      claim    = "sub"
      header   = "x-consumer-sub"
      override = false
    }
  }

  ak_sk_identity_configs {
    generate_mode = "System"
  }

  apikey_identity_config {
    type = "Apikey"

    # At least one credential source is required once the API key identity
    # config is set; each entry must carry a non-empty `source`.
    apikey_sources {
      source = "Default"
    }
    credentials {
      generate_mode = "System"
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, ForceNew, String) The consumer name.
* `description` - (Optional, Computed, String) The consumer description. An explicit empty string clears the remote description; removing `description` from the configuration keeps the current remote value.
* `gateway_type` - (Optional, ForceNew, String) The type of the gateway. Valid values: `API`, `AI`.
* `enable` - (Optional, Computed, Bool) Whether to enable the consumer.
* `jwt_identity_config` - (Map) The JWT identity config of the consumer. See [`jwt_identity_config`](#jwt_identity_config) below. The block cannot be removed once it is configured: the update API keeps the old record when the request omits it, so the removal is rejected with an error; recreate the consumer to drop the JWT identity.
* `ak_sk_identity_configs` - (List) The AK/SK identity configs of the consumer. See [`ak_sk_identity_configs`](#ak_sk_identity_configs) below. Removing all entries clears the AK/SK identities: the update sends an explicit empty list.
* `apikey_identity_config` - (Map) The API Key identity config of the consumer. See [`apikey_identity_config`](#apikey_identity_config) below. The block cannot be removed once it is configured: the update API keeps the old record when the request omits it, so the removal is rejected with an error; recreate the consumer to drop the API Key identity.

All string attributes of the identity blocks above and of their nested blocks reject an explicit empty string: set the attribute or remove it from the configuration. Leaving an attribute unset keeps the field unconfigured, and the read-back normalizes an empty remote value to null, so a planned empty string could never be materialized and would fail the apply instead of the plan.

---

### `jwt_identity_config`

The `jwt_identity_config` supports the following:

* `type` - (Optional, String) The type of the JWT identity config. Valid values: `Jwt`.
* `secret_type` - (Optional, String) The secret type of the JWT identity config. Valid values: `Symmetry`, `Asymmetry`.
* `remote_jwks` - (Optional, String) The remote JWKS config, a JSON string.
* `jwks` - (Optional, Computed, Sensitive, String) The JWKS config, a JSON string. `keys` must not be empty; the service rejects an empty JWK set with `InvalidParameter.IsEmpty`. In `Symmetry` mode the JWK set carries the shared secret, so the value is treated as sensitive. The value is echoed back on read; removing it from the configuration keeps the current value.
* `jwt_token_config` - (Map) The JWT token config. See [`jwt_token_config`](#jwt_identity_config-jwt_token_config) below.
* `jwt_payload_config` - (Map) The JWT payload config. See [`jwt_payload_config`](#jwt_identity_config-jwt_payload_config) below.
* `claims_to_headers_configs` - (List) The claim-to-header configs of the JWT identity config. See [`claims_to_headers_configs`](#jwt_identity_config-claims_to_headers_configs) below.

---

### `jwt_identity_config-jwt_token_config`

The `jwt_token_config` supports the following:

* `position` - (Optional, String) The position where the JWT token is stored, e.g. `HEADER`.
* `key` - (Optional, String) The key of the JWT token, e.g. `Authorization`.
* `prefix` - (Optional, String) The prefix of the JWT token.
* `pass` - (Optional, Bool) Whether to pass the JWT token to the upstream.

---

### `jwt_identity_config-jwt_payload_config`

The `jwt_payload_config` supports the following:

* `payload_key_name` - (Optional, String) The key name of the JWT payload.
* `payload_key_value` - (Optional, String) The value of the JWT payload.

---

### `jwt_identity_config-claims_to_headers_configs`

The `claims_to_headers_configs` supports the following:

* `claim` - (Optional, String) The claim name in the JWT payload.
* `header` - (Optional, String) The HTTP header name after conversion.
* `override` - (Optional, Bool) Whether to override the existing header with the same name.

---

### `ak_sk_identity_configs`

The `ak_sk_identity_configs` supports the following:

* `type` - (Optional, Computed, String) The type of the AK/SK identity config. Valid values: `AkSk`.
* `generate_mode` - (Optional, Computed, String) The generate mode of the AK/SK identity config. Valid values: `System`, `Custom`.
* `ak` - (Optional, Computed, Sensitive, String) The AccessKey ID. Generated by the server when `generate_mode` is `System`.
* `sk` - (Optional, Computed, Sensitive, String) The AccessKey Secret. Generated by the server when `generate_mode` is `System`.

---

### `apikey_identity_config`

The `apikey_identity_config` supports the following:

* `type` - (Optional, Computed, String) The type of the API Key identity config. Valid values: `Apikey`.
* `apikey_source` - (Map) The API key source. See [`apikey_source`](#apikey_identity_config-apikey_source) below.
* `apikey_sources` - (List) The complete set of API key credential sources. At least one entry is required once `apikey_identity_config` is set; multiple sources are supported only for AI gateway consumers (the service rejects more than one source with `InvalidParameter.WithDetail` otherwise). See [`apikey_sources`](#apikey_identity_config-apikey_sources) below.
* `credentials` - (List) The credentials of the API Key identity config. See [`credentials`](#apikey_identity_config-credentials) below.

---

### `apikey_identity_config-apikey_source`

The `apikey_source` supports the following:

* `source` - (Optional, Computed, String) The source of the API key. Valid values: `Default`, `Header`, `QueryString`.
* `value` - (Optional, Computed, String) The value of the API key source.

---

### `apikey_identity_config-apikey_sources`

The `apikey_sources` supports the following:

* `source` - (Optional, Computed, String) The source category of the credential. Valid values: `Default`, `Header`, `QueryString`. Each entry must carry a non-empty `source`; at least one entry is required once `apikey_identity_config` is set.
* `value` - (Optional, Computed, String) The HTTP header or query string field name. Defaults to `Authorization` for the `Default` source.

---

### `apikey_identity_config-credentials`

The `credentials` supports the following:

* `generate_mode` - (Optional, Computed, String) The generate mode of the credential. Valid values: `System`, `Custom`, `Reference`.
* `apikey` - (Optional, Computed, Sensitive, String) The API key. Generated by the server when `generate_mode` is `System`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Consumer. The value is the consumer ID.
* `consumer_id` - The consumer ID.
* `deploy_status` - The deploy status of the consumer.
* `create_timestamp` - The creation timestamp of the consumer.
* `update_timestamp` - The update timestamp of the consumer.
* `consumer_groups` - The consumer groups that the consumer belongs to. Each element contains the following attributes:
  - `consumer_group_id` - The consumer group ID.
  - `name` - The consumer group name.
  - `description` - The consumer group description.
  - `join_timestamp` - The timestamp when the consumer joined the consumer group.

## Import

APIG Consumer can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_consumer.example <consumer_id>
```

When the configuration declares `gateway_type`, import with the `gateway_type:consumer_id` form so the attribute is seeded from the import id instead of staying null and planning a replacement, e.g.

```shell
$ terraform import alicloud_apig_consumer.example API:consumer_id
```
