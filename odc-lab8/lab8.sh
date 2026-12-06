#!/bin/bash
# ЛР8. OWASP Dependency-Check 13.0.0 + WebGoat v2026.5 (SCA). macOS / Linux.
# Запуск:  NVD_API_KEY=ваш_ключ bash lab8.sh
set -u
ROOT="$(cd "$(dirname "$0")" && pwd)"
ODC="owasp/dependency-check:13.0.0"; JDK="eclipse-temurin:25-jdk"
RES="$ROOT/results"; mkdir -p "$RES"; LOGTMP="$RES/.update.log"
export ODC_DATA="$HOME/OWASP-Dependency-Check/data"; mkdir -p "$ODC_DATA" "$HOME/.m2"
KEY="${NVD_API_KEY:-}"; KEYARG=(); [ -n "$KEY" ] && KEYARG=(--nvdApiKey "$KEY")
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
build(){ docker run --rm -v "$PWD:/workspace" -v "$HOME/.m2:/root/.m2" -w /workspace $JDK \
           ./mvnw -B -q -DskipTests -Dmaven.test.skip=true package; }
scan(){ # $1 = project name, $2 = report dir
  mkdir -p "$2"
  docker run --rm -v "$PWD:/src" -v "$ODC_DATA:/usr/share/dependency-check/data" -v "$2:/report" $ODC \
    --scan /src --project "$1" --format ALL --prettyPrint --out /report --noupdate \
    --exclude "**/.git/**" "${KEYARG[@]}"; }

log "8.2.2 Docker і Dependency-Check"
docker info >/dev/null 2>&1 || { echo "Docker не запущений. Відкрийте Docker Desktop."; exit 1; }
{ docker version --format 'Docker client {{.Client.Version}}, server {{.Server.Version}}'; git --version
  docker pull $ODC | tail -1; docker pull $JDK | tail -1
  echo -n "Dependency-Check: "; docker run --rm $ODC --version; } | tee "$RES/01_versions.txt"
if [ -n "$KEY" ]; then
  CODE=$(curl -s -o /dev/null -w "%{http_code}" -H "apiKey: $KEY" "https://services.nvd.nist.gov/rest/json/cves/2.0?resultsPerPage=1")
  echo "Перевірка NVD API key: HTTP $CODE"
  [ "$CODE" = "200" ] || { echo "Ключ не приймається (HTTP $CODE). Активуйте його за посиланням з листа NVD і повторіть."; exit 1; }
else
  echo "УВАГА: NVD_API_KEY не задано - оновлення бази буде дуже повільним (години)."
fi

log "8.2.3 WebGoat v2026.5"
cd "$ROOT"
[ -d WebGoat/.git ] || git clone --depth 1 --branch v2026.5 https://github.com/WebGoat/WebGoat.git
cd WebGoat
git checkout -q -f "v2026.5^{commit}" 2>/dev/null || git checkout -q -f 7e198f39189f33e1912f7cbb60e24e42635ca06a
chmod +x mvnw
{ git status | head -2; echo "tag: $(git describe --tags --always)"; echo "commit: $(git rev-parse HEAD)"; } | tee "$RES/02_webgoat.txt"
grep -n "commons-collections.version" pom.xml | tee -a "$RES/02_webgoat.txt"

log "8.2.4 Build у контейнері $JDK (перший раз 5-15 хв)"
build && echo "BUILD OK" | tee "$RES/03_build.txt" || { echo "BUILD FAILED"; exit 1; }
find . -path '*/target/*.jar' -maxdepth 4 | tee -a "$RES/03_build.txt"
echo "Дерево залежностей (direct/transitive)..."
docker run --rm -v "$PWD:/workspace" -v "$HOME/.m2:/root/.m2" -w /workspace $JDK \
  sh -c './mvnw -B dependency:tree -DoutputType=text 2>/dev/null' | sed 's/^\[INFO\] //' > "$RES/deptree.txt"
echo "рядків у дереві: $(wc -l < "$RES/deptree.txt")"

log "8.2.6 Оновлення бази вразливостей (з ключем ~10-30 хв)"
docker run --rm -v "$ODC_DATA:/usr/share/dependency-check/data" $ODC --updateonly "${KEYARG[@]}" 2>&1 | tee "$LOGTMP" | tail -15 | tee "$RES/04_update.txt"
if grep -q "\[ERROR\]" "$LOGTMP"; then echo "Оновлення бази не вдалося - див. вище. Зупинка."; exit 1; fi

log "8.2.7 Baseline scan"
echo 'docker run --rm -v "$(pwd):/src" -v "$ODC_DATA:/usr/share/dependency-check/data" -v "$ODC_REPORT:/report" owasp/dependency-check:13.0.0 --scan /src --project "WebGoat-v2026.5" --format ALL --prettyPrint --out /report --nvdApiKey "$NVD_API_KEY"' > "$RES/05_scan_cmd.txt"
scan "WebGoat-v2026.5" "$ROOT/odc-reports" 2>&1 | tail -8
ls -la "$ROOT/odc-reports" | tee "$RES/06_reports.txt"
[ -f "$ROOT/odc-reports/dependency-check-report.json" ] || { echo "Baseline-звіт не створено. Зупинка."; exit 1; }
python3 "$ROOT/files/summarize_odc.py" "$ROOT/odc-reports/dependency-check-report.json" "$RES/deptree.txt" | tee "$RES/07_baseline_summary.txt"

log "8.2.9 Remediation: commons-collections 3.2.1 -> 3.2.2 у гілці lab8-remediation"
git switch -C lab8-remediation
sed -i.bak 's#<commons-collections.version>3.2.1</commons-collections.version>#<commons-collections.version>3.2.2</commons-collections.version>#' pom.xml && rm -f pom.xml.bak
git diff -- pom.xml | tee "$RES/08_git_diff.txt"
build && echo "REBUILD OK" | tee -a "$RES/08_git_diff.txt" || echo "REBUILD FAILED (зафіксуйте в звіті)" | tee -a "$RES/08_git_diff.txt"

log "8.2.10 Re-scan"
scan "WebGoat-v2026.5-after" "$ROOT/odc-reports-after" 2>&1 | tail -5
python3 "$ROOT/files/summarize_odc.py" "$ROOT/odc-reports-after/dependency-check-report.json" "$RES/deptree.txt" | tee "$RES/09_after_summary.txt"
{ echo "BEFORE:"; grep -A3 "== commons-collections ==" "$RES/07_baseline_summary.txt"
  echo "AFTER:";  grep -A3 "== commons-collections ==" "$RES/09_after_summary.txt"
  echo; echo "Підсумок BEFORE: $(sed -n 2p "$RES/07_baseline_summary.txt")"
  echo "Підсумок AFTER:  $(sed -n 2p "$RES/09_after_summary.txt")"; } | tee "$RES/10_compare.txt"

log "ГОТОВО"
echo "HTML-звіти: $ROOT/odc-reports/dependency-check-report.html  та  $ROOT/odc-reports-after/dependency-check-report.html"
echo "Надішліть: cat $RES/01_versions.txt $RES/02_webgoat.txt $RES/06_reports.txt $RES/07_baseline_summary.txt $RES/08_git_diff.txt $RES/10_compare.txt"
