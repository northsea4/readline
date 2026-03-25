package readline

import (
	"bytes"
	"testing"
)

func TestGetBackspaceSequenceUsesDisplayWidthForWideRunes(t *testing.T) {
	rb := NewRuneBuffer(bytes.NewBuffer(nil), "", &Config{
		FuncIsTerminal: func() bool { return true },
	}, 120)
	rb.buf = []rune("a云b")
	rb.idx = 1 // cursor is after 'a'; should backspace over "云b" => 3 columns.

	got := rb.getBackspaceSequence()
	want := []byte{'\b', '\b', '\b'}
	if !bytes.Equal(got, want) {
		t.Fatalf("unexpected backspace sequence: got=%q want=%q", got, want)
	}
}

