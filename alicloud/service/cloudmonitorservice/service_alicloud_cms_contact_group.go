// This file is hand-written from the Cms 2024-03-30 CloudSpec ContactGroup definitions.
package cloudmonitorservice

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
)

// The ListContactGroups page size used by contact group reads and the contact
// groups data source. The pagination loop stops at the first shorter page, and
// contactGroupsMaxPages bounds a loop that never shrinks: CMS contact group
// quotas are far below this, so hitting it means the endpoint ignored the page
// parameters and returning the accumulated rows would silently be partial.
const (
	contactGroupsPageSize   = 100
	contactGroupsMaxPages   = 1000
	contactGroupsListAction = "ListContactGroups"
)

// contactGroupRetryCodes lists the Cms error codes that are retried on top of
// the shared retry policies: the CMS 417 FrequencyLimit rejection is neither
// 429 nor a "Throttling" substring, so a contact group write that trips the
// account-level rate limit would otherwise fail hard instead of waiting and
// retrying. Contact group writes share the contact rate budget, and the docs
// example pipeline creates contacts from several changed documents at once and
// reliably trips it. Registered via WithExtraCodes the class is retried
// without budget within the operation timeout.
var contactGroupRetryCodes = []string{"FrequencyLimit"}

// DescribeCmsContactGroupWithId reads one contact group by id via
// ListContactGroups with a server-side contactGroupIds filter. The listing is
// not narrowed by workspace because callers such as the sweeper and the destroy
// checks have no state to draw a workspace from and need the widest view. An
// absent group is reported as a NotFound error so the standard ACC check
// helpers can classify it as destroyed.
func (s *CmsServiceV2) DescribeCmsContactGroupWithId(ctx context.Context, id string) (map[string]interface{}, error) {
	object, err := contactGroupFind(ctx, s.client, id, nil)
	if err != nil {
		return nil, err
	}
	if object == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Cms:ContactGroup", id), errs.NotFoundMsg, id)
	}
	return object, nil
}

// DescribeCmsContactGroups returns every contact group of the account, used
// by the sweeper and any caller that needs an unfiltered listing. The
// workspace filter is left unset so groups of every workspace are swept.
func (s *CmsServiceV2) DescribeCmsContactGroups(ctx context.Context) ([]map[string]interface{}, error) {
	return contactGroupsList(ctx, s.client, nil, nil, nil, nil)
}

// DeleteCmsContactGroupWithId deletes one contact group via
// DeleteContactGroups with a single-element contactGroupIds filter; the API
// takes no workspace parameter, so the id list is the only scoping. A NotFound
// error is returned as nil so deleting an already-absent group stays
// idempotent.
func (s *CmsServiceV2) DeleteCmsContactGroupWithId(ctx context.Context, id string) error {
	query := map[string]*string{
		"contactGroupIds": contactGroupIdsQuery([]string{id}),
	}
	// Fail fast on a pre-cancelled context: sending DeleteContactGroups after
	// the caller has cancelled could delete a group nobody will read back.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return errs.WrapErrorf(fmt.Errorf("DeleteContactGroups was not sent: %v", ctxErr), errs.DefaultErrorMsg, id, contactGroupDeletePath, errs.AlibabaCloudSdkGoERROR)
	}
	response, err := helper.RetryWithPolicy(ctx, 5*time.Minute,
		helper.DefaultWritePolicy().WithExtraCodes(contactGroupRetryCodes...),
		func() (map[string]interface{}, error) {
			// autoRetry=false keeps helper.RetryWithPolicy the single owner of retries.
			return s.client.RoaDelete(contactGroupProduct, contactGroupAPIVersion, contactGroupDeletePath, query, nil, nil, false)
		})
	logs.AddDebug("DeleteContactGroups", response, query)
	if err != nil {
		if errs.IsTypedNotFound(err) || errs.IsResponseCodeNotFound(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, contactGroupDeletePath, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// contactGroupFind returns the ListContactGroups entry whose contactGroupId
// equals id, or nil when no such group exists. The id filter is sent to the
// server, and an exact client-side match guards against a server that ignores
// the filter and returns the whole collection. workspace narrows the listing
// to that workspace; a nil workspace keeps the widest view, and the widest
// view crosses workspaces: ListContactGroups without a workspace filter
// returns groups of every workspace and reports the workspace of the groups
// outside the default one, so an imported group is found before its workspace
// is known and the read-back converges.
func contactGroupFind(ctx context.Context, client *connectivity.AliyunClient, id string, workspace *string) (map[string]interface{}, error) {
	ids := []string{id}
	include := func(object map[string]interface{}) bool {
		return contactGroupObjectID(object) == id
	}
	items, err := contactGroupsList(ctx, client, &ids, nil, workspace, include)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}
	return items[0], nil
}

// contactGroupObjectID extracts the string contactGroupId from one
// ListContactGroups entry.
func contactGroupObjectID(object map[string]interface{}) string {
	s, _ := object["contactGroupId"].(string)
	return s
}

// contactGroupsList reads the filtered contact groups across pages. include
// is optional and lets the caller keep only entries of interest, such as the
// entry whose contactGroupId equals the requested id.
func contactGroupsList(ctx context.Context, client *connectivity.AliyunClient, idsFilter *[]string, name, workspace *string, include func(map[string]interface{}) bool) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	for pageNumber := 1; pageNumber <= contactGroupsMaxPages; pageNumber++ {
		query := map[string]*string{
			"pageSize":   helper.StringPointer(fmt.Sprintf("%d", contactGroupsPageSize)),
			"pageNumber": helper.StringPointer(fmt.Sprintf("%d", pageNumber)),
		}
		if idsFilter != nil {
			query["contactGroupIds"] = contactGroupIdsQuery(*idsFilter)
		}
		if name != nil && *name != "" {
			query["name"] = name
		}
		if workspace != nil && *workspace != "" {
			query["workspace"] = workspace
		}

		response, err := contactGroupsCallList(ctx, client, query)
		if err != nil {
			return nil, err
		}
		page := contactGroupsItems(response)
		for _, object := range page {
			if include == nil || include(object) {
				items = append(items, object)
			}
		}
		if len(page) < contactGroupsPageSize {
			return items, nil
		}
	}
	return nil, fmt.Errorf("%s returned a full page for %d consecutive requests (PageSize=%d), so pagination did not terminate; the result was not returned because it would be incomplete", contactGroupsListAction, contactGroupsMaxPages, contactGroupsPageSize)
}

// contactGroupsCallList performs one retried ListContactGroups call. The
// listing serves the contact group resource read path as well as the contact
// groups data source, so a failed call reports the Cms:ContactGroup entity
// instead of claiming a data source read and misleading the resource-side
// Create/Read/Update failure triage.
func contactGroupsCallList(ctx context.Context, client *connectivity.AliyunClient, query map[string]*string) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, 2*time.Minute,
		helper.DefaultReadPolicy().WithExtraCodes(contactGroupRetryCodes...),
		func() (map[string]interface{}, error) {
			// RoaGetNoRetry disables the SDK auto-retry so RetryWithPolicy is the
			// single owner of retries. ListContactGroups is served from the plural
			// /contactGroups path, unlike CreateContactGroup which uses the
			// singular /contactGroup.
			return client.RoaGetNoRetry(contactGroupProduct, contactGroupAPIVersion, contactGroupListPath, query, nil, nil)
		})
	logs.AddDebug(contactGroupsListAction, response, query)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "Cms:ContactGroup", contactGroupsListAction, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// contactGroupsItems parses the contactGroups array of a ListContactGroups
// response. A missing key or an empty array yields an empty slice, not an
// error.
func contactGroupsItems(response map[string]interface{}) []map[string]interface{} {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return items
	}
	list, ok := response["contactGroups"].([]interface{})
	if !ok {
		return items
	}
	for _, v := range list {
		if object, ok := v.(map[string]interface{}); ok {
			items = append(items, object)
		}
	}
	return items
}
