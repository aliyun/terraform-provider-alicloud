package bailian

import (
	"fmt"
	"strconv"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

// DescribeWorkspaceMember reads a single organization member. There is no
// GetMember API, so Read uses ListOrganizationMembers and selects the item
// whose AccountId equals the resource id. The fuzzy Name filter (matching
// accountName/email) is preferred because it returns smaller pages, but the
// display name is mutable: a member renamed out-of-band no longer matches the
// filter and a filtered-only pass would report a false NotFound (dropping a
// still-existing member from the state). When the filtered pass finds nothing,
// retry once without the Name filter and match on the immutable AccountId.
func (s *Service) DescribeWorkspaceMember(accountName, id string) (map[string]interface{}, error) {
	object, err := s.listOrganizationMembers(accountName, id)
	if err != nil {
		return nil, err
	}
	if object == nil && accountName != "" {
		object, err = s.listOrganizationMembers("", id)
		if err != nil {
			return nil, err
		}
	}
	if object == nil {
		return nil, errs.WrapErrorf(errs.NotFoundErr("WorkspaceMember", id), errs.NotFoundMsg, nil)
	}
	return object, nil
}

// listOrganizationMembers pages ListOrganizationMembers with the optional
// fuzzy Name filter and returns the item whose AccountId equals id, or nil
// when no page contains it. Pagination ends when the target appears or every
// page counted by Total has been fetched; without a usable Total a short page
// ends the loop, and a Total that fails to decode is an error rather than a
// silent stop (F-08, F-02).
func (s *Service) listOrganizationMembers(accountName, id string) (map[string]interface{}, error) {
	client := s.client
	pageNum := 1
	pageSize := 100
	fetched := 0
	for {
		// The tokenplan member APIs use PascalCase query/response fields, unlike
		// the camelCase modelstudio/* APIs.
		query := bailianQuery("Name", accountName)
		query["PageNum"] = tea.String(strconv.Itoa(pageNum))
		query["PageSize"] = tea.String(strconv.Itoa(pageSize))
		action := "/tokenplan/organization/members"
		var response map[string]interface{}
		var err error
		wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
		err = retry.Retry(bailianMemberTimeout, func() *retry.RetryError {
			response, err = client.RoaGet(bailianProduct, bailianVersion, action, query, nil, nil) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
			if err != nil {
				if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
					wait()
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			return nil
		})
		logs.AddDebug("ListOrganizationMembers", response, query)
		if err != nil {
			if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) {
				return nil, errs.WrapErrorf(errs.NotFoundErr("WorkspaceMember", id), errs.NotFoundMsg, nil)
			}
			return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListOrganizationMembers", errs.AlibabaCloudSdkGoERROR)
		}
		// F-02: shape-validated extraction — the API always carries "Data",
		// empty results included, so a missing or reshaped container is an
		// error rather than an empty result.
		items, shapeErr := bailianResponseListField(response, "Data")
		if shapeErr != nil {
			return nil, errs.WrapErrorf(shapeErr, errs.DefaultErrorMsg, id, "ListOrganizationMembers", errs.AlibabaCloudSdkGoERROR)
		}
		fetched += len(items)
		for _, item := range items {
			if fmt.Sprint(item["AccountId"]) == id {
				return item, nil
			}
		}
		done, doneErr := bailianMemberPageDone(fetched, pageSize, pageNum, response["Total"])
		if doneErr != nil {
			return nil, errs.WrapErrorf(doneErr, errs.DefaultErrorMsg, id, "ListOrganizationMembers", errs.AlibabaCloudSdkGoERROR)
		}
		if done {
			break
		}
		// An empty page while Total says more entries remain is a pagination
		// anomaly, not the end of the list: the old
		// `len(items) == 0` break silently overrode the authoritative Total
		// and resolved a possibly live member to NotFound, so the resource
		// Read removed it from the state. Surface the conflict as an error
		// the caller reports instead — Total stays the authoritative
		// end-of-list signal (F-02), and an empty page with Total already
		// reconciled breaks above as the normal end.
		if len(items) == 0 {
			return nil, errs.WrapErrorf(
				fmt.Errorf("page %d is empty while Total (%v) exceeds the fetched count (%d)", pageNum, response["Total"], fetched),
				errs.DefaultErrorMsg, id, "ListOrganizationMembers", errs.AlibabaCloudSdkGoERROR)
		}
		pageNum++
	}
	return nil, nil
}

// bailianMemberPageDone reports whether member pagination ends after the
// current page, where fetched counts the items across every page so far.
// Total is authoritative when it decodes to a positive number (probed
// 2026-11-26: an int, with PageSize=100 and no server-side cap): the loop
// ends only once every counted entry has been fetched, so a page shorter
// than pageSize no longer ends it — a capped first page used to end the
// loop early and Read misjudged every member beyond it NotFound (F-02).
// Without a usable Total, a short page remains the authoritative
// end-of-list signal; a malformed Total is an error rather than a silent
// stop-after-first-page (F-08).
func bailianMemberPageDone(fetched, pageSize, pageNum int, rawTotal interface{}) (bool, error) {
	total, err := convert.FormatInt(rawTotal)
	if err != nil {
		return false, err
	}
	if total > 0 {
		return fetched >= total, nil
	}
	return fetched < pageNum*pageSize, nil
}
