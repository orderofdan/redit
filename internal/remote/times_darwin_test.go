//go:build darwin

package remote

// throughDescriptor is whether restoreTime sets the time through the open
// file; on macOS it sets it by name, only while the name leads to it (RD-103).
const throughDescriptor = false
