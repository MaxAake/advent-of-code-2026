package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"
)


func main() {
	start := time.Now()
	var f, _ = os.Open("./input.txt")
	data := map[string][][]string{}
	values := map[string][2]int{}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		processLine(line, data)
    }
	
	var val [2]int
	for range(1000) {
		for key := range(data) {
			getValue(key, data, values, 0)
		}
	}
	val, _ = getValue("X", data, values, 0)
	print(len(values))
	fmt.Println(val)
	fmt.Println(time.Since(start))
}

func processLine(line string, data map[string][][]string) {
	var split = strings.Split(line, " ")
	var result = split[2:]
	appendResult(split[0], data, result)
	if(result[1] == "from") {
		appendResult(split[4], data, []string{split[2], split[3], split[0]})
	}
	if(result[1] == "between") {
		appendResult(split[5], data, []string{split[2] + "2", split[3], "", split[0]})
		appendResult(split[3], data, []string{split[2] + "2", split[5], "", split[0]})
	}
}

func getValue(key string, data map[string][][]string, values map[string][2]int, depth int) ([2]int, string) {
	if (depth > 100) {
		return [2]int{}, "limit reached"
	}
	val, ok := values[key]
		// If the key exists
	if ok {
		return val, ""
    	// Do something
	}
	formulas, ok := data[key]
	if ok {
		formula := formulas[rand.IntN(len(formulas))]
		if(formula[0] == "between") {
			var one [2]int
			var two [2]int
			if(rand.IntN(2) == 0) {
				var err string
				var err2 string
				one, err = getValue(formula[1], data, values, depth + 1)
				if err != "" {
					return [2]int{}, err
				}
				two, err2 = getValue(formula[3], data, values, depth + 1)
				if err2 != "" {
					return [2]int{}, err2
				}
			} else {
				var err string
				var err2 string
				two, err2 = getValue(formula[3], data, values, depth + 1)
				if err2 != "" {
					return [2]int{}, err2
				}
				one, err = getValue(formula[1], data, values, depth + 1)
				if err != "" {
					return [2]int{}, err
				}
			}
			var result = [2]int{(one[0] + two[0]) / 2, (one[1] + two[1]) / 2}
			values[key] = result
			return result, ""
		} else if(formula[0] == "between2") {
			var one [2]int
			var two [2]int
			if(rand.IntN(2) == 0) {
				var err string
				var err2 string
				one, err = getValue(formula[1], data, values, depth + 1)
				if err != "" {
					return [2]int{}, err
				}
				two, err2 = getValue(formula[3], data, values, depth + 1)
				if err2 != "" {
					return [2]int{}, err2
				}
			} else {
				var err string
				var err2 string
				two, err2 = getValue(formula[3], data, values, depth + 1)
				if err2 != "" {
					return [2]int{}, err2
				}
				one, err = getValue(formula[1], data, values, depth + 1)
				if err != "" {
					return [2]int{}, err
				}
			}
			var result = [2]int{ two[0] + two[0] - one[0], two[1] + two[1] - one[1]}
			values[key] = result
			return result, ""
		} else if(formula[0] == "at") {
			var split = strings.Split(formula[1], ",")
			var x, _ = strconv.Atoi(split[0])
			var y, _ = strconv.Atoi(split[1])
			var result = [2]int{x,y}
			values[key] = result
			return result, ""
		} else if(formula[1] == "from") {
			var split = strings.Split(formula[0], ",")
			var deltaX, _ = strconv.Atoi(split[0])
			var deltaY, _ = strconv.Atoi(split[1])
			var origin, err = getValue(formula[2], data, values, depth + 1)
			if err != "" {
				return [2]int{}, err
			}
			var result = [2]int{origin[0] + deltaX, origin[1] + deltaY}
			values[key] = result
			return result, ""
		}	
	}
	return [2]int{}, ""
}

func appendResult(key string, data map[string][][]string, newVal []string) {
	formulas, ok := data[key]
	if (ok) {
		data[key] = append(formulas, newVal)
	} else {
		data[key] = [][]string{newVal}
	}
}