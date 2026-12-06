#!/bin/bash
# ЛР8, доповнення: перевірка commons-collections і remediation XStream 1.4.5 -> 1.4.21 + re-scan
set -u
ROOT="$(cd "$(dirname "$0")" && pwd)"; RES="$ROOT/results"
ODC="owasp/dependency-check:13.0.0"; JDK="eclipse-temurin:25-jdk"
ODC_DATA="$HOME/OWASP-Dependency-Check/data"
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
cd "$ROOT/WebGoat"

log "Чому commons-collections не з'явився у звіті"
{ echo "# властивість у pom.xml:"; grep -n "commons-collections" pom.xml
  echo "# використання як <artifactId> у pom.xml:"; grep -n "<artifactId>commons-collections</artifactId>" pom.xml || echo "  НЕМАЄ - властивість не використовується"
  echo "# у дереві залежностей:"; grep -i "commons-collections" "$RES/deptree.txt" || echo "  НЕМАЄ"
  echo "# у зібраному jar:"; unzip -l target/webgoat-2026.5.jar | grep -i "commons-collections" || echo "  НЕМАЄ у BOOT-INF/lib"
  echo "# xstream у дереві:"; grep -i "xstream" "$RES/deptree.txt"; } | tee "$RES/11_commons_collections_check.txt"

log "Remediation: XStream 1.4.5 -> 1.4.21 (direct dependency)"
git switch lab8-remediation >/dev/null 2>&1 || git switch -C lab8-remediation
sed -i.bak 's#<xstream.version>1.4.5</xstream.version>#<xstream.version>1.4.21</xstream.version>#' pom.xml && rm -f pom.xml.bak
git diff -- pom.xml | tee "$RES/12_git_diff_xstream.txt"
docker run --rm -v "$PWD:/workspace" -v "$HOME/.m2:/root/.m2" -w /workspace $JDK \
  ./mvnw -B -q -DskipTests -Dmaven.test.skip=true package && echo "REBUILD OK" | tee -a "$RES/12_git_diff_xstream.txt" \
  || echo "REBUILD FAILED" | tee -a "$RES/12_git_diff_xstream.txt"
unzip -l target/webgoat-2026.5.jar | grep -i xstream | tee -a "$RES/12_git_diff_xstream.txt"

log "Re-scan"
mkdir -p "$ROOT/odc-reports-after2"
docker run --rm -v "$PWD:/src" -v "$ODC_DATA:/usr/share/dependency-check/data" -v "$ROOT/odc-reports-after2:/report" $ODC \
  --scan /src --project "WebGoat-v2026.5-xstream-fix" --format ALL --prettyPrint --out /report --noupdate --exclude "**/.git/**" 2>&1 | tail -3
python3 "$ROOT/files/summarize_odc.py" "$ROOT/odc-reports-after2/dependency-check-report.json" "$RES/deptree.txt" > "$RES/13_after_xstream_summary.txt"

log "Порівняння BEFORE / AFTER"
{ echo "BEFORE: $(sed -n 2p "$RES/07_baseline_summary.txt")"; echo "        $(sed -n 3,4p "$RES/07_baseline_summary.txt" | tr '\n' ' ')"
  echo "AFTER:  $(sed -n 2p "$RES/13_after_xstream_summary.txt")"; echo "        $(sed -n 3,4p "$RES/13_after_xstream_summary.txt" | tr '\n' ' ')"
  echo; echo "XStream BEFORE:"; grep -i "xstream" "$RES/07_baseline_summary.txt" | head -2
  echo "XStream AFTER:";  grep -i "xstream" "$RES/13_after_xstream_summary.txt" | head -2 || true
  grep -qi "xstream" "$RES/13_after_xstream_summary.txt" || echo "  xstream більше не має вразливостей у звіті"; } | tee "$RES/14_compare_xstream.txt"
echo; echo "Готово. Надішліть: cat $RES/02_webgoat.txt $RES/11_commons_collections_check.txt $RES/12_git_diff_xstream.txt $RES/14_compare_xstream.txt"
