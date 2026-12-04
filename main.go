package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
)

type RootKind string

const (
	TwoRealRoots      RootKind = "two_real_roots"
	RepeatedRealRoot  RootKind = "repeated_real_root"
	NoRealRoots       RootKind = "no_real_roots"
)

type RootResult struct {
	Kind   RootKind
	First  float64
	Second float64
}

var ErrNotQuadratic = errors.New("coefficient a must not be zero")

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// Quadratic solves ax² + bx + c = 0 and reports the type of real-root result.
// It uses a numerically stable form for the two-root case.
func Quadratic(a, b, c float64) (RootResult, error) {
	if !isFinite(a) || !isFinite(b) || !isFinite(c) {
		return RootResult{}, errors.New("coefficients must be finite numbers")
	}
	if a == 0 {
		return RootResult{}, ErrNotQuadratic
	}

	discriminant := b*b - 4*a*c
	if !isFinite(discriminant) {
		return RootResult{}, errors.New("discriminant overflowed; use smaller coefficients")
	}
	if discriminant < 0 {
		return RootResult{Kind: NoRealRoots}, nil
	}

	if discriminant == 0 {
		root := -b / (2 * a)
		if !isFinite(root) {
			return RootResult{}, errors.New("root is outside the supported numeric range")
		}
		return RootResult{Kind: RepeatedRealRoot, First: root, Second: root}, nil
	}

	sqrtDiscriminant := math.Sqrt(discriminant)
	q := -0.5 * (b + math.Copysign(sqrtDiscriminant, b))

	var first, second float64
	if q == 0 {
		first = (-b + sqrtDiscriminant) / (2 * a)
		second = (-b - sqrtDiscriminant) / (2 * a)
	} else {
		first = q / a
		second = c / q
	}
	if !isFinite(first) || !isFinite(second) {
		return RootResult{}, errors.New("root is outside the supported numeric range")
	}
	if first > second {
		first, second = second, first
	}
	return RootResult{Kind: TwoRealRoots, First: first, Second: second}, nil
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func run(args []string, output io.Writer) error {
	if len(args) != 3 {
		return errors.New("usage: go run . <a> <b> <c>")
	}

	coefficients := make([]float64, 3)
	for index, argument := range args {
		value, err := strconv.ParseFloat(argument, 64)
		if err != nil {
			return fmt.Errorf("coefficient %q is not a valid number", argument)
		}
		coefficients[index] = value
	}

	result, err := Quadratic(coefficients[0], coefficients[1], coefficients[2])
	if err != nil {
		return err
	}

	switch result.Kind {
	case TwoRealRoots:
		_, err = fmt.Fprintf(output, "Two real roots: %.6g and %.6g\n", result.First, result.Second)
	case RepeatedRealRoot:
		_, err = fmt.Fprintf(output, "One repeated real root: %.6g\n", result.First)
	case NoRealRoots:
		_, err = fmt.Fprintln(output, "No real roots.")
	default:
		return errors.New("unexpected root result")
	}
	return err
}
