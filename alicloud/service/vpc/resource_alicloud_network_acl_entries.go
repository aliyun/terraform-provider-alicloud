package vpc

import (
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceAliyunNetworkAclEntries() *schema.Resource {
	return &schema.Resource{
		Create: resourceAliyunNetworkAclEntriesCreate,
		Read:   resourceAliyunNetworkAclEntriesRead,
		Update: resourceAliyunNetworkAclEntriesUpdate,
		Delete: resourceAliyunNetworkAclEntriesDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		DeprecationMessage: "This resource has been deprecated since v1.122.0 and will be removed in the future. Please use 'ingress_acl_entries' and 'egress_acl_entries' in 'alicloud_network_acl' instead.",
		Schema: map[string]*schema.Schema{

			"network_acl_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"ingress": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"description": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"source_cidr_ip": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"entry_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"policy": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"port": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"protocol": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
			"egress": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"description": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"destination_cidr_ip": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"entry_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"name": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"policy": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"port": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"protocol": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func resourceAliyunNetworkAclEntriesCreate(d *schema.ResourceData, meta interface{}) error {

	d.SetId(d.Get("network_acl_id").(string) + COLON_SEPARATED + id.UniqueId())

	return resourceAliyunNetworkAclEntriesUpdate(d, meta)
}

func resourceAliyunNetworkAclEntriesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	vpcService := VpcService{client}

	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}

	object, err := vpcService.DescribeNetworkAcl(parts[0])
	if err != nil {
		if errs.NotFoundError(err) {
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}

	var ingress []map[string]interface{}
	if ingressAclEntryList, ok := object["IngressAclEntries"].(map[string]interface{})["IngressAclEntry"].([]interface{}); ok {
		for _, ob := range ingressAclEntryList {
			if v, ok := ob.(map[string]interface{}); ok {
				mapping := map[string]interface{}{
					"description":    v["Description"],
					"source_cidr_ip": v["SourceCidrIp"],
					"entry_type":     "custom",
					"name":           v["NetworkAclEntryName"],
					"policy":         v["Policy"],
					"port":           v["Port"],
					"protocol":       v["Protocol"],
				}
				ingress = append(ingress, mapping)
			}
		}
	}

	var egress []map[string]interface{}
	if egressAclEntryList, ok := object["EgressAclEntries"].(map[string]interface{})["EgressAclEntry"].([]interface{}); ok {
		for _, ob := range egressAclEntryList {
			if v, ok := ob.(map[string]interface{}); ok {
				mapping := map[string]interface{}{
					"description":         v["Description"],
					"destination_cidr_ip": v["DestinationCidrIp"],
					"entry_type":          "custom",
					"name":                v["NetworkAclEntryName"],
					"policy":              v["Policy"],
					"port":                v["Port"],
					"protocol":            v["Protocol"],
				}
				egress = append(egress, mapping)
			}
		}
	}

	d.Set("network_acl_id", object["NetworkAclId"])
	d.Set("egress", egress)
	d.Set("ingress", ingress)

	return nil
}

func resourceAliyunNetworkAclEntriesUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	vpcService := VpcService{client}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	networkAclId := parts[0]
	request := vpc.CreateUpdateNetworkAclEntriesRequest()
	request.RegionId = client.RegionId
	request.NetworkAclId = networkAclId
	if d.HasChange("ingress") {
		ingress := []vpc.UpdateNetworkAclEntriesIngressAclEntries{}
		for _, e := range d.Get("ingress").([]interface{}) {
			ingress = append(ingress, vpc.UpdateNetworkAclEntriesIngressAclEntries{
				Protocol:            e.(map[string]interface{})["protocol"].(string),
				Port:                e.(map[string]interface{})["port"].(string),
				SourceCidrIp:        e.(map[string]interface{})["source_cidr_ip"].(string),
				NetworkAclEntryName: e.(map[string]interface{})["name"].(string),
				EntryType:           e.(map[string]interface{})["entry_type"].(string),
				Policy:              e.(map[string]interface{})["policy"].(string),
				Description:         e.(map[string]interface{})["description"].(string),
			})
		}
		request.IngressAclEntries = &ingress
		request.UpdateIngressAclEntries = requests.NewBoolean(true)
	}

	if d.HasChange("egress") {
		egress := []vpc.UpdateNetworkAclEntriesEgressAclEntries{}
		for _, e := range d.Get("egress").([]interface{}) {
			egress = append(egress, vpc.UpdateNetworkAclEntriesEgressAclEntries{
				Protocol:            e.(map[string]interface{})["protocol"].(string),
				Port:                e.(map[string]interface{})["port"].(string),
				DestinationCidrIp:   e.(map[string]interface{})["destination_cidr_ip"].(string),
				NetworkAclEntryName: e.(map[string]interface{})["name"].(string),
				EntryType:           e.(map[string]interface{})["entry_type"].(string),
				Policy:              e.(map[string]interface{})["policy"].(string),
				Description:         e.(map[string]interface{})["description"].(string),
			})
		}
		request.EgressAclEntries = &egress
		request.UpdateEgressAclEntries = requests.NewBoolean(true)
	}
	// Check the network acl status.
	if err := vpcService.WaitForNetworkAcl(networkAclId, Available, DefaultTimeout); err != nil {
		return errs.WrapError(err)
	}
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := client.VpcSdkRpc(request, vpc.CreateUpdateNetworkAclEntriesResponse())
		//Waiting for deleting the network acl entries
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"TaskConflict"}) {
				return retry.RetryableError(err)
			}
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	return vpcService.WaitForNetworkAcl(networkAclId, Available, DefaultTimeout)
}

func resourceAliyunNetworkAclEntriesDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*connectivity.AliyunClient)
	vpcService := VpcService{client}
	parts, err := helper.ParseResourceId(d.Id(), 2)
	if err != nil {
		return errs.WrapError(err)
	}
	networkAclId := parts[0]

	request := vpc.CreateUpdateNetworkAclEntriesRequest()
	request.RegionId = client.RegionId
	request.NetworkAclId = networkAclId
	ingress := []vpc.UpdateNetworkAclEntriesIngressAclEntries{}
	egress := []vpc.UpdateNetworkAclEntriesEgressAclEntries{}
	request.IngressAclEntries = &ingress
	request.EgressAclEntries = &egress
	request.UpdateIngressAclEntries = requests.NewBoolean(true)
	request.UpdateEgressAclEntries = requests.NewBoolean(true)
	// Check the network acl status.
	if err := vpcService.WaitForNetworkAcl(networkAclId, Available, DefaultTimeout); err != nil {
		return errs.WrapError(err)
	}
	err = retry.Retry(5*time.Minute, func() *retry.RetryError {
		raw, err := client.VpcSdkRpc(request, vpc.CreateUpdateNetworkAclEntriesResponse())
		//Waiting for deleting the network acl entries
		if err != nil {
			if errs.IsExpectedErrors(err, []string{"TaskConflict"}) {
				return retry.RetryableError(err)
			}
		}
		logs.AddDebug(request.GetActionName(), raw, request.RpcRequest, request)
		return nil
	})
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), request.GetActionName(), errs.AlibabaCloudSdkGoERROR)
	}
	return vpcService.WaitForNetworkAcl(networkAclId, Available, DefaultTimeout)
}
