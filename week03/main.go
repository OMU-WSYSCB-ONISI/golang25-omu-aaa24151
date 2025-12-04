package main
import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)
func main() {
	/*おみくじ(Codespace,week03)
"now"同様，"webfortune"でアクセスすると答えるWebおみくじ(例「今の運勢は大吉[中吉,吉,凶]です」など)*/
	fmt.Println("Week 03 課題")
	rand.Seed(time.Now().UnixNano())
	http.HandleFunc("/webfortune", webfortuneHandler)
	fmt.Println("Server running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func webfortuneHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fortunes := []string{"大吉", "中吉", "吉", "凶"}
	result := fortunes[rand.Intn(len(fortunes))]
	fmt.Fprintf(w, "今の運勢は %s です！\n", result)
}
