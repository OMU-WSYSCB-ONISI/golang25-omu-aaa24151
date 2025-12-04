package main
import (
	"fmt"
	"log"
	"net/http"
	"time"
)
func infoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	now := time.Now().Format("15:04")
	ua := r.Header.Get("User-Agent")
	if ua == "" {
		ua = "不明なブラウザ"
	}
	fmt.Fprintf(w, "今の時刻は %s で，利用しているブラウザは「%s」，ですね。\n", now, ua)
}
func main() {
//時刻とブラウザ情報(Codespace,week04)アクセスすると，現在時間と利用ブラウザ(User-Agent)を答える "info"(例「今の時刻はXX:YYで，利用しているブラウザは…，ですね」など)
	fmt.Println("Week 04 課題")
	// 以下に実装してください
	http.HandleFunc("/info", infoHandler)
	log.Println("listening on :8080 ...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
