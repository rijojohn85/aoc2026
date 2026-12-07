package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func main() {
	var input []int
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			break
		}
		n, _ := strconv.Atoi(line)
		input = append(input, n)
	}
	if scanner.Err() != nil {
		fmt.Println("ERROR", scanner.Err())
	}
	fmt.Println("top3:", top3(input))
	fmt.Println("bottom3:", bottom3(input))
}

type pair struct {
	num, count int
}

func bottom3(nums []int) int {
	counts := make(map[int]int)

	for _, n := range nums {
		counts[n]++
	}
	pairs := make([]pair, 0, len(counts))

	for n, c := range counts {
		pairs = append(pairs, pair{num: n, count: c})
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		return cmp.Or(cmp.Compare(a.count, b.count), cmp.Compare(a.num, b.num))
	})

	return pairs[0].num * pairs[1].num * pairs[2].num
}

func top3(nums []int) int {
	counts := make(map[int]int)

	for _, n := range nums {
		counts[n]++
	}
	pairs := make([]pair, 0, len(counts))

	for n, c := range counts {
		pairs = append(pairs, pair{num: n, count: c})
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(b.num, a.num))
	})

	return pairs[0].num * pairs[1].num * pairs[2].num
}
