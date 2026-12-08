package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"time"
)


func main() {
	start := time.Now()
	var f, _ = os.Open("./input.txt")

	scanner := bufio.NewScanner(f)
	scanner.Scan()
	seed := []rune(scanner.Text()[6:])
	scanner.Scan()
	startingPoint, _ := strconv.Atoi(scanner.Text()[16:])
	scanner.Scan()
	length, _ := strconv.Atoi(scanner.Text()[17:])
	var result = toLength(seed, length + startingPoint, 1)
	fmt.Println(string(result))
	fmt.Println(string(result[startingPoint -1:startingPoint + length-1]))
	fmt.Println(time.Since(start))
}

func toLength(seed []rune, length int, interation int) []rune{
	if(len(seed) >= length) {
		return seed
	} else {
		return toLength(append(seed, reverse(seed[interation-1:interation *2-1])...), length, interation +1)
	}
}

func reverse(s []rune) []rune {
    runes := make([]rune, len(s))
    for i := 0; i < len(runes); i = i+1 {
        runes[i]  =rune(s[len(runes) -1 -i])
    }
    return runes
}