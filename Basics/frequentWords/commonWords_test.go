package main

import (
	"slices"
	"testing"
)

func TestHandler(t *testing.T) {
	t.Run("correct data", func(t *testing.T) {
		got := Handler([]string{"bb", "aa", "bb", "aa", "cc"}, 2)
		want := []string{"aa", "bb"}

		assertCorrect(t, got, want)
	})

	t.Run("empty string", func(t *testing.T) {
		got := Entery("")
		want := ""

		if got != want {
			t.Errorf("got %s want %s", got, want)
		}
	})

	t.Run("bigger then length", func(t *testing.T) {
		got := Handler([]string{"dd", "bb", "aa", "bb", "aa", "cc"}, 5)
		want := []string{"aa", "bb", "cc", "dd"}

		assertCorrect(t, got, want)
	})
}

func assertCorrect(t testing.TB, got, want []string) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
