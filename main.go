package main

import (
	"aoc26/problems"
	"fmt"
	"os"
	"strconv"
)

func main() {
	day := os.Args[1]
	filePath := os.Args[2]
	num, err := strconv.Atoi(day)
	if err != nil {
		fmt.Println("conversion error", err)
		return
	}
	problems.RunProblem(num, filePath)
}
