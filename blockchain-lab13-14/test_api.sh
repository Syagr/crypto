#!/bin/bash
# ЛР 13–14: перевірка HTTP API (пункти 7.1–7.3 методички та варіант 8 – підтвердження).
cd "$(dirname "$0")"
B=http://localhost:8080/api/transactions
K='X-API-Key: lab-secret-123'
H='Content-Type: application/json'
TO=${TO:-0x70997970C51812dc3A010C7d01b50e0d17dc79C8}   # тестовий одержувач
OUT=results/04_api_tests.txt; mkdir -p results; : > "$OUT"
curl -s -o /dev/null http://localhost:8080 || { echo "Сервер не відповідає на :8080. Спершу запустіть bash run_lab.sh у першому терміналі."; exit 1; }
t(){ echo -e "\n### $1" | tee -a "$OUT"; shift; curl -s -w "\nHTTP %{http_code}\n" "$@" | tee -a "$OUT"; }

echo "===== 7.3 Обробка помилок =====" | tee -a "$OUT"
t "Відсутній API-ключ" -X POST -H "$H" -d "{\"to\":\"$TO\",\"amount\":\"0.01\"}" $B
t "Неправильний API-ключ" -X POST -H "$H" -H 'X-API-Key: wrong-key' -d "{\"to\":\"$TO\",\"amount\":\"0.01\"}" $B
t "Некоректна адреса одержувача" -X POST -H "$H" -H "$K" -d '{"to":"0x123","amount":"0.01"}' $B
t "Відсутня сума переказу" -X POST -H "$H" -H "$K" -d "{\"to\":\"$TO\"}" $B
t "Нульова сума" -X POST -H "$H" -H "$K" -d "{\"to\":\"$TO\",\"amount\":\"0\"}" $B
t "Некоректний хеш" -H "$K" $B/0x123

echo -e "\n===== 7.1 Створення транзакції =====" | tee -a "$OUT"
RES=$(curl -s -X POST -H "$H" -H "$K" -d "{\"to\":\"$TO\",\"amount\":\"0.01\"}" $B)
echo "$RES" | tee -a "$OUT"
HASH=$(echo "$RES" | python3 -c "import sys,json;print(json.load(sys.stdin).get('transactionHash',''))" 2>/dev/null)
[ -n "$HASH" ] || { echo "Транзакцію не створено, див. відповідь вище."; exit 1; }

echo -e "\n===== 7.2 + варіант 8: стан і підтвердження =====" | tee -a "$OUT"
t "Одразу після відправлення" -H "$K" $B/$HASH
sleep 2; t "Через 2 с" -H "$K" $B/$HASH
sleep 4; t "Через 6 с" -H "$K" $B/$HASH
t "Невідомий хеш" -H "$K" $B/0x$(python3 -c "print('ab'*32)")
echo -e "\nБаланс одержувача: $(cast balance $TO --ether --rpc-url http://127.0.0.1:8545) ETH" | tee -a "$OUT"
echo -e "\nРезультати збережено у $OUT"
