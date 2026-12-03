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
	for i := 0; i < 141; i++ {
		for j := 0; j < 141; j++ {
			if(lines[i][j] == '#') {
				total += findCorners(lines, i, j)
			}
		}
	}
	fmt.Println(time.Since(start))
	fmt.Println(total)
}

func findCorners(lines[141]string, row int, col int) int {
	var num int
	for i := row; i < 141; i++ {
		var rowdif = i - row
		for j := col + 1; j < 141; j++ {
			var coldif = j - col
			if(lines[i][j] == '#' && col - rowdif >= 0 && row + coldif < 141) {
				if(lines[row + coldif][col - rowdif] == '#' && row + coldif + rowdif < 141 && col + coldif - rowdif < 141) {
					if(lines[row + coldif + rowdif][col + coldif - rowdif] == '#') {
						num++
					}
				}
			}
		}
	}
	return num
}