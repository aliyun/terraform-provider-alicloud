package validators

import (
	"fmt"
)

// Canonical payment type values, aligned with the CloudSpec specification:
// prepaid is Subscription and postpaid is PayAsYouGo. Every payment-related
// argument converges on these two spellings; the legacy spellings below stay
// accepted for compatibility and are mapped by NormalizePaymentType.
const (
	PaymentTypeSubscription = "Subscription"
	PaymentTypePayAsYouGo   = "PayAsYouGo"
)

// PaymentTypes returns the canonical payment type values for schema
// declarations and error messages.
func PaymentTypes() []string {
	return []string{PaymentTypeSubscription, PaymentTypePayAsYouGo}
}

// legacyPaymentTypes maps the legacy spellings still accepted for
// compatibility to their canonical payment type value.
var legacyPaymentTypes = map[string]string{
	"PrePaid":  PaymentTypeSubscription,
	"Prepaid":  PaymentTypeSubscription,
	"PREPAY":   PaymentTypeSubscription,
	"PostPaid": PaymentTypePayAsYouGo,
	"Postpaid": PaymentTypePayAsYouGo,
	"POSTPAY":  PaymentTypePayAsYouGo,
}

// LegacyPaymentTypes returns the legacy spellings accepted for compatibility,
// in a stable order for error messages and documentation.
func LegacyPaymentTypes() []string {
	return []string{"PrePaid", "Prepaid", "PREPAY", "PostPaid", "Postpaid", "POSTPAY"}
}

// NormalizePaymentType maps value to the canonical payment type value:
// canonical values pass through unchanged and legacy spellings map to their
// canonical value. The second return is false when value is not a known
// payment type spelling, in which case value is returned unchanged.
func NormalizePaymentType(value string) (string, bool) {
	if value == PaymentTypeSubscription || value == PaymentTypePayAsYouGo {
		return value, true
	}
	if canonical, ok := legacyPaymentTypes[value]; ok {
		return canonical, true
	}
	return value, false
}

// ValidatePaymentType is a schema validation function accepting the canonical
// payment types plus the legacy spellings kept for compatibility. Resource
// families migrate their payment arguments to this validator in batches and
// map the accepted value with NormalizePaymentType before sending requests.
func ValidatePaymentType(v interface{}, k string) (ws []string, errors []error) {
	value, ok := v.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("%q must be a string", k))
		return
	}
	if _, known := NormalizePaymentType(value); known {
		return
	}
	errors = append(errors, fmt.Errorf(
		"%q must be one of the payment types %#v (legacy aliases %#v are accepted and mapped), got %q",
		k, PaymentTypes(), LegacyPaymentTypes(), value))
	return
}
