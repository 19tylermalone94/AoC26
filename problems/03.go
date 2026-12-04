package problems

import (
	"fmt"
	"os"
	"strings"
)

func init() {
	Register(3, problem3)
}

func problem3(filePath string) {
	data, err := os.ReadFile(filePath)

	if err != nil {
		fmt.Println("Failed to read file", err)
		return
	}

	trees := make(map[pt]bool)
	for i, line := range strings.Split(string(data), "\n") {
		for j, cell := range strings.Split(line, "") {
			if cell == "#" {
				trees[pt{i, j}] = true
			}
		}
	}

	part1, part2 := 0, 0
	for a := range trees {
		for b := range trees {
			di, dj := b.i-a.i, b.j-a.j
			if di < 0 || dj <= 0 {
				continue
			}
			ri, rj := dj, -di
			if trees[pt{a.i + ri, a.j + rj}] && trees[pt{b.i + ri, b.j + rj}] {
				part2++
				if di == 0 {
					part1++
				}
			}
		}
	}
	fmt.Println(part1, part2)

}
