package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	var input []int

	for s := bufio.NewScanner(os.Stdin); s.Scan(); {
		n, _ := strconv.Atoi(s.Text())
		input = append(input, n)
	}

	fmt.Printf("Part 1: %d\n", part1(input))
	fmt.Printf("Part 2: %d\n", part2(input))
}

func part1(input []int) int {
	freq := make(map[int]int)

	for _, n := range input {
		freq[n]++
	}

	keys := slices.Collect(maps.Keys(freq))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(freq[b], freq[a])
	})

	sum := 1

	for _, n := range keys[:min(3, len(keys))] {
		sum *= n
	}

	return sum
}

func part2(input []int) int {
	freq := make(map[int]int)

	for _, n := range input {
		freq[n]++
	}

	keys := slices.Collect(maps.Keys(freq))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(freq[a], freq[b])
	})

	sum := 1

	for _, n := range keys[:min(3, len(input))] {
		sum *= n
	}

	return sum
}
