package alikafka

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/bssopenapi"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/tags"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/validators"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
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
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(120 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"deploy_type": {
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validators.IntInSlice([]int{4, 5}),
			},
			"disk_type": {
				Type:     schema.TypeInt,
				Optional: true,
				ForceNew: true,
			},
			"disk_size": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"instance_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"alikafka", "alikafka_serverless", "alikafka_confluent"}, false),
			},
			"partition_num": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"topic_quota": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					o, _ := strconv.Atoi(old)
					partitionNum := d.Get("partition_num").(int)
					if o > 0 {
						return o-1000 == partitionNum
					}
					return false
				},
				Deprecated: "Attribute `topic_quota` has been deprecated since 1.194.0 and it will be removed in the next future. Using new attribute `partition_num` instead.",
			},
			"io_max": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"io_max_spec": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"name": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringLenBetween(3, 64),
			},
			"paid_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validators.StringInSlice([]string{string(common.PrePaid), string(common.PostPaid)}, false),
				Default:      PostPaid,
			},
			"force_delete": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Used to forcibly delete a 'PrePaid' instance. When set to true, the instance is unsubscribed before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a 'PrePaid' instance.",
			},
			"spec_type": {
				Type:     schema.TypeString,
				Optional: true,
				Default:  "normal",
			},
			"eip_max": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return d.Get("deploy_type").(int) == 5
				},
			},
			"resource_group_id": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"security_group": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"service_version": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"config": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				ValidateFunc:     validation.StringIsJSON,
				DiffSuppressFunc: alikafkaInstanceConfigDiffSuppressFunc,
			},
			"kms_key_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
			},
			"vpc_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"vswitch_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"zone_id": {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
			},
			"enable_auto_group": {
				Type:     schema.TypeBool,
				Optional: true,
			},
			"enable_auto_topic": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validators.StringInSlice([]string{"enable", "disable"}, false),
			},
			"default_topic_partition_num": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"password": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"vswitch_ids": {
				Type:     schema.TypeList,
				Optional: true,
				ForceNew: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"selected_zones": {
				Type:     schema.TypeList,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"tags": tags.TagsSchema(),
			"serverless_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"reserved_publish_capacity": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"reserved_subscribe_capacity": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"confluent_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"kafka_cu": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"kafka_storage": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"kafka_replica": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"kafka_rest_proxy_cu": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"kafka_rest_proxy_replica": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"zookeeper_cu": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"zookeeper_storage": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"zookeeper_replica": {
							Type:     schema.TypeInt,
							Optional: true,
							ForceNew: true,
						},
						"control_center_cu": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"control_center_storage": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"control_center_replica": {
							Type:     schema.TypeInt,
							Optional: true,
							ForceNew: true,
						},
						"schema_registry_cu": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"schema_registry_replica": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"connect_cu": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"connect_replica": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"ksql_cu": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"ksql_storage": {
							Type:     schema.TypeInt,
							Optional: true,
						},
						"ksql_replica": {
							Type:     schema.TypeInt,
							Optional: true,
						},
					},
				},
			},
			"end_point": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ssl_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"domain_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ssl_domain_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"sasl_domain_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vpc_sasl_domain_endpoint": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"topic_num_of_buy": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"topic_used": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"topic_left": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"partition_used": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"partition_left": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"group_used": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"group_left": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"is_partition_buy": {
				Type:     schema.TypeInt,
				Computed: true,
			},
			"status": {
				Type:     schema.TypeInt,
				Computed: true,
			},
		},
	}
}

func resourceInstanceCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	alikafkaService := NewAlikafkaService(client)
	vpcService := VpcService{client}
	var err error

	// 1. Create order
	var createOrderAction string
	var instanceType string
	createOrderResponse := make(map[string]interface{})
	createOrderReq := make(map[string]interface{})
	createOrderReq["RegionId"] = client.RegionId
	createOrderReq["DeployType"] = d.Get("deploy_type")

	createOrderReq["DiskType"] = d.Get("disk_type")

	createOrderReq["DiskSize"] = d.Get("disk_size")

	if v, ok := d.GetOk("partition_num"); ok {
		createOrderReq["PartitionNum"] = v
	} else if v, ok := d.GetOk("topic_quota"); ok {
		createOrderReq["TopicQuota"] = v
	}

	if v, ok := d.GetOk("instance_type"); ok {
		instanceType = fmt.Sprint(v)
	}

	if v, ok := d.GetOk("io_max"); ok {
		createOrderReq["IoMax"] = v
	}

	if v, ok := d.GetOk("io_max_spec"); ok {
		createOrderReq["IoMaxSpec"] = v
	}

	if v, ok := d.GetOk("spec_type"); ok {
		createOrderReq["SpecType"] = v
	}

	if v, ok := d.GetOkExists("eip_max"); ok {
		createOrderReq["EipMax"] = v
	}

	if v, ok := d.GetOk("resource_group_id"); ok {
		createOrderReq["ResourceGroupId"] = v
	}

	if v, ok := d.GetOk("serverless_config"); ok {
		serverlessConfigMap := map[string]interface{}{}
		for _, serverlessConfigList := range v.([]interface{}) {
			serverlessConfigArg, ok := serverlessConfigList.(map[string]interface{})
			if !ok {
				continue
			}

			if reservedPublishCapacity, ok := serverlessConfigArg["reserved_publish_capacity"]; ok {
				serverlessConfigMap["ReservedPublishCapacity"] = reservedPublishCapacity
			}

			if reservedSubscribeCapacity, ok := serverlessConfigArg["reserved_subscribe_capacity"]; ok {
				serverlessConfigMap["ReservedSubscribeCapacity"] = reservedSubscribeCapacity
			}
		}

		serverlessConfigJson, err := convert.ConvertMaptoJsonString(serverlessConfigMap)
		if err != nil {
			return errs.WrapError(err)
		}

		createOrderReq["ServerlessConfig"] = serverlessConfigJson
	}

	if v, ok := d.GetOk("confluent_config"); ok {
		confluentConfigMap := map[string]interface{}{}
		for _, confluentConfigList := range v.([]interface{}) {
			confluentConfigArg, ok := confluentConfigList.(map[string]interface{})
			if !ok {
				continue
			}

			if kafkaCU, ok := confluentConfigArg["kafka_cu"]; ok {
				confluentConfigMap["KafkaCU"] = kafkaCU
			}

			if kafkaStorage, ok := confluentConfigArg["kafka_storage"]; ok {
				confluentConfigMap["KafkaStorage"] = kafkaStorage
			}

			if kafkaReplica, ok := confluentConfigArg["kafka_replica"]; ok {
				confluentConfigMap["KafkaReplica"] = kafkaReplica
			}

			if kafkaRestProxyCU, ok := confluentConfigArg["kafka_rest_proxy_cu"]; ok {
				confluentConfigMap["KafkaRestProxyCU"] = kafkaRestProxyCU
			}

			if kafkaRestProxyReplica, ok := confluentConfigArg["kafka_rest_proxy_replica"]; ok {
				confluentConfigMap["KafkaRestProxyReplica"] = kafkaRestProxyReplica
			}

			if zookeeperCU, ok := confluentConfigArg["zookeeper_cu"]; ok {
				confluentConfigMap["ZooKeeperCU"] = zookeeperCU
			}

			if zookeeperStorage, ok := confluentConfigArg["zookeeper_storage"]; ok {
				confluentConfigMap["ZooKeeperStorage"] = zookeeperStorage
			}

			if zookeeperReplica, ok := confluentConfigArg["zookeeper_replica"]; ok {
				confluentConfigMap["ZooKeeperReplica"] = zookeeperReplica
			}

			if controlCenterCU, ok := confluentConfigArg["control_center_cu"]; ok {
				confluentConfigMap["ControlCenterCU"] = controlCenterCU
			}

			if controlCenterStorage, ok := confluentConfigArg["control_center_storage"]; ok {
				confluentConfigMap["ControlCenterStorage"] = controlCenterStorage
			}

			if controlCenterReplica, ok := confluentConfigArg["control_center_replica"]; ok {
				confluentConfigMap["ControlCenterReplica"] = controlCenterReplica
			}

			if schemaRegistryCU, ok := confluentConfigArg["schema_registry_cu"]; ok {
				confluentConfigMap["SchemaRegistryCU"] = schemaRegistryCU
			}

			if schemaRegistryReplica, ok := confluentConfigArg["schema_registry_replica"]; ok {
				confluentConfigMap["SchemaRegistryReplica"] = schemaRegistryReplica
			}

			if connectCU, ok := confluentConfigArg["connect_cu"]; ok {
				confluentConfigMap["ConnectCU"] = connectCU
			}

			if connectReplica, ok := confluentConfigArg["connect_replica"]; ok {
				confluentConfigMap["ConnectReplica"] = connectReplica
			}

			if ksqlCU, ok := confluentConfigArg["ksql_cu"]; ok {
				confluentConfigMap["KsqlCU"] = ksqlCU
			}

			if ksqlStorage, ok := confluentConfigArg["ksql_storage"]; ok {
				confluentConfigMap["KsqlStorage"] = ksqlStorage
			}

			if ksqlReplica, ok := confluentConfigArg["ksql_replica"]; ok {
				confluentConfigMap["KsqlReplica"] = ksqlReplica
			}
		}

		confluentConfigJson, err := convert.ConvertMaptoJsonString(confluentConfigMap)
		if err != nil {
			return errs.WrapError(err)
		}

		createOrderReq["ConfluentConfig"] = confluentConfigJson
	}

	if v, ok := d.GetOk("paid_type"); ok {
		switch v.(string) {
		case "PostPaid":
			createOrderAction = "CreatePostPayOrder"

			createOrderReq["PaidType"] = convertAliKafkaPostPaidTypeRequest(instanceType)
		case "PrePaid":
			createOrderAction = "CreatePrePayOrder"

			createOrderReq["PaidType"] = convertAliKafkaPrePaidTypeRequest(instanceType)
		}
	}

	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		createOrderResponse, err = client.RpcPost("alikafka", "2019-09-16", createOrderAction, nil, createOrderReq, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ONS_SYSTEM_FLOW_CONTROL", "ONS_SYSTEM_ERROR"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(createOrderAction, createOrderResponse, createOrderReq)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_alikafka_instance", createOrderAction, errs.AlibabaCloudSdkGoERROR)
	}

	if fmt.Sprint(createOrderResponse["Success"]) == "false" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", createOrderAction, createOrderResponse))
	}

	alikafkaInstanceVO, err := alikafkaService.DescribeAliKafkaInstanceByOrderId(fmt.Sprint(createOrderResponse["OrderId"]), 60)
	if err != nil {
		return errs.WrapError(err)
	}

	d.SetId(fmt.Sprint(alikafkaInstanceVO["InstanceId"]))

	// 2. Start instance
	startInstanceAction := "StartInstance"
	startInstanceResponse := make(map[string]interface{})
	startInstanceReq := make(map[string]interface{})
	startInstanceReq["RegionId"] = client.RegionId
	startInstanceReq["InstanceId"] = alikafkaInstanceVO["InstanceId"]
	startInstanceReq["VSwitchId"] = d.Get("vswitch_id")

	vswitchId := d.Get("vswitch_id").(string)

	if v, ok := d.GetOk("vswitch_ids"); ok && !helper.IsNil(v) {
		vswitchId = v.([]interface{})[0].(string)
		startInstanceReq["VSwitchIds"] = v
	}

	if v, ok := d.GetOk("vpc_id"); ok {
		startInstanceReq["VpcId"] = v
	}

	if v, ok := d.GetOk("zone_id"); ok {
		startInstanceReq["ZoneId"] = v
	}

	if startInstanceReq["VpcId"] == nil {
		vsw, err := vpcService.DescribeVswitch(vswitchId)
		if err != nil {
			return errs.WrapError(err)
		}

		if v, ok := startInstanceReq["VpcId"].(string); !ok || v == "" {
			startInstanceReq["VpcId"] = vsw["VpcId"]
		}
	}

	if _, ok := d.GetOkExists("eip_max"); ok {
		startInstanceReq["DeployModule"] = "eip"
		startInstanceReq["IsEipInner"] = true
	}

	if v, ok := d.GetOk("name"); ok {
		startInstanceReq["Name"] = v
	}

	if v, ok := d.GetOk("security_group"); ok {
		startInstanceReq["SecurityGroup"] = v
	}

	if v, ok := d.GetOk("service_version"); ok {
		startInstanceReq["ServiceVersion"] = v
	}

	if v, ok := d.GetOk("config"); ok {
		startInstanceReq["Config"] = v
	}

	if v, ok := d.GetOk("kms_key_id"); ok {
		startInstanceReq["KMSKeyId"] = v
	}

	if v, ok := d.GetOk("password"); ok {
		startInstanceReq["Password"] = v
	}

	if v, ok := d.GetOk("selected_zones"); ok {
		startInstanceReq["SelectedZones"] = formatSelectedZonesReq(v.([]interface{}))
	}

	err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutCreate)), func() *retry.RetryError {
		startInstanceResponse, err = client.RpcPost("alikafka", "2019-09-16", startInstanceAction, nil, startInstanceReq, false)
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"ONS_SYSTEM_FLOW_CONTROL"}) || helper.NeedRetry(err) {
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug(startInstanceAction, startInstanceResponse, startInstanceReq)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_alikafka_instance", startInstanceAction, errs.AlibabaCloudSdkGoERROR)
	}

	if fmt.Sprint(startInstanceResponse["Success"]) == "false" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", startInstanceAction, startInstanceResponse))
	}

	// 3. wait until running
	stateConf := helper.BuildStateConf([]string{}, []string{"5"}, d.Timeout(schema.TimeoutCreate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "ServiceStatus", []string{}))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return resourceInstanceUpdate(d, meta)
}

func resourceInstanceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	alikafkaService := NewAlikafkaService(client)

	object, err := alikafkaService.DescribeAliKafkaInstance(d.Id())
	if err != nil {
		// Handle exceptions
		if !d.IsNewResource() && errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_alikakfa_instance alikafkaService.DescribeAliKafkaInstance Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	d.Set("name", object["Name"])
	d.Set("disk_type", object["DiskType"])
	d.Set("disk_size", object["DiskSize"])
	d.Set("deploy_type", object["DeployType"])
	d.Set("instance_type", convertAliKafkaInstanceTypeResponse(fmt.Sprint(object["PaidType"])))
	d.Set("io_max", object["IoMax"])
	d.Set("io_max_spec", object["IoMaxSpec"])
	d.Set("eip_max", object["EipMax"])
	d.Set("resource_group_id", object["ResourceGroupId"])
	d.Set("vpc_id", object["VpcId"])
	d.Set("vswitch_id", object["VSwitchId"])
	d.Set("zone_id", object["ZoneId"])
	d.Set("paid_type", convertAliKafkaPaidTypeResponse(fmt.Sprint(object["PaidType"])))
	d.Set("spec_type", object["SpecType"])
	d.Set("security_group", object["SecurityGroup"])
	d.Set("end_point", object["EndPoint"])
	d.Set("ssl_endpoint", object["SslEndPoint"])
	d.Set("domain_endpoint", object["DomainEndpoint"])
	d.Set("ssl_domain_endpoint", object["SslDomainEndpoint"])
	d.Set("sasl_domain_endpoint", object["SaslDomainEndpoint"])
	d.Set("vpc_sasl_domain_endpoint", object["VpcSaslDomainEndpoint"])
	d.Set("status", object["ServiceStatus"])
	// object.UpgradeServiceDetailInfo.UpgradeServiceDetailInfoVO[0].Current2OpenSourceVersion can guaranteed not to be null
	d.Set("service_version", object["UpgradeServiceDetailInfo"].(map[string]interface{})["Current2OpenSourceVersion"])
	d.Set("kms_key_id", object["KmsKeyId"])
	d.Set("enable_auto_group", object["AutoCreateGroupEnable"])
	d.Set("enable_auto_topic", convertAliKafkaAutoCreateTopicEnableResponse(object["AutoCreateTopicEnable"]))
	default_topic_partition_numVal, err := convert.FormatInt(object["DefaultPartitionNum"])
	if err != nil {
		return err
	}
	d.Set("default_topic_partition_num", default_topic_partition_numVal)

	if allConfig, ok := object["AllConfig"]; ok && fmt.Sprint(allConfig) != "" {
		allConfigMap, err := convert.ConvertJsonStringToMap(fmt.Sprint(allConfig))
		if err != nil {
			return errs.WrapError(err)
		}

		configMap := make(map[string]interface{})

		for k, v := range allConfigMap {
			if k == "enable.tiered" || k == "cloud.maxTieredStoreSpace" || k == "enable.compact" {
				continue
			}

			configMap[k] = v
		}

		configMapJson, err := convert.ConvertMaptoJsonString(configMap)
		if err != nil {
			return errs.WrapError(err)
		}

		d.Set("config", configMapJson)
	}

	if vSwitchIds, ok := object["VSwitchIds"]; ok {
		vSwitchIdsArg := vSwitchIds.(map[string]interface{})

		if vSwitchIdsList, ok := vSwitchIdsArg["VSwitchIds"]; ok {
			d.Set("vswitch_ids", vSwitchIdsList)
		}
	}

	serverlessConfigMaps := make([]map[string]interface{}, 0)
	serverlessConfigMap := map[string]interface{}{}
	serverlessConfigMap["reserved_publish_capacity"] = object["ReservedPublishCapacity"]
	serverlessConfigMap["reserved_subscribe_capacity"] = object["ReservedSubscribeCapacity"]
	serverlessConfigMaps = append(serverlessConfigMaps, serverlessConfigMap)
	d.Set("serverless_config", serverlessConfigMaps)

	if confluentConfig, ok := object["ConfluentConfig"]; ok {
		confluentConfigMaps := make([]map[string]interface{}, 0)
		confluentConfigMap := map[string]interface{}{}
		confluentConfigArg := confluentConfig.(map[string]interface{})

		if kafkaCU, ok := confluentConfigArg["KafkaCU"]; ok {
			confluentConfigMap["kafka_cu"] = kafkaCU
		}

		if kafkaStorage, ok := confluentConfigArg["KafkaStorage"]; ok {
			confluentConfigMap["kafka_storage"] = kafkaStorage
		}

		if kafkaReplica, ok := confluentConfigArg["KafkaReplica"]; ok {
			confluentConfigMap["kafka_replica"] = kafkaReplica
		}

		if kafkaRestProxyCU, ok := confluentConfigArg["KafkaRestProxyCU"]; ok {
			confluentConfigMap["kafka_rest_proxy_cu"] = kafkaRestProxyCU
		}

		if kafkaRestProxyReplica, ok := confluentConfigArg["KafkaRestProxyReplica"]; ok {
			confluentConfigMap["kafka_rest_proxy_replica"] = kafkaRestProxyReplica
		}

		if zookeeperCU, ok := confluentConfigArg["ZooKeeperCU"]; ok {
			confluentConfigMap["zookeeper_cu"] = zookeeperCU
		}

		if zookeeperStorage, ok := confluentConfigArg["ZooKeeperStorage"]; ok {
			confluentConfigMap["zookeeper_storage"] = zookeeperStorage
		}

		if zookeeperReplica, ok := confluentConfigArg["ZooKeeperReplica"]; ok {
			confluentConfigMap["zookeeper_replica"] = zookeeperReplica
		}

		if controlCenterCU, ok := confluentConfigArg["ControlCenterCU"]; ok {
			confluentConfigMap["control_center_cu"] = controlCenterCU
		}

		if controlCenterStorage, ok := confluentConfigArg["ControlCenterStorage"]; ok {
			confluentConfigMap["control_center_storage"] = controlCenterStorage
		}

		if controlCenterReplica, ok := confluentConfigArg["ControlCenterReplica"]; ok {
			confluentConfigMap["control_center_replica"] = controlCenterReplica
		}

		if schemaRegistryCU, ok := confluentConfigArg["SchemaRegistryCU"]; ok {
			confluentConfigMap["schema_registry_cu"] = schemaRegistryCU
		}

		if schemaRegistryReplica, ok := confluentConfigArg["SchemaRegistryReplica"]; ok {
			confluentConfigMap["schema_registry_replica"] = schemaRegistryReplica
		}

		if connectCU, ok := confluentConfigArg["ConnectCU"]; ok {
			confluentConfigMap["connect_cu"] = connectCU
		}

		if connectReplica, ok := confluentConfigArg["ConnectReplica"]; ok {
			confluentConfigMap["connect_replica"] = connectReplica
		}

		if ksqlCU, ok := confluentConfigArg["KsqlCU"]; ok {
			confluentConfigMap["ksql_cu"] = ksqlCU
		}

		if ksqlStorage, ok := confluentConfigArg["KsqlStorage"]; ok {
			confluentConfigMap["ksql_storage"] = ksqlStorage
		}

		if ksqlReplica, ok := confluentConfigArg["KsqlReplica"]; ok {
			confluentConfigMap["ksql_replica"] = ksqlReplica
		}

		confluentConfigMaps = append(confluentConfigMaps, confluentConfigMap)

		d.Set("confluent_config", confluentConfigMaps)
	}

	if fmt.Sprint(convertAliKafkaInstanceTypeResponse(fmt.Sprint(object["PaidType"]))) == "alikafka" {
		quota, err := alikafkaService.GetQuotaTip(d.Id())
		if err != nil {
			return errs.WrapError(err)
		}

		d.Set("topic_quota", quota["TopicQuota"])
		d.Set("partition_num", quota["PartitionNumOfBuy"])
		d.Set("topic_num_of_buy", quota["TopicNumOfBuy"])
		d.Set("topic_used", quota["TopicUsed"])
		d.Set("topic_left", quota["TopicLeft"])
		d.Set("partition_used", quota["PartitionUsed"])
		d.Set("partition_left", quota["PartitionLeft"])
		d.Set("group_used", quota["GroupUsed"])
		d.Set("group_left", quota["GroupLeft"])
		d.Set("is_partition_buy", quota["IsPartitionBuy"])
	}

	tags, err := alikafkaService.DescribeTags(d.Id(), nil, tags.TagResourceInstance)
	if err != nil {
		return errs.WrapError(err)
	}

	d.Set("tags", alikafkaService.tagsToMap(tags))

	return nil
}

func resourceInstanceUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	alikafkaService := NewAlikafkaService(client)
	var err error
	var response map[string]interface{}
	d.Partial(true)

	if err := alikafkaService.setInstanceTags(d, tags.TagResourceInstance); err != nil {
		return errs.WrapError(err)
	}

	// Process change instance name.
	if !d.IsNewResource() && d.HasChange("name") {
		action := "ModifyInstanceName"
		request := map[string]interface{}{
			"RegionId":   client.RegionId,
			"InstanceId": d.Id(),
		}

		if v, ok := d.GetOk("name"); ok {
			request["InstanceName"] = v
		}

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ONS_SYSTEM_FLOW_CONTROL"}) || helper.NeedRetry(err) {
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

		if fmt.Sprint(response["Success"]) == "false" {
			return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
		}

	}

	// Process paid type change, note only support change from post to pre pay.
	if !d.IsNewResource() && d.HasChange("paid_type") {
		o, n := d.GetChange("paid_type")
		oldPaidType := o.(string)
		newPaidType := n.(string)
		oldPaidTypeInt := 1
		newPaidTypeInt := 1
		if oldPaidType == string(PrePaid) {
			oldPaidTypeInt = 0
		}
		if newPaidType == string(PrePaid) {
			newPaidTypeInt = 0
		}
		if oldPaidTypeInt == 1 && newPaidTypeInt == 0 {
			action := "ConvertPostPayOrder"
			request := map[string]interface{}{
				"RegionId":   client.RegionId,
				"InstanceId": d.Id(),
			}

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, request, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"ONS_SYSTEM_FLOW_CONTROL"}) || helper.NeedRetry(err) {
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

			stateConf := helper.BuildStateConf([]string{}, []string{strconv.Itoa(newPaidTypeInt)}, d.Timeout(schema.TimeoutUpdate), 1*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "PaidType", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}

		} else {
			return errs.WrapError(errors.New("paid type only support change from post pay to pre pay"))
		}

	}

	update := false
	request := map[string]interface{}{
		"InstanceId": d.Id(),
		"RegionId":   client.RegionId,
	}

	object, err := alikafkaService.DescribeAliKafkaInstance(d.Id())
	if err != nil {
		return errs.WrapError(err)
	}

	// updating topic_quota only by updating partition_num
	if !d.IsNewResource() && d.HasChange("partition_num") {
		update = true
	}
	request["PartitionNum"] = d.Get("partition_num")

	if !d.IsNewResource() && d.HasChange("disk_size") {
		update = true
	}
	request["DiskSize"] = d.Get("disk_size")

	if !d.IsNewResource() && d.HasChange("io_max") {
		update = true

		if v, ok := d.GetOk("io_max"); ok {
			request["IoMax"] = v
		}
	}

	if !d.IsNewResource() && d.HasChange("io_max_spec") {
		update = true

		if v, ok := d.GetOk("io_max_spec"); ok {
			request["IoMaxSpec"] = v
		}
	}

	if !d.IsNewResource() && d.HasChange("spec_type") {
		update = true
	}
	request["SpecType"] = d.Get("spec_type")

	if !d.IsNewResource() && d.HasChange("deploy_type") {
		update = true
	}
	if d.Get("deploy_type").(int) == 4 {
		request["EipModel"] = true
	} else {
		request["EipModel"] = false
	}
	if !d.IsNewResource() && d.HasChange("eip_max") {
		update = true
	}
	request["EipMax"] = d.Get("eip_max").(int)

	if !d.IsNewResource() && d.HasChange("serverless_config") {
		update = true
	}
	if v, ok := d.GetOk("serverless_config"); ok && convertAliKafkaInstanceTypeResponse(fmt.Sprint(object["PaidType"])) == "alikafka_serverless" {
		serverlessConfigMap := map[string]interface{}{}
		for _, serverlessConfigList := range v.([]interface{}) {
			serverlessConfigArg, ok := serverlessConfigList.(map[string]interface{})
			if !ok {
				continue
			}

			if reservedPublishCapacity, ok := serverlessConfigArg["reserved_publish_capacity"]; ok {
				serverlessConfigMap["ReservedPublishCapacity"] = reservedPublishCapacity
			}

			if reservedSubscribeCapacity, ok := serverlessConfigArg["reserved_subscribe_capacity"]; ok {
				serverlessConfigMap["ReservedSubscribeCapacity"] = reservedSubscribeCapacity
			}
		}

		serverlessConfigJson, err := convert.ConvertMaptoJsonString(serverlessConfigMap)
		if err != nil {
			return errs.WrapError(err)
		}

		request["ServerlessConfig"] = serverlessConfigJson
	}

	if !d.IsNewResource() && d.HasChange("confluent_config") {
		update = true
	}
	if v, ok := d.GetOk("confluent_config"); ok && convertAliKafkaInstanceTypeResponse(fmt.Sprint(object["PaidType"])) == "alikafka_confluent" {
		confluentConfigMap := map[string]interface{}{}
		for _, confluentConfigList := range v.([]interface{}) {
			confluentConfigArg, ok := confluentConfigList.(map[string]interface{})
			if !ok {
				continue
			}

			if kafkaCU, ok := confluentConfigArg["kafka_cu"]; ok {
				confluentConfigMap["KafkaCU"] = kafkaCU
			}

			if kafkaStorage, ok := confluentConfigArg["kafka_storage"]; ok {
				confluentConfigMap["KafkaStorage"] = kafkaStorage
			}

			if kafkaReplica, ok := confluentConfigArg["kafka_replica"]; ok {
				confluentConfigMap["KafkaReplica"] = kafkaReplica
			}

			if kafkaRestProxyCU, ok := confluentConfigArg["kafka_rest_proxy_cu"]; ok {
				confluentConfigMap["KafkaRestProxyCU"] = kafkaRestProxyCU
			}

			if kafkaRestProxyReplica, ok := confluentConfigArg["kafka_rest_proxy_replica"]; ok {
				confluentConfigMap["KafkaRestProxyReplica"] = kafkaRestProxyReplica
			}

			if zookeeperCU, ok := confluentConfigArg["zookeeper_cu"]; ok {
				confluentConfigMap["ZooKeeperCU"] = zookeeperCU
			}

			if zookeeperStorage, ok := confluentConfigArg["zookeeper_storage"]; ok {
				confluentConfigMap["ZooKeeperStorage"] = zookeeperStorage
			}

			if zookeeperReplica, ok := confluentConfigArg["zookeeper_replica"]; ok {
				confluentConfigMap["ZooKeeperReplica"] = zookeeperReplica
			}

			if controlCenterCU, ok := confluentConfigArg["control_center_cu"]; ok {
				confluentConfigMap["ControlCenterCU"] = controlCenterCU
			}

			if controlCenterStorage, ok := confluentConfigArg["control_center_storage"]; ok {
				confluentConfigMap["ControlCenterStorage"] = controlCenterStorage
			}

			if controlCenterReplica, ok := confluentConfigArg["control_center_replica"]; ok {
				confluentConfigMap["ControlCenterReplica"] = controlCenterReplica
			}

			if schemaRegistryCU, ok := confluentConfigArg["schema_registry_cu"]; ok {
				confluentConfigMap["SchemaRegistryCU"] = schemaRegistryCU
			}

			if schemaRegistryReplica, ok := confluentConfigArg["schema_registry_replica"]; ok {
				confluentConfigMap["SchemaRegistryReplica"] = schemaRegistryReplica
			}

			if connectCU, ok := confluentConfigArg["connect_cu"]; ok {
				confluentConfigMap["ConnectCU"] = connectCU
			}

			if connectReplica, ok := confluentConfigArg["connect_replica"]; ok {
				confluentConfigMap["ConnectReplica"] = connectReplica
			}

			if ksqlCU, ok := confluentConfigArg["ksql_cu"]; ok {
				confluentConfigMap["KsqlCU"] = ksqlCU
			}

			if ksqlStorage, ok := confluentConfigArg["ksql_storage"]; ok {
				confluentConfigMap["KsqlStorage"] = ksqlStorage
			}

			if ksqlReplica, ok := confluentConfigArg["ksql_replica"]; ok {
				confluentConfigMap["KsqlReplica"] = ksqlReplica
			}
		}

		confluentConfigJson, err := convert.ConvertMaptoJsonString(confluentConfigMap)
		if err != nil {
			return errs.WrapError(err)
		}

		request["ConfluentConfig"] = confluentConfigJson
	}

	if update {
		action := "UpgradePostPayOrder"

		if d.Get("paid_type").(string) == string(PrePaid) {
			request["PaidType"] = convertAliKafkaPrePaidTypeRequest(d.Get("instance_type").(string))
			action = "UpgradePrePayOrder"
		}

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ONS_SYSTEM_FLOW_CONTROL", "ScheduledTask.AlreadyHasSameTaskType"}) || helper.NeedRetry(err) {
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

		if d.HasChange("disk_size") {
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("disk_size"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "DiskSize", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		if d.HasChange("io_max") {
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("io_max"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "IoMax", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		if d.HasChange("io_max_spec") {
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("io_max_spec"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "IoMaxSpec", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		if d.HasChange("spec_type") {
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("spec_type"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "SpecType", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		if d.HasChange("deploy_type") {
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("deploy_type"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "DeployType", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		if d.HasChange("eip_max") {
			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("eip_max"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "EipMax", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}

		stateConf := helper.BuildStateConf([]string{}, []string{"5"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "ServiceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	if !d.IsNewResource() && d.HasChange("service_version") {
		action := "UpgradeInstanceVersion"
		request := map[string]interface{}{
			"InstanceId": d.Id(),
			"RegionId":   client.RegionId,
		}

		if v, ok := d.GetOk("service_version"); ok {
			request["TargetVersion"] = v
		}

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ONS_SYSTEM_FLOW_CONTROL"}) || helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				// means no need to update version
				if errs.IsExpectedErrors(err, []string{"ONS_INIT_ENV_ERROR"}) {
					return nil
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, request)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

		if fmt.Sprint(response["Success"]) == "false" {
			return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
		}

		// wait for upgrade task be invoke
		time.Sleep(60 * time.Second)
		// upgrade service may be last a long time
		stateConf := helper.BuildStateConf([]string{}, []string{"5"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "ServiceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
	}

	if !d.IsNewResource() && d.HasChange("config") {
		action := "UpdateInstanceConfig"
		request := map[string]interface{}{
			"RegionId":   client.RegionId,
			"InstanceId": d.Id(),
		}

		if v, ok := d.GetOk("config"); ok {
			request["Config"] = v
		}

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, request, false)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"ONS_SYSTEM_FLOW_CONTROL"}) || helper.NeedRetry(err) {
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

		if fmt.Sprint(response["Success"]) == "false" {
			return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
		}

		// wait for upgrade task be invoke
		stateConf := helper.BuildStateConf([]string{}, []string{"5"}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "ServiceStatus", []string{}))
		if _, err := stateConf.WaitForState(); err != nil {
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}

	}

	update = false
	changeResourceGroupReq := map[string]interface{}{
		"RegionId":   client.RegionId,
		"ResourceId": d.Id(),
	}

	if !d.IsNewResource() && d.HasChange("resource_group_id") {
		update = true
	}
	if v, ok := d.GetOk("resource_group_id"); ok {
		changeResourceGroupReq["NewResourceGroupId"] = v
	}

	if update {
		action := "ChangeResourceGroup"

		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
			response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, changeResourceGroupReq, false)
			if err != nil {
				if helper.NeedRetry(err) {
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug(action, response, changeResourceGroupReq)

		if err != nil {
			return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
		}

	}

	if fmt.Sprint(convertAliKafkaInstanceTypeResponse(fmt.Sprint(object["PaidType"]))) == "alikafka" {
		update = false
		enableAutoGroupCreationReq := map[string]interface{}{
			"RegionId":   client.RegionId,
			"InstanceId": d.Id(),
		}

		if d.HasChange("enable_auto_group") {
			update = true

			if v, ok := d.GetOkExists("enable_auto_group"); ok {
				enableAutoGroupCreationReq["Enable"] = v
			}
		}

		if update {
			action := "EnableAutoGroupCreation"

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, enableAutoGroupCreationReq, false)
				if err != nil {
					if helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, enableAutoGroupCreationReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

			if fmt.Sprint(response["Success"]) == "false" {
				return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
			}

			stateConf := helper.BuildStateConf([]string{}, []string{fmt.Sprint(d.Get("enable_auto_group"))}, d.Timeout(schema.TimeoutUpdate), 5*time.Second, alikafkaService.AliKafkaInstanceStateRefreshFunc(d.Id(), "AutoCreateGroupEnable", []string{}))
			if _, err := stateConf.WaitForState(); err != nil {
				return errs.WrapErrorf(err, errs.IdMsg, d.Id())
			}
		}
	}

	if fmt.Sprint(convertAliKafkaInstanceTypeResponse(fmt.Sprint(object["PaidType"]))) != "alikafka_confluent" {
		update = false
		enableAutoTopicCreationReq := map[string]interface{}{
			"RegionId":   client.RegionId,
			"InstanceId": d.Id(),
		}

		if d.HasChange("enable_auto_topic") {
			update = true
		}
		if v, ok := d.GetOk("enable_auto_topic"); ok {
			enableAutoTopicCreationReq["Operate"] = v
		}

		if update {
			action := "EnableAutoTopicCreation"

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, enableAutoTopicCreationReq, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"BIZ_INSTANCE_UPDATE_AUTO_CREATE_TOPIC_STATUS_ERROR"}) || helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action, response, enableAutoTopicCreationReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

			if fmt.Sprint(response["Success"]) == "false" {
				return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
			}

		}

		update = false
		updateTopicPartitionNumReq := map[string]interface{}{
			"RegionId":        client.RegionId,
			"Operate":         "updatePartition",
			"UpdatePartition": true,
			"InstanceId":      d.Id(),
		}

		defaultTopicPartitionNum, ok := d.GetOkExists("default_topic_partition_num")
		if ok && fmt.Sprint(object["DefaultPartitionNum"]) != fmt.Sprint(defaultTopicPartitionNum) {
			update = true
			updateTopicPartitionNumReq["PartitionNum"] = defaultTopicPartitionNum
		}

		if update {
			action := "EnableAutoTopicCreation"

			wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
			err = retry.Retry(client.GetRetryTimeout(d.Timeout(schema.TimeoutUpdate)), func() *retry.RetryError {
				response, err = client.RpcPost("alikafka", "2019-09-16", action, nil, updateTopicPartitionNumReq, false)
				if err != nil {
					if errs.IsExpectedErrors(err, []string{"BIZ_INSTANCE_UPDATE_AUTO_CREATE_TOPIC_STATUS_ERROR"}) || helper.NeedRetry(err) {
						wait()
						return retry.RetryableError(err)
					}
					return retry.NonRetryableError(err)
				}
				return nil
			})
			logs.AddDebug(action+" updateTopicPartitionNum", response, updateTopicPartitionNumReq)

			if err != nil {
				return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
			}

			if fmt.Sprint(response["Success"]) == "false" {
				return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
			}

		}
	}

	d.Partial(false)

	return resourceInstanceRead(d, meta)
}

func resourceInstanceDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	alikafkaService := NewAlikafkaService(client)
	deadline := time.Now().Add(d.Timeout(schema.TimeoutDelete))

	// Pre paid instance can not be released by ReleaseInstance. When
	// force_delete is enabled, unsubscribe it through BssOpenApi RefundInstance
	// and wait for the instance to disappear from the instance list.
	if d.Get("paid_type").(string) == string(PrePaid) {
		if !d.Get("force_delete").(bool) {
			return errs.WrapError(errs.Error("'PrePaid' instance cannot be destroyed: set 'force_delete' to true to unsubscribe it before deletion, unsubscribe it in the console, or wait for it to expire. To remove it from the state only, run 'terraform state rm'."))
		}
		if err := refundPrePaidInstance(d, client, deadline); err != nil {
			if time.Until(deadline) <= 0 {
				return errs.WrapErrorf(err, "failed to unsubscribe the 'PrePaid' instance within the delete budget; the instance may already be unsubscribed, please run 'terraform destroy' again")
			}
			return err
		}
		// The refund stops the PrePaid instance immediately (alikafka rejects
		// ImmediatelyRelease=1) and the product releases it according to its
		// stop policy. Wait for the expired state within the delete budget so
		// DeleteInstance can remove the record; once the instance is confirmed
		// unsubscribed, an asynchronous release beyond the delete budget must
		// not keep the destroy failing and retaining state.
		type goneMarker struct{}
		releaseConf := helper.BuildStateConf([]string{}, []string{"15", "gone"}, time.Until(deadline), 0, func() (interface{}, string, error) {
			object, describeErr := describeAliKafkaInstanceBeforeDeadline(alikafkaService, d.Id(), deadline)
			if describeErr != nil {
				if errs.NotFoundError(describeErr) {
					return goneMarker{}, "gone", nil
				}
				return nil, "", describeErr
			}
			return object, fmt.Sprint(object["ServiceStatus"]), nil
		})
		released, err := releaseConf.WaitForState()
		if err != nil {
			if time.Until(deadline) <= 0 {
				log.Printf("[WARN] AliKafka instance %s is unsubscribed but has not reached the expired state within the delete budget; its release follows the product stop policy, clearing the Terraform state", d.Id())
				return nil
			}
			return errs.WrapErrorf(err, errs.IdMsg, d.Id())
		}
		if _, gone := released.(goneMarker); gone {
			return nil
		}
		return deleteAlikafkaInstance(d, client, alikafkaService, deadline)
	}

	action := "ReleaseInstance"
	request := map[string]interface{}{
		"InstanceId":          d.Id(),
		"RegionId":            client.RegionId,
		"ForceDeleteInstance": true,
	}

	releaseRemaining := time.Until(deadline)
	if releaseRemaining <= 0 {
		return errs.WrapErrorf(fmt.Errorf("delete budget exhausted"), "failed to delete AliKafka instance %s within the delete budget; please run 'terraform destroy' again", d.Id())
	}
	response, err := helper.RetryWithPolicy(context.Background(), deleteStageRetryBudget(client, releaseRemaining), deleteRetryPolicy().WithExtraCodes("ONS_SYSTEM_FLOW_CONTROL"), func() (map[string]interface{}, error) {
		return client.RpcPost("alikafka", "2019-09-16", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)

	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}

	if fmt.Sprint(response["Success"]) == "false" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}

	stateConf := helper.BuildStateConf([]string{}, []string{"15"}, time.Until(deadline), 5*time.Second, instanceStateRefreshUntil(alikafkaService, d.Id(), "ServiceStatus", deadline))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}

	return deleteAlikafkaInstance(d, client, alikafkaService, deadline)
}

// deleteRetryPolicy keeps the delete-stage writes retrying every retryable
// failure (throttling, transient infrastructure, message-class and structured
// 5xx) until the shared delete deadline instead of stopping at the fixed
// write-policy retry counts.
func deleteRetryPolicy() helper.RetryPolicy {
	return helper.DefaultWritePolicy().WithExtraRetryable(func(err error) bool {
		return helper.ClassifyRetryError(err, nil) != helper.RetryClassNonRetryable
	})
}

// deleteStageRetryBudget bounds a delete stage by the remaining shared delete
// budget even when a configured max_retry_timeout exceeds it.
func deleteStageRetryBudget(client *client.AliyunClient, remaining time.Duration) time.Duration {
	if remaining <= 0 {
		return 0
	}
	budget := client.GetRetryTimeout(remaining)
	if budget <= 0 || budget > remaining {
		return remaining
	}
	return budget
}

// deleteAlikafkaInstance calls DeleteInstance for an instance that has reached
// the released state and waits until it disappears from the instance list.
func deleteAlikafkaInstance(d *schema.ResourceData, client *client.AliyunClient, alikafkaService *AlikafkaService, deadline time.Time) error {
	remaining := time.Until(deadline)
	if remaining <= 0 {
		return errs.WrapErrorf(fmt.Errorf("delete budget exhausted"), "failed to delete AliKafka instance %s within the delete budget; please run 'terraform destroy' again", d.Id())
	}
	action := "DeleteInstance"
	request := map[string]interface{}{
		"InstanceId": d.Id(),
		"RegionId":   client.RegionId,
	}
	response, err := helper.RetryWithPolicy(context.Background(), deleteStageRetryBudget(client, remaining), deleteRetryPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("alikafka", "2019-09-16", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	if fmt.Sprint(response["Success"]) == "false" {
		return errs.WrapError(fmt.Errorf("%s failed, response: %v", action, response))
	}
	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), 0, instanceStateRefreshUntil(alikafkaService, d.Id(), "ServiceStatus", deadline))
	if _, err := stateConf.WaitForState(); err != nil {
		return errs.WrapErrorf(err, errs.IdMsg, d.Id())
	}
	return nil
}

// describeAliKafkaInstanceBeforeDeadline reads one instance with the retry loop
// and the request itself bounded by the remaining delete budget, so a failing
// read cannot outlive the delete deadline.
func describeAliKafkaInstanceBeforeDeadline(alikafkaService *AlikafkaService, id string, deadline time.Time) (map[string]interface{}, error) {
	if time.Until(deadline) <= 0 {
		return nil, fmt.Errorf("delete budget exhausted before describing AliKafka instance %s", id)
	}
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	return alikafkaService.DescribeAliKafkaInstanceWithContext(ctx, id)
}

func instanceStateRefreshUntil(alikafkaService *AlikafkaService, id, attribute string, deadline time.Time) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		object, err := describeAliKafkaInstanceBeforeDeadline(alikafkaService, id, deadline)
		if err != nil {
			if errs.NotFoundError(err) {
				return nil, "", nil
			}
			return nil, "", errs.WrapError(err)
		}
		return object, fmt.Sprint(object[attribute]), nil
	}
}

// refundPrePaidInstance unsubscribes a PrePaid instance through the
// BssOpenApi RefundInstance API with ImmediatelyRelease=0 (alikafka rejects
// ImmediatelyRelease=1 with InvalidParameter; 0 stops the instance immediately
// and the product releases it according to its stop policy). The billing
// identity (ProductCode/ProductType) is read back from the billing entry
// instead of being guessed from configuration, so international commodities
// are refunded with their actual product type. The billing lookup, the
// confirmation read and the refund call consume the same delete deadline: each
// stage is bound to the remaining budget and an abandoned attempt is cancelled
// at the deadline instead of continuing on its own retry loop. It is idempotent:
// an absent or already-refunding instance succeeds so a repeated destroy does
// not fail. Any other refund failure is returned and retains the Terraform
// state.
func refundPrePaidInstance(d *schema.ResourceData, client *client.AliyunClient, deadline time.Time) error {
	action := "RefundInstance"
	alikafkaService := NewAlikafkaService(client)
	billingService := bssopenapi.NewBssOpenApiService(client)
	billingRemaining := time.Until(deadline)
	if billingRemaining <= 0 {
		return fmt.Errorf("delete budget exhausted before querying the AliKafka billing identity of %s", d.Id())
	}
	billingBudget := deleteStageRetryBudget(client, billingRemaining)
	if billingBudget <= 0 {
		return fmt.Errorf("delete budget exhausted before querying the AliKafka billing identity of %s", d.Id())
	}
	billingCtx, cancelBilling := context.WithTimeout(context.Background(), billingBudget)
	defer cancelBilling()
	billing, err := helper.RetryWithPolicy(billingCtx, 0, helper.DefaultReadPolicy().WithExtraCodes("SystemBusyError"), func() (map[string]interface{}, error) {
		return billingService.QueryAvailableInstancesWithoutProductTypeWithContext(billingCtx, d.Id(), "", "alikafka", "alikafka")
	})
	if err != nil {
		if time.Until(deadline) <= 0 {
			return errs.WrapErrorf(err, "failed to confirm the AliKafka billing identity before refunding %s within the delete budget", d.Id())
		}
		// Any billing-query failure is ambiguous: the instance may already be
		// released (its billing row is gone) or the billing identity may be
		// unresolvable. Confirm with the instance API; only a confirmed absent
		// instance is a successful (idempotent) destroy.
		if _, describeErr := describeAliKafkaInstanceBeforeDeadline(alikafkaService, d.Id(), deadline); describeErr != nil {
			if errs.NotFoundError(describeErr) {
				return nil
			}
			return errs.WrapErrorf(describeErr, "failed to confirm the absence of AliKafka instance %s after a billing query error", d.Id())
		}
		return errs.WrapErrorf(err, "failed to confirm the AliKafka billing identity before refunding %s", d.Id())
	}
	productCode, _ := billing["ProductCode"].(string)
	productType, _ := billing["ProductType"].(string)
	subscriptionType, _ := billing["SubscriptionType"].(string)
	if productCode == "" || productType == "" || subscriptionType != "Subscription" {
		return fmt.Errorf("cannot confirm the AliKafka billing identity before refunding %s: ProductCode=%q ProductType=%q SubscriptionType=%q", d.Id(), productCode, productType, subscriptionType)
	}
	if status, _ := billing["Status"].(string); status == "Expired" {
		// A previous refund (or expiry) already unsubscribed the instance; skip
		// the refund call and let the caller remove the released instance.
		return nil
	}

	request := map[string]interface{}{
		"InstanceId":         d.Id(),
		"ClientToken":        helper.BuildClientToken(action),
		"ImmediatelyRelease": "0",
		"ProductCode":        productCode,
		"ProductType":        productType,
	}
	var endpoint string
	siteCorrected := false
	refundPolicy := deleteRetryPolicy().WithExtraCodes("SystemBusyError", "ResourceStatusError").
		WithExtraRetryable(func(err error) bool {
			if siteCorrected || client.IsInternationalAccount() || !errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
				return false
			}
			siteCorrected = true
			endpoint = config.BssOpenAPIEndpointInternational
			return true
		})
	refundRemaining := time.Until(deadline)
	if refundRemaining <= 0 {
		return fmt.Errorf("delete budget exhausted before unsubscribing the AliKafka instance %s", d.Id())
	}
	response, err := helper.RetryWithPolicy(context.Background(), deleteStageRetryBudget(client, refundRemaining), refundPolicy, func() (map[string]interface{}, error) {
		return client.RpcPostWithEndpoint("BssOpenApi", "2017-12-14", action, nil, request, false, endpoint)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		// An already-refunding instance means the refund has been accepted.
		if errs.IsExpectedErrors(err, []string{"ExistRefundingOrderError"}) {
			return nil
		}
		if errs.IsExpectedErrors(err, []string{"ResourceNotExists"}) {
			if time.Until(deadline) <= 0 {
				return errs.WrapErrorf(err, "failed to confirm the absence of AliKafka instance %s within the delete budget", d.Id())
			}
			// ResourceNotExists is ambiguous: the instance may already be gone,
			// or the ProductCode/ProductType may match no billing row of the
			// still-existing instance. Only a confirmed absence is a success.
			if _, describeErr := describeAliKafkaInstanceBeforeDeadline(alikafkaService, d.Id(), deadline); describeErr != nil {
				if errs.NotFoundError(describeErr) {
					return nil
				}
				return errs.WrapErrorf(describeErr, "failed to confirm the absence of AliKafka instance %s after a ResourceNotExists RefundInstance response", d.Id())
			}
			return errs.WrapErrorf(err, "RefundInstance for AliKafka instance %s returned ResourceNotExists while the instance still exists: check that ProductCode (%s) and ProductType (%s) match the instance billing record", d.Id(), productCode, productType)
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

func formatSelectedZonesReq(configured []interface{}) string {
	doubleList := make([][]interface{}, len(configured))
	for i, v := range configured {
		doubleList[i] = []interface{}{v}
	}

	if len(doubleList) < 1 {
		return ""
	}

	if len(doubleList) == 1 {
		return "[[\"" + doubleList[0][0].(string) + "\"],[]]"
	}

	result := "[["

	for i := 0; i < len(doubleList); i++ {
		switch i {
		case len(doubleList) - 2:
			result += "\"" + doubleList[i][0].(string) + "\""
		case len(doubleList) - 1:
			result += "],[\"" + doubleList[i][0].(string) + "\"]"
		default:
			result += "\"" + doubleList[i][0].(string) + "\","
		}
	}

	result += "]"

	return result
}

func convertAliKafkaAutoCreateTopicEnableResponse(source interface{}) interface{} {
	switch source {
	case true:
		return "enable"
	case false:
		return "disable"
	}

	return source
}

func convertAliKafkaPaidTypeResponse(source interface{}) interface{} {
	switch source {
	case "0", "4":
		return "PrePaid"
	case "1", "3":
		return "PostPaid"
	}

	return "PostPaid"
}

func convertAliKafkaPostPaidTypeRequest(source string) int {
	switch source {
	case "alikafka":
		return 1
	case "alikafka_serverless":
		return 3
	}

	return 1
}

func convertAliKafkaPrePaidTypeRequest(source string) int {
	switch source {
	case "alikafka":
		return 0
	case "alikafka_confluent":
		return 4
	}

	return 0
}

func convertAliKafkaInstanceTypeResponse(source interface{}) interface{} {
	switch source {
	case "0", "1":
		return "alikafka"
	case "3":
		return "alikafka_serverless"
	case "4":
		return "alikafka_confluent"
	}

	return "alikafka"
}
