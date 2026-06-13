package main

import (
	"testing"
	"math"
)

func TestYadro(t *testing.T){
	t.Run("adding", func(t *testing.T){
		got := Yadro(3, 7, "+")
		want := 10.

		assertEqualFloat(t, got, want)
	})

	t.Run("difference", func(t *testing.T){
		got := Yadro(5.3, 3.5, "-")
		want := 1.8

		assertEqualFloat(t, got, want)
	})

	t.Run("multiplication", func(t *testing.T){
		got := Yadro(3300.3, 12.7, "*")
		want := 41913.81

		assertEqualFloat(t, got, want)
	})

	t.Run("division", func(t *testing.T){
		got := Yadro(749.6, 7.3, "/")
		want := 102.6849315

		assertEqualFloat(t, got, want)
	})
}

func TestIsEqual(t *testing.T){
	t.Run("correct", func(t *testing.T){
		got := IsEqual(1.8000000, 1.8000001)
		want := true

		assertEqualBool(t, got, want)
	})


	t.Run("fail", func(t *testing.T){
		got := IsEqual(0.00002, 0.00001)
		want := false

		assertEqualBool(t, got, want)
	})
}

func IsEqual(first, second float64) bool{
	var result bool
	const epsilon = 1e-6

	result = math.Abs(first - second) < epsilon

	return result
}

func assertEqualFloat(t testing.TB, got, want float64){
	t.Helper()

	if !IsEqual(got, want) {
		t.Errorf("got %f want %f", got, want)
	}
}

func assertEqualBool(t testing.TB, got, want bool){
	t.Helper()

	if got != want {
		t.Errorf("got %t want %t", got, want)
	}
}