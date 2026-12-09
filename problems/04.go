package problems

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func init() {
	Register(4, problem4)
}

func problem4(filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Failed to read file", err)
	}

	total := 0

	for _, input := range strings.Split(string(data), "\n") {
		total += shortestPatternLength(strings.Split(input, ""))
	}

	fmt.Println(total)

}

func shortestPatternLength(s []string) int {
	for pLen := 1; pLen < len(s); pLen++ {
		pattern := slices.Clone(s[:pLen])
		match := true
		for i := pLen; i < len(s); i += pLen {
			for j := range pLen {
				if i+j >= len(s) {
					break
				}
				if pattern[j] == "?" && s[i+j] != "?" {
					pattern[j] = s[i+j]
				}
				if s[i+j] != "?" && pattern[j] != s[i+j] {
					match = false
					break
				}
			}
			if !match {
				break
			}
		}
		if match {
			return pLen
		}
	}
	return len(s)
}
