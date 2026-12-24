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
	for _, relevantData := range sortedByName(m.Extensions.Gdpr.RelevantData) {
		eventName, ok := relevantData.Event().Text()
		if !ok {
			continue
		}
		scope := relevantData.Scope()
		event, ok := m.LookupEvent(scopeField(scope, "domain"), scopeField(scope, "boundedContext"), scopeField(scope, "aggregate"), eventName)
		if !ok {
			continue
		}
		name, _ := relevantData.Name().Text()
		for _, fieldNode := range relevantData.Fields().Seq() {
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
