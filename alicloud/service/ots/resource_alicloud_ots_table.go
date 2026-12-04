package ots

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func ResourceOtsTable() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliyunOtsTableCreate,
		Read:   resourceAliyunOtsTableRead,
		UpdateContext: func(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
			return diag.FromErr(resourceAliyunOtsTableUpdate(ctx, d, meta))
		},
		Delete: resourceAliyunOtsTableDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		CustomizeDiff: resourceTableCustomizeDiff,

		Schema: map[string]*schema.Schema{
			"instance_name": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validateOTSInstanceName,
			},

			"table_name": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validateOTSTableName,
			},
			"primary_key": {
				Type:     schema.TypeList,
				Required: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
							ValidateFunc: validation.StringInSlice([]string{
								string(IntegerType), string(BinaryType), string(StringType)}, false),
						},
						"auto_increment": {
							Type:     schema.TypeBool,
							Optional: true,
							ForceNew: true,
						},
					},
				},
				MaxItems: 4,
				ForceNew: true,
			},
			"enable_local_txn": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
			"defined_column": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"type": {
							Type:     schema.TypeString,
							Required: true,
							ValidateFunc: validation.StringInSlice([]string{
								string(DefinedColumnInteger), string(DefinedColumnString), string(DefinedColumnBinary), string(DefinedColumnDouble), string(DefinedColumnBoolean)}, false),
						},
					},
				},
				MaxItems: 32,
			},
			"stream_specification": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enable_stream": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"expiration_time": {
							Type:         schema.TypeInt,
							Optional:     true,
							ValidateFunc: validation.IntBetween(1, 168),
						},
					},
				},
				DiffSuppressFunc: suppressStreamSpecificationDiff,
			},
			// Records configured or imported management so removing a managed block disables Stream
			// while a Stream enabled outside Terraform is left untouched.
			"stream_specification_managed": {
				Type:     schema.TypeBool,
				Computed: true,
			},
			"time_to_live": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntBetween(-1, INT_MAX),
			},
			"max_version": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntBetween(1, INT_MAX),
			},
			"allow_update": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"deviation_cell_version_in_sec": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.ValidateStringConvertInt64(),
				Default:      "86400",
			},
			"enable_sse": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"sse_key_type": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					string(SseKMSService), string(SseByOk)}, false),
			},
			"sse_key_id": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return string(SseByOk) != d.Get("sse_key_type").(string)
				},
			},
			"sse_role_arn": {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return string(SseByOk) != d.Get("sse_key_type").(string)
				},
			},
		},
	}
}

func resourceTableCustomizeDiff(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
	if err := resourceAliyunTableCustomizeDiff(ctx, d, meta); err != nil {
		return err
	}
	return validateStreamSpecificationDiff(ctx, d, meta)
}

func validateStreamSpecificationDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	raw := d.GetRawConfig()
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() {
		return nil
	}
	specs := raw.GetAttr("stream_specification")
	if !specs.IsKnown() {
		return nil
	}
	if specs.IsNull() || specs.LengthInt() == 0 {
		// Removing the block means the configuration no longer manages the Stream, so reset the
		// marker. A stale-true marker left in a state whose Stream block is gone would treat a
		// Stream enabled later outside Terraform like a configured removal: the block's absence
		// stops being suppressed as an unmanaged Stream and the next apply would disable it.
		if managed, _ := d.Get("stream_specification_managed").(bool); managed {
			if err := d.SetNew("stream_specification_managed", false); err != nil {
				return fmt.Errorf("reset stream_specification_managed: %w", err)
			}
		}
		return nil
	}
	// A declared block adopts Stream management even when its values already match a Stream
	// that was enabled outside Terraform: without the marker a matching adoption produces no
	// diff, so Update never marks the Stream managed and a later block removal is then
	// suppressed as an unmanaged Stream instead of disabling it. Adoption depends only on the
	// block being declared, so it also runs while unknown values are still unresolved.
	if managed, _ := d.Get("stream_specification_managed").(bool); !managed {
		if err := d.SetNew("stream_specification_managed", true); err != nil {
			return fmt.Errorf("set stream_specification_managed: %w", err)
		}
	}
	// Validation must wait until an unknown value (for example a reference to another
	// resource attribute) is resolved; otherwise a valid configuration is rejected at plan time.
	if !specs.IsWhollyKnown() {
		return nil
	}
	if v, ok := d.GetOk("stream_specification"); ok {
		specList, _ := v.([]interface{})
		if len(specList) > 0 && specList[0] != nil {
			spec := specList[0].(map[string]interface{})
			if enableStream, _ := spec["enable_stream"].(bool); enableStream {
				expirationTime, _ := spec["expiration_time"].(int)
				if expirationTime < 1 || expirationTime > 168 {
					return fmt.Errorf("`expiration_time` must be set to a value between 1 and 168 when `enable_stream` is true, got %d", expirationTime)
				}
			}
		}
	}
	return nil
}

// suppressStreamSpecificationDiff keeps the Stream block convergent in two cases:
//   - the configuration does not declare the block but the table reports Stream that this configuration
//     never managed (for example a BaseAndStream tunnel enabled it): the reported block is kept;
//   - the configuration explicitly disables Stream: Read reports no block, so the empty diff must stay
//     suppressed, while an existing enabled block must still be disabled.
//
// An unknown value is never suppressed so a change that resolves to true is still applied.
func suppressStreamSpecificationDiff(k, old, new string, d *schema.ResourceData) bool {
	if k != "stream_specification.#" && !strings.HasPrefix(k, "stream_specification.") {
		return false
	}
	config := d.GetRawConfig()
	if config == cty.NilVal || config.IsNull() || !config.IsKnown() {
		return false
	}
	specs := config.GetAttr("stream_specification")
	if !specs.IsKnown() {
		return false
	}
	if specs.IsNull() || specs.LengthInt() == 0 {
		// The marker must be read from the prior state: at apply the diff is rebuilt against the
		// planned values, where CustomizeDiff has already reset a removed block's marker to false,
		// but the removal is only legitimate when the marker that decided the plan was true.
		o, _ := d.GetChange("stream_specification_managed")
		managed, _ := o.(bool)
		return !managed
	}
	if !specs.IsWhollyKnown() {
		return false
	}
	first := specs.Index(cty.NumberIntVal(0))
	// A list whose single element is null behaves like an absent block; reading the attribute of
	// a known null value would panic, so guard the element first.
	if first.IsNull() {
		// Same phase-stable read as the absent-block branch above: the prior marker decides.
		o, _ := d.GetChange("stream_specification_managed")
		managed, _ := o.(bool)
		return !managed
	}
	enableStream := first.GetAttr("enable_stream")
	if !enableStream.IsKnown() || enableStream.True() {
		return false
	}
	// An omitted enable_stream resolves to the schema default false, so the block must
	// converge exactly like an explicit false: the raw config keeps the attribute null,
	// but the resolved semantics are identical and a null must not keep the diff alive.
	// The block count itself is never suppressed though: a declared block stays in the planned
	// state even when its inner values converge, and suppressing the count would plan a removal
	// that the subsequent refresh reverts.
	if k == "stream_specification.#" {
		return false
	}
	return old == "" || old == "0"
}

func expandStreamSpecification(specs []interface{}) *tablestore.StreamSpecification {
	if len(specs) == 0 || specs[0] == nil {
		return nil
	}
	spec := specs[0].(map[string]interface{})
	enableStream, _ := spec["enable_stream"].(bool)
	if !enableStream {
		return &tablestore.StreamSpecification{EnableStream: false}
	}
	expirationTime, _ := spec["expiration_time"].(int)
	return &tablestore.StreamSpecification{
		EnableStream:   true,
		ExpirationTime: int32(expirationTime),
	}
}

func validateResolvedStreamSpecification(spec *tablestore.StreamSpecification) error {
	if spec != nil && spec.EnableStream && (spec.ExpirationTime < 1 || spec.ExpirationTime > 168) {
		return fmt.Errorf("`expiration_time` must be set to a value between 1 and 168 when `enable_stream` is true, got %d", spec.ExpirationTime)
	}
	return nil
}

func isRetryableTableStoreWriteError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var otsErr *tablestore.OtsError
	if errors.As(err, &otsErr) {
		// An empty action selects the SDK's non-idempotent write-path classification.
		return tablestore.ShouldRetryViaErrorAndAction(otsErr.Code, otsErr.Message, "")
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	message := err.Error()
	if strings.Contains(message, io.EOF.Error()) ||
		strings.Contains(message, "server closed idle connection") ||
		strings.Contains(message, "Connection reset by peer") ||
		strings.Contains(message, "connection reset by peer") ||
		strings.Contains(message, "connection refused") ||
		strings.Contains(message, "i/o timeout") ||
		strings.Contains(message, "cannot assign requested address") {
		return true
	}
	var networkError net.Error
	return errors.As(err, &networkError) && networkError.Temporary()
}

func retryTableStoreRequest(ctx context.Context, client *connectivity.AliyunClient, instanceName string, timeout time.Duration, retryable func(error) bool, do func(*tablestore.TableStoreClient) (interface{}, error)) (interface{}, *tablestore.TableStoreClient, error) {
	deadline := time.Now().Add(timeout)
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		var requestClient *tablestore.TableStoreClient
		raw, err := client.WithTableStoreClientContext(ctx, instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			requestClient = tableStoreClient
			return do(tableStoreClient)
		})
		if err == nil {
			return raw, requestClient, nil
		}
		if (!isRetryableTableStoreWriteError(err) && !retryable(err)) || time.Now().After(deadline) {
			return nil, requestClient, err
		}
		delay := retryBackoffDelay(attempt, time.Until(deadline))
		if delay <= 0 {
			return nil, requestClient, err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, requestClient, ctx.Err()
		case <-timer.C:
		}
	}
}

// retryBackoffDelay spaces retries with an exponentially growing, fully jittered delay instead of
// a fixed interval, so a throttled table does not observe a constant-frequency retry loop. The
// ceiling doubles from the 500ms base up to 5s, is bounded by the remaining time, and uses equal
// jitter: half of the ceiling is fixed while the rest is random.
func retryBackoffDelay(attempt int, remaining time.Duration) time.Duration {
	ceiling := 500 * time.Millisecond
	for shift := 0; shift < attempt && shift < 4; shift++ {
		ceiling <<= 1
	}
	if limit := 5 * time.Second; ceiling > limit {
		ceiling = limit
	}
	if ceiling > remaining {
		ceiling = remaining
	}
	fixed := ceiling / 2
	if fixed <= 0 {
		return 0
	}
	return fixed + time.Duration(rand.Int63n(int64(ceiling-fixed)))
}

func resourceAliyunTableCustomizeDiff(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	primaryKeys, _ := diff.Get("primary_key").([]interface{})
	autoIncrementCount := 0
	for index, item := range primaryKeys {
		pk, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		autoIncrement, _ := pk["auto_increment"].(bool)
		if !autoIncrement {
			continue
		}
		autoIncrementCount++
		if index == 0 {
			return fmt.Errorf("`auto_increment` cannot be enabled for the first primary key %v, because the first primary key is the partition key of the table", pk["name"])
		}
		if pkType, _ := pk["type"].(string); pkType != string(IntegerType) {
			return fmt.Errorf("`auto_increment` can only be enabled for a primary key of type %q, but primary key %v is of type %q", IntegerType, pk["name"], pkType)
		}
	}
	if autoIncrementCount > 1 {
		return fmt.Errorf("only one primary key can enable `auto_increment`")
	}
	if autoIncrementCount > 0 {
		if enableLocalTxn, _ := diff.Get("enable_local_txn").(bool); enableLocalTxn {
			return fmt.Errorf("`enable_local_txn` cannot be enabled when a primary key enables `auto_increment`")
		}
	}
	return nil
}

func buildTableCreateRequest(d *schema.ResourceData, otsService *Service) (*tablestore.CreateTableRequest, error) {
	tableMeta := new(tablestore.TableMeta)
	tableMeta.TableName = d.Get("table_name").(string)
	for _, primaryKey := range d.Get("primary_key").([]interface{}) {
		pk := primaryKey.(map[string]interface{})
		pkValue := otsService.getPrimaryKeyType(pk["type"].(string))
		if autoIncrement, _ := pk["auto_increment"].(bool); autoIncrement {
			tableMeta.AddPrimaryKeyColumnOption(pk["name"].(string), pkValue, tablestore.AUTO_INCREMENT)
		} else {
			tableMeta.AddPrimaryKeyColumn(pk["name"].(string), pkValue)
		}
	}

	if v, ok := d.GetOk("defined_column"); ok {
		definedColumns := v.([]interface{})
		for _, definedColumn := range definedColumns {
			columnArgs := definedColumn.(map[string]interface{})
			columnType, err := ParseDefinedColumnType(columnArgs["type"].(string))
			if err != nil {
				return nil, errs.WrapError(err)
			}
			tableMeta.AddDefinedColumn(columnArgs["name"].(string), columnType)
		}
	}

	tableOption := new(tablestore.TableOption)
	tableOption.TimeToAlive = d.Get("time_to_live").(int)
	tableOption.MaxVersion = d.Get("max_version").(int)
	allowUpdate := d.Get("allow_update").(bool)
	tableOption.AllowUpdate = &allowUpdate
	if deviation, ok := d.GetOk("deviation_cell_version_in_sec"); ok {
		tableOption.DeviationCellVersionInSec, _ = strconv.ParseInt(deviation.(string), 10, 64)
	}
	reservedThroughput := new(tablestore.ReservedThroughput)

	request := new(tablestore.CreateTableRequest)
	request.TableMeta = tableMeta
	request.TableOption = tableOption
	request.ReservedThroughput = reservedThroughput
	// enable_local_txn is create-only and write-only for the API, so send it only
	// when the user configured it and keep the service default otherwise.
	if rawValue, diags := d.GetRawConfigAt(cty.GetAttrPath("enable_local_txn")); !diags.HasError() && rawValue.IsKnown() && !rawValue.IsNull() {
		enableLocalTxn := rawValue.True()
		request.EnableLocalTxn = &enableLocalTxn
	}

	if v, ok := d.GetOk("stream_specification"); ok {
		if streamSpec := expandStreamSpecification(v.([]interface{})); streamSpec != nil && streamSpec.EnableStream {
			if err := validateResolvedStreamSpecification(streamSpec); err != nil {
				return nil, err
			}
			request.StreamSpec = streamSpec
		}
	}

	if enableSSE, ok := d.GetOkExists("enable_sse"); ok {
		sseSpec := new(tablestore.SSESpecification)
		sseSpec.Enable = enableSSE.(bool)

		if sseKeyType, ok2 := d.GetOk("sse_key_type"); ok2 {
			var typ tablestore.SSEKeyType
			switch sseKeyType.(string) {
			case string(SseKMSService):
				typ = tablestore.SSE_KMS_SERVICE
			case string(SseByOk):
				typ = tablestore.SSE_BYOK
			default:
				return nil, errs.WrapError(errs.Error("unknown sse key type: %s", sseKeyType.(string)))
			}
			sseSpec.KeyType = &typ
		}
		if sseKeyId, ok3 := d.GetOk("sse_key_id"); ok3 {
			keyId := sseKeyId.(string)
			sseSpec.KeyId = &keyId
		}

		if sseRoleArn, ok4 := d.GetOk("sse_role_arn"); ok4 {
			roleArn := sseRoleArn.(string)
			sseSpec.RoleArn = &roleArn
		}
		request.SSESpecification = sseSpec
	}

	return request, nil
}

func resourceAliyunOtsTableCreate(d *schema.ResourceData, meta interface{}) error {
	instanceName := d.Get("instance_name").(string)
	tableName := d.Get("table_name").(string)
	client := meta.(*connectivity.AliyunClient)
	otsService := NewService(client)
	if err := retry.Retry(1*time.Minute, func() *retry.RetryError {
		_, e := otsService.DescribeOtsInstance(instanceName)
		if e != nil {
			if errs.NotFoundError(e) {
				return retry.RetryableError(e)
			}
			return retry.NonRetryableError(e)
		}
		return nil
	}); err != nil {
		return errs.WrapError(err)
	}

	request, err := buildTableCreateRequest(d, otsService)
	if err != nil {
		return err
	}

	var requestinfo *tablestore.TableStoreClient
	if err := retry.Retry(6*time.Minute, func() *retry.RetryError {
		raw, err := client.WithTableStoreClient(instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			requestinfo = tableStoreClient
			return tableStoreClient.CreateTable(request)
		})
		if err != nil {
			// "Too frequent table operations." is part of OtsTableIsTemporarilyUnavailable, so the
			// transient quota variant stays retryable here while permanent exhaustion fails fast.
			if errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("CreateTable", raw, requestinfo, request)
		return nil
	}); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ots_table", "CreateTable", errs.AliyunTablestoreGoSdk)
	}

	d.SetId(fmt.Sprintf("%s%s%s", instanceName, COLON_SEPARATED, tableName))
	d.Set("stream_specification_managed", streamSpecificationConfigured(d))
	return resourceAliyunOtsTableRead(d, meta)
}

func resourceAliyunOtsTableRead(d *schema.ResourceData, meta interface{}) error {
	instanceName, _, err := parseId(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}

	client := meta.(*connectivity.AliyunClient)
	otsService := NewService(client)
	tableResp, err := otsService.DescribeOtsTable(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}
	if tableResp == nil {
		d.SetId("")
		return nil
	}
	// An import starts from a state that only carries the ID; a refresh always has the primary keys.
	imported := len(d.Get("primary_key").([]interface{})) == 0

	d.Set("instance_name", instanceName)
	d.Set("table_name", tableResp.TableMeta.TableName)

	var pks []map[string]interface{}
	keys := tableResp.TableMeta.SchemaEntry
	for _, v := range keys {
		item := make(map[string]interface{})
		item["name"] = *v.Name
		item["type"] = otsService.convertPrimaryKeyType(*v.Type)
		item["auto_increment"] = v.Option != nil && *v.Option == tablestore.AUTO_INCREMENT
		pks = append(pks, item)
	}
	d.Set("primary_key", pks)

	var columns []map[string]interface{}
	for _, column := range tableResp.TableMeta.DefinedColumns {
		columnType, err := ConvertDefinedColumnType(column.ColumnType)
		if err != nil {
			return errs.WrapError(err)
		}
		item := map[string]interface{}{
			"name": column.Name,
			"type": columnType,
		}
		columns = append(columns, item)
	}
	d.Set("defined_column", columns)

	d.Set("time_to_live", tableResp.TableOption.TimeToAlive)
	d.Set("max_version", tableResp.TableOption.MaxVersion)
	d.Set("allow_update", tableResp.TableOption.AllowUpdate)
	d.Set("deviation_cell_version_in_sec", strconv.FormatInt(tableResp.TableOption.DeviationCellVersionInSec, 10))

	if tableResp.SSEDetails != nil && tableResp.SSEDetails.Enable {
		d.Set("enable_sse", tableResp.SSEDetails.Enable)
		d.Set("sse_key_type", tableResp.SSEDetails.KeyType.String())
		d.Set("sse_key_id", tableResp.SSEDetails.KeyId)
		d.Set("sse_role_arn", tableResp.SSEDetails.RoleArn)

	}

	setStreamSpecification(d, tableResp.StreamDetails, imported)

	return nil
}

func setStreamSpecification(d *schema.ResourceData, details *tablestore.StreamDetails, imported bool) {
	if details != nil && details.EnableStream {
		d.Set("stream_specification", []interface{}{map[string]interface{}{
			"enable_stream":   true,
			"expiration_time": int(details.ExpirationTime),
		}})
		if imported {
			// An import has no prior state, so the imported table owns its Stream: removing the block
			// later is still an explicit disable.
			d.Set("stream_specification_managed", true)
		}
		return
	}
	// A configured block must materialize in the state even when the cloud Stream is disabled,
	// so the refresh after an explicit false keeps the declared block (with its zero values)
	// instead of dropping it; without a declaration the state stays blockless.
	if streamSpecificationConfigured(d) {
		d.Set("stream_specification", []interface{}{map[string]interface{}{
			"enable_stream":   false,
			"expiration_time": 0,
		}})
	} else {
		d.Set("stream_specification", nil)
	}
	if imported {
		d.Set("stream_specification_managed", false)
	}
}

// streamSpecificationConfigured reports whether the configuration declares a stream_specification
// block. The raw configuration is the authoritative signal: a convergent plan suppresses the
// stream diff, so the merged value would then report the pre-apply state instead of the block.
func streamSpecificationConfigured(d *schema.ResourceData) bool {
	config := d.GetRawConfig()
	if config != cty.NilVal && config.IsKnown() && !config.IsNull() {
		if specs := config.GetAttr("stream_specification"); specs.IsKnown() {
			if specs.IsNull() || specs.LengthInt() == 0 {
				return false
			}
			// A null element behaves like an absent block, and reading its attributes panics.
			return !specs.Index(cty.NumberIntVal(0)).IsNull()
		}
	}
	// Without a raw configuration the merged value still reflects the configuration wherever the
	// diff is not suppressed.
	specs, _ := d.Get("stream_specification").([]interface{})
	return len(specs) > 0 && specs[0] != nil
}

// stateStreamEnabled reports whether the state carries an enabled Stream block, i.e. whether a
// disable request actually targets a Stream that the last refresh observed as enabled.
func stateStreamEnabled(d *schema.ResourceData) bool {
	o, _ := d.GetChange("stream_specification")
	oldSpecs, _ := o.([]interface{})
	if len(oldSpecs) == 0 || oldSpecs[0] == nil {
		return false
	}
	spec, _ := oldSpecs[0].(map[string]interface{})
	enableStream, _ := spec["enable_stream"].(bool)
	return enableStream
}

func resourceAliyunOtsTableUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) error {
	// As the issue of ots sdk, time_to_live and max_version need to be updated together at present.
	// For the issue, please refer to https://github.com/aliyun/aliyun-tablestore-go-sdk/issues/18
	instanceName, tableName, err := parseId(d, meta)
	if err != nil {
		return err
	}
	client := meta.(*connectivity.AliyunClient)

	var newSpecs []interface{}
	var streamSpec *tablestore.StreamSpecification
	streamChanged := d.HasChange("stream_specification")
	if streamChanged {
		_, n := d.GetChange("stream_specification")
		if v, ok := n.([]interface{}); ok {
			newSpecs = v
		}
		streamSpec = expandStreamSpecification(newSpecs)
		if streamSpec == nil {
			streamSpec = &tablestore.StreamSpecification{EnableStream: false}
		}
		if err := validateResolvedStreamSpecification(streamSpec); err != nil {
			return err
		}
		// A resolved disable against a state that carries no enabled Stream targets a Stream this
		// configuration never observed: the service rejects disabling a Stream that is not there,
		// so skip the Stream section and let the next plan converge instead.
		if !streamSpec.EnableStream && !stateStreamEnabled(d) {
			streamSpec = nil
		}
	}

	// TableOption and StreamSpec belong to the same UpdateTable contract, so changes on either
	// side are sent as one request; the SDK omits sections left nil.
	optionChanged := d.HasChange("time_to_live") || d.HasChange("max_version") || d.HasChange("deviation_cell_version_in_sec") || d.HasChange("allow_update")
	if optionChanged || streamSpec != nil {
		request := new(tablestore.UpdateTableRequest)
		request.TableName = tableName
		if optionChanged {
			tableOption := new(tablestore.TableOption)
			tableOption.TimeToAlive = d.Get("time_to_live").(int)
			tableOption.MaxVersion = d.Get("max_version").(int)
			if deviation, ok := d.GetOk("deviation_cell_version_in_sec"); ok {
				tableOption.DeviationCellVersionInSec, _ = strconv.ParseInt(deviation.(string), 10, 64)
			}
			allowUpdate := d.Get("allow_update").(bool)
			tableOption.AllowUpdate = &allowUpdate
			request.TableOption = tableOption
		}
		if streamSpec != nil {
			request.StreamSpec = streamSpec
		}
		raw, requestinfo, err := retryTableStoreRequest(ctx, client, instanceName, 3*time.Minute, func(err error) bool {
			// "Too frequent table operations." is part of OtsTableIsTemporarilyUnavailable, so the
			// transient quota variant stays retryable here while permanent exhaustion fails fast.
			return errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable)
		}, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			return tableStoreClient.UpdateTable(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "UpdateTable", errs.AliyunTablestoreGoSdk)
		}
		logs.AddDebug("UpdateTable", raw, requestinfo, request)
	}
	if streamChanged || d.HasChange("stream_specification_managed") {
		// The apply machinery already persists the CustomizeDiff marker diff to state; this keeps
		// the stored marker aligned with the applied configuration either way.
		d.Set("stream_specification_managed", streamSpecificationConfigured(d))
	}
	if d.HasChange("defined_column") {
		o, n := d.GetChange("defined_column")
		statedColumns, err := parseColsFromConfig(o.([]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		declareColumns, err := parseColsFromConfig(n.([]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}

		if needAddColumns, fetchErr := fetchNeedAddColumns(declareColumns, statedColumns); fetchErr != nil {
			return fetchErr
		} else if err := updateDefinedColumns(ctx, client, instanceName, tablestore.AddDefinedColumnRequest{TableName: tableName}, needAddColumns); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "AddTableDefineColumn", errs.AliyunTablestoreGoSdk)
		}

		if needDeleteColumns, fetchErr := fetchNeedDeleteColumns(statedColumns, declareColumns); fetchErr != nil {
			return fetchErr
		} else if err := updateDefinedColumns(ctx, client, instanceName, tablestore.DeleteDefinedColumnRequest{TableName: tableName}, needDeleteColumns); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteTableDefineColumn", errs.AliyunTablestoreGoSdk)
		}

	}
	return resourceAliyunOtsTableRead(d, meta)
}

func parseColsFromConfig(cols []interface{}) ([]*tablestore.DefinedColumnSchema, error) {
	otsCols := make([]*tablestore.DefinedColumnSchema, 0, len(cols))
	for _, col := range cols {
		colMap := col.(map[string]interface{})
		columnType, err := ParseDefinedColumnType(colMap["type"].(string))
		if err != nil {
			return nil, errs.WrapError(err)
		}
		otsCols = append(otsCols, &tablestore.DefinedColumnSchema{
			Name:       colMap["name"].(string),
			ColumnType: columnType,
		})
	}
	return otsCols, nil
}

func fetchNeedDeleteColumns(statedColumns []*tablestore.DefinedColumnSchema, declareColumns []*tablestore.DefinedColumnSchema) ([]*tablestore.DefinedColumnSchema, error) {
	var needDeleteColumns []*tablestore.DefinedColumnSchema
	for _, statedCol := range statedColumns {
		switch FindDefinedColumn(declareColumns, statedCol) {
		case ExistEqual:
			continue
		case ExistNotEqual:
			return nil, errs.WrapError(fmt.Errorf("modifying defined column type is not supported: %v", statedCol))
		case NotExist:
			needDeleteColumns = append(needDeleteColumns, statedCol)
		}

	}
	return needDeleteColumns, nil
}

func fetchNeedAddColumns(declareColumns []*tablestore.DefinedColumnSchema, statedColumns []*tablestore.DefinedColumnSchema) ([]*tablestore.DefinedColumnSchema, error) {
	var needAddColumns []*tablestore.DefinedColumnSchema
	for _, declareCol := range declareColumns {
		switch FindDefinedColumn(statedColumns, declareCol) {
		case ExistEqual:
			continue
		case ExistNotEqual:
			return nil, errs.WrapError(fmt.Errorf("modifying defined column type is not supported: %v", declareCol))
		case NotExist:
			needAddColumns = append(needAddColumns, declareCol)
		}
	}
	return needAddColumns, nil
}

func updateDefinedColumns(ctx context.Context, client *connectivity.AliyunClient, instance string, req interface{}, columns []*tablestore.DefinedColumnSchema) error {
	if len(columns) == 0 {
		return nil
	}
	raw, clientInfo, err := retryTableStoreRequest(ctx, client, instance, 2*time.Minute, func(err error) bool {
		return errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable)
	}, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
		switch request := req.(type) {
		case tablestore.AddDefinedColumnRequest:
			for _, column := range columns {
				request.AddDefinedColumn(column.Name, column.ColumnType)
			}
			return tableStoreClient.AddDefinedColumn(&request)
		case tablestore.DeleteDefinedColumnRequest:
			for _, column := range columns {
				request.DefinedColumns = append(request.DefinedColumns, column.Name)
			}
			return tableStoreClient.DeleteDefinedColumn(&request)
		default:
			return nil, errs.WrapError(fmt.Errorf("unexpected defined column request type %T: %v", req, req))
		}
	})
	if err != nil {
		return err
	}
	logs.AddDebug("UpdateTableDefineColumn", raw, clientInfo, req)
	return nil
}

func resourceAliyunOtsTableDelete(d *schema.ResourceData, meta interface{}) error {
	instanceName, tableName, err := parseId(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}

	client := meta.(*connectivity.AliyunClient)
	otsService := NewService(client)

	req := new(tablestore.DeleteTableRequest)
	req.TableName = tableName
	var requestCli *tablestore.TableStoreClient
	err = retry.Retry(2*time.Minute, func() *retry.RetryError {
		raw, err := client.WithTableStoreClient(instanceName, func(tableStoreClient *tablestore.TableStoreClient) (interface{}, error) {
			requestCli = tableStoreClient
			return tableStoreClient.DeleteTable(req)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, errs.OtsTableIsTemporarilyUnavailable) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("DeleteTable", raw, requestCli, req)
		return nil
	})
	if err != nil {
		if strings.HasPrefix(err.Error(), "OTSObjectNotExist") {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteTable", errs.AliyunTablestoreGoSdk)
	}
	return errs.WrapError(otsService.WaitForOtsTable(instanceName, tableName, Deleted, DefaultTimeout))
}

func parseId(d *schema.ResourceData, meta interface{}) (instanceName, tableName string, err error) {
	split := strings.Split(d.Id(), COLON_SEPARATED)
	if len(split) == 1 {
		// For compatibility
		if meta.(*connectivity.AliyunClient).OtsInstanceName != "" {
			tableName = split[0]
			instanceName = meta.(*connectivity.AliyunClient).OtsInstanceName
			d.SetId(fmt.Sprintf("%s%s%s", instanceName, COLON_SEPARATED, tableName))
		} else {
			err = errs.WrapError(errs.Error("From Provider version 1.10.0, the provider field 'ots_instance_name' has been deprecated and " +
				"you should use resource alicloud_ots_table's new field 'instance_name' and 'table_name' to re-import this resource."))
			return
		}
	} else {
		instanceName = split[0]
		tableName = split[1]
	}

	return
}
