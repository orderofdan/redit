package core

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
)

// FreeBSD's struct kinfo_proc on 64-bit systems: its size, KINFO_PROC_SIZE,
// and where it keeps ki_ppid, after ki_structsize, ki_layout, eight pointers
// and ki_pid (sys/sys/user.h; docs/research/macos-freebsd-servers.md).
const (
	freeBSDKinfoSize = 1088
	freeBSDParentAt  = 76
)

// FreeBSDParent reads the parent process ID from the kinfo_proc that the
// kern.proc.pid sysctl gives, only from one of the 64-bit size, whose first
// field, the struct's own size, says the same, so a 32-bit layout is never
// misread.
func FreeBSDParent(kinfo []byte) (int, bool) {
	if len(kinfo) != freeBSDKinfoSize || binary.LittleEndian.Uint32(kinfo) != freeBSDKinfoSize {
		return 0, false
	}
	parent := binary.LittleEndian.Uint32(kinfo[freeBSDParentAt:])
	return int(parent), parent <= math.MaxInt32 // a PID is never negative
}

// ProcArgs2 reads the arguments from what macOS's kern.procargs2 sysctl
// gives: their count as an int32, the program's path and NUL padding, then
// each argument ending with NUL, then the environment, which is not read.
// An empty first argument would be taken for padding, shifting the rest; then
// the copies' names do not pair, and they keep sudoedit's names.
func ProcArgs2(raw []byte) []string {
	if len(raw) < 4 {
		return nil
	}
	count := int(binary.LittleEndian.Uint32(raw))
	rest := raw[4:]
	end := bytes.IndexByte(rest, 0)
	if end < 0 || count == 0 || count > len(rest) {
		return nil
	}
	rest = bytes.TrimLeft(rest[end:], "\x00")
	args := make([]string, 0, count)
	for range count {
		end = bytes.IndexByte(rest, 0)
		if end < 0 {
			return nil
		}
		args = append(args, string(rest[:end]))
		rest = rest[end+1:]
	}
	return args
}

// NULArgs splits a NUL-separated command line, as Linux's /proc/PID/cmdline
// and FreeBSD's kern.proc.args give it.
func NULArgs(raw []byte) []string {
	text := string(bytes.TrimSuffix(raw, []byte{0}))
	if text == "" {
		return nil
	}
	return strings.Split(text, "\x00")
}
