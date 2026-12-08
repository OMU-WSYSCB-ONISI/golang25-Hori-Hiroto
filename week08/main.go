package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	// Week 08: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 08 課題")

	// 以下に実装してください

	var input string
	fmt.Print("得点をカンマ区切りで入力してください（例: 70,85,92,60）: ")
	if _, err := fmt.Scan(&input); err != nil {
		fmt.Println("得点を入力してください。")
		return
	}

	parts := strings.Split(input, ",")
	var total int
	var scores []int
	var distribution [11]int // 0〜9: 10点区切り、10: 100点

	for _, part := range parts {
		part = strings.TrimSpace(part)
		score, err := strconv.Atoi(part)
		if err != nil || score < 0 || score > 100 {
			fmt.Printf("得点「%s」は無効です。0〜100の整数を入力してください。\n", part)
			return
		}

		scores = append(scores, score)
		total += score

		band := score / 10
		distribution[band]++
	}

	average := float64(total) / float64(len(scores))
	fmt.Printf("平均点: %.1f\n", average)

	fmt.Println("得点分布:")
	for i, count := range distribution {
		if i == 10 {
			fmt.Printf("100点: %d人\n", count)
		} else {
			fmt.Printf("%d〜%d点: %d人\n", i*10, i*10+9, count)
		}
	}
}
