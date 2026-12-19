package rules

import (
	"context"
	"fmt"

	"github.com/thenativeweb/esdm/diag"
	"github.com/thenativeweb/esdm/model"
)

const ruleIDGdprUniqueReferencesUnmarkedField = "esdm/gdpr/unique-references-unmarked-field"

type gdprUniqueReferencesUnmarkedFieldRule struct{}

func newGdprUniqueReferencesUnmarkedFieldRule() *gdprUniqueReferencesUnmarkedFieldRule {
	return &gdprUniqueReferencesUnmarkedFieldRule{}
}

func (*gdprUniqueReferencesUnmarkedFieldRule) Meta() Meta {
	return Meta{
		ID:          ruleIDGdprUniqueReferencesUnmarkedField,
		Extension:   "gdpr",
		Severity:    diag.SeverityError,
		Description: "Every entry of `unique` in a `gdpr-relevant-data` document must also be listed in `fields` of the same document. Otherwise the document demands unique values for data that it does not mark as relevant for GDPR, and nothing says which Event erases the value and frees it again.",
	}
}

func (*gdprUniqueReferencesUnmarkedFieldRule) Check(ctx context.Context, m *model.Model, report diag.Reporter) {
	for _, doc := range sortedByName(m.Extensions.Gdpr.RelevantData) {
		name, _ := doc.Name().Text()

		// The rule compares names within the document only. Whether a
		// listed field is a property of the Event data is the job of
		// the rule about unknown fields, so a typo is reported once.
		markedFields := make(map[string]struct{})
		for _, fieldNode := range doc.Fields().Seq() {
			field, ok := fieldNode.Text()
			if !ok {
				continue
			}
			markedFields[field] = struct{}{}
		}

		for _, uniqueNode := range doc.Unique().Seq() {
			field, ok := uniqueNode.Text()
			if !ok {
				continue
			}
			_, isMarked := markedFields[field]
			if isMarked {
				continue
			}
			report.Report(diag.Diagnostic{
				Message:  fmt.Sprintf("gdpr-relevant-data %q unique field %q is not listed in fields", name, field),
				Location: uniqueNode.Location(),
			})
		}
	}
}
