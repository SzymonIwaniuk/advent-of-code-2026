package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var numbers []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("invalid number %q: %v", line, err)
		}

		numbers = append(numbers, num)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	hashmap := make(map[int]int)
	for _, n := range numbers {
		hashmap[n] += 1
	}

	type kv struct {
		Key   int
		Value int
	}

	var ss []kv
	for k, v := range hashmap {
		ss = append(ss, kv{k, v})
	}

	// part 1 with >
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value < ss[j].Value
	})

	result := 1
	for j := range 3 {
		result *= ss[j].Key
	}

	fmt.Println(result)

}
