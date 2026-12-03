package main

// Process
// 1. Count instances
// 2. Sort
// 3. Pick bottom 3
// 4. Sum their values

// Thoughts
//

// Answer: ?

import (
	"cmp"
	"fmt"
	"shared"
	"slices"
	"strconv"
)

const Title = "Advent-01-1"

const (
	DataActual = "data-actual.txt"
	DataTest = "data-test.txt"
)

// Types ──────────────────────────────────────────────────────────────────── //

type Count struct {
	Value int
	Count int
}

// Problem ─────────────────────────────────────────────────────────────────── //

func countsMap(items []int) map[int]int {

	item_counts := make(map[int]int)

	for _, item := range items {

		value := item_counts[item]
		item_counts[item] = value + 1
	}

	return item_counts
}

func countsToList(counts map[int]int) []Count {

	list := make([]Count, 0, len(counts))

	for key, count := range counts {
		list = append(list, Count{Value: key, Count: count})
	}

	return list
}

func finalAnswer(items []Count) int {

	total := 1

	for _, item := range items {
		total *= item.Value
	}

	return total
}

func sortList(counts []Count) {

	slices.SortFunc(counts[:], func(a, b Count) int {
		return cmp.Compare(a.Count, b.Count)
	})
}

func topThree(item_counts map[int]int) [3]Count {

	items := countsToList(item_counts);
	sortList(items)

	return [3]Count{items[0], items[1], items[2]}
}

// Main ────────────────────────────────────────────────────────────────────── //

func printAnswer(total int) {

	fmt.Println("Total =", strconv.Itoa(total))
	fmt.Println()
}

func printData(items []int) {

	for _, item := range items {
		fmt.Println(strconv.Itoa(item))
	}

	fmt.Println()
}

func printTopThree(items []Count) {

	for _, item := range items {
		fmt.Println(item)
	}

	fmt.Println()
}

func readData() []int {

	path := shared.SelectForTestOrActual(DataActual, DataTest)

	lines, err := shared.ReadLinesWithoutCommentsBlanks(path)
	shared.ExitOnError("Couldn't Read data file: '" + path + "'", err)

	return shared.ToInts(lines)
}

func main() {

	print := fmt.Println

	shared.Title(Title)

	numbers := readData()
	counts := countsMap(numbers)
	top_3 := topThree((counts))
	final := finalAnswer(top_3[:])

	// printData(numbers)
	printTopThree(top_3[:])
	fmt.Println("Total = ", strconv.Itoa(final))

	print()
}