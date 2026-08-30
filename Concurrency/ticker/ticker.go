package main

import(
	"flag"
	"strconv"
	"os"
	"os/signal"
	"syscall"
	"time"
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

func parser() (uint, error) {
	flag.Parse()

	arguments := flag.Args()

	if len(arguments) != 1 {
		return 0, ErrorNumArgs
	}

	result, err := strconv.ParseUint(arguments[0], 10, 0)

	if err != nil {
		return 0, ErrorArgs
	}

	return uint(result), nil
}

func main(){
	tickerStep, err := parser()

	if err != nil{
		fmt.Println(err)
		return
	}

	entryPoint := time.Duration(0)
	chama := make(chan os.Signal, 1)


	signal.Notify(chama, syscall.SIGINT, syscall.SIGTERM)

	go func(step uint, entryPoint time.Duration){
		i := 0
		for{
			time.Sleep(time.Duration(step) * time.Second)
			i++
			entryPoint += time.Duration(step)
			fmt.Printf("Tick %d since %v\n", i, entryPoint)
		}
	}(tickerStep, entryPoint)

	<-chama
	fmt.Println("Termination")
}