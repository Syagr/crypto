#!/usr/bin/env python3
"""Зведення OWASP Dependency-Check JSON: компоненти, CVE, CVSS, evidence, KEV.
   summarize_odc.py report.json [deptree.txt]"""
import json, sys, re, collections

def score(v):
    for k in ("cvssv4", "cvssv3", "cvssv2"):
        c = v.get(k) or {}
        s = c.get("baseScore", c.get("score"))
        if s is not None:
            try: return float(s), k
            except ValueError: pass
    return 0.0, "-"

d = json.load(open(sys.argv[1], encoding="utf-8"))
tree = open(sys.argv[2], encoding="utf-8", errors="replace").read() if len(sys.argv) > 2 else ""
manifest = {}
if len(sys.argv) > 2 and sys.argv[2].endswith(".json"):
    mj = json.loads(tree); tree = ""
    for k in ("dependencies", "devDependencies", "require", "require-dev"):
        manifest.update(mj.get(k, {}) or {})
info = d.get("scanInfo", {}); proj = d.get("projectInfo", {})
print(f"Engine: {info.get('engineVersion')} | project: {proj.get('name')} | report date: {proj.get('reportDate')}")
deps = d.get("dependencies", [])
vdeps = [x for x in deps if x.get("vulnerabilities")]
allv = [(x, v) for x in vdeps for v in x["vulnerabilities"]]
print(f"Залежностей проскановано: {len(deps)}; вразливих: {len(vdeps)}; усього CVE-записів: {len(allv)}; "
      f"унікальних CVE: {len({v['name'] for _, v in allv})}")
sev = collections.Counter((v.get("severity") or "?").upper() for _, v in allv)
print("За severity:", dict(sev))
kev = [(x, v) for x, v in allv if v.get("knownExploitedVulnerability")]
print(f"Known Exploited (CISA KEV): {len(kev)}")

def pkg(x):
    ids = [p.get("id", "") for p in x.get("packages", [])]
    return ids[0] if ids else x.get("fileName")

def dep_type(x):
    p = pkg(x) or ""
    mm = re.match(r"pkg:(npm|composer)/(.+)@", p)
    if mm and manifest:
        name = mm.group(2).replace("%40", "@")
        return "direct" if name in manifest else "transitive"
    m = re.match(r"pkg:maven/([^/]+)/([^@]+)@", pkg(x) or "")
    if not m or not tree: return "?"
    g, a = m.groups()
    for line in tree.splitlines():
        if f"{g}:{a}:" in line:
            depth = (len(line) - len(line.lstrip("|+\\- "))) // 3
            return "direct" if depth <= 1 else "transitive"
    return "?"

print("\n== Вразливі компоненти (за max CVSS) ==")
rows = []
for x in vdeps:
    best = max(x["vulnerabilities"], key=lambda v: score(v)[0])
    rows.append((score(best)[0], x, best))
for s, x, best in sorted(rows, key=lambda r: -r[0])[:40]:
    print(f"{s:>4.1f} | {len(x['vulnerabilities']):>3} CVE | {dep_type(x):<10} | {pkg(x)} | file: {x.get('fileName')} | top: {best['name']}")

print("\n== Деталі топ-15 компонентів ==")
for s, x, best in sorted(rows, key=lambda r: -r[0])[:15]:
    ev = x.get("evidenceCollected", {})
    cpes = [i.get("id") for i in x.get("vulnerabilityIds", [])]
    print("\n" + "=" * 90)
    print(f"COMPONENT: {pkg(x)}   ({dep_type(x)})")
    print(f"file: {x.get('filePath','').replace('/src/','')}")
    print(f"CPE: {', '.join(cpes[:3]) or '-'}  confidence: {[i.get('confidence') for i in x.get('vulnerabilityIds', [])][:3]}")
    print("evidence: vendor=" + ", ".join(sorted({e.get('value','') for e in ev.get('vendorEvidence', [])})[:4]) +
          " | product=" + ", ".join(sorted({e.get('value','') for e in ev.get('productEvidence', [])})[:4]) +
          " | version=" + ", ".join(sorted({e.get('value','') for e in ev.get('versionEvidence', [])})[:3]))
    for v in sorted(x["vulnerabilities"], key=lambda v: -score(v)[0])[:6]:
        sc, k = score(v)
        k2 = " KEV!" if v.get("knownExploitedVulnerability") else ""
        print(f"   {v['name']:<20} {sc:>4.1f} ({k}) {v.get('severity','')}{k2} :: {(v.get('description') or '')[:160].replace(chr(10),' ')}")

print("\n== commons-collections ==")
for x in deps:
    if "commons-collections" in (pkg(x) or "") or "commons-collections" in (x.get("fileName") or ""):
        print(f"{pkg(x)} | {x.get('fileName')} | CVE: {[v['name'] for v in x.get('vulnerabilities', [])]}")
