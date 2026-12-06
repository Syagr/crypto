#!/bin/bash
# ЛР9. OWASP Dependency-Check 13.0.0: NodeGoat (npm) + DVWA 2.5 (Composer). macOS / Linux.
# Запуск:  NVD_API_KEY=ваш_ключ caffeinate -i bash lab9.sh
set -u
ROOT="$(cd "$(dirname "$0")" && pwd)"
ODC="owasp/dependency-check:13.0.0"
RES="$ROOT/results"; REP="$ROOT/reports"; mkdir -p "$RES" "$REP"
export ODC_DATA="$HOME/OWASP-Dependency-Check/data"; mkdir -p "$ODC_DATA"
KEY="${NVD_API_KEY:-}"; KEYARG=(); [ -n "$KEY" ] && KEYARG=(--nvdApiKey "$KEY")
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
scan(){ # $1 src, $2 project, $3 report dir, $4.. extra
  mkdir -p "$3"
  docker run --rm -v "$1:/src" -v "$ODC_DATA:/usr/share/dependency-check/data" -v "$3:/report" $ODC \
    --scan /src --project "$2" --format ALL --prettyPrint --out /report --noupdate \
    --exclude "**/.git/**" "${@:4}" "${KEYARG[@]}" 2>&1 | grep -E "ERROR|WARN|Writing HTML|Analysis Complete" | head -12
  [ -f "$3/dependency-check-report.json" ] || { echo "Звіт $3 не створено. Зупинка."; exit 1; }; }

log "9.2.2 Dependency-Check і shared data cache"
docker info >/dev/null 2>&1 || { echo "Docker не запущений."; exit 1; }
{ docker pull $ODC | tail -1; echo -n "Dependency-Check: "; docker run --rm $ODC --version
  docker pull node:20-bookworm | tail -1; docker pull composer:2 | tail -1
  echo "ODC_DATA: $ODC_DATA ($(du -sh "$ODC_DATA" | cut -f1))"; } | tee "$RES/01_versions.txt"
if [ -n "$KEY" ]; then
  CODE=$(curl -s -o /dev/null -w "%{http_code}" -H "apiKey: $KEY" "https://services.nvd.nist.gov/rest/json/cves/2.0?resultsPerPage=1")
  echo "NVD API key: HTTP $CODE"; [ "$CODE" = "200" ] || { echo "Ключ не приймається."; exit 1; }
fi
docker run --rm -v "$ODC_DATA:/usr/share/dependency-check/data" $ODC --updateonly "${KEYARG[@]}" 2>&1 | tail -3 | tee "$RES/02_update.txt"
grep -q "\[ERROR\]" "$RES/02_update.txt" && { echo "Оновлення бази не вдалося."; exit 1; }

########## Частина A: NodeGoat ##########
log "9.2.3 NodeGoat"
cd "$ROOT"; [ -d NodeGoat/.git ] || git clone -q https://github.com/OWASP/NodeGoat.git
cd NodeGoat; git checkout -q -f master
{ echo "commit: $(git rev-parse --short HEAD) ($(git rev-parse HEAD)), date $(git log -1 --format=%cd)"; git status | head -2
  echo "lockfileVersion: $(python3 -c "import json;print(json.load(open('package-lock.json')).get('lockfileVersion'))")"
  python3 -c "import json;d=json.load(open('package.json'));print('direct dependencies:',len(d.get('dependencies',{})),'| devDependencies:',len(d.get('devDependencies',{})));print('express',d['dependencies'].get('express'),'| marked',d['dependencies'].get('marked'))"; } | tee "$RES/03_nodegoat.txt"

log "9.2.4 Baseline scan NodeGoat"
scan "$PWD" "NodeGoat-baseline" "$REP/odc-node-before"
cp package.json "$RES/node-package-before.json"
python3 "$ROOT/files/summarize_odc.py" "$REP/odc-node-before/dependency-check-report.json" package.json | tee "$RES/04_node_before.txt"

log "9.2.5 Remediation: express 4.13.4 -> 4.20.0, marked 0.3.5 -> 4.0.10"
git switch -q -C lab9-node-remediation
docker run --rm -v "$PWD:/workspace" -w /workspace node:20-bookworm \
  npm install express@4.20.0 marked@4.0.10 --save-exact --package-lock-only --ignore-scripts --no-audit --no-fund 2>&1 | tail -3
{ git diff -- package.json; echo; echo "package-lock.json: $(git diff --stat -- package-lock.json | tail -1)"
  python3 -c "
import json;l=json.load(open('package-lock.json'));p=l.get('packages',{})
for n in ('express','marked'): print(n,'у lock:',p.get('node_modules/'+n,{}).get('version') or l.get('dependencies',{}).get(n,{}).get('version'))"; } | tee "$RES/05_node_diff.txt"

log "9.2.6 Re-scan NodeGoat"
scan "$PWD" "NodeGoat-after" "$REP/odc-node-after"
python3 "$ROOT/files/summarize_odc.py" "$REP/odc-node-after/dependency-check-report.json" package.json > "$RES/06_node_after.txt"
python3 "$ROOT/files/compare_odc.py" "$REP/odc-node-before/dependency-check-report.json" "$REP/odc-node-after/dependency-check-report.json" "express,marked" | tee "$RES/07_node_compare.txt"

########## Частина B: DVWA ##########
log "9.2.7 DVWA 2.5"
cd "$ROOT"; [ -d DVWA-2.5/.git ] || git clone -q --depth 1 --branch 2.5 https://github.com/digininja/DVWA.git DVWA-2.5
cd DVWA-2.5; git checkout -q -f "2.5^{commit}" 2>/dev/null || true
{ echo "tag: $(git describe --tags --always), commit $(git rev-parse HEAD)"
  python3 -c "
import json;l=json.load(open('vulnerabilities/api/composer.lock'));c=json.load(open('vulnerabilities/api/composer.json'))
print('composer.json require:',c.get('require'))
print('пакетів у composer.lock:',len(l.get('packages',[])),'+ dev',len(l.get('packages-dev',[])))
for p in l.get('packages',[]): print('  ',p['name'],p['version'])"; } | tee "$RES/08_dvwa.txt"

log "9.2.8 Baseline scan DVWA (vulnerabilities/api, --enableExperimental)"
scan "$PWD/vulnerabilities/api" "DVWA-2.5-Composer" "$REP/odc-php-before" --enableExperimental
python3 "$ROOT/files/summarize_odc.py" "$REP/odc-php-before/dependency-check-report.json" vulnerabilities/api/composer.json | tee "$RES/09_php_before.txt"

log "9.2.9 Remediation: symfony/yaml -> ^7.4.23"
git switch -q -C lab9-php-remediation
docker run --rm -v "$PWD/vulnerabilities/api:/app" -w /app composer:2 \
  composer require "symfony/yaml:^7.4.23" --with-all-dependencies --no-interaction --no-scripts --no-plugins 2>&1 | tail -8 | tee "$RES/10_composer_update.txt"
{ git diff -- vulnerabilities/api/composer.json; echo; echo "composer.lock: $(git diff --stat -- vulnerabilities/api/composer.lock | tail -1)"
  python3 -c "
import json
new={p['name']:p['version'] for p in json.load(open('vulnerabilities/api/composer.lock'))['packages']}
import subprocess;old=json.loads(subprocess.check_output(['git','show','HEAD:vulnerabilities/api/composer.lock']))
old={p['name']:p['version'] for p in old['packages']}
for n in sorted(set(old)|set(new)):
  if old.get(n)!=new.get(n): print(f'  {n}: {old.get(n)} -> {new.get(n)}')"; } | tee "$RES/11_php_diff.txt"

log "9.2.10 Re-scan DVWA"
scan "$PWD/vulnerabilities/api" "DVWA-2.5-Composer-after" "$REP/odc-php-after" --enableExperimental
python3 "$ROOT/files/summarize_odc.py" "$REP/odc-php-after/dependency-check-report.json" vulnerabilities/api/composer.json > "$RES/12_php_after.txt"
python3 "$ROOT/files/compare_odc.py" "$REP/odc-php-before/dependency-check-report.json" "$REP/odc-php-after/dependency-check-report.json" | tee "$RES/13_php_compare.txt"

log "ГОТОВО"
echo "HTML: $REP/odc-node-before/dependency-check-report.html, $REP/odc-php-before/dependency-check-report.html"
echo "Надішліть: cat $RES/01_versions.txt $RES/03_nodegoat.txt $RES/04_node_before.txt $RES/05_node_diff.txt $RES/07_node_compare.txt $RES/08_dvwa.txt $RES/09_php_before.txt $RES/10_composer_update.txt $RES/11_php_diff.txt $RES/13_php_compare.txt"
