package sslcertificateservice

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

func dataSourceAliCloudSslCertificatesServiceCertificates() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAliCloudSslCertificatesServiceCertificatesRead,
		Schema: map[string]*schema.Schema{
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"keyword": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"enable_details": {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"names": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"certificates": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cert_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"certificate_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"fingerprint": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"common": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"sans": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"org_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"issuer": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"country": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"province": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"city": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"expired": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"start_date": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"end_date": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"cert": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"key": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"buy_in_aliyun": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"name": {
							Type:       schema.TypeString,
							Computed:   true,
							Deprecated: "Field `name` has been deprecated from provider version 1.129.0. New field `certificate_name` instead.",
						},
					},
				},
			},
			"lang": {
				Type:       schema.TypeString,
				Optional:   true,
				Deprecated: "Field `lang` has been deprecated from provider version 1.232.0.",
			},
		},
	}
}

// formatCertificateId renders a certificate id as plain decimal digits.
// ListUserCertificateOrder types CertificateId as a JSON number, and the form
// it takes in Go depends on the decoding path: the shared RpcPost path keeps
// json.Number, while the context-aware and V4 paths decode to float64. On the
// float64 form fmt.Sprint renders any id >= 1e6 in scientific notation, so the
// ids filter would never match and the id/cert_id outputs would not line up
// with the plain-digit ids this data source has always published. The ids also
// exceed 32-bit int, so the parse must stay 64-bit wide on the 386/arm release
// targets. The same id arrives as a string on other APIs of this product, so
// convert.FormatInt64 normalises whichever form comes back.
//
// An item whose CertificateId is missing, empty, zero or not an integer has no
// usable certificate: GetUserCertificateDetail only accepts a positive id, and
// formatting such a value would collapse it to "0". The second return value
// reports whether the item carries a usable id; callers skip the item instead
// of aborting the whole Read or publishing "0" as a real certificate id.
func formatCertificateId(raw interface{}) (string, bool) {
	id, err := convert.FormatInt64(raw)
	if err != nil || id <= 0 {
		return "", false
	}
	return strconv.FormatInt(id, 10), true
}

func dataSourceAliCloudSslCertificatesServiceCertificatesRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	action := "ListUserCertificateOrder"
	request := make(map[string]interface{})
	request["OrderType"] = "CERT"
	request["ShowSize"] = helper.PageSizeLarge
	request["CurrentPage"] = 1

	if v, ok := d.GetOk("keyword"); ok {
		request["Keyword"] = v
	}

	var objects []map[string]interface{}
	idsMap := make(map[string]string)
	if v, ok := d.GetOk("ids"); ok {
		for _, vv := range v.([]interface{}) {
			if vv == nil {
				continue
			}
			idsMap[vv.(string)] = vv.(string)
		}
	}

	var certificateNameRegex *regexp.Regexp
	if v, ok := d.GetOk("name_regex"); ok {
		r, err := regexp.Compile(v.(string))
		if err != nil {
			return errs.WrapError(err)
		}
		certificateNameRegex = r
	}

	var response map[string]interface{}
	var err error
	for {
		wait := helper.IncrementalWait(3*time.Second, 3*time.Second)
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			response, err = client.RpcPost("cas", "2020-04-07", action, nil, request, true)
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
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_ssl_certificates_service_certificates", action, errs.AlibabaCloudSdkGoERROR)
		}

		resp, err := jsonpath.Get("$.CertificateOrderList", response)
		if err != nil {
			return errs.WrapErrorf(err, errs.FailedGetAttributeMsg, action, "$.CertificateOrderList", response)
		}

		result, _ := resp.([]interface{})
		for _, v := range result {
			item := v.(map[string]interface{})
			certificateId, usable := formatCertificateId(item["CertificateId"])
			if !usable {
				// The order carries no usable certificate id (missing, empty,
				// zero or unparsable). Nothing here can match the ids filter
				// or be published, so skip the item and keep scanning the
				// remaining orders instead of failing the whole data source.
				continue
			}
			if len(idsMap) > 0 {
				if _, ok := idsMap[certificateId]; !ok {
					continue
				}
			}

			if certificateNameRegex != nil && !certificateNameRegex.MatchString(fmt.Sprint(item["Name"])) {
				continue
			}

			objects = append(objects, item)
		}

		if len(result) < request["ShowSize"].(int) {
			break
		}

		request["CurrentPage"] = request["CurrentPage"].(int) + 1
	}

	ids := make([]string, 0)
	names := make([]interface{}, 0)
	s := make([]map[string]interface{}, 0)
	for _, object := range objects {
		certificateId, usable := formatCertificateId(object["CertificateId"])
		if !usable {
			// Unreachable for items collected by the loop above; keep the
			// guard so the published attributes and the detail query never
			// see a "0" id even if the two loops ever drift apart.
			continue
		}
		mapping := map[string]interface{}{
			"id":               certificateId,
			"cert_id":          certificateId,
			"certificate_name": object["Name"],
			"fingerprint":      object["Fingerprint"],
			"common":           object["CommonName"],
			"sans":             object["Sans"],
			"org_name":         object["OrgName"],
			"issuer":           object["Issuer"],
			"country":          object["Country"],
			"province":         object["Province"],
			"city":             object["City"],
			"expired":          object["Expired"],
			"start_date":       object["StartDate"],
			"end_date":         object["EndDate"],
			"name":             object["Name"],
		}

		ids = append(ids, certificateId)
		names = append(names, object["Name"])

		if detailedEnabled := d.Get("enable_details"); !detailedEnabled.(bool) {
			s = append(s, mapping)
			continue
		}

		casService := CasService{client}

		describeUserCertificateDetail, err := casService.DescribeSslCertificatesServiceCertificate(certificateId)
		if err != nil {
			return errs.WrapError(err)
		}

		mapping["cert"] = describeUserCertificateDetail["Cert"]
		mapping["key"] = describeUserCertificateDetail["Key"]
		mapping["buy_in_aliyun"] = describeUserCertificateDetail["BuyInAliyun"]

		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))

	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("certificates", s); err != nil {
		return errs.WrapError(err)
	}

	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}
