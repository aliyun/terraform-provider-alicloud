package wafopenapi

import (
	"testing"

	"github.com/alibabacloud-go/tea/tea"
)

// The error classification helpers are private to the service, so this file
// uses the internal package to pin their behavior.
func TestUnitWafv3DefenseResourceLogStatusErrorClassification(t *testing.T) {
	cases := []struct {
		name     string
		code     string
		absent   bool
		disabled bool
		unavail  bool
	}{
		{name: "object or instance absent", code: "Waf.Instance.ValidFaild", absent: true},
		{name: "protection object absent", code: "Log.Control.ResourceNotExist", absent: true},
		{name: "log service disabled", code: "Log.Control.LogServiceNotSupport", disabled: true},
		{name: "other service error", code: "InternalError"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := &tea.SDKError{Code: tea.String(tc.code)}
			if got := wafv3DefenseResourceLogStatusAbsent(err); got != tc.absent {
				t.Fatalf("absent(%s) = %t, want %t", tc.code, got, tc.absent)
			}
			if got := wafv3DefenseResourceLogStatusLogServiceDisabled(err); got != tc.disabled {
				t.Fatalf("logServiceDisabled(%s) = %t, want %t", tc.code, got, tc.disabled)
			}
			if got := wafv3DefenseResourceLogStatusUnavailable(err); got != (tc.absent || tc.disabled) {
				t.Fatalf("unavailable(%s) = %t, want %t", tc.code, got, tc.absent || tc.disabled)
			}
		})
	}
	if wafv3DefenseResourceLogStatusAbsent(nil) {
		t.Fatal("absent(nil) = true, want false")
	}
	if wafv3DefenseResourceLogStatusLogServiceDisabled(nil) {
		t.Fatal("logServiceDisabled(nil) = true, want false")
	}
}
