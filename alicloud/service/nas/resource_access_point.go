// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package nas

import (
	"fmt"
	"log"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudNasAccessPoint() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudNasAccessPointCreate,
		Read:   resourceAliCloudNasAccessPointRead,
		Update: resourceAliCloudNasAccessPointUpdate,
		Delete: resourceAliCloudNasAccessPointDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"access_group": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"access_point_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"access_point_name": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"agentic_space_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"arn": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"domain_name": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enabled_ram": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"file_system_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"modify_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"posix_user": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"posix_group_id": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"posix_user_id": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"posix_secondary_group_ids": {
							Type:             schema.TypeList,
							Optional:         true,
							Computed:         true,
							ForceNew:         true,
							Elem:             &schema.Schema{Type: schema.TypeInt},
							DiffSuppressFunc: nasAccessPointPosixSecondaryGroupIdsOrderSuppress,
						},
					},
				},
			},
			"region_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"root_path": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"root_path_status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"root_path_permission": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"owner_user_id": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"permission": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"owner_group_id": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
		},
	}
}

func resourceAliCloudNasAccessPointCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := "CreateAccessPoint"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["FileSystemId"] = d.Get("file_system_id")

	if v, ok := d.GetOk("access_group"); ok {
		request["AccessGroup"] = v
	}
	if v, ok := d.GetOk("agentic_space_id"); ok {
		request["AgenticSpaceId"] = v
	}
	request["VpcId"] = d.Get("vpc_id")
	if v, ok := d.GetOk("access_point_name"); ok {
		request["AccessPointName"] = v
	}
	if v, ok := d.GetOkExists("enabled_ram"); ok {
		request["EnabledRam"] = v
	}
	if v, ok := d.GetOk("root_path_permission"); ok {
		jsonPathResult4, err := jsonpath.Get("$[0].owner_user_id", v)
		if err == nil && jsonPathResult4 != "" {
			request["OwnerUserId"] = jsonPathResult4
		}
	}
	if v, ok := d.GetOk("root_path_permission"); ok {
		jsonPathResult5, err := jsonpath.Get("$[0].owner_group_id", v)
		if err == nil && jsonPathResult5 != "" {
			request["OwnerGroupId"] = jsonPathResult5
		}
	}
	if v, ok := d.GetOk("root_path_permission"); ok {
		jsonPathResult6, err := jsonpath.Get("$[0].permission", v)
		if err == nil && jsonPathResult6 != "" {
			request["Permission"] = jsonPathResult6
		}
	}
	if v, ok := d.GetOk("posix_user"); ok {
		jsonPathResult7, err := jsonpath.Get("$[0].posix_user_id", v)
		if err == nil && jsonPathResult7 != "" {
			request["PosixUserId"] = jsonPathResult7
		}
	}
	if v, ok := d.GetOk("posix_user"); ok {
		jsonPathResult8, err := jsonpath.Get("$[0].posix_group_id", v)
		if err == nil && jsonPathResult8 != "" {
			request["PosixGroupId"] = jsonPathResult8
		}
	}
	if v, ok := d.GetOk("posix_user"); ok {
		jsonPathResult9, err := jsonpath.Get("$[0].posix_secondary_group_ids", v)
		if err == nil {
			if posixSecondaryGroupIds := convert.ConvertListToCommaSeparate(convert.ConvertToInterfaceArray(jsonPathResult9)); posixSecondaryGroupIds != "" {
				request["PosixSecondaryGroupIds"] = posixSecondaryGroupIds
			}
		}
	}
	request["VswId"] = d.Get("vswitch_id")
	if v, ok := d.GetOk("root_path"); ok {
		request["RootDirectory"] = v
	}
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("NAS", "2017-06-26", action, query, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_nas_access_point", action, errs.AlibabaCloudSdkGoERROR)
	}

	AccessPointAccessPointIdVar, _ := jsonpath.Get("$.AccessPoint.AccessPointId", response)
	d.SetId(fmt.Sprintf("%v:%v", request["FileSystemId"], AccessPointAccessPointIdVar))

	nasServiceV2 := NasServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, nasServiceV2.NasAccessPointStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudNasAccessPointRead(d, meta)
}

func resourceAliCloudNasAccessPointRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	nasServiceV2 := NasServiceV2{client}

	objectRaw, err := nasServiceV2.DescribeNasAccessPoint(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_nas_access_point DescribeNasAccessPoint Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("access_group", objectRaw["AccessGroup"])
	d.Set("access_point_name", objectRaw["AccessPointName"])
	d.Set("agentic_space_id", objectRaw["AgenticSpaceId"])
	d.Set("arn", objectRaw["ARN"])
	d.Set("create_time", objectRaw["CreateTime"])
	d.Set("domain_name", objectRaw["DomainName"])
	d.Set("enabled_ram", objectRaw["EnabledRam"])
	d.Set("modify_time", objectRaw["ModifyTime"])
	regionId := objectRaw["RegionId"]
	if regionId == nil || fmt.Sprint(regionId) == "" {
		regionId = client.Region
	}
	d.Set("region_id", regionId)
	d.Set("root_path", objectRaw["RootPath"])
	d.Set("root_path_status", objectRaw["RootPathStatus"])
	d.Set("status", objectRaw["Status"])
	d.Set("vswitch_id", objectRaw["VSwitchId"])
	d.Set("vpc_id", objectRaw["VpcId"])
	d.Set("access_point_id", objectRaw["AccessPointId"])
	d.Set("file_system_id", objectRaw["FileSystemId"])

	posixUserMaps := make([]map[string]interface{}, 0)
	posixUserMap := make(map[string]interface{})
	posixUserRaw := make(map[string]interface{})
	if objectRaw["PosixUser"] != nil {
		posixUserRaw = objectRaw["PosixUser"].(map[string]interface{})
	}
	if len(posixUserRaw) > 0 {
		posixUserMap["posix_group_id"] = posixUserRaw["PosixGroupId"]
		posixUserMap["posix_user_id"] = posixUserRaw["PosixUserId"]

		posixSecondaryGroupIdsRaw := make([]interface{}, 0)
		if posixUserRaw["PosixSecondaryGroupIds"] != nil {
			posixSecondaryGroupIdsRaw = posixUserRaw["PosixSecondaryGroupIds"].([]interface{})
		}

		posixUserMap["posix_secondary_group_ids"] = posixSecondaryGroupIdsRaw
		posixUserMaps = append(posixUserMaps, posixUserMap)
	}
	if err := d.Set("posix_user", posixUserMaps); err != nil {
		return err
	}
	rootPathPermissionMaps := make([]map[string]interface{}, 0)
	rootPathPermissionMap := make(map[string]interface{})
	rootPathPermissionRaw := make(map[string]interface{})
	if objectRaw["RootPathPermission"] != nil {
		rootPathPermissionRaw = objectRaw["RootPathPermission"].(map[string]interface{})
	}
	if len(rootPathPermissionRaw) > 0 {
		rootPathPermissionMap["owner_group_id"] = rootPathPermissionRaw["OwnerGroupId"]
		rootPathPermissionMap["owner_user_id"] = rootPathPermissionRaw["OwnerUserId"]
		rootPathPermissionMap["permission"] = rootPathPermissionRaw["Permission"]

		rootPathPermissionMaps = append(rootPathPermissionMaps, rootPathPermissionMap)
	}
	if err := d.Set("root_path_permission", rootPathPermissionMaps); err != nil {
		return err
	}

	return nil
}

func resourceAliCloudNasAccessPointUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var query map[string]interface{}
	update := false

	var err error
	parts := strings.Split(d.Id(), ":")
	action := "ModifyAccessPoint"
	request = make(map[string]interface{})
	query = make(map[string]interface{})
	request["FileSystemId"] = parts[0]
	request["AccessPointId"] = parts[1]

	if d.HasChange("access_point_name") {
		update = true
		request["AccessPointName"] = d.Get("access_point_name")
	}

	if d.HasChange("access_group") {
		update = true
	}
	if v, ok := d.GetOk("access_group"); ok {
		request["AccessGroup"] = v
	}
	if d.HasChange("enabled_ram") {
		update = true

		if v, ok := d.GetOkExists("enabled_ram"); ok {
			request["EnabledRam"] = v
		}
	}

	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPost("NAS", "2017-06-26", action, query, request, true)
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
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
	}

	return resourceAliCloudNasAccessPointRead(d, meta)
}

func resourceAliCloudNasAccessPointDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	parts := strings.Split(d.Id(), ":")
	action := "DeleteAccessPoint"
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})
	request["FileSystemId"] = parts[0]
	request["AccessPointId"] = parts[1]

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("NAS", "2017-06-26", action, query, request, true)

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

	nasServiceV2 := NasServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{}, d.Timeout(schema.TimeoutDelete), 5*time.Second, nasServiceV2.NasAccessPointStateRefreshFunc(d.Id(), "Status", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return nil
}

func nasAccessPointPosixSecondaryGroupIdsOrderSuppress(k, old, new string, d *schema.ResourceData) bool {
	var oldGroups, newGroups []interface{}
	if d != nil {
		oldPosixUser, newPosixUser := d.GetChange("posix_user")
		oldGroups = nasAccessPointPosixSecondaryGroupIdsFromPosixUser(oldPosixUser)
		newGroups = nasAccessPointPosixSecondaryGroupIdsFromPosixUser(newPosixUser)
	} else {
		oldGroups = nasAccessPointPosixSecondaryGroupIdMembers(old)
		newGroups = nasAccessPointPosixSecondaryGroupIdMembers(new)
	}
	if len(oldGroups) == 0 || len(newGroups) == 0 || len(oldGroups) != len(newGroups) {
		return false
	}
	oldMembers := nasAccessPointPosixSecondaryGroupIdStrings(oldGroups)
	newMembers := nasAccessPointPosixSecondaryGroupIdStrings(newGroups)
	sort.Strings(oldMembers)
	sort.Strings(newMembers)
	return reflect.DeepEqual(oldMembers, newMembers)
}

func nasAccessPointPosixSecondaryGroupIdsFromPosixUser(raw interface{}) []interface{} {
	list, ok := raw.([]interface{})
	if !ok || len(list) == 0 {
		return nil
	}
	item, ok := list[0].(map[string]interface{})
	if !ok {
		return nil
	}
	return convert.ConvertToInterfaceArray(item["posix_secondary_group_ids"])
}

func nasAccessPointPosixSecondaryGroupIdMembers(raw string) []interface{} {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	members := make([]interface{}, 0, len(parts))
	for _, part := range parts {
		members = append(members, strings.TrimSpace(part))
	}
	return members
}

func nasAccessPointPosixSecondaryGroupIdStrings(raw []interface{}) []string {
	members := make([]string, len(raw))
	for i, value := range raw {
		members[i] = fmt.Sprint(value)
	}
	return members
}
