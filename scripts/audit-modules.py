#!/usr/bin/env python3
"""Audit the complete selected Go module graph through the public OSV API.

Only module paths and versions are sent, never source or configuration.
This complements govulncheck's build/reachability analysis. API, graph-loading,
and pagination errors fail the audit; an unavailable database is not a clean scan.
"""
import json
import subprocess
import sys
import urllib.request

ENDPOINT = "https://api.osv.dev/v1/querybatch"


def module_queries(data):
    decoder = json.JSONDecoder()
    queries = []
    seen = set()
    while data.strip():
        module, end = decoder.raw_decode(data.lstrip())
        data = data.lstrip()[end:]
        if module.get("Error"):
            raise ValueError(str(module["Error"]))
        if module.get("Main"):
            continue
        # Local patches still receive a conservative check of their upstream
        # version. A local replacement must not silently hide an advisory.
        replacement = module.get("Replace", {})
        effective = replacement if replacement.get("Version") else module
        path, version = effective.get("Path"), effective.get("Version")
        if not path or not version:
            raise ValueError(f"Cannot identify dependency version: {module.get('Path')}")
        if (path, version) not in seen:
            seen.add((path, version))
            queries.append({"package": {"name": path, "ecosystem": "Go"}, "version": version})
    if not queries:
        raise ValueError("The dependency graph is empty")
    return queries


def post(queries):
    request = urllib.request.Request(
        ENDPOINT, data=json.dumps({"queries": queries}).encode(),
        headers={"Content-Type": "application/json"}, method="POST",
    )
    with urllib.request.urlopen(request, timeout=60) as response:
        if response.status != 200:
            raise ValueError(f"OSV returned HTTP {response.status}")
        payload = response.read(16 * 1024 * 1024 + 1)
        if len(payload) > 16 * 1024 * 1024:
            raise ValueError("OSV response exceeds limit")
        return json.loads(payload)


def audit(queries, request=post):
    findings = set()
    for start in range(0, len(queries), 100):
        pending = queries[start:start + 100]
        tokens = set()
        for _ in range(100):
            payload = request(pending)
            results = payload.get("results")
            if not isinstance(results, list) or len(results) != len(pending):
                raise ValueError("Incomplete OSV response")
            next_page = []
            for query, result in zip(pending, results):
                if not isinstance(result, dict):
                    raise ValueError("Invalid OSV result")
                if set(result) - {"vulns", "next_page_token"}:
                    raise ValueError("Unexpected OSV result fields")
                for vulnerability in result.get("vulns", []):
                    identifier = vulnerability.get("id")
                    if not isinstance(identifier, str) or not identifier:
                        raise ValueError("Invalid OSV advisory")
                    findings.add((query["package"]["name"], query["version"], identifier))
                token = result.get("next_page_token")
                if token:
                    key = (query["package"]["name"], query["version"], token)
                    if not isinstance(token, str) or key in tokens:
                        raise ValueError("Invalid or repeated OSV page token")
                    tokens.add(key)
                    next_page.append(dict(query, page_token=token))
            if not next_page:
                break
            pending = next_page
        else:
            raise ValueError("OSV pagination limit exceeded")
    return sorted(findings)


def main():
    graph = subprocess.run(
        ["go", "list", "-mod=readonly", "-m", "-json", "all"],
        check=True, capture_output=True, text=True, timeout=180,
    ).stdout
    queries = module_queries(graph)
    findings = audit(queries)
    for path, version, identifier in findings:
        print(f"{path}@{version}: {identifier}")
    print(f"Checked {len(queries)} dependencies in the complete module graph; "
          f"{len(findings)} advisory records (aliases may overlap).")
    return 1 if findings else 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (ValueError, OSError, subprocess.SubprocessError) as error:
        print(f"Dependency audit failed: {error}", file=sys.stderr)
        sys.exit(2)
