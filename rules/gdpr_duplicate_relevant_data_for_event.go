package rules

import (
	"context"
	"fmt"
	"sort"

	"github.com/thenativeweb/esdm/diag"
	"github.com/thenativeweb/esdm/model"
)

const ruleIDGdprDuplicateRelevantDataForEvent = "esdm/gdpr/duplicate-relevant-data-for-event"

type gdprDuplicateRelevantDataForEventRule struct{}

func newGdprDuplicateRelevantDataForEventRule() *gdprDuplicateRelevantDataForEventRule {
	return &gdprDuplicateRelevantDataForEventRule{}
}

func (*gdprDuplicateRelevantDataForEventRule) Meta() Meta {
	return Meta{
		ID:          ruleIDGdprDuplicateRelevantDataForEvent,
		Extension:   "gdpr",
		Severity:    diag.SeverityError,
		Description: "At most one `gdpr-relevant-data` document may mark a given Event in the same scope. Splitting GDPR annotations for one Event across multiple documents makes it hard to verify that every personal field and its erasure path are accounted for.",
	}
}

func (*gdprDuplicateRelevantDataForEventRule) Check(ctx context.Context, m *model.Model, report diag.Reporter) {
	byEvent := make(map[string][]model.GdprRelevantDataView)
	for _, doc := range m.Extensions.Gdpr.RelevantData {
		eventName, ok := doc.Event().Text()
		if !ok {
			continue
		}
		scope := doc.Scope()
		key := model.EventKey(
			scopeField(scope, "domain"),
			scopeField(scope, "boundedContext"),
			scopeField(scope, "aggregate"),
			eventName,
		)
		byEvent[key] = append(byEvent[key], doc)
	}

	keys := make([]string, 0, len(byEvent))
	for k := range byEvent {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		docs := byEvent[key]
		if len(docs) < 2 {
			continue
		}
		sort.Slice(docs, func(i, j int) bool {
			return isBefore(docs[i].Name().Location(), docs[j].Name().Location())
		})
		first := docs[0]
		firstName, _ := first.Name().Text()
		for _, dup := range docs[1:] {
			dupName, _ := dup.Name().Text()
			eventName, _ := dup.Event().Text()
			report.Report(diag.Diagnostic{
				Message:  fmt.Sprintf("gdpr-relevant-data %q marks event %q which is already marked by %q", dupName, eventName, firstName),
				Location: dup.Event().Location(),
				Related: []diag.Related{
					{
						Message:  fmt.Sprintf("gdpr-relevant-data %q marks event %q here", firstName, eventName),
						Location: first.Event().Location(),
					},
				},
			})
		}
	}
}
