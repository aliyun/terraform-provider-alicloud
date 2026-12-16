package oss

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceAlicloudOssBucketReplication() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudOssBucketReplicationCreate,
		Read:   resourceAlicloudOssBucketReplicationRead,
		Update: resourceAlicloudOssBucketReplicationUpdate,
		Delete: resourceAlicloudOssBucketReplicationDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(20 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
		CustomizeDiff: func(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
			return validateIncrementalDeleteMarkerRawConfig(diff.GetRawConfig(), diff.Id() != "")
		},
		Schema: map[string]*schema.Schema{
			"bucket": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"rule_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"prefix_set": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"prefixes": {
							Type:     schema.TypeList,
							Required: true,
							ForceNew: true,
							Elem:     &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.StringLenBetween(0, 1023)},
						},
					},
				},
			},
			"action": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"destination": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"bucket": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"location": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"transfer_type": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},
			"historical_object_replication": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				ValidateFunc: validation.StringInSlice([]string{
					"enabled",
					"disabled",
				}, false),
			},
			"sync_role": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"source_selection_criteria": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"sse_kms_encrypted_objects": {
							Type:     schema.TypeList,
							Optional: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"status": {
										Type:     schema.TypeString,
										Optional: true,
										ForceNew: true,
										ValidateFunc: validation.StringInSlice([]string{
											"Enabled",
											"Disabled",
										}, false),
									},
								},
							},
						},
						"incremental_delete_marker": {
							Type:     schema.TypeList,
							Optional: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Optional so the field stays an additive
									// change; an empty block is rejected at
									// plan time by the CustomizeDiff below, so
									// the ForceNew replacement never destroys
									// the live rule before the error surfaces.
									// A status computed from another resource
									// is unknown at plan time; it is only
									// deferred for a fresh create with a known
									// non-DELETE action and re-validated at
									// apply time. Replacing an existing rule
									// requires a known status so a ForceNew
									// replacement cannot destroy the live rule
									// before an invalid resolved value fails.
									"status": {
										Type:         schema.TypeString,
										Optional:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"Enabled", "Disabled"}, false),
									},
								},
							},
						},
					},
				},
			},
			"encryption_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"replica_kms_key_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
					},
				},
			},
			"progress": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"historical_object": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"new_object": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"rtc": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"enabled": {
							Type:     schema.TypeBool,
							Required: true,
						},
					},
				},
			},
		},
	}
}

// validateIncrementalDeleteMarkerRawConfig rejects invalid
// incremental_delete_marker configurations at plan time: an empty block, and
// status=Disabled combined with an action that contains DELETE (OSS rejects
// that combination, so a ForceNew replacement must fail before deleting the
// live rule). status stays Optional in the schema so the field remains an
// additive change. A computed status or container is allowed only for a fresh
// create. Replacing an existing rule requires known containers and status; an
// unknown/DELETE action also requires a known status, so a ForceNew replacement
// cannot delete the live rule before an invalid resolved value fails. The
// resolved rule is re-validated by validateIncrementalDeleteMarkerRuleStatus
// before it is sent to OSS.
func validateIncrementalDeleteMarkerRawConfig(raw cty.Value, hasExisting bool) error {
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() {
		return nil
	}
	criteria := raw.GetAttr("source_selection_criteria")
	if criteria.IsNull() {
		return nil
	}
	if !criteria.IsKnown() {
		if hasExisting {
			return fmt.Errorf("source_selection_criteria and incremental_delete_marker must be known at plan time when replacing an existing rule")
		}
		return nil
	}
	if criteria.LengthInt() == 0 {
		return nil
	}
	action := raw.GetAttr("action")
	actionKnown := action.IsKnown()
	actionValue := ""
	if actionKnown && !action.IsNull() {
		actionValue = action.AsString()
	}
	for _, criterion := range criteria.AsValueSlice() {
		if criterion.IsNull() {
			continue
		}
		if !criterion.IsKnown() {
			if hasExisting {
				return fmt.Errorf("source_selection_criteria and incremental_delete_marker must be known at plan time when replacing an existing rule")
			}
			continue
		}
		markers := criterion.GetAttr("incremental_delete_marker")
		if markers.IsNull() {
			continue
		}
		if !markers.IsKnown() {
			if hasExisting {
				return fmt.Errorf("source_selection_criteria and incremental_delete_marker must be known at plan time when replacing an existing rule")
			}
			continue
		}
		if markers.LengthInt() == 0 {
			continue
		}
		for _, marker := range markers.AsValueSlice() {
			if marker.IsNull() {
				continue
			}
			if !marker.IsKnown() {
				if hasExisting {
					return fmt.Errorf("source_selection_criteria and incremental_delete_marker must be known at plan time when replacing an existing rule")
				}
				continue
			}
			status := marker.GetAttr("status")
			if status.IsKnown() && (status.IsNull() || strings.TrimSpace(status.AsString()) == "") {
				return fmt.Errorf("status must be set to \"Enabled\" or \"Disabled\" when the incremental_delete_marker block is configured")
			}
			if !status.IsKnown() {
				// Unknown status can resolve to an illegal value or to
				// Disabled at apply time; a ForceNew replacement would delete
				// the live rule before apply-time validation runs. Only allow
				// an unknown status for a fresh create with an action known not
				// to contain DELETE.
				if hasExisting || !actionKnown || actionContainsDeleteAction(actionValue) {
					return fmt.Errorf("incremental_delete_marker.status must be known at plan time when replacing an existing rule or when action contains \"DELETE\" or is unknown")
				}
				continue
			}
			if status.AsString() == "Disabled" {
				if !actionKnown {
					return fmt.Errorf("action must be known at plan time when incremental_delete_marker.status is \"Disabled\"")
				}
				if actionContainsDeleteAction(actionValue) {
					return fmt.Errorf("action must not contain \"DELETE\" when incremental_delete_marker.status is \"Disabled\"")
				}
			}
		}
	}
	return nil
}

// actionContainsDeleteAction reports whether the replication action includes
// DELETE. An omitted action defaults to ALL in OSS, which also includes DELETE.
func actionContainsDeleteAction(action string) bool {
	if strings.TrimSpace(action) == "" {
		return true
	}
	for _, operation := range strings.Split(action, ",") {
		switch strings.ToUpper(strings.TrimSpace(operation)) {
		case "DELETE", "ALL":
			return true
		}
	}
	return false
}

// validateIncrementalDeleteMarkerRuleStatus re-validates the incremental
// delete marker status at apply time, after a computed expression has
// resolved for a fresh create: the plan-time check only defers unknown values
// in that safe create path, so the value that goes into the
// PutBucketReplication request is checked here.
func validateIncrementalDeleteMarkerRuleStatus(rule ReplicationRule) error {
	if rule.SourceSelectionCriteria == nil || rule.SourceSelectionCriteria.IncrementalDeleteMarker == nil {
		return nil
	}
	status := rule.SourceSelectionCriteria.IncrementalDeleteMarker.Status
	if status != "Enabled" && status != "Disabled" {
		return fmt.Errorf("status must be set to \"Enabled\" or \"Disabled\" when the incremental_delete_marker block is configured, got %q", status)
	}
	if status == "Disabled" && actionContainsDeleteAction(rule.Action) {
		return fmt.Errorf("action must not contain \"DELETE\" when incremental_delete_marker.status is \"Disabled\"")
	}
	return nil
}

type PrefixSetType struct {
	Prefixes []string `xml:"Prefix"`
}

type DestinationType struct {
	Bucket       string `xml:"Bucket"`
	Location     string `xml:"Location"`
	TransferType string `xml:"TransferType,omitempty"`
}

type SseKmsEncryptedObjectsType struct {
	Status string `xml:"Status"`
}

type IncrementalDeleteMarkerType struct {
	Status string `xml:"Status"`
}

type SourceSelectionCriteriaType struct {
	SseKmsEncryptedObjects  *SseKmsEncryptedObjectsType  `xml:"SseKmsEncryptedObjects,omitempty"`
	IncrementalDeleteMarker *IncrementalDeleteMarkerType `xml:"IncrementalDeleteMarker,omitempty"`
}

type EncryptionConfigurationType struct {
	ReplicaKmsKeyID string `xml:"ReplicaKmsKeyID,omitempty"`
}

type RtcType struct {
	Status string `xml:"Status,omitempty"`
}

type ReplicationRule struct {
	ID                          string                       `xml:"ID,omitempty"`
	Action                      string                       `xml:"Action,omitempty"`
	PrefixSet                   *PrefixSetType               `xml:"PrefixSet,omitempty"`
	Destination                 *DestinationType             `xml:"Destination"`
	HistoricalObjectReplication string                       `xml:"HistoricalObjectReplication,omitempty"`
	Status                      string                       `xml:"Status,omitempty"`
	SyncRole                    string                       `xml:"SyncRole,omitempty"`
	SourceSelectionCriteria     *SourceSelectionCriteriaType `xml:"SourceSelectionCriteria,omitempty"`
	EncryptionConfiguration     *EncryptionConfigurationType `xml:"EncryptionConfiguration,omitempty"`
	Rtc                         *RtcType                     `xml:"RTC,omitempty"`
}

type ReplicationConfiguration struct {
	XMLName xml.Name          `xml:"ReplicationConfiguration"`
	Rules   []ReplicationRule `xml:"Rule"`
}

type ReplicationProgress struct {
	XMLName          xml.Name `xml:"ReplicationProgress"`
	ID               string   `xml:"Rule>ID"`
	HistoricalObject string   `xml:"Rule>Progress>HistoricalObject"`
	NewObject        string   `xml:"Rule>Progress>NewObject"`
}

func expandReplicationRule(d *schema.ResourceData) ReplicationRule {
	r := d.Get("").(map[string]interface{})
	rule := ReplicationRule{}
	// ID
	if val, ok := r["rule_id"].(string); ok && val != "" {
		rule.ID = val
	}

	// Action
	if val, ok := r["action"].(string); ok && val != "" {
		rule.Action = val
	}

	// Status
	if val, ok := r["status"].(string); ok && val != "" {
		rule.Status = val
	}

	// HistoricalObjectReplication
	if val, ok := r["historical_object_replication"].(string); ok && val != "" {
		rule.HistoricalObjectReplication = val
	}

	// SyncRole
	if val, ok := r["sync_role"].(string); ok && val != "" {
		rule.SyncRole = val
	}

	// PrefixSet
	if val, ok := r["prefix_set"].([]interface{}); ok && len(val) > 0 && val[0] != nil {
		e := val[0].(map[string]interface{})
		i := PrefixSetType{}
		if v, ok := e["prefixes"]; ok {
			var prefixes []string
			for _, prefix := range v.([]interface{}) {
				prefixes = append(prefixes, prefix.(string))
			}
			i.Prefixes = prefixes
		}
		rule.PrefixSet = &i
	}

	// Destination
	if val, ok := r["destination"].([]interface{}); ok && len(val) > 0 && val[0] != nil {
		e := val[0].(map[string]interface{})
		i := DestinationType{}
		// Bucket
		if val, ok := e["bucket"].(string); ok && val != "" {
			i.Bucket = val
		}

		// Location
		if val, ok := e["location"].(string); ok && val != "" {
			i.Location = val
		}

		// TransferType
		if val, ok := e["transfer_type"].(string); ok && val != "" {
			i.TransferType = val
		}
		rule.Destination = &i
	}

	// SourceSelectionCriteria
	if val, ok := r["source_selection_criteria"].([]interface{}); ok && len(val) > 0 && val[0] != nil {
		e := val[0].(map[string]interface{})
		i := SourceSelectionCriteriaType{}
		//SseKmsEncryptedObjects
		if val1, ok := e["sse_kms_encrypted_objects"].([]interface{}); ok && len(val1) > 0 && val1[0] != nil {
			s := val1[0].(map[string]interface{})
			j := SseKmsEncryptedObjectsType{}
			if v, ok := s["status"].(string); ok && v != "" {
				j.Status = v
			}
			i.SseKmsEncryptedObjects = &j
		}
		//IncrementalDeleteMarker
		if val1, ok := e["incremental_delete_marker"].([]interface{}); ok && len(val1) > 0 && val1[0] != nil {
			s := val1[0].(map[string]interface{})
			j := IncrementalDeleteMarkerType{}
			if v, ok := s["status"].(string); ok && v != "" {
				j.Status = v
			}
			i.IncrementalDeleteMarker = &j
		}
		rule.SourceSelectionCriteria = &i
	}

	// EncryptionConfiguration
	if val, ok := r["encryption_configuration"].([]interface{}); ok && len(val) > 0 && val[0] != nil {
		e := val[0].(map[string]interface{})
		i := EncryptionConfigurationType{}
		// ReplicaKmsKeyID
		if val, ok := e["replica_kms_key_id"].(string); ok && val != "" {
			i.ReplicaKmsKeyID = val
		}
		rule.EncryptionConfiguration = &i
	}

	// RTC
	if val, ok := r["rtc"].([]interface{}); ok && len(val) > 0 && val[0] != nil {
		e := val[0].(map[string]interface{})
		i := RtcType{}
		// use enabled to set status
		if val, ok := e["enabled"].(bool); ok && val {
			i.Status = "enabled"
		} else {
			i.Status = "disabled"
		}
		rule.Rtc = &i
	}

	return rule
}

func flattenReplicationRule(d *schema.ResourceData, rc *ReplicationConfiguration, rp map[string]interface{}, ruleId string) error {
	rule := make(map[string]interface{})
	for _, r := range rc.Rules {
		if r.ID != ruleId {
			continue
		}

		// ID
		if r.ID != "" {
			rule["rule_id"] = r.ID
		}

		// Action
		if r.Action != "" {
			rule["action"] = r.Action
		}

		// Status
		if r.Status != "" {
			rule["status"] = r.Status
		}

		// HistoricalObjectReplication
		if r.HistoricalObjectReplication != "" {
			rule["historical_object_replication"] = r.HistoricalObjectReplication
		}

		// SyncRole
		if r.SyncRole != "" {
			rule["sync_role"] = r.SyncRole
		}

		// PrefixSet
		if r.PrefixSet != nil {
			prefixSet := make(map[string]interface{})
			// prefixes
			if len(r.PrefixSet.Prefixes) != 0 {
				prefixSet["prefixes"] = r.PrefixSet.Prefixes
			}
			rule["prefix_set"] = []interface{}{prefixSet}
		}

		// Destination
		if r.Destination != nil {
			// GetBucketReplication does not echo Destination.TransferType, so
			// a rule written with a transfer type comes back with the field
			// absent. Overwriting the whole destination block would zero the
			// transfer type in state, and the block is ForceNew, so the rule
			// reports a perpetual difference and is recreated on every apply.
			// Keep the transfer type from the existing state when the rule
			// still targets the same destination bucket; a cloud-echoed value
			// always wins, and an empty prior state (import) stays empty.
			priorDestination := map[string]interface{}{}
			if v, ok := d.Get("destination").([]interface{}); ok && len(v) > 0 && v[0] != nil {
				if m, ok := v[0].(map[string]interface{}); ok {
					priorDestination = m
				}
			}
			destination := make(map[string]interface{})
			// Bucket
			if r.Destination.Bucket != "" {
				destination["bucket"] = r.Destination.Bucket
			}
			// Location
			if r.Destination.Location != "" {
				destination["location"] = r.Destination.Location
			}
			// TransferType
			if r.Destination.TransferType != "" {
				destination["transfer_type"] = r.Destination.TransferType
			} else if priorBucket, _ := priorDestination["bucket"].(string); r.Destination.Bucket != "" && priorBucket == r.Destination.Bucket {
				if v, ok := priorDestination["transfer_type"].(string); ok && v != "" {
					destination["transfer_type"] = v
				}
			}
			rule["destination"] = []interface{}{destination}
		}

		// SourceSelectionCriteria
		if r.SourceSelectionCriteria != nil {
			// GetBucketReplication only echoes the sub-blocks it does echo
			// (e.g. IncrementalDeleteMarker); the others (e.g.
			// SseKmsEncryptedObjects) come back absent. Overwriting the whole
			// block would zero those sub-blocks in state, so a rule written
			// with both reports a perpetual difference and is recreated on
			// every apply. Keep the unechoed sub-blocks from the existing
			// state instead.
			priorCriteria := map[string]interface{}{}
			if v, ok := d.Get("source_selection_criteria").([]interface{}); ok && len(v) > 0 && v[0] != nil {
				if m, ok := v[0].(map[string]interface{}); ok {
					priorCriteria = m
				}
			}
			sourceSelectionCriteria := make(map[string]interface{})
			if r.SourceSelectionCriteria.SseKmsEncryptedObjects != nil {
				sseKmsEncryptedObjects := make(map[string]interface{})
				if r.SourceSelectionCriteria.SseKmsEncryptedObjects.Status != "" {
					sseKmsEncryptedObjects["status"] = r.SourceSelectionCriteria.SseKmsEncryptedObjects.Status
				}
				sourceSelectionCriteria["sse_kms_encrypted_objects"] = []interface{}{sseKmsEncryptedObjects}
			} else if v, ok := priorCriteria["sse_kms_encrypted_objects"].([]interface{}); ok && len(v) > 0 && v[0] != nil {
				sourceSelectionCriteria["sse_kms_encrypted_objects"] = v
			}
			if r.SourceSelectionCriteria.IncrementalDeleteMarker != nil {
				incrementalDeleteMarker := make(map[string]interface{})
				if r.SourceSelectionCriteria.IncrementalDeleteMarker.Status != "" {
					incrementalDeleteMarker["status"] = r.SourceSelectionCriteria.IncrementalDeleteMarker.Status
				}
				sourceSelectionCriteria["incremental_delete_marker"] = []interface{}{incrementalDeleteMarker}
			} else if v, ok := priorCriteria["incremental_delete_marker"].([]interface{}); ok && len(v) > 0 && v[0] != nil {
				sourceSelectionCriteria["incremental_delete_marker"] = v
			}
			rule["source_selection_criteria"] = []interface{}{sourceSelectionCriteria}
		}

		// EncryptionConfiguration
		if r.EncryptionConfiguration != nil {
			encryptionConfiguration := make(map[string]interface{})
			if r.EncryptionConfiguration.ReplicaKmsKeyID != "" {
				encryptionConfiguration["replica_kms_key_id"] = r.EncryptionConfiguration.ReplicaKmsKeyID
			}
			rule["encryption_configuration"] = []interface{}{encryptionConfiguration}
		}

		// RTC
		rtc := make(map[string]interface{})
		rtc["enabled"] = false
		rtc["status"] = ""
		if r.Rtc != nil {
			rtc["status"] = r.Rtc.Status
			if r.Rtc.Status == "enabled" || r.Rtc.Status == "enabling" {
				rtc["enabled"] = true
			}
		}
		rule["rtc"] = []interface{}{rtc}

		//Progress
		if rp != nil {
			if val, ok := rp[r.ID].(*ReplicationProgress); ok && val != nil {
				progress := make(map[string]interface{})
				if val.HistoricalObject != "" {
					progress["historical_object"] = val.HistoricalObject
				}

				if val.NewObject != "" {
					progress["new_object"] = val.NewObject
				}
				rule["progress"] = []interface{}{progress}
			}
		}
	}

	for k, v := range rule {
		if err := d.Set(k, v); err != nil {
			return err
		}
	}

	return nil
}

func retrieveReplicationRules(client *connectivity.AliyunClient, bucket string) (*ReplicationConfiguration, error) {
	// Read the replication configuration
	var requestInfo *oss.Client
	raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		requestInfo = ossClient
		return ossClient.GetBucketReplication(bucket)
	})

	if err != nil {
		return nil, err
	}

	logs.AddDebug("GetBucketReplication", raw, requestInfo, map[string]interface{}{
		"bucketName": bucket,
	})

	var rc ReplicationConfiguration
	var body []byte = []byte(raw.(string))
	if err := xml.Unmarshal(body, &rc); err != nil {
		return nil, err
	}
	return &rc, nil
}

func isReplicationRuleExist(client *connectivity.AliyunClient, bucket string, ruleId string) (bool, error) {
	// Read the replication Progress by rule id
	_, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		return ossClient.GetBucketReplicationProgress(bucket, ruleId)
	})

	if err == nil {
		return true, nil
	}

	if errs.IsExpectedErrors(err, []string{"NoSuchReplicationRule", "NoSuchBucket"}) {
		return false, nil
	}

	return false, err
}

func retrieveReplicationRuleProgress(client *connectivity.AliyunClient, bucket string, ruleId string) (ReplicationProgress, error) {
	var rp ReplicationProgress
	var requestInfo *oss.Client

	// Read the replication Progress by rule id
	raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		requestInfo = ossClient
		return ossClient.GetBucketReplicationProgress(bucket, ruleId)
	})

	if err != nil {
		return rp, err
	}

	logs.AddDebug("GetBucketReplicationProgress", raw, requestInfo, map[string]interface{}{
		"bucketName": bucket,
		"ruleId":     ruleId,
	})

	var body []byte = []byte(raw.(string))
	if err := xml.Unmarshal(body, &rp); err != nil {
		return rp, errs.WrapErrorf(err, errs.DefaultErrorMsg, bucket, "Unmarshal XML", errs.AliyunOssGoSdk)
	}

	return rp, err
}

func hasProgressBlock(d *schema.ResourceData) bool {
	return true
}

func resourceAlicloudOssBucketReplicationCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	bucket := d.Get("bucket").(string)

	rules := make([]ReplicationRule, 0)
	rule := expandReplicationRule(d)
	// A status that was unknown at plan time defers validation, so the
	// resolved value is re-checked here before the rule is sent to OSS.
	if err := validateIncrementalDeleteMarkerRuleStatus(rule); err != nil {
		return err
	}
	rc := &ReplicationConfiguration{
		Rules: append(rules, rule),
	}

	bs, err := xml.Marshal(rc)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, bucket, "Marshal to XML", errs.AliyunOssGoSdk)
	}
	var xmlString string = string(bs[:])
	var requestInfo *oss.Client
	var replicationAlreadyExist bool
	var respHeader http.Header

	replicationAlreadyExist = false
	raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		requestInfo = ossClient
		return nil, ossClient.PutBucketReplication(bucket, xmlString, oss.GetResponseHeader(&respHeader))
	})
	if err != nil {
		if !errs.IsExpectedErrors(err, []string{"BucketReplicationAlreadyExist"}) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, bucket, "PutBucketReplication", errs.AliyunOssGoSdk)
		}
		replicationAlreadyExist = true
	}
	logs.AddDebug("PutBucketReplication", raw, requestInfo, map[string]interface{}{
		"bucketName":               bucket,
		"ReplicationConfiguration": xmlString,
		"ReplicationAlreadyExist":  replicationAlreadyExist,
	})

	var ruleId string
	if respHeader != nil {
		ruleId = respHeader.Get("x-oss-replication-rule-id")
	} else {
		ruleId = ""
	}
	if len(ruleId) == 0 {
		//OSS server does not return rule-id and only supports one rule currently, obtains rule id through GetBucketReplication
		rc, err = retrieveReplicationRules(client, bucket)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, bucket, "retrieveReplicationRules", errs.AliyunOssGoSdk)
		}
		ruleId = rc.Rules[0].ID
	}

	resourceId := fmt.Sprintf("%s%s%s", bucket, COLON_SEPARATED, ruleId)
	d.SetId(resourceId)
	// GetBucketReplicationProgress is guarded by a permission separate
	// from the rule APIs, so it must not be a hard prerequisite of
	// create: a principal that may put and read rules but not progress
	// still has to finish creating. OSS replication configuration is
	// eventually consistent as well — right after PutBucketReplication
	// GetBucketReplication may still report NoSuchReplicationConfiguration
	// or omit the new rule, and Read clears the id on that error. Wait
	// for the exact rule to appear in GetBucketReplication, the same
	// call Read uses, tolerating the temporary absence within the create
	// timeout. The id is already set, so a failing wait preserves it;
	// progress stays optional: Read fetches it best-effort and Delete
	// ignores its errors.
	if err := helper.Retry(context.Background(), d.Timeout(schema.TimeoutCreate),
		helper.DefaultReadPolicy().WithExtraRetryable(ossReplicationRuleNotVisibleRetryable), func() error {
			rc, err := retrieveReplicationRules(client, bucket)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"NoSuchReplicationConfiguration"}) {
					return fmt.Errorf("replication configuration of bucket %s is not yet visible: %w", bucket, errOssReplicationRuleNotVisible)
				}
				return err
			}
			for _, rule := range rc.Rules {
				if rule.ID == ruleId {
					return nil
				}
			}
			return fmt.Errorf("replication rule %s for bucket %s is not yet visible: %w", ruleId, bucket, errOssReplicationRuleNotVisible)
		}); err != nil {
		return errs.WrapErrorf(err, "waiting for replication rule %s for bucket %s to become visible", ruleId, bucket)
	}
	return resourceAlicloudOssBucketReplicationRead(d, meta)
}

// errOssReplicationRuleNotVisible marks the eventual-consistency window
// right after PutBucketReplication: GetBucketReplication may answer
// NoSuchReplicationConfiguration or a list without the new rule.
var errOssReplicationRuleNotVisible = errors.New("replication rule not yet visible")

// ossReplicationRuleNotVisibleRetryable keeps the create waiter polling the
// rule list: the wrapped sentinel and the raw NoSuchReplicationConfiguration
// both enter the unlimited custom budget. The old OSS SDK reports HTTP-level
// failures as the value-type oss.ServiceError, which ClassifyRetryError's
// type switch (tea.SDKError / RPC ServerError / common.Error / the
// HTTPStatusCode() interface) does not match, so its 429/5xx answers would
// otherwise be judged non-retryable and abort the wait on the first blip;
// classify them here so the waiter keeps polling within the create timeout.
func ossReplicationRuleNotVisibleRetryable(err error) bool {
	if errors.Is(err, errOssReplicationRuleNotVisible) ||
		errs.IsExpectedErrors(err, []string{"NoSuchReplicationConfiguration"}) {
		return true
	}
	if e, ok := err.(oss.ServiceError); ok {
		return e.StatusCode == http.StatusTooManyRequests ||
			(e.StatusCode >= 500 && e.StatusCode <= 599)
	}
	return false
}

func resourceAlicloudOssBucketReplicationRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	bucket := parts[0]
	ruleId := parts[1]

	// Read the replication configuration
	rc, err := retrieveReplicationRules(client, bucket)

	if errs.IsExpectedErrors(err, []string{"NoSuchReplicationConfiguration", "NoSuchBucket"}) {
		log.Printf("[WARN] OSS Bucket Replication Configuration (%s) not found, removing from state", bucket)
		d.SetId("")
		return nil
	}

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, bucket, "retrieveReplicationRules", errs.AliyunOssGoSdk)
	}

	//Read the replication progress by rule id
	rule_progress := make(map[string]interface{})
	if hasProgressBlock(d) {
		if val, err := retrieveReplicationRuleProgress(client, bucket, ruleId); err == nil {
			rule_progress[ruleId] = &val
		}
	}

	// Update to resource data
	d.Set("bucket", bucket)
	err = flattenReplicationRule(d, rc, rule_progress, ruleId)
	if err != nil {
		return errs.WrapError(err)
	}
	return nil
}

func resourceAlicloudOssBucketReplicationUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	d.Partial(true)

	if d.HasChange("rtc") {
		if err := resourceAlicloudOssBucketReplicationRtcUpdate(client, d); err != nil {
			return errs.WrapError(err)
		}
	}

	d.Partial(false)
	return resourceAlicloudOssBucketReplicationRead(d, meta)
}

func resourceAlicloudOssBucketReplicationRtcUpdate(client *connectivity.AliyunClient, d *schema.ResourceData) error {
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	bucket := parts[0]
	ruleId := parts[1]

	config := d.Get("rtc").([]interface{})
	c := config[0].(map[string]interface{})

	enabled := "disabled"
	if v, ok := c["enabled"]; ok && v.(bool) {
		enabled = "enabled"
	}

	var requestInfo *oss.Client
	bucketRtc := oss.PutBucketRTC{
		RTC: &enabled,
		ID:  ruleId,
	}

	log.Printf("[DEBUG] Oss bucket: %s, RuleId: %s, put RTC: %#v", bucket, ruleId, bucketRtc)
	raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		requestInfo = ossClient
		return nil, ossClient.PutBucketRTC(bucket, bucketRtc)
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "PutBucketReplicationRtc", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("PutBucketReplicationRtc", raw, requestInfo, map[string]interface{}{
		"RuleId":      d.Id(),
		"RTC enabled": enabled,
	})
	return nil
}

func resourceAlicloudOssBucketReplicationDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	bucket := parts[0]
	ruleId := parts[1]

	var requestInfo *oss.Client
	raw, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		requestInfo = ossClient
		return nil, ossClient.DeleteBucketReplication(bucket, ruleId)
	})

	if errs.IsExpectedErrors(err, []string{"NoSuchReplicationConfiguration", "NoSuchBucket"}) {
		return nil
	}

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, bucket, "DeleteBucketReplication", errs.AliyunOssGoSdk)
	}
	logs.AddDebug("DeleteBucketReplication", raw, requestInfo, map[string]interface{}{
		"bucketName": bucket,
		"ruleId":     ruleId,
	})

	// wait until the replication configuration is closed
	_ = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		raw, _ := isReplicationRuleExist(client, bucket, ruleId)
		if raw {
			time.Sleep(time.Duration(10) * time.Second)
			return retry.RetryableError(errs.Error("in closing status"))
		}
		return nil
	})

	return nil
}
