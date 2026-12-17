package rules

import (
	"context"
	"fmt"

	"github.com/thenativeweb/esdm/diag"
	"github.com/thenativeweb/esdm/model"
)

const ruleIDGdprRelevantDataReferencesUnknownField = "esdm/gdpr/relevant-data-references-unknown-field"

type gdprRelevantDataReferencesUnknownFieldRule struct{}

func newGdprRelevantDataReferencesUnknownFieldRule() *gdprRelevantDataReferencesUnknownFieldRule {
	return &gdprRelevantDataReferencesUnknownFieldRule{}
}

func (*gdprRelevantDataReferencesUnknownFieldRule) Meta() Meta {
	return Meta{
		ID:          ruleIDGdprRelevantDataReferencesUnknownField,
		Extension:   "gdpr",
		Severity:    diag.SeverityError,
		Description: "Every entry of `fields` in a `gdpr-relevant-data` document must be a property of the `data` of the Event it names. Otherwise the document marks a field that the Event does not carry. If the Event itself does not exist, the rule stays silent: another rule reports that.",
	}
}

func (*gdprRelevantDataReferencesUnknownFieldRule) Check(ctx context.Context, m *model.Model, report diag.Reporter) {
	for _, doc := range sortedByName(m.Extensions.Gdpr.RelevantData) {
		eventName, ok := doc.Event().Text()
		if !ok {
			continue
		}
		scope := doc.Scope()
		event, found := m.LookupEvent(scopeField(scope, "domain"), scopeField(scope, "boundedContext"), scopeField(scope, "aggregate"), eventName)
		if !found {
			continue
		}
		name, _ := doc.Name().Text()
		for _, fieldNode := range doc.Fields().Seq() {
			field, ok := fieldNode.Text()
			if !ok {
				continue
			}
			if SchemaHasProperty(event.Data(), field) {
				continue
			}
			report.Report(diag.Diagnostic{
				Message:  fmt.Sprintf("gdpr-relevant-data %q field %q is not declared in data.properties of event %q", name, field, eventName),
				Location: fieldNode.Location(),
			})
		}
	}
}
