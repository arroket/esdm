package model

import "github.com/thenativeweb/esdm/ast"

// GdprRelevantDataView is the typed view over an ESDM document
// whose kind is "gdpr-relevant-data", defined by the gdpr
// extension schema.
type GdprRelevantDataView struct {
	DocumentViewBase
}

// Scope returns the scope field: the scope of the event
// the document is about (scopeAggregate or
// scopeBoundedContext).
func (g GdprRelevantDataView) Scope() ast.Node {
	return g.Field("scope")
}

// Event returns the name of the event the document is
// about.
func (g GdprRelevantDataView) Event() ast.Node {
	return g.Field("event")
}

// Fields returns the list of event data properties that
// are relevant for GDPR.
func (g GdprRelevantDataView) Fields() ast.Node {
	return g.Field("fields")
}

// ErasedBy returns the list of event names in the same
// scope that permanently erase the marked data.
func (g GdprRelevantDataView) ErasedBy() ast.Node {
	return g.Field("erasedBy")
}

// Retention returns the optional retention block (rule,
// optional duration, and optional restrictedBy events).
func (g GdprRelevantDataView) Retention() ast.Node {
	return g.Field("retention")
}
