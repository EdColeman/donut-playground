# Simple JSON Scehma

## Overview

A practical format is a small indentation-based schema language. Call it SJS (Simple JSON Schema). It is plain text, diff-friendly, and maps almost line-for-line onto JSON Schema draft 2020-12.
Rules

- One schema per file, or several named types in one file.
- Indentation (2 spaces) means “belongs to the type above.”
- A line is name: type plus optional modifiers.
- ? after the name means optional. No ? means required.
- # starts a comment. A comment on the line above a field becomes description.
- | means a union (anyOf, or enum when every arm is a literal).
- [] means array. {} means a map (additionalProperties).
- Quoted literals are const / enum values.
- Constraints go on indented lines: min, max, pattern, format, default.

- Types: string, number, integer, boolean, null, a named type, or an inline object.

## A customer record example 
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