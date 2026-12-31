// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package paiflow

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"gopkg.in/yaml.v2"
)

func ResourcePaiFlowPipeline() *schema.Resource {
	return &schema.Resource{
		Create: resourcePaiFlowPipelineCreate,
		Read:   resourcePaiFlowPipelineRead,
		Update: resourcePaiFlowPipelineUpdate,
		Delete: resourcePaiFlowPipelineDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"manifest": {
				Type:             schema.TypeString,
				Required:         true,
				StateFunc:        paiFlowPipelineManifestStateFunc,
				DiffSuppressFunc: paiFlowPipelineManifestDiffSuppressFunc,
				ValidateFunc:     validators.ValidateYamlString,
			},
			"workspace_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourcePaiFlowPipelineCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := fmt.Sprintf("/api/v1/pipelines")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	request["WorkspaceId"] = d.Get("workspace_id")
	manifest, err := paiFlowPipelineManifestForRequest(d.Get("manifest"))
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_pai_flow_pipeline", action, errs.ProviderERROR)
	}
	request["Manifest"] = manifest
	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("PAIFlow", "2021-02-02", action, query, nil, body, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_pai_flow_pipeline", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.PipelineId", response)
	d.SetId(fmt.Sprint(id))

	return resourcePaiFlowPipelineRead(d, meta)
}

func resourcePaiFlowPipelineRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	paiFlowService := NewService(client)

	objectRaw, err := paiFlowService.DescribePaiFlowPipeline(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_pai_flow_pipeline DescribePaiFlowPipeline Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["GmtCreateTime"])
	d.Set("manifest", objectRaw["Manifest"])
	d.Set("workspace_id", objectRaw["WorkspaceId"])

	return nil
}

const (
	paiFlowPipelineManifestMetadataKey     = "metadata"
	paiFlowPipelineManifestMetadataUUIDKey = "uuid"
)

// paiFlowPipelineManifestStateFunc canonicalizes the configured manifest and removes the
// server-managed top-level metadata.uuid so the planned value is directly comparable with the
// manifest returned by the service.
func paiFlowPipelineManifestStateFunc(v interface{}) string {
	normalized, err := validators.NormalizeYamlString(v)
	if err != nil {
		return normalized
	}
	stripped, err := normalizePaiFlowPipelineManifest(normalized)
	if err != nil {
		return normalized
	}
	return stripped
}

// paiFlowPipelineManifestForRequest returns the manifest submitted by Create and Update, applying
// the same removal of the server-managed top-level metadata.uuid used for planning and comparison.
func paiFlowPipelineManifestForRequest(v interface{}) (string, error) {
	manifest, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("manifest must be a string, got %T", v)
	}
	return normalizePaiFlowPipelineManifest(manifest)
}

// paiFlowPipelineManifestDiffSuppressFunc compares pipeline manifests semantically after
// removing the top-level metadata.uuid. The PAIFlow service manages that field: GetPipeline
// injects and refreshes it, Read stores the returned manifest verbatim, and a verbatim
// comparison with the configuration never converges.
func paiFlowPipelineManifestDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	oldManifest, err := normalizePaiFlowPipelineManifest(old)
	if err != nil {
		log.Printf("[DEBUG] %s: failed to normalize the old manifest: %s", k, err)
		return false
	}
	newManifest, err := normalizePaiFlowPipelineManifest(new)
	if err != nil {
		log.Printf("[DEBUG] %s: failed to normalize the new manifest: %s", k, err)
		return false
	}
	equal, err := helper.CompareYamlTemplateAreEquivalent(oldManifest, newManifest)
	if err != nil {
		log.Printf("[DEBUG] %s: failed to compare manifests: %s", k, err)
		return false
	}
	return equal
}

// normalizePaiFlowPipelineManifest removes the server-managed top-level metadata.uuid from a
// pipeline manifest so the configured and read-back values can be compared and submitted
// without that field. Nested pipeline metadata.uuid values are user configuration and are
// kept; a metadata mapping left empty is dropped so it stays equivalent to a manifest without
// metadata. A manifest that needs no normalization is returned unchanged.
func normalizePaiFlowPipelineManifest(manifest string) (string, error) {
	if strings.TrimSpace(manifest) == "" {
		return manifest, nil
	}

	var object interface{}
	if err := yaml.Unmarshal([]byte(manifest), &object); err != nil {
		return manifest, err
	}

	root, ok := object.(map[interface{}]interface{})
	if !ok {
		return manifest, nil
	}
	metadata, ok := root[paiFlowPipelineManifestMetadataKey].(map[interface{}]interface{})
	if !ok {
		return manifest, nil
	}
	_, hasUUID := metadata[paiFlowPipelineManifestMetadataUUIDKey]
	if !hasUUID && len(metadata) > 0 {
		return manifest, nil
	}
	delete(metadata, paiFlowPipelineManifestMetadataUUIDKey)
	if len(metadata) == 0 {
		delete(root, paiFlowPipelineManifestMetadataKey)
	}

	normalized, err := yaml.Marshal(object)
	if err != nil {
		return manifest, err
	}
	return string(normalized), nil
}

func resourcePaiFlowPipelineUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]*string
	var body map[string]interface{}
	update := false

	var err error
	PipelineId := d.Id()
	action := fmt.Sprintf("/api/v1/pipelines/%s", PipelineId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})
	request["PipelineId"] = d.Id()

	if d.HasChange("manifest") {
		update = true
	}
	manifest, err := paiFlowPipelineManifestForRequest(d.Get("manifest"))
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.ProviderERROR)
	}
	request["Manifest"] = manifest
	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPut("PAIFlow", "2021-02-02", action, query, nil, body, true)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourcePaiFlowPipelineRead(d, meta)
}

func resourcePaiFlowPipelineDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	PipelineId := d.Id()
	action := fmt.Sprintf("/api/v1/pipelines/%s", PipelineId)
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	var err error
	request = make(map[string]interface{})
	request["PipelineId"] = d.Id()

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RoaDelete("PAIFlow", "2021-02-02", action, query, nil, nil, true)

		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"404"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}
