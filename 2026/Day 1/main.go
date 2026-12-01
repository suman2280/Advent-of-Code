package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type pair struct {
	key, value int
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Give a input file")
		return
	}

	data, err := readFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	fmt.Println("Part1 answer:", part1(data))
	fmt.Println("Part2 answer:", part2(data))
}

func readFile(f string) ([]int, error) {
	file, err := os.Open(f)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data := make([]int, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		input, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, err
		}
		data = append(data, input)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return data, nil
}

func part1(ids []int) int {
	counts := make(map[int]int)

	for _, id := range ids {
		counts[id]++
	}

	pairs := make([]pair, 0, len(counts))
	for id, count := range counts {
		pairs = append(pairs, pair{key: id, value: count})
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].value != pairs[j].value {
			return pairs[i].value > pairs[j].value
		}
		return pairs[i].key < pairs[j].key
	})

	pairs = pairs[:3]

	return pairs[0].key * pairs[1].key * pairs[2].key
}

func part2(ids []int) int {
	counts := make(map[int]int)

	for _, id := range ids {
		counts[id]++
	}

	pairs := make([]pair, 0, len(counts))
	for id, count := range counts {
		pairs = append(pairs, pair{key: id, value: count})
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].value != pairs[j].value {
			return pairs[i].value < pairs[j].value
		}
		return pairs[i].key > pairs[j].key
	})

	pairs = pairs[:3]

	return pairs[0].key * pairs[1].key * pairs[2].key
}
