package privatelink

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// vpcEndpointServiceUser is the normalized form of a service user whitelist
// entry: the service normalizes account-level ARNs (acs:ram:*:<user_id>:*)
// into UserId entries that also show up in the UserARNs view, while pure ARN
// entries such as "*" have no user_id.
type vpcEndpointServiceUser struct {
	userId  string
	userArn string
}

const vpcEndpointServiceUsersMaxPages = 100

func DataSourceVpcEndpointServiceUsers() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceAlicloudPrivatelinkVpcEndpointServiceUsersRead,
		Schema: map[string]*schema.Schema{
			"service_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"user_id": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"user_arn": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"user_list_type": {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Users", "UserARNs"}, false),
			},
			"ids": {
				Type:     schema.TypeList,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			},
			"output_file": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"users": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"user_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"user_arn": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataSourceAlicloudPrivatelinkVpcEndpointServiceUsersRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*client.AliyunClient)

	action := "ListVpcEndpointServiceUsers"
	serviceId := d.Get("service_id").(string)
	userIdFilter := ""
	if v, ok := d.GetOk("user_id"); ok {
		userIdFilter = v.(string)
	}
	userArnFilter := ""
	if v, ok := d.GetOk("user_arn"); ok {
		userArnFilter = v.(string)
	}
	userListType := ""
	if v, ok := d.GetOk("user_list_type"); ok {
		userListType = v.(string)
	}

	records := make([]vpcEndpointServiceUser, 0)
	seen := make(map[string]int)
	appendRecord := func(user vpcEndpointServiceUser) {
		key := "uid:" + user.userId
		if user.userId == "" {
			key = "arn:" + user.userArn
		}
		if i, ok := seen[key]; ok {
			// The UserARNs view is authoritative for the ARN; the Users view
			// only synthesizes acs:ram:*:<user_id>:*.
			if user.userArn != "" && records[i].userArn != user.userArn {
				records[i].userArn = user.userArn
			}
			return
		}
		seen[key] = len(records)
		records = append(records, user)
	}

	// listServiceUsers paginates through one view of the whitelist; the
	// UserListType and filter arguments are part of the caller's query. When
	// keyRequired is false the list is a supplementary view in the merged
	// default query and a server that omits its key degrades to an empty
	// list instead of failing the data source; paging still follows NextToken
	// so later pages are not silently dropped.
	listServiceUsers := func(query map[string]interface{}, listKey string, keyRequired bool) ([]interface{}, error) {
		var entries []interface{}
		seenTokens := make(map[string]bool)
		for page := 1; ; page++ {
			response, err := helper.RetryWithPolicy(context.Background(), 1*time.Minute, helper.DefaultReadPolicy(),
				func() (map[string]interface{}, error) {
					return client.RpcPost("Privatelink", "2020-04-15", action, nil, query, false)
				})
			if err != nil {
				return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_users", action, errs.AlibabaCloudSdkGoERROR)
			}
			logs.AddDebug(action, response, query)

			resp, exists := response[listKey]
			if !exists {
				if keyRequired {
					return nil, errs.WrapErrorf(fmt.Errorf("ListVpcEndpointServiceUsers response is missing %s", listKey), errs.FailedGetAttributeMsg, action, listKey, response)
				}
				// A page without the supplementary list key counts as an
				// empty page; keep following NextToken to the next page.
			} else {
				result, ok := resp.([]interface{})
				if !ok {
					return nil, errs.WrapErrorf(fmt.Errorf("ListVpcEndpointServiceUsers returned %s as %T, want an array", listKey, resp), errs.DataDefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_users", action, errs.ProviderERROR)
				}
				entries = append(entries, result...)
			}

			nextToken, err := vpcEndpointServiceUsersNextToken(action, response)
			if err != nil {
				return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_users", action, errs.ProviderERROR)
			}
			if nextToken == "" {
				break
			}
			// A repeated cursor means the traversal is stuck; erroring
			// keeps a looping server from being reported as a complete
			// list, the same guard DescribePrivateLinkVpcEndpointServiceUser
			// applies.
			if seenTokens[nextToken] {
				return nil, errs.WrapErrorf(fmt.Errorf("ListVpcEndpointServiceUsers returned a repeated NextToken %q", nextToken), errs.DataDefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_users", action, errs.ProviderERROR)
			}
			if page >= vpcEndpointServiceUsersMaxPages {
				return nil, errs.WrapErrorf(fmt.Errorf("ListVpcEndpointServiceUsers pagination exceeded %d pages without terminating", vpcEndpointServiceUsersMaxPages), errs.DataDefaultErrorMsg, "alicloud_privatelink_vpc_endpoint_service_users", action, errs.ProviderERROR)
			}
			seenTokens[nextToken] = true
			query["NextToken"] = nextToken
		}
		return entries, nil
	}

	// With user_list_type unset both views are merged and deduplicated by
	// user_id: the same account shows up in Users as <user_id> and in
	// UserARNs as acs:ram:*:<user_id>:*.
	if userListType == "" || userListType == "Users" {
		usersQuery := map[string]interface{}{
			"RegionId":     client.RegionId,
			"ServiceId":    serviceId,
			"UserListType": "Users",
			"MaxResults":   helper.PageSizeLarge,
		}
		if userIdFilter != "" {
			usersQuery["UserId"] = userIdFilter
		}
		entries, err := listServiceUsers(usersQuery, "Users", true)
		if err != nil {
			return err
		}
		for _, raw := range entries {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			// The Users view carries UserId per entry; an entry without it
			// does not identify a member and must not surface as user_id "0".
			if item["UserId"] == nil {
				continue
			}
			userIdInt, valid := privateLinkEndpointServiceUserUid(item["UserId"])
			if !valid {
				return fmt.Errorf("ListVpcEndpointServiceUsers returned an invalid UserId %v", item["UserId"])
			}
			userId := strconv.FormatInt(userIdInt, 10)
			appendRecord(vpcEndpointServiceUser{
				userId:  userId,
				userArn: fmt.Sprintf(privateLinkUserArnTemplate, userId),
			})
		}
	}
	if userListType == "" || userListType == "UserARNs" {
		arnsQuery := map[string]interface{}{
			"RegionId":     client.RegionId,
			"ServiceId":    serviceId,
			"UserListType": "UserARNs",
			"MaxResults":   helper.PageSizeLarge,
		}
		if userArnFilter != "" {
			arnsQuery["UserARN"] = userArnFilter
		}
		entries, err := listServiceUsers(arnsQuery, "UserARNs", userListType == "UserARNs")
		if err != nil {
			return err
		}
		for _, raw := range entries {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if item["UserARN"] == nil {
				continue
			}
			userArn := fmt.Sprint(item["UserARN"])
			user := vpcEndpointServiceUser{userArn: userArn}
			if item["UserId"] != nil {
				userIdInt, valid := privateLinkEndpointServiceUserUid(item["UserId"])
				if !valid {
					return fmt.Errorf("ListVpcEndpointServiceUsers returned an invalid UserId %v", item["UserId"])
				}
				user.userId = strconv.FormatInt(userIdInt, 10)
			} else if userId := userIdFromUserARN(userArn); userId != "" {
				user.userId = userId
			}
			appendRecord(user)
		}
	}

	// The UserId and UserARN server filters only work on their own view, so
	// the authoritative filtering happens here; the UserARN filter also
	// accepts a plain uid, which the service converts to acs:ram:*:<uid>:*.
	ids := make([]string, 0)
	s := make([]map[string]interface{}, 0)
	for _, user := range records {
		if userIdFilter != "" && user.userId != userIdFilter {
			continue
		}
		if userArnFilter != "" && user.userArn != userArnFilter && user.userId != userArnFilter {
			continue
		}
		id := fmt.Sprint(serviceId, ":", user.userId)
		if user.userId == "" {
			// Pure ARN entries keep the three-segment id used by the resource.
			id = fmt.Sprint(serviceId, "::", user.userArn)
		}
		mapping := map[string]interface{}{
			"id":       id,
			"user_id":  user.userId,
			"user_arn": user.userArn,
		}
		ids = append(ids, id)
		s = append(s, mapping)
	}

	d.SetId(helper.DataResourceIdHash(ids))
	if err := d.Set("ids", ids); err != nil {
		return errs.WrapError(err)
	}

	if err := d.Set("users", s); err != nil {
		return errs.WrapError(err)
	}
	if output, ok := d.GetOk("output_file"); ok && output.(string) != "" {
		helper.WriteToFile(output.(string), s)
	}

	return nil
}

// vpcEndpointServiceUsersNextToken treats a missing key or empty string as the final page and rejects non-string values.
func vpcEndpointServiceUsersNextToken(action string, response map[string]interface{}) (string, error) {
	raw, ok := response["NextToken"]
	if !ok {
		return "", nil
	}
	token, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("unexpected %s NextToken type %T", action, raw)
	}
	return token, nil
}
