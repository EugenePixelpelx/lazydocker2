package commands

import (
	"reflect"
	"testing"

	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func TestCommandArgsRoundTrip(t *testing.T) {
	for _, value := range []string{"", "plain", "file with spaces.yml", "quotes'\"and\\slashes", "$value; & | `text`", "line\nbreak"} {
		args, err := commandArgs("docker -f " + utils.QuoteCommandArgument(value))
		want := []string{"docker", "-f", value}
		if err != nil || !reflect.DeepEqual(args, want) {
			t.Fatalf("%q: got %#v, %v; want %#v", value, args, err, want)
		}
	}
}

func TestCommandArgsRejectsMalformedConfiguration(t *testing.T) {
	for _, command := range []string{"", "  ", "\"\" arg", "docker 'unfinished", "docker \x00value"} {
		if _, err := commandArgs(command); err == nil {
			t.Errorf("accepted %q", command)
		}
		if cmd := NewDummyOSCommand().ExecutableFromString(command); cmd.Err == nil {
			t.Errorf("command error not propagated: %q", command)
		}
	}
}

func TestComposeMetadataValidation(t *testing.T) {
	for _, s := range []string{"project", "a1_b-2"} {
		if validComposeProject(s) != s {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"-option", "two words", "project;next", "value\nnext", "$variable", "UPPER"} {
		if validComposeProject(s) != "" {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"api", "API_2.example"} {
		if validComposeService(s) != s {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"--option", "two words", "service;next"} {
		if validComposeService(s) != "" {
			t.Fatal(s)
		}
	}
}

func TestWindowsCommandArguments(t *testing.T) {
	for _, tc := range []struct{ quoted, value string }{
		{`"C:\folder\\"`, `C:\folder\`},
		{`"a\"b"`, `a"b`},
		{`"two words $literal"`, `two words $literal`},
	} {
		got, err := commandArgsForPlatform("docker "+tc.quoted, true)
		if err != nil || len(got) != 2 || got[1] != tc.value {
			t.Fatalf("%q: %#v, %v", tc.quoted, got, err)
		}
	}
}
