#!/usr/bin/env python3
"""Короткий підсумок Semgrep JSON: rule ID, severity, file:line, CWE, OWASP, message."""
import json, sys, textwrap
for path in sys.argv[1:]:
    try:
        d = json.load(open(path, encoding="utf-8-sig"))
    except (OSError, ValueError):
        print(f"\n### {path}: файл порожній або пошкоджений - див. вивід scan вище"); continue
    res = d.get("results", [])
    print(f"\n### {path}: findings = {len(res)}, errors = {len(d.get('errors', []))}")
    sev = {}
    for r in res:
        s = r["extra"].get("severity", "?"); sev[s] = sev.get(s, 0) + 1
    print("   за severity:", ", ".join(f"{k}={v}" for k, v in sorted(sev.items())) or "—")
    for i, r in enumerate(sorted(res, key=lambda r: (r["path"], r["start"]["line"])), 1):
        m = r["extra"].get("metadata", {})
        cwe = m.get("cwe", "-"); cwe = cwe[0] if isinstance(cwe, list) else cwe
        owasp = m.get("owasp", "-"); owasp = owasp[0] if isinstance(owasp, list) else owasp
        print(f"{i:>2}. {r['check_id']}")
        print(f"    severity: {r['extra'].get('severity')} | {r['path'].replace('/src/','')}:{r['start']['line']}")
        print(f"    CWE: {cwe} | OWASP: {owasp}")
        print("    " + "\n    ".join(textwrap.wrap(r['extra'].get('message','').replace('\n',' '), 110)[:3]))
