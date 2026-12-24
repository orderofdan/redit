package core

import "strings"

// Answer is what the user's keys at the prompt mean.
type Answer int

// The answers. NoAnswer means the keys so far decide nothing, and the prompt
// waits for more.
const (
	NoAnswer Answer = iota
	Apply
	Cancel
	Closed // the editor's window closed, which applies as Apply does
	Delete // D at the question about a cut-off write: delete the kept original
	Here   // T at the question which computer: a terminal editor on this server (RD-81)
)

// The keys the prompt knows, as a terminal in raw mode sends them. The last
// is Enter on the number pad in application keypad mode.
const (
	keyCtrlC    = "\x03"
	keyEscape   = "\x1b"
	keypadEnter = "\x1bOM"
)

// keypadPrefix starts what a key on the number pad sends in application
// keypad mode.
const keypadPrefix = "\x1bO"

// AnswerOf reads one chunk of terminal input, as a single read in raw mode
// returns it (docs/DESIGN.md, The prompt in the SSH terminal). A chunk of one
// key decides: Enter applies; C, Ctrl+C and Escape cancel; any other key,
// such as an arrow, decides nothing. A terminal sends a key such as an arrow
// as an escape sequence in one chunk, which counts as one key. A chunk of
// several keys is a paste, or keys typed ahead, and decides nothing, so a
// pasted line cannot apply or cancel by chance; Escape pressed twice, the one
// exception, cancels.
func AnswerOf(chunk []byte) Answer {
	keys := splitKeys(string(chunk))
	if len(keys) == 0 {
		return NoAnswer
	}
	if len(keys) > 1 {
		for _, key := range keys {
			if key != keyEscape {
				return NoAnswer
			}
		}
		return Cancel
	}
	switch keys[0] {
	case "\r", "\n", keypadEnter:
		return Apply
	case "c", "C", keyCtrlC, keyEscape:
		return Cancel
	default:
		return NoAnswer
	}
}

// ConflictAnswerOf reads one chunk of terminal input at the question redit
// asks when a file changed on the server meanwhile (owner, 2026-12-20): O
// writes the edit over it, and is Apply; C, Ctrl+C and Escape cancel, as at
// the first question; Enter decides nothing, so an Enter pressed out of habit
// cannot overwrite another change. A chunk of several keys decides nothing,
// as in AnswerOf.
func ConflictAnswerOf(chunk []byte) Answer {
	return letterAnswerOf(chunk, "o")
}

// CreateAnswerOf reads one chunk of terminal input at the question redit
// asks, with REDIT_CREATE=ask, before it opens a file that does not exist
// (owner, 2026-12-22): Y goes on, and is Apply; C, Ctrl+C and Escape cancel;
// Enter decides nothing, so a name mistyped is not opened by habit.
func CreateAnswerOf(chunk []byte) Answer {
	return letterAnswerOf(chunk, "y")
}

// RestoreAnswerOf reads one chunk of terminal input at the question about a
// write that was cut off (owner, 2026-12-22): R puts the original back, and
// is Apply, only when restore says it may be; D deletes the kept copy, and is
// Delete; Enter, C, Ctrl+C and Escape leave it for the next run, and are
// Cancel. A chunk of several keys decides nothing, as in AnswerOf.
func RestoreAnswerOf(chunk []byte, restore bool) Answer {
	switch keys := splitKeys(string(chunk)); {
	case restore && len(keys) == 1 && strings.EqualFold(keys[0], "r"):
		return Apply
	case len(keys) == 1 && strings.EqualFold(keys[0], "d"):
		return Delete
	case AnswerOf(chunk) != NoAnswer: // Enter, or a cancel
		return Cancel
	default:
		return NoAnswer
	}
}

// letterAnswerOf is Apply for the one key letter, in either case, Cancel as
// at the first question, and nothing for anything else, Enter too.
func letterAnswerOf(chunk []byte, letter string) Answer {
	switch keys := splitKeys(string(chunk)); {
	case len(keys) == 1 && strings.EqualFold(keys[0], letter):
		return Apply
	case AnswerOf(chunk) == Cancel:
		return Cancel
	default:
		return NoAnswer
	}
}

// ChoiceOf reads one chunk of terminal input at a question with choices
// numbered from 1 to n, at most 9: a digit in that range, also on the number
// pad, is the choice, with Apply; T is Here, a terminal editor on this server
// (RD-81), when here offers it (RD-98); C, Ctrl+C and Escape cancel, as at
// the first question; anything else, Enter too, decides nothing. A chunk of
// several keys decides nothing.
func ChoiceOf(chunk []byte, n int, here bool) (int, Answer) {
	keys := splitKeys(string(chunk))
	if here && len(keys) == 1 && strings.EqualFold(keys[0], "t") {
		return 0, Here
	}
	digit := byte(0)
	switch {
	case len(keys) != 1:
	case len(keys[0]) == 1:
		digit = keys[0][0]
	case len(keys[0]) == len(keypadEnter) && strings.HasPrefix(keys[0], keypadPrefix):
		// The number pad in application keypad mode: ESC O p is 0, q is 1.
		digit = '0' + keys[0][2] - 'p'
	}
	if digit >= '1' && digit <= '9' && int(digit-'0') <= n {
		return int(digit - '0'), Apply
	}
	if AnswerOf(chunk) == Cancel {
		return 0, Cancel
	}
	return 0, NoAnswer
}

// splitKeys splits terminal input into keys: an escape sequence is one key,
// and so is each other byte. A multi-byte character counts as several keys,
// which is enough to tell one key from a paste.
func splitKeys(input string) []string {
	var keys []string
	for i := 0; i < len(input); {
		end := i + 1
		if input[i] == keyEscape[0] && end < len(input) && input[end] != keyEscape[0] {
			end = sequenceEnd(input, i) + 1
		}
		keys = append(keys, input[i:end])
		i = end
	}
	return keys
}

// sequenceEnd gives the index of the last byte of the escape sequence that
// starts at input[start]: ESC [ parameters, then a final byte from @ to ~
// (CSI); ESC O and one byte (SS3); or ESC and one byte.
func sequenceEnd(input string, start int) int {
	next := start + 1
	switch input[next] {
	case '[':
		for i := next + 1; i < len(input); i++ {
			if input[i] >= '@' && input[i] <= '~' {
				return i
			}
		}
		return len(input) - 1
	case 'O':
		return min(next+1, len(input)-1)
	default:
		return next
	}
}
