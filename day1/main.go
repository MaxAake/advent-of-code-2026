package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func main() {
	var m map[string]int = make(map[string]int)
	var f, _ = os.Open("./input.txt")
	
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
		m[line] = m[line] + 1
    }
	keys := make([]string, 0, len(m))
    for k := range m {
        keys = append(keys, k)
    }
	slices.SortFunc(keys, func(a, b string) int {
		return m[b] - m[a]
	})
	var one, _ = strconv.Atoi(keys[0])
	var two, _ = strconv.Atoi(keys[1])
	var three, _ = strconv.Atoi(keys[2])
	var result = one * two * three

	fmt.Println(result)
}