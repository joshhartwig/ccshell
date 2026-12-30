package tokenizer

import (
	"strings"
	"testing"
)

func TestHandleInput(t *testing.T) {
	want := "abc def ghi jkl"
	test := strings.NewReader(want)

	tkn := NewTokenizer(test, nil)
	err := tkn.HandleInput()
	if err != nil {
		t.Errorf("Unexpected Error %v", err)
	}

	got := string(tkn.RawInput)
	if got != want {
		t.Errorf("want %s got %s", want, got)
	}

	wantLength := 4
	gotLength := len(tkn.Tokens)

	if wantLength != gotLength {
		t.Errorf("wanted token length: %d got: %d", wantLength, gotLength)
	}
}
