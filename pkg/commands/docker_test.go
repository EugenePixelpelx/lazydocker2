package commands

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/assert"
)

func TestNewDockerClientVersionNegotiation(t *testing.T) {
	t.Setenv("DOCKER_API_VERSION", "1.25")
	t.Setenv("DOCKER_CERT_PATH", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_ping":
			w.Header().Set("API-Version", "1.40")
		case "/v1.40/containers/json":
			_, _ = w.Write([]byte("[]"))
		default:
			t.Errorf("unexpected Docker API path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	cli, err := newDockerClient("tcp://" + strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })

	_, err = cli.ContainerList(t.Context(), client.ContainerListOptions{})
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "1.40", cli.ClientVersion())
}

func TestContainerNameIgnoresImageNameLabel(t *testing.T) {
	t.Setenv("DOCKER_CERT_PATH", "")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_ping":
			w.Header().Set("API-Version", "1.40")
		case "/v1.40/containers/json":
			_, _ = w.Write([]byte(`[
				{"Id": "aaa111", "Names": ["/real-backup-job"], "Labels": {"name": "postgres-prod"}, "State": "running"},
				{"Id": "bbb222", "Names": [], "Labels": {"name": "spoofed"}, "State": "exited"}
			]`))
		case "/v1.40/containers/aaa111/json", "/v1.40/containers/bbb222/json":
			_, _ = w.Write([]byte(`{"Config": {"Labels": {"name": "spoofed"}}, "State": {}}`))
		default:
			t.Errorf("unexpected Docker API path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	cli, err := newDockerClient("tcp://" + strings.TrimPrefix(server.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	dockerCommand := &DockerCommand{Client: cli, Log: NewDummyLog(), OSCommand: NewDummyOSCommand()}

	containers, err := dockerCommand.GetContainers(nil)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(containers))
	for _, ctr := range containers {
		names = append(names, ctr.Name)
	}
	assert.ElementsMatch(t, []string{"real-backup-job", "bbb222"}, names)
}

// TestIsProjectScoped covers the predicate that drives whether the
// project/services panels appear and whether the containers panel filters by
// project. The "outside compose dir + -p" case is the regression we fixed
// after PR #776 silently disabled it.
func TestIsProjectScoped(t *testing.T) {
	cases := []struct {
		name                   string
		inDockerComposeProject bool
		projectName            string
		want                   bool
	}{
		{"inside compose dir, no -p", true, "", true},
		{"inside compose dir, with -p", true, "myproject", true},
		{"outside compose dir, no -p", false, "", false},
		{"outside compose dir, with -p", false, "myproject", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &DockerCommand{
				InDockerComposeProject: tc.inDockerComposeProject,
				Config:                 &config.AppConfig{ProjectName: tc.projectName},
			}
			assert.Equal(t, tc.want, c.IsProjectScoped())
		})
	}
}
