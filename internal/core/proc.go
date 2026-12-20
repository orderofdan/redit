package core

import (
	"strconv"
	"strings"
)

// ParentOf reads a process's parent ID from the text of its /proc/PID/stat
// (proc_pid_stat(5)): the ID, the command in parentheses, the state, then the
// parent's ID. The command may hold spaces and parentheses itself, so the
// fields are read after the last ")".
func ParentOf(stat string) (int, bool) {
	_, rest, ok := strings.CutLast(stat, ")")
	if !ok {
		return 0, false
	}
	fields := strings.Fields(rest)
	if len(fields) < 2 {
		return 0, false
	}
	parent, err := strconv.Atoi(fields[1])
	if err != nil || parent < 0 {
		return 0, false
	}
	return parent, true
}

// maxAncestors bounds the walk up the process tree, which a process table
// changing under it cannot make endless.
const maxAncestors = 1024

// IsAncestor says whether pid is from, or an ancestor of from, walking up
// with parent until the first process, which never counts: it is no SSH
// connection's sshd.
func IsAncestor(pid, from int, parent func(int) (int, bool)) bool {
	for range maxAncestors {
		if from <= 1 {
			return false
		}
		if from == pid {
			return true
		}
		next, ok := parent(from)
		if !ok {
			return false
		}
		from = next
	}
	return false
}
