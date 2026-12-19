# GDPR Reference

This chapter is the canonical reference for the GDPR extension. The extension defines a single document kind, `gdpr-relevant-data`, that marks which properties of an Event are relevant for GDPR, names the Event(s) that permanently erase them, optionally names the properties whose values must be unique, and optionally records retention rules and restriction Events.

## Schema Identity

The machine-readable schema is identified by `https://schema.esdm.io/gdpr/v1`. The `apiVersion` field of every GDPR document carries the same identifier without the `https://` scheme – `apiVersion: schema.esdm.io/gdpr/v1`. The extension's version moves independently of the core schema.

## Kinds

- **[gdpr-relevant-data](/extensions/gdpr/reference/gdpr-relevant-data.md)** – Marks the GDPR-relevant properties of one Event, the Event(s) that erase them, optional unique properties, and optional retention rules and restriction Events.

## Linter Rules

The rules of the extension are listed on **[Linter Rules](/extensions/gdpr/reference/linter-rules.md)**, one entry per rule with its severity and what it checks.

## Common Fields

A GDPR document carries the same top-level shape as a core document: `apiVersion`, `kind`, `name`, an optional `description`, and an optional `metadata` block holding non-semantic `labels` and `annotations`. Unknown top-level keys are rejected via `unevaluatedProperties: false`.

## File Convention

The file suffix and document separator are the same as for the core schema: documents end in `.esdm.yaml` and multi-document files use `---` as the separator.
