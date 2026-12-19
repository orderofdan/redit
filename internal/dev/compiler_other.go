//go:build !darwin

package main

// raceNeedsCompiler says whether go test -race needs cgo and a C compiler here.
// On Windows and Linux it does.
const raceNeedsCompiler = true
