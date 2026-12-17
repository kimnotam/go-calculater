package main

import "fmt"

func main() {
	var a, b float64
	var op string

	fmt.Println("===== Go Calculator =====")

	fmt.Print("첫 번째 숫자: ")
	fmt.Scan(&a)

	fmt.Print("연산자 (+, -, *, /): ")
	fmt.Scan(&op)

	fmt.Print("두 번째 숫자: ")
	fmt.Scan(&b)

	switch op {
	case "+":
		fmt.Println("계산 결과:", a+b)
	case "-":
		fmt.Println("계산 결과:", a-b)
	case "*":
		fmt.Println("계산 결과:", a*b)
	case "/":
		if b == 0 {
			fmt.Println("0으로 나눌 수 없습니다.")
		} else {
			fmt.Println("계산 결과:", a/b)
		}
	default:
		fmt.Println("잘못된 연산자입니다.")
	}
}
