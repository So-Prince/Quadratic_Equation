package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestQuadraticTwoDistinctRoots(t *testing.T) {
	result, err := Quadratic(1, -3, 2)
	if err != nil {
		t.Fatal(err)
	}
	if result.Kind != TwoRealRoots {
		t.Fatalf("kind = %q, want %q", result.Kind, TwoRealRoots)
	}
	if !closeTo(result.First, 1) || !closeTo(result.Second, 2) {
		t.Fatalf("roots = %v and %v, want 1 and 2", result.First, result.Second)
	}
}

func TestQuadraticRepeatedRoot(t *testing.T) {
	result, err := Quadratic(1, -2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Kind != RepeatedRealRoot {
		t.Fatalf("kind = %q, want %q", result.Kind, RepeatedRealRoot)
	}
	if !closeTo(result.First, 1) || !closeTo(result.Second, 1) {
		t.Fatalf("repeated roots = %v and %v, want 1", result.First, result.Second)
	}
}

func TestQuadraticNoRealRoots(t *testing.T) {
	result, err := Quadratic(1, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Kind != NoRealRoots {
		t.Fatalf("kind = %q, want %q", result.Kind, NoRealRoots)
	}
}

func TestQuadraticRejectsLinearAndInvalidCoefficients(t *testing.T) {
	tests := []struct {
		name    string
		a, b, c float64
	}{
		{name: "linear equation", a: 0, b: 2, c: 1},
		{name: "NaN coefficient", a: math.NaN(), b: 1, c: 1},
		{name: "infinite coefficient", a: 1, b: math.Inf(1), c: 1},
		{name: "overflowing discriminant", a: 1, b: math.MaxFloat64, c: -math.MaxFloat64},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Quadratic(test.a, test.b, test.c); err == nil {
				t.Fatal("expected invalid coefficients to return an error")
			}
		})
	}
}

func TestQuadraticStableRootsForLargeCoefficients(t *testing.T) {
	result, err := Quadratic(1, 1e8, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Kind != TwoRealRoots {
		t.Fatalf("kind = %q, want two real roots", result.Kind)
	}
	if !closeTo(result.First, -1e8) || !closeTo(result.Second, -1e-8) {
		t.Fatalf("roots = %.12g and %.12g", result.First, result.Second)
	}
}

func TestRun(t *testing.T) {
	var output bytes.Buffer
	if err := run([]string{"1", "-3", "2"}, &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "Two real roots: 1 and 2\n" {
		t.Fatalf("output = %q", output.String())
	}

	output.Reset()
	if err := run([]string{"1", "0", "1"}, &output); err != nil {
		t.Fatal(err)
	}
	if output.String() != "No real roots.\n" {
		t.Fatalf("output = %q", output.String())
	}
}

func TestRunRejectsInvalidArguments(t *testing.T) {
	var output strings.Builder
	for _, args := range [][]string{nil, {"1", "2"}, {"one", "2", "3"}, {"0", "2", "1"}} {
		if err := run(args, &output); err == nil {
			t.Errorf("run(%v) expected an error", args)
		}
	}
}

func closeTo(got, want float64) bool {
	return math.Abs(got-want) <= 1e-9*math.Max(1, math.Abs(want))
}
