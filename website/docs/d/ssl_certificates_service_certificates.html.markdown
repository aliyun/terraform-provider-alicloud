---
subcategory: "Certificate Management Service (Original SSL Certificate)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ssl_certificates_service_certificates"
description: |-
  Provides a list of Ssl Certificates Service Certificates to the user.
---

# alicloud_ssl_certificates_service_certificates

This data source provides the Ssl Certificates Service Certificates of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.129.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_ssl_certificates_service_certificate" "default" {
  certificate_name = var.name
  cert             = <<EOF
-----BEGIN CERTIFICATE-----
MIIDizCCAnOgAwIBAgIUCYedx6E9o3oeLFq7XAQ9lsKN8kcwDQYJKoZIhvcNAQEL
BQAwVTELMAkGA1UEBhMCQ04xEDAOBgNVBAgMB0JlaWppbmcxEDAOBgNVBAcMB0Jl
aWppbmcxCzAJBgNVBAoMAkFBMRUwEwYDVQQDDAwqLnRmdGVzdC50b3AwHhcNMjYx
MjI0MTI0MjUwWhcNMzYxMjIxMTI0MjUwWjBVMQswCQYDVQQGEwJDTjEQMA4GA1UE
CAwHQmVpamluZzEQMA4GA1UEBwwHQmVpamluZzELMAkGA1UECgwCQUExFTATBgNV
BAMMDCoudGZ0ZXN0LnRvcDCCASIwDQYJKoZIhvcNAQEBBQADggEPADCCAQoCggEB
ALsZCzVXK5I2Mo1IW3u5lmewHVHZMH6WliOg7LFMRtuIjhuHyWqrCH5+1StF8p9p
KSxx0rMkywpPABYASaFrHuOfCl0ZSCuzkBIbP726YM/A23c6FFAwwfjA12NuWlAM
SFRW0N+4rAW7WNmcrbRtRGNRNfPTeqdt6QsHvkX/7BpR1uEIUjOBf10AjYa6aIai
CLPpvN/wWH15+Iu1INWpcIS9Jyx2+8XDa+5/xZjs0zpV4U9vav5vkW90fiyJXYj6
ioc87KIVFvcFMh0UlmDQrxi/6cbetN7wW6Peb7K0xwqG9oYx5+ybu1+KaSIFbF68
QjDlj1RRUSAu7dxlzXE8+y8CAwEAAaNTMFEwHQYDVR0OBBYEFBOw/2j8QRxgnjL3
LfJ0gxJmLvb9MB8GA1UdIwQYMBaAFBOw/2j8QRxgnjL3LfJ0gxJmLvb9MA8GA1Ud
EwEB/wQFMAMBAf8wDQYJKoZIhvcNAQELBQADggEBABwd7bonbcrMKasxeZ3nXcDI
M5YrqEU81C2HowhKTemFizfIzEtqIQ82+CjQInTNnNDz90LVEk/b7y+rei55yOXI
QqhgFCRY3WmKVZFoes/xcy4ynwwVwlGlD+MgtkG8Lf5Hf5JsTJmEM30auJayi9yN
ms9CGzRuELcP+C/bYdlCoH9doCJ3Es2xD0hvNbAU7PZOtPGM4Xlr0M3KR3ZaFGoB
hcLBJhwoeJPm1lKse6agitOnQsfDMFoJOsbXeuAlT/cJzDa0GWk1NbN80n81v/Ii
l6r/TdwtqXz1s6+dcs84AhAxgmXk6NNK4LDVApWxauuvK8nR/4nmWh/IpRqiAuA=
-----END CERTIFICATE-----
EOF
  key              = <<EOF
-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7GQs1VyuSNjKN
SFt7uZZnsB1R2TB+lpYjoOyxTEbbiI4bh8lqqwh+ftUrRfKfaSkscdKzJMsKTwAW
AEmhax7jnwpdGUgrs5ASGz+9umDPwNt3OhRQMMH4wNdjblpQDEhUVtDfuKwFu1jZ
nK20bURjUTXz03qnbekLB75F/+waUdbhCFIzgX9dAI2GumiGogiz6bzf8Fh9efiL
tSDVqXCEvScsdvvFw2vuf8WY7NM6VeFPb2r+b5FvdH4siV2I+oqHPOyiFRb3BTId
FJZg0K8Yv+nG3rTe8Fuj3m+ytMcKhvaGMefsm7tfimkiBWxevEIw5Y9UUVEgLu3c
Zc1xPPsvAgMBAAECggEAJLjKoWKFk8H9dAtyoTsQ0TMY3hqx0Pa/ayjHrBjbg3Uu
5ypklwIQvbspHcAx2aXrReTlRPIAw/ozex39VahPvL9XamRu7NzmdxdQEG4HWF9y
89i7ae3X9HntDH/5S+LNQ3hysKZvZQSbcMK2uUYE+TVUUJH+beQ9rEONzfFoJtX4
seRqsU3JB/A90tASyml8+MEDKcKPuw6tLFS8cZ8MluucLgyqkIykRnZ9I6aan+hn
pWk7q13eQsfr0E8xsh0L6E+xzQyYDsh7uGeuYWkR/AReAraekdceiDJeKeV1XiaU
V24YcN3ELfKJlXx61HdifkpHjlDfZDBnun/sCySVIQKBgQD34xQGm90Kr+/dgXUp
F3AdIQV+lrqt/5mFnP8jHLgK3aidVHHoBPra5sr/adMQlKqe+3st9MLU7ceHtG3n
VDmGGyiCAUYvGe7wzsU5Wjf45bdDRx9Y9Fr+XISoLdX/9H172ZvG/snTmJjsCA/s
FIHR3BapVs9H67dmiJyPMevckQKBgQDBOKSn0vDkkiHeJwbDZSioeqvNgXA6Wezx
Xriury5fbIZBucB7hJ2Py0nJ5yPTRmrOJLqZusW4iHp/zv/bhXEmY0p89onS1u0q
0Z2fW4J0ECiNhTVAzPSbr2uk7IwotqCvZP12bc5NXOQVgsMLDE8JyFL9yACyyf65
j9uAno47vwKBgQD1Ol4bU6JO6lJ/bYy8RAWTq5FF9FNlwxDbj78Pu1+O0E34pwuw
nwyT9fIoz0YQhyJr+RmZEySThU/5PlPjn/zwYHmocx49hohNDiEqZcgtoQO1uOyY
EdTbAifyQLYOao6hMVvcdz6u562RA0DNKlRrijGZANo6qkRbWRaYyqgtIQKBgDRG
oe2x2XDNxJH5FxBYVxa2EbNI+Ncgq0Vmbir8xFwW3X/8xIHmkEZuJqmUepHXtF/P
ehjLemEBs7rOg1SeFs3fATEr9n/vnD0Ad1e9B19lW8NmLdE5YliYrlPxl74QIwsx
FI4tCSrPHfpf5WsgymWIKEP3D5FPqzYDIMz8mNi7AoGAOmOVYIQ4oqyV8stxkeNV
5H+uMN4o73zvSdbRt3oAGpG0/1Xag+bDdFSqBsFSqmMlxBqgBesjKqQNU5jdtM69
a+q/TCyWW071SA7D5qL12aQscbe9vm3Wo0lwK5Pk1jJGMSjEj5MHuiqeJ6jQv4SQ
RVcYqqF5htrHhqZ+D9Doq6M=
-----END PRIVATE KEY-----
EOF
}

data "alicloud_ssl_certificates_service_certificates" "ids" {
  ids = [alicloud_ssl_certificates_service_certificate.default.id]
}

output "ssl_certificates_service_certificates_id_0" {
  value = data.alicloud_ssl_certificates_service_certificates.ids.certificates.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Ssl Certificates IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Ssl Certificates name.
* `keyword` - (Optional, String, Available since v1.232.0) The domain name that is bound or the ID of the resource. Fuzzy match is supported.
* `enable_details` - (Optional, Bool) Whether to query the detailed list of resource attributes. Defaults to `false`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `lang` - (Optional, ForceNew, Deprecated since v1.232.0, String) The language of the content within the request and response.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Ssl Certificates names.
* `certificates` - A list of Ssl Certificates Service Certificates.

---

### `certificates`

The certificates supports the following attributes:

* `id` - (String) The ID of the Ssl Certificates Service Certificate.
* `cert_id` - (String) The ID of the certificate.
* `certificate_name` - (String) The name of the certificate.
* `fingerprint` - (String) The fingerprint of the certificate.
* `common` - (String) The parent domain name of the certificate.
* `sans` - (String) All domain names that are bound to the certificate.
* `org_name` - (String) The name of the organization that is associated with the certificate.
* `issuer` - (String) The issuer of the certificate.
* `country` - (String) The code of the country in which the organization is located.
* `province` - (String) The province or autonomous region in which the organization is located.
* `city` - (String) The city in which the organization is located.
* `expired` - (Bool) Whether the certificate has expired.
* `start_date` - (String) The time at which the certificate starts to take effect.
* `end_date` - (String) The time at which the certificate expires.
* `cert` - (String) The Cert of the certificate.

  -> **NOTE:** `cert` takes effect only if `enable_details` is set to `true`.
* `key` - (String) The Key of the certificate.

  -> **NOTE:** `key` takes effect only if `enable_details` is set to `true`.
* `buy_in_aliyun` - (Bool) Whether the certificate was purchased from Aliyun.

  -> **NOTE:** From version 1.232.0, `buy_in_aliyun` takes effect only if `enable_details` is set to `true`.
* `name` - (Deprecated since v1.129.0, String) The name of the certificate. Use `certificate_name` instead.
