package apig_test

import (
	"fmt"
	"testing"

	"github.com/PaesslerAG/jsonpath"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigConsumerResourceId = "alicloud_apig_consumer.default"

func TestAccAliCloudApigConsumer_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigConsumerConfig(name, "consumer for terraform test", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigConsumerResourceId, "id"),
					resource.TestCheckResourceAttrSet(apigConsumerResourceId, "consumer_id"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "name", name),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "description", "consumer for terraform test"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "gateway_type", "API"),
					resource.TestCheckResourceAttrSet(apigConsumerResourceId, "create_timestamp"),
					resource.TestCheckResourceAttrSet(apigConsumerResourceId, "update_timestamp"),
				),
			},
			{
				ResourceName:      apigConsumerResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				// GetConsumer does not return gatewayType (create-only in the
				// API contract), so the refreshed state cannot carry it. It
				// also echoes apikeySources without the configured "source";
				// a Read without a plan reference drops those server
				// materialised entries, so they cannot survive an import.
				// The credentials are write-only in the read-back: the
				// imported state has no plan reference to keep the saved
				// apikey from, so the block cannot survive the round-trip.
				ImportStateVerifyIgnore: []string{
					"gateway_type",
					"apikey_identity_config.apikey_sources",
					"apikey_identity_config.credentials",
				},
			},
			{
				Config: testAccApigConsumerConfig(name, "consumer updated by terraform test", "true"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerResourceId, "name", name),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "description", "consumer updated by terraform test"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "enable", "true"),
				),
			},
		},
	})
}

func TestAccAliCloudApigConsumer_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-consumer-full-%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            apigConsumerResourceId,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigConsumerDestroy,
		Steps: []resource.TestStep{
			{
				// Create with every identity config block populated.
				Config: testAccApigConsumerCompleteConfig(name, "initial"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerResourceId, "name", name),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "gateway_type", "API"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.type", "Jwt"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.secret_type", "Symmetry"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.jwt_token_config.position", "HEADER"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.jwt_token_config.key", "Authorization"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.jwt_token_config.prefix", "Bearer "),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.jwt_token_config.pass", "false"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.jwt_payload_config.payload_key_name", "sub"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.claims_to_headers_configs.#", "1"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.claims_to_headers_configs.0.claim", "sub"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.claims_to_headers_configs.0.header", "x-consumer-sub"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "ak_sk_identity_configs.#", "1"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "ak_sk_identity_configs.0.generate_mode", "System"),
					resource.TestCheckResourceAttrSet(apigConsumerResourceId, "ak_sk_identity_configs.0.ak"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "apikey_identity_config.type", "Apikey"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "apikey_identity_config.apikey_sources.#", "1"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "apikey_identity_config.credentials.#", "1"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "apikey_identity_config.credentials.0.generate_mode", "System"),
				),
			},
			{
				// Update: mutate a field inside jwt_identity_config together
				// with a scalar field. UpdateConsumer cannot clear a
				// configured jwt_identity_config — removing the block is
				// refused by the update guard (covered by the unit tests) —
				// so the in-place update keeps the block and changes its
				// token prefix instead.
				Config: testAccApigConsumerCompleteConfig(name, "updated"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigConsumerResourceId, "name", name),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "description", "consumer complete updated by terraform test"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.type", "Jwt"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.jwt_token_config.position", "HEADER"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "jwt_identity_config.jwt_token_config.prefix", "Token "),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "ak_sk_identity_configs.#", "1"),
					resource.TestCheckResourceAttr(apigConsumerResourceId, "apikey_identity_config.apikey_sources.#", "1"),
				),
			},
		},
	})
}

func testAccCheckApigConsumerDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_consumer" {
			continue
		}

		action := fmt.Sprintf("/v1/consumers/%s", rs.Primary.ID)
		response, err := client.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"DatabaseError.RecordNotFound"}) || errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("CheckDestroy (GetConsumer %s): %s", rs.Primary.ID, err)
		}
		// A successful GET with an empty data body also means the consumer is gone.
		if _, pathErr := jsonpath.Get("$.data", response); pathErr != nil {
			continue
		}
		return fmt.Errorf("consumer %s still exists", rs.Primary.ID)
	}
	return nil
}

func testAccApigConsumerConfig(name, description, enable string) string {
	if enable == "" {
		return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "%s"
  gateway_type = "API"

  # The identity configs are nested blocks served over protocol 5.
  ak_sk_identity_configs {
    generate_mode = "System"
  }

  apikey_identity_config {
    type = "Apikey"

    # CreateConsumer requires at least one credential source with a
    # non-empty "source" whenever the API key identity config is set.
    apikey_sources {
      source = "Default"
    }
    credentials {
      generate_mode = "System"
    }
  }
}
`, name, description)
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "%s"
  gateway_type = "API"
  enable       = %s

  # The identity configs are nested blocks served over protocol 5.
  ak_sk_identity_configs {
    generate_mode = "System"
  }

  apikey_identity_config {
    type = "Apikey"

    # UpdateConsumer validates the echoed identity config the same way as
    # CreateConsumer: apikeySources entries need a non-empty "source".
    apikey_sources {
      source = "Default"
    }
    credentials {
      generate_mode = "System"
    }
  }
}
`, name, description, enable)
}

func testAccApigConsumerCompleteConfig(name, phase string) string {
	description := "consumer complete for terraform test"
	prefix := "Bearer "
	if phase == "updated" {
		description = "consumer complete updated by terraform test"
		prefix = "Token "
	}
	jwtBlock := fmt.Sprintf(`
  jwt_identity_config {
    type        = "Jwt"
    secret_type = "Symmetry"
    // A non-empty JWK set is required: the service rejects
    // jwks.keys = [] with InvalidParameter.IsEmpty.
    jwks        = "{\"keys\":[{\"kty\":\"oct\",\"k\":\"dGZhLXRlc3Qtc3ltbWV0cmljLWtleQ==\",\"alg\":\"HS256\",\"use\":\"sig\"}]}"

    jwt_token_config {
      position = "HEADER"
      key      = "Authorization"
      prefix   = "%s"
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
`, prefix)
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "%s"
  gateway_type = "API"
%s

  ak_sk_identity_configs {
    generate_mode = "System"
  }

  apikey_identity_config {
    type = "Apikey"

    # apikeySources entries need a non-empty "source". Multiple sources
    # are only supported for AI gateway consumers, so an API consumer
    # carries a single Default source.
    apikey_sources {
      source = "Default"
    }

    credentials {
      generate_mode = "System"
    }
  }
}
`, name, description, jwtBlock)
}
