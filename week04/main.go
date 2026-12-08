package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 04 課題")

	// /info にアクセスしたときにinfo関数を呼び出す
	http.HandleFunc("/info", info)

	// Webサーバーを起動する
	fmt.Println("サーバーを起動しました: 8080番ポート")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("サーバーを起動できませんでした:", err)
	}
}

// 現在時刻とブラウザ情報を返す
func info(w http.ResponseWriter, r *http.Request) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		fmt.Fprintln(w, "タイムゾーンを読み込めませんでした")
		return
	}

	now := time.Now().In(jst).Format("2006年01月02日 15:04:05")
	userAgent := r.UserAgent()

	fmt.Fprintf(w, "今の時刻は%sで、利用しているブラウザは%sですね。", now, userAgent)
}
