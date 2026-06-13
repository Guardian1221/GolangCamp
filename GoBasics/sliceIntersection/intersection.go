package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func Intersection(source, comparabl []int) []int{
	var result = []int{}
	var dict = map[int]int{}
	var sortNumbers = []int{}

	for numbers := range source {
		dict[numbers]++
	}

	for key := range dict{
		sortNumbers = append(sortNumbers, key)
	}

	for i := 0; i < len(sortNumbers); i++{
		for j :=0; j < len(comparabl); j++{
			if source[i] == comparabl[j]{
				result = append(result, source[i])
				break;
			}
		}
	}
	return result
}

func Parse(r io.Reader) ([]int, error){
	var sliceStr = []string{}
	var result = []int{}
	scanner := bufio.NewScanner(os.Stdin)
	_ = scanner.Scan()
	if scanner.Text() == ""{
		return []int{}, errors.New("Empty intersection")
	}
	sliceStr = strings.Fields(scanner.Text())
	for i := 0; i < len(sliceStr); i++{
		value, err := strconv.Atoi(sliceStr[i])
		if err != nil {
			return []int{}, errors.New("Invalid input")
		}
		result = append(result, value)
	}
	return result, nil
}

func main() {
	firstSlice, err := Parse(os.Stdin)
	if err == nil {
		secondSlice, errs := Parse(os.Stdin)
		if errs == nil {
			res := Intersection(firstSlice, secondSlice)
			for i := 0; i < len(res); i++{
				if i < len(res) -1{
					fmt.Printf("%d ", res[i])
				}else{
					fmt.Println(res[i])
				}
			}
		} else{
			fmt.Println(errs)
		}	
	}else{
		fmt.Println(err)
	}
}