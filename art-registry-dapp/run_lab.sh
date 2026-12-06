#!/bin/bash
# ЛР 11-12, варіант 8: децентралізований реєстр прав власності на твори мистецтва (ArtRegistry)
# macOS. Запуск:  bash run_lab.sh [АДРЕСА_METAMASK]
# Ctrl+C - зупинити Geth і вебсервер.
set -u
ROOT="$(cd "$(dirname "$0")" && pwd)"
export PATH="$HOME/.foundry/bin:/opt/homebrew/bin:/usr/local/bin:$HOME/go/bin:$PATH"
RPC="http://127.0.0.1:8545"
MM="${1:-}"
APP="$ROOT/art-registry"
OUT="$ROOT/results"; LOGS="$ROOT/logs"
mkdir -p "$OUT" "$LOGS"
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
GETH_PID=""; WEB_PID=""
trap 'echo; echo "Зупинка..."; [ -n "$WEB_PID" ] && kill $WEB_PID 2>/dev/null; [ -n "$GETH_PID" ] && kill -INT $GETH_PID 2>/dev/null; exit 0' INT TERM

log "0. Перевірка інструментів"
for t in geth forge cast go; do
  command -v $t >/dev/null || { echo "Не знайдено $t. Встановіть: geth -> brew install ethereum; go -> brew install go; forge/cast -> foundryup"; exit 1; }
done
geth version | head -2; forge --version | head -1; go version
if ! command -v abigen >/dev/null; then
  echo "Встановлюю abigen v1.17.10..."; go install github.com/ethereum/go-ethereum/cmd/abigen@v1.17.10 || exit 1
fi
abigen --version
if lsof -iTCP:8545 -sTCP:LISTEN >/dev/null 2>&1; then
  echo "Порт 8545 зайнятий (можливо, вузол з ЛР 9-10). Зупиніть його й запустіть скрипт знову."; exit 1
fi

# ---------------- I. Geth + JSON-RPC ----------------
log "I.1 Запуск Geth у режимі --dev з HTTP JSON-RPC"
cd "$ROOT"
geth --dev --dev.period 1 --datadir "$ROOT/geth-dev" --http --http.addr 127.0.0.1 --http.port 8545 \
     --http.api eth,net,web3 --http.corsdomain "http://localhost:3000" > "$LOGS/geth.log" 2>&1 &
GETH_PID=$!
for _ in $(seq 1 30); do cast chain-id --rpc-url $RPC >/dev/null 2>&1 && break; sleep 1; done
grep -E "HTTP server started|Started P2P|dev mode" "$LOGS/geth.log" | head -3

log "I.2 Перевірка RPC-провайдера"
{
  echo "curl eth_chainId:"
  curl -s -X POST $RPC -H "Content-Type: application/json" --data '{"jsonrpc":"2.0","method":"eth_chainId","params":[],"id":1}'; echo
  echo "cast chain-id:     $(cast chain-id --rpc-url $RPC)"
  echo "cast block-number: $(cast block-number --rpc-url $RPC)"
} | tee "$OUT/01_rpc.txt"

# ---------------- II. Foundry ----------------
log "II. Компіляція та тести (Foundry)"
cd "$APP"
if [ ! -d lib/forge-std ]; then
  [ -d .git ] || git init -q
  forge install foundry-rs/forge-std >/dev/null 2>&1 || forge install foundry-rs/forge-std --no-git
fi
forge build || exit 1
forge test -vvv 2>&1 | tee "$OUT/02_tests.txt" | grep -E "PASS|FAIL|Suite result"

log "II.5 Розгортання контракту ArtRegistry у Geth"
DEV=$(cast rpc eth_accounts --rpc-url $RPC | tr -d '[]" ' | cut -d, -f1)
echo "Тестовий обліковий запис Geth: $DEV, баланс: $(cast balance $DEV --ether --rpc-url $RPC) ETH"
forge create src/ArtRegistry.sol:ArtRegistry --rpc-url $RPC --unlocked --from $DEV --broadcast 2>&1 | tee "$OUT/03_deploy.txt" | grep -E "Deployer|Deployed to|Transaction hash"
ADDR=$(grep "Deployed to" "$OUT/03_deploy.txt" | awk '{print $3}')
[ -z "$ADDR" ] && { echo "Розгортання не вдалося, див. $OUT/03_deploy.txt"; kill -INT $GETH_PID; exit 1; }
echo "$ADDR" > "$OUT/contract_address.txt"

log "II.6 Початковий стан контракту"
{
  echo "artworksCount(): $(cast call $ADDR 'artworksCount()(uint256)' --rpc-url $RPC)"
  echo "storage slot 0:  $(cast storage $ADDR 0 --rpc-url $RPC)"
} | tee "$OUT/04_initial_state.txt"

log "Реєстрація трьох творів через cast (обліковий запис Geth)"
cast send $ADDR "registerArtwork(string,string,string)" "ART-2026-001" "Соняшники" "Вінсент ван Гог" --unlocked --from $DEV --rpc-url $RPC >/dev/null
cast send $ADDR "registerArtwork(string,string,string)" "ART-2026-002" "Козаки пишуть листа" "Ілля Рєпін" --unlocked --from $DEV --rpc-url $RPC >/dev/null
cast send $ADDR "registerArtwork(string,string,string)" "NFT-2026-003" "Digital Dream #7" "Anon Studio" --unlocked --from $DEV --rpc-url $RPC >/dev/null
cast send $ADDR "updateArtworkStatus(uint256,uint8)" 2 1 --unlocked --from $DEV --rpc-url $RPC >/dev/null   # №2 -> експертиза
BASE=$(cast index uint256 1 1)
SLOT4=$(python3 -c "print(hex(int('$BASE',16)+4))")
{
  echo "artworksCount(): $(cast call $ADDR 'artworksCount()(uint256)' --rpc-url $RPC)"
  echo "storage slot 0:  $(cast storage $ADDR 0 --rpc-url $RPC)"
  echo "getArtwork(1):   $(cast call $ADDR 'getArtwork(uint256)((uint256,string,string,string,address,uint8,uint256))' 1 --rpc-url $RPC)"
  echo "getArtwork(2):   $(cast call $ADDR 'getArtwork(uint256)((uint256,string,string,string,address,uint8,uint256))' 2 --rpc-url $RPC)"
  echo "artworks[1] базовий слот keccak256(1,1) = $BASE"
  echo "слот +4 (owner|status): $(cast storage $ADDR $SLOT4 --rpc-url $RPC)"
} | tee "$OUT/05_state_after.txt"

if [ -n "$MM" ]; then
  log "Поповнення гаманця MetaMask $MM на 10 ETH"
  cast send $MM --value 10ether --unlocked --from $DEV --rpc-url $RPC >/dev/null
  echo "Баланс MetaMask: $(cast balance $MM --ether --rpc-url $RPC) ETH" | tee "$OUT/06_metamask.txt"
fi

# ---------------- III. Go-клієнт ----------------
log "III. ABI, abigen і Go-клієнт"
forge inspect src/ArtRegistry.sol:ArtRegistry abi --json > client-go/ArtRegistry.abi
abigen --abi client-go/ArtRegistry.abi --pkg main --type ArtRegistry --out client-go/art_registry.go
cd client-go
[ -f go.mod ] || go mod init art-rpc-reader >/dev/null 2>&1
go get github.com/ethereum/go-ethereum@v1.17.10 >/dev/null 2>&1
go mod tidy >/dev/null 2>&1
go run . $RPC $ADDR 2>&1 | tee "$OUT/07_go_client.txt"
cd "$APP"

# ---------------- IV. Вебклієнт ----------------
log "IV. Вебклієнт на http://localhost:3000"
printf 'window.APP_CONFIG = { rpcUrl: "%s", contractAddress: "%s" };\n' "$RPC" "$ADDR" > frontend/config.js
if command -v npx >/dev/null; then
  npx --yes serve frontend -l 3000 > "$LOGS/web.log" 2>&1 &
else
  python3 -m http.server 3000 --directory frontend > "$LOGS/web.log" 2>&1 &
fi
WEB_PID=$!
sleep 2

cat << INFO

==================== ГОТОВО ====================
Контракт ArtRegistry: $ADDR
Вебклієнт:            http://localhost:3000   (адреса контракту підставиться сама)
Результати команд:    $OUT

MetaMask -> Add a custom network:
  Назва: Private Geth Lab | RPC: http://127.0.0.1:8545 | Chain ID: 1337 | Символ: ETH
$( [ -z "$MM" ] && echo "Щоб поповнити гаманець MetaMask: cast send <АДРЕСА> --value 10ether --unlocked --from $DEV --rpc-url $RPC" )

Перевірка узгодженості (в іншому терміналі):
  cast call $ADDR "artworksCount()(uint256)" --rpc-url $RPC
  cast storage $ADDR 0 --rpc-url $RPC
  cd "$APP/client-go" && go run . $RPC $ADDR

Geth і вебсервер працюють. Ctrl+C - зупинити все.
INFO
wait
