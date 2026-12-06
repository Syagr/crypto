#!/bin/bash
# ЛР 17–18: off-chain агрегація партій, корінь Меркла, запис у блокчейн.
# Варіант 8 – CharityFund (облік пожертв): batch-size 100, batch-delay 3s,
# дослідження відхилення некоректних записів (cmd/attacks).
# Запуск: bash run_lab17_18.sh
set -u
cd "$(dirname "$0")"
export PATH="$HOME/.foundry/bin:/opt/homebrew/bin:/usr/local/go/bin:$PATH"
RPC=http://127.0.0.1:8545
KEY=0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80   # загальновідомий ключ anvil (0), лише для локальної мережі
R=results; mkdir -p $R bin
AGG_PID=""; ANVIL_PID=""
cleanup(){ kill $AGG_PID $ANVIL_PID 2>/dev/null; }
trap cleanup EXIT
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }
stop(){ echo "ПОМИЛКА: $1"; exit 1; }

log "0. Перевірка середовища"
for t in go forge anvil cast curl python3; do command -v $t >/dev/null || stop "не знайдено $t"; done
for p in 8080 8545; do lsof -iTCP:$p -sTCP:LISTEN >/dev/null 2>&1 && stop "порт $p зайнятий, зупиніть процес (lsof -iTCP:$p)"; done
{ go version; forge --version | head -1; anvil --version | head -1; } | tee $R/00_versions.txt

log "1. Go-модуль, збирання, тест дерева Меркла"
[ -n "${SKIP_TIDY:-}" ] || go mod tidy || stop "go mod tidy"
for c in aggregator loadgen committer attacks; do go build -o bin/$c ./cmd/$c || stop "збирання $c"; done
go test ./internal/merkle/ -v 2>&1 | tee $R/01_merkle_test.txt

log "2. Foundry-проєкт і тести контракту BatchCommitment"
if [ ! -f contracts/foundry.toml ]; then
  forge init contracts >/dev/null 2>&1 || stop "forge init contracts"
  rm -f contracts/src/Counter.sol contracts/test/Counter.t.sol contracts/script/Counter.s.sol
fi
cp contracts-src/BatchCommitment.sol contracts/src/
cp contracts-src/BatchCommitment.t.sol contracts/test/
(cd contracts && forge build >/dev/null && forge test -vv --gas-report) 2>&1 | tee $R/02_forge_test.txt | grep -E "PASS|FAIL|Suite result|BatchCommitment|Deployment Cost|commitBatch|verifyRecord"

log "3. Off-chain сервіс CharityFund (batch-size 100, batch-delay 3s)"
rm -rf batches proofs
./bin/aggregator -batch-size 100 -batch-delay 3s > $R/03_aggregator.log 2>&1 &
AGG_PID=$!; sleep 1
head -1 $R/03_aggregator.log

log "4. Генератор навантаження: 10 донорів × 25 пожертв"
./bin/loadgen -senders 10 -per-sender 25 | tee $R/04_loadgen.txt
sleep 4
{ echo "GET /stats"; curl -s 127.0.0.1:8080/stats; echo; echo "GET /batches"; curl -s 127.0.0.1:8080/batches; echo; } | tee $R/05_stats_batches.txt

log "5. Варіант 8: серія некоректних записів і лічильники /stats"
./bin/attacks -batch batches/batch-000001.json | tee $R/06_variant8.txt
sleep 4
{ echo; echo "GET /stats після закриття партії за тайм-аутом:"; curl -s 127.0.0.1:8080/stats; echo; } | tee -a $R/06_variant8.txt
cp $R/03_aggregator.log $R/03_aggregator_full.log

log "6. Локальний вузол anvil (chain-id 20261117) і розгортання контракту"
anvil --chain-id 20261117 > $R/anvil.log 2>&1 &
ANVIL_PID=$!
for i in $(seq 1 20); do cast chain-id --rpc-url $RPC >/dev/null 2>&1 && break; sleep 1; done
(cd contracts && forge create src/BatchCommitment.sol:BatchCommitment --rpc-url $RPC --private-key $KEY --broadcast) 2>&1 | tee $R/07_deploy.txt
ADDR=$(grep -o "Deployed to: 0x[0-9a-fA-F]*" $R/07_deploy.txt | awk '{print $3}')
[ -n "$ADDR" ] || stop "контракт не розгорнуто"
echo "Адреса контракту: $ADDR"

log "7. Корені Меркла партій і запис у блокчейн (committer)"
: > $R/08_commit.txt
for f in batches/batch-*.json; do
  ./bin/committer -batch "$f" -contract "$ADDR" -key "${KEY#0x}" 2>&1 | tee -a $R/08_commit.txt
done

log "8. Перевірка даних on-chain (cast)"
{
echo "lastBatchId: $(cast call $ADDR 'lastBatchId()(uint256)' --rpc-url $RPC)"
echo "batches(1): $(cast call $ADDR 'batches(uint256)(bytes32,uint64,uint128,uint64)' 1 --rpc-url $RPC | tr '\n' ' ')"
for spec in "1 7" "2 3"; do
  set -- $spec
  ARGS=$(python3 -c "
import json; pf=json.load(open('proofs/proofs-%06d.json'%$1)); e=pf['proofs'][$2]; r=e['record']
print(r['from'], r['to'], r['amount'], r['nonce'], '['+','.join(e['proof'])+']', r['amount']+1)")
  set -- $1 $2 $ARGS
  echo "verifyRecord(batch $1, record $2, amount $5): $(cast call $ADDR 'verifyRecord(uint256,address,address,uint256,uint256,bytes32[])(bool)' $1 $3 $4 $5 $6 "$7" --rpc-url $RPC)"
  echo "verifyRecord(batch $1, record $2, amount $8 – змінена): $(cast call $ADDR 'verifyRecord(uint256,address,address,uint256,uint256,bytes32[])(bool)' $1 $3 $4 $8 $6 "$7" --rpc-url $RPC)"
done
echo "Події BatchCommitted:"
cast logs --from-block 0 --address $ADDR "BatchCommitted(uint256 indexed,bytes32 indexed,uint64,uint128)" --rpc-url $RPC | grep -E "blockNumber|topics|data" | head -16
echo "Спроба порушити порядок партій (commitBatch 2):"
cast send $ADDR "commitBatch(uint256,bytes32,uint64,uint128)" 2 0x$(printf '1%.0s' $(seq 1 64)) 100 1 --private-key $KEY --rpc-url $RPC 2>&1 | grep -iE "revert|error" | head -2
} 2>&1 | tee $R/09_cast_checks.txt

log "9. Оцінка економії газу"
python3 - << 'PY' | tee results/10_gas_table.txt
import json, glob, re, math
gas = [int(x) for x in re.findall(r'gasUsed=(\d+)', open('results/08_commit.txt').read())]
print(f"{'Партія':<8}{'N':>6}{'max доказ':>11}{'ceil(log2N)':>13}{'газ commit':>12}{'газ/запис':>11}{'21000·N':>11}{'економія':>10}")
for i, f in enumerate(sorted(glob.glob('batches/batch-*.json'))):
    b = json.load(open(f)); n = b['recordCount']
    pf = json.load(open('proofs/proofs-%06d.json' % b['id']))
    mx = max(len(p['proof']) for p in pf['proofs'])
    g = gas[i] if i < len(gas) else 0
    print(f"{b['id']:<8}{n:>6}{mx:>11}{math.ceil(math.log2(n)) if n>1 else 0:>13}{g:>12}{g/n:>11.0f}{21000*n:>11}{(21000*n/g if g else 0):>9.1f}x")
PY

log "ГОТОВО"
echo "Надішліть:  cat results/04_loadgen.txt results/05_stats_batches.txt results/06_variant8.txt results/08_commit.txt results/09_cast_checks.txt results/10_gas_table.txt"
echo "та:  grep -E 'listening|first record|sealed' results/03_aggregator_full.log"
