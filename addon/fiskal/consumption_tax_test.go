package fiskal_test

import (
	"testing"

	"github.com/invopop/gobl.hr.fiskal/addon/fiskal"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/regimes/hr"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func amountPtr(s string) *num.Amount {
	a, err := num.AmountFromString(s)
	if err != nil {
		panic(err)
	}
	return &a
}

// categoryTotal is the base and amount of the first rate of a tax category.
func categoryTotal(t *testing.T, inv *bill.Invoice, cat cbc.Code) (string, string) {
	t.Helper()
	ct := inv.Totals.Taxes.Category(cat)
	require.NotNil(t, ct, "no %s total", cat)
	return ct.Rates[0].Base.String(), ct.Rates[0].Amount.String()
}

var threePercent = num.MakePercentage(3, 2)

// drinkLine is a line of a drink with 25 % VAT only.
func drinkLine(qty int64, price string) *bill.Line {
	return &bill.Line{
		Quantity: num.MakeAmount(qty, 0),
		Item:     &org.Item{Name: "Pelinkovac 0,03 l", Price: amountPtr(price)},
		Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: tax.RateGeneral}},
	}
}

// vatAndPP are the taxes of a drink with PP as a tax: 25 % VAT and the
// municipality's PP rate.
func vatAndPP(percent num.Percentage) tax.Set {
	return tax.Set{
		{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
		{Category: hr.TaxCategoryPP, Percent: &percent},
	}
}

// twoDrinksWithPP is a line of two drinks with 25 % VAT and 3 % PP as taxes.
func twoDrinksWithPP(price string) *bill.Line {
	l := drinkLine(2, price)
	l.Taxes = vatAndPP(threePercent)
	return l
}

// A Trogir bar receipt (Feb 2025): 2 × 4.00 on the menu, with 25 % VAT and
// 3 % PP in the price. Both taxes have the menu price / 1.28 as their base,
// and GOBL works it out from the line.
func TestConsumptionTax(t *testing.T) {
	t.Run("menu prices that include VAT and PP", func(t *testing.T) {
		inv := testInvoice()
		inv.Tax.PricesInclude = tax.CategoryCodes{tax.CategoryVAT, hr.TaxCategoryPP}
		inv.Lines = []*bill.Line{twoDrinksWithPP("4.00")}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))

		base, pp := categoryTotal(t, inv, hr.TaxCategoryPP)
		assert.Equal(t, []string{"6.25", "0.19"}, []string{base, pp})
		base, vat := categoryTotal(t, inv, tax.CategoryVAT)
		assert.Equal(t, []string{"6.25", "1.56"}, []string{base, vat}, "PP is not part of the VAT base")
		assert.Equal(t, "8.00", inv.Totals.Payable.String())
	})
	t.Run("prices that include VAT only", func(t *testing.T) {
		inv := testInvoice()
		inv.Tax.PricesInclude = tax.CategoryCodes{tax.CategoryVAT}
		inv.Lines = []*bill.Line{twoDrinksWithPP("3.90625")} // 4.00 × 1.25 / 1.28
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "8.00", inv.Totals.Payable.String())
	})
	t.Run("prices without VAT", func(t *testing.T) {
		inv := testInvoice()
		inv.Lines = []*bill.Line{twoDrinksWithPP("3.125")} // 4.00 / 1.28
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "8.00", inv.Totals.Payable.String())
	})
	t.Run("a supplier not registered for VAT", func(t *testing.T) {
		inv := smallTaxpayer()
		inv.Lines = []*bill.Line{twoDrinksWithPP("3.125")}
		inv.Lines[0].Taxes[0] = &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "6.44", inv.Totals.Payable.String())
	})
	t.Run("two rates on one invoice", func(t *testing.T) {
		inv := testInvoice()
		other := drinkLine(1, "2.00")
		other.Taxes = vatAndPP(num.MakePercentage(15, 3))
		inv.Lines = []*bill.Line{twoDrinksWithPP("3.125"), other}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Len(t, inv.Totals.Taxes.Category(hr.TaxCategoryPP).Rates, 2)
	})
	for _, p := range []num.Percentage{
		num.MakePercentage(0, 2),
		num.MakePercentage(15, 3), // 1.5 %, as in Rijeka
		num.MakePercentage(30, 3),
	} {
		t.Run("accepts "+p.String(), func(t *testing.T) {
			inv := testInvoice()
			inv.Lines[0].Taxes = vatAndPP(p)
			require.NoError(t, inv.Calculate())
			require.NoError(t, rules.Validate(inv))
		})
	}
	t.Run("a discount with PP lowers the base of PP", func(t *testing.T) {
		inv := testInvoice()
		inv.Lines = []*bill.Line{twoDrinksWithPP("3.125")}
		inv.Discounts = []*bill.Discount{{Amount: num.MakeAmount(125, 2), Reason: "Popust", Taxes: vatAndPP(threePercent)}}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		base, pp := categoryTotal(t, inv, hr.TaxCategoryPP)
		assert.Equal(t, []string{"5.00", "0.15"}, []string{base, pp})
	})
	t.Run("food without PP next to a drink with it", func(t *testing.T) {
		inv := testInvoice()
		inv.Lines = []*bill.Line{twoDrinksWithPP("3.125"), drinkLine(1, "10.00")}
		inv.Lines[1].Item.Name = "Burger"
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		base, _ := categoryTotal(t, inv, hr.TaxCategoryPP)
		assert.Equal(t, "6.25", base, "only the drink carries PP")
	})
}

func TestConsumptionTaxRules(t *testing.T) {
	tests := []struct {
		name string
		edit func(*bill.Invoice)
		code rules.Code
	}{
		{"PP without a percent", func(inv *bill.Invoice) {
			inv.Lines[0].Taxes = tax.Set{
				{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
				{Category: hr.TaxCategoryPP},
			}
		}, taxComboFault("04")},
		{"PP above 3 %", func(inv *bill.Invoice) {
			inv.Lines[0].Taxes = vatAndPP(num.MakePercentage(35, 3))
		}, taxComboFault("04")},
		{"PP alone, without VAT", func(inv *bill.Invoice) {
			inv.Lines[0].Taxes = tax.Set{{Category: hr.TaxCategoryPP, Percent: &threePercent}}
		}, faultCode("23")},
		{"a charge with PP alone, without VAT", func(inv *bill.Invoice) {
			inv.Charges = []*bill.Charge{{Amount: num.MakeAmount(1000, 2), Reason: "Glazba uživo", Taxes: tax.Set{{Category: hr.TaxCategoryPP, Percent: &threePercent}}}} // live music
		}, faultCode("45")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := testInvoice()
			tt.edit(inv)
			assertFault(t, inv, tt.code)
		})
	}
}

// A charge with VAT and PP, such as a cover charge, is taxed like a drink.
func TestConsumptionTaxOnCharge(t *testing.T) {
	inv := testInvoice()
	inv.Lines = []*bill.Line{twoDrinksWithPP("3.125")}
	inv.Charges = []*bill.Charge{{Amount: num.MakeAmount(100, 2), Reason: "Postava stola", Taxes: vatAndPP(threePercent)}} // cover charge
	require.NoError(t, inv.Calculate())
	require.NoError(t, rules.Validate(inv))
	base, pp := categoryTotal(t, inv, hr.TaxCategoryPP)
	assert.Equal(t, []string{"7.25", "0.22"}, []string{base, pp})
}

func taxComboFault(n string) rules.Code {
	return rules.GOBL.Add(fiskal.Namespace).Add("TAX-COMBO").Add(rules.Code(n))
}
