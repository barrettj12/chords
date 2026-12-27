package main

import "testing"

func TestSuggestSongID(t *testing.T) {
	for title, want := range map[string]string{
		"Trátame Suavemente":       "TratameSuavemente",
		"Tra\u0301tame Suavemente": "TratameSuavemente",
		"ÉTÉ à Málaga":             "EteAMalaga",
		"Niño, pingüino":           "NinoPinguino",
		"Test 123!":                "Test123",
	} {
		if got := suggestSongID(title); got != want {
			t.Errorf("suggestSongID(%q) = %q, want %q", title, got, want)
		}
	}
}
