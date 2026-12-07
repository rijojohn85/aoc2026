package main

import (
	"fmt"
	"os"
)

var waypoints = map[rune]int{
	'r': 6,
	'o': 5,
	'y': 4,
	'g': 3,
	'b': 2,
	'v': 1,
}

var charCounts = make(map[rune]int)

var (
	distMap   = make(map[rune]map[rune]int)
	doneChars = make(map[rune]struct{})
)

func main() {
	chars := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	for char := range waypoints {
		tmap := make(map[rune]int)
		for c := range waypoints {
			tmap[c] = distanceBetweenPoints(char, c)
		}
		distMap[char] = tmap
	}
	input := os.Args[1]
	initalPosition := 'r'
	output := 0
	for _, c := range input {
		dist := distMap[initalPosition][c]
		output += dist
		initalPosition = c
	}
	fmt.Println(output)
	countLetter(input)
	fmt.Println("letterCounts", charCounts)
	distance := 0
	for _, c := range chars {
		count := charCounts[c]
		distance += (6 * count)
		doneChars[c] = struct{}{}

	}
}

func maxDistanceFromPoint(char rune) rune {
	d := distMap[char]
	var maxC rune
	var maxD int
	for k, v := range d {
		_, check := doneChars[k]
		if k == char || check {
			continue
		}
		if v > maxD {
			maxD = v
			maxC = k
		}
	}
	return maxC
}

func countLetter(input string) {
	for _, c := range input {
		charCounts[c]++
	}
}

func distanceBetweenPoints(a, b rune) int {
	pa := waypoints[a]
	pb := waypoints[b]
	diff := pa - pb
	if diff <= 0 {
		return 6 + diff
	}
	return diff
}
