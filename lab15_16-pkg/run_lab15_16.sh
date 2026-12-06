#!/bin/bash
# ЛР 15–16: статичний аналіз (Slither) і рефакторинг смарт-контрактів.
# Основне завдання: VulnerableVault → SecureVault (reentrancy-eth).
# Варіант 8: DistributionManager → DistributionManagerPull (calls-loop, Pull Payment).
# Запуск: bash run_lab15_16.sh
set -u
PKG="$(cd "$(dirname "$0")" && pwd)"
export PATH="$HOME/.foundry/bin:$HOME/.local/bin:/opt/homebrew/bin:$PATH"
log(){ echo -e "\n\033[1;36m=== $* ===\033[0m"; }

log "0. Перевірка середовища"
command -v forge >/dev/null || { echo "Не знайдено forge (Foundry)"; exit 1; }
if ! command -v slither >/dev/null; then
  echo "Slither не знайдено – встановлюю через uv (Python 3.12)..."
  command -v uv >/dev/null || brew install uv
  uv tool install --python 3.12 slither-analyzer || { echo "Не вдалося встановити Slither"; exit 1; }
  export PATH="$HOME/.local/bin:$PATH"
fi
cd "$PKG"; mkdir -p results
{ forge --version | head -1; echo "slither $(slither --version)"; } | tee results/00_versions.txt

log "1. Створення проєкту lab15_16"
if [ ! -d lab15_16 ]; then
  forge init lab15_16 >/dev/null 2>&1 || { echo "forge init не вдався"; exit 1; }
  rm -f lab15_16/src/Counter.sol lab15_16/test/Counter.t.sol lab15_16/script/Counter.s.sol
fi
cp lab15_16-files/src/*.sol lab15_16/src/
cp lab15_16-files/test/*.sol lab15_16/test/
find lab15_16 -path lab15_16/lib -prune -o -type f -name "*.sol" -print | sort | tee results/01_structure.txt
cd lab15_16

log "2. Первинна компіляція"
forge build 2>&1 | tee ../results/02_build.txt | tail -3

log "3. Статичний аналіз ДО виправлення (усі контракти)"
slither . > ../results/03_slither_before_full.txt 2>&1
slither . --detect reentrancy-eth > ../results/04_before_reentrancy-eth.txt 2>&1
slither . --detect calls-loop > ../results/05_before_calls-loop.txt 2>&1
grep -E "^Detector:|Reentrancy in|has external calls inside a loop|result\(s\) found" ../results/03_slither_before_full.txt

log "4. Модульні тести Foundry"
forge test -vv 2>&1 | tee ../results/06_tests.txt | grep -E "PASS|FAIL|recipients:|Suite result|tests passed"

log "5. Повторний аналіз виправлених контрактів в ізольованому проєкті"
cd "$PKG"; rm -rf secure_check; mkdir -p secure_check/src
cp lab15_16/src/SecureVault.sol lab15_16/src/DistributionManagerPull.sol secure_check/src/
printf '[profile.default]\nsrc = "src"\nout = "out"\nlibs = ["lib"]\n' > secure_check/foundry.toml
cd secure_check
slither . > ../results/07_slither_after_full.txt 2>&1
slither . --detect reentrancy-eth,calls-loop > ../results/08_after_target.txt 2>&1
grep -E "^Detector:|result\(s\) found" ../results/07_slither_after_full.txt
grep -E "result\(s\) found" ../results/08_after_target.txt

log "ГОТОВО"
echo "Надішліть:  cat results/00_versions.txt results/04_before_reentrancy-eth.txt results/05_before_calls-loop.txt results/06_tests.txt results/07_slither_after_full.txt results/08_after_target.txt"
