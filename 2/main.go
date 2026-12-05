package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

const Colors = 6

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var colors string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		colors = colors + line
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	next := map[rune]int{'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	runes := []rune(colors)
	sort.Slice(runes, func(i, j int) bool {
		return next[runes[i]] > next[runes[j]]
	})

	sorted := string(runes)
	var dist, result int
	for _, ch := range sorted {
		dist = next[ch]
		result = result + dist

		for c, d := range next {
			newDist := d - dist
			if newDist <= 0 {
				newDist += Colors
			}
			next[c] = newDist
		}
	}

	fmt.Println(result)

}
