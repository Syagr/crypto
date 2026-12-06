#!/bin/bash
# ЛР 13–14: запуск geth --dev, підготовка службового акаунта, збирання та запуск Go-сервера.
# Запуск:  bash run_lab.sh        Зупинка: Ctrl+C (geth і сервер зупиняються автоматично)
set -u
cd "$(dirname "$0")"
R=http://127.0.0.1:8545
RES=results; mkdir -p "$RES"
GETH_PID=""; SERVER_PID=""
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
export PATH="$HOME/.foundry/bin:/opt/homebrew/bin:/usr/local/go/bin:$PATH"

log "0. Перевірка інструментів"
for t in geth go cast curl python3; do command -v $t >/dev/null || { echo "Не знайдено: $t"; exit 1; }; done
{ geth version | head -2; go version; cast --version | head -1; } | tee "$RES/00_versions.txt"
if lsof -iTCP:8545 -sTCP:LISTEN >/dev/null 2>&1 || lsof -iTCP:8080 -sTCP:LISTEN >/dev/null 2>&1; then
  echo "Порт 8545 або 8080 уже зайнятий (наприклад, вузли з попередніх лаб). Зупиніть їх і запустіть знову."; exit 1; fi

log "1. Запуск локального вузла geth --dev (Chain ID 1337, блок щосекунди)"
rm -rf geth-dev
geth --dev --dev.period 1 --datadir geth-dev --http --http.addr 127.0.0.1 --http.port 8545 \
     --http.api eth,net,web3 --verbosity 2 > "$RES/geth.log" 2>&1 &
GETH_PID=$!
trap 'echo; echo "Зупинка..."; kill $SERVER_PID $GETH_PID 2>/dev/null; exit 0' INT TERM
for i in $(seq 1 30); do cast chain-id --rpc-url $R >/dev/null 2>&1 && break; sleep 1; done
{ echo "RPC URL: $R"; echo "Chain ID: $(cast chain-id --rpc-url $R)"; echo "Блок: $(cast block-number --rpc-url $R)"; } | tee "$RES/01_node.txt"

log "2. Службовий обліковий запис сервера (тестовий ключ, лише для локальної мережі)"
stop(){ echo "ПОМИЛКА: $1"; kill $GETH_PID 2>/dev/null; exit 1; }
SERVER_PRIVATE_KEY=0x$(openssl rand -hex 32)
SERVER_ADDR=$(cast wallet address --private-key "$SERVER_PRIVATE_KEY") || stop "не вдалося отримати адресу з ключа"
[ -n "$SERVER_ADDR" ] || stop "порожня адреса службового акаунта"
DEV=$(cast rpc eth_accounts --rpc-url $R | tr -d '[]" ' | cut -d, -f1)
[ -n "$DEV" ] || stop "не знайдено dev-акаунт geth"
cast send "$SERVER_ADDR" --value 100ether --from "$DEV" --unlocked --rpc-url $R >/dev/null || stop "не вдалося поповнити службовий акаунт"
{ echo "Dev-акаунт geth: $DEV"; echo "Службовий акаунт: $SERVER_ADDR"; echo "Баланс: $(cast balance $SERVER_ADDR --ether --rpc-url $R) ETH"; } | tee "$RES/02_account.txt"

log "3. Змінні середовища"
export RPC_URL=$R
export SERVER_PRIVATE_KEY
export API_KEY=lab-secret-123
export CONFIRMATIONS_REQUIRED=${CONFIRMATIONS_REQUIRED:-3}
echo "RPC_URL=$RPC_URL"; echo "API_KEY=$API_KEY"; echo "CONFIRMATIONS_REQUIRED=$CONFIRMATIONS_REQUIRED"; echo "SERVER_PRIVATE_KEY=<задано, не виводиться>"

log "4. Збирання Go-застосунку"
go mod tidy && go build -o server . || { echo "Помилка збирання"; kill $GETH_PID; exit 1; }
echo "Збирання успішне"

log "5. Запуск HTTP API"
./server > "$RES/03_server.log" 2>&1 &
SERVER_PID=$!
sleep 2
cat "$RES/03_server.log"
kill -0 $SERVER_PID 2>/dev/null || { echo "Сервер не запустився, див. $RES/03_server.log"; kill $GETH_PID; exit 1; }
echo -e "\nСервер працює. У ДРУГОМУ терміналі виконайте:  bash test_api.sh"
echo "Для зупинки geth і сервера натисніть Ctrl+C."
wait $SERVER_PID
