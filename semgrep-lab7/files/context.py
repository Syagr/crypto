#!/usr/bin/env python3
"""Для triage: зведення findings за rule/файлом і контекст коду (±8 рядків) для кожного унікального правила."""
import json, sys, os, collections
js, repo = sys.argv[1], sys.argv[2]
d = json.load(open(js, encoding="utf-8-sig"))
res = d.get("results", [])
print(f"Усього findings: {len(res)}; помилок парсингу: {len(d.get('errors', []))}")
by_rule = collections.Counter(r["check_id"] for r in res)
by_file = collections.Counter(r["path"].replace("/src/", "") for r in res)
by_sev = collections.Counter(r["extra"].get("severity") for r in res)
print("За severity:", dict(by_sev))
print("\n== Топ файлів ==")
for f, c in by_file.most_common(20): print(f"{c:>4}  {f}")
print("\n== Усі правила (кількість) ==")
for rule, c in by_rule.most_common(): print(f"{c:>4}  {rule}")

def score(r):  # спершу код застосунку, а не vendor/tutorial
    p = r["path"]
    return (("vendor" in p) or ("tutorial" in p) or ("/test/" in p), r["start"]["line"])
seen = set()
print("\n== Контекст коду: перший finding кожного правила ==")
for r in sorted(res, key=score):
    if r["check_id"] in seen: continue
    seen.add(r["check_id"])
    m = r["extra"].get("metadata", {})
    cwe = m.get("cwe", "-"); cwe = cwe[0] if isinstance(cwe, list) else cwe
    owasp = m.get("owasp", "-"); owasp = owasp[0] if isinstance(owasp, list) else owasp
    path = r["path"].replace("/src/", "")
    ln = r["start"]["line"]
    print("\n" + "=" * 100)
    print(f"RULE: {r['check_id']}")
    print(f"SEV: {r['extra'].get('severity')} | {path}:{ln} | {cwe} | {owasp}")
    print("MSG:", r["extra"].get("message", "").replace("\n", " ")[:300])
    try:
        lines = open(os.path.join(repo, path), encoding="utf-8", errors="replace").read().splitlines()
        for i in range(max(1, ln - 8), min(len(lines), ln + 8) + 1):
            print(f"{'>>' if i == ln else '  '}{i:>5}| {lines[i-1][:150]}")
    except OSError as e:
        print("  (немає доступу до файлу)", e)
    if len(seen) >= 30: break
