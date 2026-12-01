package main

import (
	"aoc26/problems"
	"fmt"
	"os"
	"strconv"
)

func main() {
	args := os.Args[1]
	num, err := strconv.Atoi(args)
	if err != nil {
		fmt.Println("conversion error", err)
		return
	}
	problems.RunProblem(num)
}
