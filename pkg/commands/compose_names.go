package commands

import "regexp"

// Labels are arbitrary image/container metadata, not proof of Compose origin.
// Invalid metadata must not become command options or shell syntax.
var (
	composeProjectName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	composeServiceName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
)

// Docker identifies containers and images by lowercase hex digests. IDs are
// passed to the docker CLI as arguments, where a value starting with '-'
// would be read as an option, so nothing else is accepted from the daemon.
var (
	containerID = regexp.MustCompile(`^[0-9a-f]{12,64}$`)
	imageID     = regexp.MustCompile(`^(sha256:)?[0-9a-f]{12,64}$`)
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
