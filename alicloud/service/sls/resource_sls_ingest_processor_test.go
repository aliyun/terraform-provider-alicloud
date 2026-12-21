package sls_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudSlsIngestProcessor_basic0(t *testing.T) {
	resourceId := "alicloud_sls_ingest_processor.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	projectName := fmt.Sprintf("tf-testacc-slsip-%d", rand)
	secondProjectName := fmt.Sprintf("tf-testacc-slsip2-%d", rand)
	processorName := fmt.Sprintf("tf-testacc-proc-%d", rand)
	recreatedProcessorName := fmt.Sprintf("tf-testacc-proc2-%d", rand)
	displayName := fmt.Sprintf("tf-testacc-ingest-%d", rand)
	updatedDisplayName := fmt.Sprintf("tf-testacc-ingest-updated-%d", rand)
	description := fmt.Sprintf("tf-testacc-ingest-description-%d", rand)
	spl := "* | project content"
	updatedSpl := "* | project content, status"

	t.Setenv("DEBUG", "terraform")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSlsIngestProcessorDestroy,
		Steps: []resource.TestStep{
			{
				// Minimal configuration: only the required attributes; description
				// and parse_fail are omitted so the API defaults are read back.
				Config: testAccSlsIngestProcessorConfig(projectName, processorName, displayName, "", spl, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					testAccCheckSlsIngestProcessorReadBack(resourceId),
					resource.TestCheckResourceAttr(resourceId, "id", projectName+":"+processorName),
					resource.TestCheckResourceAttr(resourceId, "project_name", projectName),
					resource.TestCheckResourceAttr(resourceId, "processor_name", processorName),
					resource.TestCheckResourceAttr(resourceId, "display_name", displayName),
					resource.TestCheckResourceAttr(resourceId, "configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.spl", spl),
					resource.TestCheckResourceAttr(resourceId, "description", ""),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An import-block plan against the minimal configuration fails
				// the step unless importing the processor produces no changes.
				ResourceName:    resourceId,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				Config:          testAccSlsIngestProcessorConfig(projectName, processorName, displayName, "", spl, ""),
			},
			{
				// In-place update: display_name, description, spl and parse_fail all
				// change and the resource is updated rather than replaced.
				Config: testAccSlsIngestProcessorConfig(projectName, processorName, updatedDisplayName, description, updatedSpl, "drop"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					testAccCheckSlsIngestProcessorReadBack(resourceId),
					resource.TestCheckResourceAttr(resourceId, "id", projectName+":"+processorName),
					resource.TestCheckResourceAttr(resourceId, "display_name", updatedDisplayName),
					resource.TestCheckResourceAttr(resourceId, "description", description),
					resource.TestCheckResourceAttr(resourceId, "configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.spl", updatedSpl),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.parse_fail", "drop"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing description clears it; removing parse_fail keeps the
				// previously applied value because the API reports it back.
				Config: testAccSlsIngestProcessorConfig(projectName, processorName, updatedDisplayName, "", updatedSpl, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					testAccCheckSlsIngestProcessorReadBack(resourceId),
					resource.TestCheckResourceAttr(resourceId, "description", ""),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.parse_fail", "drop"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSlsIngestProcessorConfig(projectName, processorName, updatedDisplayName, "", updatedSpl, "keep"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.parse_fail", "keep"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Delete the processor outside Terraform: refresh must drop it from
				// state without failing and the next plan recreates it.
				PreConfig: func() {
					if err := testAccSlsIngestProcessorDeleteOutOfBand(projectName, processorName); err != nil {
						t.Fatalf("deleting ingest processor %s:%s outside Terraform: %s", projectName, processorName, err)
					}
				},
				Config:             testAccSlsIngestProcessorConfig(projectName, processorName, updatedDisplayName, "", updatedSpl, "keep"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccSlsIngestProcessorConfig(projectName, processorName, updatedDisplayName, "", updatedSpl, "keep"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "id", projectName+":"+processorName),
					resource.TestCheckResourceAttr(resourceId, "display_name", updatedDisplayName),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.parse_fail", "keep"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing processor_name forces a new resource and the old
				// processor is gone after replacement.
				Config: testAccSlsIngestProcessorConfig(projectName, recreatedProcessorName, updatedDisplayName, description, updatedSpl, "keep"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					testAccCheckSlsIngestProcessorReadBack(resourceId),
					resource.TestCheckResourceAttr(resourceId, "id", projectName+":"+recreatedProcessorName),
					resource.TestCheckResourceAttr(resourceId, "processor_name", recreatedProcessorName),
					resource.TestCheckResourceAttr(resourceId, "display_name", updatedDisplayName),
					resource.TestCheckResourceAttr(resourceId, "description", description),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.spl", updatedSpl),
					testAccCheckSlsIngestProcessorNotFound(projectName, processorName),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Changing project_name also forces a new resource; the processor in
				// the old project is gone after replacement.
				Config: testAccSlsIngestProcessorSecondProjectConfig(secondProjectName, recreatedProcessorName, updatedDisplayName, updatedSpl),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					testAccCheckSlsIngestProcessorReadBack(resourceId),
					resource.TestCheckResourceAttr(resourceId, "id", secondProjectName+":"+recreatedProcessorName),
					resource.TestCheckResourceAttr(resourceId, "project_name", secondProjectName),
					resource.TestCheckResourceAttr(resourceId, "processor_name", recreatedProcessorName),
					testAccCheckSlsIngestProcessorNotFound(projectName, recreatedProcessorName),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// parse_fail only accepts keep and drop.
				Config:      testAccSlsIngestProcessorSecondProjectConfig(secondProjectName, recreatedProcessorName, updatedDisplayName, updatedSpl, "ignore"),
				ExpectError: regexp.MustCompile(`(?s)parse_fail.*must be one of`),
			},
			{
				// configuration is required and must contain exactly one block.
				Config:      testAccSlsIngestProcessorMissingConfigurationConfig(secondProjectName, recreatedProcessorName, updatedDisplayName),
				ExpectError: regexp.MustCompile(`must have a configuration value|configuration must be configured`),
			},
			{
				// configuration.spl is required even when the containing block is present.
				Config:      testAccSlsIngestProcessorMissingSplConfig(secondProjectName, recreatedProcessorName, updatedDisplayName),
				ExpectError: regexp.MustCompile(`(?s)Missing required argument.*configuration\s*\{.*The argument "spl" is required`),
			},
			{
				// display_name is required.
				Config:      testAccSlsIngestProcessorMissingDisplayNameConfig(secondProjectName, recreatedProcessorName, updatedSpl),
				ExpectError: regexp.MustCompile(`display_name`),
			},
			{
				// Two configuration blocks exceed the exactly-one-block contract.
				Config:      testAccSlsIngestProcessorDuplicateConfigurationConfig(secondProjectName, recreatedProcessorName, updatedDisplayName),
				ExpectError: regexp.MustCompile(`list must contain at most 1 elements`),
			},
			{
				// A dynamic block expanding to zero elements produces an absent
				// configuration list, which is rejected at plan time before any API
				// call (required-block validator or SizeAtLeast(1)).
				Config:      testAccSlsIngestProcessorEmptyDynamicConfigurationConfig(secondProjectName, recreatedProcessorName, updatedDisplayName),
				ExpectError: regexp.MustCompile(`must have a configuration value|list must contain at least 1 elements`),
			},
			{
				// Restore a valid configuration after the negative ExpectError steps:
				// the test framework reuses the last configuration for the post-test
				// destroy, and an intentionally invalid config would fail the destroy.
				Config: testAccSlsIngestProcessorSecondProjectConfig(secondProjectName, recreatedProcessorName, updatedDisplayName, updatedSpl),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "id", secondProjectName+":"+recreatedProcessorName),
				),
			},
		},
	})
}

func TestAccAliCloudSlsIngestProcessor_complete0(t *testing.T) {
	resourceId := "alicloud_sls_ingest_processor.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	projectName := fmt.Sprintf("tf-testacc-slsip-complete-%d", rand)
	processorName := fmt.Sprintf("tf-testacc-proc-complete-%d", rand)
	displayName := fmt.Sprintf("tf-testacc-ingest-complete-%d", rand)
	updatedDisplayName := fmt.Sprintf("tf-testacc-ingest-complete-updated-%d", rand)
	description := fmt.Sprintf("tf-testacc-complete-description-%d", rand)
	updatedDescription := fmt.Sprintf("tf-testacc-complete-description-updated-%d", rand)
	spl := "* | project content"
	updatedSpl := "* | project content, status"

	t.Setenv("DEBUG", "terraform")
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckSlsIngestProcessorDestroy,
		Steps: []resource.TestStep{
			{
				// Complete configuration sets every configurable attribute directly
				// on create.
				Config: testAccSlsIngestProcessorConfig(projectName, processorName, displayName, description, spl, "keep"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					testAccCheckSlsIngestProcessorReadBack(resourceId),
					resource.TestCheckResourceAttr(resourceId, "id", projectName+":"+processorName),
					resource.TestCheckResourceAttr(resourceId, "project_name", projectName),
					resource.TestCheckResourceAttr(resourceId, "processor_name", processorName),
					resource.TestCheckResourceAttr(resourceId, "display_name", displayName),
					resource.TestCheckResourceAttr(resourceId, "description", description),
					resource.TestCheckResourceAttr(resourceId, "configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.spl", spl),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.parse_fail", "keep"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSlsIngestProcessorConfig(projectName, processorName, updatedDisplayName, updatedDescription, updatedSpl, "drop"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					testAccCheckSlsIngestProcessorReadBack(resourceId),
					resource.TestCheckResourceAttr(resourceId, "display_name", updatedDisplayName),
					resource.TestCheckResourceAttr(resourceId, "description", updatedDescription),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.spl", updatedSpl),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.parse_fail", "drop"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Setting description to an explicit empty string clears it and
				// parse_fail switches back to keep.
				Config: testAccSlsIngestProcessorExplicitDescriptionConfig(projectName, processorName, updatedDisplayName, "", updatedSpl, "keep"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSlsIngestProcessorExists(resourceId),
					testAccCheckSlsIngestProcessorReadBack(resourceId),
					resource.TestCheckResourceAttr(resourceId, "description", ""),
					resource.TestCheckResourceAttr(resourceId, "configuration.0.parse_fail", "keep"),
				),
			},
			{
				// An imported processor whose remote description is empty is
				// read back as an empty string, matching the explicit empty
				// configuration.
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An import-block plan against the explicit empty description
				// fails the step unless importing the processor produces no
				// changes.
				ResourceName:    resourceId,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				Config:          testAccSlsIngestProcessorExplicitDescriptionConfig(projectName, processorName, updatedDisplayName, "", updatedSpl, "keep"),
			},
		},
	})
}

func testAccSlsIngestProcessorAPIClient() *client.AliyunClient {
	return acctest.Provider.Meta().(*client.AliyunClient)
}

func testAccSlsIngestProcessorIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	if testAccSlsIngestProcessorHTTPStatus(sdkErr) != http.StatusNotFound {
		return false
	}
	switch testAccSlsIngestProcessorErrorCode(sdkErr) {
	case "ProcessorNotExist", "ProjectNotExist":
		return true
	}
	return false
}

func testAccSlsIngestProcessorHTTPStatus(sdkErr *tea.SDKError) int {
	status := tea.IntValue(sdkErr.StatusCode)
	if data := tea.StringValue(sdkErr.Data); data != "" {
		var payload struct {
			HttpCode   int `json:"httpCode"`
			StatusCode int `json:"statusCode"`
		}
		if json.Unmarshal([]byte(data), &payload) == nil {
			if payload.HttpCode >= http.StatusBadRequest {
				return payload.HttpCode
			}
			if payload.StatusCode >= http.StatusBadRequest {
				return payload.StatusCode
			}
		}
	}
	return status
}

func testAccSlsIngestProcessorErrorCode(sdkErr *tea.SDKError) string {
	if code := tea.StringValue(sdkErr.Code); code != "" {
		return code
	}
	if data := tea.StringValue(sdkErr.Data); data != "" {
		var payload struct {
			ErrorCode string `json:"errorCode"`
			Code      string `json:"Code"`
		}
		if json.Unmarshal([]byte(data), &payload) == nil {
			if payload.ErrorCode != "" {
				return payload.ErrorCode
			}
			return payload.Code
		}
	}
	return ""
}

func testAccSlsIngestProcessorGet(projectName, processorName string) (map[string]interface{}, error) {
	aliyunClient := testAccSlsIngestProcessorAPIClient()
	hostMap := map[string]*string{"project": helper.StringPointer(projectName)}
	query := map[string]*string{}
	pathName := fmt.Sprintf("/ingestprocessors/%s", processorName)
	response, err := aliyunClient.DoWithContext(context.Background(), "Sls", helper.RoaParam("GET", "2020-12-30", "GetIngestProcessor", pathName), query, nil, nil, hostMap)
	logs.AddDebug("GetIngestProcessor", response)
	return response, err
}

func testAccSlsIngestProcessorList(projectName, processorName string) (map[string]interface{}, error) {
	aliyunClient := testAccSlsIngestProcessorAPIClient()
	hostMap := map[string]*string{"project": helper.StringPointer(projectName)}
	query := map[string]*string{"processorName": helper.StringPointer(processorName)}
	response, err := aliyunClient.DoWithContext(context.Background(), "Sls", helper.RoaParam("GET", "2020-12-30", "ListIngestProcessors", "/ingestprocessors"), query, nil, nil, hostMap)
	logs.AddDebug("ListIngestProcessors", response)
	return response, err
}

func testAccSlsIngestProcessorFindInList(projectName, processorName string) (map[string]interface{}, error) {
	response, err := testAccSlsIngestProcessorList(projectName, processorName)
	if err != nil {
		return nil, err
	}
	raw, ok := response["processors"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("ListIngestProcessors response for %s has no processors field: %v", projectName, response)
	}
	processors, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ListIngestProcessors processors field has type %T, want list", raw)
	}
	var matched map[string]interface{}
	for _, entry := range processors {
		item, ok := entry.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("ListIngestProcessors entry has type %T, want object", entry)
		}
		if name, _ := item["processorName"].(string); name != processorName {
			continue
		}
		if matched != nil {
			return nil, fmt.Errorf("ListIngestProcessors returned duplicate entries for %s:%s", projectName, processorName)
		}
		matched = item
	}
	if matched == nil {
		return nil, fmt.Errorf("processor %s:%s not found in ListIngestProcessors response: %v", projectName, processorName, response)
	}
	return matched, nil
}

func testAccSlsIngestProcessorObservedFields(object map[string]interface{}) map[string]string {
	configuration, _ := object["configuration"].(map[string]interface{})
	return map[string]string{
		"processor_name":             testAccSlsIngestProcessorString(object, "processorName"),
		"display_name":               testAccSlsIngestProcessorString(object, "displayName"),
		"description":                testAccSlsIngestProcessorString(object, "description"),
		"configuration.0.spl":        testAccSlsIngestProcessorString(configuration, "spl"),
		"configuration.0.parse_fail": testAccSlsIngestProcessorString(configuration, "parseFail"),
	}
}

func testAccSlsIngestProcessorString(object map[string]interface{}, key string) string {
	value, _ := object[key].(string)
	return value
}

func testAccCheckSlsIngestProcessorReadBack(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is not found in state", resourceId)
		}
		projectName, processorName, err := testAccSlsIngestProcessorSplitID(rs.Primary.ID)
		if err != nil {
			return err
		}
		getObject, err := testAccSlsIngestProcessorGet(projectName, processorName)
		if err != nil {
			return fmt.Errorf("describing ingest processor %s: %s", rs.Primary.ID, err)
		}
		listObject, err := testAccSlsIngestProcessorFindInList(projectName, processorName)
		if err != nil {
			return fmt.Errorf("listing ingest processor %s: %s", rs.Primary.ID, err)
		}
		getFields := testAccSlsIngestProcessorObservedFields(getObject)
		listFields := testAccSlsIngestProcessorObservedFields(listObject)
		for _, key := range []string{"processor_name", "display_name", "description", "configuration.0.spl", "configuration.0.parse_fail"} {
			if getFields[key] != listFields[key] {
				return fmt.Errorf("ingest processor %s %s differs between Get (%q) and List (%q)", rs.Primary.ID, key, getFields[key], listFields[key])
			}
			if stateValue := rs.Primary.Attributes[key]; stateValue != getFields[key] {
				return fmt.Errorf("ingest processor %s state %s = %q, GetIngestProcessor returned %q", rs.Primary.ID, key, stateValue, getFields[key])
			}
		}
		if stateValue := rs.Primary.Attributes["project_name"]; stateValue != projectName {
			return fmt.Errorf("ingest processor %s state project_name = %q, want %q", rs.Primary.ID, stateValue, projectName)
		}
		return nil
	}
}

func testAccSlsIngestProcessorDeleteOutOfBand(projectName, processorName string) error {
	aliyunClient := testAccSlsIngestProcessorAPIClient()
	hostMap := map[string]*string{"project": helper.StringPointer(projectName)}
	query := map[string]*string{}
	_, err := aliyunClient.Do("Sls", helper.RoaParam("DELETE", "2020-12-30", "DeleteIngestProcessor", fmt.Sprintf("/ingestprocessors/%s", processorName)), query, nil, nil, hostMap, false)
	return err
}

func testAccSlsIngestProcessorSplitID(id string) (string, string, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("unexpected alicloud_sls_ingest_processor ID %q, expected <project_name>:<processor_name>", id)
	}
	return parts[0], parts[1], nil
}

func testAccCheckSlsIngestProcessorExists(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s is not found in state", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no ID is set for %s", resourceId)
		}
		projectName, processorName, err := testAccSlsIngestProcessorSplitID(rs.Primary.ID)
		if err != nil {
			return err
		}
		object, err := testAccSlsIngestProcessorGet(projectName, processorName)
		if err != nil {
			return fmt.Errorf("describing ingest processor %s: %s", rs.Primary.ID, err)
		}
		if len(object) == 0 {
			return fmt.Errorf("ingest processor %s was returned with an empty response", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckSlsIngestProcessorNotFound(projectName, processorName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		object, err := testAccSlsIngestProcessorGet(projectName, processorName)
		if err == nil {
			return fmt.Errorf("ingest processor %s:%s still exists: %v", projectName, processorName, object)
		}
		if testAccSlsIngestProcessorIsNotFound(err) {
			return nil
		}
		return fmt.Errorf("describing ingest processor %s:%s failed: %s", projectName, processorName, err)
	}
}

func testAccCheckSlsIngestProcessorDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_sls_ingest_processor" {
			continue
		}
		projectName, processorName, err := testAccSlsIngestProcessorSplitID(rs.Primary.ID)
		if err != nil {
			return err
		}
		object, err := testAccSlsIngestProcessorGet(projectName, processorName)
		if err != nil {
			if testAccSlsIngestProcessorIsNotFound(err) {
				continue
			}
			return fmt.Errorf("describing ingest processor %s failed: %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("ingest processor %s still exists: %v", rs.Primary.ID, object)
	}
	return nil
}

func testAccSlsIngestProcessorConfig(projectName, processorName, displayName, description, spl, parseFail string) string {
	descriptionLine := ""
	if description != "" {
		descriptionLine = fmt.Sprintf("  description    = \"%s\"\n", description)
	}
	parseFailLine := ""
	if parseFail != "" {
		parseFailLine = fmt.Sprintf("    parse_fail = \"%s\"\n", parseFail)
	}
	return fmt.Sprintf(`
resource "alicloud_log_project" "default" {
  project_name = "%s"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.default.project_name
  processor_name = "%s"
  display_name   = "%s"
%s
  configuration {
    spl = "%s"
%s  }
}
`, projectName, processorName, displayName, descriptionLine, spl, parseFailLine)
}

func testAccSlsIngestProcessorExplicitDescriptionConfig(projectName, processorName, displayName, description, spl, parseFail string) string {
	parseFailLine := ""
	if parseFail != "" {
		parseFailLine = fmt.Sprintf("    parse_fail = \"%s\"\n", parseFail)
	}
	return fmt.Sprintf(`
resource "alicloud_log_project" "default" {
  project_name = "%s"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.default.project_name
  processor_name = "%s"
  display_name   = "%s"
  description    = "%s"

  configuration {
    spl = "%s"
%s  }
}
`, projectName, processorName, displayName, description, spl, parseFailLine)
}

func testAccSlsIngestProcessorSecondProjectConfig(projectName, processorName, displayName, spl string, parseFail ...string) string {
	parseFailLine := ""
	if len(parseFail) > 0 && parseFail[0] != "" {
		parseFailLine = fmt.Sprintf("    parse_fail = \"%s\"\n", parseFail[0])
	}
	return fmt.Sprintf(`
resource "alicloud_log_project" "second" {
  project_name = "%s"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.second.project_name
  processor_name = "%s"
  display_name   = "%s"

  configuration {
    spl = "%s"
%s  }
}
`, projectName, processorName, displayName, spl, parseFailLine)
}

func testAccSlsIngestProcessorMissingConfigurationConfig(projectName, processorName, displayName string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "second" {
  project_name = "%s"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.second.project_name
  processor_name = "%s"
  display_name   = "%s"
}
`, projectName, processorName, displayName)
}

func testAccSlsIngestProcessorMissingSplConfig(projectName, processorName, displayName string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "second" {
  project_name = "%s"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.second.project_name
  processor_name = "%s"
  display_name   = "%s"

  configuration {
    parse_fail = "keep"
  }
}
`, projectName, processorName, displayName)
}

func testAccSlsIngestProcessorDuplicateConfigurationConfig(projectName, processorName, displayName string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "second" {
  project_name = "%s"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.second.project_name
  processor_name = "%s"
  display_name   = "%s"

  configuration {
    spl = "* | project content"
  }

  configuration {
    spl = "* | project content, status"
  }
}
`, projectName, processorName, displayName)
}

func testAccSlsIngestProcessorEmptyDynamicConfigurationConfig(projectName, processorName, displayName string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "second" {
  project_name = "%s"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.second.project_name
  processor_name = "%s"
  display_name   = "%s"

  dynamic "configuration" {
    for_each = []
    content {
      spl = "* | project content"
    }
  }
}
`, projectName, processorName, displayName)
}

func testAccSlsIngestProcessorMissingDisplayNameConfig(projectName, processorName, spl string) string {
	return fmt.Sprintf(`
resource "alicloud_log_project" "second" {
  project_name = "%s"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.second.project_name
  processor_name = "%s"

  configuration {
    spl = "%s"
  }
}
`, projectName, processorName, spl)
}
