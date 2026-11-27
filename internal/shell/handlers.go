package shell

import (
	"fmt"
	"os"
	"strings"
)

// exits the shell
func (sh *Shell) exitHandler(s stage) (result, error) {
	os.Exit(0)
	return result{}, nil
}

// prints current working directory
func (sh *Shell) pwdHandler(s stage) (result, error) {
	res := result{}

	wd, err := os.Getwd()
	if err != nil {
		return result{}, err
	}
	res.stdOut.Write([]byte(fmt.Sprintf("%s", wd)))
	return res, nil
}

// echos text provided to echo command
func (sh *Shell) echoHandler(s stage) (result, error) {
	var res result
	fmt.Fprintln(&res.stdOut, strings.Join(s.args, " "))
	return res, nil
}

// returns if a command is built in or the path of the command if not
func (sh *Shell) typeHandler(s stage) (result, error) {
	res := result{}
	for _, x := range s.args { // loop through args
		if x == "" {
			return res, fmt.Errorf("type requires one or more arguments") // stop empty type commands
		}

		_, found := sh.builtins[x] // look for built in commands
		if !found {
			// look for executable in PATH

			path := sh.findExePath(x)
			if path == "" {
				return res, fmt.Errorf("%s: not found", x)
			}
			//res.stdOut.Write([]byte(fmt.Sprintf("%s is %s", x, path)))
			res.stdOut.Write(fmt.Appendf(nil, "%s is %s", x, path))
			return res, nil
		}
		//res.stdOut.Write([]byte(fmt.Sprintf("%s is a shell builtin", x)))
		res.stdOut.Write(fmt.Appendf(nil, "%s is a shell builtin", x))
	}
	return res, nil
}

func (sh *Shell) changeDirHandler(s stage) (result, error) {
	if len(s.args) == 0 {
		return result{}, fmt.Errorf("cd requires at least one argument")
	}
	path := s.args[0]

	if path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return result{}, err
		}

		err = os.Chdir(home)
		return result{}, nil
	}

	err := os.Chdir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return result{}, fmt.Errorf("cd: %s: No such file or directory", path)
		}
	}
	return result{}, nil
}

func (sh *Shell) completeHandler(s stage) (result, error) {
	res := result{}

	// complete -c
	type userComplete struct {
		flag string // -c
		path string // '/user/home/script'
		cmd  string // git
	}

	uc := userComplete{}
	for i, a := range s.args {
		if i == 0 {
			switch a {
			case "-p":
				uc.flag = "-p"
			case "-C":
				uc.flag = "-C"
			}
		}
		if uc.flag == "-p" && i == 1 {
			uc.cmd = a
		}
		if uc.flag == "-C" && i == 1 {
			uc.path = a
		}
		if uc.flag == "-C" && i == 2 {
			uc.cmd = a
		}
	}

	if uc.flag == "-p" { // -p shows command registrations
		f, ok := sh.userComplete[uc.cmd]
		if !ok {
			res.stdOut.Write(fmt.Appendf(nil, "complete: %s: no completion specification", uc.cmd))
			return res, nil
		}
		res.stdOut.Write(fmt.Appendf(nil, "complete -C '%s' %s", f, uc.cmd))
		return res, nil
	}

	if uc.flag == "-C" { // -C registers the command
		sh.userComplete[uc.cmd] = uc.path

	}
	return res, nil
}
