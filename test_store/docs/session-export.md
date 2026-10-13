# Session export: planning formats

Exported from the design session. Planning and description only. No implementation code.

---

## 1. Simplified text format for JSON Schema (SJS)

A practical format is a small indentation-based schema language. Call it **SJS** (Simple JSON Schema). It is plain text, diff-friendly, and maps almost line-for-line onto JSON Schema draft 2020-12.

### Rules

- One schema per file, or several named types in one file.
- Indentation (2 spaces) means “belongs to the type above.”
- A line is `name: type` plus optional modifiers.
- `?` after the name means optional. No `?` means required.
- `#` starts a comment. A comment on the line above a field becomes `description`.
- `|` means a union (`anyOf`, or `enum` when every arm is a literal).
- `[]` means array. `{}` means a map (`additionalProperties`).
- Quoted literals are `const` / `enum` values.
- Constraints go on indented lines: `min`, `max`, `pattern`, `format`, `default`.

Types: `string`, `number`, `integer`, `boolean`, `null`, a named type, or an inline object.

### Example

```text
# A customer record
Customer: object
  id: string
    format: uuid
  name: string
    min: 1
    max: 200
  email?: string
    format: email
  age?: integer
    min: 0
    max: 120
  status: "active" | "inactive" | "pending"
    default: "active"
  tags: string[]
    minItems: 0
    unique: true
  address?: Address
  metadata?: string{}

Address: object
  street: string
  city: string
  postalCode: string
    pattern: "^[0-9]{5}$"
  country: string
    min: 2
    max: 2
```

### Conversion

| SJS | JSON Schema |
|---|---|
| `Name: object` | `{ "$id": "Name", "type": "object", "additionalProperties": false }` |
| field without `?` | listed in `required` |
| field with `?` | property, not required |
| `# comment` above a field | `description` |
| `string[]` | `{ "type": "array", "items": { "type": "string" } }` |
| `string{}` | `{ "type": "object", "additionalProperties": { "type": "string" } }` |
| `"a" \| "b"` | `{ "enum": ["a", "b"] }` |
| `A \| B` (named types) | `{ "anyOf": [{ "$ref": "#/$defs/A" }, { "$ref": "#/$defs/B" }] }` |
| `min` / `max` on string | `minLength` / `maxLength` |
| `min` / `max` on number | `minimum` / `maximum` |
| `minItems` / `unique` | `minItems` / `uniqueItems` |
| `format`, `pattern`, `default` | same keywords |
| later named types | `$defs` |

`Customer` becomes:

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "Customer",
  "type": "object",
  "additionalProperties": false,
  "description": "A customer record",
  "required": ["id", "name", "status", "tags"],
  "properties": {
    "id": { "type": "string", "format": "uuid" },
    "name": { "type": "string", "minLength": 1, "maxLength": 200 },
    "email": { "type": "string", "format": "email" },
    "age": { "type": "integer", "minimum": 0, "maximum": 120 },
    "status": { "enum": ["active", "inactive", "pending"], "default": "active" },
    "tags": { "type": "array", "items": { "type": "string" }, "minItems": 0, "uniqueItems": true },
    "address": { "$ref": "#/$defs/Address" },
    "metadata": { "type": "object", "additionalProperties": { "type": "string" } }
  },
  "$defs": {
    "Address": {
      "type": "object",
      "additionalProperties": false,
      "required": ["street", "city", "postalCode", "country"],
      "properties": {
        "street": { "type": "string" },
        "city": { "type": "string" },
        "postalCode": { "type": "string", "pattern": "^[0-9]{5}$" },
        "country": { "type": "string", "minLength": 2, "maxLength": 2 }
      }
    }
  }
}
```

### What to leave out

Do not encode `if`/`then`, `unevaluatedProperties`, or annotation keywords in the text form. Those are rare in review and make the file hard to read. If a schema needs them, allow a fenced escape:

```text
extra:
  ```json
  { "unevaluatedProperties": false }
  ```
```

The converter merges that object into the generated schema. Everything else stays in the simple syntax so a normal editor and a normal diff are enough.

---

## 2. Architecture planning sketch (first, custom text)

A plain-text format for this is **APS** (Architecture Planning Sketch). One file is one exploration. It holds the problem, the functions the system must perform, the AWS services under consideration, one or more alternatives, and a comparison. Mermaid lives in fenced blocks so a normal editor can show it and a later tool can extract it. This phase produces no code, templates, or deployable config.

This custom format was superseded by YAML in the next step. Kept here as session history.

```text
title: Order intake platform
status: exploring
updated: 2026-10-03

problem:
  Accept orders from web and partners, persist them, and notify fulfillment.
  Planning only. No implementation in this file.

constraints:
  - region: us-east-1
  - peak: 200 orders/sec
  - rpo: 1h
  - team: small, prefers managed services

functions:
  accept-order:
    does: Validate and accept an order
    in: HTTP or partner event
    out: OrderAccepted
  persist-order:
    does: Store the order durably
    in: OrderAccepted
    out: stored order id
  notify-fulfillment:
    does: Tell the warehouse an order is ready
    in: stored order
    out: FulfillmentRequested

services:
  api-gateway:
    aws: Amazon API Gateway
    fits: accept-order
  lambda:
    aws: AWS Lambda
    fits: accept-order
  dynamodb:
    aws: Amazon DynamoDB
    fits: persist-order
  sqs:
    aws: Amazon SQS
    fits: notify-fulfillment
  eventbridge:
    aws: Amazon EventBridge
    fits: notify-fulfillment

alternatives:
  A-serverless:
    summary: API Gateway, Lambda, DynamoDB, EventBridge
    uses: api-gateway, lambda, dynamodb, eventbridge
    covers: accept-order, persist-order, notify-fulfillment
  B-queue:
    summary: API Gateway, Lambda, DynamoDB, SQS
    uses: api-gateway, lambda, dynamodb, sqs
    covers: accept-order, persist-order, notify-fulfillment

comparison:
  criteria: operability, latency, failure isolation, cost shape
  prefer: undecided
```

Sections are fixed and appear in that order. Blank lines separate entries. Indentation is two spaces. `#` is a comment and is ignored.

`problem` is the only prose block. It ends at the next top-level key.

`constraints` are planning bounds, not resource settings. Keep them short: region, scale, recovery, team skills, data class.

`functions` are capabilities, not deployments. Each has `does`, `in`, and `out`. A function may later be covered by more than one service.

`services` are candidate AWS building blocks. `aws` is the product name. `fits` lists function ids. Optional lines are `notes` and `avoid-if`.

`alternatives` are named sketches. `uses` and `covers` must refer to ids already defined. An alternative that misses a function is incomplete and should say so in `gaps`.

`comparison` names the criteria used across alternatives. It does not pick a winner unless `prefer` is set.

Tradeoffs under each alternative: `plus`, `minus`, and `open`.

```text
  A-serverless:
    summary: API Gateway, Lambda, DynamoDB, EventBridge
    uses: api-gateway, lambda, dynamodb, eventbridge
    covers: accept-order, persist-order, notify-fulfillment
    plus:
      - no servers to run
      - EventBridge can fan out later without changing the intake path
    minus:
      - more services to trace when an order is lost
      - cold starts on the accept path
    open:
      - who retries a failed fulfillment event?
```

Diagrams:

```text
diagrams:
  flow-a:
    shows: A-serverless
    kind: flowchart
    mermaid: |
      flowchart LR
        client[Web or partner] --> apigw[API Gateway]
        apigw --> fn[Lambda]
        fn --> db[DynamoDB]
        fn --> bus[EventBridge]
        bus --> warehouse[Fulfillment]
  flow-b:
    shows: B-queue
    kind: flowchart
    mermaid: |
      flowchart LR
        client[Web or partner] --> apigw[API Gateway]
        apigw --> fn[Lambda]
        fn --> db[DynamoDB]
        fn --> q[SQS]
        q --> warehouse[Fulfillment]
```

Comparison table:

```text
scores:
  criteria: operability | latency | failure isolation | cost shape
  A-serverless: mixed | good | good | scales to zero
  B-queue: good | good | better | low while idle
  notes:
    - B isolates fulfillment with a queue
    - A is easier to extend with new consumers
```

What this file is not: no IAM, no resource names, no CDK, no Terraform, no capacity numbers beyond the constraints.

---

## 3. Same planning file, in YAML

Use one YAML file per exploration. YAML is the whole format: standard indentation, comments, lists, and block scalars. Mermaid stays in a literal block. This phase still produces no code or deployable config.

```yaml
title: Order intake platform
status: exploring          # exploring | comparing | parked
updated: 2026-10-03

problem: >
  Accept orders from web and partners, persist them, and notify fulfillment.
  Planning only. No implementation in this file.

constraints:
  region: us-east-1
  peak: 200 orders/sec
  rpo: 1h
  team: small, prefers managed services

functions:
  accept-order:
    does: Validate and accept an order
    in: HTTP or partner event
    out: OrderAccepted
  persist-order:
    does: Store the order durably
    in: OrderAccepted
    out: stored order id
  notify-fulfillment:
    does: Tell the warehouse an order is ready
    in: stored order
    out: FulfillmentRequested

services:
  api-gateway:
    aws: Amazon API Gateway
    fits: [accept-order]
  lambda:
    aws: AWS Lambda
    fits: [accept-order]
  dynamodb:
    aws: Amazon DynamoDB
    fits: [persist-order]
  sqs:
    aws: Amazon SQS
    fits: [notify-fulfillment]
  eventbridge:
    aws: Amazon EventBridge
    fits: [notify-fulfillment]

alternatives:
  A-serverless:
    summary: API Gateway, Lambda, DynamoDB, EventBridge
    uses: [api-gateway, lambda, dynamodb, eventbridge]
    covers: [accept-order, persist-order, notify-fulfillment]
    plus:
      - no servers to run
      - EventBridge can fan out later without changing the intake path
    minus:
      - more services to trace when an order is lost
      - cold starts on the accept path
    open:
      - who retries a failed fulfillment event?
  B-queue:
    summary: API Gateway, Lambda, DynamoDB, SQS
    uses: [api-gateway, lambda, dynamodb, sqs]
    covers: [accept-order, persist-order, notify-fulfillment]
    plus:
      - queue isolates fulfillment from intake
      - visible backlog
    minus:
      - another consumer to operate
      - weaker fan-out if more subscribers appear
    open:
      - dead-letter policy not chosen

diagrams:
  flow-a:
    shows: A-serverless
    kind: flowchart
    mermaid: |
      flowchart LR
        client[Web or partner] --> apigw[API Gateway]
        apigw --> fn[Lambda]
        fn --> db[DynamoDB]
        fn --> bus[EventBridge]
        bus --> warehouse[Fulfillment]
  flow-b:
    shows: B-queue
    kind: flowchart
    mermaid: |
      flowchart LR
        client[Web or partner] --> apigw[API Gateway]
        apigw --> fn[Lambda]
        fn --> db[DynamoDB]
        fn --> q[SQS]
        q --> warehouse[Fulfillment]

comparison:
  criteria: [operability, latency, failure isolation, cost shape]
  prefer: undecided
  scores:
    A-serverless:
      operability: mixed
      latency: good
      failure isolation: good
      cost shape: scales to zero
    B-queue:
      operability: good
      latency: good
      failure isolation: better
      cost shape: low while idle
  notes:
    - B isolates fulfillment with a queue
    - A is easier to extend with new consumers
```

Keys stay stable so alternatives can be diffed. `functions` are capabilities. `services` are candidate AWS products, and `fits` points at function ids. `alternatives` only reference those ids. `plus`, `minus`, and `open` are the review surface. `diagrams.*.mermaid` is a literal block; `shows` ties it to an alternative id, or `all`. Scores are words, not weights.

Leave out IAM, resource names, and templates until an alternative is chosen.

---

## 4. Functions, actions, happy path, and errors

A function owns a short definition and an ordered list of actions. Each action has a happy path and the failures worth planning for. Still no handlers, IAM, or templates.

```yaml
title: Order intake platform
status: exploring
updated: 2026-10-03

problem: >
  Accept orders from web and partners, persist them, and notify fulfillment.
  Planning only. No implementation in this file.

constraints:
  region: us-east-1
  peak: 200 orders/sec
  rpo: 1h
  team: small, prefers managed services

functions:
  accept-order:
    does: Validate and accept an order
    in: HTTP or partner event
    out: OrderAccepted
    definition: >
      Reject malformed input before anything is stored.
      A duplicate client token is success, not a second order.
    actions:
      - id: validate
        does: Check required fields and money format
        happy:
          - fields present and total matches lines
          - continue to idempotency check
        errors:
          - condition: missing field or bad amount
            outcome: reject
            caller sees: 400 validation error
            retry: no
      - id: dedupe
        does: Honor the client idempotency token
        happy:
          - new token, continue
          - known token, return the original order id
        errors:
          - condition: token store unavailable
            outcome: fail closed
            caller sees: 503
            retry: yes, with same token
      - id: emit-accepted
        does: Hand off OrderAccepted
        happy:
          - event accepted by the next step
        errors:
          - condition: handoff fails after validation
            outcome: nothing stored
            caller sees: 503
            retry: yes, with same token

  persist-order:
    does: Store the order durably
    in: OrderAccepted
    out: stored order id
    definition: >
      One write is the source of truth. Status starts at accepted.
    actions:
      - id: write-order
        does: Put the order if the id is new
        happy:
          - item created
          - return stored order id
        errors:
          - condition: id already stored
            outcome: treat as success
            caller sees: existing order id
            retry: no
          - condition: throughput or outage
            outcome: not stored
            caller sees: retryable failure
            retry: yes

  notify-fulfillment:
    does: Tell the warehouse an order is ready
    in: stored order
    out: FulfillmentRequested
    definition: >
      Notification may lag the write. It must not create a second order.
    actions:
      - id: publish
        does: Send FulfillmentRequested
        happy:
          - message accepted
          - order stays accepted until the warehouse confirms
        errors:
          - condition: publish fails
            outcome: order remains stored and unnotified
            caller sees: retryable failure
            retry: yes, same order id
          - condition: warehouse rejects the request
            outcome: record the rejection, do not delete the order
            caller sees: failed notification
            retry: only after a human or rule changes the payload

services:
  api-gateway:
    aws: Amazon API Gateway
    fits: [accept-order]
  lambda:
    aws: AWS Lambda
    fits: [accept-order]
  dynamodb:
    aws: Amazon DynamoDB
    fits: [persist-order, accept-order]
    notes: also holds the idempotency token
  sqs:
    aws: Amazon SQS
    fits: [notify-fulfillment]
  eventbridge:
    aws: Amazon EventBridge
    fits: [notify-fulfillment]

alternatives:
  A-serverless:
    summary: API Gateway, Lambda, DynamoDB, EventBridge
    uses: [api-gateway, lambda, dynamodb, eventbridge]
    covers: [accept-order, persist-order, notify-fulfillment]
    binds:
      accept-order: [api-gateway, lambda, dynamodb]
      persist-order: [dynamodb]
      notify-fulfillment: [eventbridge]
    plus:
      - no servers to run
      - new consumers can subscribe without changing intake
    minus:
      - publish failure leaves an accepted order with no event
      - cold starts on the accept path
    open:
      - who retries a failed fulfillment event?

  B-queue:
    summary: API Gateway, Lambda, DynamoDB, SQS
    uses: [api-gateway, lambda, dynamodb, sqs]
    covers: [accept-order, persist-order, notify-fulfillment]
    binds:
      accept-order: [api-gateway, lambda, dynamodb]
      persist-order: [dynamodb]
      notify-fulfillment: [sqs]
    plus:
      - visible backlog when notify fails
      - dead-letter queue fits the publish error
    minus:
      - another consumer to operate
      - weaker fan-out
    open:
      - dead-letter retention not chosen

diagrams:
  flow-a:
    shows: A-serverless
    kind: flowchart
    mermaid: |
      flowchart LR
        client[Caller] --> validate[validate]
        validate -->|happy| dedupe[dedupe]
        validate -->|400| reject[Reject]
        dedupe -->|happy| write[write-order]
        dedupe -->|503| retry[Caller retries]
        write -->|happy| publish[publish]
        write -->|retryable| retry
        publish -->|happy| done[Accepted]
        publish -->|failed| stuck[Stored, not notified]
  flow-b:
    shows: B-queue
    kind: flowchart
    mermaid: |
      flowchart LR
        write[write-order] -->|happy| q[SQS]
        q -->|happy| warehouse[Fulfillment]
        q -->|receive fails| dlq[Dead-letter]
        dlq --> review[Open question]

comparison:
  criteria: [operability, latency, failure isolation, cost shape]
  prefer: undecided
  scores:
    A-serverless:
      operability: mixed
      latency: good
      failure isolation: good
      cost shape: scales to zero
    B-queue:
      operability: good
      latency: good
      failure isolation: better
      cost shape: low while idle
  notes:
    - B matches the notify publish error with a queue and a dead-letter
    - A matches later fan-out, but the unnotified-order case stays open
```

Action fields that matter for review:

- `happy` is the sequence that continues. More than one line is fine when both are success, as with a duplicate token.
- `errors` names the condition, the outcome for stored state, what the caller sees, and whether retry is safe.
- `binds` on an alternative says which services cover which function, so a diagram and a tradeoff point at the same ids.

Error entries stay qualitative. They record the decision, not the mechanism.

---

## 5. External services that already exist

Add an `external` map for systems that already exist and are not candidates to build. A function or action may depend on one. Alternatives do not “use” them as if they were a choice; they only say how they integrate.

```yaml
external:
  warehouse-api:
    kind: http                 # http | event | queue | table | file | manual
    owner: fulfillment team
    exists: true
    endpoint: https://warehouse.example/orders
    contract: POST an order, returns warehouse id or 409 if already sent
    sla: ack within 5s
    notes: no new consumers; payload is their schema

  partner-feed:
    kind: event
    owner: partner platform
    exists: true
    contract: PartnerOrder event, at-least-once
    notes: duplicate deliveries are normal

functions:
  notify-fulfillment:
    does: Tell the warehouse an order is ready
    in: stored order
    out: FulfillmentRequested
    depends: [warehouse-api]
    definition: >
      The warehouse API already exists. This function only sends
      what that contract accepts.
    actions:
      - id: publish
        does: Send FulfillmentRequested to the existing warehouse API
        calls: warehouse-api
        happy:
          - warehouse returns an id
          - order stays accepted until they confirm
        errors:
          - condition: 409 already sent
            outcome: treat as success
            caller sees: existing warehouse id
            retry: no
          - condition: timeout or 5xx
            outcome: order remains stored and unnotified
            caller sees: retryable failure
            retry: yes, same order id
          - condition: 400 their schema rejects the payload
            outcome: record the rejection, do not delete the order
            caller sees: failed notification
            retry: only after the payload changes

  accept-order:
    does: Validate and accept an order
    in: HTTP or partner event
    out: OrderAccepted
    depends: [partner-feed]
    actions:
      - id: take-partner
        does: Accept a delivery from the existing partner feed
        calls: partner-feed
        happy:
          - event parsed and handed to validate
        errors:
          - condition: duplicate delivery
            outcome: same path as the idempotency token
            caller sees: original order id
            retry: no
```

On an alternative, list the external systems it must live with. `uses` stays reserved for services you might choose.

```yaml
alternatives:
  B-queue:
    summary: API Gateway, Lambda, DynamoDB, SQS, existing warehouse API
    uses: [api-gateway, lambda, dynamodb, sqs]
    calls: [warehouse-api]
    covers: [accept-order, persist-order, notify-fulfillment]
    binds:
      notify-fulfillment: [sqs, warehouse-api]
    plus:
      - queue absorbs warehouse timeouts
    minus:
      - their 400 still needs a human; the queue cannot fix the payload
    open:
      - is the warehouse ack the completion signal, or only a handoff?
```

Diagram nodes for an external system use its id and a dashed edge.

```yaml
diagrams:
  flow-b:
    shows: B-queue
    kind: flowchart
    mermaid: |
      flowchart LR
        write[write-order] -->|happy| q[SQS]
        q -->|happy| wh[warehouse-api]
        q -->|5xx or timeout| retry[Retry]
        wh -->|409| done[Already sent]
        wh -->|400| review[Payload rejected]
```

Fields worth keeping on every external entry are `kind`, `owner`, `exists`, and `contract`. Add `endpoint` only when the kind is `http`. Do not record credentials, network paths, or client code here.

---

## Current format, assembled

The working format at the end of the session is YAML with these top-level keys:

- `title`, `status`, `updated`
- `problem`
- `constraints`
- `external` — systems that already exist (`kind`, `owner`, `exists`, `contract`, optional `endpoint`, `sla`, `notes`)
- `functions` — capability, `definition`, `depends`, and `actions`
- `services` — candidate AWS products and `fits`
- `alternatives` — `uses`, `calls`, `covers`, `binds`, `plus`, `minus`, `open`
- `diagrams` — Mermaid in a literal block, `shows` an alternative id
- `comparison` — criteria, word scores, notes, optional `prefer`

Action error fields: `condition`, `outcome`, `caller sees`, `retry`.

Out of scope until an alternative is chosen: IAM, resource names, CDK, Terraform, credentials, and client code.
