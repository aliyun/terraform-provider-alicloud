// Package threatdetection internal tests exercise unexported identity conversion
// and error classification that the external acceptance package cannot reach.
package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/url"
	"testing"

	tea "github.com/alibabacloud-go/tea/tea"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
)

func TestUnitUnknownThreatDetectStrategyIdConversion(t *testing.T) {
	cases := map[string]struct {
		raw     interface{}
		want    string
		wantErr bool
	}{
		"string":             {raw: "123", want: "123"},
		"emptyString":        {raw: "", wantErr: true},
		"float":              {raw: float64(123), want: "123"},
		"floatExactLimit":    {raw: float64(1 << 53), want: "9007199254740992"},
		"floatBeyondExact":   {raw: float64(1<<53 + 2), wantErr: true},
		"floatFraction":      {raw: 1.5, wantErr: true},
		"jsonNumber":         {raw: json.Number("1183029123456789012"), want: "1183029123456789012"},
		"jsonNumberFraction": {raw: json.Number("1.5"), wantErr: true},
		"int":                {raw: 123, want: "123"},
		"intNegative":        {raw: -1, wantErr: true},
		"int64":              {raw: int64(123), want: "123"},
		"map":                {raw: map[string]interface{}{"id": "123"}, wantErr: true},
		"nil":                {raw: nil, wantErr: true},
		"bool":               {raw: true, wantErr: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := unknownThreatDetectStrategyId(c.raw)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("unknownThreatDetectStrategyId(%v) = %q, want %q", c.raw, got, c.want)
			}
		})
	}
}

func TestUnitUnknownThreatDetectStrategyCreateOutcomeUnknown(t *testing.T) {
	cases := map[string]struct {
		err  error
		want bool
	}{
		"nil":                        {err: nil, want: false},
		"serverError":                {err: &tea.SDKError{StatusCode: tea.Int(500)}, want: true},
		"serverErrorWithoutStatus":   {err: &tea.SDKError{}, want: true},
		"terminalClientError":        {err: &tea.SDKError{StatusCode: tea.Int(400)}, want: false},
		"throttledClientError":       {err: &tea.SDKError{StatusCode: tea.Int(429)}, want: false},
		"notSent":                    {err: tfclient.ErrRpcRequestNotSent, want: false},
		"rejectedResponse":           {err: tfclient.ErrRpcRejectedResponse, want: false},
		"unreadableResponse":         {err: tfclient.ErrUnreadableResponse, want: true},
		"contextCanceled":            {err: context.Canceled, want: true},
		"deadlineExceeded":           {err: context.DeadlineExceeded, want: true},
		"unexpectedEOF":              {err: io.ErrUnexpectedEOF, want: true},
		"urlErrorReadAfterSend":      {err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: io.ErrUnexpectedEOF}, want: true},
		"urlErrorWrappingDial":       {err: &url.Error{Op: "Post", URL: "https://example.invalid", Err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}}, want: false},
		"dialFailure":                {err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}, want: false},
		"dnsFailure":                 {err: &net.DNSError{Err: "no such host", Name: "example.invalid"}, want: false},
		"readFailureAfterSend":       {err: &net.OpError{Op: "read", Net: "tcp", Err: io.ErrUnexpectedEOF}, want: true},
		"complexErrorWrappingServer": {err: errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(503)}, errs.DefaultErrorMsg, "id", "CreateUnknownThreatDetectStrategy", errs.AlibabaCloudSdkGoERROR), want: true},
		"complexErrorWrappingClient": {err: errs.WrapErrorf(&tea.SDKError{StatusCode: tea.Int(400)}, errs.DefaultErrorMsg, "id", "CreateUnknownThreatDetectStrategy", errs.AlibabaCloudSdkGoERROR), want: false},
		"unclassifiedLocalError":     {err: errors.New("credential not configured"), want: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := unknownThreatDetectStrategyCreateOutcomeUnknown(c.err); got != c.want {
				t.Fatalf("unknownThreatDetectStrategyCreateOutcomeUnknown(%v) = %v, want %v", c.err, got, c.want)
			}
		})
	}
}
