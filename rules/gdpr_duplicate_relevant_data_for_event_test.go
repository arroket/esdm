package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGdprDuplicateRelevantDataForEvent(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/duplicate-relevant-data-for-event")

	t.Run("does not throw when each event is marked at most once", func(t *testing.T) {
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

	t.Run("throws when two documents mark the same event in the same scope", func(t *testing.T) {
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
---
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: registered-gdpr-extra
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
event: registered
fields:
  - plan
erasedBy:
  - erased
`
		diags := runRule(t, rule, buildModel(t, yaml))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "registered-gdpr-extra")
		assert.Contains(t, diags[0].Message, "registered-gdpr-relevant-data")
		require.Len(t, diags[0].Related, 1)
		assert.Contains(t, diags[0].Related[0].Message, "registered-gdpr-relevant-data")
	})
}
