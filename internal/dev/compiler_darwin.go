package main

// raceNeedsCompiler says whether go test -race needs cgo and a C compiler here.
// On macOS it does not: the race detector stopped using cgo in Go 1.20.
const raceNeedsCompiler = false
