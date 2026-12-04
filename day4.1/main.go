package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	start := time.Now()
	var total int
	var lines [4030]string
	var f, _ = os.Open("./input.txt")
	
	scanner := bufio.NewScanner(f)
	for k := 0; k < 4030; k++ {
		scanner.Scan()
		line := scanner.Text()
		lines[k] = line
    }
	for _, line := range lines {
		total += getMinLength(line)
	}
	fmt.Println(time.Since(start))
	fmt.Println(total)
}

func getMinLength(line string) int {
	for i := 1; i <= len(line); i++ {
		var try = []rune(strings.Repeat("?", i))
		var works = true
		for j := 0; j < len(line); j++ {
			if (line[j] != '?') {
				if(try[j%i] == '?') {
					try[j%i] = rune(line[j])
				} else if (try[j%i] !=  rune(line [j])) {
					works = false
					break
				}
			}
		}
		if works {
			return i
		}
	}
	panic(line)
}