package problems

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func init() {
	Register(1, problem1)
}

func problem1(filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Failed to read file", err)
	}

	nums := []int{}
	for _, str := range strings.Split(string(data), "\n") {
		num, err := strconv.Atoi(str)
		if err != nil {
			fmt.Println("Failed to parse int")
			return
		}
		nums = append(nums, num)
	}

	hist := make(map[int]int)
	for _, val := range nums {
		hist[val]++
	}

	sortedKeys := slices.SortedFunc(maps.Keys(hist), func(a, b int) int {
		return cmp.Compare(hist[b], hist[a])
	})

	sol := 1
	for _, val := range sortedKeys[0:3] {
		sol *= val
	}
	fmt.Println(sol)

	sol2 := 1
	for _, val := range sortedKeys[len(sortedKeys)-3 : len(sortedKeys)] {
		sol2 *= val
	}
	fmt.Println(sol2)

}
