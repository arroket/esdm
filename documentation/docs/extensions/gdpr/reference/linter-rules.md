# Linter Rules

The GDPR extension brings its own rules. They run with every `esdm lint` and throw only where a model contains `gdpr-relevant-data` documents. They check that a document agrees with the model it describes: that the marked Event exists, that every listed field is a property of its `data`, that every `erasedBy` and `retention.restrictedBy` Event exists in the same scope and is not the marked Event itself, and that at most one document marks a given Event.

All of these rules carry the `gdpr` category. Severities and the format of the IDs are explained on the core **[Linter Rules](/reference/linter-rules.md)** page.

--8<-- "reference/linter-rules/gdpr.md"
