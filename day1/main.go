package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"sort"
	"strconv"
)

func main() {
	elf_ids := make(map[string]int)
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		val, ok := elf_ids[scanner.Text()]
		if ok {
			elf_ids[scanner.Text()] = val + 1
		} else {
			elf_ids[scanner.Text()] = 1
		}
	}
	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}

	type kv struct {
		Key   string
		Value int
	}

	entries := make([]kv, 0, len(elf_ids))

	for value, count := range elf_ids {
		entries = append(entries, kv{value, count})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Value > entries[j].Value
	})
	topx := entries[:3]

	collector := 1
	for _, v := range entries[:3] {
		int_entry, _ := strconv.Atoi(v.Key)
		collector *= int_entry
	}

	fmt.Println("--- Part 1 Answers ---")
	fmt.Println(topx)
	fmt.Println(collector)

	reverse_entries := slices.Clone(entries)

	slices.Reverse(reverse_entries)
	bottomx := reverse_entries[:3]

	reverse_collector := 1
	for _, v := range reverse_entries[:3] {
		int_entry, _ := strconv.Atoi(v.Key)
		reverse_collector *= int_entry
	}

	fmt.Println("--- Part 2 Answers ---")
	fmt.Println(bottomx)
	fmt.Println(reverse_collector)

}
