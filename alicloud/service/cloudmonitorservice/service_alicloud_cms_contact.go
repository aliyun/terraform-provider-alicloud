// This file is hand-written from the Cms 2024-03-30 CloudSpec Contact definitions.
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

// The ListContacts page size used by contact reads and the contacts data
// source. The pagination loop stops at the first shorter page, and
// contactsMaxPages bounds a loop that never shrinks: CMS contact quotas are
// far below this, so hitting it means the endpoint ignored the page
// parameters and returning the accumulated rows would silently be partial.
const (
	contactsPageSize   = 100
	contactsMaxPages   = 1000
	contactsListAction = "ListContacts"
	// The ROA path of the ListContactGroups endpoint, used to resolve a
	// contact group id before listing the contacts of the group.
	contactsGroupListPath   = "/contactGroups"
	contactsGroupListAction = "ListContactGroups"
	// contactLogMask replaces every sensitive contact channel value in debug
	// logs; the placeholder is chosen so a masked line stays recognizable.
	contactLogMask = "[REDACTED]"
)

// contactRetryCodes lists the Cms error codes that are retried on top of the
// shared retry policies: the CMS 417 FrequencyLimit rejection is neither 429
// nor a "Throttling" substring, so a contact write that trips the account-level
// rate limit would otherwise fail hard instead of waiting and retrying.
// Concurrent contact creations hit this limit in practice — the docs example
// pipeline creates contacts from several changed documents at once and
// reliably trips it. Registered via WithExtraCodes the class is retried
// without budget within the operation timeout.
var contactRetryCodes = []string{"FrequencyLimit"}

// contactSensitiveLogKeys marks the request and response fields that carry
// personal data: an email address, a phone number, its country code, or IM
// account ids. They are masked before a value reaches a debug log line.
// Contact names stay readable: they are the identity a person reading the
// log needs, and this provider logs them as identifiers elsewhere too.
var contactSensitiveLogKeys = map[string]bool{
	"email":     true,
	"phone":     true,
	"phoneCode": true,
	"imUserIds": true,
}

// contactRedacted returns a copy of value with every sensitive key masked, so
// a request or response can be printed in a debug log without exposing
// contact channels. Maps and slices are walked recursively; other values are
// returned unchanged and the input is never mutated. A sensitive value that
// is an empty string stays empty: clearing a channel is expressed as an empty
// string on the wire, and the empty string carries no personal data.
func contactRedacted(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		redacted := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			if contactSensitiveLogKeys[key] {
				if text, ok := item.(string); ok && text == "" {
					redacted[key] = item
				} else {
					redacted[key] = contactLogMask
				}
				continue
			}
			redacted[key] = contactRedacted(item)
		}
		return redacted
	case []interface{}:
		redacted := make([]interface{}, len(typed))
		for i, item := range typed {
			redacted[i] = contactRedacted(item)
		}
		return redacted
	default:
		return value
	}
}

// DescribeCmsContactWithId reads one contact by id via ListContacts with a
// server-side contactIds filter. The listing is not narrowed by workspace
// because callers such as the sweeper and the destroy checks have no state to
// draw a workspace from and need the widest view. An absent contact is
// reported as a NotFound error so the standard ACC check helpers can classify
// it as destroyed.
func (s *CmsServiceV2) DescribeCmsContactWithId(ctx context.Context, id string) (map[string]interface{}, error) {
	object, err := contactFind(ctx, s.client, id, nil)
	if err != nil {
		return nil, err
	}
	if object == nil {
		return object, errs.WrapErrorf(errs.NotFoundErr("Cms:Contact", id), errs.NotFoundMsg, id)
	}
	return object, nil
}

// DescribeCmsContacts returns every contact of the account, used by the
// sweeper and any caller that needs an unfiltered listing. The workspace
// filter is left unset so contacts of every workspace are swept.
func (s *CmsServiceV2) DescribeCmsContacts(ctx context.Context) ([]map[string]interface{}, error) {
	return contactsList(ctx, s.client, nil, nil, nil, nil, nil, nil, false, nil, false)
}

// DeleteCmsContactWithId deletes one contact via DeleteContacts with a
// single-element contactIds filter; the API takes no workspace parameter, so
// the id list is the only scoping. A NotFound error is returned as nil so
// deleting an already-absent contact stays idempotent.
func (s *CmsServiceV2) DeleteCmsContactWithId(ctx context.Context, id string) error {
	query := map[string]*string{
		"contactIds": contactIdsQuery([]string{id}),
	}
	response, err := helper.RetryWithPolicy(ctx, 5*time.Minute,
		helper.DefaultWritePolicy().WithExtraCodes(contactRetryCodes...),
		func() (map[string]interface{}, error) {
			// autoRetry=false keeps helper.RetryWithPolicy the single owner of retries.
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return s.client.RoaDelete(contactProduct, contactAPIVersion, contactDeletePath, query, nil, nil, false)
		})
	logs.AddDebug("DeleteContacts", response, query)
	if err != nil {
		if errs.IsTypedNotFound(err) || errs.IsResponseCodeNotFound(err) {
			return nil
		}
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, id, contactDeletePath, errs.AlibabaCloudSdkGoERROR)
	}
	return nil
}

// contactFind returns the ListContacts entry whose contactId equals id, or nil
// when no such contact exists. The id filter is sent to the server, and an
// exact client-side match guards against a server that ignores the filter and
// returns the whole collection. The match also ends the paging: the search is
// single-entry, so the first hit completes it. workspace narrows the listing
// to that workspace; a nil workspace keeps the widest view, and the widest
// view crosses workspaces: ListContacts without a workspace filter returns
// contacts of every workspace and reports each one's workspace, so an
// imported contact is found before its workspace is known and the read-back
// converges.
func contactFind(ctx context.Context, client *connectivity.AliyunClient, id string, workspace *string) (map[string]interface{}, error) {
	ids := []string{id}
	include := func(object map[string]interface{}) bool {
		return contactObjectID(object) == id
	}
	items, err := contactsList(ctx, client, &ids, nil, nil, nil, nil, workspace, false, include, true)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}
	return items[0], nil
}

// contactObjectID extracts the string contactId from one ListContacts entry.
func contactObjectID(object map[string]interface{}) string {
	s, _ := object["contactId"].(string)
	return s
}

// contactsList reads the filtered contacts across pages. include is optional
// and lets the caller keep only entries of interest, such as the entry whose
// contactId equals the requested id. firstMatchOnly stops the listing at the
// first entry that passes include: a single-entry search is complete at that
// point, and ListContacts may ignore the contactIds filter and answer with
// the whole collection, so paging further would read the rest of the account
// for a result that cannot change. It has no effect when include is nil.
// queryUngrouped sends the queryUngroupedContacts filter so only contacts
// that belong to no contact group are read; the callers that keep it false
// read every contact of the account.
func contactsList(ctx context.Context, client *connectivity.AliyunClient, idsFilter *[]string, name, phone, email, groupId, workspace *string, queryUngrouped bool, include func(map[string]interface{}) bool, firstMatchOnly bool) ([]map[string]interface{}, error) {
	items := make([]map[string]interface{}, 0)
	for pageNumber := 1; pageNumber <= contactsMaxPages; pageNumber++ {
		query := map[string]*string{
			"pageSize":   helper.StringPointer(fmt.Sprintf("%d", contactsPageSize)),
			"pageNumber": helper.StringPointer(fmt.Sprintf("%d", pageNumber)),
		}
		if idsFilter != nil {
			query["contactIds"] = contactIdsQuery(*idsFilter)
		}
		if name != nil && *name != "" {
			query["name"] = name
		}
		if phone != nil && *phone != "" {
			query["phone"] = phone
		}
		if email != nil && *email != "" {
			query["email"] = email
		}
		if groupId != nil && *groupId != "" {
			query["groupId"] = groupId
		}
		if workspace != nil && *workspace != "" {
			query["workspace"] = workspace
		}
		if queryUngrouped {
			query["queryUngroupedContacts"] = helper.StringPointer("true")
		}

		response, err := contactsCallList(ctx, client, query)
		if err != nil {
			return nil, err
		}
		page := contactsItems(response)
		for _, object := range page {
			if include == nil || include(object) {
				items = append(items, object)
				if firstMatchOnly && include != nil {
					return items, nil
				}
			}
		}
		if len(page) < contactsPageSize {
			return items, nil
		}
	}
	return nil, fmt.Errorf("%s returned a full page for %d consecutive requests (PageSize=%d), so pagination did not terminate; the result was not returned because it would be incomplete", contactsListAction, contactsMaxPages, contactsPageSize)
}

// contactsCallList performs one retried ListContacts call. The debug log
// prints the response, so every sensitive channel value is masked first; the
// DebugOn guard keeps the redaction copy off the hot path when debug logging
// is off. The query — typed map[string]*string — is never serialized by the
// debug logger, so its filter values cannot reach the log.
func contactsCallList(ctx context.Context, client *connectivity.AliyunClient, query map[string]*string) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, 2*time.Minute,
		helper.DefaultReadPolicy().WithExtraCodes(contactRetryCodes...),
		func() (map[string]interface{}, error) {
			// RoaGetNoRetry disables the SDK auto-retry so RetryWithPolicy is the
			// single owner of retries.
			return client.RoaGetNoRetry("Cms", "2024-03-30", contactCollectionPath, query, nil, nil)
		})
	if logs.DebugOn() {
		logs.AddDebug(contactsListAction, contactRedacted(response), query)
	}
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_cms_contacts", contactsListAction, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// contactsItems parses the contacts array of a ListContacts response. A
// missing key or an empty array yields an empty slice, not an error.
func contactsItems(response map[string]interface{}) []map[string]interface{} {
	items := make([]map[string]interface{}, 0)
	if response == nil {
		return items
	}
	list, ok := response["contacts"].([]interface{})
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

// contactsLookupGroup resolves one contact group id through
// ListContactGroups. ListContacts silently ignores a groupId that matches no
// group and would return every contact of the account, so a caller that
// filters by group must resolve the group first to keep the filter
// authoritative. The entry of the matching group is returned, or nil when the
// id matches no group.
func contactsLookupGroup(ctx context.Context, client *connectivity.AliyunClient, groupId string) (map[string]interface{}, error) {
	query := map[string]*string{
		"contactGroupIds": contactIdsQuery([]string{groupId}),
	}
	response, err := helper.RetryWithPolicy(ctx, 2*time.Minute,
		helper.DefaultReadPolicy().WithExtraCodes(contactRetryCodes...),
		func() (map[string]interface{}, error) {
			// RoaGetNoRetry disables the SDK auto-retry so RetryWithPolicy is the
			// single owner of retries.
			return client.RoaGetNoRetry("Cms", "2024-03-30", contactsGroupListPath, query, nil, nil)
		})
	logs.AddDebug(contactsGroupListAction, response, query)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DataDefaultErrorMsg, "alicloud_cms_contacts", contactsGroupListAction, errs.AlibabaCloudSdkGoERROR)
	}
	groups, ok := response["contactGroups"].([]interface{})
	if !ok {
		return nil, nil
	}
	for _, v := range groups {
		group, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		if id, _ := group["contactGroupId"].(string); id == groupId {
			return group, nil
		}
	}
	return nil, nil
}

// contactsGroupMemberSet collects the member contact ids of one resolved
// contact group entry into a set, so the contacts data source can intersect
// the listed contacts with the members locally.
func contactsGroupMemberSet(group map[string]interface{}) map[string]bool {
	members := make(map[string]bool)
	if group == nil {
		return members
	}
	list, ok := group["contactIds"].([]interface{})
	if !ok {
		return members
	}
	for _, v := range list {
		if id, ok := v.(string); ok {
			members[id] = true
		}
	}
	return members
}
