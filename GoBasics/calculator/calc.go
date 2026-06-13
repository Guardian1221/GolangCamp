package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const Err = "invalid input\nTry again"

func Yadro(first, second float64, operation string) float64 {
	var result float64
	switch operation {
	case "+":
		result = first + second
	case "-":
		result = first - second
	case "*":
		result = first * second
	case "/":
		result = first / second
	}
	return result
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var fNumber string
	var first float64
	for {
		fmt.Println("Example: 111  20  3.14")
		if !scanner.Scan() {
			return
		}
		fNumber = scanner.Text()
		if strings.Contains(fNumber, " ") {
			fmt.Println(Err)
			continue
		}
		var err error
		first, err = strconv.ParseFloat(fNumber, 64)
		if err == nil {
			break
		}
		fmt.Println(Err)
	}

	var operation string
	for {
		fmt.Println("Operations: + - * /")
		if !scanner.Scan() {
			return
		}
		operation = scanner.Text()
		if strings.Contains(operation, " ") {
			fmt.Println(Err)
			continue
		}
		if operation == "+" || operation == "-" || operation == "*" || operation == "/" {
			break
		}
		fmt.Println(Err)
	}

	var sNumber string
	var second float64
	for {
		fmt.Println("Example: 111  20  3.14")
		if !scanner.Scan() {
			return
		}
		sNumber = scanner.Text()
		if strings.Contains(sNumber, " ") {
			fmt.Println(Err)
			continue
		}
		var err error
		second, err = strconv.ParseFloat(sNumber, 64)
		if err == nil {
			if operation == "/" && second == 0 {
				fmt.Println("invalid input: division by zero\nTry again")
				continue
			}
			break
		}
		fmt.Println(Err)
	}

	value := Yadro(first, second, operation)
	if operation == "/" {
		fmt.Printf("Result: %.3f\n", value)
	} else {
		fmt.Printf("Result: %f\n", value)
	}
}
