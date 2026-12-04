package cloudmonitorservice

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

// TestUnitContactRequestBody covers the channel matrix of contactRequestBody:
// a configured value is sent; a channel the prior state tracked is cleared
// with an explicit empty string once the plan drops it; a channel the state
// never carried — not configured, or null after an import because the
// sensitive channels are not reconciled from the API — is omitted so the
// value stored server-side survives the update. Create never clears.
func TestUnitContactRequestBody(t *testing.T) {
	// base returns a model whose every field carries a valid null, so a case
	// only spells out the fields it exercises.
	base := func(name string) contactResourceModel {
		return contactResourceModel{
			Name:      types.StringValue(name),
			Email:     types.StringNull(),
			Phone:     types.StringNull(),
			PhoneCode: types.StringNull(),
			ImUserIds: types.MapNull(types.StringType),
			Lang:      types.StringNull(),
			Workspace: types.StringNull(),
		}
	}
	untracked := func(name string) *contactResourceModel {
		m := base(name)
		return &m
	}
	tracked := func(name string) *contactResourceModel {
		m := base(name)
		m.Email = types.StringValue("a@example.com")
		m.Phone = types.StringValue("13800001234")
		m.PhoneCode = types.StringValue("0086")
		return &m
	}
	emptyIm := types.MapValueMust(types.StringType, map[string]attr.Value{})

	cases := []struct {
		name  string
		model contactResourceModel
		prior *contactResourceModel
		want  map[string]interface{}
	}{
		{
			name: "create sends the configured channels and omits the unset ones",
			model: func() contactResourceModel {
				m := base("contact-a")
				m.Email = types.StringValue("a@example.com")
				return m
			}(),
			prior: nil,
			want: map[string]interface{}{
				"name":  "contact-a",
				"email": "a@example.com",
			},
		},
		{
			name: "update clears a channel the state tracked once the plan drops it",
			model: func() contactResourceModel {
				m := base("contact-a")
				m.Email = types.StringValue("a@example.com")
				return m
			}(),
			prior: tracked("contact-a"),
			want: map[string]interface{}{
				"name":      "contact-a",
				"email":     "a@example.com",
				"phone":     "",
				"phoneCode": "",
			},
		},
		{
			name: "update keeps a server-side channel the state never tracked",
			model: func() contactResourceModel {
				m := base("contact-a")
				m.Email = types.StringValue("a@example.com")
				return m
			}(),
			// The channels are null the way they are right after an import,
			// because the sensitive channels are not reconciled from the API.
			prior: func() *contactResourceModel {
				m := base("contact-a")
				m.Email = types.StringValue("a@example.com")
				return &m
			}(),
			want: map[string]interface{}{
				"name":  "contact-a",
				"email": "a@example.com",
			},
		},
		{
			name:  "update sends a value the state never tracked",
			model: *tracked("contact-a"),
			prior: func() *contactResourceModel {
				m := base("contact-a")
				m.Email = types.StringValue("a@example.com")
				return &m
			}(),
			want: map[string]interface{}{
				"name":      "contact-a",
				"email":     "a@example.com",
				"phone":     "13800001234",
				"phoneCode": "0086",
			},
		},
		{
			name: "update replaces a tracked channel with the planned value",
			model: func() contactResourceModel {
				m := base("contact-a")
				m.Email = types.StringValue("b@example.com")
				return m
			}(),
			prior: tracked("contact-a"),
			want: map[string]interface{}{
				"name":      "contact-a",
				"email":     "b@example.com",
				"phone":     "",
				"phoneCode": "",
			},
		},
		{
			name: "lang is only sent when configured",
			model: func() contactResourceModel {
				m := base("contact-a")
				return m
			}(),
			prior: func() *contactResourceModel {
				m := base("contact-a")
				m.Lang = types.StringValue("en_US")
				return &m
			}(),
			want: map[string]interface{}{
				"name": "contact-a",
			},
		},
		{
			name: "workspace is only sent on create",
			model: func() contactResourceModel {
				m := base("contact-a")
				m.Workspace = types.StringValue("ws-a")
				return m
			}(),
			prior: nil,
			want: map[string]interface{}{
				"name":      "contact-a",
				"workspace": "ws-a",
			},
		},
		{
			name: "workspace is not sent on update",
			model: func() contactResourceModel {
				m := base("contact-a")
				return m
			}(),
			prior: func() *contactResourceModel {
				m := base("contact-a")
				m.Workspace = types.StringValue("ws-a")
				return &m
			}(),
			want: map[string]interface{}{
				"name": "contact-a",
			},
		},
		{
			name: "a null im_user_ids map is omitted",
			model: func() contactResourceModel {
				m := base("contact-a")
				return m
			}(),
			prior: untracked("contact-a"),
			want: map[string]interface{}{
				"name": "contact-a",
			},
		},
		{
			name: "an empty im_user_ids map clears every binding",
			model: func() contactResourceModel {
				m := base("contact-a")
				m.ImUserIds = emptyIm
				return m
			}(),
			prior: untracked("contact-a"),
			want: map[string]interface{}{
				"name":      "contact-a",
				"imUserIds": map[string]interface{}{},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := contactRequestBody(c.model, c.prior)
			assert.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}

// TestUnitContactStateFromObject covers the state mapping of a read-back:
// the sensitive channels carry the source (state or plan) value — an
// unknown settles to null, a known value including the empty string and the
// empty map stays verbatim — while every other field follows the API object.
// The workspace the object omits falls back to the source so a contact
// converges instead of churning.
func TestUnitContactStateFromObject(t *testing.T) {
	object := map[string]interface{}{
		"contactId":   "ct-1",
		"name":        "ops-oncall",
		"lang":        "zh_CN",
		"workspace":   "ws-a",
		"groupList":   []interface{}{"g1"},
		"emailVerify": true,
		"phoneVerify": false,
		"updateTime":  "2026-01-01 00:00:00",
	}
	emptyIm := types.MapValueMust(types.StringType, map[string]attr.Value{})

	cases := []struct {
		name   string
		object map[string]interface{}
		source contactResourceModel
		check  func(t *testing.T, model contactResourceModel)
	}{
		{
			name:   "a known sensitive channel stays verbatim, empty string included",
			object: object,
			source: contactResourceModel{
				Email:     types.StringValue("oncall@example.com"),
				Phone:     types.StringValue(""),
				PhoneCode: types.StringValue("0086"),
				ImUserIds: types.MapValueMust(types.StringType, map[string]attr.Value{
					"DING": types.StringValue("u1"),
				}),
			},
			check: func(t *testing.T, model contactResourceModel) {
				assert.True(t, model.Email.Equal(types.StringValue("oncall@example.com")))
				assert.True(t, model.Phone.Equal(types.StringValue("")))
				assert.True(t, model.PhoneCode.Equal(types.StringValue("0086")))
				assert.True(t, model.ImUserIds.Equal(types.MapValueMust(types.StringType, map[string]attr.Value{
					"DING": types.StringValue("u1"),
				})))
			},
		},
		{
			name:   "an unknown sensitive channel settles to null",
			object: object,
			source: contactResourceModel{
				Email:     types.StringUnknown(),
				Phone:     types.StringUnknown(),
				PhoneCode: types.StringUnknown(),
				ImUserIds: types.MapUnknown(types.StringType),
			},
			check: func(t *testing.T, model contactResourceModel) {
				assert.True(t, model.Email.IsNull())
				assert.True(t, model.Phone.IsNull())
				assert.True(t, model.PhoneCode.IsNull())
				assert.True(t, model.ImUserIds.IsNull())
			},
		},
		{
			name:   "a null sensitive channel stays null, the imported shape",
			object: object,
			source: contactResourceModel{
				Email:     types.StringNull(),
				Phone:     types.StringNull(),
				PhoneCode: types.StringNull(),
				ImUserIds: types.MapNull(types.StringType),
			},
			check: func(t *testing.T, model contactResourceModel) {
				assert.True(t, model.Email.IsNull())
				assert.True(t, model.Phone.IsNull())
				assert.True(t, model.PhoneCode.IsNull())
				assert.True(t, model.ImUserIds.IsNull())
			},
		},
		{
			name:   "an empty im_user_ids map stays an empty map",
			object: object,
			source: contactResourceModel{
				ImUserIds: emptyIm,
			},
			check: func(t *testing.T, model contactResourceModel) {
				assert.True(t, model.ImUserIds.Equal(emptyIm))
				assert.False(t, model.ImUserIds.IsNull())
			},
		},
		{
			name:   "the object governs the non-sensitive fields",
			object: object,
			source: contactResourceModel{},
			check: func(t *testing.T, model contactResourceModel) {
				assert.True(t, model.Id.Equal(types.StringValue("ct-1")))
				assert.True(t, model.ContactId.Equal(types.StringValue("ct-1")))
				assert.True(t, model.Name.Equal(types.StringValue("ops-oncall")))
				assert.True(t, model.Lang.Equal(types.StringValue("zh_CN")))
				assert.True(t, model.Workspace.Equal(types.StringValue("ws-a")))
				assert.True(t, model.GroupList.Equal(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("g1")})))
				assert.True(t, model.EmailVerify.Equal(types.BoolValue(true)))
				assert.True(t, model.PhoneVerify.Equal(types.BoolValue(false)))
				assert.True(t, model.UpdateTime.Equal(types.StringValue("2026-01-01 00:00:00")))
			},
		},
		{
			name: "a missing workspace falls back to the source",
			object: map[string]interface{}{
				"contactId": "ct-1",
				"name":      "ops-oncall",
			},
			source: contactResourceModel{
				Workspace: types.StringValue("ws-src"),
			},
			check: func(t *testing.T, model contactResourceModel) {
				assert.True(t, model.Workspace.Equal(types.StringValue("ws-src")))
			},
		},
		{
			name: "a null source workspace stays null when the object omits it",
			object: map[string]interface{}{
				"contactId": "ct-1",
				"name":      "ops-oncall",
			},
			source: contactResourceModel{
				Workspace: types.StringNull(),
			},
			check: func(t *testing.T, model contactResourceModel) {
				assert.True(t, model.Workspace.IsNull())
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.check(t, contactStateFromObject(c.object, c.source))
		})
	}
}

// TestUnitContactRetained covers the retained helpers the state mapping
// leans on: a known value passes through — including the empty string and
// the empty map that stand for cleared channels — while unknown and null
// both map to null, the shape a channel the state never carried keeps.
func TestUnitContactRetained(t *testing.T) {
	emptyIm := types.MapValueMust(types.StringType, map[string]attr.Value{})

	for _, v := range []types.String{
		types.StringValue("oncall@example.com"),
		types.StringValue(""),
	} {
		assert.True(t, contactRetainedString(v).Equal(v), "a known string stays verbatim: %s", v)
	}
	assert.True(t, contactRetainedString(types.StringUnknown()).IsNull())
	assert.True(t, contactRetainedString(types.StringNull()).IsNull())

	assert.True(t, contactRetainedMap(types.MapValueMust(types.StringType, map[string]attr.Value{
		"DING": types.StringValue("u1"),
	})).Equal(types.MapValueMust(types.StringType, map[string]attr.Value{
		"DING": types.StringValue("u1"),
	})))
	assert.True(t, contactRetainedMap(emptyIm).Equal(emptyIm))
	assert.True(t, contactRetainedMap(types.MapUnknown(types.StringType)).IsNull())
	assert.True(t, contactRetainedMap(types.MapNull(types.StringType)).IsNull())
}
