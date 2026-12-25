//go:build freebsd

package remote

// removesOnlyTheOpenFile is whether removing a created file removes its name
// only while it leads to the file held open, with funlinkat (RD-107).
const removesOnlyTheOpenFile = true
