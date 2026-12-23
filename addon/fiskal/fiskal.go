// Package fiskal implements the Croatian Fiskal addon for B2C invoices: the
// rules an invoice issued to a consumer must follow to be fiscalized with the
// Tax Administration's invoice fiscalization service (Fiscalization 1.0,
// "fiskalizacija računa u krajnjoj potrošnji", Fiscalization Act, NN 89/25).
//
// Croatian law calls the document a shop prints a račun, an invoice: it has
// no separate term for a receipt. The racun package converts an invoice with
// this addon into the message CIS (the Tax Administration's fiscalization
// service) receives.
package fiskal

import (
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/pkg/here"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/rules/is"
	"github.com/invopop/gobl/tax"
)

const (
	// Namespace is the rules namespace for the Croatian Fiskal B2C addon.
	Namespace rules.Code = "HR-FISKAL-B2C"

	// Key identifies the Croatian Fiskal B2C addon family.
	Key cbc.Key = "hr-fiskal-b2c"

	// V1 is Fiscalization 1.0, whose invoice request follows
	// FiskalizacijaSchema.xsd 1.x: v1.10 with the technical specification
	// "Fiskalizacija računa u krajnjoj potrošnji" v2.7. The specification's
	// own number is the revision of the document, not of the message.
	V1 cbc.Key = Key + "-v1"
)

func init() {
	tax.RegisterAddonDef(newAddon())
	rules.RegisterWithGuard(
		Key.String(),
		rules.GOBL.Add(Namespace),
		is.InContext(tax.AddonIn(V1)),
		billInvoiceRules(),
		taxComboRules(),
	)
	norm.RegisterWithGuard(is.InContext(tax.AddonIn(V1)),
		norm.For(normalizeInvoice),
		norm.For(normalizeTaxCombo),
	)
}

func newAddon() *tax.AddonDef {
	return &tax.AddonDef{
		Key: V1,
		Name: i18n.String{
			i18n.EN: "Croatia Fiscalization 1.0 (B2C)",
			i18n.HR: "Hrvatska fiskalizacija 1.0 (B2C)",
		},
		Description: i18n.String{
			i18n.EN: here.Doc(`
				Support for Croatian invoices fiscalized at the time of the sale
				(Fiscalization 1.0), such as the invoices a shop prints at the till.
				Each invoice is reported to the Tax Administration's fiscalization
				service (CIS), which answers with a unique invoice identifier (JIR).

				The invoice number has three parts: the invoice code, which must be
				the bare sequential number, the business premises label and the
				device label. The supplier of each invoice says where it sells:
				set the labels, as registered in ePorezna, in the
				hr-fiskal-premises and hr-fiskal-device extensions of the
				supplier, and the numbering scope in hr-fiskal-sequence-scope,
				per business premises unless set to N, per device. The labels
				change with each sale, so a supplier stored with the labels of
				one till must be given the labels of the till of each sale.

				The invoice can arrive with its code, from a till that numbers its
				own invoices, or without one, to be numbered later. The series is
				set from the labels to match the numbering scope: the premises
				label for scope P, such as "SHOP1", or the premises and device labels
				for scope N, such as "SHOP1/1". A sequence that runs per series then
				numbers each premises, or each device, on its own. A series that does
				not match the labels is refused. Leading zeros are removed from a
				code made only of digits, such as a padded "000042", as CIS refuses
				them.

				The operator is the supplier person with the "operator" key, with an
				OIB identity: the person at the till, or the supplier for a
				self-service device. It is the same convention as the hr-eracun-v1
				addon.

				The supplier's tax ID holds its OIB, whether or not it is registered
				for VAT. The supplier says whether it is registered for VAT in the
				hr-fiskal-vat-status extension: registered or not-registered. A
				supplier not registered for VAT, such as a small taxpayer under
				Art. 90(1) of the VAT Act, must not charge VAT: its lines use the
				VAT key exempt, and an invoice with exempt VAT gets a note citing
				the exemption. A supply outside the scope of VAT uses the key
				outside-scope, with no note. CIS receives only the total of its
				invoices, with no VAT breakdown.

				A drink served by a catering business also pays the consumption
				tax (porez na potrošnju, PP), at the municipality's rate, from 0
				to 3 %. PP is a tax on each line that pays it, next to VAT, with
				the hr regime's PP category and the rate as its percent; GOBL
				works out its base from those lines. PP is not part of the VAT
				base, and has the same base as VAT, so a menu price that includes
				both is the net price x (1 + VAT + PP).

				Send net prices, with six decimals, and GOBL adds the taxes. The
				net price is the amount the customer pays for the line, in cents,
				/ quantity / (1 + the line's tax rates). With GOBL's default
				rounding rule, precise, the total is then the sum of those
				amounts. The menu price is not enough when the quantity has
				decimals, as the till rounds the line: 0.333 kg at 1.00 cost
				0.33.

				A fee that is not a tax, such as the deposit on a bottle or can
				(povratna naknada), is a charge without taxes. CIS receives it by its name, the charge's
				reason, and its amount.

				CIS receives the amounts in euros. An invoice in another currency
				must give an exchange rate to EUR, and is converted with it when
				it is fiscalized. Its printed invoice must also show the amounts
				in euros (Art. 81 of the VAT Act).

				The invoice must have its issue date and time, in Croatian time:
				the issue time goes into the ZKI (the issuer's protection code).
				The addon does not fill in a missing time.

				The invoice must give its payment method, which CIS receives and
				the printed invoice shows: an advance with its means key for a
				sale paid at the till, or the payment instructions. A method CIS
				does not list uses the key other.

				Once fiscalized, the invoice is stamped with the ZKI, the JIR and the
				URL of the QR code to print.

				Some invoices can't be fiscalized, and are refused before they are
				numbered, so that no number is lost (the sequence must have no
				gaps, Art. 9(2) of the Fiscalization Act). Credit notes and other
				corrections, negative totals, taxes other than VAT and PP (such
				as a fee with the key tax), and reverse charge are not supported
				yet. The currency rounding rule is refused, as it rounds each
				line and can change the total. A rounding amount and a discount,
				line or taxed charge without VAT are never accepted: CIS has no
				entry for them, or checks that the total is the sum of the tax
				breakdowns and fees. A line with no VAT to charge uses
				the VAT key exempt or outside-scope. A VAT rate other than 0, 5,
				13 or 25 %, and a PP rate outside 0 to 3 %, are refused too, as
				CIS refuses them.
			`),
		},
		Sources: []*cbc.Source{
			{
				Title: i18n.String{
					i18n.EN: "Porezna uprava - Fiscalization of invoices in final consumption",
					i18n.HR: "Porezna uprava - Fiskalizacija u krajnjoj potrošnji",
				},
				URL: "https://porezna.gov.hr/fiskalizacija/gotovinski-racuni",
				At:  cal.NewDateTime(2026, 12, 11, 0, 0, 0),
			},
			{
				Title: i18n.String{
					i18n.EN: "Fiscalization of invoices in final consumption: technical specification v2.7 and FiskalizacijaSchema.xsd v1.10",
					i18n.HR: "Fiskalizacija u krajnjoj potrošnji: tehnička specifikacija v2.7 i FiskalizacijaSchema.xsd v1.10",
				},
				URL: "https://porezna.gov.hr/fiskalizacija/gotovinski-racuni/tehnicka-specifikacija",
				At:  cal.NewDateTime(2026, 12, 11, 0, 0, 0),
			},
		},
		Extensions: extensions,
		Stamps:     stamps,
		Scenarios:  []*tax.ScenarioSet{invoiceScenarios},
	}
}
