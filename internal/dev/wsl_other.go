//go:build !windows

package main

// wslAvailable says whether WSL can run the Linux tests here: only Windows has it.
const wslAvailable = false
