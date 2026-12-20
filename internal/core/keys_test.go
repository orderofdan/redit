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
