package rules

import (
	"context"
	"fmt"

	"github.com/thenativeweb/esdm/diag"
	"github.com/thenativeweb/esdm/model"
)

const ruleIDGdprRelevantDataReferencesUnknownErasureEvent = "esdm/gdpr/relevant-data-references-unknown-erasure-event"

type gdprRelevantDataReferencesUnknownErasureEventRule struct{}

func newGdprRelevantDataReferencesUnknownErasureEventRule() *gdprRelevantDataReferencesUnknownErasureEventRule {
	return &gdprRelevantDataReferencesUnknownErasureEventRule{}
}

func (*gdprRelevantDataReferencesUnknownErasureEventRule) Meta() Meta {
	return Meta{
		ID:          ruleIDGdprRelevantDataReferencesUnknownErasureEvent,
		Extension:   "gdpr",
		Severity:    diag.SeverityError,
		Description: "Every entry of `erasedBy` in a `gdpr-relevant-data` document must be a declared Event in the same scope, and must not be the marked Event itself. Otherwise the document points to an erasure Event that does not exist or claims an Event erases its own data.",
	}
}

func (*gdprRelevantDataReferencesUnknownErasureEventRule) Check(ctx context.Context, m *model.Model, report diag.Reporter) {
	for _, relevantData := range sortedByName(m.Extensions.Gdpr.RelevantData) {
		eventName, _ := relevantData.Event().Text()
		scope := relevantData.Scope()
		domain := scopeField(scope, "domain")
		boundedContext := scopeField(scope, "boundedContext")
		aggregate := scopeField(scope, "aggregate")
		name, _ := relevantData.Name().Text()

		for _, erasureNode := range relevantData.ErasedBy().Seq() {
			erasureEvent, ok := erasureNode.Text()
			if !ok {
				continue
			}
			if erasureEvent == eventName {
				report.Report(diag.Diagnostic{
					Message:  fmt.Sprintf("gdpr-relevant-data %q erasedBy must not reference the marked event %q itself", name, erasureEvent),
					Location: erasureNode.Location(),
				})
				continue
			}
			if _, ok := m.LookupEvent(domain, boundedContext, aggregate, erasureEvent); ok {
				continue
			}
			report.Report(diag.Diagnostic{
				Message:  fmt.Sprintf("gdpr-relevant-data %q erasedBy references event %q which is not declared in the model", name, erasureEvent),
				Location: erasureNode.Location(),
			})
		}
	}
}
