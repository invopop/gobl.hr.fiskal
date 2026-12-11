package fiskal_test

import (
	"strings"
	"testing"

	"github.com/invopop/gobl.hr.fiskal/addon/fiskal"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/head"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestStampDefinitions checks that the addon registers its stamps, so the
// GOBL docs list them with their names.
func TestStampDefinitions(t *testing.T) {
	for _, key := range []cbc.Key{fiskal.StampZKI, fiskal.StampJIR, fiskal.StampQR} {
		t.Run(key.String(), func(t *testing.T) {
			def := head.StampDefFor(key)
			require.NotNil(t, def)
			assert.Contains(t, def.Usage.Keys, fiskal.V1)
		})
	}
	assert.Len(t, head.FilterStampDefs([]cbc.Key{fiskal.V1}, nil), 3)
}

// TestExtensionUsage checks that each extension says where it goes, so the
// GOBL docs can show it.
func TestExtensionUsage(t *testing.T) {
	want := map[cbc.Key]string{
		fiskal.ExtKeyPremises:      org.ShortSchemaParty,
		fiskal.ExtKeyDevice:        org.ShortSchemaParty,
		fiskal.ExtKeySequenceScope: org.ShortSchemaParty,
		fiskal.ExtKeyTaxCategory:   bill.ShortSchemaCharge,
		fiskal.ExtKeyVATStatus:     org.ShortSchemaParty,
	}
	for key, schema := range want {
		t.Run(key.String(), func(t *testing.T) {
			def := tax.ExtensionForKey(key)
			require.NotNil(t, def)
			require.NotNil(t, def.Usage)
			assert.Equal(t, []cbc.Key{fiskal.V1}, def.Usage.Keys)
			assert.Equal(t, []string{schema}, def.Usage.Schemas)
		})
	}
}

// TestDefinitionNamesPrefixed checks that each extension and stamp name
// starts with the system's name, the same in every language, as GOBL asks
// of addon definitions.
func TestDefinitionNamesPrefixed(t *testing.T) {
	ad := tax.AddonForKey(fiskal.V1)
	require.NotNil(t, ad)
	defs := append(append([]*cbc.Definition{}, ad.Extensions...), ad.Stamps...)
	for _, def := range defs {
		t.Run(def.Key.String(), func(t *testing.T) {
			for _, lang := range []i18n.Lang{i18n.EN, i18n.HR} {
				assert.True(t, strings.HasPrefix(def.Name.In(lang), "Fiskal: "), "%s: %s", lang, def.Name.In(lang))
			}
		})
	}
}
