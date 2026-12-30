package tokenizer

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"unicode"

	"golang.org/x/term"
)

/*
everything we want to capture
the keys input
break things up into:
commands
args
partial what defines partial is a space if you hit space it becomes arg or command

type KeyStrokeListener struct {
	in               *bufio.Reader
	raw              *os.File
	out              io.Writer
	commandCompleter func(prefix string) []string          // used for auto complete on commands
	fileCompleter    func(prefix string) ([]string, error) // used for auto complete on files
	userCompletions  map[string]string
}
*/

type Tokenizer struct {
	in         *bufio.Reader
	raw        *os.File
	spaceCount int

	RawInput []rune
	Tokens   []string
	Command  string
	Previous string
	Partial  string
}

func NewTokenizer(r io.Reader, f *os.File) *Tokenizer {
	t := &Tokenizer{
		in:       bufio.NewReader(r),
		raw:      f,
		Tokens:   []string{},
		RawInput: []rune{},
	}

	if f, ok := r.(*os.File); ok {
		t.raw = f
	}
	return t
}

func (tkn *Tokenizer) HandleInput() error {
	err := tkn.makeTerminalRaw()
	if err != nil {
		return err
	}

	reader := tkn.in
	token := []rune{}
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			if err == io.EOF {
				tkn.Tokens = append(tkn.Tokens, string(token))
				break
			}
			return fmt.Errorf("error reading input")
		}

		if unicode.IsSpace(r) {
			tkn.Tokens = append(tkn.Tokens, string(token))
			tkn.RawInput = append(tkn.RawInput, r)
			token = []rune{} // wipe out tokens
		} else {
			token = append(token, r)
			tkn.RawInput = append(tkn.RawInput, r)
		}
	}

	return nil
}

func (t *Tokenizer) makeTerminalRaw() error {
	if t.raw != nil && term.IsTerminal(int(t.raw.Fd())) {
		old, err := term.MakeRaw(int(t.raw.Fd()))
		if err != nil {
			return err
		}
		defer term.Restore(int(t.raw.Fd()), old)
	}
	return nil
}
