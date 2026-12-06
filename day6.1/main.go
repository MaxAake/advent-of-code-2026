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
	var f, _ = os.Open("./input.txt")
	connected := map[string]map[string]bool{}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		processLine(line, connected)
    }
	remaining := map[string]bool{}

    for k := range connected {
		if(len(connected[k]) == 4) {
			remaining[k] = true
		}
    }

	for len(remaining) > 1 {
		toBeRemoved := map[string]bool{}
		for k := range remaining {
			removal := false
			for j := range connected[k] {
				if remaining[j] != true {
					removal = true
				}
			}
			if removal {
				toBeRemoved[k] = true
			}
    	}
		for removal := range toBeRemoved {
			delete(remaining, removal)
		}
	}
	fmt.Println(remaining)
	fmt.Println(time.Since((start)))


}

func processLine(line string, connected map[string]map[string]bool) {
	var part1 = strings.Split(line, "-")
	var part2 = strings.Split(part1[1], ",")
	for _, val := range part2 {
		if connected[part1[0]] == nil {
			connected[part1[0]] = map[string]bool{}
		}
		if connected[val] == nil {
			connected[val] = map[string]bool{}
		} 
		connected[part1[0]][val] = true
		connected[val][part1[0]] = true
	}
}