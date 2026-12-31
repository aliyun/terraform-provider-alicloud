package fc

import (
	"fmt"
	"regexp"

	"github.com/aliyun/fc-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// fcCustomDomainsMaxPages bounds the ListCustomDomains NextToken walk so a
// non-terminating token cannot loop forever; reaching the cap returns an error
// instead of a silently partial result.
const fcCustomDomainsMaxPages = 1000

func dataSourceAlicloudFcCustomDomains() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudFcCustomDomainsRead,

		Schema: map[string]*schema.Schema{
			"name_regex": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsValidRegExp,
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"ids": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			// Computed values
			"names": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"domains": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"domain_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"protocol": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"account_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"api_version": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"created_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"last_modified_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"route_config": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"path": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"service_name": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"function_name": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"qualifier": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"methods": {
										Type:     schema.TypeList,
										Computed: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
						"cert_config": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"cert_name": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"certificate": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudFcCustomDomainsRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	idsMap := make(map[string]string)
	if v, ok := d.GetOk("ids"); ok {
		for _, vv := range v.([]interface{}) {
			if vv == nil {
				continue
			}
			idsMap[vv.(string)] = vv.(string)
		}
	}

	var ids []string
	var names []string
	var customDomainMappings []map[string]interface{}
	nextToken := ""
	for page := 1; page <= fcCustomDomainsMaxPages; page++ {
		request := fc.NewListCustomDomainsInput()
		if nextToken != "" {
			request.NextToken = &nextToken
		}
		var requestInfo *fc.Client
		raw, err := client.WithFcClient(func(fcClient *fc.Client) (interface{}, error) {
			requestInfo = fcClient
			return fcClient.ListCustomDomains(request)
		})
		if err != nil {
			return errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_fc_custom_domains", "ListCustomDomains", errs.FcGoSdk)
		}
		logs.AddDebug("ListCustomDomains", raw, requestInfo, request)
		response, _ := raw.(*fc.ListCustomDomainsOutput)
		// A nil response (e.g. a typed-nil or missing payload) must not be
		// dereferenced below; treat it as no results.
		if response == nil {
			break
		}

		// An empty CustomDomains page is not a pagination terminator: ListCustomDomains
		// is token-based, so an empty page with a non-empty NextToken must still be
		// followed until the token is empty.
		for _, domain := range response.CustomDomains {
			if domain == nil {
				continue
			}
			// The FC ListCustomDomains response may omit several domain-level and
			// route pointer fields. Dereferencing them directly caused a nil
			// pointer panic (GitHub issue #9166); resolve them nil-safely so empty
			// values surface as empty strings instead.
			domainName := derefString(domain.DomainName)
			mapping := map[string]interface{}{
				"id":                 domainName,
				"domain_name":        domainName,
				"account_id":         derefString(domain.AccountID),
				"protocol":           derefString(domain.Protocol),
				"api_version":        derefString(domain.APIVersion),
				"created_time":       domain.CreatedTime,
				"last_modified_time": domain.LastModifiedTime,
			}

			var routeConfigMappings []map[string]interface{}
			if domain.RouteConfig != nil {
				for _, v := range domain.RouteConfig.Routes {
					routeConfigMappings = append(routeConfigMappings, map[string]interface{}{
						"path":          derefString(v.Path),
						"service_name":  derefString(v.ServiceName),
						"function_name": derefString(v.FunctionName),
						"qualifier":     derefString(v.Qualifier),
						"methods":       v.Methods,
					})
				}
			}
			mapping["route_config"] = routeConfigMappings

			var certConfigMappings []map[string]interface{}
			if domain.CertConfig != nil && domain.CertConfig.CertName != nil {
				certConfigMappings = append(certConfigMappings, map[string]interface{}{
					"cert_name":   *domain.CertConfig.CertName,
					"certificate": derefString(domain.CertConfig.Certificate),
				})
			}
			mapping["cert_config"] = certConfigMappings

			// Filter by name.
			nameRegex, ok := d.GetOk("name_regex")
			if ok && nameRegex.(string) != "" {
				var r *regexp.Regexp
				if nameRegex != "" {
					r, err = regexp.Compile(nameRegex.(string))
					if err != nil {
						return errs.WrapError(err)
					}
				}
				if r != nil && !r.MatchString(domainName) {
					continue
				}
			}
			// Filter by id.
			if len(idsMap) > 0 {
				if _, ok := idsMap[domainName]; !ok {
					continue
				}
			}
			customDomainMappings = append(customDomainMappings, mapping)
			ids = append(ids, domainName)
			names = append(names, domainName)
		}

		nextToken = ""
		if response.NextToken != nil {
			nextToken = *response.NextToken
		}
		if nextToken == "" {
			break
		}
		if page == fcCustomDomainsMaxPages {
			return errs.WrapErrorf(
				fmt.Errorf("ListCustomDomains returned a non-empty NextToken for %d consecutive pages, so pagination did not terminate", fcCustomDomainsMaxPages),
				errs.DataDefaultErrorMsg, "alicloud_fc_custom_domains", "ListCustomDomains", errs.FcGoSdk)
		}
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("domains", customDomainMappings); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}
	if err := d.Set("names", names); err != nil {
		return errs.WrapError(err)
	}

	// create a json file in current directory and write data source to it.
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), customDomainMappings)
	}
	return nil
}

// derefString safely dereferences an FC custom domain pointer string field,
// returning an empty string when the pointer is nil. The ListCustomDomains
// response may omit domain-level and route pointer fields; direct dereferences
// caused a nil pointer panic in the data source Read (GitHub issue #9166).
func derefString(p *string) string {
	if p != nil {
		return *p
	}
	return ""
}
