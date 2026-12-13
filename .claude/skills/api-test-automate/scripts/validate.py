#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# dependencies = ["pyyaml==6.0.3"]
# ///
"""Check that the Go tests and test-cases.yaml match one to one, and that the tests compile.

validate.py <service>
"""
import re
import subprocess
import sys
from collections import Counter
from pathlib import Path

import yaml

CASE_NAME = re.compile(r't\.Run\(\s*"(TC-[A-Z]{2,5}-\d{3}) ')
IMPORT = re.compile(r'"([^"\s]+/internal/[^"\s]+|github\.com/jackc/[^"\s]+|database/sql)"')


def main() -> int:
    if len(sys.argv) != 2:
        print(__doc__)
        return 2
    service = Path(sys.argv[1])
    wanted = {c["id"] for c in yaml.safe_load((service / "test/test-cases.yaml").read_text())["cases"]}

    errors, found = [], Counter()
    for file in sorted((service / "test/api").glob("*_test.go")):
        code = file.read_text()
        found.update(CASE_NAME.findall(code))
        errors += [f"{file.name}: must not import {name}" for name in IMPORT.findall(code)]
        for word in ("t.Skip", "time.Sleep"):
            if word in code:
                errors.append(f"{file.name}: must not use {word}")

    errors += [f"{i}: no test" for i in sorted(wanted - set(found))]
    errors += [f"{i}: not in test-cases.yaml" for i in sorted(set(found) - wanted)]
    errors += [f"{i}: more than one test" for i, n in sorted(found.items()) if n > 1]

    if found:
        vet = subprocess.run(["go", "vet", "./test/api"], cwd=service, capture_output=True, text=True)
        if vet.returncode:
            errors.append("go vet failed:\n" + vet.stderr)
    for error in errors:
        print(f"ERROR {error}")
    print(f"tests: {'INVALID' if errors else 'valid'} ({len(found)} of {len(wanted)} cases)")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
