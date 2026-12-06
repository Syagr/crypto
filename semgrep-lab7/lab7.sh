#!/bin/bash
# ЛР7. Аналіз вразливого коду: Semgrep CE + OWASP NodeGoat. macOS / Linux.
# Запуск: bash lab7.sh        (Docker Desktop має бути запущений)
set -u
ROOT="$(cd "$(dirname "$0")" && pwd)"
IMG="semgrep/semgrep:1.185.0"
RES="$ROOT/results"; mkdir -p "$RES"
# Semgrep 1.185: --config auto несумісний з --metrics=off (див. ЛР6), тому набори Registry вказано явно
CFG="--config p/default --config p/javascript --config p/nodejsscan --config p/owasp-top-ten --config p/secrets"
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }

log "Крок 1. Git, Docker, Semgrep"
docker info >/dev/null 2>&1 || { echo "Docker не запущений. Відкрийте Docker Desktop."; exit 1; }
{ git --version; docker --version; docker pull $IMG | tail -1; echo -n "semgrep --version: "; docker run --rm $IMG semgrep --version; } | tee "$RES/01_versions.txt"

log "Крок 2. Клонування OWASP NodeGoat"
cd "$ROOT"
[ -d NodeGoat/.git ] || git clone https://github.com/OWASP/NodeGoat.git
cd NodeGoat
{ git status | head -3; echo "commit: $(git rev-parse HEAD)"; echo "commit date: $(git log -1 --format=%cd)"; echo "downloaded: $(date '+%Y-%m-%d %H:%M')";
  echo "files: JS $(git ls-files '*.js' | wc -l | tr -d ' '), HTML $(git ls-files '*.html' | wc -l | tr -d ' '), JSON $(git ls-files '*.json' | wc -l | tr -d ' ')"; } | tee "$RES/02_repo.txt"

log "Крок 3. Baseline scan у terminal"
echo "docker run --rm -v \"\$PWD:/src:ro\" $IMG semgrep scan $CFG --metrics=off --exclude reports /src" | tee "$RES/03_scan_cmd.txt"
echo "(перевірка: --config auto з --metrics=off)"; docker run --rm -v "$PWD:/src:ro" $IMG semgrep scan --config auto --metrics=off /src 2>&1 | tail -2 | tee "$RES/03a_auto_error.txt"
docker run --rm -v "$PWD:/src:ro" $IMG semgrep scan $CFG --metrics=off --exclude reports /src 2>&1 | tee "$RES/03_baseline_scan.txt"

log "Крок 4. JSON і SARIF"
mkdir -p reports
docker run --rm -v "$PWD:/src:ro" $IMG semgrep scan $CFG --metrics=off --exclude reports --json  /src > reports/nodegoat-semgrep.json  2>/dev/null
docker run --rm -v "$PWD:/src:ro" $IMG semgrep scan $CFG --metrics=off --exclude reports --sarif /src > reports/nodegoat-semgrep.sarif 2>/dev/null
ls -la reports | tee "$RES/04_reports.txt"

log "Крок 5. Зведення і контекст коду для triage"
python3 "$ROOT/files/context.py" reports/nodegoat-semgrep.json "$PWD" | tee "$RES/05_triage_context.txt"

log "ГОТОВО"
echo "Результати: $RES"
echo "Надішліть вивід:  cat $RES/02_repo.txt $RES/04_reports.txt $RES/05_triage_context.txt"
