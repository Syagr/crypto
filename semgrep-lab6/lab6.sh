#!/bin/bash
# ЛР6. Статичний аналіз коду (SAST) з Semgrep CE у Docker. macOS / Linux.
# Запуск: bash lab6.sh            (Docker Desktop має бути запущений)
set -u
ROOT="$(cd "$(dirname "$0")" && pwd)"
IMG="semgrep/semgrep:1.185.0"
LAB="$ROOT/semgrep-lab"; REP="$LAB/reports"; RES="$ROOT/results"
mkdir -p "$LAB" "$REP" "$RES" "$ROOT/rules"
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
sg(){ docker run --rm -v "$1:/src:ro" -v "$ROOT/rules:/rules:ro" $IMG semgrep scan --metrics=off "${@:2}" /src; }
# Semgrep 1.185 не дозволяє --config auto разом із --metrics=off, тому набори правил
# Registry вказуються явно (це еквівалент auto для мов repository):
CFG_LAB="--config p/default --config p/python --config p/secrets"
CFG_CTRL="--config p/default --config p/javascript --config p/golang --config p/smart-contracts --config p/secrets"

log "Крок 1. Docker і Semgrep"
docker info >/dev/null 2>&1 || { echo "Docker не запущений. Відкрийте Docker Desktop."; exit 1; }
{ docker --version; docker pull $IMG | tail -1; echo -n "semgrep --version: "; docker run --rm $IMG semgrep --version; } | tee "$RES/01_versions.txt"

log "Крок 2. Навчальний repository semgrep-lab"
cp "$ROOT/files/app_vulnerable.py" "$LAB/app.py"
cp "$ROOT/files/custom-rules.yml" "$ROOT/rules/custom-rules.yml"
ls -la "$LAB"

log "Крок 3. Baseline scan (Registry rulesets, metrics off)"
echo "docker run --rm -v \"\$PWD:/src:ro\" $IMG semgrep scan $CFG_LAB --metrics=off /src" | tee "$RES/02_baseline_cmd.txt"
echo "(перевірка: --config auto з --metrics=off)"; sg "$LAB" --config auto 2>&1 | tail -2 | tee "$RES/02a_auto_error.txt"
sg "$LAB" $CFG_LAB 2>&1 | tee "$RES/02_baseline_scan.txt"

log "Крок 5. JSON і SARIF (baseline)"
sg "$LAB" $CFG_LAB --json  > "$REP/semgrep-results.json"  2>/dev/null
sg "$LAB" $CFG_LAB --sarif > "$REP/semgrep-results.sarif" 2>/dev/null
ls -la "$REP"
python3 "$ROOT/files/summarize.py" "$REP/semgrep-results.json" | tee "$RES/03_baseline_findings.txt"

log "Додатково: власні правила (rules/custom-rules.yml)"
sg "$LAB" --config /rules/custom-rules.yml --json > "$REP/custom-results.json" 2>/dev/null
python3 "$ROOT/files/summarize.py" "$REP/custom-results.json" | tee "$RES/04_custom_findings.txt"

log "Remediation: виправлений app.py і повторний scan"
cp "$LAB/app.py" "$REP/app.py.before"
cp "$ROOT/files/app_fixed.py" "$LAB/app.py"
diff -u "$REP/app.py.before" "$LAB/app.py" > "$RES/05_remediation.diff"; cat "$RES/05_remediation.diff"
sg "$LAB" $CFG_LAB 2>&1 | tee "$RES/06_rescan.txt"
sg "$LAB" $CFG_LAB --json  > "$REP/semgrep-results-after.json"  2>/dev/null
sg "$LAB" $CFG_LAB --sarif > "$REP/semgrep-results-after.sarif" 2>/dev/null
sg "$LAB" --config /rules/custom-rules.yml --json > "$REP/custom-results-after.json" 2>/dev/null
python3 "$ROOT/files/summarize.py" "$REP/semgrep-results-after.json" "$REP/custom-results-after.json" | tee "$RES/07_after_findings.txt"

log "Контрольне завдання: scan власного навчального проєкту"
TARGET="${1:-$HOME/IT/crypto/art-registry-dapp/art-registry}"
if [ -d "$TARGET" ]; then
  echo "Repository: $TARGET"
  CREP="$ROOT/control-reports"; mkdir -p "$CREP"
  (cd "$TARGET" && find . -path ./lib -prune -o -path ./out -prune -o -path ./cache -prune -o -type f \( -name '*.sol' -o -name '*.go' -o -name '*.js' -o -name '*.html' -o -name '*.py' -o -name '*.sh' \) -print) | tee "$RES/08_control_files.txt"
  sg "$TARGET" $CFG_CTRL --exclude lib --exclude out --exclude cache 2>&1 | tee "$RES/08_control_scan.txt"
  sg "$TARGET" $CFG_CTRL --exclude lib --exclude out --exclude cache --json  > "$CREP/semgrep-results.json"  2>/dev/null
  sg "$TARGET" $CFG_CTRL --exclude lib --exclude out --exclude cache --sarif > "$CREP/semgrep-results.sarif" 2>/dev/null
  python3 "$ROOT/files/summarize.py" "$CREP/semgrep-results.json" | tee "$RES/09_control_findings.txt"
else
  echo "Каталог $TARGET не знайдено. Передайте шлях: bash lab6.sh /шлях/до/проєкту"
fi

log "ГОТОВО"
echo "Результати: $RES"
echo "JSON/SARIF: $REP  та  $ROOT/control-reports"
