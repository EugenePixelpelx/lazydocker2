package commands

import (
	"fmt"
	"runtime"
	"strings"
	"unicode"
)

// commandArgs splits a command without evaluating shell syntax or expansions.
// Malformed configuration returns an error instead of panicking or executing a
// partially parsed command. Quoted empty arguments are preserved.
func commandArgs(command string) ([]string, error) {
	return commandArgsForPlatform(command, runtime.GOOS == "windows")
}

func commandArgsForPlatform(command string, windows bool) ([]string, error) {
	var args []string
	var arg strings.Builder
	var quote rune
	started := false
	runes := []rune(command)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c == 0 {
			return nil, fmt.Errorf("command contains a NUL character")
		}
		if c == '\\' && quote != '\'' {
			if windows {
				end := i
				for end < len(runes) && runes[end] == '\\' {
					end++
				}
				count := end - i
				if end < len(runes) && runes[end] == '"' {
					arg.WriteString(strings.Repeat("\\", count/2))
					if count%2 == 1 {
						arg.WriteRune('"')
					} else if quote == '"' {
						quote = 0
					} else {
						quote = '"'
					}
					i = end
				} else {
					arg.WriteString(strings.Repeat("\\", count))
					i = end - 1
				}
				started = true
				continue
			}
			if i+1 == len(runes) {
				return nil, fmt.Errorf("unfinished escape in command")
			}
			next := runes[i+1]
			if quote == '"' && next != '"' && next != '\\' && next != '$' && next != '`' && next != '\n' {
				arg.WriteRune(c)
				started = true
				continue
			}
			i++
			arg.WriteRune(next)
			started = true
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				arg.WriteRune(c)
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			started = true
			continue
		}
		if unicode.IsSpace(c) {
			if started {
				args = append(args, arg.String())
				arg.Reset()
				started = false
			}
			continue
		}
		arg.WriteRune(c)
		started = true
	}
	if quote != 0 {
		return nil, fmt.Errorf("unclosed quote in command")
	}
	if started {
		args = append(args, arg.String())
	}
	if len(args) == 0 || args[0] == "" {
		return nil, fmt.Errorf("empty command")
	}
	return args, nil
}
