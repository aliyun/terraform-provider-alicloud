package amqpopen

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAmqpStaticAccount() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudAmqpStaticAccountCreate,
		Read:   resourceAliCloudAmqpStaticAccountRead,
		Update: resourceAliCloudAmqpStaticAccountUpdate,
		Delete: resourceAliCloudAmqpStaticAccountDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"access_key": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			// secret_key keeps its base-master declaration (Required, ForceNew,
			// Sensitive); the write-only secret_key_wo pair that briefly lived
			// here was removed by design. The DiffSuppressFunc below is the
			// drift suppression required by remove_sensitive_from_state: see
			// amqpStaticAccountSecretKeyDiffSuppressFunc for the semantics and
			// trade-offs.
			"secret_key": {
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				Sensitive:        true,
				DiffSuppressFunc: amqpStaticAccountSecretKeyDiffSuppressFunc,
			},
			"user_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"password": {
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			},
			// remove_sensitive_from_state controls whether the sensitive
			// password (API-returned) and secret_key (user-provided) are
			// persisted to state. It is Optional and defaults to false (both
			// written to state, masked as sensitive, backward compatible),
			// mirroring alicloud_rds_backup.remove_from_state. When set to
			// true, Read replaces the password with the empty string and the
			// secret_key with the non-reversible marker
			// amqpStaticAccountRemovedKeyDigest on every read, so neither
			// secret is present in state, and the DiffSuppressFunc on
			// secret_key keeps the marker from producing a permanent ForceNew
			// rebuild loop. Toggling it in either direction is applied in
			// place by the no-op Update below (the API has no update operation
			// for static accounts, so nothing is recreated); toggling it back
			// to false re-persists the configured secret_key from the raw
			// configuration within that same apply, so the account is not
			// rebuilt and later plans stay clean.
			"remove_sensitive_from_state": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"master_uid": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAliCloudAmqpStaticAccountCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	var response map[string]interface{}
	action := "CreateOrGetAccount"
	request := make(map[string]interface{})
	var err error

	timestamp := time.Now().UnixMilli()
	request["createTimestamp"] = timestamp

	request["instanceId"] = d.Get("instance_id")
	request["accountAccessKey"] = d.Get("access_key")

	// secret_key reaches Create through the apply diff. A ForceNew replacement
	// triggered while remove_sensitive_from_state was on — another ForceNew
	// attribute (instance_id/access_key) changed, or the resource was tainted —
	// splits into a destroy half and a create half, and the create half's
	// provider call carries a NULL prior state: its apply diff is built
	// against an empty state, where the secret_key DiffSuppressFunc's
	// d.Id() == "" create-time guard declines to suppress, so the
	// {old: "", new: configured key} entry survives and d.Get below returns
	// the configured key. The raw-configuration fallback (populated at apply
	// time only, the same source the Read re-persist branch uses) guards the
	// degraded paths where that is not true: a state slot holding the
	// tf-removed marker (never a valid key) falls back too. If neither the
	// diff nor the raw configuration yields a real key, fail fast rather than
	// dispatch a CreateOrGetAccount without — or wrongly signed in place of —
	// the secret_key HMACs, which the server would reject with a signature
	// error only after the replacement's DeleteAccount already removed the
	// old account.
	secretKey, _ := d.Get("secret_key").(string)
	if secretKey == "" || amqpStaticAccountIsRemovedKey(secretKey) {
		if rawConfig := d.GetRawConfig(); rawConfig != cty.NilVal && !rawConfig.IsNull() {
			if v, ok := rawConfig.AsValueMap()["secret_key"]; ok && !v.IsNull() && v.IsKnown() {
				secretKey = v.AsString()
			}
		}
	}
	if secretKey == "" || amqpStaticAccountIsRemovedKey(secretKey) {
		return fmt.Errorf("failed to resolve the required secret_key of alicloud_amqp_static_account (instance %s): neither the apply diff nor the raw configuration carries a usable value", d.Get("instance_id"))
	}
	mac := hmac.New(sha1.New, []byte(secretKey))
	mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	signature := mac.Sum(nil)
	request["signature"] = hex.EncodeToString(signature)

	macSecret := hmac.New(sha1.New, []byte(strconv.FormatInt(timestamp, 10)))
	macSecret.Write([]byte(secretKey))
	secretSign := macSecret.Sum(nil)
	request["secretSign"] = hex.EncodeToString(secretSign)

	stringToBase64Encode := "2:" + request["instanceId"].(string) + ":" + request["accountAccessKey"].(string)
	request["userName"] = base64.StdEncoding.EncodeToString([]byte(stringToBase64Encode))

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("amqp-open", "2019-12-12", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_amqp_static_account", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(request["instanceId"], ":", request["accountAccessKey"]))

	// The post-create read below is fallible: ListAccounts can fail after
	// CreateOrGetAccount already created the account, and SDKv2 persists the
	// partial state of a failed apply with the diff's new values merged in —
	// which would otherwise leave the configured secret_key in plaintext in
	// state behind the error. Sanitize between establishing the identity and
	// the fallible read, with the exact semantics the Read success path
	// applies: the marker digest of the key this apply signed (the resolved
	// secretKey, never an empty slot) is what a later successful read keeps,
	// so failed and successful creates persist the same sanitized state. The
	// read error itself propagates unchanged — this adds no error path.
	if d.Get("remove_sensitive_from_state").(bool) {
		d.Set("password", "")
		d.Set("secret_key", amqpStaticAccountRemovedKeyDigest(secretKey))
	}

	return resourceAliCloudAmqpStaticAccountRead(d, meta)
}

func resourceAliCloudAmqpStaticAccountRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	amqpOpenService := NewAmqpOpenService(client)

	object, err := amqpOpenService.DescribeAmqpStaticAccount(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_amqp_static_account amqpOpenService.DescribeAmqpStaticAccount Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("instance_id", parts[0])
	d.Set("access_key", parts[1])
	d.Set("user_name", object["userName"])
	// The ListAccounts API returns the static password on every read. By
	// default (remove_sensitive_from_state = false) the password is persisted
	// to state (masked as sensitive) for backward compatibility, and the
	// user-provided secret_key keeps whatever the last apply wrote — unless
	// its state slot still carries the removed-key marker, which the
	// toggle-to-false apply re-persists from the raw configuration (below).
	//
	// When remove_sensitive_from_state is true, the provider actively writes
	// an empty string over the password and replaces the secret_key with the
	// removed-key marker on every read, so neither is present in state —
	// covering newly-created and pre-existing (upgraded or
	// imported-then-toggled) resources alike, and clearing values that an
	// older provider version may have written. For a pre-existing resource
	// the switch is toggled in place by the no-op
	// resourceAliCloudAmqpStaticAccountUpdate, which re-runs this Read so the
	// clearing lands in the same apply.
	//
	// The marker (amqpStaticAccountRemovedKeyDigest) holds only the SHA-256
	// digest of the cleared key, never the key itself, so the state stays free
	// of the secret while plan can still tell the clearing residual apart
	// from a real key rotation — see amqpStaticAccountSecretKeyDiffSuppressFunc.
	// Storing a digest rather than an empty string is also what lets the
	// toggle-to-false plan stay replacement-free without swallowing a
	// concurrent key change: when that apply runs, Read executes again with
	// the switch off while the state slot still holds the marker, and the
	// only remaining copy of the key is the configuration — which the SDK
	// exposes to apply-time reads via GetRawConfig (the diff's RawConfig,
	// populated by DiffFromValues from the plan's raw configuration; it is
	// null at refresh time, where reads have no configuration access — the
	// same configuration-only-at-apply distinction documented on
	// directmail.ResourceConfigSetCreate). Re-persisting the configured
	// value in that same apply restores state == config, so later plans see
	// no secret_key diff and the account is never rebuilt by a mere toggle.
	//
	// This mirrors the parameter-controlled state behavior of
	// alicloud_rds_backup.remove_from_state (resource_alicloud_rds_backup.go),
	// where an Optional bool governs whether a value is kept in state.
	if d.Get("remove_sensitive_from_state").(bool) {
		d.Set("password", "")
		currentKey := d.Get("secret_key").(string)
		if !amqpStaticAccountIsRemovedKey(currentKey) {
			// Idempotent on refresh: an existing marker is never re-hashed.
			d.Set("secret_key", amqpStaticAccountRemovedKeyDigest(currentKey))
		}
	} else {
		d.Set("password", object["password"])
		currentKey := d.Get("secret_key").(string)
		// An empty slot only occurs for a state imported without the key or
		// cleared by a pre-marker provider build; the marker only occurs
		// while the switch was on. Both are re-persisted from the
		// configuration when one is available (apply time only).
		if currentKey == "" || amqpStaticAccountIsRemovedKey(currentKey) {
			if rawConfig := d.GetRawConfig(); rawConfig != cty.NilVal && !rawConfig.IsNull() {
				if v, ok := rawConfig.AsValueMap()["secret_key"]; ok && !v.IsNull() && v.IsKnown() {
					d.Set("secret_key", v.AsString())
				}
			}
		}
	}
	d.Set("master_uid", object["masterUid"])
	d.Set("create_time", object["createTimestamp"])

	return nil
}

// resourceAliCloudAmqpStaticAccountUpdate is a no-op: the amqp-open API has
// no update operation for static accounts (changing the secret requires
// recreating the account). It exists so that changes to the non-ForceNew
// remove_sensitive_from_state argument are applied in place on existing
// (upgraded or imported) resources instead of failing plan with "updates to
// this resource are not supported". The only effects of such a change are
// the state-level ones performed by Read — plus the sanitize guard below,
// which keeps a failed toggle apply from persisting the pre-toggle secrets:
// toggling the switch on replaces the password and secret_key state slots
// with the cleared values, and toggling it off re-persists the password from
// the API and the secret_key from the raw configuration. So — following the
// same-package resourceAliCloudAmqpQueueUpdate — this function logs and
// re-reads the resource, which applies the switch in both directions within
// the same apply run (Terraform does not refresh after apply, so a bare
// `terraform refresh` only applies the clearing once the argument value true
// is already in state). This mirrors alicloud_rds_backup.remove_from_state:
// a writable state-behavior switch whose resource likewise has no
// server-side update and whose Update only logs and returns nil.
func resourceAliCloudAmqpStaticAccountUpdate(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[INFO] Cannot update resource Alicloud Resource Static Account. Only re-read it to apply remove_sensitive_from_state in place.")
	// The re-read is fallible: a failed toggle apply must not persist the
	// pre-toggle plaintext values SDKv2 would otherwise carry over from the
	// prior state (the diff of a toggle carries no secret_key/password
	// values of its own). Sanitize before the read with the exact semantics
	// the Read success path applies — digest of the current state key,
	// idempotent on an existing marker — so failed and successful toggles
	// persist the same sanitized state, while the read error propagates
	// unchanged (no new error path here).
	if d.Get("remove_sensitive_from_state").(bool) {
		d.Set("password", "")
		currentKey := d.Get("secret_key").(string)
		if !amqpStaticAccountIsRemovedKey(currentKey) {
			// Idempotent on refresh: an existing marker is never re-hashed.
			d.Set("secret_key", amqpStaticAccountRemovedKeyDigest(currentKey))
		}
	}
	return resourceAliCloudAmqpStaticAccountRead(d, meta)
}

// amqpStaticAccountRemovedKeyPrefix marks the secret_key state slot while
// remove_sensitive_from_state is on: Read replaces the key with this prefix
// followed by the hex SHA-256 digest of the cleared value. The state never
// holds the key itself (the digest is not reversible), while the digest still
// lets plan verify whether a later config value is the same key.
const amqpStaticAccountRemovedKeyPrefix = "tf-removed:"

func amqpStaticAccountIsRemovedKey(value string) bool {
	return strings.HasPrefix(value, amqpStaticAccountRemovedKeyPrefix)
}

func amqpStaticAccountRemovedKeyDigest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return amqpStaticAccountRemovedKeyPrefix + hex.EncodeToString(sum[:])
}

// amqpStaticAccountSecretKeyDiffSuppressFunc suppresses the plan-time
// secret_key diff caused by the remove_sensitive_from_state state clearing,
// preventing the permanent ForceNew rebuild loop the clearing would otherwise
// cause.
//
// SDKv2 semantics (helper/schema schemaMap.diff): DiffSuppressFunc is applied
// to each attribute of the raw diff and a suppressed attribute is dropped
// from the final InstanceDiff before the plan records it; ForceNew
// (schema.finalizeDiff's RequiresNew) only marks attributes whose diff IS
// recorded, so a suppressed secret_key never triggers a rebuild. Diff
// suppression combined with ForceNew is the established in-repo pattern —
// e.g. alicloud_sddp_data_limit.password and
// alicloud_slb_server_certificate.server_certificate/private_key both
// suppress Optional+ForceNew fields conditionally on sibling attributes.
//
// The d.Id() == "" guard is required: DiffSuppressFunc is also invoked at
// create-time plan (old "" vs new value), where suppressing would strip
// secret_key from the plan and starve Create of the value needed for the
// CreateOrGetAccount HMAC signature.
//
// Suppression is keyed on the STATE side of remove_sensitive_from_state:
// Read only replaces secret_key with the removed-key marker while the switch
// is true in state, so only then can a secret_key diff be the clearing
// residual rather than a real config change. Keying on the CONFIGURATION side
// instead (d.GetOk) was the original defect in this change: on the
// toggle-to-false plan the config switch is already false, so the residual
// state-marker-vs-config-value diff was no longer suppressed and the ForceNew
// attribute planned a DeleteAccount + CreateOrGetAccount replacement that
// regenerated the password even though neither the account nor the key
// changed. The state-side switch stays true on that plan, keeping the
// residual suppressible; the toggle apply itself then re-persists the
// configured key (Read via the no-op Update), so the suppression is one-shot
// and later plans see state == config again.
//
// The residual is verified against the marker digest: a config value hashing
// to the recorded digest is the same key Read cleared — suppress, the account
// must not be replaced. A different digest is a real key rotation made while
// the switch was on — keep the diff so the account is replaced exactly once,
// as it would be from the steady switch-off state.
//
// Suppression on a ForceNew replacement triggered by another attribute
// (instance_id/access_key) or a taint drops the secret_key entry from the
// replacement diff, so the replacement Create starts stateless and cannot
// read the key from its state slot; the Create function then recovers the
// configured key from the raw configuration (see the fallback in
// resourceAliCloudAmqpStaticAccountCreate) rather than issuing
// CreateOrGetAccount without the required signature/secretSign.
func amqpStaticAccountSecretKeyDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	if d.Id() == "" {
		return false
	}
	oldSwitch, _ := d.GetChange("remove_sensitive_from_state")
	oldRemove, ok := oldSwitch.(bool)
	if !ok || !oldRemove {
		return false
	}
	if amqpStaticAccountIsRemovedKey(old) {
		sum := sha256.Sum256([]byte(new))
		return strings.TrimPrefix(old, amqpStaticAccountRemovedKeyPrefix) == hex.EncodeToString(sum[:])
	}
	// A state cleared to the empty string (never a valid key: the argument is
	// Required) predates the marker: no digest to compare, so suppress to keep
	// the toggle-to-false plan free of the rebuild loop; the Read during that
	// apply re-persists the config value. Any other non-marker old value is a
	// real key a failed toggle-on apply left in state (the apply died before
	// Read replaced it with the marker): suppressing that would swallow a
	// genuine secret_key rotation made while the switch was on, so keep the
	// diff and let the account be replaced.
	return old == ""
}

func resourceAliCloudAmqpStaticAccountDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	action := "DeleteAccount"
	var response map[string]interface{}
	var err error

	request := make(map[string]interface{})

	if v, ok := d.GetOk("user_name"); ok {
		request["UserName"] = v
	}
	if v, ok := d.GetOk("create_time"); ok {
		request["CreateTimestamp"] = v
	}

	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutDelete)), func() *retry.RetryError {
		response, err = client.RpcPost("amqp-open", "2019-12-12", action, nil, request, true)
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
