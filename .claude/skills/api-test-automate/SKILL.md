---
name: api-test-automate
description: Stage 3 of the API test pipeline. Turns approved test cases from test-cases.yaml into runnable Go API tests. Use when asked to automate or implement the API test cases of a service. Requires human approval of the cases first.
argument-hint: <service directory, e.g. services/post-service>
---

# Automate the test cases

Input: `<service>/test/test-cases.yaml` (approved), plus the schemas in
`<service>/docs/openapi.yaml` for field names. `$ARGUMENTS` is the service
directory. Do not read the implementation.
Output: Go test files in `<service>/test/api/`. Change nothing else.

## Steps

1. Check the approval:
   `uv run .claude/skills/api-test-design/scripts/validate.py <service> --approved`
   If it fails, stop and say why. Never approve the cases yourself.
2. Write the tests in package `api_test`, one file per group of related
   operations, and `helpers_test.go` for the shared HTTP code.
3. Validate, and fix until it passes:
   `uv run .claude/skills/api-test-automate/scripts/validate.py <service>`

## Rules for the code

- Use only the Go standard library, and call the service only over HTTP. Never
  import its packages or connect to its database.
- Read the address from `API_BASE_URL`, default `http://localhost:8081`.
- Each case is one subtest, named with a string literal that starts with the
  case ID: `t.Run("TC-ORD-007 refuses quantity 101", ...)`. The report finds
  results by this ID.
- Implement exactly what the case says. Do not add, merge, skip or weaken
  cases. If a case looks wrong, report it and leave it as written.
- Each test creates the data it needs, and passes when run again in the same
  environment. Assume other data exists: never check for an exact total.
- Decode responses with `DisallowUnknownFields`, so that a field missing from
  the contract fails the test.
- Failure messages show what was expected and the actual status and body.
- No sleeps. No retries that could hide a flaky test.

## Finish

Report the files written and the number of cases automated. Then stop: the next
stage is `/api-test-report`.

Worked example: `example/bookmarks_test.go`.
