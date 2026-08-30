package main

import (
	"flag"
	"strconv"
	"sync"
	"fmt"
)

type MyError string

func (m MyError) Error() string {
	return string(m)
}

const (
	ErrorArgs MyError = "not correct arguments"
	ErrorNumArgs MyError = "not correct number of arguments"
)

func Parsing() ([]int , error){
	flag.Parse()

	arguments := flag.Args()
	lenArg := len(arguments)

	if lenArg != 2 {
		return []int{}, ErrorNumArgs
	}

	var result  = []int{}

	for i := 0; i < lenArg; i++{
		value, err := strconv.Atoi(arguments[i])
		if err != nil || value <= 0{
			return []int{}, ErrorArgs
		}

		result = append(result, value)
	}

	if result[0] > result[1] {
		return []int{}, ErrorArgs
	}

	return result, nil
}

func generatorNumbers(wg *sync.WaitGroup, arguments []int) (<-chan int) {
	result := make(chan int)

	wg.Add(1)

	go func(){
		defer wg.Done()
		for i:= arguments[0]; i <= arguments[1]; i++{
			result <- i
		}
		close(result)
	}()

	return result
}

func squareGenerator(enter <-chan int, wg *sync.WaitGroup) (<-chan int) {
	result := make(chan int)
	wg.Add(1)

	go func(){
		defer wg.Done()
		for number := range enter{
			result <- number * number
		}
		close(result)
	}()

	return result
}

func main() {
	var wg sync.WaitGroup
	args, err := Parsing()

	if err != nil {
		fmt.Println(err)
		return
	}

	chanOne := generatorNumbers(&wg, args)
	chanTwo := squareGenerator(chanOne, &wg)

	for value := range chanTwo {
		fmt.Println(value)
	}

	wg.Wait()
}