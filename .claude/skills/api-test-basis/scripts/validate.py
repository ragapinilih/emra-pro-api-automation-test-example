#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# dependencies = ["pyyaml==6.0.3", "jsonschema==4.25.1"]
# ///
"""Check <service>/test/test-basis.yaml against its schema and its sources.

validate.py <service>                check the test basis
validate.py <service> --operations   print the operations found in the contract
"""
import json
import re
import sys
from pathlib import Path

import yaml
from jsonschema import Draft202012Validator

METHODS = ("get", "post", "put", "patch", "delete")


def contract_operations(service: Path) -> list[dict]:
    contract = yaml.safe_load((service / "docs/openapi.yaml").read_text())
    return [
        {
            "id": op["operationId"],
            "method": method.upper(),
            "path": path,
            "statuses": sorted(int(status) for status in op["responses"] if str(status).isdigit()),
        }
        for path, item in contract["paths"].items()
        for method, op in item.items()
        if method in METHODS
    ]


def squash(text: str) -> str:
    return " ".join(text.split())


def check(service: Path) -> list[str]:
    basis = yaml.safe_load((service / "test/test-basis.yaml").read_text())
    schema = json.loads((Path(__file__).parent.parent / "schema.json").read_text())
    errors = [f"{e.json_path}: {e.message}" for e in Draft202012Validator(schema).iter_errors(basis)]
    if errors:
        return errors

    if basis["operations"] != contract_operations(service):
        errors.append("operations differ from docs/openapi.yaml; copy the output of --operations")

    sources = {}
    for name in basis["sources"]:
        if (service / name).is_file():
            sources[name] = squash((service / name).read_text())
        else:
            errors.append(f"source not found: {name}")

    ids = [rule["id"] for rule in basis["rules"]]
    errors += [f"{i}: duplicate ID" for i in sorted({i for i in ids if ids.count(i) > 1})]

    operations = {op["id"] for op in basis["operations"]}
    for rule in basis["rules"]:
        if not rule["id"].startswith(basis["prefix"] + "-"):
            errors.append(f"{rule['id']}: does not start with {basis['prefix']}-")
        for op in set(rule["operations"]) - operations:
            errors.append(f"{rule['id']}: unknown operation {op}")
        if rule["source"] not in basis["sources"]:
            errors.append(f"{rule['id']}: {rule['source']} is not listed in sources")
        elif squash(rule["quote"]) not in sources.get(rule["source"], ""):
            errors.append(f"{rule['id']}: quote not found in {rule['source']}")
    for fixture in basis["fixtures"]:
        if fixture["source"] not in basis["sources"]:
            errors.append(f"fixture {fixture['id']}: {fixture['source']} is not listed in sources")
        elif fixture["id"] not in sources.get(fixture["source"], ""):
            errors.append(f"fixture {fixture['id']}: not found in {fixture['source']}")

    # Every rule ID written in the service's own docs must be present, and no others.
    documented = set()
    for doc in (service / "docs").glob("*.md"):
        documented |= set(re.findall(rf"\b{basis['prefix']}-R\d\d\b", doc.read_text()))
    used = {i for i in ids if "-R" in i}
    errors += [f"{i}: in the requirements but not in the test basis" for i in sorted(documented - used)]
    errors += [f"{i}: not in the requirements" for i in sorted(used - documented)]
    return errors


def main() -> int:
    args = [a for a in sys.argv[1:] if a != "--operations"]
    if len(args) != 1:
        print(__doc__)
        return 2
    service = Path(args[0])
    if "--operations" in sys.argv:
        print(yaml.safe_dump({"operations": contract_operations(service)}, sort_keys=False), end="")
        return 0
    errors = check(service)
    for error in errors:
        print(f"ERROR {error}")
    print(f"test basis: {'INVALID' if errors else 'valid'}")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
