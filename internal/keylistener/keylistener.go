package keylistener

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/term"

	"github.com/codecrafters-io/shell-starter-go/internal/completion"
)

const (
	keyEnter     = '\r'
	keyLF        = '\n'
	keySpace     = ' '
	keyBackspace = 127
	keyTab       = '\t'
)

type KeyStrokeListener struct {
	in               *bufio.Reader
	raw              *os.File
	out              io.Writer
	commandCompleter func(prefix string) []string          // used for auto complete on commands
	fileCompleter    func(prefix string) ([]string, error) // used for auto complete on files
	userCompletions  map[string]string
}

type completionContext struct {
	command  string
	previous string
	partial  string
	start    int
}

func (c *completionContext) hasCommand() bool {
	return c.command != ""
}

type keyState struct {
	lastKeyTab   bool
	lastKeySpace bool
}

// NewKeyStrokeListener creates a new keystrokeListener for shell required for autocomplete support
func NewKeyStrokeListener(r io.Reader, w io.Writer, cc func(prefix string) []string, fc func(prefix string) ([]string, error), uc map[string]string) *KeyStrokeListener {
	ks := &KeyStrokeListener{
		in:               bufio.NewReader(r),
		out:              w,
		commandCompleter: cc,
		fileCompleter:    fc,
		userCompletions:  uc,
	}

	if f, ok := r.(*os.File); ok {
		ks.raw = f
	}
	return ks
}

func (ks *KeyStrokeListener) HandleInput(prompt string) (string, error) {
	if ks.raw != nil && term.IsTerminal(int(ks.raw.Fd())) {
		old, err := term.MakeRaw(int(ks.raw.Fd()))
		if err != nil {
			return "", err
		}
		defer term.Restore(int(ks.raw.Fd()), old)
	}

	// init keystate for double tab tracking
	keyState := keyState{
		lastKeyTab:   false,
		lastKeySpace: false,
	}
	fmt.Fprint(ks.out, prompt) // print the prompt

	var buf []rune // tracks input
	reader := ks.in

	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			return "", err
		}

		switch r {
		case keyEnter, keyLF:
			fmt.Fprint(ks.out, "\r\n")
			return string(buf), nil

		case keyTab:
			ctx := parseInput(buf)
			folderPath, _ := filepath.Split(ctx.partial)

			// check if there is a command if not enter file completion mode displaying all files that match partial
			if ctx.hasCommand() {
				fn, ok := ks.userCompletions[ctx.command]
				if !ok {
					err := ks.fileCompleteMode(ctx, buf, folderPath, prompt, keyState)
					if err != nil {
						return "", err
					}
				} else {
					// exec command and get output
					matches, err := executeCommand(fn, ctx)
					if err != nil {
						fmt.Fprintf(ks.out, "error: %v", err)
						break
					}

					filteredMatches := []string{}
					for _, m := range matches {
						if strings.HasPrefix(m, ctx.partial) {
							filteredMatches = append(filteredMatches, m)
						}
					}

					switch len(filteredMatches) {
					case 0: // 0 matches play 'bell'
						fmt.Fprintf(ks.out, "\a")
					case 1: // 1 match
						newBuff := []rune{}
						if ctx.previous == "" {
							newBuff = []rune(ctx.command + " " + filteredMatches[0])
						} else {
							newBuff = []rune(ctx.command + " " + ctx.previous + " " + filteredMatches[0])
						}

						buf = append(newBuff, ' ') // add a space to the match
						ks.Redraw(prompt, buf)     // redraw the prompt + matched buffer + space
					default: // multiple matches
						if keyState.lastKeyTab {
							keyState.lastKeyTab = false
							fmt.Fprintf(ks.out, "\r\n%s\r\n", strings.Join(filteredMatches, " "))
							ks.Redraw(prompt, buf)
						} else {
							keyState.lastKeyTab = true
							buf = []rune(ctx.command + " " + ctx.previous + " " + completion.FindLongestCommonPrefix(filteredMatches))
							fmt.Fprintf(ks.out, "\a")
							ks.Redraw(prompt, buf)
						}
					}
					continue
				}
			} else {
				matches := ks.commandCompleter(string(buf))
				slices.Sort(matches)

				switch len(matches) {
				case 0: // no matches play 'bell'
					fmt.Fprintf(ks.out, "\a")
				case 1:
					buf = []rune(matches[0]) // find the first relevant keyword
					buf = append(buf, ' ')   // add a space to the match
					ks.Redraw(prompt, buf)   // redraw the prompt + matched buffer + space
				default: // multiple matches
					if keyState.lastKeyTab {
						keyState.lastKeyTab = false
						fmt.Fprintf(ks.out, "\r\n%s\r\n", strings.Join(matches, " "))
						ks.Redraw(prompt, buf)
					} else {
						keyState.lastKeyTab = true
						buf = []rune(completion.FindLongestCommonPrefix(matches))
						fmt.Fprintf(ks.out, "\a")
						ks.Redraw(prompt, buf)
					}
				}
			}

		// support for backspace in terminal
		case keyBackspace, '\b':
			if len(buf) > 0 {
				buf = buf[:len(buf)-1]
				fmt.Fprint(ks.out, "\b \b")
			}
		case 3:
			return "", errors.New("interrupted")

		// append rune and print to the terminal
		default:
			buf = append(buf, r)
			keyState.lastKeyTab = false
			fmt.Fprintf(ks.out, "%c", r)
		}
	}
}

// Redraw draws the prompt and buffer input to io.writer
func (ks *KeyStrokeListener) Redraw(prompt string, buf []rune) {
	fmt.Fprintf(ks.out, "\r\033[K%s%s", prompt, string(buf))
}

// isCommandFileCompletion returns true if function determines we should be in file completion mode
// should have a command and a space then a rune
func commandExists(buf []rune) bool {
	stringBuf := string(buf)
	// if we have a space
	if strings.Contains(stringBuf, " ") {
		// if the space is not the first char
		if stringBuf[0] != keySpace && stringBuf[len(stringBuf)-1] != keySpace {
			// check if first char after space is
			idx := strings.LastIndex(stringBuf, " ")
			if idx+1 <= len(stringBuf) {
				return true
			}
			return false
		}
		return false
	}
	return false
}

// converts buffer into structured input for tab and command completion
func parseInput(buf []rune) completionContext {
	start := len(buf)

	for start > 0 && !unicode.IsSpace(buf[start-1]) {
		start--
	}
	ctx := completionContext{
		partial: string(buf[start:]),
		start:   start,
	}
	words := strings.Fields(string(buf[:start]))

	if len(words) >= 1 {
		ctx.command = words[0]
	}
	if len(words) >= 2 {
		ctx.previous = words[len(words)-1]
	}
	return ctx
}

func executeCommand(script string, ctx completionContext) ([]string, error) {
	var output []string

	out, err := exec.Command(script, ctx.command, ctx.partial, ctx.previous).Output() // execute the script and get the stdout
	if err != nil {
		return output, err
	}

	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			output = append(output, line)
		}
	}

	return output, nil
}

func (ks KeyStrokeListener) fileCompleteMode(pi completionContext, buf []rune, folderPath, prompt string, keyState keyState) error {
	files, err := ks.fileCompleter(pi.partial) // fetch all files in the path
	if err != nil {
		return err
	}

	slices.Sort(files) // sort found files
	switch len(files) {
	case 0: // no match play bell
		fmt.Fprintf(ks.out, "\a")
		return nil
	case 1:
		if filepath.Ext(files[0]) != "" { // if the extension is present its file add a space
			files[0] = files[0] + " "
		}
		buf = []rune(pi.command + " " + folderPath + files[0]) // combine command + folderpath + files
		ks.Redraw(prompt, buf)
		return nil
	default: // multiple files display them on the next line
		if keyState.lastKeyTab {
			keyState.lastKeyTab = false
			fmt.Fprintf(ks.out, "\r\n%s\r\n", strings.Join(files, " "))
			ks.Redraw(prompt, buf)
			return nil
		} else {
			keyState.lastKeyTab = true
			buf = []rune(pi.command + " " + completion.FindLongestCommonPrefix(files))
			fmt.Fprintf(ks.out, "\a")
			ks.Redraw(prompt, buf)
			return nil
		}
	}
	//return nil
}
