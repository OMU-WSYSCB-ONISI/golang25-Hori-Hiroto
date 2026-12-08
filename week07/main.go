package main

import "fmt"

func main() {
	// Week 07: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 07 課題")

	// 以下に実装してください

	var x, y float64
	var operator string

	fmt.Print("1つ目の数値を入力してください: ")
	if _, err := fmt.Scan(&x); err != nil {
		fmt.Println("数値を入力してください。")
		return
	}

	fmt.Print("演算子を入力してください（+、-、*、/）: ")
	if _, err := fmt.Scan(&operator); err != nil {
		fmt.Println("演算子を入力してください。")
		return
	}

	fmt.Print("2つ目の数値を入力してください: ")
	if _, err := fmt.Scan(&y); err != nil {
		fmt.Println("数値を入力してください。")
		return
	}

	switch operator {
	case "+":
		fmt.Printf("結果: %.2f\n", x+y)
	case "-":
		fmt.Printf("結果: %.2f\n", x-y)
	case "*":
		fmt.Printf("結果: %.2f\n", x*y)
	case "/":
		if y == 0 {
			fmt.Println("0で割ることはできません。")
			return
		}
		fmt.Printf("結果: %.2f\n", x/y)
	default:
		fmt.Println("演算子は +、-、*、/ のいずれかを入力してください。")
	}
}
