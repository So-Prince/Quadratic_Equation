# Quadratic Equation

A Go learning project exploring the calculation of real roots for a quadratic equation.

## Mathematical model
The program works with the standard form:

    ax² + bx + c = 0

The discriminant is:

    Δ = b² - 4ac

For a positive discriminant, the equation has two distinct real roots. For zero, it has one repeated real root. A negative discriminant produces no real roots.

## Technologies
- Go
- Go standard library (`math`)

## Requirements
- Go version declared in `go.mod`.

## Run
    go run .

The current entry point calls the quadratic function with example coefficients. Review `main.go` to change the example.

## Build and quality checks
    go build ./...
    go test ./...
    go vet ./...

## Suggested improvements
- Return an explicit error when a is zero.
- Represent the no-real-roots case explicitly rather than returning two zero values.
- Add table-driven tests for positive, zero, and negative discriminants.
- Add a command-line interface for user-supplied coefficients.

## Author
Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)

*Educational exercise; the current implementation is a basic demonstration rather than a complete numerical library.*