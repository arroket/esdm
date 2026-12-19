# gdpr-relevant-data

Top-level GDPR document. A `gdpr-relevant-data` document names one Event in the core model, lists the top-level properties of its `data` that are relevant for GDPR, names the Event(s) that permanently erase them, optionally names the properties whose values must be unique, and optionally captures retention rules and restriction Events.

## Schema

```yaml
--8<-- "reference/extensions/gdpr/gdpr-relevant-data.yaml"
```

## Anatomy

`scope` identifies the scope of the marked Event and matches its core scope: either an aggregate scope (`domain`, `boundedContext`, `aggregate`) for an aggregate-owned Event, or a bounded-context scope (`domain`, `boundedContext`) for a free-standing Event.

`event` names the Event within `scope`. At most one `gdpr-relevant-data` document may mark a given Event in the same scope.

`fields` is a required, non-empty list of distinct top-level property names of the Event's `data`. Keeping `fields` flat avoids mixing personal and non-personal attributes inside one nested object.

`erasedBy` is a required, non-empty list of distinct Event names within the same `scope` that permanently erase the marked data. Under GDPR storage limitation, every piece of personal data has an end of life, so at least one erasure Event is required. An Event cannot list itself in `erasedBy`.

`unique` is an optional, non-empty list of distinct property names, each of which must also be listed in `fields`. It marks values that must differ between instances. The same property name in the same bounded context forms one pool of values: while a value is not erased, no two instances hold the same value in the pool. An instance holds the value of its latest Event that carries the property, and a value is free again once one of the `erasedBy` Events has occurred for its instance. How values are compared, for example without regard to case, belongs to the description of the property. `unique` describes the data; the Commands that reject a duplicate state that in their own `constraints`.

`retention` is an optional object for data kept for a defined period or under a statutory retention duty before erasure. Inside `retention`:

- `rule` is required and states the domain-level retention rule in natural language.
- `duration` is optional and carries a structured `value` (a positive integer) and `unit` – one of `seconds`, `minutes`, `hours`, `days`, `weeks`, `months`, or `years`, matching the timer delay shape in the core schema.
- `restrictedBy` is optional and lists one or more distinct Event names within the same `scope` that restrict processing of the data during retention (for example under GDPR Art. 18). An Event cannot list itself in `restrictedBy`.

The common document-level fields complete the picture: `apiVersion` is `schema.esdm.io/gdpr/v1`, `kind` is `gdpr-relevant-data`, `name` is the document's kebab-case identifier, `description` carries free-form prose, and `metadata` holds non-semantic `labels` and `annotations`.
