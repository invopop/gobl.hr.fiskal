package fiskal

import (
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pkg/here"
)

// Extension keys. Each definition's Usage says where it goes: the supplier
// for its VAT status and for where it sells (the business premises, the
// device and the numbering scope), and a charge for ExtKeyTaxCategory.
const (
	// ExtKeyPremises is the business premises label registered in
	// ePorezna (OznPosPr).
	ExtKeyPremises cbc.Key = "hr-fiskal-premises"

	// ExtKeyDevice is the label of the device, such as a till, that issued
	// the invoice (OznNapUr).
	ExtKeyDevice cbc.Key = "hr-fiskal-device"

	// ExtKeySequenceScope says what the invoice numbers count within
	// (OznSlijed).
	ExtKeySequenceScope cbc.Key = "hr-fiskal-sequence-scope"

	// ExtKeyTaxCategory names the tax a charge without taxes carries, such
	// as the consumption tax (PP, Pnp). The hr-eracun-v1 addon labels the
	// same charge with its own key, hr-eracun-tax-category: each addon
	// declares its codes, not the hr regime.
	ExtKeyTaxCategory cbc.Key = "hr-fiskal-tax-category"

	// ExtKeyVATStatus says whether the supplier is registered for VAT
	// (USustPdv).
	//
	// The hr-eracun-v1 addon needs the same fact. Each addon defines its own
	// key until both show what they share; then it moves to the hr regime,
	// and this key becomes an alias that a normalizer migrates.
	ExtKeyVATStatus cbc.Key = "hr-fiskal-vat-status"
)

// Whether the supplier is registered for VAT (ExtKeyVATStatus)
const (
	// VATStatusRegistered marks a supplier registered for VAT, which charges
	// VAT and reports its VAT breakdown.
	VATStatusRegistered cbc.Code = "registered"
	// VATStatusNotRegistered marks a supplier not registered for VAT, such as
	// a small taxpayer exempt under Art. 90(1) of the VAT Act.
	VATStatusNotRegistered cbc.Code = "not-registered"
)

// Taxes a charge can carry (ExtKeyTaxCategory)
const (
	// TaxLabelPP marks a charge as the consumption tax (porez na potrošnju,
	// Pnp).
	TaxLabelPP cbc.Code = "PP"
)

// Sequence scopes (OznSlijed)
const (
	// SequencePremises numbers invoices per business premises.
	SequencePremises cbc.Code = "P"
	// SequenceDevice numbers invoices per device.
	SequenceDevice cbc.Code = "N"
)

// supplierUsage is the usage of an extension of the supplier: the business
// premises, the device, the numbering scope and the VAT status.
var supplierUsage = &cbc.Usage{
	Keys:    []cbc.Key{V1},
	Schemas: []string{org.ShortSchemaParty},
	Paths:   []string{"$.supplier"},
}

// chargeUsage is the usage of an extension of a charge on the whole
// invoice. A line charge is another schema, bill/line-charge.
var chargeUsage = &cbc.Usage{
	Keys:    []cbc.Key{V1},
	Schemas: []string{bill.ShortSchemaCharge},
}

var extensions = []*cbc.Definition{
	{
		Key:   ExtKeyPremises,
		Usage: supplierUsage,
		Name: i18n.String{
			i18n.EN: "Fiskal: Business Premises Label",
			i18n.HR: "Fiskal: Oznaka poslovnog prostora",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Label of the business premises the invoice is issued in, as
				registered in ePorezna: up to 20 letters and digits (OznPosPr).
				Set on the supplier of each invoice.
			`),
		},
		Pattern: `^[0-9a-zA-Z]{1,20}$`,
	},
	{
		Key:   ExtKeyDevice,
		Usage: supplierUsage,
		Name: i18n.String{
			i18n.EN: "Fiskal: Device Label",
			i18n.HR: "Fiskal: Oznaka naplatnog uređaja",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Label of the device, such as a till, that issued the invoice: up to
				20 digits with no leading zero, unique within the business premises
				(OznNapUr). Set on the supplier of each invoice.
			`),
		},
		Pattern: `^[1-9][0-9]{0,19}$`,
	},
	{
		Key:   ExtKeySequenceScope,
		Usage: supplierUsage,
		Name: i18n.String{
			i18n.EN: "Fiskal: Numbering Scope",
			i18n.HR: "Fiskal: Oznaka slijednosti",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				What the invoice numbers count within (OznSlijed): the business
				premises (P, the default) or the device (N). Set on the supplier.
			`),
		},
		Values: []*cbc.Definition{
			{Code: SequencePremises, Name: i18n.String{
				i18n.EN: "Per business premises",
				i18n.HR: "Na razini poslovnog prostora",
			}},
			{Code: SequenceDevice, Name: i18n.String{
				i18n.EN: "Per device",
				i18n.HR: "Na razini naplatnog uređaja",
			}},
		},
	},
	{
		Key:   ExtKeyTaxCategory,
		Usage: chargeUsage,
		Name: i18n.String{
			i18n.EN: "Fiskal: Tax Category",
			i18n.HR: "Fiskal: Vrsta poreza",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				The tax a charge on the whole invoice carries, set on a charge
				without taxes. PP is the consumption tax (porez na potrošnju) on
				drinks served in catering: the charge gives the municipality's
				rate as its percent, from 0 to 3 %, and the amount without VAT of
				the drinks as its base, and GOBL works out its amount. CIS
				receives it as the consumption tax (Pnp). An invoice can carry PP
				as a tax on its drink lines instead, with the hr regime's PP
				category, but not in both forms. A charge without taxes and
				without this extension is a fee (Naknade).
			`),
		},
		Values: []*cbc.Definition{
			{Code: TaxLabelPP, Name: i18n.String{
				i18n.EN: "Consumption tax",
				i18n.HR: "Porez na potrošnju",
			}},
		},
	},
	{
		Key:   ExtKeyVATStatus,
		Usage: supplierUsage,
		Name: i18n.String{
			i18n.EN: "Fiskal: VAT Status",
			i18n.HR: "Fiskal: Status u sustavu PDV-a",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Whether the supplier is registered for VAT (USustPdv), set on the
				supplier. Every Croatian supplier has an OIB in its tax ID, so the
				tax ID can't say it. A supplier not registered for VAT, such as a
				small taxpayer, must not charge VAT, and CIS receives only the
				total of its invoices.
			`),
		},
		Values: []*cbc.Definition{
			{Code: VATStatusRegistered, Name: i18n.String{
				i18n.EN: "Registered for VAT",
				i18n.HR: "U sustavu PDV-a",
			}},
			{Code: VATStatusNotRegistered, Name: i18n.String{
				i18n.EN: "Not registered for VAT",
				i18n.HR: "Nije u sustavu PDV-a",
			}},
		},
	},
}
