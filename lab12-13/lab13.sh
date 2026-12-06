#!/bin/bash
# ЛР13. Пасивна перевірка заголовків, cookies (лише метадані) і TLS. Запуск: bash lab13.sh https://www.example.org/
set -u
URL="${1:?Вкажіть URL, напр.: bash lab13.sh https://duikt.edu.ua/}"
R="$(pwd)/lab13-results"; rm -rf "$R"; mkdir -p "$R"
HOST=$(echo "$URL" | sed -E 's#https?://([^/]+).*#\1#')
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
log "0. Scope"
{ echo "Target URL: $URL"; echo "Hostname: $HOST"; echo "Дата/час: $(date '+%F %T %Z')"; echo "Метод: passive only (GET homepage)"; } | tee "$R/00_scope.txt"
log "1. Redirect chain і response headers (curl -L)"
curl -sS -L -D "$R/headers_raw.txt" -o /dev/null -w "final_url=%{url_effective}\nhttp_code=%{http_code}\nhttp_version=%{http_version}\nredirects=%{num_redirects}\nremote_ip=%{remote_ip}\n" -A "Mozilla/5.0 (Macintosh) lab13" "$URL" | tee "$R/01_summary.txt"
grep -iE '^(HTTP/|location:)' "$R/headers_raw.txt" | tee "$R/02_redirects.txt"
log "2. Security headers (останній response)"
awk 'BEGIN{RS="\r?\n\r?\n"} NF{last=$0} END{print last}' "$R/headers_raw.txt" > "$R/headers_final.txt"
for h in strict-transport-security content-security-policy x-content-type-options x-frame-options referrer-policy permissions-policy cross-origin-opener-policy server x-powered-by; do
  v=$(grep -i "^$h:" "$R/headers_final.txt" | head -1 | cut -d: -f2- | sed 's/^ //' | tr -d '\r')
  echo "$h: ${v:-ABSENT}" >> "$R/03_security_headers_full.txt"
  [ ${#v} -gt 140 ] && v="${v:0:140} …(повністю у 03_security_headers_full.txt)"
  printf "%-28s %s\n" "$h" "${v:-ABSENT}"; done | tee "$R/03_security_headers.txt"
log "3. Cookies (без значень)"
grep -i '^set-cookie:' "$R/headers_raw.txt" | sed -E 's/^[Ss]et-[Cc]ookie: *([^=]+)=[^;]*/\1=<masked>/' | tr -d '\r' | tee "$R/04_cookies.txt"
[ -s "$R/04_cookies.txt" ] || echo "Set-Cookie у відповідях немає (cookies можуть ставитися JavaScript — див. DevTools)" | tee "$R/04_cookies.txt"
log "4. TLS"
for v in 1.0 1.1 1.2 1.3; do
  if curl -sS -o /dev/null --tlsv$v --tls-max $v --max-time 10 "https://$HOST/" 2>/dev/null; then echo "TLS $v: supported"; else echo "TLS $v: not supported"; fi
done | tee "$R/05_tls_versions.txt"
echo | openssl s_client -connect "$HOST:443" -servername "$HOST" 2>/dev/null | openssl x509 -noout -subject -issuer -dates -ext subjectAltName 2>/dev/null | tee "$R/06_certificate.txt"
echo | openssl s_client -connect "$HOST:443" -servername "$HOST" 2>/dev/null | grep -E "Protocol|Cipher|Server Temp Key|Verify return" | tee -a "$R/06_certificate.txt"
echo -e "\nГОТОВО. Надішліть: cat $R/0*.txt"
