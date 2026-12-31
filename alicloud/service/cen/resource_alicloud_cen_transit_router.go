package cen

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudCenTransitRouter() *schema.Resource {
	return &schema.Resource{
		Create: ResourceAliCloudCenTransitRouterCreate,
		Read:   ResourceAliCloudCenTransitRouterRead,
		Update: ResourceAliCloudCenTransitRouterUpdate,
		Delete: ResourceAliCloudCenTransitRouterDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Read:   schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"cen_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"default_route_table_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"support_multicast": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"tags": tags.TagsSchema(),
			"transit_router_description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"transit_router_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"transit_router_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
		},
	}
}

func ResourceAliCloudCenTransitRouterCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateTransitRouter"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	request["CenId"] = d.Get("cen_id")
	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	if v, ok := d.GetOk("transit_router_name"); ok {
		request["TransitRouterName"] = v
	}
	if v, ok := d.GetOk("transit_router_description"); ok {
		request["TransitRouterDescription"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request = tags.ExpandTagsToMap(request, tagsMap)
	}

	if v, ok := d.GetOkExists("support_multicast"); ok {
		request["SupportMulticast"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Cbn", "2017-09-12", action, query, request, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Operation.Blocking", "IncorrectStatus.Status"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_cen_transit_router", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprintf("%v:%v", request["CenId"], response["TransitRouterId"]))

	cenServiceV2 := NewCenServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, cenServiceV2.CenTransitRouterStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return ResourceAliCloudCenTransitRouterRead(d, meta)
}

func ResourceAliCloudCenTransitRouterRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	cenServiceV2 := NewCenServiceV2(client)

	objectRaw, err := cenServiceV2.DescribeCenTransitRouter(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_cen_transit_router DescribeCenTransitRouter Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("cen_id", objectRaw["CenId"])
	d.Set("create_time", objectRaw["CreationTime"])
	d.Set("region_id", objectRaw["RegionId"])
	d.Set("status", objectRaw["Status"])
	d.Set("support_multicast", objectRaw["SupportMulticast"])
	d.Set("transit_router_description", objectRaw["TransitRouterDescription"])
	d.Set("transit_router_name", objectRaw["TransitRouterName"])
	d.Set("type", objectRaw["Type"])
	d.Set("transit_router_id", objectRaw["TransitRouterId"])

	// ListTransitRouters does not return the default route table ID, so query
	// it separately via ListTransitRouterRouteTables with the System filter.
	// The query budget is bound to the resource Read lifecycle timeout: the
	// service layer derives its pagination deadline and per-page budgets from
	// this ctx, so a gateway that keeps serving pages cannot hang the Read.
	queryCtx, cancel := context.WithTimeout(context.Background(), d.Timeout(schema.TimeoutRead))
	defer cancel()
	// Only a successful query may change the attribute: a resolved non-empty
	// default_route_table_id is preserved verbatim whenever the query cannot
	// run (RAM denial), because clearing it with no user-visible diagnostic
	// would silently break downstream references (R-ERR-02).
	defaultRouteTableId := ""
	if prior, ok := d.GetOk("default_route_table_id"); ok {
		defaultRouteTableId = prior.(string)
	}
	if defaultRouteTable, err := cenServiceV2.DescribeCenTransitRouterDefaultRouteTable(queryCtx, d.Id()); err != nil {
		switch {
		case errs.IsProviderNotFound(err):
			// Only the provider's own not-found sentinel — the System entry being
			// absent from a successful, complete list — clears the attribute.
			// errs.NotFoundError would also match API errors whose message text
			// merely contains "NotFound" and silently clear the attribute,
			// leaving downstream references with an undiagnosable empty ID.
			log.Printf("[WARN] Resource alicloud_cen_transit_router has no visible default system route table, default_route_table_id is cleared: %s", err)
			defaultRouteTableId = ""
		case isRamAuthorizationDenied(err):
			// Principals that only grant ListTransitRouters cannot pass the
			// appended route table query; a RAM denial keeps the last known
			// attribute value (empty on the first read) instead of failing the
			// whole Read, so their existing transit routers stay readable after
			// upgrading the provider.
			log.Printf("[WARN] Resource alicloud_cen_transit_router is not authorized to list route tables, default_route_table_id keeps its previous value: %s", err)
		default:
			// Any other API failure (parameter, transport, quota, truncation
			// or an expired query budget) stays visible.
			return errs.WrapError(err)
		}
	} else if routeTableId, ok := defaultRouteTable["TransitRouterRouteTableId"].(string); ok {
		defaultRouteTableId = routeTableId
	}
	d.Set("default_route_table_id", defaultRouteTableId)

	tagsMaps := objectRaw["Tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))

	return nil
}

// isRamAuthorizationDenied reports whether err is a RAM authorization denial
// — a Forbidden / NoPermission / Unauthorized / AccessDenied code family —
// rather than a parameter, transport or quota failure. The route table query
// backing default_route_table_id runs after the main ListTransitRouters call
// has already succeeded, so a denial on it means the principal lacks
// ListTransitRouterRouteTables specifically; callers keep the last known
// attribute value with a warning instead of failing the whole Read.
func isRamAuthorizationDenied(err error) bool {
	for err != nil {
		complexErr, ok := err.(*errs.ComplexError)
		if !ok {
			break
		}
		err = complexErr.Cause
	}
	sdkErr, ok := err.(*tea.SDKError)
	if !ok {
		return false
	}
	// The gateway reports denials through several code spellings (Forbidden,
	// FORBIDDEN.RAM, NoPermission, Unauthorized, AccessDenied, and the Cbn
	// "Forbbiden" typo). Only the error Code is matched, case-insensitively:
	// a bare HTTP 403 status or denial-looking text in Message/Data is not
	// evidence of an authorization denial, and misclassifying those would
	// swallow real failures (R-ERR-02).
	code := strings.ToUpper(tea.StringValue(sdkErr.Code))
	for _, marker := range []string{"FORBIDDEN", "FORBBIDEN", "UNAUTHORIZED", "NOPERMISSION", "NO_PERMISSION", "ACCESSDENIED", "ACCESS_DENIED"} {
		if strings.Contains(code, marker) {
			return true
		}
	}
	return false
}

func ResourceAliCloudCenTransitRouterUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	action := "UpdateTransitRouter"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	request["TransitRouterId"] = parts[1]
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)
	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	if d.HasChange("transit_router_name") {
		update = true
		request["TransitRouterName"] = d.Get("transit_router_name")
	}

	if d.HasChange("transit_router_description") {
		update = true
		request["TransitRouterDescription"] = d.Get("transit_router_description")
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("Cbn", "2017-09-12", action, query, request, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"Operation.Blocking", "IncorrectStatus.Status"}) || helper.NeedRetry(err) {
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
		cenServiceV2 := NewCenServiceV2(client)
		stateConf := helper.BuildStateConf([]string{}, []string{"Active"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, cenServiceV2.CenTransitRouterStateRefreshFunc(d.Id(), "Status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if d.HasChange("tags") {
		cbnService := NewCbnService(client)
		if err := cbnService.SetResourceTags(d, "TransitRouter"); err != nil {
			return errs.WrapError(err)
		}
	}
	return ResourceAliCloudCenTransitRouterRead(d, meta)
}

func ResourceAliCloudCenTransitRouterDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	action := "DeleteTransitRouter"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	request["TransitRouterId"] = parts[1]

	request["ClientToken"] = helper.BuildClientToken(action)
	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Cbn", "2017-09-12", action, query, request, true)
		request["ClientToken"] = helper.BuildClientToken(action)

		if err != nil {
			if errs.IsExpectedErrors(err, []string{"Operation.Blocking", "IncorrectStatus.Status", "IncorrectStatus.CenInstance", "InvalidOperation.AttachedChildInstanceExist", "IncorrectStatus.TransitRouterInstance"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ParameterInstanceId"}) || errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	cenServiceV2 := NewCenServiceV2(client)
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 10*time.Second, cenServiceV2.CenTransitRouterStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}
