package sls

import (
	"fmt"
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
	return &schema.Resource{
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
				Type:     schema.TypeSet,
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
						},
					},
				},
				MaxItems: 1,
			},
			//field search
			"field_search": {
				Type:     schema.TypeSet,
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
		var keySet []map[string]interface{}
		for k, v := range keys {
			mapping := map[string]interface{}{
				"name":             k,
				"type":             v.Type,
				"alias":            v.Alias,
				"case_sensitive":   v.CaseSensitive,
				"include_chinese":  v.Chn,
				"token":            strings.Join(v.Token, ""),
				"enable_analytics": v.DocValue,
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
