package main

import (
	"bufio"
	"fmt"
	"math"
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
	// create sqrt(len(connected) grid)
	sideLength := int(math.Sqrt(float64(len(connected))))
	fmt.Println(sideLength)
	grid := make([][]string, sideLength)
	for i := range grid {
    	grid[i] = make([]string, sideLength)
	}

	// find a corner (2 connections)
	var point string
    for k := range connected {
		if(len(connected[k]) == 2) {
			point = k
			break
		}
    }
	// set in top left and remove from connected (and the list of its connecteds connected)
	var direction = "r"
	var nextpos = [2]int{0, 0}
	var coords = map[string][2]int{}
	var prevLen = 0
	var corner = false
	var forbidden map[string]bool

	
	// going around the ring like snake, pick a connected point that has 2 or fewer remaining connections, place and remove it from list
	for len(connected) > 0 {
		if(len(connected) == prevLen) {
			//debugging
			for _, line := range grid {
				fmt.Println(line)
			}
			fmt.Println(nextpos)
			fmt.Println(len(connected))
			fmt.Println(time.Since((start)))
			panic("A")
		}
		prevLen = len(connected)
		nextpos, direction = placeAndGetNext(point, grid, nextpos, direction, coords)
		corner = NextIsCorner(grid, nextpos, direction)
		var possible map[string]bool
		point, possible = removeAndGetNext(point, connected, corner, forbidden)
		if corner {
			forbidden = possible
		}
	}
	// this should produce a correct grid
	for _, line := range grid {
		fmt.Println(line)
	}
	fmt.Print("coords of 1: ")
	fmt.Println(coords["1"])
	fmt.Print("coords of 2: ")
	fmt.Println(coords["2"])
	fmt.Print("coords of 3: ")
	fmt.Println(coords["3"])
	fmt.Print("coords of 2026: ")
	fmt.Println(coords["2026"])
	trueCoords := [2]int{0,0}
	if (coords["1"][1] - coords["2"][1] == 18) {
		trueCoords[0] = coords["2026"][1] + 47 - coords["1"][1]
	} else if (coords["1"][0] - coords["2"][0] == 18) {
		trueCoords[0] = coords["2026"][0] + 47 - coords["1"][0]
	} else if (coords["1"][1] - coords["2"][1] == -18) {
		trueCoords[0] = coords["1"][1] - coords["2026"][0] + 47
	} else if (coords["1"][0] - coords["2"][0] == -18) {
		trueCoords[0] = coords["1"][0] - coords["2026"][0] + 47
	}
	if (coords["1"][1] - coords["2"][1] == -29) {
		trueCoords[1] = coords["2026"][1] + 30 - coords["1"][1]
	} else if (coords["1"][0] - coords["2"][0] == -29) {
		trueCoords[1] = coords["2026"][0] + 30 - coords["1"][0]
	} else if (coords["1"][1] - coords["2"][1] == 29) {
		trueCoords[1] = coords["1"][1] - coords["2026"][0] + 30
	} else if (coords["1"][0] - coords["2"][0] == 29) {
		trueCoords[1] = coords["1"][0] - coords["2026"][0] + 30
	}
	fmt.Println(trueCoords)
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

func removeAndGetNext(point string, connected map[string]map[string]bool, corner bool, forbidden map[string]bool) (string, map[string]bool) {
	var nextPoint string
	var compareTo = 4
	var possible = connected[point]
	if(corner) {
		compareTo -= 1
	}
	for val := range connected[point] {
		if(len(connected[val]) < compareTo && forbidden[val] != true) {
			nextPoint = val
		}
		delete(connected[val], point)
	}
	delete(connected, point)
	return nextPoint, possible
}

func placeAndGetNext(point string, grid [][]string, pos [2]int, direction string, coords map[string][2]int) ([2]int, string) {
	grid[pos[0]][pos[1]] = point
	coords[point] = pos
	switch direction {
	case "r":
		if(pos[1]+1 < len(grid) && grid[pos[0]][pos[1]+1] == "") {
			return [2]int{pos[0], pos[1]+1}, "r"
		} else {
			return [2]int{pos[0]+1, pos[1]}, "d"
		}
	case "d":
		if(pos[0]+1 < len(grid) && grid[pos[0]+1][pos[1]] == "") {
			return [2]int{pos[0]+1, pos[1]}, "d"
		} else {
			return [2]int{pos[0], pos[1]-1}, "l"
		}
	case "l":
		if(pos[1]-1 > -1 && grid[pos[0]][pos[1]-1] == "") {
			return [2]int{pos[0], pos[1]-1}, "l"
		} else {
			return [2]int{pos[0]-1, pos[1]}, "u"
		}
	case "u":
		if(grid[pos[0]-1][pos[1]] == "") {
			return [2]int{pos[0]-1, pos[1]}, "u"
		} else {
			return [2]int{pos[0], pos[1]+1}, "r"
		}
	}
	panic("something went wrong")
}

func NextIsCorner(grid [][]string, pos [2]int, direction string,) bool {
	switch direction {
	case "r":
		if(pos[1]+1 < len(grid) && grid[pos[0]][pos[1]+1] == "") {
			return false
		} else {
			return true
		}
	case "d":
		if(pos[0]+1 < len(grid) && grid[pos[0]+1][pos[1]] == "") {
			return false
		} else {
			return true
		}
	case "l":
		if(pos[1]-1 > -1 && grid[pos[0]][pos[1]-1] == "") {
			return false
		} else {
			return true
		}
	case "u":
		if(grid[pos[0]-1][pos[1]] == "") {
			return false
		} else {
			return true
		}
	}
	panic("something went wrong")
}