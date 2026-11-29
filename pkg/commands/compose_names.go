package commands

import "regexp"

// Labels are arbitrary image/container metadata, not proof of Compose origin.
// Invalid metadata must not become command options or shell syntax.
var (
	composeProjectName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	composeServiceName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
)

func validComposeProject(name string) string {
	if len(name) <= 255 && composeProjectName.MatchString(name) {
		return name
	}
	return ""
}

func validComposeService(name string) string {
	if len(name) <= 255 && composeServiceName.MatchString(name) {
		return name
	}
	return ""
}
