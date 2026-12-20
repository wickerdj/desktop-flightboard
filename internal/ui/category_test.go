package ui

import "testing"

func TestCategoryName(t *testing.T) {
	cases := map[int]string{
		0:  "No information",
		4:  "Large",
		14: "UAV",
		99: "Unknown",
	}
	for code, want := range cases {
		if got := categoryName(code); got != want {
			t.Errorf("code %d: got %q want %q", code, got, want)
		}
	}
}