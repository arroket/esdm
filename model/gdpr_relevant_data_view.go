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
func (p GdprRelevantDataView) Scope() ast.Node {
	return p.Field("scope")
}

// Event returns the name of the event the document is
// about.
func (p GdprRelevantDataView) Event() ast.Node {
	return p.Field("event")
}

// Fields returns the list of event data properties that
// are relevant for GDPR.
func (p GdprRelevantDataView) Fields() ast.Node {
	return p.Field("fields")
}

// ErasedBy returns the list of event names in the same
// scope that permanently erase the marked data.
func (p GdprRelevantDataView) ErasedBy() ast.Node {
	return p.Field("erasedBy")
}

// Unique returns the optional list of marked event data
// properties whose values must be unique.
func (p GdprRelevantDataView) Unique() ast.Node {
	return p.Field("unique")
}

// Retention returns the optional retention block (rule,
// optional duration, and optional restrictedBy events).
func (p GdprRelevantDataView) Retention() ast.Node {
	return p.Field("retention")
}
