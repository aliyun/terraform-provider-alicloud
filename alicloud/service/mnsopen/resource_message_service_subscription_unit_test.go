package mnsopen

// White-box unit tests for the dm_attributes handling of
// alicloud_message_service_subscription. They call the unexported
// buildMessageServiceSubscriptionRequest so they live in the internal package
// mnsopen test binary, the <stem>_unit_test.go complement of the external
// package mnsopen_test companion per scripts/ci/provider-layout.md, and need no
// cloud credentials.

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func unitSubscriptionGet(values map[string]interface{}) (func(string) interface{}, func(string) (interface{}, bool)) {
	get := func(k string) interface{} { return values[k] }
	getOk := func(k string) (interface{}, bool) {
		v, ok := values[k]
		if !ok || v == nil || v == "" {
			return nil, false
		}
		return v, true
	}
	return get, getOk
}

func TestUnitMessageServiceSubscriptionDmAttributesGating(t *testing.T) {
	dmBlock := []interface{}{map[string]interface{}{
		"account_name": "notify@example.com",
		"subject":      "s1",
	}}

	base := func(pushType string) map[string]interface{} {
		return map[string]interface{}{
			"topic_name":        "t",
			"subscription_name": "s",
			"endpoint":          "e",
			"push_type":         pushType,
		}
	}

	t.Run("non-dm never sends DmAttributes", func(t *testing.T) {
		values := base("http")
		values["dm_attributes"] = dmBlock
		get, getOk := unitSubscriptionGet(values)
		req, err := buildMessageServiceSubscriptionRequest(get, getOk)
		assert.NoError(t, err)
		assert.NotContains(t, req, "DmAttributes")
		assert.Equal(t, "http", req["PushType"])
	})

	t.Run("dm sends DmAttributes", func(t *testing.T) {
		values := base("dm")
		values["dm_attributes"] = dmBlock
		values["sts_role_arn"] = "acs:ram::1:role/r"
		get, getOk := unitSubscriptionGet(values)
		req, err := buildMessageServiceSubscriptionRequest(get, getOk)
		assert.NoError(t, err)
		assert.Contains(t, req, "DmAttributes")
	})

	t.Run("dm without dm_attributes fails with a field-level message", func(t *testing.T) {
		values := base("dm")
		values["dm_attributes"] = []interface{}{}
		values["sts_role_arn"] = "acs:ram::1:role/r"
		get, getOk := unitSubscriptionGet(values)
		_, err := buildMessageServiceSubscriptionRequest(get, getOk)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must set `account_name` or `subject`")
	})

	t.Run("dm with an empty dm_attributes block fails with a field-level message", func(t *testing.T) {
		values := base("dm")
		values["dm_attributes"] = []interface{}{map[string]interface{}{
			"account_name": "",
			"subject":      "",
		}}
		values["sts_role_arn"] = "acs:ram::1:role/r"
		get, getOk := unitSubscriptionGet(values)
		_, err := buildMessageServiceSubscriptionRequest(get, getOk)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "must set `account_name` or `subject`")
	})
}
