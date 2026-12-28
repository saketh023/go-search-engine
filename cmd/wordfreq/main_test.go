package main

import (
	"slices"
	"testing"
)

func TestTopWords(t *testing.T) {
	tests := []struct {
		name  string
		input string
		n     int
		want  []WordCount
	}{
		{
			name:  "empty input",
			input: "",
			n:     10,
			want:  []WordCount{},
		},
		{
			name:  "only whitespace",
			input: "  \n\t ",
			n:     10,
			want:  []WordCount{},
		},
		{
			name: "three lines",
			input: `go is fun
go is fast
Go wins`,
			n:    10,
			want: []WordCount{{"go", 3}, {"is", 2}, {"fast", 1}, {"fun", 1}, {"wins", 1}},
		},
		{
			name:  "ties sort alphabetically",
			input: "pear apple mango pear apple mango",
			n:     10,
			want:  []WordCount{{"apple", 2}, {"mango", 2}, {"pear", 2}},
		},
		{
			name:  "ignores capitals",
			input: "Go GO go java Java",
			n:     10,
			want:  []WordCount{{"go", 3}, {"java", 2}},
		},
		{
			name:  "keeps only the top ten",
			input: "k j i h g f e d c b a z z",
			n:     10,
			want: []WordCount{
				{"z", 2}, {"a", 1}, {"b", 1}, {"c", 1}, {"d", 1},
				{"e", 1}, {"f", 1}, {"g", 1}, {"h", 1}, {"i", 1},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := topWords(tc.input, tc.n)
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
