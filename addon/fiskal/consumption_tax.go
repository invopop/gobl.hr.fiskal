package fiskal

import (
	"slices"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/regimes/hr"
	"github.com/invopop/gobl/tax"
)

// The consumption tax (porez na potrošnju, PP) is a local tax on drinks
// served in catering, at a rate up to 3 % that each municipality sets
// (Local Taxes Act, NN 115/16, Arts. 22 to 24). Its base is the price
// without VAT (Art. 23(2)), and it is not part of the VAT base, so a menu
// price that includes both is the net price × (1 + VAT + PP).
//
// The invoice carries PP in one of two forms, and never in both:
//
//   - As a tax on the lines, discounts and charges it applies to: a combo of
//     the hr regime's PP category, next to VAT, with the municipality's rate
//     as its percent. GOBL works out the base from the lines, and the
//     invoice shows which lines carry PP.
//   - As a charge on the whole invoice, with no taxes, labelled PP in
//     ExtKeyTaxCategory: the shape hr-eracun-v1 exports. The charge gives
//     the municipality's rate as its percent and the drinks' amount without
//     VAT as its base, and GOBL works out its amount.
//
// Either way, prices do not include PP: prices_include names one category
// only, VAT, so the integrator takes PP out of a menu price.

// maxPPPercent is the highest consumption tax rate: a municipality sets its
// rate up to 3 % (Local Taxes Act, Art. 24), and CIS refuses a higher one
// (error 184, spec v2.7, p. 22).
var maxPPPercent = num.MakePercentage(3, 2)

// IsConsumptionTax reports whether a charge is the consumption tax (PP,
// Pnp) in its charge form: a charge labelled PP in ExtKeyTaxCategory. The addon rules give it
// no taxes, a percent and a base.
func IsConsumptionTax(c *bill.Charge) bool {
	return c != nil && c.Ext.Get(ExtKeyTaxCategory) == TaxLabelPP
}

// hasPPTax reports whether a line, discount or charge of the invoice
// carries PP as a tax.
func hasPPTax(inv *bill.Invoice) bool {
	for _, l := range inv.Lines {
		if l.Taxes.Get(hr.TaxCategoryPP) != nil {
			return true
		}
	}
	for _, d := range inv.Discounts {
		if d.Taxes.Get(hr.TaxCategoryPP) != nil {
			return true
		}
	}
	for _, c := range inv.Charges {
		if c.Taxes.Get(hr.TaxCategoryPP) != nil {
			return true
		}
	}
	return false
}

// hasPPCharge reports whether the invoice carries PP as a charge.
func hasPPCharge(inv *bill.Invoice) bool {
	return slices.ContainsFunc(inv.Charges, IsConsumptionTax)
}

// ppInOneForm is true when the invoice carries PP as a tax or as a charge,
// not both: with both, the invoice would charge PP twice on the same drinks.
func ppInOneForm(val any) bool {
	inv, ok := val.(*bill.Invoice)
	return ok && inv != nil && (!hasPPTax(inv) || !hasPPCharge(inv))
}

func taxComboIsPP(val any) bool {
	tc, ok := val.(*tax.Combo)
	return ok && tc != nil && tc.Category == hr.TaxCategoryPP
}

func chargeIsConsumptionTax(val any) bool {
	c, ok := val.(*bill.Charge)
	return ok && IsConsumptionTax(c)
}

func ppPercentAllowed(val any) bool {
	p, ok := val.(*num.Percentage)
	return ok && p != nil && !p.IsNegative() && p.Compare(maxPPPercent) <= 0
}

// ppBasePositive is true for a base above zero. A negative base would
// lower the total of a standard invoice, and the CIS schema takes a negative
// Pnp without an error, so the Tax Administration would record it. A zero
// base adds an empty Pnp entry.
func ppBasePositive(val any) bool {
	b, ok := val.(*num.Amount)
	return ok && b != nil && b.IsPositive()
}

// chargesHaveOnePPPerRate is true when no two consumption tax charges have
// the same percent.
func chargesHaveOnePPPerRate(val any) bool {
	cs, ok := val.([]*bill.Charge)
	if !ok {
		return false
	}
	var seen []num.Percentage
	for _, c := range cs {
		if !IsConsumptionTax(c) || c.Percent == nil {
			continue
		}
		for _, p := range seen {
			if p.Equals(*c.Percent) {
				return false
			}
		}
		seen = append(seen, *c.Percent)
	}
	return true
}
