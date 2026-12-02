package main

import (
	"fmt"
	"os"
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
    var input = os.Getenv("INPUT")
	fmt.Println(input)
	curr := 0
	for _, char := range input {
		next := mapping[char]
		if(next == curr) {
			total += 6
		} else if (next > curr){
			total += (next - curr)
		} else {
			total += (6 + next - curr)
		}
		curr = next
	}
	fmt.Println(total)
}