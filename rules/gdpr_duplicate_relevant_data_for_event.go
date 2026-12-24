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
	for _, relevantData := range m.Extensions.Gdpr.RelevantData {
		eventName, ok := relevantData.Event().Text()
		if !ok {
			continue
		}
		scope := relevantData.Scope()
		key := model.EventKey(
			scopeField(scope, "domain"),
			scopeField(scope, "boundedContext"),
			scopeField(scope, "aggregate"),
			eventName,
		)
		byEvent[key] = append(byEvent[key], relevantData)
	}

	keys := make([]string, 0, len(byEvent))
	for key := range byEvent {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		markings := byEvent[key]
		if len(markings) < 2 {
			continue
		}
		sort.Slice(markings, func(i, j int) bool {
			return isBefore(markings[i].Name().Location(), markings[j].Name().Location())
		})
		first := markings[0]
		firstName, _ := first.Name().Text()
		eventName, _ := first.Event().Text()

		for _, duplicate := range markings[1:] {
			duplicateName, _ := duplicate.Name().Text()
			report.Report(diag.Diagnostic{
				Message:  fmt.Sprintf("gdpr-relevant-data %q marks event %q which is already marked by %q", duplicateName, eventName, firstName),
				Location: duplicate.Event().Location(),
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
