package rules

import (
	"context"
	"fmt"

	"github.com/thenativeweb/esdm/diag"
	"github.com/thenativeweb/esdm/model"
)

const ruleIDGdprRelevantDataReferencesUnknownRestrictionEvent = "esdm/gdpr/relevant-data-references-unknown-restriction-event"

type gdprRelevantDataReferencesUnknownRestrictionEventRule struct{}

func newGdprRelevantDataReferencesUnknownRestrictionEventRule() *gdprRelevantDataReferencesUnknownRestrictionEventRule {
	return &gdprRelevantDataReferencesUnknownRestrictionEventRule{}
}

func (*gdprRelevantDataReferencesUnknownRestrictionEventRule) Meta() Meta {
	return Meta{
		ID:          ruleIDGdprRelevantDataReferencesUnknownRestrictionEvent,
		Extension:   "gdpr",
		Severity:    diag.SeverityError,
		Description: "Every entry of `retention.restrictedBy` in a `gdpr-relevant-data` document must be a declared Event in the same scope, and must not be the marked Event itself. Otherwise the document points to a restriction Event that does not exist or claims an Event restricts its own data.",
	}
}

func (*gdprRelevantDataReferencesUnknownRestrictionEventRule) Check(ctx context.Context, m *model.Model, report diag.Reporter) {
	for _, relevantData := range sortedByName(m.Extensions.Gdpr.RelevantData) {
		retention := relevantData.Retention()
		if !retention.Exists() {
			continue
		}
		eventName, _ := relevantData.Event().Text()
		scope := relevantData.Scope()
		domain := scopeField(scope, "domain")
		boundedContext := scopeField(scope, "boundedContext")
		aggregate := scopeField(scope, "aggregate")
		name, _ := relevantData.Name().Text()

		for _, restrictionNode := range retention.Field("restrictedBy").Seq() {
			restrictionEvent, ok := restrictionNode.Text()
			if !ok {
				continue
			}
			if restrictionEvent == eventName {
				report.Report(diag.Diagnostic{
					Message:  fmt.Sprintf("gdpr-relevant-data %q retention.restrictedBy must not reference the marked event %q itself", name, restrictionEvent),
					Location: restrictionNode.Location(),
				})
				continue
			}
			if _, ok := m.LookupEvent(domain, boundedContext, aggregate, restrictionEvent); ok {
				continue
			}
			report.Report(diag.Diagnostic{
				Message:  fmt.Sprintf("gdpr-relevant-data %q retention.restrictedBy references event %q which is not declared in the model", name, restrictionEvent),
				Location: restrictionNode.Location(),
			})
		}
	}
}
