package problems

import (
	"fmt"
	"os"
)

func init() {
	Register(2, problem2)
}

func problem2(filePath string) {
	colors := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Failed to read file", err)
	}

	input := string(data)
	pos := 0
	total := 0

	for _, val := range input {
		dest := colors[val]
		if dest > pos {
			total += dest - pos
		} else {
			total += 6 - pos + dest
		}
		pos = dest
	}

	fmt.Println(total)

}
