package hbr

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var policyBindingSourceTypes = []string{"UDM_ECS", "NAS", "OSS", "File", "ECS_FILE", "OTS", "CPFS"}

const (
	policyBindingAlreadyBoundCode = "PolicyAlreadyBoundWithThisDataSource"
	policyBindingReconcileTimeout = 1 * time.Minute
)

func ResourcePolicyBinding() *schema.Resource {
	return &schema.Resource{
		Create: ResourcePolicyBindingCreate,
		Read:   ResourcePolicyBindingRead,
		Update: ResourcePolicyBindingUpdate,
		Delete: ResourcePolicyBindingDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: validatePolicyBindingCpfsSource,
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Read:   schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"advanced_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"oss_detail": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"ignore_archive_object": {
										Type:     schema.TypeBool,
										Optional: true,
									},
									"inventory_cleanup_policy": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"inventory_id": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"udm_detail": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"exclude_disk_id_list": {
										Type:     schema.TypeList,
										Optional: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"destination_kms_key_id": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"disk_id_list": {
										Type:     schema.TypeList,
										Optional: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
									"app_consistent": {
										Type:     schema.TypeBool,
										Optional: true,
									},
									"snapshot_group": {
										Type:     schema.TypeBool,
										Optional: true,
									},
									"ram_role_name": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"pre_script_path": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"post_script_path": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"enable_fs_freeze": {
										Type:     schema.TypeBool,
										Optional: true,
									},
									"timeout_in_seconds": {
										Type:     schema.TypeInt,
										Optional: true,
									},
									"enable_writers": {
										Type:     schema.TypeBool,
										Optional: true,
									},
								},
							},
						},
					},
				},
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cross_account_role_name": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"cross_account_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"SELF_ACCOUNT", "CROSS_ACCOUNT", "CROSS_ACCOUNT_BY_RD"}, false),
			},
			"cross_account_user_id": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
			},
			"data_source_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: policyBindingIdComponentValidator(),
			},
			"disabled": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"exclude": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"include": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"policy_binding_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"policy_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: policyBindingIdComponentValidator(),
			},
			"source": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"source_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice(policyBindingSourceTypes, false),
			},
			"speed_limit": {
				Type:     schema.TypeString,
				Optional: true,
			},
		},
	}
}

func validatePolicyBindingCpfsSource(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if !d.NewValueKnown("source_type") || !d.NewValueKnown("source") {
		return nil
	}
	return validatePolicyBindingCpfsSourceValue(d.Get("source_type").(string), d.Get("source").(string))
}

func validatePolicyBindingCpfsSourceValue(sourceType, source string) error {
	if sourceType == "CPFS" && strings.TrimSpace(source) == "" {
		return fmt.Errorf("source must be set and non-empty when source_type is CPFS")
	}
	return nil
}

func policyBindingIdComponentValidator() schema.SchemaValidateFunc {
	lengthCheck := validators.StringLenAtLeast(1)
	separatorCheck := validators.StringDoesNotContainAny(":")
	return func(i interface{}, k string) (ws []string, es []error) {
		w, e := lengthCheck(i, k)
		ws = append(ws, w...)
		es = append(es, e...)
		w, e = separatorCheck(i, k)
		ws = append(ws, w...)
		es = append(es, e...)
		return
	}
}

func parsePolicyBindingId(id string) (policyId, sourceType, dataSourceId string, err error) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("invalid resource id %q: expected <policy_id>:<source_type>:<data_source_id>, got %d colon-separated parts", id, len(parts))
	}
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			return "", "", "", fmt.Errorf("invalid resource id %q: policy_id, source_type and data_source_id must be non-empty", id)
		}
	}
	return parts[0], parts[1], parts[2], nil
}

// The three identity components stay Optional+Computed (the Breaking Change gate
// rejects optional-to-required on existing attributes), so Create enforces their
// non-empty, colon-free values itself before any request; TF_SKIP_RESOURCE_SCHEMA_VALIDATION
// downgrades the schema validators to warnings and this guard still applies.
func validatePolicyBindingIdentityForCreate(policyId, sourceType, dataSourceId string) error {
	if strings.TrimSpace(policyId) == "" || strings.Contains(policyId, ":") {
		return fmt.Errorf("invalid policy_id %q: it must be non-empty and must not contain \":\"", policyId)
	}
	if strings.TrimSpace(dataSourceId) == "" || strings.Contains(dataSourceId, ":") {
		return fmt.Errorf("invalid data_source_id %q: it must be non-empty and must not contain \":\"", dataSourceId)
	}
	for _, allowed := range policyBindingSourceTypes {
		if sourceType == allowed {
			return nil
		}
	}
	return fmt.Errorf("invalid source_type %q: expected one of %v", sourceType, policyBindingSourceTypes)
}

func policyBindingAdoptExisting(opCtx context.Context, aliyunClient *client.AliyunClient, id string, cause error, attempted bool) (map[string]interface{}, bool, error) {
	if !attempted {
		return nil, false, nil
	}
	if !errs.IsExpectedErrors(cause, []string{policyBindingAlreadyBoundCode}) && !client.RpcWriteOutcomeUnknown(opCtx, cause) {
		return nil, false, nil
	}
	// CreatePolicyBindings is not idempotent: when the request may have landed
	// (transport error, undecodable response, 5xx, timeout) or the data source is
	// already bound, look the binding up and adopt it instead of re-creating it.
	log.Printf("[WARN] CreatePolicyBindings for %s returned %v; checking whether the binding already exists", id, cause)
	deadline, _ := opCtx.Deadline()
	hbrServiceV2 := HbrServiceV2{client: aliyunClient}
	object, err := hbrServiceV2.DescribeHbrPolicyBindingWithContext(opCtx, id, time.Until(deadline))
	if err != nil {
		if errs.NotFoundError(err) {
			return nil, false, nil
		}
		return nil, false, errs.WrapErrorf(fmt.Errorf("create failed (%w); existence probe failed: %v", cause, err), errs.DefaultErrorMsg, id, "DescribePolicyBindings", errs.AlibabaCloudSdkGoERROR)
	}
	return object, true, nil
}

func policyBindingAdoptionValue(value interface{}) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func validatePolicyBindingAdoption(d *schema.ResourceData, object map[string]interface{}) error {
	for _, field := range []struct {
		name       string
		remoteName string
	}{
		{name: "cross_account_role_name", remoteName: "CrossAccountRoleName"},
		{name: "cross_account_type", remoteName: "CrossAccountType"},
		{name: "cross_account_user_id", remoteName: "CrossAccountUserId"},
	} {
		configured := policyBindingAdoptionValue(d.Get(field.name))
		if field.name == "cross_account_type" && configured == "" {
			continue
		}
		remote := policyBindingAdoptionValue(object[field.remoteName])
		if field.name == "cross_account_user_id" {
			if configured == "" {
				configured = "0"
			}
			if remote == "" {
				remote = "0"
			}
		}
		if configured != remote {
			return fmt.Errorf("cannot adopt existing policy binding: configured %s=%q differs from remote value %q; use matching identity attributes or import the binding", field.name, configured, remote)
		}
	}
	return nil
}

func policyBindingAdoptionAdvancedOptionsConfigured(d *schema.ResourceData) (bool, error) {
	raw := d.GetRawConfig()
	if raw == cty.NilVal {
		return len(d.Get("advanced_options").([]interface{})) > 0, nil
	}
	if !raw.IsKnown() || raw.IsNull() || !raw.Type().IsObjectType() || !raw.Type().HasAttribute("advanced_options") {
		return false, nil
	}
	value := raw.GetAttr("advanced_options")
	if !value.IsKnown() {
		return false, fmt.Errorf("cannot adopt existing policy binding: advanced_options must be known during apply")
	}
	return !value.IsNull(), nil
}

func policyBindingAdoptionJSON(value interface{}) (string, error) {
	if value == nil {
		value = map[string]interface{}{}
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func policyBindingConvergeAdoption(opCtx context.Context, d *schema.ResourceData, aliyunClient *client.AliyunClient, id string, object map[string]interface{}, configAdvancedOptions map[string]interface{}) error {
	policyId, sourceType, dataSourceId, err := parsePolicyBindingId(id)
	if err != nil {
		return err
	}
	request := map[string]interface{}{
		"PolicyId": policyId, "SourceType": sourceType, "DataSourceId": dataSourceId,
	}
	for _, field := range []struct {
		name        string
		remoteName  string
		requestName string
	}{
		{name: "disabled", remoteName: "Disabled", requestName: "Disabled"},
		{name: "include", remoteName: "Include", requestName: "Include"},
		{name: "exclude", remoteName: "Exclude", requestName: "Exclude"},
		{name: "source", remoteName: "Source", requestName: "Source"},
		{name: "speed_limit", remoteName: "SpeedLimit", requestName: "SpeedLimit"},
		{name: "policy_binding_description", remoteName: "PolicyBindingDescription", requestName: "PolicyBindingDescription"},
	} {
		configured, remote := policyBindingAdoptionValue(d.Get(field.name)), policyBindingAdoptionValue(object[field.remoteName])
		if field.name == "disabled" {
			if configured == "" {
				configured = "false"
			}
			if remote == "" {
				remote = "false"
			}
		}
		if configured != remote {
			request[field.requestName] = d.Get(field.name)
		}
	}
	advancedOptionsConfigured, err := policyBindingAdoptionAdvancedOptionsConfigured(d)
	if err != nil {
		return err
	}
	if advancedOptionsConfigured {
		plannedAdvancedOptions := configAdvancedOptions
		if plannedAdvancedOptions == nil {
			plannedAdvancedOptions = map[string]interface{}{}
		}
		planned, err := policyBindingAdoptionJSON(plannedAdvancedOptions)
		if err != nil {
			return err
		}
		remote, err := policyBindingAdoptionJSON(object["AdvancedOptions"])
		if err != nil {
			return err
		}
		if planned != remote {
			request["AdvancedOptions"] = planned
		}
	}
	if len(request) == 3 {
		return nil
	}
	deadline, _ := opCtx.Deadline()
	action := "UpdatePolicyBinding"
	response, err := helper.RetryWithPolicy(opCtx, aliyunClient.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return aliyunClient.RpcPostWithContextUseNumber(opCtx, "hbr", "2017-09-08", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func ResourcePolicyBindingCreate(d *schema.ResourceData, meta interface{}) error {
	policyId := d.Get("policy_id").(string)
	sourceType := d.Get("source_type").(string)
	dataSourceId := d.Get("data_source_id").(string)

	if err := validatePolicyBindingIdentityForCreate(policyId, sourceType, dataSourceId); err != nil {
		return err
	}
	if err := validatePolicyBindingCpfsSourceValue(sourceType, d.Get("source").(string)); err != nil {
		return err
	}
	client := meta.(*client.AliyunClient)

	action := "CreatePolicyBindings"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["PolicyId"] = policyId

	policyBindingListDataList := make(map[string]interface{})
	policyBindingListDataList["DataSourceId"] = dataSourceId
	policyBindingListDataList["SourceType"] = sourceType

	if v, ok := d.GetOkExists("disabled"); ok {
		policyBindingListDataList["Disabled"] = v
	}

	if v, ok := d.GetOkExists("include"); ok {
		policyBindingListDataList["Include"] = v
	}

	if v, ok := d.GetOkExists("cross_account_role_name"); ok {
		policyBindingListDataList["CrossAccountRoleName"] = v
	}

	if v, ok := d.GetOkExists("cross_account_user_id"); ok {
		policyBindingListDataList["CrossAccountUserId"] = v
	}

	if v, ok := d.GetOkExists("policy_binding_description"); ok {
		policyBindingListDataList["PolicyBindingDescription"] = v
	}

	if v, ok := d.GetOkExists("speed_limit"); ok {
		policyBindingListDataList["SpeedLimit"] = v
	}

	if v, ok := d.GetOkExists("source"); ok {
		policyBindingListDataList["Source"] = v
	}

	if v, ok := d.GetOkExists("cross_account_type"); ok {
		policyBindingListDataList["CrossAccountType"] = v
	}

	if v, ok := d.GetOkExists("exclude"); ok {
		policyBindingListDataList["Exclude"] = v
	}

	if v := d.Get("advanced_options"); !helper.IsNil(v) {
		advancedOptions := make(map[string]interface{})
		ossDetail := make(map[string]interface{})
		ignoreArchiveObject1, _ := jsonpath.Get("$[0].oss_detail[0].ignore_archive_object", d.Get("advanced_options"))
		if ignoreArchiveObject1 != nil && ignoreArchiveObject1 != "" {
			ossDetail["IgnoreArchiveObject"] = ignoreArchiveObject1
		}
		inventoryId1, _ := jsonpath.Get("$[0].oss_detail[0].inventory_id", d.Get("advanced_options"))
		if inventoryId1 != nil && inventoryId1 != "" {
			ossDetail["InventoryId"] = inventoryId1
		}
		inventoryCleanupPolicy1, _ := jsonpath.Get("$[0].oss_detail[0].inventory_cleanup_policy", d.Get("advanced_options"))
		if inventoryCleanupPolicy1 != nil && inventoryCleanupPolicy1 != "" {
			ossDetail["InventoryCleanupPolicy"] = inventoryCleanupPolicy1
		}

		if len(ossDetail) > 0 {
			advancedOptions["OssDetail"] = ossDetail
		}
		udmDetail := make(map[string]interface{})
		diskIdList1, _ := jsonpath.Get("$[0].udm_detail[0].disk_id_list", d.Get("advanced_options"))
		if diskIdList1 != nil && diskIdList1 != "" {
			udmDetail["DiskIdList"] = diskIdList1
		}
		excludeDiskIdList1, _ := jsonpath.Get("$[0].udm_detail[0].exclude_disk_id_list", d.Get("advanced_options"))
		if excludeDiskIdList1 != nil && excludeDiskIdList1 != "" {
			udmDetail["ExcludeDiskIdList"] = excludeDiskIdList1
		}
		destinationKmsKeyId1, _ := jsonpath.Get("$[0].udm_detail[0].destination_kms_key_id", d.Get("advanced_options"))
		if destinationKmsKeyId1 != nil && destinationKmsKeyId1 != "" {
			udmDetail["DestinationKmsKeyId"] = destinationKmsKeyId1
		}
		appConsistent1, _ := jsonpath.Get("$[0].udm_detail[0].app_consistent", d.Get("advanced_options"))
		if appConsistent1 != nil && appConsistent1 != "" {
			udmDetail["AppConsistent"] = appConsistent1
		}
		snapshotGroup1, _ := jsonpath.Get("$[0].udm_detail[0].snapshot_group", d.Get("advanced_options"))
		if snapshotGroup1 != nil && snapshotGroup1 != "" {
			udmDetail["SnapshotGroup"] = snapshotGroup1
		}
		ramRoleName1, _ := jsonpath.Get("$[0].udm_detail[0].ram_role_name", d.Get("advanced_options"))
		if ramRoleName1 != nil && ramRoleName1 != "" {
			udmDetail["RamRoleName"] = ramRoleName1
		}
		preScriptPath1, _ := jsonpath.Get("$[0].udm_detail[0].pre_script_path", d.Get("advanced_options"))
		if preScriptPath1 != nil && preScriptPath1 != "" {
			udmDetail["PreScriptPath"] = preScriptPath1
		}
		postScriptPath1, _ := jsonpath.Get("$[0].udm_detail[0].post_script_path", d.Get("advanced_options"))
		if postScriptPath1 != nil && postScriptPath1 != "" {
			udmDetail["PostScriptPath"] = postScriptPath1
		}
		enableFsFreeze1, _ := jsonpath.Get("$[0].udm_detail[0].enable_fs_freeze", d.Get("advanced_options"))
		if enableFsFreeze1 != nil && enableFsFreeze1 != "" {
			udmDetail["EnableFsFreeze"] = enableFsFreeze1
		}
		timeoutInSeconds1, _ := jsonpath.Get("$[0].udm_detail[0].timeout_in_seconds", d.Get("advanced_options"))
		if timeoutInSeconds1 != nil && timeoutInSeconds1 != "" {
			udmDetail["TimeoutInSeconds"] = timeoutInSeconds1
		}
		enableWriters1, _ := jsonpath.Get("$[0].udm_detail[0].enable_writers", d.Get("advanced_options"))
		if enableWriters1 != nil && enableWriters1 != "" {
			udmDetail["EnableWriters"] = enableWriters1
		}

		if len(udmDetail) > 0 {
			advancedOptions["UdmDetail"] = udmDetail
		}

		if len(advancedOptions) > 0 {
			policyBindingListDataList["AdvancedOptions"] = advancedOptions
		}
	}

	PolicyBindingListMap := make([]interface{}, 0)
	PolicyBindingListMap = append(PolicyBindingListMap, policyBindingListDataList)
	policyBindingListDataListJson, err := json.Marshal(PolicyBindingListMap)
	if err != nil {
		return errs.WrapError(err)
	}
	request["PolicyBindingList"] = string(policyBindingListDataListJson)

	createTimeout := d.Timeout(schema.TimeoutCreate)
	opCtx, cancel := context.WithTimeout(context.Background(), createTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	var attempted atomic.Bool
	response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		attempted.Store(true)
		return client.RpcPostWithContextUseNumber(opCtx, "hbr", "2017-09-08", action, query, request)
	})
	logs.AddDebug(action, response, request)

	id := fmt.Sprintf("%s:%s:%s", policyId, sourceType, dataSourceId)
	configAdvancedOptions, _ := policyBindingListDataList["AdvancedOptions"].(map[string]interface{})
	operationCtx := opCtx
	adopted := false
	var adoptedObject map[string]interface{}
	if err != nil {
		if deadline, ok := opCtx.Deadline(); !ok || opCtx.Err() != nil || time.Until(deadline) < policyBindingReconcileTimeout {
			var recoveryCancel context.CancelFunc
			operationCtx, recoveryCancel = context.WithTimeout(context.Background(), policyBindingReconcileTimeout)
			defer recoveryCancel()
		}
		var adoptErr error
		adoptedObject, adopted, adoptErr = policyBindingAdoptExisting(operationCtx, client, id, err, attempted.Load())
		if adoptErr != nil {
			return adoptErr
		}
		if !adopted {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_hbr_policy_binding", action, errs.AlibabaCloudSdkGoERROR)
		}
		if err := validatePolicyBindingAdoption(d, adoptedObject); err != nil {
			return err
		}
		d.SetId(id)
		if err := policyBindingConvergeAdoption(operationCtx, d, client, id, adoptedObject, configAdvancedOptions); err != nil {
			return err
		}
	}
	if !adopted {
		d.SetId(id)
	}

	// Capture the user-configured UdmDetail booleans before Read overwrites
	// the ResourceData writer with backend values.
	udmBoolFields := []string{"snapshot_group", "app_consistent", "enable_fs_freeze", "enable_writers"}
	configUdmBools := make(map[string]bool, len(udmBoolFields))
	for _, f := range udmBoolFields {
		configUdmBools[f] = hbrPolicyBindingUdmDetailBool(d, f)
	}
	if err := ResourcePolicyBindingRead(d, meta); err != nil {
		return err
	}

	// Create-then-Update fallback: the CreatePolicyBindings backend silently
	// coerces some UdmDetail booleans (notably snapshot_group) from true to
	// false, while UpdatePolicyBinding persists them. When the user configured
	// any such field as true but the backend stored false, re-apply the full
	// AdvancedOptions via UpdatePolicyBinding so the user's configuration takes
	// effect. This fallback can be removed once CreatePolicyBindings persists
	// these fields.
	needReapply := false
	for _, f := range udmBoolFields {
		if configUdmBools[f] && !hbrPolicyBindingUdmDetailBool(d, f) {
			needReapply = true
			break
		}
	}
	if needReapply {
		reapplyCtx, reapplyCancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
		defer reapplyCancel()
		if err := hbrPolicyBindingReapplyAdvancedOptions(reapplyCtx, d, meta, configAdvancedOptions); err != nil {
			return err
		}
		return ResourcePolicyBindingRead(d, meta)
	}
	return nil
}

func ResourcePolicyBindingRead(d *schema.ResourceData, meta interface{}) error {
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutRead))
	defer cancel()
	return resourcePolicyBindingReadWithContext(opCtx, d, meta)
}

func resourcePolicyBindingReadWithContext(opCtx context.Context, d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	hbrServiceV2 := HbrServiceV2{client}

	deadline, _ := opCtx.Deadline()
	var objectRaw map[string]interface{}
	var err error
	if d.IsNewResource() {
		stateConf := helper.BuildStateConf([]string{"NotFound"}, []string{"Found"}, time.Until(deadline), 0, func() (interface{}, string, error) {
			object, describeErr := hbrServiceV2.DescribeHbrPolicyBindingWithContext(opCtx, d.Id(), time.Until(deadline))
			if errs.NotFoundError(describeErr) {
				return nil, "NotFound", nil
			}
			if describeErr != nil {
				return nil, "", describeErr
			}
			objectRaw = object
			return object, "Found", nil
		})
		_, err = stateConf.WaitForStateContext(opCtx)
	} else {
		objectRaw, err = hbrServiceV2.DescribeHbrPolicyBindingWithContext(opCtx, d.Id(), time.Until(deadline))
	}
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_hbr_policy_binding DescribeHbrPolicyBinding Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("create_time", objectRaw["CreatedTime"])
	d.Set("cross_account_role_name", objectRaw["CrossAccountRoleName"])
	d.Set("cross_account_type", objectRaw["CrossAccountType"])
	d.Set("cross_account_user_id", objectRaw["CrossAccountUserId"])
	d.Set("disabled", objectRaw["Disabled"])
	d.Set("exclude", objectRaw["Exclude"])
	d.Set("include", objectRaw["Include"])
	d.Set("policy_binding_description", objectRaw["PolicyBindingDescription"])
	d.Set("source", objectRaw["Source"])
	d.Set("speed_limit", objectRaw["SpeedLimit"])
	d.Set("data_source_id", objectRaw["DataSourceId"])
	d.Set("policy_id", objectRaw["PolicyId"])
	d.Set("source_type", objectRaw["SourceType"])

	advancedOptionsMaps := make([]map[string]interface{}, 0)
	advancedOptionsMap := make(map[string]interface{})
	advancedOptionsRaw := make(map[string]interface{})
	if objectRaw["AdvancedOptions"] != nil {
		advancedOptionsRaw = objectRaw["AdvancedOptions"].(map[string]interface{})
	}
	if len(advancedOptionsRaw) > 0 {

		ossDetailMaps := make([]map[string]interface{}, 0)
		ossDetailMap := make(map[string]interface{})
		ossDetailRaw := make(map[string]interface{})
		if advancedOptionsRaw["OssDetail"] != nil {
			ossDetailRaw = advancedOptionsRaw["OssDetail"].(map[string]interface{})
		}
		if len(ossDetailRaw) > 0 {
			ossDetailMap["ignore_archive_object"] = ossDetailRaw["IgnoreArchiveObject"]
			ossDetailMap["inventory_cleanup_policy"] = ossDetailRaw["InventoryCleanupPolicy"]
			ossDetailMap["inventory_id"] = ossDetailRaw["InventoryId"]

			ossDetailMaps = append(ossDetailMaps, ossDetailMap)
		}
		advancedOptionsMap["oss_detail"] = ossDetailMaps
		udmDetailMaps := make([]map[string]interface{}, 0)
		udmDetailMap := make(map[string]interface{})
		udmDetailRaw := make(map[string]interface{})
		if advancedOptionsRaw["UdmDetail"] != nil {
			udmDetailRaw = advancedOptionsRaw["UdmDetail"].(map[string]interface{})
		}
		if len(udmDetailRaw) > 0 {
			udmDetailMap["destination_kms_key_id"] = udmDetailRaw["DestinationKmsKeyId"]

			diskIdListRaw := make([]interface{}, 0)
			if udmDetailRaw["DiskIdList"] != nil {
				diskIdListRaw = convert.ConvertToInterfaceArray(udmDetailRaw["DiskIdList"])
			}

			udmDetailMap["disk_id_list"] = diskIdListRaw
			excludeDiskIdListRaw := make([]interface{}, 0)
			if udmDetailRaw["ExcludeDiskIdList"] != nil {
				excludeDiskIdListRaw = convert.ConvertToInterfaceArray(udmDetailRaw["ExcludeDiskIdList"])
			}

			udmDetailMap["exclude_disk_id_list"] = excludeDiskIdListRaw
			udmDetailMap["app_consistent"] = udmDetailRaw["AppConsistent"]
			udmDetailMap["snapshot_group"] = udmDetailRaw["SnapshotGroup"]
			udmDetailMap["ram_role_name"] = udmDetailRaw["RamRoleName"]
			udmDetailMap["pre_script_path"] = udmDetailRaw["PreScriptPath"]
			udmDetailMap["post_script_path"] = udmDetailRaw["PostScriptPath"]
			udmDetailMap["enable_fs_freeze"] = udmDetailRaw["EnableFsFreeze"]
			timeoutInSeconds, err := convert.FormatInt(udmDetailRaw["TimeoutInSeconds"])
			if err != nil {
				return err
			}
			udmDetailMap["timeout_in_seconds"] = timeoutInSeconds
			udmDetailMap["enable_writers"] = udmDetailRaw["EnableWriters"]
			udmDetailMaps = append(udmDetailMaps, udmDetailMap)
		}
		advancedOptionsMap["udm_detail"] = udmDetailMaps
		advancedOptionsMaps = append(advancedOptionsMaps, advancedOptionsMap)
	}
	if err := d.Set("advanced_options", advancedOptionsMaps); err != nil {
		return err
	}

	return nil
}

func ResourcePolicyBindingUpdate(d *schema.ResourceData, meta interface{}) error {
	if err := validatePolicyBindingCpfsSourceValue(d.Get("source_type").(string), d.Get("source").(string)); err != nil {
		return err
	}
	opCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutUpdate))
	defer cancel()
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	policyId, sourceType, dataSourceId, err := parsePolicyBindingId(d.Id())
	if err != nil {
		return err
	}
	action := "UpdatePolicyBinding"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["PolicyId"] = policyId
	request["DataSourceId"] = dataSourceId
	request["SourceType"] = sourceType

	if d.HasChange("disabled") {
		update = true
		request["Disabled"] = d.Get("disabled")
	}

	if d.HasChange("advanced_options") {
		update = true
		advancedOptions := make(map[string]interface{})

		if v := d.Get("advanced_options"); v != nil {
			ossDetail := make(map[string]interface{})
			ignoreArchiveObject1, _ := jsonpath.Get("$[0].oss_detail[0].ignore_archive_object", d.Get("advanced_options"))
			if ignoreArchiveObject1 != nil && ignoreArchiveObject1 != "" {
				ossDetail["IgnoreArchiveObject"] = ignoreArchiveObject1
			}
			inventoryId1, _ := jsonpath.Get("$[0].oss_detail[0].inventory_id", d.Get("advanced_options"))
			if inventoryId1 != nil && inventoryId1 != "" {
				ossDetail["InventoryId"] = inventoryId1
			}
			inventoryCleanupPolicy1, _ := jsonpath.Get("$[0].oss_detail[0].inventory_cleanup_policy", d.Get("advanced_options"))
			if inventoryCleanupPolicy1 != nil && inventoryCleanupPolicy1 != "" {
				ossDetail["InventoryCleanupPolicy"] = inventoryCleanupPolicy1
			}

			if len(ossDetail) > 0 {
				advancedOptions["OssDetail"] = ossDetail
			}
			udmDetail := make(map[string]interface{})
			diskIdList1, _ := jsonpath.Get("$[0].udm_detail[0].disk_id_list", d.Get("advanced_options"))
			if diskIdList1 != nil && diskIdList1 != "" {
				udmDetail["DiskIdList"] = diskIdList1
			}
			excludeDiskIdList1, _ := jsonpath.Get("$[0].udm_detail[0].exclude_disk_id_list", d.Get("advanced_options"))
			if excludeDiskIdList1 != nil && excludeDiskIdList1 != "" {
				udmDetail["ExcludeDiskIdList"] = excludeDiskIdList1
			}
			destinationKmsKeyId1, _ := jsonpath.Get("$[0].udm_detail[0].destination_kms_key_id", d.Get("advanced_options"))
			if destinationKmsKeyId1 != nil && destinationKmsKeyId1 != "" {
				udmDetail["DestinationKmsKeyId"] = destinationKmsKeyId1
			}
			appConsistent1, _ := jsonpath.Get("$[0].udm_detail[0].app_consistent", d.Get("advanced_options"))
			if appConsistent1 != nil && appConsistent1 != "" {
				udmDetail["AppConsistent"] = appConsistent1
			}
			snapshotGroup1, _ := jsonpath.Get("$[0].udm_detail[0].snapshot_group", d.Get("advanced_options"))
			if snapshotGroup1 != nil && snapshotGroup1 != "" {
				udmDetail["SnapshotGroup"] = snapshotGroup1
			}
			ramRoleName1, _ := jsonpath.Get("$[0].udm_detail[0].ram_role_name", d.Get("advanced_options"))
			if ramRoleName1 != nil && ramRoleName1 != "" {
				udmDetail["RamRoleName"] = ramRoleName1
			}
			preScriptPath1, _ := jsonpath.Get("$[0].udm_detail[0].pre_script_path", d.Get("advanced_options"))
			if preScriptPath1 != nil && preScriptPath1 != "" {
				udmDetail["PreScriptPath"] = preScriptPath1
			}
			postScriptPath1, _ := jsonpath.Get("$[0].udm_detail[0].post_script_path", d.Get("advanced_options"))
			if postScriptPath1 != nil && postScriptPath1 != "" {
				udmDetail["PostScriptPath"] = postScriptPath1
			}
			enableFsFreeze1, _ := jsonpath.Get("$[0].udm_detail[0].enable_fs_freeze", d.Get("advanced_options"))
			if enableFsFreeze1 != nil && enableFsFreeze1 != "" {
				udmDetail["EnableFsFreeze"] = enableFsFreeze1
			}
			timeoutInSeconds1, _ := jsonpath.Get("$[0].udm_detail[0].timeout_in_seconds", d.Get("advanced_options"))
			if timeoutInSeconds1 != nil && timeoutInSeconds1 != "" {
				udmDetail["TimeoutInSeconds"] = timeoutInSeconds1
			}
			enableWriters1, _ := jsonpath.Get("$[0].udm_detail[0].enable_writers", d.Get("advanced_options"))
			if enableWriters1 != nil && enableWriters1 != "" {
				udmDetail["EnableWriters"] = enableWriters1
			}

			if len(udmDetail) > 0 {
				advancedOptions["UdmDetail"] = udmDetail
			}

			advancedOptionsJson, err := json.Marshal(advancedOptions)
			if err != nil {
				return errs.WrapError(err)
			}
			request["AdvancedOptions"] = string(advancedOptionsJson)
		}
	}

	if d.HasChange("include") {
		update = true
		request["Include"] = d.Get("include")
	}

	if d.HasChange("policy_binding_description") {
		update = true
		request["PolicyBindingDescription"] = d.Get("policy_binding_description")
	}

	if d.HasChange("speed_limit") {
		update = true
		request["SpeedLimit"] = d.Get("speed_limit")
	}

	if d.HasChange("source") {
		update = true
		request["Source"] = d.Get("source")
	}

	if d.HasChange("exclude") {
		update = true
		request["Exclude"] = d.Get("exclude")
	}

	if update {
		deadline, _ := opCtx.Deadline()
		response, err = helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
			if ctxErr := opCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return client.RpcPostWithContextUseNumber(opCtx, "hbr", "2017-09-08", action, query, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return ResourcePolicyBindingRead(d, meta)
}

func ResourcePolicyBindingDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	policyId, sourceType, dataSourceId, err := parsePolicyBindingId(d.Id())
	if err != nil {
		return err
	}
	action := "DeletePolicyBinding"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["PolicyId"] = policyId
	request["SourceType"] = sourceType
	request["DataSourceIds"] = "[\"" + dataSourceId + "\"]"

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("hbr", "2017-09-08", action, query, request, true)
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
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// hbrPolicyBindingUdmDetailBool reads a boolean field from
// advanced_options.0.udm_detail[0].<field> in the current ResourceData.
// Before Read this reflects the configured value; after Read it reflects the
// backend value, because the SDK writer (populated by d.Set during Read)
// takes precedence over the diff.
func hbrPolicyBindingUdmDetailBool(d *schema.ResourceData, field string) bool {
	raw, _ := jsonpath.Get("$[0].udm_detail[0]."+field, d.Get("advanced_options"))
	b, _ := raw.(bool)
	return b
}

// hbrPolicyBindingReapplyAdvancedOptions re-issues UpdatePolicyBinding with the
// full user-configured AdvancedOptions. It is the Create-then-Update fallback
// for UdmDetail booleans that CreatePolicyBindings silently coerces (notably
// snapshot_group=true -> false); UpdatePolicyBinding persists them correctly.
func hbrPolicyBindingReapplyAdvancedOptions(opCtx context.Context, d *schema.ResourceData, meta interface{}, advancedOptions map[string]interface{}) error {
	client := meta.(*client.AliyunClient)
	policyId, sourceType, dataSourceId, err := parsePolicyBindingId(d.Id())
	if err != nil {
		return err
	}
	action := "UpdatePolicyBinding"
	request := make(map[string]interface{})
	request["PolicyId"] = policyId
	request["DataSourceId"] = dataSourceId
	request["SourceType"] = sourceType

	advancedOptionsJson, err := json.Marshal(advancedOptions)
	if err != nil {
		return errs.WrapError(err)
	}
	request["AdvancedOptions"] = string(advancedOptionsJson)

	deadline, _ := opCtx.Deadline()
	response, err := helper.RetryWithPolicy(opCtx, client.GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return client.RpcPostWithContextUseNumber(opCtx, "hbr", "2017-09-08", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
