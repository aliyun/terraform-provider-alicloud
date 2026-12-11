package ims

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestUnitApplicationAssignmentID(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		id  string
		key applicationAssignmentKey
	}{
		{"application-1:role:example-role", applicationAssignmentKey{"application-1", "role", "example-role"}},
		{"application-1:user:example@example.onaliyun.com", applicationAssignmentKey{"application-1", "user", "example@example.onaliyun.com"}},
	} {
		key, err := parseApplicationAssignmentID(tc.id)
		if err != nil || key != tc.key || key.id() != tc.id {
			t.Errorf("parseApplicationAssignmentID(%q) = %+v, %v; want %+v", tc.id, key, err, tc.key)
		}
	}

	for _, id := range []string{"", "app:role", ":role:name", "app:role:", "app:group:name", "app:user:a:b", "app:role:a b"} {
		if _, err := parseApplicationAssignmentID(id); err == nil {
			t.Errorf("parseApplicationAssignmentID(%q) succeeded", id)
		}
	}
}

func TestUnitApplicationAssignmentLookup(t *testing.T) {
	t.Parallel()

	key := applicationAssignmentKey{"application-1", "role", "example-role"}
	page := func(key applicationAssignmentKey, token string) map[string]interface{} {
		return map[string]interface{}{
			"ApplicationAssignment": map[string]interface{}{
				"ApplicationAssignmentInfo": []interface{}{key.request()},
			},
			"NextToken": token,
		}
	}
	otherType := applicationAssignmentKey{key.appID, "user", key.principalName}
	otherApp := applicationAssignmentKey{"application-2", key.principalType, key.principalName}
	otherName := applicationAssignmentKey{key.appID, key.principalType, "different-role"}
	for _, tc := range []struct {
		name  string
		pages []map[string]interface{}
		found bool
		err   bool
	}{
		{name: "match on later page", pages: []map[string]interface{}{page(otherType, "second"), page(otherApp, "third"), page(key, "")}, found: true},
		{name: "no matching identity", pages: []map[string]interface{}{page(otherApp, "second"), page(otherType, "third"), page(otherName, "")}},
		{name: "empty result", pages: []map[string]interface{}{{"ApplicationAssignment": map[string]interface{}{}}}},
		{name: "malformed response", pages: []map[string]interface{}{{"ApplicationAssignment": "unexpected"}}, err: true},
		{name: "malformed record", pages: []map[string]interface{}{page(applicationAssignmentKey{}, "")}, err: true},
		{name: "repeated token", pages: []map[string]interface{}{page(otherType, "second"), page(otherType, "second")}, err: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			i := 0
			tokens := []string{"", "second", "third"}
			found, err := applicationAssignmentExists(t.Context(), func(_ context.Context, action string, request map[string]interface{}) (map[string]interface{}, error) {
				if i >= len(tc.pages) {
					t.Fatal("unexpected extra list request")
				}
				token, _ := request["NextToken"].(string)
				if action != "ListApplicationAssignments" || request["AppId"] != key.appID || token != tokens[i] {
					t.Fatalf("unexpected list request %d: %s %v", i, action, request)
				}
				response := tc.pages[i]
				i++
				return response, nil
			}, key)
			if found != tc.found || (err != nil) != tc.err || i != len(tc.pages) {
				t.Errorf("lookup = %t, %v after %d requests; want %t, error=%t after %d", found, err, i, tc.found, tc.err, len(tc.pages))
			}
		})
	}
}

func TestUnitApplicationAssignmentLookupPreservesAPIErrors(t *testing.T) {
	t.Parallel()

	want := errors.New("access denied")
	key := applicationAssignmentKey{"application-1", "role", "example-role"}
	found, err := applicationAssignmentExists(t.Context(), func(context.Context, string, map[string]interface{}) (map[string]interface{}, error) {
		return nil, fmt.Errorf("list failed: %w", want)
	}, key)
	if found || !errors.Is(err, want) {
		t.Fatalf("lookup = %t, %v; want false and %v", found, err, want)
	}
}
