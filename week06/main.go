package main

import "fmt"

func main() {
	// Week 06: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 06 課題")

	// 以下に実装してください

	var weight, height int

	fmt.Print("体重（kg）：")
	if _, err := fmt.Scan(&weight); err != nil {
		fmt.Println("体重は整数で入力してください。")
		return
	}

	fmt.Print("身長（cm）：")
	if _, err := fmt.Scan(&height); err != nil {
		fmt.Println("身長は整数で入力してください。")
		return
	}

	if weight <= 0 || height <= 0 {
		fmt.Println("体重と身長は0より大きい値を入力してください。")
		return
	}

	heightM := float64(height) / 100
	bmi := float64(weight) / (heightM * heightM)

	fmt.Printf("BMI: %.1f\n", bmi)
}
