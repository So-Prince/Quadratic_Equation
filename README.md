# Quadratic Equation Solver

A command-line quadratic equation solver written in Go. It solves equations in the standard form:

```text
ax² + bx + c = 0
```

## Features

- Calculates the discriminant `Δ = b² - 4ac`.
- Distinguishes two real roots, one repeated real root, and no real roots.
- Rejects invalid coefficients and the non-quadratic case where `a = 0`.
- Uses a numerically stable formula for two distinct roots to reduce cancellation error.
- Provides a small command-line interface.
- Includes table-driven tests and GitHub Actions CI.

## Requirements

- Go 1.22 or later.
- No third-party dependencies.

## Run

Pass the three coefficients in order:

```bash
go run . 1 -3 2
```

Output:

```text
Two real roots: 1 and 2
```

Other examples:

```bash
go run . 1 -2 1    # one repeated real root
go run . 1 0 1     # no real roots
```

The CLI expects exactly three finite numeric arguments. It exits with an error for invalid input or when `a` is zero.

## Use the solver in Go code

```go
result, err := Quadratic(1, -3, 2)
if err != nil {
    // Handle invalid coefficients.
}

switch result.Kind {
case TwoRealRoots:
    // result.First and result.Second contain the roots.
case RepeatedRealRoot:
    // result.First contains the repeated root.
case NoRealRoots:
    // There are no real roots.
}
```

## Development checks

```bash
gofmt -w .
go vet ./...
go test -race ./...
go build ./...
```

## Project structure

```text
.
├── main.go
├── main_test.go
├── go.mod
└── README.md
```

The earlier repository also contained an unfinished report-sheet/web-handler experiment. It has been removed from this focused quadratic-solver project in this branch; it was not connected to the quadratic solver and contained an incompatible function call.

## Author

Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)
