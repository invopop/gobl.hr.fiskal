package fiskal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestPredicatesNegativeByDefault checks that each predicate of the rules
// and scenarios fails for a value it does not expect: nil, or a value of
// another type. A predicate never passes a value it can't check.
func TestPredicatesNegativeByDefault(t *testing.T) {
	predicates := map[string]func(any) bool{
		"chargeIsConsumptionTax":      chargeIsConsumptionTax,
		"chargeIsFee":                 chargeIsFee,
		"chargesHaveOnePPPerRate":     chargesHaveOnePPPerRate,
		"hasExemptVAT":                hasExemptVAT,
		"hasPaymentMethod":            hasPaymentMethod,
		"identitiesHaveOIB":           identitiesHaveOIB,
		"invoiceHasSeries":            invoiceHasSeries,
		"isOperator":                  isOperator,
		"partyHasCroatianTaxID":       partyHasCroatianTaxID,
		"peopleHaveOneOperator":       peopleHaveOneOperator,
		"percentAllowed":              percentAllowed,
		"ppBasePositive":              ppBasePositive,
		"ppPercentAllowed":            ppPercentAllowed,
		"seriesMatchesScope":          seriesMatchesScope,
		"supplierNotRegisteredForVAT": supplierNotRegisteredForVAT,
		"taxComboIsVAT":               taxComboIsVAT,
		"taxesHaveVAT":                taxesHaveVAT,
		"totalsChargeNoVAT":           totalsChargeNoVAT,
		"totalsHaveNoRounding":        totalsHaveNoRounding,
		"totalsPayableNotNegative":    totalsPayableNotNegative,
	}
	for name, predicate := range predicates {
		t.Run(name, func(t *testing.T) {
			assert.False(t, predicate(nil), "nil")
			assert.False(t, predicate("a value of another type"), "another type")
		})
	}
}

// TestNormalizeNilInvoice checks that the invoice normalizer leaves a nil
// invoice alone.
func TestNormalizeNilInvoice(t *testing.T) {
	assert.NotPanics(t, func() { normalizeInvoice(nil) })
}
