package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func main() {
	start := time.Now()
	var total int
	var lines [141]string
	var f, _ = os.Open("./input.txt")
	
	scanner := bufio.NewScanner(f)
	for k := 0; k < 141; k++ {
		scanner.Scan()
		line := scanner.Text()
		lines[k] = line
    }
	for i := 0; i <= 141; i++ {
		var topPositions [141]int
		var topFound int
		for j := 0; j < (141 - i); j++ {
			if(lines[j][i+j] == '#') {
				topPositions[topFound] = j
				topFound += 1
			}
		}
		if(i != 0) {
			var botPositions [141]int
			var botFound int
			for j := 0; j < (141 - i); j++ {
				if(lines[i+j][j] == '#') {
					botPositions[botFound] = j
					botFound += 1
				}
			}
			for l := 1; l < botFound; l++ {
				for p := 1; p <= l; p ++ {
					if(checkCorners(botPositions[l-p], botPositions[l], 0, i, lines)) {
						total++
					}
				}
			}
		}
		for l := 1; l < topFound; l++ {
			for p := 1; p <= l; p ++ {
				if(checkCorners(topPositions[l-p], topPositions[l], i, 0, lines)) {
					total++
				}
			}
		}
	}
	fmt.Println(time.Since(start))
	fmt.Println(total)
}

func checkCorners(top int, bot int, topbias int, botbias int, lines [141]string) bool {
	if(lines[botbias+top][topbias+bot] == '#' && lines[botbias+bot][topbias+top] == '#') {
		return true
	}
	return false
}