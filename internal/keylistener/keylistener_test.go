package keylistener

import (
	"bytes"
	"strings"
	"testing"
)

func TestIsCommandFileCompletion(t *testing.T) {
	tests := []struct {
		name       string
		input      []rune
		wantResult bool
	}{
		{
			name:       "command at start of file, should pass",
			input:      []rune{'c', 'a', 't', ' ', 'c'},
			wantResult: true,
		},
		{
			name:       "command with start of file, should pass",
			input:      []rune{'c', ' ', 'a'},
			wantResult: true,
		},
		{
			name:       "space at start",
			input:      []rune{' ', 'c', ' '},
			wantResult: false,
		},
		{
			name:       "space at start",
			input:      []rune{' ', 'c', ' '},
			wantResult: false,
		},
		{
			name:       "space at start",
			input:      []rune{' ', ' '},
			wantResult: false,
		},
	}

	for i, tt := range tests {
		got := commandExists(tt.input)
		if got != tt.wantResult {
			t.Errorf("test %d failed wanted:%v got: %v", i, tt.wantResult, got)
		}
	}
}

func TestTabCompletesSingleCommand(t *testing.T) {
	cmds := func(p string) []string { return filterPrefix([]string{"echo", "exit"}, p) }
	files := func(string) ([]string, error) { return nil, nil }
	var out bytes.Buffer
	testUserCompletionMap := map[string]string{}
	ks := NewKeyStrokeListener(strings.NewReader("ec\t\r"), &out, cmds, files, testUserCompletionMap)

	got, err := ks.HandleInput("$ ")
	if err != nil {
		t.Error(err)
	}
	want := "echo "

	if got != want {
		t.Errorf("got:%s want:%s", got, want)
	}
}

func filterPrefix(words []string, prefix string) []string {
	var out []string
	for _, w := range words {
		if strings.HasPrefix(w, prefix) {
			out = append(out, w)
		}
	}
	return out
}

func TestCommandExists(t *testing.T) {
	tests := []struct {
		name       string
		input      []rune
		wantResult bool
	}{
		{
			name:       "test with three args two spaces",
			input:      []rune{'t', 'e', 's', 't', ' ', 'a', ' ', 'b', 'c'},
			wantResult: true,
		},
		{
			name:       "space at the start should fail",
			input:      []rune{' ', 'e', 's', 't', ' ', 'a', ' ', 'b', 'c'},
			wantResult: false,
		},
		{
			name:       "one char at start space between should pass",
			input:      []rune{'a', ' ', 'b'},
			wantResult: true,
		},
		{
			name:       "multiple spaces at start and at end",
			input:      []rune{' ', ' ', 'b', ' '},
			wantResult: false,
		},
	}

	for _, r := range tests {
		got := commandExists(r.input)
		want := r.wantResult

		if got != want {
			t.Errorf("got: %v wanted: %v test name: %s", got, want, r.name)
		}
	}
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		name       string
		input      []rune
		wantResult completionContext
	}{
		{
			name:       "ec",
			input:      []rune("ec"),
			wantResult: completionContext{partial: "ec", start: 0},
		},
		{
			name:       "cat",
			input:      []rune("cat "),
			wantResult: completionContext{command: "cat", previous: "cat", start: 4},
		},
		{
			name:       "cat src/ma",
			input:      []rune("cat src/ma"),
			wantResult: completionContext{command: "cat", previous: "cat", partial: "src/ma", start: 4},
		},
		{
			name:       "git remote ad",
			input:      []rune("git remote ad"),
			wantResult: completionContext{command: "git", previous: "remote", partial: "ad", start: 11},
		},
		{
			name:       "git remote add ori",
			input:      []rune("git remote add ori"),
			wantResult: completionContext{command: "git", previous: "add", partial: "ori", start: 15},
		},
	}

	for _, r := range tests {
		got := parseInput(r.input)
		want := r.wantResult

		if got != want {
			t.Errorf("test: %s wanted:%+v got:%+v", r.name, want, got)
		}
	}
}
