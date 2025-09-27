package main

import (
	"fmt"
)

func main() {
	fmt.Println("Welcome to Go CLI Calculator!")
	var a, b float64
	var op string

	fmt.Print("Enter first number: ")
	fmt.Scan(&a)

	fmt.Print("Enter operator (+ - * /): ")
	fmt.Scan(&op)

	fmt.Print("Enter second number: ")
	fmt.Scan(&b)

	switch op {
	case "+":
		fmt.Println("Result:", a+b)
	case "-":
		fmt.Println("Result:", a-b)
	case "*":
		fmt.Println("Result:", a*b)
	case "/":
		if b != 0 {
			fmt.Println("Result:", a/b)
		} else {
			fmt.Println("Cannot divide by zero!")
		}
	default:
		fmt.Println("Invalid operator!")
	}
}
