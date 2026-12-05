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
	possible := map[string]bool {"0": true}
	tried := map[string]bool {}

	scanner := bufio.NewScanner(f)
	scanner.Scan()
	line := scanner.Text()
	commands := getCommands(line)
	new := true
	for new == true {
		new = false
		keys := make([]string, 0, len(possible))
    	for k := range possible {
			if(tried[k] != true) {
				keys = append(keys, k)
				tried[k] = true
				new = true
			}
    	}
		possible = getNewValues(keys, possible, commands)
	}
	total := 0
	for val := range(possible) {
		new, _ := strconv.Atoi(val)
		total += new
	}
	fmt.Println(total)
	fmt.Println(time.Since(start))
}


func getCommands(line string) []string {
	return strings.Split(line, " ")
}

func getNewValues(inital []string, possible map[string]bool, commands []string) map[string]bool {
	for _, val := range(inital) {
		for _, j := range(commands) {
			possible[doCommand(j, val)] = true
		}
	}
	return possible
}

func doCommand(command string, value string) string {
	var new string
	if (command == "[oct]") {
		new = oct(value)
	} else if (command == "[bksp]") {
		new = bksp(value)
	} else if (len(command) == 3) {
		new = input(value, command[1])
	} else if (len(command) == 6) {
		new = replace(value, command[1], command[4])
	} else if (len(command) == 4) {
		switch command[1] {
		case '*':
			new = mult(value, command[2])
		case '/':
			new = div(value, command[2])
		}
	}
	if(len(new) > 4) {
		return value
	}
	return new
}

func oct(value string) string {
	integer, _ := strconv.Atoi(value)
	oct_value := fmt.Sprintf("%o", integer)
	return oct_value
}

func bksp(value string) string {
	if(len(value) < 2) {
		return "0"
	}
	return value[:1]
}
func input(value string, char byte) string {
	if(value == "0") {
		return string(char)
	}
	return value + string(char)
}

func replace(value string, a byte, b byte) string {
	arr := []rune(value)
	for i, val := range(arr) {
		if(val == rune(a)) {
			arr[i] = rune(b)
		}
	}
	return string(arr)
}

func mult(value string, a byte) string {
	origin, _ := strconv.Atoi(value)
	factor, _ := strconv.Atoi(string(a))
	return strconv.FormatInt(int64(origin * factor), 10)
}

func div(value string, a byte) string {
	origin, _ := strconv.Atoi(value)
	divisor, _ := strconv.Atoi(string(a))
	return strconv.FormatInt(int64(origin / divisor), 10)
}