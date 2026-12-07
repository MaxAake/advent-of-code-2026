package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	start := time.Now()
	var f, _ = os.Open("./input.txt")
	data := map[string][]string{}
	values := map[string][2]int{}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		processLine(line, data)
    }
	
	
	fmt.Println(getValue("SHOVEL", data, values))
	fmt.Println(time.Since(start))
}

func processLine(line string, data map[string][]string) {
	var split = strings.Split(line, " ")
	data[split[0]] = split[2:]
}

func getValue(key string, data map[string][]string, values map[string][2]int) [2]int {
	val, ok := values[key]
		// If the key exists
	if ok {
		return val
    	// Do something
	}
	var formula = data[key]
	if(formula[0] == "between") {
		var one = getValue(formula[1], data, values)
		var two = getValue(formula[3], data, values)
		var result = [2]int{(one[0] + two[0]) / 2, (one[1] + two[1]) / 2}
		values[key] = result
		return result
	} else if(formula[0] == "at") {
		var split = strings.Split(formula[1], ",")
		var x, _ = strconv.Atoi(split[0])
		var y, _ = strconv.Atoi(split[1])
		var result = [2]int{x,y}
		values[key] = result
		return result
	} else if(formula[1] == "from") {
		var split = strings.Split(formula[0], ",")
		var deltaX, _ = strconv.Atoi(split[0])
		var deltaY, _ = strconv.Atoi(split[1])
		var origin = getValue(formula[2], data, values)
		var result = [2]int{origin[0] + deltaX, origin[1] + deltaY}
		values[key] = result
		return result
	}
	panic(formula)
}
