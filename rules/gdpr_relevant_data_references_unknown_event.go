package rules

import (
	"context"
	"fmt"

	"github.com/thenativeweb/esdm/diag"
	"github.com/thenativeweb/esdm/model"
)

const ruleIDGdprRelevantDataReferencesUnknownEvent = "esdm/gdpr/relevant-data-references-unknown-event"

type gdprRelevantDataReferencesUnknownEventRule struct{}

func newGdprRelevantDataReferencesUnknownEventRule() *gdprRelevantDataReferencesUnknownEventRule {
	return &gdprRelevantDataReferencesUnknownEventRule{}
}

func (*gdprRelevantDataReferencesUnknownEventRule) Meta() Meta {
	return Meta{
		ID:          ruleIDGdprRelevantDataReferencesUnknownEvent,
		Extension:   "gdpr",
		Severity:    diag.SeverityError,
		Description: "The `event` of a `gdpr-relevant-data` document must be an Event that is declared in the model, in the scope the document names. Otherwise the document says something about an Event that does not exist.",
	}
}

func (*gdprRelevantDataReferencesUnknownEventRule) Check(ctx context.Context, m *model.Model, report diag.Reporter) {
	for _, relevantData := range sortedByName(m.Extensions.Gdpr.RelevantData) {
		eventNode := relevantData.Event()
		eventName, ok := eventNode.Text()
		if !ok {
			continue
		}
		scope := relevantData.Scope()
		if _, ok := m.LookupEvent(scopeField(scope, "domain"), scopeField(scope, "boundedContext"), scopeField(scope, "aggregate"), eventName); ok {
			continue
		}
		name, _ := relevantData.Name().Text()
		report.Report(diag.Diagnostic{
			Message:  fmt.Sprintf("gdpr-relevant-data %q references event %q which is not declared in the model", name, eventName),
			Location: eventNode.Location(),
		})
	}
}
