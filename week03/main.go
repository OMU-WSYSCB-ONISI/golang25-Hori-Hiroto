package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 03 課題")

	// 以下に実装してください
	http.HandleFunc("/webfortune", webfortune)

	fmt.Println("サーバーを起動しました: 8080番ポート")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("サーバーを起動できませんでした:", err)
	}
}

func webfortune(w http.ResponseWriter, r *http.Request) {
	fortunes := []string{"大吉", "中吉", "吉", "凶"}

	seed := time.Now().UnixNano()
	random := rand.New(rand.NewSource(seed))
	result := fortunes[random.Intn(len(fortunes))]

	fmt.Fprintf(w, "今の運勢は%sです。", result)
}
