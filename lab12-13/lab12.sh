#!/bin/bash
# ЛР12. Аналіз хостів з Nmap у ізольованій Docker-мережі 172.28.0.0/24. Запуск: bash lab12.sh
set -u
ROOT="$(cd "$(dirname "$0")" && pwd)"; R="$ROOT/lab12-results"; mkdir -p "$R"
T="172.28.0.10 172.28.0.20 172.28.0.30 172.28.0.40"
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
nm(){ echo "\$ nmap $*"; docker exec nmap-scanner nmap "$@"; }
docker info >/dev/null 2>&1 || { echo "Docker не запущений"; exit 1; }

log "0. Середовище"
{ echo "Host: $(sw_vers -productName 2>/dev/null) $(sw_vers -productVersion 2>/dev/null) $(uname -m)"; docker --version; } | tee "$R/00_env.txt"

log "1. Мережа і targets (scope 172.28.0.0/24)"
docker rm -f nmap-scanner lab-nginx lab-apache lab-redis lab-postgres >/dev/null 2>&1; docker network rm nmap-lab >/dev/null 2>&1
docker network create --driver bridge --subnet 172.28.0.0/24 nmap-lab
docker run -d --name lab-nginx    --network nmap-lab --ip 172.28.0.10 nginx:alpine >/dev/null
docker run -d --name lab-apache   --network nmap-lab --ip 172.28.0.20 httpd:2.4-alpine >/dev/null
docker run -d --name lab-redis    --network nmap-lab --ip 172.28.0.30 redis:7-alpine >/dev/null
docker run -d --name lab-postgres --network nmap-lab --ip 172.28.0.40 -e POSTGRES_PASSWORD='LabPass2026!' postgres:16-alpine >/dev/null
{ docker ps --filter network=nmap-lab --format 'table {{.Names}}\t{{.Image}}\t{{.Status}}'
  docker network inspect nmap-lab --format '{{range .Containers}}{{.Name}}  {{.IPv4Address}}{{println}}{{end}}'
  echo "Gateway: $(docker network inspect nmap-lab --format '{{(index .IPAM.Config 0).Gateway}}')"; } | tee "$R/01_scope.txt"

log "2. Scanner"
docker run -dit --name nmap-scanner --network nmap-lab --ip 172.28.0.100 ubuntu:24.04 bash >/dev/null
docker exec nmap-scanner bash -lc "apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq nmap iproute2 iputils-ping >/dev/null"
docker exec nmap-scanner nmap --version | tee -a "$R/00_env.txt"
sleep 5

log "3. Host discovery";            nm -sn -n --reason 172.28.0.0/24 | tee "$R/03_discovery.txt"
log "4a. Default scan .10";         nm -n --reason 172.28.0.10 | tee "$R/04a_default.txt"
log "4b. -F .10";                   nm -n --reason -F 172.28.0.10 | tee "$R/04b_fast.txt"
log "4c. -p 1-1024 .10";            nm -n --reason -p 1-1024 172.28.0.10 | tee "$R/04c_range.txt"
log "4d. 3 порти на 4 targets";     nm -n --reason -p 80,6379,5432 $T | tee "$R/04d_ports.txt"
log "5a. SYN scan -sS";             nm -sS -n --reason -p 80,6379,5432 $T | tee "$R/05a_syn.txt"
log "5b. Connect scan -sT";         nm -sT -n --reason -p 80,6379,5432 $T | tee "$R/05b_connect.txt"
log "6. UDP -sU";                   nm -sU -n --reason -p 53,123,161 172.28.0.10 | tee "$R/06_udp.txt"
log "7. Service/version -sV";       nm -sS -sV --version-light -n --reason -p 80,6379,5432 $T | tee "$R/07_versions.txt"
log "7b. Перевірка версій у контейнерах"
{ echo -n "nginx:    "; docker exec lab-nginx nginx -v 2>&1
  echo -n "apache:   "; docker exec lab-apache httpd -v 2>&1 | head -1
  echo -n "redis:    "; docker exec lab-redis redis-server --version
  echo -n "postgres: "; docker exec lab-postgres postgres --version; } | tee "$R/07b_real_versions.txt"
log "8. Evidence -oA"
nm -sS -sV -n --reason -p 80,6379,5432 -oA /tmp/lab12_services $T >/dev/null
for e in nmap xml gnmap; do docker cp nmap-scanner:/tmp/lab12_services.$e "$R/" >/dev/null; done
ls -la "$R"/lab12_services.* | tee "$R/08_evidence.txt"
cat "$R/lab12_services.nmap"

log "9. Cleanup"
docker rm -f nmap-scanner lab-nginx lab-apache lab-redis lab-postgres >/dev/null; docker network rm nmap-lab >/dev/null
{ echo "containers left: $(docker ps -a --filter name=lab- --format '{{.Names}}' | wc -l | tr -d ' ')"; docker network ls | grep -c nmap-lab | sed 's/^/nmap-lab networks left: /'; } | tee "$R/09_cleanup.txt"
echo -e "\nГОТОВО. Надішліть: cat $R/*.txt"
