package main
import (
	"fmt"
	"net/http"
	"runtime"
  "strconv"
  "strings"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/hello", hellohandler)
        http.HandleFunc("/enq", enqhandler)
	http.HandleFunc("/fdump", fdump)
        http.HandleFunc("/cal00", cal00handler)
        http.HandleFunc("/cal01", calpmhandler)
        http.HandleFunc("/sum", sumhandler)
		http.HandleFunc("/avg", avghandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func fdump(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// フォームはマップとして利用でき以下で内容を確認できる．
	for k, v := range r.Form {
		fmt.Printf("%v : %v\n", k, v)
	}
}

func enqhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// r.FormValue("name")として，フォーム中name欄の値を得る
	fmt.Fprintln(w, r.FormValue("name")+"さん，ご協力ありがとうございます.\n年齢は"+r.FormValue("age")+"で，性別は"+r.FormValue("gend")+"で，出身地は"+r.FormValue("birthplace")+"ですね")
}

func cal00handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	price, _ := strconv.Atoi(r.FormValue("price"))
	num, _ := strconv.Atoi(r.FormValue("num"))
	fmt.Fprint(w, "合計金額は ")
	fmt.Fprintln(w, price*num)
}

func calpmhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	}
}

func sumhandler(w http.ResponseWriter, r *http.Request) {
	var sum, tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	tokuten := strings.Split(r.FormValue("dd"), ",")
	fmt.Println(tokuten)
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		sum += tt
	}
	fmt.Fprintln(w, sum)
	fmt.Println(sum)
}
func avghandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	raw := r.FormValue("dd")
	if raw == "" {
		fmt.Fprintln(w, "得点が入力されていません")
		return
	}

	tokuten := strings.Split(raw, ",")
	fmt.Println("入力文字列スライス:", tokuten)

	var sum int
	var n int
	counts := make([]int, 10)

	for _, s := range tokuten {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}

		score, err := strconv.Atoi(s)
		if err != nil {
			fmt.Println("数値変換エラー:", s)
			continue
		}

		if score < 0 || score > 100 {
			fmt.Println("範囲外スコア:", score)
			continue
		}

		sum += score
		n++

		idx := score / 10
		if idx >= 10 {
			idx = 9
		}
		counts[idx]++
	}

	if n == 0 {
		fmt.Fprintln(w, "有効な得点が入力されていません")
		return
	}

	avg := float64(sum) / float64(n)

	fmt.Fprintf(w, "合計: %d\n", sum)
	fmt.Fprintf(w, "平均: %.2f\n", avg)
	fmt.Fprintln(w, "10点ごとの分布:")

	for i := 0; i < 9; i++ {
		fmt.Fprintf(w, "%2d〜%2d点: %d人\n", i*10, i*10+9, counts[i])
	}
	fmt.Fprintf(w, "90〜100点: %d人\n", counts[9])

	fmt.Println("合計:", sum, "平均:", avg)
	fmt.Println("分布:", counts)
}


