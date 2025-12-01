package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	var result = part1()
	fmt.Println(result)
}

func part1() int {
	visitCount := [100]int{}

	for i := 0; i < 100; i++ {
		visitCount[i] = 0
	}

	file, err := os.Open("./input/day1.txt")
	if err != nil {
		fmt.Println("Error reading file", err)
		return 0
	}

	scanner := bufio.NewScanner(file)
	curr := 50
	visitCount[50]++

	for scanner.Scan() {
		line := scanner.Text()
		direction := line[0]
		step, _ := strconv.Atoi(line[1:])
		step = step % 100
		if direction == 'L' {
			step *= -1
		}

		newPos := curr + step
		if newPos >= 0 && newPos < 100 {
			curr = newPos
			visitCount[curr]++
		} else if newPos >= 100 {
			newPos = (newPos % 100)
			curr = newPos
			visitCount[curr]++
		} else {
			lol := 100 - (-1 * newPos)
			curr = lol
			visitCount[curr]++
		}
	}

	return visitCount[0]
}
