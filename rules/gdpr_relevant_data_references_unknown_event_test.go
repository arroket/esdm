package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gdprRelevantDataParents extends the minimal model by an
// event that carries data to mark, an event that restricts
// its processing, and an event that erases it.
const gdprRelevantDataParents = minimalParents + `---
apiVersion: schema.esdm.io/core/v1
kind: event
name: registered
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
data:
  type: object
  properties:
    email:
      type: string
    plan:
      type: string
---
apiVersion: schema.esdm.io/core/v1
kind: event
name: archived-for-retention
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
data:
  type: object
---
apiVersion: schema.esdm.io/core/v1
kind: event
name: erased
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
data:
  type: object
`

func TestGdprRelevantDataReferencesUnknownEvent(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/relevant-data-references-unknown-event")

	t.Run("does not throw when the event exists", func(t *testing.T) {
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

	t.Run("throws when the event does not exist", func(t *testing.T) {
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
		diags := runRule(t, rule, buildModel(t, yaml))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "phantom-event")
	})
}
