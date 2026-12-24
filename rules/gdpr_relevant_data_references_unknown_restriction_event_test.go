package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGdprRelevantDataReferencesUnknownRestrictionEvent(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/relevant-data-references-unknown-restriction-event")

	t.Run("does not throw when retention is omitted", func(t *testing.T) {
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

	t.Run("does not throw when retention has no restrictedBy", func(t *testing.T) {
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
retention:
  rule: Statutory 7-year retention.
  duration:
    value: 7
    unit: years
`
		assert.Empty(t, runRule(t, rule, buildModel(t, yaml)))
	})

	t.Run("does not throw when every restrictedBy event exists in the same scope", func(t *testing.T) {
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
retention:
  rule: Statutory 7-year retention.
  duration:
    value: 7
    unit: years
  restrictedBy:
    - archived-for-retention
`
		assert.Empty(t, runRule(t, rule, buildModel(t, yaml)))
	})

	t.Run("throws when a restrictedBy event does not exist", func(t *testing.T) {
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
retention:
  rule: Statutory 7-year retention.
  restrictedBy:
    - phantom-archived
`
		diags := runRule(t, rule, buildModel(t, yaml))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "phantom-archived")
	})

	t.Run("throws when restrictedBy references the marked event itself", func(t *testing.T) {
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
retention:
  rule: Statutory 7-year retention.
  restrictedBy:
    - registered
`
		diags := runRule(t, rule, buildModel(t, yaml))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "itself")
	})
}
