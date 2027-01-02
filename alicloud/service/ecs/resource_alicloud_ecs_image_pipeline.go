package ecs

import (
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func resourceEcsImagePipeline() *schema.Resource {
	return &schema.Resource{
		Create: resourceEcsImagePipelineCreate,
		Read:   resourceEcsImagePipelineRead,
		Delete: resourceEcsImagePipelineDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: map[string]*schema.Schema{
			"add_account": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 20,
				Elem:     &schema.Schema{Type: schema.TypeString},
				ForceNew: true,
			},
			"advanced_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"image_name_suffix": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"disable"}, false),
						},
						"retain_cloud_assistant": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"base_image": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"base_image_type": {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"IMAGE", "IMAGE_FAMILY", "OSS"}, false),
			},
			"build_content": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"delete_instance_on_failure": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.All(validation.StringLenBetween(2, 256), validation.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It must be `2` to `256` characters in length and cannot start with `https://` or `https://`.")),
			},
			"image_family": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				ForceNew:   true,
				Deprecated: "This parameter is deprecated. Use `image_options.image_family` instead.",
			},
			"image_name": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Deprecated:   "This parameter is deprecated. Use `image_options.image_name` instead.",
				ValidateFunc: validation.All(validation.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\"."), validation.StringMatch(regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9:._-]{1,63}$`), "It must be `2` to `64` characters in length, The description must start with a letter, and can contain letters, digits, colons (:), underscores (_), periods (.),and hyphens (-).")),
			},
			"image_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"description": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validation.All(validation.StringLenBetween(2, 256), validation.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It must be `2` to `256` characters in length and cannot start with `http://` or `https://`.")),
						},
						"image_family": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"image_features": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"nvme_support": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"supported", "unsupported", "auto"}, false),
									},
								},
							},
						},
						"image_name": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validation.All(validation.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\"."), validation.StringMatch(regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9:._-]{1,63}$`), "It must be `2` to `64` characters in length, The description must start with a letter, and can contain letters, digits, colons (:), underscores (_), periods (.),and hyphens (-).")),
						},
						"image_tags": {
							Type:     schema.TypeSet,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
										ForceNew: true,
									},
								},
							},
						},
					},
				},
			},
			"image_security_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"security_scan_mode": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"agentless"}, false),
						},
					},
				},
			},
			"import_image_options": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"architecture": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"x86_64", "arm64"}, false),
						},
						"boot_mode": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"BIOS", "UEFI"}, false),
						},
						"description": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"disk_device_mappings": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 16,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"disk_image_size": {
										Type:         schema.TypeInt,
										Optional:     true,
										ForceNew:     true,
										ValidateFunc: validation.IntBetween(1, 2048),
									},
									"oss_bucket": {
										Type:     schema.TypeString,
										Optional: true,
										ForceNew: true,
									},
									"oss_object": {
										Type:     schema.TypeString,
										Optional: true,
										ForceNew: true,
									},
									"format": {
										Type:         schema.TypeString,
										Optional:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"RAW", "VHD", "QCOW2"}, false),
									},
								},
							},
						},
						"features": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"imds_support": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"v1", "v2"}, false),
									},
									"nvme_support": {
										Type:         schema.TypeString,
										Optional:     true,
										Computed:     true,
										ForceNew:     true,
										ValidateFunc: validation.StringInSlice([]string{"supported", "unsupported"}, false),
									},
								},
							},
						},
						"image_name": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
						"import_image_tags": {
							Type:     schema.TypeSet,
							Optional: true,
							Computed: true,
							ForceNew: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"key": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"value": {
										Type:     schema.TypeString,
										Optional: true,
										ForceNew: true,
									},
								},
							},
						},
						"license_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"Auto", "Aliyun", "BYOL"}, false),
						},
						"os_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"linux", "windows"}, false),
						},
						"platform": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"retain_imported_image": {
							Type:       schema.TypeBool,
							Optional:   true,
							Computed:   true,
							ForceNew:   true,
							Deprecated: "This parameter is deprecated. Use `retention_strategy` instead.",
						},
						"retention_strategy": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validation.StringInSlice([]string{"RetainOnlySuccessful", "RetainOnlyFailed", "RetainAlways", "RetainNever"}, false),
						},
						"role_name": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
						},
					},
				},
			},
			"instance_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"internet_max_bandwidth_out": {
				Type:         schema.TypeInt,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.IntBetween(0, 100),
			},
			"name": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validation.All(validation.StringDoesNotMatch(regexp.MustCompile(`(^http://.*)|(^https://.*)`), "It cannot begin with \"http://\", \"https://\"."), validation.StringMatch(regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9:._-]{1,127}$`), "It must be `2` to `128` characters in length, The description must start with a letter, and can contain letters, digits, colons (:), underscores (_), periods (.),and hyphens (-).")),
			},
			"nvme_support": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				Deprecated:   "This parameter is deprecated. Use `image_options.image_features.nvme_support` instead.",
				ValidateFunc: validation.StringInSlice([]string{"supported", "unsupported", "auto"}, false),
			},
			"repair_item": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				MaxItems: 100,
				Elem:     &schema.Schema{Type: schema.TypeString},
				ForceNew: true,
			},
			"repair_mode": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"system_disk_size": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntBetween(20, 500),
				ForceNew:     true,
				Computed:     true,
			},
			// lintignore: S006
			"tags": {
				Type:     schema.TypeMap,
				Optional: true,
				ForceNew: true,
			},
			"test_content": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"to_region_id": {
				Type:     schema.TypeSet,
				Optional: true,
				MaxItems: 20,
				Elem:     &schema.Schema{Type: schema.TypeString},
				ForceNew: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
		},
	}
}

func resourceEcsImagePipelineCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	action := "CreateImagePipeline"
	request := make(map[string]interface{})
	var err error
	if v, ok := d.GetOk("add_account"); ok {
		request["AddAccount"] = v.(*schema.Set).List()
	}
	if v, ok := d.GetOk("advanced_options"); ok {
		for _, item := range v.([]interface{}) {
			expandImagePipelineAdvancedOptions(request, item)
		}
	}
	if v, ok := d.GetOk("base_image"); ok {
		request["BaseImage"] = v
	}
	request["BaseImageType"] = d.Get("base_image_type")
	if v, ok := d.GetOk("build_content"); ok {
		request["BuildContent"] = v
	}
	if v, ok := d.GetOkExists("delete_instance_on_failure"); ok {
		request["DeleteInstanceOnFailure"] = v
	}
	if v, ok := d.GetOk("description"); ok {
		request["Description"] = v
	}
	if v, ok := d.GetOk("image_family"); ok {
		request["ImageFamily"] = v
	}
	if v, ok := d.GetOk("image_name"); ok {
		request["ImageName"] = v
	}
	if v, ok := d.GetOk("image_options"); ok {
		for _, item := range v.([]interface{}) {
			expandImagePipelineImageOptions(request, item)
		}
	}
	if v, ok := d.GetOk("image_security_options"); ok {
		for _, item := range v.([]interface{}) {
			expandImagePipelineImageSecurityOptions(request, item)
		}
	}
	if v, ok := d.GetOk("import_image_options"); ok {
		for _, item := range v.([]interface{}) {
			expandImagePipelineImportImageOptions(request, item)
		}
	}
	if v, ok := d.GetOk("instance_type"); ok {
		request["InstanceType"] = v
	}
	if v, ok := d.GetOk("internet_max_bandwidth_out"); ok {
		request["InternetMaxBandwidthOut"] = v
	}
	if v, ok := d.GetOk("name"); ok {
		request["Name"] = v
	}
	if v, ok := d.GetOk("nvme_support"); ok {
		request["NvmeSupport"] = v
	}
	request["RegionId"] = client.RegionId
	if v, ok := d.GetOk("repair_item"); ok {
		for index, item := range v.(*schema.Set).List() {
			request[fmt.Sprintf("RepairItem.%d", index+1)] = item
		}
	}
	if v, ok := d.GetOk("repair_mode"); ok {
		request["RepairMode"] = v
	}
	if v, ok := d.GetOk("system_disk_size"); ok {
		request["SystemDiskSize"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["ResourceGroupId"] = v
	}
	if v, ok := d.GetOk("tags"); ok {
		count := 1
		for key, value := range v.(map[string]interface{}) {
			request[fmt.Sprintf("Tag.%d.Key", count)] = key
			request[fmt.Sprintf("Tag.%d.Value", count)] = value
			count++
		}
	}
	if v, ok := d.GetOk("test_content"); ok {
		request["TestContent"] = v
	}
	if v, ok := d.GetOk("to_region_id"); ok {
		request["ToRegionId"] = v.(*schema.Set).List()
	}
	if v, ok := d.GetOk("vswitch_id"); ok {
		request["VSwitchId"] = v
	}
	request["ClientToken"] = helper.BuildClientToken("CreateImagePipeline")
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, true)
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
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_ecs_image_pipeline", action, errs.AlibabaCloudSdkGoERROR)
	}

	d.SetId(fmt.Sprint(response["ImagePipelineId"]))

	return resourceEcsImagePipelineRead(d, meta)
}

func expandImagePipelineAdvancedOptions(request map[string]interface{}, block interface{}) {
	options, ok := block.(map[string]interface{})
	if !ok || options == nil {
		return
	}
	if retainCloudAssistant, ok := options["retain_cloud_assistant"].(bool); ok && retainCloudAssistant {
		request["AdvancedOptions.RetainCloudAssistant"] = retainCloudAssistant
	}
	if imageNameSuffix, ok := options["image_name_suffix"].(string); ok && imageNameSuffix != "" {
		request["AdvancedOptions.ImageNameSuffix"] = imageNameSuffix
	}
}

func expandImagePipelineImageOptions(request map[string]interface{}, block interface{}) {
	options, ok := block.(map[string]interface{})
	if !ok || options == nil {
		return
	}
	if imageName, ok := options["image_name"].(string); ok && imageName != "" {
		request["ImageOptions.ImageName"] = imageName
	}
	if imageFamily, ok := options["image_family"].(string); ok && imageFamily != "" {
		request["ImageOptions.ImageFamily"] = imageFamily
	}
	if description, ok := options["description"].(string); ok && description != "" {
		request["ImageOptions.Description"] = description
	}
	if imageFeatures, ok := options["image_features"].([]interface{}); ok && len(imageFeatures) > 0 {
		if features, ok := imageFeatures[0].(map[string]interface{}); ok && features != nil {
			if nvmeSupport, ok := features["nvme_support"].(string); ok && nvmeSupport != "" {
				request["ImageOptions.ImageFeatures.NvmeSupport"] = nvmeSupport
			}
		}
	}
	if imageTags, ok := options["image_tags"].(*schema.Set); ok && imageTags != nil {
		position := 0
		for _, rawTag := range imageTags.List() {
			tag, ok := rawTag.(map[string]interface{})
			if !ok || tag == nil {
				continue
			}
			position++
			if key, ok := tag["key"]; ok && key != nil {
				request[fmt.Sprintf("ImageOptions.ImageTags.%d.Key", position)] = key
			}
			if value, ok := tag["value"]; ok && value != nil {
				request[fmt.Sprintf("ImageOptions.ImageTags.%d.Value", position)] = value
			}
		}
	}
}

func expandImagePipelineImageSecurityOptions(request map[string]interface{}, block interface{}) {
	options, ok := block.(map[string]interface{})
	if !ok || options == nil {
		return
	}
	if securityScanMode, ok := options["security_scan_mode"].(string); ok && securityScanMode != "" {
		request["ImageSecurityOptions.SecurityScanMode"] = securityScanMode
	}
}

func expandImagePipelineImportImageOptions(request map[string]interface{}, block interface{}) {
	options, ok := block.(map[string]interface{})
	if !ok || options == nil {
		return
	}
	for schemaKey, requestKey := range map[string]string{
		"architecture": "ImportImageOptions.Architecture",
		"boot_mode":    "ImportImageOptions.BootMode",
		"description":  "ImportImageOptions.Description",
		"image_name":   "ImportImageOptions.ImageName",
		"license_type": "ImportImageOptions.LicenseType",
		"os_type":      "ImportImageOptions.OSType",
		"platform":     "ImportImageOptions.Platform",
		"role_name":    "ImportImageOptions.RoleName",
	} {
		if v, ok := options[schemaKey].(string); ok && v != "" {
			request[requestKey] = v
		}
	}
	if diskDeviceMappings, ok := options["disk_device_mappings"].([]interface{}); ok {
		position := 0
		for _, rawMapping := range diskDeviceMappings {
			mapping, ok := rawMapping.(map[string]interface{})
			if !ok || mapping == nil {
				continue
			}
			position++
			if diskImageSize, ok := mapping["disk_image_size"].(int); ok && diskImageSize != 0 {
				request[fmt.Sprintf("ImportImageOptions.DiskDeviceMappings.%d.DiskImageSize", position)] = diskImageSize
			}
			if ossBucket, ok := mapping["oss_bucket"].(string); ok && ossBucket != "" {
				request[fmt.Sprintf("ImportImageOptions.DiskDeviceMappings.%d.OSSBucket", position)] = ossBucket
			}
			if ossObject, ok := mapping["oss_object"].(string); ok && ossObject != "" {
				request[fmt.Sprintf("ImportImageOptions.DiskDeviceMappings.%d.OSSObject", position)] = ossObject
			}
			if format, ok := mapping["format"].(string); ok && format != "" {
				request[fmt.Sprintf("ImportImageOptions.DiskDeviceMappings.%d.Format", position)] = format
			}
		}
	}
	if features, ok := options["features"].([]interface{}); ok && len(features) > 0 {
		if feature, ok := features[0].(map[string]interface{}); ok && feature != nil {
			if imdsSupport, ok := feature["imds_support"].(string); ok && imdsSupport != "" {
				request["ImportImageOptions.Features.ImdsSupport"] = imdsSupport
			}
			if nvmeSupport, ok := feature["nvme_support"].(string); ok && nvmeSupport != "" {
				request["ImportImageOptions.Features.NvmeSupport"] = nvmeSupport
			}
		}
	}
	if importImageTags, ok := options["import_image_tags"].(*schema.Set); ok && importImageTags != nil {
		position := 0
		for _, rawTag := range importImageTags.List() {
			tag, ok := rawTag.(map[string]interface{})
			if !ok || tag == nil {
				continue
			}
			position++
			if key, ok := tag["key"]; ok && key != nil {
				request[fmt.Sprintf("ImportImageOptions.ImportImageTags.%d.Key", position)] = key
			}
			if value, ok := tag["value"]; ok && value != nil {
				request[fmt.Sprintf("ImportImageOptions.ImportImageTags.%d.Value", position)] = value
			}
		}
	}
	if retainImportedImage, ok := options["retain_imported_image"].(bool); ok && retainImportedImage {
		request["ImportImageOptions.RetainImportedImage"] = retainImportedImage
	}
	if retentionStrategy, ok := options["retention_strategy"].(string); ok && retentionStrategy != "" {
		request["ImportImageOptions.RetentionStrategy"] = retentionStrategy
	}
}

func resourceEcsImagePipelineRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	ecsService := Service{client}
	object, err := ecsService.DescribeEcsImagePipeline(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_ecs_image_pipeline ecsService.DescribeEcsImagePipeline Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	if v := nonEmptyString(object, "BaseImage"); v != "" {
		d.Set("base_image", v)
	}
	d.Set("base_image_type", object["BaseImageType"])
	if v, ok := object["DeleteInstanceOnFailure"]; ok && v != nil {
		d.Set("delete_instance_on_failure", v)
	}
	if v := nonEmptyString(object, "Description"); v != "" {
		d.Set("description", v)
	}
	if v := nonEmptyString(object, "ImageFamily"); v != "" {
		d.Set("image_family", v)
	}
	if v := nonEmptyString(object, "ImageName"); v != "" {
		d.Set("image_name", v)
	}
	if v := nonEmptyString(object, "InstanceType"); v != "" {
		d.Set("instance_type", v)
	}
	if v, ok := object["InternetMaxBandwidthOut"]; ok && fmt.Sprint(v) != "0" {
		internet_max_bandwidth_outVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("internet_max_bandwidth_out", internet_max_bandwidth_outVal)
	}
	if v := nonEmptyString(object, "Name"); v != "" {
		d.Set("name", v)
	}
	if v := nonEmptyString(object, "NvmeSupport"); v != "" {
		d.Set("nvme_support", v)
	}
	if v := nonEmptyString(object, "RepairMode"); v != "" {
		d.Set("repair_mode", v)
	}
	if v, ok := object["SystemDiskSize"]; ok && fmt.Sprint(v) != "0" {
		system_disk_sizeVal, err := convert.FormatInt(v)
		if err != nil {
			return err
		}
		d.Set("system_disk_size", system_disk_sizeVal)
	}
	if v := nonEmptyString(object, "TestContent"); v != "" {
		d.Set("test_content", v)
	}
	if v := nonEmptyString(object, "VSwitchId"); v != "" {
		d.Set("vswitch_id", v)
	}
	if v := nonEmptyString(object, "ResourceGroupId"); v != "" {
		d.Set("resource_group_id", v)
	}

	if addAccounts, ok := object["AddAccounts"]; ok {
		addAccountsList := make([]string, 0)
		if addAccountsMap, ok := addAccounts.(map[string]interface{}); ok {
			if addAccount, ok := addAccountsMap["AddAccount"]; ok {
				for _, item := range addAccount.([]interface{}) {
					addAccountsList = append(addAccountsList, convert.Interface2String(item))
				}
			}
		}
		d.Set("add_account", addAccountsList)
	}

	if toRegionIds, ok := object["ToRegionIds"]; ok {
		toRegionIdList := make([]string, 0)
		if toRegionIdsMap, ok := toRegionIds.(map[string]interface{}); ok {
			if toRegionId, ok := toRegionIdsMap["ToRegionId"]; ok {
				for _, item := range toRegionId.([]interface{}) {
					toRegionIdList = append(toRegionIdList, convert.Interface2String(item))
				}
			}
		}
		d.Set("to_region_id", toRegionIdList)
	}
	if v, ok := object["Tags"].(map[string]interface{}); ok {
		d.Set("tags", tags.TagsToMap(v["Tag"]))
	}

	if v, ok := object["AdvancedOptions"]; ok {
		d.Set("advanced_options", flattenImagePipelineAdvancedOptions(d, v))
	}
	if v, ok := object["ImageSecurityOptions"]; ok {
		d.Set("image_security_options", flattenImagePipelineImageSecurityOptions(d, v))
	}
	if v, ok := object["ImageOptions"]; ok {
		d.Set("image_options", flattenImagePipelineImageOptions(d, v))
	}
	if v, ok := object["ImportImageOptions"]; ok {
		d.Set("import_image_options", flattenImagePipelineImportImageOptions(d, v))
	}
	if repairItemsRaw, ok := object["RepairItems"].(map[string]interface{}); ok {
		repairItems := make([]string, 0)
		if items, ok := repairItemsRaw["RepairItem"].([]interface{}); ok {
			for _, item := range items {
				repairItems = append(repairItems, convert.Interface2String(item))
			}
		}
		d.Set("repair_item", repairItems)
	}
	return nil
}

func nonEmptyString(source map[string]interface{}, key string) string {
	value, ok := source[key]
	if !ok || value == nil {
		return ""
	}
	return convert.Interface2String(value)
}

func stringFromMap(source map[string]interface{}, key string) string {
	return nonEmptyString(source, key)
}

func boolFromMap(source map[string]interface{}, key string) bool {
	if source == nil {
		return false
	}
	value, ok := source[key]
	if !ok || value == nil {
		return false
	}
	return convert.Interface2Bool(value)
}

func previousBlock(d *schema.ResourceData, key string) map[string]interface{} {
	raw, ok := d.Get(key).([]interface{})
	if !ok || len(raw) == 0 || raw[0] == nil {
		return nil
	}
	block, ok := raw[0].(map[string]interface{})
	if !ok {
		return nil
	}
	return block
}

func previousNestedBlock(source map[string]interface{}, key string) map[string]interface{} {
	if source == nil {
		return nil
	}
	raw, ok := source[key].([]interface{})
	if !ok || len(raw) == 0 || raw[0] == nil {
		return nil
	}
	block, ok := raw[0].(map[string]interface{})
	if !ok {
		return nil
	}
	return block
}

func flattenImagePipelineAdvancedOptions(d *schema.ResourceData, value interface{}) []interface{} {
	prev := previousBlock(d, "advanced_options")
	options, ok := value.(map[string]interface{})
	if !ok || len(options) == 0 {
		if prev != nil {
			return []interface{}{prev}
		}
		return nil
	}
	result := map[string]interface{}{
		"image_name_suffix":      stringFromMap(prev, "image_name_suffix"),
		"retain_cloud_assistant": boolFromMap(prev, "retain_cloud_assistant"),
	}
	if v := stringFromMap(options, "ImageNameSuffix"); v != "" {
		result["image_name_suffix"] = v
	}
	if v, ok := options["RetainCloudAssistant"]; ok && v != nil {
		result["retain_cloud_assistant"] = convert.Interface2Bool(v)
	}
	return []interface{}{result}
}

func flattenImagePipelineImageSecurityOptions(d *schema.ResourceData, value interface{}) []interface{} {
	prev := previousBlock(d, "image_security_options")
	options, ok := value.(map[string]interface{})
	if !ok || len(options) == 0 {
		if prev != nil {
			return []interface{}{prev}
		}
		return nil
	}
	result := map[string]interface{}{
		"security_scan_mode": stringFromMap(prev, "security_scan_mode"),
	}
	if v := stringFromMap(options, "SecurityScanMode"); v != "" {
		result["security_scan_mode"] = v
	}
	return []interface{}{result}
}

func flattenImagePipelineImageOptions(d *schema.ResourceData, value interface{}) []interface{} {
	prev := previousBlock(d, "image_options")
	options, ok := value.(map[string]interface{})
	if !ok || len(options) == 0 {
		if prev != nil {
			return []interface{}{prev}
		}
		return nil
	}
	result := map[string]interface{}{
		"image_name":     stringFromMap(prev, "image_name"),
		"image_family":   stringFromMap(prev, "image_family"),
		"description":    stringFromMap(prev, "description"),
		"image_features": nil,
		"image_tags":     nil,
	}
	if prev != nil {
		result["image_features"] = prev["image_features"]
		result["image_tags"] = prev["image_tags"]
	}
	if v := stringFromMap(options, "ImageName"); v != "" {
		result["image_name"] = v
	}
	if v := stringFromMap(options, "ImageFamily"); v != "" {
		result["image_family"] = v
	}
	if v := stringFromMap(options, "Description"); v != "" {
		result["description"] = v
	}
	if features, ok := options["ImageFeatures"].(map[string]interface{}); ok && len(features) > 0 {
		prevFeatures := previousNestedBlock(prev, "image_features")
		feature := map[string]interface{}{
			"nvme_support": stringFromMap(prevFeatures, "nvme_support"),
		}
		if v := stringFromMap(features, "NvmeSupport"); v != "" {
			feature["nvme_support"] = v
		}
		result["image_features"] = []interface{}{feature}
	}
	if tags, ok := options["ImageTags"].(map[string]interface{}); ok {
		if items, ok := tags["ImageTag"].([]interface{}); ok {
			imageTags := make([]interface{}, 0, len(items))
			for _, item := range items {
				tag, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				imageTags = append(imageTags, map[string]interface{}{
					"key":   stringFromMap(tag, "TagKey"),
					"value": stringFromMap(tag, "TagValue"),
				})
			}
			result["image_tags"] = imageTags
		}
	}
	return []interface{}{result}
}

func flattenImagePipelineImportImageOptions(d *schema.ResourceData, value interface{}) []interface{} {
	prev := previousBlock(d, "import_image_options")
	options, ok := value.(map[string]interface{})
	if !ok || len(options) == 0 {
		if prev != nil {
			return []interface{}{prev}
		}
		return nil
	}
	result := map[string]interface{}{
		"architecture":          stringFromMap(prev, "architecture"),
		"boot_mode":             stringFromMap(prev, "boot_mode"),
		"description":           stringFromMap(prev, "description"),
		"image_name":            stringFromMap(prev, "image_name"),
		"license_type":          stringFromMap(prev, "license_type"),
		"os_type":               stringFromMap(prev, "os_type"),
		"platform":              stringFromMap(prev, "platform"),
		"retain_imported_image": boolFromMap(prev, "retain_imported_image"),
		"retention_strategy":    stringFromMap(prev, "retention_strategy"),
		"role_name":             stringFromMap(prev, "role_name"),
		"features":              nil,
		"disk_device_mappings":  nil,
		"import_image_tags":     nil,
	}
	if prev != nil {
		result["features"] = prev["features"]
		result["disk_device_mappings"] = prev["disk_device_mappings"]
		result["import_image_tags"] = prev["import_image_tags"]
	}
	for schemaKey, apiKey := range map[string]string{
		"architecture":       "Architecture",
		"boot_mode":          "BootMode",
		"description":        "Description",
		"image_name":         "ImageName",
		"license_type":       "LicenseType",
		"os_type":            "OSType",
		"platform":           "Platform",
		"retention_strategy": "RetentionStrategy",
		"role_name":          "RoleName",
	} {
		if v := stringFromMap(options, apiKey); v != "" {
			result[schemaKey] = v
		}
	}
	if v, ok := options["RetainImportedImage"]; ok && v != nil {
		result["retain_imported_image"] = convert.Interface2Bool(v)
	}
	if features, ok := options["Features"].(map[string]interface{}); ok && len(features) > 0 {
		prevFeatures := previousNestedBlock(prev, "features")
		feature := map[string]interface{}{
			"imds_support": stringFromMap(prevFeatures, "imds_support"),
			"nvme_support": stringFromMap(prevFeatures, "nvme_support"),
		}
		if v := stringFromMap(features, "ImdsSupport"); v != "" {
			feature["imds_support"] = v
		}
		if v := stringFromMap(features, "NvmeSupport"); v != "" {
			feature["nvme_support"] = v
		}
		result["features"] = []interface{}{feature}
	}
	if mappings, ok := options["DiskDeviceMappings"].(map[string]interface{}); ok {
		if items, ok := mappings["DiskDeviceMapping"].([]interface{}); ok {
			diskDeviceMappings := make([]interface{}, 0, len(items))
			for _, item := range items {
				mapping, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				diskImageSize := 0
				if v, ok := mapping["DiskImageSize"]; ok && v != nil {
					if size, err := convert.FormatInt(v); err == nil {
						diskImageSize = size
					}
				}
				diskDeviceMappings = append(diskDeviceMappings, map[string]interface{}{
					"disk_image_size": diskImageSize,
					"oss_bucket":      stringFromMap(mapping, "OSSBucket"),
					"oss_object":      stringFromMap(mapping, "OSSObject"),
					"format":          stringFromMap(mapping, "Format"),
				})
			}
			result["disk_device_mappings"] = diskDeviceMappings
		}
	}
	if tags, ok := options["ImportImageTags"].(map[string]interface{}); ok {
		if items, ok := tags["ImportImageTag"].([]interface{}); ok {
			importImageTags := make([]interface{}, 0, len(items))
			for _, item := range items {
				tag, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				importImageTags = append(importImageTags, map[string]interface{}{
					"key":   stringFromMap(tag, "Key"),
					"value": stringFromMap(tag, "Value"),
				})
			}
			result["import_image_tags"] = importImageTags
		}
	}
	return []interface{}{result}
}

func resourceEcsImagePipelineDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	action := "DeleteImagePipeline"
	var response map[string]interface{}
	var err error
	request := map[string]interface{}{
		"ImagePipelineId": d.Id(),
	}

	request["RegionId"] = client.RegionId
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutDelete), func() *retry.RetryError {
		response, err = client.RpcPost("Ecs", "2014-05-26", action, nil, request, false)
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
	return nil
}
