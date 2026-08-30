package main

import (
	"flag"
	"strconv"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
	"slices"
)

type SortStruct struct {
	number int
	sleepTime time.Duration
}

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

	return result, nil
}


func Yadro(arguments []int) []SortStruct {
	var wg sync.WaitGroup
	result := make([]SortStruct, arguments[0])

	wg.Add(arguments[0])

	for i := 0; i < arguments[0]; i++ {
		snoopy := rand.IntN(arguments[len(arguments) - 1])
		slt := time.Duration(snoopy) * time.Millisecond
		
		go func(drt time.Duration){
			defer wg.Done()

			time.Sleep(slt)

			result[i] = SortStruct{number: i, sleepTime: drt}
		}(slt)
	}

	wg.Wait()
	
	return result
}

func main() {
	massive, err := Parsing()

	if err != nil {
		fmt.Println(err)
		return
	}

	result := Yadro(massive)

	slices.SortFunc(result, func(a, b SortStruct) int{
		var result int
		if a.sleepTime > b.sleepTime {
			result = -1
		} else if a.sleepTime < b.sleepTime{
			result = 1
		}else if a.sleepTime == b.sleepTime{
			result = 0
		}

		return result
	})

	fmt.Println(result)
}