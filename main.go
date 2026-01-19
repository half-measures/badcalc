package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	//Support command line arguments: badcalc 10 + 5, can just pipe in
	if len(os.Args) > 1 {
		if len(os.Args) != 4 {
			fmt.Println("Usage: badcalc <num1> <op> <num2>")
			fmt.Println("Example: badcalc 10 + 5")
			return
		}

		num1, err1 := strconv.ParseFloat(os.Args[1], 64)
		op := os.Args[2]
		num2, err2 := strconv.ParseFloat(os.Args[3], 64)

		if err1 != nil || err2 != nil {
			fmt.Println("Invalid numbers provided.")
			return
		}

		result, err := calculate(num1, num2, op)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Result: %v\n", result)
		}
		return
	}

	// Interactive Mode how one would imagine a calc works.
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("--- Advanced CLI Calculator ---")
	fmt.Println("Type 'quit' to exit")

	for {
		fmt.Print("\nEnter first number: ")
		num1Str, _ := reader.ReadString('\n')
		num1Str = strings.TrimSpace(num1Str)
		if num1Str == "quit" {
			break
		}
		num1, err := strconv.ParseFloat(num1Str, 64)
		if err != nil {
			fmt.Printf("Invalid number: %v\n", err)
			continue
		}

		fmt.Print("Enter operation (+, -, *, /): ")
		op, _ := reader.ReadString('\n')
		op = strings.TrimSpace(op)
		if op == "quit" {
			break
		}

		fmt.Print("Enter second number: ")
		num2Str, _ := reader.ReadString('\n')
		num2Str = strings.TrimSpace(num2Str)
		if num2Str == "quit" {
			break
		}
		num2, err := strconv.ParseFloat(num2Str, 64)
		if err != nil {
			fmt.Printf("Invalid number: %v\n", err)
			continue
		}

		result, err := calculate(num1, num2, op)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Result: %v\n", result)
		}
	}
	fmt.Println("Goodbye!")
}

func calculate(num1, num2 float64, op string) (float64, error) {
	switch op {
	case "+":
		return num1 + num2, nil
	case "-":
		return num1 - num2, nil
	case "*":
		return num1 * num2, nil
	case "/":
		if num2 == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return num1 / num2, nil
	default:
		return 0, fmt.Errorf("unsupported operation: %s", op)
	}
}
