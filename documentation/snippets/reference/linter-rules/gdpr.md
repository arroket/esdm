### `esdm/gdpr/duplicate-relevant-data-for-event` { #gdpr-duplicate-relevant-data-for-event }

Severity: `error`

At most one `gdpr-relevant-data` document may mark a given Event in the same scope. Splitting GDPR annotations for one Event across multiple documents makes it hard to verify that every personal field and its erasure path are accounted for.

### `esdm/gdpr/relevant-data-references-unknown-erasure-event` { #gdpr-relevant-data-references-unknown-erasure-event }

Severity: `error`

Every entry of `erasedBy` in a `gdpr-relevant-data` document must be a declared Event in the same scope, and must not be the marked Event itself. Otherwise the document points to an erasure Event that does not exist or claims an Event erases its own data.

### `esdm/gdpr/relevant-data-references-unknown-event` { #gdpr-relevant-data-references-unknown-event }

Severity: `error`

The `event` of a `gdpr-relevant-data` document must be an Event that is declared in the model, in the scope the document names. Otherwise the document says something about an Event that does not exist.

### `esdm/gdpr/relevant-data-references-unknown-field` { #gdpr-relevant-data-references-unknown-field }

Severity: `error`

Every entry of `fields` in a `gdpr-relevant-data` document must be a property of the `data` of the Event it names. Otherwise the document marks a field that the Event does not carry. If the Event itself does not exist, the rule stays silent: another rule reports that.

### `esdm/gdpr/relevant-data-references-unknown-restriction-event` { #gdpr-relevant-data-references-unknown-restriction-event }

Severity: `error`

Every entry of `retention.restrictedBy` in a `gdpr-relevant-data` document must be a declared Event in the same scope, and must not be the marked Event itself. Otherwise the document points to a restriction Event that does not exist or claims an Event restricts its own data.

### `esdm/gdpr/unique-references-unmarked-field` { #gdpr-unique-references-unmarked-field }

Severity: `error`

Every entry of `unique` in a `gdpr-relevant-data` document must also be listed in `fields` of the same document. Otherwise the document demands unique values for data that it does not mark as relevant for GDPR, and nothing says which Event erases the value and frees it again.
