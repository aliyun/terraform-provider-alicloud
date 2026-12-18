package bastionhost

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	log "github.com/sirupsen/logrus"
)

func ResourceInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceInstanceCreate,
		Read:   resourceInstanceRead,
		Update: resourceInstanceUpdate,
		Delete: resourceInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(40 * time.Minute),
			Update: schema.DefaultTimeout(20 * time.Minute),
			Delete: schema.DefaultTimeout(1 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"description": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validators.StringLenBetween(1, 64),
			},
			"license_code": {
				Type:     schema.TypeString,
				Required: true,
			},
			"plan_code": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"cloudbastion", "cloudbastion_ha"}, false),
			},
			"storage": {
				Type:     schema.TypeString,
				Required: true,
			},
			"bandwidth": {
				Type:     schema.TypeString,
				Required: true,
				ValidateFunc: func(v interface{}, k string) (ws []string, errors []error) {
					value, err := strconv.Atoi(v.(string))
					if err != nil {
						errors = append(errors, fmt.Errorf("%q must be a numeric string, got: %s", k, v.(string)))
						return
					}
					if value < 0 || value%5 != 0 {
						errors = append(errors, fmt.Errorf("%q must be a non-negative multiple of 5, got: %d", k, value))
					}
					return
				},
			},
			"public_white_list": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validators.IntInSlice([]int{1, 3, 6, 12, 24, 36}),
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"security_group_ids": {
				Type:     schema.TypeSet,
				Required: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"slave_vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"tags": tags.TagsSchema(),
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"enable_public_access": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"ad_auth_server": {
				Type:     schema.TypeSet,
				Optional: true,
				MinItems: 1,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					d1, d2 := d.GetChange("ad_auth_server")
					if len(d1.(*schema.Set).List()) == 0 || len(d2.(*schema.Set).List()) == 0 {
						return false
					}
					return helper.CompareMapWithIgnoreEquivalent(d1.(*schema.Set).List()[0].(map[string]interface{}), d2.(*schema.Set).List()[0].(map[string]interface{}), []string{"password"})
				},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"account": {
							Type:     schema.TypeString,
							Required: true,
						},
						"base_dn": {
							Type:     schema.TypeString,
							Required: true,
						},
						"domain": {
							Type:     schema.TypeString,
							Required: true,
						},
						"email_mapping": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"filter": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"is_ssl": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"mobile_mapping": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"name_mapping": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"password": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
						"port": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"server": {
							Type:     schema.TypeString,
							Required: true,
						},
						"standby_server": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"ldap_auth_server": {
				Type:     schema.TypeSet,
				Optional: true,
				MinItems: 1,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					d1, d2 := d.GetChange("ldap_auth_server")
					if len(d1.(*schema.Set).List()) == 0 || len(d2.(*schema.Set).List()) == 0 {
						return false
					}
					return helper.CompareMapWithIgnoreEquivalent(d1.(*schema.Set).List()[0].(map[string]interface{}), d2.(*schema.Set).List()[0].(map[string]interface{}), []string{"password"})
				},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"account": {
							Type:     schema.TypeString,
							Required: true,
						},
						"base_dn": {
							Type:     schema.TypeString,
							Required: true,
						},
						"email_mapping": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"filter": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"is_ssl": {
							Type:     schema.TypeBool,
							Optional: true,
						},
						"login_name_mapping": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"mobile_mapping": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"name_mapping": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"password": {
							Type:      schema.TypeString,
							Optional:  true,
							Sensitive: true,
						},
						"port": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"server": {
							Type:     schema.TypeString,
							Required: true,
						},
						"standby_server": {
							Type:     schema.TypeString,
							Optional: true,
						},
					},
				},
			},
			"renew_period": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.Any(validation.IntBetween(1, 9), validation.IntInSlice([]int{12, 24, 36})),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
						return false
					}
					return true
				},
			},
			"renewal_period_unit": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"M", "Y"}, false),
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
						return false
					}
					return true
				},
			},
			"renewal_status": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"AutoRenewal", "ManualRenewal", "NotRenewal"}, false),
			},
		},
	}
}

func resourceInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	var response map[string]interface{}
	var err error
	var endpoint string
	action := "CreateInstance"
	request := make(map[string]interface{})
	parameterMapList := make([]map[string]interface{}, 0)
	parameterMapList = append(parameterMapList, map[string]interface{}{
		"Code":  "NetworkType",
		"Value": "vpc",
	})
	parameterMapList = append(parameterMapList, map[string]interface{}{
		"Code":  "LicenseCode",
		"Value": d.Get("license_code").(string),
	})
	parameterMapList = append(parameterMapList, map[string]interface{}{
		"Code":  "PlanCode",
		"Value": d.Get("plan_code").(string),
	})
	parameterMapList = append(parameterMapList, map[string]interface{}{
		"Code":  "Storage",
		"Value": d.Get("storage").(string),
	})
	parameterMapList = append(parameterMapList, map[string]interface{}{
		"Code":  "Bandwidth",
		"Value": d.Get("bandwidth").(string),
	})
	request["SubscriptionType"] = "Subscription"
	if v, ok := d.GetOk("period"); ok {
		request["Period"] = v
	}
	if v, ok := d.GetOk("renewal_status"); ok {
		request["RenewalStatus"] = v
	}

	if v, ok := d.GetOk("renew_period"); ok {
		request["RenewPeriod"] = v
	} else if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
		return errs.WrapError(fmt.Errorf("attribute '%s' is required when '%s' is %v ", "renew_period", "renewal_status", d.Get("renewal_status")))
	}
	request["ProductCode"] = "bastionhost"
	request["ProductType"] = "bastionhost"
	if client.IsInternationalAccount() {
		request["ProductType"] = "bastionhost_std_public_intl"
	}
	parameterMapList = append(parameterMapList, map[string]interface{}{
		"Code":  "RegionId",
		"Value": client.RegionId,
	})
	request["Parameter"] = parameterMapList
	request["ClientToken"] = helper.BuildClientToken("CreateInstance")
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				request["ProductType"] = "bastionhost_std_public_intl"
				endpoint = config.BssOpenAPIEndpointInternational
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_bastionhost_instance", action, errs.AlibabaCloudSdkGoERROR)
	}
	responseData := response["Data"].(map[string]interface{})
	d.SetId(fmt.Sprint(responseData["InstanceId"]))

	bastionhostService := NewService(client)

	// check RAM policy
	if err := bastionhostService.ProcessRolePolicy(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	// wait for order complete
	stateConf := helper.BuildStateConf([]string{}, []string{"PENDING"}, d.Timeout(schema.TimeoutCreate), 20*time.Second, bastionhostService.BastionhostInstanceRefreshFunc(d.Id(), []string{"UPGRADING", "UPGRADE_FAILED", "CREATE_FAILED"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	// start instance
	startInstanceAction := "StartInstance"
	startInstanceResponse := make(map[string]interface{})
	startInstanceReq := make(map[string]interface{})
	startInstanceReq["InstanceId"] = d.Id()
	startInstanceReq["VswitchId"] = d.Get("vswitch_id")

	rawSecurityGroupIds := d.Get("security_group_ids").(*schema.Set).List()
	securityGroupIds := make([]string, len(rawSecurityGroupIds))
	for index, rawSecurityGroupId := range rawSecurityGroupIds {
		securityGroupIds[index] = rawSecurityGroupId.(string)
	}

	startInstanceReq["SecurityGroupIds"] = securityGroupIds

	if v, ok := d.GetOk("slave_vswitch_id"); ok {
		startInstanceReq["SlaveVswitchId"] = v
	}

	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		response, err = client.RpcPost("Yundun-bastionhost", "2019-12-09", startInstanceAction, nil, startInstanceReq, true)
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(startInstanceAction, startInstanceResponse, startInstanceReq)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_bastionhost_instance", startInstanceAction, errs.AlibabaCloudSdkGoERROR)
	}

	// wait for pending
	stateConf = helper.BuildStateConf([]string{"PENDING", "CREATING"}, []string{"RUNNING"}, d.Timeout(schema.TimeoutCreate), 600*time.Second, bastionhostService.BastionhostInstanceRefreshFunc(d.Id(), []string{"UPGRADING", "UPGRADE_FAILED", "CREATE_FAILED"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return resourceInstanceUpdate(d, meta)
}

func resourceInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	BastionhostService := NewService(client)
	instance, err := BastionhostService.DescribeBastionhostInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("description", instance["Description"])
	d.Set("license_code", instance["LicenseCode"])
	d.Set("vswitch_id", instance["VswitchId"])
	d.Set("security_group_ids", instance["AuthorizedSecurityGroups"])
	d.Set("slave_vswitch_id", instance["SlaveVswitchId"])
	d.Set("enable_public_access", instance["PublicNetworkAccess"])
	d.Set("resource_group_id", instance["ResourceGroupId"])

	planCodeDetail, err := BastionhostService.DescribeBastionhostInstances(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("plan_code", planCodeDetail["PlanCode"])

	// instance["Storage"] is in byte, and it is larger than request param
	if v, err := strconv.ParseInt(instance["Storage"].(json.Number).String(), 10, 64); err != nil {
		return errs.WrapError(err)
	} else {
		d.Set("storage", convertBastionhostInstanceStorageResponse(helper.BytesToTB(v), planCodeDetail["PlanCode"], instance["LicenseCode"]))
	}

	d.Set("bandwidth", instance["BandwidthPackage"])

	if fmt.Sprint(instance["PublicNetworkAccess"]) == "true" {
		d.Set("public_white_list", instance["PublicWhiteList"])
	}

	tagsMaps, err := BastionhostService.ListTagResources(d.Id(), "INSTANCE")
	if err != nil {
		return errs.WrapError(err)
	}
	d.Set("tags", tags.TagsToMap(tagsMaps))

	adAuthServer, err := BastionhostService.DescribeBastionhostAdAuthServer(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	portVal, err := convert.FormatInt(adAuthServer["Port"])
	if err != nil {
		return err
	}
	adAuthServerMap := map[string]interface{}{
		"account":        adAuthServer["Account"],
		"base_dn":        adAuthServer["BaseDN"],
		"domain":         adAuthServer["Domain"],
		"email_mapping":  adAuthServer["EmailMapping"],
		"filter":         adAuthServer["Filter"],
		"is_ssl":         adAuthServer["IsSSL"],
		"mobile_mapping": adAuthServer["MobileMapping"],
		"name_mapping":   adAuthServer["NameMapping"],
		"port":           portVal,
		"server":         adAuthServer["Server"],
		"standby_server": adAuthServer["StandbyServer"],
	}
	d.Set("ad_auth_server", []map[string]interface{}{adAuthServerMap})

	ldapAuthServer, err := BastionhostService.DescribeBastionhostLdapAuthServer(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}
	ldapAuthServerMap := map[string]interface{}{
		"account":            ldapAuthServer["Account"],
		"base_dn":            ldapAuthServer["BaseDN"],
		"email_mapping":      ldapAuthServer["EmailMapping"],
		"filter":             ldapAuthServer["Filter"],
		"is_ssl":             ldapAuthServer["IsSSL"],
		"login_name_mapping": ldapAuthServer["LoginNameMapping"],
		"mobile_mapping":     ldapAuthServer["MobileMapping"],
		"name_mapping":       ldapAuthServer["NameMapping"],
		"port":               ldapAuthServer["Port"],
		"server":             ldapAuthServer["Server"],
		"standby_server":     ldapAuthServer["StandbyServer"],
	}
	d.Set("ldap_auth_server", []map[string]interface{}{ldapAuthServerMap})

	bssOpenApiService := NewService(client)
	// can not set region when invoking QueryAvailableInstances for bastionhost instance
	getQueryInstanceObject, err := bssOpenApiService.QueryAvailableInstances(d.Id(), "", "bastionhost", "bastionhost", "bastionhost", "bastionhost_std_public_intl")
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("renewal_status", getQueryInstanceObject["RenewStatus"])
	if v, ok := getQueryInstanceObject["RenewalDuration"]; ok && v != nil {
		d.Set("renew_period", getQueryInstanceObject["RenewalDuration"])
	}
	d.Set("renewal_period_unit", getQueryInstanceObject["RenewalDurationUnit"])

	return nil
}

func resourceInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*tfclient.AliyunClient)
	bastionhostService := NewService(client)
	var err error

	d.Partial(true)

	if d.HasChange("tags") {
		if err := bastionhostService.setInstanceTags(d, "INSTANCE"); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("description") {
		if err := bastionhostService.UpdateBastionhostInstanceDescription(d.Id(), d.Get("description").(string)); err != nil {
			return errs.WrapError(err)
		}
	}

	if d.HasChange("resource_group_id") {
		if err := bastionhostService.UpdateResourceGroup(d.Id(), "INSTANCE", d.Get("resource_group_id").(string)); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("license_code") {
		params := map[string]string{
			"LicenseCode": "license_code",
		}
		if err := bastionhostService.UpdateInstanceSpec(params, d, meta); err != nil {
			return errs.WrapError(err)
		}
		stateConf := helper.BuildStateConf([]string{"UPGRADING"}, []string{"PENDING", "RUNNING"}, d.Timeout(schema.TimeoutUpdate), 20*time.Second, bastionhostService.BastionhostInstanceRefreshFunc(d.Id(), []string{"CREATING", "UPGRADE_FAILED", "CREATE_FAILED"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && d.HasChange("storage") {
		params := map[string]string{
			"Storage": "storage",
		}
		if err := bastionhostService.UpdateInstanceSpec(params, d, meta); err != nil {
			return errs.WrapError(err)
		}
		stateConf := helper.BuildStateConf([]string{"UPGRADING"}, []string{"RUNNING"}, d.Timeout(schema.TimeoutUpdate), 20*time.Second, bastionhostService.BastionhostInstanceRefreshFunc(d.Id(), []string{"CREATING", "UPGRADE_FAILED", "CREATE_FAILED"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && d.HasChange("bandwidth") {
		params := map[string]string{
			"Bandwidth": "bandwidth",
		}
		if err := bastionhostService.UpdateInstanceSpec(params, d, meta); err != nil {
			return errs.WrapError(err)
		}
		stateConf := helper.BuildStateConf([]string{"UPGRADING"}, []string{"RUNNING"}, d.Timeout(schema.TimeoutUpdate), 20*time.Second, bastionhostService.BastionhostInstanceRefreshFunc(d.Id(), []string{"CREATING", "UPGRADE_FAILED", "CREATE_FAILED"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && d.HasChange("security_group_ids") {
		securityGroupIds := d.Get("security_group_ids").(*schema.Set).List()
		sgs := make([]string, 0, len(securityGroupIds))
		for _, rawSecurityGroupId := range securityGroupIds {
			sgs = append(sgs, rawSecurityGroupId.(string))
		}
		if err := bastionhostService.UpdateBastionhostSecurityGroups(d.Id(), sgs); err != nil {
			return errs.WrapError(err)
		}
		stateConf := helper.BuildStateConf([]string{"UPGRADING"}, []string{"RUNNING"}, d.Timeout(schema.TimeoutUpdate), 20*time.Second, bastionhostService.BastionhostInstanceRefreshFunc(d.Id(), []string{"CREATING", "UPGRADE_FAILED", "CREATE_FAILED"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	_, ok := d.GetOkExists("enable_public_access")
	if d.HasChange("enable_public_access") || (d.IsNewResource() && ok) {
		client := meta.(*tfclient.AliyunClient)
		BastionhostService := NewService(client)
		instance, err := BastionhostService.DescribeBastionhostInstance(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}
		target := strconv.FormatBool(d.Get("enable_public_access").(bool))
		if strconv.FormatBool(instance["PublicNetworkAccess"].(bool)) != target {
			if target == "false" {
				err := BastionhostService.DisableInstancePublicAccess(d.Id())
				if err != nil {
					return errs.WrapError(err)
				}
			} else {
				err := BastionhostService.EnableInstancePublicAccess(d.Id())
				if err != nil {
					return errs.WrapError(err)
				}
			}
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"RUNNING"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, bastionhostService.BastionhostInstanceRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	if d.HasChange("ad_auth_server") {
		if v, ok := d.GetOk("ad_auth_server"); ok && len(v.(*schema.Set).List()) > 0 {
			var response map[string]interface{}
			modifyAdRequest := map[string]interface{}{
				"InstanceId": d.Id(),
				"RegionId":   client.RegionId,
			}
			adAuthServer := v.(*schema.Set).List()[0].(map[string]interface{})
			modifyAdRequest["Account"] = adAuthServer["account"]
			modifyAdRequest["BaseDN"] = adAuthServer["base_dn"]
			modifyAdRequest["Domain"] = adAuthServer["domain"]
			modifyAdRequest["IsSSL"] = adAuthServer["is_ssl"]
			modifyAdRequest["Port"] = adAuthServer["port"]
			modifyAdRequest["Server"] = adAuthServer["server"]
			modifyAdRequest["EmailMapping"] = adAuthServer["email_mapping"]
			modifyAdRequest["Filter"] = adAuthServer["filter"]
			modifyAdRequest["MobileMapping"] = adAuthServer["mobile_mapping"]
			modifyAdRequest["NameMapping"] = adAuthServer["name_mapping"]
			modifyAdRequest["Password"] = adAuthServer["password"]
			modifyAdRequest["StandbyServer"] = adAuthServer["standby_server"]

			action := "ModifyInstanceADAuthServer"
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err := retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("Yundun-bastionhost", "2019-12-09", action, nil, modifyAdRequest, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, modifyAdRequest)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
	}

	if d.HasChange("ldap_auth_server") {
		if v, ok := d.GetOk("ldap_auth_server"); ok && len(v.(*schema.Set).List()) > 0 {
			var response map[string]interface{}
			modifyLdapRequest := map[string]interface{}{
				"InstanceId": d.Id(),
				"RegionId":   client.RegionId,
			}

			adAuthServer := v.(*schema.Set).List()[0].(map[string]interface{})
			modifyLdapRequest["Account"] = adAuthServer["account"]
			modifyLdapRequest["BaseDN"] = adAuthServer["base_dn"]
			modifyLdapRequest["Port"] = adAuthServer["port"]
			modifyLdapRequest["Server"] = adAuthServer["server"]
			modifyLdapRequest["Password"] = adAuthServer["password"]
			modifyLdapRequest["IsSSL"] = adAuthServer["is_ssl"]
			modifyLdapRequest["LoginNameMapping"] = adAuthServer["login_name_mapping"]
			modifyLdapRequest["EmailMapping"] = adAuthServer["email_mapping"]
			modifyLdapRequest["Filter"] = adAuthServer["filter"]
			modifyLdapRequest["MobileMapping"] = adAuthServer["mobile_mapping"]
			modifyLdapRequest["NameMapping"] = adAuthServer["name_mapping"]
			modifyLdapRequest["StandbyServer"] = adAuthServer["standby_server"]

			action := "ModifyInstanceLDAPAuthServer"
			wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
			err := retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("Yundun-bastionhost", "2019-12-09", action, nil, modifyLdapRequest, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, modifyLdapRequest)
			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}
		}
	}

	var setRenewalResponse map[string]interface{}
	var endpoint string
	update := false
	setRenewalReq := map[string]interface{}{
		"InstanceIDs":      d.Id(),
		"ProductCode":      "bastionhost",
		"ProductType":      "bastionhost",
		"SubscriptionType": "Subscription",
	}
	if client.IsInternationalAccount() {
		setRenewalReq["ProductType"] = "bastionhost_std_public_intl"
	}

	if !d.IsNewResource() && d.HasChange("renewal_status") {
		update = true
	}
	if v, ok := d.GetOk("renewal_status"); ok {
		setRenewalReq["RenewalStatus"] = v
	}

	if !d.IsNewResource() && d.HasChange("renew_period") {
		update = true
	}
	if v, ok := d.GetOk("renew_period"); ok {
		setRenewalReq["RenewalPeriod"] = v
	}

	if d.HasChange("renewal_period_unit") {
		update = true
	}
	if v, ok := d.GetOk("renewal_period_unit"); ok {
		setRenewalReq["RenewalPeriodUnit"] = v
	} else if v, ok := d.GetOk("renewal_status"); ok && v.(string) == "AutoRenewal" {
		return errs.WrapError(fmt.Errorf("attribute '%s' is required when '%s' is %v ", "renewal_period_unit", "renewal_status", d.Get("renewal_status")))
	}

	if update {
		action := "SetRenewal"
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			setRenewalResponse, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, setRenewalReq, true, endpoint)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					setRenewalReq["ProductType"] = "bastionhost_std_public_intl"
					endpoint = config.BssOpenAPIEndpointInternational
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, setRenewalResponse, setRenewalReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

	}

	update = false
	configInstanceWhiteListReq := map[string]interface{}{
		"InstanceId": d.Id(),
		"RegionId":   client.RegionId,
	}

	if d.HasChange("public_white_list") {
		update = true
	}
	if v, ok := d.GetOk("public_white_list"); ok {
		configInstanceWhiteListReq["WhiteList"] = v
	}

	if update {
		action := "ConfigInstanceWhiteList"

		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			resp, err := client.RpcPost("Yundun-bastionhost", "2019-12-09", action, nil, configInstanceWhiteListReq, false)

			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			logs.AddDebug(action, resp, configInstanceWhiteListReq)
			return nil
		})

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"RUNNING"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, bastionhostService.BastionhostInstanceRefreshFunc(d.Id(), []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	d.Partial(false)
	// wait for order complete
	return resourceInstanceRead(d, meta)
}

func resourceInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	log.Printf("[WARN] Cannot destroy resourceBastionhostInstance. Terraform will remove this resource from the state file, however resources may remain.")
	return nil
}

func convertBastionhostInstanceStorageResponse(storage float64, planCode, licenseCode interface{}) string {
	if HIGH_AVAILABILITY_PLAN_CODE[fmt.Sprint(planCode)] {
		if ASSET_50_100_200[fmt.Sprint(licenseCode)] {
			storage -= 2
		} else if ASSET_500_1000_2000[fmt.Sprint(licenseCode)] {
			storage -= 3
		} else if ASSET_5000_10000_20000[fmt.Sprint(licenseCode)] {
			storage -= 4
		}
	} else {
		if ASSET_50_100_200[fmt.Sprint(licenseCode)] {
			storage -= 1
		} else if ASSET_500_1000_2000[fmt.Sprint(licenseCode)] {
			storage -= 2
		} else if ASSET_5000_10000_20000[fmt.Sprint(licenseCode)] {
			storage -= 2
		}
	}

	return fmt.Sprint(storage)
}
