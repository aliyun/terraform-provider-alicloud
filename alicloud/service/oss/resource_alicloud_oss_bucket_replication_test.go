package oss_test

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	ossSDK "github.com/aliyun/aliyun-oss-go-sdk/oss"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/sdkv2"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/oss"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass prefix_set.prefixes -- pre-existing TypeList attribute surfaced by verbatim stock-directory migration; schema/ordering semantics unchanged (byte-identical move to alicloud/service/oss)

func TestAccAliCloudOssBucketReplicationBasic(t *testing.T) {
	resourceId := "alicloud_oss_bucket_replication.test"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-bucket-replication-%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             ossBucketReplicationCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclOssBucketReplicationBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT,DELETE"),
					resource.TestCheckResourceAttr(resourceId, "destination.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-2"),
					// Compared against the destination bucket's own location so
					// the check does not depend on ALICLOUD_REGION being set.
					resource.TestCheckResourceAttrPair(resourceId, "destination.0.location", "alicloud_oss_bucket.bucket_dest", "location"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.transfer_type", ""),
					resource.TestCheckResourceAttr(resourceId, "historical_object_replication", "enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttr(resourceId, "sync_role", name+"-ramrole"),
					resource.TestCheckResourceAttr(resourceId, "encryption_configuration.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "encryption_configuration.0.replica_kms_key_id"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.#", "3"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.0", "1230"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.1", "456"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.2", "789"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// GetBucketReplication does not echo sse_kms_encrypted_objects,
				// so the block cannot be reconstructed from the rule list and
				// is re-read as empty during import.
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				Config: hclOssBucketReplicationUpdate(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT,DELETE"),
					resource.TestCheckResourceAttr(resourceId, "destination.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-2"),
					// Compared against the destination bucket's own location so
					// the check does not depend on ALICLOUD_REGION being set.
					resource.TestCheckResourceAttrPair(resourceId, "destination.0.location", "alicloud_oss_bucket.bucket_dest", "location"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.transfer_type", ""),
					resource.TestCheckResourceAttr(resourceId, "historical_object_replication", "enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttr(resourceId, "sync_role", name+"-ramrole"),
					resource.TestCheckResourceAttr(resourceId, "encryption_configuration.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "encryption_configuration.0.replica_kms_key_id"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.#", "3"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.0", "1230"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.1", "456"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.2", "789"),
					resource.TestCheckResourceAttr(resourceId, "progress.#", "1"),
				),
			},
		},
	})
}

// Test case for Cross Region Replication
// test region: cn-hangzhou <--> cn-shanghai (Hard-coded in the HCL)
func TestAccAliCloudOssBucketReplicationCrossRegionReplication(t *testing.T) {
	resourceId := "alicloud_oss_bucket_replication.test"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-bucket-replication-%d", rand)
	var providers []*schema.Provider
	providerFactories := map[string]func() (*schema.Provider, error){
		"alicloud": func() (*schema.Provider, error) {
			p := acctest.Provider
			providers = append(providers, p)
			return p, nil
		},
		"alicloudshanghai": func() (*schema.Provider, error) {
			// A fresh provider instance instead of the shared
			// acctest.Provider, so the cn-shanghai configuration is not muxed
			// onto the same underlying SDK Meta: with one shared instance the
			// two provider blocks keep reconfiguring a single client, and OSS
			// requests can be sent to the wrong regional endpoint
			// (403 Ec=0003-00001403).
			p := sdkv2.Provider()
			providers = append(providers, p)
			return p, nil
		},
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: providerFactories,
		CheckDestroy:      ossBucketReplicationCheckDestroyWithProviders(&providers),
		Steps: []resource.TestStep{
			{
				Config: hclOssBucketReplicationCrossRegionReplication(name, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT,DELETE"),
					resource.TestCheckResourceAttr(resourceId, "destination.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-2"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.location", "oss-cn-shanghai"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.transfer_type", ""),
					resource.TestCheckResourceAttr(resourceId, "historical_object_replication", "enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttr(resourceId, "sync_role", name+"-ramrole"),
					resource.TestCheckResourceAttr(resourceId, "encryption_configuration.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "encryption_configuration.0.replica_kms_key_id"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.0", "prefix1/"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.1", "prefix2/"),
					resource.TestCheckResourceAttr(resourceId, "rtc.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "rtc.0.enabled", "true"),
					resource.TestCheckResourceAttr(resourceId, "rtc.0.status", "enabling"),
				),
			},
			{
				Config: hclOssBucketReplicationCrossRegionReplication(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT,DELETE"),
					resource.TestCheckResourceAttr(resourceId, "destination.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-2"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.location", "oss-cn-shanghai"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.transfer_type", ""),
					resource.TestCheckResourceAttr(resourceId, "historical_object_replication", "enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttr(resourceId, "sync_role", name+"-ramrole"),
					resource.TestCheckResourceAttr(resourceId, "encryption_configuration.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "encryption_configuration.0.replica_kms_key_id"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.0", "prefix1/"),
					resource.TestCheckResourceAttr(resourceId, "prefix_set.0.prefixes.1", "prefix2/"),
					resource.TestCheckResourceAttr(resourceId, "rtc.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "rtc.0.enabled", "false"),
					resource.TestCheckResourceAttr(resourceId, "rtc.0.status", ""),
				),
			},
		},
	})
}

// TestAccAliCloudOssBucketReplicationTransferType covers
// destination.transfer_type on a same-region rule: GetBucketReplication does
// not echo the field, so the read must keep the configured transfer type in
// state instead of zeroing it — a zeroed value would report a perpetual
// difference and, the destination block being ForceNew, replace the rule on
// every apply. The re-apply step proves the no-op: a replacement rule gets a
// fresh rule id, so an equal id proves the rule was not destroyed and
// recreated. Import starts from an empty state, so the unechoed transfer
// type is re-read as empty (import semantics unchanged). The fixture also
// mirrors the SSE-KMS filter default ("Disabled") that GetBucketReplication
// materializes for a same-region rule, so the plan stays clean and keeps
// asserting the transfer-type behavior.
func TestAccAliCloudOssBucketReplicationTransferType(t *testing.T) {
	resourceId := "alicloud_oss_bucket_replication.test"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-bucket-repl-tt-%d", rand)
	// Set by the first step, asserted unchanged by the re-apply step: a
	// replacement rule gets a fresh rule id, so an equal id proves the rule
	// was not destroyed and recreated.
	reapplyID := ""
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             ossBucketReplicationCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: hclOssBucketReplicationTransferType(name, "internal"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT,DELETE"),
					resource.TestCheckResourceAttr(resourceId, "destination.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-2"),
					// Compared against the destination bucket's own location so
					// the check does not depend on ALICLOUD_REGION being set.
					resource.TestCheckResourceAttrPair(resourceId, "destination.0.location", "alicloud_oss_bucket.bucket_dest", "location"),
					// GetBucketReplication does not echo the transfer type, so
					// the read keeps the configured value in state.
					resource.TestCheckResourceAttr(resourceId, "destination.0.transfer_type", "internal"),
					// The rule shape mirrors the SSE-KMS filter default
					// ("Disabled"): when the service echoes it the value matches
					// the config, and when it does not the read preserves the
					// configured value instead.
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Disabled"),
					resource.TestCheckResourceAttr(resourceId, "sync_role", name+"-ramrole"),
					resource.TestCheckResourceAttr(resourceId, "historical_object_replication", "enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						reapplyID = value
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"destination.0.transfer_type",
					"source_selection_criteria.0.sse_kms_encrypted_objects.#",
					"source_selection_criteria.0.sse_kms_encrypted_objects.0.status",
				},
			},
			{
				// Re-applying the same config must not recreate the rule:
				// GetBucketReplication does not echo the transfer type, so a
				// Read that zeroed the attribute in state would report a
				// perpetual difference and replace the rule on every apply. A
				// replacement would get a fresh rule id, so the unchanged id
				// proves the rule survived the second apply.
				Config: hclOssBucketReplicationTransferType(name, "internal"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "destination.0.transfer_type", "internal"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if reapplyID == "" {
							return fmt.Errorf("previous step did not record the rule id")
						}
						if value != reapplyID {
							return fmt.Errorf("rule was recreated on re-apply: got %s, want %s", value, reapplyID)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// GetBucketReplication does not echo the transfer type, so the
				// field cannot be reconstructed from the rule list and is
				// re-read as empty during import. Whether it echoes the
				// SSE-KMS filter status also varies by rule shape, so import
				// does not rely on that field either.
				ImportStateVerifyIgnore: []string{
					"destination.0.transfer_type",
					"source_selection_criteria.0.sse_kms_encrypted_objects.#",
					"source_selection_criteria.0.sse_kms_encrypted_objects.0.status",
				},
			},
		},
	})
}

func ossBucketReplicationCheckDestroyWithProviders(providers *[]*schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, p := range *providers {
			if p.Meta() == nil {
				continue
			}
			if err := ossBucketReplicationCheckDestroyWithProvider(s, p); err != nil {
				return err
			}
		}
		return nil
	}
}

func ossBucketReplicationCheckDestroyWithProvider(s *terraform.State, provider *schema.Provider) error {
	clients := provider.Meta().(*client.AliyunClient)
	return ossBucketReplicationCheckDestroyWithClient(s, clients)
}

func ossBucketReplicationCheckDestroy(s *terraform.State) error {
	clients := acctest.Provider.Meta().(*client.AliyunClient)
	return ossBucketReplicationCheckDestroyWithClient(s, clients)
}

type ossReplicationRuleList struct {
	Rules []struct {
		ID string `xml:"ID"`
	} `xml:"Rule"`
}

func ossBucketReplicationRuleExists(response, ruleID string) (bool, error) {
	if strings.TrimSpace(response) == "" {
		return false, nil
	}
	var config ossReplicationRuleList
	if err := xml.Unmarshal([]byte(response), &config); err != nil {
		return false, fmt.Errorf("parsing GetBucketReplication response: %w", err)
	}
	for _, rule := range config.Rules {
		if rule.ID == ruleID {
			return true, nil
		}
	}
	return false, nil
}

func ossBucketReplicationCheckDestroyWithClient(s *terraform.State, clients *client.AliyunClient) error {
	ossClient := oss.NewOssService(clients)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_oss_bucket_replication" {
			continue
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("invalid oss bucket replication id %q", rs.Primary.ID)
		}
		response, err := ossClient.DescribeOssBucketReplication(rs.Primary.ID)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return errs.WrapError(err)
		}
		exists, err := ossBucketReplicationRuleExists(response, parts[1])
		if err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("oss bucket replication rule %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

func hclOssBucketReplicationTemplate(name string, versioned bool) string {
	// Versioning on both buckets is a prerequisite for delete marker
	// replication; force_destroy lets the sweep delete the accumulated object
	// versions and delete markers on both sides.
	versioning := ""
	if versioned {
		versioning = `
  versioning {
    status = "Enabled"
  }
  force_destroy = true`
	}
	return fmt.Sprintf(`
resource "alicloud_oss_bucket" "bucket_src" {
  bucket = "%[1]s-1"%[2]s
}

resource "alicloud_oss_bucket" "bucket_dest" {
  bucket = "%[1]s-2"%[2]s
}

resource "alicloud_ram_role" "test" {
  name        = "%[1]s-ramrole"
  document    = <<EOF
		{
		  "Statement": [
			{
			  "Action": "sts:AssumeRole",
			  "Effect": "Allow",
			  "Principal": {
				"Service": [
				  "oss.aliyuncs.com"
				]
			  }
			}
		  ],
		  "Version": "1"
		}
	  	EOF
  description = "Terraform AccTest"
  force       = true
}

resource "alicloud_ram_policy" "test" {
  policy_name     = "%[1]s-rampolicy"
  policy_document = <<EOF
		{
		  "Statement": [
			{
			  "Action": [
				"*"
			  ],
			  "Effect": "Allow",
			  "Resource": [
				"*"
			  ]
			}
		  ],
			"Version": "1"
		}
		EOF
  description     = "Terraform AccTest"
  force           = true
}

resource "alicloud_ram_role_policy_attachment" "test" {
  policy_name = alicloud_ram_policy.test.name
  policy_type = alicloud_ram_policy.test.type
  role_name   = alicloud_ram_role.test.name
}

resource "alicloud_kms_key" "test" {
  description            = "Hello KMS"
  pending_window_in_days = "7"
  status                 = "Enabled"
}

locals {
  bucket_src  = alicloud_oss_bucket.bucket_src.id
  bucket_dest = alicloud_oss_bucket.bucket_dest.id
  location    = alicloud_oss_bucket.bucket_dest.location
  role_name   = alicloud_ram_role.test.name
  kms_key_id  = alicloud_kms_key.test.id
}
`, name, versioning)
}

func hclOssBucketReplicationBasic(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_oss_bucket_replication" "test" {
  prefix_set {
    prefixes = ["1230", "456", "789"]
  }

  destination {
    bucket        = local.bucket_dest
    location      = local.location
    transfer_type = ""
  }

  sync_role = local.role_name
  encryption_configuration {
    replica_kms_key_id = local.kms_key_id
  }

  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Enabled"
    }
  }

  bucket                        = local.bucket_src
  action                        = "PUT,DELETE"
  historical_object_replication = "enabled"
}`, hclOssBucketReplicationTemplate(name, false))
}

func hclOssBucketReplicationUpdate(name string) string {
	return fmt.Sprintf(`
%s

resource "alicloud_oss_bucket_replication" "test" {
  prefix_set {
    prefixes = ["1230", "456", "789"]
  }

  destination {
    bucket        = local.bucket_dest
    location      = local.location
    transfer_type = ""
  }

  sync_role = local.role_name
  encryption_configuration {
    replica_kms_key_id = local.kms_key_id
  }

  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Enabled"
    }
  }

  bucket                        = local.bucket_src
  action                        = "PUT,DELETE"
  historical_object_replication = "enabled"
  progress {}
}`, hclOssBucketReplicationTemplate(name, false))
}

func hclOssBucketReplicationCrossRegionReplication(name string, rtcEnabled bool) string {
	return fmt.Sprintf(`
provider "alicloud" {
  alias  = "hz"
  region = "cn-hangzhou"
}

provider "alicloudshanghai" {
  alias  = "sh"
  region = "cn-shanghai"
}

resource "alicloud_oss_bucket" "bucket_src" {
  provider = alicloud.hz
  bucket   = "%[1]s-1"
}

resource "alicloud_oss_bucket" "bucket_dest" {
  provider = alicloudshanghai.sh
  bucket   = "%[1]s-2"
}

resource "alicloud_ram_role" "test" {
  provider    = alicloud.hz
  name        = "%[1]s-ramrole"
  document    = <<EOF
		{
		  "Statement": [
			{
			  "Action": "sts:AssumeRole",
			  "Effect": "Allow",
			  "Principal": {
				"Service": [
				  "oss.aliyuncs.com"
				]
			  }
			}
		  ],
		  "Version": "1"
		}
		EOF
  description = "Terraform AccTest"
  force       = true
}

resource "alicloud_ram_policy" "test" {
  provider        = alicloud.hz
  policy_name     = "%[1]s-rampolicy"
  policy_document = <<EOF
		{
		  "Statement": [
			{
			  "Action": [
				"*"
			  ],
			  "Effect": "Allow",
			  "Resource": [
				"*"
			  ]
			}
		  ],
			"Version": "1"
		}
		EOF
  description     = "Terraform AccTest"
  force           = true
}

resource "alicloud_ram_role_policy_attachment" "test" {
  provider    = alicloud.hz
  policy_name = alicloud_ram_policy.test.policy_name
  policy_type = alicloud_ram_policy.test.type
  role_name   = alicloud_ram_role.test.role_name
}

resource "alicloud_kms_key" "test" {
  provider               = alicloud.hz
  description            = "Hello KMS"
  pending_window_in_days = "7"
  status                 = "Enabled"
}

resource "alicloud_oss_bucket_replication" "test" {
  provider                      = alicloud.hz
  bucket                        = alicloud_oss_bucket.bucket_src.id
  action                        = "PUT,DELETE"
  historical_object_replication = "enabled"

  prefix_set {
    prefixes = ["prefix1/", "prefix2/"]
  }

  destination {
    bucket        = alicloud_oss_bucket.bucket_dest.id
    location      = alicloud_oss_bucket.bucket_dest.location
    transfer_type = ""
  }

  sync_role = alicloud_ram_role.test.role_name
  encryption_configuration {
    replica_kms_key_id = alicloud_kms_key.test.id
  }

  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Enabled"
    }
  }
  rtc {
    enabled = %[2]t
  }
}`, name, rtcEnabled)
}

// hclOssBucketReplicationTransferType mirrors the shared template minus the
// KMS key: the transfer-type regression does not use
// encryption_configuration, and staying off the KMS key keeps the case
// runnable even when the test account's KMS quota blocks key creation.
func hclOssBucketReplicationTransferType(name string, transferType string) string {
	return fmt.Sprintf(`
resource "alicloud_oss_bucket" "bucket_src" {
  bucket = "%[1]s-1"
}

resource "alicloud_oss_bucket" "bucket_dest" {
  bucket = "%[1]s-2"
}

resource "alicloud_ram_role" "test" {
  name        = "%[1]s-ramrole"
  document    = <<EOF
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "oss.aliyuncs.com"
        ]
      }
    }
  ],
  "Version": "1"
}
EOF
  description = "Terraform AccTest"
  force       = true
}

resource "alicloud_ram_policy" "test" {
  policy_name     = "%[1]s-rampolicy"
  policy_document = <<EOF
{
  "Statement": [
    {
      "Action": [
        "*"
      ],
      "Effect": "Allow",
      "Resource": [
        "*"
      ]
    }
  ],
  "Version": "1"
}
EOF
  description     = "Terraform AccTest"
  force           = true
}

resource "alicloud_ram_role_policy_attachment" "test" {
  policy_name = alicloud_ram_policy.test.name
  policy_type = alicloud_ram_policy.test.type
  role_name   = alicloud_ram_role.test.name
}

locals {
  bucket_src  = alicloud_oss_bucket.bucket_src.id
  bucket_dest = alicloud_oss_bucket.bucket_dest.id
  location    = alicloud_oss_bucket.bucket_dest.location
  role_name   = alicloud_ram_role.test.name
}

resource "alicloud_oss_bucket_replication" "test" {
  destination {
    bucket        = local.bucket_dest
    location      = local.location
    transfer_type = "%[2]s"
  }

  sync_role                     = local.role_name
  bucket                        = local.bucket_src
  action                        = "PUT,DELETE"
  historical_object_replication = "enabled"

  # GetBucketReplication materializes SourceSelectionCriteria with
  # SseKmsEncryptedObjects Status "Disabled" for a same-region rule created
  # without the block (the SSE-KMS filter default). Mirroring the default in
  # config keeps the plan clean so the case keeps asserting the transfer-type
  # behavior; whether the field is echoed varies by rule shape, so import
  # does not rely on it either.
  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Disabled"
    }
  }
}`, name, transferType)
}

// TestAccAliCloudOssBucketReplicationIncrementalDeleteMarker covers the
// incremental_delete_marker block of source_selection_criteria: an empty block
// is rejected at plan time (status is required), Enabled/Disabled round-trip
// through the rule read-back, and switching the status replaces the rule
// (ForceNew). A status computed from the location of a bucket created in the
// same apply is unknown at plan time: for a fresh create with a non-DELETE
// action it defers validation to apply, where a resolved legal status
// (Enabled or Disabled) creates the rule; when an existing rule would be
// replaced, or the action contains DELETE / is unknown, a plan-time rejection
// prevents a ForceNew replacement from destroying the live rule before an
// invalid resolved value fails. Each computed step runs on a fresh fixture
// (after destroying the previous rule) so the location — and the status
// expression — is genuinely unknown at plan time. Both buckets carry versioning because
// delete marker replication requires the source bucket to have versioning
// enabled.
func TestAccAliCloudOssBucketReplicationIncrementalDeleteMarker(t *testing.T) {
	resourceId := "alicloud_oss_bucket_replication.test"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-bucket-repl-idm-%d", rand)
	// Set by the first Enabled step, asserted unchanged by the re-apply
	// step: a replacement rule gets a fresh rule id, so an equal id proves
	// the rule was not destroyed and recreated.
	reapplyID := ""
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             ossBucketReplicationCheckDestroy,
		Steps: []resource.TestStep{
			{
				// An empty incremental_delete_marker block must fail validation
				// instead of silently creating a rule without the element.
				// The CustomizeDiff rejects it at plan time (status stays an
				// Optional additive field), so the ForceNew replacement never
				// destroys the live rule before the error surfaces.
				Config:      hclOssBucketReplicationIncrementalDeleteMarkerEmpty(name),
				ExpectError: regexp.MustCompile(`(?s)Error running (pre-apply )?plan:.*status must be set to "Enabled" or "Disabled" when the incremental_delete_marker block is configured`),
			},
			{
				// Create-state assertions below are also satisfied by the
				// prior-state fallback in flattenReplicationRule; the Import
				// steps in this test (which do not ignore
				// incremental_delete_marker) verify the API actually echoes
				// the field.
				Config: hclOssBucketReplicationIncrementalDeleteMarker(name, "Enabled"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT,DELETE"),
					resource.TestCheckResourceAttr(resourceId, "destination.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-2"),
					// Compared against the destination bucket's own location so
					// the check does not depend on ALICLOUD_REGION being set.
					resource.TestCheckResourceAttrPair(resourceId, "destination.0.location", "alicloud_oss_bucket.bucket_dest", "location"),
					resource.TestCheckResourceAttr(resourceId, "sync_role", name+"-ramrole"),
					resource.TestCheckResourceAttr(resourceId, "encryption_configuration.#", "1"),
					resource.TestCheckResourceAttrSet(resourceId, "encryption_configuration.0.replica_kms_key_id"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
					resource.TestCheckResourceAttrSet(resourceId, "status"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						reapplyID = value
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// Verify the first successful Create before the separate
				// re-apply convergence check. The marker itself is not ignored.
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// Re-applying the same config must not recreate the rule:
				// GetBucketReplication does not echo sse_kms_encrypted_objects,
				// so a Read that zeroed the block in state would report a
				// perpetual difference and replace the rule on every apply. A
				// replacement would get a fresh rule id, so the unchanged id
				// proves the rule survived the second apply.
				Config: hclOssBucketReplicationIncrementalDeleteMarker(name, "Enabled"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Enabled"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if reapplyID == "" {
							return fmt.Errorf("previous step did not record the rule id")
						}
						if value != reapplyID {
							return fmt.Errorf("rule was recreated on re-apply: got %s, want %s", value, reapplyID)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// GetBucketReplication does not echo sse_kms_encrypted_objects,
				// so the block cannot be reconstructed from the rule list and
				// is re-read as empty during import.
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// Disabling while action still contains DELETE is rejected at
				// plan time, before a ForceNew replacement can delete the live
				// rule.
				Config:      hclOssBucketReplicationIncrementalDeleteMarkerWithAction(name, "Disabled", "PUT,DELETE"),
				ExpectError: regexp.MustCompile(`(?s)Error running (pre-apply )?plan:.*action must not contain "DELETE" when incremental_delete_marker\.status is "Disabled"`),
			},
			{
				// Disabling the element replaces the rule: OSS rejects a delete
				// marker replication disabled rule combined with the DELETE
				// action, so the replacement rule replicates PUTs only.
				Config: hclOssBucketReplicationIncrementalDeleteMarker(name, "Disabled"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-2"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Disabled"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// GetBucketReplication does not echo sse_kms_encrypted_objects,
				// so the block cannot be reconstructed from the rule list and
				// is re-read as empty during import.
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// Destroy the existing rule first: a computed status that is
				// unknown at plan time is only allowed for a fresh create, not
				// for replacing a live rule (see the plan-time rejection checks
				// below).
				Config:  hclOssBucketReplicationIncrementalDeleteMarker(name, "Disabled"),
				Destroy: true,
			},
			{
				// The status is a computed expression over the location of a
				// destination bucket that does not exist in the state yet
				// (every fixture resource is new in this step), so the status
				// is unknown at plan time: the plan allows this fresh create
				// and the value resolves to "Enabled" at apply time. The action
				// omits DELETE because an action containing DELETE requires a
				// known status at plan time.
				Config: hclOssBucketReplicationIncrementalDeleteMarkerComputed(name+"-ua", "Enabled"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-ua-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-ua-2"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// Destroy the computed-Enabled rule before creating the next
				// computed fixture: unknown status is rejected when replacing
				// an existing rule.
				Config:  hclOssBucketReplicationIncrementalDeleteMarkerComputed(name+"-ua", "Enabled"),
				Destroy: true,
			},
			{
				// The same deferred expression on another fresh fixture
				// resolves to "Disabled" at apply time: the rule is created
				// with PUTs only because a Disabled delete marker rule cannot
				// carry the DELETE action.
				Config: hclOssBucketReplicationIncrementalDeleteMarkerComputed(name+"-ub", "Disabled"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-ub-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT"),
					resource.TestCheckResourceAttr(resourceId, "destination.0.bucket", name+"-ub-2"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Disabled"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// A computed status that is unknown at plan time cannot be
				// combined with an action containing DELETE: the resolved
				// value could be Disabled, which OSS rejects and which would
				// otherwise destroy the live rule during a ForceNew replacement
				// before Create fails. It is also rejected because an existing
				// rule would be replaced.
				Config:      hclOssBucketReplicationIncrementalDeleteMarkerComputedWithAction(name+"-ud", "Enabled", "PUT,DELETE"),
				ExpectError: regexp.MustCompile(`(?s)Error running (pre-apply )?plan:.*incremental_delete_marker\.status must be known at plan time when replacing an existing rule or when action contains "DELETE" or is unknown`),
			},
			{
				// An unknown status that resolves to an illegal value ("oss")
				// must be rejected at plan time when an existing rule would be
				// replaced: otherwise Terraform destroys the live rule before
				// apply-time validation fails. The next Import step verifies
				// the previous rule is still present and unchanged.
				Config:      hclOssBucketReplicationIncrementalDeleteMarkerComputed(name+"-uc", "illegal"),
				ExpectError: regexp.MustCompile(`(?s)Error running (pre-apply )?plan:.*incremental_delete_marker\.status must be known at plan time when replacing an existing rule or when action contains "DELETE" or is unknown`),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// F-08 scenario A: an unknown dynamic source_selection_criteria
				// container must not bypass replacement safety. The computed
				// terraform_data output keeps for_each unknown until apply;
				// Import proves the previous rule survived the rejected plan.
				Config:      hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainer(name+"-uc", "source_selection_criteria"),
				ExpectError: regexp.MustCompile(`(?s)Error running (pre-apply )?plan:.*source_selection_criteria and incremental_delete_marker must be known at plan time when replacing an existing rule`),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// F-08 scenario B: the outer criteria is known, but its dynamic
				// incremental_delete_marker element is unknown until apply.
				Config:      hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainer(name+"-uc", "incremental_delete_marker"),
				ExpectError: regexp.MustCompile(`(?s)Error running (pre-apply )?plan:.*source_selection_criteria and incremental_delete_marker must be known at plan time when replacing an existing rule`),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// Remove the old rule before the fresh unknown-container controls.
				Config:  hclOssBucketReplicationIncrementalDeleteMarkerComputed(name+"-ub", "Disabled"),
				Destroy: true,
			},
			{
				// Fresh scenario A: the entire dynamic SSC is unknown at plan,
				// then resolves to a legal Enabled rule with PUT-only action.
				Config: hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainerFresh(name+"-fa", "source_selection_criteria"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-fa-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// Isolate fresh scenario B from the preceding managed rule.
				Config:  hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainerFresh(name+"-fa", "source_selection_criteria"),
				Destroy: true,
			},
			{
				// Fresh scenario B: only the dynamic marker container is unknown;
				// the outer criteria is static and the resolved rule is Enabled/PUT.
				Config: hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainerFresh(name+"-fb", "incremental_delete_marker"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "bucket", name+"-fb-1"),
					resource.TestCheckResourceAttr(resourceId, "action", "PUT"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Enabled"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
		},
	})
}

// TestAccAliCloudOssBucketReplicationDeleteMarkerDataPlane verifies the
// IncrementalDeleteMarker element against the OSS data plane: with the block
// omitted, a delete marker written on the versioned source bucket is replicated
// to the destination bucket; with the block set to Disabled, the regular object
// still replicates but the delete marker does not. OSS rejects status=Disabled
// combined with a DELETE action, so the negative step uses action=PUT; the
// absence of a marker there cannot by itself distinguish Disabled from the
// PUT-only action (the wire-level unit test
// TestUnitAliCloudOssBucketReplicationCreateSendsDisabledDeleteMarker asserts
// request payload carries IncrementalDeleteMarker=Disabled). The probe is a
// service-side sanity check within a fixed window; the IncrementalDeleteMarker
// element is not documented in the public OpenAPI.
func TestAccAliCloudOssBucketReplicationDeleteMarkerDataPlane(t *testing.T) {
	resourceId := "alicloud_oss_bucket_replication.test"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-bucket-repl-dm-%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             ossBucketReplicationCheckDestroy,
		Steps: []resource.TestStep{
			{
				// Block omitted: delete markers are replicated (service default).
				Config: hclOssBucketReplicationDeleteMarkerDataPlane(name, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.sse_kms_encrypted_objects.0.status", "Enabled"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.#", "0"),
					ossBucketReplicationDeleteMarkerProbe(name+"-1", name+"-2", fmt.Sprintf("dm-default-%d", rand), true),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				// Explicitly Disabled: objects keep replicating, delete markers do not.
				Config: hclOssBucketReplicationDeleteMarkerDataPlane(name, "Disabled"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Disabled"),
					ossBucketReplicationDeleteMarkerProbe(name+"-1", name+"-2", fmt.Sprintf("dm-disabled-%d", rand), false),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
		},
	})
}

// ossBucketReplicationDeleteMarkerProbe exercises delete marker replication
// through the OSS data plane: it uploads an object to the source bucket, waits
// for the object to appear on the destination bucket (the replication task
// starts a few minutes after the rule is created, so this wait also covers the
// task ramp-up), deletes the object on the source (with versioning enabled
// this writes a delete marker instead of removing the object) and then checks
// whether a matching delete marker shows up on the destination bucket.
// The object is uploaded with SSE-KMS so it passes the rule's
// sse_kms_encrypted_objects filter (only SSE-KMS encrypted objects replicate
// when that filter is Enabled).
func ossBucketReplicationDeleteMarkerProbe(srcBucket, dstBucket, key string, expectMarker bool) resource.TestCheckFunc {
	const (
		// The replication task only takes effect minutes after the rule is
		// created, so the ramp-up window stays generous.
		objectRampUp = 20 * time.Minute
		// The marker windows are measured after the object round-trip has
		// proven the channel live, but replication is asynchronous, so both
		// the positive and the negative observation windows stay generous.
		markerWindow = 10 * time.Minute
		// Writes made before the replication task is live are only covered by
		// historical object replication, which this rule disables, so the probe
		// rewrites the object periodically to keep a fresh incremental write
		// pending whenever the task activates.
		rePutEvery   = 2 * time.Minute
		pollInterval = 15 * time.Second
	)
	return func(s *terraform.State) error {
		clients := acctest.Provider.Meta().(*client.AliyunClient)
		raw, err := clients.WithOssClient(func(ossClient *ossSDK.Client) (interface{}, error) {
			return ossClient.Bucket(srcBucket)
		})
		if err != nil {
			return fmt.Errorf("error getting source bucket %s: %#v", srcBucket, err)
		}
		src := raw.(*ossSDK.Bucket)

		raw, err = clients.WithOssClient(func(ossClient *ossSDK.Client) (interface{}, error) {
			return ossClient.Bucket(dstBucket)
		})
		if err != nil {
			return fmt.Errorf("error getting destination bucket %s: %#v", dstBucket, err)
		}
		dst := raw.(*ossSDK.Bucket)

		if err := src.PutObject(key, strings.NewReader("delete marker replication probe"), ossSDK.ServerSideEncryption("KMS")); err != nil {
			return fmt.Errorf("error putting object %s to source bucket %s: %#v", key, srcBucket, err)
		}

		// Wait until the object reaches the destination bucket: this proves the
		// replication task is live before the marker is created on the source.
		// While waiting, keep rewriting the object so a fresh incremental write
		// is pending whenever the task activates; the source bucket is
		// versioned, so the rewrites only add versions on the source.
		deadline := time.Now().Add(objectRampUp)
		lastPut := time.Now()
		for {
			exists, err := dst.IsObjectExist(key)
			if err == nil && exists {
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("object %s was not replicated from %s to %s within %v, last error: %#v, replication progress: %s", key, srcBucket, dstBucket, objectRampUp, err, replicationProgressSnapshot(clients, s, srcBucket))
			}
			if time.Since(lastPut) >= rePutEvery {
				if err := src.PutObject(key, strings.NewReader("delete marker replication probe"), ossSDK.ServerSideEncryption("KMS")); err != nil {
					return fmt.Errorf("error rewriting object %s in source bucket %s: %#v", key, srcBucket, err)
				}
				lastPut = time.Now()
			}
			time.Sleep(pollInterval)
		}

		// Delete the object on the source: versioning is enabled there, so this
		// writes a delete marker instead of removing the object.
		if err := src.DeleteObject(key); err != nil {
			return fmt.Errorf("error deleting object %s on source bucket %s: %#v", key, srcBucket, err)
		}

		if expectMarker {
			// The marker must be replicated: poll until it appears.
			deadline = time.Now().Add(markerWindow)
			for {
				found, err := hasDeleteMarker(dst, key)
				if err == nil && found {
					return nil
				}
				if time.Now().After(deadline) {
					return fmt.Errorf("delete marker for %s was not replicated from %s to %s within %v, last error: %#v, replication progress: %s", key, srcBucket, dstBucket, markerWindow, err, replicationProgressSnapshot(clients, s, srcBucket))
				}
				time.Sleep(pollInterval)
			}
		}

		// The marker must NOT be replicated: watch the destination for the whole
		// bounded window and fail as soon as one appears.
		deadline = time.Now().Add(markerWindow)
		for {
			found, err := hasDeleteMarker(dst, key)
			if err == nil && found {
				return fmt.Errorf("delete marker for %s was replicated to %s although incremental delete marker replication is disabled", key, dstBucket)
			}
			if time.Now().After(deadline) {
				if err != nil {
					return fmt.Errorf("error listing object versions of %s while waiting for the marker window to elapse: %#v", dstBucket, err)
				}
				return nil
			}
			time.Sleep(pollInterval)
		}
	}
}

// ossReplicationProgress mirrors the XML shape the provider reads from
// GetBucketReplicationProgress, declared locally because this test file is an
// external test package and cannot use the provider's unexported structs.
type ossReplicationProgress struct {
	ID               string `xml:"Rule>ID"`
	HistoricalObject string `xml:"Rule>Progress>HistoricalObject"`
	NewObject        string `xml:"Rule>Progress>NewObject"`
}

// replicationProgressSnapshot reads the replication progress of the rule under
// test through GetBucketReplicationProgress so probe timeout messages carry the
// server-side view of the task: the NewObject timestamp shows when the task
// last replicated a new object, which distinguishes a task that has not gone
// live yet from one that is live but failing on the probe object.
func replicationProgressSnapshot(clients *client.AliyunClient, s *terraform.State, bucket string) string {
	rs, ok := s.RootModule().Resources["alicloud_oss_bucket_replication.test"]
	if !ok || rs.Primary == nil {
		return "replication state not found"
	}
	ruleId, ok := rs.Primary.Attributes["rule_id"]
	if !ok || ruleId == "" {
		return "rule id not found in state"
	}
	raw, err := clients.WithOssClient(func(ossClient *ossSDK.Client) (interface{}, error) {
		return ossClient.GetBucketReplicationProgress(bucket, ruleId)
	})
	if err != nil {
		return fmt.Sprintf("GetBucketReplicationProgress(%s, %s) error: %#v", bucket, ruleId, err)
	}
	var rp ossReplicationProgress
	if err := xml.Unmarshal([]byte(raw.(string)), &rp); err != nil {
		return fmt.Sprintf("unmarshaling replication progress of %s: %#v", bucket, err)
	}
	return fmt.Sprintf("rule %s, historical object progress %q, new object progress %q", rp.ID, rp.HistoricalObject, rp.NewObject)
}

// hasDeleteMarker reports whether the bucket holds a delete marker for key.
func hasDeleteMarker(bucket *ossSDK.Bucket, key string) (bool, error) {
	lor, err := bucket.ListObjectVersions(ossSDK.Prefix(key))
	if err != nil {
		return false, err
	}
	for _, marker := range lor.ObjectDeleteMarkers {
		if marker.Key == key {
			return true, nil
		}
	}
	return false, nil
}

func hclOssBucketReplicationIncrementalDeleteMarker(name string, deleteMarkerStatus string) string {
	// OSS rejects a delete marker replication disabled rule combined with the
	// DELETE action, so the Disabled rule replicates PUTs only.
	action := "PUT,DELETE"
	if deleteMarkerStatus == "Disabled" {
		action = "PUT"
	}
	return hclOssBucketReplicationIncrementalDeleteMarkerWithAction(name, deleteMarkerStatus, action)
}

func hclOssBucketReplicationIncrementalDeleteMarkerWithAction(name string, deleteMarkerStatus string, action string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_oss_bucket_replication" "test" {
  destination {
    bucket   = local.bucket_dest
    location = local.location
  }

  sync_role = local.role_name
  action    = "%[3]s"

  encryption_configuration {
    replica_kms_key_id = local.kms_key_id
  }

  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Enabled"
    }

    incremental_delete_marker {
      status = "%[2]s"
    }
  }

  bucket                        = local.bucket_src
  historical_object_replication = "disabled"
}`, hclOssBucketReplicationTemplate(name, true), deleteMarkerStatus, action)
}

func hclOssBucketReplicationIncrementalDeleteMarkerEmpty(name string) string {
	return fmt.Sprintf(`
%[1]s

resource "alicloud_oss_bucket_replication" "test" {
  destination {
    bucket   = local.bucket_dest
    location = local.location
  }

  sync_role = local.role_name
  action    = "PUT,DELETE"

  encryption_configuration {
    replica_kms_key_id = local.kms_key_id
  }

  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Enabled"
    }

    incremental_delete_marker {}
  }

  bucket                        = local.bucket_src
  historical_object_replication = "disabled"
}`, hclOssBucketReplicationTemplate(name, true))
}

// hclOssBucketReplicationIncrementalDeleteMarkerComputed renders the rule
// with a status computed from the destination bucket's location, under a
// dedicated fixtureName so every resource in the rendered config is new to
// the state: the destination bucket is created in the same apply, its
// location is unknown at plan time, and so is the status expression.
// resolvedStatus selects what the expression resolves to once the location
// is known: "Enabled", "Disabled" (a Disabled rule replicates PUTs only) or
// an illegal value, which is rejected at apply time — after the value
// resolves, before the rule is sent to OSS.
func hclOssBucketReplicationIncrementalDeleteMarkerComputed(fixtureName string, resolvedStatus string) string {
	return hclOssBucketReplicationIncrementalDeleteMarkerComputedWithAction(fixtureName, resolvedStatus, "PUT")
}

func hclOssBucketReplicationIncrementalDeleteMarkerComputedWithAction(fixtureName string, resolvedStatus string, action string) string {
	statusExpr := `substr(alicloud_oss_bucket.bucket_dest.location, 0, 3)`
	switch resolvedStatus {
	case "Enabled":
		statusExpr += ` == "oss" ? "Enabled" : "Disabled"`
	case "Disabled":
		statusExpr += ` == "oss" ? "Disabled" : "Enabled"`
	default:
		// The raw location prefix (e.g. "oss") resolves to an illegal status
		// at apply time; the resolved value is rejected before the rule is
		// sent to OSS.
	}
	return fmt.Sprintf(`
%[1]s

resource "alicloud_oss_bucket_replication" "test" {
  destination {
    bucket   = local.bucket_dest
    location = local.location
  }

  sync_role = local.role_name
  action    = "%[3]s"

  encryption_configuration {
    replica_kms_key_id = local.kms_key_id
  }

  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Enabled"
    }

    incremental_delete_marker {
      status = %[2]s
    }
  }

  bucket                        = local.bucket_src
  historical_object_replication = "disabled"
}`, hclOssBucketReplicationTemplate(fixtureName, true), statusExpr, action)
}

func hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainer(fixtureName string, unknownContainer string) string {
	return hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainerWithRule(fixtureName, unknownContainer, "Disabled", "PUT,DELETE")
}

func hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainerFresh(fixtureName string, unknownContainer string) string {
	return hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainerWithRule(fixtureName, unknownContainer, "Enabled", "PUT")
}

func hclOssBucketReplicationIncrementalDeleteMarkerUnknownContainerWithRule(fixtureName string, unknownContainer string, status string, action string) string {
	criteriaBlock := fmt.Sprintf(`
  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Enabled"
    }

    dynamic "incremental_delete_marker" {
      for_each = terraform_data.unknown_trigger.output
      content {
        status = %q
      }
    }
  }`, status)
	if unknownContainer == "source_selection_criteria" {
		criteriaBlock = fmt.Sprintf(`
  dynamic "source_selection_criteria" {
    for_each = terraform_data.unknown_trigger.output
    content {
      sse_kms_encrypted_objects {
        status = "Enabled"
      }

      incremental_delete_marker {
        status = %q
      }
    }
  }`, status)
	}
	return fmt.Sprintf(`
%[1]s

resource "terraform_data" "unknown_trigger" {
  input = ["unknown"]
}

resource "alicloud_oss_bucket_replication" "test" {
  destination {
    bucket   = local.bucket_dest
    location = local.location
  }

  sync_role = local.role_name
  action    = "%[3]s"

  encryption_configuration {
    replica_kms_key_id = local.kms_key_id
  }
%[2]s

  bucket                        = local.bucket_src
  historical_object_replication = "disabled"
}`, hclOssBucketReplicationTemplate(fixtureName, true), criteriaBlock, action)
}

func hclOssBucketReplicationDeleteMarkerDataPlane(name string, deleteMarkerStatus string) string {
	deleteMarkerBlock := ""
	if deleteMarkerStatus != "" {
		deleteMarkerBlock = fmt.Sprintf(`
    incremental_delete_marker {
      status = "%s"
    }`, deleteMarkerStatus)
	}
	action := "PUT,DELETE"
	if deleteMarkerStatus == "Disabled" {
		// A delete marker replication disabled rule cannot carry the DELETE action.
		action = "PUT"
	}
	return fmt.Sprintf(`
%[1]s

resource "alicloud_oss_bucket_replication" "test" {
  destination {
    bucket   = local.bucket_dest
    location = local.location
  }

  sync_role = local.role_name
  action    = "%[3]s"

  encryption_configuration {
    replica_kms_key_id = local.kms_key_id
  }

  source_selection_criteria {
    sse_kms_encrypted_objects {
      status = "Enabled"
    }%[2]s
  }

  bucket                        = local.bucket_src
  historical_object_replication = "disabled"
}`, hclOssBucketReplicationTemplate(name, true), deleteMarkerBlock, action)
}

// ---------------------------------------------------------------------------
// Unit (no-cloud) regression tests for the create waiter: create must wait
// for the new rule through GetBucketReplication without the separate
// GetBucketReplicationProgress permission, tolerate the eventually
// consistent rule list, and populate state from the observed rule.
// ---------------------------------------------------------------------------

const (
	ossReplicationUnitTestBucket = "unit-test-bucket-replication"
	ossReplicationUnitTestRuleID = "unit-test-rule-id"

	ossReplicationUnitTestRuleListXML = `<ReplicationConfiguration>
	<Rule>
		<ID>unit-test-rule-id</ID>
		<Action>PUT,DELETE</Action>
		<Destination>
			<Bucket>unit-test-dest-bucket</Bucket>
			<Location>oss-cn-hangzhou</Location>
		</Destination>
		<HistoricalObjectReplication>enabled</HistoricalObjectReplication>
		<Status>doing</Status>
		<SyncRole>unit-test-sync-role</SyncRole>
		<SourceSelectionCriteria>
			<IncrementalDeleteMarker>
				<Status>Enabled</Status>
			</IncrementalDeleteMarker>
		</SourceSelectionCriteria>
	</Rule>
</ReplicationConfiguration>`

	ossReplicationUnitTestOtherRuleListXML = `<ReplicationConfiguration>
	<Rule>
		<ID>unit-test-other-rule-id</ID>
		<Action>PUT</Action>
		<Destination>
			<Bucket>unit-test-dest-bucket</Bucket>
			<Location>oss-cn-hangzhou</Location>
		</Destination>
	</Rule>
</ReplicationConfiguration>`

	ossReplicationUnitTestRuleListTransferTypeXML = `<ReplicationConfiguration>
	<Rule>
		<ID>unit-test-rule-id</ID>
		<Action>PUT,DELETE</Action>
		<Destination>
			<Bucket>unit-test-dest-bucket</Bucket>
			<Location>oss-cn-hangzhou</Location>
			<TransferType>external</TransferType>
		</Destination>
		<HistoricalObjectReplication>enabled</HistoricalObjectReplication>
		<Status>doing</Status>
		<SyncRole>unit-test-sync-role</SyncRole>
		<SourceSelectionCriteria>
			<IncrementalDeleteMarker>
				<Status>Enabled</Status>
			</IncrementalDeleteMarker>
		</SourceSelectionCriteria>
	</Rule>
</ReplicationConfiguration>`

	ossReplicationUnitTestProgressXML = `<ReplicationProgress>
	<Rule>
		<ID>unit-test-rule-id</ID>
		<Progress>
			<HistoricalObject>done</HistoricalObject>
			<NewObject>doing</NewObject>
		</Progress>
	</Rule>
</ReplicationProgress>`
)

// ossReplicationUnitTestClient returns a client with fake credentials and a
// pre-cached OSS endpoint. No request ever leaves the process: the tests
// below patch the SDK transport, so endpoint resolution and signing stay
// offline.
func ossReplicationUnitTestClient(t *testing.T) *client.AliyunClient {
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-key").
		SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("building fake credential: %v", err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("oss", "oss-cn-hangzhou.test-endpoint.example.com")
	config := &config.Config{
		AccessKey:            "test-key",
		SecretKey:            "test-secret",
		Credential:           credential,
		RegionId:             "cn-hangzhou",
		AccountType:          "test",
		Protocol:             "http",
		Endpoints:            endpoints,
		SignVersion:          new(sync.Map),
		SkipRegionValidation: true,
	}
	meta, err := client.NewClient(config)
	if err != nil {
		t.Fatalf("building fake client: %v", err)
	}
	return meta
}

// ossReplicationUnitTestData returns resource data for a create that
// configures the incremental delete marker, matching the Apply-time
// validation in the resource.
func ossReplicationUnitTestData(t *testing.T) *schema.ResourceData {
	d, err := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Schema).Data(nil, nil)
	if err != nil {
		t.Fatalf("building resource data: %v", err)
	}
	d.MarkNewResource()
	if err := d.Set("bucket", ossReplicationUnitTestBucket); err != nil {
		t.Fatalf("setting bucket: %v", err)
	}
	if err := d.Set("action", "PUT,DELETE"); err != nil {
		t.Fatalf("setting action: %v", err)
	}
	if err := d.Set("destination", []interface{}{map[string]interface{}{"bucket": "unit-test-dest-bucket", "location": "oss-cn-hangzhou"}}); err != nil {
		t.Fatalf("setting destination: %v", err)
	}
	if err := d.Set("historical_object_replication", "enabled"); err != nil {
		t.Fatalf("setting historical_object_replication: %v", err)
	}
	if err := d.Set("sync_role", "unit-test-sync-role"); err != nil {
		t.Fatalf("setting sync_role: %v", err)
	}
	if err := d.Set("source_selection_criteria", []interface{}{map[string]interface{}{"incremental_delete_marker": []interface{}{map[string]interface{}{"status": "Enabled"}}}}); err != nil {
		t.Fatalf("setting source_selection_criteria: %v", err)
	}
	return d
}

// ossReplicationUnitReadData returns resource data for a Read against the
// unit-test rule, seeded with a prior destination block that stands in for
// the state left by the previous apply (or, with nil, for an import that
// starts from an empty state).
func ossReplicationUnitReadData(t *testing.T, destination []interface{}) *schema.ResourceData {
	d, err := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Schema).Data(nil, nil)
	if err != nil {
		t.Fatalf("building resource data: %v", err)
	}
	d.SetId(ossReplicationUnitTestBucket + ":" + ossReplicationUnitTestRuleID)
	if err := d.Set("bucket", ossReplicationUnitTestBucket); err != nil {
		t.Fatalf("setting bucket: %v", err)
	}
	if destination != nil {
		if err := d.Set("destination", destination); err != nil {
			t.Fatalf("setting destination: %v", err)
		}
	}
	return d
}

// ossUnitHasSubResource reports whether the raw params carry a
// sub-resource key; OSS sets the value to nil, so a plain lookup cannot
// tell present from absent.
func ossUnitHasSubResource(params map[string]interface{}, key string) bool {
	_, ok := params[key]
	return ok
}

// ossUnitXMLResponse builds the SDK response the real client code parses.
func ossUnitXMLResponse(statusCode int, body string, header map[string]string) *ossSDK.Response {
	httpHeader := make(http.Header)
	for key, value := range header {
		httpHeader.Set(key, value)
	}
	return &ossSDK.Response{
		StatusCode: statusCode,
		Headers:    httpHeader,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// ossUnitServiceError builds the error value errs.IsExpectedErrors matches.
func ossUnitServiceError(code string, statusCode int) error {
	return ossSDK.ServiceError{
		Code:       code,
		Message:    code,
		StatusCode: statusCode,
	}
}

// ossUnitPatchOssTransport replaces the SDK transport with handle, which
// routes on the raw request params. Patching Conn.DoWithContext — rather
// than the replication methods or Conn.Do — keeps every caller above it on
// its real code path, including the response-header capture in client.do
// that Create reads the new rule id from.
func ossUnitPatchOssTransport(handle func(method string, params map[string]interface{}) (*ossSDK.Response, error)) *gomonkey.Patches {
	return gomonkey.ApplyMethod(reflect.TypeOf(ossSDK.Conn{}), "DoWithContext",
		func(_ ossSDK.Conn, _ context.Context, method, _, _ string, params map[string]interface{}, _ map[string]string, _ io.Reader, _ uint64, _ ossSDK.ProgressListener) (*ossSDK.Response, error) {
			return handle(method, params)
		})
}

// TestUnitAliCloudOssBucketReplicationCreateProgressDenied covers a
// principal that may put rules and read the rule list but always gets 403
// from GetBucketReplicationProgress: create must still succeed, keep the
// id, and populate state from the observed rule while progress stays empty.
func TestUnitAliCloudOssBucketReplicationCreateProgressDenied(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d := ossReplicationUnitTestData(t)

	progressCalls := 0
	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "POST" && params["comp"] == "add":
			return ossUnitXMLResponse(http.StatusOK, "", map[string]string{"x-oss-replication-rule-id": ossReplicationUnitTestRuleID}), nil
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			progressCalls++
			return nil, ossUnitServiceError("AccessDenied", http.StatusForbidden)
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Create(d, client); err != nil {
		t.Fatalf("create failed while progress is denied: %v", err)
	}
	if got, want := d.Id(), ossReplicationUnitTestBucket+":"+ossReplicationUnitTestRuleID; got != want {
		t.Fatalf("id: got %q, want %q", got, want)
	}
	if got := d.Get("rule_id").(string); got != ossReplicationUnitTestRuleID {
		t.Fatalf("rule_id: got %q, want %q", got, ossReplicationUnitTestRuleID)
	}
	if got := d.Get("status").(string); got != "doing" {
		t.Fatalf("status: got %q, want %q", got, "doing")
	}
	if got := d.Get("bucket").(string); got != ossReplicationUnitTestBucket {
		t.Fatalf("bucket: got %q, want %q", got, ossReplicationUnitTestBucket)
	}
	destination := d.Get("destination").([]interface{})
	if len(destination) != 1 {
		t.Fatalf("destination: got %d blocks, want 1", len(destination))
	}
	if got := destination[0].(map[string]interface{})["bucket"].(string); got != "unit-test-dest-bucket" {
		t.Fatalf("destination bucket: got %q, want %q", got, "unit-test-dest-bucket")
	}
	if progressCalls == 0 {
		t.Fatalf("progress was never requested, so the denial scenario is not exercised")
	}
	if got := d.Get("progress").([]interface{}); len(got) != 0 {
		t.Fatalf("progress: got %d blocks, want 0 while progress is denied", len(got))
	}
}

// TestUnitAliCloudOssBucketReplicationReadKeepsUnechoedSourceSelectionCriteria
// covers refresh against a rule created with both
// incremental_delete_marker and sse_kms_encrypted_objects when
// GetBucketReplication echoes only the marker: the unechoed
// sse_kms_encrypted_objects block must stay in state so the next plan does
// not report a difference that forces recreation, while the echoed marker
// is written as observed.
func TestUnitAliCloudOssBucketReplicationReadKeepsUnechoedSourceSelectionCriteria(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d, err := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Schema).Data(nil, nil)
	if err != nil {
		t.Fatalf("building resource data: %v", err)
	}
	d.SetId(ossReplicationUnitTestBucket + ":" + ossReplicationUnitTestRuleID)
	if err := d.Set("bucket", ossReplicationUnitTestBucket); err != nil {
		t.Fatalf("setting bucket: %v", err)
	}
	// The state of the previous apply, when the rule was created with both
	// sub-blocks configured.
	if err := d.Set("source_selection_criteria", []interface{}{map[string]interface{}{
		"sse_kms_encrypted_objects": []interface{}{map[string]interface{}{"status": "Enabled"}},
		"incremental_delete_marker": []interface{}{map[string]interface{}{"status": "Enabled"}},
	}}); err != nil {
		t.Fatalf("setting source_selection_criteria: %v", err)
	}

	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Read(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if got, want := d.Id(), ossReplicationUnitTestBucket+":"+ossReplicationUnitTestRuleID; got != want {
		t.Fatalf("id: got %q, want %q", got, want)
	}
	criteria := d.Get("source_selection_criteria").([]interface{})
	if len(criteria) != 1 {
		t.Fatalf("source_selection_criteria: got %d blocks, want 1", len(criteria))
	}
	markers, ok := criteria[0].(map[string]interface{})["incremental_delete_marker"].([]interface{})
	if !ok || len(markers) != 1 {
		t.Fatalf("incremental_delete_marker: got %v, want 1 echoed block", criteria[0].(map[string]interface{})["incremental_delete_marker"])
	}
	if got := markers[0].(map[string]interface{})["status"].(string); got != "Enabled" {
		t.Fatalf("incremental_delete_marker status: got %q, want %q", got, "Enabled")
	}
	sseKms, ok := criteria[0].(map[string]interface{})["sse_kms_encrypted_objects"].([]interface{})
	if !ok || len(sseKms) != 1 {
		t.Fatalf("sse_kms_encrypted_objects: got %v, want 1 block kept from state", criteria[0].(map[string]interface{})["sse_kms_encrypted_objects"])
	}
	if got := sseKms[0].(map[string]interface{})["status"].(string); got != "Enabled" {
		t.Fatalf("sse_kms_encrypted_objects status: got %q, want %q kept from state", got, "Enabled")
	}
}

// TestUnitAliCloudOssBucketReplicationReadKeepsUnechoedTransferType covers
// refresh against a rule written with destination.transfer_type when
// GetBucketReplication does not echo the field: the transfer type must stay
// in state for the same destination bucket so the next plan does not report
// a difference that forces recreation, while the echoed bucket and location
// are written as observed.
func TestUnitAliCloudOssBucketReplicationReadKeepsUnechoedTransferType(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	// The state of the previous apply, when the rule was created with
	// transfer_type = "internal".
	d := ossReplicationUnitReadData(t, []interface{}{map[string]interface{}{
		"bucket":        "unit-test-dest-bucket",
		"location":      "oss-cn-hangzhou",
		"transfer_type": "internal",
	}})

	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Read(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if got, want := d.Id(), ossReplicationUnitTestBucket+":"+ossReplicationUnitTestRuleID; got != want {
		t.Fatalf("id: got %q, want %q", got, want)
	}
	destination := d.Get("destination").([]interface{})
	if len(destination) != 1 {
		t.Fatalf("destination: got %d blocks, want 1", len(destination))
	}
	if got := destination[0].(map[string]interface{})["bucket"].(string); got != "unit-test-dest-bucket" {
		t.Fatalf("destination bucket: got %q, want %q", got, "unit-test-dest-bucket")
	}
	if got := destination[0].(map[string]interface{})["location"].(string); got != "oss-cn-hangzhou" {
		t.Fatalf("destination location: got %q, want %q", got, "oss-cn-hangzhou")
	}
	if got := destination[0].(map[string]interface{})["transfer_type"].(string); got != "internal" {
		t.Fatalf("destination transfer_type: got %q, want %q kept from state", got, "internal")
	}
}

// TestUnitAliCloudOssBucketReplicationReadEchoedTransferTypeWins covers
// refresh when GetBucketReplication does echo the transfer type: the echoed
// value must overwrite the value in state, so a change on the cloud side is
// still detected instead of being masked by the preserved value.
func TestUnitAliCloudOssBucketReplicationReadEchoedTransferTypeWins(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d := ossReplicationUnitReadData(t, []interface{}{map[string]interface{}{
		"bucket":        "unit-test-dest-bucket",
		"location":      "oss-cn-hangzhou",
		"transfer_type": "internal",
	}})

	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListTransferTypeXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Read(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	destination := d.Get("destination").([]interface{})
	if len(destination) != 1 {
		t.Fatalf("destination: got %d blocks, want 1", len(destination))
	}
	if got := destination[0].(map[string]interface{})["transfer_type"].(string); got != "external" {
		t.Fatalf("destination transfer_type: got %q, want %q echoed by the cloud", got, "external")
	}
}

// TestUnitAliCloudOssBucketReplicationReadTransferTypeEmptyAfterImport
// covers import: the state starts empty, GetBucketReplication does not echo
// the transfer type, and the read must leave it empty instead of inventing
// a value — the field cannot be reconstructed from the rule list.
func TestUnitAliCloudOssBucketReplicationReadTransferTypeEmptyAfterImport(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d := ossReplicationUnitReadData(t, nil)

	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Read(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	destination := d.Get("destination").([]interface{})
	if len(destination) != 1 {
		t.Fatalf("destination: got %d blocks, want 1", len(destination))
	}
	if got := destination[0].(map[string]interface{})["bucket"].(string); got != "unit-test-dest-bucket" {
		t.Fatalf("destination bucket: got %q, want %q", got, "unit-test-dest-bucket")
	}
	if got, _ := destination[0].(map[string]interface{})["transfer_type"].(string); got != "" {
		t.Fatalf("destination transfer_type: got %q, want empty for an import with nothing to preserve", got)
	}
}

// TestUnitAliCloudOssBucketReplicationReadDropsTransferTypeForOtherDestination
// covers the guard of the preservation: the rule targets a different
// destination bucket than the one in state, so the prior transfer type is
// stale and must not be carried over to the new destination.
func TestUnitAliCloudOssBucketReplicationReadDropsTransferTypeForOtherDestination(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d := ossReplicationUnitReadData(t, []interface{}{map[string]interface{}{
		"bucket":        "unit-test-other-dest-bucket",
		"location":      "oss-cn-hangzhou",
		"transfer_type": "internal",
	}})

	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Read(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	destination := d.Get("destination").([]interface{})
	if len(destination) != 1 {
		t.Fatalf("destination: got %d blocks, want 1", len(destination))
	}
	if got := destination[0].(map[string]interface{})["bucket"].(string); got != "unit-test-dest-bucket" {
		t.Fatalf("destination bucket: got %q, want the echoed bucket to win over the stale one", got)
	}
	if got, _ := destination[0].(map[string]interface{})["transfer_type"].(string); got != "" {
		t.Fatalf("destination transfer_type: got %q, want empty when the rule targets a different destination bucket", got)
	}
}

// TestUnitAliCloudOssBucketReplicationCreateRuleDelayedVisibility covers
// the eventually consistent rule list right after PutBucketReplication:
// GetBucketReplication first reports NoSuchReplicationConfiguration, then
// a list without the created rule, and only then the rule itself. Create
// must keep polling the list for the exact id and populate state from the
// observed rule, with progress still fetched when permitted.
func TestUnitAliCloudOssBucketReplicationCreateRuleDelayedVisibility(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d := ossReplicationUnitTestData(t)

	listCalls := 0
	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "POST" && params["comp"] == "add":
			return ossUnitXMLResponse(http.StatusOK, "", map[string]string{"x-oss-replication-rule-id": ossReplicationUnitTestRuleID}), nil
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			listCalls++
			switch listCalls {
			case 1:
				// The replication configuration is not visible yet.
				return nil, ossUnitServiceError("NoSuchReplicationConfiguration", http.StatusNotFound)
			case 2:
				// The list is visible, but the created rule is missing.
				return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestOtherRuleListXML, nil), nil
			}
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Create(d, client); err != nil {
		t.Fatalf("create failed while the rule list is delayed: %v", err)
	}
	if listCalls < 3 {
		t.Fatalf("rule list was polled %d times, want at least 3 (invisible, foreign rule, created rule)", listCalls)
	}
	if got, want := d.Id(), ossReplicationUnitTestBucket+":"+ossReplicationUnitTestRuleID; got != want {
		t.Fatalf("id: got %q, want %q", got, want)
	}
	if got := d.Get("rule_id").(string); got != ossReplicationUnitTestRuleID {
		t.Fatalf("rule_id: got %q, want %q", got, ossReplicationUnitTestRuleID)
	}
	if got := d.Get("status").(string); got != "doing" {
		t.Fatalf("status: got %q, want %q", got, "doing")
	}
	criteria := d.Get("source_selection_criteria").([]interface{})
	if len(criteria) != 1 {
		t.Fatalf("source_selection_criteria: got %d blocks, want 1", len(criteria))
	}
	markers := criteria[0].(map[string]interface{})["incremental_delete_marker"].([]interface{})
	if len(markers) != 1 {
		t.Fatalf("incremental_delete_marker: got %d blocks, want 1", len(markers))
	}
	if got := markers[0].(map[string]interface{})["status"].(string); got != "Enabled" {
		t.Fatalf("incremental_delete_marker status: got %q, want %q", got, "Enabled")
	}
	progress := d.Get("progress").([]interface{})
	if len(progress) != 1 {
		t.Fatalf("progress: got %d blocks, want 1 when progress is permitted", len(progress))
	}
	if got := progress[0].(map[string]interface{})["historical_object"].(string); got != "done" {
		t.Fatalf("progress historical_object: got %q, want %q", got, "done")
	}
}

const ossReplicationUnitTestDisabledRuleListXML = `<ReplicationConfiguration>
	<Rule>
		<ID>unit-test-rule-id</ID>
		<Action>PUT</Action>
		<Destination>
			<Bucket>unit-test-dest-bucket</Bucket>
			<Location>oss-cn-hangzhou</Location>
		</Destination>
		<HistoricalObjectReplication>enabled</HistoricalObjectReplication>
		<Status>doing</Status>
		<SyncRole>unit-test-sync-role</SyncRole>
		<SourceSelectionCriteria>
			<IncrementalDeleteMarker>
				<Status>Disabled</Status>
			</IncrementalDeleteMarker>
		</SourceSelectionCriteria>
	</Rule>
</ReplicationConfiguration>`

// ossUnitPatchOssTransportWithBody mirrors ossUnitPatchOssTransport while also
// exposing the serialized request body, so a test can assert the wire payload.
func ossUnitPatchOssTransportWithBody(handle func(method string, params map[string]interface{}, body []byte) (*ossSDK.Response, error)) *gomonkey.Patches {
	return gomonkey.ApplyMethod(reflect.TypeOf(ossSDK.Conn{}), "DoWithContext",
		func(_ ossSDK.Conn, _ context.Context, method, _, _ string, params map[string]interface{}, _ map[string]string, body io.Reader, _ uint64, _ ossSDK.ProgressListener) (*ossSDK.Response, error) {
			var payload []byte
			if body != nil {
				var err error
				payload, err = io.ReadAll(body)
				if err != nil {
					return nil, err
				}
			}
			return handle(method, params, payload)
		})
}

// TestUnitAliCloudOssBucketReplicationCreateSendsDisabledDeleteMarker covers
// the wire payload for incremental_delete_marker status Disabled: the
// Disabled value must be sent to PutBucketReplication explicitly, so the
// negative data-plane probe cannot pass solely because DELETE is omitted from
// action.
func TestUnitAliCloudOssBucketReplicationCreateSendsDisabledDeleteMarker(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d := ossReplicationUnitTestData(t)
	if err := d.Set("action", "PUT"); err != nil {
		t.Fatalf("setting action: %v", err)
	}
	if err := d.Set("source_selection_criteria", []interface{}{map[string]interface{}{
		"incremental_delete_marker": []interface{}{map[string]interface{}{"status": "Disabled"}},
	}}); err != nil {
		t.Fatalf("setting source_selection_criteria: %v", err)
	}

	var putBody string
	patches := ossUnitPatchOssTransportWithBody(func(method string, params map[string]interface{}, body []byte) (*ossSDK.Response, error) {
		switch {
		case method == "POST" && params["comp"] == "add":
			putBody = string(body)
			return ossUnitXMLResponse(http.StatusOK, "", map[string]string{"x-oss-replication-rule-id": ossReplicationUnitTestRuleID}), nil
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestDisabledRuleListXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Create(d, client); err != nil {
		t.Fatalf("create failed for Disabled delete marker rule: %v", err)
	}
	if !strings.Contains(putBody, "<Action>PUT</Action>") {
		t.Fatalf("PutBucketReplication body missing action PUT: %s", putBody)
	}
	if !strings.Contains(putBody, "<IncrementalDeleteMarker><Status>Disabled</Status></IncrementalDeleteMarker>") {
		t.Fatalf("PutBucketReplication body missing Disabled incremental delete marker: %s", putBody)
	}
	if got := d.Get("action").(string); got != "PUT" {
		t.Fatalf("action: got %q, want %q", got, "PUT")
	}
	criteria := d.Get("source_selection_criteria").([]interface{})
	if len(criteria) != 1 {
		t.Fatalf("source_selection_criteria: got %d blocks, want 1", len(criteria))
	}
	markers, ok := criteria[0].(map[string]interface{})["incremental_delete_marker"].([]interface{})
	if !ok || len(markers) != 1 {
		t.Fatalf("incremental_delete_marker: got %v, want 1 block", criteria[0].(map[string]interface{})["incremental_delete_marker"])
	}
	if got := markers[0].(map[string]interface{})["status"].(string); got != "Disabled" {
		t.Fatalf("incremental_delete_marker status: got %q, want %q", got, "Disabled")
	}
}

// TestUnitAliCloudOssBucketReplicationCreateRejectsDisabledDeleteAction covers
// the apply-time guard for status Disabled combined with an action containing
// DELETE, ALL, or an omitted action (which defaults to ALL in OSS): Create must
// reject the rule before any OSS request is sent.
func TestUnitAliCloudOssBucketReplicationCreateRejectsDisabledDeleteAction(t *testing.T) {
	for _, action := range []string{"PUT,DELETE", "ALL", ""} {
		action := action
		t.Run("action_"+action, func(t *testing.T) {
			client := ossReplicationUnitTestClient(t)
			d := ossReplicationUnitTestData(t)
			if err := d.Set("action", action); err != nil {
				t.Fatalf("setting action: %v", err)
			}
			if err := d.Set("source_selection_criteria", []interface{}{map[string]interface{}{
				"incremental_delete_marker": []interface{}{map[string]interface{}{"status": "Disabled"}},
			}}); err != nil {
				t.Fatalf("setting source_selection_criteria: %v", err)
			}

			calls := 0
			patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
				calls++
				return nil, ossUnitServiceError("UnexpectedOSSRequest", http.StatusInternalServerError)
			})
			defer patches.Reset()

			err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Create(d, client)
			if err == nil || !strings.Contains(err.Error(), `action must not contain "DELETE" when incremental_delete_marker.status is "Disabled"`) {
				t.Fatalf("create error: got %v, want disabled/DELETE rejection", err)
			}
			if calls != 0 {
				t.Fatalf("Create issued %d OSS requests before rejecting the invalid rule", calls)
			}
		})
	}
}

// TestUnitAliCloudOssBucketReplicationCreateWithoutRuleIdHeader covers the
// fallback path where PutBucketReplication succeeds without the
// x-oss-replication-rule-id response header: Create must recover the rule id
// from the rule list before setting the resource id.
func TestUnitAliCloudOssBucketReplicationCreateWithoutRuleIdHeader(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d := ossReplicationUnitTestData(t)

	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "POST" && params["comp"] == "add":
			return ossUnitXMLResponse(http.StatusOK, "", nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Create(d, client); err != nil {
		t.Fatalf("create failed without rule-id header: %v", err)
	}
	if got, want := d.Id(), ossReplicationUnitTestBucket+":"+ossReplicationUnitTestRuleID; got != want {
		t.Fatalf("id: got %q, want %q", got, want)
	}
}

const ossReplicationUnitTestRuleListSSEOnlyXML = `<ReplicationConfiguration>
	<Rule>
		<ID>unit-test-rule-id</ID>
		<Action>PUT,DELETE</Action>
		<Destination>
			<Bucket>unit-test-dest-bucket</Bucket>
			<Location>oss-cn-hangzhou</Location>
		</Destination>
		<HistoricalObjectReplication>enabled</HistoricalObjectReplication>
		<Status>doing</Status>
		<SyncRole>unit-test-sync-role</SyncRole>
		<SourceSelectionCriteria>
			<SseKmsEncryptedObjects>
				<Status>Enabled</Status>
			</SseKmsEncryptedObjects>
		</SourceSelectionCriteria>
	</Rule>
</ReplicationConfiguration>`

// TestUnitAliCloudOssBucketReplicationReadKeepsPriorIncrementalDeleteMarkerWhenUnechoed
// covers the prior-state fallback for incremental_delete_marker: when the
// service response carries SourceSelectionCriteria (and its SSE sub-block) but
// omits IncrementalDeleteMarker, the marker from the existing state is kept
// instead of being silently zeroed, while the echoed SSE status still wins.
func TestUnitAliCloudOssBucketReplicationReadKeepsPriorIncrementalDeleteMarkerWhenUnechoed(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d, err := schema.InternalMap(acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Schema).Data(nil, nil)
	if err != nil {
		t.Fatalf("building resource data: %v", err)
	}
	d.SetId(ossReplicationUnitTestBucket + ":" + ossReplicationUnitTestRuleID)
	if err := d.Set("bucket", ossReplicationUnitTestBucket); err != nil {
		t.Fatalf("setting bucket: %v", err)
	}
	if err := d.Set("source_selection_criteria", []interface{}{map[string]interface{}{
		"sse_kms_encrypted_objects": []interface{}{map[string]interface{}{"status": "Disabled"}},
		"incremental_delete_marker": []interface{}{map[string]interface{}{"status": "Disabled"}},
	}}); err != nil {
		t.Fatalf("setting source_selection_criteria: %v", err)
	}

	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListSSEOnlyXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Read(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	criteria := d.Get("source_selection_criteria").([]interface{})
	if len(criteria) != 1 {
		t.Fatalf("source_selection_criteria: got %d blocks, want 1", len(criteria))
	}
	sse, ok := criteria[0].(map[string]interface{})["sse_kms_encrypted_objects"].([]interface{})
	if !ok || len(sse) != 1 || sse[0].(map[string]interface{})["status"].(string) != "Enabled" {
		t.Fatalf("sse_kms_encrypted_objects: got %v, want echoed Enabled", criteria[0].(map[string]interface{})["sse_kms_encrypted_objects"])
	}
	markers, ok := criteria[0].(map[string]interface{})["incremental_delete_marker"].([]interface{})
	if !ok || len(markers) != 1 {
		t.Fatalf("incremental_delete_marker: got %v, want prior block kept", criteria[0].(map[string]interface{})["incremental_delete_marker"])
	}
	if got := markers[0].(map[string]interface{})["status"].(string); got != "Disabled" {
		t.Fatalf("incremental_delete_marker status: got %q, want prior %q", got, "Disabled")
	}
}

// TestUnitAliCloudOssBucketReplicationReadMissingMarkerWithEmptyPrior covers
// the import-like empty prior state: when the service omits
// IncrementalDeleteMarker, no marker block is synthesized.
func TestUnitAliCloudOssBucketReplicationReadMissingMarkerWithEmptyPrior(t *testing.T) {
	client := ossReplicationUnitTestClient(t)
	d := ossReplicationUnitReadData(t, nil)

	patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
		switch {
		case method == "GET" && ossUnitHasSubResource(params, "replication"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestRuleListSSEOnlyXML, nil), nil
		case method == "GET" && ossUnitHasSubResource(params, "replicationProgress"):
			return ossUnitXMLResponse(http.StatusOK, ossReplicationUnitTestProgressXML, nil), nil
		}
		return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
	})
	defer patches.Reset()

	if err := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"].Read(d, client); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	criteria := d.Get("source_selection_criteria").([]interface{})
	if len(criteria) != 1 {
		t.Fatalf("source_selection_criteria: got %d blocks, want 1", len(criteria))
	}
	markers, _ := criteria[0].(map[string]interface{})["incremental_delete_marker"].([]interface{})
	if len(markers) != 0 {
		t.Fatalf("incremental_delete_marker: got %v, want no block with empty prior state", markers)
	}
}

// TestUnitAliCloudOssBucketReplicationCreateTimeout covers QA-01: the create
// waiter budget must be a declared, user-configurable resource timeout instead
// of the SDK's implicit default.
func TestUnitAliCloudOssBucketReplicationCreateTimeout(t *testing.T) {
	r := acctest.Provider.ResourcesMap["alicloud_oss_bucket_replication"]
	if r.Timeouts == nil || r.Timeouts.Create == nil {
		t.Fatalf("resource create timeout is not declared")
	}
	if got, want := *r.Timeouts.Create, 20*time.Minute; got != want {
		t.Fatalf("create timeout: got %v, want %v", got, want)
	}
	if r.Timeouts.Delete == nil || *r.Timeouts.Delete != 30*time.Minute {
		t.Fatalf("delete timeout: got %v, want %v", r.Timeouts.Delete, 30*time.Minute)
	}
}

func ossReplicationUnitTestState() *terraform.State {
	return &terraform.State{
		Modules: []*terraform.ModuleState{
			{
				Path: []string{"root"},
				Resources: map[string]*terraform.ResourceState{
					"alicloud_oss_bucket_replication.test": {
						Type: "alicloud_oss_bucket_replication",
						Primary: &terraform.InstanceState{
							ID: ossReplicationUnitTestBucket + ":" + ossReplicationUnitTestRuleID,
						},
					},
				},
			},
		},
	}
}

// TestUnitAliCloudOssBucketReplicationCheckDestroy covers the destroy checker:
// a remaining target rule must fail, a different rule id must pass, an absent
// configuration must pass, and permission/parse errors must be reported.
func TestUnitAliCloudOssBucketReplicationCheckDestroy(t *testing.T) {
	cases := []struct {
		name        string
		responseXML string
		serviceErr  error
		wantErr     bool
		wantContain string
	}{
		{name: "target rule still exists", responseXML: ossReplicationUnitTestRuleListXML, wantErr: true, wantContain: "still exists"},
		{name: "only another rule exists", responseXML: ossReplicationUnitTestOtherRuleListXML},
		{name: "configuration absent", serviceErr: ossUnitServiceError("NoSuchReplicationConfiguration", http.StatusNotFound)},
		{name: "permission denied", serviceErr: ossUnitServiceError("AccessDenied", http.StatusForbidden), wantErr: true},
		{name: "malformed response", responseXML: "<ReplicationConfiguration><Rule>", wantErr: true, wantContain: "parsing GetBucketReplication response"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			client := ossReplicationUnitTestClient(t)
			patches := ossUnitPatchOssTransport(func(method string, params map[string]interface{}) (*ossSDK.Response, error) {
				if method == "GET" && ossUnitHasSubResource(params, "replication") {
					if tc.serviceErr != nil {
						return nil, tc.serviceErr
					}
					return ossUnitXMLResponse(http.StatusOK, tc.responseXML, nil), nil
				}
				return nil, ossUnitServiceError("MockUnmatchedOSSRequest", http.StatusInternalServerError)
			})
			defer patches.Reset()

			err := ossBucketReplicationCheckDestroyWithClient(ossReplicationUnitTestState(), client)
			if tc.wantErr && err == nil {
				t.Fatalf("CheckDestroy returned nil, want error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("CheckDestroy returned %v, want nil", err)
			}
			if tc.wantContain != "" && (err == nil || !strings.Contains(err.Error(), tc.wantContain)) {
				t.Fatalf("CheckDestroy error = %v, want contains %q", err, tc.wantContain)
			}
		})
	}
}

func hclOssBucketReplicationDisabledDeleteContractFixture(name string) string {
	return fmt.Sprintf(`
resource "alicloud_oss_bucket" "bucket_src" {
  bucket = "%[1]s-1"
  versioning {
    status = "Enabled"
  }
  force_destroy = true
}

resource "alicloud_oss_bucket" "bucket_dest" {
  bucket = "%[1]s-2"
  versioning {
    status = "Enabled"
  }
  force_destroy = true
}

resource "alicloud_ram_role" "test" {
  name        = "%[1]s-ramrole"
  document    = <<EOF
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "oss.aliyuncs.com"
        ]
      }
    }
  ],
  "Version": "1"
}
EOF
  description = "Terraform AccTest"
  force       = true
}

resource "alicloud_ram_policy" "test" {
  policy_name     = "%[1]s-rampolicy"
  policy_document = <<EOF
{
  "Statement": [
    {
      "Action": [
        "*"
      ],
      "Effect": "Allow",
      "Resource": [
        "*"
      ]
    }
  ],
  "Version": "1"
}
EOF
  description     = "Terraform AccTest"
  force           = true
}

resource "alicloud_ram_role_policy_attachment" "test" {
  policy_name = alicloud_ram_policy.test.name
  policy_type = alicloud_ram_policy.test.type
  role_name   = alicloud_ram_role.test.name
}
`, name)
}

// TestAccAliCloudOssBucketReplicationDisabledDeleteContract checks the OSS
// service contract behind the provider-side Disabled x DELETE rejection: the
// raw PutBucketReplication request carries IncrementalDeleteMarker=Disabled
// with a DELETE/ALL/omitted Action against a clean bucket and must be rejected
// by OSS rather than accepted.
func TestAccAliCloudOssBucketReplicationDisabledDeleteContract(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-bucket-repl-contract-%d", tfacctest.RandIntRange(10000, 99999))
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: hclOssBucketReplicationDisabledDeleteContractFixture(name),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						return ossBucketReplicationRawDisabledDeleteRejected(t, s)
					},
				),
			},
		},
	})
}

func ossBucketReplicationRawDisabledDeleteRejected(t *testing.T, s *terraform.State) error {
	root := s.RootModule()
	srcRs := root.Resources["alicloud_oss_bucket.bucket_src"]
	destRs := root.Resources["alicloud_oss_bucket.bucket_dest"]
	roleRs := root.Resources["alicloud_ram_role.test"]
	if srcRs == nil || destRs == nil || roleRs == nil || srcRs.Primary == nil || destRs.Primary == nil || roleRs.Primary == nil {
		return fmt.Errorf("contract fixture resources missing from state")
	}
	srcBucket := srcRs.Primary.ID
	destBucket := destRs.Primary.ID
	destLocation := destRs.Primary.Attributes["location"]
	if destLocation == "" {
		destLocation = "oss-cn-hangzhou"
	}
	roleName := roleRs.Primary.ID
	if v := roleRs.Primary.Attributes["name"]; v != "" {
		roleName = v
	}

	clients := acctest.Provider.Meta().(*client.AliyunClient)
	var failures []string
	_, err := clients.WithOssClient(func(ossClient *ossSDK.Client) (interface{}, error) {
		cases := []struct {
			name      string
			actionXML string
		}{
			{name: "DELETE action", actionXML: "<Action>PUT,DELETE</Action>"},
			{name: "ALL action", actionXML: "<Action>ALL</Action>"},
			{name: "omitted action", actionXML: ""},
		}
		for _, tc := range cases {
			body := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<ReplicationConfiguration>
  <Rule>
    %[1]s
    <Destination>
      <Bucket>%[2]s</Bucket>
      <Location>%[3]s</Location>
    </Destination>
    <HistoricalObjectReplication>disabled</HistoricalObjectReplication>
    <SyncRole>%[4]s</SyncRole>
    <SourceSelectionCriteria>
      <IncrementalDeleteMarker>
        <Status>Disabled</Status>
      </IncrementalDeleteMarker>
    </SourceSelectionCriteria>
  </Rule>
</ReplicationConfiguration>`, tc.actionXML, destBucket, destLocation, roleName)
			putErr := ossClient.PutBucketReplication(srcBucket, body)
			if putErr == nil {
				if rc, getErr := ossClient.GetBucketReplication(srcBucket); getErr == nil {
					var parsed ossReplicationRuleList
					if xml.Unmarshal([]byte(rc), &parsed) == nil && len(parsed.Rules) > 0 {
						_ = ossClient.DeleteBucketReplication(srcBucket, parsed.Rules[0].ID)
					}
				}
				failures = append(failures, fmt.Sprintf("%s: expected OSS to reject Disabled delete marker, but request succeeded", tc.name))
				continue
			}
			t.Logf("OSS Disabled delete marker contract case=%s rejected: %v", tc.name, putErr)
			var serviceErr ossSDK.ServiceError
			switch e := putErr.(type) {
			case ossSDK.ServiceError:
				serviceErr = e
			case *ossSDK.ServiceError:
				if e == nil {
					failures = append(failures, fmt.Sprintf("%s: unexpected nil service error", tc.name))
					continue
				}
				serviceErr = *e
			default:
				failures = append(failures, fmt.Sprintf("%s: unexpected error type %T", tc.name, putErr))
				continue
			}
			if serviceErr.StatusCode != http.StatusBadRequest {
				failures = append(failures, fmt.Sprintf("%s: got HTTP status %d, want 400", tc.name, serviceErr.StatusCode))
			}
			if serviceErr.Code != "InvalidRequest" {
				failures = append(failures, fmt.Sprintf("%s: got error code %q, want InvalidRequest", tc.name, serviceErr.Code))
			}
			const wantMessage = "It is forbidden to replicate delete operation and sync incremental delete marker disabled"
			if !strings.Contains(serviceErr.Message, wantMessage) {
				failures = append(failures, fmt.Sprintf("%s: got error message %q, want it to contain %q", tc.name, serviceErr.Message, wantMessage))
			}
		}
		return nil, nil
	})
	if err != nil {
		return err
	}
	if len(failures) > 0 {
		return fmt.Errorf("%s", strings.Join(failures, "; "))
	}
	return nil
}

// TestAccAliCloudOssBucketReplicationIncrementalDeleteMarkerPlanDiff captures
// the human-readable plan for changing an existing rule from Enabled+PUT,DELETE
// to Disabled+PUT so AC-1 has fixed-version plan output showing the nested
// incremental_delete_marker/action changes and the replacement action.
func TestAccAliCloudOssBucketReplicationIncrementalDeleteMarkerPlanDiff(t *testing.T) {
	resourceId := "alicloud_oss_bucket_replication.test"
	name := fmt.Sprintf("tf-testacc-bucket-repl-plandiff-%d", tfacctest.RandIntRange(10000, 99999))
	var planOutput string
	requiredPlanPatterns := []struct {
		name    string
		pattern *regexp.Regexp
	}{
		{name: "action transition", pattern: regexp.MustCompile(`(?m)~ action\s+=\s+"PUT,DELETE"\s+->\s+"PUT"`)},
		{name: "marker transition", pattern: regexp.MustCompile(`(?s)~ incremental_delete_marker\s*\{.*?~ status\s+=\s+"Enabled"\s+->\s+"Disabled"`)},
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             ossBucketReplicationCheckDestroy,
		ErrorCheck: func(err error) error {
			if err == nil {
				return nil
			}
			msg := err.Error()
			if !strings.Contains(msg, "plan was not empty") {
				return err
			}
			for _, check := range requiredPlanPatterns {
				if !check.pattern.MatchString(msg) {
					return fmt.Errorf("plan diff does not contain %s: %w", check.name, err)
				}
			}
			if !(strings.Contains(msg, "must be replaced") || strings.Contains(msg, "forces replacement")) {
				return err
			}
			planOutput = msg
			fmt.Printf("PLAN_DIFF_BEGIN\n%s\nPLAN_DIFF_END\n", msg)
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: hclOssBucketReplicationIncrementalDeleteMarker(name, "Enabled"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "source_selection_criteria.0.incremental_delete_marker.0.status", "Enabled"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"source_selection_criteria.0.sse_kms_encrypted_objects",
					"status",
					"progress.0.historical_object",
					"progress.0.new_object",
				},
			},
			{
				Config:   hclOssBucketReplicationIncrementalDeleteMarker(name, "Disabled"),
				PlanOnly: true,
			},
		},
	})
	for _, check := range requiredPlanPatterns {
		if !check.pattern.MatchString(planOutput) {
			t.Fatalf("plan diff output does not contain %s: %q", check.name, planOutput)
		}
	}
	if !(strings.Contains(planOutput, "must be replaced") || strings.Contains(planOutput, "forces replacement")) {
		t.Fatalf("plan diff output does not show replacement: %q", planOutput)
	}
}
