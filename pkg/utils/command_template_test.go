package utils

import (
	"runtime"
	"testing"
)

func TestCommandTemplateQuotesValues(t *testing.T) {
	values := map[string]string{"Name": "two words $literal", "DockerCompose": "docker compose"}
	want := `docker compose inspect "two words \$literal"`
	if runtime.GOOS == "windows" {
		want = `docker compose inspect "two words $literal"`
	}
	for _, source := range []string{`{{ .DockerCompose }} inspect {{ .Name }}`, `{{ .DockerCompose }} inspect {{ quote .Name }}`, `{{ .DockerCompose }} inspect {{ .Name | quote }}`} {
		if got := ApplyTemplate(source, values); got != want {
			t.Fatalf("%q -> %q; want %q", source, got, want)
		}
	}
	for _, source := range []string{`echo '{{ .Name }}'`, `echo "{{ quote .Name }}"`, `echo \{{ .Name }}`, `{{range .Name}}x{{end}}`, `{{`} {
		if ValidateCommandTemplate(source) == nil {
			t.Fatalf("accepted unsafe/invalid template: %s", source)
		}
		if got := ApplyTemplate(source, values); got != "" {
			t.Fatalf("partially rendered: %q", got)
		}
	}
}
