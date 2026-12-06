// Варіант 8 (CharityFund): дослідження відхилення некоректних записів.
// Програма надсилає серію запитів POST /records (коректні записи, дублікати,
// змінені поля amount, to, nonce, signature, підпис іншим ключем, пропущений nonce,
// повторне використання nonce, некоректний JSON) і після кожного запиту читає GET /stats.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"batch-aggregator/internal/batch"

	"github.com/ethereum/go-ethereum/crypto"
)

type stats struct {
	Received int `json:"received"`
	Rejected int `json:"rejected"`
	Pending  int `json:"pending"`
	Batches  int `json:"batches"`
}

func getStats(base string) stats {
	resp, err := http.Get(base + "/stats")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var s stats
	json.NewDecoder(resp.Body).Decode(&s)
	return s
}

func post(base string, body []byte) (int, string) {
	resp, err := http.Post(base+"/records", "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, strings.TrimSpace(string(b))
}

func mustJSON(r batch.Record) []byte {
	b, _ := json.Marshal(r)
	return b
}

func main() {
	base := flag.String("url", "http://127.0.0.1:8080", "aggregator base URL")
	fromFile := flag.String("batch", "batches/batch-000001.json", "batch file with an already accepted record")
	flag.Parse()

	donor, _ := crypto.GenerateKey()    // ключ донора
	intruder, _ := crypto.GenerateKey() // ключ стороннього учасника
	project, _ := crypto.GenerateKey()  // адреса благодійного проєкту
	project2, _ := crypto.GenerateKey() // адреса іншого проєкту
	from := crypto.PubkeyToAddress(donor.PublicKey)
	to := crypto.PubkeyToAddress(project.PublicKey)
	to2 := crypto.PubkeyToAddress(project2.PublicKey)

	// Коректна пожертва з nonce 0.
	valid := batch.Record{From: from, To: to, Amount: 500, Nonce: 0}
	valid.Sign(donor)

	type scenario struct {
		name, attack string
		body         []byte
	}
	var sc []scenario
	add := func(name, attack string, body []byte) { sc = append(sc, scenario{name, attack, body}) }

	add("Коректна пожертва (nonce 0)", "–", mustJSON(valid))
	add("Повторне надсилання того самого запису", "Replay (повторне відтворення)", mustJSON(valid))

	if data, err := os.ReadFile(*fromFile); err == nil {
		var bt batch.Batch
		if json.Unmarshal(data, &bt) == nil && len(bt.Records) > 0 {
			add("Повтор запису з файлу партії #1", "Replay з архіву партій", mustJSON(bt.Records[0]))
		}
	}

	r := valid
	r.Amount = 50000
	add("Змінена сума без нового підпису", "Підміна суми (tampering)", mustJSON(r))

	r = valid
	r.To = to2
	add("Змінений одержувач без нового підпису", "Перенаправлення пожертви", mustJSON(r))

	r = valid
	r.Nonce = 1
	add("Змінений nonce без нового підпису", "Підміна порядкового номера", mustJSON(r))

	r = valid
	sig := append([]byte(nil), r.Signature...)
	sig[10] ^= 0xFF
	r.Signature = sig
	add("Пошкоджений підпис (змінено 1 байт)", "Підробка підпису", mustJSON(r))

	r = valid
	r.Signature = r.Signature[:64]
	add("Підпис неправильної довжини (64 байти)", "Некоректний формат підпису", mustJSON(r))

	r = batch.Record{From: from, To: to, Amount: 700, Nonce: 1}
	r.Sign(intruder)
	add("Запис від імені донора, підписаний чужим ключем", "Імперсонація (spoofing)", mustJSON(r))

	r = batch.Record{From: from, To: to, Amount: 300, Nonce: 5}
	r.Sign(donor)
	add("Коректний підпис, пропущений nonce (5 замість 1)", "Порушення порядку записів", mustJSON(r))

	r = batch.Record{From: from, To: to, Amount: 900, Nonce: 0}
	r.Sign(donor)
	add("Новий запис з уже використаним nonce 0", "Replay з іншими даними", mustJSON(r))

	add("Некоректний JSON", "Зламаний формат запиту", []byte(`{"from": "0x12", "amount": "abc"`))

	r = batch.Record{From: from, To: to, Amount: 250, Nonce: 1}
	r.Sign(donor)
	add("Коректна наступна пожертва (nonce 1)", "–", mustJSON(r))

	before := getStats(*base)
	fmt.Printf("GET /stats до серії: received=%d rejected=%d pending=%d batches=%d\n\n", before.Received, before.Rejected, before.Pending, before.Batches)
	fmt.Println("| № | Сценарій | Атака | Код | Відповідь | received | rejected |")
	fmt.Println("|---|---|---|---|---|---|---|")
	for i, s := range sc {
		code, msg := post(*base, s.body)
		st := getStats(*base)
		if len(msg) > 80 {
			msg = msg[:80] + "…"
		}
		fmt.Printf("| %d | %s | %s | %d | %s | %d | %d |\n", i+1, s.name, s.attack, code, msg, st.Received, st.Rejected)
	}
	after := getStats(*base)
	fmt.Printf("\nGET /stats після серії: received=%d rejected=%d pending=%d batches=%d\n", after.Received, after.Rejected, after.Pending, after.Batches)
	fmt.Printf("Зміна лічильників: received +%d, rejected +%d\n", after.Received-before.Received, after.Rejected-before.Rejected)
}
