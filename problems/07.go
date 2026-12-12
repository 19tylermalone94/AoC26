package problems

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func init() {
	Register(7, problem7)
}

func problem7(filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	graph := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.Split(line, " is ")
		graph[parts[0]] = parts[1]
	}

	fmt.Println(resolve("QHTF", graph))
}

func resolve(key string, graph map[string]string) pt {
	data, exists := graph[key]
	if !exists {
		fmt.Println("ASS")
		return pt{}
	}
	if strings.Contains(data, "at") {
		numstr := strings.Split(strings.Replace(data, "at ", "", 1), ",")
		i, err1 := strconv.Atoi(numstr[0])
		j, err2 := strconv.Atoi(numstr[1])
		if err1 != nil || err2 != nil {
			panic(err1)
		}
		return pt{i, j}
	} else if strings.Contains(data, "from") {
		parts := strings.Split(data, " from ")
		rel := parts[1]
		relpoint := resolve(rel, graph)
		deltastr := strings.Split(parts[0], ",")
		di, err1 := strconv.Atoi(deltastr[0])
		dj, err2 := strconv.Atoi(deltastr[1])
		if err1 != nil || err2 != nil {
			panic(err1)
		}
		return pt{relpoint.i + di, relpoint.j + dj}
	} else if strings.Contains(data, "between") {
		ab := strings.Split(strings.Replace(data, "between ", "", 1), " and ")
		a := resolve(ab[0], graph)
		b := resolve(ab[1], graph)
		return pt{(b.i + a.i) / 2, (b.j + a.j) / 2}
	}
	return pt{}
}
