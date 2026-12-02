package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"time"
)

func main() {
	start := time.Now()
	var m map[string]int = make(map[string]int)
	var f, _ = os.Open("./input.txt")
	
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		m[line] = m[line] + 1
    }
	fmt.Println(time.Since(start))
	keys := make([]string, 0, len(m))
    for k := range m {
        keys = append(keys, k)
    }
	fmt.Println(time.Since(start))
	slices.SortFunc(keys, func(a, b string) int {
		return m[b] - m[a]
	})
	fmt.Println(time.Since(start))
	var one, _ = strconv.Atoi(keys[0])
	var two, _ = strconv.Atoi(keys[1])
	var three, _ = strconv.Atoi(keys[2])
	var top = one * two * three
	
	var len = len(keys)
	var eno, _ = strconv.Atoi(keys[len-1])
	var owt, _ = strconv.Atoi(keys[len-2])
	var eerht, _ = strconv.Atoi(keys[len-3])
	
	var bottom = eno * owt * eerht
	fmt.Println(time.Since(start))

	fmt.Println(top)
	fmt.Println(bottom)
}