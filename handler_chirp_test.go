package main

import "testing"

func TestReplaceBadWords(t *testing.T) {

	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "clean",
			input:    "The sudden kerfuffle at the party surprised everyone. Later, a mysterious sharbert appeared on the table.",
			expected: "The sudden **** at the party surprised everyone. Later, a mysterious **** appeared on the table.",
		},
		{
			name:     "clean-exact-match",
			input:    "The sudden kerfuffle! at the party surprised everyone. Later, a mysterious sharbert appeared on the table.",
			expected: "The sudden kerfuffle! at the party surprised everyone. Later, a mysterious **** appeared on the table.",
		},
		{
			name:     "empy",
			input:    "",
			expected: "",
		},
	}

	for _, c := range cases {
		actual := replaceBadWords(c.input)
		if actual != c.expected {
			t.Errorf("%s expected %s, got %s", c.name, c.expected, actual)
		}
	}
}
