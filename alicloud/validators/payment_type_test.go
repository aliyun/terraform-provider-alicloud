package validators

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The payment type matrix covers the canonical CloudSpec values plus every
// legacy spelling observed in the provider, so the compatibility mapping is
// verified exhaustively.
func TestUnitNormalizePaymentType(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		expectOK bool
	}{
		{PaymentTypeSubscription, PaymentTypeSubscription, true},
		{PaymentTypePayAsYouGo, PaymentTypePayAsYouGo, true},
		{"PrePaid", PaymentTypeSubscription, true},
		{"Prepaid", PaymentTypeSubscription, true},
		{"PREPAY", PaymentTypeSubscription, true},
		{"PostPaid", PaymentTypePayAsYouGo, true},
		{"Postpaid", PaymentTypePayAsYouGo, true},
		{"POSTPAY", PaymentTypePayAsYouGo, true},
		{"subscription", "subscription", false},
		{"pay-as-you-go", "pay-as-you-go", false},
		{"PRE_PAID", "PRE_PAID", false},
		{"", "", false},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s→%s", tt.input, tt.expected), func(t *testing.T) {
			result, ok := NormalizePaymentType(tt.input)
			assert.Equal(t, tt.expected, result)
			assert.Equal(t, tt.expectOK, ok)
		})
	}
}

func TestUnitValidatePaymentType(t *testing.T) {
	accepted := append(PaymentTypes(), LegacyPaymentTypes()...)
	for _, value := range accepted {
		t.Run("accepts_"+value, func(t *testing.T) {
			_, errors := ValidatePaymentType(value, "payment_type")
			assertNoErrors(t, nil, errors, value)
		})
	}

	rejected := []string{"subscription", "PRE_PAID", "Pre Pay", "", "OnDemand"}
	for _, value := range rejected {
		t.Run("rejects_"+value, func(t *testing.T) {
			_, errors := ValidatePaymentType(value, "payment_type")
			assertHasErrors(t, nil, errors, value)
		})
	}

	t.Run("rejects_non_string", func(t *testing.T) {
		_, errors := ValidatePaymentType(42, "payment_type")
		assertHasErrors(t, nil, errors, "non-string")
	})
}

func TestUnitPaymentTypeValueSets(t *testing.T) {
	assert.Equal(t, []string{PaymentTypeSubscription, PaymentTypePayAsYouGo}, PaymentTypes())
	assert.Equal(t, []string{"PrePaid", "Prepaid", "PREPAY", "PostPaid", "Postpaid", "POSTPAY"}, LegacyPaymentTypes())
	assert.Equal(t, "Subscription", PaymentTypeSubscription)
	assert.Equal(t, "PayAsYouGo", PaymentTypePayAsYouGo)
}
