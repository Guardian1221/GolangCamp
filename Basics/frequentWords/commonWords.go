package main

import (
	"slices"
	"os"
	"bufio"
	"strings"
	"fmt"
)

func Handler(words []string, number int) []string {
	var dict = map[string]int{}
	var sortWords = []string{}
	var sortNumbers = []int{}

	for _, w := range words{
		dict[w]++
	}

	for key, value := range dict {
		sortWords = append(sortWords, key)
		sortNumbers = append(sortNumbers, value)
	}

	var sliceLength = len(sortWords)
	for i := 0; i < sliceLength-1; i++{
		var num int
		var word string
		for j := i; j < sliceLength; j++{
			if sortNumbers[i] < sortNumbers[j]{
				num = sortNumbers[j]
				sortNumbers[j] = sortNumbers[i]
				sortNumbers[i] = num

				word = sortWords[j]
				sortWords[j] = sortWords[i]
				sortWords[i] = word
			}

			if sortNumbers[i] == sortNumbers[j] && sortWords[i] > sortWords[j]{
				word = sortWords[i]
				sortWords[i] = sortWords[j]
				sortWords[j] = word 
			}
		}
	}
	
	result := slices.Clone(sortWords)

	var resultSize int = number
	if number > sliceLength {
		resultSize = sliceLength
	}

	return result[:resultSize]
}

func Entery(s string) string {
	return s
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	_ = scanner.Scan()
	str := scanner.Text()

	if str == ""{
		fmt.Println("")
	} else{
	var number int
	words := strings.Fields(str)
	_, err := fmt.Scan(&number)
		if err == nil{
			value := Handler(words, number)
			for i := 0; i < len(value); i++ {
				if i < len(value) -1{
					fmt.Printf("%s ", value[i])
				}else{
					fmt.Println(value[i])
				}
			}
		} else{
			fmt.Println("expected number int")
		}
	}
}