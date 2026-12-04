package main

import "testing"

func TestProcessLine(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello world (up)", "hello WORLD"},
		{"HELLO WORLD (low)", "HELLO world"},
		{"hello beautiful world (cap, 2)", "hello Beautiful World"},
		{"1E (hex)", "30"},
		{"101 (bin)", "5"},
		{"hello , world !", "hello, world!"},
		{"I am ' happy '", "I am 'happy'"},
		{"There is a apple", "There is an apple"},
	}

	for _, test := range tests {
		result := processLine(test.input)

		if result != test.expected {
			t.Errorf("Input: %q | Expected: %q | Got: %q",
				test.input, test.expected, result)
		}
	}
}