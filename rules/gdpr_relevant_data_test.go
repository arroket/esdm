package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func gdprRelevantData(event, fields, erasedBy, extra string) string {
	return gdprRelevantDataParents + `---
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: registered-gdpr-relevant-data
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
event: ` + event + `
fields: ` + fields + `
erasedBy: ` + erasedBy + `
` + extra
}

func TestGdprRelevantDataReferencesUnknownEvent(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/relevant-data-references-unknown-event")

	t.Run("does not throw when the event exists", func(t *testing.T) {
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", ""))))
	})

	t.Run("throws when the event does not exist", func(t *testing.T) {
		diags := runRule(t, rule, buildModel(t, gdprRelevantData("phantom-event", "[email]", "[erased]", "")))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "phantom-event")
	})
}

func TestGdprRelevantDataReferencesUnknownField(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/relevant-data-references-unknown-field")

	t.Run("does not throw when every field is a property of the event data", func(t *testing.T) {
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email, plan]", "[erased]", ""))))
	})

	t.Run("throws for each field that is not a property of the event data", func(t *testing.T) {
		diags := runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email, emial, nick]", "[erased]", "")))
		require.Len(t, diags, 2)
		assert.Contains(t, diags[0].Message, "emial")
		assert.Contains(t, diags[1].Message, "nick")
	})

	t.Run("stays silent when the event does not exist", func(t *testing.T) {
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("phantom-event", "[email]", "[erased]", ""))))
	})
}

func TestGdprRelevantDataReferencesUnknownErasureEvent(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/relevant-data-references-unknown-erasure-event")

	t.Run("does not throw when every erasedBy event exists in the same scope", func(t *testing.T) {
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", ""))))
	})

	t.Run("throws when an erasedBy event does not exist", func(t *testing.T) {
		diags := runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[phantom-erased]", "")))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "phantom-erased")
	})

	t.Run("throws when erasedBy references the marked event itself", func(t *testing.T) {
		diags := runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[registered]", "")))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "itself")
	})
}

func TestGdprRelevantDataReferencesUnknownRestrictionEvent(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/relevant-data-references-unknown-restriction-event")

	t.Run("does not throw when retention is omitted", func(t *testing.T) {
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", ""))))
	})

	t.Run("does not throw when retention has no restrictedBy", func(t *testing.T) {
		extra := "retention:\n  rule: Kept for 30 days.\n  duration:\n    value: 30\n    unit: days\n"
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", extra))))
	})

	t.Run("does not throw when every restrictedBy event exists in the same scope", func(t *testing.T) {
		extra := "retention:\n  rule: Statutory 7-year retention.\n  duration:\n    value: 7\n    unit: years\n  restrictedBy: [archived-for-retention]\n"
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", extra))))
	})

	t.Run("throws when a restrictedBy event does not exist", func(t *testing.T) {
		extra := "retention:\n  rule: Statutory 7-year retention.\n  restrictedBy: [phantom-archived]\n"
		diags := runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", extra)))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "phantom-archived")
	})

	t.Run("throws when restrictedBy references the marked event itself", func(t *testing.T) {
		extra := "retention:\n  rule: Statutory 7-year retention.\n  restrictedBy: [registered]\n"
		diags := runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", extra)))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "itself")
	})
}

func TestGdprDuplicateRelevantDataForEvent(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/duplicate-relevant-data-for-event")

	t.Run("does not throw when each event is marked at most once", func(t *testing.T) {
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", ""))))
	})

	t.Run("throws when two documents mark the same event in the same scope", func(t *testing.T) {
		second := `---
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: registered-gdpr-extra
scope:
  domain: d
  boundedContext: bc
  aggregate: agg
event: registered
fields: [plan]
erasedBy: [erased]
`
		diags := runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", "")+second))
		require.Len(t, diags, 1)
		assert.Contains(t, diags[0].Message, "registered-gdpr-extra")
		assert.Contains(t, diags[0].Message, "registered-gdpr-relevant-data")
		require.Len(t, diags[0].Related, 1)
		assert.Contains(t, diags[0].Related[0].Message, "registered-gdpr-relevant-data")
	})
}

func TestGdprUniqueReferencesUnmarkedField(t *testing.T) {
	rule := findCatalogRule(t, "esdm/gdpr/unique-references-unmarked-field")

	t.Run("does not throw when unique is omitted", func(t *testing.T) {
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email, plan]", "[erased]", ""))))
	})

	t.Run("does not throw when every unique field is listed in fields", func(t *testing.T) {
		assert.Empty(t, runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email, plan]", "[erased]", "unique: [email]\n"))))
	})

	t.Run("throws for each unique field that is not listed in fields", func(t *testing.T) {
		diags := runRule(t, rule, buildModel(t, gdprRelevantData("registered", "[email]", "[erased]", "unique: [email, plan, nick]\n")))
		require.Len(t, diags, 2)
		assert.Contains(t, diags[0].Message, "plan")
		assert.Contains(t, diags[0].Message, "registered-gdpr-relevant-data")
		assert.Contains(t, diags[1].Message, "nick")
	})
}
