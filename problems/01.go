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

	fmt.Println(product(sortedKeys[:3]))
	fmt.Println(product(sortedKeys[len(sortedKeys)-3:]))

}

func product(nums []int) int {
	p := 1
	for _, val := range nums {
		p *= val
	}

	return p
}
