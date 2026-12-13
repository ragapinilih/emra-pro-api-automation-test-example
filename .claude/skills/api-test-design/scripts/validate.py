#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# dependencies = ["pyyaml==6.0.3", "jsonschema==4.25.1"]
# ///
"""Check <service>/test/test-cases.yaml against the test basis and write coverage.md.

validate.py <service>              check the cases and write the coverage matrix
validate.py <service> --approved   also require that a person approved the cases
"""
import json
import sys
from pathlib import Path

import yaml
from jsonschema import Draft202012Validator


def check(cases: dict, basis: dict) -> tuple[list[str], list[str]]:
    """Return errors and warnings."""
    schema = json.loads((Path(__file__).parent.parent / "schema.json").read_text())
    errors = [f"{e.json_path}: {e.message}" for e in Draft202012Validator(schema).iter_errors(cases)]
    if errors:
        return errors, []

    if cases["service"] != basis["service"]:
        errors.append(f"service is {cases['service']}, the test basis says {basis['service']}")
    ids = [case["id"] for case in cases["cases"]]
    errors += [f"{i}: duplicate ID" for i in sorted({i for i in ids if ids.count(i) > 1})]

    rules = {rule["id"]: rule for rule in basis["rules"]}
    operations = {op["id"]: op for op in basis["operations"]}
    for case in cases["cases"]:
        if not case["id"].startswith(f"TC-{basis['prefix']}-"):
            errors.append(f"{case['id']}: does not start with TC-{basis['prefix']}-")
        operation = operations.get(case["operation"])
        if operation is None:
            errors.append(f"{case['id']}: unknown operation {case['operation']}")
        elif case["expect"]["status"] not in operation["statuses"]:
            errors.append(
                f"{case['id']}: the contract does not document status "
                f"{case['expect']['status']} for {case['operation']}"
            )
        for rule in case["covers"]:
            if rule not in rules:
                errors.append(f"{case['id']}: covers unknown rule {rule}")
            elif case["operation"] not in rules[rule]["operations"]:
                errors.append(f"{case['id']}: {rule} does not apply to {case['operation']}")

    covered = {rule for case in cases["cases"] for rule in case["covers"]}
    uncovered = {item["rule"] for item in cases["uncovered"]}
    errors += [f"uncovered: unknown rule {r}" for r in sorted(uncovered - set(rules))]
    errors += [f"{r}: listed as uncovered, but a case covers it" for r in sorted(uncovered & covered)]
    errors += [f"{r}: no case covers this rule" for r in sorted(set(rules) - covered - uncovered)]

    tested = {(case["operation"], case["expect"]["status"]) for case in cases["cases"]}
    warnings = [
        f"{op['id']}: no case expects the documented status {status}"
        for op in basis["operations"]
        for status in op["statuses"]
        if (op["id"], status) not in tested
    ]
    return errors, warnings


def coverage(cases: dict, basis: dict, warnings: list[str]) -> str:
    reasons = {item["rule"]: item["reason"] for item in cases["uncovered"]}
    lines = [
        f"# Coverage: {basis['service']}",
        "",
        "Written by the api-test-design script. Do not edit.",
        "",
        "| Rule | Statement | Test cases |",
        "|---|---|---|",
    ]
    for rule in basis["rules"]:
        found = [case["id"] for case in cases["cases"] if rule["id"] in case["covers"]]
        result = ", ".join(found) or f"**Not covered:** {reasons[rule['id']]}"
        cells = (rule["id"], rule["statement"], result)
        lines.append("| " + " | ".join(" ".join(c.split()).replace("|", "\\|") for c in cells) + " |")
    if warnings:
        lines += ["", "## Documented responses without a case", ""] + [f"- {w}" for w in warnings]
    return "\n".join(lines) + "\n"


def main() -> int:
    args = [a for a in sys.argv[1:] if a != "--approved"]
    if len(args) != 1:
        print(__doc__)
        return 2
    test = Path(args[0]) / "test"
    basis = yaml.safe_load((test / "test-basis.yaml").read_text())
    cases = yaml.safe_load((test / "test-cases.yaml").read_text())

    errors, warnings = check(cases, basis)
    if not errors:
        (test / "coverage.md").write_text(coverage(cases, basis, warnings))
        if "--approved" in sys.argv and cases["review"]["status"] != "approved":
            errors.append("review.status is draft; a person must approve the cases first")
    for warning in warnings:
        print(f"WARN  {warning}")
    for error in errors:
        print(f"ERROR {error}")
    print(f"test cases: {'INVALID' if errors else 'valid'}")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
