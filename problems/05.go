package problems

import (
	"fmt"
	"maps"
	"os"
	"strconv"
	"strings"
)

func init() {
	Register(5, problem5)
}

func problem5(filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("failed to read file", err)
	}

	buttons := strings.Split(string(data), " ")

	for i := range buttons {
		buttons[i] = buttons[i][1 : len(buttons[i])-1]
	}

	set := make(map[int]struct{})
	for _, b1 := range buttons {
		val := pressButton(b1, 0)
		set[val] = struct{}{}
		for _, b2 := range buttons {
			val2 := pressButton(b2, val)
			set[val2] = struct{}{}
			for _, b3 := range buttons {
				val3 := pressButton(b3, val2)
				set[val3] = struct{}{}
			}
		}
	}

	sum := 0
	for val := range maps.Keys(set) {
		sum += val
	}
	fmt.Println(sum)

	stack := []int{}
	visited := make(map[int]struct{})

	stack = append(stack, 0)

	for len(stack) > 0 {
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		_, exisits := visited[curr]
		if exisits {
			continue
		}
		visited[curr] = struct{}{}

		for _, button := range buttons {
			next := pressButton(button, curr)
			if len(strconv.Itoa(next)) > 4 {
				continue
			}
			stack = append(stack, next)
		}
	}

	part2 := 0
	for val := range maps.Keys(visited) {
		part2 += val
	}

	fmt.Println(part2)
}

func pressButton(button string, startVal int) int {
	if button == "oct" {
		place := 1
		ret := 0
		for startVal > 0 {
			ret = ret + (startVal%8)*place
			startVal /= 8
			place *= 10
		}
		return ret
	} else if button == "bksp" {
		if len(strconv.Itoa(startVal)) == 1 {
			return 0
		}
		retStr := strconv.Itoa(startVal)
		ret, err := strconv.Atoi(retStr[:len(retStr)-1])
		if err != nil {
			panic(err)
		}
		return ret
	} else if button[0] == '*' {
		mult, err := strconv.Atoi(button[1:])
		if err != nil {
			panic(err)
		}
		return startVal * mult
	} else if button[0] == '/' {
		div, err := strconv.Atoi(button[1:])
		if err != nil {
			panic(err)
		}
		return startVal / div
	} else if len(button) == 1 {
		digit, err := strconv.Atoi(button)
		if err != nil {
			panic(err)
		}
		return startVal*10 + digit
	} else {
		target := button[0:1]
		replacement := button[3:]
		retStr := strings.ReplaceAll(strconv.Itoa(startVal), target, replacement)
		ret, err := strconv.Atoi(retStr)
		if err != nil {
			panic(err)
		}
		return ret
	}
}
