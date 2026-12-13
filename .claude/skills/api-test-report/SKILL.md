---
name: api-test-report
description: Stage 4 of the API test pipeline. Runs a service's Go API tests, writes report.md from a fixed template, and triages failures. Use when asked to run the API tests, report results or explain API test failures.
argument-hint: <service directory, e.g. services/post-service>
---

# Run the tests and report

Input: the tests in `<service>/test/api/` and `<service>/test/test-cases.yaml`.
`$ARGUMENTS` is the service directory.
Output: `<service>/test/report.md`, written only by the script.

## Steps

1. If the environment is not running, start it with `make up`.
2. Run the tests and write the report:
   `uv run .claude/skills/api-test-report/scripts/report.py <service>`
   Never edit `report.md`. Every number in it comes from the script.
3. If everything passed, give the result in one line and stop.
4. For each failure, compare the case, the rule it covers in `test-basis.yaml`,
   and the actual response. Now you may also read the implementation and the
   logs (`make logs`). Group failures with the same cause, and classify each:

   | Class | Meaning |
   |---|---|
   | Product bug | The service breaks the rule |
   | Test bug | The test does not do what the case says |
   | Requirement gap | The sources are unclear or disagree |
   | Environment | The service, database or mock was not available |

5. Give the triage in your reply: the class, the rule ID, the evidence, and a
   suggested fix. Say when you are not sure.

Do not change code, tests or cases to make a test pass, unless the user asks
after seeing the triage.

Template: `template.md`. Worked example: `example/report.md`.
