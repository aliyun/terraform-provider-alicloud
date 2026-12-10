---
subcategory: "OSS"
layout: "alicloud"
page_title: "Alicloud: alicloud_oss_bucket_objects"
sidebar_current: "docs-alicloud-datasource-oss-bucket-objects"
description: |-
    Provides a list of bucket objects to the user.
---

# alicloud_oss_bucket_objects

This data source provides the objects of an OSS bucket.

-> **NOTE:** Available since v1.17.0.

## Example Usage

```terraform
data "alicloud_oss_bucket_objects" "bucket_objects_ds" {
  bucket_name = "sample_bucket"
  key_regex   = "sample/sample_object.txt"
}

output "first_object_key" {
  value = "${data.alicloud_oss_bucket_objects.bucket_objects_ds.objects.0.key}"
}
```

## Argument Reference

The following arguments are supported:

* `bucket_name` - (Required, String) Name of the bucket that contains the objects to find.
* `key_regex` - (Optional, String) A regex string to filter results by key.
* `key_prefix` - (Optional, String) Filter results by the given key prefix (such as "path/to/folder/logs-").
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `objects` - A list of bucket objects.

---

### `objects`

The objects supports the following attributes:

* `key` - (String) Object key.
* `acl` - (String) Object access control list. Possible values: `default`, `private`, `public-read` and `public-read-write`.
* `content_type` - (String) Standard MIME type describing the format of the object data, e.g. "application/octet-stream".
* `content_length` - (String) Size of the object in bytes.
* `cache_control` - (String) Caching behavior along the request/reply chain. Read [RFC2616 Cache-Control](https://www.ietf.org/rfc/rfc2616.txt) for further details.
* `content_disposition` - (String) Presentational information for the object. Read [RFC2616 Content-Disposition](https://www.ietf.org/rfc/rfc2616.txt) for further details.
* `content_encoding` - (String) Content encodings that have been applied to the object and thus what decoding mechanisms must be applied to obtain the media-type referenced by the Content-Type header field. Read [RFC2616 Content-Encoding](https://www.ietf.org/rfc/rfc2616.txt) for further details.
* `content_md5` - (String) MD5 value of the content. Read [MD5](https://www.alibabacloud.com/help/doc-detail/31978.htm) for computing method.
* `expires` - (String) Expiration date for the the request/response. Read [RFC2616 Expires](https://www.ietf.org/rfc/rfc2616.txt) for further details.
* `server_side_encryption` - (String) Server-side encryption of the object in OSS. It can be empty or `AES256`.
* `sse_kms_key_id` - (String) If present, specifies the ID of the Key Management Service(KMS) master encryption key that was used for the object.
* `x_oss_hash_crc64ecma` - (String) The CRC64-ECMA checksum of the object content, which is the value of the `x-oss-hash-crc64ecma` response header returned by OSS. Available since v2.1.0.
* `etag` - (String) ETag generated for the object (MD5 sum of the object content).
* `storage_class` - (String) Object storage type. Possible values: `Standard`, `IA`, `Archive` and `ColdArchive`.
* `last_modification_time` - (String) Last modification time of the object.
