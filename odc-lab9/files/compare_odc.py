#!/usr/bin/env python3
"""Порівняння двох звітів ODC: compare_odc.py before.json after.json [фільтр пакетів через кому]"""
import json, sys
def load(p):
    d = json.load(open(p, encoding="utf-8")); res = {}
    for x in d.get("dependencies", []):
        name = ([q.get("id") for q in x.get("packages", [])] or [x.get("fileName")])[0]
        for v in x.get("vulnerabilities", []): res.setdefault(name, set()).add(v["name"])
    return res
b, a = load(sys.argv[1]), load(sys.argv[2])
flt = sys.argv[3].split(",") if len(sys.argv) > 3 else None
cb = {v for s in b.values() for v in s}; ca = {v for s in a.values() for v in s}
print(f"Унікальних CVE/advisory: before {len(cb)} -> after {len(ca)}; вразливих пакетів {len(b)} -> {len(a)}")
print(f"Зникли: {len(cb - ca)}, нові: {len(ca - cb)}")
for name in sorted(set(b) | set(a)):
    if flt and not any(f in name for f in flt): continue
    bb, aa = b.get(name, set()), a.get(name, set())
    print(f"\n{name}: before {len(bb)}, after {len(aa)}")
    for v in sorted(bb): print(f"   {v:<28} {'still present' if v in aa else 'removed'}")
    for v in sorted(aa - bb): print(f"   {v:<28} new")
