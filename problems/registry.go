package problems

import (
	"fmt"
)

var probs = map[int]func(string){}

func Register(n int, prob func(string)) {
	probs[n] = prob
}

func RunProblem(i int, filepath string) {
	prob, ok := probs[i]
	if !ok {
		fmt.Println("Problem not found")
		return
	}
	prob(filepath)
}
