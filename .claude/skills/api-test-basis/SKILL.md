---
name: api-test-basis
description: Stage 1 of the API test pipeline. Reads a service's OpenAPI contract and requirements and writes test-basis.yaml, the traceable list of rules that tests must cover. Use when asked to build or update the test basis for a service.
argument-hint: <service directory, e.g. services/post-service>
---

# Build the test basis

Input: `$ARGUMENTS` is the service directory. If it is missing, ask for it.
Output: `<service>/test/test-basis.yaml`. Create or change no other file.

The test basis is the only thing later stages know about the service. A rule
missing here is never tested. A rule invented here produces wrong tests.

## Steps

1. Read every file in `<service>/docs/`, plus the contracts of services it
   calls. Do not read the implementation: tests check what was asked for, not
   what was built.
2. Copy the operations list from this command. Do not write it by hand:
   `uv run .claude/skills/api-test-basis/scripts/validate.py <service> --operations`
3. Write the rules.
   - Keep the IDs that requirements already have, such as `ORD-R03`.
   - Add a rule for each behaviour stated only in the contract: required
     fields, refused extra fields, documented 404s. Number these
     `<PREFIX>-C01`, `<PREFIX>-C02`, and so on.
   - One rule, one behaviour. `quote` is copied word for word from the source.
4. List under `fixtures` the data that tests can rely on, such as users that
   exist in a mocked service.
5. Put anything unclear, missing or contradictory under `open_questions`.
   Never settle it by guessing.
6. Validate, and fix until it passes:
   `uv run .claude/skills/api-test-basis/scripts/validate.py <service>`

When updating an existing file, keep the IDs. Never reuse the ID of a removed rule.

## Finish

Report the number of rules and list the open questions. Then stop: the next
stage is `/api-test-design`, and the user decides when to run it.

Format: `schema.json`. Worked example: `example/`.
