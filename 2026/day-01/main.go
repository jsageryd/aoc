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

	for s := bufio.NewScanner(os.Stdin); s.Scan(); {
		n, _ := strconv.Atoi(s.Text())
		input = append(input, n)
	}

	fmt.Printf("Part 1: %d\n", part1(input))
	fmt.Printf("Part 2: %d\n", part2(input))
}

func part1(input []int) int {
	input = slices.Clone(input)

	freq := make(map[int]int)

	for _, n := range input {
		freq[n]++
	}

	slices.SortFunc(input, func(a, b int) int {
		return cmp.Compare(freq[b], freq[a])
	})

	input = slices.Compact(input)

	sum := 1

	for _, n := range input[:min(3, len(input))] {
		sum *= n
	}

	return sum
}

func part2(input []int) int {
	input = slices.Clone(input)

	freq := make(map[int]int)

	for _, n := range input {
		freq[n]++
	}

	slices.SortFunc(input, func(a, b int) int {
		return cmp.Compare(freq[a], freq[b])
	})

	input = slices.Compact(input)

	sum := 1

	for _, n := range input[:min(3, len(input))] {
		sum *= n
	}

	return sum
}
