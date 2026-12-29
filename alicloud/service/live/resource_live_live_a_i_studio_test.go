package live_test

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	tfconfig "github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	liveAIStudioGreenLayoutHCL = `  matting_layout = [
    {
      position_x        = 0.3
      position_y        = 0.3
      height_normalized = 0.5
    }
  ]`
	liveAIStudioComplexLayoutHCL = `  matting_layout = [
    {
      position_x        = 0.2
      position_y        = 0.2
      height_normalized = 0.6
    }
  ]`
)

func testAccLiveAIStudioConfig(name, body string) string {
	return fmt.Sprintf(`
resource "alicloud_live_live_a_i_studio" "default" {
  studio_name = %q
%s
}
`, name, body)
}

// testAccLiveAIStudioInvalidResourceConfig builds a standalone invalid
// resource configuration for plan-time validation negative cases. It is only
// used by ExpectError steps and never reaches the API.
func testAccLiveAIStudioInvalidResourceConfig(name, body string) string {
	return fmt.Sprintf(`
resource "alicloud_live_live_a_i_studio" "invalid" {
  studio_name = %q
%s
}
`, name+"-invalid", body)
}

// testAccLiveAIStudioVODClient builds a standalone client from the test
// account environment so the acceptance test can prepare VOD media fixtures
// before Terraform configures the provider.
func testAccLiveAIStudioVODClient(t *testing.T, region string) *client.AliyunClient {
	t.Helper()
	accessKey := os.Getenv("ALICLOUD_ACCESS_KEY")
	secretKey := os.Getenv("ALICLOUD_SECRET_KEY")
	if accessKey == "" || secretKey == "" {
		t.Fatal("ALICLOUD_ACCESS_KEY and ALICLOUD_SECRET_KEY must be set for acceptance tests")
	}
	securityToken := strings.TrimSpace(os.Getenv("ALICLOUD_SECURITY_TOKEN"))
	credentialConfig := new(credentials.Config).SetType("access_key").SetAccessKeyId(accessKey).SetAccessKeySecret(secretKey)
	if securityToken != "" {
		credentialConfig.SetType("sts").SetSecurityToken(securityToken)
	}
	credential, err := credentials.NewCredential(credentialConfig)
	if err != nil {
		t.Fatalf("building the VOD fixture credential: %s", err)
	}
	vodClient, err := client.NewClient(&config.Config{
		Region:        config.Region(region),
		RegionId:      region,
		AccessKey:     accessKey,
		SecretKey:     secretKey,
		SecurityToken: securityToken,
		Protocol:      "HTTPS",
		Credential:    credential,
		Endpoints:     new(sync.Map),
		SignVersion:   new(sync.Map),
	})
	if err != nil {
		t.Fatalf("building the VOD fixture client: %s", err)
	}
	return vodClient
}

// testAccCreateLiveAIStudioVODFixture creates a VOD media asset that
// Live AI Studio accepts as background/media resource id. The video is not
// uploaded, so it produces no playable URL, but it is a real, cleanable VOD
// media resource. The asset is deleted when the test finishes.
func testAccCreateLiveAIStudioVODFixture(t *testing.T, vodClient *client.AliyunClient, name string) string {
	t.Helper()
	response, err := vodClient.RpcPost("vod", "2017-03-21", "CreateUploadVideo", nil, map[string]interface{}{
		"Title":    name,
		"FileName": name + ".mp4",
	}, false)
	if err != nil {
		t.Fatalf("creating the VOD fixture video for %s: %s", name, err)
	}
	videoID, _ := response["VideoId"].(string)
	if videoID == "" {
		t.Fatalf("CreateUploadVideo returned no VideoId for %s: %v", name, response)
	}
	t.Cleanup(func() {
		if _, err := vodClient.RpcPost("vod", "2017-03-21", "DeleteVideo", nil, map[string]interface{}{
			"VideoIds": videoID,
		}, false); err != nil {
			t.Logf("warning: failed to delete the VOD fixture video %s: %s", videoID, err)
		}
	})
	return videoID
}

func testAccCheckLiveAIStudioLayout(resourceId, attribute, x, y, h string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(resourceId, attribute+".#", "1"),
		resource.TestCheckResourceAttr(resourceId, attribute+".0.position_x", x),
		resource.TestCheckResourceAttr(resourceId, attribute+".0.position_y", y),
		resource.TestCheckResourceAttr(resourceId, attribute+".0.height_normalized", h),
	)
}

func TestAccAliCloudLiveLiveAIStudio_basic(t *testing.T) {
	resourceId := "alicloud_live_live_a_i_studio.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%d", rand)
	var studioIdBefore string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveAIStudioDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccLiveAIStudioConfig(name, `  matting_type = "green"
`+liveAIStudioGreenLayoutHCL),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "studio_name", name),
					resource.TestCheckResourceAttr(resourceId, "matting_type", "green"),
					testAccCheckLiveAIStudioLayout(resourceId, "matting_layout", "0.3", "0.3", "0.5"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_ids.#"),
					testAccCaptureLiveAIStudioId(resourceId, &studioIdBefore),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLiveAIStudioImportIdFunc(resourceId),
			},
			{
				// A plannable import removes the managed resource from a copied
				// state and requires a no-op plan against the imported values,
				// including the out-of-band mutable rule_ids output.
				Config: testAccLiveAIStudioConfig(name, `  matting_type = "green"
`+liveAIStudioGreenLayoutHCL),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ImportStateIdFunc:  testAccLiveAIStudioImportIdFunc(resourceId),
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testAccLiveAIStudioConfig(name, `  description    = "updated description"
  width          = 1280
  height         = 720
  matting_type   = "complex"
`+liveAIStudioComplexLayoutHCL),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "updated description"),
					resource.TestCheckResourceAttr(resourceId, "width", "1280"),
					resource.TestCheckResourceAttr(resourceId, "height", "720"),
					resource.TestCheckResourceAttr(resourceId, "matting_type", "complex"),
					testAccCheckLiveAIStudioLayout(resourceId, "matting_layout", "0.2", "0.2", "0.6"),
					testAccCheckLiveAIStudioIdUnchanged(resourceId, &studioIdBefore),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLiveAIStudioImportIdFunc(resourceId),
			},
			{
				// studio_name is the update identifier and cannot be renamed, so a
				// name change replaces the template.
				Config: testAccLiveAIStudioConfig(name+"-replaced", `  matting_type = "complex"
`+liveAIStudioComplexLayoutHCL),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "studio_name", name+"-replaced"),
					testAccCheckLiveAIStudioIdChanged(resourceId, &studioIdBefore),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLiveAIStudioImportIdFunc(resourceId),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type = "complex"
  width        = 640
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Missing height for width`),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type   = "complex"
  media_type     = "VOD"
  media_resource_id = "vid-placeholder"
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Missing media_layout for media_type`),
			},
			{
				Config: testAccLiveAIStudioConfig(name+"-replaced", `  matting_type = "complex"
`+liveAIStudioComplexLayoutHCL),
				PlanOnly: true,
			},
		},
	})
}

// TestAccAliCloudLiveLiveAIStudio_complete creates the template with every
// configurable attribute, including background/media material fields backed
// by cleanable VOD media fixtures created for the test. The videos are not
// uploaded, so background_resource_url and media_resource_url stay empty.
func TestAccAliCloudLiveLiveAIStudio_complete(t *testing.T) {
	resourceId := "alicloud_live_live_a_i_studio.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%d", rand)
	var firstVideoID, secondVideoID string
	materialVars := tfconfig.Variables{
		"vod_id_1": tfconfig.StringVariable(""),
		"vod_id_2": tfconfig.StringVariable(""),
	}

	firstConfig := testAccLiveAIStudioCompleteConfig(name, "complete description", 1920, 1080, "complex", liveAIStudioComplexLayoutHCL, "vod_id_1", "0.2", "0.4", "0.6")
	updateConfig := testAccLiveAIStudioCompleteConfig(name, "complete description updated", 1280, 720, "blue", liveAIStudioGreenLayoutHCL, "vod_id_2", "0.1", "0.1", "0.3")
	removalConfig := testAccLiveAIStudioConfig(name, `  matting_type = "blue"
`+liveAIStudioGreenLayoutHCL)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shanghai"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckLiveAIStudioDestroy,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					if firstVideoID != "" {
						return
					}
					region := os.Getenv("ALICLOUD_REGION")
					if region == "" {
						region = "cn-shanghai"
					}
					vodClient := testAccLiveAIStudioVODClient(t, region)
					firstVideoID = testAccCreateLiveAIStudioVODFixture(t, vodClient, name+"-vod-1")
					secondVideoID = testAccCreateLiveAIStudioVODFixture(t, vodClient, name+"-vod-2")
					materialVars["vod_id_1"] = tfconfig.StringVariable(firstVideoID)
					materialVars["vod_id_2"] = tfconfig.StringVariable(secondVideoID)
				},
				Config:          firstConfig,
				ConfigVariables: materialVars,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "studio_name", name),
					resource.TestCheckResourceAttr(resourceId, "description", "complete description"),
					resource.TestCheckResourceAttr(resourceId, "width", "1920"),
					resource.TestCheckResourceAttr(resourceId, "height", "1080"),
					resource.TestCheckResourceAttr(resourceId, "matting_type", "complex"),
					testAccCheckLiveAIStudioLayout(resourceId, "matting_layout", "0.2", "0.2", "0.6"),
					resource.TestCheckResourceAttr(resourceId, "background_type", "VOD"),
					testAccCheckLiveAIStudioAttrEquals(resourceId, "background_resource_id", &firstVideoID),
					resource.TestCheckResourceAttr(resourceId, "media_type", "VOD"),
					testAccCheckLiveAIStudioAttrEquals(resourceId, "media_resource_id", &firstVideoID),
					testAccCheckLiveAIStudioLayout(resourceId, "media_layout", "0.2", "0.4", "0.6"),
					resource.TestCheckResourceAttrSet(resourceId, "rule_ids.#"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLiveAIStudioImportIdFunc(resourceId),
				ConfigVariables:   materialVars,
			},
			{
				Config:             firstConfig,
				ConfigVariables:    materialVars,
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ImportStateIdFunc:  testAccLiveAIStudioImportIdFunc(resourceId),
				ExpectNonEmptyPlan: false,
			},
			{
				Config:          updateConfig,
				ConfigVariables: materialVars,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "complete description updated"),
					resource.TestCheckResourceAttr(resourceId, "width", "1280"),
					resource.TestCheckResourceAttr(resourceId, "height", "720"),
					resource.TestCheckResourceAttr(resourceId, "matting_type", "blue"),
					testAccCheckLiveAIStudioLayout(resourceId, "matting_layout", "0.3", "0.3", "0.5"),
					resource.TestCheckResourceAttr(resourceId, "background_type", "VOD"),
					testAccCheckLiveAIStudioAttrEquals(resourceId, "background_resource_id", &secondVideoID),
					resource.TestCheckResourceAttr(resourceId, "media_type", "VOD"),
					testAccCheckLiveAIStudioAttrEquals(resourceId, "media_resource_id", &secondVideoID),
					testAccCheckLiveAIStudioLayout(resourceId, "media_layout", "0.1", "0.1", "0.3"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLiveAIStudioImportIdFunc(resourceId),
				ConfigVariables:   materialVars,
			},
			{
				// Removing description, width, height and the material arguments
				// keeps the current values: the provider keeps the prior values and
				// sends them in the ModifyLiveAIStudio request.
				Config: removalConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "complete description updated"),
					resource.TestCheckResourceAttr(resourceId, "width", "1280"),
					resource.TestCheckResourceAttr(resourceId, "height", "720"),
					resource.TestCheckResourceAttr(resourceId, "background_type", "VOD"),
					testAccCheckLiveAIStudioAttrEquals(resourceId, "background_resource_id", &secondVideoID),
					resource.TestCheckResourceAttr(resourceId, "media_type", "VOD"),
					testAccCheckLiveAIStudioAttrEquals(resourceId, "media_resource_id", &secondVideoID),
					testAccCheckLiveAIStudioLayout(resourceId, "media_layout", "0.1", "0.1", "0.3"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLiveAIStudioImportIdFunc(resourceId),
			},
			{
				Config:             removalConfig,
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ImportStateIdFunc:  testAccLiveAIStudioImportIdFunc(resourceId),
				ExpectNonEmptyPlan: false,
			},
			{
				// An explicit empty string must be stored as an empty string, not
				// converted to null after apply.
				Config: testAccLiveAIStudioConfig(name, `  description  = ""
  width        = 1280
  height       = 720
  matting_type = "blue"
`+liveAIStudioGreenLayoutHCL),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", ""),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLiveAIStudioImportIdFunc(resourceId),
				// The API may omit an empty description, so the imported state can
				// be null while the configured value is an empty string. Other
				// import steps verify a non-empty description without this ignore.
				ImportStateVerifyIgnore: []string{"description"},
			},
			{
				Config: testAccLiveAIStudioConfig(name, `  description  = "complete description updated"
  width        = 1280
  height       = 720
  matting_type = "invalid"
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				Config: testAccLiveAIStudioConfig(name, `  description  = "complete description updated"
  width        = 1280
  height       = 720
  matting_type = "blue"
  matting_layout = []`),
				ExpectError: regexp.MustCompile(`matting_layout list must contain at least 1 elements and at most 1\s+elements`),
			},
			{
				Config: testAccLiveAIStudioConfig(name, `  description  = "complete description updated"
  width        = 1280
  height       = 720
  matting_type = "blue"
  media_layout = []
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`media_layout list must contain at least 1 elements and at most 1\s+elements`),
			},
			{
				Config: testAccLiveAIStudioConfig(name, `  description  = "complete description updated"
  width        = 1280
  height       = 720
  matting_type = "blue"
  matting_layout = [
    {
      position_x        = 1.5
      position_y        = 0.3
      height_normalized = 0.5
    }
  ]`),
				ExpectError: regexp.MustCompile(`must be between 0 and 1`),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type      = "complex"
  media_type        = "VOD"
  media_resource_id = "vid-placeholder"
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Missing media_layout for media_type`),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type         = "complex"
  media_resource_id    = "vid-placeholder"
  media_layout         = [
    {
      position_x        = 0.2
      position_y        = 0.4
      height_normalized = 0.6
    }
  ]
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Missing media_type for media_layout`),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type  = "complex"
  media_type    = "VOD"
  media_layout  = [
    {
      position_x        = 0.2
      position_y        = 0.4
      height_normalized = 0.6
    }
  ]
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Missing media_resource_id for media_type`),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type = "complex"
  width        = 640
  height       = 1080
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Unsupported width and height combination`),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type = "complex"
  width        = 640
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Missing height for width`),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type = "complex"
  height       = 720
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Missing width for height`),
			},
			{
				Config: testAccLiveAIStudioInvalidResourceConfig(name, `  matting_type    = "complex"
  background_type = "VOD"
`+liveAIStudioGreenLayoutHCL),
				ExpectError: regexp.MustCompile(`Missing background_resource_id for background_type`),
			},
			{
				// Leave a valid configuration so the post-test destroy does not run
				// against the rejected plan-only configuration above.
				Config: testAccLiveAIStudioConfig(name, `  description    = "final description"
  width          = 1280
  height         = 720
  matting_type   = "complex"
`+liveAIStudioGreenLayoutHCL),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "description", "final description"),
					resource.TestCheckResourceAttr(resourceId, "matting_type", "complex"),
					testAccCheckLiveAIStudioLayout(resourceId, "matting_layout", "0.3", "0.3", "0.5"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccLiveAIStudioImportIdFunc(resourceId),
			},
			{
				Config: testAccLiveAIStudioConfig(name, `  description    = "final description"
  width          = 1280
  height         = 720
  matting_type   = "complex"
`+liveAIStudioGreenLayoutHCL),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ImportStateIdFunc:  testAccLiveAIStudioImportIdFunc(resourceId),
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccLiveAIStudioCompleteConfig(name, description string, width, height int, mattingType, mattingLayoutHCL, vodVariable, positionX, positionY, heightNormalized string) string {
	variableBlock := `variable "vod_id_1" {
  type = string
}

variable "vod_id_2" {
  type = string
}

`
	return variableBlock + testAccLiveAIStudioConfig(name, fmt.Sprintf(`  description  = %q
  width        = %d
  height       = %d
  matting_type = %q
  background_type        = "VOD"
  background_resource_id = var.%s
  media_type             = "VOD"
  media_resource_id      = var.%s
  media_layout = [
    {
      position_x        = %s
      position_y        = %s
      height_normalized = %s
    }
  ]
%s`, description, width, height, mattingType, vodVariable, vodVariable, positionX, positionY, heightNormalized, mattingLayoutHCL))
}

func testAccCheckLiveAIStudioAttrEquals(resourceId, attribute string, want *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		if got := rs.Primary.Attributes[attribute]; got != *want {
			return fmt.Errorf("%s.%s = %q, want %q", resourceId, attribute, got, *want)
		}
		return nil
	}
}

func testAccLiveAIStudioImportIdFunc(resourceId string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return "", fmt.Errorf("resource %s not found", resourceId)
		}
		if rs.Primary.ID == "" {
			return "", fmt.Errorf("resource %s has no id in state", resourceId)
		}
		return rs.Primary.ID, nil
	}
}

func testAccCaptureLiveAIStudioId(resourceId string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has no id", resourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func testAccCheckLiveAIStudioIdUnchanged(resourceId string, before *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		if rs.Primary.ID != *before {
			return fmt.Errorf("id changed from %q to %q on an in-place update", *before, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckLiveAIStudioIdChanged(resourceId string, before *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceId)
		}
		if rs.Primary.ID == *before {
			return fmt.Errorf("id stayed %q although studio_name changed and a replacement was expected", *before)
		}
		*before = rs.Primary.ID
		return nil
	}
}

func testAccLiveAIStudioHasExactErrorCode(err error, expected string) bool {
	for {
		var complexError *errs.ComplexError
		if !errors.As(err, &complexError) || complexError.Cause == nil {
			break
		}
		err = complexError.Cause
	}
	var sdkError *tea.SDKError
	return errors.As(err, &sdkError) && tea.StringValue(sdkError.Code) == expected
}

func TestUnitAliCloudLiveLiveAIStudioCheckDestroyExactNotFound(t *testing.T) {
	exact := &tea.SDKError{Code: tea.String("InvalidConfiguration.NotFound"), StatusCode: tea.Int(404)}
	if !testAccLiveAIStudioHasExactErrorCode(exact, "InvalidConfiguration.NotFound") ||
		!testAccLiveAIStudioHasExactErrorCode(fmt.Errorf("outer: %w", errs.WrapError(exact)), "InvalidConfiguration.NotFound") {
		t.Fatal("the exact NotFound code must be accepted through wrapping")
	}
	for _, err := range []error{
		&tea.SDKError{Code: tea.String("InvalidConfiguration"), StatusCode: tea.Int(400)},
		&tea.SDKError{Code: tea.String("PermissionDenied"), Data: tea.String("InvalidConfiguration.NotFound"), StatusCode: tea.Int(403)},
		&tea.SDKError{Code: tea.String("PermissionDenied"), StatusCode: tea.Int(403)},
	} {
		if testAccLiveAIStudioHasExactErrorCode(err, "InvalidConfiguration.NotFound") {
			t.Fatalf("approximate error must not prove deletion: %v", err)
		}
	}
}

// testAccCheckLiveAIStudioDestroy verifies that the template no longer exists.
func testAccCheckLiveAIStudioDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_live_live_a_i_studio" {
			continue
		}
		request := map[string]interface{}{
			"RegionId":   client.RegionId,
			"StudioId":   rs.Primary.ID,
			"PageNumber": 1,
			"PageSize":   50,
		}
		response, err := client.RpcPost("live", "2016-11-01", "DescribeLiveAIStudio", nil, request, false)
		if err != nil {
			if testAccLiveAIStudioHasExactErrorCode(err, "InvalidConfiguration.NotFound") {
				continue
			}
			return fmt.Errorf("checking %s destroy: %w", rs.Primary.ID, err)
		}
		configs, ok := response["StudioConfigs"].(map[string]interface{})
		if !ok || configs == nil {
			continue
		}
		items, ok := configs["SubtitleConfig"].([]interface{})
		if !ok || items == nil {
			continue
		}
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if item["TemplateId"] == rs.Primary.ID {
				return fmt.Errorf("%s still exists after destroy", rs.Primary.ID)
			}
		}
	}
	return nil
}
