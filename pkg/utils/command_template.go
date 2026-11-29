package utils

import (
	"bytes"
	"fmt"
	"text/template"
	"text/template/parse"
)

// commandTemplate quotes every interpolated value. DockerCompose is the only
// trusted command fragment; it comes from local configuration, and its dynamic
// project argument is quoted separately. Literal shell code remains trusted
// user configuration. Do not put template actions inside shell quotes.
func commandTemplate(source string) (*template.Template, error) {
	t, err := template.New("command").Funcs(template.FuncMap{"quote": func(value interface{}) string { return QuoteCommandArgument(fmt.Sprint(value)) }}).Parse(source)
	if err != nil {
		return nil, err
	}
	var quote byte
	escaped := false
	for _, node := range t.Tree.Root.Nodes {
		switch n := node.(type) {
		case *parse.TextNode:
			for _, c := range n.Text {
				if escaped {
					escaped = false
					continue
				}
				if c == '\\' && quote != '\'' {
					escaped = true
					continue
				}
				if quote != 0 {
					if c == quote {
						quote = 0
					}
					continue
				}
				if c == '\'' || c == '"' {
					quote = c
				}
			}
		case *parse.ActionNode:
			if quote != 0 || escaped {
				return nil, fmt.Errorf("template values must be outside shell quotes: use {{ quote .Field }} as a complete argument")
			}
			if len(n.Pipe.Decl) > 0 {
				return nil, fmt.Errorf("command templates do not support variable declarations")
			}
			if n.Pipe.String() == ".DockerCompose" {
				continue
			}
			last := n.Pipe.Cmds[len(n.Pipe.Cmds)-1]
			if identifier, ok := last.Args[0].(*parse.IdentifierNode); ok && identifier.Ident == "quote" {
				continue
			}
			n.Pipe.Cmds = append(n.Pipe.Cmds, &parse.CommandNode{NodeType: parse.NodeCommand, Args: []parse.Node{parse.NewIdentifier("quote")}})
		default:
			return nil, fmt.Errorf("command templates support value substitutions, not control blocks")
		}
	}
	if quote != 0 || escaped {
		return nil, fmt.Errorf("unfinished quoting in command template")
	}
	return t, nil
}

func ValidateCommandTemplate(source string) error {
	_, err := commandTemplate(source)
	return err
}

func ApplyTemplate(source string, object interface{}) string {
	t, err := commandTemplate(source)
	if err != nil {
		return ""
	} // Never execute a partially rendered command.
	var output bytes.Buffer
	if err = t.Execute(&output, object); err != nil {
		return ""
	}
	return output.String()
}
