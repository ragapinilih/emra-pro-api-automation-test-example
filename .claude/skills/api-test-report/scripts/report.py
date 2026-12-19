#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# dependencies = ["pyyaml==6.0.3"]
# ///
"""Run the Go API tests of a service and write the report.

report.py <service>

Writes test/report.html for people, and test/report.md for the GitHub run summary.
Exits with 1 if a case failed or did not run, or if any other test failed.
"""
import json
import re
import subprocess
import sys
from collections import defaultdict
from datetime import datetime
from html import escape
from pathlib import Path
from string import Template

import yaml

SKILL = Path(__file__).parent.parent
CASE_ID = re.compile(r"/(TC-[A-Z]{2,5}-\d{3})(?:_|$)")


def run_tests(service: Path) -> tuple[dict, str, float, int]:
    """Return the result and output per case, other output, the duration and the exit code."""
    run = subprocess.run(
        ["go", "test", "-count=1", "-json", "./test/api"], cwd=service, capture_output=True, text=True
    )
    results: dict = defaultdict(lambda: {"result": "not run", "output": "", "seconds": 0.0})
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
            case = results[match[1]]
            case["result"] = {"pass": "passed", "fail": "failed", "skip": "not run"}[action]
            case["seconds"] = event.get("Elapsed", 0.0)
        elif "Test" not in event and action in ("pass", "fail"):
            seconds = event.get("Elapsed", 0.0)
    return results, other, seconds, run.returncode


def message(output: str) -> str:
    """The failure message, without the lines that go test adds."""
    return "\n".join(l.strip() for l in output.splitlines() if not l.lstrip().startswith(("===", "---")))


def shorten(text: str) -> str:
    """Shorten long runs of one character, such as 281 times "a", so the value stays readable."""
    return re.sub(r"(.)\1{19,}", lambda m: f"{m[1] * 3}… ({len(m[0])} × {m[1]})", text)


def actual_html(output: str) -> str:
    """What the service did, taken from the test's failure message."""
    text = message(output)
    found = re.search(r"status = (\d+), want \d+; body: (.*)", text, re.S)
    if not found:
        return f"<pre>{escape(shorten(text))}</pre>"
    status, body = found[1], found[2].strip()
    try:
        body = json.dumps(json.loads(body), indent=2, ensure_ascii=False)
    except ValueError:
        pass
    return f"Status {status}" + (f"<pre>{escape(shorten(body))}</pre>" if body else "")


def markdown(values: dict, rules: list, failures: list, crash: str) -> str:
    rows = [f"| {r['id']} | {', '.join(r['cases'])} | {r['result']} |" for r in rules]
    parts = [
        f"### {c['id']}: {c['title']}\n\nCovers {', '.join(c['covers'])}\n\n```\n{detail}\n```"
        for c, detail in failures
    ]
    if crash:
        parts.append(f"The test run did not complete normally.\n\n```\n{crash}\n```")
    template = Template((SKILL / "template.md").read_text())
    return template.substitute(values, rules="\n".join(rows), failures="\n\n".join(parts) or "None.")


def badge(result: str) -> str:
    return f'<span class="badge {result.replace(" ", "-")}">{result}</span>'


def bullets(items: list[str]) -> str:
    return "<ul>" + "".join(f"<li>{escape(i)}</li>" for i in items) + "</ul>"


def case_html(case: dict, operation: dict, result: dict) -> str:
    request = case["request"]
    lines = [f"<code>{escape(operation['method'])} {escape(operation['path'])}</code>"]
    if "user" in request:
        lines.append(f"as <code>{escape(request['user'])}</code>" if request["user"] else "without a user")
    for part in ("headers", "path", "query", "body"):
        if part in request:
            value = escape(json.dumps(request[part], ensure_ascii=False, default=str))
            lines.append(f"{part} <code>{value}</code>")
    expect = f"Status {case['expect']['status']}" + bullets(case["expect"].get("checks", []))
    given = bullets(case["given"]) if case["given"] else "Nothing"
    return (
        f'<details id="{case["id"]}"{" open" if result["result"] == "failed" else ""}>'
        f'<summary><code>{case["id"]}</code><span class="title">{escape(case["title"])}</span>'
        f'{badge(result["result"])}</summary><dl>'
        f"<dt>Covers</dt><dd>{escape(', '.join(case['covers']))}</dd>"
        f"<dt>Type</dt><dd>{escape(case['type'])}</dd>"
        f"<dt>Given</dt><dd>{given}</dd>"
        f"<dt>Request</dt><dd>{'<br>'.join(lines)}</dd>"
        f"<dt>Expected</dt><dd>{expect}</dd>"
        + (f'<dt>Actual</dt><dd class="actual">{actual_html(result["output"])}</dd>' if result["result"] == "failed" else "")
        + f"<dt>Time</dt><dd>{result['seconds']:.2f} s</dd></dl></details>"
    )


def page(values: dict, rules: list, failures: list, crash: str, cases: dict, basis: dict, results: dict) -> str:
    statements = {rule["id"]: rule["statement"] for rule in basis["rules"]}

    failed = "".join(
        f'<article class="card failure"><h3><a href="#{c["id"]}">{c["id"]}</a>: {escape(c["title"])}</h3>'
        + "".join(f"<p><strong>{r}</strong> {escape(statements.get(r, ''))}</p>" for r in c["covers"])
        + f"<pre>{escape(detail)}</pre></article>"
        for c, detail in failures
    )
    if crash:
        failed += (
            '<article class="card failure"><h3>The test run did not complete normally</h3>'
            f"<pre>{escape(crash)}</pre></article>"
        )

    rows = "".join(
        f"<tr><td><code>{r['id']}</code></td><td>{escape(statements.get(r['id'], ''))}</td>"
        f'<td class="ids">{" ".join(f"""<a href="#{i}"><code>{i}</code></a>""" for i in r["cases"])}</td>'
        f"<td>{badge(r['result'])}</td></tr>"
        for r in rules
    )

    groups = ""
    for operation in basis["operations"]:
        inside = [c for c in cases["cases"] if c["operation"] == operation["id"]]
        if inside:
            groups += (
                f"<h3>{escape(operation['method'])} {escape(operation['path'])}</h3>"
                f'<div class="card">{"".join(case_html(c, operation, results[c["id"]]) for c in inside)}</div>'
            )

    untested = ""
    if cases["uncovered"]:
        untested += "<h2>Rules without a test</h2>" + bullets(
            [f"{item['rule']}: {item['reason']}" for item in cases["uncovered"]]
        )
    if basis["open_questions"]:
        untested += "<h2>Open questions in the requirements</h2>" + bullets(basis["open_questions"])

    bar = "".join(
        f'<span class="{name.replace("_", "-")}" style="flex:{values[name]}"></span>'
        for name in ("passed", "failed", "not_run")
        if values[name]
    )
    template = Template((SKILL / "template.html").read_text())
    return template.substitute(
        values,
        service=escape(values["service"]),
        headline=f"{values['result'].capitalize()}: {values['passed']} of {values['total']} test cases passed",
        run_at=datetime.now().astimezone().strftime("%d %B %Y, %H:%M %Z"),
        bar=bar,
        failures=f"<h2>Failures</h2>{failed}" if failed else "",
        rules=rows,
        cases=groups,
        untested=untested,
    )


def main() -> int:
    if len(sys.argv) != 2:
        print(__doc__)
        return 2
    test = Path(sys.argv[1]) / "test"
    basis = yaml.safe_load((test / "test-basis.yaml").read_text())
    cases = yaml.safe_load((test / "test-cases.yaml").read_text())
    results, other, seconds, exit_code = run_tests(Path(sys.argv[1]))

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
        rules.append({"id": rule, "cases": ids, "result": worst})

    failures = [(c, message(results[c["id"]]["output"])) for c in cases["cases"] if state[c["id"]] == "failed"]
    crash = other.strip()[-3000:] if not ok and not failures else ""

    values = {
        "service": cases["service"],
        "result": "PASSED" if ok else "FAILED",
        "total": len(state),
        "passed": count["passed"],
        "failed": count["failed"],
        "not_run": count["not run"],
        "duration": f"{seconds:.2f} s",
    }
    (test / "report.md").write_text(markdown(values, rules, failures, crash))
    path = test / "report.html"
    path.write_text(page(values, rules, failures, crash, cases, basis, results))
    print(f"{values['result']}: {count['passed']} of {len(state)} cases passed. See {path}")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
