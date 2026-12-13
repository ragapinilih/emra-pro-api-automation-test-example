#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# dependencies = ["pyyaml==6.0.3"]
# ///
"""Run the Go API tests of a service and write test/report.md.

report.py <service>

Exits with 1 if a case failed or did not run, or if any other test failed.
"""
import json
import re
import subprocess
import sys
from collections import defaultdict
from pathlib import Path
from string import Template

import yaml

CASE_ID = re.compile(r"/(TC-[A-Z]{2,5}-\d{3})(?:_|$)")


def run_tests(service: Path) -> tuple[dict, str, float, int]:
    """Return the result and output per case, other output, the duration and the exit code."""
    run = subprocess.run(
        ["go", "test", "-count=1", "-json", "./test/api"], cwd=service, capture_output=True, text=True
    )
    results: dict = defaultdict(lambda: {"result": "not run", "output": ""})
    other, seconds = run.stderr, 0.0
    for line in run.stdout.splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            other += line + "\n"
            continue
        match = CASE_ID.search(event.get("Test", ""))
        action, output = event["Action"], event.get("Output", "")
        if action in ("output", "build-output"):
            if match:
                results[match[1]]["output"] += output
            else:
                other += output
        elif match and action in ("pass", "fail", "skip"):
            results[match[1]]["result"] = {"pass": "passed", "fail": "failed", "skip": "not run"}[action]
        elif "Test" not in event and action in ("pass", "fail"):
            seconds = event.get("Elapsed", 0.0)
    return results, other, seconds, run.returncode


def main() -> int:
    if len(sys.argv) != 2:
        print(__doc__)
        return 2
    service = Path(sys.argv[1])
    cases = yaml.safe_load((service / "test/test-cases.yaml").read_text())
    results, other, seconds, exit_code = run_tests(service)

    state = {c["id"]: results[c["id"]]["result"] for c in cases["cases"]}
    count = {s: list(state.values()).count(s) for s in ("passed", "failed", "not run")}
    ok = exit_code == 0 and count["passed"] == len(state)

    by_rule = defaultdict(list)
    for case in cases["cases"]:
        for rule in case["covers"]:
            by_rule[rule].append(case["id"])
    rules = []
    for rule, ids in sorted(by_rule.items()):
        states = {state[i] for i in ids}
        worst = next(s for s in ("failed", "not run", "passed") if s in states)
        rules.append(f"| {rule} | {', '.join(ids)} | {worst} |")

    failures = []
    for case in cases["cases"]:
        if state[case["id"]] == "failed":
            lines = results[case["id"]]["output"].splitlines()
            detail = "\n".join(l.strip() for l in lines if not l.lstrip().startswith(("===", "---")))
            failures.append(
                f"### {case['id']}: {case['title']}\n\n"
                f"Covers {', '.join(case['covers'])}\n\n```\n{detail}\n```"
            )
    if not ok and not failures:
        failures.append(f"The test run did not complete normally.\n\n```\n{other.strip()[-3000:]}\n```")

    template = Template((Path(__file__).parent.parent / "template.md").read_text())
    report = template.substitute(
        service=cases["service"],
        result="PASSED" if ok else "FAILED",
        total=len(state),
        passed=count["passed"],
        failed=count["failed"],
        not_run=count["not run"],
        duration=f"{seconds:.2f} s",
        rules="\n".join(rules),
        failures="\n\n".join(failures) or "None.",
    )
    path = service / "test/report.md"
    path.write_text(report)
    print(f"{'PASSED' if ok else 'FAILED'}: {count['passed']} of {len(state)} cases passed. See {path}")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
