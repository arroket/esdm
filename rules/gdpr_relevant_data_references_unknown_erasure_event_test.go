package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGdprRelevantDataReferencesUnknownErasureEvent(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/relevant-data-references-unknown-erasure-event")

	t.Run("does not throw when every erasedBy event exists in the same scope", func(t *testing.T) {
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
erasedBy:
  - erased
`
		assert.Empty(t, runRule(t, rule, buildModel(t, yaml)))
	})

	t.Run("throws when an erasedBy event does not exist", func(t *testing.T) {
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
erasedBy:
  - phantom-erased
`
		diags := runRule(t, rule, buildModel(t, yaml))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "phantom-erased")
	})

	t.Run("throws when erasedBy references the marked event itself", func(t *testing.T) {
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
erasedBy:
  - registered
`
		diags := runRule(t, rule, buildModel(t, yaml))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "itself")
	})
}
