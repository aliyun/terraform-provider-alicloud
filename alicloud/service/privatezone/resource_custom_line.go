package privatezone

import (
	"context"
	"fmt"
	"log"
	"net/netip"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func ResourceCustomLine() *schema.Resource {
	return &schema.Resource{
		Create: resourceCustomLineCreate,
		Read:   resourceCustomLineRead,
		Update: resourceCustomLineUpdate,
		Delete: resourceCustomLineDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(1 * time.Minute),
			Update: schema.DefaultTimeout(1 * time.Minute),
			Delete: schema.DefaultTimeout(1 * time.Minute),
		},
		Schema: map[string]*schema.Schema{
			"custom_line_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"ipv4s": {
				Type:     schema.TypeSet,
				Required: true,
				MinItems: 1,
				// Elements are compared in their normalized form, so "1.1.1.1" and "1.1.1.1-1.1.1.1" are one range.
				Set: func(v interface{}) int {
					return schema.HashString(normalizeIpv4Range(v.(string)))
				},
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validateIpv4Range,
				},
			},
		},
	}
}

// parseIpv4Range reads "IP" or "StartIP-EndIP" and returns the start and end address.
func parseIpv4Range(s string) (start, end netip.Addr, err error) {
	parts := strings.Split(strings.TrimSpace(s), "-")
	if len(parts) > 2 {
		return start, end, fmt.Errorf("%q is not an IPv4 address or a StartIP-EndIP range", s)
	}
	addrs := make([]netip.Addr, 0, 2)
	for _, p := range parts {
		a, perr := netip.ParseAddr(strings.TrimSpace(p))
		if perr != nil || !a.Is4() {
			return start, end, fmt.Errorf("%q is not an IPv4 address or a StartIP-EndIP range", s)
		}
		addrs = append(addrs, a)
	}
	if len(addrs) == 2 && addrs[1].Less(addrs[0]) {
		return start, end, fmt.Errorf("%q: the end address is lower than the start address", s)
	}
	return addrs[0], addrs[len(addrs)-1], nil
}

func validateIpv4Range(i interface{}, k string) (warnings []string, errors []error) {
	if _, _, err := parseIpv4Range(i.(string)); err != nil {
		errors = append(errors, fmt.Errorf("%s: %w", k, err))
	}
	return
}

// normalizeIpv4Range gives one form per range: "IP" for a single address, "StartIP-EndIP" otherwise.
func normalizeIpv4Range(s string) string {
	start, end, err := parseIpv4Range(s)
	if err != nil {
		return strings.TrimSpace(s)
	}
	if start == end {
		return start.String()
	}
	return start.String() + "-" + end.String()
}

func customLineIpv4sRequest(d *schema.ResourceData, request map[string]interface{}) {
	for index, v := range convert.ConvertToInterfaceArray(d.Get("ipv4s")) {
		request[fmt.Sprintf("Ipv4s.%d", index+1)] = normalizeIpv4Range(v.(string))
	}
}

func resourceCustomLineCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error
	action := "AddCustomLine"
	request := map[string]interface{}{
		"Name": d.Get("custom_line_name"),
	}
	customLineIpv4sRequest(d, request)
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutCreate), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("pvtz", "2018-01-01", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "alicloud_pvtz_custom_line", action, errs.AlibabaCloudSdkGoERROR)
	}
	d.SetId(fmt.Sprint(response["LineId"]))

	return resourceCustomLineRead(d, meta)
}

func resourceCustomLineRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	pvtzService := Service{client}
	object, err := pvtzService.DescribeCustomLine(d.Id())
	if err != nil {
		if errs.NotFoundError(err) {
			log.Printf("[DEBUG] Resource alicloud_pvtz_custom_line pvtzService.DescribeCustomLine Failed!!! %s", err)
			d.SetId("")
			return nil
		}
		return errs.WrapError(err)
	}
	d.Set("custom_line_name", object["Name"])
	ranges := make([]interface{}, 0)
	if list, ok := object["Ipv4s"].(map[string]interface{}); ok {
		// The wrapped form {"Ipv4": [...]} is what the RPC gateway returns for list fields.
		object["Ipv4s"] = list["Ipv4"]
	}
	if list, ok := object["Ipv4s"].([]interface{}); ok {
		for _, v := range list {
			ranges = append(ranges, normalizeIpv4Range(fmt.Sprint(v)))
		}
	}
	d.Set("ipv4s", ranges)
	return nil
}

func resourceCustomLineUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error
	action := "UpdateCustomLine"
	// Ipv4s is required by UpdateCustomLine, so both fields go out on every update.
	request := map[string]interface{}{
		"LineId": d.Id(),
		"Name":   d.Get("custom_line_name"),
	}
	customLineIpv4sRequest(d, request)
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutUpdate), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("pvtz", "2018-01-01", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return resourceCustomLineRead(d, meta)
}

func resourceCustomLineDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)
	var response map[string]interface{}
	var err error
	action := "DeleteCustomLine"
	request := map[string]interface{}{
		"LineId": d.Id(),
	}
	response, err = helper.RetryWithPolicy(context.Background(), d.Timeout(schema.TimeoutDelete), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return client.RpcPost("pvtz", "2018-01-01", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, d.Id(), action, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}
