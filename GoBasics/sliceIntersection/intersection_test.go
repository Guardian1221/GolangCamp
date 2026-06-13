package main

import (
	"testing"
	"slices"
)

func TestIntersection(t *testing.T){
	got := Intersection([]int{5, 3, 4, 2, 1, 6}, []int{6, 4, 2, 4})
	want := []int{4, 2, 6}

	if !slices.Equal(got, want) {
		t.Errorf("got %q want %q", got, want)
	}
}