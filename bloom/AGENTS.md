# AGENTS.MD - repository rules for Grok build

## Project context
- Preferred language: **Go** (idiomatic, modern Go with modules).
- Target environment: **AWS** (prefer AWS SDK for Go v2, IAM least-privilege, CloudWatch, etc.).
- Testing ennvironment: **AWS SAM Cli** (prefer AWS SAM CLI for unit tests, otherwise create stub test functions)
- This is a production-oriented service. Prefer simplicity, explicit error handling, and testability.

## Critical safety rules (non-negotiable)
1. **Never overwrite or delete existing files without explicit user confirmation.**
   - Before any write that would replace or truncate an existing file, stop and ask:  
     “I am about to overwrite `<path>`. Confirm?”
   - Prefer creating new files or appending when possible.
   - Never use force-overwrite patterns (`>` redirection, `os.WriteFile` without checking existence first, etc.) unless the user has just confirmed.

2. **Always prompt before making any code or configuration change.**
   - Describe the exact change you intend to make.
   - Wait for explicit approval (“yes”, “go ahead”, etc.) before editing.
   - If the user gives a high-level goal, propose a concrete plan first and wait for confirmation.

3. **Always prompt before adding any external dependency.**
   - Never run `go get`, edit `go.mod` / `go.sum`, or introduce a new module without first asking.
   - When proposing a dependency, state:
     - Why it is needed
     - The exact module path and version (or “latest”)
     - Alternatives that stay in the standard library or already-present modules
   - Prefer the Go standard library and already-declared dependencies whenever feasible.

4. Treat these safety rules as higher priority than completing the user’s request quickly. If a task cannot be done without violating them, stop and explain.

## Go conventions
- Use Go modules (`go.mod`).
- Prefer `context.Context` propagation.
- Explicit error handling; wrap errors with `fmt.Errorf("...: %w", err)`.
- Table-driven tests where appropriate.
- Keep packages small and focused.
- Follow effective Go and the Go Code Review Comments.
- Prefer AWS SDK for Go v2 (`github.com/aws/aws-sdk-go-v2/...`) over v1.

## AWS-specific guidance
- Design for least-privilege IAM.
- Prefer managed services and the AWS SDK rather than raw HTTP or custom clients when interacting with AWS.
- Log structured messages suitable for CloudWatch.
- Consider cold-start, concurrency, and cost implications for Lambda / ECS / EKS workloads.
- Never hard-code credentials or secrets.

## Workflow expectations
- Before writing any code, outline the plan and the files that will be touched.
- After approval, make the smallest possible change.
- After changes, suggest (but do not automatically run unless asked) relevant commands: `go test ./...`, `go vet`, `golangci-lint`, etc.
- Do not commit, push, or open PRs unless explicitly requested.

## Things to avoid
- Silent overwrites.
- Adding dependencies “just in case”.
- Large refactors without stepwise confirmation.
- Introducing non-Go languages or frameworks unless the user explicitly requests them.