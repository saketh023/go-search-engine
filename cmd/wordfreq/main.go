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

	words := topWords(string(data), 10)

	for _, w := range words {
		fmt.Println(w.Word, w.Count)
	}

}

func topWords(data string, n int) []WordCount {
	strs := strings.Fields(data)

	mpp := make(map[string]int)

	for i := range strs {
		mpp[strings.ToLower(strs[i])]++
	}

	words := make([]WordCount, 0, len(mpp))

	for word, count := range mpp {
		words = append(words, WordCount{Word: word, Count: count})
	}

	slices.SortFunc(words, func(a, b WordCount) int {
		// sort first by the count/freq, if there's a tie, compare the words to break it
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}

		return cmp.Compare(a.Word, b.Word)
	})
	return words[:min(n, len(words))]
}

type WordCount struct {
	Word  string
	Count int
}
