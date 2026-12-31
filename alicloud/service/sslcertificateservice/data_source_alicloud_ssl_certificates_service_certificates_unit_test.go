package sslcertificateservice

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ListUserCertificateOrder types CertificateId as a JSON number, whose Go form
// depends on the decoding path: json.Number on the shared RpcPost path,
// float64 on the context-aware and V4 paths. Every id the data source
// publishes (filter matching, id/cert_id outputs, the detail call) flows
// through formatCertificateId. These cases pin the plain-digit rendering the
// ids filter and outputs rely on: the >= 1e6 range where fmt.Sprint(float64)
// would flip to scientific notation, the > 2^31 range that must survive the
// 386/arm 32-bit release targets, and the skip (not abort) semantics for
// response items whose CertificateId is missing, empty, zero, negative or
// unparsable — such orders carry no usable certificate and must never surface
// a bogus "0" id.
func TestUnitFormatCertificateId(t *testing.T) {
	testCases := []struct {
		name     string
		raw      interface{}
		expected string
		usable   bool
	}{
		{
			name:     "float64_below_1e6",
			raw:      float64(12345),
			expected: "12345",
			usable:   true,
		},
		{
			name:     "float64_at_1e6",
			raw:      float64(1000000),
			expected: "1000000",
			usable:   true,
		},
		{
			name:     "float64_above_32bit_int_range",
			raw:      float64(4294967296),
			expected: "4294967296",
			usable:   true,
		},
		{
			name:     "float64_large_id_no_scientific_notation",
			raw:      float64(1356270968846928),
			expected: "1356270968846928",
			usable:   true,
		},
		{
			name:     "int",
			raw:      12345,
			expected: "12345",
			usable:   true,
		},
		{
			name:     "int64",
			raw:      int64(1356270968846928),
			expected: "1356270968846928",
			usable:   true,
		},
		{
			name:     "json_number",
			raw:      json.Number("1356270968846928"),
			expected: "1356270968846928",
			usable:   true,
		},
		{
			name:     "string_form",
			raw:      "1356270968846928",
			expected: "1356270968846928",
			usable:   true,
		},
		{
			name:   "missing_id",
			raw:    nil,
			usable: false,
		},
		{
			name:   "empty_string_id",
			raw:    "",
			usable: false,
		},
		{
			name:   "zero_float64_id",
			raw:    float64(0),
			usable: false,
		},
		{
			name:   "zero_json_number_id",
			raw:    json.Number("0"),
			usable: false,
		},
		{
			name:   "zero_string_id",
			raw:    "0",
			usable: false,
		},
		{
			name:   "negative_id",
			raw:    int64(-1),
			usable: false,
		},
		{
			name:   "non_numeric_string",
			raw:    "not-a-number",
			usable: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			actual, usable := formatCertificateId(testCase.raw)
			assert.Equal(t, testCase.usable, usable)
			if testCase.usable {
				assert.Equal(t, testCase.expected, actual)
			} else {
				assert.Empty(t, actual)
			}
		})
	}
}
