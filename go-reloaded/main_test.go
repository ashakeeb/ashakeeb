package main

import "testing"

func TestProcess(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "cap",
			input: "it (cap) was good",
			want:  "It was good",
		},
		{
			name:  "cap n",
			input: "one two three (cap, 2)",
			want:  "one Two Three",
		},
		{
			name:  "up",
			input: "hello (up)",
			want:  "HELLO",
		},
		{
			name:  "low",
			input: "HELLO (low)",
			want:  "hello",
		},
		{
			name:  "hex",
			input: "2A (hex)",
			want:  "42",
		},
		{
			name:  "bin",
			input: "1010 (bin)",
			want:  "10",
		},
		{
			name:  "punctuation",
			input: "Hello , world !",
			want:  "Hello, world!",
		},
		{
			name:  "single quotes",
			input: "' hello world '",
			want:  "'hello world'",
		},
		{
			name:  "double quotes",
			input: "\" hello world \"",
			want:  "\"hello world\"",
		},
		{
			name:  "nested quotes",
			input: "\" I am exactly how they describe me: ' awesome ' \"",
			want:  "\"I am exactly how they describe me: 'awesome'\"",
		},
		{
			name:  "a to an",
			input: "a apple",
			want:  "an apple",
		},
		{
			name:  "capital A to An",
			input: "A orange",
			want:  "An orange",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Process(tt.input)

			if got != tt.want {
				t.Errorf("\ninput: %q\ngot:   %q\nwant:  %q",
					tt.input, got, tt.want)
			}
		})
	}
}
