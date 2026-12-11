package problems

import (
	"fmt"
	"maps"
	"math"
	"os"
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
	visited := make(map[string]struct{})
	for v := range maps.Keys(graph) {
		if len(graph[v]) <= 3 {
			visited[v] = struct{}{}
		}
	}

	for range width/2 - 1 {
		rung := make(map[string]struct{})
		for v := range maps.Keys(graph) {
			_, exists := visited[v]
			if !exists {
				count := 0
				for _, w := range graph[v] {
					_, exists := visited[w]
					if exists {
						count++
					}
				}
				if count > 0 && count < 3 {
					rung[v] = struct{}{}
				}
			}
		}
		for v := range maps.Keys(rung) {
			visited[v] = struct{}{}
		}
	}

	for v := range maps.Keys(graph) {
		_, exists := visited[v]
		if !exists {
			fmt.Println(v)
			return
		}
	}

}
