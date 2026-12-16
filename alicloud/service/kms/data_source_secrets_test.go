package kms_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudKmsSecretsDataSource(t *testing.T) {
	resourceId := "data.alicloud_kms_secrets.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKmsSecret-%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourceKmsSecretsDependence)

	NameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"fetch_tags": "true",
			"name_regex": "^${alicloud_kms_secret.default.secret_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"fetch_tags": "true",
			"name_regex": "^${alicloud_kms_secret.default.secret_name}-fake",
		}),
	}
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"fetch_tags": "true",
			"ids":        []string{"${alicloud_kms_secret.default.secret_name}"},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"fetch_tags": "true",
			"ids":        []string{"${alicloud_kms_secret.default.secret_name}-fake"},
		}),
	}
	tagsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"name_regex": "^${alicloud_kms_secret.default.secret_name}",
			"tags": map[string]interface{}{
				"Created": "TF",
				"For":     "Secrettest",
			},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"name_regex": "^${alicloud_kms_secret.default.secret_name}",
			"tags": map[string]interface{}{
				"Created": "TF_fake",
				"For":     "Secrettest",
			},
		}),
	}
	secretTypeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"fetch_tags":  "true",
			"name_regex":  "^${alicloud_kms_secret.default.secret_name}",
			"secret_type": "Generic",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"fetch_tags":  "true",
			"name_regex":  "^${alicloud_kms_secret.default.secret_name}",
			"secret_type": "Rds",
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"fetch_tags": "true",
			"name_regex": "^${alicloud_kms_secret.default.secret_name}",
			"ids":        []string{"${alicloud_kms_secret.default.secret_name}"},
			"tags": map[string]interface{}{
				"Created": "TF",
				"For":     "Secrettest",
			},
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"fetch_tags": "true",
			"name_regex": "^${alicloud_kms_secret.default.secret_name}",
			"ids":        []string{"${alicloud_kms_secret.default.secret_name}-fake"},
			"tags": map[string]interface{}{
				"Created": "TF_fake",
				"For":     "Secrettest",
			},
		}),
	}
	var existKmsSecretMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                  "1",
			"ids.0":                  acctest.CHECKSET,
			"names.#":                "1",
			"names.0":                acctest.CHECKSET,
			"secrets.#":              "1",
			"secrets.0.id":           acctest.CHECKSET,
			"secrets.0.secret_name":  acctest.CHECKSET,
			"secrets.0.tags.%":       "2",
			"secrets.0.tags.Created": "TF",
			"secrets.0.tags.For":     "Secrettest",
		}
	}

	var fakeKmsSecretMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":     "0",
			"names.#":   "0",
			"secrets.#": "0",
		}
	}

	var kmsSecretInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existKmsSecretMapFunc,
		FakeMapFunc:  fakeKmsSecretMapFunc,
	}

	kmsSecretInfo.DataSourceTestCheck(t, 0, NameRegexConf, idsConf, tagsConf, secretTypeConf, allConf)
}

// The dkms_instance_id filter is passed as the DKMSInstanceId filter key of
// ListSecrets, so the positive case needs a secret created in a dedicated KMS
// instance. A secret in a dedicated instance also requires a key in the same
// instance as its encryption key, following TestAccAliCloudKmsSecret_basic1;
// unlike that case, the Generic secret here needs no extended dependencies.
func TestAccAliCloudKmsSecretsDataSource_dkmsInstanceId(t *testing.T) {
	resourceId := "data.alicloud_kms_secrets.default"
	rand := tfacctest.RandIntRange(1000000, 9999999)
	name := fmt.Sprintf("tf-testAccKmsSecret-%d", rand)
	testAccConfig := acctest.DataSourceTestAccConfigFunc(resourceId, name, dataSourceKmsSecretsDkmsDependence)

	dkmsInstanceIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccConfig(map[string]interface{}{
			"dkms_instance_id": "${alicloud_kms_instance.default.id}",
			"name_regex":       "^${alicloud_kms_secret.default.secret_name}",
		}),
		FakeConfig: testAccConfig(map[string]interface{}{
			"dkms_instance_id": "${alicloud_kms_instance.default.id}-fake",
			"name_regex":       "^${alicloud_kms_secret.default.secret_name}",
		}),
	}

	var existKmsSecretDkmsMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                 "1",
			"ids.0":                 acctest.CHECKSET,
			"names.#":               "1",
			"names.0":               acctest.CHECKSET,
			"secrets.#":             "1",
			"secrets.0.id":          acctest.CHECKSET,
			"secrets.0.secret_name": acctest.CHECKSET,
			"secrets.0.secret_type": "Generic",
		}
	}

	var fakeKmsSecretDkmsMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":     "0",
			"names.#":   "0",
			"secrets.#": "0",
		}
	}

	var kmsSecretDkmsInfo = acctest.DataSourceAttr{
		ResourceId:   resourceId,
		ExistMapFunc: existKmsSecretDkmsMapFunc,
		FakeMapFunc:  fakeKmsSecretDkmsMapFunc,
	}

	kmsSecretDkmsInfo.DataSourceTestCheckWithPreCheck(t, rand, func() {
		acctest.PreCheck(t)
		acctest.PreCheckWithRegions(t, true, []connectivity.Region{"cn-hangzhou"})
	}, dkmsInstanceIdConf)
}

func dataSourceKmsSecretsDependence(name string) string {
	return fmt.Sprintf(`
		resource "alicloud_kms_secret" "default" {
		  secret_name = "%s"
		  secret_data = "user:root:passwd:1234"
		  version_id = "v001"
		  tags = {
			Created = "TF"
			For 	= "Secrettest"
		  }
		}
	`, name)
}

func dataSourceKmsSecretsDkmsDependence(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_vpcs" "default" {
		name_regex = "^default-NODELETING$"
	}

	data "alicloud_vswitches" "default" {
		vpc_id  = data.alicloud_vpcs.default.ids.0
		zone_id = "cn-hangzhou-k"
	}

	resource "alicloud_kms_instance" "default" {
		product_version = "3"
		vpc_num         = "1"
		key_num         = "1000"
		secret_num      = "1000"
		spec            = "1000"
		vpc_id          = data.alicloud_vpcs.default.ids.0
		payment_type    = "PayAsYouGo"
		vswitch_ids = [
			data.alicloud_vswitches.default.ids.0
		]
		zone_ids = [
			"cn-hangzhou-k",
			"cn-hangzhou-j"
		]
		// A dedicated instance holding secrets cannot be released without
		// backup (Forbidden.NoBackup), so force the release on destroy.
		force_delete_without_backup = "true"
		timeouts {
			delete = "60m"
		}
	}

	resource "alicloud_kms_key" "default" {
		dkms_instance_id       = alicloud_kms_instance.default.id
		pending_window_in_days = 7
	}

	resource "alicloud_kms_secret" "default" {
		secret_name                   = "%s"
		secret_data                   = "user:root:passwd:1234"
		version_id                    = "v001"
		dkms_instance_id              = alicloud_kms_instance.default.id
		encryption_key_id             = alicloud_kms_key.default.id
		force_delete_without_recovery = true
	}
	`, name, name)
}
