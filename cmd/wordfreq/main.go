package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func main() {
	data, err := os.ReadFile("hello.txt")
	if err != nil {
		log.Fatal(err)
	}
	strs := strings.Fields(string(data))

	mpp := make(map[string]int)

	for i := range strs {
		mpp[strings.ToLower(strs[i])]++
	}
	fmt.Println(mpp)

	words := make([]WordCount, 0, len(mpp))

	for word, count := range mpp {
		words = append(words, WordCount{Word: word, Count: count})
	}

	slices.SortFunc(words, func(a, b WordCount) int {
		return cmp.Compare(b.Count, a.Count)
	})

	for _, w := range words[:min(10, len(words))] {
		fmt.Println(w.Word, w.Count)
	}
}

type WordCount struct {
	Word  string
	Count int
}
