package core

import "testing"

// answerTest is a chunk of keys and what it should mean.
type answerTest struct {
	name  string
	chunk string
	want  Answer
}

// testAnswers checks what answerOf makes of each chunk.
func testAnswers(t *testing.T, answerOf func([]byte) Answer, tests []answerTest) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := answerOf([]byte(tt.chunk)); got != tt.want {
				t.Errorf("%q gives %v, want %v", tt.chunk, got, tt.want)
			}
		})
	}
}

func TestAnswerOf(t *testing.T) {
	t.Parallel()
	testAnswers(t, AnswerOf, []answerTest{
		{"Enter", "\r", Apply},
		{"line feed", "\n", Apply},
		{"keypad Enter", "\x1bOM", Apply},
		{"c", "c", Cancel},
		{"C", "C", Cancel},
		{"Ctrl+C", "\x03", Cancel},
		{"Escape", "\x1b", Cancel},
		{"Escape twice", "\x1b\x1b", Cancel},
		{"another key", "x", NoAnswer},
		{"nothing", "", NoAnswer},
		{"up arrow", "\x1b[A", NoAnswer},
		{"right arrow ends in C", "\x1b[C", NoAnswer},
		{"right arrow, application mode", "\x1bOC", NoAnswer},
		{"device attributes end in c", "\x1b[?62;c", NoAnswer},
		{"F1 as SS3", "\x1bOP", NoAnswer},
		{"F5 with parameters", "\x1b[15~", NoAnswer},
		{"Alt+c is not c", "\x1bc", NoAnswer},
		{"a cut-off sequence", "\x1b[1;", NoAnswer},
		{"SS3 cut off", "\x1bO", NoAnswer},
		{"a pasted line", "rm -rf /tmp/x\r", NoAnswer},
		{"a pasted c and Enter", "c\r", NoAnswer},
		{"an arrow and Enter together", "\x1b[A\r", NoAnswer},
		{"a character in UTF-8", "é", NoAnswer},
	})
}

func TestConflictAnswerOf(t *testing.T) {
	t.Parallel()
	testAnswers(t, ConflictAnswerOf, []answerTest{
		{"o", "o", Apply},
		{"O", "O", Apply},
		{"Enter", "\r", NoAnswer},
		{"keypad Enter", "\x1bOM", NoAnswer},
		{"c", "c", Cancel},
		{"Ctrl+C", "\x03", Cancel},
		{"Escape", "\x1b", Cancel},
		{"Escape twice", "\x1b\x1b", Cancel},
		{"Alt+o is not o", "\x1bo", NoAnswer},
		{"a pasted o and Enter", "o\r", NoAnswer},
		{"another key", "y", NoAnswer},
	})
}

func TestCreateAnswerOf(t *testing.T) {
	t.Parallel()
	testAnswers(t, CreateAnswerOf, []answerTest{
		{"y", "y", Apply},
		{"Y", "Y", Apply},
		{"Enter", "\r", NoAnswer},
		{"c", "c", Cancel},
		{"Ctrl+C", "\x03", Cancel},
		{"Escape", "\x1b", Cancel},
		{"a pasted y and Enter", "y\r", NoAnswer},
		{"o, the other question's key", "o", NoAnswer},
	})
}

func TestRestoreAnswerOf(t *testing.T) {
	t.Parallel()
	testAnswers(t, func(chunk []byte) Answer { return RestoreAnswerOf(chunk, true) }, []answerTest{
		{"r", "r", Apply},
		{"R", "R", Apply},
		{"d", "d", Delete},
		{"D", "D", Delete},
		{"Enter leaves it", "\r", Cancel},
		{"c leaves it", "c", Cancel},
		{"Ctrl+C leaves it", "\x03", Cancel},
		{"Escape leaves it", "\x1b", Cancel},
		{"a pasted r and Enter", "r\r", NoAnswer},
		{"another key", "y", NoAnswer},
	})
	// Where putting it back is not offered, R does nothing.
	if got := RestoreAnswerOf([]byte("r"), false); got != NoAnswer {
		t.Errorf("r where R is not offered: %v", got)
	}
}

func TestChoiceOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		chunk  string
		n      int
		want   int
		answer Answer
	}{
		{"first", "1", 3, 1, Apply},
		{"last", "3", 3, 3, Apply},
		{"past the last", "4", 3, 0, NoAnswer},
		{"zero", "0", 3, 0, NoAnswer},
		{"ninth of twelve", "9", 12, 9, Apply},
		{"Enter", "\r", 3, 0, NoAnswer},
		{"c", "c", 3, 0, Cancel},
		{"Ctrl+C", "\x03", 3, 0, Cancel},
		{"Escape", "\x1b", 3, 0, Cancel},
		{"an arrow is not Escape", "\x1b[A", 3, 0, NoAnswer},
		{"keypad 2", "\x1bOr", 3, 2, Apply},
		{"keypad 0", "\x1bOp", 3, 0, NoAnswer},
		{"keypad Enter", "\x1bOM", 3, 0, NoAnswer},
		{"two digits", "12", 12, 0, NoAnswer},
		{"a digit and Enter", "2\r", 3, 0, NoAnswer},
		{"t", "t", 3, 0, Here},
		{"T", "T", 3, 0, Here},
	}
	// Where no terminal editor would start, T is not offered, and does nothing (RD-98).
	if got, answer := ChoiceOf([]byte("t"), 3, false); got != 0 || answer != NoAnswer {
		t.Errorf("t without a terminal editor: %d, %v", got, answer)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got, answer := ChoiceOf(
				[]byte(tt.chunk),
				tt.n, true); got != tt.want ||
				answer != tt.answer {
				t.Errorf(
					"ChoiceOf(%q, %d) = %d, %v; want %d, %v",
					tt.chunk,
					tt.n,
					got,
					answer,
					tt.want,
					tt.answer,
				)
			}
		})
	}
}
