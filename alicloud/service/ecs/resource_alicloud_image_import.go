package ecs

import (
	"fmt"
	"strconv"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudImageImport() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudImageImportCreate,
		Read:   resourceAliCloudImageImportRead,
		Update: resourceAliCloudImageImportUpdate,
		Delete: resourceAliCloudImageImportDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(20 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"architecture": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "x86_64",
				ValidateFunc: validators.StringInSlice([]string{"x86_64", "i386"}, false),
			},
			"os_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "linux",
				ValidateFunc: validators.StringInSlice([]string{"windows", "linux"}, false),
			},
			"platform": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"boot_mode": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"BIOS", "UEFI"}, false),
			},
			"license_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "Auto",
				ValidateFunc: validators.StringInSlice([]string{"Auto", "Aliyun", "BYOL"}, false),
			},
			"image_name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"disk_device_mapping": {
				Type:     schema.TypeList,
				Required: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"format": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"RAW", "VHD", "qcow2"}, false),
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
						"device": {
							Type:     schema.TypeString,
							Optional: true,
							ForceNew: true,
							Computed: true,
						},
						"disk_image_size": {
							Type:     schema.TypeInt,
							Optional: true,
							ForceNew: true,
							Default:  5,
						},
					},
				},
			},
			"features": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"nvme_support": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.StringInSlice([]string{"supported", "unsupported"}, false),
						},
					},
				},
			},
		},
	}
}

func resourceAliCloudImageImportCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client: client}
	request := ecs.CreateImportImageRequest()
	request.RegionId = client.RegionId

	if v, ok := d.GetOk("architecture"); ok {
		request.Architecture = v.(string)
	}

	if v, ok := d.GetOk("os_type"); ok {
		request.OSType = v.(string)
	}

	if v, ok := d.GetOk("platform"); ok {
		request.Platform = v.(string)
	}

	if v, ok := d.GetOk("boot_mode"); ok {
		request.BootMode = v.(string)
	}

	if v, ok := d.GetOk("license_type"); ok {
		request.LicenseType = v.(string)
	}

	if v, ok := d.GetOk("image_name"); ok {
		request.ImageName = v.(string)
	}

	if v, ok := d.GetOk("description"); ok {
		request.Description = v.(string)
	}

	// Handle features including NVMe support
	if v, ok := d.GetOk("features"); ok {
		featuresList := v.([]interface{})
		if len(featuresList) > 0 {
			featuresMap := featuresList[0].(map[string]interface{})
			if nvmeSupport, ok := featuresMap["nvme_support"]; ok && nvmeSupport.(string) != "" {
				request.QueryParams["Features.NvmeSupport"] = nvmeSupport.(string)
			}
		}
	}

	diskDeviceMappings := d.Get("disk_device_mapping")
	diskDeviceMappingsMaps := make([]ecs.ImportImageDiskDeviceMapping, 0)
	for _, diskDeviceMappingsList := range diskDeviceMappings.([]interface{}) {
		var diskDeviceMappingsMap ecs.ImportImageDiskDeviceMapping
		diskDeviceMappingsArg := diskDeviceMappingsList.(map[string]interface{})

		if format, ok := diskDeviceMappingsArg["format"]; ok {
			diskDeviceMappingsMap.Format = format.(string)
		}

		if ossBucket, ok := diskDeviceMappingsArg["oss_bucket"]; ok {
			diskDeviceMappingsMap.OSSBucket = ossBucket.(string)
		}

		if ossObject, ok := diskDeviceMappingsArg["oss_object"]; ok {
			diskDeviceMappingsMap.OSSObject = ossObject.(string)
		}

		if device, ok := diskDeviceMappingsArg["device"]; ok {
			diskDeviceMappingsMap.Device = device.(string)
		}

		if diskImageSize, ok := diskDeviceMappingsArg["disk_image_size"]; ok {
			diskImageSizeStr := strconv.Itoa(diskImageSize.(int))
			diskDeviceMappingsMap.DiskImageSize = diskImageSizeStr
		}

		diskDeviceMappingsMaps = append(diskDeviceMappingsMaps, diskDeviceMappingsMap)
	}

	request.DiskDeviceMapping = &diskDeviceMappingsMaps

	var raw interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		raw, err = client.EcsSdkRpc(request, ecs.CreateImportImageResponse())
		if err != nil {
			if helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_image_import", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}

	resp, _ := raw.(*ecs.ImportImageResponse)
	d.SetId(resp.ImageId)

	stateConf := helper.BuildStateConf([]string{}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 1*time.Minute, ecsService.ImageStateRefreshFunc(d.Id(), []string{"CreateFailed", "UnAvailable"}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudImageImportRead(d, meta)
}

func resourceAliCloudImageImportRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client: client}

	object, err := ecsService.DescribeImageById(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("architecture", object.Architecture)
	d.Set("os_type", object.OSType)
	d.Set("platform", object.Platform)
	d.Set("boot_mode", object.BootMode)
	d.Set("image_name", object.ImageName)
	d.Set("description", object.Description)

	diskDeviceMappings, err := FlattenImageImportDiskDeviceMappings(object.DiskDeviceMappings.DiskDeviceMapping)
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("disk_device_mapping", diskDeviceMappings)

	// Set features
	featuresMaps := make([]map[string]interface{}, 0)
	featuresMap := make(map[string]interface{})
	if object.Features.NvmeSupport != "" {
		featuresMap["nvme_support"] = object.Features.NvmeSupport
		featuresMaps = append(featuresMaps, featuresMap)
		d.Set("features", featuresMaps)
	}

	return nil
}

func resourceAliCloudImageImportUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}
	err := ecsService.updateImage(d)
	if err != nil {
		return errs.WrapError(err)
	}

	// ModifyImageAttribute is eventually consistent: the updated attributes
	// may not be immediately visible to DescribeImages. Poll until the
	// updated image_name, description and features.nvme_support are visible,
	// otherwise a stale value read back into state fails the update
	// verification.
	if d.HasChange("image_name") || d.HasChange("description") || d.HasChange("features") {
		wait := helper.IncrementalWait(1*time.Second, 2*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			object, err := ecsService.DescribeImageById(d.Id())
			if err != nil {
				return retry.NonRetryableError(errs.WrapError(err))
			}
			if v, ok := d.GetOk("image_name"); ok && object.ImageName != v.(string) {
				wait()
				return retry.RetryableError(fmt.Errorf("expected image name %q is not visible yet, got %q", v.(string), object.ImageName))
			}
			if v, ok := d.GetOk("description"); ok && object.Description != v.(string) {
				wait()
				return retry.RetryableError(fmt.Errorf("expected image description %q is not visible yet, got %q", v.(string), object.Description))
			}
			if v, ok := d.GetOk("features.0.nvme_support"); ok && object.Features.NvmeSupport != v.(string) {
				wait()
				return retry.RetryableError(fmt.Errorf("expected nvme_support %q is not visible yet, got %q", v.(string), object.Features.NvmeSupport))
			}
			return nil
		})
		if err != nil {
			return errs.WrapError(err)
		}
	}

	return resourceAliCloudImageImportRead(d, meta)
}

func resourceAliCloudImageImportDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}

	return ecsService.deleteImage(d)
}

func FlattenImageImportDiskDeviceMappings(list []ecs.DiskDeviceMapping) ([]map[string]interface{}, error) {
	result := make([]map[string]interface{}, 0, len(list))
	for _, v := range list {
		diskImageSize, err := strconv.Atoi(v.Size)
		if err != nil {
			return nil, errs.WrapError(err)
		}

		diskDeviceMappings := map[string]interface{}{
			"format":          v.Format,
			"oss_bucket":      v.ImportOSSBucket,
			"oss_object":      v.ImportOSSObject,
			"device":          v.Device,
			"disk_image_size": diskImageSize,
		}

		result = append(result, diskDeviceMappings)
	}

	return result, nil
}
