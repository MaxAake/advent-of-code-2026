package main

import (
	"fmt"
	"os"
	"slices"
)

func main() {
	var total = 0
	mapping := map[rune]int{
    	'r': 0,
    	'o': 1,
    	'y': 2,
    	'g': 3,
    	'b': 4,
    	'v': 5,
	}
	var m map[rune]int = make(map[rune]int)

    var input = os.Getenv("INPUT")
	fmt.Println(input)
	curr := 0
	for _, char := range input {
		m[char] += 1
	}
	keys := make([]rune, 0, len(m))
    for k := range m {
        keys = append(keys, k)
    }
	for k := 0; k < len(m); k++ {
		slices.SortFunc(keys, func(a, b rune) int {
			return compare(mapping[b], curr) - compare(mapping[a], curr)
		})
		total += compare(mapping[keys[0]], curr) + ((m[keys[0]] - 1) * 6)
		curr = mapping[keys[0]]
		keys = keys[1:] 
    }
	fmt.Println(total)
}

func compare(a int, b int) int {
	if(a == b) {
		return 6
	} else if (a > b){
		return a - b
	} else {
		return 6 + a - b
	}
}