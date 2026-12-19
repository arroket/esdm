# GDPR

The **GDPR** extension marks which properties of an Event are relevant for GDPR, **which Event(s) permanently erase them**, which values **must stay unique**, and – when applicable – **the retention rule and restriction Event(s)** that apply before erasure. It stays strictly technology-free: it does not say where data is stored or how erasure is implemented.

The data does not have to be about a person. Any property that GDPR touches can be listed alongside the Event that ends its life in the domain.

## When You'd Reach for It

Use it when a model must show **which Event data GDPR touches and how its lifecycle ends**. The core model stays free of compliance annotations, and the GDPR documents live next to the model in their own `.esdm.yaml` files.

## Immediate Erasure Example

When personal data can be erased on request without a statutory retention period, name the Event, its GDPR-relevant `fields`, and `erasedBy`:

```yaml
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: registered-gdpr-relevant-data
scope:
  domain: accounts
  boundedContext: identity
  aggregate: user
event: registered
fields:
  - email
  - name
erasedBy:
  - erased
```

The `scope` matches the Event's scope in the core model. `event` is the Event's name, each entry of `fields` is a top-level property of its `data`, and `erasedBy` lists the Event(s) in the same scope that permanently erase the data.

## Unique Values Example

When a marked value must differ between instances – for example the email address of an account – add `unique` with the property name. **Every Event that lists the same property name under `unique` in the same bounded context draws from one pool of values.**

```yaml
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: provisioned-gdpr-relevant-data
scope:
  domain: accounts
  boundedContext: identity
  aggregate: user
event: provisioned
fields:
  - email
erasedBy:
  - erased
unique:
  - email
```

While a value is not erased, no two instances hold the same value in the pool. An instance holds the value of its latest Event that carries the property, and the value is free again once one of its `erasedBy` Events has occurred. Together with a `registered` document that also lists `email` under `unique`, an address that is registered cannot be provisioned for a second account. How values are compared, for example without regard to case, belongs to the description of the property. The Commands that reject a duplicate state that in their own `constraints`; `unique` describes the data and its end of life.

## Statutory Retention and Restriction Example

When law requires keeping data for a fixed period – for example invoices under tax law – add a `retention` block with the `rule`, an optional structured `duration`, and any `restrictedBy` Event(s) that restrict processing under GDPR Art. 18 until erasure can happen:

```yaml
apiVersion: schema.esdm.io/gdpr/v1
kind: gdpr-relevant-data
name: issued-gdpr-relevant-data
scope:
  domain: billing
  boundedContext: invoicing
  aggregate: invoice
event: issued
fields:
  - recipientName
  - billingAddress
erasedBy:
  - erased
retention:
  duration:
    value: 7
    unit: years
  rule: Kept for 7 years from end of fiscal year under statutory tax law.
  restrictedBy:
    - archived-for-retention
```

## What the Linter Checks

The linter checks that the marked Event exists, that every listed field is a property of its `data`, that every `unique` entry is also listed in `fields`, that every `erasedBy` and `retention.restrictedBy` Event exists in the same scope and is not the marked Event itself, and that at most one document marks a given Event. See **[Linter Rules](/extensions/gdpr/reference/linter-rules.md)** and the **[GDPR Reference](/extensions/gdpr/reference/overview.md)**.
