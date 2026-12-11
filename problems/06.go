package problems

import (
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
)

func init() {
	Register(6, problem6)
}

func problem6(filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	graph := make(map[string][]string)
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.Split(line, "-")
		v := parts[0]
		others := strings.Split(parts[1], ",")
		for _, w := range others {
			_, existsv := graph[v]
			if !existsv {
				graph[v] = []string{w}
			} else {
				graph[v] = append(graph[v], w)
			}

			_, existsw := graph[w]
			if !existsw {
				graph[w] = []string{v}
			} else {
				graph[w] = append(graph[w], v)
			}

		}
	}

	width := int(math.Sqrt(float64(len(graph))))
	grid := make([][]string, width)
	for i := range width {
		grid[i] = make([]string, width)
	}
	corner := ""
	for v := range maps.Keys(graph) {
		if len(graph[v]) == 2 {
			corner = v
			break
		}
	}

	visited := make(map[string]struct{})
	curr := corner
	prev := ""
	grid[0][0] = corner
	visited[corner] = struct{}{}
	for i := 1; i < width; i++ {
		for _, next := range graph[curr] {
			if (len(graph[next]) == 3) && next != prev {
				grid[0][i] = next
				visited[next] = struct{}{}
				prev = curr
				curr = next
				break
			}
		}
	}
	for _, w := range graph[curr] {
		if len(graph[w]) == 2 && w != grid[0][0] {
			grid[0][width-1] = w
			visited[w] = struct{}{}
			break
		}
	}

	for i := range width - 1 {
		for j := range width {
			for v := range maps.Keys(graph) {
				_, exists := visited[v]
				if !exists && slices.Index(graph[grid[i][j]], v) != -1 {
					grid[i+1][j] = v
					visited[v] = struct{}{}
					break
				}
			}
		}
	}
	// for _, row := range grid {
	// 	fmt.Println(row)
	// }

	ai, aj := 47, 30
	bi, bj := 29, 59
	ci, cj := 56, 35

	for range 4 {
		dabi, dabj := bi-ai, bj-aj
		daci, dacj := ci-ai, cj-aj
		dbci, dbcj := ci-bi, cj-bj
		if checkOrientation(grid, width, dabi, dabj, daci, dacj, dbci, dbcj) {
			break
		}
		transpose(grid, width)
		dabi, dabj = bi-ai, bj-aj
		daci, dacj = ci-ai, cj-aj
		dbci, dbcj = ci-bi, cj-bj
		if checkOrientation(grid, width, dabi, dabj, daci, dacj, dbci, dbcj) {
			break
		}
		flip(grid, width)
	}

	xi, xj := -1, -1
	ti, tj := -1, -1
	for i := range width {
		for j := range width {
			if grid[i][j] == "1" {
				xi, xj = i, j
			}
			if grid[i][j] == "2026" {
				ti, tj = i, j
			}
		}
	}

	di, dj := ai-xi, aj-xj

	fmt.Println(grid[width/2][width/2], ti+di, tj+dj)

}

func transpose(grid [][]string, n int) {
	for i := range n {
		for j := range n {
			temp := grid[i][j]
			grid[i][j] = grid[j][i]
			grid[j][i] = temp
		}
	}
}

func flip(grid [][]string, n int) {
	for i := range n {
		for j := range n {
			temp := grid[i][j]
			grid[i][j] = grid[n-i-1][j]
			grid[n-i-1][j] = temp
		}
	}
}

func checkOrientation(grid [][]string, n, dabi, dabj, daci, dacj, dbci, dbcj int) bool {
	xi, xj := -1, -1
	yi, yj := -1, -1
	zi, zj := -1, -1
	for i := range n {
		for j := range n {
			if grid[i][j] == "1" {
				xi, xj = i, j
			}
			if grid[i][j] == "2" {
				yi, yj = i, j
			}
			if grid[i][j] == "3" {
				zi, zj = i, j
			}
		}
	}
	dxyi, dxyj := yi-xi, yj-xj
	dxzi, dxzj := zi-xi, zj-xj
	dyzi, dyzj := zi-yi, zj-yj

	return dxyi == dabi && dxyj == dabj && dxzi == daci && dxzj == dacj && dyzi == dbci && dyzj == dbcj

}
