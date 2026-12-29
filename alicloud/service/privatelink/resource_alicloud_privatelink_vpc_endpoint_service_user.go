// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package privatelink

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const privateLinkUserArnTemplate = "acs:ram:*:%s:*"

func privateLinkEndpointServiceUserUid(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) || v != math.Trunc(v) || v >= math.Exp2(63) || v < -math.Exp2(63) {
			return 0, false
		}
		return int64(v), true
	case json.Number:
		id, err := strconv.ParseInt(v.String(), 10, 64)
		return id, err == nil
	case string:
		if v == "" {
			return 0, false
		}
		for _, r := range v {
			if r < '0' || r > '9' {
				return 0, false
			}
		}
		id, err := strconv.ParseInt(v, 10, 64)
		return id, err == nil
	default:
		return 0, false
	}
}

func privateLinkEndpointServiceUserNormalizeArn(userArn string) (string, error) {
	if userArn == "*" {
		return userArn, nil
	}
	// The account uid segment is spelled in canonical decimal: the service
	// normalizes numerically-equivalent spellings (leading zeros) to the same
	// account, so the canonical form keeps the id, state and responses
	// comparable by value.
	if uid, ok := privateLinkEndpointServiceUserUid(userArn); ok {
		return fmt.Sprintf(privateLinkUserArnTemplate, strconv.FormatInt(uid, 10)), nil
	}
	if accountId := userIdFromUserARN(userArn); accountId != "" {
		uid, _ := privateLinkEndpointServiceUserUid(accountId)
		return fmt.Sprintf(privateLinkUserArnTemplate, strconv.FormatInt(uid, 10)), nil
	}
	return "", fmt.Errorf("invalid user_arn %q: expected * or acs:ram:*:<account-id>:*", userArn)
}

// privateLinkEndpointServiceUserSameAccountUid compares two account uid
// spellings by value: both parse as the same decimal number (differing only
// in leading zeros) name the same account, while anything unparseable falls
// back to the raw string.
func privateLinkEndpointServiceUserSameAccountUid(a, b string) bool {
	aId, aOk := privateLinkEndpointServiceUserUid(a)
	bId, bOk := privateLinkEndpointServiceUserUid(b)
	if aOk && bOk {
		return aId == bId
	}
	return a == b
}

func privateLinkEndpointServiceUserValidateIdentityPair(userId, userArn string) error {
	if userId == "" || userArn == "" {
		return nil
	}
	_, ok := privateLinkEndpointServiceUserUid(userId)
	if !ok {
		return fmt.Errorf("Mismatch.UserIdAndUserArn: invalid user_id %q", userId)
	}
	normalizedArn, err := privateLinkEndpointServiceUserNormalizeArn(userArn)
	if err != nil {
		// An ARN that carries no account uid (for example
		// acs:ram:*:*:user/foo) whitelists a user path rather than an
		// account, so it is not comparable with user_id: the plan-time
		// guard defers it instead of rejecting. The apply-time grammar
		// check in Create/Update still rejects malformed ARNs.
		return nil
	}
	if normalizedArn == "*" {
		return fmt.Errorf(`Mismatch.UserIdAndUserArn: user_arn "*" cannot be combined with an explicit user_id; remove user_id to whitelist all accounts`)
	}
	arnAccountId := userIdFromUserARN(normalizedArn)
	if !privateLinkEndpointServiceUserSameAccountUid(arnAccountId, userId) {
		return fmt.Errorf("Mismatch.UserIdAndUserArn: user_arn %q resolves to account %q, which conflicts with the explicitly configured user_id %q", userArn, arnAccountId, userId)
	}
	return nil
}

func ResourceVpcEndpointServiceUser() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudPrivateLinkVpcEndpointServiceUserCreate,
		Read:   resourceAliCloudPrivateLinkVpcEndpointServiceUserRead,
		Update: resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate,
		Delete: resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete,
		Importer: &schema.ResourceImporter{
			State: resourceAliCloudPrivateLinkVpcEndpointServiceUserImportState,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		CustomizeDiff: resourceAliCloudPrivateLinkVpcEndpointServiceUserCustomizeDiff,
		Schema: map[string]*schema.Schema{
			"dry_run": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"service_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"user_arn": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				AtLeastOneOf: []string{"user_id", "user_arn"},
				StateFunc: func(val interface{}) string {
					value, _ := val.(string)
					if normalizedArn, err := privateLinkEndpointServiceUserNormalizeArn(value); err == nil {
						return normalizedArn
					}
					return value
				},
			},
			"user_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				AtLeastOneOf: []string{"user_id", "user_arn"},
			},
		},
	}
}

// resourceAliCloudPrivateLinkVpcEndpointServiceUserCustomizeDiff rejects, at
// plan time, configurations that pair an explicit user_id with a conflicting
// user_arn. user_id is ForceNew, so an update that changes user_arn while
// keeping user_id removes the old entry and re-adds one identified by the new
// UserARN alone; when that ARN is "*" or belongs to another account, the
// apply would silently widen the whitelist instead of updating the account
// the user_id still names.
func resourceAliCloudPrivateLinkVpcEndpointServiceUserCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	return validateVpcEndpointServiceUserRawConfig(d.GetRawConfig())
}

// validateVpcEndpointServiceUserRawConfig checks the consistency of the
// explicitly configured user_id and user_arn. Only values the user actually
// wrote appear in the raw config: an unset Optional+Computed attribute is
// null there even when the state carries its computed backfill, so a
// computed user_id retained next to user_arn="*" is not flagged. Values that
// are still unknown (e.g. references to another resource) are deferred to
// the apply instead of producing a false conflict.
func validateVpcEndpointServiceUserRawConfig(raw cty.Value) error {
	if raw == cty.NilVal || raw.IsNull() || !raw.IsKnown() {
		return nil
	}
	userArn, arnSet := serviceUserRawConfigString(raw.GetAttr("user_arn"))
	userId, idSet := serviceUserRawConfigString(raw.GetAttr("user_id"))
	if !arnSet || !idSet {
		return nil
	}
	if err := privateLinkEndpointServiceUserValidateIdentityPair(userId, userArn); err != nil {
		return err
	}
	return nil
}

// serviceUserRawConfigString interprets one raw-config attribute: null or
// empty means the user did not configure it, unknown defers the decision.
func serviceUserRawConfigString(v cty.Value) (string, bool) {
	if !v.IsKnown() || v.IsNull() {
		return "", false
	}
	s := v.AsString()
	return s, s != ""
}

// resourceAliCloudPrivateLinkVpcEndpointServiceUserImportState keeps the
// passthrough semantics of a plain import and additionally rejects
// contradictory three-part ids before any API call: <service_id>:<user_id>:
// <user_arn> where the user_arn is "*" or resolves to another account than
// the middle user_id segment names two different whitelist entries, and
// adopting either of them would silently manage the other one. A third
// segment the normalizer cannot interpret is kept raw instead of failing the
// import; Read resolves the entry by the user_id segment.
func resourceAliCloudPrivateLinkVpcEndpointServiceUserImportState(d *schema.ResourceData, _ interface{}) ([]*schema.ResourceData, error) {
	parts := strings.SplitN(d.Id(), ":", 3)
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid resource id %s, expected format <service_id>:<user_id> or <service_id>:<user_id>:<user_arn>", d.Id())
	}
	if len(parts) == 3 && parts[2] != "" {
		if normalizedArn, err := privateLinkEndpointServiceUserNormalizeArn(parts[2]); err == nil {
			parts[2] = normalizedArn
			d.SetId(strings.Join(parts, ":"))
		}
	}
	if err := validateVpcEndpointServiceUserIdSegments(parts); err != nil {
		return nil, err
	}
	return []*schema.ResourceData{d}, nil
}

// validateVpcEndpointServiceUserIdSegments rejects a three-part id whose
// middle user_id segment and trailing user_arn segment are both set and
// contradict each other: a wildcard user_arn never identifies the concrete
// user_id, and an ARN of another account resolves to a different user_id.
// The messages name the segments of the offending resource id so the caller
// learns which import/update id is rejected and why. A trailing segment the
// normalizer cannot interpret cannot be proven to contradict the user_id
// segment; it defers to Read instead of rejecting, the same way the
// plan-time guard defers ARNs it cannot compare.
func validateVpcEndpointServiceUserIdSegments(parts []string) error {
	if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
		return nil
	}
	userId, userArn := parts[1], parts[2]
	if _, ok := privateLinkEndpointServiceUserUid(userId); !ok {
		return fmt.Errorf("invalid resource id %s: Mismatch.UserIdAndUserArn: invalid user_id segment %q", strings.Join(parts, ":"), userId)
	}
	normalizedArn, err := privateLinkEndpointServiceUserNormalizeArn(userArn)
	if err != nil {
		return nil
	}
	if normalizedArn == "*" {
		return fmt.Errorf(`invalid resource id %s: Mismatch.UserIdAndUserArn: user_arn "*" cannot be combined with the user_id segment %q`, strings.Join(parts, ":"), userId)
	}
	arnAccountId := userIdFromUserARN(normalizedArn)
	if !privateLinkEndpointServiceUserSameAccountUid(arnAccountId, userId) {
		return fmt.Errorf("invalid resource id %s: Mismatch.UserIdAndUserArn: user_arn %q resolves to account %q, which conflicts with the user_id segment %q", strings.Join(parts, ":"), userArn, arnAccountId, userId)
	}
	return nil
}

func resourceAliCloudPrivateLinkVpcEndpointServiceUserCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "AddUserToVpcEndpointService"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["ServiceId"] = d.Get("service_id")
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	userId := ""
	if v, ok := d.GetOk("user_id"); ok {
		userId = v.(string)
	}
	userArn := ""
	if v, ok := d.GetOk("user_arn"); ok {
		userArn = v.(string)
	}
	if userId == "" && userArn == "" {
		return fmt.Errorf("at least one non-empty value of user_id or user_arn must be specified")
	}
	if userArn != "" {
		normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(userArn)
		if normalizeErr != nil {
			return normalizeErr
		}
		userArn = normalizedArn
	}
	if err := privateLinkEndpointServiceUserValidateIdentityPair(userId, userArn); err != nil {
		return err
	}
	if userId != "" {
		request["UserId"] = userId
	}
	if userArn != "" {
		request["UserARN"] = userArn
	}
	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.DefaultWritePolicy().WithExtraCodes("ConcurrentCallNotSupported", "SystemBusy"), func() (map[string]interface{}, error) {
		return client.RpcPost("Privatelink", "2020-04-15", action, query, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_user", action, errs.AlibabaCloudSdkGoERROR)
	}

	// The service normalizes account-level ARNs (acs:ram:*:<uid>:*) into UserId
	// whitelist entries, so the response carries the normalized userId. Keep it
	// in the id to allow Read to point-query the Users view; pure ARN entries
	// (e.g. "*") have no UserId and keep an empty middle segment. The write has
	// already succeeded here, so an unusable response value (missing, zero or
	// unconvertible) falls back to the configured user_id / the ARN instead of
	// failing before the id is set, which would leak the whitelist entry.
	if response["UserId"] != nil {
		if id, ok := privateLinkEndpointServiceUserUid(response["UserId"]); ok && id > 0 {
			userId = strconv.FormatInt(id, 10)
		}
	}
	if userId == "" {
		userId = userIdFromUserARN(userArn)
	}
	if userArn != "" {
		d.SetId(fmt.Sprintf("%v:%v:%v", request["ServiceId"], userId, userArn))
	} else {
		d.SetId(fmt.Sprintf("%v:%v", request["ServiceId"], userId))
	}

	// The add is eventually consistent: the list views may lag the write. Wait
	// for the new entry to become visible so a delayed entry surfaces as a
	// retriable error instead of a not-found Read that silently drops the
	// resource from state.
	if err := resourceAliCloudPrivateLinkVpcEndpointServiceUserWaitVisible(d.Id(), meta, d.Timeout(schema.TimeoutCreate)); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "AddUserToVpcEndpointService", errs.AlibabaCloudSdkGoERROR)
	}

	return resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, meta)
}

func resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	privateLinkServiceV2 := PrivateLinkServiceV2{client}

	// States created before user_arn joined the id keep the configured value
	// only in the user_arn attribute: when the id carries no principal
	// segment, describe by the state user_arn so those states keep refreshing
	// after the upgrade instead of failing on the id grammar.
	describeId := d.Id()
	if idParts := strings.SplitN(describeId, ":", 3); len(idParts) >= 2 && idParts[1] == "" && (len(idParts) == 2 || idParts[2] == "") {
		if legacyArn := d.Get("user_arn").(string); legacyArn != "" {
			normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(legacyArn)
			if normalizeErr != nil {
				return errs.WrapError(normalizeErr)
			}
			describeId = fmt.Sprintf("%v::%v", idParts[0], normalizedArn)
		}
	}
	objectRaw, err := privateLinkServiceV2.DescribePrivateLinkVpcEndpointServiceUser(describeId)
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_privatelink_vpc_endpoint_service_user DescribePrivateLinkVpcEndpointServiceUser Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	parts := strings.SplitN(d.Id(), ":", 3)
	if len(parts) < 2 {
		return fmt.Errorf("invalid resource id %s, expected format <service_id>:<user_id> or <service_id>:<user_id>:<user_arn>", d.Id())
	}
	if err := d.Set("service_id", parts[0]); err != nil {
		return errs.WrapError(err)
	}

	userId := parts[1]
	if value, exists := objectRaw["UserId"]; exists && value != nil && value != "" {
		id, ok := privateLinkEndpointServiceUserUid(value)
		if !ok {
			return errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned an invalid UserId %v", value))
		}
		userId = strconv.FormatInt(id, 10)
	}
	// userArn is resolved before the user_id backfill so the backfill can
	// fall back on it: the UserARNs view entries carry no UserId, so a
	// legacy empty-segment state (described through the state user_arn)
	// would otherwise refresh user_id to empty and ForceNew an unexpected
	// replacement. An empty trailing user_arn segment is the two-segment
	// form, the same classification Delete and Update use for parts[2] != "":
	// the id must not be parsed as a third-segment ARN of "".
	userArn := ""
	idArnRaw := false
	if len(parts) == 3 && parts[2] != "" {
		normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(parts[2])
		if normalizeErr != nil {
			// A legacy third segment the normalizer cannot interpret (the
			// raw value a pre-upgrade state or import recorded) falls back to
			// the raw value, the same fallback the remove request uses, so
			// refresh, plan and destroy keep working; the identity checks
			// below cannot compare a raw segment and skip themselves.
			userArn = parts[2]
			idArnRaw = true
		} else {
			userArn = normalizedArn
		}
	} else if userArn = d.Get("user_arn").(string); userArn != "" {
		// A two-segment id with a non-empty user_id names a plain UserId
		// entry; the state user_arn may be a dirty value left by the
		// v1.295.0 no-op update. Dropping it keeps refresh, plan and
		// destroy working, while configuration-side conflicts are still
		// caught by CustomizeDiff. An empty trailing segment has no
		// user_id fallback and stays strict.
		normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(userArn)
		if normalizeErr != nil {
			if len(parts) == 2 && parts[1] != "" {
				userArn = ""
			} else {
				return errs.WrapError(normalizeErr)
			}
		} else if len(parts) == 2 && parts[1] != "" && !privateLinkEndpointServiceUserSameAccountUid(userIdFromUserARN(normalizedArn), userId) {
			userArn = ""
		} else {
			userArn = normalizedArn
		}
	}
	if userId == "" && userArn != "" {
		userId = userIdFromUserARN(userArn)
	}
	if err := d.Set("user_id", userId); err != nil {
		return errs.WrapError(err)
	}
	if userArn != "" && !idArnRaw {
		if value, exists := objectRaw["UserARN"]; exists && value != nil && value != "" {
			valueArn, ok := value.(string)
			if !ok {
				return errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned UserARN as %T, want a string", value))
			}
			responseArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(valueArn)
			if normalizeErr != nil {
				return errs.WrapError(normalizeErr)
			}
			if responseArn != userArn {
				return errs.WrapError(fmt.Errorf("ListVpcEndpointServiceUsers returned UserARN %q for resource identity %q", responseArn, userArn))
			}
		}
	}
	if err := privateLinkEndpointServiceUserValidateIdentityPair(userId, userArn); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("user_arn", userArn); err != nil {
		return errs.WrapError(err)
	}
	return nil
}

func resourceAliCloudPrivateLinkVpcEndpointServiceUserUpdate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	// service_id and user_id are ForceNew, so only user_arn can change here.
	// The whitelist membership has no in-place modify API: changing user_arn
	// removes the old entry and adds the new one, then rebuilds the id so
	// Read and Delete keep describing the live entry.
	if !d.HasChange("user_arn") {
		return nil
	}
	if err := validateVpcEndpointServiceUserRawConfig(d.GetRawConfig()); err != nil {
		return err
	}
	oldId := d.Id()
	parts := strings.SplitN(oldId, ":", 3)
	if len(parts) < 2 {
		return fmt.Errorf("invalid resource id %s, expected format <service_id>:<user_id> or <service_id>:<user_id>:<user_arn>", oldId)
	}
	if err := validateVpcEndpointServiceUserIdSegments(parts); err != nil {
		return err
	}
	serviceId := parts[0]

	// Resolve the new user_arn and, when it is being cleared, the user_id
	// that will identify the re-added entry, before any write: an
	// unsatisfiable clear must fail without removing the member first.
	newArn := d.Get("user_arn").(string)
	if newArn != "" {
		normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(newArn)
		if normalizeErr != nil {
			return normalizeErr
		}
		newArn = normalizedArn
	}
	clearUserId := ""
	if newArn == "" {
		if v, ok := d.GetOk("user_id"); ok {
			clearUserId = v.(string)
		} else if parts[1] != "" {
			clearUserId = parts[1]
		}
		if clearUserId == "" {
			return fmt.Errorf("clearing user_arn requires user_id to identify the whitelist entry")
		}
	}

	// Remove the old entry identified by the id segments; they are
	// authoritative for what was actually created.
	removeAction := "RemoveUserFromVpcEndpointService"
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})
	removeRequest := make(map[string]interface{})
	removeRequest["ServiceId"] = serviceId
	removeRequest["RegionId"] = client.RegionId
	removeRequest["ClientToken"] = helper.BuildClientToken(removeAction)
	if len(parts) == 3 && parts[2] != "" {
		// States written before id normalization may carry the bare account
		// uid in the third segment: send the normalized account-level ARN,
		// which is how the service stores the entry, and fall back to the
		// raw segment only when it cannot be normalized.
		if normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(parts[2]); normalizeErr == nil {
			removeRequest["UserARN"] = normalizedArn
		} else {
			removeRequest["UserARN"] = parts[2]
		}
	} else if parts[1] != "" {
		removeRequest["UserId"] = parts[1]
	} else {
		// States created before user_arn joined the id keep the configured
		// value only in the user_arn attribute: the prior value is the
		// principal the entry was actually created with.
		legacyArn, _ := d.GetChange("user_arn")
		legacyUserArn, ok := legacyArn.(string)
		if !ok || legacyUserArn == "" {
			return fmt.Errorf("invalid resource id %s: it names neither a user_id nor a user_arn segment and no user_arn remains in the state to identify the whitelist entry", oldId)
		}
		normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(legacyUserArn)
		if normalizeErr != nil {
			return normalizeErr
		}
		removeRequest["UserARN"] = normalizedArn
	}
	if v, ok := d.GetOkExists("dry_run"); ok {
		removeRequest["DryRun"] = v
	}
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy().WithExtraCodes("ConcurrentCallNotSupported", "SystemBusy"), func() (map[string]interface{}, error) {
		return client.RpcPost("Privatelink", "2020-04-15", removeAction, query, removeRequest, false)
	})
	logs.AddDebug(removeAction, response, removeRequest)
	// The old entry (or its parent endpoint service) may already be gone
	// (e.g. a retry after a failed add, or the service was deleted out of
	// band); proceed to add the new one in that case.
	if err != nil && !isVpcEndpointServiceUserNotFound(err) {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, oldId, removeAction, errs.AlibabaCloudSdkGoERROR)
	}

	// Add the new entry. Only the new UserARN is sent: user_id is ForceNew
	// and its state value may be a retained computed value that does not
	// identify the new entry, and the service normalizes account-level ARNs
	// into UserId entries on its own.
	if newArn != "" {
		addAction := "AddUserToVpcEndpointService"
		addRequest := make(map[string]interface{})
		addRequest["ServiceId"] = serviceId
		addRequest["RegionId"] = client.RegionId
		addRequest["ClientToken"] = helper.BuildClientToken(addAction)
		addRequest["UserARN"] = newArn
		if v, ok := d.GetOkExists("dry_run"); ok {
			addRequest["DryRun"] = v
		}
		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy().WithExtraCodes("ConcurrentCallNotSupported", "SystemBusy"), func() (map[string]interface{}, error) {
			return client.RpcPost("Privatelink", "2020-04-15", addAction, query, addRequest, false)
		})
		logs.AddDebug(addAction, response, addRequest)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_user", addAction, errs.AlibabaCloudSdkGoERROR)
		}

		// Rebuild the id from the new entry, following the same
		// normalization as Create. The add has already succeeded here, so an
		// unusable response UserId falls back to the ARN instead of failing
		// before the id is set, which would leak the new whitelist entry.
		userId := ""
		if response["UserId"] != nil {
			if id, ok := privateLinkEndpointServiceUserUid(response["UserId"]); ok && id > 0 {
				userId = strconv.FormatInt(id, 10)
			}
		}
		if userId == "" {
			userId = userIdFromUserARN(newArn)
		}
		d.SetId(fmt.Sprintf("%v:%v:%v", serviceId, userId, newArn))

		// Same eventual-visibility concern as Create: wait for the new entry
		// before reading, so a lagging list view does not read as not-found.
		if waitErr := resourceAliCloudPrivateLinkVpcEndpointServiceUserWaitVisible(d.Id(), meta, d.Timeout(schema.TimeoutUpdate)); waitErr != nil {
			return errs.WrapErrorf(waitErr, errs.DefaultErrorMsg, d.Id(), "AddUserToVpcEndpointService", errs.AlibabaCloudSdkGoERROR)
		}
	} else {
		// user_arn was cleared while user_id still identifies the desired
		// entry: re-add it as a plain UserId entry instead of leaving the
		// whitelist silently without the member (the remove above already ran).
		// Otherwise Update would report success while only removing. Note that
		// a config-driven clear never reaches this path with SDKv2: Terraform
		// core interprets "" on an Optional+Computed attribute as "unset", so
		// clearing user_arn in the config produces no diff and no Update call.
		// The branch stays as a defensive path for any other diff-to-empty
		// source (e.g. a future semantics change), keeping the member listed.
		// clearUserId was resolved and validated before the remove above, so
		// this branch cannot fail after the member has already been removed.
		userId := clearUserId
		addAction := "AddUserToVpcEndpointService"
		addRequest := make(map[string]interface{})
		addRequest["ServiceId"] = serviceId
		addRequest["RegionId"] = client.RegionId
		addRequest["ClientToken"] = helper.BuildClientToken(addAction)
		addRequest["UserId"] = userId
		if v, ok := d.GetOkExists("dry_run"); ok {
			addRequest["DryRun"] = v
		}
		response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy().WithExtraCodes("ConcurrentCallNotSupported", "SystemBusy"), func() (map[string]interface{}, error) {
			return client.RpcPost("Privatelink", "2020-04-15", addAction, query, addRequest, false)
		})
		logs.AddDebug(addAction, response, addRequest)
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_user", addAction, errs.AlibabaCloudSdkGoERROR)
		}

		d.SetId(fmt.Sprintf("%v:%v", serviceId, userId))
		if waitErr := resourceAliCloudPrivateLinkVpcEndpointServiceUserWaitVisible(d.Id(), meta, d.Timeout(schema.TimeoutUpdate)); waitErr != nil {
			return errs.WrapErrorf(waitErr, errs.DefaultErrorMsg, d.Id(), "AddUserToVpcEndpointService", errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudPrivateLinkVpcEndpointServiceUserRead(d, meta)
}

func resourceAliCloudPrivateLinkVpcEndpointServiceUserDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	// The id is <service_id>:<user_id> or <service_id>:<user_id>:<user_arn>;
	// the middle segment is empty for pure ARN entries such as "*".
	parts := strings.SplitN(d.Id(), ":", 3)
	if len(parts) < 2 {
		return fmt.Errorf("invalid resource id %s, expected format <service_id>:<user_id> or <service_id>:<user_id>:<user_arn>", d.Id())
	}
	action := "RemoveUserFromVpcEndpointService"
	var request map[string]interface{}
	var response map[string]interface{}
	var err error
	query := make(map[string]interface{})
	request = make(map[string]interface{})
	request["ServiceId"] = parts[0]
	request["RegionId"] = client.RegionId
	request["ClientToken"] = helper.BuildClientToken(action)

	if len(parts) == 3 && parts[2] != "" {
		// States written before id normalization may carry the bare account
		// uid in the third segment: send the normalized account-level ARN,
		// which is how the service stores the entry, and fall back to the
		// raw segment only when it cannot be normalized.
		if normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(parts[2]); normalizeErr == nil {
			request["UserARN"] = normalizedArn
		} else {
			request["UserARN"] = parts[2]
		}
	} else if parts[1] != "" {
		request["UserId"] = parts[1]
	} else if legacyArn := d.Get("user_arn").(string); legacyArn != "" {
		// States created before user_arn joined the id keep the configured
		// value only in the user_arn attribute: without this fallback the
		// remove request would carry no principal at all.
		normalizedArn, normalizeErr := privateLinkEndpointServiceUserNormalizeArn(legacyArn)
		if normalizeErr != nil {
			return normalizeErr
		}
		request["UserARN"] = normalizedArn
	} else {
		return fmt.Errorf("invalid resource id %s: it names neither a user_id nor a user_arn segment and no user_arn remains in the state to identify the whitelist entry", d.Id())
	}
	if v, ok := d.GetOkExists("dry_run"); ok {
		request["DryRun"] = v
	}
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutDelete), helper.DefaultWritePolicy().WithExtraCodes("ConcurrentCallNotSupported", "SystemBusy"), func() (map[string]interface{}, error) {
		// Each attempt uses a fresh ClientToken, as the legacy loop did.
		request["ClientToken"] = helper.BuildClientToken(action)
		return client.RpcPost("Privatelink", "2020-04-15", action, query, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		// A parent endpoint service (or whitelist entry) that was deleted out
		// of band returns HTTP 400 with the EndpointServiceNotFound code, whose
		// message does not contain "NotFound"; treat it as already removed.
		if isVpcEndpointServiceUserNotFound(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// resourceAliCloudPrivateLinkVpcEndpointServiceUserWaitVisible polls the
// describe call until the whitelist entry becomes visible in the list views.
// AddUserToVpcEndpointService is eventually consistent: a not-yet-visible
// entry must be retried within the operation timeout instead of being read
// as not-found (which would silently clear the resource id).
func resourceAliCloudPrivateLinkVpcEndpointServiceUserWaitVisible(id string, meta interface{}, timeout time.Duration) error {
	client := meta.(*client.AliyunClient)
	privateLinkServiceV2 := PrivateLinkServiceV2{client}
	_, err := helper.RetryWithPolicy(context.Background(), timeout, helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errs.NotFoundError(err)
	}), func() (map[string]interface{}, error) {
		return privateLinkServiceV2.DescribePrivateLinkVpcEndpointServiceUser(id)
	})
	return err
}

// vpcEndpointServiceUserNotFoundCode is the exact Privatelink contract error
// code returned by RemoveUserFromVpcEndpointService when the parent endpoint
// service or the whitelist entry no longer exists. The API returns it with
// HTTP 400 and a message that does not contain "NotFound", so
// errs.NotFoundError does not classify it.
const vpcEndpointServiceUserNotFoundCode = "EndpointServiceNotFound"

// isVpcEndpointServiceUserNotFound reports whether err means the whitelist
// entry (or its parent endpoint service) is already gone. Only the exact
// contract code is matched: errs.IsExpectedErrors also accepts a code that is
// a prefix of the expected code and Data substrings, which could misclassify
// permission or parameter errors as not found.
func isVpcEndpointServiceUserNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errs.NotFoundError(err) {
		return true
	}
	sdkErr, ok := err.(*tea.SDKError)
	return ok && tea.StringValue(sdkErr.Code) == vpcEndpointServiceUserNotFoundCode
}

// userIdFromUserARN extracts the account uid from an account-level ARN
// (acs:ram:*:<user_id>:*). The service normalizes such ARNs into UserId
// whitelist entries, so the extracted uid is the corresponding user_id.
// It returns an empty string for ARNs without a uid, e.g. "*".
func userIdFromUserARN(arn string) string {
	parts := strings.Split(arn, ":")
	if len(parts) != 5 || parts[0] != "acs" || parts[1] != "ram" || parts[2] != "*" || parts[4] != "*" {
		return ""
	}
	if _, ok := privateLinkEndpointServiceUserUid(parts[3]); !ok {
		return ""
	}
	return parts[3]
}
