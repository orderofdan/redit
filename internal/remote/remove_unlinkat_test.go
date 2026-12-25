//go:build linux || darwin

package remote

// removesOnlyTheOpenFile is whether removing a created file removes its name
// only while it leads to the file held open, which Linux and macOS cannot
// (RD-107).
const removesOnlyTheOpenFile = false
