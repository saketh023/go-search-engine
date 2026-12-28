package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("hello.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("wordfreq")
	strs := strings.Split(string(data), " ")

	mpp := make(map[string]int)

	for i := 0; i < len(strs); i++ {
		curr := strs[i]
		// fmt.Println(curr)
		if count, ok := mpp[curr]; ok {
			mpp[curr] = count + 1
		} else {
			mpp[curr] = 1
		}
	}

	fmt.Println(mpp)
}
