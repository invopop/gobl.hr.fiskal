package fiskal_test

import (
	"testing"

	"github.com/invopop/gobl.hr.fiskal/addon/fiskal"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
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

// ppCharge is the consumption tax as a charge on the whole invoice: rate
// percent on base, the amount without VAT of the drinks it taxes.
func ppCharge(base string, percent num.Percentage) *bill.Charge {
	return &bill.Charge{
		Reason:  "Porez na potrošnju",
		Base:    amountPtr(base),
		Percent: &percent,
		Ext:     tax.ExtensionsOf(cbc.CodeMap{fiskal.ExtKeyTaxCategory: fiskal.TaxLabelPP}),
	}
}

var threePercent = num.MakePercentage(3, 2)

// twoDrinks is a line of two drinks with 25 % VAT only: their PP is a
// charge.
func twoDrinks(price string) *bill.Line {
	return &bill.Line{
		Quantity: num.MakeAmount(2, 0),
		Item:     &org.Item{Name: "Pelinkovac 0,03 l", Price: amountPtr(price)},
		Taxes:    tax.Set{{Category: tax.CategoryVAT, Rate: tax.RateGeneral}},
	}
}

// A Trogir bar receipt (Feb 2025): 2 × 4.00 on the menu, with 25 % VAT and
// 3 % PP in the price. Both taxes have the menu price / 1.28 as their base.
func TestConsumptionTaxCharge(t *testing.T) {
	t.Run("prices that include VAT", func(t *testing.T) {
		inv := testInvoice()
		inv.Tax.PricesInclude = tax.CategoryVAT
		inv.Lines = []*bill.Line{twoDrinks("3.90625")} // 4.00 × 1.25 / 1.28
		inv.Charges = []*bill.Charge{ppCharge("6.25", threePercent)}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))

		assert.Equal(t, "0.19", inv.Charges[0].Amount.String())
		assert.False(t, fiskal.IsFee(inv.Charges[0]))
		assert.True(t, fiskal.IsConsumptionTax(inv.Charges[0]))
		base, vat := categoryTotal(t, inv, tax.CategoryVAT)
		assert.Equal(t, []string{"6.25", "1.56"}, []string{base, vat}, "PP is not part of the VAT base")
		assert.Equal(t, "8.00", inv.Totals.Payable.String())
	})
	t.Run("prices without VAT", func(t *testing.T) {
		inv := testInvoice()
		inv.Lines = []*bill.Line{twoDrinks("3.125")} // 4.00 / 1.28
		inv.Charges = []*bill.Charge{ppCharge("6.25", threePercent)}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "8.00", inv.Totals.Payable.String())
	})
	t.Run("a supplier not registered for VAT", func(t *testing.T) {
		inv := smallTaxpayer()
		inv.Lines = []*bill.Line{twoDrinks("3.125")}
		inv.Lines[0].Taxes[0] = &tax.Combo{Category: tax.CategoryVAT, Key: tax.KeyExempt}
		inv.Charges = []*bill.Charge{ppCharge("6.25", threePercent)}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "6.44", inv.Totals.Payable.String())
	})
	t.Run("needs no reason, as CIS receives none", func(t *testing.T) {
		inv := testInvoice()
		c := ppCharge("5.00", threePercent)
		c.Reason = ""
		inv.Charges = []*bill.Charge{c}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})
	t.Run("one charge for each of two rates", func(t *testing.T) {
		inv := testInvoice()
		inv.Charges = []*bill.Charge{ppCharge("2.00", threePercent), ppCharge("2.00", num.MakePercentage(15, 3))}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})
	for _, p := range []num.Percentage{
		num.MakePercentage(0, 2),
		num.MakePercentage(15, 3), // 1.5 %, as in Rijeka
		num.MakePercentage(30, 3),
	} {
		t.Run("accepts "+p.String(), func(t *testing.T) {
			inv := testInvoice()
			inv.Charges = []*bill.Charge{ppCharge("5.00", p)}
			require.NoError(t, inv.Calculate())
			require.NoError(t, rules.Validate(inv))
		})
	}
}

func TestConsumptionTaxChargeRules(t *testing.T) {
	tests := []struct {
		name string
		edit func(*bill.Invoice)
		code string
	}{
		{"an unknown tax label", func(inv *bill.Invoice) {
			c := ppCharge("5.00", threePercent)
			c.Ext = tax.ExtensionsOf(cbc.CodeMap{fiskal.ExtKeyTaxCategory: "PPMV"})
			inv.Charges = []*bill.Charge{c}
		}, "36"},
		{"PP with VAT", func(inv *bill.Invoice) {
			c := ppCharge("5.00", threePercent)
			c.Taxes = tax.Set{{Category: tax.CategoryVAT, Rate: tax.RateGeneral}}
			inv.Charges = []*bill.Charge{c}
		}, "37"},
		{"PP without a percent", func(inv *bill.Invoice) {
			c := ppCharge("5.00", threePercent)
			c.Percent, c.Base, c.Amount = nil, nil, num.MakeAmount(15, 2)
			inv.Charges = []*bill.Charge{c}
		}, "38"},
		{"PP above 3 %", func(inv *bill.Invoice) {
			inv.Charges = []*bill.Charge{ppCharge("5.00", num.MakePercentage(35, 3))}
		}, "38"},
		{"PP below 0 %", func(inv *bill.Invoice) {
			inv.Charges = []*bill.Charge{ppCharge("5.00", num.MakePercentage(-1, 2))}
		}, "38"},
		{"PP without a base", func(inv *bill.Invoice) {
			c := ppCharge("5.00", threePercent)
			c.Base = nil
			inv.Charges = []*bill.Charge{c}
		}, "39"},
		{"PP with a negative base", func(inv *bill.Invoice) {
			inv.Charges = []*bill.Charge{ppCharge("-5.00", threePercent)}
		}, "39"},
		{"PP with a zero base", func(inv *bill.Invoice) {
			inv.Charges = []*bill.Charge{ppCharge("0.00", threePercent)}
		}, "39"},
		{"an informative PP", func(inv *bill.Invoice) {
			c := ppCharge("5.00", threePercent)
			c.Informative = true
			inv.Charges = []*bill.Charge{c}
		}, "40"},
		{"two PP charges at one rate", func(inv *bill.Invoice) {
			inv.Charges = []*bill.Charge{ppCharge("2.00", threePercent), ppCharge("3.00", num.MakePercentage(30, 3))}
		}, "41"},
		{"PP on a line charge", func(inv *bill.Invoice) {
			inv.Lines[0].Charges = []*bill.LineCharge{{
				Percent: &threePercent,
				Reason:  "Porez na potrošnju",
				Ext:     tax.ExtensionsOf(cbc.CodeMap{fiskal.ExtKeyTaxCategory: fiskal.TaxLabelPP}),
			}}
		}, "42"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := testInvoice()
			tt.edit(inv)
			assertFault(t, inv, faultCode(tt.code))
		})
	}

	t.Run("a PP charge is not a fee", func(t *testing.T) {
		inv := testInvoice()
		c := ppCharge("5.00", threePercent)
		c.Reason = ""
		inv.Charges = []*bill.Charge{c}
		require.NoError(t, inv.Calculate())
		faults := rules.Validate(inv)
		assert.False(t, faults != nil && faults.HasCode(faultCode("26")), "got %s", faults)
	})
}

// The hr regime has no PP tax category since gobl v0.513.0, so GOBL refuses
// the consumption tax in a tax set, wherever it is, before the addon's rules.
func TestConsumptionTaxCategoryRefused(t *testing.T) {
	vatAndPP := func() tax.Set {
		return tax.Set{
			{Category: tax.CategoryVAT, Rate: tax.RateGeneral},
			{Category: ppCategory, Percent: &threePercent},
		}
	}
	tests := []struct {
		name string
		edit func(*bill.Invoice)
	}{
		{"on a line", func(inv *bill.Invoice) { inv.Lines[0].Taxes = vatAndPP() }},
		{"on a discount", func(inv *bill.Invoice) {
			inv.Discounts = []*bill.Discount{{Amount: num.MakeAmount(10, 2), Reason: "Popust", Taxes: vatAndPP()}}
		}},
		{"on a charge", func(inv *bill.Invoice) {
			inv.Charges = []*bill.Charge{{Amount: num.MakeAmount(10, 2), Reason: "Glazba uživo", Taxes: vatAndPP()}}
		}},
		{"on a charge labelled PP", func(inv *bill.Invoice) {
			c := ppCharge("5.00", threePercent)
			c.Taxes = tax.Set{{Category: ppCategory, Percent: &threePercent}}
			inv.Charges = []*bill.Charge{c}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := testInvoice()
			tt.edit(inv)
			err := inv.Calculate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid-category: 'PP' not defined in regime")
		})
	}
}

// ppCategory is the code the hr regime gave the consumption tax as a tax
// category before gobl v0.513.0 removed it (invopop/gobl#1055).
const ppCategory cbc.Code = "PP"

// TestConsumptionTaxKey checks that a consumption tax charge has the key
// tax: GOBL sets it when the charge has no key, and refuses another key.
func TestConsumptionTaxKey(t *testing.T) {
	t.Run("no key", func(t *testing.T) {
		inv := testInvoice()
		inv.Lines = []*bill.Line{twoDrinks("3.125")}
		inv.Charges = []*bill.Charge{ppCharge("6.25", threePercent)}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, bill.ChargeKeyTax, inv.Charges[0].Key)
	})
	t.Run("another key", func(t *testing.T) {
		inv := testInvoice()
		inv.Lines = []*bill.Line{twoDrinks("3.125")}
		inv.Charges = []*bill.Charge{ppCharge("6.25", threePercent)}
		inv.Charges[0].Key = bill.ChargeKeyDelivery
		require.NoError(t, inv.Calculate())
		assertFault(t, inv, faultCode("43"))
	})
}
