//go:build linux || freebsd

package remote

// throughDescriptor is whether restoreTime sets the time through the open
// file, which a move does not change (RD-103).
const throughDescriptor = true
