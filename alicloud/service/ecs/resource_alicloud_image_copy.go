package ecs

import (
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	tftags "github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceAliCloudImageCopy() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudImageCopyCreate,
		Read:   resourceAliCloudImageCopyRead,
		Update: resourceAliCloudImageCopyUpdate,
		Delete: resourceAliCloudImageCopyDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"source_image_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"source_region_id": {
				Type:     schema.TypeString,
				ForceNew: true,
				Required: true,
			},
			"name": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Attribute 'name' has been deprecated from version 1.69.0. Use `image_name` instead.",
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
			"encrypted": {
				Type:     schema.TypeBool,
				Optional: true,
				ForceNew: true,
			},
			"kms_key_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"force": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"tags": tftags.TagsSchema(),
			// Not the public attribute and it used to automatically delete dependence snapshots while deleting the image.
			// Available in 1.136.0
			"delete_auto_snapshot": {
				Type:     schema.TypeBool,
				Optional: true,
			},
		},
	}
}
func resourceAliCloudImageCopyCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}

	request := ecs.CreateCopyImageRequest()
	request.RegionId = d.Get("source_region_id").(string)
	request.ImageId = d.Get("source_image_id").(string)
	request.DestinationRegionId = client.RegionId
	request.DestinationImageName = d.Get("image_name").(string)
	request.DestinationDescription = d.Get("description").(string)
	request.Encrypted = requests.NewBoolean(d.Get("encrypted").(bool))
	request.KMSKeyId = d.Get("kms_key_id").(string)
	tags := d.Get("tags").(map[string]interface{})
	if tags != nil && len(tags) > 0 {
		imageTags := make([]ecs.CopyImageTag, 0, len(tags))
		for k, v := range tags {
			imageTag := ecs.CopyImageTag{
				Key:   k,
				Value: v.(string),
			}
			imageTags = append(imageTags, imageTag)
		}
		request.Tag = &imageTags
	}

	raw, err := client.EcsSdkRpc(request, ecs.CreateCopyImageResponse())
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_image_copy", request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)

	response, _ := raw.(*ecs.CopyImageResponse)
	d.SetId(response.ImageId)
	stateConf := helper.BuildStateConf([]string{"Creating", "Waiting"}, []string{"Available"}, d.Timeout(schema.TimeoutCreate), 1*time.Minute, ecsService.ImageStateRefreshFunc(d.Id(), []string{"CreateFailed", "UnAvailable"}))
	if _, err := stateConf.WaitForState(); err != nil {
		// If the copying is timeout, the progress should be cancelled
		// Currently the product does not support cancel some specify images
		//cancelCopyImageRequest := ecs.CreateCancelCopyImageRequest()
		//cancelCopyImageRequest.ImageId = d.Id()
		//cancelCopyImageRequest.RegionId = client.RegionId
		//if _, err := client.WithEcsClient(func(ecsClient *ecs.Client) (interface{}, error) {
		//	return ecsClient.CancelCopyImage(cancelCopyImageRequest)
		//}); err != nil {
		//	return WrapErrorf(err, DefaultErrorMsg, "alicloud_image_copy", cancelCopyImageRequest.GetActionName(), AlibabaCloudSdkGoERROR)
		//}
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return resourceAliCloudImageCopyRead(d, meta)
}
func resourceAliCloudImageCopyUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}
	err := ecsService.updateImage(d)
	if err != nil {
		return errs.WrapError(err)
	}
	return resourceAliCloudImageRead(d, meta)
}
func resourceAliCloudImageCopyRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)

	ecsService := Service{client}
	object, err := ecsService.DescribeImageById(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("name", object.ImageName)
	d.Set("image_name", object.ImageName)
	d.Set("description", object.Description)

	tags := object.Tags.Tag
	if len(tags) > 0 {
		err = d.Set("tags", ecsService.tagsToMap(tags))
	}
	return errs.WrapError(err)
}

func resourceAliCloudImageCopyDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	ecsService := Service{client}
	return ecsService.deleteImage(d)
}
