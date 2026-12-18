package elasticsearch

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// ResourceInstance is the SDKv2 factory for alicloud_elasticsearch_instance.
// It is defined in the resource file so the collection-order checker can
// locate the registered factory's implementation.
func ResourceInstance() *schema.Resource { return resourceAliCloudElasticsearchInstance() }

func resourceAliCloudElasticsearchInstance() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliCloudElasticsearchInstanceCreate,
		Read:   resourceAliCloudElasticsearchInstanceRead,
		Update: resourceAliCloudElasticsearchInstanceUpdate,
		Delete: resourceAliCloudElasticsearchInstanceDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(61 * time.Minute),
			Update: schema.DefaultTimeout(360 * time.Minute),
			Delete: schema.DefaultTimeout(20 * time.Minute),
		},
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("password"), cty.GetAttrPath("password_wo")),
			validation.PreferWriteOnlyAttribute(cty.GetAttrPath("kms_encrypted_password"), cty.GetAttrPath("password_wo")),
		},
		Schema: map[string]*schema.Schema{
			"arch_type": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"auto_renew_duration": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"client_node_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"disk_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"cloud_efficiency"}, false),
						},
						"amount": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"spec": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"disk": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
					},
				},
			},
			"create_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"data_node_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"disk_type": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"cloud_ssd", "cloud_essd", "cloud_efficiency"}, false),
						},
						"disk_encryption": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"performance_level": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"amount": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ValidateFunc: validators.IntBetween(2, 50),
						},
						"spec": {
							Type:     schema.TypeString,
							Required: true,
						},
						"disk": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"domain": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_kibana_private_network": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"enable_kibana_public_network": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"enable_public": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"force": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"instance_category": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.StringInSlice([]string{"x-pack", "IS"}, false),
			},
			"index_node_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"amount": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"disk": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"disk_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"performance_level": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"spec": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"kibana_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"amount": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validators.IntInSlice([]int{0, 1}),
						},
						"spec": {
							Type:     schema.TypeString,
							Required: true,
						},
						"disk": {
							Type:         schema.TypeInt,
							Optional:     true,
							Computed:     true,
							ForceNew:     true,
							ValidateFunc: validators.IntInSlice([]int{0}),
						},
					},
				},
			},
			"kibana_domain": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"kibana_port": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"kibana_private_domain": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"kibana_private_security_group_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"kibana_private_whitelist": {
				Type:             schema.TypeSet,
				Optional:         true,
				Computed:         true,
				Elem:             &schema.Schema{Type: schema.TypeString},
				DiffSuppressFunc: elasticsearchEnableKibanaPrivateDiffSuppressFunc,
			},
			"kibana_whitelist": {
				Type:             schema.TypeSet,
				Optional:         true,
				Computed:         true,
				Elem:             &schema.Schema{Type: schema.TypeString},
				DiffSuppressFunc: elasticsearchEnableKibanaPublicDiffSuppressFunc,
			},
			"master_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"disk_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"cloud_ssd", "cloud_essd"}, false),
						},
						"amount": {
							Type:         schema.TypeInt,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validators.IntInSlice([]int{0, 3}),
						},
						"spec": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"disk": {
							Type:         schema.TypeInt,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validators.IntInSlice([]int{0, 20}),
						},
					},
				},
			},
			"order_action_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{"UPGRADE", "DOWNGRADE"}, false),
			},
			"password": {
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
			},
			"password_wo": {
				Type:          schema.TypeString,
				Optional:      true,
				WriteOnly:     true,
				RequiredWith:  []string{"password_wo_version"},
				ConflictsWith: []string{"password", "kms_encrypted_password"},
			},
			"password_wo_version": {
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntAtLeast(1),
				RequiredWith: []string{"password_wo"},
			},
			"payment_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"PayAsYouGo", "Subscription"}, false),
			},
			"private_whitelist": {
				Type:     schema.TypeSet,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"protocol": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"HTTP", "HTTPS"}, false),
			},
			"public_domain": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"public_port": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"public_whitelist": {
				Type:             schema.TypeSet,
				Optional:         true,
				Computed:         true,
				Elem:             &schema.Schema{Type: schema.TypeString},
				DiffSuppressFunc: elasticsearchEnablePublicDiffSuppressFunc,
			},
			"renew_status": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"renewal_duration_unit": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			// lintignore: S006
			"setting_config": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
			},
			"search_node_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"amount": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"disk": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"disk_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"performance_level": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"spec": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"status": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"tags": tags.TagsSchema(),
			"update_strategy": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"version": {
				Type:             schema.TypeString,
				Required:         true,
				ForceNew:         true,
				DiffSuppressFunc: esVersionDiffSuppressFunc,
			},
			"warm_node_configuration": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"disk_type": {
							Type:         schema.TypeString,
							Optional:     true,
							ForceNew:     true,
							ValidateFunc: validators.StringInSlice([]string{"cloud_efficiency"}, false),
						},
						"disk_encryption": {
							Type:     schema.TypeBool,
							Optional: true,
							ForceNew: true,
						},
						"amount": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"spec": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"disk": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"zone_count": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validators.IntBetween(0, 3),
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"kms_encrypted_password": {
				Type:             schema.TypeString,
				Optional:         true,
				DiffSuppressFunc: kmsDiffSuppressFunc,
			},
			"kms_encryption_context": {
				Type:     schema.TypeMap,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("kms_encrypted_password").(string) == ""
				},
				Elem: schema.TypeString,
			},
			"instance_charge_type": {
				Type:         schema.TypeString,
				ValidateFunc: validators.StringInSlice([]string{"PrePaid", "PostPaid"}, false),
				Computed:     true,
				Optional:     true,
				Deprecated:   "Field 'instance_charge_type' has been deprecated since provider version 1.262.0. New field 'payment_type' instead.",
			},
			"period": {
				Type:         schema.TypeInt,
				ValidateFunc: validators.IntInSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, 36}),
				Optional:     true,
				Computed:     true,
			},
			"port": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"kibana_node_spec": {
				Type:       schema.TypeString,
				Computed:   true,
				Optional:   true,
				Deprecated: "Field 'kibana_node_spec' has been deprecated since provider version 1.262.0. New field 'kibana_configuration.spec' instead.",
			},
			"master_node_spec": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'master_node_spec' has been deprecated since provider version 1.262.0. New field 'master_configuration.spec' instead.",
			},
			"master_node_disk_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"cloud_ssd", "cloud_essd"}, false),
				Deprecated:   "Field 'master_node_disk_type' has been deprecated since provider version 1.262.0. New field 'master_configuration.disk_type' instead.",
			},

			"client_node_amount": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(2, 25),
				Deprecated:   "Field 'client_node_amount' has been deprecated since provider version 1.262.0. New field 'client_node_configuration.amount' instead.",
			},
			"client_node_spec": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'client_node_spec' has been deprecated since provider version 1.262.0. New field 'client_node_configuration.spec' instead.",
			},

			"data_node_amount": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(2, 50),
				Deprecated:   "Field 'data_node_amount' has been deprecated since provider version 1.262.0. New field 'data_node_configuration.amount' instead.",
			},
			"data_node_spec": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'data_node_spec' has been deprecated since provider version 1.262.0. New field 'data_node_configuration.spec' instead.",
			},
			"data_node_disk_size": {
				Type:       schema.TypeInt,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'data_node_disk_size' has been deprecated since provider version 1.262.0. New field 'data_node_configuration.disk' instead.",
			},
			"data_node_disk_type": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				ForceNew:   true,
				Deprecated: "Field 'data_node_disk_type' has been deprecated since provider version 1.262.0. New field 'data_node_configuration.disk_type' instead.",
			},
			"data_node_disk_encrypted": {
				Type:       schema.TypeBool,
				Optional:   true,
				Computed:   true,
				ForceNew:   true,
				Deprecated: "Field 'data_node_disk_encrypted' has been deprecated since provider version 1.262.0. New field 'data_node_configuration.disk_encrypted' instead.",
			},
			"data_node_disk_performance_level": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validators.StringInSlice([]string{"PL0", "PL1", "PL2", "PL3"}, false),
				DiffSuppressFunc: esDataNodeDiskPerformanceLevelDiffSuppressFunc,
				Deprecated:       "Field 'data_node_disk_performance_level' has been deprecated since provider version 1.262.0. New field 'data_node_configuration.performance_level' instead.",
			},
			"warm_node_amount": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(2, 50),
				Deprecated:   "Field 'warm_node_amount' has been deprecated since provider version 1.262.0. New field 'warm_node_configuration.amount' instead.",
			},
			"warm_node_spec": {
				Type:       schema.TypeString,
				Optional:   true,
				Computed:   true,
				Deprecated: "Field 'warm_node_amount' has been deprecated since provider version 1.262.0. New field 'warm_node_configuration.spec' instead.",
			},
			"warm_node_disk_size": {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.IntBetween(500, 20480),
				Deprecated:   "Field 'warm_node_amount' has been deprecated since provider version 1.262.0. New field 'warm_node_configuration.disk' instead.",
			},
			"warm_node_disk_type": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"cloud_efficiency"}, false),
				Deprecated:   "Field 'warm_node_amount' has been deprecated since provider version 1.262.0. New field 'warm_node_configuration.disk_type' instead.",
			},
			"warm_node_disk_encrypted": {
				Type:       schema.TypeBool,
				Optional:   true,
				Computed:   true,
				ForceNew:   true,
				Deprecated: "Field 'warm_node_amount' has been deprecated since provider version 1.262.0. New field 'warm_node_configuration.disk_encrypted' instead.",
			},
		},
	}
}

func resourceAliCloudElasticsearchInstanceCreate(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)

	action := fmt.Sprintf("/openapi/instances")
	var request map[string]interface{}
	var response map[string]interface{}
	query := make(map[string]*string)
	body := make(map[string]interface{})
	var err error
	request = make(map[string]interface{})

	clientNodeConfiguration := make(map[string]interface{})

	if v := d.Get("client_node_configuration"); !helper.IsNil(v) {
		disk1, _ := jsonpath.Get("$[0].disk", v)
		if disk1 != nil && disk1 != "" {
			clientNodeConfiguration["disk"] = disk1
		}
		amount1, _ := jsonpath.Get("$[0].amount", v)
		if amount1 != nil && amount1 != "" {
			clientNodeConfiguration["amount"] = amount1
		}
		diskType1, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType1 != nil && diskType1 != "" {
			clientNodeConfiguration["diskType"] = diskType1
		}
		spec1, _ := jsonpath.Get("$[0].spec", v)
		if spec1 != nil && spec1 != "" {
			clientNodeConfiguration["spec"] = spec1
		}

		request["clientNodeConfiguration"] = clientNodeConfiguration
	}

	nodeSpec := make(map[string]interface{})

	if v := d.Get("data_node_configuration"); !helper.IsNil(v) {
		disk3, _ := jsonpath.Get("$[0].disk", v)
		if disk3 != nil && disk3 != "" {
			nodeSpec["disk"] = disk3
		}
		diskType3, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType3 != nil && diskType3 != "" {
			nodeSpec["diskType"] = diskType3
		}
		spec3, _ := jsonpath.Get("$[0].spec", v)
		if spec3 != nil && spec3 != "" {
			nodeSpec["spec"] = spec3
		}
		performanceLevel1, _ := jsonpath.Get("$[0].performance_level", v)
		if performanceLevel1 != nil && performanceLevel1 != "" {
			nodeSpec["performanceLevel"] = performanceLevel1
		}
		diskEncryption1, _ := jsonpath.Get("$[0].disk_encryption", v)
		if diskEncryption1 != nil && diskEncryption1 != "" {
			nodeSpec["diskEncryption"] = diskEncryption1
		}

		request["nodeSpec"] = nodeSpec
	}

	if v, ok := d.GetOk("payment_type"); ok {
		request["paymentType"] = convertElasticsearchInstancepaymentTypeRequest(v.(string))
	}
	masterConfiguration := make(map[string]interface{})

	if v := d.Get("master_configuration"); !helper.IsNil(v) {
		disk5, _ := jsonpath.Get("$[0].disk", v)
		if disk5 != nil && disk5 != "" {
			masterConfiguration["disk"] = disk5
		}
		amount3, _ := jsonpath.Get("$[0].amount", v)
		if amount3 != nil && amount3 != "" {
			masterConfiguration["amount"] = amount3
		}
		spec5, _ := jsonpath.Get("$[0].spec", v)
		if spec5 != nil && spec5 != "" {
			masterConfiguration["spec"] = spec5
		}
		diskType5, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType5 != nil && diskType5 != "" {
			masterConfiguration["diskType"] = diskType5
		}

		request["masterConfiguration"] = masterConfiguration
	}

	warmNodeConfiguration := make(map[string]interface{})

	if v := d.Get("warm_node_configuration"); !helper.IsNil(v) {
		spec7, _ := jsonpath.Get("$[0].spec", v)
		if spec7 != nil && spec7 != "" {
			warmNodeConfiguration["spec"] = spec7
		}
		amount5, _ := jsonpath.Get("$[0].amount", v)
		if amount5 != nil && amount5 != "" {
			warmNodeConfiguration["amount"] = amount5
		}
		diskEncryption3, _ := jsonpath.Get("$[0].disk_encryption", v)
		if diskEncryption3 != nil && diskEncryption3 != "" {
			warmNodeConfiguration["diskEncryption"] = diskEncryption3
		}
		diskType7, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType7 != nil && diskType7 != "" {
			warmNodeConfiguration["diskType"] = diskType7
		}
		disk7, _ := jsonpath.Get("$[0].disk", v)
		if disk7 != nil && disk7 != "" {
			warmNodeConfiguration["disk"] = disk7
		}

		request["warmNodeConfiguration"] = warmNodeConfiguration
	}

	password := d.Get("password").(string)
	kmsPassword := d.Get("kms_encrypted_password").(string)
	if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("password_wo"), cty.String); err != nil {
		return errs.WrapError(err)
	} else if !woValue.IsNull() {
		password = woValue.AsString()
	}
	if password == "" && kmsPassword == "" {
		return errs.WrapError(errs.Error("One of the 'password' and 'kms_encrypted_password' should be set."))
	}
	if password != "" {
		request["esAdminPassword"] = password
	} else {
		decryptResp, err := kmsDecrypt(client, kmsPassword, d.Get("kms_encryption_context").(map[string]interface{}))
		if err != nil {
			return errs.WrapError(err)
		}
		request["esAdminPassword"] = decryptResp
	}
	dataNodeConfigurationAmountJsonPath, err := jsonpath.Get("$[0].amount", d.Get("data_node_configuration"))
	if err == nil && dataNodeConfigurationAmountJsonPath.(int) > 0 {
		request["nodeAmount"] = dataNodeConfigurationAmountJsonPath
	}

	if v, ok := d.GetOk("tags"); ok {
		tagsMap := tags.ConvertTags(v.(map[string]interface{}))
		request["Tags"] = tagsMap
	}

	kibanaConfiguration := make(map[string]interface{})

	if v := d.Get("kibana_configuration"); !helper.IsNil(v) {
		disk9, _ := jsonpath.Get("$[0].disk", v)
		if disk9 != nil && disk9 != "" {
			kibanaConfiguration["disk"] = disk9
		}
		amount7, _ := jsonpath.Get("$[0].amount", v)
		if amount7 != nil && amount7 != "" {
			kibanaConfiguration["amount"] = amount7
		}
		spec9, _ := jsonpath.Get("$[0].spec", v)
		if spec9 != nil && spec9 != "" {
			kibanaConfiguration["spec"] = spec9
		}

		request["kibanaConfiguration"] = kibanaConfiguration
	}

	if v, ok := d.GetOk("instance_category"); ok {
		request["instanceCategory"] = v
	}
	if v, ok := d.GetOkExists("zone_count"); ok && v.(int) > 0 {
		request["zoneCount"] = v
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		request["resourceGroupId"] = v
	}
	if v, ok := d.GetOk("description"); ok {
		request["description"] = v
	}
	request["esVersion"] = d.Get("version")
	vswitchId := d.Get("vswitch_id")
	vsw, err := describeVSwitch(client, vswitchId.(string))
	if err != nil {
		return errs.WrapError(err)
	}
	network := make(map[string]interface{})
	network["type"] = "vpc"
	network["vpcId"] = vsw.VpcId
	network["vswitchId"] = vswitchId
	network["vsArea"] = vsw.ZoneId
	request["networkConfig"] = network

	if v, ok := d.GetOk("instance_charge_type"); ok {
		request["paymentType"] = strings.ToLower(v.(string))
	}
	if v := d.Get("period"); v.(int) > 0 {
		paymentInfo := make(map[string]interface{})
		if d.Get("period").(int) >= 12 {
			paymentInfo["duration"] = d.Get("period").(int) / 12
			paymentInfo["pricingCycle"] = "Year"
		} else {
			paymentInfo["duration"] = d.Get("period").(int)
			paymentInfo["pricingCycle"] = "Month"
		}
		request["paymentInfo"] = paymentInfo
	}

	if v, ok := d.GetOk("kibana_node_spec"); ok {
		kibanaNode := make(map[string]interface{})
		kibanaNode["spec"] = v.(string)
		kibanaNode["disk"] = "0"
		kibanaNode["amount"] = 1
		request["haveKibana"] = true
		request["kibanaConfiguration"] = kibanaNode
	}

	if v, ok := d.GetOk("master_node_spec"); ok {
		masterDiskType, diskExits := d.GetOkExists("master_node_disk_type")
		if !diskExits {
			return errs.WrapError(fmt.Errorf("CreateInstance error: master_node_disk_type is null"))
		}
		masterNode := make(map[string]interface{})
		masterNode["spec"] = v.(string)
		masterNode["amount"] = "3"
		masterNode["disk"] = "20"
		masterNode["diskType"] = masterDiskType.(string)
		request["advancedDedicateMaster"] = true
		request["masterConfiguration"] = masterNode
	}

	if v, ok := d.GetOk("client_node_spec"); ok {
		clientNode := make(map[string]interface{})
		clientNode["spec"] = v.(string)
		clientNode["disk"] = "20"
		clientNode["diskType"] = "cloud_efficiency"
		if d.Get("client_node_amount") == nil {
			clientNode["amount"] = 2
		} else {
			clientNode["amount"] = d.Get("client_node_amount")
		}
		request["haveClientNode"] = true
		request["clientNodeConfiguration"] = clientNode
	}

	if v, ok := d.GetOk("data_node_amount"); ok {
		request["nodeAmount"] = v
		dataNodeSpec := make(map[string]interface{})
		dataNodeSpec["spec"] = d.Get("data_node_spec")
		dataNodeSpec["disk"] = d.Get("data_node_disk_size")
		dataNodeSpec["diskType"] = d.Get("data_node_disk_type")
		dataNodeSpec["diskEncryption"] = d.Get("data_node_disk_encrypted")
		performanceLevel := d.Get("data_node_disk_performance_level")
		if performanceLevel != "" {
			dataNodeSpec["performanceLevel"] = performanceLevel
		}
		request["nodeSpec"] = dataNodeSpec
	}

	if d.Get("warm_node_spec") != nil && d.Get("warm_node_spec") != "" && nil != d.Get("warm_node_amount") && d.Get("warm_node_amount").(int) > 0 && nil != d.Get("warm_node_disk_size") && d.Get("warm_node_disk_size").(int) > 0 {
		warmNode := make(map[string]interface{})
		warmNode["spec"] = d.Get("warm_node_spec")
		warmNode["amount"] = d.Get("warm_node_amount")
		warmNode["disk"] = d.Get("warm_node_disk_size")
		warmNode["diskType"] = d.Get("warm_node_disk_type")
		warmNode["diskEncryption"] = d.Get("warm_node_disk_encrypted")
		request["warmNode"] = true
		request["warmNodeConfiguration"] = warmNode
	}

	searchNodeConfiguration := make(map[string]interface{})
	if v := d.Get("search_node_configuration"); !helper.IsNil(v) {
		if amount, _ := jsonpath.Get("$[0].amount", v); amount != nil && amount != "" {
			searchNodeConfiguration["amount"] = amount
		}
		if disk, _ := jsonpath.Get("$[0].disk", v); disk != nil && disk != "" {
			searchNodeConfiguration["disk"] = disk
		}
		if diskType, _ := jsonpath.Get("$[0].disk_type", v); diskType != nil && diskType != "" {
			searchNodeConfiguration["diskType"] = diskType
		}
		if performanceLevel, _ := jsonpath.Get("$[0].performance_level", v); performanceLevel != nil && performanceLevel != "" {
			searchNodeConfiguration["performanceLevel"] = performanceLevel
		}
		if spec, _ := jsonpath.Get("$[0].spec", v); spec != nil && spec != "" {
			searchNodeConfiguration["spec"] = spec
		}
		request["searchNodeConfiguration"] = searchNodeConfiguration
	}

	indexNodeConfiguration := make(map[string]interface{})
	if v := d.Get("index_node_configuration"); !helper.IsNil(v) {
		if amount, _ := jsonpath.Get("$[0].amount", v); amount != nil && amount != "" {
			indexNodeConfiguration["amount"] = amount
		}
		if disk, _ := jsonpath.Get("$[0].disk", v); disk != nil && disk != "" {
			indexNodeConfiguration["disk"] = disk
		}
		if diskType, _ := jsonpath.Get("$[0].disk_type", v); diskType != nil && diskType != "" {
			indexNodeConfiguration["diskType"] = diskType
		}
		if performanceLevel, _ := jsonpath.Get("$[0].performance_level", v); performanceLevel != nil && performanceLevel != "" {
			indexNodeConfiguration["performanceLevel"] = performanceLevel
		}
		if spec, _ := jsonpath.Get("$[0].spec", v); spec != nil && spec != "" {
			indexNodeConfiguration["spec"] = spec
		}
		request["indexNodeConfiguration"] = indexNodeConfiguration
	}

	body = request
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(d.Timeout(schema.TimeoutCreate), func() *retry.RetryError {
		response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, nil, body, true)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"TokenPreviousRequestProcessError", "ServiceUnavailable"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_elasticsearch_instance", action, errs.AlibabaCloudSdkGoERROR)
	}

	id, _ := jsonpath.Get("$.Result.instanceId", response)
	d.SetId(fmt.Sprint(id))

	elasticsearchServiceV2 := ElasticsearchServiceV2{client}
	stateConf := helper.BuildStateConf([]string{}, []string{"true"}, d.Timeout(schema.TimeoutCreate), 60*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "$.inited", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceAliCloudElasticsearchInstanceUpdate(d, meta)
}

func resourceAliCloudElasticsearchInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	elasticsearchServiceV2 := ElasticsearchServiceV2{client}

	objectRaw, err := elasticsearchServiceV2.DescribeElasticsearchInstance(d.Id())
	if err != nil {
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_elasticsearch_instance DescribeElasticsearchInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("arch_type", objectRaw["archType"])

	d.Set("vswitch_id", objectRaw["networkConfig"].(map[string]interface{})["vswitchId"])
	d.Set("kibana_node_spec", objectRaw["kibanaConfiguration"].(map[string]interface{})["spec"])
	d.Set("master_node_spec", objectRaw["masterConfiguration"].(map[string]interface{})["spec"])
	d.Set("master_node_disk_type", objectRaw["masterConfiguration"].(map[string]interface{})["diskType"])

	if objectRaw["clientNodeConfiguration"] != nil && objectRaw["clientNodeConfiguration"].(map[string]interface{})["spec"] != nil {
		d.Set("client_node_amount", objectRaw["clientNodeConfiguration"].(map[string]interface{})["amount"])
		d.Set("client_node_spec", objectRaw["clientNodeConfiguration"].(map[string]interface{})["spec"])
	}

	d.Set("data_node_amount", objectRaw["nodeAmount"])
	d.Set("data_node_spec", objectRaw["nodeSpec"].(map[string]interface{})["spec"])
	d.Set("data_node_disk_size", objectRaw["nodeSpec"].(map[string]interface{})["disk"])
	d.Set("data_node_disk_type", objectRaw["nodeSpec"].(map[string]interface{})["diskType"])
	d.Set("data_node_disk_encrypted", objectRaw["nodeSpec"].(map[string]interface{})["diskEncryption"])
	d.Set("data_node_disk_performance_level", objectRaw["nodeSpec"].(map[string]interface{})["performanceLevel"])

	if objectRaw["warmNodeConfiguration"] != nil && objectRaw["warmNodeConfiguration"].(map[string]interface{})["spec"] != nil {
		d.Set("warm_node_amount", objectRaw["warmNodeConfiguration"].(map[string]interface{})["amount"])
		d.Set("warm_node_spec", objectRaw["warmNodeConfiguration"].(map[string]interface{})["spec"])
		d.Set("warm_node_disk_size", objectRaw["warmNodeConfiguration"].(map[string]interface{})["disk"])
		d.Set("warm_node_disk_type", objectRaw["warmNodeConfiguration"].(map[string]interface{})["diskType"])
		d.Set("warm_node_disk_encrypted", objectRaw["warmNodeConfiguration"].(map[string]interface{})["diskEncryption"])
	}

	d.Set("create_time", objectRaw["createdAt"])
	d.Set("description", objectRaw["description"])
	d.Set("domain", objectRaw["domain"])
	d.Set("enable_kibana_private_network", objectRaw["enableKibanaPrivateNetwork"])
	d.Set("enable_kibana_public_network", objectRaw["enableKibanaPublicNetwork"])
	d.Set("enable_public", objectRaw["enablePublic"])
	d.Set("instance_category", objectRaw["instanceCategory"])
	d.Set("kibana_domain", objectRaw["kibanaDomain"])
	d.Set("kibana_port", objectRaw["kibanaPort"])
	d.Set("kibana_private_domain", objectRaw["kibanaPrivateDomain"])
	d.Set("payment_type", convertElasticsearchInstanceResultpaymentTypeResponse(objectRaw["paymentType"]))
	d.Set("instance_charge_type", getChargeType(objectRaw["paymentType"].(string)))
	d.Set("protocol", objectRaw["protocol"])
	d.Set("public_domain", objectRaw["publicDomain"])
	d.Set("public_port", objectRaw["publicPort"])
	d.Set("port", objectRaw["port"])
	d.Set("resource_group_id", objectRaw["resourceGroupId"])
	d.Set("setting_config", objectRaw["esConfig"])
	d.Set("status", objectRaw["status"])
	d.Set("version", objectRaw["esVersion"])
	d.Set("zone_count", objectRaw["zoneCount"])

	clientNodeConfigurationMaps := make([]map[string]interface{}, 0)
	clientNodeConfigurationMap := make(map[string]interface{})
	clientNodeConfigurationRaw := make(map[string]interface{})
	if objectRaw["clientNodeConfiguration"] != nil {
		clientNodeConfigurationRaw = objectRaw["clientNodeConfiguration"].(map[string]interface{})
	}
	if len(clientNodeConfigurationRaw) > 0 {
		clientNodeConfigurationMap["amount"] = clientNodeConfigurationRaw["amount"]
		clientNodeConfigurationMap["disk"] = clientNodeConfigurationRaw["disk"]
		clientNodeConfigurationMap["disk_type"] = clientNodeConfigurationRaw["diskType"]
		clientNodeConfigurationMap["spec"] = clientNodeConfigurationRaw["spec"]

		clientNodeConfigurationMaps = append(clientNodeConfigurationMaps, clientNodeConfigurationMap)
	}
	if err := d.Set("client_node_configuration", clientNodeConfigurationMaps); err != nil {
		return err
	}
	dataNodeConfigurationMaps := make([]map[string]interface{}, 0)
	dataNodeConfigurationMap := make(map[string]interface{})

	dataNodeConfigurationMap["amount"] = objectRaw["nodeAmount"]

	nodeSpecRaw := make(map[string]interface{})
	if objectRaw["nodeSpec"] != nil {
		nodeSpecRaw = objectRaw["nodeSpec"].(map[string]interface{})
	}
	if len(nodeSpecRaw) > 0 {
		dataNodeConfigurationMap["disk"] = nodeSpecRaw["disk"]
		dataNodeConfigurationMap["disk_encryption"] = nodeSpecRaw["diskEncryption"]
		dataNodeConfigurationMap["disk_type"] = nodeSpecRaw["diskType"]
		dataNodeConfigurationMap["performance_level"] = nodeSpecRaw["performanceLevel"]
		dataNodeConfigurationMap["spec"] = nodeSpecRaw["spec"]
	}
	dataNodeConfigurationMaps = append(dataNodeConfigurationMaps, dataNodeConfigurationMap)
	if err := d.Set("data_node_configuration", dataNodeConfigurationMaps); err != nil {
		return err
	}
	kibanaConfigurationMaps := make([]map[string]interface{}, 0)
	kibanaConfigurationMap := make(map[string]interface{})
	kibanaConfigurationRaw := make(map[string]interface{})
	if objectRaw["kibanaConfiguration"] != nil {
		kibanaConfigurationRaw = objectRaw["kibanaConfiguration"].(map[string]interface{})
	}
	if len(kibanaConfigurationRaw) > 0 {
		kibanaConfigurationMap["amount"] = kibanaConfigurationRaw["amount"]
		kibanaConfigurationMap["disk"] = kibanaConfigurationRaw["disk"]
		kibanaConfigurationMap["spec"] = kibanaConfigurationRaw["spec"]

		kibanaConfigurationMaps = append(kibanaConfigurationMaps, kibanaConfigurationMap)
	}
	if err := d.Set("kibana_configuration", kibanaConfigurationMaps); err != nil {
		return err
	}
	kibanaPrivateIPWhitelistRaw := make([]interface{}, 0)
	if objectRaw["kibanaPrivateIPWhitelist"] != nil {
		kibanaPrivateIPWhitelistRaw = convert.ConvertToInterfaceArray(objectRaw["kibanaPrivateIPWhitelist"])
	}

	d.Set("kibana_private_whitelist", kibanaPrivateIPWhitelistRaw)
	kibanaIPWhitelistRaw := make([]interface{}, 0)
	if objectRaw["kibanaIPWhitelist"] != nil {
		kibanaIPWhitelistRaw = convert.ConvertToInterfaceArray(objectRaw["kibanaIPWhitelist"])
	}

	d.Set("kibana_whitelist", kibanaIPWhitelistRaw)
	masterConfigurationMaps := make([]map[string]interface{}, 0)
	masterConfigurationMap := make(map[string]interface{})
	masterConfigurationRaw := make(map[string]interface{})
	if objectRaw["masterConfiguration"] != nil {
		masterConfigurationRaw = objectRaw["masterConfiguration"].(map[string]interface{})
	}
	if len(masterConfigurationRaw) > 0 {
		masterConfigurationMap["amount"] = masterConfigurationRaw["amount"]
		masterConfigurationMap["disk"] = masterConfigurationRaw["disk"]
		masterConfigurationMap["disk_type"] = masterConfigurationRaw["diskType"]
		masterConfigurationMap["spec"] = masterConfigurationRaw["spec"]

		masterConfigurationMaps = append(masterConfigurationMaps, masterConfigurationMap)
	}
	if err := d.Set("master_configuration", masterConfigurationMaps); err != nil {
		return err
	}
	privateNetworkIpWhiteListRaw := make([]interface{}, 0)
	if objectRaw["privateNetworkIpWhiteList"] != nil {
		privateNetworkIpWhiteListRaw = convert.ConvertToInterfaceArray(objectRaw["privateNetworkIpWhiteList"])
	}

	d.Set("private_whitelist", privateNetworkIpWhiteListRaw)
	publicIpWhitelistRaw := make([]interface{}, 0)
	if objectRaw["publicIpWhitelist"] != nil {
		publicIpWhitelistRaw = convert.ConvertToInterfaceArray(objectRaw["publicIpWhitelist"])
	}

	d.Set("public_whitelist", publicIpWhitelistRaw)
	tagsMaps := objectRaw["tags"]
	d.Set("tags", tags.TagsToMap(tagsMaps))
	warmNodeConfigurationMaps := make([]map[string]interface{}, 0)
	warmNodeConfigurationMap := make(map[string]interface{})
	warmNodeConfigurationRaw := make(map[string]interface{})
	if objectRaw["warmNodeConfiguration"] != nil {
		warmNodeConfigurationRaw = objectRaw["warmNodeConfiguration"].(map[string]interface{})
	}
	if len(warmNodeConfigurationRaw) > 0 {
		warmNodeConfigurationMap["amount"] = warmNodeConfigurationRaw["amount"]
		warmNodeConfigurationMap["disk"] = warmNodeConfigurationRaw["disk"]
		warmNodeConfigurationMap["disk_encryption"] = warmNodeConfigurationRaw["diskEncryption"]
		warmNodeConfigurationMap["disk_type"] = warmNodeConfigurationRaw["diskType"]
		warmNodeConfigurationMap["spec"] = warmNodeConfigurationRaw["spec"]

		warmNodeConfigurationMaps = append(warmNodeConfigurationMaps, warmNodeConfigurationMap)
	}
	if err := d.Set("warm_node_configuration", warmNodeConfigurationMaps); err != nil {
		return err
	}

	searchNodeConfigurationMaps := make([]map[string]interface{}, 0)
	searchNodeConfigurationMap := make(map[string]interface{})
	searchNodeConfigurationRaw := make(map[string]interface{})
	if objectRaw["searchNodeConfiguration"] != nil {
		searchNodeConfigurationRaw = objectRaw["searchNodeConfiguration"].(map[string]interface{})
	}
	if len(searchNodeConfigurationRaw) > 0 {
		searchNodeConfigurationMap["amount"] = searchNodeConfigurationRaw["amount"]
		searchNodeConfigurationMap["disk"] = searchNodeConfigurationRaw["disk"]
		searchNodeConfigurationMap["disk_type"] = searchNodeConfigurationRaw["diskType"]
		searchNodeConfigurationMap["performance_level"] = searchNodeConfigurationRaw["performanceLevel"]
		searchNodeConfigurationMap["spec"] = searchNodeConfigurationRaw["spec"]

		searchNodeConfigurationMaps = append(searchNodeConfigurationMaps, searchNodeConfigurationMap)
	}
	if err := d.Set("search_node_configuration", searchNodeConfigurationMaps); err != nil {
		return err
	}
	indexNodeConfigurationMaps := make([]map[string]interface{}, 0)
	indexNodeConfigurationMap := make(map[string]interface{})
	indexNodeConfigurationRaw := make(map[string]interface{})
	if objectRaw["indexNodeConfiguration"] != nil {
		indexNodeConfigurationRaw = objectRaw["indexNodeConfiguration"].(map[string]interface{})
	}
	if len(indexNodeConfigurationRaw) > 0 {
		indexNodeConfigurationMap["amount"] = indexNodeConfigurationRaw["amount"]
		indexNodeConfigurationMap["disk"] = indexNodeConfigurationRaw["disk"]
		indexNodeConfigurationMap["disk_type"] = indexNodeConfigurationRaw["diskType"]
		indexNodeConfigurationMap["performance_level"] = indexNodeConfigurationRaw["performanceLevel"]
		indexNodeConfigurationMap["spec"] = indexNodeConfigurationRaw["spec"]

		indexNodeConfigurationMaps = append(indexNodeConfigurationMaps, indexNodeConfigurationMap)
	}
	if err := d.Set("index_node_configuration", indexNodeConfigurationMaps); err != nil {
		return err
	}

	checkValue00 := d.Get("payment_type")
	if checkValue00 == "Subscription" {
		// The refresh-path billing query shares the destroy path's transient
		// exposure: BssOpenApi answers 400 SystemBusyError and InternalError
		// envelopes under load, which the service helper's inner NeedRetry set
		// does not classify, so a busy window failed the whole refresh. Retry
		// the query within a bounded budget (the refresh has no schema
		// timeout); only an absent billing record stays tolerated as before.
		objectRaw, err = helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.DefaultReadPolicy().WithExtraCodes("SystemBusyError", "InternalError"), func() (map[string]interface{}, error) {
			return elasticsearchServiceV2.DescribeInstanceQueryAvailableInstances(d)
		})
		if err != nil && !errs.NotFoundError(err) {
			return errs.WrapError(err)
		}

		d.Set("auto_renew_duration", objectRaw["RenewalDuration"])
		d.Set("renew_status", objectRaw["RenewStatus"])
		d.Set("renewal_duration_unit", objectRaw["RenewalDurationUnit"])

	}
	checkValue00 = d.Get("arch_type")
	if checkValue00 == "public" {
		objectRaw, err = elasticsearchServiceV2.DescribeInstanceListKibanaPvlNetwork(d.Id())
		if err != nil && !errs.NotFoundError(err) {
			return errs.WrapError(err)
		}

		securityGroupsRaw, _ := jsonpath.Get("$.securityGroups", objectRaw)
		if securityGroups, ok := securityGroupsRaw.([]interface{}); ok && len(securityGroups) > 0 {
			d.Set("kibana_private_security_group_id", securityGroups[0])
		}
	}

	return nil
}

func resourceAliCloudElasticsearchInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	if !d.IsNewResource() && d.HasChange("instance_charge_type") {
		if err := updateInstanceChargeType(d, meta); err != nil {
			return errs.WrapError(err)
		}
	} else if !d.IsNewResource() && d.Get("instance_charge_type").(string) == "PrePaid" && d.HasChange("period") {
		if err := renewInstance(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("kibana_node_spec") {
		if err := updateKibanaNode(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && (d.HasChange("master_node_spec") || d.HasChange("master_node_disk_type")) {
		if err := updateMasterNode(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && (d.HasChange("client_node_spec") || d.HasChange("client_node_amount")) {
		if err := updateClientNode(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChange("data_node_amount") {
		if err := updateDataNodeAmount(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChanges("data_node_spec", "data_node_disk_size", "data_node_disk_performance_level") {
		if err := updateDataNodeSpec(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}

	if !d.IsNewResource() && d.HasChanges("warm_node_spec", "warm_node_amount", "warm_node_disk_size") {
		if err := updateWarmNode(d, meta); err != nil {
			return errs.WrapError(err)
		}
	}

	client := meta.(*client.AliyunClient)
	var request map[string]interface{}
	var response map[string]interface{}
	var header map[string]*string
	var query map[string]*string
	var body map[string]interface{}
	update := false
	d.Partial(true)

	// Move the instance to another resource group via ResourceManager.MoveResources
	// when resource_group_id changes. On create, the resource group is already set
	// via the createInstance body, so this only applies to in-place updates.
	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		moveReq := map[string]interface{}{
			"ResourceGroupId": d.Get("resource_group_id"),
			"Resources": []interface{}{
				map[string]interface{}{
					"ResourceType": "instance",
					"ResourceId":   d.Id(),
					"Service":      "elasticsearch",
					"RegionId":     client.RegionId,
				},
			},
		}
		const moveAction = "MoveResources"
		var moveResp map[string]interface{}
		moveWait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		if err := retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			var err error
			moveResp, err = client.RpcPost("ResourceManager", "2020-03-31", moveAction, nil, moveReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					moveWait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		}); err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), moveAction, errs.AlibabaCloudSdkGoERROR)
		}
		logs.AddDebug(moveAction, moveResp, moveReq)
	}

	elasticsearchServiceV2 := ElasticsearchServiceV2{client}
	objectRaw, _ := elasticsearchServiceV2.DescribeElasticsearchInstance(d.Id())

	if d.HasChange("protocol") {
		var err error
		target := d.Get("protocol").(string)

		currentStatus, err := jsonpath.Get("protocol", objectRaw)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, d.Id(), "protocol", objectRaw)
		}
		if fmt.Sprint(currentStatus) != target {
			if target == "HTTPS" {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/open-https", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == "HTTP" {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/close-https", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	initedEnableKibanaPrivateNetwork := false
	if _, ok := d.GetOkExists("enable_kibana_private_network"); ok && d.IsNewResource() {
		initedEnableKibanaPrivateNetwork = true
	}
	if initedEnableKibanaPrivateNetwork || d.HasChange("enable_kibana_private_network") {
		var err error
		target := d.Get("enable_kibana_private_network").(bool)

		currentStatus, err := jsonpath.Get("enableKibanaPrivateNetwork", objectRaw)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, d.Id(), "enableKibanaPrivateNetwork", objectRaw)
		}
		currentStatusValue, formatErr := convert.FormatBool(currentStatus)
		if formatErr != nil {
			return formatErr
		}
		if currentStatusValue != target {
			enableTriggerNetworkTrue := false
			checkValue00 := objectRaw["enableKibanaPrivateNetwork"]
			checkValue01 := objectRaw["archType"]
			if !(checkValue00 == true) && !(checkValue01 == "public") {
				enableTriggerNetworkTrue = true
			}
			if enableTriggerNetworkTrue && target == true {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/network-trigger", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				request["actionType"] = "OPEN"
				request["networkType"] = "PRIVATE"
				request["nodeType"] = "KIBANA"

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			enableTriggerNetworkFalse := false
			checkValue00 = objectRaw["enableKibanaPrivateNetwork"]
			checkValue01 = objectRaw["archType"]
			if !(checkValue00 == false) && !(checkValue01 == "public") {
				enableTriggerNetworkFalse = true
			}
			if enableTriggerNetworkFalse && target == false {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/network-trigger", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				request["networkType"] = "PRIVATE"
				request["nodeType"] = "KIBANA"
				request["actionType"] = "CLOSE"

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			enableEnableKibanaPvlNetworkTrue := false
			checkValue00 = objectRaw["archType"]
			if checkValue00 == "public" {
				enableEnableKibanaPvlNetworkTrue = true
			}
			if enableEnableKibanaPvlNetworkTrue && target == true {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/enable-kibana-private", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				if v, ok := d.GetOk("kibana_private_security_group_id"); ok {
					localData, err := jsonpath.Get("$", v)
					if err != nil {
						return errs.WrapError(err)
					}
					securityGroupsMapsArray := convert.ConvertToInterfaceArray(localData)

					request["securityGroups"] = securityGroupsMapsArray
				}

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			enableDisableKibanaPvlNetworkFalse := false
			checkValue00 = objectRaw["archType"]
			if checkValue00 == "public" {
				enableDisableKibanaPvlNetworkFalse = true
			}
			if enableDisableKibanaPvlNetworkFalse && target == false {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/disable-kibana-private", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	initedEnablePublic := false
	if _, ok := d.GetOkExists("enable_public"); ok && d.IsNewResource() {
		initedEnablePublic = true
	}
	if initedEnablePublic || d.HasChange("enable_public") {
		var err error
		target := d.Get("enable_public").(bool)

		currentStatus, err := jsonpath.Get("enablePublic", objectRaw)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, d.Id(), "enablePublic", objectRaw)
		}
		currentStatusNum, formatErr := convert.FormatBool(currentStatus)
		if formatErr != nil {
			return formatErr
		}
		if currentStatusNum != target {
			if target == true {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/network-trigger", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				request["nodeType"] = "WORKER"
				request["actionType"] = "OPEN"
				request["networkType"] = "PUBLIC"

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == false {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/network-trigger", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				request["nodeType"] = "WORKER"
				request["networkType"] = "PUBLIC"
				request["actionType"] = "CLOSE"

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	initedEnableKibanaPublicNetwork := false
	if _, ok := d.GetOkExists("enable_kibana_public_network"); ok && d.IsNewResource() {
		initedEnableKibanaPublicNetwork = true
	}
	if initedEnableKibanaPublicNetwork || d.HasChange("enable_kibana_public_network") {
		var err error
		target := d.Get("enable_kibana_public_network").(bool)

		currentStatus, err := jsonpath.Get("enableKibanaPublicNetwork", objectRaw)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, d.Id(), "enableKibanaPublicNetwork", objectRaw)
		}
		currentStatusResult, formatErr := convert.FormatBool(currentStatus)
		if formatErr != nil {
			return formatErr
		}
		if currentStatusResult != target {
			if target == true {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/network-trigger", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				request["actionType"] = "OPEN"
				request["nodeType"] = "KIBANA"
				request["networkType"] = "PUBLIC"

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
			if target == false {
				InstanceId := d.Id()
				action := fmt.Sprintf("/openapi/instances/%s/actions/network-trigger", InstanceId)
				request = make(map[string]interface{})
				query = make(map[string]*string)
				body = make(map[string]interface{})

				request["nodeType"] = "KIBANA"
				request["networkType"] = "PUBLIC"
				request["actionType"] = "CLOSE"

				body = request
				wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
				err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
					response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
					if err != nil {
						if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
				elasticsearchServiceV2 := ElasticsearchServiceV2{client}
				stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
				if _, err := stateConf.WaitForState(); err != nil {
					return errs.WrapErrorf(err, errs.IdMsg, d.Id())
				}

			}
		}
	}

	var err error
	InstanceId := d.Id()
	action := fmt.Sprintf("/openapi/instances/%s", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if !d.IsNewResource() && d.HasChange("client_node_configuration") {
		update = true
	}
	clientNodeConfiguration := make(map[string]interface{})

	if v := d.Get("client_node_configuration"); !helper.IsNil(v) || d.HasChange("client_node_configuration") {
		disk1, _ := jsonpath.Get("$[0].disk", v)
		if disk1 != nil && disk1 != "" {
			clientNodeConfiguration["disk"] = disk1
		}
		amount1, _ := jsonpath.Get("$[0].amount", v)
		if amount1 != nil && amount1 != "" {
			clientNodeConfiguration["amount"] = amount1
		}
		diskType1, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType1 != nil && diskType1 != "" {
			clientNodeConfiguration["diskType"] = diskType1
		}
		spec1, _ := jsonpath.Get("$[0].spec", v)
		if spec1 != nil && spec1 != "" {
			clientNodeConfiguration["spec"] = spec1
		}

		request["clientNodeConfiguration"] = clientNodeConfiguration
	}

	if !d.IsNewResource() && d.HasChange("data_node_configuration") {
		update = true
	}
	nodeSpec := make(map[string]interface{})

	if v := d.Get("data_node_configuration"); !helper.IsNil(v) || d.HasChange("data_node_configuration") {
		disk3, _ := jsonpath.Get("$[0].disk", v)
		if disk3 != nil && disk3 != "" {
			nodeSpec["disk"] = disk3
		}
		diskType3, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType3 != nil && diskType3 != "" {
			nodeSpec["diskType"] = diskType3
		}
		spec3, _ := jsonpath.Get("$[0].spec", v)
		if spec3 != nil && spec3 != "" {
			nodeSpec["spec"] = spec3
		}
		performanceLevel1, _ := jsonpath.Get("$[0].performance_level", v)
		if performanceLevel1 != nil && performanceLevel1 != "" {
			nodeSpec["performanceLevel"] = performanceLevel1
		}
		diskEncryption1, _ := jsonpath.Get("$[0].disk_encryption", v)
		if diskEncryption1 != nil && diskEncryption1 != "" {
			nodeSpec["diskEncryption"] = diskEncryption1
		}

		request["nodeSpec"] = nodeSpec
	}

	if !d.IsNewResource() && d.HasChange("warm_node_configuration") {
		update = true
	}
	warmNodeConfiguration := make(map[string]interface{})

	if v := d.Get("warm_node_configuration"); !helper.IsNil(v) || d.HasChange("warm_node_configuration") {
		spec5, _ := jsonpath.Get("$[0].spec", v)
		if spec5 != nil && spec5 != "" {
			warmNodeConfiguration["spec"] = spec5
		}
		amount3, _ := jsonpath.Get("$[0].amount", v)
		if amount3 != nil && amount3 != "" {
			warmNodeConfiguration["amount"] = amount3
		}
		diskEncryption3, _ := jsonpath.Get("$[0].disk_encryption", v)
		if diskEncryption3 != nil && diskEncryption3 != "" {
			warmNodeConfiguration["diskEncryption"] = diskEncryption3
		}
		diskType5, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType5 != nil && diskType5 != "" {
			warmNodeConfiguration["diskType"] = diskType5
		}
		disk5, _ := jsonpath.Get("$[0].disk", v)
		if disk5 != nil && disk5 != "" {
			warmNodeConfiguration["disk"] = disk5
		}

		request["warmNodeConfiguration"] = warmNodeConfiguration
	}

	if !d.IsNewResource() && d.HasChange("master_configuration") {
		update = true
	}
	masterConfiguration := make(map[string]interface{})

	if v := d.Get("master_configuration"); !helper.IsNil(v) || d.HasChange("master_configuration") {
		disk7, _ := jsonpath.Get("$[0].disk", v)
		if disk7 != nil && disk7 != "" {
			masterConfiguration["disk"] = disk7
		}
		amount5, _ := jsonpath.Get("$[0].amount", v)
		if amount5 != nil && amount5 != "" {
			masterConfiguration["amount"] = amount5
		}
		spec7, _ := jsonpath.Get("$[0].spec", v)
		if spec7 != nil && spec7 != "" {
			masterConfiguration["spec"] = spec7
		}
		diskType7, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType7 != nil && diskType7 != "" {
			masterConfiguration["diskType"] = diskType7
		}

		request["masterConfiguration"] = masterConfiguration
	}

	if !d.IsNewResource() && d.HasChange("data_node_configuration.0.amount") {
		update = true
	}
	if v, ok := d.GetOkExists("data_node_configuration"); ok || d.HasChange("data_node_configuration") {
		dataNodeConfigurationAmountJsonPath, err := jsonpath.Get("$[0].amount", v)
		if err == nil && dataNodeConfigurationAmountJsonPath != "" {
			request["nodeAmount"] = dataNodeConfigurationAmountJsonPath
		}
	}
	if !d.IsNewResource() && d.HasChange("kibana_configuration") {
		update = true
	}
	kibanaConfiguration := make(map[string]interface{})

	if v := d.Get("kibana_configuration"); !helper.IsNil(v) || d.HasChange("kibana_configuration") {
		disk9, _ := jsonpath.Get("$[0].disk", v)
		if disk9 != nil && disk9 != "" {
			kibanaConfiguration["disk"] = disk9
		}
		amount7, _ := jsonpath.Get("$[0].amount", v)
		if amount7 != nil && amount7 != "" {
			kibanaConfiguration["amount"] = amount7
		}
		spec9, _ := jsonpath.Get("$[0].spec", v)
		if spec9 != nil && spec9 != "" {
			kibanaConfiguration["spec"] = spec9
		}

		request["kibanaConfiguration"] = kibanaConfiguration
	}

	if !d.IsNewResource() && d.HasChange("search_node_configuration") {
		update = true
	}
	searchNodeConfiguration := make(map[string]interface{})

	if v := d.Get("search_node_configuration"); !helper.IsNil(v) || d.HasChange("search_node_configuration") {
		amount9, _ := jsonpath.Get("$[0].amount", v)
		if amount9 != nil && amount9 != "" {
			searchNodeConfiguration["amount"] = amount9
		}
		disk11, _ := jsonpath.Get("$[0].disk", v)
		if disk11 != nil && disk11 != "" {
			searchNodeConfiguration["disk"] = disk11
		}
		diskType9, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType9 != nil && diskType9 != "" {
			searchNodeConfiguration["diskType"] = diskType9
		}
		performanceLevel3, _ := jsonpath.Get("$[0].performance_level", v)
		if performanceLevel3 != nil && performanceLevel3 != "" {
			searchNodeConfiguration["performanceLevel"] = performanceLevel3
		}
		spec11, _ := jsonpath.Get("$[0].spec", v)
		if spec11 != nil && spec11 != "" {
			searchNodeConfiguration["spec"] = spec11
		}

		request["searchNodeConfiguration"] = searchNodeConfiguration
	}

	if !d.IsNewResource() && d.HasChange("index_node_configuration") {
		update = true
	}
	indexNodeConfiguration := make(map[string]interface{})

	if v := d.Get("index_node_configuration"); !helper.IsNil(v) || d.HasChange("index_node_configuration") {
		amount11, _ := jsonpath.Get("$[0].amount", v)
		if amount11 != nil && amount11 != "" {
			indexNodeConfiguration["amount"] = amount11
		}
		disk13, _ := jsonpath.Get("$[0].disk", v)
		if disk13 != nil && disk13 != "" {
			indexNodeConfiguration["disk"] = disk13
		}
		diskType11, _ := jsonpath.Get("$[0].disk_type", v)
		if diskType11 != nil && diskType11 != "" {
			indexNodeConfiguration["diskType"] = diskType11
		}
		performanceLevel4, _ := jsonpath.Get("$[0].performance_level", v)
		if performanceLevel4 != nil && performanceLevel4 != "" {
			indexNodeConfiguration["performanceLevel"] = performanceLevel4
		}
		spec13, _ := jsonpath.Get("$[0].spec", v)
		if spec13 != nil && spec13 != "" {
			indexNodeConfiguration["spec"] = spec13
		}

		request["indexNodeConfiguration"] = indexNodeConfiguration
	}

	if v, ok := d.GetOkExists("force"); ok {
		query["force"] = helper.StringPointer(strconv.FormatBool(v.(bool)))
	}

	if v, ok := d.GetOk("order_action_type"); ok {
		query["orderActionType"] = helper.StringPointer(v.(string))
	}

	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPut("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"TheSpecNotEnoughInDetail", "ConcurrencyUpdateInstanceConflict", "InstanceDuplicateScheduledTask", "ServiceUnavailable", "InternalServerError", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{"inactive"}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/description", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if !d.IsNewResource() && d.HasChange("description") {
		update = true
	}
	if v, ok := d.GetOk("description"); ok || d.HasChange("description") {
		request["description"] = v
	}

	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ServiceUnavaliable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 10*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/admin-pwd", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	password := d.Get("password").(string)
	if woValue, err := helper.GetWriteOnlyValue(d, cty.GetAttrPath("password_wo"), cty.String); err != nil {
		return errs.WrapError(err)
	} else if !woValue.IsNull() && woValue.AsString() != "" {
		password = woValue.AsString()
	}
	kmsPassword := d.Get("kms_encrypted_password").(string)
	if !d.IsNewResource() {
		if d.HasChange("password") && d.Get("password").(string) != "" {
			update = true
		}
		if d.HasChange("kms_encrypted_password") && kmsPassword != "" {
			update = true
		}
		if d.HasChange("password_wo_version") && d.Get("password_wo_version").(int) != 0 {
			update = true
		}
	}
	if update {
		if password == "" && kmsPassword == "" {
			return errs.WrapError(errs.Error("One of the 'password' and 'kms_encrypted_password' should be set."))
		}
		if password != "" {
			request["esAdminPassword"] = password
		} else {
			decryptResp, err := kmsDecrypt(client, kmsPassword, d.Get("kms_encryption_context").(map[string]interface{}))
			if err != nil {
				return errs.WrapError(err)
			}
			request["esAdminPassword"] = decryptResp
		}
		body = request
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/actions/convert-pay-type", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if !d.IsNewResource() && d.HasChange("payment_type") {
		update = true
	}
	if v, ok := d.GetOk("payment_type"); ok || d.HasChange("payment_type") {
		request["paymentType"] = convertElasticsearchInstancepaymentTypeRequest(v.(string))
	}
	if request["paymentType"] == convertElasticsearchInstancepaymentTypeRequest("Subscription") {
		if v := d.Get("period"); v.(int) > 0 {
			paymentInfo := make(map[string]interface{})
			if d.Get("period").(int) >= 12 {
				paymentInfo["duration"] = d.Get("period").(int) / 12
				paymentInfo["pricingCycle"] = "Year"
			} else {
				paymentInfo["duration"] = d.Get("period").(int)
				paymentInfo["pricingCycle"] = "Month"
			}
			request["paymentInfo"] = paymentInfo
		}
	}

	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ServiceUnavailable"}) || helper.NeedRetry(err) {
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("payment_type"))}, d.Timeout(schema.TimeoutUpdate), 2*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "paymentType", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/instance-settings", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if v, ok := d.GetOk("update_strategy"); ok {
		query["updateStrategy"] = helper.StringPointer(v.(string))
	}

	if v, ok := d.GetOkExists("force"); ok {
		query["force"] = helper.StringPointer(strconv.FormatBool(v.(bool)))
	}

	if d.HasChange("setting_config") {
		update = true
	}
	if v, ok := d.GetOk("setting_config"); ok || d.HasChange("setting_config") {
		request["esConfig"] = v
	}

	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ConcurrencyUpdateInstanceConflict", "InstanceDuplicateScheduledTask", "ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)
		if err != nil && !errs.IsExpectedErrors(err, []string{"MustChangeOneResource", "CssCheckUpdowngradeError"}) {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 30*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	objectRaw, _ = elasticsearchServiceV2.DescribeElasticsearchInstance(d.Id())
	enableModifyWhiteIps3 := false
	checkValue00 := objectRaw["enablePublic"]
	if checkValue00 == true {
		enableModifyWhiteIps3 = true
	}
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/actions/modify-white-ips", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	request["nodeType"] = "WORKER"
	request["modifyMode"] = "Cover"
	if d.HasChange("public_whitelist") {
		update = true
	}
	if v, ok := d.GetOk("public_whitelist"); ok || d.HasChange("public_whitelist") {
		whiteIpListMapsArray := convert.ConvertToInterfaceArray(v)

		request["whiteIpList"] = whiteIpListMapsArray
	}

	request["networkType"] = "PUBLIC"

	body = request
	if update && enableModifyWhiteIps3 {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/actions/modify-white-ips", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	request["nodeType"] = "WORKER"
	request["modifyMode"] = "Cover"
	if d.HasChange("private_whitelist") {
		update = true
	}
	if v, ok := d.GetOk("private_whitelist"); ok || d.HasChange("private_whitelist") {
		whiteIpListMapsArray := convert.ConvertToInterfaceArray(v)

		request["whiteIpList"] = whiteIpListMapsArray
	}

	request["networkType"] = "PRIVATE"

	body = request
	if update {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	objectRaw, _ = elasticsearchServiceV2.DescribeElasticsearchInstance(d.Id())
	enableModifyWhiteIps4 := false
	checkValue00 = objectRaw["enableKibanaPublicNetwork"]
	if checkValue00 == true {
		enableModifyWhiteIps4 = true
	}
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/actions/modify-white-ips", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	request["modifyMode"] = "Cover"
	request["nodeType"] = "KIBANA"
	request["networkType"] = "PUBLIC"
	if d.HasChange("kibana_whitelist") {
		update = true
	}
	if v, ok := d.GetOk("kibana_whitelist"); ok || d.HasChange("kibana_whitelist") {
		whiteIpListMapsArray := convert.ConvertToInterfaceArray(v)

		request["whiteIpList"] = whiteIpListMapsArray
	}

	body = request
	if update && enableModifyWhiteIps4 {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	objectRaw, _ = elasticsearchServiceV2.DescribeElasticsearchInstance(d.Id())
	enableModifyWhiteIps5 := false
	checkValue00 = objectRaw["enableKibanaPrivateNetwork"]
	if checkValue00 == true {
		enableModifyWhiteIps5 = true
	}
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/actions/modify-white-ips", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	request["modifyMode"] = "Cover"
	request["networkType"] = "PRIVATE"
	request["nodeType"] = "KIBANA"
	if d.HasChange("kibana_private_whitelist") {
		update = true
	}
	if v, ok := d.GetOk("kibana_private_whitelist"); ok || d.HasChange("kibana_private_whitelist") {
		whiteIpListMapsArray := convert.ConvertToInterfaceArray(v)

		request["whiteIpList"] = whiteIpListMapsArray
	}

	body = request
	if update && enableModifyWhiteIps5 {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ServiceUnavailable", "InstanceStatusNotSupportCurrentAction"}) || helper.NeedRetry(err) {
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 3*time.Minute, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}
	update = false
	objectRaw, _ = elasticsearchServiceV2.DescribeElasticsearchInstance(d.Id())
	enableUpdateKibanaPvlNetwork1 := false
	checkValue00 = objectRaw["archType"]
	checkValue01 := objectRaw["enableKibanaPrivateNetwork"]
	if (checkValue00 == "public") && (checkValue01 == true) {
		enableUpdateKibanaPvlNetwork1 = true
	}
	InstanceId = d.Id()
	action = fmt.Sprintf("/openapi/instances/%s/actions/update-kibana-private", InstanceId)
	request = make(map[string]interface{})
	query = make(map[string]*string)
	body = make(map[string]interface{})

	if d.HasChange("kibana_private_security_group_id") {
		update = true
	}
	if v, ok := d.GetOk("kibana_private_security_group_id"); ok || d.HasChange("kibana_private_security_group_id") {
		localData, err := jsonpath.Get("$", v)
		if err != nil {
			return errs.WrapError(err)
		}
		securityGroupsMapsArray := convert.ConvertToInterfaceArray(localData)

		request["securityGroups"] = securityGroupsMapsArray
	}

	body = request
	if update && enableUpdateKibanaPvlNetwork1 {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RoaPost("elasticsearch", "2017-06-13", action, query, header, body, true)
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
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		stateConf := helper.BuildStateConf([]string{}, []string{"active"}, d.Timeout(schema.TimeoutUpdate), 60*time.Second, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(d.Id(), "status", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	update = false
	enableSetRenewal1 := false
	objectRaw, _ = elasticsearchServiceV2.DescribeElasticsearchInstance(d.Id())
	checkValue00 = convertElasticsearchInstanceResultpaymentTypeResponse(objectRaw["paymentType"])
	if checkValue00 == "Subscription" {
		enableSetRenewal1 = true
	}
	action = "SetRenewal"
	request = make(map[string]interface{})
	request["InstanceIDs"] = d.Id()

	request["ProductCode"] = "elasticsearch"
	request["ProductType"] = "elasticsearchpre"

	if d.HasChange("auto_renew_duration") {
		update = true
	}
	if v, ok := d.GetOkExists("auto_renew_duration"); ok {
		request["RenewalPeriod"] = v
	}

	if d.HasChange("renewal_duration_unit") {
		update = true
	}
	if v, ok := d.GetOk("renewal_duration_unit"); ok {
		request["RenewalPeriodUnit"] = v
	}

	if d.HasChange("renew_status") {
		update = true
	}
	if v, ok := d.GetOk("renew_status"); ok {
		request["RenewalStatus"] = v
	}

	var endpoint string

	if client.IsInternationalAccount() {
		request["ProductType"] = "elasticsearchpre_intl"
	}

	if update && enableSetRenewal1 {
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(d.Timeout(schema.TimeoutUpdate), func() *retry.RetryError {
			response, err = client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, true, endpoint)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				if !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
					request["ProductType"] = "elasticsearchpre_intl"
					endpoint = config.BssOpenAPIEndpointInternational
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

	if d.HasChange("tags") {
		elasticsearchServiceV2 := ElasticsearchServiceV2{client}
		if err := elasticsearchServiceV2.SetResourceTags(d, "INSTANCE"); err != nil {
			return errs.WrapError(err)
		}
	}
	d.Partial(false)
	return resourceAliCloudElasticsearchInstanceRead(d, meta)
}

func resourceAliCloudElasticsearchInstanceDelete(d *schema.ResourceData, meta interface{}) error {

	client := meta.(*client.AliyunClient)
	instanceId := d.Id()
	elasticsearchServiceV2 := ElasticsearchServiceV2{client}
	deadline := time.Now().Add(d.Timeout(schema.TimeoutDelete))

	// Read the billing method from the cloud instead of trusting the local
	// state: Elasticsearch DeleteInstance does not release unexpired
	// Subscription instances, so those must be refunded through BssOpenApi
	// RefundInstance. Expired Subscription and pay-as-you-go instances can be
	// released through DeleteInstance. Reading the billing method also keeps
	// old states that predate payment_type on the correct branch.
	paymentType := ""
	instance, err := elasticsearchServiceV2.DescribeElasticsearchInstance(instanceId)
	if err != nil {
		if errs.NotFoundError(err) {
			return nil
		}
		// Only a transient Describe failure may fall back to the billing method
		// recorded in the state: DescribeElasticsearchInstance already retried
		// transient classes for its inner window, so an error that is still not
		// transient (a permission or parameter rejection, for example) is a
		// definitive failure and must reach the user instead of coexisting with
		// a fallback that might release by the wrong billing method.
		if !elasticsearchDescribeErrorIsTransient(err) {
			return errs.WrapError(err)
		}
		paymentType = elasticsearchPaymentTypeFromState(d)
		if paymentType == "" {
			return errs.WrapError(err)
		}
		log.Printf("[WARN] Cannot describe Elasticsearch instance %s, falling back to payment type %q from the local state: %s", instanceId, paymentType, err)
	} else {
		paymentType = fmt.Sprint(convertElasticsearchInstanceResultpaymentTypeResponse(instance["paymentType"]))
	}

	// Keep the transient and conflict code coverage of the previous release
	// path. InstanceNotFound never reaches the retry policy because the call
	// treats it as an already-released success.
	payAsYouGoPolicy := helper.DefaultWritePolicy().WithExtraCodes("TokenPreviousRequestProcessError", "InstanceActivating", "ServiceUnavailable", "InternalServerError", "InstanceNotFound")

	// A refund response that only reports the release is already in progress is
	// kept so the release wait can report it if the instance never disappears.
	var pendingRefund error

	switch paymentType {
	case "Subscription":
		waitForRelease, refundNote, err := releaseElasticsearchSubscriptionInstance(d, client, instanceId, elasticsearchServiceV2, deadline, payAsYouGoPolicy)
		if err != nil {
			return err
		}
		if !waitForRelease {
			// An expired prepaid instance was released through DeleteInstance,
			// which keeps the protected window and the instance in the list.
			return nil
		}
		pendingRefund = refundNote
	case "PayAsYouGo":
		return deleteElasticsearchPayAsYouGoInstance(client, instanceId, deadline, payAsYouGoPolicy)
	default:
		// DeleteInstance or RefundInstance for an instance of an unknown billing
		// method could release the wrong resource or report a misleading error,
		// so refuse to guess instead of attempting either path.
		return fmt.Errorf("cannot destroy Elasticsearch instance %s: the billing method could not be determined from the instance or the local state", instanceId)
	}

	// RefundInstance releases asynchronously even with ImmediatelyRelease=1, so
	// wait until the instance is actually gone before clearing the state;
	// otherwise destroy could report success while the instance still exists.
	// The remaining delete budget is shared with the release calls above.
	remaining, err := elasticsearchDeleteRemaining(deadline)
	if err != nil {
		if pendingRefund != nil {
			return fmt.Errorf("cannot destroy Elasticsearch instance %s: %w (last BSS refund response: %v)", instanceId, err, pendingRefund)
		}
		return fmt.Errorf("cannot destroy Elasticsearch instance %s: %w", instanceId, err)
	}
	// retry.StateChangeConf starts the timeout and delay timers together, so a
	// delay longer than the remaining budget would time out before the first
	// refresh; scale the delay down and refresh immediately when it is tiny.
	delay := 10 * time.Second
	if remaining < 4*delay {
		delay = remaining / 4
	}
	if delay < 100*time.Millisecond {
		delay = 0
	}
	stateConf := helper.BuildStateConf([]string{}, []string{""}, remaining, delay, elasticsearchReleaseWaitRefreshFunc(instanceId, elasticsearchServiceV2.ElasticsearchInstanceStateRefreshFunc(instanceId, "status", []string{})))
	if _, err := stateConf.WaitForStateContext(context.Background()); err != nil {
		if pendingRefund != nil {
			return fmt.Errorf("cannot confirm the release of Elasticsearch instance %s: %v (last BSS refund response: %v)", instanceId, err, pendingRefund)
		}
		return errs.WrapErrorf(err, errs.IdMsg, instanceId)
	}

	return nil
}

// elasticsearchDescribeErrorIsTransient reports whether a DescribeElasticsearchInstance
// failure the delete path may fall back from is transient. The service helper
// wraps the final API error in an errs.ComplexError, and an exhausted inner
// retry window ends in a retry.TimeoutError whose LastError is that final API
// error, so both wrapper layers are unwrapped before classification:
// helper.ClassifyRetryError matches the SDK error types, not the wrappers
// around them. Throttling, transient infrastructure and server 5xx classes
// cover ServiceUnavailable and the other transient fault shapes.
func elasticsearchDescribeErrorIsTransient(err error) bool {
	for probe := err; probe != nil; {
		switch class := helper.ClassifyRetryError(probe, nil); class {
		case helper.RetryClassThrottling, helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
			return true
		}
		switch e := probe.(type) {
		case *errs.ComplexError:
			probe = e.Cause
		case *retry.TimeoutError:
			probe = e.LastError
		default:
			return false
		}
	}
	return false
}

// elasticsearchReleaseWaitStateDescribeUnavailable is a pseudo state for the
// Subscription release wait: it is never the target state ("") and the wait
// carries no Pending list, so the SDK waiter keeps polling while Describe is
// transiently unavailable instead of failing the destroy.
const elasticsearchReleaseWaitStateDescribeUnavailable = "describe-unavailable"

// elasticsearchReleaseWaitRefreshFunc wraps the Subscription release-wait
// refresh so a transient DescribeElasticsearchInstance failure keeps the waiter
// polling instead of failing the destroy immediately. SDK retry.StateChangeConf
// terminates the whole wait on the first refresh error, while a non-nil result
// in a state outside Target with no Pending list just continues polling until
// the timeout, so transient errors are converted into a placeholder result with
// the pseudo state above; definitive errors are passed through unchanged so
// they still fail the destroy without waiting out the budget.
func elasticsearchReleaseWaitRefreshFunc(instanceId string, refresh retry.StateRefreshFunc) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		result, state, err := refresh()
		if err == nil {
			return result, state, nil
		}
		if elasticsearchDescribeErrorIsTransient(err) {
			// instanceId is only a non-nil placeholder; the pseudo state makes
			// the waiter poll on and resets its not-found counter.
			return instanceId, elasticsearchReleaseWaitStateDescribeUnavailable, nil
		}
		return result, state, err
	}
}

// elasticsearchPaymentTypeFromState returns the billing method recorded in the
// local state, used when the instance cannot be described before destroy.
func elasticsearchPaymentTypeFromState(d *schema.ResourceData) string {
	if v, ok := d.GetOk("payment_type"); ok {
		if paymentType := fmt.Sprint(v); paymentType == "Subscription" || paymentType == "PayAsYouGo" {
			return paymentType
		}
	}
	switch fmt.Sprint(d.Get("instance_charge_type")) {
	case "PrePaid":
		return "Subscription"
	case "PostPaid":
		return "PayAsYouGo"
	}
	return ""
}

// releaseElasticsearchSubscriptionInstance releases a Subscription (prepaid)
// Elasticsearch instance. Unexpired instances are refunded through BssOpenApi
// RefundInstance; expired ones are released directly, which is the documented
// release path for expired prepaid instances. It reports whether a refund was
// requested, because only an asynchronous refund needs the release wait.
func releaseElasticsearchSubscriptionInstance(d *schema.ResourceData, client *client.AliyunClient, instanceId string, elasticsearchServiceV2 ElasticsearchServiceV2, deadline time.Time, payAsYouGoPolicy helper.RetryPolicy) (waitForRelease bool, pendingRefund error, err error) {
	productType := "elasticsearchpre"
	if client.IsInternationalAccount() {
		productType = "elasticsearchpre_intl"
	}

	// QueryAvailableInstances reports the authoritative subscription status and
	// the commodity ProductType, so an expired instance is released directly
	// instead of being refunded. The query is the only branch input, so any
	// failure other than an absent billing record rejects the destroy instead
	// of routing the instance to a release path that does not apply to it.
	// BssOpenApi answers 400 SystemBusyError and InternalError envelopes under
	// load, which the service helper's inner NeedRetry set does not classify,
	// so the delete path retries the query itself within the remaining delete
	// budget.
	remaining, err := elasticsearchDeleteRemaining(deadline)
	if err != nil {
		return false, nil, fmt.Errorf("cannot destroy Elasticsearch instance %s: %w", instanceId, err)
	}
	billing, err := helper.RetryWithPolicy(context.Background(), remaining, helper.DefaultReadPolicy().WithExtraCodes("SystemBusyError", "InternalError"), func() (map[string]interface{}, error) {
		return elasticsearchServiceV2.DescribeInstanceQueryAvailableInstances(d)
	})
	if err != nil {
		if !errs.NotFoundError(err) {
			return false, nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, "QueryAvailableInstances", errs.AlibabaCloudSdkGoERROR)
		}
		// The instance exists (already confirmed by Describe) but the first
		// query reported an empty InstanceList: QueryAvailableInstances never
		// answers 404, so the empty list is the only "not found" source and it
		// is synthesized into a NotFound error. Before accepting the empty list
		// as an already-released subscription, re-query it within a bounded
		// window so BSS view lag does not skip the refund branch; the re-query
		// budget is kept small so the release keeps most of the delete budget.
		if billing, err = elasticsearchRequerySubscriptionBilling(d, elasticsearchServiceV2, deadline); err != nil {
			if errs.NotFoundError(err) || errors.Is(err, errElasticsearchBillingRequeryExhausted) {
				// Still empty after the bounded re-query — or the window ran
				// out while every answer was still retryable, so the absence
				// the first query established was never contradicted: the
				// subscription was already released or is being released.
				// Wait for the instance to disappear like the already-refunded
				// branch does instead of failing on the budget boundary; a
				// definitive query rejection still fails the destroy below.
				return true, nil, nil
			}
			return false, nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, "QueryAvailableInstances", errs.AlibabaCloudSdkGoERROR)
		}
	}
	if v, ok := billing["ProductType"].(string); ok && v != "" {
		productType = v
	}
	if v, ok := billing["Status"].(string); ok && v == "Expired" {
		log.Printf("[INFO] Elasticsearch instance %s is an expired Subscription instance, releasing it directly", instanceId)
		if err := deleteElasticsearchPayAsYouGoInstance(client, instanceId, deadline, payAsYouGoPolicy); err != nil {
			if errs.IsExpectedErrors(err, []string{"ReleasePrepaidInstancePermissionDenied"}) {
				// DeleteInstance's release guard only accepts pay-as-you-go
				// instances; a prepaid instance rejected by that guard is a
				// definitive rejection, not an in-progress conflict the wait
				// could resolve. Report it immediately, with the console
				// release as recovery guidance, instead of consuming the rest
				// of the delete budget on retries.
				return false, nil, fmt.Errorf("cannot destroy the expired Elasticsearch Subscription instance %s: the release API rejected releasing the prepaid instance (ReleasePrepaidInstancePermissionDenied). Release the instance in the console, or contact support, then run destroy again: %w", instanceId, err)
			}
			return false, nil, err
		}
		return false, nil, nil
	}

	pendingRefund, err = refundElasticsearchSubscriptionInstance(client, instanceId, productType, deadline)
	return true, pendingRefund, err
}

// elasticsearchBillingRequeryBudget bounds how long the delete path re-queries
// an empty subscription billing record before accepting it as evidence of an
// already-released subscription. elasticsearchBillingRequeryBackoff spaces the
// re-query attempts; both are test-overridable.
var (
	elasticsearchBillingRequeryBudget  = 30 * time.Second
	elasticsearchBillingRequeryBackoff = 3 * time.Second
)

// SetElasticsearchBillingRequeryForTest overrides the empty-billing-record
// re-query budget and backoff, returning a restore function. Unit tests use it
// to exercise the re-query without waiting the production values.
func SetElasticsearchBillingRequeryForTest(budget, backoff time.Duration) func() {
	prevBudget, prevBackoff := elasticsearchBillingRequeryBudget, elasticsearchBillingRequeryBackoff
	elasticsearchBillingRequeryBudget, elasticsearchBillingRequeryBackoff = budget, backoff
	return func() {
		elasticsearchBillingRequeryBudget, elasticsearchBillingRequeryBackoff = prevBudget, prevBackoff
	}
}

// errElasticsearchBillingRequeryExhausted reports that the empty-billing-record
// re-query window ended without a definitive answer: every answer inside the
// window was still retryable (an empty list or a transient BSS envelope) when
// the bounded budget — or the delete deadline that budget is clamped to — ran
// out. The first query already established the record was absent, so the
// destroy treats this like the still-empty case and waits for the release
// instead of failing on the budget boundary; a definitive query rejection is
// returned unchanged.
var errElasticsearchBillingRequeryExhausted = errors.New("the empty billing-record re-query window was exhausted")

// elasticsearchRequerySubscriptionBilling re-queries the subscription billing
// record after a first query reported an empty InstanceList (synthesized as a
// NotFound by the service helper). The re-query covers the same transient BSS
// envelopes (400 SystemBusyError and InternalError) as the first query, so a
// busy window during the re-query is retried instead of failing the destroy;
// only a non-transient rejection that persists inside the bounded window fails
// it. The window's budget is clamped to the delete deadline itself — entering
// the re-query with the deadline already passed reports budget exhaustion
// instead of restarting a full re-query budget that outruns the destroy
// deadline. The last attempt's result is returned so the caller can
// distinguish a record that appeared from an actually empty result; a window
// that ran out while answers were still retryable returns
// errElasticsearchBillingRequeryExhausted.
func elasticsearchRequerySubscriptionBilling(d *schema.ResourceData, elasticsearchServiceV2 ElasticsearchServiceV2, deadline time.Time) (map[string]interface{}, error) {
	budget := elasticsearchBillingRequeryBudget
	if remaining := time.Until(deadline); remaining < budget {
		budget = remaining
	}
	if budget <= 0 {
		return nil, errElasticsearchBillingRequeryExhausted
	}
	policy := helper.DefaultReadPolicy().WithExtraCodes("SystemBusyError", "InternalError").WithExtraRetryable(func(err error) bool {
		return errs.NotFoundError(err)
	})
	policy.InitialBackoff = elasticsearchBillingRequeryBackoff
	policy.BackoffStep = elasticsearchBillingRequeryBackoff
	policy.MaxBackoff = elasticsearchBillingRequeryBackoff
	billing, err := helper.RetryWithPolicy(context.Background(), budget, policy, func() (map[string]interface{}, error) {
		return elasticsearchServiceV2.DescribeInstanceQueryAvailableInstances(d)
	})
	if err == nil || errs.NotFoundError(err) {
		return billing, err
	}
	if elasticsearchBillingRequeryEndedRetryable(err, policy) {
		return billing, errElasticsearchBillingRequeryExhausted
	}
	return billing, err
}

// elasticsearchBillingRequeryEndedRetryable reports whether the re-query
// stopped while every answer inside the window was still retryable — the
// bounded budget (clamped to the delete deadline) ran out, or a retry class
// exhausted its retries — rather than the query being definitively rejected.
// RetryWithPolicy only surfaces a retryable-class error when it stopped for a
// budget reason, and the raw context deadline when the window ended mid-call;
// both mean the record's absence could not be re-confirmed, not that BSS
// rejected the query. The service helper wraps the final API error in an
// errs.ComplexError and an exhausted inner retry window ends in a
// retry.TimeoutError, so both wrapper layers are unwrapped before
// classification, like the delete path's Describe fallback does.
func elasticsearchBillingRequeryEndedRetryable(err error, policy helper.RetryPolicy) bool {
	for probe := err; probe != nil; {
		if errors.Is(probe, context.DeadlineExceeded) {
			return true
		}
		if helper.ClassifyRetryError(probe, policy.ExtraRetryable) != helper.RetryClassNonRetryable {
			return true
		}
		switch e := probe.(type) {
		case *errs.ComplexError:
			probe = e.Cause
		case *retry.TimeoutError:
			probe = e.LastError
		default:
			return false
		}
	}
	return false
}

// elasticsearchRefundIntlEndpoint is the international BSS endpoint the
// NotApplicable refund fallback retries against. Production always uses the
// shared constant; the variable form lets unit tests pin the fallback request
// to their mock server, because an explicit endpoint bypasses the endpoint
// cache the mock is pinned in.
var elasticsearchRefundIntlEndpoint = config.BssOpenAPIEndpointInternational

// SetElasticsearchRefundIntlEndpointForTest pins the NotApplicable refund
// fallback endpoint, returning a restore function. Unit tests use it to
// observe the international retry against their mock server.
func SetElasticsearchRefundIntlEndpointForTest(endpoint string) func() {
	prev := elasticsearchRefundIntlEndpoint
	elasticsearchRefundIntlEndpoint = endpoint
	return func() {
		elasticsearchRefundIntlEndpoint = prev
	}
}

// refundElasticsearchSubscriptionInstance releases an unexpired Subscription
// instance by refunding it through BssOpenApi RefundInstance. Responses that
// mean the release was already requested (already refunded or released) are
// returned as pendingRefund and confirmed by the caller's release wait; a
// billing state that does not allow a refund (ResourceStatusError) is a
// terminal rejection that fails the destroy immediately.
func refundElasticsearchSubscriptionInstance(client *client.AliyunClient, instanceId, productType string, deadline time.Time) (pendingRefund error, err error) {
	action := "RefundInstance"
	query := make(map[string]interface{})
	request := make(map[string]interface{})
	request["InstanceId"] = instanceId
	request["ClientToken"] = helper.BuildClientToken(action)
	request["ImmediatelyRelease"] = "1"
	request["ProductCode"] = "elasticsearch"
	request["ProductType"] = productType
	var (
		response map[string]interface{}
		endpoint string
	)

	// RefundInstance is idempotent through ClientToken; InternalError and the
	// 400 SystemBusyError envelope BSS answers under load are transient server
	// faults that must be retried within the delete budget.
	policy := helper.DefaultWritePolicy().WithExtraCodes("InternalError", "SystemBusyError")
	call := func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, query, request, false, endpoint)
	}

	remaining, err := elasticsearchDeleteRemaining(deadline)
	if err != nil {
		return nil, fmt.Errorf("cannot destroy Elasticsearch instance %s: %w", instanceId, err)
	}
	response, err = helper.RetryWithPolicy(context.Background(), remaining, policy, call)
	if err != nil && !client.IsInternationalAccount() && errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
		// International prepaid commodities may live on the international BSS
		// endpoint; mirror the SetRenewal fallback pattern.
		request["ProductType"] = "elasticsearchpre_intl"
		endpoint = elasticsearchRefundIntlEndpoint
		if remaining, err = elasticsearchDeleteRemaining(deadline); err != nil {
			return nil, fmt.Errorf("cannot destroy Elasticsearch instance %s: %w", instanceId, err)
		}
		response, err = helper.RetryWithPolicy(context.Background(), remaining, policy, call)
	}
	logs.AddDebug(action, response, request)

	if err != nil {
		// ExistRefundingOrderError reports an invalid instance ID: the instance
		// may have expired, been refunded or been released. ResourceNotExists
		// means the commodity resource is already gone. These two responses are
		// handed back to the caller, which keeps waiting for the release and
		// reports the response if the instance never disappears.
		// ResourceStatusError is a terminal domain business_guard rejection
		// (the billing state does not allow a refund), like ExistUnPaidOrderError:
		// it fails the destroy immediately with the original code and keeps the
		// state, instead of spending the whole release wait on a rejection that
		// cannot resolve by waiting. None of these may trigger a DeleteInstance
		// call for an unexpired Subscription instance. Expired Subscription and
		// pay-as-you-go instances use that API directly. Any other rejection is
		// returned to the user.
		if errs.IsExpectedErrors(err, []string{"ResourceNotExists", "ExistRefundingOrderError"}) {
			return err, nil
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("cannot destroy Elasticsearch instance %s: %w", instanceId, err)
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil, nil
}

// deleteElasticsearchPayAsYouGoInstance releases a pay-as-you-go or expired
// prepaid instance through the Elasticsearch delete API with the API default
// deleteType (protective), which keeps the recoverable release window the
// previous implementation had. In-progress conflicts are retried within the
// delete budget.
func deleteElasticsearchPayAsYouGoInstance(client *client.AliyunClient, instanceId string, deadline time.Time, policy helper.RetryPolicy) error {
	action := fmt.Sprintf("/openapi/instances/%s", instanceId)

	remaining, err := elasticsearchDeleteRemaining(deadline)
	if err != nil {
		return fmt.Errorf("cannot destroy Elasticsearch instance %s: %w", instanceId, err)
	}
	// Keep the API default deleteType (protective) so destroy keeps the
	// recoverable release window that the previous implementation had.
	response, err := helper.RetryWithPolicy(context.Background(), remaining, policy, func() (map[string]interface{}, error) {
		response, callErr := client.RoaDelete("elasticsearch", "2017-06-13", action, nil, nil, nil, false)
		if callErr != nil && (errs.IsExpectedErrors(callErr, []string{"InstanceNotFound"}) || errs.NotFoundError(callErr)) {
			return response, nil
		}
		return response, callErr
	})
	logs.AddDebug(action, response, nil)

	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InstanceNotFound"}) || errs.NotFoundError(err) {
			return nil
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("cannot destroy Elasticsearch instance %s: %w", instanceId, err)
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
	}

	return nil
}

// elasticsearchDeleteRemaining returns the time left in the single delete
// budget shared by the release call, its fallback and the release wait.
func elasticsearchDeleteRemaining(deadline time.Time) (time.Duration, error) {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return 0, fmt.Errorf("delete timeout exceeded before the instance was released")
	}
	return remaining, nil
}

func convertElasticsearchInstanceResultpaymentTypeResponse(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "postpaid":
		return "PayAsYouGo"
	case "prepaid":
		return "Subscription"
	}
	return source
}

func convertElasticsearchInstancepaymentTypeRequest(source interface{}) interface{} {
	source = fmt.Sprint(source)
	switch source {
	case "Subscription":
		return "prepaid"
	case "PayAsYouGo":
		return "postpaid"
	}
	return source
}
