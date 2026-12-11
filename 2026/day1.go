package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

type item struct {
	id    int
	count int
}

func Part1(data []byte) int {
	ids := getCountedIds(data)
	sort.Slice(ids, func(i, j int) bool { return ids[i].count > ids[j].count })
	return ids[0].id * ids[1].id * ids[2].id
}

func Part2(data []byte) int {
	ids := getCountedIds(data)
	sort.Slice(ids, func(i, j int) bool { return ids[i].count < ids[j].count })
	return ids[0].id * ids[1].id * ids[2].id
}

func getCountedIds(data []byte) []item {
	counts := map[int]int{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	ids := make([]item, 0, len(counts))
	for id, count := range counts {
		ids = append(ids, item{id: id, count: count})
	}
	return ids
}

func main() {
	data, err := os.ReadFile("./inputs/day1.txt")
	if err != nil {
		log.Fatalf("Failed to open file: %s", err)
	}
	fmt.Println(Part1(data))
	fmt.Println(Part2(data))
}
