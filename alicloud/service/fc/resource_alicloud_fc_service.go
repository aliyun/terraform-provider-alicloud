package fc

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/fc-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceAlicloudFCService() *schema.Resource {
	return &schema.Resource{
		Create: resourceAlicloudFCServiceCreate,
		Read:   resourceAlicloudFCServiceRead,
		Update: resourceAlicloudFCServiceUpdate,
		Delete: resourceAlicloudFCServiceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		DeprecationMessage: "This resource has been deprecated since v1.272.0 and will be removed in the future. Please use 'alicloud_fcv3_function' instead.",

		Schema: map[string]*schema.Schema{
			"name": {
				Type:          schema.TypeString,
				Optional:      true,
				Computed:      true,
				ForceNew:      true,
				ConflictsWith: []string{"name_prefix"},
				ValidateFunc:  validation.StringLenBetween(1, 128),
			},
			"name_prefix": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringLenBetween(0, 122),
			},

			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},

			"tags": tags.TagsSchemaWithIgnore(),
			"internet_access": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			"role": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"log_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"project": {
							Type:     schema.TypeString,
							Required: true,
						},
						"logstore": {
							Type:     schema.TypeString,
							Required: true,
						},
						"enable_request_metrics": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"enable_instance_metrics": {
							Type:     schema.TypeBool,
							Optional: true,
						},
					},
				},
			},
			"vpc_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"vswitch_ids": {
							Type:     schema.TypeSet,
							Required: true,
							Elem:     &schema.Schema{Type: schema.TypeString},
							Set:      schema.HashString,
						},
						"security_group_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"vpc_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"nas_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"user_id": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"group_id": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"mount_points": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"server_addr": {
										Type:     schema.TypeString,
										Required: true,
									},
									"mount_dir": {
										Type:     schema.TypeString,
										Required: true,
									},
								},
							},
						},
					},
				},
			},
			"tracing_config": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Type:     schema.TypeString,
							Required: true,
						},
						// lintignore: S006
						"params": {
							Type:     schema.TypeMap,
							Required: true,
						},
					},
				},
			},
			"publish": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"last_modified": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"service_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func resourceAlicloudFCServiceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	var name string
	if v, ok := d.GetOk("name"); ok {
		name = v.(string)
	} else if v, ok := d.GetOk("name_prefix"); ok {
		name = id.PrefixedUniqueId(v.(string))
	} else {
		name = id.UniqueId()
	}

	project, logstore, enable_request_metrics, enable_instance_metrics, err := parseLogConfig(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}
	request := &fc.CreateServiceInput{
		ServiceName:    helper.StringPointer(name),
		Description:    helper.StringPointer(d.Get("description").(string)),
		InternetAccess: helper.BoolPointer(d.Get("internet_access").(bool)),
		Role:           helper.StringPointer(d.Get("role").(string)),
		LogConfig: &fc.LogConfig{
			Project:               helper.StringPointer(project),
			Logstore:              helper.StringPointer(logstore),
			EnableRequestMetrics:  helper.BoolPointer(enable_request_metrics),
			EnableInstanceMetrics: helper.BoolPointer(enable_instance_metrics),
		},
	}
	vpcConfig, err := parseVpcConfig(d, meta)
	if err != nil {
		return errs.WrapError(err)
	}
	request.VPCConfig = vpcConfig
	nasConfig, err := parseNasConfig(d)
	if err != nil {
		return errs.WrapError(err)
	}
	request.NASConfig = nasConfig
	tracingConfig, err := parseTracingConfig(d)
	if err != nil {
		return errs.WrapError(err)
	}
	request.TracingConfig = tracingConfig
	var requestInfo *fc.Client
	var response *fc.CreateServiceOutput
	if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
		raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
			requestInfo = fcClient
			return fcClient.CreateService(request)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"AccessDenied", "does not exist"}) {
				return retry.RetryableError(err)
			}
			// Work around the "log project doest not exist" error since SLS log project CRUD is not strong consistency.
			if e, ok := err.(*fc.ServiceError); ok {
				if r := regexp.MustCompile("project.*does not exist"); e.ErrorCode == "InvalidArgument" && r.MatchString(e.ErrorMessage) {
					return retry.RetryableError(err)
				}
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("CreateService", raw, requestInfo, request)
		response, _ = raw.(*fc.CreateServiceOutput)
		return nil

	}); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_fc_service", "CreateService", errs.FcGoSdk)
	}

	d.SetId(*response.ServiceName)

	etag := response.Header.Get("ETag")
	if d.Get("publish").(bool) {
		input := &fc.PublishServiceVersionInput{
			ServiceName: response.ServiceName,
			IfMatch:     &etag,
		}
		input.Description = response.Description
		if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
			raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
				requestInfo = fcClient
				return fcClient.PublishServiceVersion(input)
			})
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"AccessDenied", "ServiceNotFound"}) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug("PublishServiceVersion", raw, requestInfo, request)
			return nil

		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_fc_service", "PublishServiceVersion", errs.FcGoSdk)
		}
	}
	if _, ok := d.GetOk("tags"); ok {
		resourceArn, err := parseResourceArn(d, meta)
		if err != nil {
			return errs.WrapError(err)
		}
		fcService := Service{client}

		err = fcService.SetResourceTags(d, &resourceArn)
		if err != nil {
			return errs.WrapError(err)
		}
	}
	return resourceAlicloudFCServiceRead(d, meta)
}

func resourceAlicloudFCServiceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	fcService := Service{client}

	object, err := fcService.DescribeFcService(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("name", object.ServiceName)
	d.Set("service_id", object.ServiceID)
	d.Set("description", object.Description)
	d.Set("internet_access", object.InternetAccess)
	d.Set("role", object.Role)
	if t := object.Tags; t != nil {
		d.Set("tags", tags.TagsToMap(t))
	}
	var logConfigs []map[string]interface{}
	if logconfig := object.LogConfig; logconfig != nil && *logconfig.Project != "" {
		logConfigs = append(logConfigs, map[string]interface{}{
			"project":                 *logconfig.Project,
			"logstore":                *logconfig.Logstore,
			"enable_request_metrics":  *logconfig.EnableRequestMetrics,
			"enable_instance_metrics": *logconfig.EnableInstanceMetrics,
		})
	}
	if err := d.Set("log_config", logConfigs); err != nil {
		return errs.WrapError(err)
	}
	var vpcConfigs []map[string]interface{}
	if vpcConfig := object.VPCConfig; vpcConfig != nil && *vpcConfig.VPCID != "" {
		vpcConfigs = append(vpcConfigs, map[string]interface{}{
			"vswitch_ids":       schema.NewSet(schema.HashString, convert.ConvertListStringToListInterface(vpcConfig.VSwitchIDs)),
			"security_group_id": *vpcConfig.SecurityGroupID,
			"vpc_id":            *vpcConfig.VPCID,
		})
	} else if isEmptyVpcConfigList(d.Get("vpc_config")) {
		// The service has no VPC binding while the configuration keeps the
		// explicit double-empty vpc_config block (vswitch_ids = [] and
		// security_group_id = ""). Keep that empty block in the state instead
		// of clearing it, so re-applying the same configuration converges
		// instead of re-proposing the block on every plan. A real block in the
		// state or an actual remote binding still takes precedence, keeping
		// normal VPC drift detection intact.
		vpcConfigs = append(vpcConfigs, map[string]interface{}{
			"vswitch_ids":       schema.NewSet(schema.HashString, []interface{}{}),
			"security_group_id": "",
			"vpc_id":            "",
		})
	}
	if err := d.Set("vpc_config", vpcConfigs); err != nil {
		return errs.WrapError(err)
	}
	var nasConfigs []map[string]interface{}
	if cfg := object.NASConfig; cfg != nil && len(cfg.MountPoints) != 0 {
		dstCfg := make(map[string]interface{})
		dstCfg["user_id"] = cfg.UserID
		dstCfg["group_id"] = cfg.GroupID
		var mps []map[string]interface{}
		for _, v := range cfg.MountPoints {
			mps = append(mps, map[string]interface{}{
				"server_addr": v.ServerAddr,
				"mount_dir":   v.MountDir,
			})
		}
		dstCfg["mount_points"] = mps

		nasConfigs = append(nasConfigs, dstCfg)
	}
	if err := d.Set("nas_config", nasConfigs); err != nil {
		return errs.WrapError(err)
	}

	var tracingConfigs []map[string]interface{}
	if tracingConfig := object.TracingConfig; tracingConfig != nil && tracingConfig.Type != nil {
		tracingConfigs = append(tracingConfigs, map[string]interface{}{
			"type":   tracingConfig.Type,
			"params": tracingConfig.Params,
		})
	}
	if err := d.Set("tracing_config", tracingConfigs); err != nil {
		return errs.WrapError(err)
	}

	d.Set("last_modified", object.LastModifiedTime)

	// Get the latest version of the service.
	input := &fc.ListServiceVersionsInput{
		ServiceName: object.ServiceName,
		Limit:       helper.Int32Pointer(1),
		Direction:   helper.StringPointer("BACKWARD"),
	}
	if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
		var requestInfo *fc.Client
		raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
			requestInfo = fcClient
			return fcClient.ListServiceVersions(input)
		})
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"AccessDenied", "ServiceNotFound"}) {
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		logs.AddDebug("ListServiceVersions", raw, requestInfo, input)
		output, _ := raw.(*fc.ListServiceVersionsOutput)
		if len(output.Versions) > 0 {
			d.Set("version", output.Versions[0].VersionID)
		}
		return nil
	}); err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_fc_service", "PublishServiceVersion", errs.FcGoSdk)
	}

	return nil
}

func resourceAlicloudFCServiceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	d.Partial(true)

	if d.HasChange("tags") {
		fcService := Service{client}
		resourceArn, err := parseResourceArn(d, meta)
		if err != nil {
			return errs.WrapError(err)
		}

		err = fcService.SetResourceTags(d, &resourceArn)
		if err != nil {
			return errs.WrapError(err)
		}
	}

	request := &fc.UpdateServiceInput{}

	if d.HasChange("role") {
		request.Role = helper.StringPointer(d.Get("role").(string))
	}
	if d.HasChange("internet_access") {
		request.InternetAccess = helper.BoolPointer(d.Get("internet_access").(bool))
	}
	if d.HasChange("description") {
		request.Description = helper.StringPointer(d.Get("description").(string))
	}
	if d.HasChange("log_config") {
		project, logstore, enable_request_metrics, enable_instance_metrics, err := parseLogConfig(d, meta)
		if err != nil {
			return errs.WrapError(err)
		}
		request.LogConfig = &fc.LogConfig{
			Project:               helper.StringPointer(project),
			Logstore:              helper.StringPointer(logstore),
			EnableRequestMetrics:  helper.BoolPointer(enable_request_metrics),
			EnableInstanceMetrics: helper.BoolPointer(enable_instance_metrics),
		}
	}

	if d.HasChange("vpc_config") {
		vpcConfig, err := parseVpcConfig(d, meta)
		if err != nil {
			return errs.WrapError(err)
		}
		if vpcConfig == nil {
			// A service bound to a real VPC switching to the explicit
			// double-empty vpc_config must actually unbind on the remote. The
			// FC API applies vpcConfig as a partial patch: a null vpcConfig
			// silently keeps the whole binding, and the all-null object
			// (&fc.VPCConfig{}) only clears the vSwitch list while keeping
			// vpcId and securityGroupId. Explicit empty values are the
			// verified form that clears the full binding; the service then
			// reports an empty vpcConfig, which Read normalizes back to the
			// double-empty block.
			oldVpcConfig, newVpcConfig := d.GetChange("vpc_config")
			if isRealVpcConfigList(oldVpcConfig) && isEmptyVpcConfigList(newVpcConfig) {
				vpcConfig = &fc.VPCConfig{
					VPCID:           helper.StringPointer(""),
					VSwitchIDs:      []string{},
					SecurityGroupID: helper.StringPointer(""),
				}
			}
		}
		request.VPCConfig = vpcConfig
	}

	if d.HasChange("nas_config") {
		nasConfig, err := parseNasConfig(d)
		if err != nil {
			return errs.WrapError(err)
		}
		request.NASConfig = nasConfig
	}

	if d.HasChange("tracing_config") {
		tracingConfig, err := parseTracingConfig(d)
		if err != nil {
			return errs.WrapError(err)
		}
		request.TracingConfig = tracingConfig
	}

	if request != nil {
		request.ServiceName = helper.StringPointer(d.Id())
		var requestInfo *fc.Client
		var response *fc.UpdateServiceOutput
		if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
			raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
				requestInfo = fcClient
				return fcClient.UpdateService(request)
			})
			if err != nil {
				// Work around the "log project doest not exist" error since SLS log project CRUD is not strong consistency.
				if e, ok := err.(*fc.ServiceError); ok {
					if r := regexp.MustCompile("project.*does not exist"); e.ErrorCode == "InvalidArgument" && r.MatchString(e.ErrorMessage) {
						return retry.RetryableError(err)
					}
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug("UpdateService", raw, requestInfo, request)
			response, _ = raw.(*fc.UpdateServiceOutput)
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_fc_service", "UpdateService", errs.FcGoSdk)
		}

		etag := response.Header.Get("ETag")
		if d.Get("publish").(bool) {
			input := &fc.PublishServiceVersionInput{
				ServiceName: response.ServiceName,
				IfMatch:     &etag,
			}
			input.Description = response.Description
			if err := retry.Retry(2*time.Minute, func() *retry.RetryError {
				raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
					requestInfo = fcClient
					return fcClient.PublishServiceVersion(input)
				})
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"AccessDenied", "ServiceNotFound"}) {
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				logs.AddDebug("PublishServiceVersion", raw, requestInfo, request)
				return nil

			}); err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_fc_service", "PublishServiceVersion", errs.FcGoSdk)
			}
		}
	}

	d.Partial(false)
	return resourceAlicloudFCServiceRead(d, meta)
}

func resourceAlicloudFCServiceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	fcService := Service{client}

	// Delete the service versions.
	var nextToken *string
	for {
		input := &fc.ListServiceVersionsInput{
			ServiceName: helper.StringPointer(d.Id()),
			Limit:       helper.Int32Pointer(100),
			NextToken:   nextToken,
		}
		raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
			return fcClient.ListServiceVersions(input)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "ListServiceVersions", errs.FcGoSdk)
		}

		output := raw.(*fc.ListServiceVersionsOutput)
		nextToken = output.NextToken
		for _, v := range output.Versions {
			// Delete the service version.
			input := &fc.DeleteServiceVersionInput{
				ServiceName: helper.StringPointer(d.Id()),
				VersionID:   v.VersionID,
			}
			_, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
				return fcClient.DeleteServiceVersion(input)
			})
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), v.VersionID, "DeleteServiceVersion", errs.FcGoSdk)
			}
		}

		if nextToken == nil || *nextToken == "" {
			break
		}
	}

	// Delete the service.
	request := &fc.DeleteServiceInput{
		ServiceName: helper.StringPointer(d.Id()),
	}
	var requestInfo *fc.Client
	raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
		requestInfo = fcClient
		return fcClient.DeleteService(request)
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"ServiceNotFound"}) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "DeleteService", errs.FcGoSdk)
	}
	logs.AddDebug("DeleteService", raw, requestInfo, request)
	return errs.WrapError(fcService.WaitForFcService(d.Id(), Deleted, DefaultTimeout))
}

func parseVpcConfig(d *schema.ResourceData, meta interface{}) (config *fc.VPCConfig, err error) {
	client := meta.(*connectivity.AliyunClient)
	if v, ok := d.GetOk("vpc_config"); ok {

		confs := v.([]interface{})
		conf, ok := confs[0].(map[string]interface{})

		if !ok {
			return
		}
		if conf == nil {
			return
		}
		vswitchIds := conf["vswitch_ids"].(*schema.Set).List()
		securityGroupId := conf["security_group_id"].(string)
		// If both vswitch_ids and security_group_id are empty, vpc_config is
		// considered to be empty or unset, so no role or vswitch lookup is needed.
		if len(vswitchIds) == 0 && securityGroupId == "" {
			return
		}
		if role, ok := d.GetOk("role"); !ok || role.(string) == "" {
			err = errs.WrapError(errs.Error("'role' is required when 'vpc_config' is set."))
			return
		}
		if len(vswitchIds) == 0 {
			err = errs.WrapError(errs.Error("'vswitch_ids' is required when 'vpc_config' is set."))
			return
		}
		if securityGroupId == "" {
			err = errs.WrapError(errs.Error("'security_group_id' is required when 'vpc_config' is set."))
			return
		}
		vsw, e := describeVSwitch(client, vswitchIds[0].(string))
		if e != nil {
			err = errs.WrapError(e)
			return
		}
		config = &fc.VPCConfig{
			VSwitchIDs:      convert.ExpandStringList(vswitchIds),
			SecurityGroupID: helper.StringPointer(securityGroupId),
			VPCID:           helper.StringPointer(vsw.VpcId),
		}
	}
	return
}

// isEmptyVpcConfigList reports whether a raw vpc_config value holds exactly
// one explicit double-empty block (vswitch_ids = [] and security_group_id =
// ""), which is the configured form of "no VPC access" for this service.
func isEmptyVpcConfigList(vpcConfig interface{}) bool {
	conf := firstVpcConfigBlock(vpcConfig)
	if conf == nil {
		return false
	}
	vswitchIds, ok := conf["vswitch_ids"].(*schema.Set)
	if !ok || len(vswitchIds.List()) != 0 {
		return false
	}
	securityGroupId, ok := conf["security_group_id"].(string)
	return ok && securityGroupId == ""
}

// isRealVpcConfigList reports whether a raw vpc_config value carries a real
// VPC binding, i.e. any vswitch or security group is set.
func isRealVpcConfigList(vpcConfig interface{}) bool {
	conf := firstVpcConfigBlock(vpcConfig)
	if conf == nil {
		return false
	}
	if vswitchIds, ok := conf["vswitch_ids"].(*schema.Set); ok && len(vswitchIds.List()) != 0 {
		return true
	}
	if securityGroupId, ok := conf["security_group_id"].(string); ok && securityGroupId != "" {
		return true
	}
	return false
}

func firstVpcConfigBlock(vpcConfig interface{}) map[string]interface{} {
	confs, ok := vpcConfig.([]interface{})
	if !ok || len(confs) != 1 {
		return nil
	}
	conf, ok := confs[0].(map[string]interface{})
	if !ok {
		return nil
	}
	return conf
}

func parseLogConfig(d *schema.ResourceData, meta interface{}) (project, logstore string, enable_request_metrics, enable_instance_metrics bool, err error) {
	client := meta.(*connectivity.AliyunClient)
	if v, ok := d.GetOk("log_config"); ok {

		configs := v.([]interface{})
		config, ok := configs[0].(map[string]interface{})

		if !ok {
			return
		}

		if config != nil {
			project = config["project"].(string)
			logstore = config["logstore"].(string)
			enable_request_metrics = config["enable_request_metrics"].(bool)
			enable_instance_metrics = config["enable_instance_metrics"].(bool)
		}
	}
	if project != "" {
		var requestInfo *sls.Client
		err = retry.Retry(2*time.Minute, func() *retry.RetryError {
			raw, e := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				requestInfo = slsClient
				return slsClient.CheckProjectExist(project)
			})
			if e != nil {
				if errs.NotFoundError(e) {
					return retry.RetryableError(e)
				}
				return retry.NonRetryableError(e)
			}
			logs.AddDebug("CheckProjectExist", raw, requestInfo, project)
			return nil
		})
	}

	if err != nil {
		err = errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), "CheckProjectExist", errs.FcGoSdk)
		return
	}

	if logstore != "" {
		err = retry.Retry(2*time.Minute, func() *retry.RetryError {
			raw, e := client.WithLogClient(func(slsClient *sls.Client) (interface{}, error) {
				return slsClient.CheckLogstoreExist(project, logstore)
			})
			if e != nil {
				if errs.NotFoundError(e) {
					return retry.RetryableError(e)
				}
				return retry.NonRetryableError(e)
			}
			logs.AddDebug("CheckLogstoreExist", raw)
			return nil
		})
	}
	return
}

func parseNasConfig(d *schema.ResourceData) (config *fc.NASConfig, err error) {
	if v, ok := d.GetOk("nas_config"); ok {
		config = fc.NewNASConfig()
		c, ok := v.([]interface{})[0].(map[string]interface{})
		if !ok {
			return nil, errs.Error("Failed to parse nas config.")
		}
		config.UserID = helper.Int32Pointer(int32(c["user_id"].(int)))
		config.GroupID = helper.Int32Pointer(int32(c["group_id"].(int)))
		if mps, ok := c["mount_points"].([]interface{}); ok {
			for _, mp := range mps {
				m := mp.(map[string]interface{})
				config.MountPoints = append(config.MountPoints, fc.NASMountConfig{
					ServerAddr: m["server_addr"].(string),
					MountDir:   m["mount_dir"].(string),
				})
			}
		} else {
			return nil, errs.Error("Failed to parse mount points.")
		}
	}
	return
}

func parseTracingConfig(d *schema.ResourceData) (tracingConfig *fc.TracingConfig, err error) {
	tracingConfig = fc.NewTracingConfig()
	if v, ok := d.GetOk("tracing_config"); ok {
		c, ok := v.([]interface{})[0].(map[string]interface{})
		if !ok {
			return nil, errs.Error("Failed to parse tracing config.")
		}
		tracingConfig.Type = helper.StringPointer(c["type"].(string))
		if params := c["params"].(map[string]interface{}); len(params) > 0 {
			byteVar, err := json.Marshal(params)
			if err != nil {
				return nil, errs.WrapError(err)
			}
			err = json.Unmarshal(byteVar, &tracingConfig.Params)
			if err != nil {
				return nil, errs.WrapError(err)
			}
		} else {
			return nil, errs.Error("Failed to parse tracing config, params must be set.")
		}
	}
	return tracingConfig, nil
}

func parseResourceArn(d *schema.ResourceData, meta interface{}) (string, error) {
	client := meta.(*connectivity.AliyunClient)

	serviceName := d.Id()
	region := client.RegionId
	accountId, err := client.AccountId()
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("acs:fc:%s:%s:services/%s", region, accountId, serviceName), nil
}
