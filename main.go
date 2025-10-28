package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	//init our reader
	readnum1 := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the first number to calculate:")
	num1, err := readnum1.ReadString('\n')
	if err != nil {
		fmt.Println("Error", err)
	}

	readnum2 := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the 2nd number to calculate:")
	num2, err := readnum2.ReadString('\n')
	if err != nil {
		fmt.Println("Error", err)
	}

	operationentry := bufio.NewReader(os.Stdin)
	fmt.Println("What operation are we performing? [ + , - , * , / ]")
	operation, err := operationentry.ReadString('\n')
	if err != nil {
		fmt.Println("Error", err)
	}
	fmt.Println("Confirmed!")
	//return num1, operation, num2
	cleannum1 := strings.TrimSpace(num1)
	cleanoperation := strings.TrimSpace(operation)
	cleannum2 := strings.TrimSpace(num2)
	cleannum11, err := strconv.Atoi(cleannum1)
	if err != nil {
		fmt.Printf("Error converting string to int:%v", err)
		return
	}
	cleannum22, err := strconv.Atoi(cleannum2)
	if err != nil {
		fmt.Printf("Error converting string to int:%v", err)
		return
	}

	if cleanoperation == "+" {
		//addition
		ans := cleannum11 + cleannum22
		fmt.Printf("The answer is %v", ans)
	}
	if cleanoperation == "-" {
		//sub
		ans := cleannum11 - cleannum22
		fmt.Printf("The answer is %v.", ans)
	}
	if cleanoperation == "*" {
		//multi
		ans := cleannum11 * cleannum22
		fmt.Printf("The answer is %v.", ans)
	}
	if cleanoperation == "/" {
		ans := cleannum11 / cleannum22
		fmt.Printf("The answer is %v.", ans)
	}
}
