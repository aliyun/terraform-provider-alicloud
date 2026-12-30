package sls

import (
	"fmt"
	"sort"
	"strings"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudLogStoreIndex() *schema.Resource {
	r := &schema.Resource{
		Create: resourceAlicloudLogStoreIndexCreate,
		Read:   resourceAlicloudLogStoreIndexRead,
		Update: resourceAlicloudLogStoreIndexUpdate,
		Delete: resourceAlicloudLogStoreIndexDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"project": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"logstore": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"log_reduce": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"log_reduce_black_list": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"log_reduce_white_list": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"max_text_len": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"ttl": {
				Type:     schema.TypeInt,
				Computed: true,
			},

			// lintignore: S018
			"full_text": {
				Type: schema.TypeSet,
				// Element identity is insensitive to the order of the token
				// characters: the SLS API treats the index token as an
				// unordered set of separators and may echo it in a permuted
				// order. The Set hash is attached below the literal (same
				// pattern as the vpn attachment tunnel options) so the
				// nested attribute layout stays untouched; see
				// logStoreIndexElemHash.
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"case_sensitive": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"include_chinese": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"token": {
							Type:     schema.TypeString,
							Optional: true,
							// The token is an unordered set of separator
							// characters, so a difference that only reorders
							// them is not drift (see sameTokenChars).
							DiffSuppressFunc: logStoreIndexTokenDiffSuppress,
						},
					},
				},
				MaxItems: 1,
			},
			//field search
			"field_search": {
				Type: schema.TypeSet,
				// Same token order-insensitive identity as full_text (see
				// logStoreIndexElemHash): the server persists and echoes
				// the configured token for every field type, including
				// long/double. The Set hash is attached below the
				// literal; see logStoreIndexElemHash.
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"type": {
							Type:         schema.TypeString,
							Optional:     true,
							Default:      "long",
							ValidateFunc: validation.StringInSlice([]string{"text", "long", "double", "json"}, false),
						},
						"alias": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"case_sensitive": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"include_chinese": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  false,
						},
						"token": {
							Type:     schema.TypeString,
							Optional: true,
							// The token is an unordered set of separator
							// characters, so a difference that only reorders
							// them is not drift (see sameTokenChars).
							DiffSuppressFunc: logStoreIndexTokenDiffSuppress,
						},
						"enable_analytics": {
							Type:     schema.TypeBool,
							Optional: true,
							Default:  true,
						},
						"json_keys": {
							Type:     schema.TypeSet,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"type": {
										Type:     schema.TypeString,
										Optional: true,
										Default:  "long",
									},
									"alias": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"doc_value": {
										Type:     schema.TypeBool,
										Optional: true,
										Default:  true,
									},
								},
							},
						},
					},
				},
				MinItems: 1,
			},
		},
	}
	fullText := r.Schema["full_text"]
	fullText.Set = func(v interface{}) int {
		return logStoreIndexElemHash(v, fullText.Elem.(*schema.Resource))
	}
	fieldSearch := r.Schema["field_search"]
	fieldSearch.Set = func(v interface{}) int {
		return logStoreIndexElemHash(v, fieldSearch.Elem.(*schema.Resource))
	}
	return r
}

// logStoreIndexElemHash hashes one full_text/field_search element map for
// set identity. The SDKv2 set diff compares whole elements by hash code, so
// the hash function is where the element identity semantics are declared.
// The token is normalized before hashing: its characters are sorted, because
// the SLS API treats the token as an unordered set of separator characters
// and may echo it in a permuted order; the server persists and echoes the
// configured token for every field type (long/double included), so the token
// of every element takes part in its identity and a token-only change is a
// real update. Every other attribute keeps its raw value, so any semantic
// change (token character set, type, name, json_keys, ...) still changes the
// hash and triggers UpdateIndex.
func logStoreIndexElemHash(value interface{}, elem *schema.Resource) int {
	m, ok := value.(map[string]interface{})
	if !ok {
		return 0
	}
	normalized := make(map[string]interface{}, len(m))
	for k, v := range m {
		normalized[k] = v
	}
	if token, ok := m["token"].(string); ok {
		normalized["token"] = sortTokenChars(token)
	}
	return schema.HashResource(elem)(normalized)
}

func resourceAlicloudLogStoreIndexCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	logService := Service{client}

	_, fullOk := d.GetOk("full_text")
	_, fieldOk := d.GetOk("field_search")
	if !fullOk && !fieldOk {
		return errs.WrapError(errs.Error("At least one of the 'full_text' and 'field_search' should be specified."))
	}

	project := d.Get("project").(string)
	store, err := logService.DescribeLogStore(fmt.Sprintf("%s%s%s", project, COLON_SEPARATED, d.Get("logstore").(string)))
	if err != nil {
		return errs.WrapError(err)
	}

	if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
		raw, err := store.GetIndex()
		if err != nil {
			if errs.IsExpectedErrors(err, []string{errs.LogClientTimeout}) {
				time.Sleep(5 * time.Second)
				return retry.RetryableError(errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_log_store", "GetIndex", errs.AliyunLogGoSdkERROR))
			}
			if !errs.IsExpectedErrors(err, []string{"IndexConfigNotExist"}) {
				return retry.NonRetryableError(errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_log_store", "GetIndex", errs.AliyunLogGoSdkERROR))
			}
		}
		if raw != nil {
			return retry.NonRetryableError(errs.WrapError(errs.Error("There is aleady existing an index in the store %s. Please import it using id '%s%s%s'.",
				store.Name, project, COLON_SEPARATED, store.Name)))
		}
		logs.AddDebug("GetIndex", raw)
		return nil
	}); err != nil {
		return err
	}

	var index sls.Index
	if fullOk {
		index.Line = buildIndexLine(d)
	}
	if fieldOk {
		index.Keys = buildIndexKeys(d)
	}
	if v, ok := d.GetOk("log_reduce"); ok {
		index.LogReduce = v.(bool)
	}
	if v, ok := d.GetOk("log_reduce_black_list"); ok {
		var blackList []string
		for _, item := range v.([]interface{}) {
			blackList = append(blackList, item.(string))
		}
		index.LogReduceBlackListDict = blackList
	}
	if v, ok := d.GetOk("log_reduce_white_list"); ok {
		var whiteList []string
		for _, item := range v.([]interface{}) {
			whiteList = append(whiteList, item.(string))
		}
		index.LogReduceWhiteListDict = whiteList
	}
	if v, ok := d.GetOk("max_text_len"); ok {
		index.MaxTextLen = uint32(v.(int))
	}

	if err := retry.Retry(2*time.Minute, func() *retry.RetryError {

		if e := store.CreateIndex(index); e != nil {
			if errs.IsExpectedErrors(e, []string{"InternalServerError", errs.LogClientTimeout}) {
				return retry.RetryableError(e)
			}
			return retry.NonRetryableError(e)
		}
		logs.AddDebug("CreateIndex", nil)
		return nil
	}); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_log_store_index", "CreateIndex", errs.AliyunLogGoSdkERROR)
	}

	d.SetId(fmt.Sprintf("%s%s%s", project, COLON_SEPARATED, store.Name))

	return resourceAlicloudLogStoreIndexRead(d, meta)
}

func resourceAlicloudLogStoreIndexRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	logService := Service{client}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	index, err := logService.DescribeLogStoreIndex(d.Id())

	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("log_reduce", index.LogReduce)
	d.Set("log_reduce_black_list", index.LogReduceBlackListDict)
	d.Set("log_reduce_white_list", index.LogReduceWhiteListDict)
	d.Set("max_text_len", int(index.MaxTextLen))
	var ttl interface{}
	if index.Ttl != 0 {
		ttl = int(index.Ttl)
	}
	if err := d.Set("ttl", ttl); err != nil {
		return errs.WrapError(err)
	}
	if line := index.Line; line != nil {
		mapping := map[string]interface{}{
			"case_sensitive":  line.CaseSensitive,
			"include_chinese": line.Chn,
			"token":           strings.Join(line.Token, ""),
		}
		if err := d.Set("full_text", []map[string]interface{}{mapping}); err != nil {
			return errs.WrapError(err)
		}
	}
	if keys := index.Keys; keys != nil {
		// State reflects the remote value as-is: the token is written
		// exactly as the API echoes it, in whatever order the server
		// returns. The known read asymmetry is declared at the schema
		// level instead: the token is an unordered set of separator
		// characters (see logStoreIndexElemHash and the token
		// DiffSuppressFunc). A token whose character set actually changed,
		// or any other attribute change, is written raw here and shows up
		// as a diff that triggers UpdateIndex.
		var keySet []map[string]interface{}
		for k, v := range keys {
			mapping := map[string]interface{}{
				"name":             k,
				"type":             v.Type,
				"alias":            v.Alias,
				"case_sensitive":   v.CaseSensitive,
				"include_chinese":  v.Chn,
				"enable_analytics": v.DocValue,
				"token":            strings.Join(v.Token, ""),
			}
			if len(v.JsonKeys) > 0 {

				var result = []map[string]interface{}{}
				for k1, v1 := range v.JsonKeys {
					var value = map[string]interface{}{}
					value["doc_value"] = v1.DocValue
					value["alias"] = v1.Alias
					value["type"] = v1.Type
					value["name"] = k1
					result = append(result, value)
				}
				mapping["json_keys"] = result
			}
			keySet = append(keySet, mapping)
		}
		if err := d.Set("field_search", keySet); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Set("project", parts[0])
	d.Set("logstore", parts[1])
	return nil
}

func resourceAlicloudLogStoreIndexUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	logService := Service{client}
	index, err := logService.DescribeLogStoreIndex(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	update := false
	if d.HasChange("full_text") {
		index.Line = buildIndexLine(d)
		update = true
	}
	if d.HasChange("field_search") {
		index.Keys = buildIndexKeys(d)
		update = true
	}
	if d.HasChange("log_reduce") {
		index.LogReduce = d.Get("log_reduce").(bool)
		update = true
	}
	if d.HasChange("log_reduce_black_list") {
		var blackList []string
		for _, item := range d.Get("log_reduce_black_list").([]interface{}) {
			blackList = append(blackList, item.(string))
		}
		index.LogReduceBlackListDict = blackList
		update = true
	}
	if d.HasChange("log_reduce_white_list") {
		var whiteList []string
		for _, item := range d.Get("log_reduce_white_list").([]interface{}) {
			whiteList = append(whiteList, item.(string))
		}
		index.LogReduceWhiteListDict = whiteList
		update = true
	}
	if d.HasChange("max_text_len") {
		index.MaxTextLen = uint32(d.Get("max_text_len").(int))
		update = true
	}

	if update {
		var requestInfo *sls.Client
		if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
			raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				requestInfo = slsClient
				return nil, slsClient.UpdateIndex(parts[0], parts[1], *index)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{errs.LogClientTimeout}) {
					time.Sleep(5 * time.Second)
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			if logs.DebugOn() {
				logs.AddDebug("UpdateIndex", raw, requestInfo, map[string]interface{}{
					"project":  parts[0],
					"logstore": parts[1],
					"index":    index,
				})
			}
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "UpdateIndex", errs.AliyunLogGoSdkERROR)
		}
	}

	return resourceAlicloudLogStoreIndexRead(d, meta)
}

func resourceAlicloudLogStoreIndexDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	logService := Service{client}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	if _, err := logService.DescribeLogStoreIndex(d.Id()); err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		return errs.WrapError(err)
	}
	var requestInfo *sls.Client
	if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
		raw, err := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
			requestInfo = slsClient
			return nil, slsClient.DeleteIndex(parts[0], parts[1])
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{errs.LogClientTimeout}) {
				time.Sleep(5 * time.Second)
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		if logs.DebugOn() {
			logs.AddDebug("DeleteIndex", raw, requestInfo, map[string]interface{}{
				"project":  parts[0],
				"logstore": parts[1],
			})
		}
		return nil
	}); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteIndex", errs.AliyunLogGoSdkERROR)
	}
	return nil
}

func buildIndexLine(d *schema.ResourceData) *sls.IndexLine {
	if fullText, ok := d.GetOk("full_text"); ok {
		value := fullText.(*schema.Set).List()[0].(map[string]interface{})
		return &sls.IndexLine{
			CaseSensitive: value["case_sensitive"].(bool),
			Chn:           value["include_chinese"].(bool),
			Token:         strings.Split(value["token"].(string), ""),
		}
	}
	return nil
}

// logStoreIndexTokenDiffSuppress suppresses a token diff that only reorders
// the same separator characters: the SLS API treats the index token as an
// unordered set, so such a difference is not drift. A changed character set
// (including a token cleared or added out of band) is not suppressed. A diff
// against an empty string is never suppressed either: the SDK passes the
// zero value as the new value of a removed element, and suppressing there
// would turn the element removal into a NOOP and leave a ghost element in
// the plan.
func logStoreIndexTokenDiffSuppress(k, old, new string, d *schema.ResourceData) bool {
	if old == "" || new == "" {
		return false
	}
	return sameTokenChars(old, new)
}

// sortTokenChars returns the token string with its characters sorted, so
// that two strings containing the same characters in any order compare
// equal. It is the hash-level counterpart of logStoreIndexTokenDiffSuppress.
func sortTokenChars(s string) string {
	r := []rune(s)
	sort.Slice(r, func(i, j int) bool { return r[i] < r[j] })
	return string(r)
}

// sameTokenChars reports whether two token strings consist of the same
// characters, ignoring their order. The SLS API treats the index token as an
// unordered set of separator characters, so a token echoed in a permuted
// order is not a real change of the remote value.
func sameTokenChars(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	ar, br := []rune(a), []rune(b)
	sort.Slice(ar, func(i, j int) bool { return ar[i] < ar[j] })
	sort.Slice(br, func(i, j int) bool { return br[i] < br[j] })
	for i := range ar {
		if ar[i] != br[i] {
			return false
		}
	}
	return true
}

func buildIndexKeys(d *schema.ResourceData) map[string]sls.IndexKey {
	keys := make(map[string]sls.IndexKey)
	if field, ok := d.GetOk("field_search"); ok {
		for _, f := range field.(*schema.Set).List() {
			v := f.(map[string]interface{})
			indexKey := sls.IndexKey{
				Type:          v["type"].(string),
				Alias:         v["alias"].(string),
				DocValue:      v["enable_analytics"].(bool),
				Token:         strings.Split(v["token"].(string), ""),
				CaseSensitive: v["case_sensitive"].(bool),
				Chn:           v["include_chinese"].(bool),
				JsonKeys:      map[string]*sls.JsonKey{},
			}
			jsonKeys := v["json_keys"].(*schema.Set).List()
			for _, e := range jsonKeys {
				value := e.(map[string]interface{})
				name := value["name"].(string)
				alias := value["alias"].(string)
				keyType := value["type"].(string)
				docValue := value["doc_value"].(bool)
				indexKey.JsonKeys[name] = &sls.JsonKey{
					Type:     keyType,
					Alias:    alias,
					DocValue: docValue,
				}

			}
			keys[v["name"].(string)] = indexKey
		}
	}
	return keys
}
