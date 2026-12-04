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

	lines := strings.Split(string(data), "\n")
	grid := make([][]string, len(lines))
	for i := range grid {
		grid[i] = []string(strings.Split(lines[i], ""))
	}

	count := 0

	// for i := range grid {
	// 	for j := range grid[i] {
	// 		if grid[i][j] == "#" {
	// 			for k := 2; k < min(len(grid), len(grid[i])); k++ {
	// 				if i+k >= len(grid) || j+k >= len(grid[0]) {
	// 					break
	// 				}
	// 				if grid[i+k][j] == "#" && grid[i][j+k] == "#" && grid[i+k][j+k] == "#" {
	// 					count++
	// 				}
	// 			}
	// 		}
	// 	}
	// }
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == "#" {
				for k := 1; k < min(len(grid), len(grid[i])); k++ {
					for r := -k; r < k; r++ {
						tri := i + r
						trj := j + k
						bri := i + k + r
						brj := j + k - r
						bli := i + k
						blj := j - r

						if tri >= len(grid) || tri < 0 || trj >= len(grid[0]) || trj < 0 || bri >= len(grid) || bri < 0 || brj >= len(grid[0]) || brj < 0 || bli >= len(grid) || brj < 0 || blj >= len(grid[0]) || blj < 0 {
							continue
						}
						if grid[tri][trj] == "#" && grid[bri][brj] == "#" && grid[bli][blj] == "#" {
							count++
						}
					}
				}
			}
		}
	}
	fmt.Println(count)

}
