package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGdprRelevantDataReferencesUnknownField(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/relevant-data-references-unknown-field")

	t.Run("does not throw when every field is a property of the event data", func(t *testing.T) {
		yaml := gdprRelevantDataParents + `---
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: registered-gdpr-relevant-data
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
event: registered
fields:
  - email
  - plan
erasedBy:
  - erased
`
		assert.Empty(t, runRule(t, rule, buildModel(t, yaml)))
	})

	t.Run("throws for each field that is not a property of the event data", func(t *testing.T) {
		yaml := gdprRelevantDataParents + `---
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: registered-gdpr-relevant-data
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
event: registered
fields:
  - email
  - emial
  - nick
erasedBy:
  - erased
`
		diags := runRule(t, rule, buildModel(t, yaml))
		require.Len(t, diags, 2)
		assert.Contains(t, diags[0].Message, "emial")
		assert.Contains(t, diags[1].Message, "nick")
	})

	t.Run("stays silent when the event does not exist", func(t *testing.T) {
		yaml := gdprRelevantDataParents + `---
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: registered-gdpr-relevant-data
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
event: phantom-event
fields:
  - email
erasedBy:
  - erased
`
		assert.Empty(t, runRule(t, rule, buildModel(t, yaml)))
	})
}
