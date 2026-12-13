---
name: api-test-design
description: Stage 2 of the API test pipeline. Designs API test cases from test-basis.yaml and writes test-cases.yaml plus a coverage matrix for human review. Use when asked to design, generate or revise API test cases for a service. Does not write test code.
argument-hint: <service directory, e.g. services/post-service>
---

# Design test cases

Input: `<service>/test/test-basis.yaml`, where `$ARGUMENTS` is the service
directory. Read nothing else about the service. If something is missing from
the test basis, say so and stop, because stage 1 has to add it.
Output: `<service>/test/test-cases.yaml`, and `coverage.md`, which the script writes.

## Steps

1. Check the input: `uv run .claude/skills/api-test-basis/scripts/validate.py <service>`.
   If it fails, stop and report it.
2. For each rule, choose cases with these techniques:
   - Boundary values: for a limit of 280, test 0, 1, 280 and 281.
   - Equivalence classes: one case per kind of input, not several alike.
   - State: repeat an action, or act on something missing or already changed.
   - Permissions: owner, other user, unknown user, no user.
   - Dependency failure: the service it calls returns an error.
3. Write each case so that someone could run it by hand. `given` is the state
   before the call, `request` is the one call under test, and `expect` is what
   can be observed over HTTP.
4. Describe long values instead of pasting them: `text: "a" repeated 281 times`.
5. If a rule cannot be tested over HTTP, list it in `uncovered` with the reason.
6. Set `review.status: draft`. **Never set it to `approved`**, even when the
   cases look right. Only a person approves.
7. Validate, and fix until it passes. This also writes `coverage.md`:
   `uv run .claude/skills/api-test-design/scripts/validate.py <service>`

When updating, keep the IDs of existing cases, give new cases new IDs, and set
the status back to `draft`.

## Finish

Report the number of cases by type, any warnings, and the cases most worth a
careful look. Ask the user to review `test-cases.yaml` and, if they agree, to
set `review.status: approved` and `review.by`. Then stop.

Format: `schema.json`. Worked example: `example/test-cases.yaml`.
