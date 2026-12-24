package fiskal

import (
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
// The invoice carries PP as a tax on the lines, discounts and charges it
// applies to: a combo of the hr regime's PP category, next to VAT, with the
// municipality's rate as its percent. GOBL works out the base from the
// lines. A price that includes PP must be sent without taxes: GOBL's
// prices_include takes one category, so it cannot take out both.
//
// PP is not a charge on the whole invoice: a B2C receipt shows which lines
// pay PP, so this addon keeps the shape of the receipt. A charge without
// taxes is a fee.

// maxPPPercent is the highest consumption tax rate: a municipality sets its
// rate up to 3 % (Local Taxes Act, Art. 24), and CIS refuses a higher one
// (error 184, spec v2.7, p. 22).
var maxPPPercent = num.MakePercentage(3, 2)

func taxComboIsPP(val any) bool {
	tc, ok := val.(*tax.Combo)
	return ok && tc != nil && tc.Category == hr.TaxCategoryPP
}

func ppPercentAllowed(val any) bool {
	p, ok := val.(*num.Percentage)
	return ok && p != nil && !p.IsNegative() && p.Compare(maxPPPercent) <= 0 && fitsStopa(*p)
}

// fitsStopa reports whether CIS can take the rate as it is: Stopa (the rate)
// has two decimals, so 1.234 % would be reported as 1.23 %, with a tax
// calculated at 1.234 %.
func fitsStopa(p num.Percentage) bool {
	return p.Amount().Rescale(2).Equals(p.Amount())
}
